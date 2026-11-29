// composition root and HTTP server lifecycle
package main

import (
	//accesses command-line arguments, environment variables, standard input/output, and process exit codes.
	"flag"
	"fmt"
	"os"

	//istens for termination signals such as Ctrl+C so the server can shut down gracefully.
	"os/signal"
	// manages operation cancellation and deadlines, such as the 10-second API lookup and server shutdown timeouts.
	"context"
	// creates the Transmission Control Protocol (TCP) listener used to run the HTTP server.
	"net"
	// provides the HTTP server and request/response types.
	"net/http"
	//constructs platform-safe file paths for CSV and JSON data files.
	"path/filepath"
	//defines the SIGTERM system signal used during shutdown.
	// operating-system termination signal sent when the process is asked to stop, for example by Docker
	// commonly sent by container orchestration or the Stop-Process mechanism
	"syscall"
	//creates durations and HTTP/server timeout values.
	"time"

	"mpp-zmyslek/internal/application"
	"mpp-zmyslek/internal/infrastructure"
	"mpp-zmyslek/web"
)

// returns the env varaible key or fallback when unset
func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// app holds the wired services of one program run.
type app struct {
	commands *application.CharacterService
	queries  *application.CharacterQueries
}

func newApp() app {
	dataDir := envOr("MPP_DATA_DIR", "data")
	characters := infrastructure.NewJSONCharacterRepository(envOr("MPP_CHARACTERS_FILE", filepath.Join(dataDir, "characters.json")))
	return app{
		commands: application.NewCharacterService(
			characters,
			infrastructure.NewCSVClassRepository(filepath.Join(dataDir, "Classes.csv")),
			infrastructure.NewCSVRaceAbilityRepository(filepath.Join(dataDir, "RaceAbilityBonuses.csv")),
			infrastructure.NewCSVEquipmentRepository(filepath.Join(dataDir, "5e-SRD-Equipment.csv")),
			infrastructure.NewCSVSpellsRepository(filepath.Join(dataDir, "5e-SRD-Spells.csv")),
		),
		queries: application.NewCharacterQueries(characters,
			infrastructure.NewSRDAPIClient(envOr("MPP_SRD_API_URL", infrastructure.DefaultSRDAPIURL))),
	}
}

// serve runs the web server until it receives SIGINT or SIGTERM (Ctrl+C or
// "docker stop"). It then stops accepting connections and gives running
// requests up to 10 seconds to finish, so no write is cut off halfway.
func serve(address string) error {
	services := newApp()
	server, err := web.NewServer(services.commands, services.queries)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	httpServer := &http.Server{Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The server runs in its own goroutine; main waits for it to fail or for a signal.
	served := make(chan error, 1)
	go func() { served <- httpServer.Serve(listener) }()
	fmt.Printf("Character manager listening on %s\n", address)

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return httpServer.Shutdown(shutdownCtx)
}

// runServe starts the HTTP application with the same repositories as the CLI.
func runServe(args []string) int {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	address := flags.String("addr", envOr("MPP_ADDR", ":8080"), "HTTP listen address")
	if flags.Parse(args) != nil {
		return 0
	}
	if err := serve(*address); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
