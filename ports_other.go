//go:build !darwin

package main

import (
	"strings"

	"go.bug.st/serial/enumerator"
)

// Ports USB série des puces Espressif (identifiant USB 303A), ex. COM5 sous Windows
func listUSBPorts() []string {
	ps, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil
	}
	var out []string
	for _, p := range ps {
		if p.IsUSB && strings.EqualFold(p.VID, "303A") {
			out = append(out, p.Name)
		}
	}
	return out
}
