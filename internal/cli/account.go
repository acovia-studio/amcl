package cli

import (
	"context"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"acovia.net/amcl/internal/app"
	"acovia.net/amcl/internal/record"
)

func (c *CLI) accounts() error {
	accounts := c.App.Store.Accounts()
	if len(accounts) == 0 {
		record.Info("no accounts yet; use 'login offline <name>' or 'login microsoft'")
		return nil
	}
	defaultID := c.App.Store.DefaultAccountID()
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "\tNAME\tTYPE\tUUID\tSTATUS")
	for _, account := range accounts {
		mark := ""
		if account.ID == defaultID {
			mark = "*"
		}
		status := "ready"
		if account.Expired(time.Now()) {
			status = "token expired"
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", mark, account.Name, account.TypeLabel(), account.UUID, status)
	}
	_ = writer.Flush()
	record.Print(builder.String())
	return nil
}

func (c *CLI) login(ctx context.Context, args []string) error {
	options, err := parseOptions(args, map[string]bool{"--client-id": true}, nil)
	if err != nil {
		return err
	}
	if len(options.args) < 1 {
		return usageError("login", "offline <name> | microsoft [--client-id <id>]")
	}
	switch options.args[0] {
	case "offline":
		return c.loginOffline(options)
	case "microsoft", "msa":
		return c.loginMicrosoft(ctx, options)
	default:
		return fmt.Errorf("unknown login type: %s", options.args[0])
	}
}

func (c *CLI) loginOffline(options *options) error {
	if len(options.args) < 2 {
		return usageError("login offline", "<name>")
	}
	name := strings.Join(options.args[1:], " ")
	account, err := c.App.AddOfflineAccount(name)
	if err != nil {
		return err
	}
	record.OK("added offline account", account.Name, "("+account.UUID+")")
	return nil
}

func (c *CLI) loginMicrosoft(ctx context.Context, options *options) error {
	job, err := c.App.StartMicrosoftLogin(options.value("--client-id", ""))
	if err != nil {
		return err
	}
	record.Info("starting Microsoft device-code login")
	lastMessage := ""
	deviceShown := false
	ticker := time.NewTicker(700 * time.Millisecond)
	defer ticker.Stop()
	for {
		snapshot := job.Snapshot(false)
		if snapshot.DeviceCode != nil && !deviceShown {
			deviceShown = true
			record.Println()
			record.Println("Open:", snapshot.DeviceCode.VerificationURI)
			record.Println("Code:", snapshot.DeviceCode.UserCode)
			record.Println()
		}
		if snapshot.Message != "" && snapshot.Message != lastMessage {
			lastMessage = snapshot.Message
			record.Info(snapshot.Message)
		}
		switch snapshot.Status {
		case "succeeded":
			record.OK("signed in")
			if account, ok := snapshot.Result.(app.AccountView); ok {
				record.Info("account:", account.Name, "("+account.UUID+")")
			}
			return nil
		case "failed", "cancelled":
			if snapshot.Error != "" {
				return fmt.Errorf("%s", snapshot.Error)
			}
			return fmt.Errorf("Microsoft login did not complete")
		}
		select {
		case <-ctx.Done():
			job.Cancel()
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (c *CLI) logout(args []string) error {
	options, err := parseOptions(args, nil, map[string]bool{"--yes": true})
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("logout", "<account> [--yes]")
	}
	account, err := c.App.Store.Account(options.args[0])
	if err != nil {
		return err
	}
	if !options.has("--yes") && !c.confirm("Remove account '"+account.Name+"'?") {
		record.Info("cancelled")
		return nil
	}
	if err := c.App.Store.DeleteAccount(account.ID); err != nil {
		return err
	}
	record.OK("removed account", account.Name)
	return nil
}

func (c *CLI) use(args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("use", "<account>")
	}
	account, err := c.App.Store.Account(options.args[0])
	if err != nil {
		return err
	}
	if err := c.App.Store.SetDefaultAccount(account.ID); err != nil {
		return err
	}
	record.OK("default account:", account.Name)
	return nil
}
