# git-glance

A quick status update of git repos on your machine

`~/Project/some-repo  |   main    [1]   [1]   [4]`

_if you can't see the icons in your terminal then you probably
need to install font awesome_

## Purpose

I've made this for the convenience of spying any of my repos that
may need to be checked on before doing some major backup or some
such action that would make me worry for my unsaved work.

So, except `.dots` & `.dotfiles` all `.` prefixed directories will be ignored. This is to save us some ugliness of the .config and
.local folders etc that may be full of repos that we don't
necessarily care about.

It also will start the search from the `$HOME` directory.

## Install

Clone the repo and run

```bash
make install
```

This will build the program and put it in `/usr/local/bin/`. As
long as `/usr/local/bin/` is a part of your PATH, then you can
run it from anywhere with-

```bash
git-glance
```

## Legend

`~/Project/some-repo  |   main       [3]   [7]   [4]`
`~/Project/some-repo  |   main  [1]  [3]   [7]   [4]`

` main` - branch

` ` - commits current or ` [1]` - 1 commit unpushed

` [3]` - 3 staged (blue) ` [7]` - 7 unstaged (yellow) ` [4]` - 4 untracked (red)
