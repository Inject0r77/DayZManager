package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const sampleCFG = "hostname = \"Test\"; // keep\r\nmaxPlayers = 4;\r\nclass Missions\r\n{\r\n class DayZ\r\n {\r\n  template = \"dayzOffline.chernarusplus\";\r\n };\r\n};\r\n"
const sampleGlobals = "<variables>\r\n<!-- keep -->\r\n <var name=\"TimeLogin\" type=\"0\" value=\"15\"/>\r\n</variables>\r\n"
const sampleLoot = "<types>\n<!-- keep -->\n<type name=\"Nails\"><nominal> 10 </nominal><lifetime>14400</lifetime><restock>0</restock><min>5</min><category name=\"tools\"/><flags crafted=\"0\"/></type>\n</types>"
const samplePatrol = `{"Patrols":[{"Name":"Test patrol","Faction":"West","NumberOfAI":-3,"Chance":0.5,"Extra":[1,2]}]}`

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0755); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func fixture(t *testing.T) (*manager, string, string) {
	t.Helper()
	root := t.TempDir()
	mission := filepath.Join(root, "mpmissions", "dayzOffline.chernarusplus")
	put(t, filepath.Join(root, "DayZServer_x64.exe"), "fixture")
	put(t, filepath.Join(root, "serverDZ.cfg"), sampleCFG)
	put(t, filepath.Join(root, "@CF", "Addons", "CF.pbo"), "fixture")
	put(t, filepath.Join(root, "Start-DayZ.bat"), `start "DayZ Server" "%~dp0DayZServer_x64.exe" -config=serverDZ.cfg -port=22317 "-mod=@CF"`)
	put(t, filepath.Join(mission, "db", "globals.xml"), sampleGlobals)
	put(t, filepath.Join(mission, "db", "types.xml"), sampleLoot)
	put(t, filepath.Join(mission, "cfggameplay.json"), `{"MapData":{"displayPlayerPosition":false,"displayNavInfo":true},"Unrelated":{"X":2}}`)
	put(t, filepath.Join(mission, "expansion", "settings", "AIPatrolSettings.json"), samplePatrol)
	m, err := newManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := m.setup(setupInput{Root: root}); err != nil {
		t.Fatal(err)
	}
	return m, root, mission
}

func TestImportSettingsAndRestore(t *testing.T) {
	m, root, mission := fixture(t)
	s := m.state()
	if s.Port != 22317 || s.Mods != 1 || s.Hostname != "Test" {
		t.Fatalf("import: %+v", s)
	}
	input := settingsUpdate{Section: "world", Values: map[string]json.RawMessage{
		"TimeLogin": json.RawMessage(`0`), "displayPlayerPosition": json.RawMessage(`true`),
	}}
	if err := m.saveSettings(input); err != nil {
		t.Fatal(err)
	}
	globals := filepath.Join(mission, "db", "globals.xml")
	expected := strings.Replace(sampleGlobals, `value="15"`, `value="0"`, 1)
	if got := read(t, globals); got != expected {
		t.Fatalf("global field edit changed unexpected bytes: %q", got)
	}
	cfgFile := filepath.Join(root, "serverDZ.cfg")
	if got := cfgField([]byte(read(t, cfgFile)), "enableCfgGameplayFile"); got != "1" {
		t.Fatalf("cfg flag: %q", got)
	}
	gameplay := read(t, filepath.Join(mission, "cfggameplay.json"))
	if !strings.Contains(gameplay, `"X": 2`) || !strings.Contains(gameplay, `"displayPlayerPosition": true`) {
		t.Fatal(gameplay)
	}
	copies, err := m.listBackups()
	if err != nil || len(copies) != 1 {
		t.Fatalf("snapshot: %+v %v", copies, err)
	}
	if err := m.restoreBackup(copies[0].ID); err != nil {
		t.Fatal(err)
	}
	if read(t, globals) != sampleGlobals || read(t, cfgFile) != sampleCFG {
		t.Fatal("restore did not preserve original files")
	}
}

func TestLootAndPatrolEdits(t *testing.T) {
	m, _, mission := fixture(t)
	before, err := m.searchLoot("nails")
	if err != nil || before.Matches != 1 {
		t.Fatalf("loot: %+v %v", before, err)
	}
	if err := m.saveLoot(lootInput{"Nails", 30, 10, 14400, 0}); err != nil {
		t.Fatal(err)
	}
	expected := strings.Replace(strings.Replace(sampleLoot, "<nominal> 10 </nominal>", "<nominal> 30 </nominal>", 1), "<min>5</min>", "<min>10</min>", 1)
	if read(t, filepath.Join(mission, "db", "types.xml")) != expected {
		t.Fatal("unexpected XML rewrite")
	}
	p, err := m.listPatrols()
	if err != nil || len(p.Rows) != 1 || p.Rows[0].Count != -3 {
		t.Fatalf("patrols: %+v %v", p, err)
	}
	if err := m.savePatrol(patrolInput{p.Revision, 0, 2, 0.3}); err != nil {
		t.Fatal(err)
	}
	if err := m.savePatrol(patrolInput{p.Revision, 0, 1, 1}); err == nil {
		t.Fatal("accepted a stale snapshot")
	}
	p, err = m.listPatrols()
	if err != nil || p.Rows[0].Chance != 0.3 || p.Rows[0].Count != 2 {
		t.Fatalf("patrols: %+v %v", p, err)
	}
}

func TestInstallWorkshopAndRejectKeyConflict(t *testing.T) {
	m, root, _ := fixture(t)
	workshop := t.TempDir()
	ai := filepath.Join(workshop, "2792982069")
	put(t, filepath.Join(ai, "Addons", "AI.pbo"), "stable")
	put(t, filepath.Join(ai, "keys", "z-existing.bikey"), "key")
	if err := m.setup(setupInput{Root: root, Workshop: workshop}); err != nil {
		t.Fatal(err)
	}
	if err := m.changeMod(modInput{Action: "install", ID: "2792982069"}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(root, "@ExpansionAI", "Addons", "AI.pbo")); got != "stable" {
		t.Fatal(got)
	}
	if got := read(t, filepath.Join(root, "keys", "z-existing.bikey")); got != "key" {
		t.Fatal(got)
	}
	put(t, filepath.Join(ai, "Addons", "AI.pbo"), "bad")
	put(t, filepath.Join(ai, "keys", "a-new.bikey"), "new")
	put(t, filepath.Join(ai, "keys", "z-existing.bikey"), "conflict")
	if err := m.changeMod(modInput{Action: "install", ID: "2792982069"}); err == nil {
		t.Fatal("accepted key conflict")
	}
	if got := read(t, filepath.Join(root, "@ExpansionAI", "Addons", "AI.pbo")); got != "stable" {
		t.Fatal(got)
	}
	if isFile(filepath.Join(root, "keys", "a-new.bikey")) {
		t.Fatal("partial keys were not rolled back")
	}
}

func TestPanelLocalHostAndSession(t *testing.T) {
	m, _, _ := fixture(t)
	const host = "127.0.0.1:8788"
	handler := newPanel(m, host, nil)
	request := func(method, path, requestHost, token string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+requestHost+path, bytes.NewReader(body))
		if token != "" {
			r.Header.Set("X-Panel-Session", token)
		}
		if method == http.MethodPost {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if w := request("GET", "/api/session", "evil.invalid", "", nil); w.Code != 403 {
		t.Fatalf("host check: %d", w.Code)
	}
	if w := request("POST", "/api/backups", host, "", []byte(`{"action":"create"}`)); w.Code != 403 {
		t.Fatalf("token check: %d", w.Code)
	}
	hello := request("GET", "/api/session", host, "", nil)
	var payload map[string]string
	if err := json.Unmarshal(hello.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if w := request("POST", "/api/backups", host, payload["token"], []byte(`{"action":"create"}`)); w.Code != 200 {
		t.Fatalf("authenticated mutation: %d %s", w.Code, w.Body.String())
	}
}

func TestManagedServerLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix test process")
	}
	m, root, _ := fixture(t)
	put(t, filepath.Join(root, "DayZServer"), "#!/bin/sh\nexec sleep 25\n")
	if err := m.serverAction("start"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.serverAction("stop") })
	if s := m.state(); !s.Running || s.PID == 0 {
		t.Fatalf("process state: %+v", s)
	}
	if err := m.serverAction("start"); err == nil {
		t.Fatal("duplicate launch accepted")
	}
	if err := m.serverAction("restart"); err != nil {
		t.Fatal(err)
	}
	if err := m.serverAction("stop"); err != nil {
		t.Fatal(err)
	}
	if s := m.state(); s.Running {
		t.Fatalf("process state: %+v", s)
	}
}
