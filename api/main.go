// economEye API。./main は HTTP サーバー、./main update は価格更新 (Cloud Run Job)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/route"
	"github.com/kikudesuyo/economEye/api/service"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if len(args) > 0 {
		switch args[0] {
		case "update":
			return runUpdate(ctx)
		default:
			slog.Error("unknown command", "command", args[0])
			return 2
		}
	}
	return runServer(ctx)
}

// minJWTSecretBytes は HS256 の鍵として必要な最小の長さ
const minJWTSecretBytes = 32

// checkJWTSecret は JWT_SECRET が設定されていて 32 バイト以上かを確認する (値は出さない)
func checkJWTSecret(secret string) error {
	if secret == "" {
		return errors.New("JWT_SECRET is not set")
	}
	if len(secret) < minJWTSecretBytes {
		return fmt.Errorf("JWT_SECRET must be at least %d bytes", minJWTSecretBytes)
	}
	return nil
}

func runServer(ctx context.Context) int {
	if err := checkJWTSecret(library.Env("JWT_SECRET")); err != nil {
		slog.Error(err.Error())
		return 1
	}
	if err := library.InitDB(); err != nil {
		slog.Error("init db failed", "cause", err.Error())
		return 1
	}
	library.InitYahoo()
	if library.Env("YAHOO_CLIENT_ID") == "" {
		slog.Warn("YAHOO_CLIENT_ID is not set, item registration will fail with upstream_error")
	}

	port := library.Env("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           route.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := net.Listen("tcp", server.Addr)
	if err != nil {
		slog.Error("listen failed", "cause", err.Error())
		return 1
	}
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve(ln) }()
	slog.Info("api server is running", "port", port)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "cause", err.Error())
			return 1
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("shutdown failed", "cause", err.Error())
			return 1
		}
	}
	return 0
}

// runUpdate は今日 (JST) の価格が無い商品を更新する。JWT_SECRET は使わない。失敗が 1 件でもあれば終了コード 1
func runUpdate(ctx context.Context) int {
	if err := library.InitDB(); err != nil {
		slog.Error("init db failed", "cause", err.Error())
		return 1
	}
	library.InitYahoo()
	if library.Env("YAHOO_CLIENT_ID") == "" {
		slog.Error("YAHOO_CLIENT_ID is not set")
		return 1
	}

	date := library.TodayJST(time.Now())
	res, err := service.UpdateAllPrices(ctx, library.GetYahoo(), date, service.UpdateInterval)
	slog.Info(fmt.Sprintf("price update finished: total=%d updated=%d failed=%d", res.Total, res.Updated, res.Failed))
	if err != nil {
		slog.Error("price update aborted", "cause", err.Error())
		return 1
	}
	if res.Failed > 0 {
		return 1
	}
	return 0
}
