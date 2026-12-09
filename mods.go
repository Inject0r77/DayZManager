package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type workshopMod struct {
	Name   string
	Folder string
}

var workshopNames = map[string]workshopMod{
	"1559212036": {"CF", "@CF"},
	"2545327648": {"Dabs Framework", "@DabsFramework"},
	"2291785308": {"Expansion Core", "@ExpansionCore"},
	"2792982069": {"Expansion AI", "@ExpansionAI"},
	"2792984722": {"Expansion Navigation", "@ExpansionNavigation"},
	"2792982513": {"Expansion BaseBuilding", "@ExpansionBaseBuilding"},
	"2792984177": {"Expansion Missions", "@ExpansionMissions"},
	"1564026768": {"Community Online Tools", "@COT"},
	"3210162677": {"MMG Base Storage", "@MMGBaseStorage"},
}

var workshopID = regexp.MustCompile(`^[0-9]+$`)
var modTitle = regexp.MustCompile(`(?im)^\s*(?:name|publishedName)\s*=\s*"([^"\r\n]+)"`)
var modID = regexp.MustCompile(`(?im)^\s*publishedid\s*=\s*([0-9]+)`)
var steamLib = regexp.MustCompile(`(?m)^\s*"path"\s+"([^"\r\n]+)"`)

type installedMod struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	ID      string `json:"id"`
	PBO     int    `json:"pbo"`
	Enabled bool   `json:"enabled"`
}

type availableMod struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	PBO       int    `json:"pbo"`
	Installed string `json:"installed"`
}

type modView struct {
	Installed []installedMod `json:"installed"`
	Available []availableMod `json:"available"`
	Paths     []string       `json:"paths"`
}

type modInput struct {
	Action    string `json:"action"`
	Name      string `json:"name"`
	ID        string `json:"id"`
	Enabled   bool   `json:"enabled"`
	Direction string `json:"direction"`
}

func steamLibraries() []string {
	var roots []string
	for _, root := range platformSteamRoots() {
		root = filepath.Clean(filepath.FromSlash(root))
		if !isDir(root) || hasFold(roots, root) {
			continue
		}
		roots = append(roots, root)
		data, err := os.ReadFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
		if err != nil {
			continue
		}
		for _, match := range steamLib.FindAllStringSubmatch(string(data), -1) {
			path := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(match[1], `\\`, `\`)))
			if isDir(path) && !hasFold(roots, path) {
				roots = append(roots, path)
			}
		}
	}
	return roots
}

func (m *manager) workshopPaths() []string {
	paths := []string{}
	if isDir(m.prefs.Workshop) {
		paths = append(paths, m.prefs.Workshop)
	}
	roots := append([]string{}, m.steamDirs...)
	common := filepath.Dir(m.prefs.Root)
	if strings.EqualFold(filepath.Base(common), "common") && strings.EqualFold(filepath.Base(filepath.Dir(common)), "steamapps") {
		roots = append(roots, filepath.Dir(filepath.Dir(common)))
	}
	for _, root := range roots {
		candidate := filepath.Join(root, "steamapps", "workshop", "content", "221100")
		if isDir(candidate) && !hasFold(paths, candidate) {
			paths = append(paths, candidate)
		}
	}
	return paths
}

func pboCount(path string) int {
	entries, _ := os.ReadDir(filepath.Join(path, "Addons"))
	if len(entries) == 0 {
		entries, _ = os.ReadDir(filepath.Join(path, "addons"))
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".pbo") {
			count++
		}
	}
	return count
}

func installedID(path string) string {
	data, _ := os.ReadFile(filepath.Join(path, "meta.cpp"))
	m := modID.FindSubmatch(data)
	if len(m) > 1 {
		return string(m[1])
	}
	return ""
}

func titleFor(path, id, fallback string) string {
	if name, ok := workshopNames[id]; ok {
		return name.Name
	}
	for _, filename := range []string{"mod.cpp", "meta.cpp"} {
		data, _ := os.ReadFile(filepath.Join(path, filename))
		if m := modTitle.FindSubmatch(data); len(m) > 1 {
			return string(m[1])
		}
	}
	return fallback
}

func (m *manager) installedMods() []installedMod {
	found := []installedMod{}
	entries, _ := os.ReadDir(m.prefs.Root)
	skipped := []string{"addons", "dta", "battleye", "keys", "mpmissions", "config", "profiles", "logs", "docs", "storage", "profile"}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || !validFolderName(name) || strings.HasPrefix(name, ".") || hasFold(skipped, name) {
			continue
		}
		path := filepath.Join(m.prefs.Root, name)
		count := pboCount(path)
		if count == 0 && !strings.HasPrefix(name, "@") {
			continue
		}
		id := installedID(path)
		found = append(found, installedMod{name, titleFor(path, id, name), id, count, hasFold(m.prefs.Enabled, name)})
	}
	sort.SliceStable(found, func(i, j int) bool {
		a, b := modIndex(m.prefs.Enabled, found[i].Name), modIndex(m.prefs.Enabled, found[j].Name)
		if a >= 0 && b >= 0 {
			return a < b
		}
		if a >= 0 || b >= 0 {
			return a >= 0
		}
		return strings.ToLower(found[i].Title) < strings.ToLower(found[j].Title)
	})
	return found
}

func (m *manager) listMods() (modView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := modView{Available: []availableMod{}, Installed: []installedMod{}, Paths: []string{}}
	if m.prefs.Root == "" {
		return v, errSetup
	}
	v.Paths, v.Installed = m.workshopPaths(), m.installedMods()
	seen := map[string]bool{}
	for _, root := range v.Paths {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			id := entry.Name()
			if !workshopID.MatchString(id) || seen[id] {
				continue
			}
			src := filepath.Join(root, id)
			n := pboCount(src)
			if n == 0 {
				continue
			}
			seen[id] = true
			v.Available = append(v.Available, availableMod{id, titleFor(src, id, "Workshop "+id), n, findInstalled(v.Installed, id)})
		}
	}
	sort.SliceStable(v.Available, func(i, j int) bool {
		return strings.ToLower(v.Available[i].Title) < strings.ToLower(v.Available[j].Title)
	})
	return v, nil
}

func modIndex(mods []string, name string) int {
	return slices.IndexFunc(mods, func(item string) bool { return strings.EqualFold(item, name) })
}

func findInstalled(installed []installedMod, id string) string {
	for _, m := range installed {
		if m.ID == id || (workshopNames[id].Folder != "" && strings.EqualFold(workshopNames[id].Folder, m.Name)) {
			return m.Name
		}
	}
	return ""
}

func (m *manager) changeMod(input modInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireIdle(); err != nil {
		return err
	}
	next := m.prefs
	next.Enabled = append([]string{}, next.Enabled...)
	switch input.Action {
	case "install":
		if !workshopID.MatchString(input.ID) {
			return errors.New("Введите числовой ID Workshop")
		}
		if err := m.installWorkshop(input.ID); err != nil {
			return err
		}
		return nil
	case "toggle":
		if !validFolderName(input.Name) {
			return errors.New("Некорректное имя папки")
		}
		index := modIndex(next.Enabled, input.Name)
		if input.Enabled && index < 0 {
			if pboCount(filepath.Join(m.prefs.Root, input.Name)) == 0 {
				return errors.New("В папке мода отсутствуют Addons/*.pbo")
			}
			if strings.EqualFold(input.Name, "@CF") {
				next.Enabled = append([]string{input.Name}, next.Enabled...)
			} else {
				next.Enabled = append(next.Enabled, input.Name)
			}
		} else if !input.Enabled && index >= 0 {
			next.Enabled = slices.Delete(next.Enabled, index, index+1)
		}
	case "move":
		index := modIndex(next.Enabled, input.Name)
		if index < 0 {
			return errors.New("Мод не включён")
		}
		swap := index - 1
		if input.Direction == "down" {
			swap = index + 1
		} else if input.Direction != "up" {
			return errors.New("Укажите направление")
		}
		if swap < 0 || swap >= len(next.Enabled) {
			return nil
		}
		next.Enabled[index], next.Enabled[swap] = next.Enabled[swap], next.Enabled[index]
	default:
		return errors.New("Неизвестная операция с модом")
	}
	if err := m.setPrefs(next); err != nil {
		return err
	}
	m.event("Список запуска обновлён")
	return nil
}

func (m *manager) installWorkshop(id string) error {
	var source string
	for _, root := range m.workshopPaths() {
		candidate := filepath.Join(root, id)
		if pboCount(candidate) > 0 {
			source = candidate
			break
		}
	}
	if source == "" {
		return errors.New("Steam ещё не скачал этот мод или папка Workshop не найдена")
	}
	folder := findInstalled(m.installedMods(), id)
	if folder == "" {
		folder = workshopNames[id].Folder
	}
	if folder == "" {
		folder = "@" + id
	}
	if !validFolderName(folder) {
		return errors.New("Некорректное имя папки мода")
	}
	dest := filepath.Join(m.prefs.Root, folder)
	if info, err := os.Lstat(dest); err == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return errors.New("Путь мода занят файлом или ссылкой")
	}
	temp, err := os.MkdirTemp(m.prefs.Root, ".inject0r-mod-")
	if err != nil {
		return err
	}
	cleanTemp := true
	defer func() {
		if cleanTemp {
			_ = os.RemoveAll(temp)
		}
	}()
	stage := filepath.Join(temp, "ready")
	if err := copyTree(source, stage); err != nil {
		return err
	}
	if pboCount(stage) == 0 {
		return errors.New("Скопированные файлы мода не содержат Addons/*.pbo")
	}
	added, err := installKeys(stage, filepath.Join(m.prefs.Root, "keys"))
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			for _, path := range added {
				_ = os.Remove(path)
			}
		}
	}()
	prior := filepath.Join(temp, "previous")
	hasOld := isDir(dest)
	if hasOld {
		if err := os.Rename(dest, prior); err != nil {
			return err
		}
	}
	if err := os.Rename(stage, dest); err != nil {
		if hasOld {
			if rollback := os.Rename(prior, dest); rollback != nil {
				cleanTemp = false
				return fmt.Errorf("Не удалось восстановить мод. Предыдущая папка здесь: %s: %w", prior, errors.Join(err, rollback))
			}
		}
		return err
	}
	committed = true
	m.event("Файлы мода готовы: " + titleFor(dest, id, folder))
	return nil
}

func installKeys(modPath, keyDir string) (_ []string, resultErr error) {
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		return nil, err
	}
	var copyKeys, installed []string
	err := filepath.WalkDir(modPath, func(src string, ent fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !ent.IsDir() && strings.EqualFold(filepath.Ext(src), ".bikey") {
			copyKeys = append(copyKeys, src)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer func() {
		if resultErr != nil {
			for _, path := range installed {
				_ = os.Remove(path)
			}
		}
	}()
	for _, key := range copyKeys {
		dest := filepath.Join(keyDir, filepath.Base(key))
		if before, err := os.ReadFile(dest); err == nil {
			after, err := os.ReadFile(key)
			if err != nil {
				return nil, err
			}
			if !bytes.Equal(before, after) {
				return nil, fmt.Errorf("Ключ с тем же именем уже отличается: %s", filepath.Base(key))
			}
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err := copyFile(key, dest); err != nil {
			return nil, err
		}
		installed = append(installed, dest)
	}
	return installed, nil
}

func copyTree(source, dest string) error {
	root, err := filepath.EvalSymlinks(source)
	if err != nil {
		return err
	}
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		out := filepath.Join(dest, rel)
		if entry.IsDir() {
			return os.MkdirAll(out, 0755)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("Файл мода не является обычным файлом: %s", path)
		}
		return copyFile(path, out)
	})
}

func copyFile(source, dest string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(dest)
	}
	return errors.Join(err, closeErr)
}
