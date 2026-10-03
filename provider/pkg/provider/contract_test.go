package provider

import (
	"context"
	"errors"
	"strings"
	"testing"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
)

func TestInstanceCheckPreservesUnknowns(t *testing.T) {
	ctx, _, cleanup := testEnv(t)
	defer cleanup()
	var r Instance
	inputs := props(map[string]any{
		"name": "vm", "image": "img-1", "flavor": "fl-1", "availabilityZone": "ng1",
	})
	inputs["keyName"] = resource.NewComputedProperty(resource.Computed{
		Element: resource.NewStringProperty(""),
	})
	_, failures, err := r.Check(ctx, "vm", nil, inputs)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range failures {
		if f.Property == "keyName" {
			t.Fatalf("unknown keyName should not fail Check: %v", failures)
		}
	}
}

func TestInstanceProjectIdRequiresReplace(t *testing.T) {
	var r Instance
	diff, err := r.Diff(context.Background(), "id", InstanceState{
		InstanceArgs: InstanceArgs{ProjectID: "p1", AvailabilityZone: "ng1", Name: "vm", Image: "i", Flavor: "f", KeyName: "k"},
	}, InstanceArgs{ProjectID: "p2", AvailabilityZone: "ng1", Name: "vm", Image: "i", Flavor: "f", KeyName: "k"})
	if err != nil {
		t.Fatal(err)
	}
	if !diff.HasChanges || diff.DetailedDiff["projectId"].Kind != p.UpdateReplace {
		t.Fatalf("expected projectId replace, got %#v", diff)
	}
}

func TestInstanceReadReconstructsObservableState(t *testing.T) {
	ctx, _, cleanup := testEnv(t)
	defer cleanup()
	var r Instance
	id, _, err := r.Create(ctx, "vm", InstanceArgs{
		Name: "vm", Image: "img-1", Flavor: "fl-1", KeyName: "k", AvailabilityZone: "ng1", ProjectID: "proj-1",
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	_, _, state2, err := r.Read(ctx, id, InstanceArgs{}, InstanceState{
		InstanceArgs: InstanceArgs{AvailabilityZone: "ng1", ProjectID: "proj-1", Name: "stale"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if state2.Name != "vm" {
		t.Fatalf("refresh should pick up API name, got %#v", state2)
	}
	if state2.Image != "img-1" || state2.Flavor != "fl-1" {
		t.Fatalf("import/refresh should reconstruct image/flavor: %#v", state2)
	}
}

func TestInstanceCreatePartialState(t *testing.T) {
	ctx, mock, cleanup := testEnv(t)
	defer cleanup()
	mock.FailGET["/api/v3/instance"] = 500
	var r Instance
	id, state, err := r.Create(ctx, "vm", InstanceArgs{
		Name: "vm", Image: "img-1", Flavor: "fl-1", KeyName: "k", AvailabilityZone: "ng1", ProjectID: "proj-1",
	}, false)
	if id == "" {
		t.Fatal("expected id for partial create")
	}
	if state.Name != "vm" {
		t.Fatalf("%#v", state)
	}
	var initErr infer.ResourceInitFailedError
	if !errors.As(err, &initErr) {
		t.Fatalf("expected ResourceInitFailedError, got %v", err)
	}
}

func TestPortClearSecurityGroupsCallsAPI(t *testing.T) {
	ctx, mock, cleanup := testEnv(t)
	defer cleanup()
	var r Port
	id, state, err := r.Create(ctx, "p", PortArgs{
		NetworkID: "net-1", AvailabilityZone: "ng1", ProjectID: "proj-1", SecurityGroups: []string{"sg-1"},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	before := len(mock.Calls)
	news := state.PortArgs
	news.SecurityGroups = []string{}
	updated, err := r.Update(ctx, id, state, news, false)
	if err != nil {
		t.Fatal(err)
	}
	putSeen := false
	for _, call := range mock.Calls[before:] {
		if strings.HasPrefix(call, "PUT ") && strings.Contains(call, "port") {
			putSeen = true
			break
		}
	}
	if !putSeen {
		t.Fatalf("expected PUT for security group clear, calls=%v", mock.Calls[before:])
	}
	if len(updated.SecurityGroups) != 0 {
		t.Fatalf("expected cleared groups, got %#v", updated)
	}
}

func TestSubnetDNSDiff(t *testing.T) {
	var r Subnet
	diff, err := r.Diff(context.Background(), "id", SubnetState{
		SubnetArgs: SubnetArgs{NetworkID: "n", CIDR: "10.0.0.0/24", IPVersion: 4, AvailabilityZone: "ng1", ProjectID: "p", DNSNameservers: []string{"1.1.1.1"}},
	}, SubnetArgs{NetworkID: "n", CIDR: "10.0.0.0/24", IPVersion: 4, AvailabilityZone: "ng1", ProjectID: "p", DNSNameservers: []string{"8.8.8.8"}})
	if err != nil || !diff.HasChanges {
		t.Fatalf("%v %#v", err, diff)
	}
	if _, ok := diff.DetailedDiff["dnsNameservers"]; !ok {
		t.Fatalf("missing dnsNameservers diff: %#v", diff.DetailedDiff)
	}
}

func TestAvailabilityZoneDefaultViaCheck(t *testing.T) {
	cfg := &Config{APIKey: "k", ProjectID: "p", AvailabilityZone: "ng1"}
	ctx := ContextWithConfig(context.Background(), cfg)
	var r KeyPair
	args, failures, err := r.Check(ctx, "k", nil, props(map[string]any{"name": "k"}))
	if err != nil || len(failures) > 0 {
		t.Fatalf("%v %v", err, failures)
	}
	if args.AvailabilityZone != "ng1" {
		t.Fatalf("%#v", args)
	}
}
