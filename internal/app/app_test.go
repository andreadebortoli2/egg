package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
)

func TestMain(m *testing.M) {
	autosaveDelay, highlightDelay, searchDelay, pollEvery = 0, 0, 0, 0
	os.Exit(m.Run())
}

// harness esegue i comandi in modo sincrono. I timer si scartano: i test
// mandano a mano i messaggi che servono.
type harness struct {
	t *testing.T
	m *Model
}

func write(t testing.TB, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func start(t *testing.T, root, file string) *harness {
	h := &harness{t, New(root, file, filepath.Join(t.TempDir(), "state.json"))}
	h.run(h.m.enterRepo(root))
	h.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	return h
}

func (h *harness) send(msg tea.Msg) {
	_, cmd := h.m.Update(msg)
	h.run(cmd)
}

func (h *harness) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	var msg tea.Msg
	select {
	case msg = <-ch:
	case <-time.After(30 * time.Second):
		h.t.Fatal("comando bloccato")
	}
	switch msg := msg.(type) {
	case nil, tea.QuitMsg, autosaveMsg, hlTickMsg, tickMsg:
		return
	case tea.BatchMsg:
		for _, c := range msg {
			h.run(c)
		}
		return
	}
	// tea.Sequence usa un tipo privato che è una lista di comandi
	if v := reflect.ValueOf(msg); v.Kind() == reflect.Slice && v.Type().Elem() == reflect.TypeFor[tea.Cmd]() {
		for i := range v.Len() {
			h.run(v.Index(i).Interface().(tea.Cmd))
		}
		return
	}
	h.send(msg)
}

func key(s string) tea.KeyPressMsg {
	var k tea.Key
	for {
		if r, ok := strings.CutPrefix(s, "ctrl+"); ok {
			k.Mod |= tea.ModCtrl
			s = r
		} else if r, ok := strings.CutPrefix(s, "shift+"); ok {
			k.Mod |= tea.ModShift
			s = r
		} else if r, ok := strings.CutPrefix(s, "alt+"); ok {
			k.Mod |= tea.ModAlt
			s = r
		} else {
			break
		}
	}
	special := map[string]rune{"f10": tea.KeyF10, "enter": tea.KeyEnter, "esc": tea.KeyEscape, "down": tea.KeyDown, "up": tea.KeyUp,
		"delete": tea.KeyDelete, "tab": tea.KeyTab, "space": tea.KeySpace, "f2": tea.KeyF2, "home": tea.KeyHome, "end": tea.KeyEnd, "pgdown": tea.KeyPgDown, "f4": tea.KeyF4}
	if c, ok := special[s]; ok {
		k.Code = c
		return tea.KeyPressMsg(k)
	}
	k.Code = []rune(s)[0]
	if k.Mod == 0 {
		k.Text = s
	}
	return tea.KeyPressMsg(k)
}

func (h *harness) keys(ks ...string) {
	for _, k := range ks {
		h.send(key(k))
	}
}

func (h *harness) typ(s string) {
	for _, r := range s {
		h.keys(string(r))
	}
}

func (h *harness) see(want string) {
	h.t.Helper()
	if s := ansi.Strip(h.m.View().Content); !strings.Contains(s, want) {
		h.t.Fatalf("manca %q in:\n%s", want, s)
	}
}

func (h *harness) autosave() {
	d := h.m.doc()
	h.send(autosaveMsg{d, d.ed.Buf.Version()})
}

func (h *harness) text(want string) {
	h.t.Helper()
	if got := h.m.doc().ed.Buf.String(); got != want {
		h.t.Fatalf("testo %q, voglio %q", got, want)
	}
}

func onDisk(t *testing.T, path, want string) {
	t.Helper()
	if got := read(t, path); got != want {
		t.Fatalf("su disco %q, voglio %q", got, want)
	}
}

func TestModificaESalvataggio(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "sub", "a.txt")
	write(t, f, "foo\r\nfoo\r\n")
	h := start(t, dir, "")
	h.keys("enter", "down", "enter") // apre sub, poi a.txt
	h.keys("ctrl+shift+l")
	h.typ("bar")
	h.see("●")
	h.autosave()
	onDisk(t, f, "bar\r\nbar\r\n")
	if h.m.doc().dirty() {
		t.Fatal("ancora modificato")
	}
	h.keys("ctrl+z", "ctrl+s")
	onDisk(t, f, "foo\r\nfoo\r\n")
}

func TestConflitto(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	write(t, f, "uno")
	h := start(t, dir, f)
	h.typ("X")
	write(t, f, "altro programma")
	h.autosave()
	onDisk(t, f, "altro programma")
	h.see("File cambiato su disco")
	h.keys("esc", "ctrl+q") // l'uscita resta bloccata finché non si decide
	if h.m.pending != nil || h.m.dialog == nil {
		t.Fatal("doveva chiedere")
	}
	h.keys("t")
	onDisk(t, f, "Xuno")

	h.typ("Y")
	write(t, f, "ancora")
	h.send(tickMsg{})
	h.see("File cambiato su disco")
	h.keys("r")
	h.text("ancora")

	// senza modifiche locali si ricarica da solo
	write(t, f, "da fuori")
	h.send(tickMsg{})
	h.text("da fuori")

	// un file eliminato chiude il tab solo al secondo controllo
	os.Remove(f)
	h.send(tickMsg{})
	if h.m.doc() == nil {
		t.Fatal("chiuso troppo presto")
	}
	h.send(tickMsg{})
	if h.m.doc() != nil {
		t.Fatal("doveva chiudersi")
	}
}

func TestSalvataggioFallito(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	write(t, f, "uno")
	os.Chmod(f, 0o444)
	defer os.Chmod(f, 0o644)
	h := start(t, dir, f)
	h.typ("X")
	h.keys("ctrl+q")
	h.see("Salvataggio non riuscito")
	if !h.m.doc().dirty() {
		t.Fatal("il pallino deve restare")
	}
	os.Chmod(f, 0o644)
	h.keys("p")
	onDisk(t, f, "Xuno")
}

func TestCambioRepo(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write(t, filepath.Join(a, "a.txt"), "1\n2\n3")
	h := start(t, a, filepath.Join(a, "a.txt"))
	h.keys("down", "down")
	h.typ("Z")
	h.keys("ctrl+o")
	h.send(tea.PasteMsg{Content: b})
	h.see("Apri " + b[:20])
	h.keys("enter")
	if h.m.root != b || len(h.m.docs) != 0 {
		t.Fatal(h.m.root)
	}
	onDisk(t, filepath.Join(a, "a.txt"), "1\n2\nZ3")
	h.keys("ctrl+o", "enter") // la prima recente è quella di prima
	if h.m.root != a || h.m.doc() == nil {
		t.Fatal("tab non ripristinati")
	}
	if p := h.m.doc().ed.Buf.Primary().Head; p != (buffer.Pos{Line: 2, Col: 1}) {
		t.Fatal(p)
	}
}

func TestPalette(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "internal", "app", "model.go"), "package app\n\nfunc Uno() {}\n")
	write(t, filepath.Join(dir, "z.txt"), "z")
	h := start(t, dir, "")
	h.keys("ctrl+p")
	h.typ("app mod")
	h.keys("enter")
	h.see("func Uno()")
	h.keys("ctrl+p")
	h.typ("%Uno")
	h.see("model.go:3")
	h.keys("enter")
	if p := h.m.doc().ed.Buf.Primary(); p.Anchor != (buffer.Pos{Line: 2, Col: 5}) || p.Head.Col != 8 {
		t.Fatal(p)
	}
	h.keys("ctrl+p")
	h.typ(">vai")
	h.keys("enter")
	h.typ("1")
	h.keys("enter")
	if h.m.doc().ed.Buf.Primary().Head.Line != 0 {
		t.Fatal("vai alla riga")
	}
	h.keys("ctrl+f")
	h.typ("uno")
	h.see("1/1")
	h.keys("ctrl+shift+l")
	h.typ("Due")
	h.text("package app\n\nfunc Due() {}\n")
}

func TestChiudiTabColMouse(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	write(t, a, "a")
	write(t, b, "b")
	h := start(t, dir, a)
	h.typ("X")
	h.run(h.m.open(b, nil))
	click := func(i, fromEnd int) {
		h.send(tea.MouseClickMsg{X: h.m.mainX() + h.m.tabSpans()[i].to - fromEnd, Y: 1, Button: tea.MouseLeft})
	}
	click(0, 5) // sul nome: cambia tab
	if len(h.m.docs) != 2 || h.m.active != 0 {
		t.Fatal("il clic sul nome non deve chiudere")
	}
	click(1, 2) // sulla ×
	if len(h.m.docs) != 1 || h.m.doc().path != a {
		t.Fatal("tab sbagliato")
	}
	h.typ("Y")
	click(0, 2)
	if len(h.m.docs) != 0 {
		t.Fatal("non chiuso")
	}
	if got := read(t, a); !strings.Contains(got, "Y") {
		t.Fatalf("chiuso senza salvare: %q", got)
	}
}

func TestFormatta(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.go")
	write(t, f, "package a\r\nfunc  f( ){\r\n}\r\n")
	h := start(t, dir, f)
	h.send(tea.KeyPressMsg{Code: 'f', Mod: tea.ModAlt | tea.ModShift})
	h.text("package a\n\nfunc f() {\n}\n")
	h.autosave()
	onDisk(t, f, "package a\r\n\r\nfunc f() {\r\n}\r\n")
	h.keys("ctrl+z")
	h.text("package a\nfunc  f( ){\n}\n")
	h.typ("(") // sintassi errata: il testo non si tocca
	before := h.m.doc().ed.Buf.String()
	h.send(tea.KeyPressMsg{Code: 'f', Mod: tea.ModAlt | tea.ModShift})
	h.text(before)
	h.see("Formattazione non riuscita")
}

func TestFileDaAlbero(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "a")
	h := start(t, dir, "")
	h.keys("n")
	h.typ("nuova/b.txt")
	h.keys("enter")
	h.typ("ciao")
	h.keys("ctrl+b")
	if r, _ := h.m.tree.Selected(); r.Path != "nuova/b.txt" {
		t.Fatal(r)
	}
	h.keys("r", "ctrl+a")
	h.typ("c.txt")
	h.keys("enter")
	onDisk(t, filepath.Join(dir, "c.txt"), "ciao")
	if h.m.rel(h.m.doc().path) != "c.txt" {
		t.Fatal(h.m.doc().path)
	}
	h.keys("r", "ctrl+a")
	h.typ("a.txt")
	h.keys("enter")
	h.see("esiste già")
	h.keys("n", "ctrl+a")
	h.typ("../fuori.txt")
	h.keys("enter")
	h.see("nome non valido")
	h.keys("delete")
	h.see("Eliminare?")
	h.keys("esc")
	onDisk(t, filepath.Join(dir, "c.txt"), "ciao")
}

func TestGit(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git("init", "-q", "-b", "main")
	cfg := filepath.Join(dir, ".git", "config")
	write(t, cfg, read(t, cfg)+"[user]\n\tname = Test\n\temail = test@example.com\n[commit]\n\tgpgsign = false\n")
	f := filepath.Join(dir, "a.txt")
	write(t, f, "uno\n")
	h := start(t, dir, f)
	h.typ("X")
	h.keys("ctrl+shift+g") // salva e mostra il diff
	h.see("+1 -0")
	h.see("Xuno")
	h.keys("a", "c")
	h.typ("primo")
	h.keys("enter")
	if len(h.m.st.Files) != 0 || h.m.st.Branch != "main" {
		t.Fatalf("%+v", h.m.st)
	}
	git("branch", "altro")
	h.keys("esc", "ctrl+p")
	h.typ(">checkout")
	h.keys("enter")
	h.typ("altro")
	h.keys("enter")
	if h.m.st.Branch != "altro" {
		t.Fatal(h.m.st.Branch)
	}
}

// Ogni riga dello schermo deve essere larga esattamente quanto la finestra.
func TestMisure(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "è un nome piuttosto lungo per un file 👍.go")
	write(t, f, "package x\n\t\tvar s = \"👩‍👩‍👧 日本語 e\u0301 \x1b[31m \u202e\"\n"+strings.Repeat("lungo ", 100)+"\n")
	h := start(t, dir, f)
	check := func() {
		t.Helper()
		lines := strings.Split(h.m.View().Content, "\n")
		if len(lines) != h.m.h {
			t.Fatalf("%d righe, voglio %d", len(lines), h.m.h)
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w != h.m.w {
				t.Fatalf("%dx%d riga %d larga %d: %q", h.m.w, h.m.h, i, w, ansi.Strip(l))
			}
		}
	}
	for _, w := range []int{30, 47, 80, 201} {
		h.send(tea.WindowSizeMsg{Width: w, Height: 12})
		check()
		for range 25 {
			h.m.doc().ed.Scroll(0, 1)
			check()
		}
		h.keys("ctrl+p")
		check()
		h.typ("%lungo")
		check()
		h.keys("esc", "ctrl+f")
		h.typ("lungo")
		check()
		h.keys("esc", "ctrl+b")
		check()
		h.m.askDelete("a")
		check()
		h.keys("esc", "esc")
	}
}

func bigModel(b *testing.B) *Model {
	dir := b.TempDir()
	f := filepath.Join(dir, "big.go")
	write(b, f, strings.Repeat("\tif x := compute(12); x > 0 { return \"valore\" }\n", 50000))
	m := New(dir, "", filepath.Join(dir, "state.json"))
	file, err := buffer.Load(f)
	if err != nil {
		b.Fatal(err)
	}
	m.addDoc(f, file)
	m.focus = onEditor
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 60})
	m.doc().ed.Buf.SetCursor(buffer.Pos{Line: 25000})
	m.doc().ed.Center()
	return m
}

func benchKey(b *testing.B, m *Model, k string) {
	for b.Loop() {
		m.Update(key(k))
		m.View()
	}
}

func BenchmarkTasto(b *testing.B) { benchKey(b, bigModel(b), "a") }
func BenchmarkInvio(b *testing.B) { benchKey(b, bigModel(b), "enter") }

func BenchmarkMultiCursore1000(b *testing.B) {
	m := bigModel(b)
	for i := range 1000 {
		m.doc().ed.Buf.AddCursor(buffer.Pos{Line: i * 40})
	}
	benchKey(b, m, "a")
}

// Il messaggio di un riquadro si copia con ctrl+c o cliccando la voce. I
// comandi non si eseguono: cambierebbero gli appunti di chi lancia i test.
func TestCopiaRiquadro(t *testing.T) {
	h := start(t, t.TempDir(), "")
	h.send(gitDoneMsg{gen: h.m.gen, name: "Elimina x", err: errors.New("error: the branch 'x' is not fully merged")})
	h.see("not fully merged")
	h.see("[ctrl+c] copia")

	rows := strings.Split(ansi.Strip(h.m.View().Content), "\n")
	y := slices.IndexFunc(rows, func(r string) bool { return strings.Contains(r, "[ctrl+c] copia") })
	before, _, _ := strings.Cut(rows[y], "[ctrl+c] copia")
	x := ansi.StringWidth(before)
	click := func(x int) tea.Cmd {
		_, cmd := h.m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		return cmd
	}
	if click(x-1) != nil {
		t.Fatal("copia anche fuori dalla voce")
	}
	if click(x) == nil {
		t.Fatal("il clic non copia")
	}
	h.see("Messaggio copiato")
	h.m.message = ""
	if _, cmd := h.m.Update(key("ctrl+c")); cmd == nil {
		t.Fatal("ctrl+c non copia")
	}
	h.see("Messaggio copiato")
	h.see("not fully merged") // resta aperto
	h.keys("esc")
	if h.m.dialog != nil {
		t.Fatal("esc non chiude")
	}
}
