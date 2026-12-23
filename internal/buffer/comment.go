package buffer

import "strings"

// ToggleComment commenta le righe selezionate, o toglie il commento se lo sono
// già tutte. end è vuoto per i commenti di riga, altrimenti chiude ogni riga.
func (b *Buffer) ToggleComment(open, end string) { b.comment(open, end, false) }

// Uncomment toglie il commento alle righe selezionate che lo hanno.
func (b *Buffer) Uncomment(open, end string) { b.comment(open, end, true) }

func indentOf(s string) string { return s[:len(s)-len(strings.TrimLeft(s, " \t"))] }

func commented(line, open, end string) bool {
	t := strings.TrimSpace(line)
	if len(t) < len(open)+len(end) || !strings.EqualFold(t[:len(open)], open) || !strings.HasSuffix(t, end) {
		return false
	}
	// REM è una parola: REMOTE non è un commento
	letter := open[len(open)-1]|0x20 >= 'a' && open[len(open)-1]|0x20 <= 'z'
	return !letter || len(t) == len(open) || t[len(open)] == ' '
}

func (b *Buffer) comment(open, end string, off bool) {
	all := b.selLines()
	var lines []int
	for _, l := range all {
		if strings.TrimSpace(b.lines[l]) != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 { // solo righe vuote: si commentano lo stesso
		lines = all
	}
	remove := true
	indent := indentOf(b.lines[lines[0]])
	for _, l := range lines {
		remove = remove && commented(b.lines[l], open, end)
		for !strings.HasPrefix(b.lines[l], indent) {
			indent = indent[:len(indent)-1]
		}
	}
	var edits []Edit
	for _, l := range lines {
		s := b.lines[l]
		is := commented(s, open, end)
		if !remove && !off {
			if end != "" && is {
				continue // un blocco dentro un altro si chiuderebbe prima
			}
			edits = append(edits, Edit{Pos{l, len(indent)}, Pos{l, len(indent)}, open + " "})
			if end != "" {
				edits = append(edits, Edit{Pos{l, len(s)}, Pos{l, len(s)}, " " + end})
			}
			continue
		}
		if !is {
			continue
		}
		from := len(indentOf(s))
		to := from + len(open)
		stop := len(strings.TrimRight(s, " \t")) - len(end)
		if to < len(s) && s[to] == ' ' && (end == "" || to < stop) {
			to++
		}
		edits = append(edits, Edit{Pos{l, from}, Pos{l, to}, ""})
		if end != "" {
			start := stop
			if start > to && s[start-1] == ' ' {
				start--
			}
			edits = append(edits, Edit{Pos{l, start}, Pos{l, stop + len(end)}, ""})
		}
	}
	if len(edits) > 0 {
		b.Apply(edits)
	}
}
