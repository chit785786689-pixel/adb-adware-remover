package main

import "testing"

func TestParseGetPropAndExtractDeviceInfo(t *testing.T) {
	sample := `
[ro.product.brand]: [Xiaomi]
[ro.product.model]: [23021RAA2Y]
[ro.product.marketname]: [Redmi Note 12]
[ro.product.device]: [tapas]
[ro.build.version.release]: [14]
[ro.build.version.sdk]: [34]
[ro.build.version.security_patch]: [2025-02-01]
[ro.mi.os.version.name]: [OS1.0]
[ro.build.version.incremental]: [OS1.0.5.0.UMTMIXM]
[ro.soc.manufacturer]: [Qualcomm]
[ro.soc.model]: [SM6225]
[ro.board.platform]: [bengal]
[ro.hardware]: [qcom]
[ro.product.cpu.abi]: [arm64-v8a]
[sys.boot_completed]: [1]
[ro.serialno]: [ABC1234567]
[ro.boot.flash.locked]: [1]
`
	battSample := `
Current Battery Service state:
  AC powered: false
  USB powered: true
  level: 82
  scale: 100
  temperature: 345
`
	props := parseGetPropOutput(sample)
	info := extractDetailedDeviceInfo(props, battSample, false)

	if info.Brand != "Xiaomi" || info.Model != "23021RAA2Y" || info.MarketName != "Redmi Note 12" {
		t.Errorf("unexpected identity: %+v", info)
	}
	if info.AndroidVersion != "14" || info.SDKVersion != "34" {
		t.Errorf("unexpected Android version: %s / %s", info.AndroidVersion, info.SDKVersion)
	}
	if info.OSVersion != "HyperOS OS1.0 (OS1.0.5.0.UMTMIXM)" {
		t.Errorf("unexpected OS version: %q", info.OSVersion)
	}
	if info.Chipset != "Qualcomm SM6225 / bengal" {
		t.Errorf("unexpected chipset: %q", info.Chipset)
	}
	if info.BootCompleted != "1" {
		t.Errorf("expected boot_completed=1, got %q", info.BootCompleted)
	}
	if info.BatteryLevel != "82%" || info.BatteryTemp != "34.5°C" {
		t.Errorf("unexpected battery: %s / %s", info.BatteryLevel, info.BatteryTemp)
	}
	if info.BootloaderLock != "Locked" {
		t.Errorf("expected Locked bootloader, got %q", info.BootloaderLock)
	}
}
