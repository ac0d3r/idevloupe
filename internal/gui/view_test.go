package gui

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
	"github.com/ac0d3r/idevloupe/pkg/lockdown"
	"github.com/ac0d3r/idevloupe/pkg/services"
	"github.com/ac0d3r/idevloupe/pkg/usbmux"
)

func sampleRaw() *inspect.RawData {
	f := false
	raw := &inspect.RawData{
		UDID: "00008110-001A2B3C4D5E6F70",
		Root: map[string]any{
			"DeviceName": "Ada 的 iPhone", "DeviceClass": "iPhone", "ProductType": "iPhone14,2",
			"HardwareModel": "D63AP", "ProductVersion": "18.6.2", "BuildVersion": "22G100",
			"SerialNumber": "H4K2L9QXWT", "ModelNumber": "MLTE3", "RegionInfo": "CH/A",
			"ProductionSOC": true, "ActivationState": "Activated",
			"InternationalMobileEquipmentIdentity": "356789104523178", "TelephonyCapability": true,
			"BasebandVersion": "4.06.02", "SIMStatus": "kCTSIMSupportSIMStatusReady",
			"UniqueChipID": uint64(0x1A2B3C4D5E6F70), "ChipID": uint64(0x8110), "HardwarePlatform": "t8110",
			"DeviceEnclosureColor": "#f1f2ed", "PasswordProtected": true, "CPUArchitecture": "arm64e",
			"WiFiAddress": "a4:cf:99:12:34:56", "BluetoothAddress": "a4:cf:99:12:34:57", "FirmwareVersion": "iBoot-11881.140.96",
		},
		Domains: map[string]map[string]any{
			"com.apple.disk_usage":       {"TotalDiskCapacity": uint64(256_000_000_000), "AmountDataAvailable": uint64(100e9)},
			"com.apple.fmip":             {"IsAssociated": true},
			"com.apple.mobile.chaperone": {"DeviceIsChaperoned": false},
			"com.apple.international":    {"Language": "zh-Hans", "Locale": "zh_CN"},
		},
		BatteryReg: map[string]any{
			"DesignCapacity": uint64(3095), "NominalChargeCapacity": uint64(2610), "CycleCount": uint64(612),
			"CurrentCapacity": uint64(76), "Temperature": uint64(3010), "Voltage": uint64(3990),
			"InstantAmperage": uint64(0xFFFFFFFFFFFFFF38), "Serial": "F8Y1234ABCD",
		},
		Apps:   []services.App{{BundleID: "com.apple.mobilesafari", Type: "System"}},
		AFC2:   &f,
		MC:     &services.MCInfo{},
		Errors: []*inspect.StepError{{Step: inspect.StepReadDomain, Target: "com.apple.mobile.software_behavior", Err: errors.New("lockdown GetValue: InvalidDomain")}},
	}
	return raw
}

func iphoneXRaw() *inspect.RawData {
	f := false
	raw := &inspect.RawData{
		Root: map[string]any{
			"DeviceName": "Lin的iPhone", "DeviceClass": "iPhone", "ProductType": "iPhone10,3",
			"ProductVersion": "16.7.16", "BuildVersion": "20H392", "SerialNumber": "F17W3LA7JCLF",
			"ModelNumber": "MQA52", "RegionInfo": "CH/A", "ProductionSOC": true, "ActivationState": "Activated",
			"InternationalMobileEquipmentIdentity": "353051096491317", "TelephonyCapability": true,
			"BasebandVersion": "9.00.02", "BasebandStatus": "BBInfoAvailable", "DeviceColor": "1",
		},
		Domains: map[string]map[string]any{
			"com.apple.disk_usage": {"TotalDiskCapacity": uint64(64e9)},
		},
		BatteryReg: map[string]any{
			"DesignCapacity": uint64(2701), "NominalChargeCapacity": uint64(2058), "CycleCount": uint64(1575),
			"CurrentCapacity": uint64(89), "Temperature": uint64(2079), "Serial": "F8Y7517458YPBFV2X",
			"BatteryData": map[string]any{"BatteryHealthMetric": uint64(282)},
		},
		Parts: map[string]map[string]any{
			"pearl": {"PearlSelfTestResult": uint64(8)},
			"camera": {
				"BackCameraModuleSerialNumString":                "DN880159CPXKFG1BN",
				"FrontCameraModuleSerialNumString":               "G8R7491GKVL6VQ53K",
				"FrontIRCameraModuleSerialNumString":             "DNM751327D9BFLJKE",
				"FrontIRStructuredLightProjectorSerialNumString": "DN875235RHA9CQ73P",
			},
			"product": {
				"coverglass-serial-number": "FXV73552GN4KSH1P3+01009136534576864345316801",
				"raw-panel-serial-number":  "FXV73552GN4KSH1P3+01009136534576864345316801+G9N802422PM90P5RE+A1000000000000000390",
			},
		},
		Apps: []services.App{{BundleID: "com.apple.mobilesafari", Type: "System"}},
		AFC2: &f,
		MC:   &services.MCInfo{},
	}
	return raw
}

func testDev(id int, udid string, p phase) *devState {
	d := newDevState(usbmux.Device{DeviceID: id, UDID: udid, ConnectionType: "USB"})
	d.phase = p
	return d
}

func (a *App) show(udid string, devs ...*devState) {
	a.devices.Set(devs)
	a.selected.Set(udid)
}

func TestPartsAndBatteryInUI(t *testing.T) {
	a := testApp()
	d := testDev(3, "x", phaseDone)
	d.raw, d.time = iphoneXRaw(), testTime
	a.show("x", d)
	tt := shot(t, a, "x-report", false)
	texts := strings.Join(tt.Texts(), "\n")
	for _, w := range []string{"面容 ID 自检", "返回代码 8，请实测", "电池健康", "76%", "1575 次", "需人工核对", "原彩显示", "检测项", "出厂值", "读取值", "结果"} {
		if !strings.Contains(texts, w) {
			t.Errorf("report lacks %q", w)
		}
	}
	tt.Wheel(ui.Point{X: 700, Y: 500}, 0, -3000, false, 0)
	tt.Frame()
	if dir := os.Getenv("SHOT_DIR"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "x-report-bottom.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

func TestTouchIDInUI(t *testing.T) {
	f := false
	raw := &inspect.RawData{
		Root: map[string]any{"DeviceName": "iPhone 8", "DeviceClass": "iPhone", "ProductType": "iPhone10,1",
			"ProductVersion": "16.5.1", "BuildVersion": "20F75", "SerialNumber": "FFNZM42CJC6C"},
		Domains: map[string]map[string]any{},
		BatteryReg: map[string]any{"DesignCapacity": uint64(1810), "NominalChargeCapacity": uint64(1539), "CycleCount": uint64(322),
			"BatteryData": map[string]any{"BatteryHealthMetric": uint64(454)}},
		Parts: map[string]map[string]any{
			"mesa":       {"MesaSelfTest": "OK"},
			"mesadriver": {"MesaCalBlobSource": "FDR"},
			"touchid":    {"SerialNumber": []byte{0x02, 0x17, 0x10, 0x6c, 0x60, 0x80, 0x85, 0x29, 0x7e, 0x21, 0x4c, 0x90, 0x06, 0x02, 0x00, 0xd5}},
		},
		AFC2: &f, MC: &services.MCInfo{},
	}
	a := testApp()
	d := testDev(5, "8", phaseDone)
	d.raw, d.time = raw, testTime
	d.basic.DeviceName = "iPhone 8"
	a.show("8", d)
	if got := d.subtitle("zh-Hans"); got != "iPhone 8" {
		t.Errorf("subtitle %q: no separator without a capacity", got)
	}
	tt := shot(t, a, "8-report", false)
	texts := strings.Join(tt.Texts(), "\n")
	for _, w := range []string{"指纹（Touch ID）", "自检通过", "FFNZM42CJC6C"} {
		if !strings.Contains(texts, w) {
			t.Errorf("report lacks %q", w)
		}
	}
	if strings.Contains(texts, "面容 ID") {
		t.Error("report shows Face ID on a Touch ID model")
	}
	// The check box hides the identifiers in place.
	if err := tt.Click("隐藏序列号"); err != nil {
		t.Fatal(err)
	}
	texts = strings.Join(tt.Texts(), "\n")
	if strings.Contains(texts, "FFNZM42CJC6C") || !strings.Contains(texts, "FFN***C6C") {
		t.Errorf("serial not hidden in\n%s", texts)
	}
	saveShot(t, tt, "8-report-hidden")
}

var testTime = time.Date(2026, 11, 5, 12, 0, 0, 0, time.Local)

func shot(t *testing.T, a *App, name string, dark bool) *ui.Tester {
	return shotIn(t, a, name, dark, "zh-Hans")
}

func shotIn(t *testing.T, a *App, name string, dark bool, lang string) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.View, 1180, 780)
	tt.SetLocale(lang)
	tt.SetDark(dark)
	tt.SetScale(2)
	tt.Frame()
	checkReactive(t, tt)
	saveShot(t, tt, name)
	return tt
}

// checkReactive fails on the mistakes of the 1.0 model the tester sees:
// signals read once where they should be followed, effects that follow
// nothing, and signals written while the view is made.
func checkReactive(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("effects following nothing: %v", e)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("signals written while the view is made: %v", w)
	}
}

func saveShot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func testApp() *App {
	a := New()
	a.update = func(fn func()) { fn() }
	return a
}

func TestViews(t *testing.T) {
	a := testApp()
	tt := shot(t, a, "empty", false)
	if !tt.HasText("连接你的 iPhone") {
		t.Errorf("empty state texts %q", tt.Texts())
	}

	d := testDev(1, "00008110-001A2B3C4D5E6F70", phaseDone)
	d.raw, d.time = sampleRaw(), testTime
	d.basic.DeviceName = "Ada 的 iPhone"
	pair := testDev(2, "x2", phasePairing)
	pair.step = errorStep(lockdown.ErrPairingPending)
	pair.basic.ProductType = "iPhone17,1"
	a.show(d.dev.UDID, d, pair)
	tt = shot(t, a, "report", false)
	shot(t, a, "report-dark", true)
	if !tt.HasText("检测项") {
		t.Error("checks table missing")
	}
	a.selected.Set("x2")
	shot(t, a, "pairing", false)
}

func TestOverview(t *testing.T) {
	a := testApp()
	d := testDev(1, "u", phaseReady)
	d.info, d.infoTime = sampleRaw(), testTime
	a.show("u", d)
	a.detailsOpen.Set(true)
	tt := shot(t, a, "overview", false)
	texts := strings.Join(tt.Texts(), "\n")
	for _, w := range []string{"iPhone 13 Pro", "验机", "已激活", "激活锁", "已开启", "H4K2L9QXWT", "电池健康", "84%", "612 次", "100.00 GB", "156.00 GB（61%）", "设备详情", "硬件", "电池信息", "76%", "--"} {
		if !strings.Contains(texts, w) {
			t.Errorf("overview lacks %q in\n%s", w, texts)
		}
	}
	for _, w := range []string{"通过", "警告", "需要关注", "验机报告"} {
		if strings.Contains(texts, w) {
			t.Errorf("overview judges: %q", w)
		}
	}
	shot(t, a, "overview-dark", true)
	for _, lang := range []string{"en", "de"} {
		shotIn(t, a, "overview-"+lang, false, lang)
	}
	t.Setenv("USBMUXD_SOCKET_ADDRESS", "tcp://127.0.0.1:1")
	a.update = func(func()) {}
	a.detailsOpen.Set(false)
	tt = shot(t, a, "overview", false)
	if err := tt.Click("验机"); err != nil {
		t.Fatal(err)
	}
	if d.phase != phaseInspecting || d.info == nil {
		t.Errorf("phase %v, info %v after clicking Inspect", d.phase, d.info != nil)
	}
	if !tt.HasText("正在检测") {
		t.Errorf("no progress after clicking Inspect in %q", tt.Texts())
	}
}

func TestLanguagesInUI(t *testing.T) {
	a := testApp()
	d := testDev(3, "x", phaseDone)
	d.raw, d.time = iphoneXRaw(), testTime
	a.show("x", d)
	for lang, want := range map[string][]string{
		"en": {"Some items need attention", "Factory value", "Face ID self test", "Code 8, test it", "Battery health", "Export report", "Connected devices", "English"},
		"de": {"Einige Punkte erfordern Aufmerksamkeit", "Werkswert", "Face ID-Selbsttest", "Code 8, bitte testen", "Batteriezustand", "Bericht exportieren", "Verbundene Geräte", "Deutsch"},
	} {
		tt := shotIn(t, a, lang+"-report", false, lang)
		texts := strings.Join(tt.Texts(), "\n")
		for _, w := range want {
			if !strings.Contains(texts, w) {
				t.Errorf("%s: no %q in\n%s", lang, w, texts)
			}
		}
		for _, r := range strings.ReplaceAll(texts, "Lin的iPhone", "") {
			if r >= 0x4e00 && r <= 0x9fff {
				t.Errorf("%s report shows Chinese: %q", lang, string(r))
				break
			}
		}
		if d.report.Lang != lang {
			t.Errorf("report in %q, window in %q", d.report.Lang, lang)
		}
	}
	shotIn(t, a, "en-empty", false, "en")
	a.devices.Set(nil)
	shotIn(t, a, "de-empty", false, "de")
}

func TestLanguagePicker(t *testing.T) {
	a := testApp()
	var got string
	a.setLocale = func(tag string) { got = tag }
	tt := ui.NewTester(a.View, 1180, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("简体中文") {
		t.Fatalf("no language menu in %q", tt.Texts())
	}
	for _, label := range []string{"简体中文", "Deutsch"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if got != "de" {
		t.Errorf("chose %q, want de", got)
	}
	checkReactive(t, tt)
}

func TestHomeInspected(t *testing.T) {
	a := testApp()
	d := testDev(3, "x", phaseReady)
	d.raw, d.time = iphoneXRaw(), testTime
	a.show("x", d)
	tt := shot(t, a, "home-inspected", false)
	texts := strings.Join(tt.Texts(), "\n")
	for _, w := range []string{"存在需要注意的项目", "查看报告", "部件", "注意"} {
		if !strings.Contains(texts, w) {
			t.Errorf("home lacks %q in\n%s", w, texts)
		}
	}
	if err := tt.Click("查看报告"); err != nil {
		t.Fatal(err)
	}
	if d.phase != phaseDone || !tt.HasText("检测项") {
		t.Errorf("phase %v after View report, texts %q", d.phase, tt.Texts())
	}
	d.setPhase(phaseReady)
	a.detailsOpen.Set(true)
	tt = shot(t, a, "home-details", false)
	if !tt.HasText("关闭") || !tt.HasText("硬件") {
		t.Errorf("details modal texts %q", tt.Texts())
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if a.detailsOpen.Peek() || tt.HasText("硬件") {
		t.Error("Close left the details open")
	}
}

// TestLiveUpdates checks that the views follow what changes while the
// window is open: devices coming and going, their progress, and the language.
func TestLiveUpdates(t *testing.T) {
	a := testApp()
	tt := shot(t, a, "live-empty", false)
	if !tt.HasText("连接你的 iPhone") {
		t.Fatalf("empty state texts %q", tt.Texts())
	}

	d := testDev(7, "live", phaseConnecting)
	d.basic.DeviceName = "Ada 的 iPhone"
	d.step = stepOf(locales.Messages.StepConnecting)
	a.show("live", d)
	tt.Frame()
	if !tt.HasText("Ada 的 iPhone") || tt.HasText("连接你的 iPhone") {
		t.Fatalf("attached device not shown in %q", tt.Texts())
	}
	step := locales.In("zh-Hans").StepDeviceInfo()
	d.step = stepOf(locales.Messages.StepDeviceInfo)
	d.changed()
	tt.Frame()
	if !tt.HasText(step + "…") {
		t.Errorf("step %q not shown in %q", step, tt.Texts())
	}

	d.info, d.infoTime, d.phase = sampleRaw(), testTime, phaseReady
	d.changed()
	tt.Frame()
	if !tt.HasText("H4K2L9QXWT") {
		t.Errorf("overview not shown when ready in %q", tt.Texts())
	}

	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Connected devices") || !tt.HasText("Inspect") {
		t.Errorf("language change not shown in %q", tt.Texts())
	}

	a.devices.Set(nil)
	tt.Frame()
	if !tt.HasText("Connect an iPhone") {
		t.Errorf("detached device still shown in %q", tt.Texts())
	}
	checkReactive(t, tt)
}
