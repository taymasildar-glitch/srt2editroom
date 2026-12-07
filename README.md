# srt2editroom

**English** · [Русский](README.ru.md)

**Import SRT subtitles into an [Editroom](https://github.com/robbietilton/Editroom) timeline as styled, ready-to-edit titles.**

![srt2editroom window](assets/screenshot.png)

A tiny macOS app built with [Wails](https://wails.io) (Go backend, vanilla HTML/CSS/JS frontend).
It is a companion tool for [Editroom](https://github.com/robbietilton/Editroom), the free and
open-source video editor for Mac.
Drop an `.srt` file, pick a font, size and colour, hit **Start** — and every cue lands on a new
video track in the Editroom project you have open, already styled with outline and shadow.

## Features

- **Drag & drop** an `.srt` file, or pick it with the system dialog.
- **Real font picker** — reads the family names straight from `TTF`/`OTF`/`TTC`/`OTC` files in the
  macOS font directories, so you choose a font that actually exists.
- **One-click styling** — colour, point size, outline and drop shadow applied to every cue at once.
- **Safe by default** — adds a new track instead of touching existing clips, validates colours and
  font names, and reports warnings when a cue falls outside the sequence duration.
- **Tolerant SRT parser** — handles BOM, `CRLF`/`LF`/`CR`, comma or dot milliseconds, optional cue
  numbers and multi-line text.
- **Live status** — shows the connected project, resolution, frame rate, duration and clip count.

## Requirements

| | |
|---|---|
| OS | macOS 10.13 or newer |
| Editroom | [installed](https://github.com/robbietilton/Editroom/releases) at `/Applications/Editroom.app` (or point `EDITROOM_MCP` at the binary) |
| Build tools | Go 1.25+ and the Wails v2 CLI — only if you build from source |

## Install

Grab the latest `SRT2Editroom-v*-macos-universal.zip` from
[Releases](../../releases), unzip it and move `SRT2Editroom.app` to `/Applications`.

The build is **not signed or notarized**, so macOS will refuse to open it the first time.
Clear the quarantine flag once:

```sh
xattr -dr com.apple.quarantine /Applications/SRT2Editroom.app
```

Or right-click the app → **Open** → **Open** to bypass Gatekeeper for a single launch.

## Usage

1. Open Editroom with the project you want to add subtitles to.
2. Launch **SRT2Editroom**. The header should turn green: `Editroom подключён`.
3. Drop your `.srt` file onto the window (or click the drop area).
4. Choose a font, size and colour. Empty font field = `System`.
5. Press **Старт**. The app adds a new video track named `SRT` and one title clip per cue.

The log at the bottom reports how many cues were imported, on which track, and over what time
range — plus any warnings (missing font, cues past the end of the project).

> The interface is in Russian; the code and this README are in English.

### Pointing at a different Editroom build

```sh
EDITROOM_MCP=/path/to/Editroom open -a SRT2Editroom
```

## How it works

`srt2editroom` speaks the [Model Context Protocol](https://modelcontextprotocol.io) over stdio to
Editroom's built-in MCP server (`Editroom --mcp`, newline-delimited JSON-RPC 2.0). After parsing the
subtitle file it calls, in order:

1. `get_project` — snapshot of the current project (duration, resolution, tracks).
2. `add_track` + `set_track` — create the `SRT` video track on top of the stack.
3. `add_title` — one call per cue, positioned by start time and duration.
4. `set_title_style` — colour, font, size and a fixed bottom-ish position (`y = 0.78`) with outline
   and shadow.

Requests time out after 10 seconds and the connection is re-established automatically on the next
call, so an Editroom restart does not require restarting the app.

## Build from source

```sh
git clone https://github.com/taymasildar-glitch/srt2editroom.git
cd srt2editroom
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails build -platform darwin/universal
```

The bundle appears in `build/bin/SRT2Editroom.app`.

There is no Node.js build step: `frontend/dist` contains the plain static assets that are embedded
into the binary with `go:embed`. `wails dev` gives hot reload and a browser dev server on
`localhost:34115`.

### Tests

```sh
go test ./...
```

`TestImportLive` is skipped unless `EDITROOM_LIVE=1` is set, and the font test is skipped when the
`Stengazeta` typeface is not installed.

### Regenerating the icon

```sh
pip install pillow
python3 icon.py
```

## Limitations

- macOS only — font discovery walks `/System/Library/Fonts`, `/Library/Fonts` and `~/Library/Fonts`.
- Titles are placed on a single new track at a fixed vertical position; per-cue layout is not
  configurable yet.
- SRT only. VTT/ASS are not parsed.
- Tested against the Editroom MCP protocol version `2024-11-05`.

## License

[MIT](LICENSE)
