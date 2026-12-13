# Moonstice for Windows 11

[Русский](README.ru.md) · [Screenshots](#screenshots) · [Desktop setup](#installation) · [App themes](apps/README.md) · [Restore](#restore-previous-settings) · [Credits](CREDITS.md) · [Think](https://github.com/shadedfern/limine-think) · [Solstice for Hyprland](https://github.com/shadedfern/solstice-dots)

Moonstice brings **Lunar Graphite** to Windows 11. The desktop pairs a YASB status bar with a floating taskbar, dark Explorer windows and an acrylic terminal. Eight optional app themes share the same graphite surfaces and silver accents.

I built Moonstice for my own laptop. These dotfiles reflect my daily setup, and I cannot guarantee that they will behave the same on other hardware, display scales, Windows builds, or mod versions. The repository is open to contributions. Fixes, ports to other setups, documentation improvements, and new ideas are welcome. Feel free to open an issue or submit a pull request.

The reference setup uses Windows 11 26H2, YASB 2.0.9, Windhawk 1.7.3, Windows Terminal 1.24, and Starship 1.27. See [Windows preferences](windows/preferences.json) for the build and appearance settings, and [the Windhawk manifest](windhawk/mods.json) for mod versions and enabled states.

## Quick start

Choose **moonstice-apps.zip** or **moonstice-desktop.zip** from [Releases](https://github.com/shadedfern/moonstice-windots/releases). Compare its SHA-256 with `SHA256SUMS`, extract the whole archive and run `.\Setup.cmd` as a regular user. Each archive supports x64 and ARM64.

Preview two themes from the apps bundle before writing any files.

```powershell
.\Setup.cmd install zed vesktop --dry-run
```

Remove `--dry-run` to apply. Run `update` from a fresh bundle or `uninstall` with the same component names. Setup keeps original files and stops on local edits. Undo manual imports inside each app.

Choose YASB, whkd files or the Starship preset independently. Setup stages a Terminal fragment. Windhawk and system preferences stay manual.

From a clone, run the same launcher with Go 1.25+ installed. Once a release is available, `.\installer\Get-Moonstice.ps1 apps` downloads and verifies the apps bundle. Substitute `desktop` for `apps` to get the desktop bundle.

[Commands and recovery](installer/README.md) · [Application guides](apps/README.md)

## Screenshots

![Moonstice desktop with the YASB bar and FrostyGlass dock](screenshots/desktop.png)

<details>
<summary>YASB Control Center, Calendar, Windows Terminal, and Windows Search</summary>

![YASB Control Center with quick actions, sliders, and power settings](screenshots/control-center.png)

![YASB calendar popup](screenshots/calendar.png)

![Windows Terminal with the Lunar Graphite theme](screenshots/terminal.png)

![Windows Search styled with Windhawk](screenshots/windows-search.png)

</details>

## Installation

Download and extract the repository ZIP or clone it with Git. Open PowerShell in the repository root. Start with one component and back up the files you plan to change. The YASB installer only manages the bar.

| Component | What it changes |
| --- | --- |
| [Windows and wallpaper](#wallpaper) | Dark mode, transparency and Moonlight background |
| [YASB](#yasb) | Status bar, battery indicator and Control Center |
| [Windhawk](#windhawk-and-file-explorer) | Taskbar, Start, notifications and Explorer |
| [Windows Terminal](#windows-terminal) | Palette, PowerShell profiles, [Starship](#starship-prompt) and [Winfetch](#optional-winfetch) |
| [Keyboard shortcuts](#optional-keyboard-shortcuts) | Four optional whkd bindings |
| [Application themes](#application-themes) | Individual styles and ready-to-use packages |

### Application themes

[Installation and rollback](apps/README.md) · [Инструкции на русском](apps/README.ru.md)

| App | Theme |
| --- | --- |
| [Vesktop](apps/README.md#vesktop) | [Local Vencord theme](apps/vesktop/Moonstice.theme.css) |
| [Telegram Desktop](apps/README.md#telegram-desktop) | [Chat theme and background](apps/telegram/Moonstice.tdesktop-theme) |
| [Thunderbird](apps/README.md#thunderbird) | [Static theme](apps/thunderbird/Moonstice.xpi) |
| [Obsidian](apps/README.md#obsidian) | [Vault CSS snippet](apps/obsidian/Moonstice.css) |
| [Zen](apps/README.md#zen) | [Browser chrome](apps/zen/Moonstice.css) |
| [Zed](apps/README.md#zed) | [Editor theme](apps/zed/moonstice.json) |
| [VS Code](apps/README.md#vs-code) | [Color theme extension](apps/Moonstice.vsix) |
| [Neovim](apps/README.md#neovim) | [Lua color scheme](apps/nvim/colors/moonstice.lua) |

The desktop screenshots document the reference setup. The new app themes still need a visual check on Windows 11.

### YASB

Install [YASB](https://github.com/amnweb/yasb/releases), [JetBrainsMono Nerd Font Propo](https://www.nerdfonts.com/font-downloads), and keep Windows’ Segoe Fluent Icons font available. Open PowerShell in the extracted repository directory and run the installer.

```powershell
.\yasb\Install.ps1
```

The installer sets up YASB. It backs up existing files, copies the configuration to `%USERPROFILE%\.config\yasb`, and writes the local path to the battery script. Start YASB or reload it from its tray menu. Check the centered clock, active-window label, graph beside the clock while audio plays, and the Control Center at the right edge.

### Windhawk and File Explorer

1. Install [Windhawk](https://windhawk.net/). Use [mods.json](windhawk/mods.json) to find the mod IDs and set their enabled states. You can apply one mod at a time.
2. In each mod, open **Advanced → Mod settings**. Use **Load** to back up your current settings. Copy the full contents of the matching file from `windhawk/`, including the braces, into that field and save. **Settings → Textual mode** uses YAML. The JSON files here belong in **Advanced → Mod settings**. To copy a preset directly to your clipboard, run this from the repository root.

   ```powershell
   Get-Content -Raw .\windhawk\windows-11-taskbar-styler.json | Set-Clipboard
   ```

3. If Advanced rejects a paste, use the mod’s **Settings** tab. For the dock, **Windows 11 Taskbar Styler → Theme** is **FrostyGlass**. For **Translucent Windows**, the global **Background effects** is **Acrylic (SystemBackdrop)**. Under **Process Rules**, the `explorer.exe` entry has **Windows theme custom rendering** and **Windows theme accent colorizer** off, and **Background effects** set to **Default**.
4. Open a new File Explorer window. Under **View → Show**, match Compact view, file name extensions, and hidden items to [Windows preferences](windows/preferences.json). In **Settings → Personalization → Colors**, use Dark mode and enable Transparency effects.

The File Explorer Styler and Taskbar Background Helper settings are included because the mods are installed. Both are disabled in this snapshot. Icon Resource Redirect is enabled on the reference machine and refers to **Catppuccin Lavender**. It is optional for the layout, and its icon assets are supplied by the mod rather than this repository.

### Windows Terminal

Install [Windows Terminal](https://github.com/microsoft/terminal), [PowerShell 7](https://github.com/PowerShell/PowerShell), and the regular **JetBrainsMono Nerd Font** family from the same font download used for YASB. The terminal reference profile uses that family. The bar uses **JetBrainsMono NFP**.

- To keep your existing profiles, open **Settings → Open JSON file** and merge [appearance.json](terminal/appearance.json). Merge entries in `profiles.list` by `guid`, and the Lunar Graphite entries in `schemes` and `themes` by name. Apply the top-level theme and tab settings for the reference window appearance.
- When upgrading from the previous preset, remove its `colorScheme`, `useAcrylic`, `opacity`, and `padding` entries from `profiles.defaults` after merging the profile entries.
- For the complete reference setup, back up your Terminal settings and use [settings.json](terminal/settings.json). This also carries the reference profiles, default profile, and keybindings.

The regular PowerShell profiles use Lunar Graphite with acrylic at 78% opacity. For administrative work, choose **PowerShell (Admin)** from the Terminal dropdown. It starts PowerShell 7 with elevation, the Campbell scheme, and an opaque background. Elevating the regular profile directly keeps that profile's Terminal appearance. The window frame and tab row use the application theme in both cases.

#### Starship prompt

Install [Starship](https://starship.rs/) and make sure `starship.exe` is on your `PATH`. Back up your existing configuration and copy [starship.toml](terminal/starship.toml) to `%USERPROFILE%\.config\starship.toml`, creating the directory if needed. If `STARSHIP_CONFIG` is set, use its path instead.

Open a regular PowerShell 7 tab and edit `$PROFILE`, creating the file if needed. Replace any previous Starship initializer with this block. For Windows PowerShell 5.1, repeat in its own tab and profile.

```powershell
$moonsticePrincipal = [Security.Principal.WindowsPrincipal]::new(
    [Security.Principal.WindowsIdentity]::GetCurrent()
)
if ($env:TERM -ne 'dumb' -and -not $moonsticePrincipal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    $starship = Get-Command starship.exe -CommandType Application -ErrorAction SilentlyContinue
    if ($starship) {
        $init = & $starship.Source init powershell
        if ($LASTEXITCODE -eq 0 -and $init) {
            Invoke-Expression ($init -join [Environment]::NewLine)
        }
    }
}
```

Open a new PowerShell tab to load Starship. Elevated shells skip this block and continue with the rest of the profile.

#### Optional Winfetch

To reproduce the system information shown in the Terminal screenshot, install [Winfetch](https://github.com/lptstr/winfetch). Back up any existing Winfetch config, then copy [winfetch.ps1](terminal/winfetch.ps1) to `%USERPROFILE%\.config\winfetch\config.ps1`. Run `winfetch` in a PowerShell tab.

### Optional keyboard shortcuts

Install [whkd](https://github.com/LGUG2Z/whkd) 0.2.10 or later. These bindings replace the standard Windows shortcuts for the same key combinations while the listener is running.

| Shortcut | Action |
| --- | --- |
| `Win+D` | Toggle the active window between maximized and restored |
| `Win+Q` | Ask the active window to close, like `Alt+F4` |
| `Win+W` | Open Microsoft Edge |
| `Win+Enter` | Open a new Windows Terminal window |

Copy [whkdrc](hotkeys/whkdrc) and [window-action.ps1](hotkeys/window-action.ps1) to `%USERPROFILE%\.config\moonstice-hotkeys`. Back up any files already there. In PowerShell, start the listener with this command.

```powershell
whkd --config (Join-Path $env:USERPROFILE '.config\moonstice-hotkeys\whkdrc')
```

If you already use whkd, merge the four bindings into your existing `whkdrc` instead of starting another listener. The included command syntax expects `.shell cmd`. Stop the separate listener with `Ctrl+C` in the session that started it to restore the usual shortcuts.

## Restore previous settings

- **Applications** — follow the rollback steps for the affected [app](apps/README.md).
- **Shortcuts** — stop the whkd listener or restore your previous bindings and restart it.
- **Windows** — restore your previous background, color mode and transparency preferences.
- **YASB** — copy the original files back from the dated `moonstice-backup-*` directory and reload YASB. If this was a clean setup, exit YASB and remove the three installed files.
- **Windhawk** — restore the previous settings and enabled state for each affected mod, then open a fresh Explorer window.
- **Windows Terminal** — restore your original settings file. To revert the prompt, restore the previous Starship and Winfetch configs and remove the initializer you added to your PowerShell profile.

## Wallpaper

Under **Settings → Personalization → Colors**, choose Dark and turn on Transparency effects. Set the reference [Moonlight.jpg](wallpaper/Moonlight.jpg) in **Settings → Personalization → Background**. The image is included for this local setup. Its original source and redistribution terms are unverified.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for issue reports, pull requests, verification, and commit conventions.

## Credits

See [CREDITS.md](CREDITS.md) for upstream projects, theme authors, and assets.
