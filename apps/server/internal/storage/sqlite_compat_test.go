package storage

import (
	"database/sql"
	"encoding/binary"
	"math"
	"math/rand"
	"path/filepath"
	"slices"
	"testing"

	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"
)

const (
	dims = 768
	topK = 5
)

func openDB(tb testing.TB) *sql.DB {
	tb.Helper()
	db, err := sql.Open("sqlite", filepath.Join(tb.TempDir(), "test.db"))
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	mustExec(tb, db, `PRAGMA journal_mode=WAL`)
	return db
}

func mustExec(tb testing.TB, db *sql.DB, query string, args ...any) {
	tb.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		tb.Fatalf("%s: %v", query, err)
	}
}

func encode(v []float32) []byte {
	b := make([]byte, 4*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(x))
	}
	return b
}

func unitVectors(n int, seed int64) [][]float32 {
	r := rand.New(rand.NewSource(seed))
	out := make([][]float32, n)
	for i := range out {
		v := make([]float32, dims)
		var sum float64
		for j := range v {
			x := r.NormFloat64()
			v[j] = float32(x)
			sum += x * x
		}
		norm := float32(math.Sqrt(sum))
		for j := range v {
			v[j] /= norm
		}
		out[i] = v
	}
	return out
}

func loadVectors(tb testing.TB, db *sql.DB, vectors [][]float32) {
	tb.Helper()
	mustExec(tb, db, `CREATE VIRTUAL TABLE vec_chunks USING vec0(
		chunk_id INTEGER PRIMARY KEY, embedding float[768] distance_metric=cosine)`)
	tx, err := db.Begin()
	if err != nil {
		tb.Fatal(err)
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO vec_chunks(chunk_id, embedding) VALUES (?, ?)`)
	if err != nil {
		tb.Fatal(err)
	}
	defer stmt.Close()
	for i, v := range vectors {
		if _, err := stmt.Exec(i+1, encode(v)); err != nil {
			tb.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		tb.Fatal(err)
	}
}

func searchSQL(tb testing.TB, db *sql.DB, query []float32) []int {
	tb.Helper()
	rows, err := db.Query(`SELECT chunk_id FROM vec_chunks
		WHERE embedding MATCH ? AND k = ? ORDER BY distance`, encode(query), topK)
	if err != nil {
		tb.Fatal(err)
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			tb.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		tb.Fatal(err)
	}
	return ids
}

func searchGo(vectors [][]float32, query []float32) []int {
	type hit struct {
		id    int
		score float32
	}
	best := make([]hit, 0, topK+1)
	for i, v := range vectors {
		var score float32
		for j, x := range v {
			score += x * query[j]
		}
		if len(best) == topK && score <= best[topK-1].score {
			continue
		}
		at := len(best)
		for at > 0 && best[at-1].score < score {
			at--
		}
		best = slices.Insert(best, at, hit{i + 1, score})
		best = best[:min(len(best), topK)]
	}
	ids := make([]int, len(best))
	for i, h := range best {
		ids[i] = h.id
	}
	return ids
}

func TestKeywordSearch(t *testing.T) {
	db := openDB(t)
	mustExec(t, db, `CREATE VIRTUAL TABLE fts USING fts5(body)`)
	mustExec(t, db, `INSERT INTO fts(rowid, body) VALUES
		(1, 'The methodology uses retrieval augmented generation'),
		(2, 'Results are reported in table four')`)
	var id int
	if err := db.QueryRow(`SELECT rowid FROM fts WHERE fts MATCH ? ORDER BY bm25(fts)`,
		"methodology").Scan(&id); err != nil {
		t.Fatal(err)
	}
	if id != 1 {
		t.Fatalf("got row %d, want 1", id)
	}
}

func TestVectorSearchMatchesExactSearch(t *testing.T) {
	db := openDB(t)
	var version string
	if err := db.QueryRow(`SELECT vec_version()`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	t.Logf("sqlite-vec %s", version)

	vectors := unitVectors(2000, 1)
	loadVectors(t, db, vectors)
	for _, q := range unitVectors(20, 2) {
		if got, want := searchSQL(t, db, q), searchGo(vectors, q); !slices.Equal(got, want) {
			t.Fatalf("sqlite-vec returned %v, exact search %v", got, want)
		}
	}

	mustExec(t, db, `DELETE FROM vec_chunks WHERE chunk_id = 1`)
	if slices.Contains(searchSQL(t, db, vectors[0]), 1) {
		t.Fatal("deleted vector was still returned")
	}
}

func BenchmarkVectorSearch50k(b *testing.B) {
	vectors := unitVectors(50_000, 1)
	query := unitVectors(1, 2)[0]
	db := openDB(b)
	loadVectors(b, db, vectors)

	b.Run("sqlite-vec", func(b *testing.B) {
		for b.Loop() {
			searchSQL(b, db, query)
		}
	})
	b.Run("go-in-memory", func(b *testing.B) {
		for b.Loop() {
			searchGo(vectors, query)
		}
	})
}
