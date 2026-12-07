package gui

import (
	"runtime"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ac0d3r/idevloupe/internal/inspect"
	"github.com/ac0d3r/idevloupe/internal/locales"
)

var languages = []string{"zh-Hans", "en", "de"}

var monoFont = func() string {
	switch runtime.GOOS {
	case "darwin":
		return "Menlo"
	case "windows":
		return "Consolas"
	}
	return "monospace"
}()

var infoBlue = s.Hex("#3b82f6")

func statusColor(st inspect.Status) s.Color {
	switch st {
	case inspect.Pass:
		return s.Palette.Success
	case inspect.Info:
		return infoBlue
	case inspect.Warn:
		return s.Palette.Warning
	case inspect.Fail:
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}

func statusIcon(st inspect.Status) *ui.SVG {
	switch st {
	case inspect.Pass:
		return icCheck
	case inspect.Info:
		return icInfo
	case inspect.Warn:
		return icAlert
	case inspect.Fail:
		return icX
	}
	return icHelp
}

// sidebarBg mixes the themes' own colors: those of the palette are resolved
// as they paint and cannot be mixed.
var sidebarBg = s.LightDark(sidebarTint(ui.LightTheme()), sidebarTint(ui.DarkTheme()))

func sidebarTint(t *ui.Theme) s.Color { return t.Background.Mix(t.Text, 0.035) }

var (
	cardStyle = s.Of(s.Radius(10), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.04)}))
	mutedStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	centerBoth = s.Of(s.Align(s.Center), s.Justify(s.Center))
	bold       = s.FontWeight(s.Bold)
	oneLine    = s.SingleLine(true)
)

func card() ui.Element { return ui.Column().Style(cardStyle) }

func muted[V ui.StringValue](v V) ui.Element { return ui.Text(v).Style(mutedStyle) }

func circle(size float32, bg s.Color) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), centerBoth, s.Background(bg))
}

func (a *App) View() {
	c := ui.Current()
	light, dark := *ui.LightTheme(), *ui.DarkTheme()
	light.Radius, dark.Radius = 7, 7
	c.SetThemes(&light, &dark)
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		a.sidebar()
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(a.mainPane)
	})
}

func (a *App) sidebar() {
	c := ui.Current()
	m := locales.In(c.Locale())
	ui.Column().Style(s.Width(248), s.Background(sidebarBg), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border),
		s.Padding(18, 12), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Padding(0, 6, 14, 6)).Children(func() {
			logo(34, 9, 20)
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Text("iDevLoupe").Style(s.FontSize(15), bold)
				muted(m.AppTagline())
			})
		})
		muted(m.SidebarDevices()).Style(s.Padding(4, 8), s.FontWeight(s.Semibold))
		ui.Show(func() bool { return len(a.devices.Get()) == 0 }, func() {
			ui.Column().Style(s.Padding(10, 8), s.Gap(4)).Children(func() {
				ui.Text(m.SidebarNoDevice()).Style(s.FontSize(13))
				muted(m.SidebarNoDeviceHint())
			})
		})
		ui.For(a.devices, func(d *devState) string { return d.dev.UDID }, a.deviceItem)
		ui.Show(func() bool { return a.muxErr.Get() != nil }, func() {
			ui.Column().Style(s.Margin(8, 0), s.Padding(10), s.Gap(4), s.Radius(8), s.Background(s.Palette.Danger.Alpha(0.1))).Children(func() {
				ui.Text(m.SidebarNoUsbmuxd()).Style(s.FontSize(12), bold, s.TextColor(s.Palette.Danger))
				muted(func() string {
					if err := a.muxErr.Get(); err != nil {
						return inspect.ErrorText(c.Locale(), err)
					}
					return ""
				})
			})
		})
		ui.Spacer()
		a.languagePicker()
		muted(m.SidebarPrivacy()).Style(s.Padding(0, 8))
	})
}

func (a *App) languagePicker() {
	c := ui.Current()
	names := make([]string, len(languages))
	for i, tag := range languages {
		names[i] = i18n.Autonym(tag)
	}
	chosen := ui.NewSignal("")
	ui.Watch(c.Locale, func(lang, _ string) {
		for i, tag := range languages {
			if i18n.Match([]string{lang}, []string{tag}) == tag {
				chosen.Set(names[i])
			}
		}
	})
	ui.Row().Style(s.Gap(8), s.Padding(0, 8, 4, 8)).Children(func() {
		ui.Icon(icGlobe).Style(s.TextColor(s.Palette.TextMuted))
		ui.Select(chosen, names).Label(locales.In(c.Locale()).FieldLanguage()).OnChange(func() {
			for i, n := range names {
				if n == chosen.Peek() {
					a.setLocale(languages[i])
				}
			}
		}).Style(s.Grow(1))
	})
}

func (d *devState) dot() s.Color {
	switch d.phase {
	case phaseDone, phaseReady:
		if d.report != nil {
			_, st := d.report.Verdict()
			return statusColor(st)
		}
		if d.phase == phaseReady {
			return s.Palette.Accent
		}
		return s.Transparent
	case phaseError:
		return s.Palette.Danger
	case phasePairing:
		return s.Palette.Warning
	}
	return infoBlue
}

func (a *App) deviceItem(d *devState) {
	c := ui.Current()
	title := func() string { d.track(); return d.title(c.Locale()) }
	ui.Row().Style(s.Gap(10), s.Padding(9, 10), s.Radius(8), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
		if a.current() == d {
			return s.Background(s.Palette.Accent.Alpha(0.14))
		}
		return s.Hover(s.Background(s.Palette.Text.Alpha(0.05)))
	})).Label(title).OnClick(func() { a.selected.Set(d.dev.UDID) }).Children(func() {
		ui.Icon(icPhone).Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), oneLine)
			muted(func() string {
				d.track()
				sub := d.subtitle(c.Locale())
				if d.dev.ConnectionType == "Network" {
					sub += " · Wi-Fi"
				}
				return sub
			}).Style(oneLine)
		})
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(func() s.Color { d.track(); return d.dot() }))
	})
}

// paneKey is what decides what the main pane shows: it is made anew as it
// changes, and follows what changes within it in bindings.
type paneKey struct {
	udid  string
	phase phase
	lang  string
}

func (a *App) mainPane() {
	c := ui.Current()
	ui.DynamicOn(func() paneKey {
		lang := c.Locale()
		d := a.current()
		if d == nil {
			return paneKey{lang: lang}
		}
		d.track()
		return paneKey{d.dev.UDID, d.phase, lang}
	}, func(k paneKey) {
		d := a.find(k.udid)
		if d == nil {
			a.emptyState(k.lang)
			return
		}
		a.devicePane(d, k.lang)
	})
}

func (a *App) devicePane(d *devState, lang string) {
	c := ui.Current()
	m := locales.In(lang)
	step := func() string {
		d.track()
		if d.step == nil {
			return ""
		}
		return d.step(c.Locale())
	}
	switch d.phase {
	case phaseReady:
		a.overviewView(d, lang)
	case phaseDone:
		a.reportView(d, lang)
	case phasePairing:
		centered(func() {
			circle(72, s.Palette.Warning.Alpha(0.14)).Children(func() {
				ui.Icon(icHand).Style(s.FontSize(34), s.TextColor(s.Palette.Warning))
			})
			ui.Text(m.PairingTitle()).Style(s.FontSize(20), bold)
			ui.Text(step).Style(s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
			muted(m.PairingHint()).Style(s.TextAlign(s.Center))
			ui.Spinner().Style(s.Margin(6, 0, 0, 0))
		})
	case phaseError:
		centered(func() {
			circle(72, s.Palette.Danger.Alpha(0.12)).Children(func() {
				ui.Icon(icAlert).Style(s.FontSize(32), s.TextColor(s.Palette.Danger))
			})
			ui.Text(m.ErrorTitle()).Style(s.FontSize(20), bold)
			if d.err != nil {
				ui.Text(inspect.ErrorText(lang, d.err)).Selectable().Style(s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.MaxWidth(520))
			}
			ui.PrimaryButton(m.Retry()).Style(s.Margin(6, 0, 0, 0)).OnClick(func() {
				if d.info != nil {
					a.inspectDevice(d)
				} else {
					a.start(d)
				}
			})
		})
	default:
		subtitle := func() string { d.track(); return d.subtitle(c.Locale()) }
		centered(func() {
			ui.Spinner().Style(s.Width(36), s.Height(36))
			ui.Text(func() string { d.track(); return d.title(c.Locale()) }).Style(s.FontSize(20), bold)
			ui.Show(func() bool { return subtitle() != "" }, func() { muted(subtitle) })
			ui.Text(func() string { return step() + "…" }).Style(s.TextColor(s.Palette.TextMuted))
		})
	}
}

func centered(fn func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), centerBoth, s.Gap(10), s.Padding(32)).Children(fn)
}

func (a *App) emptyState(lang string) {
	m := locales.In(lang)
	centered(func() {
		circle(88, s.Palette.Accent.Alpha(0.1)).Children(func() {
			ui.Icon(icPlug).Style(s.FontSize(40), s.TextColor(s.Palette.Accent))
		})
		ui.Text(m.EmptyTitle()).Style(s.FontSize(22), bold, s.Margin(6, 0, 0, 0))
		muted(m.EmptySubtitle()).Style(s.FontSize(13), s.TextAlign(s.Center), s.MaxWidth(560))
		ui.Row().Style(s.Gap(12), s.Margin(18, 0, 0, 0), s.Align(s.Stretch)).Children(func() {
			for i, step := range []string{m.EmptyStepConnect(), m.EmptyStepTrust(), m.EmptyStepDone()} {
				card().Style(s.Width(180), s.Padding(14), s.Gap(6)).Children(func() {
					circle(24, s.Palette.Accent).Children(func() {
						ui.Textf("%d", i+1).Style(s.FontSize(12), bold, s.TextColor(s.Palette.AccentText))
					})
					ui.Text(step).Style(s.FontSize(13))
				})
			}
		})
	})
}

func sectionsGrid(secs []inspect.Section, columns func() s.TrackList) {
	ui.Box().Style(s.Columns(columns), s.Gap(16), s.Align(s.Start)).Children(func() {
		for _, sec := range secs {
			card().Style(s.Padding(14, 16), s.Gap(10)).Children(func() {
				ui.Text(sec.Title).Style(s.FontSize(13), bold)
				if sec.Note != "" {
					muted(sec.Note)
				}
				ui.Box().Selectable().Style(s.Columns(s.Tracks(s.Fixed(150), s.Fr(1))), s.GapX(12), s.GapY(8)).Children(func() {
					for _, f := range sec.Fields {
						ui.Text(f.Label).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						ui.Text(f.Value).Style(s.FontSize(13))
					}
				})
			})
		}
	})
}
