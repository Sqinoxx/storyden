package bindings

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/system/server_metrics"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func (a *Admin) AdminServerMetrics(ctx context.Context, request openapi.AdminServerMetricsRequestObject) (openapi.AdminServerMetricsResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	r := server_metrics.RangeLive
	if request.Params.Range != nil {
		r = server_metrics.Range(*request.Params.Range)
	}

	return openapi.AdminServerMetrics200JSONResponse(serialiseServerMetrics(a.serverMetrics.Get(r))), nil
}

func serialiseServerMetrics(s server_metrics.Snapshot) openapi.ServerMetrics {
	c := s.Current

	perCore := make([]float32, len(c.CPUPerCore))
	for i, v := range c.CPUPerCore {
		perCore[i] = float32(v)
	}

	models := make([]openapi.ServerMetricsAIModel, len(c.AIModels))
	for i, m := range c.AIModels {
		models[i] = openapi.ServerMetricsAIModel{Name: m.Name, SizeBytes: m.SizeBytes}
	}

	var temperature *float32
	if c.TemperatureC != nil {
		t := float32(*c.TemperatureC)
		temperature = &t
	}

	fans := make([]openapi.ServerMetricsFan, len(c.Fans))
	for i, f := range c.Fans {
		fans[i] = openapi.ServerMetricsFan{Name: f.Name, Rpm: f.RPM, MaxRpm: f.MaxRPM, Percent: float32(f.Percent)}
		if f.NoiseDB > 0 {
			noise := float32(f.NoiseDB)
			fans[i].NoiseDb = &noise
		}
	}

	aiEnabled := c.AIEnabled

	history := make([]openapi.ServerMetricsPoint, len(s.History))
	for i, p := range s.History {
		history[i] = openapi.ServerMetricsPoint{
			T:         p.Time,
			Cpu:       float32(p.CPU),
			Mem:       float32(p.Mem),
			NetIn:     float32(p.NetIn),
			NetOut:    float32(p.NetOut),
			DiskRead:  float32(p.DiskRead),
			DiskWrite: float32(p.DiskWrite),
			Rps:       float32(p.RPS),
			P95Ms:     float32(p.P95Ms),
			Errors:    float32(p.Errors),
		}
	}

	return openapi.ServerMetrics{
		Static: openapi.ServerMetricsStatic{
			CpuModel:      s.Static.CPUModel,
			Cores:         s.Static.Cores,
			Os:            s.Static.OS,
			KernelVersion: s.Static.KernelVersion,
			AppStartedAt:  s.Static.AppStartedAt,
		},
		Current: openapi.ServerMetricsCurrent{
			Time:              c.Time,
			CpuPercent:        float32(c.CPUPercent),
			CpuPerCore:        perCore,
			Load1:             float32(c.Load1),
			Load5:             float32(c.Load5),
			Load15:            float32(c.Load15),
			MemTotal:          int64(c.MemTotal),
			MemUsed:           int64(c.MemUsed),
			MemAvailable:      int64(c.MemAvailable),
			SwapTotal:         int64(c.SwapTotal),
			SwapUsed:          int64(c.SwapUsed),
			DiskTotal:         int64(c.DiskTotal),
			DiskUsed:          int64(c.DiskUsed),
			DiskReadBps:       float32(c.DiskReadBps),
			DiskWriteBps:      float32(c.DiskWriteBps),
			NetInBps:          float32(c.NetInBps),
			NetOutBps:         float32(c.NetOutBps),
			RequestsPerSec:    float32(c.RequestsPerSec),
			AvgLatencyMs:      float32(c.AvgLatencyMs),
			P95LatencyMs:      float32(c.P95LatencyMs),
			Errors:            int(c.Errors),
			Goroutines:        c.Goroutines,
			HeapBytes:         int64(c.HeapBytes),
			ProcessCpuPercent: float32(c.ProcessCPU),
			ProcessRss:        int64(c.ProcessRSS),
			HostUptimeSeconds: int64(c.HostUptime),
			TemperatureC:      temperature,
			Fans:              &fans,
			DbOpen:            c.DBOpen,
			DbInUse:           c.DBInUse,
			DbActive:          c.DBActive,
			DbTotal:           c.DBTotal,
			DbSizeBytes:       c.DBSizeBytes,
			OcrQueue:          c.OCRQueue,
			AiEnabled:         &aiEnabled,
			AiModels:          models,
		},
		History: history,
	}
}

func (a *Admin) AdminServerServices(ctx context.Context, request openapi.AdminServerServicesRequestObject) (openapi.AdminServerServicesResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminServerServices200JSONResponse(serialiseServerServices(a.serverMetrics.Services(ctx))), nil
}

func serialiseServerServices(s server_metrics.ServicesSnapshot) openapi.ServerServices {
	part := func(p server_metrics.ServicePart) openapi.ServerServicePart {
		return openapi.ServerServicePart{Name: p.Name, CpuPercent: float32(p.CPUPercent), MemBytes: int64(p.MemBytes)}
	}

	services := make([]openapi.ServerService, len(s.Services))
	for i, svc := range s.Services {
		out := openapi.ServerService{
			Name:       svc.Name,
			CpuPercent: float32(svc.CPUPercent),
			MemBytes:   int64(svc.MemBytes),
		}
		if svc.MemLimit != nil {
			limit := int64(*svc.MemLimit)
			out.MemLimit = &limit
		}
		if len(svc.Parts) > 0 {
			parts := make([]openapi.ServerServicePart, len(svc.Parts))
			for j, p := range svc.Parts {
				parts[j] = part(p)
			}
			out.Parts = &parts
		}
		services[i] = out
	}

	return openapi.ServerServices{
		Available:  s.Available,
		Time:       s.Time,
		CpuPercent: float32(s.CPUPercent),
		MemUsed:    int64(s.MemUsed),
		MemTotal:   int64(s.MemTotal),
		Services:   services,
		Other:      part(s.Other),
	}
}
