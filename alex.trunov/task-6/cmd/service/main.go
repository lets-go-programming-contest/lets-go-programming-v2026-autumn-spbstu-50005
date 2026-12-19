// Package main выводит MAC-адреса сетевых интерфейсов.
package main

import (
	"fmt"
	"log"

	"github.com/AlEx-Truno/task-6/internal/wifi"

	mdwifi "github.com/mdlayher/wifi"
)

func main() {
	client, err := mdwifi.New()
	if err != nil {
		log.Fatalf("open wifi client: %v", err)
	}
	defer func() { _ = client.Close() }()

	service := wifi.New(client)

	addrs, err := service.GetAddresses()
	if err != nil {
		log.Fatalf("get addresses: %v", err)
	}

	for _, addr := range addrs {
		fmt.Println(addr)
	}
}
