package doctor

import (
	"reflect"
	"testing"
)

func TestLocalReplaces(t *testing.T) {
	goMod := `module example.com/app

go 1.25

replace github.com/slice-soft/ss-keel-core => ../ss-keel-core

replace (
	github.com/slice-soft/ss-keel-gorm v1.8.0 => /home/me/ss-keel-gorm // local
	github.com/foo/bar => github.com/fork/bar v1.2.3
	example.com/win => C:\src\win
)
`
	got := localReplaces(goMod)
	want := []string{
		"github.com/slice-soft/ss-keel-core => ../ss-keel-core",
		"github.com/slice-soft/ss-keel-gorm => /home/me/ss-keel-gorm",
		`example.com/win => C:\src\win`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := localReplaces("module x\n\ngo 1.25\n"); len(got) != 0 {
		t.Fatalf("no replaces expected, got %v", got)
	}
}
