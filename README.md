# Herd Worktree Scripts

This is a collection of my personal scripts to get [Laravel Herd](https://herd.laravel.com) to play nicely with
a worktree-heavy git workflow. Affectionately and unimaginatively named `ht` for "Herd Trunk". I just wanted
something to type quickly.

## Installation

Clone the repository and add its `bin` directory to your `$PATH`:

```bash
git clone git@github.com:svenluijten/herd-worktree-scripts.git ~/herd-worktree-scripts
echo 'export PATH="$HOME/herd-worktree-scripts/bin:$PATH"' >> ~/.zshrc
```

Restart your shell (or `source ~/.zshrc`) and `ht` is ready to use.

## Commands

- `ht link` links the given worktree at the given domain.
- `ht unlink` unlinks the given worktree.

