package moodle

import "testing"

func TestNormalizeAssignments(t *testing.T) {
	out := NormalizeAssignments(map[string]any{
		"courses": []any{
			map[string]any{
				"id": float64(10),
				"assignments": []any{
					map[string]any{"id": float64(1), "name": "Essay", "course": float64(10), "duedate": float64(1700000000)},
					map[string]any{"id": float64(2), "name": "Quiz", "course": float64(10), "duedate": float64(0)},
				},
			},
		},
	})
	if len(out) != 2 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0].DueDate == nil || *out[0].DueDate != 1700000000 {
		t.Fatalf("due=%v", out[0].DueDate)
	}
	if out[1].DueDate != nil {
		t.Fatal("expected nil due date")
	}
}

func TestNormalizeCalendarEvents(t *testing.T) {
	if got := NormalizeCalendarEvents(nil); len(got) != 0 {
		t.Fatalf("expected empty, got %v", got)
	}
	events := NormalizeCalendarEvents(map[string]any{
		"events": []any{
			map[string]any{"id": float64(9), "name": "Class", "timestart": float64(100), "courseid": float64(3)},
		},
	})
	if len(events) != 1 || events[0].ID != 9 || events[0].Name != "Class" {
		t.Fatalf("%+v", events)
	}
	if events[0].CourseID == nil || *events[0].CourseID != 3 {
		t.Fatalf("courseid=%v", events[0].CourseID)
	}
}
