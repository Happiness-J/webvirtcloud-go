package web

import (
	"context"
	"time"

	"webvirtcloud-go/internal/store"
)

const (
	vmSparklineWindow = time.Hour
	vmSparklineCap    = 4000
)

type vmSparkline struct {
	CPU    string
	Memory string
}

// vmSparklines loads one hour of samples for every listed host in a single
// query, then derives CPU and memory polylines. Hosts that are not listed and
// rows older than the window stay out. A missing series is an empty string so
// the table can show an em dash instead of a flat invented line. The cap is
// oldest-first across the selected hosts; a full hour of one-minute samples
// for about sixty virtual machines fits under it.
func (s *Server) vmSparklines(ctx context.Context, hostIDs []string, now time.Time) map[string]vmSparkline {
	if s == nil || s.db == nil || len(hostIDs) == 0 {
		return nil
	}
	samples, err := s.db.ListRecentMetricSamples(ctx, hostIDs, now.Add(-vmSparklineWindow), vmSparklineCap)
	if err != nil {
		s.log.Warn("load vm sparklines", "error", err)
		return nil
	}
	return vmSparklinesFrom(samples)
}

func vmSparklinesFrom(samples []store.MetricSample) map[string]vmSparkline {
	grouped := map[string][]store.MetricSample{}
	for _, sample := range samples {
		key := sample.HostID + "/" + sample.VMName
		grouped[key] = append(grouped[key], sample)
	}
	out := make(map[string]vmSparkline, len(grouped))
	for key, rows := range grouped {
		points := metricChartPoints(rows)
		valuesCPU := make([]*float64, len(points))
		valuesMemory := make([]*float64, len(points))
		for i, point := range points {
			valuesCPU[i] = point.CPUPercent
			valuesMemory[i] = point.MemoryPercent
		}
		out[key] = vmSparkline{
			CPU:    sparkline(valuesCPU, 100),
			Memory: sparkline(valuesMemory, 100),
		}
	}
	return out
}
