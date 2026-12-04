# Gamblr

A no-stakes 2D casino for Windows. You start with 500 buckaroos; if you bust, the house hands you 500 more.

**Games:** Texas Hold'em, Blackjack, Video Poker, Three Card Poker, Baccarat, Casino War, Hi-Lo, Red Dog, Roulette, Slots, Craps, Keno.

## Install
Download `gamblr.ex_`, rename it to `gamblr.exe`, run it. On launch it checks this repo's `version.txt` and replaces itself when a newer build is here.

## Controls
Mouse for everything. `F11` fullscreen, `Esc` back to the lobby.

## Build
Go 1.24+:

    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H=windowsgui -s -w" -o gamblr.ex_ .

To ship an update: bump `version.go` and `version.txt` together, build, push to `main`. Version parts are single digits and roll over at 9 (1.2.9 → 1.3.0, 1.9.9 → 2.0.0).

Font: Bree Serif (SIL Open Font License, see `assets/OFL.txt`).
