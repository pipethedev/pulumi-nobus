// Edit scripts/sdk-constants.go; make sdk-go copies it into the generated SDK.
package nobus

// Resources also accept zone slugs returned by GetAvailabilityZones.
const (
	AvailabilityZoneNG1        = "ng1"
	AvailabilityZoneNobusWAAZ1 = "nobus-wa-az1"
)

// Resolve these names with GetFlavor in the target zone before creating an instance.
const (
	FlavorS1Small  = "s1.small"
	FlavorS1Medium = "s1.medium"
	FlavorS1Large  = "s1.large"
)
