package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type BackupRecord struct {
	ID          string   `json:"id"`
	PackageName string   `json:"packageName"`
	AppLabel    string   `json:"appLabel,omitempty"`
	DeviceModel string   `json:"deviceModel"`
	Serial      string   `json:"serial"`
	CreatedAt   string   `json:"createdAt"`
	DirPath     string   `json:"dirPath"`
	APKFiles    []string `json:"apkFiles"`
	TotalBytes  int64    `json:"totalBytes"`
	HasData     bool     `json:"hasData"`
	DataBytes   int64    `json:"dataBytes"`
	DataNote    string   `json:"dataNote,omitempty"`
	HasIcon     bool     `json:"hasIcon"`
	IconFile    string   `json:"iconFile,omitempty"`
}

var uidPairRe = regexp.MustCompile(`^([0-9]+):([0-9]+)$`)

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

// BackupPackage pulls all APK files (including split APKs) into MYM-PC-Backups.
// When includeData is true and the device has Root (su), it also backs up /data/user/0/<pkg> (account login & app data).
func (m *ADBManager) BackupPackage(serial, deviceModel, pkg string, includeData bool) (*BackupRecord, error) {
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
	var baseLocalPath string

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
		if fi, statErr := os.Stat(localPath); statErr == nil {
			totalBytes += fi.Size()
		}
		if baseLocalPath == "" || strings.EqualFold(filepath.Base(localPath), "base.apk") {
			baseLocalPath = localPath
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

	// Extract real APK icon & app label right from the backed-up APK
	if baseLocalPath != "" {
		if meta, err := ExtractAPKMetaFromFile(baseLocalPath); err == nil && meta != nil {
			rec.AppLabel = meta.Label
			if len(meta.IconData) > 0 {
				ext := ".png"
				if meta.ContentType == "image/webp" {
					ext = ".webp"
				} else if meta.ContentType == "image/jpeg" {
					ext = ".jpg"
				}
				iconFile := "icon" + ext
				if os.WriteFile(filepath.Join(destDir, iconFile), meta.IconData, 0o644) == nil {
					rec.HasIcon = true
					rec.IconFile = iconFile
				}
			}
		}
	}

	// Optional Root Full Account Data backup (/data/user/0/<pkg> or /data/data/<pkg>)
	if includeData {
		if !m.CheckRoot(serial) {
			rec.DataNote = "Non-Root ဖုန်းဖြစ်သဖြင့် APK ဖိုင်သီးသန့်သာ သိမ်းနိုင်သည် (Account Data အတွက် Root လိုသည်)"
		} else {
			dataBytes, dataErr := m.backupRootAppData(serial, pkg, destDir)
			if dataErr != nil {
				rec.DataNote = "Root Data Backup Warning: " + dataErr.Error()
			} else {
				rec.HasData = true
				rec.DataBytes = dataBytes
				rec.TotalBytes += dataBytes
				rec.DataNote = "Root Account & App Data (/data/user/0/" + pkg + ") အပြည့်အစုံ ပါဝင်သည်"
			}
		}
	}

	metaBytes, _ := json.MarshalIndent(rec, "", "  ")
	_ = os.WriteFile(filepath.Join(destDir, "backup_meta.json"), metaBytes, 0o644)
	return rec, nil
}

func (m *ADBManager) backupRootAppData(serial, pkg, destDir string) (int64, error) {
	remoteTar := fmt.Sprintf("/data/local/tmp/mympc_data_%s.tar.gz", sanitizeDirPart(pkg))
	defer func() {
		_, _ = m.RunRootShell(serial, 8*time.Second, fmt.Sprintf("rm -f %s", remoteTar))
	}()

	// Pick /data/user/0 if it exists, otherwise fallback to /data/data
	tarCmd := fmt.Sprintf(
		`DATA_ROOT=/data/user/0; [ -d "$DATA_ROOT/%s" ] || DATA_ROOT=/data/data; [ -d "$DATA_ROOT/%s" ] && tar -czf %s -C "$DATA_ROOT" --exclude="%s/cache" --exclude="%s/code_cache" --exclude="%s/no_backup" "%s" && chmod 644 %s`,
		pkg, pkg, remoteTar, pkg, pkg, pkg, pkg, remoteTar,
	)
	out, err := m.RunRootShell(serial, 90*time.Second, tarCmd)
	if err != nil {
		return 0, fmt.Errorf("root tar failed: %v (%s)", err, out)
	}

	localTar := filepath.Join(destDir, "data.tar.gz")
	pullOut, pullErr := m.RunDevice(serial, 90*time.Second, "pull", remoteTar, localTar)
	if pullErr != nil {
		return 0, fmt.Errorf("pull data.tar.gz failed: %v (%s)", pullErr, pullOut)
	}

	fi, statErr := os.Stat(localTar)
	if statErr != nil || fi.Size() == 0 {
		return 0, errors.New("empty data archive")
	}
	return fi.Size(), nil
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

// GetBackupIcon reads the cached icon image from a backup folder (or extracts it on-the-fly from the backup APK).
func GetBackupIcon(backupID string) ([]byte, string, error) {
	backupID = filepath.Base(strings.TrimSpace(backupID))
	if backupID == "" || backupID == "." || backupID == ".." {
		return nil, "", errors.New("invalid backup ID")
	}
	dir := filepath.Join(backupsRootDir(), backupID)
	metaBytes, err := os.ReadFile(filepath.Join(dir, "backup_meta.json"))
	if err != nil {
		return nil, "", err
	}
	var rec BackupRecord
	if err := json.Unmarshal(metaBytes, &rec); err != nil {
		return nil, "", err
	}
	if rec.HasIcon && rec.IconFile != "" {
		p := filepath.Join(dir, filepath.Base(rec.IconFile))
		if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
			return data, detectImageContentType(p, data), nil
		}
	}
	// Fallback: extract from stored APK
	for _, f := range rec.APKFiles {
		if meta, err := ExtractAPKMetaFromFile(filepath.Join(dir, filepath.Base(f))); err == nil && len(meta.IconData) > 0 {
			return meta.IconData, meta.ContentType, nil
		}
	}
	return nil, "", errors.New("no icon found")
}

// RestoreBackup reinstalls a backed-up APK (or split APK set) and optionally restores Root Account Data.
func (m *ADBManager) RestoreBackup(serial, backupID string, restoreData bool) (string, error) {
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

	var installOut string
	var installErr error
	if len(fullPaths) == 1 {
		installOut, installErr = m.RunDevice(serial, 60*time.Second, "install", "-r", fullPaths[0])
	} else {
		args := append([]string{"install-multiple", "-r"}, fullPaths...)
		installOut, installErr = m.RunDevice(serial, 90*time.Second, args...)
	}
	if installErr != nil {
		return installOut, fmt.Errorf("APK install failed: %v (%s)", installErr, installOut)
	}

	if restoreData && rec.HasData {
		if !m.CheckRoot(serial) {
			return installOut, errors.New("APK သွင်းပြီးသော်လည်း Account Data ပြန်ထည့်ရန် ဖုန်းတွင် Root (su) လိုအပ်ပါသည်")
		}
		dataOut, dataErr := m.restoreRootAppData(serial, rec.PackageName, filepath.Join(dir, "data.tar.gz"))
		if dataErr != nil {
			return strings.TrimSpace(installOut + "\n" + dataOut), dataErr
		}
		return strings.TrimSpace(installOut + "\n" + dataOut), nil
	}

	return installOut, nil
}

func (m *ADBManager) restoreRootAppData(serial, pkg, localTar string) (string, error) {
	if err := validatePackageName(pkg); err != nil {
		return "", err
	}
	if _, err := os.Stat(localTar); err != nil {
		return "", errors.New("data.tar.gz ဖိုင် မတွေ့ပါ")
	}

	remoteTar := fmt.Sprintf("/data/local/tmp/mympc_restore_%s.tar.gz", sanitizeDirPart(pkg))
	defer func() {
		_, _ = m.RunRootShell(serial, 8*time.Second, fmt.Sprintf("rm -f %s", remoteTar))
	}()

	pushOut, pushErr := m.RunDevice(serial, 90*time.Second, "push", localTar, remoteTar)
	if pushErr != nil {
		return pushOut, fmt.Errorf("push data.tar.gz failed: %v (%s)", pushErr, pushOut)
	}

	_, _ = m.Shell(serial, 8*time.Second, "am", "force-stop", pkg)

	// Extract tar, restore exact app UID:GID ownership, and repair SELinux contexts so the app launches cleanly
	restoreScript := fmt.Sprintf(
		`DATA_ROOT=/data/user/0; [ -d "$DATA_ROOT/%s" ] || DATA_ROOT=/data/data; `+
			`UID_GID=$(stat -c %%u:%%g "$DATA_ROOT/%s" 2>/dev/null); `+
			`tar -xzf %s -C "$DATA_ROOT" && `+
			`if [ -n "$UID_GID" ]; then chown -R "$UID_GID" "$DATA_ROOT/%s"; fi; `+
			`restorecon -R "$DATA_ROOT/%s" 2>/dev/null || true; `+
			`echo "RESTORE_DATA_OK:$UID_GID"`,
		pkg, pkg, remoteTar, pkg, pkg,
	)
	out, err := m.RunRootShell(serial, 90*time.Second, restoreScript)
	if err != nil || !strings.Contains(out, "RESTORE_DATA_OK") {
		return out, fmt.Errorf("root data restore failed: %v (%s)", err, out)
	}
	_, _ = m.Shell(serial, 5*time.Second, "am", "force-stop", pkg)
	return "Account & App Data restored (" + strings.TrimSpace(out) + ")", nil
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
