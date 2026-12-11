module github.com/gesellix/gio-playground

go 1.27.5

// The shared code builds against upstream Gio and gio-x, so it uses no API
// of the patches by accident. The modules fork and upstream choose the
// versions the program is built with.
require (
	gioui.org v0.10.4-0.20261130100621-140e82ce989e
	gioui.org/x v0.10.4-0.20261130155147-ed3a0828b563
	git.wow.st/gmp/jni v0.0.0-20260821030830-2b2c1e0034f1
)

require (
	gioui.org/shader v1.0.9 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/godbus/dbus/v5 v5.2.4 // indirect
	golang.org/x/exp/shiny v0.0.0-20261210151726-b1bff2ab1152 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
