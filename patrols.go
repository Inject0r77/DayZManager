package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

type patrolRow struct {
	Index    int     `json:"index"`
	Name     string  `json:"name"`
	Faction  string  `json:"faction"`
	Location string  `json:"location"`
	Count    int     `json:"count"`
	Chance   float64 `json:"chance"`
}

type patrolList struct {
	Revision string      `json:"revision"`
	Rows     []patrolRow `json:"rows"`
}

type patrolInput struct {
	Revision string  `json:"revision"`
	Index    int     `json:"index"`
	Count    int     `json:"count"`
	Chance   float64 `json:"chance"`
}

func (m *manager) patrolPath() (string, error) {
	if m.prefs.Root == "" {
		return "", errSetup
	}
	mission, err := m.activeMission()
	if err != nil {
		return "", err
	}
	return filepath.Join(mission, "expansion", "settings", "AIPatrolSettings.json"), nil
}

func patrolRevision(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func patrolObjects(data []byte) (map[string]json.RawMessage, []map[string]json.RawMessage, error) {
	obj, err := readJSONObject(data)
	if err != nil {
		return nil, nil, err
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(obj["Patrols"], &rows); err != nil {
		return nil, nil, errors.New("В AIPatrolSettings.json не найден актуальный список Patrols")
	}
	return obj, rows, nil
}

func (m *manager) listPatrols() (patrolList, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := patrolList{Rows: []patrolRow{}}
	path, err := m.patrolPath()
	if err != nil {
		return list, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return list, nil
	}
	if err != nil {
		return list, err
	}
	_, objects, err := patrolObjects(data)
	if err != nil {
		return list, err
	}
	list.Revision = patrolRevision(data)
	for index, o := range objects {
		row := patrolRow{Index: index, Count: 1, Chance: 1}
		_ = json.Unmarshal(o["Name"], &row.Name)
		_ = json.Unmarshal(o["Faction"], &row.Faction)
		_ = json.Unmarshal(o["ClassName"], &row.Location)
		_ = json.Unmarshal(o["NumberOfAI"], &row.Count)
		_ = json.Unmarshal(o["Chance"], &row.Chance)
		if row.Name == "" {
			row.Name = fmt.Sprintf("Патруль %d", index+1)
		}
		list.Rows = append(list.Rows, row)
	}
	return list, nil
}

func (m *manager) savePatrol(input patrolInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireIdle(); err != nil {
		return err
	}
	if input.Index < 0 || input.Count < -100 || input.Count > 100 || input.Chance < 0 ||
		input.Chance > 1 || math.IsNaN(input.Chance) {
		return errors.New("Проверьте размер группы и вероятность от 0 до 1")
	}
	path, err := m.patrolPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if input.Revision != patrolRevision(data) {
		return errors.New("Список патрулей изменился. Откройте раздел ещё раз.")
	}
	obj, rows, err := patrolObjects(data)
	if err != nil {
		return err
	}
	if input.Index >= len(rows) || rows[input.Index] == nil {
		return errors.New("Патруль не найден")
	}
	row := rows[input.Index]
	row["NumberOfAI"], _ = json.Marshal(input.Count)
	row["Chance"], _ = json.Marshal(input.Chance)
	obj["Patrols"], err = json.Marshal(rows)
	if err != nil {
		return err
	}
	updated, err := formatJSON(obj)
	if err != nil {
		return err
	}
	if err := m.applyChanges([]fileChange{{path, data, updated}}, "Патрули перед изменением"); err != nil {
		return err
	}
	m.event("Патруль Expansion AI сохранён")
	return nil
}
