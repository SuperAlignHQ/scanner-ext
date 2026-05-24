// hello is a scaffolding scanner extension: it returns a single "Hello World"
// asset every scan, so authors can wire the host -> extension plumbing end to
// end before implementing real discovery logic.
package main

import (
	"context"
	"log"

	pb "github.com/superalignhq/scanner-ext/scannerpb"
	"github.com/superalignhq/scanner-ext/sdk"
)

type helloScanner struct {
	pb.UnimplementedScannerServer
}

func (*helloScanner) Metadata(_ context.Context, _ *pb.MetadataRequest) (*pb.MetadataResponse, error) {
	return &pb.MetadataResponse{
		Name:     "Hello Extension",
		Category: "hello_world",
	}, nil
}

func (*helloScanner) Scan(_ *pb.ScanRequest, stream pb.Scanner_ScanServer) error {
	return stream.Send(&pb.AIAsset{
		Name:     "Hello World",
		StableId: "ext:hello:world",
		Category: "hello_world",
		Metadata: map[string]string{
			"source": "scanner-ext/examples/hello",
		},
	})
}

func main() {
	if err := sdk.Serve(&helloScanner{}); err != nil {
		log.Fatalf("hello extension: %v", err)
	}
}
