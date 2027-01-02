package app

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"
	"github.com/mlplabs/common-go-pkg/pkg/db/postgres"
	httpServer "github.com/mlplabs/common-go-pkg/pkg/http/server"
	"github.com/mlplabs/lynway-wms/internal/config"
	controller "github.com/mlplabs/lynway-wms/internal/controller/http"
	v1 "github.com/mlplabs/lynway-wms/internal/controller/http/v1"
	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/repository/bootstrap"
	"github.com/mlplabs/lynway-wms/internal/repository/print"
	printtemplaterepo "github.com/mlplabs/lynway-wms/internal/repository/printtemplate"
	workconfigrepo "github.com/mlplabs/lynway-wms/internal/repository/workconfig"
	"github.com/mlplabs/lynway-wms/internal/usecases/imagestore"
	printtemplateuc "github.com/mlplabs/lynway-wms/internal/usecases/printtemplate"
	"github.com/mlplabs/lynway-wms/internal/usecases/wms"
	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
	"github.com/mlplabs/lynway-wms/internal/webui"
)

const applicationName = "lynway-wms"

// Run запускает сервис.
func Run(cfg *config.Config) {
	ctx := context.Background()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg.Edition = getEdition()

	if err := cfg.EnsureJwtSecret(); err != nil {
		log.Printf("failed to initialize jwt secret: %s", err)
		return
	}

	pgConfig := postgres.Config{
		PoolMax:  cfg.PgDb.PoolMax,
		Host:     cfg.PgDb.Host,
		Port:     cfg.PgDb.Port,
		User:     cfg.PgDb.User,
		Password: cfg.PgDb.Password,
		DB:       cfg.PgDb.DB,
	}

	pgConnection, err := postgres.Connect(&pgConfig)
	if err != nil {
		log.Printf("failed to connect to Postgres DB: %s", err)
		return
	}
	defer pgConnection.Close()

	err = bootstrap.RunMigrations(pgConnection)
	if err != nil {
		log.Printf("failed to run migrations: %s", err)
		return
	}

	err = bootstrap.SeedDefaults(ctx, pgConnection, cfg.DefaultLang)
	if err != nil {
		log.Printf("failed to seed defaults: %s", err)
		return
	}

	imageStore, err := imagestore.NewFromConfig(ctx, cfg)
	if err != nil {
		log.Printf("failed to initialize imge store: %s", err)

		return
	}

	printRepo := print.NewPrintRepository(pgConnection)
	workConfigStore := workconfigrepo.NewStore(pgConnection)
	workConfigService := workconfig.NewService(workConfigStore)
	workConfigCommon := workconfig.NewCommon(workConfigStore)
	printTemplateService := printtemplateuc.NewService(printtemplaterepo.NewStore(pgConnection))
	templateCatalog := printtemplateuc.NewCatalog(printTemplateService)
	var opts []wms.ServiceOption
	opts = append(opts, wms.WithPrintSetupService(
		wms.NewPrintSetupService(workConfigService, workConfigCommon, templateCatalog, printRepo),
	))

	service := wms.NewService(
		cfg,
		repository.NewWhsRepository(pgConnection),
		printRepo,
		imageStore,
		opts...,
	)

	router := controller.NewRouter()
	apiRouter := chi.NewRouter()

	v1.NewServiceHandler(apiRouter, cfg, service, service, printTemplateService)
	registerEeRoutes(apiRouter, cfg, service)

	router.Mount("/api", apiRouter)
	router.Handle("/*", webui.Handler())

	server := httpServer.NewServer(&router, httpServer.Port(cfg.HTTP.Port))

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, syscall.SIGTERM)

	log.Println("app.Run: service successful started")

	select {
	case s := <-interrupt:
		log.Printf("app.Run: terminated, signal: %s", s.String())
	case err = <-server.Notify():
		log.Printf("app.Run: httpServer.Notify: %s", err)
		return
	}

	err = server.Shutdown()
	if err != nil {
		log.Printf("app.Run: httpServer.Shutdown: %s", err)
		return
	}
}
