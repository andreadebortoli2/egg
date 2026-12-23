package preview

import (
	"bytes"
	"fmt"
	"html"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/andreadebortoli2/egg/internal/editor"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/theme"
)

type style struct {
	fg, bg                       theme.RGB
	bold, italic, under, crossed bool
}

func (s style) sgr() string {
	out := theme.SGR(s.fg, s.bg, s.bold)
	if s.italic {
		out += "\x1b[3m"
	}
	if s.under {
		out += "\x1b[4m"
	}
	if s.crossed {
		out += "\x1b[9m"
	}
	return out
}

type span struct {
	text string
	st   style
}

type line []span

func (l line) width() int {
	n := 0
	for _, s := range l {
		n += ansi.StringWidth(s.text)
	}
	return n
}

func (l line) plain() string {
	var sb strings.Builder
	for _, s := range l {
		sb.WriteString(s.text)
	}
	return sb.String()
}

var (
	plain = style{fg: theme.Fg, bg: theme.Bg}
	faint = style{fg: theme.Dim, bg: theme.Bg}
	rule  = style{fg: theme.Line, bg: theme.Bg}
)

type glyph struct {
	s  string
	w  int
	st style
}

func glyphs(spans []span) []glyph {
	var out []glyph
	for _, s := range spans {
		for g := uniseg.NewGraphemes(s.text); g.Next(); {
			out = append(out, glyph{g.Str(), ansi.StringWidth(g.Str()), s.st})
		}
	}
	return out
}

func join(gs []glyph) line {
	var out line
	for _, g := range gs {
		if n := len(out); n > 0 && out[n-1].st == g.st {
			out[n-1].text += g.s
		} else {
			out = append(out, span{g.s, g.st})
		}
	}
	return out
}

// wrap manda a capo tra le parole; dentro, solo se una non ci sta da sola.
func wrap(spans []span, w int) []line {
	w = max(w, 1)
	var out []line
	var cur []glyph
	width := 0
	emit := func(gs []glyph) {
		for len(gs) > 0 && gs[len(gs)-1].s == " " {
			gs = gs[:len(gs)-1]
		}
		out = append(out, join(gs))
	}
	for _, g := range glyphs(spans) {
		if g.s == "\n" {
			emit(cur)
			cur, width = nil, 0
			continue
		}
		if g.s == " " && (len(cur) == 0 || width >= w) {
			continue // uno spazio non comincia una riga
		}
		if width+g.w > w && len(cur) > 0 {
			i := len(cur) - 1
			for i > 0 && cur[i].s != " " {
				i--
			}
			if i > 0 {
				emit(cur[:i])
				cur = append([]glyph(nil), cur[i+1:]...)
			} else {
				emit(cur)
				cur = nil
			}
			width = 0
			for _, c := range cur {
				width += c.w
			}
		}
		cur = append(cur, g)
		width += g.w
	}
	if len(cur) > 0 || len(out) == 0 {
		emit(cur)
	}
	return out
}

// chop manda a capo il codice dove finisce lo spazio, senza toccare gli spazi.
func chop(spans []span, w int) []line {
	w = max(w, 1)
	var out []line
	var cur []glyph
	width := 0
	for _, g := range glyphs(spans) {
		if width+g.w > w && len(cur) > 0 {
			out = append(out, join(cur))
			cur, width = nil, 0
		}
		cur = append(cur, g)
		width += g.w
	}
	return append(out, join(cur))
}

func pad(l line, w int, st style) line {
	if n := w - l.width(); n > 0 {
		return append(l[:len(l):len(l)], span{strings.Repeat(" ", n), st})
	}
	return l
}

var parser = goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()

type renderer struct{ src []byte }

func render(src string, w int) []line {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	var out []line
	r := renderer{}
	// l'intestazione YAML non fa parte del Markdown
	if rest, ok := strings.CutPrefix(src, "---\n"); ok {
		if head, body, ok := strings.Cut(rest, "\n---\n"); ok {
			out = append(r.code("yaml", strings.Split(head, "\n"), w), nil)
			src = body
		}
	}
	r.src = []byte(src)
	return append(out, r.children(parser.Parse(text.NewReader(r.src)), w, false)...)
}

// children disegna i blocchi dentro n, separati da una riga vuota.
func (r renderer) children(n ast.Node, w int, tight bool) []line {
	var out []line
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		ls := r.block(c, w)
		if len(ls) == 0 {
			continue
		}
		if len(out) > 0 && !tight {
			out = append(out, nil)
		}
		out = append(out, ls...)
	}
	return out
}

func prefix(ls []line, first, rest span) []line {
	out := make([]line, len(ls))
	for i, l := range ls {
		p := rest
		if i == 0 {
			p = first
		}
		out[i] = append(line{p}, l...)
	}
	return out
}

func (r renderer) block(n ast.Node, w int) []line {
	w = max(w, 8)
	switch n := n.(type) {
	case *ast.Heading:
		st := style{fg: theme.Accent, bg: theme.Bg, bold: true}
		if n.Level > 2 {
			st.fg = theme.Teal
		}
		ls := wrap(r.inline(n, st), w)
		if n.Level <= 2 {
			mark := "─"
			if n.Level == 1 {
				mark = "━"
			}
			ls = append(ls, line{{strings.Repeat(mark, w), rule}})
		}
		return ls
	case *ast.Blockquote:
		bar := span{"│ ", style{fg: theme.Accent, bg: theme.Bg}}
		return prefix(r.children(n, w-2, false), bar, bar)
	case *ast.List:
		var out []line
		num := n.Start
		last := n.Start + n.ChildCount() - 1
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			mark := "• "
			if n.IsOrdered() {
				mark = fmt.Sprintf("%*d. ", len(fmt.Sprint(last)), num)
				num++
			}
			mw := ansi.StringWidth(mark)
			ls := r.children(c, w-mw, n.IsTight)
			if len(ls) == 0 {
				ls = []line{nil}
			}
			if len(out) > 0 && !n.IsTight {
				out = append(out, nil)
			}
			out = append(out, prefix(ls, span{mark, style{fg: theme.Accent, bg: theme.Bg}}, span{strings.Repeat(" ", mw), plain})...)
		}
		return out
	case *ast.FencedCodeBlock:
		return r.code(string(n.Language(r.src)), r.raw(n), w)
	case *ast.CodeBlock:
		return r.code("", r.raw(n), w)
	case *ast.HTMLBlock:
		var out []line
		ls := r.raw(n)
		if n.HasClosure() {
			ls = append(ls, strings.TrimRight(string(n.ClosureLine.Value(r.src)), "\n"))
		}
		if strings.HasPrefix(strings.TrimSpace(strings.Join(ls, "\n")), "<!--") {
			return nil
		}
		for _, l := range ls {
			out = append(out, wrap([]span{{theme.Clean(l), faint}}, w)...)
		}
		return out
	case *ast.ThematicBreak:
		return []line{{{strings.Repeat("─", w), rule}}}
	case *ast.LinkReferenceDefinition:
		return nil
	case *east.Table:
		return r.table(n, w)
	}
	if c := n.FirstChild(); c != nil && c.Type() == ast.TypeBlock {
		return r.children(n, w, false)
	}
	spans := r.inline(n, plain)
	if len(spans) == 0 {
		return nil
	}
	return wrap(spans, w)
}

func (r renderer) raw(n ast.Node) []string {
	var out []string
	for i := range n.Lines().Len() {
		s := n.Lines().At(i)
		out = append(out, strings.TrimRight(string(s.Value(r.src)), "\n"))
	}
	return out
}

func (r renderer) code(name string, ls []string, w int) []line {
	for i := range ls {
		ls[i] = ansi.Strip(strings.ReplaceAll(ls[i], "\t", "    "))
	}
	hl := editor.ColorizeAs(name, ls)
	base := style{fg: theme.Fg, bg: theme.Raised}
	var out []line
	for i, l := range ls {
		var spans []span
		from := 0
		for _, s := range hl.Spans(i) {
			end := min(s.End, len(l))
			c := s.Color
			if c == 0 {
				c = theme.Fg
			}
			spans = append(spans, span{theme.Clean(l[from:end]), style{fg: c, bg: theme.Raised}})
			from = end
		}
		spans = append(spans, span{theme.Clean(l[from:]), base})
		for _, p := range chop(spans, w-2) {
			out = append(out, pad(append(line{{" ", base}}, p...), w, base))
		}
	}
	return out
}

func (r renderer) table(n *east.Table, w int) []line {
	var rows [][][]span
	cols := len(n.Alignments)
	for row := n.FirstChild(); row != nil; row = row.NextSibling() {
		st := plain
		if len(rows) == 0 {
			st = style{fg: theme.Accent, bg: theme.Bg, bold: true}
		}
		var cells [][]span
		for c := row.FirstChild(); c != nil; c = c.NextSibling() {
			cells = append(cells, r.inline(c, st))
		}
		cols = max(cols, len(cells))
		rows = append(rows, cells)
	}
	if cols == 0 {
		return nil
	}
	widths, top := make([]int, cols), 0
	for _, cells := range rows {
		for j, c := range cells {
			for _, l := range wrap(c, 1<<20) {
				widths[j] = max(widths[j], l.width())
				top = max(top, widths[j])
			}
		}
	}
	// se non ci sta si restringono le colonne più larghe
	for ; top > 4; top-- {
		sum := 3 * (cols - 1)
		for _, x := range widths {
			sum += min(x, top)
		}
		if sum <= w {
			break
		}
	}
	var out []line
	for i, cells := range rows {
		parts, tall := make([][]line, cols), 1
		for j := range parts {
			widths[j] = min(widths[j], top)
			if j < len(cells) {
				parts[j] = wrap(cells[j], widths[j])
				tall = max(tall, len(parts[j]))
			}
		}
		for y := range tall {
			var l line
			for j, p := range parts {
				if j > 0 {
					l = append(l, span{" │ ", rule})
				}
				var c line
				if y < len(p) {
					c = p[y]
				}
				space := widths[j] - c.width()
				if j < len(n.Alignments) && space > 0 {
					switch n.Alignments[j] {
					case east.AlignRight:
						c = append(line{{strings.Repeat(" ", space), plain}}, c...)
					case east.AlignCenter:
						c = append(line{{strings.Repeat(" ", space/2), plain}}, c...)
					}
				}
				l = append(l, pad(c, widths[j], plain)...)
			}
			out = append(out, l)
		}
		if i == 0 {
			marks := make([]string, cols)
			for j := range marks {
				marks[j] = strings.Repeat("─", widths[j])
			}
			out = append(out, line{{strings.Join(marks, "─┼─"), rule}})
		}
	}
	return out
}

func (r renderer) inline(n ast.Node, st style) []span {
	var out []span
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Text:
			b := c.Segment.Value(r.src)
			if !c.IsRaw() {
				b = util.UnescapePunctuations(b)
			}
			out = append(out, span{theme.Clean(html.UnescapeString(string(b))), st})
			switch {
			case c.HardLineBreak():
				out = append(out, span{"\n", st})
			case c.SoftLineBreak():
				out = append(out, span{" ", st})
			}
		case *ast.String:
			out = append(out, span{theme.Clean(string(c.Value)), st})
		case *ast.CodeSpan:
			code := st
			code.fg, code.bg = theme.Const, theme.Raised
			var b bytes.Buffer
			for t := c.FirstChild(); t != nil; t = t.NextSibling() {
				if t, ok := t.(*ast.Text); ok {
					b.Write(t.Segment.Value(r.src))
				}
			}
			out = append(out, span{theme.Clean(b.String()), code})
		case *ast.Emphasis:
			e := st
			if c.Level >= 2 {
				e.bold = true
			} else {
				e.italic = true
			}
			out = append(out, r.inline(c, e)...)
		case *east.Strikethrough:
			e := st
			e.crossed = true
			out = append(out, r.inline(c, e)...)
		case *ast.Link:
			in := r.inline(c, linkStyle(st))
			out = append(out, in...)
			if url := string(c.Destination); strings.Contains(url, "://") && line(in).plain() != url {
				f := faint
				f.bold = false
				out = append(out, span{" (" + theme.Clean(url) + ")", f})
			}
		case *ast.AutoLink:
			out = append(out, span{theme.Clean(string(c.Label(r.src))), linkStyle(st)})
		case *ast.Image:
			alt := line(r.inline(c, st)).plain()
			if alt == "" {
				alt = string(c.Destination)
			}
			out = append(out, span{"[" + lang.T("immagine: ") + theme.Clean(alt) + "]", faint})
		case *ast.RawHTML:
			var b strings.Builder
			for i := range c.Segments.Len() {
				s := c.Segments.At(i)
				b.Write(s.Value(r.src))
			}
			if strings.HasPrefix(strings.ToLower(b.String()), "<br") {
				out = append(out, span{"\n", st})
			}
		case *east.TaskCheckBox:
			mark := "[ ] "
			if c.IsChecked {
				mark = "[✓] "
			}
			out = append(out, span{mark, style{fg: theme.Green, bg: theme.Bg}})
		default:
			out = append(out, r.inline(c, st)...)
		}
	}
	return out
}

func linkStyle(st style) style {
	st.fg, st.under = theme.Blue, true
	return st
}
