# Moonstice desktop

Open PowerShell in the extracted desktop bundle or checkout. Back up the files you plan to change. These are manual installation steps. Skip file copies for components already managed by Setup. For YASB, install the fonts and reload the bar. For Terminal, merge the staged appearance fragment. For Starship, initialize your shell.

[Windows](#wallpaper) · [YASB](#yasb) · [Windhawk](#windhawk-and-file-explorer) · [Terminal](#windows-terminal) · [Hotkeys](#optional-keyboard-shortcuts) · [Rollback](#restore-previous-settings)

[Moonstice](README.md) · [Setup](installer/README.md) · [Русский](DESKTOP.ru.md)

## YASB

Install [YASB](https://github.com/amnweb/yasb/releases), [JetBrainsMono Nerd Font Propo](https://www.nerdfonts.com/font-downloads), and keep Windows’ Segoe Fluent Icons font available. Open PowerShell in the extracted repository directory and run the installer.

```powershell
.\yasb\Install.ps1
```

The installer sets up YASB. It backs up existing files, copies the configuration to `%USERPROFILE%\.config\yasb`, and writes the local path to the battery script. Start YASB or reload it from its tray menu. Check the centered clock, active-window label, graph beside the clock while audio plays, and the Control Center at the right edge.

## Windhawk and File Explorer

1. Install [Windhawk](https://windhawk.net/). Use [mods.json](windhawk/mods.json) to find the mod IDs and set their enabled states. You can apply one mod at a time.
2. In each mod, open **Advanced → Mod settings**. Use **Load** to back up your current settings. Copy the full contents of the matching file from `windhawk/`, including the braces, into that field and save. **Settings → Textual mode** uses YAML. The JSON files here belong in **Advanced → Mod settings**. To copy a preset directly to your clipboard, run this from the repository root.

   ```powershell
   Get-Content -Raw .\windhawk\windows-11-taskbar-styler.json | Set-Clipboard
   ```

3. If Advanced rejects a paste, use the mod’s **Settings** tab. For the dock, **Windows 11 Taskbar Styler → Theme** is **FrostyGlass**. For **Translucent Windows**, the global **Background effects** is **Acrylic (SystemBackdrop)**. Under **Process Rules**, the `explorer.exe` entry has **Windows theme custom rendering** and **Windows theme accent colorizer** off, and **Background effects** set to **Default**.
4. Open a new File Explorer window. Under **View → Show**, match Compact view, file name extensions, and hidden items to [Windows preferences](windows/preferences.json). In **Settings → Personalization → Colors**, use Dark mode and enable Transparency effects.

The File Explorer Styler and Taskbar Background Helper settings are included because the mods are installed. Both are disabled in this snapshot. Icon Resource Redirect is enabled on the reference machine and refers to **Catppuccin Lavender**. It is optional for the layout, and its icon assets are supplied by the mod rather than this repository.

## Windows Terminal

Install [Windows Terminal](https://github.com/microsoft/terminal), [PowerShell 7](https://github.com/PowerShell/PowerShell), and the regular **JetBrainsMono Nerd Font** family from the same font download used for YASB. The terminal reference profile uses that family. The bar uses **JetBrainsMono NFP**.

- To keep your existing profiles, open **Settings → Open JSON file** and merge [appearance.json](terminal/appearance.json). Merge entries in `profiles.list` by `guid`, and the Lunar Graphite entries in `schemes` and `themes` by name. Apply the top-level theme and tab settings for the reference window appearance.
- When upgrading from the previous preset, remove its `colorScheme`, `useAcrylic`, `opacity`, and `padding` entries from `profiles.defaults` after merging the profile entries.
- For the complete reference setup, back up your Terminal settings and use [settings.json](terminal/settings.json). This also carries the reference profiles, default profile, and keybindings.

The regular PowerShell profiles use Lunar Graphite with acrylic at 78% opacity. For administrative work, choose **PowerShell (Admin)** from the Terminal dropdown. It starts PowerShell 7 with elevation, the Campbell scheme, and an opaque background. Elevating the regular profile directly keeps that profile's Terminal appearance. The window frame and tab row use the application theme in both cases.

### Starship prompt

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

### Optional Winfetch

To reproduce the system information shown in the Terminal screenshot, install [Winfetch](https://github.com/lptstr/winfetch). Back up any existing Winfetch config, then copy [winfetch.ps1](terminal/winfetch.ps1) to `%USERPROFILE%\.config\winfetch\config.ps1`. Run `winfetch` in a PowerShell tab.

## Optional keyboard shortcuts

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
