package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"acovia.net/amcl/internal/core"
)

const Version = core.Version

type App struct {
	Store  *core.Store
	Client *core.Client
	Hub    *Hub
	Jobs   *Jobs

	dataDirInfo core.DataDirInfo

	mu            sync.Mutex
	procs         map[string]*core.RunningProcess
	stopRequested map[string]bool

	javaMu   sync.Mutex
	javaKey  string
	javaAt   time.Time
	javaList []core.JavaInstallation
}

func New(store *core.Store) *App {
	hub := NewHub()
	app := &App{
		Store:         store,
		Client:        core.NewClient(store.DataDir(), store.Config),
		Hub:           hub,
		Jobs:          NewJobs(hub),
		procs:         make(map[string]*core.RunningProcess),
		stopRequested: make(map[string]bool),
	}
	return app
}

type InstanceView struct {
	core.Instance
	Running bool `json:"running"`
}

type AccountView struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Name      string     `json:"name"`
	UUID      string     `json:"uuid"`
	Default   bool       `json:"default"`
	Expired   bool       `json:"expired"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type State struct {
	Version        string                  `json:"version"`
	DataDir        string                  `json:"data_dir"`
	DefaultDataDir string                  `json:"default_data_dir"`
	DataDirSource  string                  `json:"data_dir_source"`
	Config         core.Config             `json:"config"`
	Instances      []InstanceView          `json:"instances"`
	Accounts       []AccountView           `json:"accounts"`
	DefaultAccount string                  `json:"default_account,omitempty"`
	Javas          []core.JavaInstallation `json:"javas"`
	Jobs           []*JobSnapshot          `json:"jobs"`
}

func (a *App) SetDataDirInfo(info core.DataDirInfo) {
	a.dataDirInfo = info
}

func (a *App) DataDirInfo() core.DataDirInfo {
	info := a.dataDirInfo
	if info.Path == "" {
		info.Path = a.Store.DataDir()
		info.Default, _ = core.PlatformDataDir()
		info.Source = "default"
	}
	return info
}

func (a *App) SetDataDir(value string) (core.DataDirInfo, bool, error) {
	info, err := core.SaveDataDir(value)
	if err != nil {
		return info, false, err
	}
	a.dataDirInfo = info
	return info, info.Path != a.Store.DataDir(), nil
}

func (a *App) State() State {
	info := a.DataDirInfo()
	return State{
		Version:        Version,
		DataDir:        a.Store.DataDir(),
		DefaultDataDir: info.Default,
		DataDirSource:  info.Source,
		Config:         a.Store.Config(),
		Instances:      a.InstanceViews(),
		Accounts:       a.AccountViews(),
		DefaultAccount: a.Store.DefaultAccountID(),
		Javas:          a.Javas(),
		Jobs:           a.Jobs.Snapshots(false, 20),
	}
}

// Javas caches Java detection briefly: every /api/state refresh would
// otherwise spawn `java -version` for each candidate again.
func (a *App) Javas() []core.JavaInstallation {
	key := a.Store.Config().JavaPath
	a.javaMu.Lock()
	if a.javaKey == key && time.Since(a.javaAt) < 30*time.Second {
		result := append([]core.JavaInstallation(nil), a.javaList...)
		a.javaMu.Unlock()
		return result
	}
	a.javaMu.Unlock()

	list := core.DetectJavas(key)
	a.javaMu.Lock()
	a.javaKey, a.javaAt, a.javaList = key, time.Now(), list
	a.javaMu.Unlock()
	return append([]core.JavaInstallation(nil), list...)
}

func (a *App) InstanceViews() []InstanceView {
	instances := a.Store.Instances()
	running := a.RunningInstances()
	runningSet := make(map[string]bool, len(running))
	for _, id := range running {
		runningSet[id] = true
	}
	views := make([]InstanceView, 0, len(instances))
	for _, instance := range instances {
		views = append(views, InstanceView{
			Instance: instance,
			Running:  runningSet[instance.ID],
		})
	}
	return views
}

func (a *App) AccountViews() []AccountView {
	defaultID := a.Store.DefaultAccountID()
	accounts := a.Store.Accounts()
	views := make([]AccountView, 0, len(accounts))
	for _, account := range accounts {
		views = append(views, newAccountView(account, defaultID))
	}
	return views
}

func newAccountView(account core.Account, defaultID string) AccountView {
	view := AccountView{
		ID:        account.ID,
		Type:      account.Type,
		Name:      account.Name,
		UUID:      account.UUID,
		Default:   account.ID == defaultID,
		Expired:   account.Expired(time.Now()),
		CreatedAt: account.CreatedAt,
	}
	if !account.ExpiresAt.IsZero() {
		expires := account.ExpiresAt
		view.ExpiresAt = &expires
	}
	return view
}

func (a *App) InstanceView(id string) (InstanceView, error) {
	instance, err := a.Store.Instance(id)
	if err != nil {
		return InstanceView{}, err
	}
	return a.view(instance), nil
}

func (a *App) CreateInstance(instance core.Instance) (core.Instance, error) {
	instance.ID = ""
	return a.Store.CreateInstance(instance)
}

func (a *App) UpdateInstance(instance core.Instance) (core.Instance, error) {
	return a.Store.UpdateInstance(instance)
}

func (a *App) DeleteInstance(id string, deleteFiles bool) error {
	instance, err := a.Store.Instance(id)
	if err != nil {
		return err
	}
	if a.IsRunning(instance.ID) {
		return fmt.Errorf("The instance is running and cannot be deleted")
	}
	return a.Store.DeleteInstance(instance.ID, deleteFiles)
}

func (a *App) AddOfflineAccount(name string) (AccountView, error) {
	account, err := core.NewOfflineAccount(name)
	if err != nil {
		return AccountView{}, err
	}
	saved, err := a.Store.AddAccount(account)
	if err != nil {
		return AccountView{}, err
	}
	return a.accountView(saved), nil
}

func (a *App) accountView(account core.Account) AccountView {
	return newAccountView(account, a.Store.DefaultAccountID())
}

func (a *App) StartMicrosoftLogin(clientID string) (*Job, error) {
	clientID = a.Client.MicrosoftClientID(clientID)
	if clientID == "" {
		return nil, fmt.Errorf("Microsoft client ID is not configured. Add an Azure public client ID in Settings.")
	}
	return a.Jobs.Start("login", "Microsoft", "", func(ctx context.Context, job *Job) (any, error) {
		job.Update("device-code", "Requesting a device code from Microsoft")
		code, err := a.Client.BeginMicrosoftLogin(ctx, clientID)
		if err != nil {
			return nil, err
		}
		job.SetDeviceCode(code)
		job.Update("waiting", "Complete the Microsoft sign-in in your browser")
		account, err := a.Client.CompleteMicrosoftLogin(ctx, clientID, code, func(message string) {
			job.Update("waiting", message)
		})
		if err != nil {
			return nil, err
		}
		saved, err := a.Store.AddAccount(*account)
		if err != nil {
			return nil, err
		}
		job.Log(fmt.Sprintf("Signed in as Microsoft account %s", saved.Name))
		return a.accountView(saved), nil
	}), nil
}

func (a *App) RefreshMicrosoft(ctx context.Context, account core.Account) (core.Account, error) {
	clientID := a.Client.MicrosoftClientID("")
	if clientID == "" {
		return account, fmt.Errorf("Microsoft client ID is not configured; cannot refresh the sign-in")
	}
	fresh, err := a.Client.RefreshMicrosoftAccount(ctx, account, clientID)
	if err != nil {
		return account, err
	}
	saved, err := a.Store.AddAccount(*fresh)
	if err != nil {
		return account, err
	}
	return saved, nil
}

func (a *App) SelectAccount(instance *core.Instance, accountID string) (core.Account, error) {
	if accountID == "" && instance != nil {
		accountID = instance.AccountID
	}
	if accountID == "" {
		accountID = a.Store.DefaultAccountID()
	}
	if accountID == "" {
		return core.Account{}, fmt.Errorf("No account yet. Add an offline account or sign in with Microsoft first.")
	}
	account, err := a.Store.Account(accountID)
	if err != nil {
		return core.Account{}, err
	}
	if account.Type == core.AccountMicrosoft && (account.AccessToken == "" || account.Expired(time.Now())) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		account, err = a.RefreshMicrosoft(ctx, account)
		if err != nil {
			return core.Account{}, err
		}
	}
	return account, nil
}

func (a *App) StartInstall(instanceID string) (*Job, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return nil, err
	}
	if a.IsRunning(instance.ID) {
		return nil, fmt.Errorf("The instance is running")
	}
	return a.Jobs.Start("install", instance.Name, instance.ID, func(ctx context.Context, job *Job) (any, error) {
		installed, err := a.installInstance(ctx, instance, false, job.Report)
		if err != nil {
			return nil, err
		}
		return a.view(installed), nil
	}), nil
}

func (a *App) StartLaunch(instanceID, accountID string) (*Job, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return nil, err
	}
	if a.IsRunning(instance.ID) {
		return nil, fmt.Errorf("The instance is running")
	}
	account, err := a.SelectAccount(&instance, accountID)
	if err != nil {
		return nil, err
	}
	return a.Jobs.Start("launch", instance.Name, instance.ID, func(ctx context.Context, job *Job) (any, error) {
		job.Update("verify", "Verifying game files")
		verified, err := a.installInstance(ctx, instance, true, job.Report)
		if err != nil {
			return nil, err
		}
		job.Update("launch", "Starting Minecraft")
		process, err := a.Client.Launch(ctx, &verified, &account, job.Log)
		if err != nil {
			return nil, err
		}
		a.setProcess(verified.ID, process)
		defer a.clearProcess(verified.ID)
		job.Update("running", "Minecraft is running")
		waitErr := process.Wait()
		if waitErr != nil {
			if a.stopWasRequested(verified.ID) || ctx.Err() != nil {
				job.Update("stopped", "The game has stopped")
				return nil, nil
			}
			return nil, fmt.Errorf("The game exited with an error: %w", waitErr)
		}
		return a.view(verified), nil
	}), nil
}

// installInstance installs or verifies one instance and records the resulting
// version id, returning the freshly stored instance.
func (a *App) installInstance(ctx context.Context, instance core.Instance, verify bool, reporter core.Reporter) (core.Instance, error) {
	var err error
	if verify {
		err = a.Client.Verify(ctx, &instance, reporter)
	} else {
		err = a.Client.Install(ctx, &instance, reporter)
	}
	if err != nil {
		return core.Instance{}, err
	}
	if err := a.Store.MarkInstalled(instance.ID, instance.VersionID); err != nil {
		return core.Instance{}, err
	}
	return a.Store.Instance(instance.ID)
}

func (a *App) InstallDirect(ctx context.Context, instanceID string, reporter core.Reporter) (core.Instance, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return core.Instance{}, err
	}
	if a.IsRunning(instance.ID) {
		return core.Instance{}, fmt.Errorf("The instance is running")
	}
	return a.installInstance(ctx, instance, false, reporter)
}

func (a *App) LaunchDirect(ctx context.Context, instanceID, accountID string, reporter core.Reporter, onLine func(string)) (*core.RunningProcess, core.Instance, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return nil, core.Instance{}, err
	}
	if a.IsRunning(instance.ID) {
		return nil, instance, fmt.Errorf("The instance is running")
	}
	account, err := a.SelectAccount(&instance, accountID)
	if err != nil {
		return nil, instance, err
	}
	verified, err := a.installInstance(ctx, instance, true, reporter)
	if err != nil {
		return nil, instance, err
	}
	process, err := a.Client.Launch(ctx, &verified, &account, onLine)
	if err != nil {
		return nil, verified, err
	}
	a.setProcess(verified.ID, process)
	go func() {
		_ = process.Wait()
		a.clearProcess(verified.ID)
	}()
	return process, verified, nil
}

func (a *App) StopInstance(id string) error {
	instance, err := a.Store.Instance(id)
	if err != nil {
		return err
	}
	a.mu.Lock()
	process := a.procs[instance.ID]
	if process != nil {
		a.stopRequested[instance.ID] = true
	}
	a.mu.Unlock()
	if process == nil {
		return fmt.Errorf("The instance is not running")
	}
	return process.Stop(6 * time.Second)
}

func (a *App) RunningInstances() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := make([]string, 0, len(a.procs))
	for id := range a.procs {
		result = append(result, id)
	}
	return result
}

func (a *App) IsRunning(id string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.procs[id]
	return ok
}

func (a *App) setProcess(id string, process *core.RunningProcess) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.procs[id] = process
	delete(a.stopRequested, id)
}

func (a *App) clearProcess(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.procs, id)
}

func (a *App) stopWasRequested(id string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stopRequested[id]
}

func (a *App) view(instance core.Instance) InstanceView {
	return InstanceView{Instance: instance, Running: a.IsRunning(instance.ID)}
}

type VersionView struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	ReleaseTime string `json:"release_time"`
}

func (a *App) Versions(ctx context.Context, includeAll bool) ([]VersionView, error) {
	manifest, err := a.Client.GetVersionManifest(ctx, false)
	if err != nil {
		return nil, err
	}
	result := make([]VersionView, 0, len(manifest.Versions))
	for _, version := range manifest.Versions {
		if !includeAll && version.Type != "release" {
			continue
		}
		result = append(result, VersionView{
			ID:          version.ID,
			Type:        version.Type,
			ReleaseTime: version.ReleaseTime,
		})
	}
	return result, nil
}

func (a *App) SearchMods(ctx context.Context, instanceID, provider, query string, offset, limit int) (core.ModSearchResult, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return core.ModSearchResult{}, err
	}
	return a.Client.SearchMods(ctx, &instance, provider, query, offset, limit)
}

func (a *App) InstallMod(ctx context.Context, instanceID, provider, projectID, versionID string, reporter core.Reporter) (core.InstalledMod, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return core.InstalledMod{}, err
	}
	return a.Client.InstallMod(ctx, &instance, provider, projectID, versionID, reporter)
}

func (a *App) StartInstallMod(instanceID, provider, projectID, versionID string) (*Job, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return nil, err
	}
	if instance.Loader == "vanilla" {
		return nil, fmt.Errorf("Vanilla instances cannot load mods")
	}
	return a.Jobs.Start("mod", instance.Name, instance.ID, func(ctx context.Context, job *Job) (any, error) {
		job.Update("mods", "Installing mod")
		return a.Client.InstallMod(ctx, &instance, provider, projectID, versionID, job.Report)
	}), nil
}

func (a *App) ModUpdates(ctx context.Context, instanceID string) ([]core.ModUpdate, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return nil, err
	}
	return a.Client.CheckModUpdates(ctx, &instance)
}

func (a *App) StartUpdateMods(instanceID string, updates []core.ModUpdate, dependencies bool) (*Job, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return nil, err
	}
	if instance.Loader == "vanilla" {
		return nil, fmt.Errorf("Vanilla instances cannot load mods")
	}
	if len(updates) == 0 {
		return nil, fmt.Errorf("no mods selected")
	}
	return a.Jobs.Start("mod-update", instance.Name, instance.ID, func(ctx context.Context, job *Job) (any, error) {
		updated := make([]core.InstalledMod, 0, len(updates))
		selected := make(map[string]bool)
		for _, update := range updates {
			label := update.Name
			if label == "" {
				label = update.Filename
			}
			job.Update("mods", "Updating "+label)
			mod, err := a.Client.UpdateMod(ctx, &instance, update.Filename, update.Provider, update.ProjectID, update.VersionID, job.Report)
			if err != nil {
				return nil, err
			}
			updated = append(updated, mod)
			selected[update.Provider+"\n"+update.ProjectID] = true
		}
		if dependencies {
			seen := make(map[string]bool)
			for _, update := range updates {
				for _, dependency := range update.Dependencies {
					if !dependency.Required || dependency.ProjectID == "" {
						continue
					}
					key := update.Provider + "\n" + dependency.ProjectID
					if selected[key] || seen[key] {
						continue
					}
					seen[key] = true
					job.Update("mods", "Installing dependency")
					if _, err := a.Client.InstallMod(ctx, &instance, update.Provider, dependency.ProjectID, dependency.VersionID, job.Report); err != nil {
						return nil, err
					}
				}
			}
		}
		return updated, nil
	}), nil
}

func (a *App) InstalledMods(instanceID string) ([]core.InstalledMod, error) {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return nil, err
	}
	return a.Client.InstalledMods(&instance)
}

func (a *App) SetModEnabled(instanceID, filename string, enabled bool) error {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return err
	}
	return a.Client.SetModEnabled(&instance, filename, enabled)
}

func (a *App) OpenInstanceDir(instanceID string) error {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return err
	}
	return core.OpenFolder(instance.GameDir)
}

func (a *App) RemoveMod(instanceID, filename string) error {
	instance, err := a.Store.Instance(instanceID)
	if err != nil {
		return err
	}
	return a.Client.RemoveMod(&instance, filename)
}

func (a *App) LoaderVersions(ctx context.Context, loader, minecraftVersion string) ([]core.LoaderVersion, error) {
	loader = strings.ToLower(strings.TrimSpace(loader))
	if !core.IsLoader(loader) {
		return nil, fmt.Errorf("unknown loader: %s", loader)
	}
	return a.Client.LoaderVersions(ctx, loader, minecraftVersion)
}

func (a *App) UpdateConfig(config core.Config) error {
	config.Download.Mirror = strings.ToLower(strings.TrimSpace(config.Download.Mirror))
	if config.Download.Mirror == "" {
		config.Download.Mirror = core.DefaultDownloadMirror
	}
	if !core.IsMirror(config.Download.Mirror) {
		return fmt.Errorf("unknown download source: %s", config.Download.Mirror)
	}
	return a.Store.SetConfig(config)
}
