// Package lang traduce i testi di egg. Nel codice si scrive in italiano, che
// fa anche da chiave; l'inglese è in en.go.
package lang

import "sync/atomic"

const (
	Italian = "it"
	English = "en"
)

// All sono le lingue disponibili, ognuna con il suo nome.
var All = []struct{ Code, Name string }{{Italian, "Italiano"}, {English, "English"}}

var english atomic.Bool // i testi si leggono anche fuori da Update

// Use sceglie la lingua; un codice sconosciuto lascia quella attuale.
func Use(code string) {
	if code == Italian || code == English {
		english.Store(code == English)
	}
}

func Code() string { return Pick(Italian, English) }

// T restituisce il testo nella lingua scelta.
func T(it string) string {
	if english.Load() {
		if s, ok := en[it]; ok {
			return s
		}
	}
	return it
}

// Pick serve quando lo stesso testo italiano ha più traduzioni.
func Pick(it, en string) string {
	if english.Load() {
		return en
	}
	return it
}

// Error è un errore fisso, tradotto quando si mostra.
type Error string

func (e Error) Error() string { return T(string(e)) }
