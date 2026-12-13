package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sandbox(t *testing.T) setup {
	t.Helper()
	open := func() *os.Root {
		r, e := os.OpenRoot(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { r.Close() })
		return r
	}
	a := setup{store{open(), ".state"}, open(), catalog{{"sample", "", []asset{{"theme", "config/theme"}}}}}
	put(t, a.source, "theme", "new")
	return a
}
func put(t *testing.T, r *os.Root, p, s string) {
	t.Helper()
	if err := r.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := r.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
}
func expect(t *testing.T, r *os.Root, p, want string) {
	t.Helper()
	got, e := r.ReadFile(p)
	if e != nil || string(got) != want {
		t.Fatalf("%s: %q, %v", p, got, e)
	}
}
func execute(t *testing.T, a setup, args string, success bool) {
	t.Helper()
	e := a.run(strings.Fields(args), bufio.NewReader(strings.NewReader("")), false)
	if (e == nil) != success {
		t.Fatalf("%s: %v", args, e)
	}
}
func TestLifecycle(t *testing.T) {
	a := sandbox(t)
	put(t, a.home, "config/theme", "original")
	execute(t, a, "install sample --yes", false)
	execute(t, a, "install sample --replace --dry-run", true)
	execute(t, a, "install sample --replace", false)
	expect(t, a.home, "config/theme", "original")
	if _, e := a.home.Stat(a.state); !os.IsNotExist(e) {
		t.Fatal("preview wrote state")
	}
	execute(t, a, "install sample --yes --replace", true)
	expect(t, a.home, "config/theme", "new")
	execute(t, a, "install sample --yes", true)
	execute(t, a, "status", true)
	put(t, a.source, "theme", "upgrade")
	execute(t, a, "update sample --yes", true)
	expect(t, a.home, "config/theme", "upgrade")
	put(t, a.home, "config/theme", "user")
	for _, cmd := range []string{"install sample --replace --yes", "update sample --yes", "uninstall sample --yes"} {
		execute(t, a, cmd, false)
	}
	expect(t, a.home, "config/theme", "user")
	put(t, a.home, "config/theme", "upgrade")
	execute(t, a, "uninstall sample --yes", true)
	expect(t, a.home, "config/theme", "original")
}
func TestWizardAndInvalidInputs(t *testing.T) {
	a := sandbox(t)
	for _, cmd := range []string{"install", "install --yes unknown", "install sample sample --yes", "uninstall --yes", "update sample --replace"} {
		execute(t, a, cmd, false)
	}
	if e := a.run(nil, bufio.NewReader(strings.NewReader("\nsample\ny\n")), false); e != nil {
		t.Fatal(e)
	}
	execute(t, a, "uninstall sample --yes", true)
	if _, e := a.home.Stat("config/theme"); !os.IsNotExist(e) {
		t.Fatal("uninstall left file")
	}
}
func TestConflictRollsBack(t *testing.T) {
	a := sandbox(t)
	changes, e := a.plan("install", a.items, false)
	if e != nil {
		t.Fatal(e)
	}
	put(t, a.home, a.manifest(), "concurrent")
	if a.commit(changes) == nil {
		t.Fatal("missed conflict")
	}
	if _, e = a.home.Stat("config/theme"); !os.IsNotExist(e) {
		t.Fatal("partial transaction")
	}
	expect(t, a.home, a.manifest(), "concurrent")
}
func TestRecover(t *testing.T) {
	a := sandbox(t)
	changes, e := a.plan("install", a.items, false)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(changes)
	put(t, a.home, a.journal(), string(b))
	put(t, a.home, "config/theme", "new")
	execute(t, a, "install sample --yes", false)
	execute(t, a, "recover --yes", true)
	if _, e := a.home.Stat("config/theme"); !os.IsNotExist(e) {
		t.Fatal("recovery left file")
	}
}
func TestLinksAndEscape(t *testing.T) {
	a := sandbox(t)
	if _, e := read(a.home, "../outside"); e == nil {
		t.Fatal("escaped")
	}
	if e := a.home.Mkdir("real", 0700); e != nil {
		t.Fatal(e)
	}
	if e := a.home.Symlink("real", "config"); e != nil {
		t.Skip(e)
	}
	execute(t, a, "install sample --yes --replace", false)
}
func TestCatalogs(t *testing.T) {
	for _, platform := range []string{"windows", "linux"} {
		t.Run(platform, func(t *testing.T) {
			a := sandbox(t)
			a.items = components(platform, "Roaming", "Local")
			for _, item := range a.items {
				for _, asset := range item.files {
					put(t, a.source, asset.source, "__MOONSTICE_BATTERY_SCRIPT__")
				}
				execute(t, a, "install "+item.name+" --yes", true)
			}
			if platform == "windows" {
				expect(t, a.home, filepath.FromSlash(".config/yasb/config.yaml"), strings.ReplaceAll(filepath.Join(a.home.Name(), ".config/yasb/battery-status.ps1"), "'", "''"))
			}
			for _, item := range a.items {
				execute(t, a, "uninstall "+item.name+" --yes", true)
			}
		})
	}
}

func TestUnownedIdenticalAndEmpty(t *testing.T) {
	a := sandbox(t)
	put(t, a.home, "config/theme", "new")
	execute(t, a, "install sample --yes", true)
	execute(t, a, "uninstall sample --yes", true)
	expect(t, a.home, "config/theme", "new")
	put(t, a.home, "config/theme", "")
	execute(t, a, "install sample --replace --yes", true)
	execute(t, a, "uninstall sample --yes", true)
	expect(t, a.home, "config/theme", "")
}

func TestRefuseDamagedState(t *testing.T) {
	a := sandbox(t)
	put(t, a.home, a.manifest(), "null")
	execute(t, a, "install sample --yes", false)
	if _, e := a.home.Stat("config/theme"); !os.IsNotExist(e) {
		t.Fatal("invalid state allowed a write")
	}
}

func TestInterruptedRecoveryProtectsEdits(t *testing.T) {
	a := sandbox(t)
	changes, e := a.plan("install", a.items, false)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(changes)
	put(t, a.home, a.journal(), string(b))
	put(t, a.home, "config/theme", "subsequent edit")
	execute(t, a, "recover --yes", false)
	expect(t, a.home, "config/theme", "subsequent edit")
	expect(t, a.home, a.journal(), string(b))
}
