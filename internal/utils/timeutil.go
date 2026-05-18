package utils

import "time"

// type ICSEvent struct {
// 	Summary     string
// 	Start       time.Time
// 	End         time.Time
// 	Location    string
// 	Description string
// }

//	func ParseICS(r io.Reader) ([]ICSEvent, error) {
//		// Реальная реализация будет использовать github.com/arran4/golang-ical
//		// Пока возвращаем заглушку
//		return nil, nil
//	}
func IsWithinMarkWindow(now, start, end time.Time) bool {
	windowEnd := end.Add(15 * time.Minute)
	return (now.Equal(start) || now.After(start)) && (now.Equal(windowEnd) || now.Before(windowEnd))
}
func Now() time.Time {
	return time.Now()
}
