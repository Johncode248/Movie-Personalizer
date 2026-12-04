package transport

import (
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"

	"github.com/Johncode248/Movie-Personalizer/web"

	accountsgt "github.com/Johncode248/Movie-Personalizer/project/service/transport/accounts"
	authorizationgt "github.com/Johncode248/Movie-Personalizer/project/service/transport/authorization"
	cataloggt "github.com/Johncode248/Movie-Personalizer/project/service/transport/catalog"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
	eventsgt "github.com/Johncode248/Movie-Personalizer/project/service/transport/events"
	favoritesgt "github.com/Johncode248/Movie-Personalizer/project/service/transport/favorites"
	feedgt "github.com/Johncode248/Movie-Personalizer/project/service/transport/feed"
	healthgt "github.com/Johncode248/Movie-Personalizer/project/service/transport/health"
	mediagt "github.com/Johncode248/Movie-Personalizer/project/service/transport/media"
	profilegt "github.com/Johncode248/Movie-Personalizer/project/service/transport/profile"
)

const (
	contentSecurityPolicy = "default-src 'self'; img-src 'self' https://image.tmdb.org data:; style-src 'self' %s; script-src 'self' %s; frame-ancestors 'none'"
	authRatePerSecond     = 5
	authBurst             = 10
	bodyLimit             = "64K"
)

type Deps struct {
	Log           *slog.Logger
	Authenticator credentials.Authenticator
	Authorization authorizationgt.Service
	Accounts      accountsgt.Service
	Feed          feedgt.Service
	Media         mediagt.Service
	Favorites     favoritesgt.Service
	Events        eventsgt.Service
	Catalog       cataloggt.Service
	Profile       profilegt.Service
	Readiness     []healthgt.Check
	Static        fs.FS
}

func NewServer(d Deps) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Validator = NewValidator()
	e.HTTPErrorHandler = newErrorHandler(d.Log)

	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	e.Use(requestLogger(d.Log))
	e.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		XSSProtection:         "0",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		ContentSecurityPolicy: policy(d),
		ReferrerPolicy:        "no-referrer",
	}))
	e.Use(middleware.BodyLimit(bodyLimit))

	registerHealth(e, d)
	registerAPI(e, d)
	registerStatic(e, d)
	return e
}

func registerHealth(e *echo.Echo, d Deps) {
	h := healthgt.New(d.Log, d.Readiness)
	e.GET("/healthz", h.Live)
	e.GET("/readyz", h.Ready)
}

func registerAPI(e *echo.Echo, d Deps) {
	api := e.Group("/api/v1")

	authHandler := authorizationgt.New(d.Authorization)
	authGroup := api.Group("/auth", authRateLimiter())
	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/refresh", authHandler.Refresh)
	authGroup.POST("/logout", authHandler.Logout)

	protected := api.Group("", credentials.RequireAuth(d.Authenticator))
	accountsHandler := accountsgt.New(d.Accounts)
	protected.GET("/me", accountsHandler.Get)
	protected.DELETE("/me", accountsHandler.Delete, authRateLimiter())

	profileHandler := profilegt.New(d.Profile)
	protected.GET("/me/taste", profileHandler.Taste)

	protected.GET("/catalog", cataloggt.New(d.Catalog).List)

	feedHandler := feedgt.New(d.Feed)
	protected.GET("/feed", feedHandler.Feed)
	protected.GET("/trending", feedHandler.Trending)
	protected.GET("/media/:type/:id/similar", feedHandler.Similar)

	mediaHandler := mediagt.New(d.Media)
	protected.GET("/search", mediaHandler.Search)
	protected.GET("/media/:type/:id", mediaHandler.Details)

	favoritesHandler := favoritesgt.New(d.Favorites)
	protected.GET("/favorites", favoritesHandler.List)
	protected.GET("/favorites/ids", favoritesHandler.Ids)
	protected.PUT("/favorites/:type/:id", favoritesHandler.Create)
	protected.DELETE("/favorites/:type/:id", favoritesHandler.Delete)

	protected.POST("/events", eventsgt.New(d.Events).Create)
}

func registerStatic(e *echo.Echo, d Deps) {
	if d.Static == nil {
		return
	}
	e.GET("/", func(c echo.Context) error {
		return c.Redirect(http.StatusFound, "/feed.html")
	})
	e.StaticFS("/", d.Static)
}

func authRateLimiter() echo.MiddlewareFunc {
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
			Rate:      rate.Limit(authRatePerSecond),
			Burst:     authBurst,
			ExpiresIn: 3 * time.Minute,
		}),
		IdentifierExtractor: func(c echo.Context) (string, error) { return c.RealIP(), nil },
		DenyHandler: func(c echo.Context, _ string, _ error) error {
			return echo.NewHTTPError(http.StatusTooManyRequests, "too many requests")
		},
	})
}

func policy(d Deps) string {
	var scripts, styles string
	if d.Static != nil {
		var err error
		if scripts, styles, err = web.Hashes(d.Static); err != nil {
			d.Log.Error("hash inline assets failed", slog.Any("error", err))
		}
	}
	return fmt.Sprintf(contentSecurityPolicy, styles, scripts)
}
