package health

import (
	"context"
	"time"

	gosundheit "github.com/AppsFlyer/go-sundheit"
	"github.com/AppsFlyer/go-sundheit/checks"
)

// NewDBCheck constructs a gosundheit health checker with a single DB ping.
// ping is typically (*pgxpool.Pool).Ping.
func NewDBCheck(ping func(ctx context.Context) error) gosundheit.Health {
	hc := gosundheit.New()
	dbCheck := &checks.CustomCheck{
		CheckName: "database.check",
		CheckFunc: func(ctx context.Context) (any, error) {
			return nil, ping(ctx)
		},
	}
	hc.RegisterCheck(
		dbCheck,
		gosundheit.InitialDelay(1*time.Second),
		gosundheit.ExecutionPeriod(30*time.Second),
		gosundheit.ExecutionTimeout(5*time.Second),
	)
	return hc
}
