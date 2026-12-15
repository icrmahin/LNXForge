package debloat

import (
	"testing"
)

func TestParseAPTAutoremoveCandidates(t *testing.T) {
	input := "NOTE: This is only a simulation!\nRemv libexample1 [1.0]\nRemv old-tool [2.0]\nConf libcurrent [3.0]\n"
	got := parseAPTOutput(input)
	if len(got) != 2 { t.Fatalf("got %#v", got) }
	if got[0].Name != "libexample1" || got[1].Name != "old-tool" { t.Fatalf("unexpected APT candidates: %#v", got) }
	for _, item := range got { if item.Source != "system" { t.Fatalf("unexpected source: %#v", item) } }
}

func TestParsePacmanOrphans(t *testing.T) {
	got := parseNames("libold\nold-tool\n")
	if len(got) != 2 || got[0] != "libold" || got[1] != "old-tool" { t.Fatalf("unexpected names: %#v", got) }
}

func TestParseNamesDropsBlankEntries(t *testing.T) {
	got := parseNames("\n  \n package \n")
	if len(got) != 1 || got[0] != "package" { t.Fatalf("unexpected parsed names: %#v", got) }
}
