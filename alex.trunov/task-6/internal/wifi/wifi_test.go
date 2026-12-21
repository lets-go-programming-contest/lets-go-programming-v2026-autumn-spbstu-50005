package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "github.com/AlEx-Truno/task-6/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errIfaces = errors.New("interfaces failed")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ifaces  []*wifi.Interface
		err     error
		want    []net.HardwareAddr
		wantErr bool
	}{
		{
			name:   "success",
			ifaces: testInterfaces(),
			want:   []net.HardwareAddr{mustMAC("00:11:22:33:44:55"), mustMAC("aa:bb:cc:dd:ee:ff")},
		},
		{
			name:   "empty",
			ifaces: []*wifi.Interface{},
			want:   []net.HardwareAddr{},
		},
		{
			name:    "error",
			err:     errIfaces,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFi(t)
			mockWifi.On("Interfaces").Return(tc.ifaces, tc.err).Once()

			addrs, err := myWifi.New(mockWifi).GetAddresses()

			if tc.wantErr {
				require.ErrorIs(t, err, errIfaces)
				require.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, addrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ifaces  []*wifi.Interface
		err     error
		want    []string
		wantErr bool
	}{
		{
			name:   "success",
			ifaces: testInterfaces(),
			want:   []string{"eth1", "eth2"},
		},
		{
			name:   "empty",
			ifaces: []*wifi.Interface{},
			want:   []string{},
		},
		{
			name:    "error",
			err:     errIfaces,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFi(t)
			mockWifi.On("Interfaces").Return(tc.ifaces, tc.err).Once()

			names, err := myWifi.New(mockWifi).GetNames()

			if tc.wantErr {
				require.ErrorIs(t, err, errIfaces)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, names)
		})
	}
}

func testInterfaces() []*wifi.Interface {
	return []*wifi.Interface{
		{Index: 1, Name: "eth1", HardwareAddr: mustMAC("00:11:22:33:44:55")},
		{Index: 2, Name: "eth2", HardwareAddr: mustMAC("aa:bb:cc:dd:ee:ff")},
	}
}

func mustMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		panic(err)
	}

	return hwAddr
}
