package core

import (
	"path/filepath"
)

// modRecord remembers which provider project and version owns an installed
// jar. It is stored outside the mods directory so manual file operations do
// not corrupt it.
type modRecord struct {
	Filename  string `json:"filename"`
	Name      string `json:"name,omitempty"`
	Provider  string `json:"provider,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
	VersionID string `json:"version_id,omitempty"`
	Version   string `json:"version,omitempty"`
}

type modsFile struct {
	Mods []modRecord `json:"mods"`
}

func (c *Client) modsMetadataPath(instance *Instance) string {
	return filepath.Join(c.DataDir, "instances", instance.ID, "mods.json")
}

func (c *Client) modRecords(instance *Instance) []modRecord {
	c.modsMu.Lock()
	defer c.modsMu.Unlock()
	return c.modRecordsLocked(instance)
}

func (c *Client) modRecordsLocked(instance *Instance) []modRecord {
	var file modsFile
	_ = readJSON(c.modsMetadataPath(instance), &file, true)
	return file.Mods
}

func (c *Client) saveModRecordsLocked(instance *Instance, records []modRecord) error {
	return saveJSON(c.modsMetadataPath(instance), modsFile{Mods: records})
}

func (c *Client) upsertModRecord(instance *Instance, record modRecord) error {
	c.modsMu.Lock()
	defer c.modsMu.Unlock()
	records := c.modRecordsLocked(instance)
	next := records[:0]
	replaced := false
	for _, existing := range records {
		sameProject := record.ProjectID != "" && existing.Provider == record.Provider && existing.ProjectID == record.ProjectID
		if existing.Filename == record.Filename || sameProject {
			if !replaced {
				next = append(next, record)
				replaced = true
			}
			continue
		}
		next = append(next, existing)
	}
	if !replaced {
		next = append(next, record)
	}
	return c.saveModRecordsLocked(instance, next)
}

func (c *Client) recordForFilename(instance *Instance, filename string) (modRecord, bool) {
	c.modsMu.Lock()
	defer c.modsMu.Unlock()
	for _, record := range c.modRecordsLocked(instance) {
		if record.Filename == filename {
			return record, true
		}
	}
	return modRecord{}, false
}

func (c *Client) recordForProject(instance *Instance, provider, projectID string) (modRecord, bool) {
	c.modsMu.Lock()
	defer c.modsMu.Unlock()
	for _, record := range c.modRecordsLocked(instance) {
		if record.Provider == provider && record.ProjectID == projectID {
			return record, true
		}
	}
	return modRecord{}, false
}

func (c *Client) removeModRecord(instance *Instance, filename string) error {
	c.modsMu.Lock()
	defer c.modsMu.Unlock()
	records := c.modRecordsLocked(instance)
	next := records[:0]
	for _, existing := range records {
		if existing.Filename != filename {
			next = append(next, existing)
		}
	}
	return c.saveModRecordsLocked(instance, next)
}

func (c *Client) renameModRecord(instance *Instance, oldName, newName string) error {
	c.modsMu.Lock()
	defer c.modsMu.Unlock()
	records := c.modRecordsLocked(instance)
	for index := range records {
		if records[index].Filename == oldName {
			records[index].Filename = newName
			break
		}
	}
	return c.saveModRecordsLocked(instance, records)
}
