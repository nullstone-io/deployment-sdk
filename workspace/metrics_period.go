package workspace

import "time"

const (
	// metricsTargetDatapoints is the most datapoints we want in a single series
	// A chart is a few hundred pixels wide, so more datapoints than this adds payload without adding detail
	metricsTargetDatapoints = 180

	// MinMetricsPeriod is the smallest period supported by every metrics provider
	// AWS CloudWatch standard metrics and GCP Cloud Monitoring both publish at 1-minute granularity
	MinMetricsPeriod = time.Minute
)

// metricsPeriods are the periods we snap to
// Snapping keeps datapoints on round timestamps and keeps every period a multiple of 60s (required by AWS CloudWatch)
var metricsPeriods = []time.Duration{
	time.Minute,
	2 * time.Minute,
	5 * time.Minute,
	10 * time.Minute,
	15 * time.Minute,
	30 * time.Minute,
	time.Hour,
	2 * time.Hour,
	3 * time.Hour,
	6 * time.Hour,
	12 * time.Hour,
	24 * time.Hour,
}

// CalcMetricsPeriod determines how much time is between datapoints for a time window (end - start)
// If start is nil, the window starts 1 hour ago; if end is nil, the window ends now
//
// A small period collects more data than a chart can show and impairs performance (retrieval and render)
// A large period hides short spikes
// This picks the smallest period that produces no more than 180 datapoints
// (e.g. 1h window : 1m period, 6h window : 2m period, 24h window : 10m period, 7d window : 1h period)
func CalcMetricsPeriod(start *time.Time, end *time.Time) time.Duration {
	s, e := time.Now().Add(-time.Hour), time.Now()
	if start != nil {
		s = *start
	}
	if end != nil {
		e = *end
	}
	window := e.Sub(s)
	for _, period := range metricsPeriods {
		if window <= period*metricsTargetDatapoints {
			return period
		}
	}
	return metricsPeriods[len(metricsPeriods)-1]
}
