package detector

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestParseLine(t *testing.T) {
	pid, in, out, header, ok := parseLine([]byte("UURemoteServer.3268,381370,297154,\r"), []string{"UURemote"})
	if !ok || header || pid != 3268 || in != 381370 || out != 297154 {
		t.Fatalf("got %d %d %d %v %v", pid, in, out, header, ok)
	}
	if _, _, _, header, _ := parseLine([]byte(",bytes_in,bytes_out,"), nil); !header {
		t.Fatal("header not detected")
	}
	for _, tc := range []struct {
		row, prefix string
		ok          bool
	}{
		{"garbage", "gar", false}, {"com.apple.Web.12,1,2", "com.apple.Web", true}, {"Wide.32,1,2", "Wide.3", false},
		{"  程序.123,1,2,extra,fields  ", "程", true}, {"good.12,1,broken", "good", false}, {"good.12,18446744073709551616,2", "good", false},
		{"good.2,1,2", "", false}, {"good.bad,1,2", "good", false},
	} {
		if _, _, _, _, got := parseLine([]byte(tc.row), []string{tc.prefix}); got != tc.ok {
			t.Fatalf("row %q prefix %q: got %v", tc.row, tc.prefix, got)
		}
	}
}

func TestReadSamplesComputesUploadOfMatchingProcesses(t *testing.T) {
	input := strings.Join([]string{
		",bytes_in,bytes_out,",
		"UURemote.10,1000,1000,",
		"UURemoteServer.20,0,0,",
		"Safari.30,0,0,",
		",bytes_in,bytes_out,",
		"UURemote.10,1000,1000,",
		"UURemoteServer.20,2048,204800,",
		"Safari.30,0,99999999,",
		",bytes_in,bytes_out,",
	}, "\n")
	clock := time.Unix(100, 0)
	now := func() time.Time { clock = clock.Add(time.Second); return clock }
	ch := make(chan Sample, 4)
	_ = readSamples(context.Background(), strings.NewReader(input),
		func() []string { return []string{"UURemote"} }, func() int { return 3 }, ch, now)
	close(ch)
	var got []Sample
	for s := range ch {
		got = append(got, s)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 sample, got %d", len(got))
	}
	if got[0].UploadKBps != 200 || got[0].DownKBps != 2 || got[0].Processes != 2 || got[0].Conns != 3 {
		t.Fatalf("bad sample %+v", got[0])
	}
}

func TestCountConnLines(t *testing.T) {
	out := `COMMAND    PID USER   FD   TYPE DEVICE SIZE/OFF NODE NAME
UURemote  3158   4b   85u  IPv4 0x1      0t0  TCP 198.19.0.1:54436->198.0.2.164:443 (ESTABLISHED)
UURemoteS 3268   4b   63u  IPv4 0x2      0t0  UDP 192.168.1.5:5000->203.0.113.9:6000
UURemoteS 3268   4b   64u  IPv4 0x3      0t0  TCP *:7000 (LISTEN)
UURemoteS 3268   4b   65u  IPv4 0x4      0t0  TCP 127.0.0.1:1->127.0.0.1:2 (ESTABLISHED)
UURemoteS 3268   4b   66u  IPv4 0x5      0t0  UDP *:5353
`
	if n := countConnLines(out); n != 2 {
		t.Fatalf("want 2, got %d", n)
	}
}

func TestReadSamplesRefreshesPrefixesAtHeaders(t *testing.T) {
	// A PID can be reused by another name: sampling and rates remain keyed
	// by PID, with prefixes captured once per block, as before.
	const input = ",h\nOld.4,0,0\nOther.5,0,0\n,h\nOld.5,4096,4096\nNew.4,2048,1024,extra\n,h"
	calls := 0
	prefixes := func() []string {
		calls++
		if calls <= 2 {
			return []string{"Old"}
		}
		return []string{"New"}
	}
	at := time.Unix(1000, 0)
	samples := make(chan Sample, 2)
	_ = readSamples(context.Background(), strings.NewReader(input), prefixes, func() int { return 1 }, samples, func() time.Time { at = at.Add(time.Second); return at })
	if len(samples) != 1 {
		t.Fatalf("got %d samples", len(samples))
	}
	got := <-samples
	if got.Processes != 1 || got.UploadKBps != 1 || got.DownKBps != 2 || calls != 4 {
		t.Fatalf("mismatched filtering or sample boundary: %+v, calls=%d", got, calls)
	}
}
