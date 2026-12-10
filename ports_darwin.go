package main

import "path/filepath"

// Ports USB série candidats (Mac). La T-Watch S3 apparaît en /dev/cu.usbmodem…
// (l'énumération par identifiant USB demanderait cgo : la vérification se fait à la connexion, puce ESP32-S3 attendue).
func listUSBPorts() []string {
	m, _ := filepath.Glob("/dev/cu.usbmodem*")
	return m
}
