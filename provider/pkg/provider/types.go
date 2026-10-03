package provider

import (
	"fmt"
	"strings"

	p "github.com/pulumi/pulumi-go-provider"
)

// Availability zone constants are conveniences, not an exhaustive list.
// Resources also accept zone slugs returned by GetAvailabilityZones.
const (
	AvailabilityZoneNG1        = "ng1"
	AvailabilityZoneNobusWAAZ1 = "nobus-wa-az1"
)

// Flavor names must be resolved with GetFlavor in the target availability zone
// before passing the returned ID to an instance.
const (
	FlavorS1Small  = "s1.small"
	FlavorS1Medium = "s1.medium"
	FlavorS1Large  = "s1.large"
)

// ScopedID includes the resource scope so imports can locate the resource
// without relying on provider defaults:
//
//	{availabilityZone}/{projectId}/{resourceId}
func ScopedID(availabilityZone, projectID, resourceID string) string {
	return availabilityZone + "/" + projectID + "/" + resourceID
}

// ParseScopedID accepts az/project/id, az/id, or a bare API ID.
// Missing scope components are returned as empty strings for the caller to resolve.
func ParseScopedID(id string) (availabilityZone, projectID, resourceID string) {
	parts := strings.Split(id, "/")
	switch len(parts) {
	case 3:
		return parts[0], parts[1], parts[2]
	case 2:
		return parts[0], "", parts[1]
	default:
		return "", "", id
	}
}

// BareResourceID removes the Pulumi scope prefix before an ID is sent to Nobus.
func BareResourceID(id string) string {
	_, _, resourceID := ParseScopedID(id)
	return resourceID
}

func bareIDs(ids []string) []string {
	if len(ids) == 0 {
		return ids
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = BareResourceID(id)
	}
	return out
}

func replaceDiff(field string, changed bool, out map[string]p.PropertyDiff) {
	if changed {
		out[field] = p.PropertyDiff{Kind: p.UpdateReplace}
	}
}

func updateDiff(field string, changed bool, out map[string]p.PropertyDiff) {
	if changed {
		out[field] = p.PropertyDiff{Kind: p.Update}
	}
}

func diffResponse(diff map[string]p.PropertyDiff) p.DiffResponse {
	return p.DiffResponse{
		DeleteBeforeReplace: true,
		HasChanges:          len(diff) > 0,
		DetailedDiff:        diff,
	}
}

func requireAZ(az string) error {
	if strings.TrimSpace(az) == "" {
		return fmt.Errorf("availabilityZone is required on the resource (Nobus has multiple AZs; set it explicitly like DigitalOcean region)")
	}
	return nil
}
