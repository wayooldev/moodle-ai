package observability

import "testing"

func TestScrubRemovesWstokenAndAuthorization(t *testing.T) {
	out := ScrubObject(map[string]any{
		"wstoken":       "secret-token",
		"Authorization": "Bearer abc.def",
		"text":          "hola",
	})
	if out["wstoken"] != Redacted {
		t.Fatalf("wstoken=%v", out["wstoken"])
	}
	if out["Authorization"] != Redacted {
		t.Fatalf("Authorization=%v", out["Authorization"])
	}
	if out["text"] != "hola" {
		t.Fatalf("text=%v", out["text"])
	}
}
