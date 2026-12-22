package buffer

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// NormalizeNewlines converte CRLF e CR in LF, per il testo incollato.
func NormalizeNewlines(s string) string {
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s)
}

func (b *Buffer) replaceSels(k kind, text func(i int, s Sel) string) {
	edits := make([]Edit, len(b.sels))
	for i, s := range b.sels {
		st, en := s.Range()
		edits[i] = Edit{st, en, text(i, s)}
	}
	b.commit(edits, k, b.cursorsAtEnd)
}

// Type inserisce testo digitato. La digitazione continua è un solo undo,
// spezzato a ogni parola.
func (b *Buffer) Type(text string) {
	space := strings.TrimSpace(text) == ""
	if b.lastKind == kindType && b.lastSpace && !space {
		b.lastKind = kindOther
	}
	b.lastSpace = space
	b.replaceSels(kindType, func(int, Sel) string { return text })
}

// Insert inserisce lo stesso testo in ogni cursore, come passo a sé.
func (b *Buffer) Insert(text string) {
	b.replaceSels(kindOther, func(int, Sel) string { return text })
}

// Newline va a capo mantenendo l'indentazione.
func (b *Buffer) Newline() {
	b.replaceSels(kindOther, func(_ int, s Sel) string {
		st, _ := s.Range()
		line := b.lines[st.Line]
		return "\n" + line[:min(indentLen(line), st.Col)]
	})
}

func (b *Buffer) deleteWith(target func(Pos) Pos) {
	sels := make([]Sel, len(b.sels))
	for i, s := range b.sels {
		if s.Empty() {
			s.Head = target(s.Head)
		}
		sels[i] = s
	}
	// due cursori vicini possono voler cancellare la stessa zona: si unisce
	tmp := Buffer{lines: b.lines}
	tmp.setSels(sels, b.primary)
	var edits []Edit
	for _, s := range tmp.sels {
		if st, en := s.Range(); st != en {
			edits = append(edits, Edit{st, en, ""})
		}
	}
	if len(edits) != len(tmp.sels) {
		// qualche cursore non cancella nulla (inizio o fine file): lo si tiene
		edits = edits[:0]
		for _, s := range tmp.sels {
			st, en := s.Range()
			edits = append(edits, Edit{st, en, ""})
		}
		if !slices.ContainsFunc(edits, func(e Edit) bool { return e.Start != e.End }) {
			return
		}
	}
	b.commit(edits, kindDelete, func(inv []Edit) ([]Sel, int) {
		s, _ := b.cursorsAtEnd(inv)
		return s, tmp.primary
	})
}

func (b *Buffer) Backspace()  { b.deleteWith(b.left) }
func (b *Buffer) Delete()     { b.deleteWith(b.right) }
func (b *Buffer) DeleteWord() { b.deleteWith(b.wordLeft) }
func (b *Buffer) DeleteWordRight() {
	b.deleteWith(b.wordRight)
}

// IndentUnit deduce l'indentazione usata nel file.
func (b *Buffer) IndentUnit() string {
	best := 0
	for i, l := range b.lines {
		if i > 2000 {
			break
		}
		if strings.HasPrefix(l, "\t") {
			return "\t"
		}
		n := indentLen(l)
		// si ignora l'allineamento dei commenti a blocco (" * ...")
		if n >= 2 && n < len(l) && l[n] != '*' && (best == 0 || n < best) {
			best = n
		}
	}
	if best == 0 || best > 8 {
		best = 4
	}
	return strings.Repeat(" ", best)
}

// Tab indenta le righe selezionate, oppure inserisce un'indentazione.
func (b *Buffer) Tab(unit string) {
	multi := slices.ContainsFunc(b.sels, func(s Sel) bool { return s.Anchor.Line != s.Head.Line })
	if !multi {
		b.replaceSels(kindOther, func(_ int, s Sel) string {
			if unit == "\t" {
				return unit
			}
			st, _ := s.Range()
			v := VisualCol(b.lines[st.Line], st.Col)
			return strings.Repeat(" ", len(unit)-v%len(unit))
		})
		return
	}
	b.eachLine(func(l string) (int, string) {
		if l == "" {
			return 0, ""
		}
		return 0, unit
	})
}

// Outdent toglie un livello di indentazione alle righe con un cursore.
func (b *Buffer) Outdent(unit string) {
	b.eachLine(func(l string) (int, string) {
		if strings.HasPrefix(l, "\t") {
			return 1, ""
		}
		n := 0
		for n < len(l) && n < max(len(unit), 2) && l[n] == ' ' {
			n++
		}
		return n, ""
	})
}

// selLines elenca le righe toccate dalle selezioni, senza duplicati.
func (b *Buffer) selLines() []int {
	var out []int
	for _, s := range b.sels {
		st, en := s.Range()
		if en.Col == 0 && en.Line > st.Line {
			en.Line--
		}
		for l := st.Line; l <= en.Line; l++ {
			if len(out) == 0 || out[len(out)-1] < l {
				out = append(out, l)
			}
		}
	}
	return out
}

// eachLine sostituisce i primi n byte di ogni riga toccata.
func (b *Buffer) eachLine(f func(string) (int, string)) {
	var edits []Edit
	delta := map[int]int{}
	for _, l := range b.selLines() {
		if n, t := f(b.lines[l]); n > 0 || t != "" {
			edits = append(edits, Edit{Pos{l, 0}, Pos{l, n}, t})
			delta[l] = len(t) - n
		}
	}
	sels, primary := slices.Clone(b.sels), b.primary
	b.commit(edits, kindOther, func([]Edit) ([]Sel, int) {
		for i := range sels {
			for _, p := range []*Pos{&sels[i].Anchor, &sels[i].Head} {
				if p.Col > 0 {
					p.Col = max(0, p.Col+delta[p.Line])
				}
			}
		}
		return sels, primary
	})
}

// Copy restituisce il testo selezionato; senza selezione, le righe intere.
func (b *Buffer) Copy() string {
	b.clip, b.clipLines = nil, true
	for _, s := range b.sels {
		if !s.Empty() {
			b.clipLines = false
		}
	}
	if b.clipLines {
		for _, l := range b.selLines() {
			b.clip = append(b.clip, b.lines[l]+"\n")
		}
		return strings.Join(b.clip, "")
	}
	for _, s := range b.sels {
		b.clip = append(b.clip, b.selText(s))
	}
	return strings.Join(b.clip, "\n")
}

// Cut copia e cancella.
func (b *Buffer) Cut() string {
	text := b.Copy()
	if !b.clipLines {
		b.replaceSels(kindOther, func(int, Sel) string { return "" })
		return text
	}
	var edits []Edit
	lines := b.selLines()
	for i := 0; i < len(lines); {
		j := i
		for j+1 < len(lines) && lines[j+1] == lines[j]+1 {
			j++
		}
		first, last := lines[i], lines[j]
		e := Edit{Pos{first, 0}, Pos{last + 1, 0}, ""}
		if last == len(b.lines)-1 {
			e.End = Pos{last, len(b.lines[last])}
			if first > 0 {
				e.Start = Pos{first - 1, len(b.lines[first-1])}
			}
		}
		if e.Start != e.End {
			edits = append(edits, e)
		}
		i = j + 1
	}
	b.commit(edits, kindOther, b.cursorsAtEnd)
	return text
}

// Paste incolla. Se il testo è l'ultima copia fatta qui con altrettanti
// cursori, ogni cursore riceve la sua parte.
func (b *Buffer) Paste(text string) {
	text = NormalizeNewlines(text)
	sep := "\n"
	if b.clipLines {
		sep = ""
	}
	own := len(b.clip) > 0 && text == strings.Join(b.clip, sep)
	if own && b.clipLines && !slices.ContainsFunc(b.sels, func(s Sel) bool { return !s.Empty() }) {
		// righe intere: si inseriscono sopra la riga del cursore
		lines := b.selLines()
		edits := make([]Edit, len(lines))
		for i, l := range lines {
			t := text
			if len(b.clip) == len(lines) {
				t = b.clip[i]
			}
			edits[i] = Edit{Pos{l, 0}, Pos{l, 0}, t}
		}
		sels, primary := slices.Clone(b.sels), b.primary
		b.commit(edits, kindOther, func(inv []Edit) ([]Sel, int) {
			for i := range sels {
				j, _ := slices.BinarySearch(lines, sels[i].Head.Line)
				p := Pos{inv[j].End.Line, sels[i].Head.Col}
				sels[i] = Sel{p, p}
			}
			return sels, primary
		})
		return
	}
	if own && len(b.clip) == len(b.sels) {
		b.replaceSels(kindOther, func(i int, _ Sel) string { return b.clip[i] })
		return
	}
	b.Insert(text)
}

// ---- ricerca ----

// Match è un'occorrenza trovata.
type Match struct{ Start, End Pos }

// matchFold dice quanti byte di s corrispondono a needle senza distinguere le
// maiuscole, oppure -1.
func matchFold(s, needle string) int {
	i := 0
	for _, nr := range needle {
		if i >= len(s) {
			return -1
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if lower(r) != lower(nr) {
			return -1
		}
		i += n
	}
	return i
}

func lower(r rune) rune {
	if r < 0x80 {
		if 'A' <= r && r <= 'Z' {
			r += 'a' - 'A'
		}
		return r
	}
	return []rune(strings.ToLower(string(r)))[0]
}

// FindAll cerca needle in tutto il testo, senza sovrapposizioni.
func (b *Buffer) FindAll(needle string, fold bool) []Match {
	if needle == "" {
		return nil
	}
	var out []Match
	parts := strings.Split(needle, "\n")
	if len(parts) == 1 {
		for l, s := range b.lines {
			for from := 0; from < len(s); {
				at, n := -1, len(needle)
				if fold {
					for i := from; i < len(s); {
						if m := matchFold(s[i:], needle); m >= 0 {
							at, n = i, m
							break
						}
						_, w := utf8.DecodeRuneInString(s[i:])
						i += w
					}
				} else if i := strings.Index(s[from:], needle); i >= 0 {
					at = from + i
				}
				if at < 0 {
					break
				}
				out = append(out, Match{Pos{l, at}, Pos{l, at + n}})
				from = at + n
			}
		}
		return out
	}
	last := len(parts) - 1
	minStart := Pos{}
	for l := 0; l+last < len(b.lines); l++ {
		s := b.lines[l]
		start := Pos{l, len(s) - len(parts[0])}
		if !strings.HasSuffix(s, parts[0]) || start.Before(minStart) ||
			!slices.Equal(b.lines[l+1:l+last], parts[1:last]) ||
			!strings.HasPrefix(b.lines[l+last], parts[last]) {
			continue
		}
		end := Pos{l + last, len(parts[last])}
		out = append(out, Match{start, end})
		minStart = end
	}
	return out
}

// expandWords seleziona la parola sotto ogni cursore vuoto.
func (b *Buffer) expandWords() bool {
	changed := false
	sels := slices.Clone(b.sels)
	for i, s := range sels {
		if s.Empty() {
			lo, hi := b.wordAt(s.Head)
			if lo != hi {
				sels[i] = Sel{lo, hi}
				changed = true
			}
		}
	}
	if changed {
		b.setSels(sels, b.primary)
		b.lastKind = kindOther
	}
	return changed
}

// AddNext seleziona la parola sotto il cursore o, se c'è già una selezione,
// aggiunge la prossima ripetizione (ctrl+d).
func (b *Buffer) AddNext() bool {
	if slices.ContainsFunc(b.sels, Sel.Empty) {
		return b.expandWords()
	}
	needle := b.selText(b.Primary())
	taken := map[Pos]bool{}
	for _, s := range b.sels {
		st, _ := s.Range()
		taken[st] = true
	}
	matches := b.FindAll(needle, false)
	_, from := b.Primary().Range()
	at, _ := slices.BinarySearchFunc(matches, from, func(m Match, p Pos) int { return cmpPos(m.Start, p) })
	for i := range matches {
		m := matches[(at+i)%len(matches)]
		if taken[m.Start] || b.overlapsSel(m) {
			continue
		}
		b.setSels(append(slices.Clone(b.sels), Sel{m.Start, m.End}), len(b.sels))
		b.lastKind = kindOther
		return true
	}
	return false
}

func (b *Buffer) overlapsSel(m Match) bool {
	return slices.ContainsFunc(b.sels, func(s Sel) bool {
		st, en := s.Range()
		return m.Start.Before(en) && st.Before(m.End)
	})
}

// SelectAllMatches seleziona tutte le ripetizioni nel file (ctrl+shift+l).
func (b *Buffer) SelectAllMatches() int {
	if b.Primary().Empty() {
		p := b.Primary().Head
		lo, hi := b.wordAt(p)
		if lo == hi {
			return 0
		}
		b.Select(lo, hi)
	}
	cur, _ := b.Primary().Range()
	matches := b.FindAll(b.selText(b.Primary()), false)
	if len(matches) == 0 {
		return 0
	}
	sels, primary := make([]Sel, len(matches)), 0
	for i, m := range matches {
		sels[i] = Sel{m.Start, m.End}
		if !cur.Before(m.Start) {
			primary = i
		}
	}
	b.setSels(sels, primary)
	b.lastKind = kindOther
	return len(sels)
}
