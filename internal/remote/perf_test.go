package remote

import (
	"github.com/Infinity4B/infiwindow/internal/activity"
	"github.com/Infinity4B/infiwindow/internal/remote/detector"
	"testing"
	"time"
)

// BenchmarkIdleSample measures one controller event including its history snapshot;
// no macOS call or UI rendering is part of this fixture.
func BenchmarkIdleSample(b *testing.B) {
	cfg := DefaultConfig()
	var last Snapshot
	c := New(cfg, &fakeDisplays{}, &fakeSource{}, activity.New(nil), func(Config) error { return nil }, func(s Snapshot) { last = s })
	c.SetConfig(cfg)
	(<-c.cmds)()
	s := detector.Sample{At: time.Unix(1000, 0), Conns: 0}
	step := func() { s.At = s.At.Add(time.Second); c.onSample(s); c.reconcile(); c.emit() }
	for range HistoryLen {
		step()
	}
	b.ReportAllocs()
	for b.Loop() {
		step()
	}
	if len(last.History) != HistoryLen || last.DisplayOn || last.Spec.Selected.Width != 1376 {
		b.Fatalf("wrong published state: %+v", last)
	}
}
