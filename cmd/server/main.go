package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/config"
	"github.com/ptrvsrg/litellm-memory-mcp/internal/litellm"
	mcpserver "github.com/ptrvsrg/litellm-memory-mcp/internal/mcp"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.New(os.Stderr, "litellm-memory-mcp: ", log.LstdFlags).Fatal(err)
	}

	logger := log.New(os.Stderr, "litellm-memory-mcp: ", log.LstdFlags)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "litellm-memory-mcp", Version: "1.0.0"}, nil)

	service := mcpserver.NewService(litellm.NewClient(cfg), cfg.MemoryNamespace)
	service.Register(server)

	if cfg.MCPTransport == "stdio" {
		if err := runStdio(ctx, server, logger); err != nil {
			logger.Fatal(err)
		}

		return
	}

	if err := runHTTP(ctx, cfg, server, logger); err != nil {
		logger.Fatal(err)
	}
}

func runStdio(ctx context.Context, server *sdkmcp.Server, logger *log.Logger) error {
	logger.Printf("starting stdio transport")

	err := server.Run(ctx, &sdkmcp.StdioTransport{})
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	return nil
}

func runHTTP(ctx context.Context, cfg config.Config, server *sdkmcp.Server, logger *log.Logger) error {
	handler := sdkmcp.NewStreamableHTTPHandler(func(*http.Request) *sdkmcp.Server { return server }, &sdkmcp.StreamableHTTPOptions{})

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.MCPPort),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.HTTPTimeout)
		defer cancel()

		_ = httpServer.Shutdown(shutdownCtx)
	}()

	logger.Printf("starting streamable HTTP transport on %s", httpServer.Addr)

	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
