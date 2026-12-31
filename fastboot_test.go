package main

import "testing"

func TestParseFastbootDevicesAndGetVar(t *testing.T) {
	devOut := "R58N12345AB\tfastboot\nABCD9999\tfastbootd\n"
	devs := parseFastbootDevices(devOut)
	if len(devs) != 2 || devs[0].Serial != "R58N12345AB" || devs[1].Mode != "fastbootd" {
		t.Fatalf("unexpected fastboot devices: %+v", devs)
	}

	varOut := `(bootloader) product:lynx
(bootloader) variant:SM8450
(bootloader) version-bootloader:lynx-1.2-12345
(bootloader) current-slot:a
(bootloader) unlocked:yes
(bootloader) secure:yes
(bootloader) serialno:R58N12345AB
all: Done!
Finished. Total time: 0.042s
`
	info := parseFastbootGetVarAll(varOut)
	if info.Product != "lynx" || info.CurrentSlot != "a" || info.Unlocked != "yes" || info.Bootloader != "lynx-1.2-12345" {
		t.Errorf("unexpected fastboot getvar parse: %+v", info)
	}
}

func TestParseWindowsPnPPorts(t *testing.T) {
	names := []string{
		"Communications Port (COM1)",
		"SAMSUNG Mobile USB Modem #2 (COM7)",
		"USB Serial Device (COM4)",
	}
	ports := parseWindowsPnPPorts(names)
	if len(ports) != 3 {
		t.Fatalf("expected 3 ports, got %d", len(ports))
	}
	if ports[0].Port != "COM7" || !ports[0].IsSamsung {
		t.Errorf("expected Samsung COM7 sorted first, got %+v", ports[0])
	}
}
