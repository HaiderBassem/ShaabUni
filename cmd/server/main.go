// Package main is the entry point for the ShaabUni HTTP server.
//
// It performs dependency injection, sets up routing, and manages
// graceful shutdown. This is the ONLY place where concrete
// implementations are wired together.
//
// Dependency graph:
//
//	main
//	 ├── postgres.NewPool()             → *pgxpool.Pool
//	 ├── postgres.NewUnitOfWork()       → domain.UnitOfWork
//	 ├── service.NewEnrollmentService() → *EnrollmentService
//	 ├── service.NewAcademicService()   → *AcademicService
//	 ├── service.NewFinancialService()  → *FinancialService
//	 ├── service.NewIdentityService()   → *IdentityService
//	 ├── handler.NewEnrollmentHandler() → HTTP handlers
//	 ├── handler.NewStudentHandler()    → HTTP handlers
//	 ├── handler.NewAcademicHandler()   → HTTP handlers
//	 ├── handler.NewFinancialHandler()  → HTTP handlers
//	 └── handler.NewIdentityHandler()   → HTTP handlers
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	authmw "github.com/haiderbassem/shaabuni/internal/api/middleware"
	"github.com/haiderbassem/shaabuni/internal/handler"
	"github.com/haiderbassem/shaabuni/internal/infrastructure/postgres"
	"github.com/haiderbassem/shaabuni/internal/service"
)

func main() {
	// =========================================================================
	// 1. Logger Setup
	// =========================================================================
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("starting ShaabUni server")

	// =========================================================================
	// 2. Configuration (from environment variables)
	// =========================================================================
	cfg := loadConfig()

	// =========================================================================
	// 3. Database Connection Pool
	// =========================================================================
	ctx := context.Background()

	pool, err := postgres.NewPool(ctx, postgres.Config{
		DSN:             cfg.DatabaseDSN,
		MaxConns:        10,
		MinConns:        2,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
	})
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("database connection established")

	// =========================================================================
	// 4. Dependency Injection Wire-up
	// =========================================================================

	// Infrastructure → Domain interface.
	uow := postgres.NewUnitOfWork(pool)

	// Service layer (depends on domain interfaces only).
	enrollmentSvc := service.NewEnrollmentService(uow)
	academicSvc := service.NewAcademicService(uow)
	financialSvc := service.NewFinancialService(uow)
	identitySvc := service.NewIdentityService(uow, cfg.JWTSecret, cfg.JWTTTL)

	// HTTP handlers (depend on service layer only).
	enrollmentHandler := handler.NewEnrollmentHandler(enrollmentSvc)
	studentHandler := handler.NewStudentHandler(enrollmentSvc)
	academicHandler := handler.NewAcademicHandler(academicSvc)
	financialHandler := handler.NewFinancialHandler(financialSvc)
	identityHandler := handler.NewIdentityHandler(identitySvc)
	referenceHandler := handler.NewReferenceHandler(pool)

	// =========================================================================
	// 5. Router Setup
	// =========================================================================
	r := chi.NewRouter()

	// --- Global Middleware ---
	r.Use(middleware.RequestID)                 // Inject X-Request-Id header.
	r.Use(middleware.RealIP)                    // Extract real client IP.
	r.Use(middleware.Logger)                    // Log every request.
	r.Use(middleware.Recoverer)                 // Recover from panics → 500.
	r.Use(middleware.Timeout(30 * time.Second)) // Request timeout.
	r.Use(middleware.Heartbeat("/health"))      // GET /health → 200 OK.
	r.Use(corsMiddleware)                       // Handle CORS + preflight for frontend.

	// --- API v1 Routes ---
	r.Route("/api/v1", func(r chi.Router) {

		// =================================================================
		// Public routes (no auth required)
		// =================================================================
		r.Post("/login", identityHandler.Login) // POST /api/v1/login

		// =================================================================
		// Protected routes (require authentication)
		// =================================================================
		r.Group(func(r chi.Router) {
			r.Use(authmw.NewRequireAuth(cfg.JWTSecret))

			// ----- Students (any authenticated user) -----
			r.Route("/students", func(r chi.Router) {
				r.Get("/", studentHandler.List)                  // GET  /api/v1/students
				r.Get("/{id}", studentHandler.Get)               // GET  /api/v1/students/{id}
				r.Get("/{id}/dashboard", studentHandler.Dashboard) // GET  /api/v1/students/{id}/dashboard

				// Student updates require elevated roles.
				r.With(authmw.RequireRole("super_admin", "registrar")).
					Patch("/{id}", studentHandler.Update) // PATCH /api/v1/students/{id}
			})

			// ----- Enrollment (accountant or super_admin) -----
			r.With(authmw.RequireRole("super_admin", "accountant")).
				Post("/enroll", enrollmentHandler.Enroll) // POST /api/v1/enroll

			// ----- Reference lookups (read-only) -----
			r.Get("/departments", referenceHandler.ListDepartments) // GET /api/v1/departments
			r.Get("/batches", referenceHandler.ListBatches)          // GET /api/v1/batches

			r.With(authmw.RequireRole("super_admin", "accountant")).
				Get("/discounts", referenceHandler.ListDiscounts) // GET /api/v1/discounts

			r.With(authmw.RequireRole("super_admin", "accountant")).
				Get("/tuitions/preview", referenceHandler.TuitionPreview) // GET /api/v1/tuitions/preview

			// ----- Academic (professor or super_admin) -----
			r.Route("/subjects", func(r chi.Router) {
				r.With(authmw.RequireRole("super_admin", "professor")).
					Get("/", academicHandler.ListSubjects) // GET /api/v1/subjects
				r.With(authmw.RequireRole("super_admin", "professor")).
					Post("/", academicHandler.CreateSubject) // POST /api/v1/subjects
			})

			r.With(authmw.RequireRole("super_admin", "professor")).
				Post("/grades", academicHandler.SubmitGrade) // POST /api/v1/grades

			r.With(authmw.RequireRole("super_admin")).
				Post("/promote", academicHandler.PromoteStudents) // POST /api/v1/promote

			// ----- Financial (accountant or super_admin) -----
			r.With(authmw.RequireRole("super_admin", "accountant")).
				Get("/invoices", financialHandler.ListInvoices) // GET /api/v1/invoices

			r.With(authmw.RequireRole("super_admin", "accountant")).
				Post("/tuitions", financialHandler.SetupTuition) // POST /api/v1/tuitions

			r.With(authmw.RequireRole("super_admin", "accountant")).
				Post("/payments", financialHandler.ProcessPayment) // POST /api/v1/payments

			r.With(authmw.RequireRole("super_admin", "accountant")).
				Post("/discounts", financialHandler.CreateDiscount) // POST /api/v1/discounts

			// ----- Identity / HR (super_admin only) -----
			r.Route("/employees", func(r chi.Router) {
				r.With(authmw.RequireRole("super_admin")).
					Post("/hire", identityHandler.HireEmployee) // POST /api/v1/employees/hire
			})
		})
	})

	// =========================================================================
	// 6. HTTP Server with Graceful Shutdown
	// =========================================================================
	server := &http.Server{
		Addr:         cfg.ServerAddr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Channel to listen for errors from the server.
	serverErrors := make(chan error, 1)

	// Start the server in a goroutine.
	go func() {
		slog.Info("server listening", "addr", cfg.ServerAddr)
		serverErrors <- server.ListenAndServe()
	}()

	// Channel to listen for OS signals (SIGINT, SIGTERM).
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	// Block until we receive a signal or server error.
	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}

	case sig := <-shutdown:
		slog.Info("shutdown signal received", "signal", sig)

		// Give active requests up to 15 seconds to complete.
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			slog.Error("graceful shutdown failed, forcing exit", "error", err)
			_ = server.Close()
			os.Exit(1)
		}

		slog.Info("server stopped gracefully")
	}
}

// =============================================================================
// Configuration
// =============================================================================

type config struct {
	ServerAddr  string
	DatabaseDSN string
	JWTSecret   string
	JWTTTL      time.Duration
}

// loadConfig reads configuration from environment variables with defaults.
//
// Required env vars:
//
//	DATABASE_URL=postgresql://user:pass@localhost:5432/shaabuni?sslmode=disable
//
// Optional env vars:
//
//	SERVER_ADDR=:8080  (default)
func loadConfig() config {
	// Parse JWT TTL (default: 24 hours).
	jwtTTLHours := 24
	if v := getEnv("JWT_TTL_HOURS", ""); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			jwtTTLHours = parsed
		}
	}

	cfg := config{
		ServerAddr:  getEnv("SERVER_ADDR", ":8080"),
		DatabaseDSN: getEnv("DATABASE_URL", ""),
		JWTSecret:   getEnv("JWT_SECRET", "shaabuni-dev-secret-change-in-production"),
		JWTTTL:      time.Duration(jwtTTLHours) * time.Hour,
	}

	if cfg.DatabaseDSN == "" {
		fmt.Fprintln(os.Stderr, "FATAL: DATABASE_URL environment variable is required")
		fmt.Fprintln(os.Stderr, "Example: DATABASE_URL=postgresql://user:pass@localhost:5432/shaabuni?sslmode=disable")
		os.Exit(1)
	}

	slog.Info("JWT configured", "ttl", cfg.JWTTTL, "secret_len", len(cfg.JWTSecret))

	return cfg
}

// getEnv returns the value of an environment variable, or the fallback.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// corsMiddleware allows browser requests from local frontend dev servers
// and answers CORS preflight (OPTIONS) requests.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
