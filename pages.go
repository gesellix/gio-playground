package playground

import (
	"errors"
	"fmt"
	"image/color"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"
)

type clipboardPage struct {
	sensitive, plain widget.Clickable
}

func (*clipboardPage) title() string { return "Clipboard: sensitive content" }
func (*clipboardPage) about() string {
	return "Gio: clipboard.WriteCmd.Sensitive (upstream since 20998f2d)"
}

// copyFor copies the text of the sensitive or the plain button.
func copyFor(u *ui, gtx layout.Context, sensitive bool) {
	if sensitive {
		gtx.Execute(u.f.clipboardWrite("SENSITIVE-secret-123", true))
		events.add("copied SENSITIVE-secret-123 with Sensitive: true")
		return
	}
	gtx.Execute(u.f.clipboardWrite("PLAIN-text-456", false))
	events.add("copied PLAIN-text-456 with Sensitive: false")
}

func (p *clipboardPage) layout(u *ui, gtx layout.Context) []layout.Widget {
	if p.sensitive.Clicked(gtx) {
		copyFor(u, gtx, true)
	}
	if p.plain.Clicked(gtx) {
		copyFor(u, gtx, false)
	}
	rows := []layout.Widget{
		u.button(&p.sensitive, "Copy sensitive"),
		u.button(&p.plain, "Copy plain"),
		u.text("Both paste normally. Where to see the difference:"),
		u.text("• Android 13 and later: the clipboard preview shows dots for the sensitive copy."),
		u.text("• iOS: the sensitive copy does not reach a Mac through Universal Clipboard."),
		u.text("• Windows: the sensitive copy is not in the Win+V history."),
		u.text("• KDE (X11, Wayland): Klipper keeps no entry for it."),
		u.text("• macOS: clipboard managers that follow nspasteboard.org skip it."),
	}
	if u.f.MarkSensitive == nil {
		rows = append(rows, u.text("This build has no Sensitive field: both copies are plain."))
	}
	return rows
}

type lifecyclePage struct {
	second     widget.Clickable
	invalidate widget.Clickable
	quiet      widget.Clickable
	draw       widget.Clickable
	copyTrip   widget.Clickable
}

func (*lifecyclePage) title() string { return "Background: BackgroundEvent, ForegroundEvent" }
func (*lifecyclePage) about() string {
	return "Gio: app.BackgroundEvent and app.ForegroundEvent on Android and iOS, through app.Events (upstream since ff63fbb7)"
}

func (p *lifecyclePage) layout(u *ui, gtx layout.Context) []layout.Widget {
	if p.second.Clicked(gtx) {
		if err := startSecondActivity(u.view); err != nil {
			events.add("second activity: " + err.Error())
		} else {
			events.add("second activity started")
		}
	}
	if p.invalidate.Clicked(gtx) {
		on := !invalidateSync.Load()
		invalidateSync.Store(on)
		events.add(fmt.Sprintf("Window.Invalidate in the handler: %v", on))
	}
	if p.quiet.Clicked(gtx) {
		on := !quiet.Load()
		quiet.Store(on)
		events.add(fmt.Sprintf("Quiet log: %v", on))
	}
	if p.draw.Clicked(gtx) && u.f.BackgroundDraw != nil {
		on := !backgroundDrawOn.Load()
		backgroundDrawOn.Store(on)
		u.f.BackgroundDraw(on)
		events.add(fmt.Sprintf("Draw in the background: %v", on))
	}
	if p.copyTrip.Clicked(gtx) {
		gtx.Execute(u.f.clipboardWrite(strings.Join(returns.text(), "\n")+"\n", false))
		events.add("last trip copied to the clipboard")
	}
	state := "not in this build"
	if u.f.Background != nil {
		switch background.Load() {
		case backgroundNone:
			state = "none yet"
		case inForeground:
			state = "ForegroundEvent"
		case inBackground:
			state = "BackgroundEvent"
		}
	}
	rows := []layout.Widget{
		u.mono(fmt.Sprintf("Focused=%v Last=%s Mode=%v", u.cfg.Focused, state, u.cfg.Mode)),
		u.mono(fmt.Sprintf("Frame %d, drawn %s", u.frames, u.frameAt.Format("15:04:05.000"))),
	}
	quietLabel := "Quiet log: off"
	if quiet.Load() {
		quietLabel = "Quiet log: ON"
	}
	rows = append(rows, u.button(&p.quiet, quietLabel))
	if u.f.BackgroundDraw != nil {
		label := "Draw in the background: off"
		if backgroundDrawOn.Load() {
			label = "Draw in the background: ON"
		}
		rows = append(rows, u.button(&p.draw, label))
	}
	if u.f.Background != nil {
		label := "Window.Invalidate in the handler: off"
		if invalidateSync.Load() {
			label = "Window.Invalidate in the handler: ON"
		}
		rows = append(rows, u.button(&p.invalidate, label))
	}
	if trip := returns.text(); len(trip) > 0 {
		rows = append(rows,
			material.Subtitle2(u.th, "Last trip to the background").Layout,
			u.button(&p.copyTrip, "Copy the last trip"),
		)
		for _, l := range trip {
			rows = append(rows, u.mono(l))
		}
	}
	rows = append(rows,
		u.text("Leave the app (home, app switcher, screen off) and come back: the log shows BackgroundEvent, then ForegroundEvent."),
		u.text("Open the notification shade, the Control Center or a system dialog: only Focused changes."),
		u.text("Android: switch dark mode on or off (the activity is re-created): no event."),
		u.text("Android: the document picker (Files page) belongs to another app, so it reports BackgroundEvent."),
		u.text("On the desktop neither event comes."),
		u.text("Rotation (iOS): leave the app, turn the phone in another app that rotates (Safari, Photos), come back. The log shows the frame size before leaving and the first FrameEvent after ForegroundEvent: it should have the new size."),
		u.text("Quiet log, on: log entries don't redraw the window, so a frame after a return is one the platform or Gio asked for. An old time in the \"Frame\" line means that no frame was drawn, so read it before you touch the screen. The last trip keeps every frame up to 3 s after the ForegroundEvent; wait that long before you tap, then tap to see it."),
	)
	if u.f.BackgroundDraw != nil {
		rows = append(rows, u.text("Draw in the background, diag build, iOS: on lets draw() go on while the program is in the background, to see what Metal does. The quiet log is on by default in this build."))
	}
	if u.f.Background != nil {
		rows = append(rows, u.text("Window.Invalidate in the handler, on: the BackgroundEvent and ForegroundEvent handler calls Window.Invalidate itself, on the main thread. Without the Gio patch that posts the wakeup to the main queue, leaving the app hangs it (iOS: the watchdog ends it after about ten seconds; the log has no \"returned\" line). With the patch the log shows \"Window.Invalidate returned\"."))
	}
	if canStartSecondActivity {
		rows = append(rows,
			u.button(&p.second, "Open a second activity"),
			u.text("Android: a plain activity of this app, without Gio, in front of this one: no event while it is open or closed. Home or screen off from there: BackgroundEvent. GIO=upstream does not declare it, so nothing opens."),
		)
	}
	return rows
}

type scenePage struct {
	disconnect widget.Clickable
}

func (*scenePage) title() string { return "URLs and iOS scenes" }
func (*scenePage) about() string {
	return "Gio: the UIScene life cycle on iOS (upstream since 45b8c2fe); gogio adds the scene manifest (upstream since c57ee40)"
}

func (p *scenePage) layout(u *ui, gtx layout.Context) []layout.Widget {
	if p.disconnect.Clicked(gtx) {
		events.add("disconnecting the scene")
		disconnectScene()
	}
	rows := []layout.Widget{
		u.text(fmt.Sprintf("Open %s://hello in Safari or Notes, once while the app runs and once after closing it in the app switcher (a cold start). The log shows a URLEvent each time.", urlScheme)),
	}
	if !registersScheme() {
		rows = append(rows, u.text(fmt.Sprintf("This build registers no URL scheme: a program started with go run or scripts/desktop.sh is no app bundle, so the system knows no app for %s:// URLs. Build an app with scripts/macos.sh, scripts/android.sh or scripts/ios.sh.", urlScheme)))
	}
	if canDisconnectScene {
		rows = append(rows,
			u.button(&p.disconnect, "Disconnect the scene"),
			u.text("Then open the app from its icon. If the older log entries are still there, the process and its window survived and moved to the new scene; after a fresh start the log begins with \"process started\"."),
		)
	} else {
		rows = append(rows, u.text("Disconnecting a scene is only available on iOS."))
	}
	return rows
}

type titleBarPage struct {
	dark, light, accent, reset widget.Clickable
}

func (*titleBarPage) title() string { return "Title bar colors" }
func (*titleBarPage) about() string {
	return "Gio: app.DecorationColors (fork only, dropped from the Gio series)"
}

func (p *titleBarPage) layout(u *ui, gtx layout.Context) []layout.Widget {
	set := func(name string, bg, fg color.NRGBA) {
		if u.f.DecorationColors == nil {
			events.add("DecorationColors: not in this build")
			return
		}
		u.w.Option(u.f.DecorationColors(bg, fg))
		events.add("DecorationColors: " + name)
	}
	if p.dark.Clicked(gtx) {
		set("dark", color.NRGBA{R: 0x20, G: 0x21, B: 0x24, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xea, B: 0xed, A: 0xff})
	}
	if p.light.Clicked(gtx) {
		set("light", color.NRGBA{R: 0xf1, G: 0xf3, B: 0xf4, A: 0xff}, color.NRGBA{R: 0x20, G: 0x21, B: 0x24, A: 0xff})
	}
	if p.accent.Clicked(gtx) {
		set("accent", color.NRGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff}, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	}
	if p.reset.Clicked(gtx) {
		set("default (zero colors)", color.NRGBA{}, color.NRGBA{})
	}
	return []layout.Widget{
		u.text("Gio draws its own title bar only where the window manager provides none, such as Wayland under GNOME (the log shows Decorated=false there). Elsewhere the buttons change nothing visible."),
		u.button(&p.dark, "Dark"),
		u.button(&p.light, "Light"),
		u.button(&p.accent, "Accent"),
		u.button(&p.reset, "Default"),
	}
}

type wipePage struct {
	editor        widget.Editor
	wipe, setText widget.Clickable
	init          bool
}

func (*wipePage) title() string { return "Editor.Wipe" }
func (*wipePage) about() string {
	return "Gio: widget.Editor.Wipe (separate patch, not sent yet)"
}

func (p *wipePage) layout(u *ui, gtx layout.Context) []layout.Widget {
	if !p.init {
		p.init = true
		p.editor.SingleLine = true
		p.editor.Mask = '•'
	}
	if p.wipe.Clicked(gtx) {
		n := p.editor.Len()
		if u.f.Wipe != nil {
			u.f.Wipe(&p.editor)
			events.add(fmt.Sprintf("Wipe: Len() %d -> %d", n, p.editor.Len()))
		} else {
			events.add("Wipe: not in this build")
		}
	}
	if p.setText.Clicked(gtx) {
		p.editor.SetText("")
		events.add(fmt.Sprintf("SetText(\"\"): Len()=%d", p.editor.Len()))
	}
	return []layout.Widget{
		u.text("Type a secret, then empty the editor with either button. Wipe also overwrites the editor's own copies; the editor stays usable."),
		material.Editor(u.th, &p.editor, "secret").Layout,
		u.button(&p.wipe, "Wipe"),
		u.button(&p.setText, "SetText(\"\")"),
	}
}

type keyboardPage struct {
	fields [12]widget.Editor
}

func (*keyboardPage) title() string { return "On-screen keyboard: focus in view" }
func (*keyboardPage) about() string {
	return "Gio: scroll to the focus after the layout in a smaller viewport (not sent yet)"
}

func (p *keyboardPage) layout(u *ui, gtx layout.Context) []layout.Widget {
	// One tall row, like a form: the list always lays out all of the fields.
	form := func(gtx layout.Context) layout.Dimensions {
		var rows []layout.FlexChild
		for i := range p.fields {
			p.fields[i].SingleLine = true
			rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(12)).Layout(gtx,
					material.Editor(u.th, &p.fields[i], fmt.Sprintf("Field %d", i+1)).Layout)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	}
	return []layout.Widget{
		u.text("Close the keyboard, scroll to the end and tap one of the last fields: it stays visible above the keyboard. On a desktop, focus the field and make the window lower."),
		form,
	}
}

type filesPage struct {
	exportUnknown, exportText, savePath, saveAgain, listFolder widget.Clickable
}

func (*filesPage) title() string { return "Files: export and save" }
func (*filesPage) about() string {
	return "gio-x: explorer fixes on Android and SaveFilePath (gio-patches 72104, upstream)"
}

func (p *filesPage) layout(u *ui, gtx layout.Context) []layout.Widget {
	if p.exportUnknown.Clicked(gtx) {
		go createFile(u.expl, "playground.gioplay")
	}
	if p.exportText.Clicked(gtx) {
		go createFile(u.expl, "playground.txt")
	}
	if p.savePath.Clicked(gtx) {
		go saveViaPath(u, "playground.txt")
	}
	if p.saveAgain.Clicked(gtx) {
		go saveAgain()
	}
	if p.listFolder.Clicked(gtx) {
		go logFolder()
	}
	return []layout.Widget{
		u.button(&p.exportUnknown, "CreateFile: unknown extension"),
		u.text("An extension that Android's MimeTypeMap does not know. Without the fix, no app matches the intent and the result is ErrUserDecline as if cancelled."),
		u.button(&p.exportText, "CreateFile: .txt"),
		u.text("On Android the log shows the URI and name of the created file."),
		u.button(&p.savePath, "SaveFilePath"),
		u.text("Desktop only: the dialog returns a path, the file is written to a temporary file and renamed. An existing file stays intact until then, also on cancel."),
		u.button(&p.saveAgain, "Save again to the remembered path"),
		u.text("Without the dialog, to the path SaveFilePath returned last, also from before a restart."),
		u.button(&p.listFolder, "List the folder of the remembered path"),
		u.text("What the program can see there. In a Flatpak it should not see your other files."),
	}
}

func fileContent() string {
	return "written by gio-playground at " + time.Now().Format(time.RFC3339) + "\n"
}

func createFile(x *explorer.Explorer, name string) {
	w, err := x.CreateFile(name)
	if err != nil {
		events.add(fmt.Sprintf("CreateFile(%q): %v", name, err))
		return
	}
	_, err = io.WriteString(w, fileContent())
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	info := fmt.Sprintf("%T", w)
	if f, ok := w.(*explorer.File); ok {
		info += fmt.Sprintf(" name=%q uri=%q", f.Name(), f.URI())
	} else if f, ok := w.(*os.File); ok {
		info += fmt.Sprintf(" path=%q", f.Name())
	}
	events.add(fmt.Sprintf("CreateFile(%q): %s, write: %v", name, info, err))
}

func saveViaPath(u *ui, name string) {
	if u.f.SaveFilePath == nil {
		events.add("SaveFilePath: not in this build")
		return
	}
	path, err := u.f.SaveFilePath(u.expl, name)
	if err != nil {
		if errors.Is(err, explorer.ErrUserDecline) {
			events.add("SaveFilePath: cancelled")
		} else {
			events.add(fmt.Sprintf("SaveFilePath(%q): %v", name, err))
		}
		return
	}
	events.add(fmt.Sprintf("SaveFilePath: %q", path))
	if err := rememberPath(path); err != nil {
		events.add(fmt.Sprintf("remember the path: %v", err))
	}
	events.add(fmt.Sprintf("write and rename: %v", saveReplacing(path, fileContent(), events.add)))
}

func saveAgain() {
	path, err := rememberedPath()
	if err != nil {
		events.add(fmt.Sprintf("no remembered path: %v", err))
		return
	}
	events.add(fmt.Sprintf("save again to %q", path))
	events.add(fmt.Sprintf("write and rename: %v", saveReplacing(path, fileContent(), events.add)))
}

func logFolder() {
	path, err := rememberedPath()
	if err != nil {
		events.add(fmt.Sprintf("no remembered path: %v", err))
		return
	}
	events.add(fmt.Sprintf("folder of %q: %s", path, listFolder(path)))
}

type logPage struct {
	copyLog, clear widget.Clickable
}

func (*logPage) title() string { return "Event log" }
func (*logPage) about() string {
	return "Everything the pages and the platform reported, newest first"
}

func (p *logPage) layout(u *ui, gtx layout.Context) []layout.Widget {
	if p.copyLog.Clicked(gtx) {
		gtx.Execute(u.f.clipboardWrite(events.text(), false))
		events.add("log copied to the clipboard")
	}
	if p.clear.Clicked(gtx) {
		events.clear()
	}
	rows := []layout.Widget{
		u.button(&p.copyLog, "Copy the log"),
		u.button(&p.clear, "Clear the log"),
	}
	for _, e := range events.last(-1) {
		rows = append(rows, u.mono(e))
	}
	return rows
}

// registersScheme reports whether the build registered urlScheme (gogio
// -schemes, or the complete platform files of -platformdir), which the
// scripts note in buildFlags.
func registersScheme() bool {
	flags := strings.Split(buildFlags, ",")
	return slices.Contains(flags, "schemes") || slices.Contains(flags, "platformdir")
}
