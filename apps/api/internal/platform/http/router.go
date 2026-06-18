package http

import (
	"fmt"
	stdhttp "net/http"
	"time"

	"github.com/moodora/moodora/apps/api/internal/modules/checkin"
	"github.com/moodora/moodora/apps/api/internal/modules/lifestyle"
	"github.com/moodora/moodora/apps/api/internal/modules/moon"
	"github.com/moodora/moodora/apps/api/internal/modules/tarot"
	"github.com/moodora/moodora/apps/api/internal/modules/wallet"
	"github.com/moodora/moodora/apps/api/internal/platform/openapi"
)

func NewRouter(deps Dependencies) stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler(deps))
	mux.HandleFunc("GET /api/v1/version", versionHandler(deps))
	openapi.Register(mux)

	tarotRepo := tarot.NewRepository(deps.DB)
	tarotHandler := tarot.NewHandler(tarot.NewService(tarotRepo))
	tarotHandler.Register(mux)

	walletService := wallet.NewService(deps.DB)
	resolveDevUser := func(r *stdhttp.Request) (string, error) {
		if deps.Config.DevUserID == "" {
			return "", fmt.Errorf("DEV_USER_ID must be configured for development wallet endpoints")
		}
		return deps.Config.DevUserID, nil
	}
	wallet.NewHandler(walletService, resolveDevUser).Register(mux)
	checkin.NewHandler(checkin.NewService(deps.DB, walletService, deps.Config.AppTimezone), resolveDevUser).Register(mux)

	lifestyleService := lifestyle.NewService(lifestyle.NewRepository(deps.DB), deps.Config.AppTimezone)
	lifestyle.NewHandler(lifestyleService, func(r *stdhttp.Request) string {
		return deps.Config.DevUserID
	}).Register(mux)

	moonService := moon.NewService(moon.NewRepository(deps.DB), deps.Config.AppTimezone)
	moonService.ConfigureByDate(
		deps.Config.Moon.Provider,
		moon.AstronomyAPIProvider{
			HTTPClient: &stdhttp.Client{Timeout: time.Duration(deps.Config.AstronomyAPI.TimeoutSeconds) * time.Second},
			AppID:      deps.Config.AstronomyAPI.AppID,
			AppSecret:  deps.Config.AstronomyAPI.AppSecret,
			BaseURL:    deps.Config.AstronomyAPI.BaseURL,
		},
		moon.NASASVSProvider{
			HTTPClient: &stdhttp.Client{Timeout: time.Duration(deps.Config.NASASVS.TimeoutSeconds) * time.Second},
			BaseURL:    deps.Config.NASASVS.BaseURL,
		},
		moon.RedisByDateCache{Client: deps.Redis},
		time.Duration(deps.Config.Moon.CacheTTLSeconds)*time.Second,
	)
	moon.NewHandler(moonService, func(r *stdhttp.Request) string {
		return deps.Config.DevUserID
	}).Register(mux)

	return requestLogger(deps.Logger, corsMiddleware(deps.Config, mux))
}
