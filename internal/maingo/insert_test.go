package maingo

import (
	"strings"
	"testing"
)

const base = "func main() {\n\tdb := setupGorm(app, appLogger)\n\tdefer db.Close()\n\n\t// Register your modules here:\n\tif err := app.Listen(); err != nil {\n\t}\n}\n"

func insert(content, marker, line string) string {
	return InsertBefore(content, strings.Index(content, marker), line)
}

func TestInsertBefore_GroupsRepeatedCalls(t *testing.T) {
	c := insert(base, "\tif err := app.Listen()", "\tapp.Use(users.NewModule(appLogger))")
	c = insert(c, "\tif err := app.Listen()", "\tapp.Use(orders.NewModule(appLogger))")
	want := "\t// Register your modules here:\n\tapp.Use(users.NewModule(appLogger))\n\tapp.Use(orders.NewModule(appLogger))\n\n\tif err"
	if !strings.Contains(c, want) {
		t.Fatalf("modules not grouped:\n%s", c)
	}
}

func TestInsertBefore_RegisterWithPanelGroup(t *testing.T) {
	c := "\tpanel := setupDevPanel(app)\n\tdefer panel.Shutdown()\n\n\t// Register your modules here:\n"
	c = insert(c, "\t// Register your modules here:", "\tdb.RegisterWithPanel(panel)")
	c = insert(c, "\t// Register your modules here:", "\tjwtProvider.RegisterWithPanel(panel)")
	want := "defer panel.Shutdown()\n\n\tdb.RegisterWithPanel(panel)\n\tjwtProvider.RegisterWithPanel(panel)\n\n\t// Register"
	if !strings.Contains(c, want) {
		t.Fatalf("registrations not grouped:\n%q", c)
	}
}

func TestInsertBefore_SetupBlocksKeepBlankLine(t *testing.T) {
	c := insert(base, "\t// Register your modules here:", "\tjwtProvider := setupJWT(app, appLogger)\n\t_ = jwtProvider")
	if !strings.Contains(c, "defer db.Close()\n\n\tjwtProvider := setupJWT(app, appLogger)\n\t_ = jwtProvider\n\n\t// Register") {
		t.Fatalf("setup block not separated:\n%s", c)
	}
	// A different call after a setup block is not glued to it.
	c = insert(c, "\t// Register your modules here:", "\tdb.RegisterWithPanel(panel)")
	if !strings.Contains(c, "_ = jwtProvider\n\n\tdb.RegisterWithPanel(panel)\n\n") {
		t.Fatalf("unrelated call glued:\n%s", c)
	}
}
