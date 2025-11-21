package main

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"github.com/abatilo/template/cmd/template/server"
	"github.com/abatilo/template/internal/health"
	"github.com/abatilo/template/internal/shutdown"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func main() {
	logLevel := &slog.LevelVar{}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))

	viper.SetEnvPrefix("TEMPLATE")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	root := &cobra.Command{
		Use:   "template",
		Short: "Template service (Go + React) demo",
		RunE: func(cmd *cobra.Command, args []string) error {
			if viper.GetBool(FlagVerbose) {
				logLevel.Set(slog.LevelDebug)
				logger.Debug("verbose logging enabled")
			}

			// Optional health checker (placeholder DB ping). Swap in real ping when DB is added.
			hc := health.NewDBCheck(func(ctx context.Context) error { return nil })

			srv := server.NewServer(
				server.WithLogger(logger),
				server.WithAddr(viper.GetString(FlagAddr)),
				server.WithStaticAssetsPath(viper.GetString(FlagStaticAssetsPath)),
				server.WithHealthChecker(hc),
			)

			shutdown.Gracefully(srv.HTTPServer())
			return nil
		},
	}

	// Flags
	root.PersistentFlags().Bool(FlagVerbose, false, "Enable verbose logging")
	root.PersistentFlags().String(FlagAddr, ":8080", "Listen address")
	root.PersistentFlags().String(FlagStaticAssetsPath, "", "Absolute path to built frontend assets (served at /)")

	// Bind flags to Viper
	root.PersistentFlags().VisitAll(func(f *pflag.Flag) {
		_ = viper.BindPFlag(f.Name, f)
	})

	if err := root.ExecuteContext(context.Background()); err != nil {
		logger.Error("command failed", "error", err)
		os.Exit(1)
	}
}
