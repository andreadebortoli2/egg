# egg

Editor da terminale per lavorare sulle repository git, scritto in Go.

## Installazione

### 1. egg

Con [scoop](https://scoop.sh), che installa anche ripgrep:

```powershell
scoop bucket add egg https://github.com/andreadebortoli2/egg
```

```powershell
scoop install egg/egg
```

Per aggiornare, con egg chiuso: `scoop update`, poi `scoop update egg`.

Il primo comando serve una volta sola: dice a scoop che questa repo contiene il pacchetto. Le versioni pubblicate, con le novità di ognuna, sono nella pagina [Releases](https://github.com/andreadebortoli2/egg/releases). Senza scoop si può scaricare da lì lo zip per Windows (`amd64` per la maggior parte dei PC, `arm64` per quelli ARM) e mettere `egg.exe` in una cartella del `PATH`, oppure [compilare dai sorgenti](#compilare-dai-sorgenti).

### 2. Programmi necessari

| Programma | A cosa serve | winget | scoop |
|---|---|---|---|
| Git | Repository, diff, branch | `winget install Git.Git` | `scoop install git` |
| ripgrep | Ricerca di file e testo | `winget install BurntSushi.ripgrep.MSVC` | `scoop install ripgrep` |

Consigliati:

| Programma | A cosa serve | winget | scoop |
|---|---|---|---|
| Windows Terminal 1.25 o successivo | Tutte le scorciatoie e il pannello di `ctrl+ò` | `winget install Microsoft.WindowsTerminal` | |
| Un Nerd Font | Icone dell'albero: senza, al loro posto si vedono dei quadratini | `winget install DEVCOM.JetBrainsMonoNerdFont` | vedi sotto |
| PowerShell 7 | Shell del pannello (altrimenti quella di Windows) | `winget install Microsoft.PowerShell` | `scoop install pwsh` |
| Node.js LTS | Language server e Prettier | `winget install OpenJS.NodeJS.LTS` | `scoop install nodejs-lts` |

Con scoop i font stanno in un bucket a parte, per esempio GoMono:

```powershell
scoop bucket add nerd-fonts
```

```powershell
scoop install nerd-fonts/Go-Mono-NF
```

Dopo l'installazione il font va scelto in Windows Terminal: Impostazioni → il tuo profilo → Aspetto → Tipo di carattere. In alternativa le icone si nascondono con «Mostra o nascondi icone dell'albero» nella palette.

### 3. Language server (facoltativi)

Danno suggerimenti, problemi, definizioni, utilizzi e rinomina dei simboli. egg avvia da solo quelli che trova nel `PATH`; senza, l'editor funziona lo stesso.

| File | Server | Installazione |
|---|---|---|
| PHP | intelephense | `npm install -g intelephense` |
| JS, TS | TypeScript 7, che ha il server integrato | `npm install -g typescript` |
| Python | pyright | `npm install -g pyright` |
| Go | gopls | `go install golang.org/x/tools/gopls@latest` |
| HTML, CSS, JSON, Blade (solo i tag HTML) | vscode-langservers-extracted | `npm install -g vscode-langservers-extracted` |

Tutti quelli su npm insieme:

```powershell
npm install -g intelephense typescript pyright vscode-langservers-extracted
```

Se presenti, egg usa anche phpactor, basedpyright e, con TypeScript 5 o 6, typescript-language-server o vtsls.

### 4. Formatter (facoltativi)

Servono per `alt+shift+f`. Go e JSON funzionano senza installare nulla.

| File | Formatter | Installazione |
|---|---|---|
| PHP | Pint, nel progetto | `composer require laravel/pint --dev` |
| JS, TS, CSS, HTML, Vue, Markdown, YAML | Prettier, nel progetto o globale | `npm install -g prettier` |
| Python | ruff (o black) | `winget install astral-sh.ruff` oppure `scoop install ruff` |

### Compilare dai sorgenti

Serve Go 1.27 o successivo (`winget install GoLang.Go` oppure `scoop install go`).

```powershell
git clone https://github.com/andreadebortoli2/egg.git
```

```powershell
cd egg
```

```powershell
go install .
```

Le librerie Go si scaricano da sole. `egg.exe` finisce in `%USERPROFILE%\go\bin`, che deve essere nel `PATH`. Per aggiornare: `git pull`, poi di nuovo `go install .` con egg chiuso. Se è installato anche con scoop, parte quello che viene prima nel `PATH`: lo mostra `where.exe egg`.

## Uso

```
egg              apre la cartella corrente
egg <percorso>   apre una cartella o un file
egg --keys       mostra i tasti ricevuti dal terminale
```

Senza file aperti, al posto dell'editor c'è un uovo con i comandi principali intorno.

I file si salvano da soli dopo un secondo di pausa, al cambio di tab o finestra, prima di ogni operazione git e in uscita. Se un file è cambiato anche su disco, egg chiede quale versione tenere.

## Scorciatoie

| Tasto | Azione |
|---|---|
| `f10` | Comandi base (anche con un clic su `f10 aiuto` in alto a destra) |
| `ctrl+o` | Apri una repo recente o un percorso |
| `ctrl+p` | Cerca un file; `>` comandi; `%` testo nella repo |
| `alt+c`, `alt+w` | Nella ricerca `%`: distingui maiuscole/minuscole, solo parole intere (anche con un clic) |
| `ctrl+ò`, `f12` | Apri il terminale nella repo; di nuovo per chiuderlo |
| `ctrl+n`, `alt+n` | Nuovo file, nuova cartella |
| `alt+su`, `alt+giù` | Sposta la riga o le righe selezionate |
| `alt+shift+giù` | Copia sotto la riga o le righe selezionate |
| `alt+shift+f` | Formatta il file |
| `ctrl+k` `ctrl+c` | Commenta la riga o le righe selezionate, o toglie il commento. `ctrl` si può tenere premuto; `ctrl+k` `ctrl+u` toglie soltanto |
| `ctrl+d` | Seleziona la prossima ripetizione |
| `ctrl+shift+l` | Seleziona tutte le ripetizioni |
| `ctrl+c`, `ctrl+x`, `ctrl+v` | Copia, taglia, incolla (senza selezione: la riga) |
| `ctrl+z`, `ctrl+y` | Annulla, ripeti |
| `ctrl+f`, `ctrl+g` | Trova, vai alla riga |
| `ctrl+b` | Vai all'albero; di nuovo per nasconderlo |
| `ctrl+shift+g` | Modifiche, diff e cronologia dei commit |
| `ctrl+pgup`, `ctrl+pgdn` | Cambia tab |
| `ctrl+s`, `ctrl+w`, `ctrl+q` | Salva, chiudi tab, esci |
| `ctrl+spazio` | Suggerimenti (compaiono anche scrivendo; `invio` o `tab` accetta) |
| `f1` | Informazioni sul simbolo e sul problema sotto il cursore |
| `f3`, `ctrl+clic` | Vai alla definizione; `shift+f3` torna indietro |
| `f2` | Rinomina il simbolo in tutto il progetto (nell'albero: rinomina il file) |
| `f4` | Trova gli utilizzi del simbolo; `shift+f3` torna indietro |
| `f8` | Prossimo problema |
| `alt+clic` | Aggiungi un cursore |

I tab si chiudono anche con un clic sulla `×` o con il tasto centrale; il terminale con `terminale ×` in alto a destra. `ctrl+ò` lo chiude anche da dentro il pannello, quando PowerShell è al prompt. Chiuderlo termina i programmi in esecuzione al suo interno.

Nell'albero: `invio` apre, `n` crea un file, `N` una cartella, `r` o `f2` rinomina, `canc` sposta nel Cestino.

Nelle modifiche la colonna di sinistra ha due elenchi, i file modificati e sotto i commit del branch: `tab` passa dall'uno all'altro.

- File: `spazio` mette o toglie dallo stage, `a` tutto in stage, `c` commit, `canc` scarta le modifiche dopo una conferma. Il file torna all'ultimo commit, anche se era in stage; uno nuovo va nel Cestino.
- Commit: a destra compaiono autore, data, messaggio e modifiche, in sola lettura. «Git: cronologia del file» nella palette mostra solo i commit di un file; `esc` torna a tutti.
- Diff, dei file e dei commit: `invio` o un clic entrano nel riquadro a destra, in sola lettura. Le frecce spostano la riga scelta, `n` e `p` vanno alla modifica dopo e a quella prima, `ctrl+f` cerca nel diff, `esc` torna all'elenco. `e` o un doppio clic aprono il file originale su quella riga; dall'elenco `e` lo apre alla prima modifica visibile. Da un commit si apre il file com'è oggi, quindi la riga può essersi spostata.

«Git: stash, metti da parte le modifiche» svuota la cartella dalle modifiche in corso, compresi i file nuovi, e «Git: stash, riprendi le modifiche» le rimette. Se nel riprenderle c'è un conflitto, lo stash resta nell'elenco.

Pull, pull da main o da un altro branch, fetch --prune, checkout, branch -d, commit e push sono in `ctrl+p` `>`. egg non usa mai `--force` né `branch -D`.

«Pull da main» e «Pull da un branch» uniscono nel branch attuale quello indicato, preso dal remoto. Se i due sono divergenti fanno un merge, salvo che tu abbia configurato altro in git (`pull.rebase`, `pull.ff`).

I temi sono due, Notte e Terra: si scelgono con «Cambia tema» nella palette e egg ricorda la scelta.

Nell'albero il colore indica il tipo di file (in Terra solo quello dell'icona, per non stancare gli occhi); lo stato git è il segno a destra (`M`, `A`, `?`… e `●` per le cartelle con modifiche). Le icone richiedono un [Nerd Font](https://www.nerdfonts.com) nel terminale, vedi [Programmi necessari](#2-programmi-necessari).

Con il terminale di `ctrl+ò` aperto, Windows Terminal usa `alt+giù` per passare a quel pannello e `alt+shift+giù` per ridimensionarlo. In quel caso i comandi sulle righe restano nella palette.

`ctrl+shift+l` e `ctrl+shift+g` richiedono un terminale che distingua questi tasti, come Windows Terminal 1.25. Altrimenti le stesse azioni sono nella palette.

## Language server

La barra di stato mostra il server del file aperto: `…` in avvio, `✗` se manca o si è fermato. Dopo un pull o un checkout i server ripartono; per farlo a mano c'è «Riavvia i language server» nella palette.

La rinomina (`f2`) riguarda anche i file non aperti: se sono coinvolti altri file, egg li elenca e chiede conferma. In PHP intelephense la offre solo con la licenza a pagamento.

## Sviluppo

```powershell
go test ./...
```

`EGG_TEST_LSP=1` prova anche i language server installati, `EGG_TEST_WT=1` apre e chiude una finestra di Windows Terminal.

Lo stato (repo recenti e tab) è in `%APPDATA%\egg\state.json`.

## Pubblicare una versione

Si crea un tag `vX.Y.Z` su `main` e lo si invia: GitHub esegue i test, prepara i pacchetti per Windows (x64 e ARM64), crea la release e aggiorna `bucket/egg.json`, da cui legge scoop. Dopo la pubblicazione fai un `git pull`, perché quel file arriva con un commit su `main`.

```powershell
git tag v0.1.0
```

```powershell
git push origin v0.1.0
```

I tag come `v1.0.0-rc1` creano una release di prova che non arriva su scoop.
