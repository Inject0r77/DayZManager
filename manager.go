package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	errSetup     = errors.New("Сначала укажите папку DayZ Server")
	validModName = regexp.MustCompile(`^[^\\/:*?"<>|;\x00-\x1f]+$`)
	batMods      = regexp.MustCompile(`(?i)-mod=([^"\r\n]+)`)
	batPort      = regexp.MustCompile(`(?i)-port=([0-9]+)`)
)

type preferences struct {
	Root     string   `json:"root"`
	Workshop string   `json:"workshop"`
	Port     int      `json:"port"`
	Enabled  []string `json:"enabled"`
}

type setupInput struct {
	Root     string `json:"root"`
	Workshop string `json:"workshop"`
}

type panelState struct {
	Configured bool      `json:"configured"`
	Running    bool      `json:"running"`
	PortBusy   bool      `json:"portBusy"`
	Root       string    `json:"root"`
	PathHint   string    `json:"pathHint"`
	Hostname   string    `json:"hostname"`
	Slots      int       `json:"slots"`
	Port       int       `json:"port"`
	Mission    string    `json:"mission"`
	Mods       int       `json:"mods"`
	PID        int       `json:"pid"`
	Uptime     int64     `json:"uptime"`
	StartedAt  time.Time `json:"startedAt,omitempty"`
	Events     []string  `json:"events"`
}

type runningServer struct {
	cmd      *exec.Cmd
	started  time.Time
	done     chan struct{}
	stopping bool
}

type manager struct {
	mu        sync.Mutex
	prefs     preferences
	dataDir   string
	steamDirs []string
	live      *runningServer
	events    []string
	quitting  bool
}

func newManager(dataDir string) (*manager, error) {
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, err
	}
	m := &manager{dataDir: dataDir, steamDirs: steamLibraries(), prefs: preferences{Port: 2302}}
	data, err := os.ReadFile(filepath.Join(dataDir, "settings.json"))
	if err == nil {
		if err = json.Unmarshal(data, &m.prefs); err != nil {
			return nil, fmt.Errorf("Настройки менеджера: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if m.prefs.Port < 1 || m.prefs.Port > 65535 {
		m.prefs.Port = 2302
	}
	m.event("Менеджер запущен")
	return m, nil
}

func (m *manager) event(message string) {
	now := time.Now().Format("15:04:05")
	m.events = append(m.events, now+"  "+message)
	if len(m.events) > 160 {
		m.events = m.events[len(m.events)-160:]
	}
}

func writeAtomic(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".inject0r-write-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if info, statErr := os.Stat(path); statErr == nil {
		if err := file.Chmod(info.Mode().Perm()); err != nil {
			_ = file.Close()
			return err
		}
	}
	if _, err = file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return replaceFile(file.Name(), path)
}

func (m *manager) setPrefs(next preferences) error {
	if next.Enabled == nil {
		next.Enabled = []string{}
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err = writeAtomic(filepath.Join(m.dataDir, "settings.json"), append(data, '\n')); err != nil {
		return err
	}
	m.prefs = next
	return nil
}

func gameExe(root string) (string, error) {
	if root == "" {
		return "", errSetup
	}
	candidates := []string{"DayZServer_x64.exe"}
	if runtime.GOOS != "windows" {
		candidates = append([]string{"DayZServer"}, candidates...)
	}
	for _, name := range candidates {
		path := filepath.Join(root, name)
		if isFile(path) {
			return path, nil
		}
	}
	return "", errors.New("В папке не найден DayZServer_x64.exe")
}

func isFile(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && stat.Mode().IsRegular()
}

func isDir(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && stat.IsDir()
}

func (m *manager) setup(input setupInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.quitting || m.live != nil {
		return errors.New("Сначала остановите сервер")
	}
	root := cleanInputPath(input.Root)
	if !filepath.IsAbs(root) {
		return errors.New("Укажите полный путь к DayZServer")
	}
	if _, err := gameExe(root); err != nil {
		return err
	}
	configPath := filepath.Join(root, "serverDZ.cfg")
	if !isFile(configPath) {
		return errors.New("В папке не найден serverDZ.cfg")
	}
	workshop := cleanInputPath(input.Workshop)
	if workshop != "" && (!filepath.IsAbs(workshop) || !isDir(workshop)) {
		return errors.New("Папка Workshop не найдена")
	}
	next := m.prefs
	if root != next.Root {
		next = preferences{Root: root, Workshop: workshop, Port: 2302, Enabled: []string{}}
		if batch, err := os.ReadFile(filepath.Join(root, "Start-DayZ.bat")); err == nil {
			if match := batPort.FindSubmatch(batch); len(match) > 1 {
				if port, err := strconv.Atoi(string(match[1])); err == nil && port > 0 && port <= 65535 {
					next.Port = port
				}
			}
			if match := batMods.FindSubmatch(batch); len(match) > 1 {
				for _, name := range strings.Split(strings.TrimSpace(string(match[1])), ";") {
					if validFolderName(name) && pboCount(filepath.Join(root, name)) > 0 && !hasFold(next.Enabled, name) {
						next.Enabled = append(next.Enabled, name)
					}
				}
			}
		}
	} else {
		next.Workshop = workshop
	}
	if err := m.setPrefs(next); err != nil {
		return err
	}
	m.event("Подключена папка DayZServer")
	return nil
}

func cleanInputPath(path string) string {
	path = strings.Trim(strings.TrimSpace(path), "\"")
	if path == "" {
		return ""
	}
	return filepath.Clean(path)
}

func (m *manager) hint() string {
	for _, steam := range m.steamDirs {
		path := filepath.Join(steam, "steamapps", "common", "DayZServer")
		if _, err := gameExe(path); err == nil {
			return path
		}
	}
	path, _ := os.Getwd()
	if _, err := gameExe(path); err == nil {
		return path
	}
	return ""
}

func (m *manager) state() panelState {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := panelState{
		Configured: m.prefs.Root != "", Root: m.prefs.Root,
		Port: m.prefs.Port, Mods: len(m.prefs.Enabled),
		Events: append([]string{}, m.events...),
	}
	if !s.Configured {
		s.PathHint = m.hint()
		return s
	}
	if data, err := os.ReadFile(filepath.Join(s.Root, "serverDZ.cfg")); err == nil {
		s.Hostname, _ = cfgValue(data, "hostname")
		s.Slots, _ = strconv.Atoi(cfgField(data, "maxPlayers"))
		s.Mission, _ = cfgValue(data, "template")
	}
	if m.live != nil {
		s.Running = true
		s.PID = m.live.cmd.Process.Pid
		s.StartedAt = m.live.started
		s.Uptime = int64(time.Since(m.live.started).Seconds())
	} else {
		s.PortBusy = udpBusy(s.Port)
	}
	return s
}

func udpBusy(port int) bool {
	listener, err := net.ListenPacket("udp4", "0.0.0.0:"+strconv.Itoa(port))
	if err != nil {
		return true
	}
	_ = listener.Close()
	return false
}

func (m *manager) requireIdle() error {
	if m.prefs.Root == "" {
		return errSetup
	}
	if m.live != nil || udpBusy(m.prefs.Port) {
		return errors.New("Сначала остановите DayZ Server. Правки применяются при следующем запуске.")
	}
	if m.quitting {
		return errors.New("Панель завершает работу")
	}
	return nil
}

func (m *manager) prepareQuit() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.live != nil {
		return errors.New("Сначала остановите сервер, запущенный из панели")
	}
	m.quitting = true
	return nil
}

func (m *manager) serverAction(action string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.quitting {
		return errors.New("Панель завершает работу")
	}
	switch action {
	case "start":
		return m.startLocked()
	case "stop":
		return m.stopLocked()
	case "restart":
		if err := m.stopLocked(); err != nil {
			return err
		}
		return m.startLocked()
	default:
		return errors.New("Неизвестная команда сервера")
	}
}

func (m *manager) startLocked() error {
	if err := m.requireIdle(); err != nil {
		return err
	}
	exe, err := gameExe(m.prefs.Root)
	if err != nil {
		return err
	}
	if _, err = m.activeMission(); err != nil {
		return err
	}
	args := []string{"-config=serverDZ.cfg", "-port=" + strconv.Itoa(m.prefs.Port), "-dologs"}
	if len(m.prefs.Enabled) > 0 {
		for _, name := range m.prefs.Enabled {
			if !validFolderName(name) || pboCount(filepath.Join(m.prefs.Root, name)) == 0 {
				return fmt.Errorf("У включённого мода %s нет файлов Addons/*.pbo", name)
			}
		}
		args = append(args, "-mod="+strings.Join(m.prefs.Enabled, ";"))
	}
	cmd := serverCommand(exe, args...)
	cmd.Dir = m.prefs.Root
	logFile, err := os.Create(filepath.Join(m.dataDir, "server-output.log"))
	if err != nil {
		return err
	}
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return err
	}
	_ = logFile.Close()
	live := &runningServer{cmd: cmd, started: time.Now(), done: make(chan struct{})}
	m.live = live
	m.event(fmt.Sprintf("DayZ запущен, порт %d, PID %d", m.prefs.Port, cmd.Process.Pid))
	go func() {
		err := cmd.Wait()
		close(live.done)
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.live == live {
			m.live = nil
		}
		if err != nil && !live.stopping {
			m.event("DayZ завершился: " + err.Error())
		} else {
			m.event("DayZ остановлен")
		}
	}()
	return nil
}

func (m *manager) stopLocked() error {
	if m.live == nil {
		if udpBusy(m.prefs.Port) {
			return errors.New("Порт занят другим процессом. Остановите его через его окно.")
		}
		return nil
	}
	live := m.live
	live.stopping = true
	if err := requestStop(live.cmd.Process); err != nil && !existedSignal(err) {
		select {
		case <-live.done:
		default:
			live.stopping = false
			return err
		}
	}
	select {
	case <-live.done:
		m.live = nil
		return nil
	case <-time.After(12 * time.Second):
		return errors.New("DayZ ещё завершает работу. Дождитесь остановки и обновите статус.")
	}
}

type logView struct {
	Events []string `json:"events"`
	Path   string   `json:"path"`
	Tail   string   `json:"tail"`
}

func (m *manager) logs() logView {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := logView{Events: append([]string{}, m.events...)}
	output := filepath.Join(m.dataDir, "server-output.log")
	dirs := []string{m.prefs.Root}
	for _, name := range []string{"config", "profiles", "profile", "logs"} {
		if m.prefs.Root != "" {
			dirs = append(dirs, filepath.Join(m.prefs.Root, name))
		}
	}
	path := output
	latest := time.Time{}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			lower := strings.ToLower(entry.Name())
			if lower != "server_console.log" && !strings.HasSuffix(lower, ".rpt") && !(strings.HasPrefix(lower, "script_") && strings.HasSuffix(lower, ".log")) {
				continue
			}
			info, err := entry.Info()
			if err == nil && info.Mode().IsRegular() && info.ModTime().After(latest) {
				latest, path = info.ModTime(), filepath.Join(dir, entry.Name())
			}
		}
	}
	if info, err := os.Stat(output); err == nil && info.Size() > 0 && info.ModTime().After(latest) {
		path = output
	}
	if text, err := tailFile(path); err == nil {
		v.Path, v.Tail = path, text
	}
	return v
}

func tailFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	size := info.Size()
	if size > 60000 {
		if _, err := f.Seek(size-60000, io.SeekStart); err != nil {
			return "", err
		}
	}
	buf, err := io.ReadAll(io.LimitReader(f, 61000))
	if err != nil {
		return "", err
	}
	if size > 60000 {
		if newline := bytes.IndexByte(buf, '\n'); newline != -1 {
			buf = buf[newline+1:]
		}
	}
	return strings.ToValidUTF8(string(buf), "�"), nil
}

func hasFold(names []string, name string) bool {
	for _, item := range names {
		if strings.EqualFold(item, name) {
			return true
		}
	}
	return false
}

func validFolderName(name string) bool {
	return name != "" && name != "." && name != ".." && strings.TrimSpace(name) == name && !strings.HasSuffix(name, ".") && validModName.MatchString(name)
}
