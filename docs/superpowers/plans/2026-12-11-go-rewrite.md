# curve Go rewrite Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the bash scripts in `bin/` with a Go `curve` binary (`link`, `unlink`, interactive `unlink`)
released to `svenluijten/homebrew-tap` via GoReleaser.

**Architecture:** `internal/site` resolves a path to a Herd site name using git, and scans Herd's `Sites`
folder for broken symlinks. `internal/cli` parses arguments and runs commands against an injected `Env`
(output, `herd` runner, picker), so it can be tested without Herd or a terminal. `cmd/curve` wires up the
real dependencies, the same way snoei does.

**Tech Stack:** Go (standard library `flag`/`os/exec`), `github.com/charmbracelet/huh` v1.0.0,
`golang.org/x/term`, GoReleaser v2, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-11-go-rewrite-design.md`

## Global Constraints

- Module: `github.com/svenluijten/curve`, with the `go` directive set to `1.26` (the local toolchain).
- Work on branch `go-rewrite`, never on `main`.
- Every Herd change goes through the `herd` CLI. curve only *reads* Herd's folder,
  `~/Library/Application Support/Herd/config/valet`.
- Slug rules:
  - lowercase the string
  - turn each run of characters outside `[a-z0-9-]` into one `-`
  - collapse repeated `-` and trim it from both ends
  - cut to 63 characters
- Site name: `slug(project)` for the worktree on the default branch, otherwise `slug(folder).slug(project)`.
- The TLD comes from `tld` in `config.json`, falling back to `test`.
- Commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. **Path is a subdirectory of a worktree** (for example `worktree-one/app`): it resolves to the worktree
   and gets the same name. Tested in Task 1.
2. **Symlinked temp paths on macOS** (`/var` → `/private/var`): detection still works and the folder
   name is correct. `t.TempDir()` covers this in Task 1.
3. **A normal, non-bare clone:** a clear error explaining the expected `project/.git` bare layout.
   Tested in Task 1.
4. **Herd not installed** (`Sites` folder missing, `herd` not on PATH): an error message, not a panic or an
   empty "nothing to clean". Tested in Tasks 2 and 3.
5. **Messy folder names** (`Feature_X.y`, a leading `-`): slugged to `feature-x-y`. Tested in Task 1.

---

### Task 1: Module scaffold and site name resolution

**Files:**
- Create: `go.mod`, `internal/site/name.go`, `internal/site/name_test.go`
- Commit as well: `docs/superpowers/specs/2026-12-11-go-rewrite-design.md` and this plan

**Interfaces:**
- Produces:
  - `func Slug(s string) string`
  - `type Worktree struct { Root string; Name string }`: `Root` is the worktree's top folder and `Name` is
    the Herd site name without the TLD.
  - `func Resolve(path string) (Worktree, error)`

- [ ] **Step 1:** `git switch -c go-rewrite`, then `go mod init github.com/svenluijten/curve` and set
  `go 1.26`.
- [ ] **Step 2: Write the failing tests** in `name_test.go`:
  - `TestSlug`, table-driven:
    - `"Feature_X.y"` → `"feature-x-y"`
    - `"--a--b--"` → `"a-b"`
    - `"main"` → `"main"`
    - 70× `"a"` → 63× `"a"`
  - `newProject(t, defaultBranch string) string`, a test helper that runs real git commands:
    1. In `t.TempDir()/My_Project`, run `git init --bare .git` and
       `git -C .git symbolic-ref HEAD refs/heads/<defaultBranch>`.
    2. Create an initial commit (on a temporary non-bare clone, or with `git commit-tree`) so that
       branch `<defaultBranch>` exists.
    3. Add `git worktree add <defaultBranch> <defaultBranch>` and `git worktree add -b feat feature-one`.
    4. Return the project directory.
  - `TestResolveDefaultBranchWorktree`: `Resolve(project+"/main")` → `Name == "my-project"`, and `Root`
    ends in `/main`.
  - `TestResolveOtherWorktree`: `Resolve(project+"/feature-one")` → `Name == "feature-one.my-project"`.
  - `TestResolveMasterDefault`: built with `defaultBranch = "master"`, the `master` worktree →
    `"my-project"`.
  - `TestResolveSubdirectory`: `os.Mkdir(feature-one/app)`, then `Resolve` of it → same `Name` and `Root`
    as `feature-one`.
  - `TestResolveNonBare`: a plain `git init` repo → error whose message contains `bare`.
  - `TestResolveDetachedHead`: `git -C main checkout --detach`, then `Resolve(main)` → `"main.my-project"`.
- [ ] **Step 3:** Run `go test ./internal/site/`. Expected: compile failure (`Slug`/`Resolve` undefined).
- [ ] **Step 4: Implement `Slug` and `Resolve`** in `name.go`.
  - `Resolve` steps:
    1. `filepath.Abs`, then `filepath.EvalSymlinks`.
    2. `git -C <path> rev-parse --show-toplevel --git-common-dir`. Resolve a relative common dir against
       the path and run `EvalSymlinks` on it.
    3. Require `filepath.Base(common) == ".git"` and
       `git --git-dir <common> rev-parse --is-bare-repository` to print `true`.
    4. Otherwise return:
       `fmt.Errorf("%s is not a worktree of a bare repository (expected project/.git with worktrees next to it)", path)`
  - Default branch: `git --git-dir <common> symbolic-ref --short HEAD`.
  - Current branch: `git -C <root> branch --show-current`. It is empty when HEAD is detached.
  - Keep one small unexported `git(args ...string) (string, error)` helper that trims output and puts
    stderr in the error.
- [ ] **Step 5:** Run `go test ./internal/site/`. Expected: PASS.
- [ ] **Step 6:** Commit `go.mod`, `internal/site`, and `docs/superpowers` with the message
  "Resolve Herd site names from bare-repo worktrees".

### Task 2: Broken link scan and TLD

**Files:**
- Create: `internal/site/herd.go`, `internal/site/herd_test.go`

**Interfaces:**
- Produces:
  - `type Link struct { Name string; Target string }`
  - `func BrokenLinks(herdDir string) ([]Link, error)`: scans `herdDir/Sites`, sorted by `Name`.
  - `func TLD(herdDir string) string`: reads `herdDir/config.json`.
  - `func HerdDir() string`: returns `~/Library/Application Support/Herd/config/valet`.

- [ ] **Step 1: Write the failing tests:**
  - `TestBrokenLinks`: create a temp `Sites` containing:
    - `alive` → an existing dir
    - `dead-b` → a missing path
    - `dead-a` → a missing path
    - a regular dir `plain`
    - a regular file `x`

    Expect `[]Link{{"dead-a", <target>}, {"dead-b", <target>}}`.
  - `TestBrokenLinksMissingSitesDir`: a nonexistent `herdDir` → non-nil error.
  - `TestTLD`:
    - `config.json` with `{"tld":"localhost"}` → `"localhost"`
    - missing file → `"test"`
    - `{"tld":""}` → `"test"`
- [ ] **Step 2:** Run `go test ./internal/site/`. Expected: compile failure.
- [ ] **Step 3: Implement.**
  - `BrokenLinks`: `os.ReadDir`. For each entry with `Type()&fs.ModeSymlink != 0`, call `os.Stat` and
    treat `errors.Is(err, fs.ErrNotExist)` as broken. `Target` comes from `os.Readlink`.
  - `TLD`: `encoding/json` into `struct{ TLD string \`json:"tld"\` }`.
- [ ] **Step 4:** Run `go test ./internal/site/`. Expected: PASS.
- [ ] **Step 5:** Commit with the message "Find broken Herd links".

### Task 3: CLI commands, picker and entry point

**Files:**
- Create: `internal/cli/cli.go`, `internal/cli/cli_test.go`, `internal/picker/picker.go`, `cmd/curve/main.go`

**Interfaces:**
- Consumes: `site.Resolve`, `site.Worktree`, `site.BrokenLinks`, `site.Link`, `site.TLD`, `site.HerdDir`
- Produces:
  - `type Env struct`, with these fields:
    - `Stdout, Stderr io.Writer`
    - `Interactive bool`
    - `HerdDir string`
    - `Version string`
    - `Herd func(dir string, args ...string) error`: runs `herd` in `dir`.
    - `Pick func([]site.Link) ([]site.Link, error)`
  - `func Run(args []string, env Env) int`
  - `picker.Pick(links []site.Link) ([]site.Link, error)`

- [ ] **Step 1: Write the failing tests** in `cli_test.go`:
  - Setup:
    - a fake `Herd` that records `(dir, args)`
    - a fake `Pick`
    - a temp `HerdDir` containing `Sites/` and a `config.json` with `"tld":"test"`
    - `newProject` from Task 1, copied into this package's test file
  - `TestLink`: `Run([]string{"link", project+"/feature-one"})` → 0. Herd is called with dir = the worktree
    root and args `["link", "feature-one.my-project"]`. Stdout contains `http://feature-one.my-project.test`.
  - `TestUnlinkPath`: `Run({"unlink", project+"/main"})` → Herd args `["unlink", "my-project"]`.
  - `TestUnlinkInteractive`: with two broken symlinks in `Sites` and `Interactive: true`, `Pick` receives
    both and returns the first → Herd is called exactly once with `["unlink", "<first name>"]`.
  - `TestUnlinkInteractiveCancelled`: `Pick` returns `nil, nil` → Herd not called, exit 0.
  - `TestUnlinkNonInteractive`: `Interactive: false` → `Pick` and Herd are not called, Stdout lists both
    names, exit 0.
  - `TestUnlinkNothingBroken` → Stdout is `"No broken Herd links.\n"`, exit 0.
  - `TestUnlinkMissingHerdDir` → exit 1 and a message on Stderr.
  - `TestHerdFails`: Herd returns an error → exit 1, with the error on Stderr.
  - `TestUsage`: no args or an unknown command → exit 2 and usage on Stderr.
  - `TestVersion`: `--version` prints `curve <Version>`.
  - `TestLinkMissingPath`: `link` with no path → exit 2.
- [ ] **Step 2:** Run `go test ./internal/cli/`. Expected: compile failure.
- [ ] **Step 3: Implement `Run`.**
  - Use a plain `switch args[0]`, with no flag library beyond handling `--version`/`-v` and `-h`/`--help`.
  - Usage text:
    ```
    Usage:
      curve link <path>     Serve the worktree at <path> with Herd
      curve unlink <path>   Stop serving the worktree at <path>
      curve unlink          Pick broken Herd links to remove
    ```
  - Print `Linked http://<name>.<tld> → <root>` or `Unlinked <name>.<tld>`.
  - Interactive removal prints `Unlinked <name>.<tld>` for each link.
- [ ] **Step 4: Implement `picker.Pick`.**
  - A `huh.NewMultiSelect[site.Link]` titled `"Remove broken Herd links"`.
  - Description: `"space: toggle · enter: confirm · ctrl+c: cancel"`.
  - Each option is labelled `"<name>  → <target>"` and starts selected.
  - Return `nil, nil` on `huh.ErrUserAborted`.
- [ ] **Step 5: Write `main.go`.**
  - Declare `var version = "dev"`.
  - Pass `Interactive` from `term.IsTerminal` on both stdin and stdout.
  - `HerdDir: site.HerdDir()`.
  - `Herd` uses `exec.LookPath("herd")`. If that fails, return `errors.New("herd not found on PATH; is Laravel Herd installed?")`.
    Otherwise run `exec.Command` with `Dir`, stdout and stderr passed through.
  - Run `go get github.com/charmbracelet/huh@v1.0.0 golang.org/x/term` and `go mod tidy`.
- [ ] **Step 6:** Run `go test ./... && go vet ./...`. Expected: PASS.
- [ ] **Step 7: Manual check on this machine.**
  - `go run ./cmd/curve unlink </dev/null`: lists the real broken links (the `bloom/...` ones and the others).
  - `go run ./cmd/curve link /tmp`: errors with the "not a worktree of a bare repository" message.
- [ ] **Step 8:** Commit with the message "Add link and unlink commands".

### Task 4: Release pipeline, README, remove bash scripts

**Files:**
- Create: `.goreleaser.yaml`, `.github/workflows/release.yml`, `.github/workflows/test.yml`, `.gitignore` (`dist/`)
- Modify: `README.md`
- Delete: `bin/`

- [ ] **Step 1: Copy snoei's files and adapt them for curve.**
  - `.goreleaser.yaml`:
    - `main: ./cmd/curve`
    - `ldflags: ["-s -w -X main.version={{ .Version }}"]`
    - cask `name: curve`, homepage `https://github.com/svenluijten/curve`
    - description `Serve bare-repo git worktrees with Laravel Herd`, license MIT
    - the same `xattr` post-install hook with `curve` in place of `snoei`
  - Workflows: copy `release.yml` unchanged. Copy `test.yml` from snoei
    (`gh api repos/svenluijten/snoei/contents/.github/workflows/test.yml`).
- [ ] **Step 2: Check the quarantine hook.**
  - Look up how GoReleaser renders `{{ .StagedPath }}` in `homebrew_casks.hooks`. Use Context7 for
    `/goreleaser/goreleaser`, or the GoReleaser docs.
  - If the generated `"{{staged_path}}/…"` is not interpolated by Homebrew, change the hook to the
    documented working form and note the same fix for snoei in the final report.
  - Run `goreleaser check`, through `go run github.com/goreleaser/goreleaser/v2@latest check` if it isn't
    installed. Expected: config valid.
  - Then run `goreleaser release --snapshot --clean` and inspect `dist/homebrew/Casks/curve.rb`.
- [ ] **Step 3: Update `README.md`.**
  - Installation: `brew install svenluijten/tap/curve`.
  - Commands: the three usages from the Task 3 usage text, plus an example of the
    `project/.git` → `project.test` / `worktree-one.project.test` layout.
  - Remove the clone-and-PATH instructions.
- [ ] **Step 4:** Run `git rm -r bin`, then `go test ./...`. Expected: PASS.
- [ ] **Step 5:** Commit with the message "Release curve through the Homebrew tap".
- [ ] **Step 6: Report to Sven.**
  - Add the `HOMEBREW_TAP_GITHUB_TOKEN` secret to the curve repo, then tag `v0.1.0`.
  - If curve was installed from the clone, remove the old `bin` PATH entry from `~/.zshrc`.
