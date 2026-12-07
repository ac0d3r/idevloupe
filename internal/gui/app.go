package gui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
	"github.com/ac0d3r/idevloupe/pkg/device"
	"github.com/ac0d3r/idevloupe/pkg/lockdown"
	"github.com/ac0d3r/idevloupe/pkg/usbmux"
)

type phase int

const (
	phaseConnecting phase = iota
	phasePairing
	phaseReady
	phaseInspecting
	phaseDone
	phaseError
)

// Only the main thread touches devState; workers change it through App.update.
// Whoever changes a field calls changed, which wakes the views showing it.
type devState struct {
	dev      usbmux.Device
	basic    device.Basic
	phase    phase
	step     func(lang string) string
	err      error
	info     *inspect.RawData
	infoTime time.Time
	overview *inspect.Overview
	raw      *inspect.RawData
	time     time.Time
	report   *inspect.Report
	cancel   context.CancelFunc

	rev *ui.Signal[int]
}

func newDevState(dev usbmux.Device) *devState {
	return &devState{dev: dev, rev: ui.NewSignal(0)}
}

func (d *devState) changed() { d.rev.Update(func(n int) int { return n + 1 }) }

// track makes the binding calling it follow d's changes.
func (d *devState) track() { d.rev.Get() }

func stepOf(msg func(locales.Messages) string) func(string) string {
	return func(lang string) string { return msg(locales.In(lang)) }
}

func errorStep(err error) func(string) string {
	return func(lang string) string { return inspect.ErrorText(lang, err) }
}

func (d *devState) reportIn(lang string) *inspect.Report {
	if d.raw == nil {
		return d.report
	}
	if d.report == nil || d.report.Lang != lang {
		d.report = inspect.Analyze(d.raw, d.time, lang)
		if d.report.Summary.DeviceName != "" {
			d.basic.DeviceName = d.report.Summary.DeviceName
		}
	}
	return d.report
}

func (d *devState) overviewIn(lang string) *inspect.Overview {
	raw, at := d.info, d.infoTime
	if d.raw != nil {
		raw, at = d.raw, d.time
	}
	if raw == nil {
		return nil
	}
	if d.overview == nil || d.overview.Lang != lang {
		d.overview = inspect.Describe(raw, at, lang)
		if d.overview.Summary.DeviceName != "" {
			d.basic.DeviceName = d.overview.Summary.DeviceName
		}
	}
	return d.overview
}

func (d *devState) title(lang string) string {
	// The overview and the report carry the name the device reports.
	d.overviewIn(lang)
	d.reportIn(lang)
	if d.basic.DeviceName != "" {
		return d.basic.DeviceName
	}
	return locales.In(lang).DeviceFallbackName()
}

func (d *devState) subtitle(lang string) string {
	if o := d.overviewIn(lang); o != nil {
		var parts []string
		for _, p := range []string{o.Summary.Marketing, o.Summary.Capacity} {
			if p != "" {
				parts = append(parts, p)
			}
		}
		return strings.Join(parts, " · ")
	}
	if m, ok := inspect.LookupModel(d.basic.ProductType, lang); ok {
		return m.Name
	}
	return d.basic.ProductType
}

type App struct {
	win *mygo.Window

	// update runs fn on the main thread.
	update func(fn func())

	devices  *ui.Signal[[]*devState]
	selected *ui.Signal[string] // UDID
	muxErr   *ui.Signal[error]

	hideIDs     *ui.Signal[bool]
	detailsOpen *ui.Signal[bool]
	batteryOpen *ui.Signal[bool]
	storageOpen *ui.Signal[bool]
	icloudOpen  *ui.Signal[bool]

	setLocale func(tag string)
}

func New() *App {
	a := &App{
		devices:     ui.NewSignalFunc[[]*devState](nil, nil),
		selected:    ui.NewSignal(""),
		muxErr:      ui.NewSignalFunc[error](nil, nil),
		hideIDs:     ui.NewSignal(false),
		detailsOpen: ui.NewSignal(false),
		batteryOpen: ui.NewSignal(false),
		storageOpen: ui.NewSignal(false),
		icloudOpen:  ui.NewSignal(false),
		setLocale:   mygo.App.SetLocale,
	}
	a.update = func(fn func()) {
		if a.win != nil {
			a.win.Update(fn)
		} else {
			fn()
		}
	}
	return a
}

func Run() error {
	a := New()
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     windowTitle(mygo.App.Locale()),
			Width:     1180,
			Height:    780,
			MinWidth:  940,
			MinHeight: 620,
			StateKey:  "main",
			Content:   ui.View(a.View),
		})
		mygo.App.OnLocaleChanged(func(lang string) { a.win.SetTitle(windowTitle(lang)) })
		go a.watch()
	})
	return mygo.App.Run()
}

func windowTitle(lang string) string {
	return "iDevLoupe · " + locales.In(lang).AppTagline()
}

func (a *App) find(udid string) *devState {
	for _, d := range a.devices.Peek() {
		if d.dev.UDID == udid {
			return d
		}
	}
	return nil
}

// current is the device the main pane shows. Called in a binding, it follows
// the list of devices and the selection.
func (a *App) current() *devState {
	devs := a.devices.Get()
	if d := a.find(a.selected.Get()); d != nil {
		return d
	}
	if len(devs) > 0 {
		return devs[0]
	}
	return nil
}

func (a *App) watch() {
	for {
		events, err := usbmux.Listen(context.Background())
		if err != nil {
			a.update(func() { a.muxErr.Set(err) })
			time.Sleep(3 * time.Second)
			continue
		}
		a.update(func() { a.muxErr.Set(nil) })
		for ev := range events {
			a.update(func() { a.handle(ev) })
		}
		// The listener ended: usbmuxd restarted. The new listener reports the devices
		// still attached.
		a.update(func() {
			for _, d := range a.devices.Peek() {
				if d.cancel != nil {
					d.cancel()
				}
			}
			a.devices.Set(nil)
		})
		time.Sleep(time.Second)
	}
}

func (a *App) handle(ev usbmux.Event) {
	devs := a.devices.Peek()
	if !ev.Attached {
		for i, d := range devs {
			if d.dev.DeviceID == ev.Device.DeviceID {
				if d.cancel != nil {
					d.cancel()
				}
				a.devices.Set(slices.Concat(devs[:i], devs[i+1:]))
				return
			}
		}
		return
	}
	if existing := a.find(ev.Device.UDID); existing != nil {
		// Prefer USB over a Wi-Fi entry of the same device.
		if existing.dev.ConnectionType != "USB" && ev.Device.ConnectionType == "USB" {
			existing.dev = ev.Device
			existing.changed()
		}
		return
	}
	d := newDevState(ev.Device)
	a.devices.Set(append(slices.Clip(devs), d))
	if a.selected.Peek() == "" {
		a.selected.Set(d.dev.UDID)
	}
	a.start(d)
}

func (a *App) start(d *devState) {
	d.info, d.overview, d.raw, d.report = nil, nil, nil, nil
	d.phase, d.step, d.err = phaseConnecting, stepOf(locales.Messages.StepConnecting), nil
	d.changed()
	ctx, set := a.run(d)
	go a.connect(ctx, set, d, d.dev)
}

func (a *App) inspectDevice(d *devState) {
	d.phase, d.step, d.err = phaseInspecting, stepOf(locales.Messages.StepInspecting), nil
	d.changed()
	_, set := a.run(d)
	go a.inspect(set, d, d.dev)
}

func (d *devState) setPhase(p phase) {
	d.phase = p
	d.changed()
}

func (a *App) run(d *devState) (context.Context, func(fn func())) {
	if d.cancel != nil {
		d.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	return ctx, func(fn func()) {
		if ctx.Err() != nil {
			return
		}
		a.update(func() {
			if ctx.Err() == nil {
				fn()
				d.changed()
			}
		})
	}
}

// connect runs on its own goroutine: it must not read d, which the main
// thread owns, and changes it through set.
func (a *App) connect(ctx context.Context, set func(func()), d *devState, dev usbmux.Device) {
	fail := func(err error) {
		set(func() { d.phase, d.err = phaseError, err })
	}

	if b, err := device.ReadBasic(dev); err == nil {
		set(func() { d.basic = b })
	}

	var l *lockdown.Client
	for {
		var err error
		l, err = device.Open(dev)
		if err == nil {
			break
		}
		if !errors.Is(err, device.ErrNotTrusted) {
			fail(err)
			return
		}
		set(func() { d.phase, d.step = phasePairing, errorStep(lockdown.ErrPairingPending) })
		var pairing lockdown.Pairing
		for {
			err = device.Pair(dev, &pairing)
			if err == nil {
				break
			}
			switch {
			case errors.Is(err, lockdown.ErrPairingPending), errors.Is(err, lockdown.ErrPasswordLocked):
				// err changes on the next turn: the main thread gets this one.
				step := errorStep(err)
				set(func() { d.step = step })
			default:
				fail(err)
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(1500 * time.Millisecond):
			}
		}
	}

	set(func() { d.phase, d.step = phaseConnecting, stepOf(locales.Messages.StepDeviceInfo) })
	info, err := inspect.CollectInfo(inspect.Reuse(l, func() (*lockdown.Client, error) { return device.Open(dev) }))
	if err != nil {
		fail(err)
		return
	}
	now := time.Now()
	set(func() {
		d.info, d.infoTime, d.overview = info, now, nil
		d.phase = phaseReady
	})
}

func (a *App) inspect(set func(func()), d *devState, dev usbmux.Device) {
	l, err := device.Open(dev)
	if err != nil {
		set(func() { d.phase, d.err = phaseError, err })
		return
	}
	raw, err := inspect.Collect(inspect.Reuse(l, func() (*lockdown.Client, error) { return device.Open(dev) }), func(step inspect.Step) {
		set(func() { d.step = func(lang string) string { return step.Text(lang, "") } })
	})
	if err != nil {
		set(func() { d.phase, d.err = phaseError, err })
		return
	}
	now := time.Now()
	set(func() {
		d.raw, d.time, d.report, d.overview = raw, now, nil, nil
		d.phase = phaseDone
	})
}

// copyReport and exportReport run in handlers, where ui.Current is the window's.
func (a *App) copyReport(r *inspect.Report) {
	c := ui.Current()
	m := locales.In(r.Lang)
	if err := mygo.Clipboard.Write(transfer.TextData(r.Text())); err != nil {
		c.Toast(m.ToastCopyFailed(err.Error()))
		return
	}
	c.Toast(m.ToastCopied())
}

var exporting sync.Mutex

func (a *App) exportReport(r *inspect.Report) {
	c := ui.Current()
	go func() {
		if !exporting.TryLock() {
			return
		}
		defer exporting.Unlock()
		m := locales.In(r.Lang)
		name := m.ExportFileName()
		if r.Summary.Serial != "" {
			name += "-" + r.Summary.Serial
		}
		name += "-" + r.Time.Format("20060102-1504") + ".txt"
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.win,
			Title:       m.ExportTitle(),
			DefaultPath: name,
			Filters: []mygo.FileFilter{
				{Name: m.ExportFilterText(), Extensions: []string{"txt"}},
				{Name: m.ExportFilterJSON(), Extensions: []string{"json"}},
			},
		})
		if err != nil || path == "" {
			return
		}
		var data []byte
		if strings.EqualFold(filepath.Ext(path), ".json") {
			data, err = r.JSON()
		} else {
			data = []byte(r.Text())
		}
		if err == nil {
			err = os.WriteFile(path, data, 0o644)
		}
		msg := m.ToastExported(path)
		if err != nil {
			msg = m.ToastExportFailed(err.Error())
		}
		c.Post(func() { c.Toast(msg) })
	}()
}
