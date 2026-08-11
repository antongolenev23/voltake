package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/antongolenev23/voltake-services/services/booking/internal/domain"
)

func TestCalculateFreeBookingSlots(t *testing.T) {
	base := time.Date(
		2026, 8, 15,
		10, 0, 0, 0,
		time.UTC,
	)

	minDuration := 30 * time.Minute

	tests := []struct {
		name  string
		start time.Time
		end   time.Time
		busy  []domain.TimeRange
		want  []domain.TimeRange
	}{
		{
			name:  "no busy intervals",
			start: base,
			end:   base.Add(3 * time.Hour),
			busy:  nil,
			want: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(3 * time.Hour),
				},
			},
		},
		{
			name:  "busy interval in the middle",
			start: base,
			end:   base.Add(3 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base.Add(1 * time.Hour),
					End:   base.Add(2 * time.Hour),
				},
			},
			want: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(1 * time.Hour),
				},
				{
					Start: base.Add(2 * time.Hour),
					End:   base.Add(3 * time.Hour),
				},
			},
		},
		{
			name:  "busy interval at the beginning",
			start: base,
			end:   base.Add(3 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(1 * time.Hour),
				},
			},
			want: []domain.TimeRange{
				{
					Start: base.Add(1 * time.Hour),
					End:   base.Add(3 * time.Hour),
				},
			},
		},
		{
			name:  "busy interval at the end",
			start: base,
			end:   base.Add(3 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base.Add(2 * time.Hour),
					End:   base.Add(3 * time.Hour),
				},
			},
			want: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(2 * time.Hour),
				},
			},
		},
		{
			name:  "multiple busy intervals",
			start: base,
			end:   base.Add(5 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base.Add(1 * time.Hour),
					End:   base.Add(2 * time.Hour),
				},
				{
					Start: base.Add(3 * time.Hour),
					End:   base.Add(4 * time.Hour),
				},
			},
			want: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(1 * time.Hour),
				},
				{
					Start: base.Add(2 * time.Hour),
					End:   base.Add(3 * time.Hour),
				},
				{
					Start: base.Add(4 * time.Hour),
					End:   base.Add(5 * time.Hour),
				},
			},
		},
		{
			name:  "short free interval is ignored",
			start: base,
			end:   base.Add(3 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base.Add(20 * time.Minute),
					End:   base.Add(2 * time.Hour),
				},
			},
			want: []domain.TimeRange{
				{
					Start: base.Add(2 * time.Hour),
					End:   base.Add(3 * time.Hour),
				},
			},
		},
		{
			name:  "free interval exactly min duration",
			start: base,
			end:   base.Add(2 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base.Add(30 * time.Minute),
					End:   base.Add(1 * time.Hour),
				},
			},
			want: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(30 * time.Minute),
				},
				{
					Start: base.Add(1 * time.Hour),
					End:   base.Add(2 * time.Hour),
				},
			},
		},
		{
			name:  "no free interval long enough",
			start: base,
			end:   base.Add(2 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(45 * time.Minute),
				},
				{
					Start: base.Add(1 * time.Hour),
					End:   base.Add(2 * time.Hour),
				},
			},
			want: []domain.TimeRange{},
		},
		{
			name:  "overlapping busy intervals",
			start: base,
			end:   base.Add(4 * time.Hour),
			busy: []domain.TimeRange{
				{
					Start: base.Add(1 * time.Hour),
					End:   base.Add(2 * time.Hour),
				},
				{
					Start: base.Add(90 * time.Minute),
					End:   base.Add(3 * time.Hour),
				},
			},
			want: []domain.TimeRange{
				{
					Start: base,
					End:   base.Add(1 * time.Hour),
				},
				{
					Start: base.Add(3 * time.Hour),
					End:   base.Add(4 * time.Hour),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateFreeBookingSlots(
				tt.start,
				tt.end,
				tt.busy,
				minDuration,
			)

			require.Equal(t, tt.want, got)
		})
	}
}
