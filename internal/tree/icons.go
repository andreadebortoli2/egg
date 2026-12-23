package tree

import (
	"path"
	"strings"

	"github.com/andreadebortoli2/egg/internal/theme"
)

// kind è l'aspetto di una voce: icona (di un Nerd Font) e colore.
type kind struct {
	icon  rune
	color theme.RGB
}

var (
	folder     = kind{0xf07b, theme.Blue}
	folderOpen = kind{0xf07c, theme.Blue}
	plain      = kind{0xf016, theme.Fg}

	image   = kind{0xf1c5, theme.Pink}
	archive = kind{0xf1c6, theme.Orange}
	config  = kind{0xe615, theme.Teal}
	secret  = kind{0xf084, theme.Yellow}
	locked  = kind{0xf023, theme.Dim}
	shell   = kind{0xf489, theme.Green}
	gitFile = kind{0xe702, theme.Red}
	docker  = kind{0xe7b0, theme.Blue}
	table   = kind{0xf1c3, theme.Green}
	word    = kind{0xf1c2, theme.Blue}
	audio   = kind{0xf1c7, theme.Pink}
	video   = kind{0xf1c8, theme.Pink}
	font    = kind{0xf031, theme.Pink}
	text    = kind{0xf0f6, theme.Fg}
	license = kind{0xe60a, theme.Yellow}
	html    = kind{0xe736, theme.Orange}
	css     = kind{0xe749, theme.Blue}
	sass    = kind{0xe74b, theme.Pink}
	script  = kind{0xe60c, theme.Yellow}
	typed   = kind{0xe628, theme.Blue}
	react   = kind{0xe7ba, theme.Cyan}
	python  = kind{0xe73c, theme.Green}
	cpp     = kind{0xe61d, theme.Blue}
	npm     = kind{0xe71e, theme.Red}
	golang  = kind{0xe627, theme.Cyan}
	laravel = kind{0xe73f, theme.Red}
	xml     = kind{0xe619, theme.Orange}
)

// byName ha la precedenza su byExt. Nomi in minuscolo.
var byName = map[string]kind{
	"dockerfile": docker, "docker-compose.yml": docker, "docker-compose.yaml": docker, "compose.yml": docker, "compose.yaml": docker, ".dockerignore": docker,
	".gitignore": gitFile, ".gitattributes": gitFile, ".gitmodules": gitFile, ".gitkeep": gitFile,
	"package.json": npm, ".npmrc": npm, "composer.json": {0xe783, theme.Orange}, "artisan": laravel,
	"package-lock.json": locked, "composer.lock": locked, "go.sum": locked, "yarn.lock": locked, "pnpm-lock.yaml": locked,
	"go.mod": golang, "go.work": golang, "makefile": {0xe673, theme.Orange}, ".editorconfig": config, ".htaccess": config,
	"license": license, "license.md": license, "license.txt": license,
}

var byExt = map[string]kind{
	".php": {0xe608, theme.Purple}, ".phtml": {0xe608, theme.Purple},
	".js": script, ".mjs": script, ".cjs": script, ".ts": typed, ".mts": typed, ".cts": typed, ".jsx": react, ".tsx": react,
	".vue": {0xe6a0, theme.Green}, ".svelte": {0xe697, theme.Orange},
	".py": python, ".pyi": python, ".ipynb": python, ".go": golang,
	".rs": {0xe7a8, theme.Orange}, ".java": {0xe738, theme.Red}, ".kt": {0xe634, theme.Purple}, ".swift": {0xe755, theme.Orange},
	".cs": {0xe7b2, theme.Purple}, ".c": {0xe61e, theme.Blue}, ".h": {0xe61e, theme.Purple}, ".cpp": cpp, ".cc": cpp, ".hpp": cpp,
	".rb": {0xe739, theme.Red}, ".lua": {0xe620, theme.Blue}, ".dart": {0xe798, theme.Cyan}, ".tf": {0xe69a, theme.Purple},
	".html": html, ".htm": html, ".css": css, ".scss": sass, ".sass": sass, ".less": {0xe60b, theme.Blue},
	".xml": xml, ".xsd": xml, ".json": {0xf121, theme.Yellow}, ".jsonc": {0xf121, theme.Yellow},
	".yml": config, ".yaml": config, ".toml": config, ".ini": config, ".conf": config, ".cfg": config,
	".md": {0xe73e, theme.Cyan}, ".mdx": {0xe73e, theme.Cyan}, ".txt": text, ".log": {0xf0f6, theme.Dim},
	".sql": {0xf1c0, theme.Orange}, ".db": {0xf1c0, theme.Orange}, ".sqlite": {0xf1c0, theme.Orange},
	".sh": shell, ".bash": shell, ".zsh": shell, ".fish": shell, ".bat": shell, ".cmd": shell, ".ps1": {0xe683, theme.Blue}, ".psm1": {0xe683, theme.Blue},
	".png": image, ".jpg": image, ".jpeg": image, ".gif": image, ".webp": image, ".svg": image, ".ico": image, ".bmp": image, ".avif": image,
	".zip": archive, ".gz": archive, ".tar": archive, ".7z": archive, ".rar": archive, ".tgz": archive,
	".pdf": {0xf1c1, theme.Red}, ".xls": table, ".xlsx": table, ".csv": table, ".doc": word, ".docx": word,
	".mp3": audio, ".wav": audio, ".ogg": audio, ".mp4": video, ".webm": video, ".mov": video, ".mkv": video,
	".ttf": font, ".otf": font, ".woff": font, ".woff2": font,
	".pem": secret, ".key": secret, ".crt": secret, ".lock": locked,
}

// generated sono le cartelle che di solito non si guardano.
var generated = map[string]bool{
	"node_modules": true, "vendor": true, "dist": true, "build": true, "target": true,
	"__pycache__": true, ".venv": true, "venv": true, ".next": true, ".cache": true,
}

func kindOf(p string, dir, open bool) kind {
	name := strings.ToLower(path.Base(p))
	if dir {
		k := folder
		if open {
			k = folderOpen
		}
		if generated[name] {
			k.color = theme.Dim
		}
		return k
	}
	if k, ok := byName[name]; ok {
		return k
	}
	switch {
	case strings.HasSuffix(name, ".blade.php"):
		return laravel
	case name == ".env" || strings.HasPrefix(name, ".env."):
		return secret
	}
	if k, ok := byExt[path.Ext(name)]; ok {
		return k
	}
	return plain
}
