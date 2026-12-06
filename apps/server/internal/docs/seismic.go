package docs

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const (
	MaxSeismicBytes = 1 << 30

	segyTextBytes   = 3200
	segyBinaryBytes = 400
	segyTraceHeader = 240
	traceSamples    = 1500
)

var ErrTooBigSeismic = errors.New("This file is larger than 1 GB.")
var ErrSegy = errors.New("This does not look like a SEG-Y file. Its headers could not be read.")

func IsSeismic(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".sgy", ".segy":
		return true
	}
	return false
}

func formatInfo(code int) (size int, name string) {
	switch code {
	case 1:
		return 4, "4-byte IBM float"
	case 2:
		return 4, "4-byte integer"
	case 3:
		return 2, "2-byte integer"
	case 5:
		return 4, "4-byte IEEE float"
	case 8:
		return 1, "1-byte integer"
	}
	return 0, ""
}

func ibmFloat(v uint32) float64 {
	if v&0x7fffffff == 0 {
		return 0
	}
	sign := 1.0
	if v>>31 == 1 {
		sign = -1
	}
	exp := int((v>>24)&0x7f) - 64
	frac := float64(v&0xffffff) / float64(1<<24)
	return sign * frac * math.Pow(16, float64(exp))
}

func sample(buf []byte, format int, order binary.ByteOrder) float64 {
	switch format {
	case 1:
		return ibmFloat(order.Uint32(buf))
	case 2:
		return float64(int32(order.Uint32(buf)))
	case 3:
		return float64(int16(order.Uint16(buf)))
	case 5:
		return float64(math.Float32frombits(order.Uint32(buf)))
	case 8:
		return float64(int8(buf[0]))
	}
	return 0
}

func textHeader(raw []byte) string {
	ebcdic := 0
	for _, b := range raw {
		if b >= 0xC1 && b <= 0xE9 || b == 0x40 {
			ebcdic++
		}
	}
	text := string(raw)
	if ebcdic > len(raw)/3 {
		if decoded, err := charmap.CodePage037.NewDecoder().String(string(raw)); err == nil {
			text = decoded
		}
	}
	var lines []string
	for i := 0; i+80 <= len(text); i += 80 {
		line := strings.TrimRight(strings.Map(func(r rune) rune {
			if r < 32 || r > 126 {
				return ' '
			}
			return r
		}, text[i:i+80]), " ")
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

type traceStats struct {
	min, max, sum, sumSq float64
	count                int64
	dead                 int
	traces               int
}


func SegySummary(name string, r io.ReaderAt, size int64) (string, error) {
	if size < segyTextBytes+segyBinaryBytes+segyTraceHeader {
		return "", ErrSegy
	}
	head := make([]byte, segyTextBytes+segyBinaryBytes)
	if _, err := r.ReadAt(head, 0); err != nil {
		return "", ErrSegy
	}
	bin := head[segyTextBytes:]

	var order binary.ByteOrder = binary.BigEndian
	read := func(o binary.ByteOrder) (interval, samples, format, revision, extended int) {
		return int(o.Uint16(bin[16:])), int(o.Uint16(bin[20:])), int(o.Uint16(bin[24:])),
			int(o.Uint16(bin[300:])), int(int16(o.Uint16(bin[304:])))
	}
	interval, samples, format, revision, extended := read(order)
	if bytesPer, _ := formatInfo(format); bytesPer == 0 || samples == 0 {
		order = binary.LittleEndian
		interval, samples, format, revision, extended = read(order)
	}
	bytesPer, formatName := formatInfo(format)
	if bytesPer == 0 || samples == 0 {
		return "", ErrSegy
	}
	if extended < 0 {
		extended = 0
	}

	traceBytes := int64(segyTraceHeader + samples*bytesPer)
	dataStart := int64(segyTextBytes+segyBinaryBytes) + int64(extended)*segyTextBytes
	if size <= dataStart {
		return "", ErrSegy
	}
	traces := (size - dataStart) / traceBytes
	if traces == 0 {
		return "", ErrSegy
	}

	var stats traceStats
	stats.min, stats.max = math.Inf(1), math.Inf(-1)
	type key struct{ inline, xline int32 }
	var first, last key
	var minIn, maxIn, minX, maxX int32 = math.MaxInt32, math.MinInt32, math.MaxInt32, math.MinInt32
	buf := make([]byte, traceBytes)
	step := max(int64(1), traces/traceSamples)
	for i := int64(0); i < traces; i += step {
		if _, err := r.ReadAt(buf, dataStart+i*traceBytes); err != nil {
			break
		}
		in := int32(order.Uint32(buf[188:]))
		xl := int32(order.Uint32(buf[192:]))
		if stats.traces == 0 {
			first = key{in, xl}
		}
		last = key{in, xl}
		minIn, maxIn = min(minIn, in), max(maxIn, in)
		minX, maxX = min(minX, xl), max(maxX, xl)
		stats.traces++
		flat := true
		var prev float64
		for s := 0; s < samples; s++ {
			v := sample(buf[segyTraceHeader+s*bytesPer:], format, order)
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			if s > 0 && v != prev {
				flat = false
			}
			prev = v
			stats.min, stats.max = math.Min(stats.min, v), math.Max(stats.max, v)
			stats.sum += v
			stats.sumSq += v * v
			stats.count++
		}
		if flat {
			stats.dead++
		}
	}
	if stats.traces == 0 || stats.count == 0 {
		return "", ErrSegy
	}

	endian := "big-endian"
	if order == binary.LittleEndian {
		endian = "little-endian"
	}
	mean := stats.sum / float64(stats.count)
	rms := math.Sqrt(stats.sumSq / float64(stats.count))
	record := float64(samples-1) * float64(interval) / 1000

	var b strings.Builder
	fmt.Fprintf(&b, "%s%s: a SEG-Y seismic file, %.0f MB.\n", ProfilePrefix, name, float64(size)/(1<<20))
	fmt.Fprintf(&b, "- Traces: %s. Samples per trace: %s. Sample interval: %s microseconds (%s ms per trace).\n",
		group(int(traces)), group(samples), group(interval), num(record))
	fmt.Fprintf(&b, "- Sample format: %s, %s. SEG-Y revision code: %d.\n", formatName, endian, revision)
	fmt.Fprintf(&b, "- Trace headers (inline / crossline): first trace %d / %d, last trace read %d / %d. Inline range %d to %d, crossline range %d to %d.\n",
		first.inline, first.xline, last.inline, last.xline, minIn, maxIn, minX, maxX)
	fmt.Fprintf(&b, "- Amplitudes, from %s evenly spaced traces (not all %s): min %s, max %s, mean %s, RMS %s. %d of those traces were flat (dead).\n",
		group(stats.traces), group(int(traces)), num(stats.min), num(stats.max), num(mean), num(rms), stats.dead)
	if text := textHeader(head[:segyTextBytes]); text != "" {
		b.WriteString("Textual header written by the survey team:\n" + text + "\n")
	}
	out := b.String()
	if len(out) > profileBytes {
		out = out[:profileBytes]
	}
	return out, nil
}
