package library

import "time"

// JST は日本時間。日本に夏時間は無いので固定オフセットにする (tzdata を要らなくする)
var JST = time.FixedZone("Asia/Tokyo", 9*60*60)

const DateLayout = "2006/01/02"

// TodayJST は now の日本時間の日を、UTC 0 時の time.Time (DATE 列に渡す形) で返す
func TodayJST(now time.Time) time.Time {
	y, m, d := now.In(JST).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// FormatDate は DATE 列の値を "YYYY/MM/DD" にする
func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}
