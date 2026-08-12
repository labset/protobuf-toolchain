# local testing

How to run the plugins from your working tree against a real project before cutting
a release. Backlinks to the [plugin wiring](../README.md#wiring-the-plugins-into-buf).

## build and install from source

`mise run install:local` builds both binaries and drops them in mise's Go bin
directory, which is on your `PATH`:

```sh
mise run install:local
which protoc-gen-labset-go labset-lint-plugin
```

Re-run it after every change to the plugins — `buf` invokes whatever binary is on
`PATH`, so your consumer project stays wired to bare names and always picks up the
latest build.

## point a project at the local build

A consumer project needs the labset annotations (`labset/plugin/v1/options.proto`,
`labset/data/v1/entity.proto`) on its import path. Before the module is published to
the BSR, pull them in as a local workspace module by symlinking this repo's `protos`:

```sh
ln -sfn /path/to/protobuf-toolchain/protos labset-protos
```

Then declare it alongside your own module and select the lint rules:

```yaml
# buf.yaml
version: v2
modules:
  - path: labset-protos
  - path: proto
lint:
  use:
    - STANDARD
    - MODEL_FILE_STRUCTURE
    - MODEL_TOP_LEVEL
    - MODEL_ENTITY_FIELD
plugins:
  - plugin: labset-lint-plugin
```

```yaml
# buf.gen.yaml
version: v2
inputs:
  - directory: proto
plugins:
  - local: protoc-gen-labset-go
    out: gen
    opt: mode=echo
```

Once the annotations ship on the BSR, drop the symlink and the `labset-protos` module
and depend on `buf.build/labset/protobuf-toolchain` instead — the plugin wiring stays
the same.

## exercise the plugins

A model that embeds `labset.data.v1.Entity` at field 1 passes lint and generates:

```proto
syntax = "proto3";

package demo.store.v1;

import "labset/data/v1/entity.proto";
import "labset/plugin/v1/options.proto";

option go_package = "example.com/demo/gen/demo/store/v1;storev1";

message Product {
  option (labset.plugin.v1.message) = { role: ROLE_ENTITY };

  labset.data.v1.Entity entity = 1;
  string name = 2;
}
```

```sh
buf lint       # clean
buf generate   # runs the mode=echo generator
```

Move the `entity` field off position 1 and lint reports the violation, which confirms
the plugin — not buf's stock rules — is doing the work:

```
proto/demo/store/v1/models.proto: Message "Product" carries the
labset.plugin.v1.message option but does not embed labset.data.v1.Entity at field 1.
```

## pin an absolute binary instead

To test the exact release artifact, or to avoid touching `PATH`, build to a directory
and point `buf` at the binaries by absolute path:

```sh
go build -o /tmp/labset-bin/protoc-gen-labset-go ./cmd/protoc-gen-labset-go
go build -o /tmp/labset-bin/labset-lint-plugin  ./cmd/labset-lint-plugin
```

```yaml
# buf.yaml            plugins: - plugin: /tmp/labset-bin/labset-lint-plugin
# buf.gen.yaml        plugins: - local:  /tmp/labset-bin/protoc-gen-labset-go
```
