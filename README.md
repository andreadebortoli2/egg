# egg

Editor da terminale per lavorare sulle repository git, scritto in Go.

## Installazione

Servono Go 1.27, `git` e [`ripgrep`](https://github.com/BurntSushi/ripgrep) (`scoop install ripgrep`).

```powershell
go install .
```

## Uso

```
egg              apre la cartella corrente
egg <percorso>   apre una cartella o un file
egg --keys       mostra i tasti ricevuti dal terminale
```

I file si salvano da soli dopo un secondo di pausa, al cambio di tab o finestra, prima di ogni operazione git e in uscita. Se un file è cambiato anche su disco, egg chiede quale versione tenere.

## Scorciatoie

| Tasto | Azione |
|---|---|
| `ctrl+o` | Apri una repo recente o un percorso |
| `ctrl+p` | Cerca un file; `>` comandi; `%` testo nella repo |
| `ctrl+ò`, `f12` | Apri il terminale nella repo; di nuovo per chiuderlo |
| `alt+shift+f` | Formatta il file |
| `ctrl+d` | Seleziona la prossima ripetizione |
| `ctrl+shift+l` | Seleziona tutte le ripetizioni |
| `ctrl+c`, `ctrl+x`, `ctrl+v` | Copia, taglia, incolla (senza selezione: la riga) |
| `ctrl+z`, `ctrl+y` | Annulla, ripeti |
| `ctrl+f`, `ctrl+g` | Trova, vai alla riga |
| `ctrl+b` | Vai all'albero; di nuovo per nasconderlo |
| `ctrl+shift+g` | Modifiche e diff |
| `ctrl+pgup`, `ctrl+pgdn` | Cambia tab |
| `ctrl+s`, `ctrl+w`, `ctrl+q` | Salva, chiudi tab, esci |
| `alt+clic` | Aggiungi un cursore |

I tab si chiudono anche con un clic sulla `×` o con il tasto centrale; il terminale con `terminale ×` in alto a destra. `ctrl+ò` lo chiude anche da dentro il pannello, quando PowerShell è al prompt. Chiuderlo termina i programmi in esecuzione al suo interno.

Per formattare egg usa: gofmt per Go, Pint del progetto per PHP, ruff o black per Python, Prettier (del progetto, poi globale) per JS, TS, CSS, HTML, Vue, Markdown, YAML e JSON. Il JSON funziona anche senza Prettier.

Nell'albero: `invio` apre, `n` crea (con `/` finale una cartella), `r` rinomina, `canc` sposta nel Cestino.

Nelle modifiche: `spazio` mette o toglie dallo stage, `a` tutto in stage, `c` commit, `invio` apre il file.

Pull, fetch --prune, checkout, branch -d, commit e push sono in `ctrl+p` `>`. egg non usa mai `--force` né `branch -D`.

`ctrl+shift+l` e `ctrl+shift+g` richiedono un terminale che distingua questi tasti, come Windows Terminal 1.25. Altrimenti le stesse azioni sono nella palette.

## Sviluppo

```powershell
go test ./...
```

Lo stato (repo recenti e tab) è in `%APPDATA%\egg\state.json`.
