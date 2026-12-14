package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"acovia.net/amcl/internal/app"
	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/modes"
	"acovia.net/amcl/internal/record"
	"github.com/fovlin/opt"
	"golang.org/x/term"
)

func main() {
	if err := run(); err != nil {
		record.Error(err)
		os.Exit(1)
	}
}

func run() error {
	globalArgs, modeName, modeArgs, err := splitGlobalArgs(os.Args[1:])
	if err != nil {
		return err
	}

	var (
		dataDir     string
		timeFlag    bool
		colorFlag   bool
		noColorFlag bool
		helpFlag    bool
		versionFlag bool
		noOpenFlag  bool
	)
	parser := opt.New()
	parser.StringVar(&dataDir, "", "data-dir", "")
	parser.BoolSwitch(&timeFlag, "", "time")
	parser.BoolSwitch(&colorFlag, "", "color")
	parser.BoolSwitch(&noColorFlag, "", "no-color")
	parser.BoolSwitch(&helpFlag, "h", "help")
	parser.BoolSwitch(&versionFlag, "v", "version")
	parser.BoolSwitch(&noOpenFlag, "", "no-open")
	if err := parser.Parse(globalArgs); err != nil {
		return err
	}
	if rest := parser.Args(); len(rest) > 0 {
		return fmt.Errorf("unknown mode %q; run 'amcl help'", rest[0])
	}
	if helpFlag {
		printHelp()
		return nil
	}
	if versionFlag {
		record.Println("amcl", app.Version)
		return nil
	}

	record.EnableTimestamp = timeFlag
	record.EnableColor = colorFlag || (term.IsTerminal(int(os.Stdout.Fd())) && !noColorFlag)

	dataDirInfo, err := core.ResolveDataDir(dataDir)
	if err != nil {
		return err
	}
	store, err := core.OpenStore(dataDirInfo.Path)
	if err != nil {
		return err
	}
	application := app.New(store)
	application.SetDataDirInfo(dataDirInfo)

	var mode modes.Mode
	var ok bool
	if modeName != "" {
		mode, ok = modes.Find(modeName)
		if !ok {
			return fmt.Errorf("unknown mode %q; run 'amcl help'", modeName)
		}
	} else {
		mode, ok = modes.Default()
		if !ok {
			return fmt.Errorf("no default mode; run 'amcl help'")
		}
	}
	if noOpenFlag {
		if mode.Name != "web" {
			return fmt.Errorf("--no-open is only valid for the web mode")
		}
		modeArgs = append(modeArgs, "--no-open")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return mode.Run(ctx, application, modeArgs)
}

func splitGlobalArgs(args []string) (global []string, mode string, modeArgs []string, err error) {
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--data-dir" {
			if index+1 >= len(args) {
				return nil, "", nil, fmt.Errorf("missing value for --data-dir")
			}
			index++
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if _, ok := modes.Find(arg); ok {
			return args[:index], arg, args[index+1:], nil
		}
		break
	}
	return args, "", nil, nil
}

func printHelp() {
	fmt.Fprintln(os.Stderr, "usage: amcl [global options] [mode] [mode options]")
	if mode, ok := modes.Default(); ok {
		fmt.Fprintf(os.Stderr, "       amcl                 start the default %s mode\n", mode.Name)
	}
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "modes:")
	for _, mode := range modes.All() {
		fmt.Fprintf(os.Stderr, "  %-8s %s\n", mode.Name, mode.Summary)
	}
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "global options:")
	fmt.Fprintln(os.Stderr, "  --data-dir <path>    data directory")
	fmt.Fprintln(os.Stderr, "  --time               add timestamps to log lines")
	fmt.Fprintln(os.Stderr, "  --color, --no-color  force or disable colored output")
	fmt.Fprintln(os.Stderr, "  --version            print version")
	fmt.Fprintln(os.Stderr, "  --no-open            do not open the browser (web mode)")
}
