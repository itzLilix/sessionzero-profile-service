package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	sq "github.com/Masterminds/squirrel"
	swaggo "github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/itzLilix/sessionzero-profile-service/internal/config"
	"github.com/itzLilix/sessionzero-profile-service/internal/handlers"
	"github.com/itzLilix/sessionzero-profile-service/internal/infrastructure"
	"github.com/itzLilix/sessionzero-profile-service/internal/middleware"
	"github.com/itzLilix/sessionzero-profile-service/internal/usecase"
	"github.com/itzLilix/sessionzero-shared/images"
	"github.com/itzLilix/sessionzero-shared/jwt"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// @title          Session Zero Profile Service
// @version        1.0
// @description    Profile, auth and user catalog API for Session Zero
// @host           localhost:3000
// @BasePath       /
// @securityDefinitions.apikey  CookieAuth
// @in             cookie
// @name           access_token
func main() {
	log.Logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}).
		With().Timestamp().Logger()

	// Optional: in containers the variables come from the environment itself.
	if err := godotenv.Load(); err != nil {
		log.Warn().Err(err).Msg(".env file not loaded, using environment variables")
	}

	cfg := config.Load()
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	app := fiber.New(fiber.Config{
		// Fiber's 4 MB default is below MaxUploadSize; the extra megabyte leaves
		// room for the multipart envelope.
		BodyLimit: int(cfg.MaxUploadSize) + 1024*1024,
	})
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowCredentials: true,
		AllowHeaders:     []string{"Content-Type"},
	}))
	app.Use(middleware.Logger(log.Logger))
	app.Use(middleware.Recover(log.Logger))

	app.Get("/uploads/*", static.New(cfg.UploadDir))
	if cfg.Env != config.ProdEnv {
   		app.Get("/swagger/*", swaggo.HandlerDefault)
	}

	conn, err := infrastructure.Connect(cfg.DatabaseURL, int32(cfg.MinPoolSize), int32(cfg.MaxPoolSize))
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	log.Info().Msg("successfully connected to database")
	defer conn.Close()

	err = infrastructure.RunMigrations(cfg.MigrateURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}
	log.Info().Msg("migrations ran successfully")

	tokenProvider := jwt.NewProvider([]byte(cfg.JWTSecret), cfg.AccessTTL)
	refreshTokens := infrastructure.NewRefreshTokenManager(cfg.RefreshTTL)
	passwordHasher := infrastructure.NewPasswordHasher()
	rbacMiddleware := middleware.NewRBACMiddleware(tokenProvider, log.Logger)
	internalOnly := middleware.InternalOnly(cfg.InternalToken)

	authRepo := infrastructure.NewAuthRepository(conn, psql)
	authService := usecase.NewAuthUsecase(authRepo, tokenProvider, refreshTokens, passwordHasher, cfg.RefreshTokenGrace)
	authHandler := handlers.NewAuthHandler(authService, log.Logger, cfg)

	imageUploader := images.NewLocalImageUploader(cfg.UploadDir, cfg.PublicBaseURL, cfg.MaxUploadSize)
	usersRepo := infrastructure.NewUsersRepository(conn, psql)
	usersService := usecase.NewUsersUsecase(usersRepo, imageUploader)
	usersHandler := handlers.NewUsersHandler(usersService, log.Logger, rbacMiddleware, internalOnly)

	catalogRepo := infrastructure.NewCatalogRepository(conn, psql)
	catalogUsecase := usecase.NewCatalogUsecase(catalogRepo)
	catalogHandler := handlers.NewCatalogHandler(catalogUsecase, log.Logger, rbacMiddleware)

	v1 := app.Group("/v1")
	authHandler.RegisterRoutes(v1)
	usersHandler.RegisterRoutes(v1)
	usersHandler.RegisterInternalRoutes(v1)
	catalogHandler.RegisterRoutes(v1)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		for {
			if n, err := authService.DeleteExpiredTokens(ctx); err != nil {
				log.Error().Err(err).Msg("deleting expired refresh tokens failed")
			} else if n > 0 {
				log.Info().Int64("count", n).Msg("deleted expired refresh tokens")
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(cfg.TokenCleanupInterval):
			}
		}
	}()

	go func() {
		if err := app.Listen(":" + cfg.ServerPort); err != nil {
			log.Fatal().Err(err).Msg("server stopped")
		}
	}()

	<-ctx.Done()

	log.Info().Msg("shutdown signal received, draining connections")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}
