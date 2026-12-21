// Package main выводит MAC-адреса сетевых интерфейсов.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/AlEx-Truno/task-6/internal/wifi"

	mdwifi "github.com/mdlayher/wifi"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("service: %v", err)
	}
}

func run() error {
	client, err := mdwifi.New()
	if err != nil {
		return fmt.Errorf("open wifi client: %w", err)
	}

	defer func() { _ = client.Close() }()

	service := wifi.New(client)

	addrs, err := service.GetAddresses()
	if err != nil {
		return fmt.Errorf("get addresses: %w", err)
	}

	for _, addr := range addrs {
		if _, err := fmt.Fprintln(os.Stdout, addr); err != nil {
			return fmt.Errorf("print address: %w", err)
		}
	}

	return nil
}
