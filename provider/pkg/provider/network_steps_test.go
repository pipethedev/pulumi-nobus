package provider

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/pulumi/pulumi-go-provider/infer"
)

func networkCalls(calls []string) []string {
	var out []string
	for _, call := range calls {
		if strings.Contains(call, "/api/v3/network/") && !strings.HasPrefix(call, "GET ") {
			out = append(out, call)
		}
	}
	return out
}

func TestNetworkCreatesStepByStepAndDeletesInReverse(t *testing.T) {
	ctx, mock, cleanup := testEnv(t)
	defer cleanup()
	snat := true
	var net Network
	args := NetworkArgs{
		NetworkName: "spike", SubnetCIDR: "10.0.0.0/24", RouterName: "spike-router",
		AvailabilityZone: "ng1", ExternalNetworkID: "ext-1", EnableSNAT: &snat,
	}

	id, state, err := net.Create(ctx, "spike", args, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(id, "/net-1") || state.SubnetID == "" || state.RouterID == "" {
		t.Fatalf("id %q state %#v", id, state)
	}
	wantCreate := []string{
		"POST /api/v3/network/only",
		"POST /api/v3/network/subnet",
		"POST /api/v3/network/router",
		"POST /api/v3/network/router/add-interface",
	}
	if got := networkCalls(mock.Calls); !slices.Equal(got, wantCreate) {
		t.Fatalf("create calls = %v, want %v (never the one-call bundle)", got, wantCreate)
	}
	gateway, _ := mock.Router(state.RouterID)["external_gateway_info"].(map[string]any)
	// Nobus's policy rejects enable_snat from non-admins; SNAT is on by default.
	if _, sent := gateway["enable_snat"]; gateway["network_id"] != "ext-1" || sent {
		t.Fatalf("router gateway = %#v, want network_id only", gateway)
	}

	mock.Calls = nil
	if err := net.Delete(ctx, id, state); err != nil {
		t.Fatal(err)
	}
	wantDelete := []string{
		"DELETE /api/v3/network/router/remove-interface",
		"DELETE /api/v3/network/router",
		"DELETE /api/v3/network/subnet",
		"DELETE /api/v3/network/",
	}
	if got := networkCalls(mock.Calls); !slices.Equal(got, wantDelete) {
		t.Fatalf("delete calls = %v, want %v", got, wantDelete)
	}
	if mock.HasNetwork("net-1") || mock.HasNetwork(state.SubnetID) {
		t.Fatal("network or subnet left behind")
	}
}

func TestNetworkSendsSNATOnlyToDisableIt(t *testing.T) {
	ctx, mock, cleanup := testEnv(t)
	defer cleanup()
	off := false
	var net Network
	args := NetworkArgs{
		NetworkName: "spike", SubnetCIDR: "10.0.0.0/24", RouterName: "r",
		AvailabilityZone: "ng1", ExternalNetworkID: "ext-1", EnableSNAT: &off,
	}
	_, state, err := net.Create(ctx, "spike", args, false)
	if err != nil {
		t.Fatal(err)
	}
	gateway, _ := mock.Router(state.RouterID)["external_gateway_info"].(map[string]any)
	if gateway["enable_snat"] != false {
		t.Fatalf("router gateway = %#v, want enable_snat false", gateway)
	}
}

func TestNetworkPartialCreateStaysTrackedAndDeletes(t *testing.T) {
	ctx, mock, cleanup := testEnv(t)
	defer cleanup()
	var net Network
	args := NetworkArgs{NetworkName: "spike", SubnetCIDR: "10.0.0.0/24", RouterName: "r", AvailabilityZone: "ng1"}
	mock.FailNext = map[string]int{"/api/v3/network/router": 400}

	id, state, err := net.Create(ctx, "spike", args, false)
	var partial infer.ResourceInitFailedError
	if !errors.As(err, &partial) {
		t.Fatalf("err = %v, want a tracked partial create", err)
	}
	if !strings.HasSuffix(id, "/net-1") || state.SubnetID == "" || state.RouterID != "" {
		t.Fatalf("id %q state %#v", id, state)
	}
	if err := net.Delete(ctx, id, state); err != nil {
		t.Fatal(err)
	}
	if mock.HasNetwork("net-1") || mock.HasNetwork(state.SubnetID) {
		t.Fatal("network or subnet left behind")
	}
}

func TestNetworkDeleteToleratesMissingInterface(t *testing.T) {
	ctx, mock, cleanup := testEnv(t)
	defer cleanup()
	var net Network
	args := NetworkArgs{NetworkName: "spike", SubnetCIDR: "10.0.0.0/24", RouterName: "r", AvailabilityZone: "ng1"}
	id, state, err := net.Create(ctx, "spike", args, false)
	if err != nil {
		t.Fatal(err)
	}
	// Someone already disconnected the router; delete must still finish.
	if err := getConfig(ctx).Client().RemoveRouterInterface(ctx, state.ProjectID, state.AvailabilityZone, state.RouterID, state.SubnetID); err != nil {
		t.Fatal(err)
	}
	if err := net.Delete(ctx, id, state); err != nil {
		t.Fatal(err)
	}
	if mock.HasNetwork("net-1") {
		t.Fatal("network left behind")
	}
}
