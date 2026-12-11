package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBulkLootPreviewAndApply(t *testing.T) {
	m, _, mission := fixture(t)
	in := bulkInput{Category: "tools", Factor: 2}
	v, err := m.bulkLoot(in, false)
	if err != nil || v.Before != 10 || v.After != 20 || v.Count != 1 {
		t.Fatal(v, err)
	}
	if read(t, filepath.Join(mission, "db", "types.xml")) != sampleLoot {
		t.Fatal("preview modified file")
	}
	in.Revision = v.Revision
	if _, err = m.bulkLoot(in, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, filepath.Join(mission, "db", "types.xml")), "<nominal> 20 </nominal>") {
		t.Fatal("bulk not applied")
	}
	if _, err = m.bulkLoot(in, true); err == nil {
		t.Fatal("stale revision accepted")
	}
}
func TestGearRegistration(t *testing.T) {
	m, root, mission := fixture(t)
	v, err := m.readGear()
	if err != nil || v.Registered {
		t.Fatal(v, err)
	}
	body := `{"name":"Test","spawnWeight":1,"attachmentSlotItemSets":[{"slotName":"Body","discreteItemSets":[{"itemType":"TShirt_Grey","spawnWeight":1}]}],"characterTypes":[],"discreteUnsortedItemSets":[]}`
	if err = m.saveGear(gearInput{Text: body, Revision: v.Revision, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, filepath.Join(mission, "cfggameplay.json")), managedGearFile) || cfgField([]byte(read(t, filepath.Join(root, "serverDZ.cfg"))), "enableCfgGameplayFile") != "1" {
		t.Fatal("not registered")
	}
	v, err = m.readGear()
	if err != nil || !v.Registered || v.Revision == "" {
		t.Fatal(v, err)
	}
	if err = m.saveGear(gearInput{Text: body, Revision: v.Revision}); err != nil {
		t.Fatal(err)
	}
	v, err = m.readGear()
	if err != nil || v.Registered {
		t.Fatal(v, err)
	}
	if !isFile(filepath.Join(mission, managedGearFile)) {
		t.Fatal("preset removed")
	}
}

func TestPVEStarterSavesAndRestoresPresetList(t *testing.T) {
	m, _, mission := fixture(t)
	gameplayPath := filepath.Join(mission, "cfggameplay.json")
	original := `{"PlayerData":{"spawnGearPresetFiles":["existing.json"]},"Other":{"unchanged":true}}`
	put(t, gameplayPath, original)
	kit, err := assets.ReadFile("web/pve-starter.json")
	if err != nil {
		t.Fatal(err)
	}
	view, err := m.readGear()
	if err != nil {
		t.Fatal(err)
	}
	input := gearInput{Text: string(kit), Revision: view.Revision}
	if err := m.saveGear(input); err != nil {
		t.Fatal(err)
	}
	if read(t, gameplayPath) != original {
		t.Fatal("saving a disabled starter changed gameplay")
	}
	view, err = m.readGear()
	if err != nil {
		t.Fatal(err)
	}
	if view.Text != string(kit) || view.Registered {
		t.Fatal("draft was not saved as disabled")
	}
	input.Revision = view.Revision
	input.Enabled = true
	input.Exclusive = true
	if err := m.saveGear(input); err == nil {
		t.Fatal("missing gameplay revision accepted")
	}
	input.GameplayRevision = view.GameplayRevision
	if err := m.saveGear(input); err != nil {
		t.Fatal(err)
	}
	updated := read(t, gameplayPath)
	_, _, list, err := gearPlayer([]byte(updated))
	if err != nil || !slices.Equal(list, []string{managedGearFile}) || !strings.Contains(updated, `"unchanged": true`) {
		t.Fatalf("unexpected gameplay config: %s (%v)", updated, err)
	}
	copies, err := m.listBackups()
	if err != nil || len(copies) != 1 {
		t.Fatal(copies, err)
	}
	if err := m.restoreBackup(copies[0].ID); err != nil {
		t.Fatal(err)
	}
	if got := read(t, gameplayPath); got != original {
		t.Fatalf("restored gameplay: %s", got)
	}
}
