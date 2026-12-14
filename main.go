package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

//go:embed web/*
var assets embed.FS

//go:embed LICENSE
var copyrightNotice string

//go:embed THIRD_PARTY_NOTICES.md
var thirdPartyNotices string

func main() {
	noBrowser := flag.Bool("no-browser", false, "start without opening a browser")
	port := flag.Int("port", 8788, "loopback port (0 selects a free port)")
	repo := flag.String("data-dir", "", "override the directory for manager settings")
	flag.Parse()

	base := *repo
	if base == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			fatal(err)
		}
		base = filepath.Join(config, "DayZ-Inject0r-Manager")
	}

	manager, err := newManager(base)
	if err != nil {
		fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(*port))
	if err != nil && *port == 8788 {
		listener, err = net.Listen("tcp4", "127.0.0.1:0")
	}
	if err != nil {
		fatal(err)
	}
	address := listener.Addr().String()
	url := "http://" + address + "/"
	srv := &http.Server{
		Handler:           newPanel(manager, address, func() { os.Exit(0) }),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Println(url)
	if !*noBrowser {
		if err := openBrowser(url); err != nil {
			_ = os.WriteFile(filepath.Join(base, "launch-error.txt"), []byte(url+"\n"+err.Error()), 0600)
		}
	}
	if err := srv.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		fatal(err)
	}
}

func fatal(err error) {
	log.Print(err)
	showError(err.Error())
	os.Exit(1)
}

func newPanel(m *manager, host string, quit func()) http.Handler {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		panic(err)
	}
	token := hex.EncodeToString(tokenBytes)
	web, _ := fs.Sub(assets, "web")
	mux := http.NewServeMux()

	get := func(pattern string, action func(*http.Request) (any, error)) {
		mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, r *http.Request) {
			payload, err := action(r)
			reply(w, payload, err)
		})
	}
	post := func(pattern string, action func(*http.Request) (any, error)) {
		mux.HandleFunc("POST "+pattern, func(w http.ResponseWriter, r *http.Request) {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Panel-Session")), []byte(token)) != 1 {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			payload, err := action(r)
			reply(w, payload, err)
		})
	}

	get("/api/gear",func(_ *http.Request)(any,error){return m.readGear()})
	post("/api/gear",func(r *http.Request)(any,error){in,err:=decode[gearInput](r);if err!=nil{return nil,err};return nil,m.saveGear(in)})
	post("/api/loot/preview",func(r *http.Request)(any,error){in,err:=decode[bulkInput](r);if err!=nil{return nil,err};return m.bulkLoot(in,false)})
	post("/api/loot/bulk",func(r *http.Request)(any,error){in,err:=decode[bulkInput](r);if err!=nil{return nil,err};return m.bulkLoot(in,true)})
	get("/api/visual", func(_ *http.Request) (any,error) { return m.visualList() })
	get("/api/visual/file", func(r *http.Request) (any,error) { return m.visualRead(r.URL.Query().Get("id")) })
	get("/api/check/config", func(_ *http.Request) (any,error) { return m.checkConfigs() })
	get("/api/check/pbo", func(_ *http.Request) (any,error) { return m.checkPBO() })
	post("/api/visual", func(r *http.Request) (any,error) { input,err:=decode[visualUpdate](r); if err!=nil{return nil,err};return nil,m.visualSave(input) })
	get("/api/session", func(_ *http.Request) (any, error) { return map[string]string{"token": token}, nil })
	get("/api/state", func(_ *http.Request) (any, error) { return m.state(), nil })
	get("/api/settings", func(_ *http.Request) (any, error) { return m.readSettings() })
	get("/api/mods", func(_ *http.Request) (any, error) { return m.listMods() })
	get("/api/patrols", func(_ *http.Request) (any, error) { return m.listPatrols() })
	get("/api/loot", func(r *http.Request) (any, error) { return m.searchLoot(r.URL.Query().Get("q")) })
	get("/api/logs", func(_ *http.Request) (any, error) { return m.logs(), nil })
	get("/api/backups", func(_ *http.Request) (any, error) { return m.listBackups() })

	post("/api/setup", func(r *http.Request) (any, error) {
		input, err := decode[setupInput](r)
		if err != nil {
			return nil, err
		}
		return nil, m.setup(input)
	})
	post("/api/server", func(r *http.Request) (any, error) {
		input, err := decode[actionInput](r)
		if err != nil {
			return nil, err
		}
		return nil, m.serverAction(input.Action)
	})
	post("/api/settings", func(r *http.Request) (any, error) {
		input, err := decode[settingsUpdate](r)
		if err != nil {
			return nil, err
		}
		return nil, m.saveSettings(input)
	})
	post("/api/mods", func(r *http.Request) (any, error) {
		input, err := decode[modInput](r)
		if err != nil {
			return nil, err
		}
		return nil, m.changeMod(input)
	})
	post("/api/loot", func(r *http.Request) (any, error) {
		input, err := decode[lootInput](r)
		if err != nil {
			return nil, err
		}
		return nil, m.saveLoot(input)
	})
	post("/api/patrols", func(r *http.Request) (any, error) {
		input, err := decode[patrolInput](r)
		if err != nil {
			return nil, err
		}
		return nil, m.savePatrol(input)
	})
	post("/api/backups", func(r *http.Request) (any, error) {
		input, err := decode[actionInput](r)
		if err != nil {
			return nil, err
		}
		if input.Action == "create" {
			return nil, m.backupConfigs()
		}
		if input.Action == "restore" {
			return nil, m.restoreBackup(input.ID)
		}
		return nil, errors.New("Неизвестная операция")
	})
	post("/api/quit", func(_ *http.Request) (any, error) {
		if err := m.prepareQuit(); err != nil {
			return nil, err
		}
		if quit != nil {
			time.AfterFunc(250*time.Millisecond, quit)
		}
		return nil, nil
	})
	mux.HandleFunc("GET /legal", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = fmt.Fprint(w, copyrightNotice, "\n", thirdPartyNotices)
	})
	mux.Handle("/", http.FileServer(http.FS(web)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; object-src 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func decode[T any](r *http.Request) (T, error) {
	var input T
	if r.Header.Get("Content-Type") != "application/json" {
		return input, errors.New("Ожидается JSON")
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return input, fmt.Errorf("Не удалось прочитать запрос: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return input, errors.New("Ожидается один JSON-объект")
	}
	return input, nil
}

func reply(w http.ResponseWriter, payload any, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	if payload == nil {
		payload = map[string]bool{"ok": true}
	}
	_ = json.NewEncoder(w).Encode(payload)
}

type actionInput struct {
	Action string `json:"action"`
	ID     string `json:"id"`
}
