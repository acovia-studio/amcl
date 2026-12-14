package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type instancesFile struct {
	Version   int        `json:"version"`
	Instances []Instance `json:"instances"`
}

type legacyInstance struct {
	Instance
	ID string `json:"id,omitempty"`
}

type legacyInstancesFile struct {
	Version   int              `json:"version"`
	Instances []legacyInstance `json:"instances"`
}

type accountsFile struct {
	Version int       `json:"version"`
	Default string    `json:"default,omitempty"`
	Items   []Account `json:"accounts"`
}

// Store owns config.json, instances.json and accounts.json in the data dir.
type Store struct {
	mu             sync.RWMutex
	dataDir        string
	config         Config
	instances      []Instance
	accounts       []Account
	defaultAccount string
}

func OpenStore(dataDir string) (*Store, error) {
	if strings.TrimSpace(dataDir) == "" {
		return nil, fmt.Errorf("data directory is required")
	}
	absolute, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absolute, 0o755); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}

	store := &Store{dataDir: absolute}
	configPath := filepath.Join(absolute, "config.json")
	config, err := loadConfig(configPath)
	if err != nil {
		return nil, err
	}
	store.config = config

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := saveConfig(configPath, config); err != nil {
			return nil, err
		}
	}

	var stored legacyInstancesFile
	if err := readJSON(filepath.Join(absolute, "instances.json"), &stored, true); err != nil {
		return nil, err
	}
	migrated := false
	seen := make(map[string]bool, len(stored.Instances))
	for _, entry := range stored.Instances {
		instance, changed, err := store.migrateInstance(entry)
		if err != nil {
			return nil, err
		}
		migrated = migrated || changed
		instance.Normalize(absolute)
		key := strings.ToLower(instance.Name)
		if seen[key] {
			return nil, fmt.Errorf("instance name already exists: %s", instance.Name)
		}
		seen[key] = true
		store.instances = append(store.instances, instance)
	}
	if migrated {
		if err := store.saveInstancesLocked(); err != nil {
			return nil, err
		}
	}

	var accounts accountsFile
	if err := readJSON(filepath.Join(absolute, "accounts.json"), &accounts, true); err != nil {
		return nil, err
	}
	for index := range accounts.Items {
		accounts.Items[index].Normalize()
	}
	store.accounts = accounts.Items
	store.defaultAccount = accounts.Default
	if store.defaultAccount != "" {
		if _, err := store.accountLocked(store.defaultAccount); err != nil {
			store.defaultAccount = ""
		}
	}

	for _, dir := range []string{"instances", "meta", "libraries", "assets", "versions", "logs"} {
		if err := os.MkdirAll(filepath.Join(absolute, dir), 0o755); err != nil {
			return nil, err
		}
	}
	return store, nil
}

func (s *Store) DataDir() string {
	return s.dataDir
}

func (s *Store) Config() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

func (s *Store) SetConfig(config Config) error {
	config.Normalize()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := saveConfig(filepath.Join(s.dataDir, "config.json"), config); err != nil {
		return err
	}
	s.config = config
	return nil
}

func (s *Store) Instances() []Instance {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Instance, len(s.instances))
	copy(result, s.instances)
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})
	return result
}

func (s *Store) Instance(key string) (Instance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.instanceLocked(key)
}

func (s *Store) instanceLocked(key string) (Instance, error) {
	key = strings.TrimSpace(key)
	for _, instance := range s.instances {
		if strings.EqualFold(instance.Name, key) {
			return instance, nil
		}
	}
	return Instance{}, fmt.Errorf("instance not found: %s", key)
}

func (s *Store) CreateInstance(instance Instance) (Instance, error) {
	instance.VersionID = ""
	instance.Normalize(s.dataDir)
	if err := ValidateInstance(instance); err != nil {
		return Instance{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.instances {
		if strings.EqualFold(existing.Name, instance.Name) {
			return Instance{}, fmt.Errorf("instance name already exists: %s", instance.Name)
		}
	}
	now := time.Now()
	instance.CreatedAt = now
	instance.UpdatedAt = now
	instance.Installed = false
	instance.InstalledAt = nil
	s.instances = append(s.instances, instance)
	if err := s.saveInstancesLocked(); err != nil {
		s.instances = s.instances[:len(s.instances)-1]
		return Instance{}, err
	}
	return instance, nil
}

func (s *Store) UpdateInstance(previousName string, instance Instance) (Instance, error) {
	if instance.GameDir == "" {
		if existing, err := s.Instance(previousName); err == nil {
			instance.GameDir = existing.GameDir
		}
	}
	instance.Normalize(s.dataDir)
	if err := ValidateInstance(instance); err != nil {
		return Instance{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	for i, existing := range s.instances {
		if strings.EqualFold(existing.Name, previousName) {
			index = i
			continue
		}
		if strings.EqualFold(existing.Name, instance.Name) {
			return Instance{}, fmt.Errorf("instance name already exists: %s", instance.Name)
		}
	}
	if index < 0 {
		return Instance{}, fmt.Errorf("instance not found: %s", previousName)
	}
	old := s.instances[index]
	instance.CreatedAt = old.CreatedAt
	instance.Installed = old.Installed
	instance.InstalledAt = old.InstalledAt
	instance.UpdatedAt = time.Now()
	if old.Version != instance.Version || old.Loader != instance.Loader || old.LoaderVersion != instance.LoaderVersion {
		instance.VersionID = ""
		instance.VersionID = instance.ResolvedVersionID()
		instance.Installed = false
		instance.InstalledAt = nil
	}

	oldRoot := filepath.Join(s.dataDir, "instances", old.Name)
	newRoot := filepath.Join(s.dataDir, "instances", instance.Name)
	moved := false
	if oldRoot != newRoot {
		var err error
		moved, err = s.moveInstanceRoot(oldRoot, newRoot)
		if err != nil {
			return Instance{}, err
		}
		instance.GameDir = remapInstancePath(instance.GameDir, oldRoot, newRoot)
	}

	s.instances[index] = instance
	if err := s.saveInstancesLocked(); err != nil {
		s.instances[index] = old
		if moved {
			_ = os.Rename(newRoot, oldRoot)
		}
		return Instance{}, err
	}
	return instance, nil
}

func (s *Store) moveInstanceRoot(oldRoot, newRoot string) (bool, error) {
	if _, err := os.Stat(oldRoot); err != nil {
		return false, nil
	}
	if _, err := os.Stat(newRoot); err == nil {
		if strings.EqualFold(oldRoot, newRoot) {
			temporary := oldRoot + ".rename"
			if err := os.Rename(oldRoot, temporary); err != nil {
				return false, fmt.Errorf("rename instance directory: %w", err)
			}
			if err := os.Rename(temporary, newRoot); err != nil {
				_ = os.Rename(temporary, oldRoot)
				return false, fmt.Errorf("rename instance directory: %w", err)
			}
			return true, nil
		}
		return false, fmt.Errorf("instance directory already exists: %s", newRoot)
	}
	if err := os.MkdirAll(filepath.Dir(newRoot), 0o755); err != nil {
		return false, err
	}
	if err := os.Rename(oldRoot, newRoot); err != nil {
		return false, fmt.Errorf("rename instance directory: %w", err)
	}
	return true, nil
}

func remapInstancePath(path, oldRoot, newRoot string) string {
	if path == "" || oldRoot == "" || newRoot == "" || oldRoot == newRoot {
		return path
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	absoluteOld, err := filepath.Abs(oldRoot)
	if err != nil {
		return path
	}
	if absolutePath == absoluteOld {
		return newRoot
	}
	prefix := absoluteOld + string(filepath.Separator)
	if strings.HasPrefix(absolutePath, prefix) {
		return filepath.Join(newRoot, strings.TrimPrefix(absolutePath, prefix))
	}
	return path
}

func (s *Store) MarkInstalled(id string, versionID string) error {
	return s.mutateInstance(id, func(instance *Instance) {
		now := time.Now()
		instance.Installed = true
		instance.InstalledAt = &now
		instance.VersionID = versionID
		instance.UpdatedAt = now
	})
}

func (s *Store) mutateInstance(name string, mutate func(*Instance)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.instances {
		if !strings.EqualFold(s.instances[index].Name, name) {
			continue
		}
		mutate(&s.instances[index])
		return s.saveInstancesLocked()
	}
	return fmt.Errorf("instance not found: %s", name)
}

func (s *Store) DeleteInstance(name string, deleteFiles bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	var instance Instance
	for i, existing := range s.instances {
		if strings.EqualFold(existing.Name, name) {
			index = i
			instance = existing
			break
		}
	}
	if index < 0 {
		return fmt.Errorf("instance not found: %s", name)
	}
	s.instances = append(s.instances[:index], s.instances[index+1:]...)
	if err := s.saveInstancesLocked(); err != nil {
		return err
	}
	if deleteFiles && instance.Name != "" {
		root := filepath.Join(s.dataDir, "instances", instance.Name)
		absRoot, err := filepath.Abs(root)
		if err == nil && strings.HasPrefix(absRoot, s.dataDir+string(filepath.Separator)) {
			if err := os.RemoveAll(absRoot); err != nil {
				return fmt.Errorf("delete instance files: %w", err)
			}
		}
	}
	return nil
}

func (s *Store) saveInstancesLocked() error {
	data, err := json.MarshalIndent(instancesFile{Version: 2, Instances: s.instances}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomic(filepath.Join(s.dataDir, "instances.json"), data, 0o600)
}

// migrateInstance moves instances created by older builds from the random id
// directory to a directory named after the instance.
func (s *Store) migrateInstance(entry legacyInstance) (Instance, bool, error) {
	instance := entry.Instance
	if err := ValidateInstanceName(instance.Name); err != nil {
		return Instance{}, false, err
	}
	changed := entry.ID != ""
	instancesRoot := filepath.Join(s.dataDir, "instances")
	newRoot := filepath.Join(instancesRoot, instance.Name)
	oldRoot := ""
	if entry.ID != "" {
		oldRoot = filepath.Join(instancesRoot, entry.ID)
	}
	legacyDefault := filepath.Join(instancesRoot, "minecraft")
	if instance.GameDir == "" || instance.GameDir == legacyDefault {
		instance.GameDir = filepath.Join(newRoot, "minecraft")
		changed = true
	}
	if oldRoot != "" {
		if mapped := remapInstancePath(instance.GameDir, oldRoot, newRoot); mapped != instance.GameDir {
			instance.GameDir = mapped
			changed = true
		}
		if oldRoot != newRoot {
			if _, err := os.Stat(oldRoot); err == nil {
				if _, err := os.Stat(newRoot); err == nil {
					return Instance{}, false, fmt.Errorf("cannot migrate instance %s: %s already exists", instance.Name, newRoot)
				}
				if err := os.Rename(oldRoot, newRoot); err != nil {
					return Instance{}, false, fmt.Errorf("migrate instance %s: %w", instance.Name, err)
				}
				changed = true
			}
		}
	}
	return instance, changed, nil
}

func (s *Store) Accounts() []Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Account, len(s.accounts))
	copy(result, s.accounts)
	return result
}

func (s *Store) Account(key string) (Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.accountLocked(key)
}

func (s *Store) accountLocked(key string) (Account, error) {
	key = strings.TrimSpace(key)
	for _, account := range s.accounts {
		if account.ID == key || strings.EqualFold(account.Name, key) {
			return account, nil
		}
	}
	return Account{}, fmt.Errorf("account not found: %s", key)
}

func (s *Store) AddAccount(account Account) (Account, error) {
	account.Normalize()
	if account.Name == "" {
		return Account{}, fmt.Errorf("player name is required")
	}
	if account.UUID == "" {
		return Account{}, fmt.Errorf("invalid account UUID")
	}
	if account.ID == "" {
		account.ID = account.Type + "-" + strings.ReplaceAll(account.UUID, "-", "")[:12]
	}
	if account.CreatedAt.IsZero() {
		account.CreatedAt = time.Now()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	replaced := false
	for index, existing := range s.accounts {
		if existing.ID == account.ID || (existing.Type == account.Type && existing.UUID == account.UUID) {
			account.CreatedAt = existing.CreatedAt
			s.accounts[index] = account
			replaced = true
			break
		}
	}
	if !replaced {
		s.accounts = append(s.accounts, account)
	}
	if s.defaultAccount == "" {
		s.defaultAccount = account.ID
	}
	return account, s.saveAccountsLocked()
}

func (s *Store) DeleteAccount(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	for i, account := range s.accounts {
		if account.ID == id || strings.EqualFold(account.Name, id) {
			index = i
			break
		}
	}
	if index < 0 {
		return fmt.Errorf("account not found: %s", id)
	}
	s.accounts = append(s.accounts[:index], s.accounts[index+1:]...)
	if s.defaultAccount == id {
		s.defaultAccount = ""
		if len(s.accounts) > 0 {
			s.defaultAccount = s.accounts[0].ID
		}
	}
	return s.saveAccountsLocked()
}

func (s *Store) DefaultAccountID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.defaultAccount
}

func (s *Store) SetDefaultAccount(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id != "" {
		found := false
		for _, account := range s.accounts {
			if account.ID == id || strings.EqualFold(account.Name, id) {
				id = account.ID
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("account not found: %s", id)
		}
	}
	s.defaultAccount = id
	return s.saveAccountsLocked()
}

func (s *Store) saveAccountsLocked() error {
	data, err := json.MarshalIndent(accountsFile{Version: 1, Default: s.defaultAccount, Items: s.accounts}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomic(filepath.Join(s.dataDir, "accounts.json"), data, 0o600)
}
