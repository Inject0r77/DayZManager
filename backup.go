package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type snapshot struct {
	ID    string    `json:"id"`
	At    time.Time `json:"at"`
	Label string    `json:"label"`
	Files []string  `json:"files"`
}

func (m *manager) backupDir() string {
	root := sha256.Sum256([]byte(strings.ToLower(m.prefs.Root)))
	return filepath.Join(m.dataDir, "backups", hex.EncodeToString(root[:12]))
}

func (m *manager) backupConfigs() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.prefs.Root == "" {
		return errSetup
	}
	files, err := m.configPaths()
	if err != nil {
		return err
	}
	if err := m.createSnapshot(files, "Ручная копия настроек"); err != nil {
		return err
	}
	m.event("Резервная копия настроек создана")
	return nil
}

func (m *manager) configPaths() ([]string, error) {
	mission, err := m.activeMission()
	if err != nil {
		return nil, err
	}
	paths := []string{
		filepath.Join(m.prefs.Root, "serverDZ.cfg"),
		filepath.Join(mission, "cfggameplay.json"),
		filepath.Join(mission, "db", "globals.xml"),
		filepath.Join(mission, "db", "types.xml"),
		filepath.Join(mission, "expansion", "settings", "AIPatrolSettings.json"),
	}
	paths = append(paths, filepath.Join(mission,managedGearFile))
	for _, path := range visualPaths(mission) { if !hasFold(paths,path) {paths=append(paths,path)} }
	if ai := m.locateAI(); ai != "" {
		paths = append(paths, ai)
	}
	files := []string{}
	for _, path := range paths {
		if isFile(path) {
			files = append(files, path)
		}
	}
	return files, nil
}

func (m *manager) createSnapshot(files []string, label string) error {
	if len(files) == 0 {
		return errors.New("Нет файлов для резервной копии")
	}
	base := m.backupDir()
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	now := time.Now()
	dir, err := os.MkdirTemp(base, now.Format("20060102-150405-"))
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			_ = os.RemoveAll(dir)
		}
	}()
	s := snapshot{ID: filepath.Base(dir), At: now, Label: label, Files: []string{}}
	for _, path := range files {
		rel, err := filepath.Rel(m.prefs.Root, path)
		if err != nil || !filepath.IsLocal(rel) || rel == "." {
			return errors.New("Некорректный путь для резервной копии")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, "files", rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0600); err != nil {
			return err
		}
		s.Files = append(s.Files, filepath.ToSlash(rel))
	}
	payload, _ := json.MarshalIndent(s, "", "  ")
	if err := writeAtomic(filepath.Join(dir, "manifest.json"), payload); err != nil {
		return err
	}
	complete = true
	return nil
}

func (m *manager) listBackups() ([]snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []snapshot{}
	if m.prefs.Root == "" {
		return out, errSetup
	}
	base := m.backupDir()
	dirs, err := os.ReadDir(base)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		if s, err := loadSnapshot(base, dir.Name()); err == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}

func loadSnapshot(base, id string) (snapshot, error) {
	var s snapshot
	if !validFolderName(id) || strings.ContainsAny(id, "/\\") {
		return s, errors.New("Некорректная копия")
	}
	data, err := os.ReadFile(filepath.Join(base, id, "manifest.json"))
	if err != nil {
		return s, err
	}
	if err = json.Unmarshal(data, &s); err != nil {
		return s, err
	}
	if s.ID != id {
		return s, errors.New("Некорректный манифест копии")
	}
	return s, nil
}

func (m *manager) restoreBackup(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireIdle(); err != nil {
		return err
	}
	base := m.backupDir()
	s, err := loadSnapshot(base, id)
	if err != nil {
		return err
	}
	allowed, err := m.configPaths()
	if err != nil {
		return err
	}
	existing := map[string]bool{}
	for _, path := range allowed {
		existing[path] = true
	}
	var changes []fileChange
	for _, rel := range s.Files {
		clean := filepath.FromSlash(rel)
		if !filepath.IsLocal(clean) {
			return errors.New("Некорректный путь в копии")
		}
		target := filepath.Join(m.prefs.Root, clean)
		if !existing[target] {
			return fmt.Errorf("Файл из копии не относится к активному серверу: %s", rel)
		}
		before, err := os.ReadFile(target)
		if err != nil {
			return err
		}
		after, err := os.ReadFile(filepath.Join(base, id, "files", clean))
		if err != nil {
			return err
		}
		changes = append(changes, fileChange{target, before, after})
	}
	if err := m.applyChanges(changes, "Настройки перед восстановлением"); err != nil {
		return err
	}
	m.event("Настройки восстановлены из копии")
	return nil
}

func (m *manager) applyChanges(changes []fileChange, label string) error {
	var paths []string
	var pending []fileChange
	for _, c := range changes {
		if bytes.Equal(c.before, c.after) {
			continue
		}
		current, err := os.ReadFile(c.path)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, c.before) {
			return fmt.Errorf("Файл изменился снаружи. Обновите страницу: %s", c.path)
		}
		paths = append(paths, c.path)
		pending = append(pending, c)
	}
	if len(pending) == 0 {
		return nil
	}
	if err := m.createSnapshot(paths, label); err != nil {
		return fmt.Errorf("Копия настроек: %w", err)
	}
	for i, change := range pending {
		if err := writeAtomic(change.path, change.after); err != nil {
			for j := i - 1; j >= 0; j-- {
				c := pending[j]
				if rollback := writeAtomic(c.path, c.before); rollback != nil {
					err = errors.Join(err, rollback)
				}
			}
			return err
		}
	}
	return nil
}
