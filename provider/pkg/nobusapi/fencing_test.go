package nobusapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestObserveFenceRequiresIndependentExactScopedAbsence(t *testing.T) {
	for _, kind := range []string{"absent", "null", "missing", "refused", "still-present", "list-error", "get-error"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				q := r.URL.Query()
				if r.Method != "GET" || q.Get("project_id") != "project" || q.Get("availability_zone") != "ng1" {
					t.Error("read-only scope lost")
				}
				if r.URL.Path == "/api/v3/instance" {
					if q.Get("server_id") != "server" {
						t.Error("instance identity lost")
					}
					if kind == "get-error" {
						w.WriteHeader(http.StatusForbidden)
					} else {
						w.WriteHeader(http.StatusNotFound)
					}
					return
				}
				if r.URL.Path != "/api/v3/instance/list" || q.Get("id") != "server" || q.Get("server_id") != "" || q.Get("limit") != "1" {
					t.Error("absence query was not exact")
				}
				body := `{"status":true,"data":[]}`
				switch kind {
				case "null":
					body = `{"status":true,"data":null}`
				case "missing":
					body = `{"status":true}`
				case "refused":
					body = `{"status":false,"data":[]}`
				case "still-present":
					body = `{"status":true,"data":[{"id":"server","status":"SHUTOFF","locked":true}]}`
				case "list-error":
					w.WriteHeader(http.StatusForbidden)
				}
				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, APIKey: "test"})
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.ObserveFence(context.Background(), "project", "ng1", "server")
			if kind == "absent" {
				if err != nil || result == nil || !result.Deleted || result.ID != "server" || calls != 2 {
					t.Fatal(result, err, calls)
				}
			} else if err == nil {
				t.Fatal("ambiguous absence accepted", result)
			}
			if kind == "get-error" && calls != 1 {
				t.Fatal("authorization error treated as absent")
			}
		})
	}
}
