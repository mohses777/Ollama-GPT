package docs

import (
	"strings"
)

const (
	chunkSize    = 1200
	chunkOverlap = 150
)

type Piece struct {
	Page int
	Text string
}

func Chunk(pages []Page) []Piece {
	var out []Piece
	for _, p := range pages {
		for _, t := range split(p.Text, chunkSize, chunkOverlap) {
			out = append(out, Piece{Page: p.Number, Text: t})
		}
	}
	return out
}

func split(text string, size, overlap int) []string {
	r := []rune(strings.TrimSpace(text))
	var out []string
	for start := 0; start < len(r); {
		end := start + size
		if end >= len(r) {
			if piece := strings.TrimSpace(string(r[start:])); piece != "" {
				out = append(out, piece)
			}
			break
		}
		min := start + size*7/10
		cut := end
		for i := end; i > min; i-- {
			if r[i-1] == '\n' || (r[i-1] == ' ' && i > 1 && (r[i-2] == '.' || r[i-2] == '?' || r[i-2] == '!')) {
				cut = i
				break
			}
		}
		if cut == end {
			for i := end; i > min; i-- {
				if r[i-1] == ' ' {
					cut = i
					break
				}
			}
		}
		if piece := strings.TrimSpace(string(r[start:cut])); piece != "" {
			out = append(out, piece)
		}
		next := cut - overlap
		if next <= start {
			next = cut
		}
		start = next
	}
	return out
}
