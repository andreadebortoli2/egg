package editor

import (
	"strings"
	"testing"
)

func TestSegniDiCommento(t *testing.T) {
	vue := strings.Split("<template>\n<p/>\n</template>\n<script>\nlet a\n</script>\n<style>\na{}\n</style>\n<i/>", "\n")
	for _, c := range []struct {
		path  string
		lines []string
		line  int
		want  string
	}{
		{"a.go", nil, 0, "//"}, {"A.PY", nil, 0, "#"}, {"a.sql", nil, 0, "--"}, {"a.css", nil, 0, "/**/"},
		{"x.blade.php", nil, 0, "{{----}}"}, {"x.php", nil, 0, "//"}, {"Dockerfile", nil, 0, "#"}, {".env.example", nil, 0, "#"},
		{"a.vue", vue, 1, "<!---->"}, {"a.vue", vue, 4, "//"}, {"a.vue", vue, 7, "/**/"}, {"a.vue", vue, 9, "<!---->"},
	} {
		open, end, ok := CommentMarks(c.path, c.lines, c.line)
		if !ok || open+end != c.want {
			t.Errorf("%s:%d %q %q %v", c.path, c.line, open, end, ok)
		}
	}
	if _, _, ok := CommentMarks("a.txt", nil, 0); ok {
		t.Error("txt non ha commenti")
	}
}
