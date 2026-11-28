package web

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"perfumelog/internal/auth"
	"perfumelog/internal/photo"
	"perfumelog/internal/source/fragella"
	"perfumelog/internal/source/scento"
	"perfumelog/internal/store"
	"perfumelog/ui/assets"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

type Server struct {
	config          Config
	store           *store.Store
	auth            *auth.Service
	lockout         *loginLockout
	photoLimit      *httprate.RateLimiter
	perfumes        *store.PerfumeStore
	combos          *store.ComboStore
	settings        *store.SettingsStore
	photos          *photo.Store
	lookup          *lookup
	fragellaOptions fragella.Options
	settingsMu      sync.Mutex
}

// OpenAuth richtet Datenordner und Datenbank ein und baut den Auth-Dienst.
// Wird von New und von `perfumelog set-password` benutzt.
func OpenAuth(dataDir string) (*auth.Service, *store.Store, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, nil, fmt.Errorf("data dir: %w", err)
	}

	database, err := store.Open(filepath.Join(dataDir, "perfumelog.db"))
	if err != nil {
		return nil, nil, err
	}

	service := auth.NewService(
		auth.NewSQLiteUserStore(database.DB()),
		auth.NewSQLiteSessionStore(database.DB()),
		auth.NewHasher(),
	)
	return service, database, nil
}

// New richtet Datenordner, Datenbank und Auth-Dienst ein.
func New(cfg Config) (*Server, error) {
	service, database, err := OpenAuth(cfg.DataDir)
	if err != nil {
		return nil, err
	}

	photosDir := filepath.Join(cfg.DataDir, "photos")
	if err := os.MkdirAll(photosDir, 0o700); err != nil {
		return nil, fmt.Errorf("photos dir: %w", err)
	}

	perfumesStore := store.NewPerfumeStore(database.DB())
	combosStore := store.NewComboStore(database.DB(), perfumesStore)

	server := &Server{
		config:     cfg,
		store:      database,
		auth:       service,
		lockout:    newLoginLockout(),
		photoLimit: newPhotoUploadLimiter(),
		perfumes:   perfumesStore,
		combos:     combosStore,
		settings:   store.NewSettingsStore(database.DB()),
		photos:     photo.NewStore(photosDir),
		lookup:     newLookup(fragellaClient(cfg.FragellaAPIKey), scento.New(scento.BaseURL)),
	}
	if err := server.loadFragellaClients(); err != nil {
		_ = database.Close()
		return nil, err
	}
	return server, nil
}

func fragellaClient(apiKey string) *fragella.Client {
	if apiKey == "" {
		return nil
	}
	return fragella.New(apiKey, fragella.Options{})
}

func (s *Server) newFragellaClient(apiKey string) *fragella.Client {
	if apiKey == "" {
		return nil
	}
	return fragella.New(apiKey, s.fragellaOptions)
}

func (s *Server) Close() error { return s.store.Close() }

func (s *Server) Auth() *auth.Service { return s.auth }

func (s *Server) routes() http.Handler {
	r := chi.NewRouter()

	r.Use(logRequests(slog.Default()))
	r.Use(securityHeaders)
	r.Use(middleware.Compress(5))
	r.Use(func(next http.Handler) http.Handler { return hostCheck(s.config.AllowedHosts, next) })
	r.Use(crossOriginProtection)
	r.Use(postLimit)
	r.Use(pageViewLimit)
	r.NotFound(notFound)

	r.Get("/login", s.loginForm)
	r.Post("/login", s.loginSubmit)
	r.Get("/register", s.registerForm)
	r.With(registerLimit).Post("/register", s.registerSubmit)
	r.Post("/logout", s.logout)

	r.Get("/health", s.health)
	r.Handle("/assets/*", http.StripPrefix("/assets", assetHandler()))

	r.Group(func(r chi.Router) {
		r.Use(s.authentication())
		r.Use(s.loadTheme)
		r.Get("/", s.home)
		r.Get("/collection", s.collection)
		r.Get("/purchase", s.purchasePage)
		r.With(lookupLimit()).Post("/purchase/lookup", s.purchaseLookup)
		r.Get("/purchase/search", s.purchaseResults)
		r.Get("/purchase/check", s.purchaseCheck)
		r.Get("/credits", s.credits)
		r.Get("/settings", s.settingsPage)
		r.Post("/settings/theme", s.settingsTheme)
		r.Post("/settings/fragella-key", s.settingsFragellaKey)
		r.Post("/settings/fragella-key/delete", s.settingsFragellaKeyDelete)

		r.Get("/perfumes/new", s.perfumeForm)
		r.Post("/perfumes", s.perfumeCreate)
		r.With(lookupLimit()).Post("/perfumes/lookup", s.perfumeLookup)
		r.Get("/perfumes/search", s.lookupResults)
		r.Get("/perfumes/{id}", s.perfumeDetail)
		r.Get("/perfumes/{id}/edit", s.perfumeEdit)
		r.Post("/perfumes/{id}", s.perfumeUpdate)
		r.Post("/perfumes/{id}/delete", s.perfumeDelete)
		r.Post("/perfumes/{id}/fill-level", s.perfumeFillLevel)
		r.Post("/perfumes/{id}/scales", s.perfumeScales)
		r.With(s.photoLimit.Handler).Post("/perfumes/{id}/photos", s.photoUpload)

		r.Get("/photos/{id}", s.photoServe)
		r.Post("/photos/{id}/cover", s.photoCover)
		r.Post("/photos/{id}/delete", s.photoDelete)

		r.Get("/layering", s.layeringPage)
		r.Get("/layering/new", s.comboNew)
		r.Post("/layering", s.comboCreate)
		r.Get("/layering/{id}/edit", s.comboEdit)
		r.Post("/layering/{id}", s.comboUpdate)
		r.Post("/layering/{id}/delete", s.comboDelete)
	})

	return r
}

func (s *Server) authentication() func(http.Handler) http.Handler {
	if s.config.DevNoLogin {
		return auth.SkipLogin(s.auth)
	}
	return auth.RequireAuth(s.auth, s.config.CookieSecure)
}

func (s *Server) Run() error {
	server := &http.Server{
		Addr:              s.config.ListenAddr,
		Handler:           s.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	slog.Info("PerfumeLog läuft", "addr", s.config.ListenAddr)
	if s.config.DevNoLogin {
		slog.Warn("Login ist abgeschaltet (DEV_NO_LOGIN), nur für die Entwicklung")
	}
	return server.ListenAndServe()
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DB().PingContext(r.Context()); err != nil {
		http.Error(w, "Datenbank nicht erreichbar", http.StatusServiceUnavailable)
		return
	}
	if _, err := w.Write([]byte("ok")); err != nil {
		slog.Error("health antwort schreiben", "error", err)
	}
}

// assetHandler liefert ui/assets aus. In der Entwicklung direkt von der
// Platte, im gebauten Programm aus dem eingebetteten Dateisystem.
func assetHandler() http.Handler {
	if os.Getenv("SHADCN_TEMPL_DEV") == "true" || os.Getenv("TEMPL_DEV_MODE") == "true" {
		return http.FileServer(http.Dir("./ui/assets"))
	}
	return cacheAssets(assets.Files, http.FileServer(http.FS(assets.Files)))
}
