// Command setup previews and applies independent desktop and application components.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var version = "dev"

const usage = `setup [list|status|install|update|uninstall|recover] [component ...] [options]
  No arguments       interactive wizard
  --dry-run          show paths without writing
  --yes              approve the displayed operation without prompting
  --replace          back up conflicting unmanaged files on install
  --version          show the build revision
  --help             show this help
Run "setup list" to see the components in this bundle.`

func ask(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", errors.New("input closed, cancelled")
	}
	return strings.TrimSpace(line), nil
}

func confirm(reader *bufio.Reader, yes bool) error {
	if yes {
		return nil
	}
	reply, err := ask(reader, "Proceed? [y/N] ")
	if err != nil {
		return err
	}
	if strings.EqualFold(reply, "y") || strings.EqualFold(reply, "yes") {
		return nil
	}
	return errors.New("cancelled")
}

func desktop(root, command string, dry, yes bool, r *bufio.Reader) error {
	if command == "status" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		_, err = os.Stat(filepath.Join(home, ".local/state/solstice/installation.json"))
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("desktop: available")
			return nil
		}
		if err == nil {
			fmt.Println("desktop: installed")
		}
		return err
	}
	run := func(preview bool) error {
		args := []string{"-B", "scripts/manage.py", command}
		if preview {
			args = append(args, "--dry-run")
		}
		cmd := exec.Command("python3", args...)
		cmd.Dir = root
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	if err := run(true); err != nil {
		return err
	}
	if dry {
		return nil
	}
	if err := confirm(r, yes); err != nil {
		return err
	}
	return run(false)
}

func (a setup) run(args []string, r *bufio.Reader, hasDesktop bool) error {
	var dry, yes, replace bool
	var words []string
	for _, arg := range args {
		switch arg {
		case "--dry-run":
			dry = true
		case "--yes":
			yes = true
		case "--replace":
			replace = true
		default:
			words = append(words, arg)
		}
	}
	if len(words) == 0 || words[0] == "list" {
		fmt.Printf("Setup %s · %s\n", version, a.home.Name())
		if hasDesktop {
			fmt.Println("desktop      Solstice for an existing ii and end4-pC installation (separate operation)")
		}
		for _, item := range a.items {
			fmt.Printf("%-12s %s\n", item.name, item.files[0].target)
		}
		if len(words) > 0 {
			return nil
		}
		line, err := ask(r, "Action [install/update/uninstall/status] (install): ")
		if err != nil {
			return err
		}
		if line == "" {
			line = "install"
		}
		targets, err := ask(r, "Components separated by spaces: ")
		if err != nil {
			return err
		}
		words = append([]string{line}, strings.Fields(targets)...)
	}
	cmd, names := words[0], words[1:]
	switch cmd {
	case "recover":
		if len(names) > 0 || dry || replace {
			return errors.New("usage: setup recover [--yes]")
		}
		fmt.Println("Restore files from the interrupted transaction.")
		if err := confirm(r, yes); err != nil {
			return err
		}
		return a.recover()
	case "status", "install", "update", "uninstall":
	default:
		return fmt.Errorf("unknown operation %q\n%s", cmd, usage)
	}
	if replace && cmd != "install" {
		return errors.New("--replace requires install")
	}
	if len(names) == 0 && cmd != "status" {
		return errors.New("choose one or more components from setup list")
	}
	if hasDesktop && len(names) == 1 && names[0] == "desktop" {
		if replace {
			return errors.New("--replace does not apply to desktop")
		}
		return desktop(a.source.Name(), cmd, dry, yes, r)
	}
	selected := a.items
	if len(names) > 0 {
		selected = nil
		for _, name := range names {
			found := false
			for _, item := range a.items {
				if item.name == name {
					selected = append(selected, item)
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("unknown or unavailable component %q, run desktop separately", name)
			}
		}
	}
	changes, err := a.plan(cmd, selected, replace)
	if err != nil {
		return err
	}
	if cmd == "status" {
		if hasDesktop && len(names) == 0 {
			return desktop(a.source.Name(), cmd, dry, yes, r)
		}
		return nil
	}
	if len(changes) == 0 {
		fmt.Println("No changes.")
		return nil
	}
	if dry {
		fmt.Println("Preview only.")
		return nil
	}
	if err = confirm(r, yes); err != nil {
		return err
	}
	if err = a.commit(changes); err != nil {
		return err
	}
	fmt.Println("Done. Original files and state:", filepath.Join(a.home.Name(), a.manifest()))
	if cmd != "uninstall" {
		for _, item := range selected {
			fmt.Println(item.name+":", item.hint)
		}
	}
	return nil
}

func start(args []string) error {
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h":
			fmt.Println(usage)
			return nil
		case "--version":
			fmt.Println(version)
			return nil
		}
	}
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		return errors.New("supported platforms: Linux and Windows")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	root := filepath.Dir(exe)
	if filepath.Base(root) == "bin" {
		root = filepath.Dir(root)
	}
	src, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer src.Close()
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	user, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer user.Close()
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	config, err := relative(home, cfg)
	if err != nil {
		return err
	}
	local, state := "", ".local/state/solstice-setup"
	if runtime.GOOS == "windows" {
		local, err = relative(home, os.Getenv("LOCALAPPDATA"))
		if err != nil {
			return err
		}
		state = filepath.Join(local, "Moonstice", "Setup")
	}
	items := available(src, components(runtime.GOOS, config, local))
	_, err = src.Stat("scripts/manage.py")
	hasDesktop := err == nil && runtime.GOOS == "linux"
	if !hasDesktop && len(items) == 0 {
		return errors.New("extract the full bundle before running setup")
	}
	a := setup{store{user, state}, src, items}
	return a.run(args, bufio.NewReader(os.Stdin), hasDesktop)
}

func main() {
	if err := start(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Setup:", err)
		os.Exit(1)
	}
}
