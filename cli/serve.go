package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"disiscanner"
)

const shutdownTimeout = 10 * time.Second

// dashboardURL turns a listen address into a browsable dashboard URL.
func dashboardURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port) + disiscanner.UIPath + "/"
}

func runServe(cmd *cobra.Command, addr, db string) error {
	level, _ := cmd.Flags().GetString("log-level")
	format, _ := cmd.Flags().GetString("log-format")
	log, err := disiscanner.NewLogger(cmd.ErrOrStderr(), level, format)
	if err != nil {
		return err
	}

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	explicit, _ := cmd.Flags().GetString("config")
	cfg, err := disiscanner.LoadConfig(disiscanner.FindConfig(explicit), os.Getenv)
	if err != nil {
		return err
	}
	if cmd.Flags().Changed("db") || cfg.DBPath == "" {
		cfg.DBPath = db
	}
	s, err := disiscanner.New(cfg)
	if err != nil {
		return err
	}
	s.Register(router)

	// Friendliness: the dashboard lives under /disiscanner/ui. Send the bare root and
	// /disiscanner there, so opening http://host:port/ just works instead of 404ing.
	toUI := func(c *gin.Context) { c.Redirect(http.StatusFound, disiscanner.UIPath+"/") }
	router.GET("/", toUI)
	router.GET(disiscanner.BasePath, toUI)

	// Tell the user where to go and how to stop, on stdout (the logs are stderr).
	url := dashboardURL(addr)
	fmt.Fprintf(cmd.OutOrStdout(), "\nDashboard:  %s\nPress Ctrl+C to stop.\n\n", url)

	srv := &http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		log.Info("disiscanner serving", "addr", addr, "ui", dashboardURL(addr), "db", db)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
		close(errc)
	}()

	select {
	case err := <-errc:
		_ = s.Close(shutdownTimeout)
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err = srv.Shutdown(shutCtx)
	if cerr := s.Close(shutdownTimeout); err == nil {
		err = cerr
	}
	return err
}
