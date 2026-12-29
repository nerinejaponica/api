package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nerinejaponica/api/internal/artist"
	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/config"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/health"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/landing"
	"github.com/nerinejaponica/api/internal/latest"
	"github.com/nerinejaponica/api/internal/literature"
	"github.com/nerinejaponica/api/internal/mail"
	"github.com/nerinejaponica/api/internal/middleware"
	"github.com/nerinejaponica/api/internal/post"
	"github.com/nerinejaponica/api/internal/setting"
	"github.com/nerinejaponica/api/internal/song"
	"github.com/nerinejaponica/api/internal/source"
	"github.com/nerinejaponica/api/internal/storage"
	"github.com/nerinejaponica/api/internal/tag"
	"github.com/nerinejaponica/api/internal/upload"
)

const maxConns = 4

type Server struct {
	router http.Handler
	pool   *pgxpool.Pool
}

// Option CHANGES HOW New BUILDS THE SERVER
type Option func(*options)

type options struct {
	sessions auth.SessionStore
}

// WithSessionStore REPLACES THE DATABASE IN THE SESSION CHECK, FOR TESTS WITHOUT A DATABASE
func WithSessionStore(store auth.SessionStore) Option {
	return func(o *options) { o.sessions = store }
}

func New(ctx context.Context, opts ...Option) (*Server, error) {
	// LOAD CONFIGURATION
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	// INIT DATABASE POOL
	pool, err := newPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	// INIT HANDLERS AND THEIR DEPENDENCIES
	queries := db.New(pool)
	healthHandler := health.NewHandler(pool)
	songHandler := song.NewHandler(song.NewService(queries), cfg.Storage.PublicBaseURL)
	literatureHandler := literature.NewHandler(literature.NewService(queries), cfg.Storage.PublicBaseURL)
	postHandler := post.NewHandler(post.NewService(queries), cfg.Storage.PublicBaseURL)
	artistHandler := artist.NewHandler(queries)
	sourceHandler := source.NewHandler(queries)
	tagHandler := tag.NewHandler(queries)
	settingHandler := setting.NewHandler(setting.NewService(queries))
	latestHandler := latest.NewHandler(latest.NewService(queries))
	issuer := auth.NewIssuer(cfg.JWTSecret, cfg.JWTTTL, time.Now)
	o := options{sessions: queries}
	for _, opt := range opts {
		opt(&o)
	}
	sessions := auth.NewSessions(issuer, o.sessions)
	resetService := auth.NewResetService(queries, newMailer(cfg.Mail), cfg.Mail.CMSURL, time.Now)
	authHandler := auth.NewHandler(auth.NewLoginService(queries, time.Now), resetService, sessions, cfg.CookieSecure)

	// SIGN UPLOADS ONLY WHEN R2 IS SET UP, WITHOUT A SIGNER THE ENDPOINT ANSWERS 503
	var signer upload.Signer
	if cfg.Storage.Enabled() {
		signer = storage.New(cfg.Storage)
	} else {
		// SAY SO IN THE LOG BECAUSE cover_url THEN ACCEPTS ANY URL, WHICH IS A MISTAKE IN PRODUCTION
		slog.Warn("R2 belum disetel: upload nonaktif dan cover_url menerima URL apa pun")
	}
	uploadHandler := upload.NewHandler(upload.NewService(signer, time.Now, upload.NewID))

	// INIT ROUTER AND GLOBAL MIDDLEWARE
	r := chi.NewRouter()
	r.Use(middleware.Recover, middleware.Logger, middleware.CORS(cfg.AllowedOrigins))

	// SET FALLBACK RESPONSE FOR UNKNOWN ENDPOINT AND METHOD
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgRouteNotFound, nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, http.StatusMethodNotAllowed, constant.CodeMethodNotAllowed, constant.MsgMethodNotAllowed, nil)
	})

	// SET ROUTES
	r.Get("/", landing.Handler)
	r.Route("/api", func(r chi.Router) {
		r.Get("/health", healthHandler.Get)
		r.Mount("/songs", songHandler.Routes())
		r.Mount("/literature", literatureHandler.Routes())
		r.Mount("/posts", postHandler.Routes())
		r.Mount("/artists", artistHandler.Routes())
		r.Mount("/sources", sourceHandler.Routes())
		r.Mount("/tags", tagHandler.Routes())
		r.Mount("/settings", settingHandler.Routes())
		r.Mount("/latest", latestHandler.Routes())
		r.Mount("/auth", authHandler.Routes())

		// EVERYTHING UNDER /api/admin NEEDS A LOGIN, SO A NEW ADMIN ROUTE CANNOT BE LEFT OPEN BY ACCIDENT
		r.Route("/admin", func(r chi.Router) {
			r.Use(middleware.RequireAuth(sessions))
			r.Mount("/songs", songHandler.AdminRoutes())
			r.Mount("/literature", literatureHandler.AdminRoutes())
			r.Mount("/posts", postHandler.AdminRoutes())
			r.Mount("/artists", artistHandler.AdminRoutes())
			r.Mount("/sources", sourceHandler.AdminRoutes())
			r.Mount("/tags", tagHandler.AdminRoutes())
			r.Mount("/settings", settingHandler.AdminRoutes())
			r.Mount("/uploads", uploadHandler.AdminRoutes())
		})
	})

	return &Server{router: r, pool: pool}, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) Close() {
	s.pool.Close()
}

// newMailer RETURNS nil WHEN EMAIL IS NOT SET UP, THE RESET ENDPOINT THEN ANSWERS 503
func newMailer(cfg config.Mail) auth.Mailer {
	switch cfg.Driver {
	case config.MailDriverResend:
		return mail.NewResend(mail.ResendURL, cfg.APIKey, cfg.From)
	case config.MailDriverConsole:
		// SAY SO IN THE LOG BECAUSE THE RESET LINK IS PRINTED THERE, WHICH IS A MISTAKE IN PRODUCTION
		slog.Warn("MAIL_DRIVER=console: link reset password ditulis ke log")
		return mail.Console{}
	default:
		return nil
	}
}

func newPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	// PARSE DATABASE URL INTO POOL CONFIGURATION
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		// DO NOT INCLUDE THE PARSE ERROR BECAUSE IT CAN CONTAIN THE DATABASE PASSWORD
		return nil, errors.New(constant.MsgDatabaseURLInvalid)
	}
	// LIMIT POOL SIZE
	cfg.MaxConns = maxConns
	// USE EXEC MODE BECAUSE NEON POOLED (PGBOUNCER TRANSACTION MODE) DOES NOT SUPPORT NAMED PREPARED STATEMENTS
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec

	// CREATE POOL
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf(constant.MsgPoolCreateFailed, err)
	}
	return pool, nil
}
