package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStato(t *testing.T) {
	f := filepath.Join(t.TempDir(), "egg", "state.json")
	if s, err := Load(f); err != nil || len(s.Repos) != 0 {
		t.Fatal(s, err)
	}
	Update(f, Repo{Path: "/a", Tabs: []Tab{{Path: "x.go", Line: 3}}})
	Update(f, Repo{Path: "/b"})
	s, err := Update(f, Repo{Path: "/a/", Tabs: []Tab{{Path: "y.go"}}})
	if err != nil || len(s.Repos) != 2 || s.Repos[0].Tabs[0].Path != "y.go" {
		t.Fatalf("%+v %v", s, err)
	}
	if s, _ = Forget(f, "/a"); len(s.Repos) != 1 {
		t.Fatalf("%+v", s)
	}
	os.WriteFile(f, []byte("{rotto"), 0o644)
	if s, err = Update(f, Repo{Path: "/c"}); err != nil || len(s.Repos) != 1 {
		t.Fatalf("%+v %v", s, err)
	}
	if _, err := os.Stat(f + ".rotto"); err != nil {
		t.Fatal(err)
	}
}

func TestTemaRicordato(t *testing.T) {
	f := filepath.Join(t.TempDir(), "state.json")
	Update(f, Repo{Path: "/a"})
	if err := SetTheme(f, "Terra"); err != nil {
		t.Fatal(err)
	}
	Update(f, Repo{Path: "/b"})
	if s, _ := Forget(f, "/a"); s.Theme != "Terra" || len(s.Repos) != 1 {
		t.Fatalf("%+v", s)
	}
}
