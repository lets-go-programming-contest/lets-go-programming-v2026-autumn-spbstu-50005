package wifi_test

import (
	"fmt"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
}

func NewWiFiHandle(t *testing.T) *WiFiHandle {
	t.Helper()

	m := &WiFiHandle{}
	m.Mock.Test(t)

	return m
}

func (m *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	args := m.Called()

	var ifaces []*wifi.Interface
	if v := args.Get(0); v != nil {
		ifaces, _ = v.([]*wifi.Interface)
	}

	if err := args.Error(1); err != nil {
		return ifaces, fmt.Errorf("mock interfaces: %w", err)
	}

	return ifaces, nil
}
