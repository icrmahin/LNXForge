package pkgmgr

import (
	"reflect"
	"testing"
)

func TestThemeBuildDependenciesByPackageManager(t *testing.T) {
	cases := map[string][]string{
		"apt": {"gtk2-engines-murrine", "libglib2.0-dev", "libxml2-utils", "sassc"},
		"dnf": {"glib2-devel", "gtk-murrine-engine", "libxml2", "sassc"},
		"pacman": {"glib2", "gtk-engine-murrine", "sassc"},
		"zypper": {"glib2-devel", "gtk2-engine-murrine", "libxml2-tools", "sassc"},
	}
	for manager, want := range cases {
		got := ThemeBuildDependencies(manager)
		if !reflect.DeepEqual(got, want) { t.Errorf("%s dependencies = %#v; want %#v", manager, got, want) }
	}
}
