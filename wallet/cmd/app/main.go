// Package main is the entrypoint for the wallet HTTP service.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	// --------------------------------------------------------------------------
	// Внутренние пакеты сервиса wallet:
	// Префикс импорта "github.com/Alex808r/wallet" совпадает с именем модуля в go.mod.
	// Компилятор Go разрешает эти импорты ЛОКАЛЬНО в каталоге проекта без сетевых обращений.
	// Использование полного URL-пути — каноничный стандарт (Best Practice) экосистемы Go.
	// --------------------------------------------------------------------------
	"github.com/Alex808r/wallet/config"
	httpdelivery "github.com/Alex808r/wallet/internal/delivery/http"
	"github.com/Alex808r/wallet/internal/repository/postgres"
	"github.com/Alex808r/wallet/internal/service"
	internalsync "github.com/Alex808r/wallet/internal/sync"
)

func main() {
	if err := run(); err != nil {
		slog.Error("wallet service terminated with error", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	// --------------------------------------------------------------------------
	// 1. Загрузка конфигурации:
	// Считывает параметры из config/config.env и системных переменных окружения.
	// --------------------------------------------------------------------------
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Инициализация структурированного логгера log/slog
	var logHandler slog.Handler
	if cfg.AppEnv == "development" {
		logHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	slog.SetDefault(slog.New(logHandler))

	slog.Info("starting wallet service",
		slog.String("env", cfg.AppEnv),
		slog.String("port", cfg.AppPort),
		slog.String("db_host", cfg.DBHost),
		slog.String("db_name", cfg.DBName),
	)

	// --------------------------------------------------------------------------
	// 2. Подключение к базе данных PostgreSQL:
	// Инициализирует пул соединений pgxpool с таймаутом на случай задержек сети.
	// --------------------------------------------------------------------------
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	repo, err := postgres.NewWalletRepo(ctx, cfg)
	if err != nil {
		return err
	}
	defer repo.Close()
	slog.Info("connected to PostgreSQL")

	// --------------------------------------------------------------------------
	// 3. Автоматические миграции базы данных:
	// Проверяет наличие таблиц wallets, wallet_transactions и wallet_operation_keys.
	// --------------------------------------------------------------------------
	if err = repo.AutoMigrate(context.Background()); err != nil {
		return err
	}
	slog.Info("database schema checked and migrations applied")

	// --------------------------------------------------------------------------
	// 4. Сборка слоев приложения (Clean Architecture / Dependency Injection):
	// - KeyLocker(4096): шардированный локер на 4096 полос для защиты от 1000 RPS.
	// - WalletService: бизнес-логика изменения баланса и координации с локером.
	// - WalletHandler: HTTP-обработчики (REST API + /healthz + /readyz).
	// - Router: маршрутизация Go 1.22+ с middleware логирования и паник-рекавери.
	// --------------------------------------------------------------------------
	locker := internalsync.NewKeyLocker(4096)
	svc := service.NewWalletService(repo, locker)
	handler := httpdelivery.NewWalletHandler(svc, repo.Ping)
	router := httpdelivery.NewRouter(handler)

	// --------------------------------------------------------------------------
	// 5. Конфигурация HTTP-сервера:
	// Задаем явные таймауты чтения/заголовков/записи для защиты от Slowloris-атак.
	// --------------------------------------------------------------------------
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ServerReadTimeout,
		WriteTimeout:      cfg.ServerWriteTimeout,
		IdleTimeout:       60 * time.Second,
	}

	// --------------------------------------------------------------------------
	// 6. Асинхронный запуск HTTP-сервера:
	// Запускаем сервер в фоновой горутине, чтобы основной поток мог слушать сигналы ОС.
	// --------------------------------------------------------------------------
	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("wallet HTTP server listening", slog.String("addr", server.Addr))
		if serveErr := server.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			serverErrors <- serveErr
		}
	}()

	// --------------------------------------------------------------------------
	// 7. Элегантное завершение (Graceful Shutdown):
	// Слушаем системные сигналы SIGINT (Ctrl+C) и SIGTERM (Docker stop / Kubernetes).
	// --------------------------------------------------------------------------
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(shutdown)

	select {
	case srvErr := <-serverErrors:
		return srvErr
	case sig := <-shutdown:
		slog.Info("received signal, initiating graceful shutdown", slog.String("signal", sig.String()))

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ServerShutdownTimeout)
		defer shutdownCancel()

		if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
			slog.Error("graceful shutdown failed, forcing close", slog.Any("error", shutdownErr))
			_ = server.Close()
			return shutdownErr
		}
		slog.Info("server stopped cleanly")
		return nil
	}
}
