// Installation des montres par USB (page /install).
// Tant que la page est ouverte, StageWatch surveille les ports USB : chaque montre branchée reçoit le firmware
// de base (firmware/install/, embarqué dans l'app) et les réseaux Wi-Fi saisis dans la page.
// Les mots de passe ne sont jamais dans le firmware : ils restent dans stagewatch-config.json, sur ce laptop.
// Ensuite, les mises à jour se font sans câble (⚙ Réglages montres).
package main

import (
	"embed"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed firmware/install/*.bin
var installFS embed.FS

type WiFiNet struct {
	SSID string `json:"ssid"`
	Pass string `json:"pass"`
}

type installJob struct {
	Port  string    `json:"port"`
	Phase string    `json:"phase"` // connect, flash, done, error
	Pct   int       `json:"pct"`
	Msg   string    `json:"msg"`
	MAC   string    `json:"mac,omitempty"`
	At    int64     `json:"at"`
	gone  time.Time // débranchée depuis
}

type installer struct {
	h         *Hub
	mu        sync.Mutex
	jobs      map[string]*installJob
	installed map[string]time.Time // MAC -> fin de l'installation (évite de réinstaller au redémarrage)
	images    []flashRegion        // bootloader, table des partitions, otadata, application
	cfgOffset uint32               // début de la partition ffat : bloc de réglages lu par le firmware
	version   string
	loadErr   string
}

// Table des partitions ESP32 : entrées de 32 octets (AA 50, type, sous-type, adresse, taille, nom…)
func findPartition(table []byte, typ, sub byte) (uint32, bool) {
	for i := 0; i+32 <= len(table); i += 32 {
		e := table[i:]
		if e[0] != 0xAA || e[1] != 0x50 {
			break
		}
		if e[2] == typ && e[3] == sub {
			return binary.LittleEndian.Uint32(e[4:]), true
		}
	}
	return 0, false
}

func newInstaller(h *Hub) *installer {
	in := &installer{h: h, jobs: map[string]*installJob{}, installed: map[string]time.Time{}}
	read := func(name string) []byte {
		b, err := installFS.ReadFile("firmware/install/" + name)
		if err != nil && in.loadErr == "" {
			in.loadErr = "fichier manquant dans l'app : " + name
		}
		return b
	}
	boot, table, otadata, app := read("bootloader.bin"), read("partitions.bin"), read("boot_app0.bin"), read("firmware.bin")
	if in.loadErr != "" {
		return in
	}
	appOff, ok1 := findPartition(table, 0x00, 0x10) // app0
	otaOff, ok2 := findPartition(table, 0x01, 0x00) // otadata
	fatOff, ok3 := findPartition(table, 0x01, 0x81) // ffat
	if !ok1 || !ok2 || !ok3 {
		in.loadErr = "table des partitions inattendue"
		return in
	}
	in.cfgOffset = fatOff
	in.version = fwVersion(app)
	in.images = []flashRegion{
		{"démarrage", 0x0, boot},
		{"partitions", 0x8000, table},
		{"sélection", otaOff, otadata},
		{"firmware", appOff, app},
	}
	return in
}

// Bloc de réglages lu une fois par le firmware au démarrage (applyInstallConfig dans firmware/src/main.cpp), puis effacé.
// "SWCF" | version 1 | nombre | 3 x (nom 33 octets + mot de passe 65 octets, terminés par 0) | CRC32 (IEEE)
const cfgNetSize = 33 + 65

func wifiBlock(nets []WiFiNet) []byte {
	b := make([]byte, 6+3*cfgNetSize+4)
	copy(b, "SWCF")
	b[4] = 1
	b[5] = byte(min(len(nets), 3))
	for i, n := range nets {
		if i >= 3 {
			break
		}
		o := 6 + i*cfgNetSize
		copy(b[o:o+32], n.SSID)
		copy(b[o+33:o+33+64], n.Pass)
	}
	binary.LittleEndian.PutUint32(b[len(b)-4:], crc32.ChecksumIEEE(b[:len(b)-4]))
	return b
}

// Surveillance des ports, tant qu'une page /install est ouverte
func (in *installer) run() {
	for range time.Tick(time.Second) {
		if in.h.installArmed() {
			in.tick(listUSBPorts())
		}
	}
}

func (in *installer) tick(ports []string) {
	nets := in.h.installNets()
	in.mu.Lock()
	now := time.Now()
	present := map[string]bool{}
	for _, p := range ports {
		present[p] = true
	}
	changed := false
	for p, j := range in.jobs {
		if present[p] {
			j.gone = time.Time{}
			continue
		}
		if j.Phase == "connect" || j.Phase == "flash" {
			continue // l'installation en cours verra l'erreur
		}
		// Débranchée depuis 5 s : on l'oublie (une montre qui redémarre revient en ~1 s)
		if j.gone.IsZero() {
			j.gone = now
		} else if now.Sub(j.gone) > 5*time.Second {
			delete(in.jobs, p)
			changed = true
		}
	}
	for _, p := range ports {
		if _, ok := in.jobs[p]; ok {
			continue
		}
		j := &installJob{Port: p, At: now.UnixMilli()}
		in.jobs[p] = j
		changed = true
		switch {
		case in.loadErr != "":
			j.Phase, j.Msg = "error", in.loadErr
		case len(nets) == 0:
			j.Phase, j.Msg = "error", "Ajoute d'abord au moins un Wi-Fi (en haut), puis Réessayer"
		default:
			j.Phase, j.Msg = "connect", "Connexion à la montre…"
			go in.install(j, nets)
		}
	}
	in.mu.Unlock()
	if changed {
		in.broadcast()
	}
}

func (in *installer) install(j *installJob, nets []WiFiNet) {
	regions := append(append([]flashRegion{}, in.images...), flashRegion{"Wi-Fi", in.cfgOffset, wifiBlock(nets)})
	last := -1
	skip := func(mac string) bool {
		in.mu.Lock()
		defer in.mu.Unlock()
		t, ok := in.installed[mac]
		return ok && mac != "" && time.Since(t) < 2*time.Minute
	}
	mac, skipped, err := flashWatch(j.Port, regions, skip, func(msg string, pct int) {
		in.mu.Lock()
		j.Msg, j.Pct = msg, pct
		if pct > 0 {
			j.Phase = "flash"
		}
		send := pct != last
		last = pct
		in.mu.Unlock()
		if send {
			in.broadcast()
		}
	})
	ssids := make([]string, len(nets))
	for i, n := range nets {
		ssids[i] = n.SSID
	}
	in.mu.Lock()
	j.MAC = mac
	switch {
	case err != nil:
		j.Phase, j.Msg = "error", "Échec : "+err.Error()
	case skipped:
		j.Phase, j.Msg = "done", "Déjà installée : débranche-la"
	default:
		in.installed[mac] = time.Now()
		j.Phase, j.Pct, j.Msg = "done", 100, "Installée (firmware "+in.version+") : débranche-la et branche la suivante"
	}
	in.mu.Unlock()
	in.h.mu.Lock()
	switch {
	case err != nil:
		in.h.logf("INSTALLATION USB sur %s : échec (%v)", j.Port, err)
	case !skipped:
		in.h.logf("INSTALLATION USB montre %s : OK, firmware %s, Wi-Fi %s", mac, in.version, strings.Join(ssids, ", "))
	}
	in.h.mu.Unlock()
	in.broadcast()
}

// Réessayer : on oublie la montre, elle sera reprise au prochain passage si elle est branchée
func (in *installer) retry(port string) {
	in.mu.Lock()
	if j, ok := in.jobs[port]; ok && (j.Phase == "error" || j.Phase == "done") {
		delete(in.jobs, port)
		if j.MAC != "" {
			delete(in.installed, j.MAC)
		}
	}
	in.mu.Unlock()
	in.broadcast()
}

// État envoyé aux pages /install (jamais les mots de passe)
func (in *installer) broadcast() {
	in.mu.Lock()
	jobs := make([]installJob, 0, len(in.jobs))
	for _, j := range in.jobs {
		jobs = append(jobs, *j)
	}
	in.mu.Unlock()
	sort.Slice(jobs, func(a, b int) bool { return jobs[a].At > jobs[b].At })
	in.h.mu.Lock()
	defer in.h.mu.Unlock()
	wifi := []map[string]any{}
	for _, n := range in.h.cfg.InstallWiFi {
		wifi = append(wifi, map[string]any{"ssid": n.SSID, "hasPass": n.Pass != ""})
	}
	b := enc(map[string]any{"type": "install", "fw": in.version, "error": in.loadErr, "wifi": wifi, "jobs": jobs})
	for c := range in.h.installers {
		c.push(b)
	}
}

// Enregistre les réseaux saisis dans la page. Mot de passe vide + keep : on garde celui déjà enregistré pour ce nom.
func (h *Hub) setInstallWiFi(list []netIn) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(list) > 3 {
		return fmt.Errorf("3 réseaux maximum")
	}
	old := map[string]string{}
	for _, n := range h.cfg.InstallWiFi {
		old[n.SSID] = n.Pass
	}
	nets := []WiFiNet{}
	for _, n := range list {
		ssid := strings.TrimSpace(n.SSID)
		if ssid == "" {
			continue
		}
		pass := n.Pass
		if n.Keep && pass == "" {
			pass = old[ssid]
		}
		if len(ssid) > 32 || len(pass) > 63 {
			return fmt.Errorf("nom (32) ou mot de passe (63) trop long")
		}
		if pass != "" && len(pass) < 8 {
			return fmt.Errorf("%s : mot de passe de 8 caractères minimum", ssid)
		}
		nets = append(nets, WiFiNet{ssid, pass})
	}
	h.cfg.InstallWiFi = nets
	h.saveCfg()
	names := make([]string, len(nets))
	for i, n := range nets {
		names[i] = n.SSID
	}
	h.logf("RÉGLAGE Wi-Fi de l'installation USB : %s", strings.Join(names, ", "))
	return nil
}

func (h *Hub) installNets() []WiFiNet {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]WiFiNet{}, h.cfg.InstallWiFi...)
}

func (h *Hub) installArmed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.installers) > 0
}

// Après un changement de Wi-Fi : les montres en échec (ex. « ajoute d'abord un Wi-Fi ») sont reprises
func (in *installer) retryErrors() {
	in.mu.Lock()
	for p, j := range in.jobs {
		if j.Phase == "error" {
			delete(in.jobs, p)
		}
	}
	in.mu.Unlock()
	in.broadcast()
}
