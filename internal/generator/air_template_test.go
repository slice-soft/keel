package generator

import (
	"testing"

	"github.com/spf13/viper"
)

// Air 1.64 deprecated build.bin and prints a warning on every start. Older
// versions ignore entrypoint and default to ./tmp/main, so the build output
// has to stay there.
func TestAirTemplateUsesEntrypoint(t *testing.T) {
	cfg := viper.New()
	cfg.SetConfigFile("templates/project/air.toml.tmpl")
	cfg.SetConfigType("toml")
	if err := cfg.ReadInConfig(); err != nil {
		t.Fatalf("the Air template is not valid TOML: %v", err)
	}

	if cfg.IsSet("build.bin") {
		t.Error("build.bin is deprecated; use build.entrypoint")
	}
	if got := cfg.GetStringSlice("build.entrypoint"); len(got) != 1 || got[0] != "./tmp/main" {
		t.Errorf("build.entrypoint = %v, want [./tmp/main]", got)
	}
	if got, want := cfg.GetString("build.cmd"), "go build -o ./tmp/main ./cmd"; got != want {
		t.Errorf("build.cmd = %q, want %q", got, want)
	}
}
