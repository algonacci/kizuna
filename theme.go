package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Shared tokens (go-mygo-starter specification/ui-baseline-requirements.md,
// UI-008). Colours stay Kizuna's own; these are sizes only.
const (
	radius         = 8   // buttons, inputs, rows
	smallRadius    = 6   // icon buttons smaller than a control
	dialogRadius   = 12  // dialogs and dropdown panels
	controlHeight  = 32  // buttons and inputs
	iconButtonSize = 28  //
	fontSize       = 13  //
	hintFontSize   = 12  //
	dialogPad      = 20  //
	confirmWidth   = 420 //
	formWidth      = 520 // help, clone, new worktree, the palette
)

// Palette, after Nimbo: charcoal in dark mode, Finder-like greys in light
// mode, one periwinkle accent. The colour variables are swapped by
// usePalette at the start of each frame, on the UI thread.
var (
	base, panel, surface, canvas, raised, line, softLine ui.Color
	text, muted, faint, accent, accentHover, accentPress ui.Color
	accentText, green, amber, red, addBg, delBg, hunkBg  ui.Color
	backdrop, shadow                                     ui.Color
	// accentInk is accent as text, which small text needs darker in light
	// mode; pressed is a held neutral button, chosen the selected row.
	accentInk, pressed, chosen ui.Color
	pushTone, pullTone         tone
	isDark                     bool
)

// tone is the colour of one kind of action (specification/visual-feedback):
// solid with its hover and press, and a tint for when another button
// shows the same action solid.
type tone struct {
	bg, hover, press, ink, tint, tintHover, tintInk ui.Color
}

type palette struct {
	dark                                                 bool
	base, panel, surface, canvas, raised, line, softLine string
	text, muted, faint, accent, accentHover, accentPress string
	accentText, green, amber, red, addBg, delBg, hunkBg  string
	backdrop, shadow                                     ui.Color
	accentInk, pressed                                   string
	push, pull                                           [7]string // as tone's fields
}

var darkPalette = palette{
	dark: true,
	base: "#0e1118", panel: "#131720", surface: "#161b26", canvas: "#11151e", raised: "#202738", line: "#252c3b", softLine: "#1d2431",
	text: "#e6eaf2", muted: "#9aa3b7", faint: "#8590a6", accent: "#8da9ff", accentHover: "#a5bcff", accentPress: "#7895e9",
	accentText: "#101c3c", green: "#94d4ac", amber: "#e9bd7c", red: "#ed9295", addBg: "#152a24", delBg: "#301e25", hunkBg: "#1a2133",
	backdrop: ui.RGBA(4, 6, 10, 0.5), shadow: ui.RGBA(0, 0, 0, 0.5),
	accentInk: "#8da9ff", pressed: "#252c3b",
	push: [7]string{"#94d4ac", "#a8dfbc", "#82c49b", "#0b2417", "#1b3029", "#223b32", "#94d4ac"},
	pull: [7]string{"#e9bd7c", "#f0cb95", "#dbab66", "#2b1c05", "#322a20", "#3d3326", "#e9bd7c"},
}

var lightPalette = palette{
	base: "#f3f4f7", panel: "#eceef2", surface: "#ffffff", canvas: "#ffffff", raised: "#e1e5ec", line: "#d3d8e0", softLine: "#e0e3e9",
	text: "#1b1f2a", muted: "#566074", faint: "#5f687a", accent: "#3b63e0", accentHover: "#3158d4", accentPress: "#284bb8",
	accentText: "#ffffff", green: "#146c43", amber: "#8a5200", red: "#b8263b", addBg: "#e5f5ec", delBg: "#fbe9ec", hunkBg: "#eaeefb",
	backdrop: ui.RGBA(22, 26, 36, 0.32), shadow: ui.RGBA(20, 24, 34, 0.18),
	accentInk: "#2c4fbf", pressed: "#d9dee6",
	push: [7]string{"#146c43", "#125f3b", "#0f5233", "#ffffff", "#d9ebe1", "#cde4d8", "#146c43"},
	pull: [7]string{"#8a5200", "#7a4900", "#6b4000", "#ffffff", "#f3e6d2", "#ebdabf", "#8a5200"},
}

func usePalette(p palette) {
	h := ui.Hex
	isDark = p.dark
	base, panel, surface, canvas, raised, line, softLine = h(p.base), h(p.panel), h(p.surface), h(p.canvas), h(p.raised), h(p.line), h(p.softLine)
	text, muted, faint, accent, accentHover, accentPress = h(p.text), h(p.muted), h(p.faint), h(p.accent), h(p.accentHover), h(p.accentPress)
	accentText, green, amber, red, addBg, delBg, hunkBg = h(p.accentText), h(p.green), h(p.amber), h(p.red), h(p.addBg), h(p.delBg), h(p.hunkBg)
	backdrop, shadow = p.backdrop, p.shadow
	accentInk, pressed, chosen = h(p.accentInk), h(p.pressed), accent.Alpha(0.12)
	pushTone, pullTone = newTone(p.push), newTone(p.pull)
}

func newTone(s [7]string) tone {
	h := ui.Hex
	return tone{h(s[0]), h(s[1]), h(s[2]), h(s[3]), h(s[4]), h(s[5]), h(s[6])}
}

func init() { usePalette(darkPalette) }

var brandGradient = ui.LinearGradient{From: ui.Hex("#779ef5"), To: ui.Hex("#a28aef"), Angle: 135}

// Theme modes, in the order the title bar button cycles through them.
const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

func nextTheme(mode string) string {
	switch mode {
	case themeLight:
		return themeDark
	case themeDark:
		return themeSystem
	}
	return themeLight
}

func appTheme() *ui.Theme {
	t := *ui.LightTheme()
	if isDark {
		t = *ui.DarkTheme()
	}
	t.Background, t.Surface, t.Border = base, surface, line
	t.Text, t.TextMuted, t.Accent = text, muted, accent
	t.SurfaceHover, t.SurfacePressed = raised, pressed
	t.AccentHover, t.AccentPressed, t.AccentText = accentHover, accentPress, accentText
	t.Danger, t.Warning, t.Success = red, amber, green
	t.Selection, t.Focus = accent.Alpha(0.25), accent.Alpha(0.7)
	t.Scrollbar = ui.RGBA(255, 255, 255, 0.14)
	if !isDark {
		t.Scrollbar = ui.RGBA(0, 0, 0, 0.18)
	}
	t.FontSize, t.Radius = fontSize, radius
	return &t
}
func icon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	icBranch   = icon(`<circle cx="6" cy="5" r="2"/><circle cx="6" cy="19" r="2"/><circle cx="18" cy="5" r="2"/><path d="M6 7v10M18 7c0 7-12 3-12 10"/>`)
	icFolder   = icon(`<path d="M3 7V4h6l2 3h10v13H3Z"/>`)
	icTerminal = icon(`<path d="m4 6 6 6-6 6m9 0h7"/>`)
	icCode     = icon(`<path d="m8 7-5 5 5 5m8-10 5 5-5 5"/>`)
	icPlus     = icon(`<path d="M12 5v14M5 12h14"/>`)
	icClone    = icon(`<rect x="8" y="8" width="13" height="13" rx="2"/><path d="M16 8V3H3v13h5"/>`)
	icRefresh  = icon(`<path d="M20 7v5h-5M4 17v-5h5"/><path d="M6 6a8 8 0 0 1 14 6M18 18a8 8 0 0 1-14-6"/>`)
	icFetch    = icon(`<path d="M5 17a5 5 0 0 1-1-10 7 7 0 0 1 13-1 5 5 0 0 1 2 10M12 11v10m-4-4 4 4 4-4"/>`)
	icPull     = icon(`<path d="M12 3v12m-5-5 5 5 5-5M4 17v4h16v-4"/>`)
	icPush     = icon(`<path d="M12 15V3m-5 5 5-5 5 5M4 17v4h16v-4"/>`)
	icTree     = icon(`<rect x="9" y="3" width="6" height="5" rx="1"/><rect x="2" y="16" width="6" height="5" rx="1"/><rect x="16" y="16" width="6" height="5" rx="1"/><path d="M12 8v4H5v4m7-4h7v4"/>`)
	icCheck    = icon(`<path d="m5 12 4 4L19 6"/>`)
	icChevron  = icon(`<path d="m8 10 4 4 4-4"/>`)
	icRepo     = icon(`<path d="M5 19V5a2 2 0 0 1 2-2h12v15H7a2 2 0 0 0-2 2Zm0 0a2 2 0 0 0 2 2h12M9 7h6"/>`)
	icLock     = icon(`<rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>`)
	icSun      = icon(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2m-7.07-17.07 1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>`)
	icMoon     = icon(`<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>`)
	icMonitor  = icon(`<rect width="20" height="14" x="2" y="3" rx="2"/><path d="M8 21h8M12 17v4"/>`)
	icExternal = icon(`<path d="M14 4h6v6M20 4l-9 9M18 14v6H4V6h6"/>`)
	// icSearch is the Commands button's glass (UI-013).
	icSearch = icon(`<circle cx="11" cy="11" r="6"/><path d="m20 20-4.5-4.5"/>`)
	icAlert  = icon(`<circle cx="12" cy="12" r="9"/><path d="M12 7v6M12 16.5v.5"/>`)
	icRemote = icon(`<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>`)
	icPR     = icon(`<circle cx="6" cy="6" r="2.5"/><circle cx="6" cy="18" r="2.5"/><circle cx="18" cy="18" r="2.5"/><path d="M6 8.5v7M13 6h3a2 2 0 0 1 2 2v7.5M15 4l-2 2 2 2"/>`)
)

func caption(c *ui.Context, label string) {
	ui.Text(c, label).FontSize(10).FontWeight(600).LetterSpacing(0.7).TextColor(faint)
}

var hoverFade = ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond}

// barButton is a GitHub Desktop style toolbar section: an icon, a small
// caption over a bold value, and a chevron when it opens a dropdown.
func barButton(c *ui.Context, ic *ui.SVG, captionText, title, label string, width float32, open, enabled, dropdown bool) ui.Element {
	b := ui.ButtonBase(c).Width(width).Shrink(0).FillHeight().Padding(0, 14).Gap(10).Justify(ui.Start).
		Label(label).Tooltip(title).Disabled(!enabled).TextColor(text).Transition(hoverFade).BorderWidth(0, 1, 0, 0).BorderColor(softLine)
	if !enabled {
		b.Opacity(0.45)
	} else if open {
		b.Background(raised)
	} else if b.Hovered() {
		b.Background(softLine)
	}
	pressable(c, b)
	b.Children(func() {
		ui.Icon(c, ic).FontSize(16).TextColor(muted).Shrink(0)
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, captionText).FontSize(10.5).TextColor(muted).SingleLine().FillWidth()
			ui.Text(c, title).FontSize(13).FontWeight(600).SingleLine().FillWidth()
		})
		if dropdown {
			ui.Icon(c, icChevron).FontSize(14).TextColor(muted).Shrink(0)
		}
	})
	return b
}

// popoverPanel styles a dropdown panel the same way everywhere.
func popoverPanel(p ui.Element, width float32) {
	p.Width(width).Padding(6).Gap(2).Background(surface).Border(1, line).Radius(dialogRadius).Shadow(0, 10, 28, 0, shadow).Transition(popoverEnter)
}

// menuRow is one clickable row of a dropdown: an icon (or a check for the
// current choice), a title and an optional muted detail line.
func menuRow(c *ui.Context, ic *ui.SVG, title, detail, shortcut, label string, current, enabled bool, fn func()) {
	menuRowOption(c, ic, nil, title, detail, shortcut, label, current, false, enabled, muted, fn)
}

// menuRowOption adds optional keyboard highlight, icon tint and trailing icon
// for searchable dropdowns and pull request links.
func menuRowOption(c *ui.Context, ic, trailing *ui.SVG, title, detail, shortcut, label string, current, highlighted, enabled bool, iconColor ui.Color, fn func()) {
	b := ui.ButtonBase(c).FillWidth().MinHeight(34).Padding(6, 10).Gap(10).Radius(radius).Justify(ui.Start).Label(label).Tooltip(detail).Disabled(!enabled).TextColor(text).Transition(hoverFade)
	dim := faint
	if !enabled {
		b.Opacity(0.45)
	} else if b.Hovered() || highlighted {
		b.Background(raised)
		dim = muted
	}
	b.OnClick(fn).Children(func() {
		color := iconColor
		if current {
			ic, color = icCheck, accentInk
		}
		ui.Box(c).Width(16).Shrink(0).Center().Children(func() {
			if ic != nil {
				ui.Icon(c, ic).FontSize(14).TextColor(color)
			}
		})
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
			t := ui.Text(c, title).FontSize(12.5).SingleLine().FillWidth()
			if current {
				t.FontWeight(600)
			}
			if detail != "" {
				ui.Text(c, detail).FontSize(10.5).TextColor(dim).SingleLine().FillWidth()
			}
		})
		if shortcut != "" {
			ui.Text(c, shortcut).FontSize(11).TextColor(dim).Shrink(0)
		}
		if trailing != nil {
			ui.Icon(c, trailing).FontSize(12).TextColor(dim).Shrink(0)
		}
	})
}
func menuSeparator(c *ui.Context) {
	ui.Box(c).FillWidth().Height(1).Background(softLine).Margin(4, 0)
}
func menuCaption(c *ui.Context, label string) {
	ui.Text(c, label).FontSize(10).FontWeight(600).LetterSpacing(0.7).TextColor(faint).Padding(8, 10, 4, 10)
}

// dialog is the one modal look of the app: a dimmed backdrop that hides
// what is behind it and a raised panel. Clicking the backdrop or Esc
// clears *open (DialogBase), unless keep says the dialog must stay.
func dialog(c *ui.Context, open *bool, width float32, keep bool, fn func()) {
	shown := *open
	ui.DialogBase(c, &shown, func(bd, p ui.Element) {
		bd.Background(backdrop)
		w, _ := c.Size()
		p.Width(min(width, float32(w)-48)).Padding(dialogPad).Gap(14).Background(surface).Radius(dialogRadius).Border(1, line).Shadow(0, 18, 48, 0, shadow)
		fn()
	})
	if !shown && !keep {
		*open = false
	}
}
func dialogTitle(c *ui.Context, title, subtitle string) {
	ui.Column(c).FillWidth().Gap(5).Children(func() {
		ui.Text(c, title).FontSize(16).FontWeight(700)
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(12).TextColor(muted).Wrap()
		}
	})
}
func dialogButtons(c *ui.Context, fn func()) {
	ui.Row(c).FillWidth().Gap(8).Padding(6, 0, 0, 0).Children(func() {
		ui.Box(c).Grow(1)
		fn()
	})
}

// errorSummary is the error's first non-empty line, what the banner
// shows; more says there is more to read in Details.
func errorSummary(message string) (summary string, more bool) {
	message = strings.TrimSpace(message)
	summary = message
	if i := strings.IndexByte(message, '\n'); i >= 0 {
		summary = strings.TrimSpace(message[:i])
	}
	return summary, summary != message || len([]rune(summary)) > 140
}

// errorBanner stays until it is dismissed (UI-006): an error is never
// only the status bar's, which the next refresh rewrites. It is one line
// however long Git's output is; Details shows the rest.
func (a *app) errorBanner(c *ui.Context) {
	summary, more := errorSummary(a.errorText)
	ui.Row(c).FillWidth().Shrink(0).Gap(10).Padding(6, 14).Background(red.Alpha(0.12)).
		BorderWidth(0, 0, 1, 0).BorderColor(softLine).AlignItems(ui.Center).Label("Error").Children(func() {
		ui.Icon(c, icAlert).FontSize(16).TextColor(red).Shrink(0)
		ui.Text(c, summary).FontSize(12.5).TextColor(text).SingleLine().Grow(1).Basis(0).MinWidth(0).Tooltip(summary).Selectable()
		if more {
			ui.Button(c, "Details").Height(28).Shrink(0).OnClick(func() { a.errorDetails = true })
		}
		ui.Button(c, "Dismiss").Height(28).Shrink(0).OnClick(a.dismissError)
	})
}

func (a *app) dismissError() { a.errorText, a.errorDetails = "", false }

// errorDialog is the whole error, to read, select or copy.
func (a *app) errorDialog(c *ui.Context) {
	open := a.errorDetails && a.errorText != ""
	dialog(c, &open, 640, false, func() {
		c.OnShortcut(ui.Cmd, ui.KeyW, func() { a.errorDetails = false })
		summary, _ := errorSummary(a.errorText)
		dialogTitle(c, "Error details", "")
		ui.Text(c, summary).FontSize(12.5).FontWeight(600).TextColor(red).Wrap().FillWidth().Selectable()
		ui.Scroll(c).FillWidth().MaxHeight(360).Background(canvas).Radius(6).Border(1, line).Children(func() {
			ui.Text(c, strings.TrimSpace(a.errorText)).Font("monospace").FontSize(11.5).TextColor(text).Wrap().FillWidth().Padding(10, 12).Selectable()
		})
		dialogButtons(c, func() {
			word := "Copy"
			if showing(c, &a.copyFlash, a.copyKey("error", a.errorText)) {
				word = "Copied"
			}
			ui.Button(c, word).OnClick(func() { a.copyMarked("error", a.errorText) })
			ui.PrimaryButton(c, "Close").OnClick(func() { a.errorDetails = false })
		})
	})
	if !open {
		a.errorDetails = false
	}
}

// markIcon draws a status mark's glyph on the 24-unit grid's centre, so it
// sits in the middle of its square; a text glyph sits on the font's
// baseline and side bearings instead and ends up off centre.
func markIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	markAdded    = markIcon(`<path d="M12 6v12M6 12h12"/>`)
	markDeleted  = markIcon(`<path d="M6 12h12"/>`)
	markModified = markIcon(`<circle cx="12" cy="12" r="4" fill="currentColor" stroke="none"/>`)
	markRenamed  = markIcon(`<path d="M6 12h12m-5-5 5 5-5 5"/>`)
	markConflict = markIcon(`<path d="M12 5.5v8M12 18.5v.01"/>`)
)

// statusMark is GitHub Desktop's small square file-status symbol.
func statusMark(c *ui.Context, code string) {
	symbol, color, name := markModified, amber, "Modified"
	switch t := strings.TrimSpace(code); {
	case t == "??":
		symbol, color, name = markAdded, green, "New file"
	case strings.Contains(t, "U") || t == "AA" || t == "DD":
		symbol, color, name = markConflict, red, "Conflicted"
	case strings.Contains(t, "D"):
		symbol, color, name = markDeleted, red, "Deleted"
	case strings.Contains(t, "R"):
		symbol, color, name = markRenamed, accentInk, "Renamed"
	case strings.Contains(t, "A"):
		symbol, color, name = markAdded, green, "Added"
	}
	ui.Box(c).Size(15, 15).Shrink(0).Radius(4).Border(1, color.Alpha(0.75)).Center().Tooltip(name).Children(func() {
		ui.Icon(c, symbol).FontSize(11).TextColor(color)
	})
}
