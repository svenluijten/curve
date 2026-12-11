# curve: Go rewrite and Homebrew distribution

## Intent

Replace the bash scripts in `bin/` with a single Go binary, `curve`, released through the existing
`svenluijten/homebrew-tap` the same way `snoei` is. `curve` makes Laravel Herd serve each worktree of a
bare-repository project on a predictable domain, and cleans up Herd links whose worktree is gone.

## Layout curve works with

```
project/
  .git/              bare repository (HEAD names the default branch)
  main/              worktree on the default branch   → project.test
  worktree-one/      any other worktree               → worktree-one.project.test
```

## Commands

- `curve link <path>`: serve the worktree containing `<path>`.
  - The worktree on the default branch is served as `<project>`. Any other worktree is served as `<folder>.<project>`.
  - Runs `herd link <name>` with the worktree as its working directory.
  - Prints the resulting URL.
- `curve unlink <path>`: works out the same name and runs `herd unlink <name>`.
- `curve unlink` (no arguments): finds every broken Herd link, meaning any symlink in Herd's `Sites`
  folder whose target no longer exists, and shows a `huh` multi-select. Every selected link is removed
  with `herd unlink <name>`.
  - This includes links that curve never made, such as the old `bloom/...` workspaces.

## Name derivation

1. Resolve `<path>` to an absolute path.
2. Find the worktree root with `git rev-parse --show-toplevel` and the shared git dir with
   `git rev-parse --git-common-dir`.
3. Require the shared git dir to be a bare repository named `.git`. Otherwise stop with an error that
   explains the expected layout.
4. `project` is the name of the folder that holds `.git`. `folder` is the base name of the worktree root.
5. The default branch is the bare repository's `HEAD` (`git symbolic-ref --short HEAD` in `.git`),
   usually `main` or `master`.
6. If the worktree's current branch (`git branch --show-current`) is the default branch, the name is
   `slug(project)`. Otherwise it is `slug(folder).slug(project)`.
7. `slug` keeps the current behaviour:
   - lowercase the string
   - turn each run of characters outside `[a-z0-9-]` into a single `-`
   - collapse repeated `-` and trim it from both ends
   - cut the result to 63 characters

Linking with the bare project name works even though `~/Code/github.com/svenluijten/` is a Herd parked
path, because links take precedence over parked folders.

## Approaches considered

- **A. Change things through `herd`, find stale links by reading the `Sites` folder (chosen).**
  Herd keeps control of every change it makes, including certificates and its web server config. curve
  only *reads* one Herd internal: the folder location. This is also the only way to see broken links,
  because `herd links` hides them.
- **B. Create and delete the symlinks directly.** Marginally faster and no dependency on `herd`, but it
  skips whatever Herd does when it links or unlinks a site, and couples curve to Herd's internals.
  Rejected.

## Structure (mirrors snoei)

- `cmd/curve/main.go`: thin entry point. It wires stdout and stderr, detects whether a terminal is
  attached, and passes in the picker, like snoei does.
- `internal/cli`: argument parsing with the standard library (no Cobra), plus the commands.
- `internal/site`:
  - name derivation and slugging
  - Herd `Sites` scan for broken links
  - running `herd`, through a function value so tests can swap it out
- `internal/picker`: the `huh` multi-select.
- Tests:
  - name derivation against a real temporary bare repo with worktrees (git is available in CI)
  - broken-link scan against a temporary `Sites` directory
- Release:
  - copy snoei's `.goreleaser.yaml` (cask `curve`, same xattr post-install hook) and its `release.yml`
    and `test.yml` workflows
  - `go.mod` module `github.com/svenluijten/curve`
- Remove `bin/`, and update the README with `brew install svenluijten/tap/curve` and usage.

## Calls made by Claude (correct if wrong)

- **Picker defaults:** every broken link starts *selected*, since all of them are dead. Cancelling with
  ctrl+c or esc does nothing.
- **No terminal:** if no terminal is attached, `curve unlink` with no arguments prints the broken links
  and exits 0 without removing anything.
- **Nothing to clean:** prints "No broken Herd links." and exits 0.
- **Missing `herd`:** if `herd` isn't on `PATH`, curve fails with a clear message.
- **TLD:** read `tld` from Herd's `config/valet/config.json` for printed URLs, falling back to `test`.
- **Version:** `curve --version` is set by GoReleaser through ldflags.
- **Detached HEAD:** a worktree on a detached HEAD is never the "default" worktree, so it gets
  `<folder>.<project>`.

## Left to the builder

- Check whether snoei's generated cask really fills in the quarantine path. The generated cask contains
  the literal string `"{{staged_path}}/snoei"`, which Ruby won't fill in. Fix the template in curve, and
  in snoei if the bug is confirmed.

## Manual steps for Sven

- Add the `HOMEBREW_TAP_GITHUB_TOKEN` secret to the curve repository, the same one snoei uses.
- Tag `v0.1.0` to cut the first release.

## Non-goals

- No config file, no non-Herd backends, no Linux-specific behaviour beyond what builds by default.

## Possible later improvements (not in this build)

- **Herd flags:** pass `--secure` (HTTPS) and `--update-env` (rewrites `APP_URL` in `.env`) through
  to `herd link`. `--update-env` is especially handy for Laravel worktrees.
- **Worktrunk hooks:** a README snippet so `wt` runs `curve link` after creating a worktree and
  `curve unlink` before removing one, which makes broken links rare in the first place.
- **Default path:** `curve link` with no argument defaults to `.`.
- **`curve status`:** shows the current worktree's domain and whether it is linked.
- **Shell completion.**
