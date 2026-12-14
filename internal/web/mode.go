package web

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"acovia.net/amcl/internal/app"
	"github.com/fovlin/opt"
)

// Run starts the web console. It is the default launcher mode.
func Run(ctx context.Context, application *app.App, args []string) error {
	config := application.Store.Config()
	address := config.Web.Address
	port := strconv.Itoa(config.Web.Port)
	var noOpen, help bool

	parser := opt.New()
	parser.StringVar(&address, "a", "addr", config.Web.Address)
	parser.StringVar(&address, "", "address", config.Web.Address)
	parser.StringVar(&port, "p", "port", strconv.Itoa(config.Web.Port))
	parser.BoolSwitch(&noOpen, "", "no-open")
	parser.BoolSwitch(&help, "h", "help")
	if err := parser.Parse(args); err != nil {
		return err
	}
	if help {
		printUsage()
		return nil
	}
	if rest := parser.Args(); len(rest) > 0 {
		return fmt.Errorf("unexpected argument: %s", rest[0])
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 0 || number > 65535 {
		return fmt.Errorf("invalid port: %s", port)
	}
	return Serve(ctx, application, address, number, !noOpen)
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: amcl web [--addr <ip>] [--port <port>] [--no-open]")
}
