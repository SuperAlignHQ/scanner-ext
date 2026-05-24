# scanner-ext

Language-agnostic plugin contract for `surface` scanner extensions.

- **Module**: `github.com/superalignhq/scanner-ext`
- **Wire format**: gRPC over a unix socket
- **Lifecycle**: An operator runs `sudo surface extension load <config.json>` once. The scanner copies the binary + config into its managed extensions directory, smoke-tests it, and persists a registry row. On every daemon start the scanner host spawns each registered extension, hands it a socket path via `SURFACE_EXT_SOCKET`, dials in, and calls `Metadata` once + `Scan` once per scan tick.

## Layout

```
scannerpb/scanner.proto   # source of truth — the Scanner service contract
scannerpb/*.pb.go         # generated, committed
sdk/sdk.go                # Go SDK: sdk.Serve(impl) handles socket bind + signals
examples/hello/           # smoke-test extension that emits one asset
```

## Regenerating bindings

```bash
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
make gen
```

## Authoring a Go extension

```go
import (
    "context"
    pb "github.com/superalignhq/scanner-ext/scannerpb"
    "github.com/superalignhq/scanner-ext/sdk"
)

type my struct{ pb.UnimplementedScannerServer }
func (*my) Metadata(context.Context, *pb.MetadataRequest) (*pb.MetadataResponse, error) {
    return &pb.MetadataResponse{Name: "My Scanner", Category: "my_category"}, nil
}
func (*my) Scan(_ *pb.ScanRequest, s pb.Scanner_ScanServer) error {
    return s.Send(&pb.AIAsset{Name: "Asset", StableId: "ext:my:asset", Category: "my_category"})
}
func main() { _ = sdk.Serve(&my{}) }
```

## Authoring in another language

Run `protoc` (or your language's buf generator) against `scannerpb/scanner.proto`, then implement the `Scanner` service. Listen on the unix socket named in `SURFACE_EXT_SOCKET`. Exit cleanly on SIGTERM.

## Installing into the scanner

```bash
go build -o hello .                         # produce the binary
sudo surface extension load ./config.json   # copy + smoke-test + register
sudo surface extension list                 # confirm
sudo surface extension unload hello         # remove
```

`load` is rejected if the slug (config.json's `name`) is already registered — `unload` first, then re-load.

## Stable IDs

Every asset must carry a `stable_id` prefixed uniquely to the extension — e.g. `ext:<slug>:<thing>`. The host deduplicates assets across all scanners by `stable_id`, so collisions silently merge.
