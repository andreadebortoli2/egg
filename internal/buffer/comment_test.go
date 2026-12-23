package buffer

import "testing"

func TestCommenti(t *testing.T) {
	all := func(b *Buffer) { b.Select(Pos{0, 0}, Pos{b.LineCount(), 0}) }
	for _, c := range []struct{ open, end, in, want string }{
		{"//", "", "\tif x {\n\t\ty\n\n\t}", "\t// if x {\n\t// \ty\n\n\t// }"},
		{"//", "", "// a\nb", "// // a\n// b"}, // mista: si commenta tutto e poi si torna indietro
		{"#", "", "", "# "},
		{"<!--", "-->", "<p>\n  <b>è</b>\n</p>", "<!-- <p> -->\n<!--   <b>è</b> -->\n<!-- </p> -->"},
		{"REM", "", "REMOTE", "REM REMOTE"},
	} {
		b := FromString(c.in)
		all(b)
		b.ToggleComment(c.open, c.end)
		eq(t, b.String(), c.want)
		all(b)
		b.ToggleComment(c.open, c.end)
		eq(t, b.String(), c.in)
		b.Undo()
		eq(t, b.String(), c.want)
		b.Undo()
		eq(t, b.String(), c.in)
	}
	for in, want := range map[string]string{"//a": "a", "  // a ": "  a ", "/**/": "/**/", "x // a": "x // a"} {
		b := FromString(in)
		b.Uncomment("//", "")
		eq(t, b.String(), want)
	}
	for in, want := range map[string]string{"/**/": "", "/* */": "", "/*a*/": "a", "/* a */  ": "a  "} {
		b := FromString(in)
		b.ToggleComment("/*", "*/")
		eq(t, b.String(), want)
	}
	// un blocco già commentato non si annida
	b := FromString("/* a */\nb")
	all(b)
	b.ToggleComment("/*", "*/")
	eq(t, b.String(), "/* a */\n/* b */")
	// il cursore resta sullo stesso carattere
	b = FromString("  abc")
	b.SetCursor(Pos{0, 3})
	b.ToggleComment("//", "")
	b.Type("X")
	eq(t, b.String(), "  // aXbc")
}
