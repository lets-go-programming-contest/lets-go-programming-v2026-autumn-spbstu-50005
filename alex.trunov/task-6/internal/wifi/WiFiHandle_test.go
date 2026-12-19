package wifi_test

import (
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type MockWiFi struct {
	mock.Mock
}

func NewWiFi(t *testing.T) *MockWiFi {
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
	} else if v := ret.Get(0); v != nil {
		ifaces = v.([]*wifi.Interface)
	}

	return ifaces, ret.Error(1)
}
