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

	var instances instancesFile
	if err := readJSON(filepath.Join(absolute, "instances.json"), &instances, true); err != nil {
		return nil, err
	}
	for index := range instances.Instances {
		instances.Instances[index].Normalize(absolute)
		// Repair the layout written by early builds, where the id was
		// generated after the default game directory was chosen.
		legacyDefault := filepath.Join(absolute, "instances", "minecraft")
		if instances.Instances[index].ID != "" && instances.Instances[index].GameDir == legacyDefault {
			instances.Instances[index].GameDir = filepath.Join(absolute, "instances", instances.Instances[index].ID, "minecraft")
		}
	}
	store.instances = instances.Instances
	if store.migrateInstanceIDs() {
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
		left, right := strings.ToLower(result[i].Name), strings.ToLower(result[j].Name)
		if left == right {
			return result[i].ID < result[j].ID
		}
		return left < right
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
		if instance.ID == key || strings.EqualFold(instance.Name, key) {
			return instance, nil
		}
	}
	return Instance{}, fmt.Errorf("instance not found: %s", key)
}

func (s *Store) CreateInstance(instance Instance) (Instance, error) {
	if instance.ID == "" {
		instance.ID = NewInstanceID()
	}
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
	for _, existing := range s.instances {
		if existing.ID == instance.ID {
			instance.ID = NewInstanceID()
			instance.GameDir = filepath.Join(s.dataDir, "instances", instance.ID, "minecraft")
			break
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

func (s *Store) UpdateInstance(instance Instance) (Instance, error) {
	instance.Normalize(s.dataDir)
	if err := ValidateInstance(instance); err != nil {
		return Instance{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	for i, existing := range s.instances {
		if existing.ID == instance.ID {
			index = i
			continue
		}
		if strings.EqualFold(existing.Name, instance.Name) {
			return Instance{}, fmt.Errorf("instance name already exists: %s", instance.Name)
		}
	}
	if index < 0 {
		return Instance{}, fmt.Errorf("instance not found: %s", instance.ID)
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
	if instance.GameDir == "" {
		instance.GameDir = old.GameDir
	}
	s.instances[index] = instance
	if err := s.saveInstancesLocked(); err != nil {
		s.instances[index] = old
		return Instance{}, err
	}
	return instance, nil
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

func (s *Store) mutateInstance(id string, mutate func(*Instance)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.instances {
		if s.instances[index].ID != id {
			continue
		}
		mutate(&s.instances[index])
		return s.saveInstancesLocked()
	}
	return fmt.Errorf("instance not found: %s", id)
}

func (s *Store) DeleteInstance(id string, deleteFiles bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := -1
	var instance Instance
	for i, existing := range s.instances {
		if existing.ID == id || strings.EqualFold(existing.Name, id) {
			index = i
			instance = existing
			break
		}
	}
	if index < 0 {
		return fmt.Errorf("instance not found: %s", id)
	}
	s.instances = append(s.instances[:index], s.instances[index+1:]...)
	if err := s.saveInstancesLocked(); err != nil {
		return err
	}
	if deleteFiles && instance.GameDir != "" {
		root := filepath.Join(s.dataDir, "instances", instance.ID)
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
	data, err := json.MarshalIndent(instancesFile{Version: 1, Instances: s.instances}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomic(filepath.Join(s.dataDir, "instances.json"), data, 0o600)
}

// migrateInstanceIDs moves instances created by older builds (name-slug plus
// six hex digits) to the uniform inst_<hex> format. The whole instance root
// is renamed so mods.json and the game directory stay together.
func (s *Store) migrateInstanceIDs() bool {
	changed := false
	for index := range s.instances {
		instance := &s.instances[index]
		if instance.ID == "" || strings.HasPrefix(instance.ID, "inst_") {
			continue
		}
		oldRoot := filepath.Join(s.dataDir, "instances", instance.ID)
		newID := NewInstanceID()
		newRoot := filepath.Join(s.dataDir, "instances", newID)
		if _, err := os.Stat(oldRoot); err == nil {
			if _, err := os.Stat(newRoot); err == nil {
				continue
			}
			if err := os.Rename(oldRoot, newRoot); err != nil {
				continue
			}
		}
		if instance.GameDir != "" {
			oldAbs, oldErr := filepath.Abs(oldRoot)
			gameAbs, gameErr := filepath.Abs(instance.GameDir)
			if oldErr == nil && gameErr == nil {
				if gameAbs == oldAbs {
					instance.GameDir = newRoot
				} else if strings.HasPrefix(gameAbs, oldAbs+string(filepath.Separator)) {
					instance.GameDir = filepath.Join(newRoot, strings.TrimPrefix(gameAbs, oldAbs+string(filepath.Separator)))
				}
			}
		}
		instance.ID = newID
		changed = true
	}
	return changed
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
