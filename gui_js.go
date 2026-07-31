// Copyright 2014 The gocui Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build js
// +build js

package gocui

import "syscall/js"

// getTermWindowSize is get terminal window size on js/wasm.
// There is no tty ioctl available, so ask the tcell screen instead.
//
// If the hosting page defines a terminalCells() function returning
// [cols, rows], the web terminal is resized to that size first, so the
// terminal can fill the browser window instead of the default 80x24.
// The page can also call tcellSetSize(cols, rows) later (e.g. from a
// window resize listener) to resize the running terminal.
func (g *Gui) getTermWindowSize() (int, int, error) {
	if fn := js.Global().Get("terminalCells"); fn.Type() == js.TypeFunction {
		if v := fn.Invoke(); v.Type() == js.TypeObject {
			setScreenSize(v.Index(0).Int(), v.Index(1).Int())
		}
	}
	js.Global().Set("tcellSetSize", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) == 2 {
			setScreenSize(args[0].Int(), args[1].Int())
		}
		return nil
	}))
	x, y := screen.Size()
	return x, y, nil
}

// setScreenSize resizes the tcell screen if the running tcell version
// supports it (Screen.SetSize was added after v2.4).
func setScreenSize(w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	if s, ok := screen.(interface{ SetSize(int, int) }); ok {
		s.SetSize(w, h)
	}
}
