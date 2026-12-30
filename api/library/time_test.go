package library

import (
	"testing"
	"time"
)

func TestTodayJSTBoundary(t *testing.T) {
	utc := func(y int, m time.Month, d, h, min, s int) time.Time {
		return time.Date(y, m, d, h, min, s, 0, time.UTC)
	}
	cases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"UTC 14:59:59 はまだ同じ日 (JST 23:59:59)", utc(2026, 12, 30, 14, 59, 59), utc(2026, 12, 30, 0, 0, 0)},
		{"UTC 14:59 は同じ日", utc(2026, 12, 30, 14, 59, 0), utc(2026, 12, 30, 0, 0, 0)},
		{"UTC 15:00 で翌日 (JST 0:00)", utc(2026, 12, 30, 15, 0, 0), utc(2026, 12, 31, 0, 0, 0)},
		{"年またぎ", utc(2026, 12, 31, 15, 0, 0), utc(2027, 1, 1, 0, 0, 0)},
		{"別のタイムゾーンで渡しても同じ", time.Date(2026, 12, 30, 9, 59, 0, 0, time.FixedZone("x", 9*3600+0)).In(time.FixedZone("y", -8*3600)), utc(2026, 12, 30, 0, 0, 0)},
	}
	for _, c := range cases {
		got := TodayJST(c.now)
		if !got.Equal(c.want) || got.Location() != time.UTC {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
