// Setups : préparer un spectacle à l'avance (noms, photos, musicien, nombre de montres affichées, titre de la page public,
// banque d'émoticônes active).
// Chaque setup est un fichier JSON autonome (photos incluses) dans setups/ : le même fichier sert à l'export/import
// pour passer d'un ordinateur à l'autre.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type setupWatch struct {
	ID       int    `json:"id"`
	Name     string `json:"name,omitempty"`
	Musician bool   `json:"musician,omitempty"`
	Photo    string `json:"photo,omitempty"` // data:image/…;base64,…
}

type setupFile struct {
	App     string       `json:"app"` // "improlex"
	Version int          `json:"version"`
	Name    string       `json:"name"`
	Saved   int64        `json:"saved"`
	Count   int          `json:"count"`
	Title   string       `json:"title,omitempty"`
	Watches []setupWatch `json:"watches"`
	// Banque d'émoticônes active : par son id, sinon par son nom (setup importé d'un autre ordinateur)
	EmoBank     string `json:"emoBank,omitempty"`
	EmoBankName string `json:"emoBankName,omitempty"`
}

var unsafeChars = regexp.MustCompile(`[^\p{L}\p{N} _\-]+`)

func (h *Hub) setupsDir() string { return filepath.Join(h.dataDir, "setups") }

func (h *Hub) setupPath(name string) (string, error) {
	slug := strings.TrimSpace(unsafeChars.ReplaceAllString(name, "_"))
	if slug == "" || len([]rune(name)) > 60 {
		return "", fmt.Errorf("nom de setup invalide")
	}
	return filepath.Join(h.setupsDir(), slug+".json"), nil
}

// Nom du setup déjà enregistré dans ce fichier ("" : aucun)
func existingSetupName(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	if s, err := readSetup(b); err == nil {
		return s.Name
	}
	return filepath.Base(p)
}

func readSetup(b []byte) (*setupFile, error) {
	var s setupFile
	if err := json.Unmarshal(b, &s); err != nil || s.App != "improlex" || strings.TrimSpace(s.Name) == "" {
		return nil, fmt.Errorf("ce fichier n'est pas un setup Improlex")
	}
	return &s, nil
}

// Setup à partir de la configuration actuelle (à appeler avec h.mu verrouillé)
func (h *Hub) currentSetupLocked(name string) *setupFile {
	s := &setupFile{App: "improlex", Version: 1, Name: name, Saved: time.Now().UnixMilli(), Count: h.count(), Title: h.cfg.PublicTitle,
		EmoBank: h.emo.active, EmoBankName: h.emo.activeBank().Name}
	for id := 1; id <= maxWatches; id++ {
		sw := setupWatch{ID: id, Name: h.cfg.Names[strconv.Itoa(id)], Musician: h.isMusician(id)}
		if b, err := os.ReadFile(h.photoPath(id)); err == nil {
			sw.Photo = "data:" + http.DetectContentType(b) + ";base64," + base64.StdEncoding.EncodeToString(b)
		}
		if sw.Name != "" || sw.Musician || sw.Photo != "" {
			s.Watches = append(s.Watches, sw)
		}
	}
	return s
}

// Applique un setup : remplace noms, photos, musicien, nombre de montres, titre et banque d'émoticônes active
// (à appeler avec h.mu verrouillé). Renvoie un avertissement si la banque du setup n'existe plus.
func (h *Hub) applySetupLocked(s *setupFile) (warn string) {
	byID := map[int]setupWatch{}
	for _, w := range s.Watches {
		byID[w.ID] = w
	}
	_ = os.MkdirAll(filepath.Join(h.dataDir, "photos"), 0o755)
	h.cfg.Musicians = nil
	for id := 1; id <= maxWatches; id++ {
		key, sw := strconv.Itoa(id), byID[id]
		delete(h.cfg.Names, key)
		if name := []rune(strings.TrimSpace(sw.Name)); len(name) > 0 {
			h.cfg.Names[key] = string(name[:min(len(name), 40)])
		}
		delete(h.cfg.Photos, key)
		_ = os.Remove(h.photoPath(id))
		if i := strings.Index(sw.Photo, ";base64,"); strings.HasPrefix(sw.Photo, "data:image/") && i > 0 {
			if b, err := base64.StdEncoding.DecodeString(sw.Photo[i+8:]); err == nil && len(b) < 5<<20 && isImage(b) {
				if writeAtomic(h.photoPath(id), b) == nil {
					h.cfg.Photos[key] = time.Now().UnixMilli() + int64(id)
				}
			}
		}
		h.setMusician(id, sw.Musician)
		w := h.watches[id]
		w.Name, w.Photo = h.nameOf(id), h.photoOf(id)
	}
	h.cfg.Count = max(1, min(maxWatches, s.Count))
	h.cfg.PublicTitle = s.Title
	h.saveCfg()
	if s.EmoBank != "" || s.EmoBankName != "" {
		bk := h.emo.bank(s.EmoBank)
		for i := range h.emo.banks {
			if bk == nil && s.EmoBankName != "" && h.emo.banks[i].Name == s.EmoBankName {
				bk = &h.emo.banks[i]
			}
		}
		switch {
		case bk == nil:
			warn = "banque d'émoticônes « " + s.EmoBankName + " » introuvable : banque active inchangée"
		case bk.ID != h.emo.active:
			h.emo.active = bk.ID
			h.logf("BANQUE active : %s (setup)", bk.Name)
			h.emoChangedLocked()
		}
	}
	return warn
}

func isImage(b []byte) bool {
	ct := http.DetectContentType(b)
	return ct == "image/jpeg" || ct == "image/png" || ct == "image/webp"
}

// /api/setups : GET liste ; POST {action: save|load|delete|reset, name} ; GET ?export=nom ; POST ?import (corps = fichier)
func (h *Hub) serveSetupsAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fail := func(code int, msg string) { w.WriteHeader(code); w.Write(enc(map[string]string{"error": msg})) }
	_ = os.MkdirAll(h.setupsDir(), 0o755)

	if name := r.URL.Query().Get("export"); name != "" {
		p, err := h.setupPath(name)
		if err != nil {
			fail(400, err.Error())
			return
		}
		b, err := os.ReadFile(p)
		if err != nil {
			fail(404, "setup introuvable")
			return
		}
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape("Improlex - "+name+".json"))
		w.Write(b)
		return
	}
	if r.Method == http.MethodPost && r.URL.Query().Has("import") {
		b, err := io.ReadAll(io.LimitReader(r.Body, 80<<20))
		if err != nil {
			fail(400, "fichier illisible")
			return
		}
		s, err := readSetup(b)
		if err != nil {
			fail(400, err.Error())
			return
		}
		p, err := h.setupPath(s.Name)
		if err != nil {
			fail(400, err.Error())
			return
		}
		if old := existingSetupName(p); old != "" && !r.URL.Query().Has("replace") {
			fail(409, "un setup « "+old+" » existe déjà")
			return
		}
		if err := writeAtomic(p, b); err != nil {
			fail(500, "écriture impossible")
			return
		}
		h.mu.Lock()
		h.logf("SETUP importé : %s", s.Name)
		h.mu.Unlock()
		w.Write(enc(map[string]string{"name": s.Name}))
		return
	}
	if r.Method == http.MethodPost {
		var in struct{ Action, Name string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			fail(400, "requête invalide")
			return
		}
		in.Name = strings.TrimSpace(in.Name)
		if in.Action == "reset" { // tout remettre à zéro : 8 montres « Participant 1..8 », sans photo ni musicien
			h.mu.Lock()
			h.applySetupLocked(&setupFile{Count: defaultCount})
			h.logf("SETUP remis à zéro (%d montres, noms par défaut, sans photo)", defaultCount)
			h.pushState()
			h.mu.Unlock()
			w.Write([]byte(`{}`))
			return
		}
		p, err := h.setupPath(in.Name)
		if err != nil {
			fail(400, err.Error())
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		switch in.Action {
		case "save":
			// Même nom : mise à jour. Nom différent qui donne le même fichier (« 12/12 » et « 12_12 ») : refusé
			if old := existingSetupName(p); old != "" && old != in.Name {
				fail(409, "nom trop proche du setup « "+old+" » : choisis un autre nom")
				return
			}
			b, _ := json.MarshalIndent(h.currentSetupLocked(in.Name), "", " ")
			if err := writeAtomic(p, b); err != nil {
				fail(500, "écriture impossible")
				return
			}
			h.logf("SETUP enregistré : %s", in.Name)
		case "load":
			b, err := os.ReadFile(p)
			if err != nil {
				fail(404, "setup introuvable")
				return
			}
			s, err := readSetup(b)
			if err != nil {
				fail(400, err.Error())
				return
			}
			warn := h.applySetupLocked(s)
			h.logf("SETUP chargé : %s (%d montres affichées)", s.Name, h.count())
			h.pushState()
			w.Write(enc(map[string]string{"warn": warn}))
			return
		case "delete":
			_ = os.Remove(p)
			h.logf("SETUP supprimé : %s", in.Name)
		default:
			fail(400, "action inconnue")
			return
		}
		w.Write([]byte(`{}`))
		return
	}
	// Liste
	type item struct {
		Name  string `json:"name"`
		Saved int64  `json:"saved"`
		Count int    `json:"count"`
		Bank  string `json:"bank,omitempty"`
	}
	list := []item{}
	files, _ := filepath.Glob(filepath.Join(h.setupsDir(), "*.json"))
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil {
			if s, err := readSetup(b); err == nil {
				list = append(list, item{s.Name, s.Saved, s.Count, s.EmoBankName})
			}
		}
	}
	sort.Slice(list, func(a, b int) bool { return list[a].Saved > list[b].Saved })
	w.Write(enc(list))
}
