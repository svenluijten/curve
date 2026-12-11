# Shared helpers for the curve-* scripts. Source this file; don't execute it.

# Convert a string into a valid DNS label.
slugify() {
    printf '%s' "$1" |
        tr '[:upper:]' '[:lower:]' |
        sed -E '
            s/[^a-z0-9-]+/-/g
            s/^-+//
            s/-+$//
            s/-+/-/g
        ' |
        cut -c1-63
}

# Print the Herd domain (without .test) for a branch of a repository.
# link and unlink must agree on this, so it lives here.
herd_domain() {
    local branch="$1" repo_path="$2" project

    # Derive project name from the bare repository's parent directory.
    if [[ "$(basename "$repo_path")" == ".git" ]]; then
        project="$(basename "$(dirname "$repo_path")")"
    else
        project="$(basename "$repo_path")"
    fi

    printf '%s.%s' "$(slugify "$branch")" "$(slugify "$project")"
}
