//go:build !windows

package main

import (
	"errors"
	"path/filepath"
	"strings"
)

func ListSerialPorts() ([]SerialPortInfo, error) {
	out := make([]SerialPortInfo, 0)
	for _, pat := range []string{"/dev/ttyACM*", "/dev/ttyUSB*"} {
		matches, _ := filepath.Glob(pat)
		for _, m := range matches {
			out = append(out, SerialPortInfo{
				Port:      m,
				Name:      "USB Serial (" + m + ")",
				IsSamsung: strings.Contains(m, "ttyACM"),
			})
		}
	}
	return out, nil
}

func SendSamsungDownloadMode(port string) (string, error) {
	return "", errors.New("Samsung USB Modem COM -> Download Mode is supported on Windows PCs with Samsung USB Driver")
}
