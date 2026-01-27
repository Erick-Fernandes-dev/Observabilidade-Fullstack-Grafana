package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

var tracer trace.Tracer

// initTracer inicializa e configura o OpenTelemetry.
func initTracer() (*sdktrace.TracerProvider, error) {
	// A URL do coletor Alloy/OTEL.
	// `alloy.monitoring.svc.cluster.local:4317` é o endereço DNS interno do Kubernetes.
	otlpEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otlpEndpoint == "" {
		otlpEndpoint = "alloy.monitoring.svc.cluster.local:4317"
	}

	exporter, err := otlptracegrpc.New(context.Background(),
		otlptracegrpc.WithInsecure(), // Usando conexão insegura para o exemplo local.
		otlptracegrpc.WithEndpoint(otlpEndpoint),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP trace exporter: %w", err)
	}

	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName("go-customer-api"),
			semconv.ServiceVersion("1.0.0"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	tracer = otel.Tracer("go-customer-api")
	return tp, nil
}

// Customer representa a estrutura de um cliente.
type Customer struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var db *sql.DB

// initDB inicializa o banco de dados SQLite.
func initDB() error {
	var err error
	// O :memory: pode ser substituído por um arquivo, ex: /data/customers.db
	db, err = sql.Open("sqlite3", "/data/customers.db")
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	createTableSQL := `CREATE TABLE IF NOT EXISTS customers (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,		
		"name" TEXT,
		"email" TEXT UNIQUE
	);`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	slog.Info("Database initialized successfully")
	return nil
}

// handleCreateCustomer lida com a criação de um novo cliente.
func handleCreateCustomer(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "handleCreateCustomer")
	defer span.End()

	var c Customer
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		slog.ErrorContext(ctx, "Failed to decode request body", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	span.SetAttributes(
		attribute.String("customer.name", c.Name),
		attribute.String("customer.email", c.Email),
	)

	err := createCustomer(ctx, &c)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create customer", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
	slog.InfoContext(ctx, "Customer created successfully", "customer_id", c.ID)
}

// createCustomer insere um novo cliente no banco de dados.
func createCustomer(ctx context.Context, c *Customer) error {
	ctx, span := tracer.Start(ctx, "db.createCustomer")
	defer span.End()

	query := "INSERT INTO customers (name, email) VALUES (?, ?)"
	res, err := db.ExecContext(ctx, query, c.Name, c.Email)
	if err != nil {
		span.RecordError(err)
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		span.RecordError(err)
		return err
	}
	c.ID = id
	span.SetAttributes(attribute.Int64("db.last_insert_id", id))
	return nil
}


// main é o ponto de entrada da aplicação.
func main() {
	// Configura o logger para ser JSON.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Inicializa o OpenTelemetry.
	tp, err := initTracer()
	if err != nil {
		slog.Error("Failed to initialize OpenTelemetry tracer", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			slog.Error("Failed to shutdown OpenTelemetry tracer", "error", err)
		}
	}()

	// Inicializa o banco de dados.
	if err := initDB(); err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}

	// Cria um mux e envolve os handlers com o wrapper do OpenTelemetry.
	mux := http.NewServeMux()
	
	createCustomerHandler := otelhttp.NewHandler(http.HandlerFunc(handleCreateCustomer), "createCustomer")
	mux.Handle("POST /customers", createCustomerHandler)
	
	// Rota de Health Check
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	})


	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Rotina para graceful shutdown.
	go func() {
		slog.Info("Starting Go Customer API server on port 8080")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Server is shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server shutdown failed", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exited gracefully")
}
