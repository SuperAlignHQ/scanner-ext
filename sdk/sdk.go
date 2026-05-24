// Package sdk wraps the boilerplate of running a surface scanner extension:
// it reads the unix socket path handed to the process via SURFACE_EXT_SOCKET,
// binds a gRPC server there, optionally writes a PID lockfile to the path
// in SURFACE_EXT_PID_PATH so the host can observe liveness, and waits for
// the host to dial in. The host owns the extension lifecycle — it spawns
// the binary, dials, and ultimately SIGTERMs the process on shutdown.
package sdk

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"google.golang.org/grpc"

	pb "github.com/superalignhq/scanner-ext/scannerpb"
)

// EnvSocket is the env var the host sets on the extension subprocess to
// communicate the unix-socket path the extension must listen on.
const EnvSocket = "SURFACE_EXT_SOCKET"

// EnvPIDPath is the env var the host sets to ask the extension to write
// its PID into a lockfile at that path. The SDK writes the PID after a
// successful Listen and removes the file on graceful shutdown. The host
// uses the lockfile as a liveness signal across its own restarts.
//
// Optional: extensions invoked outside a host (e.g. manual testing) can
// leave this unset, in which case Serve skips the lockfile dance.
const EnvPIDPath = "SURFACE_EXT_PID_PATH"

// ErrNoSocket is returned when EnvSocket is unset. Useful for extension
// authors to surface a clear error when invoked outside the host.
var ErrNoSocket = errors.New("sdk: " + EnvSocket + " env var not set")

// Serve binds to the unix socket named in SURFACE_EXT_SOCKET and runs a
// gRPC server registered with impl until the process receives SIGINT or
// SIGTERM, then shuts down gracefully and returns nil. Any earlier listen
// or serve error is returned directly.
//
// If SURFACE_EXT_PID_PATH is also set, Serve writes the PID after binding
// and removes the file on shutdown. A hard kill (SIGKILL, panic, segfault)
// leaves the file behind pointing at a now-dead PID — the host cleans up
// such stale lockfiles on its next start.
func Serve(impl pb.ScannerServer) error {
	sock := os.Getenv(EnvSocket)
	if sock == "" {
		return ErrNoSocket
	}
	// A stale socket from a previous crashed run would block bind. Best-effort
	// remove — if the path is something we can't remove, Listen will surface
	// the underlying error.
	_ = os.Remove(sock)

	ln, err := net.Listen("unix", sock)
	if err != nil {
		return fmt.Errorf("listen %s: %w", sock, err)
	}

	pidPath := os.Getenv(EnvPIDPath)
	if pidPath != "" {
		if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
			_ = ln.Close()
			_ = os.Remove(sock)
			return fmt.Errorf("write pid %s: %w", pidPath, err)
		}
		defer os.Remove(pidPath)
	}

	s := grpc.NewServer()
	pb.RegisterScannerServer(s, impl)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		s.GracefulStop()
	}()

	if err := s.Serve(ln); err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
