package main

import (
	"fmt"
	"net"
)

func testeInterface() (bool, string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false, "", err
	}

	for _, iface := range interfaces {
		fmt.Println("olhando:", iface.Name, "flags:", iface.Flags)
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

func main() {
	ok, msg, err := testeInterface()
	if err != nil {
		fmt.Println("[ERRO]  ", err)
		return
	}
	if ok {
		fmt.Println("[OK]    ", msg)
	} else {
		fmt.Println("[FALHA] ", msg)
	}
}