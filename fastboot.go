package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type FastbootDevice struct {
	Serial string `json:"serial"`
	Mode   string `json:"mode"`
}

type FastbootVars struct {
	Product     string            `json:"product"`
	Variant     string            `json:"variant"`
	Bootloader  string            `json:"bootloader"`
	CurrentSlot string            `json:"currentSlot"`
	Unlocked    string            `json:"unlocked"`
	Secure      string            `json:"secure"`
	SerialNo    string            `json:"serialNo"`
	RawOutput   string            `json:"rawOutput"`
	Vars        map[string]string `json:"vars"`
}

func fastbootBinaryName() string {
	if runtime.GOOS == "windows" {
		return "fastboot.exe"
	}
	return "fastboot"
}

// FastbootPath locates fastboot binary next to adb, in exeDir/platform-tools, or in PATH.
func (m *ADBManager) FastbootPath() string {
	bin := fastbootBinaryName()
	adbP := m.Path()
	candidates := []string{}
	if adbP != "" {
		candidates = append(candidates, filepath.Join(filepath.Dir(adbP), bin))
	}
	dir := exeDir()
	cwd, _ := os.Getwd()
	candidates = append(candidates,
		filepath.Join(dir, bin),
		filepath.Join(dir, "platform-tools", bin),
		filepath.Join(cwd, bin),
		filepath.Join(cwd, "platform-tools", bin),
	)
	if runtime.GOOS == "windows" {
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData != "" {
			candidates = append(candidates, filepath.Join(localAppData, "Android", "Sdk", "platform-tools", bin))
		}
		candidates = append(candidates,
			`C:\platform-tools\fastboot.exe`,
			`C:\adb\fastboot.exe`,
			`C:\Android\platform-tools\fastboot.exe`,
		)
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	if found, err := exec.LookPath(bin); err == nil {
		return found
	}
	return ""
}

func (m *ADBManager) RunFastboot(timeout time.Duration, args ...string) (string, error) {
	fbPath := m.FastbootPath()
	if fbPath == "" {
		return "", errors.New("Fastboot (fastboot.exe) ရှာမတွေ့ပါ — Google ADB/Fastboot Auto-Download ပြန်ဆွဲပါ")
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, fbPath, args...)
	hideCmdWindow(cmd)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	output := strings.TrimSpace(out.String())
	if ctx.Err() == context.DeadlineExceeded {
		return output, fmt.Errorf("fastboot command timed out after %s", timeout)
	}
	return output, err
}

func (m *ADBManager) RunFastbootDevice(serial string, timeout time.Duration, args ...string) (string, error) {
	full := make([]string, 0, len(args)+2)
	if strings.TrimSpace(serial) != "" {
		full = append(full, "-s", strings.TrimSpace(serial))
	}
	full = append(full, args...)
	return m.RunFastboot(timeout, full...)
}

func parseFastbootDevices(out string) []FastbootDevice {
	devs := make([]FastbootDevice, 0)
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			devs = append(devs, FastbootDevice{
				Serial: fields[0],
				Mode:   fields[1],
			})
		}
	}
	return devs
}

func (m *ADBManager) ListFastbootDevices() ([]FastbootDevice, string, error) {
	out, err := m.RunFastboot(8*time.Second, "devices")
	if err != nil {
		return nil, out, err
	}
	return parseFastbootDevices(out), out, nil
}

func parseFastbootGetVarAll(out string) *FastbootVars {
	vars := make(map[string]string)
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		line = strings.TrimPrefix(line, "(bootloader)")
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "all:") || strings.HasPrefix(line, "Finished.") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		if k != "" {
			vars[k] = v
		}
	}
	return &FastbootVars{
		Product:     vars["product"],
		Variant:     vars["variant"],
		Bootloader:  vars["version-bootloader"],
		CurrentSlot: vars["current-slot"],
		Unlocked:    vars["unlocked"],
		Secure:      vars["secure"],
		SerialNo:    vars["serialno"],
		RawOutput:   out,
		Vars:        vars,
	}
}

func (m *ADBManager) GetFastbootVars(serial string) (*FastbootVars, error) {
	out, err := m.RunFastbootDevice(serial, 15*time.Second, "getvar", "all")
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, err
	}
	return parseFastbootGetVarAll(out), nil
}
