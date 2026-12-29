package cloudmonitoring

import (
	"time"

	"github.com/nullstone-io/deployment-sdk/workspace"
)

// CalcPeriod determines how much time between datapoints
// This result can be used against the GCP CloudMonitoring APIs
// See workspace.CalcMetricsPeriod for how the period is chosen
//
// This adheres to CloudMonitoring API constraints:
// - Min: 60 seconds
// - Max: 104 weeks (2 years)
func CalcPeriod(start *time.Time, end *time.Time) time.Duration {
	return workspace.CalcMetricsPeriod(start, end)
}
