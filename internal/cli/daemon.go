package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/synx/synx/internal/ai"
	"github.com/synx/synx/internal/config"
	"github.com/synx/synx/internal/history"
	"github.com/spf13/cobra"
)

func newDaemonCmd() *cobra.Command {
	var (
		socketPath string
		port       int
	)

	cmd := &cobra.Command{
		Use:   "daemon",
		Short: "Run Synx as a background daemon for real-time suggestions",
		Long: `Start Synx as a background daemon that provides real-time AI suggestions
via a local socket or HTTP API. This enables integration with terminal emulators
and other tools for continuous suggestion support.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithCancel(cmd.Context())
			if ctx == nil {
				ctx = context.Background()
			}

			// Handle graceful shutdown
			sigChan := make(chan os.Signal, 1)
			signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-sigChan
				fmt.Println("\nShutting down daemon...")
				cancel()
			}()

			// Load configuration
			cfgMgr, err := config.NewManager()
			if err != nil {
				return fmt.Errorf("failed to initialize config manager: %w", err)
			}

			cfg, err := cfgMgr.Load()
			if err != nil {
				return fmt.Errorf("failed to load configuration: %w", err)
			}

			if cfg == nil || cfg.APIKey == "" {
				return fmt.Errorf("configuration not found. Run 'synx config set' first")
			}

			// Initialize AI client
			client, err := ai.NewClient(cfg.Provider, cfg.APIKey)
			if err != nil {
				return fmt.Errorf("failed to initialize AI client: %w", err)
			}

			// Initialize history manager
			histMgr, err := history.NewManager()
			if err != nil {
				return fmt.Errorf("failed to initialize history manager: %w", err)
			}

			// Determine socket path
			if socketPath == "" {
				homeDir, err := os.UserHomeDir()
				if err != nil {
					return fmt.Errorf("failed to get home directory: %w", err)
				}
				socketPath = filepath.Join(homeDir, ".synx", "daemon.sock")
			}

			// Start daemon server
			daemon := newDaemonServer(ctx, client, histMgr, cfg, socketPath, port)
			
			fmt.Printf("Synx daemon starting on %s\n", socketPath)
			fmt.Println("Press Ctrl+C to stop")

			return daemon.Run()
		},
	}

	cmd.Flags().StringVarP(&socketPath, "socket", "s", "", "Unix socket path (default: ~/.synx/daemon.sock)")
	cmd.Flags().IntVarP(&port, "port", "p", 0, "TCP port (0 = use socket only)")

	return cmd
}

type daemonServer struct {
	ctx      context.Context
	client   *ai.Client
	histMgr  *history.Manager
	config   *config.Config
	socketPath string
	port     int
}

func newDaemonServer(ctx context.Context, client *ai.Client, histMgr *history.Manager, cfg *config.Config, socketPath string, port int) *daemonServer {
	return &daemonServer{
		ctx:        ctx,
		client:     client,
		histMgr:    histMgr,
		config:     cfg,
		socketPath: socketPath,
		port:       port,
	}
}

func (d *daemonServer) Run() error {
	// Ensure socket directory exists
	if err := os.MkdirAll(filepath.Dir(d.socketPath), 0700); err != nil {
		return fmt.Errorf("failed to create socket directory: %w", err)
	}

	// Remove existing socket if present
	os.Remove(d.socketPath)

	// Create Unix socket listener
	listener, err := net.Listen("unix", d.socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen on socket: %w", err)
	}
	defer listener.Close()
	defer os.Remove(d.socketPath)

	// Set socket permissions
	if err := os.Chmod(d.socketPath, 0600); err != nil {
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}

	fmt.Printf("Daemon listening on %s\n", d.socketPath)

	// Accept connections
	for {
		select {
		case <-d.ctx.Done():
			return nil
		default:
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-d.ctx.Done():
					return nil
				default:
					fmt.Printf("Error accepting connection: %v\n", err)
					continue
				}
			}

			go d.handleConnection(conn)
		}
	}
}

type request struct {
	Type      string `json:"type"`
	Input     string `json:"input"`
	Context   string `json:"context,omitempty"`
}

type response struct {
	Suggestions []string `json:"suggestions"`
	Error       string   `json:"error,omitempty"`
}

func (d *daemonServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	for {
		var req request
		if err := decoder.Decode(&req); err != nil {
			return
		}

		var resp response

		switch req.Type {
		case "suggest":
			suggestions, err := d.generateSuggestions(req.Input, req.Context)
			if err != nil {
				resp.Error = err.Error()
			} else {
				resp.Suggestions = suggestions
			}

		case "history":
			recent, err := d.histMgr.GetRecent(10)
			if err != nil {
				resp.Error = err.Error()
			} else {
				resp.Suggestions = recent
			}

		default:
			resp.Error = fmt.Sprintf("unknown request type: %s", req.Type)
		}

		if err := encoder.Encode(resp); err != nil {
			return
		}
	}
}

func (d *daemonServer) generateSuggestions(input, contextStr string) ([]string, error) {
	if strings.TrimSpace(input) == "" {
		return []string{}, nil
	}

	// Build prompt
	prompt := d.buildSuggestionPrompt(input, contextStr)

	// Generate suggestion
	ctx, cancel := context.WithTimeout(d.ctx, 5*time.Second)
	defer cancel()

	suggestion, err := d.client.SuggestCommand(ctx, prompt, d.config.Model)
	if err != nil {
		return nil, err
	}

	// Parse suggestions
	suggestions := parseSuggestions(suggestion)
	if len(suggestions) == 0 && strings.TrimSpace(suggestion) != "" {
		suggestions = []string{strings.TrimSpace(suggestion)}
	}

	return suggestions, nil
}

func (d *daemonServer) buildSuggestionPrompt(input, contextStr string) string {
	var prompt strings.Builder

	prompt.WriteString("You are a helpful terminal assistant. Suggest the best next command or completion.\n\n")
	
	if contextStr != "" {
		prompt.WriteString("Context:\n")
		prompt.WriteString(contextStr)
		prompt.WriteString("\n\n")
	}

	// Add recent history
	recent, err := d.histMgr.GetRecent(5)
	if err == nil && len(recent) > 0 {
		prompt.WriteString("Recent commands:\n")
		for _, cmd := range recent {
			prompt.WriteString(fmt.Sprintf("  %s\n", cmd))
		}
		prompt.WriteString("\n")
	}

	prompt.WriteString("User input: ")
	prompt.WriteString(input)
	prompt.WriteString("\n\n")
	prompt.WriteString("Provide 1-3 concise command suggestions (max 50 chars each, comma-separated).")

	return prompt.String()
}

