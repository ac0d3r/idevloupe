package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
)

func (a *App) icloudRow(m locales.Messages, ic *inspect.ICloud) {
	on := ic != nil && ic.On()
	ui.Row().Style(s.Gap(12), s.Padding(8, 0)).Children(func() {
		ui.Text(m.ICloudLabel()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), oneLine)
		ui.Spacer()
		if on {
			ui.Text(m.ValueOn()).Style(s.FontSize(13), s.TextColor(s.Palette.Success), oneLine)
		} else {
			ui.Text(m.ValueOff()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), oneLine)
		}
		linkAction(m.ActionICloudDetails(), nil, on, func() { a.icloudOpen.Set(true) })
	})
}

func backupRows(m locales.Messages, ic *inspect.ICloud) {
	onOff(m, m.ICloudBackup(), ic.Backup, ic.HasBackup)
	if !ic.LastBackup.IsZero() {
		kvRow(m.ICloudLastBackup(), ic.LastBackup.Local().Format("2006-01-02 15:04"))
	}
}

func onOff(m locales.Messages, label string, on, known bool) {
	ui.Row().Style(s.Gap(12), s.Padding(6, 0)).Children(func() {
		muted(label).Style(s.FontSize(13), oneLine)
		ui.Spacer()
		switch {
		case !known:
			muted(m.ValueUnread()).Style(s.FontSize(13), oneLine)
		case on:
			ui.Text(m.ValueOn()).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Success), oneLine)
		default:
			muted(m.ValueOff()).Style(s.FontSize(13), oneLine)
		}
	})
}

func (a *App) icloudModal(o *inspect.Overview) {
	ic := o.ICloud
	if ic == nil {
		return
	}
	m := locales.In(o.Lang)
	dialog(a.icloudOpen, m.ICloudDetailsTitle(), m.ActionClose(), s.Of(s.Width(460), s.MaxWidth(460)), func() {
		card().Style(s.Padding(12, 18)).Children(func() {
			ui.Text(m.ICloudSyncTitle()).Style(s.FontSize(13), bold, s.Margin(0, 0, 4, 0))
			for _, sc := range ic.Classes {
				onOff(m, sc.Name, sc.On, sc.Known)
			}
			muted(m.ICloudSyncNote()).Style(s.Margin(4, 0, 0, 0))
		})
		card().Style(s.Padding(12, 18)).Children(func() {
			backupRows(m, ic)
		})
	})
}
