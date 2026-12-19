package wifi_test

import (
	"errors"
	"net"
	"testing"

	mywifi "github.com/g0disd3ad/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfaces = errors.New("interfaces failed")

func parseMAC(t *testing.T, addr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(addr)
	require.NoError(t, err)

	return hwAddr
}

func makeInterface(name string, hwAddr net.HardwareAddr) *wifi.Interface {
	iface := new(wifi.Interface)
	iface.Name = name
	iface.HardwareAddr = hwAddr

	return iface
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	macFirst := parseMAC(t, "00:11:22:33:44:55")
	macSecond := parseMAC(t, "aa:bb:cc:dd:ee:ff")

	testCases := []struct {
		name       string
		interfaces []*wifi.Interface
		mockErr    error
		want       []net.HardwareAddr
		wantErr    string
	}{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				makeInterface("wlan0", macFirst),
				makeInterface("wlan1", macSecond),
			},
			mockErr: nil,
			want:    []net.HardwareAddr{macFirst, macSecond},
			wantErr: "",
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifi.Interface{},
			mockErr:    nil,
			want:       []net.HardwareAddr{},
			wantErr:    "",
		},
		{
			name:       "interfaces error",
			interfaces: nil,
			mockErr:    errInterfaces,
			want:       nil,
			wantErr:    "getting interfaces",
		},
	}

	for _, testCase := range testCases {
		currentCase := testCase

		t.Run(currentCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewMockWiFiHandle(t)
			mockHandle.On("Interfaces").Return(currentCase.interfaces, currentCase.mockErr).Once()

			service := mywifi.New(mockHandle)

			addrs, err := service.GetAddresses()

			if currentCase.wantErr != "" {
				require.ErrorContains(t, err, currentCase.wantErr)
				require.ErrorIs(t, err, currentCase.mockErr)
				require.Nil(t, addrs)
			} else {
				require.NoError(t, err)
				require.Equal(t, currentCase.want, addrs)
			}
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	macFirst := parseMAC(t, "00:11:22:33:44:55")
	macSecond := parseMAC(t, "aa:bb:cc:dd:ee:ff")

	testCases := []struct {
		name       string
		interfaces []*wifi.Interface
		mockErr    error
		want       []string
		wantErr    string
	}{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				makeInterface("wlan0", macFirst),
				makeInterface("wlan1", macSecond),
			},
			mockErr: nil,
			want:    []string{"wlan0", "wlan1"},
			wantErr: "",
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifi.Interface{},
			mockErr:    nil,
			want:       []string{},
			wantErr:    "",
		},
		{
			name:       "interfaces error",
			interfaces: nil,
			mockErr:    errInterfaces,
			want:       nil,
			wantErr:    "getting interfaces",
		},
	}

	for _, testCase := range testCases {
		currentCase := testCase

		t.Run(currentCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewMockWiFiHandle(t)
			mockHandle.On("Interfaces").Return(currentCase.interfaces, currentCase.mockErr).Once()

			service := mywifi.New(mockHandle)

			names, err := service.GetNames()

			if currentCase.wantErr != "" {
				require.ErrorContains(t, err, currentCase.wantErr)
				require.ErrorIs(t, err, currentCase.mockErr)
				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, currentCase.want, names)
			}
		})
	}
}
