package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"acovia.net/amcl/internal/app"
	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
	"golang.org/x/term"
)

type CLI struct {
	App      *app.App
	terminal *term.Terminal
	reader   *bufio.Reader
}

type readWriter struct {
	io.Reader
	io.Writer
}

func New(application *app.App) *CLI {
	return &CLI{
		App:    application,
		reader: bufio.NewReader(os.Stdin),
	}
}

func (c *CLI) Run(ctx context.Context) error {
	interactive := term.IsTerminal(int(os.Stdin.Fd()))
	if interactive {
		oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err != nil {
			return fmt.Errorf("repl needs a terminal: %w", err)
		}
		defer func() {
			_ = term.Restore(int(os.Stdin.Fd()), oldState)
		}()
		record.Terminal = true
		c.terminal = term.NewTerminal(readWriter{Reader: os.Stdin, Writer: os.Stdout}, "amcl > ")
		c.terminal.AutoCompleteCallback = c.complete
	}

	record.Printf("Acovia Minecraft Launcher %s\n", app.Version)
	record.Println("Type 'help' for commands, 'exit' to quit.")

	for {
		var line string
		var err error
		if c.terminal != nil {
			line, err = c.terminal.ReadLine()
		} else {
			record.Print("amcl > ")
			line, err = c.reader.ReadString('\n')
			line = strings.TrimSpace(line)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		args, parseErr := splitCommandLine(line)
		if parseErr != nil {
			record.Error(parseErr)
			continue
		}
		if len(args) == 0 {
			continue
		}
		if err := c.Execute(ctx, args); err != nil {
			if errors.Is(err, errExit) {
				return nil
			}
			record.Error(err)
		}
	}
}

func (c *CLI) Execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing command")
	}
	command := strings.ToLower(args[0])
	args = args[1:]

	switch command {
	case "help", "h", "?", "--help", "-h":
		return c.help(args)
	case "about":
		return c.about()
	case "version", "--version", "-v":
		record.Println("amcl", app.Version)
		return nil
	case "list", "ls":
		return c.list(args)
	case "new", "create", "add":
		return c.create(ctx, args)
	case "edit", "set":
		return c.edit(ctx, args)
	case "rm", "remove", "delete":
		return c.remove(args)
	case "install", "download":
		return c.install(ctx, args)
	case "launch", "run", "play":
		return c.launch(ctx, args)
	case "stop", "kill":
		return c.stop(args)
	case "info", "show":
		return c.info(args)
	case "versions", "version-list":
		return c.versions(ctx, args)
	case "loaders":
		return c.loaders(ctx, args)
	case "mods":
		return c.mods(ctx, args)
	case "pack", "modpack":
		return c.pack(ctx, args)
	case "java", "javas":
		return c.java()
	case "accounts", "account":
		return c.accounts()
	case "login":
		return c.login(ctx, args)
	case "logout":
		return c.logout(args)
	case "use", "select":
		return c.use(args)
	case "config":
		return c.config(args)
	case "where":
		return c.where(args)
	case "clear", "cls":
		record.Print("\033[2J\033[H")
		return nil
	case "exit", "quit", "q":
		return errExit
	default:
		return fmt.Errorf("unknown command: %s (type 'help')", command)
	}
}

var errExit = errors.New("exit")

func (c *CLI) about() error {
	PrintAbout()
	return nil
}

func (c *CLI) readLine(prompt string) (string, error) {
	if c.terminal != nil {
		c.terminal.SetPrompt(prompt)
		defer c.terminal.SetPrompt("amcl > ")
		return c.terminal.ReadLine()
	}
	record.Print(prompt)
	return c.reader.ReadString('\n')
}

func (c *CLI) confirm(question string) bool {
	answer, err := c.readLine(question + " [y/N] ")
	if err != nil {
		return false
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

/* completion ------------------------------------------------------------- */

func (c *CLI) complete(line string, pos int, key rune) (string, int, bool) {
	if key != '\t' {
		return line, pos, false
	}
	if pos > len(line) {
		pos = len(line)
	}
	start := strings.LastIndexAny(line[:pos], " \t") + 1
	word := line[start:pos]
	before := strings.TrimSpace(line[:start])
	var candidates []string
	if before == "" {
		candidates = commandNames()
	} else {
		candidates = c.argumentCandidates(before)
	}

	filtered := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if strings.HasPrefix(strings.ToLower(candidate), strings.ToLower(word)) {
			filtered = append(filtered, candidate)
		}
	}
	if len(filtered) == 0 {
		return line, pos, false
	}
	sort.Strings(filtered)
	common := commonPrefix(filtered)
	if common != "" && common != word {
		replacement := common
		if len(filtered) == 1 {
			replacement += " "
		}
		return line[:start] + replacement + line[pos:], start + len(replacement), true
	}
	if len(filtered) > 1 && c.terminal != nil {
		_, _ = c.terminal.Write([]byte("\r\n  " + strings.Join(filtered, "  ") + "\r\n"))
	}
	return line, pos, false
}

func (c *CLI) argumentCandidates(before string) []string {
	fields, _ := splitCommandLine(before)
	if len(fields) == 0 {
		return commandNames()
	}
	command := strings.ToLower(fields[0])
	argIndex := len(fields) - 1
	if argIndex < 1 {
		argIndex = 1
	}
	switch command {
	case "new", "create", "add", "edit", "set", "rm", "remove", "delete",
		"install", "download", "launch", "run", "play", "stop", "kill",
		"info", "show":
		if argIndex == 1 {
			return c.instanceCandidates()
		}
		return optionCandidates(command)
	case "login":
		if argIndex == 1 {
			return []string{"offline", "microsoft"}
		}
		return []string{"--client-id"}
	case "logout", "use", "select":
		return c.accountCandidates()
	case "loaders":
		if argIndex == 1 {
			return core.LoaderTypes
		}
		return nil
	case "mods":
		if argIndex == 1 {
			return []string{"search", "install", "list"}
		}
		if argIndex == 2 {
			return c.instanceCandidates()
		}
		return []string{"--provider", "--version"}
	case "config":
		if argIndex == 1 {
			return []string{"set", "get"}
		}
		if argIndex == 2 {
			return []string{"java", "mirror", "concurrency", "retries", "client-id", "curseforge-key", "web-address", "web-port"}
		}
		return nil
	case "help", "h", "?":
		return commandNames()
	case "versions", "version-list":
		return []string{"--all", "--limit", "--search"}
	case "list", "ls":
		return []string{"--all"}
	}
	return nil
}

func commandNames() []string {
	return []string{
		"help", "about", "version", "list", "new", "edit", "rm", "install",
		"launch", "stop", "info", "versions", "loaders", "mods", "java",
		"accounts", "login", "logout", "use", "config", "where", "clear", "exit",
	}
}

func (c *CLI) instanceCandidates() []string {
	instances := c.App.Store.Instances()
	result := make([]string, 0, len(instances))
	for _, instance := range instances {
		result = append(result, quoteCandidate(instance.Name))
	}
	return result
}

func (c *CLI) accountCandidates() []string {
	accounts := c.App.Store.Accounts()
	result := make([]string, 0, len(accounts))
	for _, account := range accounts {
		result = append(result, quoteCandidate(account.Name))
	}
	return result
}

func quoteCandidate(value string) string {
	if strings.ContainsAny(value, " \t") {
		return `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
	}
	return value
}

func optionCandidates(command string) []string {
	switch command {
	case "new", "create", "add":
		return []string{"--version", "--loader", "--loader-version", "--memory", "--min-memory", "--server", "--fullscreen", "--windowed", "--account", "--java"}
	case "edit", "set":
		return []string{"--name", "--version", "--loader", "--loader-version", "--memory", "--min-memory", "--server", "--fullscreen", "--windowed", "--account", "--java"}
	case "rm", "remove", "delete":
		return []string{"--files", "--yes"}
	case "install", "download", "launch", "run", "play":
		return []string{"--account"}
	case "info", "show", "stop", "kill", "console":
		return nil
	}
	return nil
}

func commonPrefix(values []string) string {
	if len(values) == 0 {
		return ""
	}
	prefix := values[0]
	for _, value := range values[1:] {
		for !strings.HasPrefix(strings.ToLower(value), strings.ToLower(prefix)) {
			if prefix == "" {
				return ""
			}
			prefix = prefix[:len(prefix)-1]
		}
	}
	return prefix
}

/* arguments -------------------------------------------------------------- */

type optionValue struct {
	value string
	set   bool
}

type options struct {
	args   []string
	values map[string]optionValue
}

func parseOptions(args []string, valueFlags map[string]bool, boolFlags map[string]bool) (*options, error) {
	result := &options{values: make(map[string]optionValue)}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if !strings.HasPrefix(arg, "--") || arg == "--" {
			if arg == "--" {
				result.args = append(result.args, args[index+1:]...)
				break
			}
			result.args = append(result.args, arg)
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if boolFlags[name] {
			if hasValue {
				return nil, fmt.Errorf("%s does not take a value", name)
			}
			result.values[name] = optionValue{set: true}
			continue
		}
		if !valueFlags[name] {
			return nil, fmt.Errorf("unknown option: %s", name)
		}
		if !hasValue {
			if index+1 >= len(args) {
				return nil, fmt.Errorf("missing value for %s", name)
			}
			index++
			value = args[index]
		}
		result.values[name] = optionValue{value: value, set: true}
	}
	return result, nil
}

func (o *options) value(name, fallback string) string {
	if value, ok := o.values[name]; ok {
		return value.value
	}
	return fallback
}

func (o *options) has(name string) bool {
	value, ok := o.values[name]
	return ok && value.set
}

func splitCommandLine(value string) ([]string, error) {
	return core.SplitCommandLine(value)
}
