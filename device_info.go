package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

type DetailedDeviceInfo struct {
	Brand          string            `json:"brand"`
	Model          string            `json:"model"`
	MarketName     string            `json:"marketName"`
	DeviceCodename string            `json:"deviceCodename"`
	AndroidVersion string            `json:"androidVersion"`
	SDKVersion     string            `json:"sdkVersion"`
	SecurityPatch  string            `json:"securityPatch"`
	OSVersion      string            `json:"osVersion"`
	BuildDisplayID string            `json:"buildDisplayId"`
	Chipset        string            `json:"chipset"`
	BoardPlatform  string            `json:"boardPlatform"`
	Hardware       string            `json:"hardware"`
	CPUABI         string            `json:"cpuAbi"`
	BootCompleted  string            `json:"bootCompleted"`
	SerialNo       string            `json:"serialNo"`
	BootloaderLock string            `json:"bootloaderLock"`
	BatteryLevel   string            `json:"batteryLevel"`
	BatteryTemp    string            `json:"batteryTemp"`
	IsRooted       bool              `json:"isRooted"`
	PropCount      int               `json:"propCount"`
	Props          map[string]string `json:"props"`
}

var getpropLineRe = regexp.MustCompile(`^\[([^\]]+)\]:\s*\[(.*)\]$`)

func parseGetPropOutput(out string) map[string]string {
	props := make(map[string]string)
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if m := getpropLineRe.FindStringSubmatch(line); len(m) == 3 {
			props[strings.TrimSpace(m[1])] = strings.TrimSpace(m[2])
		}
	}
	return props
}

func firstProp(props map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(props[k]); v != "" {
			return v
		}
	}
	return ""
}

func detectOSVersion(props map[string]string) string {
	// Xiaomi HyperOS / MIUI
	if v := firstProp(props, "ro.mi.os.version.name"); v != "" {
		inc := firstProp(props, "ro.mi.os.version.incremental", "ro.build.version.incremental")
		if inc != "" {
			return fmt.Sprintf("HyperOS %s (%s)", v, inc)
		}
		return "HyperOS " + v
	}
	if v := firstProp(props, "ro.miui.ui.version.name"); v != "" {
		inc := firstProp(props, "ro.build.version.incremental")
		if inc != "" {
			return fmt.Sprintf("MIUI %s (%s)", v, inc)
		}
		return "MIUI " + v
	}
	// Samsung One UI
	if v := firstProp(props, "ro.build.version.oneui"); v != "" {
		return "One UI (" + v + ")"
	}
	// Oppo / Realme / OnePlus ColorOS / OxygenOS
	if v := firstProp(props, "ro.build.version.oplusrom", "ro.build.version.opporom"); v != "" {
		return "ColorOS " + v
	}
	if v := firstProp(props, "ro.rom.version"); v != "" && strings.Contains(strings.ToLower(v), "oxygen") {
		return v
	}
	// Vivo Funtouch / OriginOS
	if v := firstProp(props, "ro.vivo.os.build.display.id", "ro.vivo.os.version"); v != "" {
		return "Funtouch / OriginOS " + v
	}
	// Huawei / Honor EMUI / MagicOS
	if v := firstProp(props, "ro.build.version.magic", "ro.build.version.emui"); v != "" {
		return v
	}
	// Tecno / Infinix / Itel HiOS / XOS
	if v := firstProp(props, "ro.os_product.version", "ro.tr_product.version"); v != "" {
		return v
	}
	// Fallback: Build display ID
	if v := firstProp(props, "ro.build.display.id", "ro.build.version.incremental"); v != "" {
		return v
	}
	return "-"
}

func detectChipset(props map[string]string) string {
	socMfg := firstProp(props, "ro.soc.manufacturer")
	socModel := firstProp(props, "ro.soc.model")
	mtk := firstProp(props, "ro.mediatek.platform")
	plat := firstProp(props, "ro.board.platform")
	hw := firstProp(props, "ro.hardware.chipname", "ro.hardware")

	var parts []string
	if socMfg != "" && socModel != "" {
		parts = append(parts, socMfg+" "+socModel)
	} else if socModel != "" {
		parts = append(parts, socModel)
	}
	if mtk != "" && !strings.Contains(strings.ToLower(strings.Join(parts, " ")), strings.ToLower(mtk)) {
		parts = append(parts, mtk)
	}
	if plat != "" && !strings.Contains(strings.ToLower(strings.Join(parts, " ")), strings.ToLower(plat)) {
		parts = append(parts, plat)
	}
	if len(parts) == 0 && hw != "" {
		parts = append(parts, hw)
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " / ")
}

func parseBatteryDump(out string) (level, temp string) {
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "level:") {
			level = strings.TrimSpace(strings.TrimPrefix(line, "level:")) + "%"
		} else if strings.HasPrefix(line, "temperature:") {
			rawT := strings.TrimSpace(strings.TrimPrefix(line, "temperature:"))
			var tenths int
			if _, err := fmt.Sscanf(rawT, "%d", &tenths); err == nil && tenths > 0 {
				temp = fmt.Sprintf("%.1f°C", float64(tenths)/10.0)
			}
		}
	}
	return
}

func extractDetailedDeviceInfo(props map[string]string, batteryOut string, isRooted bool) *DetailedDeviceInfo {
	lockState := "Unknown"
	flashLocked := firstProp(props, "ro.boot.flash.locked")
	verified := firstProp(props, "ro.boot.verifiedbootstate")
	switch {
	case flashLocked == "1" || verified == "green":
		lockState = "Locked"
	case flashLocked == "0" || verified == "orange":
		lockState = "Unlocked"
	}

	battLevel, battTemp := parseBatteryDump(batteryOut)
	bootDone := firstProp(props, "sys.boot_completed")
	if bootDone == "" {
		bootDone = "0"
	}

	return &DetailedDeviceInfo{
		Brand:          firstProp(props, "ro.product.brand", "ro.product.vendor.brand"),
		Model:          firstProp(props, "ro.product.model", "ro.product.vendor.model"),
		MarketName:     firstProp(props, "ro.product.marketname", "ro.product.vendor.marketname", "ro.product.odm.marketname", "ro.config.marketing_name"),
		DeviceCodename: firstProp(props, "ro.product.device", "ro.product.name"),
		AndroidVersion: firstProp(props, "ro.build.version.release"),
		SDKVersion:     firstProp(props, "ro.build.version.sdk"),
		SecurityPatch:  firstProp(props, "ro.build.version.security_patch"),
		OSVersion:      detectOSVersion(props),
		BuildDisplayID: firstProp(props, "ro.build.display.id"),
		Chipset:        detectChipset(props),
		BoardPlatform:  firstProp(props, "ro.board.platform"),
		Hardware:       firstProp(props, "ro.hardware"),
		CPUABI:         firstProp(props, "ro.product.cpu.abi"),
		BootCompleted:  bootDone,
		SerialNo:       firstProp(props, "ro.serialno", "ro.boot.serialno"),
		BootloaderLock: lockState,
		BatteryLevel:   battLevel,
		BatteryTemp:    battTemp,
		IsRooted:       isRooted,
		PropCount:      len(props),
		Props:          props,
	}
}

func (m *ADBManager) GetDetailedDeviceInfo(serial string) (*DetailedDeviceInfo, error) {
	propOut, err := m.Shell(serial, 12*time.Second, "getprop")
	if err != nil {
		return nil, fmt.Errorf("adb shell getprop failed: %v (%s)", err, propOut)
	}
	props := parseGetPropOutput(propOut)
	battOut, _ := m.Shell(serial, 6*time.Second, "dumpsys", "battery")
	isRooted := m.CheckRoot(serial)
	return extractDetailedDeviceInfo(props, battOut, isRooted), nil
}
