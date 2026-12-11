# Curve

Curve is a collection of my personal scripts to get [Laravel Herd](https://herd.laravel.com) to play nicely with
a worktree-heavy git workflow in combination with [Worktrunk](https://worktrunk.dev) and bare 
git repositories.

## Installation

Clone the repository and add its `bin` directory to your `$PATH`:

```bash
git clone git@github.com:svenluijten/curve.git ~/curve
echo 'export PATH="$HOME/curve/bin:$PATH"' >> ~/.zshrc
```

Restart your shell (or `source ~/.zshrc`) and `curve` is ready to use.

## Commands

- `curve link` links the given worktree at the given domain.
- `curve unlink` unlinks the given worktree.

