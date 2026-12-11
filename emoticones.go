// Émoticônes : images 240 x 240 envoyées aux montres pendant le spectacle.
//
//   - Bibliothèque = toutes les images disponibles sur ce laptop : les 36 de base (figées, embarquées dans l'app,
//     dossier emoticones-base/) + les images importées depuis la Régie (dossier emoticones/ à côté de l'exécutable).
//   - Banques = groupes ordonnés de 36 cases au plus (case vide permise), indépendants des setups. La banque « Base »
//     est figée. Une seule banque active : sa grille s'affiche dans la Régie, et ses images sont chargées dans les montres.
//   - Montre : 36 emplacements réservés aux images de base + 50 pour les imports (cache, les plus anciennes sont
//     écrasées quand il faut de la place). Chaque image y est repérée par sa clé (empreinte de son contenu).
//     La montre télécharge ce qui lui manque (GET /emo/<clé>.bin) ; pendant le spectacle seule la clé est envoyée.
package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed emoticones-base/*.png emoticones-base/base.json
var emoBaseFS embed.FS

const (
	emoSize      = 240
	emoRawLen    = emoSize * emoSize * 2 // RGB565, octet de poids fort en premier (format du tampon d'écran de la montre)
	emoBaseSlots = 36                    // emplacements réservés aux images de base sur la montre
	emoImpSlots  = 50                    // emplacements pour les images importées
	emoBankMax   = 36                    // cases par banque (grille de 6 x 6)
	emoBaseBank  = "base"
	emoBasePref  = "base:"
	emoNameMax   = 30
	emoImportMax = 300 // garde-fou : images importées dans la bibliothèque
)

var emoKeyRe = regexp.MustCompile(`^[0-9a-f]{16}$`)

type emoImage struct {
	ID    string `json:"id"`  // "base:bien" pour la base, la clé pour un import
	Key   string `json:"key"` // empreinte du contenu affiché (16 hex) : seule chose que la montre connaît
	Name  string `json:"name"`
	Theme string `json:"theme,omitempty"`
	Base  bool   `json:"base,omitempty"`
	Added int64  `json:"added,omitempty"`
	png   []byte
	raw   []byte
}

type emoBank struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Items []string `json:"items"` // id d'image ; "" = case vide
	Base  bool     `json:"base,omitempty"`
}

// Fichier emoticones/emoticones.json (images importées, banques créées, banque active)
type emoFile struct {
	Imports []struct {
		Key   string `json:"key"`
		Name  string `json:"name"`
		Added int64  `json:"added"`
	} `json:"imports"`
	Banks  []emoBank `json:"banks"`
	Active string    `json:"active"`
}

type emoLib struct {
	dir     string
	base    []*emoImage // 36, dans l'ordre des emplacements réservés de la montre
	imports []*emoImage
	byID    map[string]*emoImage
	byKey   map[string]*emoImage
	banks   []emoBank // banks[0] = Base (figée)
	active  string
}

// État des émoticônes d'une montre (Régie : Réglages et grille d'envoi)
type watchEmo struct {
	Bank    string   `json:"bank"`              // banque active
	Have    int      `json:"have"`              // images de la banque active présentes dans la montre
	Need    int      `json:"need"`              // images dans la banque active
	Imp     int      `json:"imp"`               // emplacements « imports » occupés…
	ImpMax  int      `json:"impMax"`            // …sur
	Missing []string `json:"missing,omitempty"` // id des images de la banque active absentes de la montre
	Sync    string   `json:"sync,omitempty"`    // téléchargement en cours
	Err     string   `json:"err,omitempty"`     // dernier échec de téléchargement
}

// Clé = 8 premiers octets du SHA-256 de l'image telle qu'affichée par la montre (la montre la vérifie au téléchargement)
func emoKey(raw []byte) string { s := sha256.Sum256(raw); return hex.EncodeToString(s[:8]) }

// Image 240 x 240 -> RGB565 sur fond noir (la transparence devient du noir, comme sur l'écran de la montre)
func emoRGB565(img image.Image) []byte {
	b, out := img.Bounds(), make([]byte, emoRawLen)
	i := 0
	for y := 0; y < emoSize; y++ {
		for x := 0; x < emoSize; x++ {
			r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA() // prémultiplié = déjà posé sur du noir
			r8, g8, b8 := r>>8, g>>8, bl>>8
			v := uint16((r8*31+127)/255)<<11 | uint16((g8*63+127)/255)<<5 | uint16((b8*31+127)/255)
			out[i], out[i+1] = byte(v>>8), byte(v)
			i += 2
		}
	}
	return out
}

func emoDecode(b []byte) (image.Image, error) {
	// Dimensions lues d'abord : une image géante n'est jamais décodée en mémoire
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if cfg.Width != emoSize || cfg.Height != emoSize {
		return nil, errString("l'image doit faire 240 x 240")
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if img.Bounds().Dx() != emoSize || img.Bounds().Dy() != emoSize {
		return nil, errString("l'image doit faire 240 x 240")
	}
	return img, nil
}

type errString string

func (e errString) Error() string { return string(e) }

func cleanName(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(len(r), max)])
}

func loadEmoLib(dataDir string) *emoLib {
	l := &emoLib{dir: filepath.Join(dataDir, "emoticones"), byID: map[string]*emoImage{}, byKey: map[string]*emoImage{}}
	// Base (embarquée)
	var meta struct {
		Images []struct{ ID, Name, Theme string }
		Bank   struct {
			Name  string
			Items []string
		}
	}
	b, _ := emoBaseFS.ReadFile("emoticones-base/base.json")
	if err := json.Unmarshal(b, &meta); err != nil {
		log.Fatalf("emoticones-base/base.json illisible : %v", err)
	}
	for _, m := range meta.Images {
		p, err := emoBaseFS.ReadFile("emoticones-base/" + m.ID + ".png")
		if err != nil {
			log.Fatalf("émoticône de base manquante : %s", m.ID)
		}
		img, err := emoDecode(p)
		if err != nil {
			log.Fatalf("émoticône de base %s : %v", m.ID, err)
		}
		raw := emoRGB565(img)
		e := &emoImage{ID: emoBasePref + m.ID, Key: emoKey(raw), Name: m.Name, Theme: m.Theme, Base: true, png: p, raw: raw}
		l.base = append(l.base, e)
		l.byID[e.ID], l.byKey[e.Key] = e, e
	}
	if len(l.base) != emoBaseSlots {
		log.Fatalf("il faut exactement %d émoticônes de base (%d trouvées)", emoBaseSlots, len(l.base))
	}
	baseBank := emoBank{ID: emoBaseBank, Name: meta.Bank.Name, Base: true}
	for _, it := range meta.Bank.Items {
		if it != "" {
			it = emoBasePref + it
		}
		baseBank.Items = append(baseBank.Items, it)
	}
	l.banks = []emoBank{baseBank}
	l.active = emoBaseBank

	// Imports et banques de l'utilisateur
	var f emoFile
	if b, err := os.ReadFile(filepath.Join(l.dir, "emoticones.json")); err == nil {
		if err := json.Unmarshal(b, &f); err != nil {
			log.Printf("ATTENTION : emoticones.json illisible (%v) : banques par défaut ; copie gardée : %s", err,
				keepUnreadable(filepath.Join(l.dir, "emoticones.json"), b))
		}
	}
	for _, im := range f.Imports {
		p, err := os.ReadFile(filepath.Join(l.dir, im.Key+".png"))
		if err != nil {
			continue
		}
		img, err := emoDecode(p)
		if err != nil {
			continue
		}
		raw := emoRGB565(img)
		if emoKey(raw) != im.Key || l.byKey[im.Key] != nil {
			continue
		}
		e := &emoImage{ID: im.Key, Key: im.Key, Name: im.Name, Added: im.Added, png: p, raw: raw}
		l.imports = append(l.imports, e)
		l.byID[e.ID], l.byKey[e.Key] = e, e
	}
	for _, bk := range f.Banks {
		if bk.ID == "" || bk.ID == emoBaseBank {
			continue
		}
		bk.Base = false
		bk.Items = l.cleanItems(bk.Items)
		l.banks = append(l.banks, bk)
	}
	if l.bank(f.Active) != nil {
		l.active = f.Active
	}
	return l
}

func (l *emoLib) save() {
	f := emoFile{Banks: []emoBank{}}
	f.Imports = make([]struct {
		Key   string `json:"key"`
		Name  string `json:"name"`
		Added int64  `json:"added"`
	}, 0, len(l.imports))
	for _, e := range l.imports {
		f.Imports = append(f.Imports, struct {
			Key   string `json:"key"`
			Name  string `json:"name"`
			Added int64  `json:"added"`
		}{e.Key, e.Name, e.Added})
	}
	f.Banks = append(f.Banks, l.banks[1:]...)
	f.Active = l.active
	_ = os.MkdirAll(l.dir, 0o755)
	b, _ := json.MarshalIndent(f, "", "  ")
	if err := writeAtomic(filepath.Join(l.dir, "emoticones.json"), b); err != nil {
		log.Printf("ATTENTION : émoticônes non enregistrées : %v", err)
	}
}

func (l *emoLib) bank(id string) *emoBank {
	for i := range l.banks {
		if l.banks[i].ID == id {
			return &l.banks[i]
		}
	}
	return nil
}

func (l *emoLib) activeBank() *emoBank { return l.bank(l.active) }

// Cases valides seulement (images connues), 36 au plus, sans cases vides en fin de grille
func (l *emoLib) cleanItems(items []string) []string {
	out := []string{}
	for _, it := range items {
		if len(out) == emoBankMax {
			break
		}
		if it != "" && l.byID[it] == nil {
			it = ""
		}
		out = append(out, it)
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// Images (sans doublon) de la banque active
func (l *emoLib) activeImages() []*emoImage {
	var out []*emoImage
	seen := map[string]bool{}
	for _, it := range l.activeBank().Items {
		if e := l.byID[it]; e != nil && !seen[e.Key] {
			seen[e.Key] = true
			out = append(out, e)
		}
	}
	return out
}

// ---------- Hub ----------

func (h *Hub) emoOn() bool { return h.cfg.Emoticones == nil || *h.cfg.Emoticones }

// Banque active pour la Régie (grille d'envoi) et la page public (images par clé)
func (h *Hub) emoStateLocked() map[string]any {
	bk := h.emo.activeBank()
	items := make([]any, len(bk.Items))
	for i, it := range bk.Items {
		if e := h.emo.byID[it]; e != nil {
			items[i] = map[string]any{"id": e.ID, "key": e.Key, "name": e.Name}
		}
	}
	return map[string]any{"bank": map[string]any{"id": bk.ID, "name": bk.Name}, "items": items}
}

// Recalcule l'état des émoticônes d'une montre (à appeler avec h.mu verrouillé)
func (h *Hub) emoStatusLocked(w *Watch) {
	if !w.Online {
		return // on garde le dernier état connu
	}
	bk := h.emo.activeBank()
	imgs := h.emo.activeImages()
	if w.Sim { // le simulateur affiche directement les PNG : il a toujours tout
		w.Emo = &watchEmo{Bank: bk.Name, Have: len(imgs), Need: len(imgs), ImpMax: emoImpSlots}
		return
	}
	if !w.emoCap {
		w.Emo = nil // firmware trop ancien
		return
	}
	have := map[string]bool{}
	imp := 0
	for _, k := range w.emoBase {
		have[k] = true
	}
	for _, k := range w.emoImp {
		if k != "" {
			have[k] = true
			imp++
		}
	}
	st := &watchEmo{Bank: bk.Name, Need: len(imgs), Imp: imp, ImpMax: emoImpSlots, Sync: w.emoSync, Err: w.emoErr}
	for _, e := range imgs {
		if have[e.Key] {
			st.Have++
		} else {
			st.Missing = append(st.Missing, e.ID)
		}
	}
	w.Emo = st
}

// Trame envoyée à une montre : images de base (emplacements fixes) et images de la banque active
func (h *Hub) emoSyncFrame() []byte {
	base := make([]string, len(h.emo.base))
	for i, e := range h.emo.base {
		base[i] = e.Key
	}
	keys := []string{}
	for _, e := range h.emo.activeImages() {
		keys = append(keys, e.Key)
	}
	return enc(map[string]any{"type": "emo-sync", "bank": h.emo.activeBank().Name, "base": base, "keys": keys})
}

// Bibliothèque ou banque active modifiée : les montres se mettent à jour (à appeler avec h.mu verrouillé)
func (h *Hub) emoChangedLocked() {
	h.emo.save()
	frame := h.emoSyncFrame()
	for _, w := range h.watches {
		if w.conn != nil && w.emoCap && !w.Sim {
			w.conn.push(frame)
		}
		h.emoStatusLocked(w)
	}
	h.pushState()
}

// Retour d'une montre : contenu de ses emplacements, progression du téléchargement
func (h *Hub) watchEmoState(c *client, m inMsg) {
	h.mu.Lock()
	defer h.mu.Unlock()
	w, ok := h.watches[c.id]
	if !ok || w.conn != c {
		return
	}
	w.emoCap = true
	if m.Base != nil {
		w.emoBase = m.Base[:min(len(m.Base), emoBaseSlots)]
	}
	if m.Imp != nil {
		w.emoImp = m.Imp[:min(len(m.Imp), emoImpSlots)]
	}
	wasSync := w.emoSync != ""
	w.emoSync = ""
	if m.Total > 0 && m.Done < m.Total {
		w.emoSync = "téléchargement " + strconv.Itoa(m.Done) + "/" + strconv.Itoa(m.Total)
	}
	// La montre fait foi : son erreur est effacée au plan de téléchargement suivant
	if m.Err != "" && m.Err != w.emoErr {
		h.logf("ÉMOTICÔNES montre %d : échec %s", w.ID, m.Err)
	}
	w.emoErr = m.Err
	h.emoStatusLocked(w)
	if wasSync && w.emoSync == "" && w.Emo != nil {
		h.logf("ÉMOTICÔNES montre %d : banque %s %d/%d, imports %d/%d", w.ID, w.Emo.Bank, w.Emo.Have, w.Emo.Need, w.Emo.Imp, w.Emo.ImpMax)
	}
	h.pushState()
}

// Envoi d'une trame « message » ou « émoticône » à une montre. Une montre sans émoticônes (firmware trop ancien)
// ne reçoit rien : le message est marqué « absent » tout de suite. À appeler avec h.mu verrouillé.
func (h *Hub) deliverLocked(w *Watch, m *Message) {
	if w.conn == nil {
		return
	}
	if m.Emo != "" && !w.Sim && !w.emoCap {
		h.markMissingLocked(w, m.MsgID, "firmware trop ancien")
		return
	}
	w.conn.push(msgFrame(m))
}

// L'émoticône n'est pas dans la montre : elle n'affiche rien
func (h *Hub) markMissingLocked(w *Watch, msgID int64, why string) {
	if w.Last != nil && w.Last.MsgID == msgID {
		w.Last.Missing = true
	}
	for i := len(h.history) - 1; i >= 0; i-- {
		if h.history[i].MsgID == msgID {
			h.history[i].Missing = true
			break
		}
	}
	h.logf("ABSENTE -> %d (%s) : émoticône pas dans la montre (%s)", w.ID, w.Name, why)
	h.pushState()
}

func (h *Hub) watchNack(c *client, msgID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if w, ok := h.watches[c.id]; ok && w.conn == c {
		h.markMissingLocked(w, msgID, "pas encore téléchargée")
	}
}

// Vider les imports d'une montre : elle retélécharge aussitôt ceux de la banque active
func (h *Hub) emoWipe(targets []int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range targets {
		if w, ok := h.watches[id]; ok && w.conn != nil && w.emoCap && !w.Sim {
			w.conn.push(enc(map[string]any{"type": "emo-wipe"}))
			h.logf("ÉMOTICÔNES montre %d : imports vidés", id)
		}
	}
}

// GET /emo/<clé>.png (Régie, page public, simulateur) ; GET /emo/<clé>.bin (montres : RGB565 brut)
func (h *Hub) serveEmo(w http.ResponseWriter, r *http.Request) {
	name := path.Base(r.URL.Path)
	ext := path.Ext(name)
	key := strings.TrimSuffix(name, ext)
	h.mu.Lock()
	e := h.emo.byKey[key]
	h.mu.Unlock()
	if !emoKeyRe.MatchString(key) || e == nil || (ext != ".png" && ext != ".bin") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "max-age=31536000, immutable") // le contenu ne change jamais pour une clé donnée
	if ext == ".png" {
		w.Header().Set("Content-Type", "image/png")
		w.Write(e.png)
		return
	}
	// Montre : client HTTP/1.0 minimal, longueur annoncée et corps d'un bloc
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(e.raw)))
	w.Write(e.raw)
}

// /api/emo : GET bibliothèque + banques ; POST ?import&name=… (corps = PNG 240 x 240) ;
// POST {op: rename|delete|bank-save|bank-delete|activate, …}
func (h *Hub) serveEmoAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fail := func(code int, msg string) { w.WriteHeader(code); w.Write(enc(map[string]string{"error": msg})) }
	if r.Method == http.MethodPost && r.URL.Query().Has("import") {
		b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			fail(400, "image illisible")
			return
		}
		img, err := emoDecode(b)
		if err != nil {
			fail(400, "image illisible : "+err.Error())
			return
		}
		name := cleanName(r.URL.Query().Get("name"), emoNameMax)
		if name == "" {
			name = "Image"
		}
		raw := emoRGB565(img)
		key := emoKey(raw)
		var pb bytes.Buffer
		_ = png.Encode(&pb, img)
		h.mu.Lock()
		defer h.mu.Unlock()
		if old := h.emo.byKey[key]; old != nil {
			fail(409, "cette image est déjà dans la bibliothèque : « "+old.Name+" »")
			return
		}
		if len(h.emo.imports) >= emoImportMax {
			fail(400, "bibliothèque pleine ("+strconv.Itoa(emoImportMax)+" images importées) : supprime des images")
			return
		}
		_ = os.MkdirAll(h.emo.dir, 0o755)
		if err := writeAtomic(filepath.Join(h.emo.dir, key+".png"), pb.Bytes()); err != nil {
			fail(500, "écriture impossible")
			return
		}
		e := &emoImage{ID: key, Key: key, Name: name, Added: time.Now().UnixMilli(), png: pb.Bytes(), raw: raw}
		h.emo.imports = append(h.emo.imports, e)
		h.emo.byID[e.ID], h.emo.byKey[e.Key] = e, e
		h.logf("ÉMOTICÔNE importée : %s", name)
		h.emo.save()
		w.Write(enc(map[string]any{"id": e.ID}))
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.Method == http.MethodPost {
		var in struct {
			Op   string  `json:"op"`
			ID   string  `json:"id"`
			Name string  `json:"name"`
			Bank emoBank `json:"bank"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in) != nil {
			fail(400, "requête invalide")
			return
		}
		l := h.emo
		switch in.Op {
		case "rename":
			e := l.byID[in.ID]
			name := cleanName(in.Name, emoNameMax)
			if e == nil || e.Base || name == "" {
				fail(400, "renommage impossible")
				return
			}
			e.Name = name
		case "delete":
			e := l.byID[in.ID]
			if e == nil || e.Base {
				fail(400, "seules les images importées peuvent être supprimées")
				return
			}
			for i, x := range l.imports {
				if x == e {
					l.imports = append(l.imports[:i], l.imports[i+1:]...)
					break
				}
			}
			delete(l.byID, e.ID)
			delete(l.byKey, e.Key)
			_ = os.Remove(filepath.Join(l.dir, e.Key+".png"))
			for i := range l.banks {
				for j, it := range l.banks[i].Items {
					if it == e.ID {
						l.banks[i].Items[j] = ""
					}
				}
				l.banks[i].Items = l.cleanItems(l.banks[i].Items)
			}
			h.logf("ÉMOTICÔNE supprimée : %s", e.Name)
		case "bank-save":
			bk := in.Bank
			bk.Name = cleanName(bk.Name, 40)
			if bk.Name == "" {
				fail(400, "donne un nom à la banque")
				return
			}
			if len(bk.Items) > emoBankMax {
				fail(400, "36 cases au maximum")
				return
			}
			bk.Items, bk.Base = l.cleanItems(bk.Items), false
			if bk.ID == "" {
				bk.ID = randHex(4)
				l.banks = append(l.banks, bk)
				h.logf("BANQUE créée : %s", bk.Name)
			} else if cur := l.bank(bk.ID); cur != nil && !cur.Base {
				*cur = bk
				h.logf("BANQUE modifiée : %s", bk.Name)
			} else {
				fail(400, "cette banque ne peut pas être modifiée")
				return
			}
			in.ID = bk.ID
		case "bank-delete":
			bk := l.bank(in.ID)
			if bk == nil || bk.Base {
				fail(400, "cette banque ne peut pas être supprimée")
				return
			}
			h.logf("BANQUE supprimée : %s", bk.Name)
			for i := range l.banks {
				if l.banks[i].ID == in.ID {
					l.banks = append(l.banks[:i], l.banks[i+1:]...)
					break
				}
			}
			if l.active == in.ID {
				l.active = emoBaseBank
			}
		case "activate":
			bk := l.bank(in.ID)
			if bk == nil {
				fail(400, "banque inconnue")
				return
			}
			l.active = bk.ID
			h.logf("BANQUE active : %s", bk.Name)
		default:
			fail(400, "opération inconnue")
			return
		}
		h.emoChangedLocked()
		w.Write(enc(map[string]any{"id": in.ID}))
		return
	}
	// Liste
	base, imports := []*emoImage{}, []*emoImage{}
	base = append(base, h.emo.base...)
	imports = append(imports, h.emo.imports...)
	w.Write(enc(map[string]any{"base": base, "imports": imports, "banks": h.emo.banks, "active": h.emo.active,
		"bankMax": emoBankMax, "impSlots": emoImpSlots}))
}
