package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Server struct {
	adb      *ADBManager
	icons    *IconCache
	shutdown func()
}

type apiError struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{OK: false, Error: msg})
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/adb/download", s.handleADBDownload)
	mux.HandleFunc("/api/adb/path", s.handleADBPath)
	mux.HandleFunc("/api/adb/restart", s.handleADBRestart)
	mux.HandleFunc("/api/adb/control", s.handleADBControl)
	mux.HandleFunc("/api/devices", s.handleDevices)
	mux.HandleFunc("/api/device/info", s.handleDeviceInfo)
	mux.HandleFunc("/api/scan", s.handleScan)
	mux.HandleFunc("/api/live-ad", s.handleLiveAd)
	mux.HandleFunc("/api/package/inspect", s.handleInspectPackage)
	mux.HandleFunc("/api/package/icon", s.handlePackageIcon)
	mux.HandleFunc("/api/package/action", s.handlePackageAction)
	mux.HandleFunc("/api/apk/install", s.handleAPKInstall)
	mux.HandleFunc("/api/backup/create", s.handleBackupCreate)
	mux.HandleFunc("/api/backup/icon", s.handleBackupIcon)
	mux.HandleFunc("/api/backups", s.handleBackupsList)
	mux.HandleFunc("/api/backup/restore", s.handleBackupRestore)
	mux.HandleFunc("/api/backup/delete", s.handleBackupDelete)
	mux.HandleFunc("/api/wireless/pair", s.handleWirelessPair)
	mux.HandleFunc("/api/wireless/connect", s.handleWirelessConnect)
	mux.HandleFunc("/api/wireless/disconnect", s.handleWirelessDisconnect)
	mux.HandleFunc("/api/wireless/enable-usb", s.handleWirelessEnableUSB)
	mux.HandleFunc("/api/fastboot/devices", s.handleFastbootDevices)
	mux.HandleFunc("/api/fastboot/getvar", s.handleFastbootGetVar)
	mux.HandleFunc("/api/fastboot/control", s.handleFastbootControl)
	mux.HandleFunc("/api/fastboot/run", s.handleFastbootRun)
	mux.HandleFunc("/api/samsung/ports", s.handleSamsungPorts)
	mux.HandleFunc("/api/samsung/download-mode", s.handleSamsungDownloadMode)
	mux.HandleFunc("/api/shortcut", s.handleShortcut)
	mux.HandleFunc("/api/shell", s.handleShell)
	mux.HandleFunc("/api/shutdown", s.handleShutdown)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	adbPath := s.adb.RefreshPath()
	fbPath := s.adb.FastbootPath()
	ver := ""
	if adbPath != "" {
		ver = s.adb.Version()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"shopName":      "MYM-PC",
		"adbFound":      adbPath != "",
		"adbPath":       adbPath,
		"adbVersion":    ver,
		"fastbootFound": fbPath != "",
		"fastbootPath":  fbPath,
		"os":            runtime.GOOS,
		"arch":          runtime.GOARCH,
		"appDir":        exeDir(),
		"backupDir":     backupsRootDir(),
		"appVersion":    appVersion,
	})
}

func (s *Server) handleADBDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	path, err := s.adb.DownloadPlatformTools()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"adbPath":    path,
		"adbVersion": s.adb.Version(),
		"message":    "Google Android Platform-Tools (ADB) ဒေါင်းလုဒ်ဆွဲပြီးပါပြီ။",
	})
}

func (s *Server) handleADBPath(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := s.adb.SetCustomPath(req.Path); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"adbPath":    s.adb.Path(),
		"adbVersion": s.adb.Version(),
	})
}

func (s *Server) handleADBRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	out, err := s.adb.RestartServer()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, fmt.Sprintf("%v %s", err, out))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"output": out,
	})
}

func (s *Server) handleDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := s.adb.ListDevices()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if devices == nil {
		devices = []DeviceInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"devices": devices,
	})
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	serial := strings.TrimSpace(r.URL.Query().Get("serial"))
	includeSystem := r.URL.Query().Get("includeSystem") == "true"

	res, err := s.adb.ScanDevice(serial, includeSystem)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"scan": res,
	})
}

func (s *Server) handleLiveAd(w http.ResponseWriter, r *http.Request) {
	serial := strings.TrimSpace(r.URL.Query().Get("serial"))
	info := s.adb.DetectLiveAd(serial)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"liveAd": info,
	})
}

func (s *Server) handleInspectPackage(w http.ResponseWriter, r *http.Request) {
	serial := strings.TrimSpace(r.URL.Query().Get("serial"))
	pkg := strings.TrimSpace(r.URL.Query().Get("package"))
	details, err := s.adb.InspectPackage(serial, pkg)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"details": details,
	})
}

type ActionStepLog struct {
	Command string `json:"command"`
	Output  string `json:"output"`
	Success bool   `json:"success"`
}

type PackageActionOutcome struct {
	PackageName string          `json:"packageName"`
	Success     bool            `json:"success"`
	Summary     string          `json:"summary"`
	BackupID    string          `json:"backupId,omitempty"`
	Steps       []ActionStepLog `json:"steps"`
}

func (s *Server) handlePackageAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Serial       string   `json:"serial"`
		DeviceModel  string   `json:"deviceModel"`
		Action       string   `json:"action"`
		Packages     []string `json:"packages"`
		BackupBefore bool     `json:"backupBefore"`
		IncludeData  bool     `json:"includeData"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if len(req.Packages) == 0 {
		writeErr(w, http.StatusBadRequest, "package name required")
		return
	}

	outcomes := make([]PackageActionOutcome, 0, len(req.Packages))
	for _, rawPkg := range req.Packages {
		pkg := strings.TrimSpace(rawPkg)
		if err := validatePackageName(pkg); err != nil {
			outcomes = append(outcomes, PackageActionOutcome{
				PackageName: pkg,
				Success:     false,
				Summary:     err.Error(),
			})
			continue
		}

		var backupID string
		var backupStep *ActionStepLog
		if req.BackupBefore && (req.Action == "nuke" || req.Action == "uninstall" || req.Action == "uninstall_user0") {
			rec, bErr := s.adb.BackupPackage(req.Serial, req.DeviceModel, pkg, req.IncludeData)
			if bErr != nil {
				backupStep = &ActionStepLog{
					Command: "backup apk " + pkg,
					Output:  "Backup warning: " + bErr.Error(),
					Success: false,
				}
			} else {
				backupID = rec.ID
				dataTag := ""
				if rec.HasData {
					dataTag = " + Root Account Data"
				}
				backupStep = &ActionStepLog{
					Command: "backup apk " + pkg,
					Output:  fmt.Sprintf("Saved %d APK(s)%s -> %s", len(rec.APKFiles), dataTag, rec.DirPath),
					Success: true,
				}
			}
		}

		outcome := s.executePackageAction(req.Serial, req.Action, pkg)
		outcome.BackupID = backupID
		if backupStep != nil {
			outcome.Steps = append([]ActionStepLog{*backupStep}, outcome.Steps...)
		}
		outcomes = append(outcomes, outcome)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"action":   req.Action,
		"outcomes": outcomes,
	})
}

func (s *Server) executePackageAction(serial, action, pkg string) PackageActionOutcome {
	out := PackageActionOutcome{PackageName: pkg}

	runStep := func(shellArgs ...string) (string, bool) {
		res, err := s.adb.Shell(serial, 15*time.Second, shellArgs...)
		ok := err == nil && !strings.Contains(strings.ToLower(res), "failure") && !strings.Contains(strings.ToLower(res), "exception")
		out.Steps = append(out.Steps, ActionStepLog{
			Command: "adb shell " + strings.Join(shellArgs, " "),
			Output:  res,
			Success: ok,
		})
		return res, ok
	}

	stripAccessibilityForPkg := func() {
		rawAcc, err := s.adb.Shell(serial, 5*time.Second, "settings", "get", "secure", "enabled_accessibility_services")
		if err != nil {
			return
		}
		services := parseAccessibilityServices(rawAcc)
		var kept []string
		removed := false
		for _, svc := range services {
			if strings.HasPrefix(svc, pkg+"/") {
				removed = true
				continue
			}
			kept = append(kept, svc)
		}
		if removed {
			newVal := strings.Join(kept, ":")
			runStep("settings", "put", "secure", "enabled_accessibility_services", newVal)
		}
	}

	removeAdminsForPkg := func() {
		adminOut, err := s.adb.Shell(serial, 8*time.Second, "dumpsys", "device_policy")
		if err != nil {
			return
		}
		for _, comp := range parseDeviceAdmins(adminOut) {
			if strings.HasPrefix(comp, pkg+"/") {
				runStep("dpm", "remove-active-admin", comp)
			}
		}
	}

	switch action {
	case "nuke":
		// Complete Adware Neutralization & Uninstall sequence
		runStep("appops", "set", pkg, "SYSTEM_ALERT_WINDOW", "deny")
		stripAccessibilityForPkg()
		removeAdminsForPkg()
		runStep("am", "force-stop", pkg)
		runStep("pm", "clear", pkg)

		res, ok := runStep("pm", "uninstall", pkg)
		if ok || strings.Contains(res, "Success") {
			out.Success = true
			out.Summary = "အပြီးသတ် ဖျက်ပြီးပါပြီ (Uninstalled)"
			return out
		}
		// Fallback for pre-installed / stubborn adware
		res2, ok2 := runStep("pm", "uninstall", "--user", "0", pkg)
		if ok2 || strings.Contains(res2, "Success") {
			out.Success = true
			out.Summary = "User 0 မှ အပြီးသတ် ဖျက်ပြီးပါပြီ (Uninstall --user 0)"
			return out
		}
		// Final fallback: freeze/disable
		res3, ok3 := runStep("pm", "disable-user", "--user", "0", pkg)
		if ok3 || strings.Contains(strings.ToLower(res3), "disabled") {
			out.Success = true
			out.Summary = "Uninstall မရသဖြင့် အပြီးသတ် Disable (ပိတ်) ထားလိုက်ပါပြီ"
			return out
		}
		out.Success = false
		out.Summary = "ဖျက်မရပါ — Device Admin သို့မဟုတ် System Protection ရှိနေနိုင်သည်"
		return out

	case "uninstall":
		res, ok := runStep("pm", "uninstall", pkg)
		if ok || strings.Contains(res, "Success") {
			out.Success = true
			out.Summary = "Uninstall အောင်မြင်ပါသည်"
			return out
		}
		res2, ok2 := runStep("pm", "uninstall", "--user", "0", pkg)
		if ok2 || strings.Contains(res2, "Success") {
			out.Success = true
			out.Summary = "Uninstall (--user 0) အောင်မြင်ပါသည်"
			return out
		}
		out.Success = false
		out.Summary = "Uninstall မအောင်မြင်ပါ (" + res2 + ")"
		return out

	case "uninstall_user0":
		res, ok := runStep("pm", "uninstall", "--user", "0", pkg)
		out.Success = ok || strings.Contains(res, "Success")
		if out.Success {
			out.Summary = "User 0 မှ ဖျက်ပြီးပါပြီ"
		} else {
			out.Summary = "မအောင်မြင်ပါ (" + res + ")"
		}
		return out

	case "force_stop":
		res, ok := runStep("am", "force-stop", pkg)
		out.Success = ok
		if ok {
			out.Summary = "App ကို ချက်ချင်း ရပ်တန့်လိုက်ပါပြီ"
		} else {
			out.Summary = "ရပ်တန့်မရပါ (" + res + ")"
		}
		return out

	case "disable":
		runStep("am", "force-stop", pkg)
		res, ok := runStep("pm", "disable-user", "--user", "0", pkg)
		out.Success = ok || strings.Contains(strings.ToLower(res), "disabled")
		if out.Success {
			out.Summary = "App ကို ပိတ်ထားလိုက်ပါပြီ (Disabled)"
		} else {
			out.Summary = "Disable မရပါ (" + res + ")"
		}
		return out

	case "enable":
		res, ok := runStep("pm", "enable", pkg)
		if !ok {
			res, ok = runStep("cmd", "package", "install-existing", pkg)
		}
		out.Success = ok || strings.Contains(strings.ToLower(res), "enabled") || strings.Contains(strings.ToLower(res), "installed")
		if out.Success {
			out.Summary = "App ကို ပြန်ဖွင့်ပြီးပါပြီ"
		} else {
			out.Summary = "ပြန်ဖွင့်မရပါ (" + res + ")"
		}
		return out

	case "clear_data":
		res, ok := runStep("pm", "clear", pkg)
		out.Success = ok || strings.Contains(res, "Success")
		if out.Success {
			out.Summary = "App Data & Cache ရှင်းပြီးပါပြီ"
		} else {
			out.Summary = "Clear Data မရပါ (" + res + ")"
		}
		return out

	case "deny_overlay":
		res, ok := runStep("appops", "set", pkg, "SYSTEM_ALERT_WINDOW", "deny")
		runStep("am", "force-stop", pkg)
		out.Success = ok
		if ok {
			out.Summary = "Popup ကြော်ငြာတင်ခွင့် (Overlay) ပိတ်ပြီးပါပြီ"
		} else {
			out.Summary = "Overlay ပိတ်မရပါ (" + res + ")"
		}
		return out

	default:
		out.Success = false
		out.Summary = "Unknown action: " + action
		return out
	}
}

func (s *Server) handleShortcut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Serial    string `json:"serial"`
		Shortcut  string `json:"shortcut"`
		Component string `json:"component"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	var out string
	var err error
	var msg string

	switch req.Shortcut {
	case "open_settings":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.settings.SETTINGS")
		msg = "ဖုန်း Settings ကို တိုက်ရိုက်ဖွင့်ခိုင်းပြီးပါပြီ"
	case "open_apps":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.settings.MANAGE_ALL_APPLICATIONS_SETTINGS")
		msg = "Installed Apps စာရင်းကို ဖွင့်ခိုင်းပြီးပါပြီ"
	case "open_overlay_settings":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.settings.action.MANAGE_OVERLAY_PERMISSION")
		msg = "Display Over Other Apps (Overlay) Settings ဖွင့်ခိုင်းပြီးပါပြီ"
	case "open_accessibility":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.settings.ACCESSIBILITY_SETTINGS")
		msg = "Accessibility Settings ဖွင့်ခိုင်းပြီးပါပြီ"
	case "clear_accessibility":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "settings", "put", "secure", "enabled_accessibility_services", "")
		_, _ = s.adb.Shell(req.Serial, 5*time.Second, "settings", "put", "secure", "accessibility_enabled", "0")
		msg = "Accessibility Service အားလုံးကို ပိတ်ပြီးပါပြီ (Settings ပိတ်ဆို့မှု ပြေလည်နိုင်သည်)"
	case "remove_accessibility":
		if err := validateComponentName(req.Component); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		rawAcc, getErr := s.adb.Shell(req.Serial, 6*time.Second, "settings", "get", "secure", "enabled_accessibility_services")
		if getErr != nil {
			writeErr(w, http.StatusInternalServerError, getErr.Error())
			return
		}
		var kept []string
		for _, svc := range parseAccessibilityServices(rawAcc) {
			if svc != req.Component {
				kept = append(kept, svc)
			}
		}
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "settings", "put", "secure", "enabled_accessibility_services", strings.Join(kept, ":"))
		msg = "Accessibility Service ဖြုတ်ပြီးပါပြီ: " + req.Component
	case "remove_admin":
		if err := validateComponentName(req.Component); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		out, err = s.adb.Shell(req.Serial, 10*time.Second, "dpm", "remove-active-admin", req.Component)
		msg = "Device Admin ဖြုတ်ရန် Command ပို့ပြီးပါပြီ"
	case "safe_mode":
		out1, _ := s.adb.Shell(req.Serial, 8*time.Second, "setprop", "persist.sys.safemode", "1")
		out2, err2 := s.adb.RunDevice(req.Serial, 10*time.Second, "reboot")
		out = strings.TrimSpace(out1 + "\n" + out2)
		err = err2
		msg = "Safe Mode ဝင်ရန် Reboot လုပ်ခိုင်းပြီးပါပြီ (Android အသစ်များတွင် မဝင်ပါက Boot တက်ချိန် Volume Down ဖိထားပါ)"
	case "reboot":
		out, err = s.adb.RunDevice(req.Serial, 10*time.Second, "reboot")
		msg = "ဖုန်းကို Reboot ပြန်လုပ်ခိုင်းပြီးပါပြီ"
	case "go_home":
		out, err = s.adb.Shell(req.Serial, 5*time.Second, "input", "keyevent", "KEYCODE_HOME")
		msg = "Home ခလုတ် နှိပ်ပြီးပါပြီ"
	case "press_back":
		out, err = s.adb.Shell(req.Serial, 5*time.Second, "input", "keyevent", "KEYCODE_BACK")
		msg = "Back ခလုတ် နှိပ်ပြီးပါပြီ"
	case "open_wifi":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.settings.WIFI_SETTINGS")
		msg = "Wi-Fi Settings ဖွင့်ခိုင်းပြီးပါပြီ (ADB)"
	case "open_dev_options":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.settings.APPLICATION_DEVELOPMENT_SETTINGS")
		msg = "Developer Options ဖွင့်ခိုင်းပြီးပါပြီ (ADB)"
	case "open_chrome":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.intent.action.VIEW", "-d", "https://www.google.com")
		msg = "Chrome / Browser ဖွင့်ခိုင်းပြီးပါပြီ (ADB)"
	case "open_youtube":
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "am", "start", "-a", "android.intent.action.VIEW", "-d", "https://www.youtube.com")
		msg = "YouTube ဖွင့်ခိုင်းပြီးပါပြီ (ADB)"
	default:
		writeErr(w, http.StatusBadRequest, "unknown shortcut: "+req.Shortcut)
		return
	}

	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      false,
			"message": msg,
			"output":  out,
			"error":   err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": msg,
		"output":  out,
	})
}

func (s *Server) handleShell(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Serial  string `json:"serial"`
		Command string `json:"command"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	cmdStr := strings.TrimSpace(req.Command)
	if cmdStr == "" {
		writeErr(w, http.StatusBadRequest, "empty command")
		return
	}
	// Strip leading "adb shell " or "adb " if user pasted a full command
	if strings.HasPrefix(cmdStr, "adb shell ") {
		cmdStr = strings.TrimSpace(strings.TrimPrefix(cmdStr, "adb shell "))
	} else if strings.HasPrefix(cmdStr, "adb ") {
		parts := strings.Fields(strings.TrimPrefix(cmdStr, "adb "))
		out, err := s.adb.RunDevice(req.Serial, 20*time.Second, parts...)
		errStr := ""
		if err != nil {
			errStr = err.Error()
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     err == nil,
			"output": out,
			"error":  errStr,
		})
		return
	}

	out, err := s.adb.Shell(req.Serial, 20*time.Second, cmdStr)
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     err == nil,
		"output": out,
		"error":  errStr,
	})
}

func writeFallbackIconSVG(w http.ResponseWriter, pkg string, isHidden bool) {
	letter := "?"
	parts := strings.Split(pkg, ".")
	if len(parts) > 0 {
		last := strings.TrimSpace(parts[len(parts)-1])
		if len(last) > 0 {
			letter = strings.ToUpper(last[:1])
		}
	}
	bg1, bg2 := "#1e3a8a", "#0f172a"
	stroke := "#3b82f6"
	sub := ""
	if isHidden {
		bg1, bg2 = "#7f1d1d", "#450a0a"
		stroke = "#ef4444"
		letter = "!"
		sub = `<text x="24" y="42" text-anchor="middle" fill="#fca5a5" font-family="sans-serif" font-size="7.5" font-weight="700">NO ICON</text>`
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 48 48">
  <defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient></defs>
  <rect x="1" y="1" width="46" height="46" rx="11" fill="url(#g)" stroke="%s" stroke-width="1.5"/>
  <text x="24" y="29" text-anchor="middle" fill="#e2e8f0" font-family="Segoe UI,sans-serif" font-size="20" font-weight="800">%s</text>%s
</svg>`, bg1, bg2, stroke, letter, sub)

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(svg))
}

func (s *Server) handlePackageIcon(w http.ResponseWriter, r *http.Request) {
	serial := strings.TrimSpace(r.URL.Query().Get("serial"))
	pkg := strings.TrimSpace(r.URL.Query().Get("package"))
	isHidden := r.URL.Query().Get("hidden") == "1"

	if err := validatePackageName(pkg); err != nil {
		writeFallbackIconSVG(w, "?", isHidden)
		return
	}

	meta, err := s.adb.FetchPackageIcon(s.icons, serial, pkg)
	if err != nil || meta == nil || len(meta.IconData) == 0 {
		writeFallbackIconSVG(w, pkg, isHidden)
		return
	}

	if meta.Label != "" {
		w.Header().Set("X-App-Label", meta.Label)
	}
	w.Header().Set("Content-Type", meta.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(meta.IconData)
}

func (s *Server) handleBackupIcon(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	pkg := strings.TrimSpace(r.URL.Query().Get("package"))
	data, ct, err := GetBackupIcon(id)
	if err != nil || len(data) == 0 {
		writeFallbackIconSVG(w, pkg, false)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleBackupCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Serial      string `json:"serial"`
		DeviceModel string `json:"deviceModel"`
		Package     string `json:"package"`
		IncludeData bool   `json:"includeData"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	rec, err := s.adb.BackupPackage(req.Serial, req.DeviceModel, req.Package, req.IncludeData)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	msg := fmt.Sprintf("APK Backup သိမ်းပြီးပါပြီ (%d files)", len(rec.APKFiles))
	if rec.HasData {
		msg = fmt.Sprintf("APK + 🔐 Root Account Data Backup သိမ်းပြီးပါပြီ (%d APK + data.tar.gz)", len(rec.APKFiles))
	} else if req.IncludeData && rec.DataNote != "" {
		msg = msg + " — " + rec.DataNote
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"backup":  rec,
		"message": msg,
	})
}

func (s *Server) handleBackupsList(w http.ResponseWriter, r *http.Request) {
	list, err := ListBackups()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"backupDir": backupsRootDir(),
		"backups":   list,
	})
}

func (s *Server) handleBackupRestore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Serial      string `json:"serial"`
		ID          string `json:"id"`
		RestoreData bool   `json:"restoreData"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	out, err := s.adb.RestoreBackup(req.Serial, req.ID, req.RestoreData)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, fmt.Sprintf("%v %s", err, out))
		return
	}
	msg := "Backup APK ကို ဖုန်းထဲ ပြန်သွင်းပြီးပါပြီ (Restored)"
	if req.RestoreData {
		msg = "APK + 🔐 Account Data ကို ဖုန်းထဲ အပြည့်အစုံ ပြန်သွင်းပြီးပါပြီ!"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"output":  out,
		"message": msg,
	})
}

func (s *Server) handleBackupDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := DeleteBackup(req.ID); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": "Backup ဖိုင်ကို PC မှ ဖျက်ပြီးပါပြီ",
	})
}

func (s *Server) handleWirelessPair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Address string `json:"address"`
		Code    string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	out, err := s.adb.WirelessPair(req.Address, req.Code)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"output":  out,
		"message": "Wireless Pairing အောင်မြင်ပါပြီ! ယခု IP:Port ဖြင့် Connect နှိပ်ပါ။",
	})
}

func (s *Server) handleWirelessConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Address string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	out, err := s.adb.WirelessConnect(req.Address)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"output":  out,
		"message": "Wi-Fi ADB ချိတ်ဆက်ပြီးပါပြီ!",
	})
}

func (s *Server) handleWirelessDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Address string `json:"address"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	out, err := s.adb.WirelessDisconnect(req.Address)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"output":  out,
		"message": "Wi-Fi ADB ဖြုတ်ပြီးပါပြီ",
	})
}

func (s *Server) handleWirelessEnableUSB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Serial string `json:"serial"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	ip, out, err := s.adb.EnableWirelessFromUSB(req.Serial)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"ip":      ip,
		"output":  out,
		"message": fmt.Sprintf("Wi-Fi ADB (%s:5555) ချိတ်ဆက်ပြီးပါပြီ — USB ကြိုးဖြုတ်နိုင်ပါပြီ!", ip),
	})
}

func (s *Server) handleADBControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Command string `json:"command"`
		Serial  string `json:"serial"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	var out string
	var err error
	var cmdLabel, msg string

	switch req.Command {
	case "start-server":
		cmdLabel = "adb start-server"
		out, err = s.adb.Run(12*time.Second, "start-server")
		msg = "ADB Server ဖွင့်ပြီးပါပြီ (adb start-server)"
	case "kill-server":
		cmdLabel = "adb kill-server"
		out, err = s.adb.Run(10*time.Second, "kill-server")
		msg = "ADB Server ပိတ်ပြီးပါပြီ (adb kill-server)"
	case "restart-server":
		cmdLabel = "adb kill-server && adb start-server"
		out, err = s.adb.RestartServer()
		msg = "ADB Server ပြန်စပြီးပါပြီ"
	case "devices":
		cmdLabel = "adb devices -l"
		out, err = s.adb.Run(10*time.Second, "devices", "-l")
		msg = "ဖုန်းချိတ်ဆက်မှု စစ်ဆေးပြီးပါပြီ (adb devices)"
	case "reboot":
		cmdLabel = "adb reboot"
		out, err = s.adb.RunDevice(req.Serial, 10*time.Second, "reboot")
		msg = "ဖုန်းကို Reboot ပြန်လုပ်ခိုင်းပြီးပါပြီ (adb reboot)"
	case "reboot-recovery":
		cmdLabel = "adb reboot recovery"
		out, err = s.adb.RunDevice(req.Serial, 10*time.Second, "reboot", "recovery")
		msg = "Recovery Mode ထဲဝင်ရန် Reboot လုပ်ခိုင်းပြီးပါပြီ"
	case "reboot-bootloader":
		cmdLabel = "adb reboot bootloader"
		out, err = s.adb.RunDevice(req.Serial, 10*time.Second, "reboot", "bootloader")
		msg = "Bootloader / Fastboot Mode ထဲဝင်ရန် Reboot လုပ်ခိုင်းပြီးပါပြီ"
	case "reboot-fastboot":
		cmdLabel = "adb reboot fastboot"
		out, err = s.adb.RunDevice(req.Serial, 10*time.Second, "reboot", "fastboot")
		msg = "FastbootD Mode ထဲဝင်ရန် Reboot လုပ်ခိုင်းပြီးပါပြီ"
	case "reboot-download":
		cmdLabel = "adb reboot download"
		out, err = s.adb.RunDevice(req.Serial, 10*time.Second, "reboot", "download")
		msg = "Samsung Download (Odin) Mode ထဲဝင်ရန် Reboot လုပ်ခိုင်းပြီးပါပြီ"
	case "storage":
		cmdLabel = "adb shell df -h /data /sdcard"
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "df", "-h", "/data", "/sdcard")
		msg = "Storage အခြေအနေ စစ်ဆေးပြီးပါပြီ"
	case "battery":
		cmdLabel = "adb shell dumpsys battery"
		out, err = s.adb.Shell(req.Serial, 8*time.Second, "dumpsys", "battery")
		msg = "Battery အခြေအနေ စစ်ဆေးပြီးပါပြီ"
	case "screen":
		cmdLabel = "adb shell wm size && wm density"
		out1, err1 := s.adb.Shell(req.Serial, 6*time.Second, "wm", "size")
		out2, _ := s.adb.Shell(req.Serial, 6*time.Second, "wm", "density")
		out = strings.TrimSpace(out1 + "\n" + out2)
		err = err1
		msg = "Screen Resolution & DPI စစ်ဆေးပြီးပါပြီ"
	case "logcat":
		cmdLabel = "adb logcat -d -t 80"
		out, err = s.adb.RunDevice(req.Serial, 12*time.Second, "logcat", "-d", "-t", "80")
		msg = "နောက်ဆုံး Logcat 80 ကြောင်း ဆွဲယူပြီးပါပြီ"
	default:
		writeErr(w, http.StatusBadRequest, "unknown ADB control command: "+req.Command)
		return
	}

	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      false,
			"command": cmdLabel,
			"output":  out,
			"error":   err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"command": cmdLabel,
		"message": msg,
		"output":  out,
	})
}

func (s *Server) handleFastbootDevices(w http.ResponseWriter, r *http.Request) {
	devs, raw, err := s.adb.ListFastbootDevices()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"devices": devs,
		"output":  raw,
	})
}

func (s *Server) handleFastbootGetVar(w http.ResponseWriter, r *http.Request) {
	serial := strings.TrimSpace(r.URL.Query().Get("serial"))
	info, err := s.adb.GetFastbootVars(serial)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"info": info,
	})
}

func (s *Server) handleFastbootControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Command string `json:"command"`
		Serial  string `json:"serial"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	var out string
	var err error
	var cmdLabel, msg string

	switch req.Command {
	case "devices":
		cmdLabel = "fastboot devices"
		out, err = s.adb.RunFastboot(8*time.Second, "devices")
		msg = "Fastboot ဖုန်းချိတ်ဆက်မှု စစ်ဆေးပြီးပါပြီ"
	case "reboot":
		cmdLabel = "fastboot reboot"
		out, err = s.adb.RunFastbootDevice(req.Serial, 10*time.Second, "reboot")
		msg = "Fastboot မှ ပုံမှန် Reboot ပြန်လုပ်ခိုင်းပြီးပါပြီ"
	case "reboot-recovery":
		cmdLabel = "fastboot reboot recovery"
		out, err = s.adb.RunFastbootDevice(req.Serial, 10*time.Second, "reboot", "recovery")
		msg = "Recovery Mode သို့ Reboot လုပ်ခိုင်းပြီးပါပြီ"
	case "reboot-bootloader":
		cmdLabel = "fastboot reboot bootloader"
		out, err = s.adb.RunFastbootDevice(req.Serial, 10*time.Second, "reboot", "bootloader")
		msg = "Bootloader သို့ ပြန်ဝင်ခိုင်းပြီးပါပြီ"
	case "reboot-fastboot":
		cmdLabel = "fastboot reboot fastboot"
		out, err = s.adb.RunFastbootDevice(req.Serial, 10*time.Second, "reboot", "fastboot")
		msg = "FastbootD Mode သို့ Reboot လုပ်ခိုင်းပြီးပါပြီ"
	case "set-active-a":
		cmdLabel = "fastboot set_active a"
		out, err = s.adb.RunFastbootDevice(req.Serial, 10*time.Second, "set_active", "a")
		msg = "Active Slot ကို Slot A ပြောင်းပြီးပါပြီ"
	case "set-active-b":
		cmdLabel = "fastboot set_active b"
		out, err = s.adb.RunFastbootDevice(req.Serial, 10*time.Second, "set_active", "b")
		msg = "Active Slot ကို Slot B ပြောင်းပြီးပါပြီ"
	default:
		writeErr(w, http.StatusBadRequest, "unknown fastboot command: "+req.Command)
		return
	}

	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      false,
			"command": cmdLabel,
			"output":  out,
			"error":   err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"command": cmdLabel,
		"message": msg,
		"output":  out,
	})
}

func (s *Server) handleFastbootRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Serial  string `json:"serial"`
		Command string `json:"command"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	raw := strings.TrimSpace(req.Command)
	if raw == "" {
		writeErr(w, http.StatusBadRequest, "empty fastboot command")
		return
	}
	raw = strings.TrimSpace(strings.TrimPrefix(raw, "fastboot "))
	parts := strings.Fields(raw)
	if len(parts) == 0 {
		writeErr(w, http.StatusBadRequest, "empty fastboot arguments")
		return
	}
	out, err := s.adb.RunFastbootDevice(req.Serial, 30*time.Second, parts...)
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     err == nil,
		"output": out,
		"error":  errStr,
	})
}

func (s *Server) handleSamsungPorts(w http.ResponseWriter, r *http.Request) {
	ports, err := ListSerialPorts()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"ports": ports,
	})
}

func (s *Server) handleSamsungDownloadMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Port string `json:"port"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	out, err := SendSamsungDownloadMode(req.Port)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     false,
			"output": out,
			"error":  err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"output":  out,
		"message": "Samsung Download (Odin) Mode သို့ Reboot Command (AT+FUS?) ပို့ပြီးပါပြီ!",
	})
}

func (s *Server) handleDeviceInfo(w http.ResponseWriter, r *http.Request) {
	serial := strings.TrimSpace(r.URL.Query().Get("serial"))
	info, err := s.adb.GetDetailedDeviceInfo(serial)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"info": info,
	})
}

func (s *Server) handleAPKInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	// Allow up to 512MB APK upload (streamed to temp files via 16MB memory buffer)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid multipart form: "+err.Error())
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	serial := strings.TrimSpace(r.FormValue("serial"))
	allowDowngrade := r.FormValue("downgrade") == "true"
	grantPerms := r.FormValue("grantPerms") == "true"

	files := r.MultipartForm.File["apk"]
	if len(files) == 0 {
		writeErr(w, http.StatusBadRequest, "APK ဖိုင် ရွေးပေးပါ")
		return
	}

	tmpDir, err := os.MkdirTemp("", "mympc-install-*")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer os.RemoveAll(tmpDir)

	var savedPaths []string
	for i, fh := range files {
		base := filepath.Base(fh.Filename)
		if !strings.HasSuffix(strings.ToLower(base), ".apk") {
			writeErr(w, http.StatusBadRequest, "APK (.apk) ဖိုင်များသာ သွင်းနိုင်ပါသည်: "+base)
			return
		}
		src, err := fh.Open()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		dstPath := filepath.Join(tmpDir, fmt.Sprintf("%d_%s", i, sanitizeDirPart(base)))
		dst, err := os.Create(dstPath)
		if err != nil {
			src.Close()
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		_, copyErr := io.Copy(dst, src)
		dst.Close()
		src.Close()
		if copyErr != nil {
			writeErr(w, http.StatusInternalServerError, copyErr.Error())
			return
		}
		savedPaths = append(savedPaths, dstPath)
	}

	var args []string
	if len(savedPaths) == 1 {
		args = append(args, "install", "-r")
	} else {
		args = append(args, "install-multiple", "-r")
	}
	if allowDowngrade {
		args = append(args, "-d")
	}
	if grantPerms {
		args = append(args, "-g")
	}
	args = append(args, savedPaths...)

	out, err := s.adb.RunDevice(serial, 2*time.Minute, args...)
	if err != nil || strings.Contains(strings.ToLower(out), "failure") {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      false,
			"output":  out,
			"error":   fmt.Sprintf("APK သွင်းမရပါ: %s", out),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"count":   len(savedPaths),
		"output":  out,
		"message": fmt.Sprintf("APK (%d ဖိုင်) ကို ဖုန်းထဲ အောင်မြင်စွာ သွင်းပြီးပါပြီ!", len(savedPaths)),
	})
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	if s.shutdown != nil {
		go func() {
			time.Sleep(250 * time.Millisecond)
			s.shutdown()
		}()
	}
}
