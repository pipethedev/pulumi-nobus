package provider

import (
	"context"
	"encoding/json"
	"github.com/brimble/pulumi-nobus/provider/pkg/nobusapi"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInstanceFenceRequiresObservedLockBeforeEffects(t *testing.T) {
	for _, kind := range []string{"valid", "missing-lock", "false-envelope", "wrong-id", "lock-refused", "lock-unobserved"} {
		t.Run(kind, func(t *testing.T) {
			status := "ACTIVE"
			locked := false
			posts := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer test-key" {
					t.Error("wrong auth")
				}
				if r.Method == "GET" {
					if r.URL.Query().Get("project_id") != "project" || r.URL.Query().Get("availability_zone") != "ng1" || r.URL.Query().Get("server_id") != "server" {
						t.Error("scope lost")
					}
					data := map[string]any{"id": "server", "status": status}
					if kind != "missing-lock" {
						data["locked"] = locked
					}
					if kind == "wrong-id" {
						data["id"] = "other"
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"status": kind != "false-envelope", "data": data})
					return
				}
				posts++
				var body nobusapi.BaseServerRequest
				_ = json.NewDecoder(r.Body).Decode(&body)
				if body.ServerID != "server" || body.ProjectID != "project" || body.AvailabilityZone != "ng1" {
					t.Error("action scope lost")
				}
				if strings.HasSuffix(r.URL.Path, "shutdown") {
					status = "SHUTOFF"
				} else if strings.HasSuffix(r.URL.Path, "lock-instance") && kind != "lock-unobserved" {
					locked = true
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"status": kind != "lock-refused"})
			}))
			defer server.Close()
			client, err := nobusapi.NewClient(nobusapi.Config{Endpoint: server.URL, APIKey: "test-key"})
			if err != nil {
				t.Fatal(err)
			}
			cfg := &Config{}
			cfg.SetClientForTest(client)
			ctx := ContextWithConfig(context.Background(), cfg)
			args := InstanceFenceArgs{ServerID: "server", ProjectID: "project", AvailabilityZone: "ng1", OperationID: "operation", PlanHash: strings.Repeat("a", 64)}
			id, state, err := (&InstanceFence{}).Create(ctx, "fence", args, false)
			if kind == "valid" {
				if err != nil || id == "" || !state.Locked || !state.PowerOff || posts != 2 {
					t.Fatal(id, state, err, posts)
				}
				if err = (&InstanceFence{}).Delete(ctx, id, state); err != nil || posts != 2 {
					t.Fatal("deleting the fence changed provider power/lock", err)
				}
			} else {
				if err == nil {
					t.Fatal("unproved fence succeeded")
				}
				if (kind == "missing-lock" || kind == "wrong-id" || kind == "false-envelope") && posts != 0 {
					t.Fatal("performed effects without observable identity/lock support")
				}
			}
		})
	}
}
func TestFencePreviewHasNoProviderEffects(t *testing.T) {
	ctx := ContextWithConfig(context.Background(), &Config{})
	_, state, err := (&InstanceFence{}).Create(ctx, "preview", InstanceFenceArgs{ServerID: "server", ProjectID: "project", AvailabilityZone: "ng1", OperationID: "op", PlanHash: strings.Repeat("a", 64)}, true)
	if err != nil || state.PowerOff || state.Locked {
		t.Fatal("preview certified a real fence", err)
	}
}

func TestFenceReadClearsOldAbsenceProof(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("read sent a mutation")
		}
		_, _ = w.Write([]byte(`{"status":true,"data":{"id":"server","status":"SHUTOFF","locked":true}}`))
	}))
	defer server.Close()
	client, err := nobusapi.NewClient(nobusapi.Config{Endpoint: server.URL, APIKey: "test"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := &Config{}
	cfg.SetClientForTest(client)
	args := InstanceFenceArgs{ServerID: "server", ProjectID: "project", AvailabilityZone: "ng1"}
	_, _, state, err := (&InstanceFence{}).Read(ContextWithConfig(context.Background(), cfg), "id", args, InstanceFenceState{Deleted: true})
	if err != nil || state.Deleted || !state.Locked || !state.PowerOff {
		t.Fatal("retained stale absence proof", state, err)
	}
}
