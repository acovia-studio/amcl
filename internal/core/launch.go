package core

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type LaunchSpec struct {
	Java JavaInstallation
	Args []string
	Dir  string
	Env  []string
}

type RunningProcess struct {
	cmd       *exec.Cmd
	StartedAt time.Time
	finished  chan struct{}
	err       error
	stopOnce  sync.Once
	stopErr   error
}

func (p *RunningProcess) Done() <-chan struct{} {
	return p.finished
}

func (p *RunningProcess) Wait() error {
	<-p.finished
	return p.err
}

func (p *RunningProcess) Stop(grace time.Duration) error {
	p.stopOnce.Do(func() {
		if p.cmd == nil || p.cmd.Process == nil {
			return
		}
		if runtime.GOOS == "windows" {
			p.stopErr = p.cmd.Process.Kill()
			return
		}
		interruptErr := p.cmd.Process.Signal(os.Interrupt)
		select {
		case <-p.finished:
			if interruptErr != nil {
				p.stopErr = interruptErr
			}
			return
		case <-time.After(grace):
		}
		killErr := p.cmd.Process.Kill()
		if killErr != nil && interruptErr != nil {
			p.stopErr = fmt.Errorf("interrupt: %v, kill: %v", interruptErr, killErr)
		}
	})
	return p.stopErr
}

func (c *Client) BuildLaunchSpec(ctx context.Context, instance *Instance, account *Account) (*LaunchSpec, error) {
	if instance == nil {
		return nil, fmt.Errorf("instance is empty")
	}
	if account == nil {
		return nil, fmt.Errorf("no account is selected")
	}
	versionID := instance.VersionID
	if versionID == "" {
		versionID = instance.ResolvedVersionID()
	}
	resolved, err := c.ResolveVersion(ctx, versionID)
	if err != nil {
		return nil, fmt.Errorf("resolve version: %w", err)
	}

	required := 0
	if resolved.JavaVersion != nil {
		required = resolved.JavaVersion.MajorVersion
	} else {
		required = GuessJavaMajor(instance.Version)
	}
	java, err := SelectJava(c.JavaPreference(instance.JavaPath), required)
	if err != nil {
		return nil, err
	}

	features := Features{
		HasCustomResolution:  instance.Width > 0 && instance.Height > 0,
		HasQuickPlaysSupport: true,
	}
	if instance.Server != "" {
		features.IsQuickPlayMultiplayer = true
	}

	classpath, err := c.classpath(resolved, features)
	if err != nil {
		return nil, err
	}
	nativeDir := resolved.NativeDir(c.DataDir)
	if err := os.MkdirAll(nativeDir, 0o755); err != nil {
		return nil, err
	}

	assetsRoot := filepath.Join(c.DataDir, "assets")
	assetIndexName := resolved.Assets
	if resolved.AssetIndex != nil && resolved.AssetIndex.ID != "" {
		assetIndexName = resolved.AssetIndex.ID
	}
	if assetIndexName == "" {
		assetIndexName = resolved.BaseID
	}
	gameAssets := assetsRoot
	if resolved.AssetIndex != nil && resolved.AssetIndex.Virtual {
		gameAssets = filepath.Join(assetsRoot, "virtual", resolved.AssetIndex.ID)
	}

	authSession := "token:" + account.AccessToken + ":" + account.UUID
	userType := "legacy"
	if account.Type == AccountMicrosoft {
		userType = "msa"
	}
	width, height := instance.WindowSize()

	config := c.Config()
	clientID := config.Auth.ClientID
	if clientID == "" {
		clientID = "amcl"
	}
	values := map[string]string{
		"auth_player_name":      account.Name,
		"version_name":          resolved.ID,
		"game_directory":        instance.GameDir,
		"assets_root":           assetsRoot,
		"assets_index_name":     assetIndexName,
		"auth_uuid":             account.UUID,
		"auth_access_token":     account.AccessToken,
		"auth_session":          authSession,
		"clientid":              clientID,
		"auth_xuid":             account.XUID,
		"user_type":             userType,
		"version_type":          resolved.Type,
		"natives_directory":     nativeDir,
		"launcher_name":         "amcl",
		"launcher_version":      Version,
		"classpath":             classpath,
		"classpath_separator":   string(os.PathListSeparator),
		"library_directory":     filepath.Join(c.DataDir, "libraries"),
		"game_assets":           gameAssets,
		"resolution_width":      fmt.Sprint(width),
		"resolution_height":     fmt.Sprint(height),
		"user_properties":       "{}",
		"profile_name":          instance.Name,
		"quickPlayPath":         "",
		"quickPlaySingleplayer": "",
		"quickPlayMultiplayer":  instance.Server,
		"quickPlayRealms":       "",
	}
	if loggingPath := LoggingConfigPath(c.DataDir, resolved); loggingPath != "" {
		values["path"] = loggingPath
	}

	args := make([]string, 0, 64)
	jvmArgs := make([]string, 0, 32)
	hasClasspath := false
	hasNativesPath := false
	hasLogging := false
	for _, argument := range resolved.JVMArguments {
		if !argument.Allowed(features) {
			continue
		}
		for _, value := range argument.Values {
			expanded := substitute(value, values)
			if strings.Contains(value, "${classpath}") || value == "-cp" || value == "-classpath" {
				hasClasspath = true
			}
			if strings.Contains(value, "java.library.path") {
				hasNativesPath = true
			}
			if strings.Contains(value, "log4j") || strings.Contains(value, "logging") {
				hasLogging = true
			}
			jvmArgs = append(jvmArgs, expanded)
		}
	}
	if resolved.Logging != nil && resolved.Logging.Client.Argument != "" && !hasLogging {
		path := LoggingConfigPath(c.DataDir, resolved)
		if path != "" {
			jvmArgs = append(jvmArgs, substitute(resolved.Logging.Client.Argument, map[string]string{"path": path}))
		}
	}

	jvmArgs = appendMemoryArgs(jvmArgs, instance.MinMemoryMB, instance.MemoryMB)
	if !hasNativesPath {
		jvmArgs = append(jvmArgs, "-Djava.library.path="+nativeDir)
	}
	if !hasClasspath {
		jvmArgs = append(jvmArgs, "-cp", classpath)
	}
	jvmArgs = append(jvmArgs, "-Dminecraft.launcher.brand=amcl", "-Dminecraft.launcher.version="+Version)
	if runtime.GOOS == "darwin" && !containsArg(jvmArgs, "-XstartOnFirstThread") {
		jvmArgs = append(jvmArgs, "-XstartOnFirstThread")
	}
	for _, custom := range instance.JVMArgs {
		if strings.TrimSpace(custom) != "" {
			jvmArgs = append(jvmArgs, substitute(custom, values))
		}
	}
	args = append(args, jvmArgs...)
	args = append(args, resolved.MainClass)

	gameArgs := make([]string, 0, 32)
	if len(resolved.GameArguments) > 0 {
		for _, argument := range resolved.GameArguments {
			if !argument.Allowed(features) {
				continue
			}
			for _, value := range argument.Values {
				gameArgs = append(gameArgs, substitute(value, values))
			}
		}
	} else if resolved.LegacyArguments != "" {
		legacy, err := SplitCommandLine(resolved.LegacyArguments)
		if err != nil {
			return nil, fmt.Errorf("parse legacy arguments: %w", err)
		}
		for _, value := range legacy {
			gameArgs = append(gameArgs, substitute(value, values))
		}
	}

	if features.HasCustomResolution && !containsArg(gameArgs, "--width") {
		gameArgs = append(gameArgs, "--width", fmt.Sprint(width), "--height", fmt.Sprint(height))
	}
	if instance.Fullscreen && !containsArg(gameArgs, "--fullscreen") {
		gameArgs = append(gameArgs, "--fullscreen")
	}
	if instance.Server != "" && !containsArg(gameArgs, "--server") && !containsArg(gameArgs, "--quickPlayMultiplayer") {
		host, port := splitServer(instance.Server)
		if host != "" {
			gameArgs = append(gameArgs, "--server", host)
			if port != "" {
				gameArgs = append(gameArgs, "--port", port)
			}
		}
	}
	for _, custom := range instance.GameArgs {
		if strings.TrimSpace(custom) != "" {
			arguments, err := SplitCommandLine(custom)
			if err != nil {
				return nil, fmt.Errorf("parse game arguments: %w", err)
			}
			for _, value := range arguments {
				gameArgs = append(gameArgs, substitute(value, values))
			}
		}
	}
	args = append(args, gameArgs...)

	if err := os.MkdirAll(instance.GameDir, 0o755); err != nil {
		return nil, err
	}
	return &LaunchSpec{
		Java: java,
		Args: args,
		Dir:  instance.GameDir,
		Env:  os.Environ(),
	}, nil
}

func (c *Client) Launch(ctx context.Context, instance *Instance, account *Account, onLine func(string)) (*RunningProcess, error) {
	spec, err := c.BuildLaunchSpec(ctx, instance, account)
	if err != nil {
		return nil, err
	}
	return StartProcess(ctx, spec, onLine)
}

func StartProcess(ctx context.Context, spec *LaunchSpec, onLine func(string)) (*RunningProcess, error) {
	command := exec.CommandContext(ctx, spec.Java.Path, spec.Args...)
	command.Dir = spec.Dir
	command.Env = spec.Env

	logPath := filepath.Join(spec.Dir, "logs", "amcl-console.log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return nil, fmt.Errorf("create game log directory: %w", err)
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open game log: %w", err)
	}
	command.Stdout = logFile
	command.Stderr = logFile
	detach(command)
	if err := command.Start(); err != nil {
		_ = logFile.Close()
		return nil, fmt.Errorf("failed to start Java: %w", err)
	}

	running := &RunningProcess{
		cmd:       command,
		StartedAt: time.Now(),
		finished:  make(chan struct{}),
	}

	go tailProcessLog(logPath, running.finished, onLine)
	go func() {
		err := command.Wait()
		_ = logFile.Close()
		running.err = err
		close(running.finished)
	}()
	return running, nil
}

func scanOutput(reader io.Reader, handle func(string)) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	formatter := newLogFormatter(handle)
	for scanner.Scan() {
		formatter.Line(scanner.Text())
	}
	formatter.Flush()
	return scanner.Err()
}

// tailProcessLog follows the console log file. Redirecting the game's output
// to a file instead of an inherited pipe keeps it independent from the
// launcher: the game keeps running and writing after the launcher exits.
func tailProcessLog(path string, done <-chan struct{}, onLine func(string)) {
	formatter := newLogFormatter(onLine)
	var offset int64
	pending := ""
	read := func() {
		info, err := os.Stat(path)
		if err != nil {
			return
		}
		if info.Size() < offset {
			offset = 0
			pending = ""
		}
		if info.Size() <= offset {
			return
		}
		file, err := os.Open(path)
		if err != nil {
			return
		}
		defer file.Close()
		if _, err := file.Seek(offset, io.SeekStart); err != nil {
			return
		}
		data, err := io.ReadAll(file)
		if err != nil {
			return
		}
		offset += int64(len(data))
		pending += string(data)
		for {
			index := strings.IndexByte(pending, '\n')
			if index < 0 {
				return
			}
			formatter.Line(strings.TrimSuffix(pending[:index], "\r"))
			pending = pending[index+1:]
		}
	}
	for {
		read()
		select {
		case <-done:
			read()
			if pending != "" {
				formatter.Line(strings.TrimSuffix(pending, "\r"))
			}
			formatter.Flush()
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (c *Client) classpath(resolved *ResolvedVersion, features Features) (string, error) {
	paths := make([]string, 0, len(resolved.Libraries)+1)
	seen := make(map[string]bool)
	for _, library := range resolved.Libraries {
		if !library.Allowed(features) {
			continue
		}
		if library.Downloads.Artifact == nil && len(library.Downloads.Classifiers) > 0 {
			continue
		}
		artifactPath, err := library.ArtifactPath()
		if err != nil {
			continue
		}
		fullPath := filepath.Join(c.DataDir, "libraries", filepath.FromSlash(artifactPath))
		if _, err := os.Stat(fullPath); err != nil {
			return "", fmt.Errorf("missing library %s; reinstall the instance", artifactPath)
		}
		if seen[fullPath] {
			continue
		}
		seen[fullPath] = true
		paths = append(paths, fullPath)
	}
	clientJar := resolved.ClientJar(c.DataDir)
	if _, err := os.Stat(clientJar); err != nil {
		return "", fmt.Errorf("client jar is missing; reinstall the instance")
	}
	if !seen[clientJar] {
		paths = append(paths, clientJar)
	}
	return strings.Join(paths, string(os.PathListSeparator)), nil
}

func appendMemoryArgs(args []string, minMB, maxMB int) []string {
	hasMin, hasMax := false, false
	for _, arg := range args {
		if strings.HasPrefix(arg, "-Xms") {
			hasMin = true
		}
		if strings.HasPrefix(arg, "-Xmx") {
			hasMax = true
		}
	}
	if !hasMin && minMB > 0 {
		args = append(args, fmt.Sprintf("-Xms%dM", minMB))
	}
	if !hasMax && maxMB > 0 {
		args = append(args, fmt.Sprintf("-Xmx%dM", maxMB))
	}
	return args
}

func containsArg(args []string, wanted string) bool {
	for _, arg := range args {
		if arg == wanted {
			return true
		}
	}
	return false
}

func substitute(value string, values map[string]string) string {
	if !strings.Contains(value, "${") {
		return value
	}
	var builder strings.Builder
	for {
		start := strings.Index(value, "${")
		if start < 0 {
			builder.WriteString(value)
			break
		}
		end := strings.Index(value[start+2:], "}")
		if end < 0 {
			builder.WriteString(value)
			break
		}
		end += start + 2
		builder.WriteString(value[:start])
		key := value[start+2 : end]
		builder.WriteString(values[key])
		value = value[end+1:]
	}
	return builder.String()
}

// SplitCommandLine splits a command line into arguments, honouring single and
// double quotes and backslash escapes.
func SplitCommandLine(value string) ([]string, error) {
	var result []string
	var current strings.Builder
	var quote rune
	escaped := false
	flush := func() {
		if current.Len() > 0 {
			result = append(result, current.String())
			current.Reset()
		}
	}
	for _, char := range value {
		switch {
		case escaped:
			current.WriteRune(char)
			escaped = false
		case char == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if char == quote {
				quote = 0
			} else {
				current.WriteRune(char)
			}
		case char == '"' || char == '\'':
			quote = char
		case char == ' ' || char == '\t' || char == '\n':
			flush()
		default:
			current.WriteRune(char)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote")
	}
	flush()
	return result, nil
}

func splitServer(value string) (string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ""
	}
	if strings.HasPrefix(value, "[") {
		if end := strings.Index(value, "]"); end > 0 {
			host := value[1:end]
			if len(value) > end+2 && value[end+1] == ':' {
				return host, value[end+2:]
			}
			return host, ""
		}
	}
	if strings.Count(value, ":") == 1 {
		parts := strings.SplitN(value, ":", 2)
		return parts[0], parts[1]
	}
	return value, ""
}
