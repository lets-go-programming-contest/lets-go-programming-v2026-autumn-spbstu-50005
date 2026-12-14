package wifi_test

import (
	"fmt"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type wifiHandleMock struct {
	mock.Mock
}

func newWiFiHandleMock(t *testing.T) *wifiHandleMock {
	t.Helper()

	handle := &wifiHandleMock{}
	handle.Test(t)

	t.Cleanup(func() { handle.AssertExpectations(t) })

	return handle
}

func (m *wifiHandleMock) Interfaces() ([]*mdwifi.Interface, error) {
	args := m.Called()

	interfaces, _ := args.Get(0).([]*mdwifi.Interface)

	err := args.Error(1)
	if err != nil {
		return nil, fmt.Errorf("mocked interfaces: %w", err)
	}

	return interfaces, nil
}
