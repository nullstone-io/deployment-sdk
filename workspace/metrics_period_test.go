package workspace

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalcMetricsPeriod(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name   string
		window time.Duration
		want   time.Duration
	}{
		{name: "5 minutes never drops below the minimum", window: 5 * time.Minute, want: time.Minute},
		{name: "29 minutes", window: 29 * time.Minute, want: time.Minute},
		{name: "1 hour", window: time.Hour, want: time.Minute},
		{name: "3 hours is exactly 180 datapoints", window: 3 * time.Hour, want: time.Minute},
		{name: "just over 3 hours", window: 3*time.Hour + time.Minute, want: 2 * time.Minute},
		{name: "6 hours", window: 6 * time.Hour, want: 2 * time.Minute},
		{name: "12 hours", window: 12 * time.Hour, want: 5 * time.Minute},
		{name: "24 hours", window: 24 * time.Hour, want: 10 * time.Minute},
		{name: "3 days", window: 3 * 24 * time.Hour, want: 30 * time.Minute},
		{name: "7 days", window: 7 * 24 * time.Hour, want: time.Hour},
		{name: "30 days", window: 30 * 24 * time.Hour, want: 6 * time.Hour},
		{name: "2 years is capped at the largest period", window: 2 * 365 * 24 * time.Hour, want: 24 * time.Hour},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			start := now.Add(-test.window)
			got := CalcMetricsPeriod(&start, &now)
			assert.Equal(t, test.want, got)
			assert.Zero(t, got%time.Minute, "period must be a multiple of 60s")
		})
	}

	t.Run("defaults to the last hour", func(t *testing.T) {
		assert.Equal(t, time.Minute, CalcMetricsPeriod(nil, nil))
	})
}
