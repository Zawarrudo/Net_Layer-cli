package main

import (
	"fmt"
	"net"
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func testeInterface() (bool, string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false, "", err
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 {
			continue 
		}
		if iface.Flags&net.FlagLoopback != 0 {
			continue 
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			if ip4 := ipNet.IP.To4(); ip4 != nil {
				msg := fmt.Sprintf("interface %s com IP %s", iface.Name, ip4)
				return true, msg, nil
			}
		}
	}
	return false, "nenhuma interface ativa com IPv4", nil
}

func gatewayPadrao()(string, error){
	data, err := os.ReadFile("/proc/net/route")
	if err != nil{
		return "", err
	}

	linhas := strings.Split(string(data), "\n")

	for _, linha := range linhas[1:]{
		campos := strings.Fields(linha)
		if len(campos) < 3{
			continue
		}
		
		if campos[1] != "00000000" {
			continue
		}

		n, err := strconv.ParseUint(campos[2], 16, 32)
		if err != nil {
			continue
		}

		ip := net.IPv4(byte(n), byte(n>>8), byte(n >> 16), byte( n >> 24))
		return ip.String(), nil
	}

	return "", errors.New("Gateway padrão não encontrado")
}

func testeGateway() (bool, string, error) {
	gw, err := gatewayPadrao()
	if err != nil {
		return false, "sem rota padrão (gateway não configurado)", nil
	}

	for _, porta := range []string{"80", "443", "53"} {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(gw, porta), 2*time.Second)
		if err == nil {
			conn.Close()
			return true, fmt.Sprintf("gateway %s respondeu (porta %s aberta)", gw, porta), nil
		}
		if errors.Is(err, syscall.ECONNREFUSED) {
			return true, fmt.Sprintf("gateway %s respondeu (porta %s fechada, mas host vivo)", gw, porta), nil
		}
	}

	return false, fmt.Sprintf("gateway %s não respondeu", gw), nil
}

func main() {
	testes := []struct {
		nome string
		fn   func() (bool, string, error)
	}{
		{"Interface", testeInterface},
		{"Gateway", testeGateway},
	}

	for _, t := range testes {
		ok, msg, err := t.fn()
		if err != nil {
			fmt.Println("[ERRO]  ", t.nome+":", err)
			return
		}
		if !ok {
			fmt.Println("[FALHA] ", t.nome+":", msg)
			return 
		}
		fmt.Println("[OK]    ", t.nome+":", msg)
	}
}