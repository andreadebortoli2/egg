package format

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIntegrati(t *testing.T) {
	t.Setenv("PATH", "")
	dir := t.TempDir()
	out, tool, err := Source(dir, filepath.Join(dir, "a.go"), "package a\nfunc  f( ){\n}\n", "\t")
	if err != nil || tool != "gofmt" || out != "package a\n\nfunc f() {\n}\n" {
		t.Fatalf("%q %s %v", out, tool, err)
	}
	if _, _, err = Source(dir, filepath.Join(dir, "a.go"), "package a\nfunc {", "\t"); err == nil {
		t.Fatal("errore di sintassi ignorato")
	}
	out, _, err = Source(dir, filepath.Join(dir, "a.json"), `{"b":1.0,"a":[1]}`, "  ")
	if err != nil || out != "{\n  \"b\": 1.0,\n  \"a\": [\n    1\n  ]\n}\n" {
		t.Fatalf("%q %v", out, err)
	}
	for _, n := range []string{"a.php", "a.py", "a.ts", "a.blade.php", "a.txt"} {
		if _, _, err := Source(dir, filepath.Join(dir, n), "x", "  "); err == nil {
			t.Fatal(n, "doveva spiegare cosa manca")
		}
	}
}

// Il Prettier del progetto si trova anche da una sottocartella, ma non fuori
// dalla cartella aperta.
func TestPrettierDelProgetto(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node non installato")
	}
	base := t.TempDir()
	root := filepath.Join(base, "progetto è")
	js := filepath.Join(root, "node_modules", "prettier", "bin", "prettier.cjs")
	sub := filepath.Join(root, "src", "a")
	os.MkdirAll(filepath.Dir(js), 0o755)
	os.MkdirAll(sub, 0o755)
	os.WriteFile(js, []byte(`process.stdin.on("data", d => process.stdout.write(process.argv[2] + "|" + d))`), 0o644)
	out, tool, err := Source(root, filepath.Join(sub, "x.ts"), "città", "  ")
	if err != nil || tool != "Prettier" || out != "--stdin-filepath|città" {
		t.Fatalf("%q %s %v", out, tool, err)
	}
	if findUp(sub, filepath.Join(sub, "x.ts"), "node_modules/prettier/bin/prettier.cjs") != "" {
		t.Fatal("cercato fuori dalla cartella aperta")
	}
}
