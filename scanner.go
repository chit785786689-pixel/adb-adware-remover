package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

type PackageEntry struct {
	PackageName     string   `json:"packageName"`
	Installer       string   `json:"installer"`
	IsSystem        bool     `json:"isSystem"`
	IsDisabled      bool     `json:"isDisabled"`
	IsCritical      bool     `json:"isCritical"`
	HasOverlay      bool     `json:"hasOverlay"`
	HasAccessib     bool     `json:"hasAccessibility"`
	IsDeviceAdmin   bool     `json:"isDeviceAdmin"`
	IsForeground    bool     `json:"isForeground"`
	HasLauncherIcon bool     `json:"hasLauncherIcon"`
	LauncherChecked bool     `json:"launcherChecked"`
	IsSideloaded    bool     `json:"isSideloaded"`
	IsKnownAdware   bool     `json:"isKnownAdware"`
	AdwareCategory  string   `json:"adwareCategory"`
	AutoCleanTarget bool     `json:"autoCleanTarget"`
	RiskScore       int      `json:"riskScore"`
	RiskLevel       string   `json:"riskLevel"` // critical, high, medium, low, safe
	RiskReasons     []string `json:"riskReasons"`
}

type LiveAdInfo struct {
	Timestamp       string   `json:"timestamp"`
	ForegroundPkg   string   `json:"foregroundPackage"`
	ForegroundAct   string   `json:"foregroundActivity"`
	OverlayWindows  []string `json:"overlayWindows"`
	ActiveAccessib  []string `json:"activeAccessibility"`
	SuspectedAdPkg  string   `json:"suspectedAdPackage"`
	SuspectedReason string   `json:"suspectedReason"`
	RawFocusSnippet string   `json:"rawFocusSnippet"`
}

type ScanResult struct {
	Timestamp             string         `json:"timestamp"`
	Packages              []PackageEntry `json:"packages"`
	LiveAd                LiveAdInfo     `json:"liveAd"`
	AccessibilityServices []string       `json:"accessibilityServices"`
	DeviceAdmins          []string       `json:"deviceAdmins"`
	OverlayPackages       []string       `json:"overlayPackages"`
	Stats                 ScanStats      `json:"stats"`
}

type ScanStats struct {
	TotalThirdParty  int `json:"totalThirdParty"`
	TotalSystem      int `json:"totalSystem"`
	SuspiciousCount  int `json:"suspiciousCount"`
	KnownAdwareCount int `json:"knownAdwareCount"`
	AutoCleanCount   int `json:"autoCleanCount"`
	OverlayCount     int `json:"overlayCount"`
	SideloadedCount  int `json:"sideloadedCount"`
	HiddenCount      int `json:"hiddenCount"`
	DisabledCount    int `json:"disabledCount"`
}

type PackageDetails struct {
	PackageName      string   `json:"packageName"`
	VersionName      string   `json:"versionName"`
	VersionCode      string   `json:"versionCode"`
	FirstInstallTime string   `json:"firstInstallTime"`
	LastUpdateTime   string   `json:"lastUpdateTime"`
	Installer        string   `json:"installer"`
	CodePath         string   `json:"codePath"`
	Permissions      []string `json:"permissions"`
	RawSummary       string   `json:"rawSummary"`
}

// Critical core OS packages that must be warned against removal to prevent bootloops.
var criticalPackages = map[string]bool{
	"android":                              true,
	"com.android.systemui":                 true,
	"com.android.settings":                 true,
	"com.android.phone":                    true,
	"com.android.providers.settings":       true,
	"com.android.providers.telephony":      true,
	"com.android.shell":                    true,
	"com.android.packageinstaller":         true,
	"com.google.android.packageinstaller":  true,
	"com.android.permissioncontroller":     true,
	"com.google.android.permissioncontroller": true,
	"com.android.launcher3":                true,
	"com.sec.android.app.launcher":         true,
	"com.miui.home":                        true,
	"com.oppo.launcher":                    true,
	"com.bbk.launcher2":                    true,
	"com.huawei.android.launcher":          true,
	"com.google.android.gms":               true,
	"com.android.vending":                  true,
	"com.android.inputmethod.latin":        true,
	"com.google.android.inputmethod.latin": true,
}

// Well-known trusted installers (Google Play & OEM stores).
var trustedInstallers = map[string]bool{
	"com.android.vending":              true,
	"com.sec.android.app.samsungapps":  true,
	"com.xiaomi.mipicks":               true,
	"com.huawei.appmarket":             true,
	"com.heytap.market":                true,
	"com.oppo.market":                  true,
	"com.vivo.appstore":                true,
	"com.bbk.appstore":                 true,
	"com.google.android.feedback":      true,
}

// Common package name keywords frequently used by pop-up adware/junk apps.
var suspiciousKeywords = []string{
	"cleaner", "cleanmaster", "booster", "boost", "junk", "ramboost", "cpucool",
	"battery", "saver", "flashlight", "torch", "wallpaper", "ringtone",
	"antivirus", "virus", "securitymaster", "applock", "filemanager",
	"pdfreader", "qrscanner", "barcodescanner", "weatherforecast",
	"adservice", "adpush", "admob", "popad", "fullscreenad", "autoapp",
	"speedup", "fastcharge", "superclean", "maxclean", "phoneclean",
	"smartclean", "hiapps", "coollauncher", "easylauncher", "weatherlive",
	"callerid", "callscreen", "colorcall", "emoji", "keyboardtheme",
	"freevpn", "supervpn", "turbovpn", "wifimaster", "wifikey",
	"stepcounter", "pedometer", "horoscope", "lucky", "spin", "reward",
}

// Well-known legit packages that shouldn't be falsely treated as "suspected adware" when in foreground.
var benignForegroundPrefixes = []string{
	"com.android.systemui",
	"com.android.settings",
	"com.android.launcher",
	"com.sec.android.app.launcher",
	"com.miui.home",
	"com.oppo.launcher",
	"com.bbk.launcher",
	"com.huawei.android.launcher",
	"com.google.android.apps.nexuslauncher",
	"com.transsion.hilauncher",
	"com.transsion.XOSLauncher",
}

var (
	focusCompRe = regexp.MustCompile(`([a-zA-Z0-9._-]+)/([a-zA-Z0-9._$-]+)`)
	winLineRe   = regexp.MustCompile(`Window\{[^\s]+\s+\S+\s+([a-zA-Z0-9._-]+)(?:/([a-zA-Z0-9._$-]+))?`)
	adminCompRe = regexp.MustCompile(`ComponentInfo\{([a-zA-Z0-9._-]+/[a-zA-Z0-9._$-]+)\}`)
	pkgOnlyRe   = regexp.MustCompile(`package:([a-zA-Z0-9._-]+)(?:\s+installer=(\S+))?`)
)

func (m *ADBManager) DetectLiveAd(serial string) LiveAdInfo {
	info := LiveAdInfo{
		Timestamp: time.Now().Format("15:04:05"),
	}

	// 1. Inspect current focused window & overlays via dumpsys window windows / displays
	winOut, err := m.Shell(serial, 8*time.Second, "dumpsys", "window", "windows")
	if err != nil || strings.TrimSpace(winOut) == "" {
		winOut, _ = m.Shell(serial, 8*time.Second, "dumpsys", "window")
	}
	fgPkg, fgAct, overlays, snippet := parseWindowDump(winOut)

	// Fallback for Android 10-15 where mCurrentFocus may be in dumpsys activity activities
	if fgPkg == "" {
		actOut, _ := m.Shell(serial, 8*time.Second, "dumpsys", "activity", "activities")
		actPkg, actComp, actSnip := parseActivityDump(actOut)
		if actPkg != "" {
			fgPkg = actPkg
			fgAct = actComp
			if snippet == "" {
				snippet = actSnip
			}
		}
	}

	info.ForegroundPkg = fgPkg
	info.ForegroundAct = fgAct
	info.OverlayWindows = overlays
	info.RawFocusSnippet = snippet

	// 2. Check enabled accessibility services
	accOut, _ := m.Shell(serial, 5*time.Second, "settings", "get", "secure", "enabled_accessibility_services")
	info.ActiveAccessib = parseAccessibilityServices(accOut)

	// 3. Determine most likely currently-active ad package
	for _, ov := range overlays {
		if !isBenignForeground(ov) {
			info.SuspectedAdPkg = ov
			info.SuspectedReason = "Screen ပေါ်တွင် Overlay Popup (ကြော်ငြာအလွှာ) ဖုံးအုပ်ပြသနေသည်"
			return info
		}
	}
	if fgPkg != "" && !isBenignForeground(fgPkg) {
		info.SuspectedAdPkg = fgPkg
		info.SuspectedReason = "လက်ရှိ ဖုန်း Screen ပေါ်တွင် တက်နေသော Foreground App ဖြစ်သည်"
	}

	return info
}

func isBenignForeground(pkg string) bool {
	if pkg == "" || pkg == "android" {
		return true
	}
	for _, p := range benignForegroundPrefixes {
		if pkg == p || strings.HasPrefix(pkg, p+".") {
			return true
		}
	}
	return false
}

func parseWindowDump(out string) (fgPkg, fgAct string, overlays []string, snippet string) {
	overlaySet := map[string]bool{}
	var currentWinPkg string
	var currentWinVisible bool

	lines := strings.Split(out, "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)

		// Detect current focus line (Android 6 - 15)
		if strings.Contains(line, "mCurrentFocus=") || strings.Contains(line, "mFocusedApp=") {
			if strings.Contains(line, "mCurrentFocus=") && !strings.Contains(line, "mCurrentFocus=null") {
				if m := focusCompRe.FindStringSubmatch(line); len(m) == 3 {
					fgPkg = m[1]
					fgAct = m[1] + "/" + m[2]
					snippet = line
				}
			} else if fgPkg == "" && strings.Contains(line, "mFocusedApp=") && !strings.Contains(line, "mFocusedApp=null") {
				if m := focusCompRe.FindStringSubmatch(line); len(m) == 3 {
					fgPkg = m[1]
					fgAct = m[1] + "/" + m[2]
					snippet = line
				}
			}
		}

		// Track window blocks to find active overlay windows
		if strings.Contains(line, "Window{") {
			currentWinPkg = ""
			currentWinVisible = false
			if m := winLineRe.FindStringSubmatch(line); len(m) >= 2 {
				currentWinPkg = m[1]
			}
		}
		if currentWinPkg != "" {
			if strings.Contains(line, "mHasSurface=true") || strings.Contains(line, "isVisible=true") || strings.Contains(line, "mViewVisibility=0x0") {
				currentWinVisible = true
			}
			if (strings.Contains(line, "TYPE_APPLICATION_OVERLAY") ||
				strings.Contains(line, "TYPE_SYSTEM_ALERT") ||
				strings.Contains(line, "TYPE_SYSTEM_OVERLAY") ||
				strings.Contains(line, "TYPE_PHONE")) &&
				!strings.Contains(line, "com.android.systemui") &&
				currentWinPkg != "android" {
				if currentWinVisible || strings.Contains(line, "ty=APPLICATION_OVERLAY") || strings.Contains(line, "ty=SYSTEM_ALERT") {
					overlaySet[currentWinPkg] = true
				}
			}
		}
	}

	for pkg := range overlaySet {
		overlays = append(overlays, pkg)
	}
	sort.Strings(overlays)
	return
}

func parseActivityDump(out string) (pkg, comp, snippet string) {
	lines := strings.Split(out, "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.Contains(line, "topResumedActivity=") ||
			strings.Contains(line, "mResumedActivity:") ||
			strings.Contains(line, "ResumedActivity:") {
			if m := focusCompRe.FindStringSubmatch(line); len(m) == 3 {
				return m[1], m[1] + "/" + m[2], line
			}
		}
	}
	return "", "", ""
}

func parseAccessibilityServices(out string) []string {
	out = strings.TrimSpace(out)
	if out == "" || out == "null" || out == "None" {
		return nil
	}
	parts := strings.Split(out, ":")
	var res []string
	seen := map[string]bool{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && p != "null" && !seen[p] {
			seen[p] = true
			res = append(res, p)
		}
	}
	return res
}

func parseDeviceAdmins(out string) []string {
	var admins []string
	seen := map[string]bool{}
	inActive := false

	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "Enabled Device Admins") || strings.HasPrefix(line, "mAdminList") {
			inActive = true
			continue
		}
		if inActive && (strings.HasPrefix(line, "mPasswordOwner") || strings.HasPrefix(line, "mUserSetupComplete") || strings.HasPrefix(line, "Current Device Policy")) {
			inActive = false
		}
		if m := adminCompRe.FindStringSubmatch(line); len(m) == 2 {
			// Accept matches in active admin sections or lines starting with ComponentInfo
			if inActive || strings.HasPrefix(line, "ComponentInfo{") || strings.Contains(line, "admin=") {
				if !seen[m[1]] {
					seen[m[1]] = true
					admins = append(admins, m[1])
				}
			}
		}
	}
	sort.Strings(admins)
	return admins
}

func parsePackagesWithInstaller(out string) map[string]string {
	res := map[string]string{}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if m := pkgOnlyRe.FindStringSubmatch(line); len(m) >= 2 {
			installer := ""
			if len(m) >= 3 {
				installer = m[2]
			}
			res[m[1]] = installer
		}
	}
	return res
}

func parseSimplePackageSet(out string) map[string]bool {
	res := map[string]bool{}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "package:") {
			pkg := strings.TrimPrefix(line, "package:")
			if idx := strings.IndexAny(pkg, " \t="); idx > 0 {
				pkg = pkg[:idx]
			}
			pkg = strings.TrimSpace(pkg)
			if pkg != "" {
				res[pkg] = true
			}
		} else if validPkgRe.MatchString(line) && strings.Contains(line, ".") {
			res[line] = true
		}
	}
	return res
}

func parseLauncherPackages(out string) map[string]bool {
	res := map[string]bool{}
	re := regexp.MustCompile(`packageName=([a-zA-Z0-9._-]+)`)
	for _, m := range re.FindAllStringSubmatch(out, -1) {
		if len(m) == 2 {
			res[m[1]] = true
		}
	}
	return res
}

func (m *ADBManager) ScanDevice(serial string, includeSystem bool) (*ScanResult, error) {
	result := &ScanResult{
		Timestamp: time.Now().Format("15:04:05"),
	}

	// 1. Third-party packages with installer info
	thirdOut, err := m.Shell(serial, 15*time.Second, "pm", "list", "packages", "-3", "-i")
	if err != nil {
		// Fallback without -i for very old Android versions
		thirdOut, err = m.Shell(serial, 15*time.Second, "pm", "list", "packages", "-3")
		if err != nil {
			return nil, fmt.Errorf("failed to list packages: %v (%s)", err, thirdOut)
		}
	}
	thirdParty := parsePackagesWithInstaller(thirdOut)

	// 2. Optionally fetch system packages
	systemPkgs := map[string]string{}
	if includeSystem {
		sysOut, err := m.Shell(serial, 15*time.Second, "pm", "list", "packages", "-s")
		if err == nil {
			systemPkgs = parsePackagesWithInstaller(sysOut)
		}
	}

	// 3. Disabled packages
	disOut, _ := m.Shell(serial, 10*time.Second, "pm", "list", "packages", "-d")
	disabledSet := parseSimplePackageSet(disOut)

	// 4. Overlay (SYSTEM_ALERT_WINDOW) allowed packages
	ovOut, _ := m.Shell(serial, 10*time.Second, "appops", "query-op", "SYSTEM_ALERT_WINDOW", "allow")
	overlaySet := parseSimplePackageSet(ovOut)

	// 5. Accessibility services
	accOut, _ := m.Shell(serial, 5*time.Second, "settings", "get", "secure", "enabled_accessibility_services")
	accServices := parseAccessibilityServices(accOut)
	accPkgSet := map[string]bool{}
	for _, svc := range accServices {
		if idx := strings.Index(svc, "/"); idx > 0 {
			accPkgSet[svc[:idx]] = true
		}
	}

	// 6. Active Device Admins
	adminOut, _ := m.Shell(serial, 10*time.Second, "dumpsys", "device_policy")
	admins := parseDeviceAdmins(adminOut)
	adminPkgSet := map[string]bool{}
	for _, a := range admins {
		if idx := strings.Index(a, "/"); idx > 0 {
			adminPkgSet[a[:idx]] = true
		}
	}

	// 7. Launcher icon check (identifies hidden apps with no home screen icon!)
	launchOut, launchErr := m.Shell(serial, 12*time.Second, "cmd", "package", "query-activities", "-a", "android.intent.action.MAIN", "-c", "android.intent.category.LAUNCHER")
	launcherSet := map[string]bool{}
	launcherChecked := false
	if launchErr == nil && strings.Contains(launchOut, "packageName=") {
		launcherSet = parseLauncherPackages(launchOut)
		launcherChecked = len(launcherSet) > 0
	}

	// 8. Live foreground/overlay ad detection
	liveAd := m.DetectLiveAd(serial)

	// Merge overlay windows detected live into overlaySet
	for _, ov := range liveAd.OverlayWindows {
		overlaySet[ov] = true
	}

	// Build entries
	allPkgs := make(map[string]PackageEntry, len(thirdParty)+len(systemPkgs))

	addEntry := func(pkg, installer string, isSys bool) {
		entry := PackageEntry{
			PackageName:     pkg,
			Installer:       installer,
			IsSystem:        isSys,
			IsDisabled:      disabledSet[pkg],
			IsCritical:      criticalPackages[pkg],
			HasOverlay:      overlaySet[pkg],
			HasAccessib:     accPkgSet[pkg],
			IsDeviceAdmin:   adminPkgSet[pkg],
			IsForeground:    liveAd.ForegroundPkg == pkg || liveAd.SuspectedAdPkg == pkg,
			LauncherChecked: launcherChecked,
			HasLauncherIcon: !launcherChecked || launcherSet[pkg],
		}

		// Sideloaded check for 3rd-party apps
		if !isSys && installer != "" && !trustedInstallers[installer] {
			entry.IsSideloaded = true
		}
		if !isSys && (installer == "null" || installer == "") && strings.Contains(thirdOut, "installer=") {
			entry.IsSideloaded = true
		}

		if !entry.IsCritical {
			if matched, cat := matchKnownAdware(pkg); matched {
				entry.IsKnownAdware = true
				entry.AdwareCategory = cat
			}
		}

		score, level, reasons := scoreAdwareRisk(&entry)
		entry.RiskScore = score
		entry.RiskLevel = level
		entry.RiskReasons = reasons

		// High-confidence 1-click Auto Clean candidates:
		// Known Adware DB matches OR hidden 3rd-party apps abusing Overlay / Accessibility / Sideloading
		if !entry.IsCritical && !entry.IsSystem {
			if entry.IsKnownAdware ||
				(entry.LauncherChecked && !entry.HasLauncherIcon && (entry.HasOverlay || entry.HasAccessib || entry.IsSideloaded)) ||
				(entry.HasOverlay && entry.HasAccessib) {
				entry.AutoCleanTarget = true
			}
		}

		allPkgs[pkg] = entry
	}

	for pkg, inst := range thirdParty {
		addEntry(pkg, inst, false)
	}
	for pkg, inst := range systemPkgs {
		if _, exists := allPkgs[pkg]; !exists {
			addEntry(pkg, inst, true)
		}
	}

	// Also make sure any live suspected ad or accessibility/admin package appears even if system tab was off
	extraPkgs := []string{}
	if liveAd.SuspectedAdPkg != "" {
		extraPkgs = append(extraPkgs, liveAd.SuspectedAdPkg)
	}
	for p := range accPkgSet {
		extraPkgs = append(extraPkgs, p)
	}
	for p := range adminPkgSet {
		extraPkgs = append(extraPkgs, p)
	}
	for _, p := range extraPkgs {
		if _, exists := allPkgs[p]; !exists && p != "" {
			addEntry(p, "", true)
		}
	}

	entries := make([]PackageEntry, 0, len(allPkgs))
	var stats ScanStats
	for _, e := range allPkgs {
		if e.IsSystem {
			stats.TotalSystem++
		} else {
			stats.TotalThirdParty++
		}
		if e.RiskScore >= 35 {
			stats.SuspiciousCount++
		}
		if e.IsKnownAdware {
			stats.KnownAdwareCount++
		}
		if e.AutoCleanTarget {
			stats.AutoCleanCount++
		}
		if e.HasOverlay && !e.IsSystem {
			stats.OverlayCount++
		}
		if e.IsSideloaded {
			stats.SideloadedCount++
		}
		if !e.IsSystem && e.LauncherChecked && !e.HasLauncherIcon {
			stats.HiddenCount++
		}
		if e.IsDisabled {
			stats.DisabledCount++
		}
		entries = append(entries, e)
	}

	// Sort: highest risk first, then 3rd-party before system, then alphabetical
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].RiskScore != entries[j].RiskScore {
			return entries[i].RiskScore > entries[j].RiskScore
		}
		if entries[i].IsSystem != entries[j].IsSystem {
			return !entries[i].IsSystem
		}
		return entries[i].PackageName < entries[j].PackageName
	})

	var overlayList []string
	for p := range overlaySet {
		if !criticalPackages[p] {
			overlayList = append(overlayList, p)
		}
	}
	sort.Strings(overlayList)

	result.Packages = entries
	result.LiveAd = liveAd
	result.AccessibilityServices = accServices
	result.DeviceAdmins = admins
	result.OverlayPackages = overlayList
	result.Stats = stats

	return result, nil
}

func scoreAdwareRisk(e *PackageEntry) (int, string, []string) {
	if e.IsCritical {
		return 0, "safe", []string{"Android Core System App (မဖျက်သင့်ပါ)"}
	}

	score := 0
	var reasons []string

	if e.IsKnownAdware {
		score += 65
		reasons = append(reasons, fmt.Sprintf("Known Adware Database နှင့် ကိုက်ညီသည် (%s)", e.AdwareCategory))
	}
	if e.IsForeground && !e.IsSystem {
		score += 45
		reasons = append(reasons, "လက်ရှိ Screen ပေါ်တွင် တက်နေသည် (Active)")
	}
	if e.HasOverlay && !e.IsSystem {
		score += 35
		reasons = append(reasons, "တခြား App များပေါ် Popup ကြော်ငြာတင်ခွင့်ရှိ (Overlay)")
	}
	if e.HasAccessib && !e.IsSystem {
		score += 40
		reasons = append(reasons, "Accessibility ခွင့်ပြုချက်ယူထားသည် (Settings ပိတ်ဆို့နိုင်)")
	}
	if e.IsDeviceAdmin && !e.IsSystem {
		score += 35
		reasons = append(reasons, "Device Admin ဖြစ်နေသည် (ဖျက်မရအောင် ကာထားနိုင်)")
	}
	if !e.IsSystem && e.LauncherChecked && !e.HasLauncherIcon {
		score += 30
		reasons = append(reasons, "Home Screen တွင် Icon ဖျောက်ထားသည် (Hidden App)")
	}
	if e.IsSideloaded {
		score += 20
		if e.Installer == "" || e.Installer == "null" {
			reasons = append(reasons, "Play Store ပြင်ပမှ သွင်းထားသည် (Unknown Source / APK)")
		} else {
			reasons = append(reasons, fmt.Sprintf("ပြင်ပ Installer မှ သွင်းထားသည် (%s)", e.Installer))
		}
	}

	lower := strings.ToLower(e.PackageName)
	for _, kw := range suspiciousKeywords {
		if strings.Contains(lower, kw) && !e.IsSystem {
			score += 18
			reasons = append(reasons, fmt.Sprintf("Adware ဖြစ်လေ့ရှိသော နာမည်ပါဝင်သည် (%s)", kw))
			break
		}
	}

	// Short/obfuscated package names (e.g. com.a.b or random short segments) on 3rd-party apps
	parts := strings.Split(e.PackageName, ".")
	if !e.IsSystem && len(parts) >= 2 && len(parts[len(parts)-1]) <= 2 {
		score += 15
		reasons = append(reasons, "Package နာမည် ပုံမှန်မဟုတ်ဘဲ တိုလွန်းနေသည်")
	}

	if score > 100 {
		score = 100
	}

	level := "low"
	switch {
	case score >= 70:
		level = "critical"
	case score >= 45:
		level = "high"
	case score >= 20:
		level = "medium"
	default:
		level = "low"
	}
	return score, level, reasons
}

func (m *ADBManager) InspectPackage(serial, pkg string) (*PackageDetails, error) {
	if err := validatePackageName(pkg); err != nil {
		return nil, err
	}
	out, err := m.Shell(serial, 12*time.Second, "dumpsys", "package", pkg)
	if err != nil {
		return nil, fmt.Errorf("dumpsys package failed: %v", err)
	}

	d := &PackageDetails{PackageName: pkg}
	permSet := map[string]bool{}
	var summaryLines []string

	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "versionName="):
			d.VersionName = strings.TrimPrefix(line, "versionName=")
			summaryLines = append(summaryLines, line)
		case strings.HasPrefix(line, "versionCode="):
			d.VersionCode = strings.TrimPrefix(line, "versionCode=")
			summaryLines = append(summaryLines, line)
		case strings.HasPrefix(line, "firstInstallTime="):
			d.FirstInstallTime = strings.TrimPrefix(line, "firstInstallTime=")
			summaryLines = append(summaryLines, line)
		case strings.HasPrefix(line, "lastUpdateTime="):
			d.LastUpdateTime = strings.TrimPrefix(line, "lastUpdateTime=")
			summaryLines = append(summaryLines, line)
		case strings.HasPrefix(line, "installerPackageName="):
			d.Installer = strings.TrimPrefix(line, "installerPackageName=")
			summaryLines = append(summaryLines, line)
		case strings.HasPrefix(line, "codePath="):
			d.CodePath = strings.TrimPrefix(line, "codePath=")
			summaryLines = append(summaryLines, line)
		}

		if strings.Contains(line, "android.permission.") {
			for _, perm := range []string{
				"SYSTEM_ALERT_WINDOW",
				"RECEIVE_BOOT_COMPLETED",
				"REQUEST_INSTALL_PACKAGES",
				"PACKAGE_USAGE_STATS",
				"BIND_ACCESSIBILITY_SERVICE",
				"BIND_DEVICE_ADMIN",
				"QUERY_ALL_PACKAGES",
				"READ_SMS",
				"READ_CONTACTS",
				"CAMERA",
				"RECORD_AUDIO",
			} {
				if strings.Contains(line, "android.permission."+perm) {
					permSet[perm] = true
				}
			}
		}
	}

	for p := range permSet {
		d.Permissions = append(d.Permissions, p)
	}
	sort.Strings(d.Permissions)
	d.RawSummary = strings.Join(summaryLines, "\n")
	return d, nil
}
