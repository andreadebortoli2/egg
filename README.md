# egg

[**Italiano**](#italiano) · [**English**](#english)

<a id="italiano"></a>
## Italiano

egg è un editor di testo per Windows, pensato per essere leggero e veloce. È fatto per affiancare gli agenti AI: le loro app desktop sono comode per parlare con l’agente, ma meno per leggere codice e fare modifiche rapide. egg porta file, ricerca e strumenti Git in un editor da terminale essenziale.

### Installazione

Installa [Scoop](https://scoop.sh) se non è già presente, poi in PowerShell esegui:

```powershell
scoop install git
scoop bucket add egg https://github.com/andreadebortoli2/egg
scoop install egg/egg
```

Se Git è già installato, salta il primo comando. Avvia egg nella cartella del progetto con `egg` oppure apri un percorso specifico con `egg C:\percorso\progetto`.

**Extra facoltativi**

- Icone nell’albero: installa un [Nerd Font](https://www.nerdfonts.com), per esempio `scoop bucket add nerd-fonts; scoop install nerd-fonts/Go-Mono-NF`. Puoi anche nasconderle dal menu `ctrl+p` → `>icone`.
- Suggerimenti e diagnostica: installa i language server per i linguaggi che usi. Esempio con Node.js per JS, TS, HTML, CSS, JSON e PHP: `npm install -g intelephense typescript pyright vscode-langservers-extracted`. Per Go: `go install golang.org/x/tools/gopls@latest`.
- Formattazione: Go e JSON sono pronti. Per altri linguaggi installa il formatter relativo, come Prettier, Ruff o Laravel Pint.
- Pannello terminale e alcune scorciatoie: [Windows Terminal 1.25 o successivo](https://aka.ms/terminal).

Aggiornamento: `scoop update; scoop update egg`.

### Guida d’uso

#### Avvio e navigazione

```text
egg                apre la cartella corrente
egg <percorso>     apre una cartella o un file
egg --version      mostra la versione
egg --keys         mostra i tasti ricevuti dal terminale
```

egg salva automaticamente dopo una pausa, quando cambi tab o finestra, prima di operazioni Git e quando esci. Se il file è stato modificato anche fuori da egg, ti chiede quale versione mantenere. La lingua iniziale segue quella di Windows; cambiala dalla palette con `ctrl+p` e `>lingua`.

| Scorciatoia | Azione |
|---|---|
| `f10` | Mostra i comandi base |
| `ctrl+p` | Cerca file; `>` cerca comandi; `%` cerca testo nella repository |
| `ctrl+o` | Apri una cartella recente o cercane una |
| `ctrl+b` | Mostra o nasconde l’albero dei file |
| `ctrl+pgup` / `ctrl+pgdn` | Cambia tab |
| `ctrl+f` / `ctrl+g` | Cerca nel file / vai alla riga |
| `ctrl+ò` o `f12` | Apri o chiudi il terminale nella repository |
| `ctrl+s` / `ctrl+w` / `ctrl+q` | Salva / chiudi tab / esci |

Nella palette `ctrl+p`, digita `>` per filtrare e avviare i comandi disponibili. Digita `%` seguito da almeno due caratteri per cercare nel testo della repository. I file ignorati da Git, come `.env`, sono esclusi.

#### Modifica del codice

| Scorciatoia | Azione |
|---|---|
| `ctrl+n` / `alt+n` | Nuovo file / nuova cartella |
| `ctrl+c` / `ctrl+x` / `ctrl+v` | Copia / taglia / incolla; senza selezione agisce sulla riga. In un riquadro di errore `ctrl+c` copia il messaggio |
| `ctrl+z` / `ctrl+y` | Annulla / ripeti |
| `alt+su` / `alt+giù` | Sposta la riga o selezione |
| `alt+shift+giù` | Duplica la riga o selezione sotto |
| `ctrl+k`, `ctrl+c` | Commenta o rimuove il commento |
| `ctrl+d` / `ctrl+shift+l` | Seleziona prossima / tutte le occorrenze |
| `alt+clic` | Aggiunge un cursore |
| `alt+shift+f` | Formatta il file, se è disponibile un formatter |
| `ctrl+spazio` | Mostra suggerimenti di completamento |
| `f1` / `f3` / `f4` / `f8` | Informazioni / vai alla definizione / trova utilizzi / prossimo problema |
| `f2` | Rinomina simbolo nel progetto; nell’albero rinomina il file |

Suggerimenti, diagnostica e navigazione del codice richiedono il language server appropriato. egg avvia i server installati e mostra il loro stato nella barra inferiore.

#### File, anteprime e Git

L’albero permette di aprire, creare, rinominare e spostare file nel Cestino. Le cartelle recenti si gestiscono da `ctrl+o`; le larghezze dei pannelli si regolano trascinando il bordo.

`alt+v` cambia vista. CSV e TSV possono essere mostrati come tabella, Excel (`.xlsx`, `.xlsm`) come tabella di sola lettura e Markdown come testo formattato. PDF, immagini, documenti e archivi mostrano una scheda con i dettagli e si aprono con il programma predefinito premendo `invio`. Gli script vengono aperti come testo e egg non li esegue.

`ctrl+shift+g` apre modifiche e cronologia. Nella lista dei file, `spazio` aggiunge o rimuove dallo stage, `a` mette tutto in stage, `c` crea un commit e `canc` scarta le modifiche dopo una conferma. La vista diff e la cronologia sono in sola lettura. Altri comandi, tra cui pull, push, checkout e stash, sono nella palette `ctrl+p` → `>`.

I temi Notte e Terra, la lingua e le icone dell’albero si cambiano dalla palette. Per l’elenco aggiornato delle funzioni e dei comandi, premi `f10` o apri `ctrl+p` → `>`.

<a id="english"></a>
## English

egg is a lightweight, fast text editor for Windows. It is designed to work alongside AI agents. Their desktop apps are useful for chatting with an agent, but less convenient for reading code and making quick edits. egg keeps files, search, and Git tools close in a minimal terminal editor.

### Installation

Install [Scoop](https://scoop.sh) if needed, then run in PowerShell:

```powershell
scoop install git
scoop bucket add egg https://github.com/andreadebortoli2/egg
scoop install egg/egg
```

Skip the first command if Git is already installed. Run `egg` in your project folder, or open a specific path with `egg C:\path\to\project`.

**Optional extras**

- Tree icons: install a [Nerd Font](https://www.nerdfonts.com), for example `scoop bucket add nerd-fonts; scoop install nerd-fonts/Go-Mono-NF`. You can also hide icons from `ctrl+p` → `>icons`.
- Code completion and diagnostics: install language servers for the languages you use. For JS, TS, HTML, CSS, JSON, and PHP with Node.js, run `npm install -g intelephense typescript pyright vscode-langservers-extracted`. For Go, run `go install golang.org/x/tools/gopls@latest`.
- Formatting: Go and JSON work out of the box. For other languages, install a suitable formatter such as Prettier, Ruff, or Laravel Pint.
- Embedded terminal and some shortcuts: [Windows Terminal 1.25 or later](https://aka.ms/terminal).

Update with `scoop update; scoop update egg`.

### User guide

#### Launch and navigation

```text
egg                opens the current folder
egg <path>         opens a folder or file
egg --version      shows the version
egg --keys         shows keys received from the terminal
```

egg saves automatically after a pause, when switching tabs or windows, before Git operations, and on exit. If a file also changed outside egg, it asks which version to keep. The initial language follows Windows; change it from the palette with `ctrl+p` and `>language`.

| Shortcut | Action |
|---|---|
| `f10` | Show basic commands |
| `ctrl+p` | Find files; `>` searches commands; `%` searches repository text |
| `ctrl+o` | Open a recent folder or find one |
| `ctrl+b` | Show or hide the file tree |
| `ctrl+pgup` / `ctrl+pgdn` | Switch tabs |
| `ctrl+f` / `ctrl+g` | Find in file / go to line |
| `ctrl+ò` or `f12` | Open or close the terminal in the repository |
| `ctrl+s` / `ctrl+w` / `ctrl+q` | Save / close tab / quit |

In the `ctrl+p` palette, type `>` to filter and run commands. Type `%` followed by at least two characters to search repository text. Git-ignored files such as `.env` are excluded.

#### Editing code

| Shortcut | Action |
|---|---|
| `ctrl+n` / `alt+n` | New file / new folder |
| `ctrl+c` / `ctrl+x` / `ctrl+v` | Copy / cut / paste; with no selection, acts on the line. In an error box `ctrl+c` copies the message |
| `ctrl+z` / `ctrl+y` | Undo / redo |
| `alt+up` / `alt+down` | Move the line or selection |
| `alt+shift+down` | Duplicate the line or selection below |
| `ctrl+k`, `ctrl+c` | Toggle comment |
| `ctrl+d` / `ctrl+shift+l` | Select next / all occurrences |
| `alt+click` | Add a cursor |
| `alt+shift+f` | Format the file when a formatter is available |
| `ctrl+space` | Show completion suggestions |
| `f1` / `f3` / `f4` / `f8` | Information / go to definition / find references / next problem |
| `f2` | Rename symbol across the project; in the tree, rename the file |

Completion, diagnostics, and code navigation require the relevant language server. egg starts installed servers and shows their status in the bottom bar.

#### Files, previews, and Git

The tree lets you open, create, rename, and move files to the Recycle Bin. Manage recent folders with `ctrl+o`; resize panels by dragging their border.

`alt+v` switches views. CSV and TSV files can be shown as tables, Excel (`.xlsx`, `.xlsm`) as a read-only table, and Markdown as formatted text. PDFs, images, documents, and archives show a details card and open in the default program with `enter`. Scripts open as text and egg does not run them.

`ctrl+shift+g` opens changes and history. In the file list, `space` stages or unstages, `a` stages everything, `c` creates a commit, and `del` discards changes after confirmation. Diff and history views are read-only. Other commands, including pull, push, checkout, and stash, are in the `ctrl+p` → `>` palette.

Switch between the Night and Earth themes, language, and tree icons from the palette. For the current list of features and commands, press `f10` or open `ctrl+p` → `>`.
