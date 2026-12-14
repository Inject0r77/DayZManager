package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const managedGearFile = "inject0r_spawn.json"
const emptyGear = `{"name":"Стартовый комплект","spawnWeight":1,"characterTypes":[],"attachmentSlotItemSets":[],"discreteUnsortedItemSets":[]}`

type gearView struct {
	Text             string   `json:"text"`
	Revision         string   `json:"revision"`
	Registered       bool     `json:"registered"`
	GameplayActive   bool     `json:"gameplayActive"`
	GameplayRevision string   `json:"gameplayRevision"`
	OtherPresets     []string `json:"otherPresets"`
}
type gearInput struct {
	Text             string `json:"text"`
	Revision         string `json:"revision"`
	Enabled          bool   `json:"enabled"`
	Exclusive        bool   `json:"exclusive,omitempty"`
	GameplayRevision string `json:"gameplayRevision,omitempty"`
}

func gearPlayer(data []byte) (map[string]json.RawMessage, map[string]json.RawMessage, []string, error) {
	obj, err := readJSONObject(data)
	if err != nil {
		return nil, nil, nil, err
	}
	player := map[string]json.RawMessage{}
	if raw, ok := obj["PlayerData"]; ok {
		if err = json.Unmarshal(raw, &player); err != nil || player == nil {
			return nil, nil, nil, errors.New("Некорректный PlayerData")
		}
	}
	list := []string{}
	if raw, ok := player["spawnGearPresetFiles"]; ok {
		if err = json.Unmarshal(raw, &list); err != nil {
			return nil, nil, nil, errors.New("Некорректный spawnGearPresetFiles")
		}
	}
	return obj, player, list, nil
}

func (m *manager) readGear() (gearView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var v gearView
	v.OtherPresets = []string{}
	mission, err := m.activeMission()
	if err != nil {
		return v, err
	}
	cfg, err := os.ReadFile(filepath.Join(m.prefs.Root, "serverDZ.cfg"))
	if err != nil {
		return v, err
	}
	v.GameplayActive = cfgField(cfg, "enableCfgGameplayFile") == "1"
	data, err := os.ReadFile(filepath.Join(mission, "cfggameplay.json"))
	if err != nil {
		return v, err
	}
	v.GameplayRevision = digest(data)
	_, _, list, err := gearPlayer(data)
	if err != nil {
		return v, err
	}
	for _, p := range list {
		if strings.EqualFold(p, managedGearFile) {
			v.Registered = true
		} else {
			v.OtherPresets = append(v.OtherPresets, p)
		}
	}
	b, err := os.ReadFile(filepath.Join(mission, managedGearFile))
	if errors.Is(err, os.ErrNotExist) {
		v.Text = emptyGear
		return v, nil
	}
	if err != nil {
		return v, err
	}
	v.Text = string(trimBOM(b))
	v.Revision = digest(b)
	return v, nil
}

func validateGear(data []byte) error {
	var obj struct {
		Name                   string
		SpawnWeight            int
		AttachmentSlotItemSets []struct {
			SlotName         string
			DiscreteItemSets []struct {
				ItemType    string
				SpawnWeight int
			}
		}
		DiscreteUnsortedItemSets []struct {
			SpawnWeight          int
			SimpleChildrenTypes  []string
			ComplexChildrenTypes []struct{ ItemType string }
		}
	}
	if _, err := readJSONObject(data); err != nil {
		return err
	}
	if err := json.Unmarshal(trimBOM(data), &obj); err != nil {
		return err
	}
	if strings.TrimSpace(obj.Name) == "" || obj.SpawnWeight < 1 {
		return errors.New("Имя комплекта и вес не меньше 1 обязательны")
	}
	seen := map[string]bool{}
	for _, s := range obj.AttachmentSlotItemSets {
		k := strings.ToLower(strings.TrimSpace(s.SlotName))
		if k == "" || seen[k] || len(s.DiscreteItemSets) == 0 {
			return fmt.Errorf("Пустой или повторный слот: %s", s.SlotName)
		}
		seen[k] = true
		for _, i := range s.DiscreteItemSets {
			if i.SpawnWeight < 1 {
				return fmt.Errorf("Вес варианта в слоте %s должен быть не меньше 1", s.SlotName)
			}
		}
	}
	for n, group := range obj.DiscreteUnsortedItemSets {
		if group.SpawnWeight < 1 {
			return fmt.Errorf("Вес списка припасов №%d должен быть не меньше 1", n+1)
		}
		for _, name := range group.SimpleChildrenTypes {
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("Укажите предмет в списке припасов №%d", n+1)
			}
		}
		for _, item := range group.ComplexChildrenTypes {
			if strings.TrimSpace(item.ItemType) == "" {
				return fmt.Errorf("Укажите предмет в списке припасов №%d", n+1)
			}
		}
	}
	return nil
}

func (m *manager) saveGear(in gearInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireIdle(); err != nil {
		return err
	}
	mission, err := m.activeMission()
	if err != nil {
		return err
	}
	gp := filepath.Join(mission, "cfggameplay.json")
	cp := filepath.Join(m.prefs.Root, "serverDZ.cfg")
	path := filepath.Join(mission, managedGearFile)
	old, err := os.ReadFile(path)
	missing := errors.Is(err, os.ErrNotExist)
	if err != nil && !missing {
		return err
	}
	if (missing && in.Revision != "") || (!missing && digest(old) != in.Revision) {
		return errors.New("Комплект изменился. Обновите страницу.")
	}
	if err := validateGear([]byte(in.Text)); err != nil {
		return err
	}
	before, err := os.ReadFile(gp)
	if err != nil {
		return err
	}
	if in.Enabled && in.Exclusive && in.GameplayRevision != digest(before) {
		return errors.New("Список стартовых комплектов изменился. Откройте редактор заново.")
	}
	obj, player, list, err := gearPlayer(before)
	if err != nil {
		return err
	}
	next := []string{}
	if !in.Enabled || !in.Exclusive {
		for _, v := range list {
			if !strings.EqualFold(v, managedGearFile) {
				next = append(next, v)
			}
		}
	}
	if in.Enabled {
		next = append(next, managedGearFile)
	}
	after := before
	if !slices.Equal(list, next) {
		raw, _ := json.Marshal(next)
		player["spawnGearPresetFiles"] = raw
		raw, _ = json.Marshal(player)
		obj["PlayerData"] = raw
		after, err = formatJSON(obj)
		if err != nil {
			return err
		}
	}
	changes := []fileChange{{gp, before, after}}
	if in.Enabled {
		cfg, err := os.ReadFile(cp)
		if err != nil {
			return err
		}
		updated, err := patchCFG(cfg, "enableCfgGameplayFile", "1")
		if err != nil {
			return err
		}
		changes = append(changes, fileChange{cp, cfg, updated})
	}
	if !missing {
		changes = append(changes, fileChange{path, old, []byte(in.Text)})
	}
	created := false
	if missing {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = f.WriteString(in.Text)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			_ = os.Remove(path)
			return errors.Join(err, closeErr)
		}
		created = true
	}
	if err := m.applyChanges(changes, "Стартовый комплект перед изменением"); err != nil {
		if created {
			_ = os.Remove(path)
		}
		return err
	}
	m.event("Стартовый комплект сохранён")
	return nil
}
