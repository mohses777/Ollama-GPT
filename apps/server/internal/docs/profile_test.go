package docs

import (
	"strings"
	"testing"
)

func TestProfileDescribesTheWholeTable(t *testing.T) {
	csv := "id,region,kwh\n1,Omsk,10\n2,Tomsk,20\n3,Omsk,30\n"
	got := Profile("energy.csv", []byte(csv))
	for _, want := range []string{ProfilePrefix + "energy.csv", "3 data rows", "min 10, max 30, average 20", "Omsk (2)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if Profile("notes.txt", []byte(csv)) != "" {
		t.Error("a text file should have no table summary")
	}
}
