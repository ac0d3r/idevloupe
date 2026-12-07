package gui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
)

const (
	itemColumn   = 140
	resultColumn = 84
)

// masker gives a text that hides the device's identifiers while the
// person asks it to: a function, which the text follows.
type masker func(string) func() string

func (a *App) reportView(d *devState, lang string) {
	r := d.reportIn(lang)
	m := locales.In(r.Lang)
	mask := a.maskerFor(r)
	ui.Column().Style(fill).Children(func() {
		a.reportBar(d, r)
		ui.Divider()
		ui.ScrollView().Style(s.Grow(1), s.Padding(20, 28, 28, 28)).Children(func() {
			ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
				ui.Column().Style(s.Width(220), s.Gap(16)).Children(func() {
					verdictCard(r)
					reportFacts(r, mask)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(16)).Children(func() {
					reportBanner(r)
					checksTable(r, mask)
					manualCard(m, r.Manual)
					errorsCard(m, r.Errors)
				})
			})
		})
	})
}

func (a *App) reportBar(d *devState, r *inspect.Report) {
	m := locales.In(r.Lang)
	ui.Row().Style(s.Padding(12, 28), s.Gap(8)).Children(func() {
		ui.Button("").Tooltip(m.ActionOverview()).Label(m.ActionOverview()).OnClick(func() { d.setPhase(phaseReady) }).
			Children(func() { ui.Icon(icPhone) })
		ui.Text(joinDot(r.Summary.Marketing, r.Summary.Capacity)).Style(s.FontSize(15), bold, oneLine, s.Margin(0, 0, 0, 4))
		ui.Spacer()
		ui.Checkbox(a.hideIDs, m.ActionHideIdentifiers())
		ui.Button("").Tooltip(m.ActionInspectAgain()).OnClick(func() { a.inspectDevice(d) }).Children(func() {
			ui.Icon(icRefresh)
			ui.Text(m.ActionInspectAgain()).Style(oneLine)
		})
		ui.Button("").OnClick(func() { a.copyReport(r) }).Children(func() {
			ui.Icon(icCopy)
			ui.Text(m.ActionCopy()).Style(oneLine)
		})
		ui.PrimaryButton("").OnClick(func() { a.exportReport(r) }).Children(func() {
			ui.Icon(icSave)
			ui.Text(m.ActionExport()).Style(oneLine)
		})
	})
}

func (a *App) maskerFor(r *inspect.Report) masker {
	var pairs []string
	for _, id := range r.Identifiers() {
		pairs = append(pairs, id, maskID(id))
	}
	rep := strings.NewReplacer(pairs...)
	return func(v string) func() string {
		return func() string {
			if a.hideIDs.Get() {
				return rep.Replace(v)
			}
			return v
		}
	}
}

// Keeps enough to tell IDs apart: a network address but its fourth octet,
// else the first and last three characters.
func maskID(id string) string {
	if parts := strings.Split(id, ":"); len(parts) == 6 {
		parts[3] = "**"
		return strings.Join(parts, ":")
	}
	if len(id) <= 6 {
		return strings.Repeat("*", len(id))
	}
	return id[:3] + "***" + id[len(id)-3:]
}

func verdictCard(r *inspect.Report) {
	m := locales.In(r.Lang)
	verdict, vst := r.Verdict()
	col := statusColor(vst)
	cnt := r.Counts()
	card().Style(s.Padding(16, 18), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(12)).Children(func() {
			circle(40, col).Children(func() {
				ui.Icon(statusIcon(vst)).Style(s.FontSize(22), s.TextColor(s.Hex("#ffffff")))
			})
			ui.Text(verdict).Style(s.FontSize(14), bold, s.TextColor(col), s.Grow(1), s.MinWidth(0))
		})
		ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
			for _, p := range []struct {
				n  int
				st inspect.Status
			}{{cnt.Pass, inspect.Pass}, {cnt.Info, inspect.Info}, {cnt.Warn, inspect.Warn}, {cnt.Fail, inspect.Fail}, {cnt.Unknown, inspect.Unknown}} {
				if p.n == 0 && p.st != inspect.Pass {
					continue
				}
				ui.Text(m.StatusCount(p.st.Label(r.Lang), p.n)).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(statusColor(p.st)), oneLine)
			}
		})
	})
}

func reportFacts(r *inspect.Report, mask masker) {
	m := locales.In(r.Lang)
	value := func(title string) string {
		for _, ch := range r.Checks {
			if ch.Title == title {
				return ch.Value
			}
		}
		return ""
	}
	facts := []inspect.Field{
		{Label: m.FieldModelIdentifier(), Value: r.Summary.ProductType},
		{Label: m.FieldIOSVersion(), Value: r.Summary.IOS},
		{Label: m.CheckSerial(), Value: r.Summary.Serial},
		{Label: m.CheckRegion(), Value: r.Summary.Region},
		{Label: m.CheckActivation(), Value: value(m.CheckActivation())},
		{Label: m.CheckFindMy(), Value: value(m.CheckFindMy())},
		{Label: m.CheckJailbreak(), Value: value(m.CheckJailbreak())},
		{Label: m.CheckBatteryHealth(), Value: value(m.CheckBatteryHealth())},
		{Label: m.CheckCycles(), Value: value(m.CheckCycles())},
	}
	card().Selectable().Style(s.Padding(14, 18), s.Gap(4)).Children(func() {
		ui.Text(m.ReportFactsTitle()).Style(s.FontSize(13), bold, s.Margin(0, 0, 4, 0))
		for _, f := range facts {
			ui.Row().Style(s.Gap(10), s.Padding(4, 0), s.Align(s.Start)).Children(func() {
				ui.Text(f.Label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(76))
				if f.Value == "" {
					muted("--")
					return
				}
				ui.Text(mask(f.Value)).Style(s.FontSize(12), s.Grow(1), s.MinWidth(0))
			})
		}
	})
}

func reportBanner(r *inspect.Report) {
	m := locales.In(r.Lang)
	verdict, vst := r.Verdict()
	col := statusColor(vst)
	const shown = 3
	issues := r.Issues()
	ui.Row().Style(s.Padding(10, 14), s.Gap(10), s.Radius(8), s.Background(col.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(col.Alpha(0.3))).Children(func() {
		ui.Icon(statusIcon(vst)).Style(s.TextColor(col))
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Wrap(true)).Children(func() {
			if len(issues) == 0 {
				ui.Text(verdict).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(col))
				return
			}
			for i, is := range issues[:min(len(issues), shown)] {
				if i > 0 {
					muted("·").Style(s.FontSize(13))
				}
				ui.Text(is.Headline()).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(statusColor(is.Status)))
			}
			if more := len(issues) - shown; more > 0 {
				muted(m.IssuesTotal(len(issues))).Style(s.FontSize(13))
			}
		})
		if !r.Time.IsZero() {
			muted(r.Time.Local().Format("2006-01-02 15:04:05")).Style(oneLine)
		}
	})
}

func checksTable(r *inspect.Report, mask masker) {
	m := locales.In(r.Lang)
	var cats []string
	by := map[string][]inspect.Check{}
	for _, ch := range r.Checks {
		if _, ok := by[ch.Category]; !ok {
			cats = append(cats, ch.Category)
		}
		by[ch.Category] = append(by[ch.Category], ch)
	}
	card().Style(s.Padding(8, 12, 12, 12)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Padding(10, 12)).Children(func() {
			head := func(label string, width s.Attr) {
				ui.Text(label).Style(s.FontSize(12), bold, oneLine, width)
			}
			head(m.ReportColumnItem(), s.Width(itemColumn))
			head(m.ReportColumnFactory(), shareColumn)
			head(m.ReportColumnRead(), shareColumn)
			head(m.ReportColumnResult(), s.Width(resultColumn))
		})
		ui.Column().Selectable().Children(func() {
			for _, cat := range cats {
				ui.Text(cat).Style(s.FontSize(12), bold, s.TextColor(s.Palette.TextMuted), s.Padding(12, 12, 4, 12))
				for i, ch := range by[cat] {
					checkLine(r.Lang, ch, i%2 == 0, mask)
				}
			}
		})
	})
}

// shareColumn is a column of the checks table sharing the room left equally.
var shareColumn = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))

func checkLine(lang string, ch inspect.Check, striped bool, mask masker) {
	m := locales.In(lang)
	row := ui.Column().Style(s.Padding(8, 12), s.Gap(4), s.Radius(6))
	if striped {
		row.Style(s.Background(s.Palette.Text.Alpha(0.03)))
	}
	if ch.Status == inspect.Pass && ch.Detail != "" {
		row.Tooltip(mask(ch.Detail))
	}
	row.Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Text(ch.Name()).Style(s.FontSize(13), s.Width(itemColumn))
			if ch.Factory.Value != "" || ch.Read.Value != "" {
				readingCell(ch.Factory, mask)
				readingCell(ch.Read, mask)
			} else {
				ui.Box().Style(shareColumn)
				ui.Box().Style(shareColumn).Children(func() {
					if ch.Value == "" {
						muted(m.ValueNotRead()).Style(s.FontSize(13))
						return
					}
					ui.Text(mask(ch.Value)).Style(s.FontSize(13))
				})
			}
			resultCell(lang, ch.Status)
		})
		if ch.Status != inspect.Pass && ch.Detail != "" {
			muted(mask(ch.Detail)).Style(s.Margin(0, resultColumn+12, 0, itemColumn+12))
		}
	})
}

func readingCell(rd inspect.Reading, mask masker) {
	ui.Column().Style(shareColumn, s.Gap(2)).Children(func() {
		if rd.Value == "" {
			muted("--").Style(s.FontSize(13))
			return
		}
		ui.Text(mask(rd.Value)).Style(s.FontSize(13))
		if rd.Date != "" {
			muted(rd.Date).Style(s.FontSize(11), oneLine)
		}
	})
}

func resultCell(lang string, st inspect.Status) {
	ui.Row().Style(s.Width(resultColumn), s.Gap(6), s.TextColor(statusColor(st))).Children(func() {
		ui.Icon(statusIcon(st)).Style(size(14, 14))
		ui.Text(st.Label(lang)).Style(s.FontSize(13), oneLine)
	})
}

func manualCard(m locales.Messages, manual []string) {
	if len(manual) == 0 {
		return
	}
	card().Style(s.Padding(14, 16), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Icon(icHand).Style(s.TextColor(infoBlue))
			ui.Text(m.SectionManual()).Style(s.FontSize(13), bold)
			muted(m.ManualHint())
		})
		for _, line := range manual {
			ui.Row().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Box().Style(size(5, 5), s.Radius(3), s.Background(s.Palette.TextMuted), s.Margin(7, 0, 0, 2))
				ui.Text(line).Style(s.FontSize(13), s.Grow(1))
			})
		}
	})
}

func errorsCard(m locales.Messages, errs []string) {
	if len(errs) == 0 {
		return
	}
	card().Style(s.Padding(14, 16), s.Gap(6)).Children(func() {
		ui.Text(m.ErrorsTitle()).Style(s.FontSize(13), bold, s.TextColor(s.Palette.Warning))
		for _, e := range errs {
			muted(e).Selectable()
		}
	})
}
