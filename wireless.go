package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	validHostPortRe = regexp.MustCompile(`^[0-9a-zA-Z.:_-]+$`)
	validPairCodeRe = regexp.MustCompile(`^[0-9]{4,12}$`)
	ipv4Re          = regexp.MustCompile(`\b((?:[0-9]{1,3}\.){3}[0-9]{1,3})\b`)
)

func validateHostPort(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" || len(addr) > 128 || !validHostPortRe.MatchString(addr) {
		return "", fmt.Errorf("IP:Port ပုံစံ မမှန်ပါ (%q) — ဥပမာ 192.168.1.15:5555", addr)
	}
	if !strings.Contains(addr, ":") {
		addr = addr + ":5555"
	}
	return addr, nil
}

// WirelessPair pairs an Android 11+ device via `adb pair <ip:port> <code >`.
func (m *ADBManager) WirelessPair(hostPort, code string) (string, error) {
	addr, err := validateHostPort(hostPort)
	if err != nil {
		return "", err
	}
	code = strings.TrimSpace(code)
	if !validPairCodeRe.MatchString(code) {
		return "", errors.New("Pairing Code သည် ဂဏန်း ၆ လုံး ဖြစ်ရပါမည်")
	}
	out, err := m.Run(20*time.Second, "pair", addr, code)
	if err != nil || strings.Contains(strings.ToLower(out), "failed") {
		return out, fmt.Errorf("pair failed: %s", out)
	}
	return out, nil
}

// WirelessConnect connects to a wireless ADB device via `adb connect <ip:port>`.
func (m *ADBManager) WirelessConnect(hostPort string) (string, error) {
	addr, err := validateHostPort(hostPort)
	if err != nil {
		return "", err
	}
	out, err := m.Run(15*time.Second, "connect", addr)
	lower := strings.ToLower(out)
	if err != nil || strings.Contains(lower, "unable to connect") || strings.Contains(lower, "failed") || strings.Contains(lower, "cannot connect") {
		return out, fmt.Errorf("connect failed: %s", out)
	}
	return out, nil
}

// WirelessDisconnect disconnects a specific hostPort or all wireless devices when empty.
func (m *ADBManager) WirelessDisconnect(hostPort string) (string, error) {
	hostPort = strings.TrimSpace(hostPort)
	if hostPort == "" {
		return m.Run(10*time.Second, "disconnect")
	}
	addr, err := validateHostPort(hostPort)
	if err != nil {
		return "", err
	}
	return m.Run(10*time.Second, "disconnect", addr)
}

// ExtractDeviceWiFiIP detects the phone's Wi-Fi IPv4 address from ip route / ip addr output.
func parseDeviceWiFiIP(out string) string {
	// Prefer "src <ip>" from `ip route`
	for _, line := range strings.Split(out, "\n") {
		if idx := strings.Index(line, "src "); idx >= 0 {
			rest := strings.TrimSpace(line[idx+4:])
			if m := ipv4Re.FindStringSubmatch(rest); len(m) == 2 && !strings.HasPrefix(m[1], "127.") {
				return m[1]
			}
		}
	}
	// Fallback: "inet <ip>/" from `ip -f inet addr show wlan0`
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "inet ") {
			if m := ipv4Re.FindStringSubmatch(line); len(m) == 2 && !strings.HasPrefix(m[1], "127.") {
				return m[1]
			}
		}
	}
	return ""
}

// EnableWirelessFromUSB switches a USB-connected phone into TCP/IP 5555 mode, detects its Wi-Fi IP, and connects.
func (m *ADBManager) EnableWirelessFromUSB(serial string) (ip string, output string, err error) {
	routeOut, _ := m.Shell(serial, 6*time.Second, "ip", "route")
	ip = parseDeviceWiFiIP(routeOut)
	if ip == "" {
		addrOut, _ := m.Shell(serial, 6*time.Second, "ip", "-f", "inet", "addr", "show", "wlan0")
		ip = parseDeviceWiFiIP(addrOut)
	}
	if ip == "" {
		return "", "", errors.New("ဖုန်း၏ Wi-Fi IP ရှာမတွေ့ပါ — ဖုန်းနှင့် PC ကို Wi-Fi တစ်ခုတည်းချိတ်ထားပါ")
	}

	tcpOut, tcpErr := m.RunDevice(serial, 10*time.Second, "tcpip", "5555")
	if tcpErr != nil {
		return ip, tcpOut, fmt.Errorf("adb tcpip 5555 failed: %v (%s)", tcpErr, tcpOut)
	}

	time.Sleep(1500 * time.Millisecond)
	connOut, connErr := m.WirelessConnect(ip + ":5555")
	combined := strings.TrimSpace(tcpOut + "\n" + connOut)
	return ip, combined, connErr
}
