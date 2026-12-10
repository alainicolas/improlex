// Flash d'une montre (ESP32-S3) par USB, sans outil externe.
// Parle au chargeur en ROM de la puce, comme esptool.py (référence : esptool 4.5, loader.py, reset.py,
// targets/esp32s3.py) : trames SLIP, passage en mode téléchargement par DTR/RTS (périphérique USB-JTAG-Serial
// de l'ESP32-S3), écriture compressée (zlib) puis vérification MD5 de chaque zone.
// Registres et délais de l'ESP32-S3 vérifiés sur esptool 5.7 (esptool 4.5 avait une mauvaise adresse de chien de garde).
package main

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.bug.st/serial"
)

const (
	espSync         = 0x08
	espWriteReg     = 0x09
	espReadReg      = 0x0A
	espSpiSetParams = 0x0B
	espSpiAttach    = 0x0D
	espDeflBegin    = 0x10
	espDeflData     = 0x11
	espSpiFlashMD5  = 0x13

	romBlock       = 0x400      // taille d'un bloc d'écriture du chargeur en ROM
	esp32s3Magic   = 0x9        // valeur de chipMagicReg pour un ESP32-S3
	chipMagicReg   = 0x40001000 //
	uartDevBufNo   = 0x3FCEF14C // port utilisé par la ROM (4 = USB-JTAG-Serial)
	usbJtagSerial  = 4          //
	rtcWdtProtect  = 0x600080B0 // chien de garde RTC (à désarmer en USB-JTAG-Serial)
	rtcWdtConfig0  = 0x60008098 //
	rtcWdtKey      = 0x50D83AA1 //
	rtcSwdConf     = 0x600080B4 // « super » chien de garde : alimenté automatiquement pendant l'écriture
	rtcSwdProtect  = 0x600080B8 //
	rtcSwdKey      = 0x8F1D312A //
	rtcSwdAutoFeed = 1 << 31    //
	rtcOption1     = 0x6000812C // bit 0 : téléchargement forcé (à effacer avant de redémarrer)
	macEfuseReg    = 0x60007044 // adresse MAC (efuse)
	watchFlashSize = 16 << 20   // T-Watch S3 : 16 Mo
)

// Zone à écrire en flash
type flashRegion struct {
	Name   string
	Offset uint32
	Data   []byte
}

var errNoSync = errors.New("la montre ne répond pas : vérifie qu'elle est allumée et réveillée (touche l'écran), puis Réessayer")
var errTimeout = errors.New("pas de réponse")

type espPort struct {
	p   serial.Port
	dtr bool
	buf []byte
}

func openESP(name string) (*espPort, error) {
	// DTR et RTS au repos dès l'ouverture (pas de reset intempestif) ; certains pilotes refusent : on ouvre alors sans
	p, err := serial.Open(name, &serial.Mode{BaudRate: 115200, InitialStatusBits: &serial.ModemOutputBits{}})
	if err != nil {
		if p, err = serial.Open(name, &serial.Mode{BaudRate: 115200}); err != nil {
			return nil, err
		}
	}
	return &espPort{p: p}, nil
}

func (e *espPort) Close() error { return e.p.Close() }

func (e *espPort) setDTR(v bool) { e.dtr = v; _ = e.p.SetDTR(v) }

// Comme esptool : après RTS on réécrit DTR (certains pilotes Windows n'envoient RTS qu'avec DTR)
func (e *espPort) setRTS(v bool) { _ = e.p.SetRTS(v); _ = e.p.SetDTR(e.dtr) }

// Séquence « USB-JTAG-Serial » d'esptool : redémarre la puce en mode téléchargement
func (e *espPort) resetToBootloader() {
	e.setRTS(false)
	e.setDTR(false) // repos
	time.Sleep(100 * time.Millisecond)
	e.setDTR(true) // GPIO0 bas
	e.setRTS(false)
	time.Sleep(100 * time.Millisecond)
	e.setRTS(true) // reset (en passant par (1,1) plutôt que (0,0))
	e.setDTR(false)
	e.setRTS(true)
	time.Sleep(100 * time.Millisecond)
	e.setDTR(false)
	e.setRTS(false) // sortie du reset
}

// Redémarrage normal (le firmware installé démarre). En USB, la puce quitte le bus pendant le reset.
func (e *espPort) hardReset() {
	_ = e.writeRegMask(rtcOption1, 0, 1) // sinon la puce peut rester en mode téléchargement
	e.setDTR(false)
	e.setRTS(true)
	time.Sleep(200 * time.Millisecond)
	e.setRTS(false)
	time.Sleep(200 * time.Millisecond)
}

func (e *espPort) flushInput() { _ = e.p.ResetInputBuffer(); e.buf = nil }

func (e *espPort) writeFrame(pkt []byte) error {
	out := make([]byte, 0, len(pkt)+16)
	out = append(out, 0xC0)
	for _, b := range pkt {
		switch b {
		case 0xC0:
			out = append(out, 0xDB, 0xDC)
		case 0xDB:
			out = append(out, 0xDB, 0xDD)
		default:
			out = append(out, b)
		}
	}
	out = append(out, 0xC0)
	for len(out) > 0 {
		n, err := e.p.Write(out)
		if err != nil {
			return err
		}
		out = out[n:]
	}
	return nil
}

// Prochaine trame SLIP complète du tampon (les octets hors trame, ex. journal de démarrage, sont ignorés)
func (e *espPort) takeFrame() ([]byte, bool) {
	for {
		s := bytes.IndexByte(e.buf, 0xC0)
		if s < 0 {
			e.buf = e.buf[:0]
			return nil, false
		}
		e.buf = e.buf[s:]
		n := bytes.IndexByte(e.buf[1:], 0xC0)
		if n < 0 {
			return nil, false
		}
		raw := e.buf[1 : 1+n]
		e.buf = e.buf[1+n:] // le C0 de fin peut aussi ouvrir la trame suivante
		if len(raw) == 0 {
			continue
		}
		out := make([]byte, 0, len(raw))
		for i := 0; i < len(raw); i++ {
			if raw[i] == 0xDB && i+1 < len(raw) {
				i++
				switch raw[i] {
				case 0xDC:
					out = append(out, 0xC0)
				case 0xDD:
					out = append(out, 0xDB)
				}
				continue
			}
			out = append(out, raw[i])
		}
		return out, true
	}
}

func (e *espPort) readFrame(deadline time.Time) ([]byte, error) {
	tmp := make([]byte, 4096)
	for {
		if f, ok := e.takeFrame(); ok {
			return f, nil
		}
		left := time.Until(deadline)
		if left <= 0 {
			return nil, errTimeout
		}
		_ = e.p.SetReadTimeout(min(left, 100*time.Millisecond))
		n, err := e.p.Read(tmp)
		if err != nil {
			return nil, fmt.Errorf("montre débranchée ? (%v)", err)
		}
		e.buf = append(e.buf, tmp[:n]...)
	}
}

// Envoie une commande et attend la réponse correspondante : (valeur, données)
func (e *espPort) command(op byte, data []byte, chk uint32, timeout time.Duration) (uint32, []byte, error) {
	pkt := make([]byte, 8+len(data))
	pkt[1] = op
	binary.LittleEndian.PutUint16(pkt[2:], uint16(len(data)))
	binary.LittleEndian.PutUint32(pkt[4:], chk)
	copy(pkt[8:], data)
	if err := e.writeFrame(pkt); err != nil {
		return 0, nil, err
	}
	deadline := time.Now().Add(timeout)
	for {
		f, err := e.readFrame(deadline)
		if err != nil {
			return 0, nil, err
		}
		if len(f) >= 8 && f[0] == 1 && f[1] == op {
			return binary.LittleEndian.Uint32(f[4:]), f[8:], nil
		}
	}
}

// Commande dont la réponse se termine par des octets d'état (2 ou 4 selon la puce ; 1er octet ≠ 0 = échec)
func (e *espPort) check(what string, op byte, data []byte, chk uint32, timeout time.Duration) error {
	_, body, err := e.command(op, data, chk, timeout)
	if err != nil {
		return fmt.Errorf("%s : %w", what, err)
	}
	if len(body) < 2 {
		return fmt.Errorf("%s : réponse invalide", what)
	}
	if body[0] != 0 {
		return fmt.Errorf("%s : erreur 0x%02x", what, body[1])
	}
	return nil
}

func le32(v ...uint32) []byte {
	b := make([]byte, 4*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint32(b[4*i:], x)
	}
	return b
}

func perMB(perMB time.Duration, size int) time.Duration {
	return max(3*time.Second, time.Duration(float64(perMB)*float64(size)/(1<<20)))
}

func (e *espPort) sync() error {
	data := append([]byte{0x07, 0x07, 0x12, 0x20}, bytes.Repeat([]byte{0x55}, 32)...)
	if _, _, err := e.command(espSync, data, 0, 100*time.Millisecond); err != nil {
		return err
	}
	// La ROM répond plusieurs fois au SYNC : on vide les réponses en trop
	for i := 0; i < 7; i++ {
		if _, err := e.readFrame(time.Now().Add(100 * time.Millisecond)); err != nil {
			break
		}
	}
	return nil
}

func (e *espPort) connect() error {
	for attempt := 0; attempt < 7; attempt++ {
		e.flushInput()
		e.resetToBootloader()
		for i := 0; i < 5; i++ {
			e.flushInput()
			if err := e.sync(); err == nil {
				return nil
			} else if err != errTimeout {
				return err // port perdu : inutile d'insister
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	return errNoSync
}

func (e *espPort) readReg(addr uint32) (uint32, error) {
	v, body, err := e.command(espReadReg, le32(addr), 0, 3*time.Second)
	if err != nil {
		return 0, err
	}
	if len(body) > 0 && body[0] != 0 {
		return 0, fmt.Errorf("lecture du registre %08x refusée", addr)
	}
	return v, nil
}

func (e *espPort) writeReg(addr, val uint32) error { return e.writeRegMask(addr, val, 0xFFFFFFFF) }

func (e *espPort) writeRegMask(addr, val, mask uint32) error {
	return e.check("écriture registre", espWriteReg, le32(addr, val, mask, 0), 0, 3*time.Second)
}

func (e *espPort) readMAC() string {
	m0, err0 := e.readReg(macEfuseReg)
	m1, err1 := e.readReg(macEfuseReg + 4)
	if err0 != nil || err1 != nil {
		return ""
	}
	b := []byte{byte(m1 >> 8), byte(m1), byte(m0 >> 24), byte(m0 >> 16), byte(m0 >> 8), byte(m0)}
	parts := make([]string, len(b))
	for i, x := range b {
		parts[i] = fmt.Sprintf("%02x", x)
	}
	return strings.Join(parts, ":")
}

func (e *espPort) flashMD5(addr uint32, size int) (string, error) {
	_, body, err := e.command(espSpiFlashMD5, le32(addr, uint32(size), 0, 0), 0, perMB(8*time.Second, size))
	if err != nil {
		return "", err
	}
	// 32 caractères hexadécimaux, puis les octets d'état
	if len(body) < 34 {
		return "", errors.New("réponse MD5 invalide")
	}
	if body[32] != 0 {
		return "", fmt.Errorf("calcul MD5 : erreur 0x%02x", body[33])
	}
	return strings.ToLower(string(body[:32])), nil
}

// flashWatch installe les zones dans la montre branchée sur port.
// skip(mac) peut demander de ne rien écrire (montre déjà installée à l'instant).
// step(texte, pourcentage) suit l'avancement.
func flashWatch(port string, regions []flashRegion, skip func(mac string) bool, step func(msg string, pct int)) (mac string, skipped bool, err error) {
	e, err := openESP(port)
	if err != nil {
		return "", false, fmt.Errorf("port USB inaccessible : %v", err)
	}
	defer e.Close()
	step("Connexion à la montre…", 0)
	if err := e.connect(); err != nil {
		return "", false, err
	}
	magic, err := e.readReg(chipMagicReg)
	if err != nil {
		return "", false, err
	}
	if magic != esp32s3Magic {
		return "", false, fmt.Errorf("cet appareil n'est pas une montre T-Watch S3 (puce 0x%x)", magic)
	}
	mac = e.readMAC()
	if skip(mac) {
		e.hardReset()
		return mac, true, nil
	}
	if uart, err := e.readReg(uartDevBufNo); err == nil && uart&0xFF == usbJtagSerial {
		// Liaison USB-JTAG-Serial : les chiens de garde ne sont pas désarmés et redémarreraient la puce pendant l'écriture
		swd, err := e.readReg(rtcSwdConf)
		if err != nil {
			return mac, false, err
		}
		for _, w := range [][2]uint32{
			{rtcWdtProtect, rtcWdtKey}, {rtcWdtConfig0, 0}, {rtcWdtProtect, 0}, // chien de garde RTC : arrêté
			{rtcSwdProtect, rtcSwdKey}, {rtcSwdConf, swd | rtcSwdAutoFeed}, {rtcSwdProtect, 0}, // super chien de garde : auto-alimenté
		} {
			if err := e.writeReg(w[0], w[1]); err != nil {
				return mac, false, err
			}
		}
	}
	if err := e.check("activation de la flash", espSpiAttach, make([]byte, 8), 0, 3*time.Second); err != nil {
		return mac, false, err
	}
	if err := e.check("paramètres de la flash", espSpiSetParams, le32(0, watchFlashSize, 64<<10, 4<<10, 256, 0xFFFF), 0, 3*time.Second); err != nil {
		return mac, false, err
	}

	// Compression de toutes les zones d'abord, pour un pourcentage juste
	comp := make([][]byte, len(regions))
	total, done := 0, 0
	for i, r := range regions {
		var zb bytes.Buffer
		zw, _ := zlib.NewWriterLevel(&zb, zlib.BestCompression)
		zw.Write(r.Data)
		zw.Close()
		comp[i] = zb.Bytes()
		total += len(comp[i])
	}
	for i, r := range regions {
		c := comp[i]
		blocks := (len(c) + romBlock - 1) / romBlock
		erase := (len(r.Data) + romBlock - 1) / romBlock * romBlock
		// La ROM efface toute la zone au début (dernier paramètre : pas de chiffrement)
		if err := e.check("effacement ("+r.Name+")", espDeflBegin, le32(uint32(erase), uint32(blocks), romBlock, r.Offset, 0), 0, perMB(30*time.Second, erase)); err != nil {
			return mac, false, err
		}
		for seq := 0; seq < blocks; seq++ {
			blk := c[seq*romBlock : min((seq+1)*romBlock, len(c))]
			sum := uint32(0xEF)
			for _, b := range blk {
				sum ^= uint32(b)
			}
			pkt := append(le32(uint32(len(blk)), uint32(seq), 0, 0), blk...)
			var err error
			for try := 0; try < 3; try++ {
				if err = e.check("écriture ("+r.Name+")", espDeflData, pkt, sum, 10*time.Second); err == nil {
					break
				}
			}
			if err != nil {
				return mac, false, err
			}
			done += len(blk)
			step("Installation…", done*100/total)
		}
		got, err := e.flashMD5(r.Offset, len(r.Data))
		if err != nil {
			return mac, false, err
		}
		want := md5.Sum(r.Data)
		if got != hex.EncodeToString(want[:]) {
			return mac, false, fmt.Errorf("vérification échouée (%s) : réessaie", r.Name)
		}
	}
	step("Redémarrage de la montre…", 100)
	e.hardReset()
	return mac, false, nil
}
