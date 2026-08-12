# contributing

## prerequisites

Tooling is pinned in `.mise.toml` and run through [mise](https://mise.jdx.dev):

```sh
mise trust
mise install
```

`mise tasks` lists what's available.

## workflow

Use the mise tasks, not `go` / `buf` / `golangci-lint` directly:

| task                | when                                          |
| ------------------- | --------------------------------------------- |
| `mise run generate`      | after changing `protos/**` or a `//go:generate` |
| `mise run lint`          | before committing                             |
| `mise run test`          | before committing                             |
| `mise run build`         | snapshot build of the binaries                |
| `mise run install:local` | install the plugins from source onto `PATH`   |
| `mise run tidy`          | after changing Go or buf dependencies         |

Editing a `.proto` leaves `api/**/*.pb.go` stale — run `mise run generate` and commit
the result alongside the proto change.

## project layout

```
protos/                proto sources (annotations, Entity base)
api/                   generated Go for protos/ — do not edit by hand
cmd/                   binary entrypoints
internal/go-codegen/   generator modes, templates, golden fixtures
internal/checks/       lint checks for labset-lint-plugin
pkg/codegen/           the Generator interface
```

## adding a generator mode

- Implement `codegen.Generator` (`pkg/codegen/generator.go`).
- Register it in `GeneratorForMode` (`internal/go-codegen/modes.go`) under its `mode=`
  string.
- Keep the Go side slim — per-operation shape lives in templates, not Go branching.
- Skip messages you can't handle; error only on output-path collisions.

## adding a lint check

- Checks live in `internal/checks`, one per `check_<name>.go` file, exposed through
  `labset-lint-plugin` via `checks.Spec`.
- Test with the stock `checktest` harness.
- Put fixtures under `internal/checks/golden/<check>/<case>/` and resolve labset imports
  against `protos` via `DirPaths`.

## testing

- Table tests use `map[string]struct{...}` keyed by the test name.
- testify (`require` / `assert`).
- Generators are covered by golden files; regenerate with `-update`.
- To try the plugins against a real project before releasing, follow the
  [local testing guide](_docs/guide-local-testing.md).

## code style

- Keep comments lean; don't bury a package doc comment in a functional file.
- Describe what a symbol does, not who calls it.
- One concise line over a paragraph.

## commits

- One commit per round of changes; never `git commit --amend`.
- `docs:` / `test:` prefixes are excluded from the release changelog.
