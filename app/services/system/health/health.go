package health

import (
	"context"
	"database/sql"
	"net"
	"time"

	"github.com/Southclaws/storyden/internal/config"
)

const (
	databaseTimeout = 3 * time.Second
	frontendTimeout = 2 * time.Second
)

type Status string

const (
	StatusOK   Status = "ok"
	StatusFail Status = "fail"
)

type Check struct {
	Name   string `json:"name"`
	Status Status `json:"status"`
	Error  string `json:"error,omitempty"`
}

type Report struct {
	Status Status  `json:"status"`
	Checks []Check `json:"checks"`
}

type Checker struct {
	db           *sql.DB
	frontendAddr string
}

func New(cfg config.Config, db *sql.DB) *Checker {
	c := &Checker{db: db}
	if cfg.RunFrontend != "" && cfg.FrontendProxy.Host != "" {
		c.frontendAddr = cfg.FrontendProxy.Host
	}
	return c
}

func (c *Checker) Check(ctx context.Context) Report {
	checks := []Check{c.checkDatabase(ctx)}
	if c.frontendAddr != "" {
		checks = append(checks, c.checkFrontend(ctx))
	}

	report := Report{Status: StatusOK, Checks: checks}
	for _, ch := range checks {
		if ch.Status != StatusOK {
			report.Status = StatusFail
		}
	}
	return report
}

func (c *Checker) checkDatabase(ctx context.Context) Check {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()

	var one int
	if err := c.db.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		return Check{Name: "database", Status: StatusFail, Error: err.Error()}
	}
	return Check{Name: "database", Status: StatusOK}
}

func (c *Checker) checkFrontend(ctx context.Context) Check {
	d := net.Dialer{Timeout: frontendTimeout}
	conn, err := d.DialContext(ctx, "tcp", c.frontendAddr)
	if err != nil {
		return Check{Name: "frontend", Status: StatusFail, Error: err.Error()}
	}
	conn.Close()
	return Check{Name: "frontend", Status: StatusOK}
}
