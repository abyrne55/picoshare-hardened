## What this is

A security-focused hard fork of [mtlynch/picoshare](https://github.com/mtlynch/picoshare) (self-hosted file sharing), shipped as a hardened Project Hummingbird container image for rootless Podman Quadlets. The `upstream` remote is only for cherry-picking security fixes. Do not reintroduce Nix, Playwright, npm or JS tooling, Litestream, Fly, or dev-scripts.

## Commands

```bash
podman build -t picoshare-dev -f Containerfile.dev .   # once
./dev go test ./...
./dev gofmt -s -l .                                    # must print nothing
./dev go vet ./...
./dev                                                  # shell in the dev image
podman build -t picoshare .                            # runtime image
CONTAINER_IMAGE=localhost/picoshare scripts/container-check.sh
```

- `CONTAINER_ENGINE=docker` switches the engine for `./dev` and the check script.
- Hooks run through prek (built-in checks, `prek.toml`). Never bypass them with `--no-verify`.

### Running from a sandboxed shell

- `git commit` runs prek hooks, which write to `~/.cache/prek`, so run it outside the sandbox.
- `gh` fails TLS through the filtering proxy.
- `podman` and any `curl` to a published localhost port run outside the sandbox.

## Container constraints

- The runtime is the `static` image: no shell, no libc, UID 65532. Nothing may shell out.
- The root filesystem may be read-only, so write only under `/data`. Testing found that uploads, deletes and garbage collection need no `/tmp`.
- `healthcheck/` is a dependency-free Rust crate built only by the `Containerfile`. It is statically linked (glibc `crt-static`), built in `rust:*-builder` because only that variant has `dnf` for `glibc-static`.
- `/healthz` must stay unauthenticated and unredirected.
- Versions in `Containerfile*` are ARGs bumped by Renovate.

# Go

- Declare variables and structs close to first use, except package-level variables, which follow imports. Place a struct's methods right after its definition.
- Name helpers with an explicit verb: `mustCreateUser`, not `mustNewUser`.
- Run `gofmt -s -w` on modified `.go` files.
- Wrap errors with `failed to <verb>`, not gerunds like `parsing <thing>`.
- Define interfaces in the consuming package. Implementing packages return concrete types.
- Parse, don't validate: represent constrained data with a type that has an unexported field, a validating constructor, and an accessor.
- Parse all user-supplied HTTP data into a typed request value with a dedicated parse function, converting each value into a named, validated type.

## Go testing

- Put tests in a separate `_test` package. Test HTTP handlers by sending requests through the router, never by calling handlers directly. Keep the route and method visible in the test body.
- Use table tests with `explanation string` first, then inputs, then outputs (HTTP status first). Use keyed fields, one per line. An explanation states its condition and outcome, e.g. `"files with empty names should return an error"`.
- Use the `if got, want := x, y; got != want` pattern.
- Never use `time.Now` in tests. Inject a `func() time.Time` and reassign one shared `now` forward in time.
- Use `t.Fatalf` when later assertions would be meaningless (e.g. an HTTP status mismatch). Otherwise use `t.Errorf`.
- In multi-request flows, isolate each request in its own block and share state through explicit variables.
- Do not scrape `log.Print*` output. Do not write to the filesystem in unit tests.
- Tests must be correct by inspection: avoid loops except table loops, and don't hide relevant values in helpers. Use one table per function.
- For bugfixes, write the failing test first.
- Test domain-value validation in the package that defines the type.

# Callsite legibility

A call must be legible at the callsite. Use named variables, a params struct, or functional options instead of bare literals like `foo(3, "foo", 9.2)`.

# API design

- Keep scripts simple. Keep one way to do a thing, and delete replaced workflows. Add no speculative flags, shims, aliases, or fallbacks. YAGNI.
- Export only what other packages need. Test through public APIs.
- Group related parameters in structs. Group related operations in one method.
- Don't repeat the type's domain in method names (`PasswordResetter.Request`, not `.RequestReset`).
- Allow test bypasses where sensible, and avoid code that needs complex test setup.
- Pass portable structs to business logic, not platform types.
- User-facing HTTP errors name the failed operation and underlying error, capitalized and friendly: `http.Error(w, fmt.Sprintf("Failed to retrieve reactions: %v", err), http.StatusInternalServerError)`. Log next to it with lowercase, more detailed text. Don't log the method or URL, as `LoggingHandler` does.

# Style

- End complete sentences in comments with punctuation. Don't punctuate headings or fragments. Don't put a period after a URL.
- Wrap comments at 80 columns (tabs count as two).
- Don't assume external clients or deployment environments in comments.
- Delete dead code: anything unused outside tests.
- Shell scripts under `scripts/`: `#!/usr/bin/env bash`, `set -euo pipefail`, executable bit.
- JavaScript: no `alert()` or `confirm()` (use the custom dialog), and no Go template conditionals inside JS (use data attributes).

## Markdown and documentation

- Don't hard wrap Markdown. Prefer bullets to tables. Use sentence-case headings without trailing periods.
- Write documentation in active voice, with a clear subject, verb and object.

# Git

- Write commit messages with single-quoted heredocs. Make the first line describe the effect. Put the most important information first. Use the body for motivation, impact, rationale, and exact error text. Omit file lists and mechanical walkthroughs.
- Enforce maintenance constraints in code, tests, or docs, not commit messages.
- Do not push, pull, or fetch unless the user tells you to.
- Do not ask the user to run commands or read files you can handle yourself.
