package docs

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

const (
	ProfilePrefix = "Table summary of "
	profileBytes  = 3200
	maxDistinct   = 500
	topValues     = 6
)

type column struct {
	name     string
	filled   int
	numeric  int
	min, max float64
	sum      float64
	counts   map[string]int
	overflow bool
	first    string
	last     string
}

func (c *column) add(v string) {
	v = strings.TrimSpace(v)
	if v == "" {
		return
	}
	if c.filled == 0 {
		c.first = v
	}
	c.last = v
	c.filled++
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		if c.numeric == 0 || f < c.min {
			c.min = f
		}
		if c.numeric == 0 || f > c.max {
			c.max = f
		}
		c.sum += f
		c.numeric++
	}
	if c.overflow {
		return
	}
	if _, ok := c.counts[v]; !ok && len(c.counts) >= maxDistinct {
		c.overflow = true
		c.counts = nil
		return
	}
	c.counts[v]++
}

func isTable(name string) (comma rune, ok bool) {
	switch strings.ToLower(name[strings.LastIndex(name, ".")+1:]) {
	case "csv":
		return ',', true
	case "tsv":
		return '\t', true
	}
	return 0, false
}

// Profile describes a whole CSV or TSV file in a few lines: its size, its
// columns, and what values they hold. It returns "" if the file is not a table.
func Profile(name string, data []byte) string {
	if !strings.Contains(name, ".") {
		return ""
	}
	comma, ok := isTable(name)
	if !ok {
		return ""
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = comma
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	header, err := r.Read()
	if err != nil || len(header) == 0 {
		return ""
	}
	cols := make([]*column, len(header))
	for i, h := range header {
		cols[i] = &column{name: strings.TrimSpace(h), counts: map[string]int{}}
	}
	rows := 0
	var sample [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		rows++
		if rows <= 3 {
			sample = append(sample, rec)
		}
		for i, v := range rec {
			if i < len(cols) {
				cols[i].add(v)
			}
		}
	}
	if rows == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s%s: %s data rows, %d columns. These figures cover every row of the file.\n", ProfilePrefix, name, group(rows), len(cols))
	for _, c := range cols {
		if c.filled == 0 {
			fmt.Fprintf(&b, "- %s: empty\n", c.name)
			continue
		}
		missing := rows - c.filled
		switch {
		case c.numeric*10 >= c.filled*9:
			fmt.Fprintf(&b, "- %s (number): min %s, max %s, average %s", c.name, num(c.min), num(c.max), num(c.sum/float64(c.numeric)))
		case c.overflow:
			fmt.Fprintf(&b, "- %s (text, many different values): first %q, last %q", c.name, clip(c.first), clip(c.last))
		default:
			fmt.Fprintf(&b, "- %s (text, %d different values): %s", c.name, len(c.counts), top(c.counts))
			if len(c.counts) > topValues {
				fmt.Fprintf(&b, "; first %q, last %q", clip(c.first), clip(c.last))
			}
		}
		if missing > 0 {
			fmt.Fprintf(&b, "; %s rows empty", group(missing))
		}
		b.WriteString("\n")
	}
	b.WriteString("First rows:\n")
	for _, rec := range sample {
		b.WriteString(clip(strings.Join(rec, string(comma))) + "\n")
	}
	out := b.String()
	if len(out) > profileBytes {
		out = out[:profileBytes]
	}
	return out
}

func top(counts map[string]int) string {
	type kv struct {
		k string
		n int
	}
	list := make([]kv, 0, len(counts))
	for k, n := range counts {
		list = append(list, kv{k, n})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].n != list[j].n {
			return list[i].n > list[j].n
		}
		return list[i].k < list[j].k
	})
	parts := []string{}
	for i, e := range list {
		if i == topValues {
			break
		}
		parts = append(parts, fmt.Sprintf("%s (%s)", clip(e.k), group(e.n)))
	}
	return "most common " + strings.Join(parts, ", ")
}

func clip(s string) string {
	if r := []rune(s); len(r) > 60 {
		return string(r[:60]) + "..."
	}
	return s
}

func num(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

func group(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
