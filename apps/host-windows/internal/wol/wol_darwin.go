//go:build darwin

package wol

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var wompRe = regexp.MustCompile(`(?m)^\s*womp\s+(\d+)`)

func detectPlatform() Info {
	mac, name, isEth := firstPhysicalMAC()
	info := Info{
		MAC:         mac,
		AdapterName: name,
		IsEthernet:  isEth,
		BoardVendor: "Apple",
		BoardModel:  "Mac",
		BIOSHint:    biosHintForVendor("Apple"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "/usr/bin/pmset", "-g").Output(); err == nil {
		if m := wompRe.FindStringSubmatch(string(out)); len(m) == 2 {
			v := strings.TrimSpace(m[1]) == "1"
			info.NICWolEnabled = &v
			if !v {
				info.Issues = append(info.Issues, "Su macOS «Risveglia per accesso di rete» (womp) è disattivato.")
			}
		}
	}
	if info.MAC == "" {
		info.Issues = append(info.Issues, "Nessuna interfaccia di rete attiva rilevata.")
	}

	nicOK := info.NICWolEnabled == nil || *info.NICWolEnabled
	info.Ready = info.MAC != "" && nicOK
	return info
}
