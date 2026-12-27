# Curve

Curve gets [Laravel Herd](https://herd.laravel.com) to play nicely with a worktree-heavy git workflow built on
bare git repositories and [Worktrunk](https://worktrunk.dev).

## Installation

```bash
brew install svenluijten/tap/curve
curve install
```

`curve install` adds a small driver to Herd's configuration, which [subdomains](#subdomains) of your worktrees need.
Run it again when `curve link` says the driver is outdated, and run `curve uninstall` before you remove curve.

## How it works

Curve expects a project laid out as a bare repository with its worktrees next to it:

```
project/
  .git/              bare repository
  main/              worktree on the default branch  →  project.test
  worktree-one/      worktree on branch feat/one     →  feat-one.project.test
```

The worktree on the default branch (whatever the bare repository's `HEAD` points at, usually `main` or `master`)
is served as `project.test`. Every other worktree is served as `<branch>.project.test`, or `<folder>.project.test`
when it has no branch checked out. Names are lowercased, anything that isn't a letter or digit becomes a `-`, and each
part is cut off at 63 characters. Dots in the project folder's name are kept, so `example.com/` is served as
`example.com.test`.

After switching a worktree to another branch, run `curve link` again: it links the new name and removes the
project's older links to that worktree. It refuses to take over a name that is linked to another folder.

For worktrees that aren't on the default branch, `curve link` also sets `APP_URL` in `.env` to the new URL,
replacing any scheme, port or path you had there.

### Subdomains

Every subdomain is served from the same worktree as the site it belongs to:

```
project.test, my.project.test                      →  main/
feat-one.project.test, my.feat-one.project.test    →  worktree-one/
```

On its own, Herd serves `my.feat-one.project.test` from `main/`. The driver from `curve install` corrects that, for
any Herd link with a dot in its name. It can't do so if the worktree on the default branch has its own
`LocalValetDriver.php`, because Herd runs that first.

## Commands

```
curve install         Make Herd serve every subdomain of a linked worktree
curve uninstall       Undo curve install
curve link <path>     Serve the worktree at <path> with Herd
curve unlink <path>   Stop serving the worktree at <path>
curve cleanup         Pick broken Herd links to remove
```

`curve cleanup` lists every Herd link whose folder no longer exists, whether curve made it or not,
and lets you pick which ones to remove. When it isn't run in a terminal, it only lists them.
