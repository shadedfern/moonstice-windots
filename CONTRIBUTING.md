# Contributing to Moonstice

## Working with coding agents

In Codex, open the repository and invoke `$moonstice-contributor` for component-specific guidance. In other agents, start with [AGENTS.md](AGENTS.md). Use the same review and verification standards for agent-assisted changes.

## Issues

Search existing issues before opening one. For a bug, include the Windows build, the affected component and version, steps to reproduce, and the expected and actual behavior. Attach relevant screenshots for visual issues. Remove usernames, local paths, private files, and unrelated notifications from screenshots or logs before sharing them.

For a new feature, describe the problem and the expected result. Open an issue first for large changes to the layout, dependencies, or installation process so the approach can be discussed before implementation.

Keep discussions respectful, specific, and focused on the work. Credit upstream authors when adapting their work, and include the source and redistribution terms for any asset you propose adding.

## Pull requests

1. Fork the repository and create a branch from the default branch.
2. Keep the pull request focused on one change. Update the installation or rollback instructions when the workflow changes.
3. Validate the affected configuration or script. For visual changes, include before and after screenshots where practical, plus the Windows build and display scaling used. State what you tested and what remains unverified.
4. Open a pull request using the template. Link any related issue, describe compatibility changes, and use a Conventional Commits title so it can also serve as the squash commit subject.
5. Address review feedback before merging. For a breaking change, include migration and rollback steps in the pull request.

Use portable paths or documented placeholders in configuration files. Keep generated logs, backups, machine-specific paths, and unrelated formatting changes out of the diff. When changing a Windhawk preset, identify the mod and version and record the enabled state in the manifest if it changes.

## Conventional Commits

Use [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/).

```text
<type>(<optional scope>): <short description>
```

Use a lowercase type and an imperative subject. Use a scope such as `yasb`, `windhawk`, `terminal`, or `windows` when it makes the affected component clearer.

| Type | Use |
| --- | --- |
| `feat` | Add a feature or a new configuration option |
| `fix` | Correct a bug, visual regression, or installation problem |
| `docs` | Change documentation |
| `refactor` | Reorganize code or configuration without changing behavior |
| `test` | Add or update verification |
| `build`, `ci`, `chore` | Update build tooling, CI, or maintenance files |

```text
fix(yasb): preserve the battery icon during charging
docs(windhawk): clarify where to paste preset JSON
feat(terminal): add a compact Starship prompt
fix(yasb)!: change the battery script location
```

For changes that require users to migrate an existing setup, add `!` to the subject or a `BREAKING CHANGE:` footer that explains the impact and migration. Add a body when the reason or compatibility trade-off is useful to reviewers.

## Verification before review

- Confirm that edited JSON, YAML, or TOML can be read by the target application.
- For installation changes, exercise a clean install in a separate directory and confirm backup and restore behavior.
- For app-specific changes, reload the affected app and check the intended behavior. Report any checks you could not run.
