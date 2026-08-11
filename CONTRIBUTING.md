# contributing

Thanks for helping build the protobuf-toolchain. This guide covers the local setup, the
project layout, and the conventions the codebase follows.

## prerequisites

All tools are pinned in `.mise.toml` and run through [mise](https://mise.jdx.dev).
Install mise, then trust and install the toolchain from the repo root:

```sh
mise trust
mise install
```

This provides Go, buf, golangci-lint, goreleaser, and `protoc-gen-go` at the pinned
versions. Run `mise tasks` to see everything available.

## workflow

Use the mise tasks rather than invoking `go`, `buf`, or `golangci-lint` directly — they
carry the pinned versions and the right flags.

| task                | when                                                        |
| ------------------- | ----------------------------------------------------------- |
| `mise run generate` | after changing `protos/**` or anything with `//go:generate` |
| `mise run lint`     | before committing                                           |
| `mise run test`     | before committing                                           |
| `mise run build`    | to produce a local snapshot of both binaries                |
| `mise run tidy`     | after changing Go or buf dependencies                       |

Editing a `.proto` under `protos/` means the generated `api/**/*.pb.go` is stale — run
`mise run generate` and commit the regenerated code alongside the proto change.

## project layout

```
protos/                proto sources (annotations, Entity base)
api/                   generated Go for protos/ — do not edit by hand
cmd/                   the two binary entrypoints
internal/go-codegen/   generator modes, templates, golden fixtures
internal/rules/        lint rules for labset-lint-plugin
pkg/codegen/           the Generator interface
```

## adding a generator mode

1. Implement the `codegen.Generator` interface (`pkg/codegen/generator.go`).
2. Register it in `GeneratorForMode` (`internal/go-codegen/modes.go`) under its `mode=`
   string.
3. Keep the Go side slim: discover entities and pass each operation as an opaque token —
   the per-operation shape belongs in the templates, not in Go branching.
4. Stay permissive: skip a message you can't handle rather than failing the whole run.
   Output-path collisions are the exception — those must error.
5. Add a row to the generators table in the [README](README.md).

## adding a lint rule

Rules live in `internal/rules` and are exposed through `labset-lint-plugin`. Test them
with the stock `checktest` harness (`checktest.RequestSpec` + `check.NewClientForSpec`),
with fixtures under `internal/rules/golden/<check>/<case>/`. Let `checktest` resolve
labset imports against the real `protos` dir via `DirPaths` — don't copy schema files.

Before pulling in a new schema dependency, check whether the guarantee is already
provided elsewhere in the toolchain.

## testing conventions

- Table-driven tests use a `map[string]struct{...}` keyed by the test name; iterate with
  `for name, tt := range tests { t.Run(name, ...) }`. The map key is the subtest name —
  no redundant `name` field.
- Use testify (`require`/`assert`).
- Generators are covered by golden files; regenerate them with the `-update` flag when
  the expected output legitimately changes, and review the diff before committing.

## code style

Keep comments lean and self-contained:

- No package-level doc comments inside functional files, and no `doc.go` unless asked.
- Describe what a symbol does, not who consumes it — consumer references drift.
- One concise line beats a paragraph.

## commits

- Each round of changes is its own commit — never `git commit --amend` or otherwise
  rewrite existing commits. The iteration history is kept on purpose.
- `docs:` and `test:` prefixes are excluded from the release changelog, so use them for
  changes that shouldn't appear in release notes.
