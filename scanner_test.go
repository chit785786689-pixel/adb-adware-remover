package main

import (
	"reflect"
	"testing"
)

func TestParseADBDevicesOutput(t *testing.T) {
	sample := `List of devices attached
R58N12345AB            device usb:1-2 product:a51nsxx model:SM_A515F device:a51 transport_id:1
emulator-5554          unauthorized transport_id:2
* daemon started successfully
`
	devs := parseADBDevicesOutput(sample)
	if len(devs) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devs))
	}
	if devs[0].Serial != "R58N12345AB" || devs[0].State != "device" || devs[0].Model != "SM A515F" {
		t.Errorf("unexpected first device: %+v", devs[0])
	}
	if devs[1].Serial != "emulator-5554" || devs[1].State != "unauthorized" {
		t.Errorf("unexpected second device: %+v", devs[1])
	}
}

func TestParseWindowDump(t *testing.T) {
	sample := `
  Window #2 Window{a1b2c3 u0 com.bad.popupad/com.bad.popupad.FullAdActivity}:
    mDisplayId=0 stackId=1
    mViewVisibility=0x0 mHasSurface=true
    ty=APPLICATION_OVERLAY fl=0x1000008
    TYPE_APPLICATION_OVERLAY
  mCurrentFocus=Window{d4e5f6 u0 com.bad.popupad/com.bad.popupad.FullAdActivity}
`
	fgPkg, fgAct, overlays, _ := parseWindowDump(sample)
	if fgPkg != "com.bad.popupad" {
		t.Errorf("expected foreground pkg com.bad.popupad, got %q", fgPkg)
	}
	if fgAct != "com.bad.popupad/com.bad.popupad.FullAdActivity" {
		t.Errorf("unexpected foreground act: %q", fgAct)
	}
	if !reflect.DeepEqual(overlays, []string{"com.bad.popupad"}) {
		t.Errorf("expected overlay [com.bad.popupad], got %v", overlays)
	}
}

func TestParseActivityDump(t *testing.T) {
	sample := `
  topResumedActivity=ActivityRecord{9a8b7c u0 com.super.cleaner/.AdInterstitialActivity t412}
`
	pkg, comp, _ := parseActivityDump(sample)
	if pkg != "com.super.cleaner" || comp != "com.super.cleaner/.AdInterstitialActivity" {
		t.Errorf("unexpected activity dump parse: pkg=%q comp=%q", pkg, comp)
	}
}

func TestParsePackagesWithInstaller(t *testing.T) {
	sample := `package:com.facebook.katana installer=com.android.vending
package:com.hidden.adware installer=null
package:com.sideload.junk installer=com.google.android.packageinstaller
`
	pkgs := parsePackagesWithInstaller(sample)
	if pkgs["com.facebook.katana"] != "com.android.vending" {
		t.Errorf("unexpected facebook installer: %q", pkgs["com.facebook.katana"])
	}
	if pkgs["com.hidden.adware"] != "null" {
		t.Errorf("unexpected hidden adware installer: %q", pkgs["com.hidden.adware"])
	}
	if pkgs["com.sideload.junk"] != "com.google.android.packageinstaller" {
		t.Errorf("unexpected sideload installer: %q", pkgs["com.sideload.junk"])
	}
}

func TestParseAccessibilityAndAdmins(t *testing.T) {
	acc := parseAccessibilityServices("com.evil.blocker/.AccService:com.other.app/com.other.Svc")
	if len(acc) != 2 || acc[0] != "com.evil.blocker/.AccService" {
		t.Errorf("unexpected accessibility list: %v", acc)
	}

	adminDump := `
  Enabled Device Admins (User 0, provisioningState: 0):
    ComponentInfo{com.evil.locker/com.evil.locker.AdminReceiver}:
      policies: force-lock
  mPasswordOwner=-1
`
	admins := parseDeviceAdmins(adminDump)
	if !reflect.DeepEqual(admins, []string{"com.evil.locker/com.evil.locker.AdminReceiver"}) {
		t.Errorf("unexpected admins: %v", admins)
	}
}

func TestScoreAdwareRisk(t *testing.T) {
	ad := PackageEntry{
		PackageName:     "com.super.cleaner.adpush",
		Installer:       "null",
		IsSystem:        false,
		HasOverlay:      true,
		HasAccessib:     true,
		LauncherChecked: true,
		HasLauncherIcon: false,
		IsSideloaded:    true,
	}
	score, level, reasons := scoreAdwareRisk(&ad)
	if level != "critical" || score < 70 || len(reasons) < 4 {
		t.Errorf("expected critical risk for adware, got score=%d level=%s reasons=%v", score, level, reasons)
	}

	sys := PackageEntry{
		PackageName: "com.android.systemui",
		IsSystem:    true,
		IsCritical:  true,
		HasOverlay:  true,
	}
	sScore, sLevel, _ := scoreAdwareRisk(&sys)
	if sScore != 0 || sLevel != "safe" {
		t.Errorf("expected safe score for critical system app, got %d %s", sScore, sLevel)
	}
}

func TestValidatePackageName(t *testing.T) {
	if err := validatePackageName("com.example.my_app-1"); err != nil {
		t.Errorf("expected valid package name, got err: %v", err)
	}
	for _, bad := range []string{"", "com.a; rm -rf /", "pkg name", "../etc"} {
		if err := validatePackageName(bad); err == nil {
			t.Errorf("expected error for invalid package name %q", bad)
		}
	}
}

func TestMatchKnownAdware(t *testing.T) {
	if ok, cat := matchKnownAdware("com.cleanmaster.mguard"); !ok || cat == "" {
		t.Errorf("expected com.cleanmaster.mguard to match known adware")
	}
	if ok, _ := matchKnownAdware("com.noxgroup.app.cleaner"); !ok {
		t.Errorf("expected com.noxgroup.app.cleaner to match known adware")
	}
	for _, safe := range []string{"com.whatsapp", "com.facebook.katana", "com.google.android.youtube"} {
		if ok, cat := matchKnownAdware(safe); ok {
			t.Errorf("false positive on %s (%s)", safe, cat)
		}
	}
}

func TestParsePMPaths(t *testing.T) {
	out := `package:/data/app/~~abc/com.example.app/base.apk
package:/data/app/~~abc/com.example.app/split_config.arm64_v8a.apk
`
	paths := parsePMPaths(out)
	if len(paths) != 2 || paths[0] != "/data/app/~~abc/com.example.app/base.apk" {
		t.Errorf("unexpected parsed APK paths: %v", paths)
	}
}

func TestParseDeviceWiFiIPAndHostPort(t *testing.T) {
	routeSample := `192.168.1.0/24 dev wlan0 proto kernel scope link src 192.168.1.42`
	if ip := parseDeviceWiFiIP(routeSample); ip != "192.168.1.42" {
		t.Errorf("expected 192.168.1.42 from ip route, got %q", ip)
	}

	addrSample := `    inet 10.0.0.25/24 brd 10.0.0.255 scope global wlan0`
	if ip := parseDeviceWiFiIP(addrSample); ip != "10.0.0.25" {
		t.Errorf("expected 10.0.0.25 from ip addr, got %q", ip)
	}

	got, err := validateHostPort("192.168.1.42")
	if err != nil || got != "192.168.1.42:5555" {
		t.Errorf("expected default :5555, got %q err=%v", got, err)
	}
	if _, err := validateHostPort("192.168.1.1; rm -rf /"); err == nil {
		t.Errorf("expected injection hostPort to fail")
	}
}

