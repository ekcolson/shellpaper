# Changelog

## Unreleased

- Scenes keep their colour in WSL opened outside Windows Terminal (from a
  shortcut, the Start menu or `wsl.exe`). That window didn't say it could
  draw 24-bit colour, so shellpaper fell back to 256 colours and the dark
  scenes turned to grey.

## 0.2.3

- Copying from a program inside shellpaper works: a mouse selection in
  herdr or tmux, or a copy from an editor or over SSH (OSC 52), now reaches
  the clipboard. It used to be dropped. Programs still can't read the
  clipboard.

## 0.2.2

shellpaper is open source, under the Apache License 2.0.

- The source, releases and installers all live at
  https://github.com/ekcolson/shellpaper. The install one-liners now
  download from its latest release.

## 0.2.1

A smaller, trimmed shellpaper with no intended change to functionality.

- Removed unneeded dependencies around VT
- Updated release process

## 0.2.0

First public release.

- Fifteen more scenes, in three groups. Fantasy: forge, stones, faerie,
  gatehouse, spire. Clockwork and Victorian: airship, station, engine,
  submersible, musicbox. Cozy: teashop, bakery, windowseat, greenhouse,
  treehouse.
- Ten new scenes: churchyard, belfry, tarot, fortuneteller, gallery, seance,
  hoard, bog, lighthouse and hearth.
- occult is now a ring of hooded figures kneeling round a glowing book,
  with sigils rising off its pages, in place of the chalked star.
- `-scene random` (or `scene = random`) picks a different scene each time
  a terminal opens.

## 0.1.0

First release of shellpaper.

- Your shell in front of an animated scene, in any terminal with 256 colours
  or more: the forest and 14 rooms (library, fishtank, tomb, alchemy, occult,
  temple, warmap, desk, typewriter, cabin, clockmaker, observatory,
  catacombs, noir). The forest is the default.
- Every scene is held to the same readability limits, so text in front of
  it stays easy to read.
- `-image`, `-art` and `-scene-cmd` for a picture, your own ASCII art, or a
  scene drawn by your own program.
- `enable`, `disable`, `status`, `reset`, `opacity` and `uninstall`; changes
  reach terminals that are already open.
- The shell hooks stay out of herdr panes and out of shells given a command
  (`bash -ic CMD`), so a launcher keeps its command and herdr shows one scene.
- Settings and scene programs from an earlier backdrop-shell install are
  copied over on first run, and its shell hooks are replaced.
