package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/observability-demo/go-service/pkg/observability"
	"go.opentelemetry.io/otel/attribute"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := observability.Config{
		ServiceName:    getEnv("OTEL_SERVICE_NAME", "app-a"),
		ServiceVersion: getEnv("SERVICE_VERSION", "1.0.0"),
		OTLPEndpoint:   getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
	}

	obs, err := observability.New(ctx, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize observability: %v\n", err)
		os.Exit(1)
	}
	defer obs.Shutdown(ctx)

	app := NewApp(cfg.ServiceName, obs)

	server := &http.Server{
		Addr:    ":3000",
		Handler: observability.WrapHandler(app.Routes(), cfg.ServiceName),
	}

	go func() {
		obs.Logger().Info(ctx, "Starting server", "port", 3000, "service", cfg.ServiceName)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			obs.Logger().Fatal(ctx, "Server error", "error", err.Error())
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	obs.Logger().Info(ctx, "Shutting down server")
	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 10*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)
}

type App struct {
	serviceName string
	targetHost  string
	obs         *observability.Provider
	httpClient  *http.Client
}

func NewApp(serviceName string, obs *observability.Provider) *App {
	targetHost := getEnv("TARGET_HOST", "")
	if targetHost == "" {
		if serviceName == "app-a" {
			targetHost = "http://app-b:3000"
		} else {
			targetHost = "http://app-a:3000"
		}
	}

	return &App{
		serviceName: serviceName,
		targetHost:  targetHost,
		obs:         obs,
		httpClient:  observability.NewHTTPClient(),
	}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", a.handlePing)
	mux.HandleFunc("/call", a.handleCall)
	mux.HandleFunc("/", a.handleRoot)
	return mux
}

func (a *App) handlePing(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := a.obs.Logger()

	log.Info(ctx, "Handling ping request")
	observability.SetAttributes(ctx, attribute.String("endpoint", "/ping"))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("pong"))

	log.Info(ctx, "Ping request completed")
}

func (a *App) handleCall(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := a.obs.Logger()
	tracer := a.obs.Tracer()

	log.Info(ctx, "Handling call request", "target", a.targetHost)

	ctx, span := tracer.StartWithAttributes(ctx, "call-other-service",
		attribute.String("target.host", a.targetHost),
		attribute.String("target.endpoint", "/ping"),
	)
	defer span.End()

	req, err := http.NewRequestWithContext(ctx, "GET", a.targetHost+"/ping", nil)
	if err != nil {
		log.Error(ctx, "Failed to create request", "error", err.Error())
		observability.RecordError(ctx, err)
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	resp, err := a.httpClient.Do(req)
	if err != nil {
		log.Error(ctx, "Failed to call target service", "error", err.Error())
		observability.RecordError(ctx, err)
		http.Error(w, fmt.Sprintf("Failed to call %s: %v", a.targetHost, err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Info(ctx, "Received response from target", "status", resp.StatusCode, "body", string(body))

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Response from %s: %s", a.targetHost, string(body))
}

func (a *App) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	ctx := r.Context()
	log := a.obs.Logger()

	log.Info(ctx, "Handling root request")

	result := a.doSomething(ctx)

	log.Info(ctx, "Root request completed", "result", result)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Hello from %s! Result: %s", a.serviceName, result)
}

func (a *App) doSomething(ctx context.Context) string {
	ctx, span := a.obs.Tracer().Start(ctx, "do-something")
	defer span.End()

	a.obs.Logger().Info(ctx, "Doing something internal...")
	time.Sleep(50 * time.Millisecond)

	observability.SetAttributes(ctx, attribute.String("result", "success"))
	return "processed"
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
