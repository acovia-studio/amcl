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
	"acovia.net/amcl/internal/cli"
	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
	"acovia.net/amcl/internal/web"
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
	global.Usage = func() {
		cli.PrintTopLevelHelp()
	}
	if err := global.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			cli.PrintTopLevelHelp()
			return nil
		}
		return err
	}
	if *helpShort || *helpLong {
		cli.PrintTopLevelHelp()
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
	if len(args) == 0 {
		return cli.New(application).Run(context.Background())
	}

	switch args[0] {
	case "cli":
		if len(args) > 1 {
			return cli.New(application).Execute(context.Background(), args[1:])
		}
		return cli.New(application).Run(context.Background())
	case "web":
		return runWeb(application, args[1:])
	case "help":
		if len(args) > 1 {
			return cli.New(application).Execute(context.Background(), args)
		}
		cli.PrintTopLevelHelp()
		return nil
	case "about":
		cli.PrintAbout()
		return nil
	case "version":
		record.Println("amcl", app.Version)
		return nil
	default:
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		return cli.New(application).Execute(ctx, args)
	}
}

func runWeb(application *app.App, args []string) error {
	config := application.Store.Config()
	flags := flag.NewFlagSet("amcl web", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	address := flags.String("addr", config.Web.Address, "listen address")
	flags.StringVar(address, "address", config.Web.Address, "listen address")
	port := flags.Int("port", config.Web.Port, "listen port")
	open := flags.Bool("open", config.Web.Open, "open the browser")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: amcl web [--addr <ip>] [--port <port>] [--open]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.Usage()
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument: %s", flags.Arg(0))
	}
	if *port < 0 || *port > 65535 {
		return fmt.Errorf("invalid port: %d", *port)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return web.Run(ctx, application, *address, *port, *open)
}
