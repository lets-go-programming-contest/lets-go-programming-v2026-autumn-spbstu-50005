package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	mdlayherWifi "github.com/mdlayher/wifi"
	myWifi "github.com/sidorenkoanastasia-ca/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

const (
	macFirst        = "00:11:22:33:44:55"
	macSecond       = "aa:bb:cc:dd:ee:ff"
	macInvalid      = "invalid mac"
	ifaceNamePrefix = "eth"
	errInterfaces   = "expected interfaces error"
	errWrapGetting  = "getting interfaces"

	msgExpectedErr   = "row: %d, expected error: %w, actual error: %w"
	msgErrWrap       = "row: %d, error must contain context"
	msgNoErr         = "row: %d, error must be nil"
	msgExpectedAddrs = "row: %d, expected addrs: %v, actual addrs: %v"
	msgExpectedNames = "row: %d, expected names: %v, actual names: %v"
)

var ErrInterfaces = errors.New(errInterfaces)

type rowTestSysInfo struct {
	addrs       []string
	errExpected error
}

func getTestTable() []rowTestSysInfo {
	return []rowTestSysInfo{
		{
			addrs: []string{macFirst, macSecond},
		},
		{
			addrs: []string{},
		},
		{
			addrs: nil,
		},
		{
			addrs: []string{macFirst, macInvalid, macSecond},
		},
		{
			errExpected: ErrInterfaces,
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	wifiService := myWifi.New(mockWifi)

	for i, row := range getTestTable() {
		ifaces := mockIfaces(row.addrs)

		mockWifi.On("Interfaces").Unset()
		mockWifi.On("Interfaces").Return(ifaces, row.errExpected)

		actualAddrs, err := wifiService.GetAddresses()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, msgExpectedErr, i, row.errExpected, err)
			require.ErrorContains(t, err, errWrapGetting, msgErrWrap, i)

			continue
		}

		expectedAddrs := extractAddrs(ifaces)

		require.NoError(t, err, msgNoErr, i)
		require.Equal(t, expectedAddrs, actualAddrs, msgExpectedAddrs, i, expectedAddrs, actualAddrs)
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	wifiService := myWifi.New(mockWifi)

	for i, row := range getTestTable() {
		ifaces := mockIfaces(row.addrs)

		mockWifi.On("Interfaces").Unset()
		mockWifi.On("Interfaces").Return(ifaces, row.errExpected)

		actualNames, err := wifiService.GetNames()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, msgExpectedErr, i, row.errExpected, err)
			require.ErrorContains(t, err, errWrapGetting, msgErrWrap, i)

			continue
		}

		expectedNames := extractNames(ifaces)

		require.NoError(t, err, msgNoErr, i)
		require.Equal(t, expectedNames, actualNames, msgExpectedNames, i, expectedNames, actualNames)
	}
}

func mockIfaces(addrs []string) []*mdlayherWifi.Interface {
	interfaces := make([]*mdlayherWifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMac(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &mdlayherWifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("%s%d", ifaceNamePrefix, i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         mdlayherWifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func extractAddrs(ifaces []*mdlayherWifi.Interface) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(ifaces))
	for _, iface := range ifaces {
		addrs = append(addrs, iface.HardwareAddr)
	}

	return addrs
}

func extractNames(ifaces []*mdlayherWifi.Interface) []string {
	names := make([]string, 0, len(ifaces))
	for _, iface := range ifaces {
		names = append(names, iface.Name)
	}

	return names
}

func parseMac(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
