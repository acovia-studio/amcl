package cli

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"acovia.net/amcl/internal/record"
)

func (c *CLI) config(args []string) error {
	if len(args) == 0 {
		data, err := json.MarshalIndent(c.App.Store.Config(), "", "  ")
		if err != nil {
			return err
		}
		record.Println(string(data))
		return nil
	}
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) == 2 && options.args[0] == "get" {
		return c.getConfig(options.args[1])
	}
	if len(options.args) == 1 && options.args[0] == "get" {
		record.Println("usage: config get <key>")
		return nil
	}
	if len(options.args) < 3 || options.args[0] != "set" {
		return usageError("config", "[get|set <key> <value>]")
	}
	key := strings.ToLower(options.args[1])
	value := strings.Join(options.args[2:], " ")
	config := c.App.Store.Config()
	switch key {
	case "java", "java-path":
		config.JavaPath = value
	case "mirror":
		config.Download.Mirror = value
	case "concurrency":
		number, err := strconv.Atoi(value)
		if err != nil || number <= 0 {
			return fmt.Errorf("concurrency must be a positive integer")
		}
		config.Download.Concurrency = number
	case "retries":
		number, err := strconv.Atoi(value)
		if err != nil || number < 0 {
			return fmt.Errorf("retries must be a non-negative integer")
		}
		config.Download.Retries = number
	case "client-id", "microsoft-client-id":
		config.Auth.ClientID = value
	case "curseforge-key", "curseforge-api-key":
		config.Mods.CurseForgeAPIKey = value
	case "web-address", "address":
		config.Web.Address = value
	case "web-port", "port":
		number, err := strconv.Atoi(value)
		if err != nil || number <= 0 || number > 65535 {
			return fmt.Errorf("port must be between 1 and 65535")
		}
		config.Web.Port = number
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}
	if err := c.App.UpdateConfig(config); err != nil {
		return err
	}
	record.OK("updated", key)
	return nil
}

func (c *CLI) getConfig(key string) error {
	config := c.App.Store.Config()
	switch strings.ToLower(key) {
	case "java", "java-path":
		record.Println(emptyAs(config.JavaPath, "auto"))
	case "mirror":
		record.Println(config.Download.Mirror)
	case "concurrency":
		record.Println(config.Download.Concurrency)
	case "retries":
		record.Println(config.Download.Retries)
	case "client-id", "microsoft-client-id":
		record.Println(emptyAs(config.Auth.ClientID, "not set"))
	case "curseforge-key", "curseforge-api-key":
		record.Println(emptyAs(config.Mods.CurseForgeAPIKey, "not set"))
	case "web-address", "address":
		record.Println(config.Web.Address)
	case "web-port", "port":
		record.Println(config.Web.Port)
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}
	return nil
}

func (c *CLI) where(args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	record.Println("data:     ", c.App.Store.DataDir())
	if len(options.args) > 0 {
		instance, err := c.App.Store.Instance(options.args[0])
		if err != nil {
			return err
		}
		record.Println("game:     ", instance.GameDir)
	}
	return nil
}
