//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

func windowsTool(name string, args ...string) *exec.Cmd {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	cmd := exec.Command(filepath.Join(root, "System32", name), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

func openBrowser(url string) error {
	return windowsTool("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}

func serverCommand(exe string, args ...string) *exec.Cmd {
	return exec.Command(exe, args...)
}

func requestStop(process *os.Process) error {
	out, err := windowsTool("taskkill.exe", "/PID", strconv.Itoa(process.Pid)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("Windows не смогла штатно остановить DayZ (PID %d). Закрой окно DayZ или отключись и повтори: %s", process.Pid, strings.TrimSpace(string(out)))
	}
	return nil
}

func replaceFile(from, to string) error {
	oldPath, err := syscall.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	newPath, err := syscall.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")
	ok, _, callErr := proc.Call(uintptr(unsafe.Pointer(oldPath)), uintptr(unsafe.Pointer(newPath)), 0x1|0x8)
	if ok == 0 {
		return callErr
	}
	return nil
}

func platformSteamRoots() []string {
	var roots []string
	out, err := windowsTool("reg.exe", "query", `HKCU\Software\Valve\Steam`, "/v", "SteamPath").Output()
	if err == nil {
		match := regexp.MustCompile(`(?im)^\s*SteamPath\s+REG_\w+\s+([^\r\n]+)`).FindStringSubmatch(string(out))
		if len(match) > 1 {
			roots = append(roots, strings.TrimSpace(match[1]))
		}
	}
	for _, variable := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if dir := os.Getenv(variable); dir != "" {
			roots = append(roots, filepath.Join(dir, "Steam"))
		}
	}
	return roots
}

func showError(message string) {
	ptr, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	title, _ := syscall.UTF16PtrFromString("DayZ Inject0r Manager")
	_, _, _ = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(title)), 0x10)
}

func existedSignal(err error) bool { return errors.Is(err, os.ErrProcessDone) }
