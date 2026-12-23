package buffer

// Mark dice cosa è cambiato in una riga rispetto a un altro testo.
type Mark uint8

const (
	LineChanged  Mark = 1 << iota // riga nuova o modificata
	DeletedAbove                  // prima di questa mancano delle righe
	DeletedBelow                  // dopo questa, l'ultima, mancano delle righe
)

// maxEdits limita il confronto: oltre, tutta la zona conta come cambiata.
const maxEdits = 1000

// Changes confronta il testo b con l'originale a e restituisce un segno per
// riga di b, o nil se sono uguali.
func Changes(a, b []string) []Mark {
	from := 0
	for from < len(a) && from < len(b) && a[from] == b[from] {
		from++
	}
	endA, endB := len(a), len(b)
	for endA > from && endB > from && a[endA-1] == b[endB-1] {
		endA--
		endB--
	}
	if from == endA && from == endB {
		return nil
	}
	marks := make([]Mark, len(b))
	gap := func(a0, a1, b0, b1 int) {
		for i := b0; i < b1; i++ {
			marks[i] |= LineChanged
		}
		if b0 == b1 && a0 < a1 {
			if b0 < len(b) {
				marks[b0] |= DeletedAbove
			} else if b0 > 0 {
				marks[b0-1] |= DeletedBelow
			}
		}
	}
	// le righe che stanno da una parte sola sono cambiate di sicuro: si
	// confrontano solo le altre, e come numeri
	ids := make(map[string]int32, endA-from)
	for _, s := range a[from:endA] {
		if _, ok := ids[s]; !ok {
			ids[s] = int32(len(ids))
		}
	}
	inB := make([]bool, len(ids))
	var xs, ys []int32
	var ax, by []int // da dove viene ogni numero
	for i := from; i < endB; i++ {
		if id, ok := ids[b[i]]; ok {
			inB[id] = true
			ys, by = append(ys, id), append(by, i)
		}
	}
	for i := from; i < endA; i++ {
		if id := ids[a[i]]; inB[id] {
			xs, ax = append(xs, id), append(ax, i)
		}
	}
	pa, pb := from, from
	for _, m := range common(xs, ys) {
		i, j := ax[m[0]], by[m[1]]
		gap(pa, i, pb, j)
		pa, pb = i+1, j+1
	}
	gap(pa, endA, pb, endB)
	return marks
}

// common trova una sottosequenza comune con l'algoritmo di Myers: coppie di
// indici crescenti, nessuna se le differenze sono troppe.
func common(a, b []int32) [][2]int {
	n, m := len(a), len(b)
	if n == 0 || m == 0 {
		return nil
	}
	limit := min(n+m, maxEdits)
	off := limit + 1
	v := make([]int32, 2*limit+3)
	var trace [][]int32 // v dopo ogni passo, per tornare indietro
	for d := 0; d <= limit; d++ {
		done := false
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || k != d && v[off+k-1] < v[off+k+1] {
				x = int(v[off+k+1])
			} else {
				x = int(v[off+k-1]) + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = int32(x)
			if x >= n && y >= m {
				done = true
				break
			}
		}
		if !done {
			trace = append(trace, append([]int32(nil), v[off-d:off+d+1]...))
			continue
		}
		var out [][2]int
		x, y := n, m
		for ; d > 0; d-- {
			at := func(k int) int32 { return trace[d-1][k+d-1] }
			k := x - y
			prev := k - 1
			if k == -d || k != d && at(k-1) < at(k+1) {
				prev = k + 1
			}
			px := int(at(prev))
			py := px - prev
			for x > px && y > py {
				x--
				y--
				out = append(out, [2]int{x, y})
			}
			x, y = px, py
		}
		for x > 0 {
			x--
			out = append(out, [2]int{x, x})
		}
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
		return out
	}
	return nil
}
