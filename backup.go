package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BackupRecord struct {
	ID          string   `json:"id"`
	PackageName string   `json:"packageName"`
	DeviceModel string   `json:"deviceModel"`
	Serial      string   `json:"serial"`
	CreatedAt   string   `json:"createdAt"`
	DirPath     string   `json:"dirPath"`
	APKFiles    []string `json:"apkFiles"`
	TotalBytes  int64    `json:"totalBytes"`
}

func backupsRootDir() string {
	return filepath.Join(exeDir(), "MYM-PC-Backups")
}

func sanitizeDirPart(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "unknown"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}

func parsePMPaths(out string) []string {
	var paths []string
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "package:") {
			p := strings.TrimSpace(strings.TrimPrefix(line, "package:"))
			if p != "" {
				paths = append(paths, p)
			}
		}
	}
	return paths
}

// BackupPackage pulls all APK files (including split APKs) for a package into MYM-PC-Backups.
func (m *ADBManager) BackupPackage(serial, deviceModel, pkg string) (*BackupRecord, error) {
	if err := validatePackageName(pkg); err != nil {
		return nil, err
	}

	pathOut, err := m.Shell(serial, 10*time.Second, "pm", "path", pkg)
	if err != nil {
		return nil, fmt.Errorf("pm path failed: %v (%s)", err, pathOut)
	}
	apkPaths := parsePMPaths(pathOut)
	if len(apkPaths) == 0 {
		return nil, fmt.Errorf("APK ဖိုင်လမ်းကြောင်း ရှာမတွေ့ပါ (%s)", pkg)
	}

	ts := time.Now().Format("20060102-150405")
	id := fmt.Sprintf("%s_%s", sanitizeDirPart(pkg), ts)
	destDir := filepath.Join(backupsRootDir(), id)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create backup directory: %w", err)
	}

	var localFiles []string
	var totalBytes int64

	for i, remotePath := range apkPaths {
		base := filepath.Base(remotePath)
		if base == "" || base == "." || base == "/" {
			base = fmt.Sprintf("apk_%d.apk", i)
		}
		if !strings.HasSuffix(strings.ToLower(base), ".apk") {
			base += ".apk"
		}
		localPath := filepath.Join(destDir, base)
		if _, err := os.Stat(localPath); err == nil {
			localPath = filepath.Join(destDir, fmt.Sprintf("%d_%s", i, base))
		}

		pullOut, pullErr := m.RunDevice(serial, 45*time.Second, "pull", remotePath, localPath)
		if pullErr != nil {
			return nil, fmt.Errorf("adb pull failed for %s: %v (%s)", remotePath, pullErr, pullOut)
		}
		fi, statErr := os.Stat(localPath)
		if statErr == nil {
			totalBytes += fi.Size()
		}
		localFiles = append(localFiles, filepath.Base(localPath))
	}

	rec := &BackupRecord{
		ID:          id,
		PackageName: pkg,
		DeviceModel: deviceModel,
		Serial:      serial,
		CreatedAt:   time.Now().Format("2006-01-02 15:04:05"),
		DirPath:     destDir,
		APKFiles:    localFiles,
		TotalBytes:  totalBytes,
	}

	metaBytes, _ := json.MarshalIndent(rec, "", "  ")
	_ = os.WriteFile(filepath.Join(destDir, "backup_meta.json"), metaBytes, 0o644)
	return rec, nil
}

// ListBackups enumerates all saved APK backups in MYM-PC-Backups sorted newest first.
func ListBackups() ([]BackupRecord, error) {
	root := backupsRootDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []BackupRecord{}, nil
		}
		return nil, err
	}

	list := make([]BackupRecord, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metaPath := filepath.Join(root, entry.Name(), "backup_meta.json")
		data, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		var rec BackupRecord
		if err := json.Unmarshal(data, &rec); err != nil {
			continue
		}
		rec.DirPath = filepath.Join(root, entry.Name())
		list = append(list, rec)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt > list[j].CreatedAt
	})
	return list, nil
}

// RestoreBackup reinstalls a backed-up APK (or split APK set) onto the connected device.
func (m *ADBManager) RestoreBackup(serial, backupID string) (string, error) {
	backupID = filepath.Base(strings.TrimSpace(backupID))
	if backupID == "" || backupID == "." || backupID == ".." {
		return "", errors.New("invalid backup ID")
	}

	dir := filepath.Join(backupsRootDir(), backupID)
	metaBytes, err := os.ReadFile(filepath.Join(dir, "backup_meta.json"))
	if err != nil {
		return "", fmt.Errorf("backup not found: %s", backupID)
	}
	var rec BackupRecord
	if err := json.Unmarshal(metaBytes, &rec); err != nil {
		return "", err
	}
	if len(rec.APKFiles) == 0 {
		return "", errors.New("no APK files inside backup")
	}

	var fullPaths []string
	for _, f := range rec.APKFiles {
		p := filepath.Join(dir, filepath.Base(f))
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("missing APK file: %s", f)
		}
		fullPaths = append(fullPaths, p)
	}

	if len(fullPaths) == 1 {
		return m.RunDevice(serial, 60*time.Second, "install", "-r", fullPaths[0])
	}
	args := append([]string{"install-multiple", "-r"}, fullPaths...)
	return m.RunDevice(serial, 90*time.Second, args...)
}

func DeleteBackup(backupID string) error {
	backupID = filepath.Base(strings.TrimSpace(backupID))
	if backupID == "" || backupID == "." || backupID == ".." {
		return errors.New("invalid backup ID")
	}
	target := filepath.Join(backupsRootDir(), backupID)
	cleanRoot := filepath.Clean(backupsRootDir()) + string(os.PathSeparator)
	if !strings.HasPrefix(filepath.Clean(target), cleanRoot) {
		return errors.New("invalid backup path")
	}
	return os.RemoveAll(target)
}
