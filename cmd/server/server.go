package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"gorm.io/gorm"

	"dfforge/cmd/config"
	"dfforge/cmd/interceptor"
	"dfforge/gen/api/attribute"
	"dfforge/gen/api/auth"
	"dfforge/gen/api/card"
	"dfforge/gen/api/category"
	"dfforge/gen/api/comment"
	"dfforge/gen/api/complited"
	"dfforge/gen/api/tag"
	"dfforge/gen/api/user"
	authpkg "dfforge/pkg/auth"
	"dfforge/pkg/repository"
	"dfforge/pkg/service"
	"dfforge/pkg/storage"
)

type Server struct {
	grpc            *grpc.Server
	httpSr          *http.Server
	health          *health.Server
	db              *gorm.DB
	addr            string
	httpAddr        string
	log             *slog.Logger
	shutdownTimeout time.Duration
}

func New(cfg config.Config, log *slog.Logger) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}

	db, err := repository.OpenWithConfig(repository.DBConfigFromEnv())
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := repository.Migrate(db); err != nil {
		_ = repository.Close(db)
		return nil, fmt.Errorf("migrate db: %w", err)
	}

	st, err := storage.NewLocalStorage(cfg.StorageDir, cfg.StorageBaseURL)
	if err != nil {
		_ = repository.Close(db)
		return nil, fmt.Errorf("init storage: %w", err)
	}

	jwtMgr, err := authpkg.NewJWTManager([]byte(cfg.JWTSecret), cfg.AccessTokenTTL)
	if err != nil {
		_ = repository.Close(db)
		return nil, fmt.Errorf("init jwt: %w", err)
	}

	healthSr := health.NewServer()

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(log),
			interceptor.RequestID(),
			interceptor.Logging(log),
			interceptor.Metrics(func(method, code string, d time.Duration) {
				log.Debug("metrics", "method", method, "code", code, "duration", d)
			}),
			authpkg.UnaryAuthInterceptor(jwtMgr, log),
		),
		grpc.ChainStreamInterceptor(
			authpkg.StreamAuthInterceptor(jwtMgr, log),
		),
	)

	authRepo, err := repository.NewAuthRepository(db)
	if err != nil {
		_ = repository.Close(db)
		return nil, fmt.Errorf("init auth repo: %w", err)
	}
	userRepo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	cardRepo := repository.NewCardRepository(db, st)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	attributeRepo := repository.NewAttributeRepository(db)
	commentRepo := repository.NewCommentRepository(db, st)
	complitedRepo := repository.NewComplitedRepository(db)

	authSr := service.NewAuthServer(authRepo, userRepo, refreshRepo, jwtMgr)
	userSr := service.NewUserServer(userRepo)
	cardSr := service.NewCardServer(cardRepo)
	tagSr := service.NewTagServer(tagRepo)
	categorySr := service.NewCategoryServer(categoryRepo)
	attributeSr := service.NewAttributeServer(attributeRepo)
	commentSr := service.NewCommentServer(commentRepo)
	complitedSr := service.NewComplitedServer(complitedRepo)

	auth.RegisterAuthServiceServer(s, authSr)
	user.RegisterUserServiceServer(s, userSr)
	card.RegisterCardServiceServer(s, cardSr)
	tag.RegisterTagServiceServer(s, tagSr)
	category.RegisterCategoryServiceServer(s, categorySr)
	attribute.RegisterAttributeServiceServer(s, attributeSr)
	comment.RegisterCommentServiceServer(s, commentSr)
	complited.RegisterComplitedServiceServer(s, complitedSr)
	healthpb.RegisterHealthServer(s, healthSr)

	healthSr.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	httpSr := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           uploadsHandler(cfg.StorageDir),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return &Server{
		grpc:            s,
		httpSr:          httpSr,
		health:          healthSr,
		db:              db,
		addr:            cfg.Addr,
		httpAddr:        cfg.HTTPAddr,
		log:             log,
		shutdownTimeout: cfg.ShutdownTimeout,
	}, nil
}

func (s *Server) Start(ctx context.Context) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen grpc %q: %w", s.addr, err)
	}

	httpLis, err := net.Listen("tcp", s.httpAddr)
	if err != nil {
		_ = lis.Close()
		return fmt.Errorf("listen http %q: %w", s.httpAddr, err)
	}

	s.log.Info("grpc server listening", "addr", lis.Addr().String())
	s.log.Info("http server listening", "addr", httpLis.Addr().String())

	errCh := make(chan error, 2)

	go func() {
		if err := s.grpc.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
	}()

	go func() {
		if err := s.httpSr.Serve(httpLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http serve: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		return s.shutdown()
	case err := <-errCh:
		_ = s.shutdown()
		return err
	}
}

func (s *Server) shutdown() error {
	s.log.Info("shutting down servers")

	if s.health != nil {
		s.health.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		s.grpc.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
		s.log.Info("grpc server stopped gracefully")
	case <-shutdownCtx.Done():
		s.log.Warn("grpc graceful shutdown timed out, forcing stop")
		s.grpc.Stop()
	}

	if err := s.httpSr.Shutdown(shutdownCtx); err != nil {
		s.log.Warn("http shutdown", "err", err)
		_ = s.httpSr.Close()
	} else {
		s.log.Info("http server stopped gracefully")
	}

	if err := s.Close(); err != nil {
		s.log.Warn("close db", "err", err)
	}
	return nil
}

func (s *Server) Close() error {
	if s.db == nil {
		return nil
	}
	return repository.Close(s.db)
}

func uploadsHandler(dir string) http.Handler {
	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir(dir))

	mux.Handle("/uploads/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/uploads/")
		if path == "" || strings.Contains(path, "..") || strings.ContainsAny(path, `\`) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/" + path
		fileServer.ServeHTTP(w, r2)
	}))

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return mux
}
