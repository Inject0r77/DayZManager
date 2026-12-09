package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type lootRow struct {
	Name     string `xml:"name,attr" json:"name"`
	Nominal  int    `xml:"nominal" json:"nominal"`
	Minimum  int    `xml:"min" json:"minimum"`
	Lifetime int    `xml:"lifetime" json:"lifetime"`
	Restock  int    `xml:"restock" json:"restock"`
	Category struct {
		Name string `xml:"name,attr" json:"name"`
	} `xml:"category" json:"category"`
	start int
	end   int
}

type lootResults struct {
	Path    string    `json:"path"`
	Matches int       `json:"matches"`
	Rows    []lootRow `json:"rows"`
}

type lootInput struct {
	Name     string `json:"name"`
	Nominal  int    `json:"nominal"`
	Minimum  int    `json:"minimum"`
	Lifetime int    `json:"lifetime"`
	Restock  int    `json:"restock"`
}

func parseLoot(data []byte) ([]lootRow, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var rows []lootRow
	depth := 0
	for {
		start := int(d.InputOffset())
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		switch v := token.(type) {
		case xml.StartElement:
			if depth == 1 && v.Name.Local == "type" {
				var row lootRow
				if err := d.DecodeElement(&row, &v); err != nil {
					return nil, err
				}
				row.start, row.end = start, int(d.InputOffset())
				rows = append(rows, row)
			} else {
				depth++
			}
		case xml.EndElement:
			depth--
		}
	}
}

func (m *manager) searchLoot(query string) (lootResults, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := lootResults{Rows: []lootRow{}}
	if m.prefs.Root == "" {
		return v, errSetup
	}
	mission, err := m.activeMission()
	if err != nil {
		return v, err
	}
	v.Path = filepath.Join(mission, "db", "types.xml")
	data, err := os.ReadFile(v.Path)
	if err != nil {
		return v, err
	}
	rows, err := parseLoot(data)
	if err != nil {
		return v, err
	}
	query = strings.ToLower(strings.TrimSpace(query))
	for _, row := range rows {
		if strings.Contains(strings.ToLower(row.Name), query) || strings.Contains(strings.ToLower(row.Category.Name), query) {
			v.Matches++
			if len(v.Rows) < 100 {
				v.Rows = append(v.Rows, row)
			}
		}
	}
	return v, nil
}

func (m *manager) saveLoot(input lootInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireIdle(); err != nil {
		return err
	}
	if input.Name == "" || input.Nominal < 0 || input.Minimum < 0 || input.Minimum > input.Nominal ||
		input.Nominal > 100000 || input.Lifetime < 0 || input.Restock < 0 ||
		input.Lifetime > 100000000 || input.Restock > 100000000 {
		return errors.New("Количество и время должны быть положительными или нулём. Минимум не может превышать целевое количество.")
	}
	mission, err := m.activeMission()
	if err != nil {
		return err
	}
	path := filepath.Join(mission, "db", "types.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rows, err := parseLoot(data)
	if err != nil {
		return err
	}
	var match *lootRow
	for i := range rows {
		if rows[i].Name != input.Name {
			continue
		}
		if match != nil {
			return errors.New("В types.xml найдено несколько предметов с этим именем")
		}
		match = &rows[i]
	}
	if match == nil {
		return errors.New("Предмет не найден в types.xml")
	}
	values := map[string]int{
		"nominal": input.Nominal, "min": input.Minimum, "lifetime": input.Lifetime, "restock": input.Restock,
	}
	piece, err := patchLoot(data[match.start:match.end], values)
	if err != nil {
		return err
	}
	newData := replaceSpan(data, match.start, match.end, string(piece))
	if err := m.applyChanges([]fileChange{{path, data, newData}}, "Лут перед изменением"); err != nil {
		return err
	}
	m.event("Обновлён лут: " + input.Name)
	return nil
}

func patchLoot(data []byte, values map[string]int) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	type edit struct {
		start, end int
		value      string
	}
	var edits []edit
	seen := map[string]bool{}
	depth := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if value, ok := values[element.Name.Local]; ok && depth == 1 {
				if seen[element.Name.Local] {
					return nil, errors.New("Дублируется поле лута")
				}
				seen[element.Name.Local] = true
				pos := int(decoder.InputOffset())
				inner, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				ct, ok := inner.(xml.CharData)
				if !ok {
					return nil, fmt.Errorf("Поле %s должно содержать число", element.Name.Local)
				}
				s := string(ct)
				end := int(decoder.InputOffset())
				tail, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				if _, ok := tail.(xml.EndElement); !ok {
					return nil, fmt.Errorf("Проверьте поле %s", element.Name.Local)
				}
				trimmed := strings.TrimSpace(s)
				if _, err := strconv.Atoi(trimmed); err != nil {
					return nil, err
				}
				prefix := strings.Index(s, trimmed)
				edits = append(edits, edit{pos, end, s[:prefix] + strconv.Itoa(value) + s[prefix+len(trimmed):]})
			} else {
				depth++
			}
		case xml.EndElement:
			depth--
		}
	}
	if len(edits) != len(values) {
		return nil, errors.New("Не найдены все поля редактирования")
	}
	for i := len(edits) - 1; i >= 0; i-- {
		e := edits[i]
		data = replaceSpan(data, e.start, e.end, e.value)
	}
	return data, nil
}
