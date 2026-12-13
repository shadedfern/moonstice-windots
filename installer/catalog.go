package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func relative(home, dir string) (string, error) {
	path, err := filepath.Rel(home, dir)
	if err != nil || !filepath.IsLocal(path) || path == "." {
		return "", fmt.Errorf("expected a directory under %s, got %s", home, dir)
	}
	return filepath.ToSlash(path), nil
}

func components(platform, config, local string) catalog {
	win := platform == "windows"
	imports := "Solstice/Imports/"
	if win {
		imports = "Moonstice/Imports/"
	}
	var items catalog
	add := func(name, hint string, files ...asset) { items = append(items, component{name, hint, files}) }
	if win {
		add("yasb", "Reload YASB from the tray.",
			asset{"yasb/config.yaml", ".config/yasb/config.yaml"},
			asset{"yasb/styles.css", ".config/yasb/styles.css"},
			asset{"yasb/battery-status.ps1", ".config/yasb/battery-status.ps1"})
		add("terminal", "Merge appearance.json in Windows Terminal as described in README.md.",
			asset{"terminal/appearance.json", imports + "terminal/appearance.json"})
		add("starship", "Enable Starship in your PowerShell profile.",
			asset{"terminal/starship.toml", ".config/starship.toml"})
		add("hotkeys", "Start whkd manually after reviewing the bindings.",
			asset{"hotkeys/whkdrc", ".config/moonstice-hotkeys/whkdrc"},
			asset{"hotkeys/window-action.ps1", ".config/moonstice-hotkeys/window-action.ps1"})
		add("zed", "Choose Lunar Graphite in the theme picker.", asset{"apps/zed/moonstice.json", config + "/Zed/themes/moonstice.json"})
		add("nvim", "Run :colorscheme moonstice.", asset{"apps/nvim/colors/moonstice.lua", local + "/nvim/colors/moonstice.lua"})
		add("vscode", "Use Extensions: Install from VSIX and choose Lunar Graphite.", asset{"apps/Moonstice.vsix", imports + "Moonstice.vsix"})
		add("vesktop", "Enable Lunar Graphite in Vencord Themes.", asset{"apps/vesktop/Moonstice.theme.css", config + "/vesktop/themes/Moonstice.theme.css"})
		add("obsidian", "Copy into your vault's snippets folder and enable Moonstice.", asset{"apps/obsidian/Moonstice.css", imports + "obsidian/Moonstice.css"})
		add("zen", "Import Moonstice.css from userChrome.css in your chosen profile.", asset{"apps/zen/Moonstice.css", imports + "zen/Moonstice.css"})
	} else {
		add("zed", "Choose Solstice in the theme picker.", asset{"apps/zed/themes/solstice.json", config + "/zed/themes/solstice.json"})
		add("nvim", "Review init.lua and restart Neovim.", asset{"apps/nvim/init.lua", config + "/nvim/init.lua"})
		add("vscode", "Merge settings and review extension recommendations.",
			asset{"apps/vscode/settings.json", imports + "vscode/settings.json"},
			asset{"apps/vscode/extensions.json", imports + "vscode/extensions.json"})
		add("vesktop", "Enable Solstice in Vencord Themes.", asset{"apps/vesktop/Solstice.theme.css", config + "/vesktop/themes/Solstice.theme.css"})
		add("obsidian", "Copy into your vault's snippets folder and enable Solstice.", asset{"apps/obsidian/vault/.obsidian/snippets/Solstice.css", imports + "obsidian/Solstice.css"})
		add("zen", "Merge these styles in your chosen Zen profile.",
			asset{"apps/zen/chrome/userChrome.css", imports + "zen/userChrome.css"},
			asset{"apps/zen/chrome/userContent.css", imports + "zen/userContent.css"})
	}
	for _, pair := range [][2]string{{"telegram", ".tdesktop-theme"}, {"thunderbird", ".xpi"}} {
		name := strings.Split(imports, "/")[0] + pair[1]
		add(pair[0], "Open "+name+" in the app and confirm the theme.", asset{"apps/" + pair[0] + "/" + name, imports + name})
	}
	return items
}

func available(root *os.Root, items catalog) catalog {
	var out catalog
	for _, item := range items {
		if item.name == "terminal" {
			if _, err := root.Stat("terminal/settings.json"); err != nil {
				continue
			}
		}
		if _, err := root.Stat(filepath.FromSlash(item.files[0].source)); err == nil {
			out = append(out, item)
		}
	}
	return out
}
