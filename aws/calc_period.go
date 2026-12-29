package nsaws

import (
	"time"

	"github.com/nullstone-io/deployment-sdk/workspace"
)

// CalcPeriod determines how much time between datapoints
// This result is in number of seconds that can be used against the AWS API GetMetricData
// See workspace.CalcMetricsPeriod for how the period is chosen
// The result is always a multiple of 60 seconds, which GetMetricData requires for standard-resolution metrics
func CalcPeriod(start *time.Time, end *time.Time) int32 {
	return int32(workspace.CalcMetricsPeriod(start, end) / time.Second)
}
