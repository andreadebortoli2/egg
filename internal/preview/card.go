package preview

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/launch"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// Card descrive un file che non si può leggere come testo.
type Card struct {
	Path  string
	Size  int64
	Mod   time.Time
	Image string // dimensioni di un'immagine, quando si conoscono
}

// ImageSize legge le dimensioni di un'immagine, vuote se non si riesce.
func ImageSize(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	c, _, err := image.DecodeConfig(f)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d × %d", c.Width, c.Height)
}

func (c *Card) kind() string {
	e := ext(c.Path)
	in := func(list string) bool { return e != "" && strings.Contains(" "+list+" ", " "+e+" ") }
	name := lang.T("File binario")
	switch {
	case e == ".pdf":
		name = lang.T("Documento PDF")
	case in(".xlsx .xlsm .xltx .xltm .xls .xlsb .ods"):
		name = lang.T("Foglio di calcolo")
	case in(".docx .doc .docm .odt .rtf"):
		name = lang.T("Documento di testo")
	case in(".pptx .ppt .pptm .odp"):
		name = lang.T("Presentazione")
	case in(".png .jpg .jpeg .gif .webp .bmp .ico .tif .tiff .avif .heic .psd"):
		name = lang.T("Immagine")
	case in(".zip .7z .rar .gz .tar .tgz .bz2 .xz .zst"):
		name = lang.T("Archivio compresso")
	case in(".mp3 .wav .ogg .flac .m4a"):
		name = lang.T("Audio")
	case in(".mp4 .mov .mkv .avi .webm"):
		name = lang.T("Video")
	case in(".ttf .otf .woff .woff2"):
		name = lang.T("Tipo di carattere")
	case in(".db .sqlite .sqlite3 .mdb .accdb"):
		name = lang.T("Database")
	case launch.Runs(c.Path):
		name = lang.T("Programma")
	}
	if e != "" {
		name += "  (" + theme.Clean(e) + ")"
	}
	return name
}

func size(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d byte", n)
	}
	v, unit := float64(n)/1024, "KB"
	for _, u := range []string{"MB", "GB", "TB"} {
		if v < 1024 {
			break
		}
		v, unit = v/1024, u
	}
	s := fmt.Sprintf("%.1f %s", v, unit)
	return lang.Pick(strings.Replace(s, ".", ",", 1), s)
}

func (c *Card) Lines(w, h int, _ bool) []string {
	fg := theme.SGR(theme.Fg, theme.Bg, false)
	dim := theme.SGR(theme.Dim, theme.Bg, false)
	key := theme.SGR(theme.Teal, theme.Bg, true)
	rows := []string{"", theme.SGR(theme.Accent, theme.Bg, true) + theme.Clean(filepath.Base(c.Path)), ""}
	info := func(name, v string) {
		if v != "" {
			rows = append(rows, dim+theme.Fit(name, 13)+fg+v)
		}
	}
	info(lang.T("Tipo"), c.kind())
	info(lang.T("Dimensione"), size(c.Size))
	info(lang.T("Pixel"), c.Image)
	info(lang.T("Modificato"), c.Mod.Format(lang.T("02/01/2006 15:04")))
	rows = append(rows, "")
	do := func(k, v string) { rows = append(rows, key+theme.Fit(k, 13)+fg+v) }
	if launch.Runs(c.Path) {
		do(lang.T("invio"), lang.T("mostra nella cartella (egg non avvia i programmi)"))
	} else {
		do(lang.T("invio"), lang.T("apri con il programma predefinito"))
	}
	if KindOf(c.Path) == Sheet {
		do("alt+v", lang.T("vedi la tabella qui dentro"))
	}
	out := make([]string, h)
	for y := range out {
		s := ""
		if y < len(rows) {
			s = rows[y]
		}
		out[y] = fg + theme.Fit("  "+s, w)
	}
	return out
}

func (*Card) Key(string) bool                    { return false }
func (*Card) Click(int, int)                     {}
func (*Card) Scroll(int, int)                    {}
func (*Card) SetFind(string, buffer.FindOptions) {}
func (*Card) FindNext(bool)                      {}
func (*Card) FindCount() (cur, total int)        { return 0, 0 }
func (*Card) Status() (left, right string)       { return "", "" }
