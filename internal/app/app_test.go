package app

import (
	"reflect"
	"testing"
)

func TestParseGlobalOptions(t *testing.T) {
	options, remaining, err := parseGlobalOptions([]string{"--config", "setup.toml", "--skip-confirmation", "tasks", "list", "--size-bypass"})
	if err != nil {
		t.Fatal(err)
	}
	if options.configPath != "setup.toml" || !options.skipConfirmation || !options.sizeBypass {
		t.Fatalf("unexpected options: %#v", options)
	}
	if !reflect.DeepEqual(remaining, []string{"tasks", "list"}) {
		t.Fatalf("remaining args = %#v", remaining)
	}
}

func TestParseGlobalOptionsSupportsEqualsAndShortFlags(t *testing.T) {
	options, remaining, err := parseGlobalOptions([]string{"-c=custom.toml", "-y", "-s"})
	if err != nil {
		t.Fatal(err)
	}
	if options.configPath != "custom.toml" || !options.skipConfirmation || !options.sizeBypass {
		t.Fatalf("unexpected options: %#v", options)
	}
	if len(remaining) != 0 {
		t.Fatalf("unexpected remaining args: %#v", remaining)
	}
}

func TestParseGlobalOptionsRejectsMissingConfigPath(t *testing.T) {
	if _, _, err := parseGlobalOptions([]string{"--config"}); err == nil {
		t.Fatal("missing config path should be rejected")
	}
}
