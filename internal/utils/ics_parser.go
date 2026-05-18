package utils

import (
	"bytes"
	"io"
	"time"

	ics "github.com/arran4/golang-ical"
)

type ICSEvent struct {
	Summary     string
	Start       time.Time
	End         time.Time
	Location    string
	Description string
}

func ParseICS(r io.Reader) ([]ICSEvent, error) {
	calendar, err := ics.ParseCalendar(r)
	if err != nil {
		return nil, err
	}
	var events []ICSEvent
	for _, component := range calendar.Components {
		vevent, ok := component.(*ics.VEvent)
		if !ok {
			continue
		}
		event := ICSEvent{}
		if summary := vevent.GetProperty(ics.ComponentPropertySummary); summary != nil {
			event.Summary = summary.Value
		}
		if dtStart := vevent.GetProperty(ics.ComponentPropertyDtStart); dtStart != nil {
			// Пытаемся распарсить время в разных форматах
			if t, err := time.Parse(time.RFC3339, dtStart.Value); err == nil {
				event.Start = t
			} else if t, err := time.Parse("20060102T150405Z", dtStart.Value); err == nil {
				event.Start = t
			}
		}
		if dtEnd := vevent.GetProperty(ics.ComponentPropertyDtEnd); dtEnd != nil {
			if t, err := time.Parse(time.RFC3339, dtEnd.Value); err == nil {
				event.End = t
			} else if t, err := time.Parse("20060102T150405Z", dtEnd.Value); err == nil {
				event.End = t
			}
		}
		if location := vevent.GetProperty(ics.ComponentPropertyLocation); location != nil {
			event.Location = location.Value
		}
		if description := vevent.GetProperty(ics.ComponentPropertyDescription); description != nil {
			event.Description = description.Value
		}
		events = append(events, event)
	}
	return events, nil
}

func ParseICSBytes(data []byte) ([]ICSEvent, error) {
	return ParseICS(bytes.NewReader(data))
}
