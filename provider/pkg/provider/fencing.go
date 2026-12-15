package provider

import (
	"context"
	"errors"
	"github.com/brimble/pulumi-nobus/provider/pkg/nobusapi"
	"github.com/pulumi/pulumi-go-provider/infer"
	"strings"
	"time"
)

type InstanceFence struct{}
type InstanceFenceArgs struct {
	ServerID         string `pulumi:"serverId"`
	ProjectID        string `pulumi:"projectId"`
	AvailabilityZone string `pulumi:"availabilityZone"`
	OperationID      string `pulumi:"operationId"`
	PlanHash         string `pulumi:"planHash"`
}
type InstanceFenceState struct {
	Deleted bool `pulumi:"deleted"`
	InstanceFenceArgs
	PowerOff   bool   `pulumi:"powerOff"`
	Locked     bool   `pulumi:"locked"`
	ObservedAt string `pulumi:"observedAt"`
}

func (*InstanceFence) Annotate(a infer.Annotator) {
	a.Describe(&InstanceFence{}, "Permanently fence a retired instance without deleting its data. Destroying this resource never unlocks or restarts it.")
}
func (*InstanceFence) Create(ctx context.Context, name string, input InstanceFenceArgs, preview bool) (string, InstanceFenceState, error) {
	state := InstanceFenceState{InstanceFenceArgs: input}
	if input.OperationID == "" || len(input.PlanHash) != 64 || input.ServerID == "" {
		return "", state, errors.New("fencing requires the immutable instance, recovery operation and plan digest")
	}
	cfg := getConfig(ctx)
	project, az, err := cfg.ResolveScope(input.ProjectID, input.AvailabilityZone)
	if err != nil {
		return "", state, err
	}
	input.ProjectID, input.AvailabilityZone = project, az
	state.InstanceFenceArgs = input
	id := ScopedID(az, project, input.ServerID)
	if preview {
		return id, state, nil
	}
	current, err := cfg.Client().ObserveFence(ctx, project, az, input.ServerID)
	if err != nil {
		return "", state, err
	} // No effect when the API cannot prove a lock.
	if current.Deleted {
		state.Deleted = true
		state.PowerOff = true
		state.ObservedAt = time.Now().UTC().Format(time.RFC3339Nano)
		return id, state, nil
	}
	if !strings.EqualFold(current.Status, "SHUTOFF") {
		if *current.Locked {
			return "", state, errors.New("running instance is already locked; operator repair required")
		}
		if err = cfg.Client().FenceAction(ctx, nobusapi.BaseServerRequest{ProjectID: project, AvailabilityZone: az, ServerID: input.ServerID}, false); err != nil {
			return id, state, err
		}
		current, err = cfg.Client().WaitInstanceStatus(ctx, project, az, input.ServerID, "SHUTOFF")
		if err != nil {
			return id, state, err
		}
	}
	if current.Locked == nil {
		return id, state, nobusapi.ErrFenceUnobservable
	}
	if !*current.Locked {
		if err = cfg.Client().FenceAction(ctx, nobusapi.BaseServerRequest{ProjectID: project, AvailabilityZone: az, ServerID: input.ServerID}, true); err != nil {
			return id, state, err
		}
	}
	current, err = cfg.Client().ObserveFence(ctx, project, az, input.ServerID)
	if err != nil {
		return id, state, err
	}
	if !strings.EqualFold(current.Status, "SHUTOFF") || !*current.Locked {
		return id, state, errors.New("power-off and restart prevention were not both observed")
	}
	state.PowerOff, state.Locked, state.ObservedAt = true, true, time.Now().UTC().Format(time.RFC3339Nano)
	return id, state, nil
}
func (*InstanceFence) Read(ctx context.Context, id string, input InstanceFenceArgs, state InstanceFenceState) (string, InstanceFenceArgs, InstanceFenceState, error) {
	cfg := getConfig(ctx)
	current, err := cfg.Client().ObserveFence(ctx, input.ProjectID, input.AvailabilityZone, input.ServerID)
	if err != nil {
		return id, input, state, err
	}
	state.InstanceFenceArgs = input
	state.Deleted = false
	state.PowerOff = strings.EqualFold(current.Status, "SHUTOFF")
	if current.Deleted {
		state.Deleted = true
		state.PowerOff = true
		state.Locked = false
		state.ObservedAt = time.Now().UTC().Format(time.RFC3339Nano)
		return id, input, state, nil
	}
	state.Locked = *current.Locked
	state.ObservedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if !state.PowerOff || !state.Locked {
		return id, input, state, errors.New("retired instance fence has been broken")
	}
	return id, input, state, nil
}
func (*InstanceFence) Delete(context.Context, string, InstanceFenceState) error { return nil }

type GetInstanceFence struct{}
type GetInstanceFenceArgs struct {
	ServerID         string `pulumi:"serverId"`
	ProjectID        string `pulumi:"projectId"`
	AvailabilityZone string `pulumi:"availabilityZone"`
}
type GetInstanceFenceResult struct {
	Deleted    bool   `pulumi:"deleted"`
	ServerID   string `pulumi:"serverId"`
	PowerOff   bool   `pulumi:"powerOff"`
	Locked     bool   `pulumi:"locked"`
	ObservedAt string `pulumi:"observedAt"`
}

func (*GetInstanceFence) Call(ctx context.Context, input GetInstanceFenceArgs) (GetInstanceFenceResult, error) {
	cfg := getConfig(ctx)
	project, az, err := cfg.ResolveScope(input.ProjectID, input.AvailabilityZone)
	if err != nil {
		return GetInstanceFenceResult{}, err
	}
	current, err := cfg.Client().ObserveFence(ctx, project, az, input.ServerID)
	if err != nil {
		return GetInstanceFenceResult{}, err
	}
	if current.Deleted {
		return GetInstanceFenceResult{ServerID: input.ServerID, PowerOff: true, Deleted: true, ObservedAt: time.Now().UTC().Format(time.RFC3339Nano)}, nil
	}
	return GetInstanceFenceResult{ServerID: input.ServerID, PowerOff: strings.EqualFold(current.Status, "SHUTOFF"), Locked: *current.Locked, ObservedAt: time.Now().UTC().Format(time.RFC3339Nano)}, nil
}
