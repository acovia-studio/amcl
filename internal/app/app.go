package app

import (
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
	for _, name := range running {
		runningSet[name] = true
	}
	views := make([]InstanceView, 0, len(instances))
	for _, instance := range instances {
		views = append(views, InstanceView{
			Instance: instance,
			Running:  runningSet[instance.Name],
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

func (a *App) view(instance core.Instance) InstanceView {
	return InstanceView{Instance: instance, Running: a.IsRunning(instance.Name)}
}

type VersionView struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	ReleaseTime string `json:"release_time"`
}
