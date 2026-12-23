package moodle

import "encoding/json"

// Assignment is the dashboard/MCP normalized assignment row.
type Assignment struct {
	ID                      int     `json:"id"`
	Name                    string  `json:"name"`
	CourseID                int     `json:"courseid"`
	DueDate                 *int64  `json:"duedate"`
	AllowSubmissionsFromDate *int64 `json:"allowsubmissionsfromdate"`
	CutoffDate              *int64  `json:"cutoffdate"`
	Intro                   *string `json:"intro"`
}

// CalendarEvent is the normalized calendar/action event.
type CalendarEvent struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Description  *string `json:"description"`
	TimeStart    *int64  `json:"timestart"`
	TimeDuration int     `json:"timeduration"`
	CourseID     *int    `json:"courseid"`
	EventType    *string `json:"eventtype"`
	ModuleName   *string `json:"modulename"`
}

func NormalizeAssignments(raw any) []Assignment {
	obj, ok := raw.(map[string]any)
	if !ok {
		return []Assignment{}
	}
	courses, _ := obj["courses"].([]any)
	out := make([]Assignment, 0)
	for _, c := range courses {
		course, _ := c.(map[string]any)
		courseID := asInt(course["id"])
		assignments, _ := course["assignments"].([]any)
		for _, a := range assignments {
			item, _ := a.(map[string]any)
			due := asInt64(item["duedate"])
			var duePtr *int64
			if due > 0 {
				duePtr = &due
			}
			var fromPtr, cutoffPtr *int64
			if v := asInt64(item["allowsubmissionsfromdate"]); v > 0 {
				fromPtr = &v
			}
			if v := asInt64(item["cutoffdate"]); v > 0 {
				cutoffPtr = &v
			}
			var intro *string
			if s, ok := item["intro"].(string); ok {
				intro = &s
			}
			cid := asInt(item["course"])
			if cid == 0 {
				cid = courseID
			}
			name := asString(item["name"])
			if name == "" {
				name = "Assignment"
			}
			out = append(out, Assignment{
				ID:                       asInt(item["id"]),
				Name:                     name,
				CourseID:                 cid,
				DueDate:                  duePtr,
				AllowSubmissionsFromDate: fromPtr,
				CutoffDate:               cutoffPtr,
				Intro:                    intro,
			})
		}
	}
	return out
}

func NormalizeCalendarEvents(raw any) []CalendarEvent {
	var events []any
	switch v := raw.(type) {
	case []any:
		events = v
	case map[string]any:
		events, _ = v["events"].([]any)
	}
	out := make([]CalendarEvent, 0, len(events))
	for _, e := range events {
		item, _ := e.(map[string]any)
		start := asInt64(item["timestart"])
		var startPtr *int64
		if _, ok := item["timestart"]; ok {
			startPtr = &start
		}
		var desc *string
		if s, ok := item["description"].(string); ok {
			desc = &s
		}
		courseID := asInt(item["courseid"])
		if course, ok := item["course"].(map[string]any); ok && courseID == 0 {
			courseID = asInt(course["id"])
		}
		var coursePtr *int
		if courseID != 0 {
			coursePtr = &courseID
		}
		var eventType, moduleName *string
		if s, ok := item["eventtype"].(string); ok {
			eventType = &s
		}
		if s, ok := item["modulename"].(string); ok {
			moduleName = &s
		}
		name := asString(item["name"])
		if name == "" {
			name = "Event"
		}
		out = append(out, CalendarEvent{
			ID:           asInt(item["id"]),
			Name:         name,
			Description:  desc,
			TimeStart:    startPtr,
			TimeDuration: asInt(item["timeduration"]),
			CourseID:     coursePtr,
			EventType:    eventType,
			ModuleName:   moduleName,
		})
	}
	return out
}

func asInt(v any) int {
	return int(asInt64(v))
}

func asInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int:
		return int64(n)
	case int64:
		return n
	case json.Number:
		i, _ := n.Int64()
		return i
	default:
		return 0
	}
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}
