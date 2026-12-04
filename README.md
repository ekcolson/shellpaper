# shellpaper

Your shell, in front of a quiet animated scene: a forest at night, a
candlelit library, a flooded tomb. It works in any terminal with 256 colours
or more, and the text in front stays easy to read.

Demos of every scene: **https://erikolson.dev/shellpaper**.

```bash
shellpaper                           # your shell over the forest
shellpaper -scene library            # pick a scene
shellpaper -scene random             # a different scene each terminal
shellpaper -opacity 0.3              # quieter (0 to 1, default 0.45)
shellpaper -still                    # a still picture instead of an animation
shellpaper -fps 10                   # cap the frame rate
shellpaper -image ~/Pictures/bg.jpg  # a picture as wallpaper
shellpaper -art my-art.txt           # your own ASCII art, still or animated
shellpaper -scene-cmd ./my-scene.py  # a scene drawn by your own program
shellpaper -- htop                   # any command instead of the shell
```

## Scenes

`forest` (the default), `library`, `fishtank`, `tomb`, `alchemy`, `occult`,
`temple`, `warmap`, `desk`, `typewriter`, `cabin`, `clockmaker`,
`observatory`, `catacombs`, `noir`, `churchyard`, `belfry`, `tarot`,
`fortuneteller`, `gallery`, `seance`, `hoard`, `bog`, `lighthouse`, `hearth`,
`forge`, `stones`, `faerie`, `gatehouse`, `spire`, `airship`, `station`,
`engine`, `submersible`, `musicbox`, `teashop`, `bakery`, `windowseat`,
`greenhouse`, `treehouse`.
`random` picks one of them (or one of your own) each time a terminal opens.

Every scene is held to the same limits on how bright its background may
get: bright things such as flames and eyes are drawn as characters, never as
background, so the text in front of a scene always reads as clearly as it
does on a plain background.

Your own ASCII art, a picture, or a program of your own can be the
background instead. [docs/art.md](docs/art.md) explains each one.

## Install

Linux and macOS:

```bash
curl -fsSL https://github.com/ekcolson/shellpaper/releases/latest/download/install.sh | sh
# with settings:
curl -fsSL https://github.com/ekcolson/shellpaper/releases/latest/download/install.sh | sh -s -- -scene tomb -opacity 0.3
```

Windows (PowerShell):

```powershell
irm https://github.com/ekcolson/shellpaper/releases/latest/download/install.ps1 | iex
```

Or download the archive for your system from the
[releases page](https://github.com/ekcolson/shellpaper/releases/latest),
put `shellpaper` on your PATH and run `shellpaper enable`.

The installer downloads the release for your system, checks its checksum,
puts `shellpaper` in `~/.local/bin` (on Windows,
`%LOCALAPPDATA%\Programs\shellpaper`) and runs `shellpaper enable`.

`enable` makes every new terminal start with the scene by adding a few
marked lines to each installed shell's start-up file:

| Shell | Where |
| :--- | :--- |
| fish | `~/.config/fish/conf.d/shellpaper.fish`, a file of its own |
| bash | a block at the top of `~/.bashrc` |
| zsh  | a block at the top of `~/.zshrc` |
| PowerShell | a block in `Profile.ps1` (pwsh 7 and Windows PowerShell 5.1) |

Those lines hand an interactive shell over to shellpaper, which starts the
same shell again inside it. Scripts, SSH sessions, shells given a command
(`bash -ic CMD`), herdr panes and shells already inside shellpaper are left
alone. If the binary is gone, the shell starts as usual.

## Turn it off, turn it on, remove it

```bash
shellpaper disable      # new terminals open without it; stays installed
shellpaper enable       # back on (flags change the settings: -scene cabin ...)
shellpaper status       # what is on, and the settings
shellpaper opacity 0.3  # how strongly it shows; +0.1 / -0.1 step it
shellpaper reset        # the default settings again: the forest, moving
shellpaper uninstall    # remove the lines, the settings and the binary
```

Changes reach every open terminal at once, not only new ones. `disable`
takes out exactly the lines `enable` put in and leaves the rest of each file
as it was. For one terminal only, `SHELLPAPER=off` starts the plain shell.

**The background stopped moving?** `still = true` is set (`status` shows
it). `shellpaper enable -still=false` makes it move again.

Settings live in `~/.config/shellpaper/shellpaper.conf`:

```ini
scene = forest     # forest, library, fishtank, tomb, alchemy, occult, temple,
                   # warmap, desk, typewriter, cabin, clockmaker, observatory,
                   # catacombs, noir, churchyard, belfry, tarot, fortuneteller,
                   # gallery, seance, hoard, bog, lighthouse, hearth, forge,
                   # stones, faerie, gatehouse, spire, airship, station,
                   # engine, submersible, musicbox, teashop, bakery,
                   # windowseat, greenhouse, treehouse, random
opacity = 0.45     # 0 to 1
fps = 0            # cap the frame rate; 0 is the scene's own
still = false      # a still picture instead of an animation
image =            # a picture file instead of a scene
art =              # an ASCII art file instead of a scene; beats image
scene-cmd =        # a program that draws the scene; image and art beat it
select = true      # select with the mouse, leaving the background out
```

## Mouse and keys

- **Drag** selects and copies on release: only what the shell wrote, never
  the scene behind it. **Double-click** takes a word, **triple-click** a
  line. **Middle-click** pastes what was copied last.
- **Ctrl+click** opens a web link (OSC 8) a program printed.
- **The wheel** and **Shift+PageUp / Shift+PageDown** scroll back through
  history; typing returns to the live screen.
- **Shift+drag** makes the terminal's own selection instead, scene included.
  `-select=false` leaves the mouse to the terminal entirely.

Copying uses `wl-copy`, `xclip`, `xsel`, `pbcopy` or `clip`, whichever is
there, and falls back to OSC 52 over SSH.

## Resizing

Nothing the shell wrote is lost when the window changes size. A narrower
window wraps long lines instead of cutting them, a wider one joins them
again, and a shorter one moves the top rows into the history rather than
dropping the prompt.

## How it works

A terminal has no layers: whatever writes last is what shows. So shellpaper
runs your shell on a pseudo-terminal, keeps its own copy of the screen, and
draws that copy over the scene. Every cell the shell leaves without a
background colour shows the scene, faded into the terminal's own background
colour. A program that paints its own background (btop, a vim colour
scheme) covers it.

Only the cells that change are sent to the terminal, so a scene costs what
it moves, not what it covers. It stops entirely while the window is out of
focus or a full-screen program covers it.

## Windows

The native build uses ConPTY and needs Windows 10 1809 or newer. With no
command given it starts `pwsh.exe` or `powershell.exe`, falling back to
`cmd.exe`. A few things differ:

- cmd.exe has no start-up hook; start `shellpaper.exe` from there yourself.
- A `-scene-cmd` program keeps drawing while the window is out of focus.
- The terminal tab is not renamed after the foreground program.
- `clip` reads its input in the console's code page, so non-ASCII text
  copied from a selection may arrive garbled.

## Off switches

`SHELLPAPER=off` starts the plain shell. So does running shellpaper inside
itself, or anywhere that is not a terminal (scripts, `ssh host cmd`).

## Build from source

Go 1.26 or newer:

```bash
go build ./cmd/shellpaper     # or: go install github.com/ekcolson/shellpaper/cmd/shellpaper@latest
go test ./...
go run ./tools/scenepreview -scene forest -t 20 -o forest.png   # a still of a scene
```

Scenes live in `internal/scenes`, one file each. A new scene has to pass the
readability test (`internal/scenes/readability_test.go`) and must not draw
characters that terminals show as colour emoji.

## Contributing

Issues and pull requests are welcome. Contributions are accepted under the
same Apache License 2.0 as the rest of the project. If you fork shellpaper to
publish your own version, please give it a different name.

## License

Apache License 2.0; see [LICENSE](LICENSE) and [NOTICE](NOTICE).
