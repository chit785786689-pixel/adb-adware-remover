package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	platformToolsWinURL   = "https://dl.google.com/android/repository/platform-tools-latest-windows.zip"
	platformToolsLinuxURL = "https://dl.google.com/android/repository/platform-tools-latest-linux.zip"
	platformToolsMacURL   = "https://dl.google.com/android/repository/platform-tools-latest-darwin.zip"
)

var (
	validPkgRe       = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	validComponentRe = regexp.MustCompile(`^[a-zA-Z0-9._/$:-]+$`)
)

type DeviceInfo struct {
	Serial         string `json:"serial"`
	State          string `json:"state"` // device, unauthorized, offline, recovery, etc.
	Product        string `json:"product"`
	Model          string `json:"model"`
	Brand          string `json:"brand"`
	AndroidVersion string `json:"androidVersion"`
	SDKVersion     string `json:"sdkVersion"`
	TransportID    string `json:"transportId"`
	IsRooted       bool   `json:"isRooted"`
}

type ADBManager struct {
	mu         sync.RWMutex
	customPath string
	cachedPath string
}

func NewADBManager() *ADBManager {
	m := &ADBManager{}
	m.RefreshPath()
	return m
}

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}

func adbBinaryName() string {
	if runtime.GOOS == "windows" {
		return "adb.exe"
	}
	return "adb"
}

func (m *ADBManager) SetCustomPath(p string) error {
	p = strings.TrimSpace(p)
	if p == "" {
		m.mu.Lock()
		m.customPath = ""
		m.mu.Unlock()
		m.RefreshPath()
		return nil
	}
	info, err := os.Stat(p)
	if err != nil || info.IsDir() {
		return fmt.Errorf("ADB file not found at: %s", p)
	}
	m.mu.Lock()
	m.customPath = p
	m.cachedPath = p
	m.mu.Unlock()
	return nil
}

func (m *ADBManager) RefreshPath() string {
	m.mu.RLock()
	custom := m.customPath
	m.mu.RUnlock()

	if custom != "" {
		if info, err := os.Stat(custom); err == nil && !info.IsDir() {
			m.mu.Lock()
			m.cachedPath = custom
			m.mu.Unlock()
			return custom
		}
	}

	bin := adbBinaryName()
	dir := exeDir()
	cwd, _ := os.Getwd()

	candidates := []string{
		filepath.Join(dir, bin),
		filepath.Join(dir, "platform-tools", bin),
		filepath.Join(cwd, bin),
		filepath.Join(cwd, "platform-tools", bin),
	}

	if runtime.GOOS == "windows" {
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData != "" {
			candidates = append(candidates, filepath.Join(localAppData, "Android", "Sdk", "platform-tools", bin))
		}
		candidates = append(candidates,
			`C:\platform-tools\adb.exe`,
			`C:\adb\adb.exe`,
			`C:\Android\platform-tools\adb.exe`,
			`D:\platform-tools\adb.exe`,
		)
	}

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			m.mu.Lock()
			m.cachedPath = c
			m.mu.Unlock()
			return c
		}
	}

	if found, err := exec.LookPath(bin); err == nil {
		m.mu.Lock()
		m.cachedPath = found
		m.mu.Unlock()
		return found
	}

	m.mu.Lock()
	m.cachedPath = ""
	m.mu.Unlock()
	return ""
}

func (m *ADBManager) Path() string {
	m.mu.RLock()
	p := m.cachedPath
	m.mu.RUnlock()
	if p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return m.RefreshPath()
}

func (m *ADBManager) Run(timeout time.Duration, args ...string) (string, error) {
	adbPath := m.Path()
	if adbPath == "" {
		return "", errors.New("ADB (adb.exe) ရှာမတွေ့ပါ — Auto-Download ခလုတ်နှိပ်၍ ဒေါင်းလုဒ်ဆွဲပါ")
	}

	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, adbPath, args...)
	hideCmdWindow(cmd)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	output := strings.TrimSpace(out.String())
	if ctx.Err() == context.DeadlineExceeded {
		return output, fmt.Errorf("ADB command timed out after %s", timeout)
	}
	return output, err
}

func (m *ADBManager) RunDevice(serial string, timeout time.Duration, args ...string) (string, error) {
	fullArgs := make([]string, 0, len(args)+2)
	if serial != "" {
		fullArgs = append(fullArgs, "-s", serial)
	}
	fullArgs = append(fullArgs, args...)
	return m.Run(timeout, fullArgs...)
}

func (m *ADBManager) Shell(serial string, timeout time.Duration, shellArgs ...string) (string, error) {
	args := make([]string, 0, len(shellArgs)+1)
	args = append(args, "shell")
	args = append(args, shellArgs...)
	return m.RunDevice(serial, timeout, args...)
}

func (m *ADBManager) Version() string {
	out, err := m.Run(5*time.Second, "version")
	if err != nil {
		return ""
	}
	lines := strings.Split(out, "\n")
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0])
	}
	return out
}

func (m *ADBManager) RestartServer() (string, error) {
	_, _ = m.Run(8*time.Second, "kill-server")
	time.Sleep(400 * time.Millisecond)
	return m.Run(12*time.Second, "start-server")
}

func (m *ADBManager) CheckRoot(serial string) bool {
	out, err := m.Shell(serial, 4*time.Second, "su", "-c", "id")
	if err == nil && strings.Contains(out, "uid=0") {
		return true
	}
	out2, err2 := m.Shell(serial, 4*time.Second, "su", "0", "id")
	if err2 == nil && strings.Contains(out2, "uid=0") {
		return true
	}
	return false
}

func (m *ADBManager) RunRootShell(serial string, timeout time.Duration, rootCmd string) (string, error) {
	out, err := m.Shell(serial, timeout, "su", "-c", rootCmd)
	if err == nil {
		return out, nil
	}
	// Fallback for Android versions / su binaries using `su 0 sh -c`
	out2, err2 := m.Shell(serial, timeout, "su", "0", "sh", "-c", rootCmd)
	if err2 == nil {
		return out2, nil
	}
	return out, err
}

func (m *ADBManager) ListDevices() ([]DeviceInfo, error) {
	out, err := m.Run(10*time.Second, "devices", "-l")
	if err != nil {
		return nil, fmt.Errorf("%v: %s", err, out)
	}
	devices := parseADBDevicesOutput(out)
	for i := range devices {
		if devices[i].State == "device" {
			brand, _ := m.Shell(devices[i].Serial, 5*time.Second, "getprop", "ro.product.brand")
			model, _ := m.Shell(devices[i].Serial, 5*time.Second, "getprop", "ro.product.model")
			ver, _ := m.Shell(devices[i].Serial, 5*time.Second, "getprop", "ro.build.version.release")
			sdk, _ := m.Shell(devices[i].Serial, 5*time.Second, "getprop", "ro.build.version.sdk")
			if b := strings.TrimSpace(brand); b != "" {
				devices[i].Brand = b
			}
			if mo := strings.TrimSpace(model); mo != "" {
				devices[i].Model = mo
			}
			devices[i].AndroidVersion = strings.TrimSpace(ver)
			devices[i].SDKVersion = strings.TrimSpace(sdk)
			devices[i].IsRooted = m.CheckRoot(devices[i].Serial)
		}
	}
	return devices, nil
}

func parseADBDevicesOutput(out string) []DeviceInfo {
	var devices []DeviceInfo
	lines := strings.Split(out, "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		dev := DeviceInfo{
			Serial: fields[0],
			State:  fields[1],
		}
		for _, f := range fields[2:] {
			kv := strings.SplitN(f, ":", 2)
			if len(kv) != 2 {
				continue
			}
			switch kv[0] {
			case "product":
				dev.Product = kv[1]
			case "model":
				dev.Model = strings.ReplaceAll(kv[1], "_", " ")
			case "transport_id":
				dev.TransportID = kv[1]
			}
		}
		devices = append(devices, dev)
	}
	return devices
}

// DownloadPlatformTools downloads Google's official Android Platform-Tools into <exeDir>/platform-tools.
func (m *ADBManager) DownloadPlatformTools() (string, error) {
	url := platformToolsWinURL
	switch runtime.GOOS {
	case "linux":
		url = platformToolsLinuxURL
	case "darwin":
		url = platformToolsMacURL
	}

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with HTTP %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", "platform-tools-*.zip")
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("saving zip failed: %w", err)
	}
	tmpFile.Close()

	destBase := exeDir()
	zr, err := zip.OpenReader(tmpPath)
	if err != nil {
		return "", fmt.Errorf("invalid zip archive: %w", err)
	}
	defer zr.Close()

	cleanBase := filepath.Clean(destBase) + string(os.PathSeparator)

	for _, f := range zr.File {
		// Only extract essential ADB files inside platform-tools/ to keep folder clean and fast
		rel := filepath.Clean(f.Name)
		if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			continue
		}
		targetPath := filepath.Join(destBase, rel)
		if !strings.HasPrefix(filepath.Clean(targetPath)+string(os.PathSeparator), cleanBase) &&
			filepath.Clean(targetPath) != filepath.Clean(destBase) {
			continue
		}

		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(targetPath, 0o755)
			continue
		}

		baseName := strings.ToLower(filepath.Base(rel))
		if baseName != "adb.exe" && baseName != "adb" &&
			baseName != "fastboot.exe" && baseName != "fastboot" &&
			baseName != "adbwinapi.dll" && baseName != "adbwinusbapi.dll" &&
			baseName != "libwinpthread-1.dll" && baseName != "notice.txt" {
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return "", err
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		mode := f.Mode()
		if runtime.GOOS != "windows" && (baseName == "adb" || baseName == "fastboot") {
			mode = 0o755
		}
		outF, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			rc.Close()
			return "", err
		}
		_, copyErr := io.Copy(outF, rc)
		outF.Close()
		rc.Close()
		if copyErr != nil {
			return "", copyErr
		}
	}

	found := m.RefreshPath()
	if found == "" {
		return "", errors.New("extracted platform-tools but could not locate adb binary")
	}
	return found, nil
}

func validatePackageName(pkg string) error {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" || len(pkg) > 256 || !validPkgRe.MatchString(pkg) {
		return fmt.Errorf("invalid package name: %q", pkg)
	}
	return nil
}

func validateComponentName(comp string) error {
	comp = strings.TrimSpace(comp)
	if comp == "" || len(comp) > 512 || !validComponentRe.MatchString(comp) {
		return fmt.Errorf("invalid component name: %q", comp)
	}
	return nil
}
