# cc-select

**[English](./README.md) | [中文](./docs/language/README.zh.md) | [日本語](./docs/language/README.ja.md)**

Shell-level AI provider isolation for Claude Code — each terminal window picks its own.

`cc-select` lets different terminal windows on the same machine use different AI model providers with Claude Code. It is the shell-scoped counterpart to global-switch tools like [cc-switch](https://github.com/farion1231/cc-switch), which changes providers globally by rewriting `~/.claude/settings.json`.

## Install

### macOS / Linux (Homebrew)

One-line install (no `brew tap` needed):

```bash
brew install matiastang/cc-select/cc-select
```

Or add the tap explicitly first:

```bash
brew tap matiastang/cc-select
brew install cc-select
```

### Windows (Scoop)

One-line install (no `scoop bucket add` needed):

```powershell
scoop install https://raw.githubusercontent.com/matiastang/scoop-cc-select/main/cc-select.json
```

Or add the bucket explicitly first:

```powershell
scoop bucket add cc-select https://github.com/matiastang/scoop-cc-select
scoop install cc-select
```

### macOS / Linux (Install script)

If you don't use Homebrew, you can install or update with the official script:

```bash
curl -fsSL https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.sh | sh
```

To install to a specific directory:

```bash
curl -fsSL https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.sh | sh -s -- --dir /usr/local/bin
```

The script detects the location of an existing installation and replaces the binary in that location; otherwise it installs to `~/.local/bin` (or `/usr/local/bin` if necessary).

### Windows (Install script)

If you don't use Scoop, you can install or update with the official PowerShell script:

```powershell
irm https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.ps1 | iex
```

The script installs to `%LOCALAPPDATA%\cc-select`, adds that directory to your user PATH, and updates an existing installation in place.

> Note: Windows ARM64 is not yet supported; only Windows amd64 builds are published.

### Manual

Download the archive for your platform from [GitHub Releases](https://github.com/matiastang/cc-select/releases), extract `cc-select` (or `cc-select.exe` on Windows) to a directory on your `PATH`, then follow the shell integration step below.

## Update

How to update depends on how you installed cc-select:

| Install method | Update with |
|---|---|
| Homebrew | `brew upgrade cc-select` |
| Scoop | `scoop update cc-select` |
| Install script / manual download | `cc-select update` |

`cc-select update` checks GitHub Releases, downloads the archive for your platform, verifies its SHA-256 against `checksums.txt`, and replaces the binary in place (the current binary is backed up first). It refuses to self-update Homebrew/Scoop installs and dev builds — use the package-manager command or the install script in those cases.

Useful flags:

```bash
cc-select update --check    # only check for a new version
cc-select update --dry-run  # download and verify but don't replace the binary
```

After an update, already-running processes (including a running `cc-select gui`) keep the old version — restart them to pick up the new one. The Web GUI also shows an update button in the header when a new version is available.

## Desktop app

Download the [Wails v3](https://v3.wails.io) desktop app from [GitHub Releases](https://github.com/matiastang/cc-select/releases).

| Platform | Download |
|---|---|
| macOS (Apple Silicon) | `cc-select-desktop_<version>_darwin_arm64.zip` contains `CC Select.app` |
| Windows x64 | `cc-select-desktop_<version>_windows_x64.zip` contains only `CC Select.exe`. The optional installer is a separate `cc-select-desktop_<version>_windows_x64-installer.exe`. |
| Linux x64 | `cc-select-desktop_<version>_linux_x64.AppImage`. Make the file executable before launching it. |

The desktop app uses the same interface as the Web GUI. It shares provider data and language preferences with the CLI in `~/.cc-select/`. Under **Desktop**, you can enable launch at login and keep the app in the tray when you close the window. Selecting a provider in the tray copies `ccs use <id>`. Run it in the terminal you want to switch.

- Turning off **Check for updates on launch** also stops periodic checks. You can still select **Check for updates** in the header. **Update now** downloads and verifies the update. Select **Restart and apply** to finish. If the restart fails, retry it without downloading again.
- Select **Install ccs to PATH** to install the bundled `cc-select` executable. Complete shell integration below to use `ccs`. The app leaves newer CLI versions, symbolic links and recognized package-managed installs in place. Update Homebrew or Scoop installs through the original package manager. Replacing an unrecognized executable requires confirmation.

Build from source with `make desktop-build` and run `./bin/cc-select-desktop`. Use `make desktop-package` for packaging. See [desktop/README.md](desktop/README.md).

## Quick start

### 1. Shell integration

`cc-select init` prints the shell wrapper that makes `ccs` work. Append it to your shell's startup file, then reload:

```bash
# macOS / Linux — zsh
cc-select init >> ~/.zshrc && source ~/.zshrc

# macOS / Linux — bash
cc-select init >> ~/.bashrc && source ~/.bashrc
```

```powershell
# Windows — PowerShell
if (!(Test-Path $PROFILE)) { New-Item -Path $PROFILE -ItemType File -Force }
cc-select init >> $PROFILE
. $PROFILE
```

> Supported shells: **zsh / bash / PowerShell**. CMD is not supported on Windows; fish is not yet supported.
>
> Prefer not to edit startup files by hand? Run `cc-select gui` and use the **One-click install** button in the web UI — it writes the startup file for you (creates `$PROFILE` and handles encoding on Windows).

### 2. Add a provider

The easiest way is through the web UI:

```bash
cc-select gui
```

You can also add a provider from the CLI:

```bash
cc-select add glm
```

If another window saves the same provider first, the editor keeps your draft and reports a conflict. Copy your changes, reopen the provider to load the latest settings, then reapply them. For providers that use a key, reenter it after changing the base URL or authentication field, before testing or saving.

### 3. List providers

```bash
ccs list
```

### 4. Switch provider in this shell only

```bash
ccs use glm
```

## First run on Windows (SmartScreen / Smart App Control)

cc-select is an **unsigned open-source** binary. On Windows:

- **SmartScreen** (all users): the first run may show "Windows protected your PC" — click **More info** → **Run anyway**.
- **Smart App Control (SAC)** (only if you enabled it): SAC blocks unsigned/unknown exes with **no** "run anyway" option. If enabled, you must turn SAC off (permanent, irreversible) or run on a machine without SAC. See [docs/windows-support.md §7](./docs/windows-support.md#7-smart-app-control-与未签名可执行文件).

## How it works

A child process cannot modify its parent shell's environment. `cc-select` therefore splits into two layers:

1. The `cc-select` binary prints shell statements (notably `export CLAUDE_CONFIG_DIR=...`).
2. The `ccs()` shell function (injected by `cc-select init`) `eval`s those statements in the current shell.

For a custom provider, `ccs use <provider>` sets `CLAUDE_CONFIG_DIR` to the profile directory for the selected mode. Claude Code reads `settings.json` from that directory when it starts.

## Isolation modes

- **Mode B — `settings-only` (default)**: only `settings.json` is isolated per provider; history, plugins, commands, etc. are shared via links back to `~/.claude`.
- **Mode A — `full`**: the entire profile directory is isolated.
- **Mode P — `proxy`** (v0.0.6, opt-in): in-session hot-switching via a local routing daemon — run `cc-select route switch <provider>` inside a running Claude Code session when the current provider hits its quota. See [docs/isolation-modes.md §10](docs/isolation-modes.md).

Since v0.0.7 (requires Claude Code ≥ 2.1.242): `/model` shows the active provider's real models — derived from its configured `ANTHROPIC_MODEL` / `ANTHROPIC_DEFAULT_*_MODEL`, with the built-in Anthropic catalog hidden — in every isolation mode at session start. In Mode P the list also follows `route switch` in-session without a restart, and picker selections are routed faithfully. On older Claude Code versions, `use` prints a one-line upgrade hint (the injection is harmless there but has no effect). Known limitation: the "current model" marker is a startup-time Claude Code field, so after a hot-switch it lags until you pick from `/model` or restart the session.

Use `cc-select mode` to view/set the global default, or `cc-select edit <id> --mode ...` / `ccs use <id> --mode ...` for per-provider or one-time overrides. See [docs/isolation-modes.md](docs/isolation-modes.md) for details.

## Hit a rate limit? Switch and continue

When the provider in an active Claude Code session runs dry (e.g. a GLM 5-hour window), you can switch to another provider and **continue the same conversation** — in the default Mode B, session history is shared across providers:

```bash
# inside the running session: Ctrl+D (or /exit) to leave — history is already saved
ccs use minimax        # switch this terminal to another provider
claude --continue      # resume the most recent session with full context
```

This is the documented quota-rescue workflow. Note: it relies on Mode B's shared history; in Mode A (`full`) each provider keeps its own isolated history, so cross-provider resume does not apply there.

**In Mode P you don't even need to quit**: run `cc-select route switch <provider>` inside the running session (from Claude Code, prefix with `!`) — subsequent requests route to the new provider, and since v0.0.7 the `/model` list follows without a restart.

## Why doesn't `ccs` work inside Claude Code's `!`?

`ccs` is a **shell function** injected by `cc-select init` into your shell's startup file (`.zshrc` / `.bashrc` / `$PROFILE`), so it only exists in interactive shells that loaded it. Claude Code's `!` prefix runs commands in a **non-interactive bash** (on Windows: Git Bash), which loads no startup files — hence `ccs: command not found`. This is the same Unix constraint behind the wrapper design itself: a child process cannot inject a function into your shell.

Inside Claude Code (or any non-interactive shell / script), call the binary directly:

```bash
! cc-select route switch glm
```

The `route` subcommands are designed to work without the wrapper — they only write the routing table and never emit `eval` statements. Note that `cc-select use <id>` merely prints export statements in this context: the environment of an already-running Claude Code process cannot be changed afterwards by design; for in-session switching use Mode P's `route switch`.

## Security note

System keychain storage is **off by default**, so `~/.cc-select/providers.json` can contain plaintext credentials. Enabling it under **Security** in the Web GUI or desktop app migrates only `ANTHROPIC_API_KEY` and `ANTHROPIC_AUTH_TOKEN` from this file. While enabled, cc-select stores versioned `$keychain:` references for new and migrated credentials. Turning the setting off leaves existing references in place.

In `full` and `settings-only` modes, Claude Code still needs the credentials **in plaintext** in the active profile’s `settings.json`. In `proxy` mode, the local router uses the provider credentials and keeps them out of that mode’s runtime file. If an older profile stores its environment variables only in `settings.json`, the first switch to `proxy` imports them into the provider registry using your current keychain preference.

## Build

```bash
make all      # build frontend + binary -> ./bin/cc-select
make test     # run Go unit tests
make vet      # run go vet
make e2e      # run Playwright e2e tests
make check    # run all static checks (format, type, lint, scripts, mod tidy)
make quality-coverage       # Go internal packages and frontend
go test -race -cover ./desktop  # desktop tests, requires the native build environment
```

## Development

Install dependencies and git hooks (one command at the repo root):

```bash
npm install
```

Run all static checks locally:

```bash
make check
```

Auto-format everything:

```bash
make fmt
```

`git commit` will run a pre-commit hook that blocks the commit if any static check fails.

## License

Apache License 2.0
