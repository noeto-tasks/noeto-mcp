// Command noeto-mcp serves the noeto kanban board to an AI agent over the
// Model Context Protocol.
//
// It runs on stdio: the agent's host starts this process and talks to it over
// stdin and stdout, which is why nothing here may ever write to stdout except
// the protocol. Diagnostics go to stderr.
//
// Configuration is environment variables:
//
//	NOETO_TOKEN         a personal access token (noeto_pat_…), issued in noeto
//	                    under Settings → Access tokens
//	NOETO_API_URL       the API root, default http://localhost:8081/api/v1
//	NOETO_DOWNLOAD_DIR  where download_attachment saves files, default
//	                    noeto-attachments in the system temp directory
//	NOETO_BOARD_SETUP   1 or true adds the tools that create and configure
//	                    boards, columns and labels
//
// The token is bound to the team it was issued in, so one process serves one
// team. That is deliberate on the API's side — it is what makes the blast
// radius of a leaked token knowable — and it means two teams need two entries
// in the agent host's config, each with its own token.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rotisserie/eris"

	"noeto-mcp/internal/noeto"
	"noeto-mcp/internal/tools"
)

// version is stamped at link time by the Makefile.
var version = "dev"

const defaultAPIURL = "http://localhost:8081/api/v1"

func main() {
	log.SetFlags(0)
	log.SetPrefix("noeto-mcp: ")
	// Explicit, though it is already the default: on a stdio server, a stray
	// write to stdout corrupts the protocol stream, and the failure looks like
	// the agent host mis-parsing rather than like a log line.
	log.SetOutput(os.Stderr)

	if err := run(); err != nil {
		// eris.ToString rather than the error itself, so the one line that kills
		// the server carries where it came from. Text rather than eris.ToJSON —
		// unlike noeto-api, this log stream is plain prefixed lines read in a
		// terminal or an agent host's stderr pane, and a JSON blob among them is
		// harder to read, not easier. Nothing aggregates these.
		log.Fatal(eris.ToString(err, true))
	}
}

func boardSetupEnabled() bool {
	enabled, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("NOETO_BOARD_SETUP")))
	return err == nil && enabled
}

func run() error {
	token := strings.TrimSpace(os.Getenv("NOETO_TOKEN"))
	if token == "" {
		return eris.New("NOETO_TOKEN is not set — issue a token in noeto under Settings → Access tokens")
	}
	// Caught here rather than on the first 401, because a token pasted with the
	// wrong prefix is a copy-paste error and saying so at startup is cheaper
	// than an authentication failure three tool calls later.
	if !strings.HasPrefix(token, "noeto_pat_") {
		return eris.New("NOETO_TOKEN does not look like a noeto access token (expected a noeto_pat_ prefix)")
	}

	apiURL := strings.TrimSpace(os.Getenv("NOETO_API_URL"))
	if apiURL == "" {
		apiURL = defaultAPIURL
	}

	downloads := strings.TrimSpace(os.Getenv("NOETO_DOWNLOAD_DIR"))
	if downloads == "" {
		downloads = filepath.Join(os.TempDir(), "noeto-attachments")
	}
	// Absolute, because the path goes back to an agent whose working directory
	// is not this process's.
	downloads, err := filepath.Abs(downloads)
	if err != nil {
		return eris.Wrap(err, "resolve NOETO_DOWNLOAD_DIR")
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "noeto",
		Title:   "Noeto boards",
		Version: version,
	}, &mcp.ServerOptions{Instructions: tools.Instructions})
	tools.Register(server, noeto.New(apiURL, token), downloads, boardSetupEnabled())

	// Stop cleanly when the host goes away, so an interrupted agent does not
	// leave a process holding a token.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("serving %s over stdio (version %s)", apiURL, version)
	return server.Run(ctx, &mcp.StdioTransport{})
}
