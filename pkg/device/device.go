package device

import (
	"errors"
	"fmt"

	"github.com/ac0d3r/idevloupe/pkg/lockdown"
	"github.com/ac0d3r/idevloupe/pkg/usbmux"
)

var ErrNotTrusted = errors.New("the device does not trust this computer")

type Basic struct {
	DeviceName     string
	ProductType    string
	ProductVersion string
	DeviceClass    string
}

func ReadBasic(dev usbmux.Device) (Basic, error) {
	l, err := lockdown.Connect(dev)
	if err != nil {
		return Basic{}, err
	}
	defer l.Close()
	var b Basic
	get := func(k string) string {
		v, _ := l.GetValue("", k)
		s, _ := v.(string)
		return s
	}
	b.DeviceName = get("DeviceName")
	b.ProductType = get("ProductType")
	b.ProductVersion = get("ProductVersion")
	b.DeviceClass = get("DeviceClass")
	return b, nil
}

func Open(dev usbmux.Device) (*lockdown.Client, error) {
	mux, err := usbmux.Dial()
	if err != nil {
		return nil, err
	}
	rec, err := mux.ReadPairRecord(dev.UDID)
	mux.Close()
	if errors.Is(err, usbmux.ErrNotPaired) {
		return nil, ErrNotTrusted
	}
	if err != nil {
		return nil, err
	}
	l, err := lockdown.Connect(dev)
	if err != nil {
		return nil, err
	}
	if err := l.StartSession(rec); err != nil {
		l.Close()
		if errors.Is(err, lockdown.ErrInvalidHostID) {
			return nil, ErrNotTrusted
		}
		return nil, fmt.Errorf("start session: %w", err)
	}
	return l, nil
}

// Opener opens a new trusted session with dev each time it is called.
func Opener(dev usbmux.Device) func() (*lockdown.Client, error) {
	return func() (*lockdown.Client, error) { return Open(dev) }
}

func Pair(dev usbmux.Device, p *lockdown.Pairing) error {
	l, err := lockdown.Connect(dev)
	if err != nil {
		return err
	}
	defer l.Close()
	_, err = l.Pair(p)
	return err
}
