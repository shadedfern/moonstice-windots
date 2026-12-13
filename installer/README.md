# Moonstice Setup

[Русский](README.ru.md) · [Moonstice](../README.md) · [Apps](../apps/README.md) · [Desktop](../DESKTOP.md) · [Maintenance](../ops/README.md)

## From a terminal without cloning

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/shadedfern/moonstice-windots/main/installer/Get-Moonstice.ps1)))
```

The command executes the script from main. Review it first. It requires a public release with a SHA-256 digest for the selected ZIP. Enter selects apps. The script prints the temporary directory. Remove it when finished. To list apps without prompting, run the following command.

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/shadedfern/moonstice-windots/main/installer/Get-Moonstice.ps1))) apps list
```

## Launch

Open PowerShell in the extracted ZIP and run `.\Setup.cmd`, or double-click it to open the wizard. In a source checkout use `.\Setup.ps1` with Go 1.25+. If your PowerShell policy blocks scripts, use the packaged Setup.cmd.

Press Enter at the action prompt to install. Enter component names separated by spaces. Review the paths and type `y` at `Proceed? [y/N]` to confirm. Pressing Enter at that prompt cancels the operation.

## Commands

Try this in the apps bundle. The last line only previews removal.

```powershell
.\Setup.cmd list
.\Setup.cmd install zed vesktop --dry-run
.\Setup.cmd install zed vesktop
.\Setup.cmd status zed vesktop
.\Setup.cmd uninstall zed vesktop --dry-run
```

| Arguments | Effect |
| --- | --- |
| `list` | Show available components and each first destination |
| `status` | Inspect all files in this bundle or just the named components |
| `install zed` | Copy the file and record its original state |
| `update zed` | Refresh managed files only, using the current bundle |
| `uninstall zed` | Restore the previous file or remove the file created by setup |
| `recover` | Roll back an interrupted transaction using its journal |
| `--version`, `--help` | Print the build revision or help |

Use `--dry-run` with install, update or uninstall to preview changes. From source the launcher may build a binary under bin. Use `--yes` to skip confirmation. The command `install zed --replace` backs up an unmanaged file before replacing it. It still refuses to overwrite subsequent edits.

## File locations

In this table `Imports` means `%USERPROFILE%\Moonstice\Imports`. Import those files manually. Uninstall removes managed copies. Changes made inside the app remain in effect until you undo them there.

| Component | Destination |
| --- | --- |
| `zed` | `%APPDATA%\Zed\themes\moonstice.json` |
| `vesktop` | `%APPDATA%\vesktop\themes\Moonstice.theme.css` |
| `nvim` | `%LOCALAPPDATA%\nvim\colors\moonstice.lua` |
| `vscode`, `thunderbird`, `telegram` | `Imports\Moonstice.vsix`, `Imports\Moonstice.xpi`, `Imports\Moonstice.tdesktop-theme` |
| `zen`, `obsidian` | `Imports\zen\Moonstice.css`, `Imports\obsidian\Moonstice.css` |
| `yasb` | `%USERPROFILE%\.config\yasb\` (config.yaml, styles.css, battery-status.ps1) |
| `terminal` | `Imports\terminal\appearance.json` |
| `starship` | `%USERPROFILE%\.config\starship.toml` |
| `hotkeys` | `%USERPROFILE%\.config\moonstice-hotkeys\` (whkdrc, window-action.ps1) |

The first five rows belong to the apps bundle and the rest to the desktop. Use manual installation for redirected folders outside the user home or a custom STARSHIP_CONFIG path. Setup inserts the local battery script path into YASB configuration. Choose either Setup or the separate YASB Install.ps1 for that component.

## Status and recovery

- `available` means the file can be created. `installed` means its content matches the recorded version.
- `unmanaged` means an existing file belongs to the user. Setup leaves identical unmanaged files in place during installation and removal.
- `modified` means a managed file changed or went missing. Save your changes elsewhere and restore the installed version before retrying.
- `blocked` means a path is inaccessible. Check permissions and symbolic links. Use manual installation for linked Vesktop profiles.

Keep `%LOCALAPPDATA%\Moonstice\Setup` until all components have been removed. The ledger in `files.json` contains originals of replaced files. Setup writes `pending.json` before applying changes and tries to roll back on failure. The journal is limited to 32 MiB. Empty directories can remain after rollback.

1. After a crash, confirm every installer process has stopped. Make a private copy of the state directory and any local edits.
2. If a stale empty `lock` directory remains, remove only that directory. If `pending.json` exists, run `.\Setup.cmd recover` from the same bundle.
3. Run `.\Setup.cmd status`. On conflict, preserve the journal and compare files manually. Keep backups private.

## Updating from GitHub

Once a public release exists, run `.\installer\Get-Moonstice.ps1 apps update zed --dry-run` from a checkout. The script downloads the apps ZIP to a temporary directory, verifies its SHA-256 against GitHub metadata and previews the Zed update. Use `desktop` as the first argument for a desktop archive. If the download fails, use a local archive. See [release verification](../ops/security-and-releases.md).
