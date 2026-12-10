//go:build !windows

package main

import "fmt"

// Titre de la fenêtre Terminal (séquence d'échappement OSC 0)
func setConsoleTitle(t string) { fmt.Printf("\033]0;%s\007", t) }
