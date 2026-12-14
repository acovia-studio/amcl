# Acovia Minecraft Launcher (amcl)

A small Minecraft Java Edition launcher core written in Go. It installs game
files, manages isolated instances, prepares Java and classpaths, signs in with
offline or Microsoft accounts, and starts the game. Two surfaces share the same
core:

- `amcl` starts the local web console by default.
- `amcl web` starts the web console explicitly.
- `amcl cli` opens the interactive command line; CLI commands must be run as
  `amcl cli <command>`.

The web console follows the visual language of
[docs-go](https://github.com/fovlin/docs-go): neutral surfaces, one blue accent,
a sticky top bar, a sidebar, and a light/dark theme. It is trilingual (English,
Simplified Chinese and Traditional Chinese). Every selector uses the same
rounded picker dialog;
long lists are searchable and Java can be entered manually.

## Build

Go 1.27 or newer is required.

```bash
go build -o amcl .
./amcl --help
```

The release helper cross-compiles and packs six targets:

```text
build/amcl-linux-amd64.tar.gz
build/amcl-linux-arm64.tar.gz
build/amcl-windows-amd64.tar.gz
build/amcl-windows-arm64.tar.gz
build/amcl-darwin-amd64.tar.gz
build/amcl-darwin-arm64.tar.gz
```

Each archive contains the binary, `README.md` and `LICENSE`. The helper does
not leave raw binaries behind.

```bash
./build.sh
```

For local development, use `go run .` or `go build -o /tmp/amcl .`.

## Quick start

```bash
./amcl                          # web console, http://127.0.0.1:3280/
./amcl web                      # explicit web mode
./amcl cli                      # interactive CLI
./amcl cli login offline Steve
./amcl cli versions --limit 10
./amcl cli new "Survival" --version 1.21.4 --loader fabric
./amcl cli launch "Survival"
```

`amcl` and `amcl web` open the console in the default browser automatically.
Use `amcl --no-open` (or `amcl web --no-open`) to keep it headless. The
console binds to loopback by default; anyone who can reach a non-loopback
address can launch and delete instances.

## CLI

`amcl cli` with no command enters the REPL. It supports history, Tab
completion, quoted instance names, and progress output. One-shot CLI commands
must be prefixed with `cli`; bare `amcl` always starts the web console.

| Command | Description |
| --- | --- |
| `help [command]` | Print the command list or one command's help. |
| `about` | Program, repository and license information. |
| `version` | Print the version. |
| `list [--all]` | List instances. |
| `new <name> [options]` | Create an instance. |
| `edit <instance> [options]` | Change an instance. |
| `rm <instance> [--files] [--yes]` | Delete an instance. |
| `install <instance>` | Download and verify the instance. |
| `launch <instance> [--account <name>]` | Start the game. |
| `stop <instance>` | Stop a running game. |
| `info <instance>` | Show paths, account, memory and timestamps. |
| `versions [--all] [--limit N] [--search TEXT]` | List Minecraft versions. |
| `loaders <loader> <version>` | List loader builds. |
| `mods search <instance> [query]` | Search mods. |
| `mods install <instance> <project>` | Install the latest compatible mod. |
| `pack install <file\|url>` | Import a Modrinth .mrpack or CurseForge zip. |
| `mods list <instance>` | List installed mod jars. |
| `java` | List detected Java installations. |
| `accounts` | List accounts. |
| `login offline <name>` | Add an offline account. |
| `login microsoft` | Device-code Microsoft sign-in. |
| `logout <account>` | Remove an account. |
| `use <account>` | Set the default account. |
| `config [get|set]` | Read or change settings. |
| `where [<instance>]` | Print the data and game directories. |
| `clear`, `exit` | Clear the terminal or leave the REPL. |

Instance options include `--version`, `--loader`, `--loader-version`,
`--memory`, `--min-memory`, `--fullscreen`, `--windowed` (new instances start
fullscreen by default), `--server`,
`--account`, and `--java`. New instances are installed immediately.
Memory defaults to `0` (automatic): no `-Xms`/`-Xmx` arguments are added.
Window size defaults to 960x540 and is edited from the instance edit page; the
create form does not expose window size.

All commands also work as one-shot invocations, for example:

```bash
./amcl cli list
./amcl cli launch "Survival"
```

## Web console

The web console provides:

- Overview cards, quick launch, recent jobs and live console output with
  search plus first/last-line navigation.
- Instance creation modal and a dedicated settings page at
  `#/instances/<name>/edit`. The edit sidebar has two pages, General and Mods,
  with picker dialogs for Minecraft versions, loaders, loader builds, accounts
  and Java. New instances install immediately.
- Version browsing and loader build lookup.
- Offline and Microsoft accounts.
- Settings for Java, download source, concurrency, retries, the Microsoft
  client id and the web address/port.
- Server-Sent Events for install progress, game output and account sign-in.
- A Mods page with the installed mod list always visible and an Add mods
  dialog for Modrinth or CurseForge search, popular mods on open, pagination
  and installation into the instance. It also checks for updates per mod or
  for all mods, with an optional required-dependency update.
- Modpack import from a local Modrinth `.mrpack` / CurseForge zip or a direct
  URL, creating a new instance with the pack's loader, files and overrides.

The API is served under `/api`:

```text
GET    /api/state
GET    /api/versions?all=1
GET    /api/loaders/{loader}/{version}
GET    /api/mods/search?instance_name=...&provider=modrinth|curseforge&q=...&offset=0&limit=20
GET    /api/instances/{name}/mods
POST   /api/instances/{name}/mods
GET    /api/instances/{name}/mods/updates
POST   /api/instances/{name}/mods/update
POST   /api/modpacks/install
POST   /api/modpacks/import
GET    /api/jobs            GET /api/jobs/{id}
POST   /api/jobs/{id}/cancel
GET    /api/events
POST   /api/instances
PUT    /api/instances/{name}  DELETE /api/instances/{name}
POST   /api/instances/{name}/install
POST   /api/instances/{name}/launch
POST   /api/instances/{name}/stop
POST   /api/accounts/offline
POST   /api/accounts/microsoft
DELETE /api/accounts/{id}
POST   /api/accounts/{id}/default
GET    /api/settings        PUT /api/settings
```

The frontend is embedded into the binary from `internal/web/assets`.

## Instances and data

The default data directory is platform-specific (`~/.local/share/amcl` on
Linux, `~/Library/Application Support/amcl` on macOS, `%APPDATA%\amcl` on
Windows). Override it with `--data-dir` or `AMCL_DATA_DIR`.

```text
<data>/
  config.json       launcher settings
  instances.json    instance list
  accounts.json     local tokens (0600)
  instances/        per-instance game directories, named after the instance (with mods/)
  meta/             version manifest and cached metadata
  versions/         version JSON, client jars, natives
  libraries/        Maven-style library tree
  assets/           asset indexes, objects and log configs
```

An instance has its own game directory, account, Java path, memory, window
size, optional server, and loader selection. Changing the Minecraft or loader
version marks the instance as not installed.

## Minecraft versions and loaders

The launcher reads the official Mojang version manifest and downloads the
client jar, libraries, assets, logging config and natives. Existing files are
verified by SHA1 and size.

Supported loaders:

| Loader | Installation |
| --- | --- |
| Vanilla | Mojang client only. |
| Fabric | Fabric meta loader profile. |
| Quilt | Quilt meta loader profile. |
| Forge | Official Forge installer (`--installClient`). |
| NeoForge | Official NeoForge installer (`--installClient`). |

Forge and NeoForge installation requires a compatible Java runtime. Library
coordinates are merged across `inheritsFrom`; a child entry replaces a parent
entry with the same group/artifact/classifier, which avoids duplicate ASM and
similar conflicts.

`bmclapi` can be selected as the download mirror in Settings or with
`config set mirror bmclapi`. All remote endpoints and mirror prefixes live in
`internal/core/data.go` as constants; there is no separate endpoint file.

## Mods

Mods are installed into `<instance>/minecraft/mods` and are verified by SHA1
when downloaded. The web console and `mods` commands use the instance version
and loader to choose a compatible file:

- **Modrinth** works without an API key.
- **CurseForge** uses a bundled API key. Developers can override it with
  `AMCL_CURSEFORGE_API_KEY` or `DefaultCurseForgeAPIKey`.

Launching checks every expected file (version JSON, client jar, libraries,
logging config, assets and natives). Missing files are downloaded before Java
starts; existing files are checked by size to keep startup fast. A full
`install` verifies SHA1 hashes as well. Required mod dependencies are not
installed automatically.

## Java and accounts

Java is detected from the instance, the global setting, `JAVA_HOME`, `PATH`,
common system package paths and SDKMAN/Gradle JDK directories. The launcher
picks the lowest detected major version that satisfies the version metadata.
New instances are installed immediately; launching always verifies the game
files and downloads what is missing.

Offline accounts use the standard `OfflinePlayer:<name>` v3 UUID. Microsoft
accounts use the OAuth device-code flow:

1. The launcher requests a device code.
2. The browser page asks the user to approve it.
3. Xbox Live, XSTS and Minecraft services exchange the token.
4. The access token and refresh token are saved in `accounts.json`.

Microsoft sign-in uses the public client id of the official Minecraft launcher
by default, so no Azure setup is required. Developers can override it with
`AMCL_MICROSOFT_CLIENT_ID`.

## Launching

The launcher builds the classpath from the resolved library graph and the
client jar, selects native libraries for the current OS/arch, evaluates Mojang
argument rules and features, substitutes all launch placeholders, applies
memory/window/server options, and starts Java in the instance directory.
Process output is streamed to the CLI or the web console. Instances are tracked
so a second launch is refused and `stop` can send an interrupt before killing
the process.

## Project layout

```text
main.go                  command dispatch
internal/
  core/                  manifests, versions, downloads, Java, auth, launch
    data.go              remote endpoint constants and mirrors
  app/                   instances, jobs, events, service layer
  cli/                   REPL, commands, progress
  web/                   HTTP API and embedded frontend
  record/                CLI log lines
```

## Learning the code

A Chinese walkthrough of the architecture, install/launch/mod pipelines, frontend
structure and extension points is in
[docs/LEARN.zh-CN.md](docs/LEARN.zh-CN.md).

## License

GNU General Public License v3. See [LICENSE](LICENSE).
