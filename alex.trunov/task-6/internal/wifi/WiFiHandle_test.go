package wifi_test

import (
	"fmt"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type MockWiFi struct {
	mock.Mock
}

func NewWiFi(t *testing.T) *MockWiFi {
	t.Helper()

	m := &MockWiFi{}
	m.Test(t)

	t.Cleanup(func() { m.AssertExpectations(t) })

	return m
}

func (m *MockWiFi) Interfaces() ([]*wifi.Interface, error) {
	ret := m.Called()

	var ifaces []*wifi.Interface

	if rf, ok := ret.Get(0).(func() []*wifi.Interface); ok {
		ifaces = rf()
	} else if v, ok := ret.Get(0).([]*wifi.Interface); ok {
		ifaces = v
	}

	if err := ret.Error(1); err != nil {
		return ifaces, fmt.Errorf("mock interfaces: %w", err)
	}

	return ifaces, nil
}
