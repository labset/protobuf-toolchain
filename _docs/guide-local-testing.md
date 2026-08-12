# local testing

Run the plugins from your working tree against a real project before releasing.

## build and install from source

```sh
mise run install:local
which protoc-gen-labset-go labset-lint-plugin
```

This installs both binaries onto your `PATH`. Re-run after each change to the plugins.

## point a project at the local build

Symlink this repo's `protos` into the consumer so the labset annotations are on its
import path:

```sh
ln -sfn /path/to/protobuf-toolchain/protos labset-protos
```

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

## exercise the plugins

Add a model that embeds `labset.data.v1.Entity` at field 1:

```protobuf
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

Move the `entity` field off position 1 and rerun `buf lint` to see the check fire:

```
proto/demo/store/v1/models.proto: Message "Product" carries the
labset.plugin.v1.message option but does not embed labset.data.v1.Entity at field 1.
```

## pin an absolute binary instead

To test a specific build without touching `PATH`, point `buf` at the binaries directly:

```sh
go build -o /tmp/labset-bin/protoc-gen-labset-go ./cmd/protoc-gen-labset-go
go build -o /tmp/labset-bin/labset-lint-plugin  ./cmd/labset-lint-plugin
```

```yaml
# buf.yaml            plugins: - plugin: /tmp/labset-bin/labset-lint-plugin
# buf.gen.yaml        plugins: - local:  /tmp/labset-bin/protoc-gen-labset-go
```
