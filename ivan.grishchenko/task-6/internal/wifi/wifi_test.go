package wifi_test

import (
	"errors"
	"fmt"
	"net"
	wifi "task-6/internal/wifi"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var errWiFi = errors.New("wifi error")

type MockWiFiHandle struct {
	mock.Mock
}

func (m *MockWiFiHandle) Interfaces() ([]*mdwifi.Interface, error) {
	args := m.Called()

	var ifaces []*mdwifi.Interface

	raw := args.Get(0)
	if raw != nil {
		casted, ok := raw.([]*mdwifi.Interface)
		if ok {
			ifaces = casted
		}
	}

	var err error
	if mockErr := args.Error(1); mockErr != nil {
		err = fmt.Errorf("mock interfaces: %w", mockErr)
	}

	return ifaces, err
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mac1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		mac2 := net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}

		m := new(MockWiFiHandle)
		m.On("Interfaces").Return([]*mdwifi.Interface{
			{Name: "wlan0", HardwareAddr: mac1},
			{Name: "wlan1", HardwareAddr: mac2},
		}, nil)

		svc := wifi.New(m)
		got, err := svc.GetAddresses()

		require.NoError(t, err)
		assert.Equal(t, []net.HardwareAddr{mac1, mac2}, got)
		m.AssertExpectations(t)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		m := new(MockWiFiHandle)
		m.On("Interfaces").Return(nil, errWiFi)

		svc := wifi.New(m)
		got, err := svc.GetAddresses()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "getting interfaces:")
		m.AssertExpectations(t)
	})
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		m := new(MockWiFiHandle)
		m.On("Interfaces").Return([]*mdwifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		}, nil)

		svc := wifi.New(m)
		got, err := svc.GetNames()

		require.NoError(t, err)
		assert.Equal(t, []string{"wlan0", "wlan1"}, got)
		m.AssertExpectations(t)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		m := new(MockWiFiHandle)
		m.On("Interfaces").Return(nil, errWiFi)

		svc := wifi.New(m)
		got, err := svc.GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "getting interfaces:")
		m.AssertExpectations(t)
	})
}
