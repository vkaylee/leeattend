package main

import (
	"context"

	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/vkaylee/leeattend/apiserver/internal/api"
	"github.com/vkaylee/leeattend/apiserver/internal/app"
	"github.com/vkaylee/leeattend/apiserver/internal/config"
	dbpool "github.com/vkaylee/leeattend/apiserver/internal/db/pool"
	"github.com/vkaylee/leeattend/apiserver/internal/domain/identity"
	"github.com/vkaylee/leeattend/apiserver/internal/infra/crypto"
	"github.com/vkaylee/leeattend/apiserver/internal/license"
	"github.com/vkaylee/leeattend/apiserver/internal/observability"
	"github.com/vkaylee/leeattend/apiserver/internal/repository"
	"github.com/vkaylee/leeattend/apiserver/internal/service"
	standalonebootstrap "github.com/vkaylee/leeattend/apiserver/internal/standalone"
)

// Version is the current apiserver Go component version.
const Version = "0.1.0"

func runHealthcheck(rawURL string) error {
	target, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if target.Scheme != "http" && target.Scheme != "https" {
		return fmt.Errorf("unsupported healthcheck scheme %q", target.Scheme)
	}
	client := http.Client{Timeout: 3 * time.Second}
	response, err := client.Get(target.String())
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("unexpected status %s", response.Status)
	}
	return nil
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--healthcheck" {
		if err := runHealthcheck(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "healthcheck failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "CONFIGURATION FAILED: %v\n", err)
		os.Exit(1)
	}
	logger := observability.NewLogger(os.Stderr, slog.LevelInfo)
	logger.Info("Starting LeeAttend Go API Server", "version", Version, "env", cfg.AppEnv)

	if cfg.IsDevelopment() {
		logger.Info("Development license verification skipped")
	} else {
		key, keyErr := base64.RawURLEncoding.DecodeString(cfg.LicensePublicKey)
		if keyErr != nil {
			fmt.Fprintf(os.Stderr, "CONFIGURATION FAILED: invalid LICENSE_PUBLIC_KEY\n")
			os.Exit(1)
		}
		verifier, verifierErr := license.NewVerifier(ed25519.PublicKey(key), license.Product)
		if verifierErr != nil {
			fmt.Fprintf(os.Stderr, "CONFIGURATION FAILED: invalid standalone license verifier\n")
			os.Exit(1)
		}
		status, verifyErr := verifier.VerifyFile(cfg.LicensePath)
		if verifyErr != nil || !status.Valid {
			fmt.Fprintf(os.Stderr, "CONFIGURATION FAILED: standalone license verification failed\n")
			os.Exit(1)
		}
		logger.Info("Standalone license verified", "edition", status.Edition, "entitlements", len(status.Entitlements))
	}

	dbCfg := dbpool.DefaultConfig()
	dbCfg.PrimaryURL = string(cfg.DBPrimaryURL)
	dbCfg.PoolerTxURL = string(cfg.DBPoolerTxURL)
	dbCfg.PoolerSessURL = string(cfg.DBPoolerSessURL)
	dbCfg.ReaderURL = string(cfg.DBReaderURL)
	if cfg.DBAPIMaxConn > 0 {
		dbCfg.APIMaxConn = int32(cfg.DBAPIMaxConn)
	}

	poolMgr := dbpool.NewManager(dbCfg, nil)
	defer poolMgr.Close()
	var authRepo repository.AuthRepository

	if err := poolMgr.InitSystemPools(context.Background()); err != nil {
		logger.Warn("database connection deferred or offline", "error", err)
	} else if sysPool, err := poolMgr.SystemPool(); err == nil {
		authRepo = repository.AuthRepository{DB: sysPool}
		if err := standalonebootstrap.Bootstrap(context.Background(), sysPool, cfg.OrganizationName, cfg.StandaloneAdminEmail, cfg.StandaloneAdminPassword.Expose()); err != nil {
			fmt.Fprintf(os.Stderr, "CONFIGURATION FAILED: standalone bootstrap failed: %v\n", err)
			os.Exit(1)
		}

	}

	securityState, err := repository.NewSecurityState(authRepo.DB, cfg.IdentityLookupHMACSecret.Expose())
	if err != nil {
		logger.Error("security state initialization failed")
		os.Exit(1)
	}
	authService := service.AuthService{
		Repository: authRepo,
		Limiter:    securityState,
		JWTSecret:  cfg.JWTSecret.Expose(),
	}
	authHandler := &api.AuthHandler{
		Service:      authService,
		CookieDomain: cfg.CookieDomain,
	}

	db := func() repository.DBTX {
		pool, err := poolMgr.SystemPool()
		if err != nil {
			return nil
		}
		return pool
	}()
	handler := buildRouter(cfg, db, securityState, authHandler, logger)

	addr := net.JoinHostPort(cfg.AppHost, strconv.Itoa(cfg.AppPort))
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	officeWorker, workerErr := service.NewScheduleOfficeWorkerWithLogger(
		repository.ScheduleOfficeOutboxStore{DB: db},
		repository.ScheduleOfficeProducer{
			DB:     db,
			Source: repository.ApprovedScheduleOfficePolicySource{},
			Logger: logger,
		},
		repository.ScheduleOfficePublisher{Publisher: repository.ScheduleRepository{DB: db}},
		repository.MonitorRepository{DB: db, SystemDB: db},
		logger,
	)
	if workerErr != nil {
		logger.Warn("schedule office worker disabled", "error", workerErr)
	}
	identityHasher, identityErr := identity.NewHasher(cfg.IdentityLookupHMACSecret.Expose())
	cryptoService, cryptoErr := crypto.FromJSON(cfg.EncryptionKeysJSON.Expose())
	if identityErr != nil || cryptoErr != nil {
		logger.Error("import security configuration invalid")
		os.Exit(1)
	}
	importWorker := repository.NewEmployeeImportWorker(
		repository.EmployeeImportRepository{DB: db}, identityHasher, cryptoService,
		cfg.ImportChunkSize, repository.MonitorRepository{DB: db, SystemDB: db},
	)
	importWorker.StorageDir = cfg.StorageDir
	var hooks []func(context.Context) error
	if officeWorker != nil {
		hooks = append(hooks, officeWorker.Shutdown)
	}
	hooks = append(hooks, importWorker.Shutdown)
	application := app.New(server, hooks...)
	ctx, cancel := app.NotifySignals(context.Background())
	defer cancel()
	if officeWorker != nil {
		officeWorker.Start(ctx)
	}
	importWorker.Start(ctx)

	if err := application.Run(ctx); err != nil {
		logger.Error("server fatal", "error", err)
		os.Exit(1)
	}
}
