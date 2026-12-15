package config

import (
	"reflect"
	"testing"
)

func TestParseValidConfig(t *testing.T) {
	got, err := Parse(`# Linutil-compatible config
auto_execute = ["Firefox", "Steam", "Fastfetch"]
skip_confirmation = true
size_bypass = false
`)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.AutoExecute, []string{"Firefox", "Steam", "Fastfetch"}) {
		t.Fatalf("auto_execute = %#v", got.AutoExecute)
	}
	if !got.SkipConfirmation || got.SizeBypass {
		t.Fatalf("unexpected flags: %#v", got)
	}
}

func TestParseQuotedHashAndEscapes(t *testing.T) {
	got, err := Parse("auto_execute = [\"Item #1\", \"A\\\\B\"]\n")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.AutoExecute, []string{"Item #1", "A\\B"}) {
		t.Fatalf("auto_execute = %#v", got.AutoExecute)
	}
}

func TestParseRejectsUnknownKeysAndMalformedValues(t *testing.T) {
	for _, input := range []string{
		"unknown = true",
		"skip_confirmation = yes",
		"auto_execute = [Firefox]",
		"auto_execute = [\"one\",]",
		"skip_confirmation = true\nskip_confirmation = false",
	} {
		if _, err := Parse(input); err == nil {
			t.Errorf("expected %q to be rejected", input)
		}
	}
}
