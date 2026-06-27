package app

import (
	"context"
	"errors"
	"fmt"
	"imsdemo/internal/api/router"
	"imsdemo/internal/platform/config"
	"imsdemo/internal/platform/database"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type App struct {
	Db     *database.Manager
	Config *config.AppConfig
	server *http.Server
	router *gin.Engine
}

// init application
func New(cfg *config.AppConfig) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("app config is nil")
	}
	application := &App{
		Config: cfg,
	}

	dbManager, err := database.New(application.Config.Database)
	if err != nil {
		return nil, err
	}
	application.Db = dbManager

	application.initRouter()
	application.initHttpServer()

	return application, nil
}

//run application

func (app *App) Run() error {
	fmt.Println("HTTP server running on :8080")

	err := app.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil

}

// stop application
func (app *App) Close(ctx context.Context) error {
	// 1. Stop HTTP server first (stop incoming traffic)
	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := app.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("GRACEFUL SHUTDOWN: failed to shutdown HTTP server: %w", err)
	}

	// Close the shared database pool last so shutdown work can finish cleanly.
	if app.Db != nil {
		dbShutdownCtx, cancel := context.WithTimeout(ctx, app.Config.Database.ShutdownTimeout)
		defer cancel()

		if err := app.Db.Close(dbShutdownCtx); err != nil {
			return fmt.Errorf("GRACEFUL SHUTDOWN: failed to close database pool: %w", err)
		}
	}

	return nil

}

func (app *App) initRouter() {
	deps := &router.Dependencies{
		Db: app.Db,
	}
	app.router = router.SetupRouter(deps)
}

func (app *App) initHttpServer() {
	app.server = &http.Server{
		Addr:    ":8080",
		Handler: app.router,
	}

}
