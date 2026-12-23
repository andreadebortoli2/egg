# egg

**Italiano** · [English](README.en.md)

Editor da terminale per lavorare sulle repository git, per Windows.

## Installazione

Apri **PowerShell** dal menu Start, senza «Esegui come amministratore». Copia un comando alla volta, premi invio e aspetta che finisca prima di passare al successivo.

**1. Controlla se hai scoop**, il programma che installa egg:

```powershell
scoop --version
```

Se compare un errore rosso, installalo con questi due comandi (al primo, se chiede conferma, rispondi `S` o `Y`). Altrimenti vai al punto 2.

```powershell
Set-ExecutionPolicy RemoteSigned -Scope CurrentUser
```

```powershell
Invoke-RestMethod https://get.scoop.sh | Invoke-Expression
```

**2. Controlla se hai git:**

```powershell
git --version
```

Se compare un errore rosso:

```powershell
scoop install git
```

**3. Installa egg:**

```powershell
scoop bucket add egg https://github.com/andreadebortoli2/egg
```

```powershell
scoop install egg/egg
```

**4. Controlla che sia andato tutto bene.** Chiudi PowerShell, riaprilo e scrivi:

```powershell
egg --version
```

Deve rispondere `egg` e un numero, uguale a quello dell'[ultima versione](https://github.com/andreadebortoli2/egg/releases/latest). Se risponde `egg dev` o altro, vedi [Qualcosa non va](#qualcosa-non-va).

**5. Aprilo** nella cartella del tuo progetto:

```powershell
cd C:\percorso\del\progetto
```

```powershell
egg
```

`f10` mostra i comandi, `ctrl+q` esce.

## Lingua

egg parte in italiano se Windows è in italiano, altrimenti in inglese. Per cambiarla: `ctrl+p`, scrivi `>lingua` e scegli. egg ricorda la scelta.

## Aggiornamento

Chiudi egg e lancia:

```powershell
scoop update; scoop update egg
```

Servono tutti e due: il primo scarica l'elenco delle novità, il secondo aggiorna egg. Poi controlla con `egg --version`.

## Qualcosa non va

**`egg --version` risponde `egg dev`.** Stai usando una vecchia copia compilata a mano, che non si aggiorna. Cerca dov'è:

```powershell
where.exe egg
```

Quella giusta contiene `scoop\shims`. Se ce n'è una in `go\bin`, chiudi egg ed eliminala:

```powershell
Remove-Item "$HOME\go\bin\egg.exe"
```

Poi riapri PowerShell. Se `scoop\shims` non compariva, riparti dal punto 3 dell'installazione.

**`egg` non viene riconosciuto.** Chiudi tutte le finestre del terminale e riaprine una. Se non basta, ripeti il punto 3.

**La versione resta vecchia dopo l'aggiornamento.** Controlla che egg sia chiuso in tutte le finestre e ripeti il comando di [aggiornamento](#aggiornamento) intero.

**Al posto delle icone ci sono dei quadratini.** Manca il font: vedi qui sotto.

## Extra facoltativi

egg funziona già così. Installa solo quello che ti serve, poi riavvia egg.

### Icone dell'albero

```powershell
scoop bucket add nerd-fonts
```

```powershell
scoop install nerd-fonts/Go-Mono-NF
```

Poi scegli il font in Windows Terminal: Impostazioni → il tuo profilo → Aspetto → Tipo di carattere. Se preferisci farne a meno: `ctrl+p`, scrivi `>icone` e scegli «Mostra o nascondi icone dell'albero».

### Terminale

Alcune scorciatoie e il pannello di `ctrl+ò` richiedono Windows Terminal 1.25 o successivo:

```powershell
winget install Microsoft.WindowsTerminal
```

### Suggerimenti ed errori nel codice

Per PHP, JavaScript, TypeScript, Python, HTML, CSS e JSON serve Node.js (se `node --version` risponde, salta il primo comando):

```powershell
scoop install nodejs-lts
```

```powershell
npm install -g intelephense typescript pyright vscode-langservers-extracted
```

Per Go, con Go già installato:

```powershell
go install golang.org/x/tools/gopls@latest
```

### Formattazione con `alt+shift+f`

Go e JSON funzionano senza installare nulla.

| File | Comando |
|---|---|
| JS, TS, CSS, HTML, Vue, Markdown, YAML | `npm install -g prettier` |
| Python | `scoop install ruff` |
| PHP (dentro il progetto) | `composer require laravel/pint --dev` |

## Uso

```
egg              apre la cartella corrente
egg <percorso>   apre una cartella o un file
egg --keys       mostra i tasti ricevuti dal terminale
egg --version    mostra la versione
```

Senza file aperti, al posto dell'editor c'è un uovo con i comandi principali intorno.

I file si salvano da soli dopo un secondo di pausa, al cambio di tab o finestra, prima di ogni operazione git e in uscita. Se un file è cambiato anche su disco, egg chiede quale versione tenere.

## Scorciatoie

Le principali:

| Tasto | Azione |
|---|---|
| `f10` | Comandi base (anche con un clic su `f10 aiuto` in alto a destra) |
| `ctrl+o` | Apri una cartella: recente, cercata per nome o da un percorso |
| `ctrl+p` | Cerca un file; `>` comandi; `%` testo nella repo (esclusi i file ignorati da git, come `.env`) |
| `ctrl+ò`, `f12` | Apri il terminale nella repo; di nuovo per chiuderlo |
| `ctrl+f`, `ctrl+g` | Trova, vai alla riga |
| `ctrl+b` | Vai all'albero; di nuovo per nasconderlo |
| `ctrl+shift+g` | Modifiche, diff e cronologia dei commit |
| `ctrl+s`, `ctrl+w`, `ctrl+q` | Salva, chiudi tab, esci |

Tutte le altre:

| Tasto | Azione |
|---|---|
| `alt+c`, `alt+w` | In `ctrl+f` e nella ricerca `%`: distingui maiuscole/minuscole, solo parole intere (anche con un clic) |
| `ctrl+n`, `alt+n` | Nuovo file, nuova cartella |
| `alt+v` | Cambia vista: tabella per CSV ed Excel, testo formattato per il Markdown |
| `alt+su`, `alt+giù` | Sposta la riga o le righe selezionate |
| `alt+shift+giù` | Copia sotto la riga o le righe selezionate |
| `alt+shift+f` | Formatta il file |
| `ctrl+k` `ctrl+c` | Commenta la riga o le righe selezionate, o toglie il commento. `ctrl` si può tenere premuto; `ctrl+k` `ctrl+u` toglie soltanto |
| `ctrl+d` | Seleziona la prossima ripetizione |
| `ctrl+shift+l` | Seleziona tutte le ripetizioni |
| `ctrl+c`, `ctrl+x`, `ctrl+v` | Copia, taglia, incolla (senza selezione: la riga) |
| `ctrl+z`, `ctrl+y` | Annulla, ripeti |
| `ctrl+pgup`, `ctrl+pgdn` | Cambia tab |
| `ctrl+spazio` | Suggerimenti (compaiono anche scrivendo; `invio` o `tab` accetta) |
| `f1` | Informazioni sul simbolo e sul problema sotto il cursore |
| `f3`, `ctrl+clic` | Vai alla definizione; `shift+f3` torna indietro |
| `f2` | Rinomina il simbolo in tutto il progetto (nell'albero: rinomina il file) |
| `f4` | Trova gli utilizzi del simbolo; `shift+f3` torna indietro |
| `f8` | Prossimo problema |
| `alt+clic` | Aggiungi un cursore |

### Tab e terminale

I tab si chiudono anche con un clic sulla `×` o con il tasto centrale; il terminale con `terminale ×` in alto a destra. `ctrl+ò` lo chiude anche da dentro il pannello, quando PowerShell è al prompt. Chiuderlo termina i programmi in esecuzione al suo interno.

Con il terminale di `ctrl+ò` aperto, Windows Terminal usa `alt+giù` per passare a quel pannello e `alt+shift+giù` per ridimensionarlo. In quel caso i comandi sulle righe restano nella palette.

`ctrl+shift+l` e `ctrl+shift+g` richiedono un terminale che distingua questi tasti, come Windows Terminal 1.25. Altrimenti le stesse azioni sono nella palette.

### Aprire una cartella

`ctrl+o` elenca le cartelle recenti e, più tenui, le altre trovate sul PC: nella cartella utente, fino a 5 livelli, e accanto alle recenti. Il segno `git` indica le repository, che contano come una cartella sola.

- Scrivi parte del nome per filtrarle, `invio` apre.
- `tab` entra nella cartella scelta e mostra quelle dentro, `maiusc+tab` torna a quella sopra. Per un altro disco scrivi per esempio `D:\`.
- `canc` o la `×` tolgono una cartella dalle recenti. Sul disco non cambia nulla.

### Larghezza delle colonne

Trascina con il mouse il bordo tra la colonna di sinistra e il contenuto. Un doppio clic sul bordo riporta la larghezza automatica. egg ricorda la scelta.

### Righe modificate e blocchi

Accanto al numero di riga una linea verde segna le righe nuove o cambiate rispetto all'ultimo commit, un trattino rosso il punto in cui ne mancano. I file non ancora in un commit non hanno segni.

La linea verticale grigia nel codice unisce le righe del blocco in cui si trova il cursore.

### Albero dei file

Nell'albero: `invio` apre, `n` crea un file, `N` una cartella, `r` o `f2` rinomina, `canc` sposta nel Cestino.

### PDF, immagini, Excel, CSV e Markdown

I file che non sono testo si aprono in un tab con una scheda: tipo, dimensione, data. `invio` li apre con il programma predefinito.

| File | Si apre come | Con `alt+v` |
|---|---|---|
| Excel (`.xlsx`, `.xlsm`) | Scheda | Tabella |
| CSV, TSV | Testo | Tabella |
| Markdown | Testo | Testo formattato |
| PDF, immagini, Word, archivi… | Scheda | |

- Tabella: le frecce scelgono la cella, mostrata per intero in basso; `ctrl+c` la copia, `ctrl+f` cerca, `tab` passa al foglio dopo. È in sola lettura; delle formule si vede l'ultimo risultato salvato. Si leggono fino a 50.000 righe per foglio.
- `alt+v` o `esc` tornano indietro, `invio` apre il file nel suo programma.
- Script (`.ps1`, `.bat`, `.py`…) si aprono come codice. egg non avvia mai programmi e script: al loro posto apre la cartella che li contiene.

Per i file di testo c'è «File: apri con il programma predefinito» nella palette.

### Modifiche e commit

Nelle modifiche la colonna di sinistra ha due elenchi, i file modificati e sotto i commit del branch: `tab` passa dall'uno all'altro.

- File: `spazio` mette o toglie dallo stage, `a` tutto in stage, `c` commit, `canc` scarta le modifiche dopo una conferma. Il file torna all'ultimo commit, anche se era in stage; uno nuovo va nel Cestino.
- Commit: a destra compaiono autore, data, messaggio e modifiche, in sola lettura. «Git: cronologia del file» nella palette mostra solo i commit di un file; `esc` torna a tutti.
- Diff, dei file e dei commit: `invio` o un clic entrano nel riquadro a destra, in sola lettura. Le frecce spostano la riga scelta, `n` e `p` vanno alla modifica dopo e a quella prima, `ctrl+f` cerca nel diff, `esc` torna all'elenco. `e` o un doppio clic aprono il file originale su quella riga; dall'elenco `e` lo apre alla prima modifica visibile. Da un commit si apre il file com'è oggi, quindi la riga può essersi spostata.

### Comandi git

«Git: stash, metti da parte le modifiche» svuota la cartella dalle modifiche in corso, compresi i file nuovi, e «Git: stash, riprendi le modifiche» le rimette. Se nel riprenderle c'è un conflitto, lo stash resta nell'elenco.

Pull, pull da main o da un altro branch, fetch --prune, checkout, branch -d, commit e push sono in `ctrl+p` `>`. egg non usa mai `--force` né `branch -D`.

«Pull da main» e «Pull da un branch» uniscono nel branch attuale quello indicato, preso dal remoto. Se i due sono divergenti fanno un merge, salvo che tu abbia configurato altro in git (`pull.rebase`, `pull.ff`).

### Temi e colori

I temi sono due, Notte e Terra: si scelgono con «Cambia tema» nella palette e egg ricorda la scelta.

Nell'albero il colore indica il tipo di file (in Terra solo quello dell'icona, per non stancare gli occhi); lo stato git è il segno a destra (`M`, `A`, `?`… e `●` per le cartelle con modifiche). I file e le cartelle ignorati da git hanno nome e icona più tenui. Le icone richiedono un [Nerd Font](https://www.nerdfonts.com) nel terminale, vedi [Icone dell'albero](#icone-dellalbero).

## Language server

La barra di stato mostra il server del file aperto: `…` in avvio, `✗` se manca o si è fermato. Dopo un pull o un checkout i server ripartono; per farlo a mano c'è «Riavvia i language server» nella palette.

La rinomina (`f2`) riguarda anche i file non aperti: se sono coinvolti altri file, egg li elenca e chiede conferma. In PHP intelephense la offre solo con la licenza a pagamento.

egg avvia da solo i server che trova. Se presenti, usa anche phpactor, basedpyright e, con TypeScript 5 o 6, typescript-language-server o vtsls. Per Python formatta anche con black.

## Sviluppo

Questa parte serve solo a chi modifica il codice di egg: per usarlo segui l'[installazione](#installazione). Serve Go 1.27 o successivo.

```powershell
git clone https://github.com/andreadebortoli2/egg.git
```

```powershell
cd egg
```

```powershell
go run .
```

Evita `go install .`: crea una seconda copia di egg, che risponde `egg dev` e non si aggiorna con scoop.

Per i test:

```powershell
go test ./...
```

`EGG_TEST_LSP=1` prova anche i language server installati, `EGG_TEST_WT=1` apre e chiude una finestra di Windows Terminal.

I testi si scrivono nel codice in italiano dentro `lang.T("…")`; l'inglese va in `internal/lang/en.go` e un test segnala quelli mancanti.

Lo stato (repo recenti, tab, tema e lingua) è in `%APPDATA%\egg\state.json`.

## Pubblicare una versione

Si crea un tag `vX.Y.Z` su `main` e lo si invia: GitHub esegue i test, prepara i pacchetti per Windows (x64 e ARM64), crea la release e aggiorna `bucket/egg.json`, da cui legge scoop. Dopo la pubblicazione fai un `git pull`, perché quel file arriva con un commit su `main`.

```powershell
git tag v0.1.0
```

```powershell
git push origin v0.1.0
```

I tag come `v1.0.0-rc1` creano una release di prova che non arriva su scoop.
