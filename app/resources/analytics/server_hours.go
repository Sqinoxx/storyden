package analytics

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/servermetrichour"
)

type ServerHour struct {
	Hour               time.Time
	Samples            int
	CPUAvg             float64
	CPUMax             float64
	MemAvg             float64
	MemMax             float64
	TemperatureSamples int
	TemperatureAvg     float64
	TemperatureMax     float64
	DiskUsedBytes      int64
	DiskTotalBytes     int64
	DBSizeBytes        int64
	NetInBytes         int64
	NetOutBytes        int64
	DiskReadBytes      int64
	DiskWriteBytes     int64
	Requests           int64
	Errors             int64
	LatencyAvgMs       float64
	LatencyP95MaxMs    float64
}

func weighted(a float64, an int64, b float64, bn int64) float64 {
	if an+bn == 0 {
		return 0
	}
	return (a*float64(an) + b*float64(bn)) / float64(an+bn)
}

func latest(a, b int64) int64 {
	if b > 0 {
		return b
	}
	return a
}

// Merge folds a later part of the same hour into h.
func (h ServerHour) Merge(b ServerHour) ServerHour {
	return ServerHour{
		Hour:               b.Hour,
		Samples:            h.Samples + b.Samples,
		CPUAvg:             weighted(h.CPUAvg, int64(h.Samples), b.CPUAvg, int64(b.Samples)),
		CPUMax:             max(h.CPUMax, b.CPUMax),
		MemAvg:             weighted(h.MemAvg, int64(h.Samples), b.MemAvg, int64(b.Samples)),
		MemMax:             max(h.MemMax, b.MemMax),
		TemperatureSamples: h.TemperatureSamples + b.TemperatureSamples,
		TemperatureAvg:     weighted(h.TemperatureAvg, int64(h.TemperatureSamples), b.TemperatureAvg, int64(b.TemperatureSamples)),
		TemperatureMax:     max(h.TemperatureMax, b.TemperatureMax),
		DiskUsedBytes:      latest(h.DiskUsedBytes, b.DiskUsedBytes),
		DiskTotalBytes:     latest(h.DiskTotalBytes, b.DiskTotalBytes),
		DBSizeBytes:        latest(h.DBSizeBytes, b.DBSizeBytes),
		NetInBytes:         h.NetInBytes + b.NetInBytes,
		NetOutBytes:        h.NetOutBytes + b.NetOutBytes,
		DiskReadBytes:      h.DiskReadBytes + b.DiskReadBytes,
		DiskWriteBytes:     h.DiskWriteBytes + b.DiskWriteBytes,
		Requests:           h.Requests + b.Requests,
		Errors:             h.Errors + b.Errors,
		LatencyAvgMs:       weighted(h.LatencyAvgMs, h.Requests, b.LatencyAvgMs, b.Requests),
		LatencyP95MaxMs:    max(h.LatencyP95MaxMs, b.LatencyP95MaxMs),
	}
}

func (r *Repository) AddServerHour(ctx context.Context, part ServerHour) error {
	existing, err := r.db.ServerMetricHour.Query().Where(servermetrichour.Hour(part.Hour)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fault.Wrap(err, fctx.With(ctx))
	}

	h := part
	if existing != nil {
		h = mapServerHour(existing).Merge(part)
	}

	err = r.db.ServerMetricHour.Create().
		SetHour(h.Hour).
		SetSamples(h.Samples).
		SetCPUAvg(h.CPUAvg).
		SetCPUMax(h.CPUMax).
		SetMemAvg(h.MemAvg).
		SetMemMax(h.MemMax).
		SetTemperatureSamples(h.TemperatureSamples).
		SetTemperatureAvg(h.TemperatureAvg).
		SetTemperatureMax(h.TemperatureMax).
		SetDiskUsedBytes(h.DiskUsedBytes).
		SetDiskTotalBytes(h.DiskTotalBytes).
		SetDbSizeBytes(h.DBSizeBytes).
		SetNetInBytes(h.NetInBytes).
		SetNetOutBytes(h.NetOutBytes).
		SetDiskReadBytes(h.DiskReadBytes).
		SetDiskWriteBytes(h.DiskWriteBytes).
		SetRequests(h.Requests).
		SetErrors(h.Errors).
		SetLatencyAvgMs(h.LatencyAvgMs).
		SetLatencyP95MaxMs(h.LatencyP95MaxMs).
		SetUpdatedAt(time.Now()).
		OnConflictColumns(servermetrichour.FieldHour).
		Update(func(u *ent.ServerMetricHourUpsert) {
			u.UpdateSamples()
			u.UpdateCPUAvg()
			u.UpdateCPUMax()
			u.UpdateMemAvg()
			u.UpdateMemMax()
			u.UpdateTemperatureSamples()
			u.UpdateTemperatureAvg()
			u.UpdateTemperatureMax()
			u.UpdateDiskUsedBytes()
			u.UpdateDiskTotalBytes()
			u.UpdateDbSizeBytes()
			u.UpdateNetInBytes()
			u.UpdateNetOutBytes()
			u.UpdateDiskReadBytes()
			u.UpdateDiskWriteBytes()
			u.UpdateRequests()
			u.UpdateErrors()
			u.UpdateLatencyAvgMs()
			u.UpdateLatencyP95MaxMs()
			u.UpdateUpdatedAt()
		}).
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (r *Repository) ServerHours(ctx context.Context, since time.Time) ([]ServerHour, error) {
	rows, err := r.db.ServerMetricHour.Query().
		Where(servermetrichour.HourGTE(since.UTC())).
		Order(ent.Asc(servermetrichour.FieldHour)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]ServerHour, len(rows))
	for i, row := range rows {
		out[i] = mapServerHour(row)
	}
	return out, nil
}

func mapServerHour(in *ent.ServerMetricHour) ServerHour {
	return ServerHour{
		Hour:               in.Hour,
		Samples:            in.Samples,
		CPUAvg:             in.CPUAvg,
		CPUMax:             in.CPUMax,
		MemAvg:             in.MemAvg,
		MemMax:             in.MemMax,
		TemperatureSamples: in.TemperatureSamples,
		TemperatureAvg:     in.TemperatureAvg,
		TemperatureMax:     in.TemperatureMax,
		DiskUsedBytes:      in.DiskUsedBytes,
		DiskTotalBytes:     in.DiskTotalBytes,
		DBSizeBytes:        in.DbSizeBytes,
		NetInBytes:         in.NetInBytes,
		NetOutBytes:        in.NetOutBytes,
		DiskReadBytes:      in.DiskReadBytes,
		DiskWriteBytes:     in.DiskWriteBytes,
		Requests:           in.Requests,
		Errors:             in.Errors,
		LatencyAvgMs:       in.LatencyAvgMs,
		LatencyP95MaxMs:    in.LatencyP95MaxMs,
	}
}
