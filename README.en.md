# egg

[Italiano](README.md) · **English**

A terminal editor for working on git repositories, for Windows.

## Installation

Open **PowerShell** from the Start menu, without "Run as administrator". Copy one command at a time, press enter and wait for it to finish before moving on to the next.

**1. Check whether you have scoop**, the program that installs egg:

```powershell
scoop --version
```

If you see a red error, install it with these two commands (if the first asks for confirmation, answer `Y`). Otherwise go to step 2.

```powershell
Set-ExecutionPolicy RemoteSigned -Scope CurrentUser
```

```powershell
Invoke-RestMethod https://get.scoop.sh | Invoke-Expression
```

**2. Check whether you have git:**

```powershell
git --version
```

If you see a red error:

```powershell
scoop install git
```

**3. Install egg:**

```powershell
scoop bucket add egg https://github.com/andreadebortoli2/egg
```

```powershell
scoop install egg/egg
```

**4. Check that everything went well.** Close PowerShell, open it again and type:

```powershell
egg --version
```

It must answer `egg` and a number, the same as the [latest version](https://github.com/andreadebortoli2/egg/releases/latest). If it answers `egg dev` or anything else, see [Something is wrong](#something-is-wrong).

**5. Open it** in your project folder:

```powershell
cd C:\path\to\project
```

```powershell
egg
```

`f10` shows the commands, `ctrl+q` quits.

## Language

egg starts in Italian if Windows is in Italian, otherwise in English. To change it: `ctrl+p`, type `>language` and choose. egg remembers your choice.

## Updating

Close egg and run:

```powershell
scoop update; scoop update egg
```

You need both: the first downloads the list of new versions, the second updates egg. Then check with `egg --version`.

## Something is wrong

**`egg --version` answers `egg dev`.** You are using an old copy compiled by hand, which doesn't update. Find out where it is:

```powershell
where.exe egg
```

The right one contains `scoop\shims`. If there is one in `go\bin`, close egg and delete it:

```powershell
Remove-Item "$HOME\go\bin\egg.exe"
```

Then reopen PowerShell. If `scoop\shims` wasn't listed, start again from step 3 of the installation.

**`egg` is not recognised.** Close all terminal windows and open a new one. If that isn't enough, repeat step 3.

**The version is still old after updating.** Check that egg is closed in every window and run the whole [update](#updating) command again.

**You see little squares instead of icons.** The font is missing: see below.

## Optional extras

egg already works as it is. Install only what you need, then restart egg.

### Tree icons

```powershell
scoop bucket add nerd-fonts
```

```powershell
scoop install nerd-fonts/Go-Mono-NF
```

Then choose the font in Windows Terminal: Settings → your profile → Appearance → Font face. If you'd rather do without: `ctrl+p`, type `>icons` and choose "Show or hide tree icons".

### Terminal

Some shortcuts and the `f12` panel require Windows Terminal 1.25 or later:

```powershell
winget install Microsoft.WindowsTerminal
```

### Suggestions and errors in your code

PHP, JavaScript, TypeScript, Python, HTML, CSS and JSON need Node.js (if `node --version` answers, skip the first command):

```powershell
scoop install nodejs-lts
```

```powershell
npm install -g intelephense typescript pyright vscode-langservers-extracted
```

For Go, with Go already installed:

```powershell
go install golang.org/x/tools/gopls@latest
```

### Formatting with `alt+shift+f`

Go and JSON work without installing anything.

| File | Command |
|---|---|
| JS, TS, CSS, HTML, Vue, Markdown, YAML | `npm install -g prettier` |
| Python | `scoop install ruff` |
| PHP (inside the project) | `composer require laravel/pint --dev` |

## Usage

```
egg              opens the current folder
egg <path>       opens a folder or a file
egg --keys       shows the keys received from the terminal
egg --version    shows the version
```

With no files open, the editor's place is taken by an egg surrounded by the main commands.

Files save themselves after a one-second pause, when you switch tab or window, before every git operation and on exit. If a file has also changed on disk, egg asks which version to keep.

## Shortcuts

The main ones:

| Key | Action |
|---|---|
| `f10` | Basic commands (or click `f10 help` at the top right) |
| `ctrl+o` | Open a folder: recent, found by name or from a path |
| `ctrl+p` | Find a file; `>` commands; `%` text in the repo (except files ignored by git, such as `.env`) |
| `f12`, `ctrl+ò` | Open the terminal in the repo; again to close it |
| `ctrl+f`, `ctrl+g` | Find, go to line |
| `ctrl+b` | Go to the file tree; again to hide it |
| `ctrl+shift+g` | Changes, diff and commit history |
| `ctrl+s`, `ctrl+w`, `ctrl+q` | Save, close tab, quit |

All the others:

| Key | Action |
|---|---|
| `alt+c`, `alt+w` | In `ctrl+f` and the `%` search: match case, whole words only (or click them) |
| `ctrl+n`, `alt+n` | New file, new folder |
| `alt+v` | Switch view: table for CSV and Excel, formatted text for Markdown |
| `alt+up`, `alt+down` | Move the selected line or lines |
| `alt+shift+down` | Copy the selected line or lines below |
| `alt+shift+f` | Format the file |
| `ctrl+k` `ctrl+c` | Comment the selected line or lines, or remove the comment. You can keep `ctrl` held down; `ctrl+k` `ctrl+u` only removes it |
| `ctrl+d` | Select the next occurrence |
| `ctrl+shift+l` | Select all occurrences |
| `ctrl+c`, `ctrl+x`, `ctrl+v` | Copy, cut, paste (with no selection: the line) |
| `ctrl+z`, `ctrl+y` | Undo, redo |
| `ctrl+pgup`, `ctrl+pgdn` | Switch tab |
| `ctrl+space` | Suggestions (they also appear as you type; `enter` or `tab` accepts) |
| `f1` | Information on the symbol and the problem under the cursor |
| `f3`, `ctrl+click` | Go to definition; `shift+f3` goes back |
| `f2` | Rename the symbol across the project (in the tree: rename the file) |
| `f4` | Find references to the symbol; `shift+f3` goes back |
| `f8` | Next problem |
| `alt+click` | Add a cursor |

### Tabs and terminal

You can also close tabs by clicking the `×` or with the middle button, and the terminal with `terminal ×` at the top right. `f12` and `ctrl+ò` close it from inside the panel too, when PowerShell is at the prompt. Closing it ends the programs running in it.

While the `f12` terminal is open, Windows Terminal uses `alt+down` to move to that panel and `alt+shift+down` to resize it. The line commands are still available in the palette.

`ctrl+shift+l` and `ctrl+shift+g` need a terminal that tells these keys apart, such as Windows Terminal 1.25. Otherwise the same actions are in the palette.

### Opening a folder

`ctrl+o` lists recent folders and, fainter, the others found on the PC: in your user folder, up to 5 levels deep, and next to the recent ones. The `git` mark shows repositories, which count as a single folder.

- Type part of the name to filter, `enter` opens.
- `tab` enters the chosen folder and shows the ones inside, `shift+tab` goes back up. For another drive type for example `D:\`.
- `del` or the `×` remove a folder from the recent ones. Nothing changes on disk.

### Column width

Drag the border between the left column and the content with the mouse. A double click on the border restores the automatic width. egg remembers the choice.

### Changed lines and blocks

Next to the line number a green line marks lines added or changed since the last commit, a small red dash the point where some are missing. Files not yet in a commit have no marks.

The grey vertical line in the code joins the lines of the block the cursor is in.

### File tree

In the tree: `enter` opens, `n` creates a file, `N` a folder, `r` or `f2` renames, `del` moves to the Recycle Bin.

### PDF, images, Excel, CSV and Markdown

Files that aren't text open in a tab with an info card: type, size, date. `enter` opens them with the default program.

| File | Opens as | With `alt+v` |
|---|---|---|
| Excel (`.xlsx`, `.xlsm`) | Info card | Table |
| CSV, TSV | Text | Table |
| Markdown | Text | Formatted text |
| PDF, images, Word, archives… | Info card | |

- Table: the arrows choose a cell, shown in full at the bottom; `ctrl+c` copies it, `ctrl+f` searches, `tab` goes to the next sheet. It is read-only; for formulas you see the last saved result. Up to 50,000 rows per sheet are read.
- `alt+v` or `esc` goes back, `enter` opens the file in its own program.
- Scripts (`.ps1`, `.bat`, `.py`…) open as code. egg never runs programs or scripts: it opens the folder that contains them instead.

For text files there is "File: open with default program" in the palette.

### Changes and commits

In the changes view the left column has two lists, the changed files and below them the branch's commits: `tab` switches between them.

- Files: `space` stages or unstages, `a` stages everything, `c` commits, `del` discards the changes after asking. The file goes back to the last commit, even if it was staged; a new one goes to the Recycle Bin.
- Commits: author, date, message and changes appear on the right, read-only. "Git: file history" in the palette shows only the commits of one file; `esc` goes back to all of them.
- Diffs, of files and commits: `enter` or a click takes you into the right pane, read-only. The arrows move the current line, `n` and `p` go to the next and previous change, `ctrl+f` searches the diff, `esc` goes back to the list. `e` or a double click opens the original file at that line; from the list, `e` opens it at the first visible change. From a commit you get the file as it is today, so the line may have moved.

### Git commands

"Git: stash, set changes aside" clears the folder of current changes, new files included, and "Git: stash, restore changes" brings them back. If restoring them causes a conflict, the stash stays in the list.

Pull, pull from main or another branch, fetch --prune, checkout, branch -d, commit and push are in `ctrl+p` `>`. egg never uses `--force` or `branch -D`.

"Pull from main" and "Pull from a branch" bring the given branch, taken from the remote, into the current one. If the two have diverged they merge, unless you have configured git otherwise (`pull.rebase`, `pull.ff`).

### Themes and colours

There are two themes, Night and Earth: choose with "Change theme" in the palette and egg remembers your choice.

In the tree the colour shows the file type (in Earth only the icon is coloured, to be easy on the eyes); the git status is the mark on the right (`M`, `A`, `?`… and `●` for folders with changes). Files and folders ignored by git have a fainter name and icon. Icons need a [Nerd Font](https://www.nerdfonts.com) in the terminal, see [Tree icons](#tree-icons).

## Language servers

The status bar shows the server for the open file: `…` while starting, `✗` if it is missing or has stopped. Servers restart after a pull or a checkout; to do it by hand, use "Restart language servers" in the palette.

Renaming (`f2`) also covers files that aren't open: if other files are involved, egg lists them and asks for confirmation. For PHP, intelephense offers it only with its paid licence.

egg starts the servers it finds on its own. If present, it also uses phpactor, basedpyright and, with TypeScript 5 or 6, typescript-language-server or vtsls. For Python it can also format with black.

## Development

This part is only for people changing egg's code: to use it, follow the [installation](#installation). It needs Go 1.27 or later.

```powershell
git clone https://github.com/andreadebortoli2/egg.git
```

```powershell
cd egg
```

```powershell
go run .
```

Avoid `go install .`: it creates a second copy of egg, which answers `egg dev` and doesn't update with scoop.

To run the tests:

```powershell
go test ./...
```

`EGG_TEST_LSP=1` also tests the installed language servers, `EGG_TEST_WT=1` opens and closes a Windows Terminal window.

Text in the code is written in Italian inside `lang.T("…")`; the English goes in `internal/lang/en.go`, and a test reports anything missing.

The state (recent repos, tabs, theme and language) is in `%APPDATA%\egg\state.json`.

## Publishing a version

Create a `vX.Y.Z` tag on `main` and push it: GitHub runs the tests, builds the Windows packages (x64 and ARM64), creates the release and updates `bucket/egg.json`, which scoop reads. After publishing, run `git pull`, because that file arrives as a commit on `main`.

```powershell
git tag v0.1.0
```

```powershell
git push origin v0.1.0
```

Tags like `v1.0.0-rc1` create a test release that doesn't reach scoop.
