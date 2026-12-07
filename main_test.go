package main

import (
	"slices"
	"testing"
)

// wakeCalls records what the reopen path asked for, in order.
type wakeCalls struct{ calls []string }

func (c *wakeCalls) add(name string) { c.calls = append(c.calls, name) }

// fakeWindow and fakeApp stand in for *mygo.Window and mygo.App, so the
// reopen path runs without a running app or AppKit.
type fakeWindow struct{ c *wakeCalls }

func (w fakeWindow) Restore() { w.c.add("window.Restore") }
func (w fakeWindow) Show()    { w.c.add("window.Show") }
func (w fakeWindow) Focus()   { w.c.add("window.Focus") }

type fakeApp struct {
	c      *wakeCalls
	hidden bool
}

func (f fakeApp) IsHidden() bool { return f.hidden }
func (f fakeApp) Show()          { f.c.add("app.Show") }
func (f fakeApp) Focus()         { f.c.add("app.Focus") }

// recordWakes points the app's reopen path at recorders.
func recordWakes(a *app, hidden bool) *wakeCalls {
	c := &wakeCalls{}
	a.wakeWin = fakeWindow{c}
	a.wakeApp = fakeApp{c: c, hidden: hidden}
	return c
}

// wakeOrder is the sequence that brings a visible window of an unhidden app
// back: a minimized window is restored before it is shown.
var wakeOrder = []string{"window.Restore", "window.Show", "window.Focus", "app.Focus"}

func expectCalls(t *testing.T, c *wakeCalls, want ...string) {
	t.Helper()
	if !slices.Equal(c.calls, want) {
		t.Fatalf("calls: %v, want %v", c.calls, want)
	}
}

// TestActivateShowsWindow covers a reopen from Spotlight, Finder or
// "open -a InfiWindow". AppKit passes hasVisibleWindows = true for a
// minimized window, and for one behind another app or on another Space, so
// the flag must not gate showing the window.
func TestActivateShowsWindow(t *testing.T) {
	for _, visible := range []bool{true, false} {
		a := newApp()
		c := recordWakes(a, false)
		a.activate(visible)
		expectCalls(t, c, wakeOrder...)
	}
}

// TestActivateWakeSequence checks the calls themselves: a hidden app (Cmd+H)
// is unhidden first, and app.Show stays out when it is not hidden.
func TestActivateWakeSequence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		hidden bool
		want   []string
	}{
		{"unhidden", false, wakeOrder},
		{"hidden", true, append([]string{"app.Show"}, wakeOrder...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApp()
			c := recordWakes(a, tc.hidden)
			a.activate(true)
			expectCalls(t, c, tc.want...)
		})
	}
}

// TestWakeWhileQuitting checks that a reopen on the way out leaves the window
// alone: a quit tears it down, so it must not be brought back.
func TestWakeWhileQuitting(t *testing.T) {
	a := newApp()
	c := recordWakes(a, true)
	a.quitting = true
	a.activate(true)
	a.activate(false)
	a.secondInstance(nil)
	expectCalls(t, c)
}

// TestWakeWithoutWindow covers a reopen before ready has made the window.
func TestWakeWithoutWindow(t *testing.T) {
	a := newApp()
	c := recordWakes(a, true)
	a.wakeWin = nil
	a.activate(false)
	expectCalls(t, c)
}

// TestSecondInstanceWithAction covers a second launch that runs actions in
// this instance: it shows no window, while one without actions does.
func TestSecondInstanceWithAction(t *testing.T) {
	a := newTestApp(pageOverview)
	c := recordWakes(a, false)
	a.secondInstance([]string{"--create"})
	expectCalls(t, c)

	a.secondInstance(nil)
	expectCalls(t, c, wakeOrder...)
}
