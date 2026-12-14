package cli

import (
	"fmt"
	"strings"

	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
)

var helpText = `amcl [global options] [command]

Acovia Minecraft Launcher core. With no command, amcl opens the interactive
CLI. Use "amcl cli" explicitly for the same thing, or "amcl web" for the
browser console.

commands:

	cli
		start the interactive command line.

	web [--addr <ip>] [--port <port>] [--open]
		start the web console. Defaults to 127.0.0.1:3280.

	help [command]
		print this help text or the help for one command.

	about
		print the name, repository and license.

	version
		print the version.

global options:

	--data-dir <dir>
		data directory. Defaults to the platform data directory.

	--color
		force colored output.

	--no-color
		disable colored output.

	--time
		add timestamps to log lines.

	-h --help
		print this help text.

	-v --version
		print the version.

files in the data directory:

	config.json       launcher settings
	instances.json    instance list
	accounts.json     local account tokens
`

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
	--memory <MiB>          maximum heap, default 2048
	--min-memory <MiB>      initial heap, default 512
	--width <px>            window width, default 854
	--height <px>           window height, default 480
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
shown. --all also prints the instance id and game directory.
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
	"where": `where [<instance>]

Print the data directory, and the game directory of an instance if one is
given.
`,
}

// PrintTopLevelHelp prints the help for the amcl command itself.
func PrintTopLevelHelp() {
	record.Print(helpText)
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
	return fmt.Errorf("usage: amcl %s %s", command, usage)
}
