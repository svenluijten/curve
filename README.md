# Curve

Curve gets [Laravel Herd](https://herd.laravel.com) to play nicely with a worktree-heavy git workflow built on
bare git repositories and [Worktrunk](https://worktrunk.dev).

## Installation

```bash
brew install svenluijten/tap/curve
```

## How it works

Curve expects a project laid out as a bare repository with its worktrees next to it:

```
project/
  .git/              bare repository
  main/              worktree on the default branch  →  project.test
  worktree-one/      any other worktree              →  worktree-one.project.test
```

The worktree on the default branch (whatever the bare repository's `HEAD` points at, usually `main` or `master`)
is served as `project.test`. Every other worktree is served as `<folder>.project.test`. Names are lowercased, and
anything that isn't a letter or digit becomes a `-`.

## Commands

```
curve link <path>     Serve the worktree at <path> with Herd
curve unlink <path>   Stop serving the worktree at <path>
curve unlink          Pick broken Herd links to remove
```

`curve unlink` without a path lists every Herd link whose folder no longer exists, whether curve made it or not,
and lets you pick which ones to remove. When it isn't run in a terminal, it only lists them.
