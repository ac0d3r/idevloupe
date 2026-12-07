package inspect

import (
	"fmt"
	"strings"

	"github.com/ac0d3r/idevloupe/pkg/plistx"
	"github.com/ac0d3r/idevloupe/pkg/syscfg"
)

type view struct {
	raw *RawData
}

func (v view) root(key string) (any, bool) {
	x, ok := v.raw.Root[key]
	return x, ok
}

func (v view) str(key string) string {
	s, _ := plistx.String(v.raw.Root[key])
	return strings.TrimSpace(s)
}

func (v view) boolean(key string) (bool, bool) { return plistx.Bool(v.raw.Root[key]) }

func (v view) num(key string) (int64, bool) { return plistx.Int(v.raw.Root[key]) }

func (v view) nvram() map[string]any {
	m, _ := plistx.Dict(v.raw.Root["NonVolatileRAM"])
	return m
}

func (v view) domain(d, key string) (any, bool) {
	x, ok := v.raw.Domains[d][key]
	return x, ok
}

func (v view) domainBool(d, key string) (bool, bool) { return plistx.Bool(v.raw.Domains[d][key]) }

func (v view) domainNum(d, key string) (int64, bool) { return plistx.Int(v.raw.Domains[d][key]) }

func (v view) domainStr(d, key string) string {
	s, _ := plistx.String(v.raw.Domains[d][key])
	return s
}

func (v view) gestaltStr(key string) string {
	s, _ := plistx.String(v.raw.Gestalt[key])
	return strings.TrimSpace(s)
}

func (v view) platformStr(keys ...string) string {
	for _, k := range keys {
		if s, _ := plistx.String(v.raw.PlatformReg[k]); strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func (v view) sysText(tag string) string {
	s, _ := syscfg.Text(v.raw.SysCfg[tag])
	return s
}

func (v view) sysMAC(tag string) string {
	b := v.raw.SysCfg[tag]
	if len(b) < 6 || string(b[:6]) == "\x00\x00\x00\x00\x00\x00" {
		return ""
	}
	parts := make([]string, 6)
	for i, c := range b[:6] {
		parts[i] = fmt.Sprintf("%02x", c)
	}
	return strings.Join(parts, ":")
}
