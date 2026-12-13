# Moonstice for Windows 11

[Русский](README.ru.md) · [Desktop](DESKTOP.md) · [Apps](apps/README.md) · [Setup](installer/README.md) · [Screenshots](#screenshots)

A YASB status bar, floating taskbar and acrylic terminal for Windows 11. Eight optional app themes share the Lunar Graphite palette.

**One-command setup** · PowerShell 5.1 or 7. Once the first release is public, run this in a terminal as your regular user.

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/shadedfern/moonstice-windots/main/installer/Get-Moonstice.ps1)))
```

Choose `apps` or `desktop`. The [bootstrap script](installer/Get-Moonstice.ps1) downloads a temporary ZIP, checks SHA-256 and starts the wizard. Confirm the plan to apply changes. See [manual verification](ops/security-and-releases.md).

**From a ZIP or checkout**

Extract **moonstice-apps.zip** from [Releases](https://github.com/shadedfern/moonstice-windots/releases) and open PowerShell in the extracted folder. From a checkout with Go 1.25+, substitute `.\Setup.ps1` for `.\Setup.cmd` throughout. Preview the destinations for Zed and Vesktop.

```powershell
.\Setup.cmd install zed vesktop --dry-run
```

## Design

I built Moonstice for my laptop. The screenshots show Windows 11 26H2, YASB 2.0.9, Windhawk 1.7.3, Terminal 1.24 and Starship 1.27. Display scaling, Windows builds and mod versions affect the result. The app themes still need a visual check on Windows.

## Components

| Bundle | Contents |
| --- | --- |
| [moonstice-desktop.zip](DESKTOP.md) | Choose `yasb`, `terminal`, `starship` or `hotkeys`. Apply Windhawk presets manually. |
| [moonstice-apps.zip](apps/README.md) | Vesktop, Telegram, Thunderbird, Zen, Obsidian, Zed, VS Code and Neovim |

## Workflow

1. Run `.\Setup.cmd list` from your chosen bundle. Close the app you plan to change.
2. Repeat the preview command without `--dry-run` and confirm the paths. To choose components interactively, run `.\Setup.cmd` without arguments.
3. Activate the theme using the [app guide](apps/README.md). The `status` command checks files. Each app tracks the active theme itself.

## Installation and updates

For the desktop, check [prerequisites](DESKTOP.md) first. Preview changes from the extracted **moonstice-desktop.zip** directory.

```powershell
.\Setup.cmd install yasb --dry-run
```

Remove `--dry-run` to install. Reload YASB and check the clock, battery and Control Center. For Terminal, merge the appearance fragment.

To update, extract a fresh bundle into a separate directory. Run `.\Setup.cmd update zed --dry-run` for Zed or substitute another component. Replace `update` with `uninstall` to remove it. See [commands, paths and recovery](installer/README.md).

## Security

[Verify the archive checksum](ops/security-and-releases.md) before running setup. Use your regular account and keep a copy of your settings. Setup leaves the registry alone and never starts whkd. The shortcut overrides apply while whkd runs.

## Development

Fixes, ports, documentation changes and ideas are welcome through issues and pull requests. Include versions and test results. Remove personal details from screenshots.

[Contributing](CONTRIBUTING.md) · [Checks and builds](ops/README.md) · [Credits](CREDITS.md) · [License](LICENSE)

## Screenshots

![Moonstice desktop with the YASB bar and FrostyGlass dock](screenshots/desktop.png)

<details>
<summary>YASB Control Center, Calendar, Windows Terminal, and Windows Search</summary>

![YASB Control Center with quick actions, sliders, and power settings](screenshots/control-center.png)

![YASB calendar popup](screenshots/calendar.png)

![Windows Terminal with the Lunar Graphite theme](screenshots/terminal.png)

![Windows Search styled with Windhawk](screenshots/windows-search.png)

</details>

[Solstice](https://github.com/shadedfern/solstice-dots) · [Think](https://github.com/shadedfern/limine-think)
