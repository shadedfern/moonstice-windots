# Maintaining Moonstice

[Русский](README.ru.md) · [Project](../README.md) · [Release procedure](security-and-releases.md)

## 1. Ownership

| Change | Source | Check |
| --- | --- | --- |
| Wizard and prompts | [main.go](../installer/main.go) | Cancellation, confirmation and help |
| Component destinations | [catalog.go](../installer/catalog.go) | Compare with the [path table](../installer/README.md#file-locations) |
| State and recovery | [plan.go](../installer/plan.go), [store.go](../installer/store.go) | Existing files, edits, concurrent writes and rollback |
| Application presets | [apps](../apps/README.md) | Check the package and activate the theme in the app |
| Distribution | [build.py](../installer/build.py) | Compare archive contents with the source revision |

## 2. Routine changes

Start from main and check Git status. For a new component, add its portable files, define its destinations, and document activation and removal in both languages. Add a fixture in [setup_test.go](../installer/setup_test.go). Keep profile data out of fixtures and bundles. Make shared Go and packaging changes in Solstice first and mirror them in Moonstice. The CLI manuals differ by platform.

## 3. Verification

[Setup](../.github/workflows/setup.yml) runs Go tests and vet on Linux and Windows for pushes and pull requests. A green run covers the Go suite. It does not publish archives or test live applications.

Run the following from the root with Git, Go 1.25+ and Python 3.10+. The last command requires a clean commit. Keep a record of skipped checks.

```powershell
cd installer
go test ./...
go vet ./...
cd ..
git diff --check
git diff --cached --check
py -3 apps/check.py
py -3 installer/build.py
```

Exercise both launchers on Windows. Run the YASB installer twice with a temporary -ConfigDirectory. Inspect backups and the battery script path. Compare mod versions with windhawk/mods.json.

## 4. Review

Test a clean install in a disposable account, repeat it, change one managed file and confirm the update stops. Restore the installed copy, uninstall and compare with the baseline. Record the OS, versions and display scale for visual checks. Use a single English Conventional Commits subject. Follow [AGENTS.md](../AGENTS.md) for project constraints.
