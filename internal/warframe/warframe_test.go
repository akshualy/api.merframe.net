package warframe

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWeeklyRivens(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "api.merframe.net riven data (+https://merframe.net)" {
			t.Errorf("user agent = %q", r.Header.Get("User-Agent"))
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte("[]"))
	}))
	defer server.Close()
	c := New(server.Client(), "riven data", "https://merframe.net")
	c.url = server.URL

	if body, err := c.WeeklyRivens(t.Context()); err != nil || body != "[]" {
		t.Errorf("body = %q, %v", body, err)
	}

	status = http.StatusBadGateway

	if _, err := c.WeeklyRivens(t.Context()); err == nil {
		t.Error("want an error for a 502")
	}
}
