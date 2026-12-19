# toasty

Human command-line client for toasty.sh. Read [README.md](README.md) and [docs/install.md](docs/install.md). Project repository: https://git.toasty.sh/toasty/toasty.git; canonical GitHub mirror: https://github.com/toastydotsh/toasty. The toasty.sh checkout owns API contracts and the decision log (D29).

## Work and verification

- Use jj and an owned workspace. Reuse existing toasty.sh Linear issues; handle supplied tasks serially, moving each In Progress before implementation and In Review after verification and revision description. Commit one human-reviewable logical change per revision with imperative `feature(action):` messages and relevant D-numbers. Never add AI co-authors.
- Preserve account/API boundaries: human device sessions and machine runner credentials remain distinct (D20). Follow README for configuration, CLI behavior and releases.
- Run `go test -race ./...`, `go vet ./...` and `nix flake check`, plus focused real CLI checks. Format Go with gofmt and reuse the approved toasty.sh Prettier formatter for Markdown/YAML. Rust is retired under D177. Migration comparisons accept optional frozen binaries; normal correctness tests build Go themselves. Shared cross-client features follow the parity workflow in the toasty.sh AGENTS.md and retain concrete API dependencies; ordinary CLI changes use relevant CLI evidence.
- Try the private skill catalog for toasty.sh repository `hackr/agents-toastydotsh`, ref `main`, path `index.json`, using authenticated access. Load relevant skills alongside the shared catalog when available. Routing: https://toasty.sh/t:a/hackr/agents/docs/private-libraries.md?ref=main. Keep credentials out of source.

## Standing publication authorization

On 2026-09-29 the owner authorized pushing completed, verified logical work in `toasty/toasty.sh`, `toasty/toasty`, `toasty/co-ios` and `toasty/co-android`. This supersedes "push only when asked" in these toasty.sh project repositories unless a later instruction narrows the scope.

- Inspect outgoing commits; push only explicitly named bookmarks to an explicitly named remote without force. Never rewrite shared or others' history or land a pull request; the human decides what is finalized and landed.
- Use a current `toasty` CLI and the human credentials configured by `toasty link`. Coding agents push with their human's credentials; there are no agent grants (D210, D264).
- Store credentials in the owner-only CLI configuration: `/home/hackr/.config/co/config.json` on this host (the CLI keeps using an existing co directory), default `~/.config/toasty/config.json`, mode `0600`; `TOASTY_CONFIG_DIR` supports isolated sessions. Never invent long-lived JWTs or put secrets in source, documentation or handoffs.
