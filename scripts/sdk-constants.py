# Edit scripts/sdk-constants.py; make sdk-python copies it into the generated SDK.

# Resources also accept zone slugs returned by get_availability_zones.
AVAILABILITY_ZONE_NG1 = "ng1"
AVAILABILITY_ZONE_NOBUS_WA_AZ1 = "nobus-wa-az1"

# Keep these aliases so examples can use the same names across SDK languages.
AvailabilityZoneNG1 = AVAILABILITY_ZONE_NG1
AvailabilityZoneNobusWAAZ1 = AVAILABILITY_ZONE_NOBUS_WA_AZ1

# Resolve these names with get_flavor in the target zone before creating an instance.
FLAVOR_S1_SMALL = "s1.small"
FLAVOR_S1_MEDIUM = "s1.medium"
FLAVOR_S1_LARGE = "s1.large"

FlavorS1Small = FLAVOR_S1_SMALL
FlavorS1Medium = FLAVOR_S1_MEDIUM
FlavorS1Large = FLAVOR_S1_LARGE
