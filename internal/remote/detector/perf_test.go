package detector

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

// Two nettop samples per replay. Exercise the scanner, prefix filtering,
// rates and sample delivery together rather than benchmarking a split alone.
func BenchmarkReadSamples(b *testing.B) {
	for _, other := range []int{0, 32, 256} {
		b.Run(fmt.Sprintf("%d-background", other), func(b *testing.B) {
			var buf strings.Builder
			for sec := 0; sec < 2; sec++ {
				buf.WriteString(",bytes_in,bytes_out,\n")
				fmt.Fprintf(&buf, "UURemoteServer.80,%d,%d,\n", 1024*sec, 1024*5*sec)
				for j := 0; j < other; j++ {
					fmt.Fprintf(&buf, "com.apple.helper.%d,%d,%d,\n", 200+j, 123456+j, 345678+j)
				}
			}
			buf.WriteString(",bytes_in,bytes_out,")
			input := buf.String()
			ch := make(chan Sample, 1)
			pfx := []string{"UURemote"}
			var r strings.Reader
			b.SetBytes(int64(len(input)))
			b.ReportAllocs()
			for b.Loop() {
				at := time.Unix(1000, 0)
				r.Reset(input)
				err := readSamples(context.Background(), &r, func() []string { return pfx }, func() int { return 2 }, ch, func() time.Time { at = at.Add(time.Second); return at })
				s := <-ch
				if err != io.ErrUnexpectedEOF || s.Processes != 1 || s.UploadKBps != 5 || s.DownKBps != 1 || s.Conns != 2 {
					b.Fatalf("unexpected replay: %+v %v", s, err)
				}
			}
		})
	}
}
