# Your own backgrounds

Besides its built-in scenes, shellpaper can show three kinds of background
you make yourself:

1. **ASCII art** from a text file, still or animated: `-art file.txt`
2. **A program** of yours that draws a scene at any size: `-scene-cmd prog`
3. **A picture**: `-image file.png`

Any of them can be made permanent with `shellpaper enable -art …` (or
`-scene-cmd`, `-image`). `-opacity` fades each one into your terminal's own
background colour, just as it does for the built-in scenes.

Keep backgrounds dark and calm. Your text is usually drawn in the terminal's
default light foreground, and a bright background fights with it.

---

## 1. ASCII art

A plain text file is already art. Save this as `pine.txt`:

```text
    /\
   /  \
  /    \
 /______\
    ||
```

and run `shellpaper -art pine.txt`. By default the art sits in the middle
of the screen, in a soft grey-blue that is quieter than your shell's text.

### Settings

A line that starts in its very first column with one of these words is a
setting, not part of the picture. Every other line is art, so `@home` in a
drawing is drawn as it is.

| Setting | What it does | Example |
| :--- | :--- | :--- |
| `@align` | where the art sits: `center`, `top`, `bottom`, `left`, `right`, `top-left`, `top-right`, `bottom-left`, `bottom-right` | `@align bottom-right` |
| `@offset` | nudges it from there, in columns and rows (negative is left/up) | `@offset -2 -1` |
| `@color` | one colour, or several for a gradient | `@color #6a8a5a #3d5236` |
| `@gradient` | which way a gradient runs: `vertical`, `horizontal`, `diagonal` | `@gradient horizontal` |
| `@background` | a colour behind the whole screen | `@background #0d110d` |
| `@frame` | starts the next frame of an animation | `@frame` |
| `@fps` | frames a second (default 4) | `@fps 2` |
| `@scroll` | drifts the art, in columns and rows a second | `@scroll 3 0` |
| `@tile` | repeats the art to fill the screen; two numbers leave gaps between copies | `@tile 12 4` |

A mistake is reported with its line number, and shellpaper falls back to
the default scene rather than leaving you without a shell.

A corner pine, darker at the trunk:

```text
@align bottom-right
@offset -2 -1
@color #6a8a5a #3d5236
@gradient vertical
    /\
   /  \
  /    \
 /______\
    ||
```

### Frames

`@frame` separates the frames of an animation, shown `@fps` times a
second. Frames only need to differ where something moves. A lantern that
flickers:

```text
@fps 3
@align bottom-left
@offset 3 -1
@color #c08040
  _
 [*]
  |
@frame
  _
 [+]
  |
@frame
  _
 [*]
  |
```

Settings apply to every frame, wherever they appear.

### Movement

`@scroll` moves the whole art: columns a second to the right (negative is
left) and rows a second down (negative is up). What leaves one side of the
screen comes back on the other. Frames and movement combine: a moth that
flutters across the top of the screen:

```text
@fps 4
@scroll 4 0
@align top-left
@offset 0 2
@color #8a8070
 \o/
@frame
 -o-
```

### Patterns that fill the screen

`@tile` repeats the art across the whole screen like wallpaper. Together with
`@scroll`, the whole pattern moves, which is how weather works. Falling
snow:

```text
@color #6a7280 #3a4048
@tile
@scroll 1 3
   .        *            .         '           *        .
          '        .            *          .                  '
 *              .        '              .         *
        .    '                 .    *                    .
```

Two things make a tiled pattern look natural:

- **Make the tile wide and irregular.** The eye finds a repeat quickly; a
  tile 60 or more columns wide, with uneven spacing, hides it.
- **Leave gaps** with `@tile x y` for things that shouldn't touch, such as
  clouds.

Slow is better for a background: drifting clouds around `1.5`, rain
`10`–`15`, snow `2`–`4`.

### Art from other tools

Anything that prints coloured text can become art: save its output to a
file. Colour escape codes in the file are kept, so you don't need `@color`.

```bash
chafa --size 60x20 --symbols block photo.jpg > photo.txt   # a picture as block art
figlet -f slant "hello" > hello.txt                        # big lettering
```

---

## 2. A scene of your own: a program

Art is drawn once, at one size. A scene that fills the screen at any size,
and moves the way the built-in ones do, is a program in any language, named
with `-scene-cmd`:

```bash
shellpaper -scene-cmd ~/.config/shellpaper/scenes/drift.py
```

A program kept in `~/.config/shellpaper/scenes` is also a scene by name:
`drift.py` there is `-scene drift`, and a folder holding a program of its own
name, `waves/waves`, is `-scene waves`.

The smallest useful scene, a dot that drifts back and forth across the
middle of the screen:

```python
#!/usr/bin/env python3
import math, os, sys, time

cols, rows = int(os.environ["SHELLPAPER_COLS"]), int(os.environ["SHELLPAPER_ROWS"])
t = 0.0
while True:
    x = int((math.sin(t) + 1) / 2 * (cols - 1))
    sys.stdout.write(f"\x1b[2J\x1b[{rows // 2 + 1};{x + 1}H\x1b[38;2;120;150;100m•")
    sys.stdout.flush()
    t += 0.1
    time.sleep(0.1)
```

Save it, `chmod +x` it, and give its path to `-scene-cmd`. The rules:

- **It's an executable file.** A script starts with `#!` and is made
  executable with `chmod +x`. To pass arguments, write a two-line script
  that calls the real program with them.
- **It runs on a terminal the size of the screen.** `SHELLPAPER_COLS` and
  `SHELLPAPER_ROWS` hold the size; `stty size` and `tput cols` work too.
- **It draws as on any terminal:** colours (`\x1b[38;2;R;G;Bm` for text,
  `\x1b[48;2;R;G;Bm` for background), cursor movement (`\x1b[ROW;COLH`,
  counted from 1), clearing (`\x1b[2J`).
- **Each frame starts by clearing or going home** (`\x1b[2J` or `\x1b[H`).
  A frame is shown when the next one begins, so a half-drawn frame never
  shows. A program that draws one picture and then sleeps works too.
- **Flush after each frame**, or the frame waits in the program's buffer.
- **A cell without a background colour shows the terminal's background**;
  a cell with one is part of the scene.

shellpaper looks after the rest. When the window changes size, the program
is started again at the new size. While the window is out of focus, or a
full-screen program covers the background, the program is paused and costs
nothing. When another background is chosen or the terminal closes, it is
ended. `-fps` and `-still` don't apply: the program sets its own pace.

Its error output is thrown away, since the screen belongs to your shell. If
the background stays empty, run the program by itself in a terminal and read
what it says.

Only the cells that changed are sent to the terminal, so redrawing the
whole screen every frame is fine. What does cost is colour that drifts
smoothly, because then every cell changes every frame. Round colours to a few
steps, and a cell is only sent again when it crosses one.

---

## 3. A picture as wallpaper

```bash
shellpaper -image ~/Pictures/night.jpg -opacity 0.3
```

PNG, JPEG and GIF (the first frame) work. The picture is scaled to cover the
screen, with any overflow cropped evenly, and drawn with half blocks at two
pixels per cell. It looks like pixel art rather than a photograph: a
terminal cell holds two colours, and that's all the resolution there is.

Dark, soft pictures work best: a night sky, a blurred street, a gradient. A
busy, bright photograph fights with the text in front of it, so lower
`-opacity` until it stops.

A picture is still, so it costs nothing while you work.

---

## When something looks wrong

- **The art is in the wrong place:** check `@align` and `@offset`; offsets
  count from the edge named in `@align`.
- **Wide characters look shifted:** art must use characters one column wide.
  Emoji and CJK characters are two columns wide and are replaced by a
  space. Tabs jump to multiples of eight; use spaces.
- **The background is empty with `-scene-cmd`:** run the program by itself
  and read its errors, and check it's executable.
- **Everything is too bright:** lower `-opacity`, or pick darker colours.
