package web

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"acovia.net/amcl/internal/app"
)

// Run starts the web console. It is the default launcher mode.
func Run(ctx context.Context, application *app.App, args []string) error {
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
	return Serve(ctx, application, *address, *port, *open)
}
