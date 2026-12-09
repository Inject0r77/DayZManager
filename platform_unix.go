//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func openBrowser(url string) error                       { return exec.Command("xdg-open", url).Start() }
func serverCommand(exe string, args ...string) *exec.Cmd { return exec.Command(exe, args...) }
func requestStop(process *os.Process) error              { return process.Signal(syscall.SIGTERM) }
func replaceFile(from, to string) error                  { return os.Rename(from, to) }
func platformSteamRoots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{filepath.Join(home, ".local/share/Steam"), filepath.Join(home, ".steam/steam")}
}
func showError(_ string)           {}
func existedSignal(err error) bool { return errors.Is(err, os.ErrProcessDone) }
