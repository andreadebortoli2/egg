package buffer

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/andreadebortoli2/egg/internal/lang"
)

// MaxEditable è la dimensione oltre la quale un file si apre in sola lettura.
const MaxEditable = 10 << 20

// maxOpen è la dimensione oltre la quale un file non si apre affatto.
const maxOpen = 200 << 20

var bom = []byte("\xef\xbb\xbf")

// Format conserva ciò che serve a riscrivere il file com'era.
type Format struct{ CRLF, BOM bool }

// Stamp identifica una versione del file su disco.
type Stamp struct {
	ModTime time.Time
	Size    int64
	Hash    [32]byte
}

type File struct {
	Lines    []string
	Format   Format
	Stamp    Stamp
	Binary   bool   // non è testo: Lines è vuoto
	ReadOnly string // motivo della sola lettura, vuoto se modificabile; da tradurre
}

var (
	ErrBinary   = lang.Error("file binario")
	ErrTooLarge = lang.Error("file troppo grande")
	ErrConflict = lang.Error("il file è cambiato su disco")
)

func Load(path string) (File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return File{}, err
	}
	if info.IsDir() {
		return File{}, lang.Error("è una cartella")
	}
	if info.Size() > maxOpen {
		return File{}, ErrTooLarge
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	f, err := Decode(data)
	f.Stamp = Stamp{info.ModTime(), int64(len(data)), sha256.Sum256(data)}
	return f, err
}

// Open è come Load, ma accetta anche i file che non sono testo.
func Open(path string) (File, error) {
	f, err := Load(path)
	if err != ErrBinary && err != ErrTooLarge {
		return f, err
	}
	reason := string(ErrBinary)
	if err == ErrTooLarge {
		info, err := os.Stat(path)
		if err != nil {
			return File{}, err
		}
		reason, f.Stamp = string(ErrTooLarge), Stamp{ModTime: info.ModTime(), Size: info.Size()}
	}
	return File{Lines: []string{""}, Stamp: f.Stamp, Binary: true, ReadOnly: reason}, nil
}

// binary riconosce i formati che non sono testo; un PDF e uno zip possono non
// avere byte nulli all'inizio.
func binary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 ||
		bytes.HasPrefix(data, []byte("%PDF-")) || bytes.HasPrefix(data, []byte("PK\x03\x04"))
}

// Decode interpreta il contenuto. Con fine riga misti il file resta LF e i
// CR rimangono nel testo, così il salvataggio non altera le altre righe.
func Decode(data []byte) (File, error) {
	var f File
	if binary(data) {
		return f, ErrBinary
	}
	if len(data) > MaxEditable {
		f.ReadOnly = "file oltre 10 MB"
	}
	if bytes.HasPrefix(data, bom) {
		f.Format.BOM = true
		data = data[len(bom):]
	}
	if !utf8.Valid(data) {
		f.ReadOnly = "non è UTF-8"
	}
	lf := bytes.Count(data, []byte("\n"))
	text := string(data)
	if lf > 0 && bytes.Count(data, []byte("\r\n")) == lf {
		f.Format.CRLF = true
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	if f.ReadOnly != "" {
		text = strings.ToValidUTF8(text, "\uFFFD")
	}
	f.Lines = strings.Split(text, "\n")
	return f, nil
}

func Encode(lines []string, f Format) []byte {
	eol := "\n"
	if f.CRLF {
		eol = "\r\n"
	}
	text := strings.Join(lines, eol)
	if f.BOM {
		return append(bytes.Clone(bom), text...)
	}
	return []byte(text)
}

// Changed dice se il file su disco è diverso dalla versione nota.
func Changed(path string, known Stamp) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return true, err
	}
	if info.ModTime().Equal(known.ModTime) && info.Size() == known.Size {
		return false, nil
	}
	if info.Size() > maxOpen { // troppo grande per confrontarne il contenuto
		return true, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return true, err
	}
	return sha256.Sum256(data) != known.Hash, nil
}

// Save scrive il file in modo atomico. Se il contenuto su disco non è quello
// noto restituisce ErrConflict; force salta il controllo.
func Save(path string, lines []string, f Format, known Stamp, force bool) (Stamp, error) {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	mode := fs.FileMode(0o644)
	if !force {
		changed, err := Changed(path, known)
		if errors.Is(err, fs.ErrNotExist) || err == nil && changed {
			return Stamp{}, ErrConflict
		}
		if err != nil {
			return Stamp{}, err
		}
	}
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
		if mode&0o200 == 0 {
			return Stamp{}, lang.Error("il file è di sola lettura")
		}
	} else if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return Stamp{}, err
	}
	data := Encode(lines, f)
	if err := WriteAtomic(path, data, mode); err != nil {
		return Stamp{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Stamp{}, err
	}
	return Stamp{info.ModTime(), int64(len(data)), sha256.Sum256(data)}, nil
}

// WriteAtomic scrive su un file temporaneo e poi lo rinomina.
func WriteAtomic(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".egg-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, err = tmp.Write(data)
	if e := tmp.Sync(); err == nil {
		err = e
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Chmod(name, mode)
	}
	if err == nil {
		// su Windows un antivirus o un watcher può tenere il file per un attimo
		for try := 0; ; try++ {
			if err = os.Rename(name, path); err == nil || try == 5 {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	if err != nil {
		os.Remove(name)
	}
	return err
}
