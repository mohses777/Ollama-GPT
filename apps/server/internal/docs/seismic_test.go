package docs

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fakeSegy(traces, samples int) []byte {
	var b bytes.Buffer
	text := make([]byte, 3200)
	for i := range text {
		text[i] = 0x40
	}
	copy(text, []byte{0xC3, 0x40, 0xC1, 0xC2, 0xC3}) // EBCDIC "C ABC"
	b.Write(text)
	bin := make([]byte, 400)
	binary.BigEndian.PutUint16(bin[16:], 2000)
	binary.BigEndian.PutUint16(bin[20:], uint16(samples))
	binary.BigEndian.PutUint16(bin[24:], 5)
	b.Write(bin)
	for t := 0; t < traces; t++ {
		h := make([]byte, 240)
		binary.BigEndian.PutUint32(h[188:], uint32(100+t/10))
		binary.BigEndian.PutUint32(h[192:], uint32(200+t%10))
		b.Write(h)
		for s := 0; s < samples; s++ {
			var f [4]byte
			binary.BigEndian.PutUint32(f[:], math.Float32bits(float32(math.Sin(float64(s+t)/5)*100)))
			b.Write(f[:])
		}
	}
	return b.Bytes()
}

func TestSegySummary(t *testing.T) {
	data := fakeSegy(50, 200)
	got, err := SegySummary("line.sgy", bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{ProfilePrefix + "line.sgy", "Traces: 50", "Samples per trace: 200", "2,000 microseconds", "IEEE float", "Inline range 100 to 104", "crossline range 200 to 209", "C ABC"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if _, err := SegySummary("x.sgy", bytes.NewReader(make([]byte, 5000)), 5000); err == nil {
		t.Error("a file of zeros should be refused")
	}
}

func TestSegySummaryOfAHugeFileIsFast(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.sgy")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(fakeSegy(1, 1000))
	size := int64(750 << 20)
	if err := f.Truncate(size); err != nil {
		t.Skip("cannot make a sparse file")
	}
	start := time.Now()
	out, err := SegySummary("big.sgy", f, size)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("took %s", took)
	}
	if !strings.Contains(out, "750 MB") {
		t.Fatal(out)
	}
}
