package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"acovia.net/amcl/internal/app"
	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/modes"
	"acovia.net/amcl/internal/record"
	"golang.org/x/term"
)

func main() {
	if err := run(); err != nil {
		record.Error(err)
		os.Exit(1)
	}
}

func run() error {
	global := flag.NewFlagSet("amcl", flag.ContinueOnError)
	global.SetOutput(os.Stderr)
	dataDirFlag := global.String("data-dir", "", "data directory")
	colorFlag := global.Bool("color", false, "force colored output")
	noColorFlag := global.Bool("no-color", false, "disable colored output")
	timeFlag := global.Bool("time", false, "add timestamps to log lines")
	helpShort := global.Bool("h", false, "print help")
	helpLong := global.Bool("help", false, "print help")
	versionShort := global.Bool("v", false, "print version")
	versionLong := global.Bool("version", false, "print version")
	global.Usage = printHelp
	if err := global.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printHelp()
			return nil
		}
		return err
	}
	if *helpShort || *helpLong {
		printHelp()
		return nil
	}
	if *versionShort || *versionLong {
		record.Println("amcl", app.Version)
		return nil
	}

	record.EnableTimestamp = *timeFlag
	record.EnableColor = *colorFlag || (term.IsTerminal(int(os.Stdout.Fd())) && !*noColorFlag)

	dataDir, err := core.ResolveDataDir(*dataDirFlag)
	if err != nil {
		return err
	}
	store, err := core.OpenStore(dataDir.Path)
	if err != nil {
		return err
	}
	application := app.New(store)
	application.SetDataDirInfo(dataDir)

	args := global.Args()
	if len(args) > 0 && (args[0] == "help" || args[0] == "h") {
		printHelp()
		return nil
	}
	var mode modes.Mode
	var ok bool
	if len(args) > 0 {
		mode, ok = modes.Find(args[0])
		if !ok {
			return fmt.Errorf("unknown mode %q; run 'amcl help'", args[0])
		}
		args = args[1:]
	} else {
		mode, ok = modes.Default()
		if !ok {
			return fmt.Errorf("no default mode; run 'amcl help'")
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return mode.Run(ctx, application, args)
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
}
