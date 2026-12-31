package main

import (
	"regexp"
	"sort"
	"strings"
)

type SerialPortInfo struct {
	Port      string `json:"port"`
	Name      string `json:"name"`
	IsSamsung bool   `json:"isSamsung"`
}

var (
	comPortRe      = regexp.MustCompile(`\b(COM[0-9]+)\b`)
	validWinPortRe = regexp.MustCompile(`^COM[0-9]{1,3}$`)
)

func parseWindowsPnPPorts(names []string) []SerialPortInfo {
	seen := map[string]bool{}
	out := make([]SerialPortInfo, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		m := comPortRe.FindStringSubmatch(strings.ToUpper(name))
		if len(m) != 2 {
			continue
		}
		port := m[1]
		if seen[port] {
			continue
		}
		seen[port] = true
		lower := strings.ToLower(name)
		isSam := strings.Contains(lower, "samsung") || strings.Contains(lower, "modem")
		out = append(out, SerialPortInfo{
			Port:      port,
			Name:      name,
			IsSamsung: isSam,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsSamsung != out[j].IsSamsung {
			return out[i].IsSamsung
		}
		return out[i].Port < out[j].Port
	})
	return out
}
