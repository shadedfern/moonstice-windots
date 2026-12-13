# Moonstice development

Read [README.md](README.md) and [CONTRIBUTING.md](CONTRIBUTING.md). Check Git status and preserve unrelated edits. Keep user data, absolute home paths and account information out of source and release bundles. Use a single English Conventional Commits subject. Keep work local unless publication is requested.

Treat the checkout as the source for repository changes. The reference desktop is one environment, with versions recorded in the README and Windhawk manifest. Use live Windows settings as evidence only when the task concerns that machine. Repository changes alone do not authorize editing the registry, starting a listener, or applying a preset.

## Find the affected component

Read [CONTRIBUTING.md](CONTRIBUTING.md) and the matching section in [DESKTOP.md](DESKTOP.md). Check the worktree status and inspect the relevant files before editing.

| Task | Where to work |
| --- | --- |
| YASB layout or install | `yasb/config.yaml`, `yasb/styles.css`, `yasb/Install.ps1`, `yasb/battery-status.ps1` |
| Windhawk preset or app compatibility | The matching `windhawk/<mod-id>.json` and `windhawk/mods.json` |
| Windows keyboard shortcuts | `hotkeys/whkdrc` and `hotkeys/window-action.ps1` |
| Terminal appearance or prompt | `terminal/appearance.json`, `terminal/settings.json`, `terminal/starship.toml` |
| Windows reference preferences or assets | `windows/preferences.json`, `screenshots/`, `wallpaper/`, and `CREDITS.md` |

## Apply and verify the change

- **YASB:** Keep the battery script placeholder in the checked-in YAML. For installer or path changes, install into a temporary directory with `Install.ps1 -ConfigDirectory` and verify the generated path and backup behavior. Preserve the UTF-8 BOM on the battery script for Windows PowerShell 5.1.
- **Windhawk:** Keep the preset as flat JSON with dotted or indexed keys. It belongs in **Advanced → Mod settings**. **Settings → Textual mode** expects YAML structured according to the affected mod's schema. Check the installed or pinned mod version before giving UI instructions or translating formats. Parse the preset and review the exact key-level diff. For visual verification, apply the preset with Windhawk and observe the affected Windows surface.
- **Hotkeys:** Preserve the existing `.shell cmd` syntax and use portable paths. Keep unrelated bindings intact. Verify the changed chord and check for duplicates. For repository-only work, leave the live listener and its configuration alone.
- **Terminal:** Keep the appearance-only export and full settings snapshot in sync when a shared palette or appearance value changes. Validate profile and theme references. For a Starship change, render the prompt against the candidate TOML if Starship is available.
- **Docs and assets:** Update setup and rollback steps when behavior changes. Keep localized READMEs in sync when both exist in the checkout. Verify local links, and check credits and provenance for new assets. Screen captures for contributions should omit private paths and account details.

Summarize what changed, how it was checked, and which live or visual checks remain open. For a local commit, follow Conventional Commits and the contributor guide. Ask before publishing externally when the user has only requested repository edits.

## Application themes

Keep Windows theme files in `apps/` separate from profiles and plugin settings. Match the ANSI colors in `terminal/appearance.json` and the UI accents in `yasb/styles.css`. Follow [the build instructions](apps/README.md#verification) for packaged changes. Run `py -3 apps/check.py` and update both app guides. Check [credits and licenses](CREDITS.md#application-themes) before reusing a theme. Test the affected app with and without the theme and report the host OS.

## Setup and releases

Follow [maintenance](ops/README.md) and [release verification](ops/security-and-releases.md). Keep the English and Russian project, desktop, CLI and operations guides paired.

Read [the installer contract](installer/README.md). Work from a feature branch based on main. Keep AGENTS.md authoritative and the other agent entry points short. Never run installation experiments against a real home. Use disposable fixtures, exercise install twice, upgrade, concurrent changes, cancellation and rollback. Use the same transaction code in both projects. Check platform paths separately.

Run `go test ./...` and `go vet ./...` from installer. Run the application checks below and review both staged and unstaged diffs. Package only committed inputs with `python3 installer/build.py` from a clean checkout. Verify SHA256SUMS, inspect both archives and report skipped OS checks. Publishing, tagging and archiving need explicit user authorization.

Run `py -3 apps/check.py`. Check Setup.cmd and Setup.ps1 on Windows with both a fresh directory and existing settings. Keep the YASB battery placeholder and BOM intact.
