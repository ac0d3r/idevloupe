package gui

import (
	"os"
	"testing"

	"github.com/ac0d3r/idevloupe/pkg/usbmux"
)

// SHOT_DIR=docs go test -run TestScreenshots ./internal/gui
func TestScreenshots(t *testing.T) {
	if os.Getenv("SHOT_DIR") == "" {
		t.Skip("SHOT_DIR not set")
	}
	for _, l := range []struct{ lang, suffix, name string }{
		{"zh-Hans", "zh", "Ada 的 iPhone"},
		{"en", "en", "Ada's iPhone"},
	} {
		dev := usbmux.Device{DeviceID: 1, UDID: "00008110-001A2B3C4D5E6F70", ConnectionType: "USB"}
		raw := sampleRaw()
		raw.Root["DeviceName"] = l.name

		home := testApp()
		h := newDevState(dev)
		h.phase, h.info, h.infoTime = phaseReady, raw, testTime
		h.basic.DeviceName = l.name
		home.show(dev.UDID, h)
		shotIn(t, home, "screenshot-home-"+l.suffix, false, l.lang)

		a := testApp()
		d := newDevState(dev)
		d.phase, d.raw, d.time = phaseDone, raw, testTime
		d.basic.DeviceName = l.name
		a.show(dev.UDID, d)
		shotIn(t, a, "screenshot-"+l.suffix, false, l.lang)
	}
}
