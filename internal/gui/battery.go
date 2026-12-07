package gui

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
)

func (a *App) batteryModal(o *inspect.Overview) {
	b := o.Battery
	if b == nil {
		return
	}
	m := locales.In(o.Lang)
	volts := func(mv int64) string {
		if mv <= 0 {
			return ""
		}
		return m.ValueVolts(float64(mv) / 1000)
	}
	dialog(a.batteryOpen, m.BatteryDetailsTitle(), m.ActionClose(), s.Of(s.Width(720), s.MaxWidth(720)), func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Width(310), s.Gap(12)).Children(func() {
				card().Style(s.Padding(16, 18), s.Gap(8)).Children(func() {
					batteryGlyph(b, 84)
					ui.Column().Style(s.Margin(8, 0, 0, 0)).Children(func() {
						chargeRows(m, b, true)
					})
				})
				card().Style(s.Grow(1), s.Padding(12, 18)).Children(func() {
					healthRows(o.Lang, b)
				})
			})
			card().Selectable().Style(s.Grow(1), s.MinWidth(0), s.Padding(10, 18)).Children(func() {
				made := ""
				if !b.Made.IsZero() {
					made = b.Made.Format("2006-01-02")
				}
				yes := func(v, ok bool) string {
					if !ok {
						return ""
					}
					if v {
						return m.ValueYes()
					}
					return m.ValueNo()
				}
				kvRow(m.FieldBatteryMaker(), b.Maker)
				kvRow(m.FieldManufactured(), made)
				kvRow(m.FieldBatterySerial(), b.Serial)
				kvRow(m.FieldDesignCapacity(), opt(b.HasDesign, m.ValueMAh, b.DesignCapacity))
				kvRow(m.FieldCurrentCapacity(), opt(b.HasCurrentMAh, m.ValueMAh, b.CurrentMAh))
				kvRow(m.FieldFullChargeCapacity(), opt(b.HasMax, m.ValueMAh, b.MaxCapacity))
				kvRow(m.FieldVoltage(), volts(b.VoltageMV))
				kvRow(m.FieldBootVoltage(), volts(b.BootVoltageMV))
				kvRow(m.StatCurrent(), opt(b.AmperageMA != 0, m.ValueMA, b.AmperageMA))
				kvRow(m.FieldAtWarnLevel(), yes(b.AtWarnLevel, b.HasWarnLevel))
				kvRow(m.FieldAtCriticalLevel(), yes(b.AtCriticalLevel, b.HasCriticalLevel))
				if b.ResistanceMetric > 0 {
					kvRow(m.FieldResistance(), strconv.FormatInt(b.ResistanceMetric, 10))
				}
				logDate := ""
				if !b.LogDate.IsZero() {
					logDate = b.LogDate.Format("2006-01-02")
				}
				kvRow(m.StatLogHealth(), opt(b.LogHealth > 0, m.ValuePercent, b.LogHealth))
				kvRow(m.StatLogCycles(), opt(b.HasLogCycles, m.ValueCycles, b.LogCycles))
				kvRow(m.StatLogDate(), logDate)
			})
		})
		muted(m.BatteryFootnote())
		if b.LogNote != "" {
			muted(m.BatteryLogNote(b.LogNote))
		}
	})
}

func kvRow(label, value string) {
	if value == "" {
		return
	}
	ui.Row().Style(s.Gap(12), s.Padding(6, 0)).Children(func() {
		muted(label).Style(s.FontSize(13), oneLine)
		ui.Spacer()
		ui.Text(value).Style(s.FontSize(13), s.TextAlign(s.End), oneLine)
	})
}

func opt(ok bool, say func(int) string, n int64) string {
	if !ok {
		return ""
	}
	return say(int(n))
}

func chargeRows(m locales.Messages, b *inspect.Battery, withTemp bool) {
	kvRow(m.StatCharging(), chargingText(m, b))
	kvRow(m.FieldChargeLevel(), opt(b.HasCurrentLevel, m.ValuePercent, b.CurrentPercent))
	if withTemp && b.HasTemperature {
		kvRow(m.StatTemperature(), m.ValueCelsius(b.TemperatureC))
	}
}

func healthRows(lang string, b *inspect.Battery) {
	m := locales.In(lang)
	h := b.Health()
	rating, st := b.Rating(lang)
	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			kvRow(m.CheckBatteryHealth(), opt(h > 0, m.ValuePercent, int64(math.Round(h))))
			kvRow(m.CheckCycles(), opt(b.HasCycleCount, m.ValueCycles, b.CycleCount))
			if rating != "" {
				ui.Row().Style(s.Gap(12), s.Padding(6, 0)).Children(func() {
					muted(m.FieldHealthRating()).Style(s.FontSize(13), oneLine)
					ui.Spacer()
					ui.Text(rating).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(statusColor(st)), oneLine)
				})
			}
		})
		if h > 0 {
			ring(h/100, statusColor(st), m.ValuePercent(int(math.Round(h))))
		}
	})
}

func chargingText(m locales.Messages, b *inspect.Battery) string {
	state := m.ChargingNot()
	switch {
	case b.IsCharging:
		state = m.ChargingNow()
	case b.ExternalPower:
		state = m.ChargingPluggedIn()
	}
	if w := chargeWatts(b); w > 0 {
		state = m.ChargingWatts(state, w)
	}
	return state
}

func chargeWatts(b *inspect.Battery) float64 {
	if !b.IsCharging {
		return 0
	}
	return max(float64(b.VoltageMV)*float64(b.AmperageMA)/1e6, 0)
}

func batteryGlyph(b *inspect.Battery, height float32) {
	c := ui.Current()
	level := -1.0
	if b.HasCurrentLevel {
		level = float64(b.CurrentPercent) / 100
	}
	ui.Box().Style(s.Height(height)).Draw(func(p *ui.Painter, r ui.Rect) {
		// The gradient mixes its colors, which palette colors cannot be: take the theme's.
		t := c.Theme()
		from, to := t.Accent, t.Success
		if level >= 0 && level <= 0.2 {
			from, to = t.Warning, t.Warning
		}
		nubW, nubH, gap := r.H/10.5, r.H*0.31, float32(3)
		radius := r.H / 6
		body := ui.Rect{X: r.X, Y: r.Y + 4, W: r.W - nubW - gap, H: r.H - 8}
		p.Fill(ui.Rect{X: body.X + body.W + gap, Y: r.Y + (r.H-nubH)/2, W: nubW, H: nubH}, s.Palette.Text.Alpha(0.18), 3)
		p.Fill(body, s.Palette.Text.Alpha(0.06), radius)
		p.Border(body, s.Palette.Text.Alpha(0.14), 1.5, radius)
		if level <= 0 {
			return
		}
		const pad = 5
		fill := ui.Rect{X: body.X + pad, Y: body.Y + pad, W: float32(math.Min(level, 1)) * (body.W - 2*pad), H: body.H - 2*pad}
		p.FillGradient(fill, ui.LinearGradient{From: from, To: to, Angle: 90, Oklab: true}, radius-pad)
		p.Fill(ui.Rect{X: fill.X, Y: fill.Y, W: fill.W, H: fill.H * 0.4}, s.Hex("#ffffff").Alpha(0.18), radius-pad)
	})
}
