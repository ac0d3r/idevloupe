package gui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
)

func size(w, h float32) s.Attr { return s.Of(s.Width(w), s.Height(h)) }

var fill = s.Of(s.Width(s.Fill), s.Height(s.Fill))

func (a *App) overviewView(d *devState, lang string) {
	o := d.overviewIn(lang)
	ui.Column().Style(fill).Children(func() {
		a.homeBar(d, o)
		ui.Divider()
		ui.ScrollView().Style(s.Grow(1), s.Padding(20, 28, 28, 28)).Children(func() {
			ui.Row().Style(s.Gap(16), s.Align(s.Stretch)).Children(func() {
				a.infoCard(o)
				ui.Column().Style(s.Width(290), s.Gap(16)).Children(func() {
					a.batteryCard(o)
					a.storageCard(o)
					a.inspectCard(d, lang)
				})
			})
		})
		a.detailsModal(o)
		a.batteryModal(o)
		a.storageModal(o)
		a.icloudModal(o)
	})
}

func (a *App) homeBar(d *devState, o *inspect.Overview) {
	ui.Row().Style(s.Padding(14, 28)).Children(func() {
		ui.Text(d.title(o.Lang)).Style(s.FontSize(15), bold, oneLine)
	})
}

func joinDot(parts ...string) string {
	out := ""
	for _, p := range parts {
		switch {
		case p == "":
		case out == "":
			out = p
		default:
			out += " · " + p
		}
	}
	return out
}

func (a *App) infoCard(o *inspect.Overview) {
	m := locales.In(o.Lang)
	card().Style(s.Grow(1), s.MinWidth(0), s.Padding(8, 18, 16, 18)).Children(func() {
		ui.Column().Selectable().Children(func() {
			// The same rows for every device, "--" for what it lacks, so the card keeps its shape.
			for _, f := range o.Fields {
				ui.Row().Style(s.Gap(12), s.Padding(8, 0), s.Align(s.Start)).Children(func() {
					ui.Text(f.Label).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), oneLine)
					ui.Spacer()
					if f.Value == "" {
						muted("--").Style(s.FontSize(13), oneLine)
						return
					}
					v := ui.Text(f.Value).Style(s.FontSize(13), s.TextAlign(s.End), s.MinWidth(0))
					if col, ok := valueColor(m, f); ok {
						v.Style(s.TextColor(col))
					}
				})
				if f.Label == m.CheckFindMy() {
					a.statusRows(m, o)
				}
			}
		})
		ui.Spacer()
		ui.Row().Style(s.Gap(8), s.Margin(8, 0, 0, 0)).Children(func() {
			ui.Spacer()
			ui.Button(m.ActionDetails()).OnClick(func() { a.detailsOpen.Set(true) })
		})
	})
}

func (a *App) statusRows(m locales.Messages, o *inspect.Overview) {
	a.icloudRow(m, o.ICloud)
	a.warrantyRow(m, o.Summary.Serial)
}

// Warranty status is only on Apple's captcha-protected page: copy the serial
// for the person to paste there.
func (a *App) warrantyRow(m locales.Messages, serial string) {
	c := ui.Current()
	ui.Row().Style(s.Gap(12), s.Padding(8, 0)).Children(func() {
		ui.Text(m.FieldWarranty()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), oneLine)
		ui.Spacer()
		linkAction(m.ActionCheckWarranty(), icExternal, serial != "", func() {
			c.WriteClipboard(serial)
			c.OpenURL(warrantyURL)
			c.Toast(m.ToastWarrantySerialCopied())
		})
	})
}

var (
	linkOff = s.Of(s.Gap(3), s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
	linkOn  = s.Of(s.Gap(3), s.TextColor(s.Palette.Accent), s.Cursor(s.CursorPointer),
		s.Hover(s.TextColor(s.Palette.Accent.Alpha(0.75))))
)

func linkAction(label string, icon *ui.SVG, enabled bool, onClick func()) {
	st := linkOff
	if enabled {
		st = linkOn
	}
	ui.Row().Label(label).Disabled(!enabled).DimDisabled(false).Style(st).OnClick(onClick).Children(func() {
		ui.Text(label).Style(s.FontSize(13), oneLine)
		if icon != nil {
			ui.Icon(icon).Style(size(12, 12))
		}
	})
}

func valueColor(m locales.Messages, f inspect.Field) (s.Color, bool) {
	if f.Label == m.CheckFindMy() && f.Value == m.FindMyOn() {
		return s.Palette.Warning, true
	}
	switch f.Value {
	case m.ValueOn():
		return s.Palette.Success, true
	case m.ActivationActivated():
		return s.Palette.Accent, true
	case m.ValueOff():
		return s.Palette.TextMuted, true
	}
	return s.Color{}, false
}

const warrantyURL = "https://checkcoverage.apple.com/"

func ring(frac float64, col s.Color, label string) {
	const side, width = 64, 6
	ui.Box().Style(size(side, side), centerBoth).Label(label).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-width/2-1
		var track ui.Path
		track.Circle(cx, cy, rad)
		p.StrokePath(&track, width, s.Palette.Text.Alpha(0.08))
		if frac <= 0 {
			return
		}
		k := rad * 0.5522847498
		var arc ui.Path
		arc.MoveTo(cx, cy-rad).
			CubeTo(cx+k, cy-rad, cx+rad, cy-k, cx+rad, cy).
			CubeTo(cx+rad, cy+k, cx+k, cy+rad, cx, cy+rad).
			CubeTo(cx-k, cy+rad, cx-rad, cy+k, cx-rad, cy).
			CubeTo(cx-rad, cy-k, cx-k, cy-rad, cx, cy-rad).
			Trim(0, float32(min(frac, 1)))
		p.StrokePath(&arc, width, col)
	}).Children(func() {
		ui.Text(label).Style(s.FontSize(13), bold)
	})
}

func (a *App) batteryCard(o *inspect.Overview) {
	m := locales.In(o.Lang)
	b := o.Battery
	card().Style(s.Padding(14, 16), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Text(m.BatteryCardTitle()).Style(s.FontSize(13), bold, oneLine)
			if b != nil && b.HasCurrentLevel {
				levelBadge(m, b)
				if w := chargeWatts(b); w > 0 {
					muted(m.ValueWatts(w)).Style(oneLine)
				}
			}
			ui.Spacer()
			if b != nil {
				ui.Button(m.ActionBatteryDetails()).OnClick(func() { a.batteryOpen.Set(true) })
			}
		})
		if b == nil {
			muted(m.BatteryUnread())
			return
		}
		ui.Column().Children(func() {
			h := b.Health()
			iconRow(icHeart, m.CheckBatteryHealth(), opt(h > 0, m.ValuePercent, int64(math.Round(h))))
			iconRow(icCycle, m.CheckCycles(), opt(b.HasCycleCount, m.ValueCycles, b.CycleCount))
			if h <= 0 && !b.HasCycleCount {
				muted(m.BatteryCardNoHealth())
			}
		})
	})
}

func iconRow(icon *ui.SVG, label, value string) {
	if value == "" {
		return
	}
	ui.Row().Style(s.Gap(8), s.Padding(6, 0)).Children(func() {
		ui.Icon(icon).Style(size(15, 15), s.TextColor(s.Palette.TextMuted))
		muted(label).Style(s.FontSize(13), oneLine)
		ui.Spacer()
		ui.Text(value).Style(s.FontSize(13), s.TextAlign(s.End), oneLine)
	})
}

func levelBadge(m locales.Messages, b *inspect.Battery) {
	col := s.Palette.Success
	if b.CurrentPercent <= 20 {
		col = s.Palette.Warning
	}
	white := s.Hex("#ffffff")
	ui.Row().Style(s.Gap(2), s.Padding(1, 6), s.Radius(4), s.Background(col), s.TextColor(white)).Children(func() {
		if b.IsCharging {
			ui.Icon(icBolt).Style(size(11, 11))
		}
		ui.Text(m.ValuePercent(int(b.CurrentPercent))).Style(s.FontSize(12), bold, oneLine)
	})
}

func (a *App) storageCard(o *inspect.Overview) {
	m := locales.In(o.Lang)
	total, free := o.StorageTotal, o.StorageFree
	if total <= 0 {
		return
	}
	card().Style(s.Padding(14, 16), s.Gap(6)).Children(func() {
		ui.Row().Children(func() {
			ui.Text(joinDot(m.CheckStorage(), o.Summary.Capacity)).Style(s.FontSize(13), bold, oneLine)
			ui.Spacer()
			if o.Storage != nil {
				ui.Button(m.ActionStorageDetails()).OnClick(func() { a.storageOpen.Set(true) })
			}
		})
		if free <= 0 || free > total {
			return
		}
		used := float64(total-free) / float64(total)
		ui.Box().Style(s.Height(6), s.Margin(6, 0, 2, 0)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, s.Palette.Text.Alpha(0.08), 3)
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: float32(used) * r.W, H: r.H}, s.Palette.Accent, 3)
		})
		ui.Row().Style(s.Padding(4, 0)).Children(func() {
			storageAmount(m.StorageUsed(), m.ValueWithPercent(bytesText(m, total-free), int(math.Round(used*100))), s.Palette.Accent)
			ui.Spacer()
			storageAmount(m.StorageFree(), bytesText(m, free), s.Palette.Text.Alpha(0.18))
		})
	})
}

func storageAmount(label, value string, col s.Color) {
	ui.Row().Style(s.Gap(6)).Tooltip(label).Label(label).Children(func() {
		ui.Box().Style(size(8, 8), s.Radius(4), s.Background(col))
		ui.Text(value).Style(s.FontSize(13), oneLine)
	})
}

func (a *App) inspectCard(d *devState, lang string) {
	m := locales.In(lang)
	r := d.reportIn(lang)
	card().Style(s.Grow(1), s.Padding(14, 16), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Icon(icLoupe).Style(s.TextColor(s.Palette.Accent))
			ui.Text(m.InspectCardTitle()).Style(s.FontSize(13), bold)
			if r != nil {
				ui.Spacer()
				verdict, st := r.Verdict()
				ui.Text(verdict).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(statusColor(st)), oneLine)
			}
		})
		statuses := map[string]inspect.Status{}
		if r != nil {
			for _, cs := range r.CategoryStatuses() {
				statuses[cs.Name] = cs.Status
			}
		}
		ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.GapX(20), s.GapY(2)).Children(func() {
			for _, name := range inspect.Categories(lang) {
				ui.Row().Style(s.Padding(5, 0), s.Gap(6)).Children(func() {
					ui.Text(name).Style(s.FontSize(13), oneLine)
					ui.Spacer()
					if r == nil {
						muted("--").Style(s.FontSize(13))
						return
					}
					st := statuses[name]
					ui.Icon(statusIcon(st)).Style(size(15, 15), s.TextColor(statusColor(st))).Tooltip(st.Label(lang)).Label(st.Label(lang))
				})
			}
		})
		ui.Spacer()
		if r == nil {
			ui.PrimaryButton("").Tooltip(m.OverviewHint()).OnClick(func() { a.inspectDevice(d) }).Children(func() {
				ui.Icon(icLoupe)
				ui.Text(m.ActionInspect()).Style(oneLine)
			})
			return
		}
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.PrimaryButton(m.ActionViewReport()).Style(s.Grow(1)).OnClick(func() { d.setPhase(phaseDone) })
			ui.Button("").Tooltip(m.ActionInspectAgain()).Label(m.ActionInspectAgain()).OnClick(func() { a.inspectDevice(d) }).
				Children(func() { ui.Icon(icRefresh) })
		})
	})
}

// dialog is a dialog with a title and a Close button.
func dialog(open *ui.Signal[bool], title, closeLabel string, panelStyle s.Attr, fn func()) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Gap(12), panelStyle)
		ui.Row().Children(func() {
			ui.Text(title).Style(s.FontSize(15), bold)
			ui.Spacer()
			ui.Button(closeLabel).OnClick(func() { open.Set(false) })
		})
		fn()
	})
}

func (a *App) detailsModal(o *inspect.Overview) {
	c := ui.Current()
	m := locales.In(o.Lang)
	win := c.Size()
	const inset = 80
	width := func() float32 { return min(win.Get().Width-inset, 1280) }
	panel := s.Of(s.Width(width), s.MaxWidth(width), s.MaxHeight(func() float32 { return win.Get().Height - inset }))
	dialog(a.detailsOpen, m.ActionDetails(), m.ActionClose(), panel, func() {
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			sectionsGrid(o.Sections, func() s.TrackList {
				if width() < 1000 {
					return s.Repeat(2, s.Fr(1))
				}
				return s.Repeat(3, s.Fr(1))
			})
		})
	})
}
