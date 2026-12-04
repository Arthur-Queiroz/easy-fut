package matches

import (
	"testing"
	"time"
)

func TestNextMondayNoon(t *testing.T) {
	sp := saoPauloLocation()

	tests := []struct {
		name string
		from time.Time
		want time.Time
	}{
		{
			name: "domingo de manhã fecha na segunda seguinte às 12h",
			from: time.Date(2026, 11, 29, 10, 0, 0, 0, sp),
			want: time.Date(2026, 11, 30, 12, 0, 0, 0, sp),
		},
		{
			name: "sábado de manhã fecha na segunda seguinte às 12h",
			from: time.Date(2026, 10, 17, 10, 0, 0, 0, sp),
			want: time.Date(2026, 10, 19, 12, 0, 0, 0, sp),
		},
		{
			name: "quinta à noite fecha na próxima segunda às 12h",
			from: time.Date(2026, 12, 3, 22, 0, 0, 0, sp),
			want: time.Date(2026, 12, 7, 12, 0, 0, 0, sp),
		},
		{
			name: "segunda antes do meio-dia fecha na própria segunda às 12h",
			from: time.Date(2026, 11, 30, 10, 30, 0, 0, sp),
			want: time.Date(2026, 11, 30, 12, 0, 0, 0, sp),
		},
		{
			name: "segunda exatamente ao meio-dia vai para a próxima segunda às 12h",
			from: time.Date(2026, 11, 30, 12, 0, 0, 0, sp),
			want: time.Date(2026, 12, 7, 12, 0, 0, 0, sp),
		},
		{
			name: "segunda à tarde vai para a próxima segunda às 12h",
			from: time.Date(2026, 11, 30, 15, 0, 0, 0, sp),
			want: time.Date(2026, 12, 7, 12, 0, 0, 0, sp),
		},
		{
			name: "timestamp em UTC é convertido para São Paulo antes do cálculo",
			// 2026-11-30 01:00 UTC = 2026-11-29 22:00 SP (domingo) -> segunda 30/11 12:00 SP (15:00 UTC)
			from: time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC),
			want: time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NextMondayNoon(tc.from)
			if !got.Equal(tc.want) {
				t.Fatalf("NextMondayNoon(%v) = %v; esperado %v", tc.from, got, tc.want)
			}
		})
	}
}
