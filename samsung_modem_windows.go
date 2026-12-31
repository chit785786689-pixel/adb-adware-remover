//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32Mod            = syscall.NewLazyDLL("kernel32.dll")
	procGetCommState       = kernel32Mod.NewProc("GetCommState")
	procSetCommState       = kernel32Mod.NewProc("SetCommState")
	procSetCommTimeouts    = kernel32Mod.NewProc("SetCommTimeouts")
	procPurgeComm          = kernel32Mod.NewProc("PurgeComm")
)

type winDCB struct {
	DCBlength  uint32
	BaudRate   uint32
	Flags      uint32
	wReserved  uint16
	XonLim     uint16
	XoffLim    uint16
	ByteSize   byte
	Parity     byte
	StopBits   byte
	XonChar    byte
	XoffChar   byte
	ErrorChar  byte
	EofChar    byte
	EvtChar    byte
	wReserved1 uint16
}

type winCommTimeouts struct {
	ReadIntervalTimeout         uint32
	ReadTotalTimeoutMultiplier  uint32
	ReadTotalTimeoutConstant    uint32
	WriteTotalTimeoutMultiplier uint32
	WriteTotalTimeoutConstant   uint32
}

func ListSerialPorts() ([]SerialPortInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	ps := `Get-CimInstance Win32_PnPEntity | Where-Object { $_.Name -match '\(COM\d+\)' } | Select-Object -ExpandProperty Name | ConvertTo-Json -Compress`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", ps)
	hideCmdWindow(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return []SerialPortInfo{}, nil
	}

	raw := strings.TrimSpace(out.String())
	if raw == "" || raw == "null" {
		return []SerialPortInfo{}, nil
	}

	var names []string
	if strings.HasPrefix(raw, "[") {
		_ = json.Unmarshal([]byte(raw), &names)
	} else {
		var single string
		if err := json.Unmarshal([]byte(raw), &single); err == nil && single != "" {
			names = []string{single}
		}
	}
	return parseWindowsPnPPorts(names), nil
}

// SendSamsungDownloadMode sends standard Samsung AT+FUS? over the selected Samsung USB Modem COM port
// to reboot the device into official Odin / Download Mode (useful when hardware volume buttons are broken).
func SendSamsungDownloadMode(port string) (string, error) {
	port = strings.ToUpper(strings.TrimSpace(port))
	if !validWinPortRe.MatchString(port) {
		return "", fmt.Errorf("COM Port မမှန်ပါ (%q) — ဥပမာ COM5", port)
	}

	devPath, err := syscall.UTF16PtrFromString(`\\.\` + port)
	if err != nil {
		return "", err
	}

	handle, err := syscall.CreateFile(
		devPath,
		syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		0,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return "", fmt.Errorf("%s ဖွင့်မရပါ (တခြား Software သုံးနေနိုင်သည် သို့မဟုတ် Samsung USB Driver မရှိသေးပါ): %v", port, err)
	}
	defer syscall.CloseHandle(handle)

	var dcb winDCB
	dcb.DCBlength = uint32(unsafe.Sizeof(dcb))
	r1, _, _ := procGetCommState.Call(uintptr(handle), uintptr(unsafe.Pointer(&dcb)))
	if r1 != 0 {
		dcb.BaudRate = 115200
		dcb.ByteSize = 8
		dcb.Parity = 0
		dcb.StopBits = 0
		dcb.Flags = 0x0001 | 0x0010 | 0x1000 // fBinary | fDtrControl=ENABLE | fRtsControl=ENABLE
		_, _, _ = procSetCommState.Call(uintptr(handle), uintptr(unsafe.Pointer(&dcb)))
	}

	timeouts := winCommTimeouts{
		ReadIntervalTimeout:         80,
		ReadTotalTimeoutMultiplier:  10,
		ReadTotalTimeoutConstant:    900,
		WriteTotalTimeoutMultiplier: 10,
		WriteTotalTimeoutConstant:   900,
	}
	_, _, _ = procSetCommTimeouts.Call(uintptr(handle), uintptr(unsafe.Pointer(&timeouts)))
	_, _, _ = procPurgeComm.Call(uintptr(handle), 0x000F)

	writeAT := func(at string) string {
		data := []byte(at)
		var written uint32
		_ = syscall.WriteFile(handle, data, &written, nil)
		time.Sleep(300 * time.Millisecond)
		buf := make([]byte, 1024)
		var n uint32
		_ = syscall.ReadFile(handle, buf, &n, nil)
		return strings.TrimSpace(string(buf[:n]))
	}

	rAt := writeAT("AT\r\n")
	rFus := writeAT("AT+FUS?\r\n")
	resp := strings.TrimSpace(rAt + "\n" + rFus)
	if resp == "" {
		resp = "Sent AT+FUS? to " + port + " (Phone should reboot into Download Mode if Samsung USB Modem is active)"
	}
	return resp, nil
}
