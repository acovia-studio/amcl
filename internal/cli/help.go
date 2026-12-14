package cli

import (
	"fmt"
	"strings"

	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
)

var replHelpText = `interactive commands:

	help [command]                 print help
	about                          print program information
	version                        print the version
	list [--all]                   list instances
	new <name> [options]           create an instance
	edit <instance> [options]      change an instance
	rm <instance> [--files]        delete an instance
	install <instance>             download and prepare the instance
	launch <instance> [--account]  start the game
	stop <instance>                stop a running game
	info <instance>                show instance details
	versions [options]             list Minecraft versions
	loaders <loader> <version>     list loader versions
	mods search <instance> [query]  search Modrinth or CurseForge
	mods install <instance> <id>    install a mod
	pack install <file|url>         import a modpack
	mods list <instance>            list installed mod jars
	java                           list detected Java installations
	accounts                       list accounts
	login offline <name>           add an offline account
	login microsoft [--client-id]  sign in with a Microsoft account
	logout <account>               remove an account
	use <account>                  set the default account
	config                         print or change settings
	where [<instance>]             print data and game directories
	clear                          clear the terminal
	exit                           leave the CLI

instance options:

	--version <id>          Minecraft version (default: latest release)
	--loader <type>         vanilla, fabric, quilt, forge or neoforge
	--loader-version <v>    loader build (default: latest stable)
	--memory <MiB>          maximum heap, 0 = automatic
	--min-memory <MiB>      initial heap, 0 = automatic
	--fullscreen            start fullscreen (default)
	--windowed              start in a window
	--server <host[:port]>  join a server after launch
	--account <name>        default account for the instance
	--java <path>           Java executable for the instance

new installs the instance immediately. use edit to change it later.

use 'help <command>' for the options of one command.
`

var commandHelp = map[string]string{
	"list": `list [--all]

List instances. By default the name, version, loader, memory and status are
shown. --all also prints the game directory.
`,
	"new": `new <name> [options]

Create an instance. Options are listed under "instance options" in help.
The account name, Java path and server are optional. Loader versions are
fetched from the official meta servers unless --loader-version is given.
The instance is installed immediately after it is created.
`,
	"edit": `edit <instance> [options]

Change an existing instance. The same options as "new" are accepted, plus
--name to rename it. Changing the Minecraft or loader version marks the
instance as not installed.
`,
	"rm": `rm <instance> [--files] [--yes]

Delete an instance. The game directory is kept unless --files is given.
Deletion asks for confirmation unless --yes is used.
`,
	"install": `install <instance>

Check or download the client, libraries, natives, logging config and assets
for the instance. Existing files are verified by SHA1.
`,
	"launch": `launch <instance> [--account <name>]

Start the game. The instance is installed first when needed. The account
defaults to the instance setting, then the selected account.
`,
	"stop": `stop <instance>

Ask a running game to stop, then kill it if it has not exited after six
seconds.
`,
	"info": `info <instance>

Print the version, loader, account, Java, memory, paths and timestamps of an
instance.
`,
	"versions": `versions [--all] [--limit <n>] [--search <text>]

Print Minecraft versions from the version manifest. Releases are shown by
default; --all includes snapshots and old versions.
`,
	"mods": `mods search <instance> [query] [--provider modrinth|curseforge]
mods install <instance> <project-id> [--provider ...] [--version <version-id>]
mods list <instance>

Install mods into the instance game directory. Modrinth works without a key;
CurseForge needs an API key in config or Settings.
`,
	"loaders": `loaders <loader> <minecraft-version>

Print loader versions. Supported loaders: vanilla, fabric, quilt, forge and
neoforge. The first version is usually the recommended or latest stable build.
`,
	"login": `login offline <name>
login microsoft [--client-id <id>]

Offline accounts use the standard OfflinePlayer UUID. Microsoft sign-in uses
the OAuth device-code flow and needs an Azure public client id, either in
config or with --client-id.
`,
	"config": `config
config get <key>
config set <key> <value>

Keys: java, mirror, concurrency, retries, client-id, curseforge-key,
web-address, web-port.
Set mirror to "mojang" or "bmclapi".
`,
	"pack": `pack install <file|url>

Import a Modrinth .mrpack or CurseForge zip into a new instance. The source can
be a local file or a direct download URL.
`,
	"where": `where [<instance>]

Print the data directory, and the game directory of an instance if one is
given.
`,
}

// PrintAbout prints the program information without a store.
func PrintAbout() {
	record.Println("amcl - Acovia Minecraft Launcher")
	record.Println("core: install, launch and manage Minecraft Java Edition")
	record.Println("repository:", core.ProjectURL)
	record.Println("license: GNU General Public License v3")
}

func (c *CLI) help(args []string) error {
	if len(args) == 0 {
		record.Print(replHelpText)
		return nil
	}
	name := strings.ToLower(args[0])
	if text, ok := commandHelp[name]; ok {
		record.Print(text)
		return nil
	}
	record.Print(replHelpText)
	return nil
}

func usageError(command, usage string) error {
	return fmt.Errorf("usage: amcl cli %s %s", command, usage)
}
