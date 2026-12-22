package analytics

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/system/server_metrics"
)

// collectServer moves the samples taken since the last call into the hourly
// history, which unlike the live metrics survives a restart.
func (s *Service) collectServer(ctx context.Context) {
	if !s.collector.Config(ctx).Server {
		return
	}

	snapshot := s.metrics.Get(server_metrics.RangeHour)
	hours := serverHours(snapshot, s.serverAt)
	for _, h := range hours {
		if err := s.repo.AddServerHour(ctx, h); err != nil {
			s.logger.Warn("failed to store server load", slog.String("error", err.Error()))
			return
		}
	}

	if n := len(snapshot.History); n > 0 {
		s.serverAt = snapshot.History[n-1].Time
	}
}

func serverHours(snapshot server_metrics.Snapshot, after time.Time) []analytics.ServerHour {
	seconds := server_metrics.SampleInterval.Seconds()
	out := []analytics.ServerHour{}

	for _, p := range snapshot.History {
		if !p.Time.After(after) {
			continue
		}

		part := analytics.ServerHour{
			Hour:            p.Time.UTC().Truncate(time.Hour),
			Samples:         1,
			CPUAvg:          p.CPU,
			CPUMax:          p.CPU,
			MemAvg:          p.Mem,
			MemMax:          p.Mem,
			NetInBytes:      int64(p.NetIn * seconds),
			NetOutBytes:     int64(p.NetOut * seconds),
			DiskReadBytes:   int64(p.DiskRead * seconds),
			DiskWriteBytes:  int64(p.DiskWrite * seconds),
			Requests:        int64(math.Round(p.RPS * seconds)),
			Errors:          int64(p.Errors),
			LatencyAvgMs:    p.AvgMs,
			LatencyP95MaxMs: p.P95Ms,
		}
		if p.TemperatureC != nil {
			part.TemperatureSamples = 1
			part.TemperatureAvg = *p.TemperatureC
			part.TemperatureMax = *p.TemperatureC
		}

		if n := len(out); n > 0 && out[n-1].Hour.Equal(part.Hour) {
			out[n-1] = out[n-1].Merge(part)
		} else {
			out = append(out, part)
		}
	}

	if n := len(out); n > 0 {
		out[n-1].DiskUsedBytes = int64(snapshot.Current.DiskUsed)
		out[n-1].DiskTotalBytes = int64(snapshot.Current.DiskTotal)
		if size := snapshot.Current.DBSizeBytes; size != nil {
			out[n-1].DBSizeBytes = *size
		}
	}

	return out
}
