package nobusapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/brimble/pulumi-nobus/provider/pkg/nobusapi"
)

// replyWith serves one fixed JSON body for every request.
func replyWith(t *testing.T, body string) *nobusapi.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return testClient(t, server.URL)
}

// The shape below is what Nobus returned for a real security group create and
// read (IDs replaced). The provider used to read data.id and got "".
const wrappedSecurityGroup = `{"status": true, "data": {"security_group": {
	"id": "sg-real", "name": "control-planes", "description": "etcd",
	"tenant_id": "tenant", "project_id": "project", "tags": [], "extra": null,
	"security_group_rules": [{"id": "rule-default", "direction": "egress"}]}}}`

func TestSecurityGroupReadsWrappedResponse(t *testing.T) {
	client := replyWith(t, wrappedSecurityGroup)
	ctx := context.Background()

	created, err := client.CreateSecurityGroup(ctx, "project", "az1", nobusapi.SecurityGroupWrite{Name: "control-planes"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "sg-real" || created.Name != "control-planes" {
		t.Fatalf("created = %#v", created)
	}
	read, err := client.GetSecurityGroup(ctx, "project", "az1", "sg-real")
	if err != nil {
		t.Fatal(err)
	}
	if read.ID != "sg-real" || read.Description != "etcd" {
		t.Fatalf("read = %#v", read)
	}
}

func TestNetworkingReadsUseTheirWrapperKey(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		body string
		read func(*nobusapi.Client) (string, error)
	}{
		{"network", `{"data": {"network": {"id": "net-1"}}}`, func(c *nobusapi.Client) (string, error) {
			v, err := c.GetNetwork(ctx, "p", "z", "net-1")
			if err != nil {
				return "", err
			}
			return v.ID, nil
		}},
		{"subnet", `{"data": {"subnet": {"id": "sub-1"}}}`, func(c *nobusapi.Client) (string, error) {
			v, err := c.GetSubnet(ctx, "p", "z", "sub-1")
			if err != nil {
				return "", err
			}
			return v.ID, nil
		}},
		{"port", `{"data": {"port": {"id": "port-1"}}}`, func(c *nobusapi.Client) (string, error) {
			v, err := c.GetPort(ctx, "p", "z", "port-1")
			if err != nil {
				return "", err
			}
			return v.ID, nil
		}},
		{"router", `{"data": {"router": {"id": "rtr-1"}}}`, func(c *nobusapi.Client) (string, error) {
			v, err := c.GetRouter(ctx, "p", "z", "rtr-1")
			if err != nil {
				return "", err
			}
			return v.ID, nil
		}},
		{"rule", `{"data": {"security_group_rule": {"id": "rule-1"}}}`, func(c *nobusapi.Client) (string, error) {
			v, err := c.GetSecurityGroupRule(ctx, "p", "z", "rule-1")
			if err != nil {
				return "", err
			}
			return v.ID, nil
		}},
		{"floating ip", `{"data": {"floatingip": {"id": "fip-1", "floating_ip_address": "203.0.113.7"}}}`, func(c *nobusapi.Client) (string, error) {
			v, err := c.GetFloatingIP(ctx, "p", "z", "fip-1")
			if err != nil {
				return "", err
			}
			if v.FloatingIPAddress != "203.0.113.7" {
				return "", errors.New("address lost: " + v.FloatingIPAddress)
			}
			return v.ID, nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id, err := tc.read(replyWith(t, tc.body))
			if err != nil {
				t.Fatal(err)
			}
			if id == "" {
				t.Fatal("empty id")
			}
		})
	}
}

func TestFlatNetworkingResponseStillDecodes(t *testing.T) {
	client := replyWith(t, `{"data": {"id": "sg-flat", "name": "web"}}`)
	got, err := client.GetSecurityGroup(context.Background(), "p", "z", "sg-flat")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "sg-flat" {
		t.Fatalf("got = %#v", got)
	}
}

func TestSecurityGroupDeleteWaitsWhileInUse(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) <= 2 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message": "Unable to Delete Security Group: Security Group sg-1 in use."}`))
			return
		}
		_, _ = w.Write([]byte(`{"status": true, "data": {}}`))
	}))
	t.Cleanup(server.Close)
	if err := testClient(t, server.URL).DeleteSecurityGroup(context.Background(), "p", "z", "sg-1"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls = %d, want 3", calls.Load())
	}
}

func TestSecurityGroupDeleteDoesNotRetryOtherErrors(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message": "Invalid input"}`))
	}))
	t.Cleanup(server.Close)
	if err := testClient(t, server.URL).DeleteSecurityGroup(context.Background(), "p", "z", "sg-1"); err == nil {
		t.Fatal("want error")
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestCreateWithoutIDFails(t *testing.T) {
	ctx := context.Background()
	for name, body := range map[string]string{
		"wrapped without id": `{"data": {"security_group": {"name": "web"}}}`,
		"unexpected key":     `{"data": {"securitygroup": {"id": "sg-1"}}}`,
		"null data":          `{"data": null}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := replyWith(t, body).CreateSecurityGroup(ctx, "p", "z", nobusapi.SecurityGroupWrite{Name: "web"})
			if !errors.Is(err, nobusapi.ErrMissingID) {
				t.Fatalf("err = %v, want ErrMissingID", err)
			}
		})
	}
	_, err := replyWith(t, `{"data": {"network_id": "", "subnet_id": "s", "router_id": "r"}}`).
		CreateNetworkBundle(ctx, nobusapi.CreateNetworkRequest{ProjectID: "p", AvailabilityZone: "z"})
	if !errors.Is(err, nobusapi.ErrMissingID) {
		t.Fatalf("bundle err = %v, want ErrMissingID", err)
	}
}
