package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	missionName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	xmlValue    = regexp.MustCompile(`(\bvalue\s*=\s*")[^"]*(")`)
)

type settingsView struct {
	Server map[string]any    `json:"server"`
	World  map[string]any    `json:"world"`
	AI     map[string]any    `json:"ai"`
	Paths  map[string]string `json:"paths"`
}

type settingsUpdate struct {
	Section string                     `json:"section"`
	Values  map[string]json.RawMessage `json:"values"`
}

func cfgLine(key string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^([ \t]*` + regexp.QuoteMeta(key) + `[ \t]*=[ \t]*)("(?:[^"\r\n]|"")*"|[^;\r\n]+?)([ \t]*;)`)
}

func cfgField(data []byte, key string) string {
	match := cfgLine(key).FindSubmatch(data)
	if len(match) < 3 {
		return ""
	}
	return strings.TrimSpace(string(match[2]))
}

func cfgValue(data []byte, key string) (string, bool) {
	raw := cfgField(data, key)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		return strings.ReplaceAll(raw[1:len(raw)-1], `""`, `"`), true
	}
	return raw, raw != ""
}

func patchCFG(data []byte, key, value string) ([]byte, error) {
	matches := cfgLine(key).FindAllSubmatchIndex(data, 2)
	if len(matches) > 1 {
		return nil, fmt.Errorf("Параметр %s встречается дважды", key)
	}
	if len(matches) == 1 {
		return replaceSpan(data, matches[0][4], matches[0][5], value), nil
	}
	// Preserve the final class scopes by inserting new top-level properties before them.
	class := regexp.MustCompile(`(?m)^\s*class\s+Missions\b`).FindIndex(data)
	nl := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		nl = "\r\n"
	}
	if class != nil {
		return replaceSpan(data, class[0], class[0], nl+key+" = "+value+";"+nl), nil
	}
	return append(data, []byte(nl+key+" = "+value+";"+nl)...), nil
}

func replaceSpan(data []byte, start, end int, value string) []byte {
	out := make([]byte, 0, len(data)-(end-start)+len(value))
	out = append(out, data[:start]...)
	out = append(out, value...)
	return append(out, data[end:]...)
}

func (m *manager) activeMission() (string, error) {
	path := filepath.Join(m.prefs.Root, "serverDZ.cfg")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	name, _ := cfgValue(data, "template")
	if !missionName.MatchString(name) || strings.Contains(name, "..") {
		return "", errors.New("В serverDZ.cfg отсутствует корректный template активной миссии")
	}
	dir := filepath.Join(m.prefs.Root, "mpmissions", name)
	if !isDir(dir) {
		return "", fmt.Errorf("Папка активной миссии не найдена: %s", name)
	}
	return dir, nil
}

func (m *manager) locateAI() string {
	for _, profile := range []string{"", "config", "profiles", "profile", "instance", "sc"} {
		path := filepath.Join(m.prefs.Root, profile, "ExpansionMod", "Settings", "AISettings.json")
		if isFile(path) {
			return path
		}
	}
	return ""
}

type numericRange struct {
	minimum float64
	maximum float64
	integer bool
}

var worldRanges = map[string]numericRange{
	"TimeLogin": {0, 65536, true}, "TimeLogout": {0, 65536, true},
	"ZombieMaxCount": {0, 100000, true}, "AnimalMaxCount": {0, 100000, true},
}

var aiRanges = map[string]numericRange{
	"AccuracyMin": {0, 1, false}, "AccuracyMax": {0, 1, false},
	"ThreatDistanceLimit": {0, 10000, false}, "DamageMultiplier": {0, 100, false},
}

var mapKeys = []string{"ignoreMapOwnership", "ignoreNavItemsOwnership", "displayPlayerPosition"}

func numValue(raw json.RawMessage, bounds numericRange) (float64, error) {
	var number float64
	if bytes.Equal(raw, []byte("null")) || json.Unmarshal(raw, &number) != nil || math.IsNaN(number) ||
		number < bounds.minimum || number > bounds.maximum || (bounds.integer && math.Trunc(number) != number) {
		return 0, fmt.Errorf("Допустимое значение от %v до %v", bounds.minimum, bounds.maximum)
	}
	return number, nil
}

func boolValue(raw json.RawMessage) (bool, error) {
	if string(raw) == "true" {
		return true, nil
	}
	if string(raw) == "false" {
		return false, nil
	}
	return false, errors.New("Ожидается переключатель")
}

func textValue(raw json.RawMessage, limit int) (string, error) {
	var s string
	if bytes.Equal(raw, []byte("null")) || json.Unmarshal(raw, &s) != nil || len([]rune(s)) > limit ||
		strings.ContainsAny(s, "\"\r\n\x00") {
		return "", fmt.Errorf("Введите текст до %d символов без кавычек и перевода строки", limit)
	}
	return s, nil
}

func (m *manager) readSettings() (settingsView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var v settingsView
	if m.prefs.Root == "" {
		return v, errSetup
	}
	v = settingsView{Server: map[string]any{}, World: map[string]any{}, AI: map[string]any{}, Paths: map[string]string{}}
	mission, err := m.activeMission()
	if err != nil {
		return v, err
	}
	cfgPath := filepath.Join(m.prefs.Root, "serverDZ.cfg")
	cfg, err := os.ReadFile(cfgPath)
	if err != nil {
		return v, err
	}
	v.Paths["server"] = cfgPath
	v.Server["port"] = m.prefs.Port
	for _, key := range []string{"hostname", "password"} {
		v.Server[key], _ = cfgValue(cfg, key)
	}
	for _, key := range []string{"maxPlayers", "serverTimeAcceleration", "serverNightTimeAcceleration"} {
		if n, err := strconv.ParseFloat(cfgField(cfg, key), 64); err == nil {
			v.Server[key] = n
		}
	}
	v.Server["thirdPerson"] = cfgField(cfg, "disable3rdPerson") != "1"

	worldPath := filepath.Join(mission, "db", "globals.xml")
	if data, err := os.ReadFile(worldPath); err == nil {
		v.Paths["world"] = worldPath
		var xmlData struct {
			Items []struct {
				Name  string `xml:"name,attr"`
				Value string `xml:"value,attr"`
			} `xml:"var"`
		}
		if err := xml.Unmarshal(data, &xmlData); err != nil {
			return v, fmt.Errorf("globals.xml: %w", err)
		}
		for _, entry := range xmlData.Items {
			if _, ok := worldRanges[entry.Name]; ok {
				if n, err := strconv.Atoi(entry.Value); err == nil {
					v.World[entry.Name] = n
				}
			}
		}
	}
	gameplayPath := filepath.Join(mission, "cfggameplay.json")
	if data, err := os.ReadFile(gameplayPath); err == nil {
		v.Paths["gameplay"] = gameplayPath
		var gameplay struct{ MapData map[string]bool }
		if err := json.Unmarshal(trimBOM(data), &gameplay); err == nil {
			for _, key := range mapKeys {
				v.World[key] = gameplay.MapData[key]
			}
			v.World["mapConfigActive"] = cfgField(cfg, "enableCfgGameplayFile") == "1"
		}
	}
	if aiPath := m.locateAI(); aiPath != "" {
		data, err := os.ReadFile(aiPath)
		if err != nil {
			return v, err
		}
		v.Paths["ai"] = aiPath
		var settings map[string]json.RawMessage
		if err = json.Unmarshal(trimBOM(data), &settings); err != nil {
			return v, fmt.Errorf("AISettings.json: %w", err)
		}
		for key := range aiRanges {
			if value, ok := settings[key]; ok {
				v.AI[key] = value
			}
		}
	}
	patrol := filepath.Join(mission, "expansion", "settings", "AIPatrolSettings.json")
	if isFile(patrol) {
		v.Paths["patrols"] = patrol
	}
	return v, nil
}

func trimBOM(data []byte) []byte { return bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}) }

type fileChange struct {
	path   string
	before []byte
	after  []byte
}

func (m *manager) saveSettings(input settingsUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireIdle(); err != nil {
		return err
	}
	if len(input.Values) == 0 {
		return errors.New("Нет параметров для сохранения")
	}
	mission, err := m.activeMission()
	if err != nil {
		return err
	}
	cfgPath := filepath.Join(m.prefs.Root, "serverDZ.cfg")
	cfg, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	next := m.prefs
	var changes []fileChange
	switch input.Section {
	case "server":
		updated := cfg
		for key, raw := range input.Values {
			var value string
			switch key {
			case "hostname", "password":
				limit := 100
				if key == "hostname" {
					limit = 255
				}
				s, err := textValue(raw, limit)
				if err != nil {
					return err
				}
				if key == "hostname" && strings.TrimSpace(s) == "" {
					return errors.New("Введите название сервера")
				}
				value = `"` + s + `"`
			case "port", "maxPlayers", "serverTimeAcceleration", "serverNightTimeAcceleration":
				bounds := numericRange{1, 255, true}
				if key == "port" {
					bounds = numericRange{1, 65535, true}
				}
				if key == "serverTimeAcceleration" {
					bounds = numericRange{0, 24, false}
				}
				if key == "serverNightTimeAcceleration" {
					bounds = numericRange{0, 64, false}
				}
				n, err := numValue(raw, bounds)
				if err != nil {
					return fmt.Errorf("%s: %w", key, err)
				}
				if key == "port" {
					next.Port = int(n)
					continue
				}
				value = strconv.FormatFloat(n, 'f', -1, 64)
			case "thirdPerson":
				flag, err := boolValue(raw)
				if err != nil {
					return err
				}
				key, value = "disable3rdPerson", "1"
				if flag {
					value = "0"
				}
			default:
				return fmt.Errorf("Неизвестный параметр: %s", key)
			}
			updated, err = patchCFG(updated, key, value)
			if err != nil {
				return err
			}
		}
		changes = append(changes, fileChange{cfgPath, cfg, updated})
	case "world":
		world := map[string]string{}
		mapValues := map[string]json.RawMessage{}
		for key, raw := range input.Values {
			if bounds, ok := worldRanges[key]; ok {
				n, err := numValue(raw, bounds)
				if err != nil {
					return fmt.Errorf("%s: %w", key, err)
				}
				world[key] = strconv.Itoa(int(n))
				continue
			}
			if !hasFold(mapKeys, key) {
				return fmt.Errorf("Неизвестный параметр: %s", key)
			}
			if _, err := boolValue(raw); err != nil {
				return err
			}
			mapValues[key] = raw
		}
		if len(world) != 0 {
			path := filepath.Join(mission, "db", "globals.xml")
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			updated, err := patchGlobals(data, world)
			if err != nil {
				return err
			}
			changes = append(changes, fileChange{path, data, updated})
		}
		if len(mapValues) != 0 {
			path := filepath.Join(mission, "cfggameplay.json")
			old, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			obj, err := readJSONObject(old)
			if err != nil {
				return err
			}
			current := map[string]json.RawMessage{}
			if prior, ok := obj["MapData"]; ok && json.Unmarshal(prior, &current) != nil {
				return errors.New("MapData в cfggameplay.json имеет неверный формат")
			}
			if current == nil {
				current = map[string]json.RawMessage{}
			}
			for key, value := range mapValues {
				current[key] = value
			}
			currentJSON, _ := json.Marshal(current)
			obj["MapData"] = currentJSON
			updated, err := formatJSON(obj)
			if err != nil {
				return err
			}
			changes = append(changes, fileChange{path, old, updated})
			cfgUpdated, err := patchCFG(cfg, "enableCfgGameplayFile", "1")
			if err != nil {
				return err
			}
			changes = append(changes, fileChange{cfgPath, cfg, cfgUpdated})
		}
	case "ai":
		path := m.locateAI()
		if path == "" {
			return errors.New("AISettings.json ещё не создан. Один раз запустите сервер с Expansion AI.")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		obj, err := readJSONObject(data)
		if err != nil {
			return err
		}
		for key, raw := range input.Values {
			bounds, ok := aiRanges[key]
			if !ok {
				return fmt.Errorf("Неизвестный параметр AI: %s", key)
			}
			if _, err := numValue(raw, bounds); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			obj[key] = raw
		}
		var lo, hi float64
		if json.Unmarshal(obj["AccuracyMin"], &lo) == nil && json.Unmarshal(obj["AccuracyMax"], &hi) == nil && lo > hi {
			return errors.New("Минимальная точность выше максимальной")
		}
		updated, err := formatJSON(obj)
		if err != nil {
			return err
		}
		changes = append(changes, fileChange{path, data, updated})
	default:
		return errors.New("Неизвестный раздел")
	}
	if err := m.applyChanges(changes, "Настройки перед изменением"); err != nil {
		return err
	}
	if next.Port != m.prefs.Port {
		if err := m.setPrefs(next); err != nil {
			for _, change := range changes {
				_ = writeAtomic(change.path, change.before)
			}
			return err
		}
	}
	m.event("Настройки сохранены")
	return nil
}

func readJSONObject(data []byte) (map[string]json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimBOM(data), &obj); err != nil {
		return nil, err
	}
	if obj == nil {
		return nil, errors.New("В файле ожидается JSON-объект")
	}
	return obj, nil
}

func formatJSON(obj map[string]json.RawMessage) ([]byte, error) {
	data, err := json.MarshalIndent(obj, "", "    ")
	return append(data, '\n'), err
}

func patchGlobals(data []byte, values map[string]string) ([]byte, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	type edit struct {
		start, end int
		value      string
	}
	var edits []edit
	seen := map[string]bool{}
	for {
		start := int(d.InputOffset())
		node, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		element, ok := node.(xml.StartElement)
		if !ok || element.Name.Local != "var" {
			continue
		}
		var name string
		for _, attr := range element.Attr {
			if attr.Name.Local == "name" {
				name = attr.Value
				break
			}
		}
		value, ok := values[name]
		if !ok {
			continue
		}
		if seen[name] {
			return nil, fmt.Errorf("Дублируется запись globals.xml: %s", name)
		}
		seen[name] = true
		end := int(d.InputOffset())
		loc := xmlValue.FindSubmatchIndex(data[start:end])
		if loc == nil {
			return nil, fmt.Errorf("Не найден атрибут value: %s", name)
		}
		edits = append(edits, edit{start + loc[3], start + loc[4], value})
	}
	for name := range values {
		if !seen[name] {
			return nil, fmt.Errorf("Параметр не найден в globals.xml: %s", name)
		}
	}
	for i := len(edits) - 1; i >= 0; i-- {
		e := edits[i]
		data = replaceSpan(data, e.start, e.end, e.value)
	}
	return data, nil
}
