package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
)

type usage struct {
	label string
	bytes int64
	color s.Color
}

func (a *App) storageModal(o *inspect.Overview) {
	st := o.Storage
	if st == nil {
		return
	}
	m := locales.In(o.Lang)
	parts := []usage{
		{m.StorageSystem(), st.System, s.Hex("#8e8e93")},
		{m.StorageApps(), st.Apps, s.Palette.Accent},
		{m.StoragePhotos(), st.Photos, s.Hex("#ff9f0a")},
		{m.StorageOther(), st.Other(), s.Hex("#af52de")},
	}
	if !st.HasApps {
		parts = append(parts[:1], parts[2:]...)
	}
	free := usage{m.StorageFree(), st.Free, s.Palette.Text.Alpha(0.1)}
	dialog(a.storageOpen, joinDot(m.StorageDetailsTitle(), o.Summary.Capacity), m.ActionClose(), s.Of(s.Width(760), s.MaxWidth(760), s.Gap(14)), func() {
		if st.Total > 0 {
			card().Style(s.Padding(18, 20), s.Gap(14)).Children(func() {
				storageBar(st.Total, parts)
				ui.Row().Style(s.Gap(28), s.Wrap(true)).Children(func() {
					for _, p := range append(parts, free) {
						legendItem(m, p)
					}
				})
				if !st.HasApps {
					muted(m.StorageAppsAfterInspect())
				}
			})
		}
		ui.Row().Style(s.Gap(12), s.Align(s.Stretch)).Children(func() {
			fieldsCard(m.StorageInfoTitle(), st.Info, false)
			fieldsCard(m.StorageLimitsTitle(), st.Limits, true)
		})
	})
}

func storageBar(total int64, parts []usage) {
	ui.Box().Style(s.Height(22)).Draw(func(p *ui.Painter, r ui.Rect) {
		const radius = 11
		p.Fill(r, s.Palette.Text.Alpha(0.08), radius)
		p.Clip(r, radius, func() {
			x := r.X
			for _, u := range parts {
				w := float32(float64(u.bytes) / float64(total) * float64(r.W))
				if w <= 0 {
					continue
				}
				w = max(w, 2)
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, u.color, 0)
				x += w
			}
		})
	})
}

func legendItem(m locales.Messages, u usage) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
			ui.Box().Style(size(8, 8), s.Radius(4), s.Background(u.color))
			muted(u.label).Style(oneLine)
		})
		ui.Text(bytesText(m, u.bytes)).Style(s.FontSize(13), s.Margin(0, 0, 0, 14), oneLine)
	})
}

func bytesText(m locales.Messages, n int64) string {
	if n < 1e9 {
		return m.ValueMB(float64(n) / 1e6)
	}
	return m.ValueGB(float64(n) / 1e9)
}

func fieldsCard(title string, fields []inspect.Field, mono bool) {
	if len(fields) == 0 {
		return
	}
	card().Selectable().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(12, 18)).Children(func() {
		ui.Text(title).Style(s.FontSize(13), bold, s.Margin(0, 0, 4, 0))
		for _, f := range fields {
			ui.Row().Style(s.Gap(12), s.Padding(5, 0)).Children(func() {
				muted(f.Label).Style(s.FontSize(13), oneLine)
				ui.Spacer()
				v := ui.Text(f.Value).Style(s.FontSize(13), s.TextAlign(s.End), oneLine)
				if mono {
					v.Style(s.Font(monoFont))
				}
			})
		}
	})
}
