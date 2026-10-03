import os

import pulumi
import brimble_nobus as nobus

project_id = os.environ.get("NOBUS_PROJECT_ID")
az = os.environ.get("NOBUS_AVAILABILITY_ZONE") or nobus.AvailabilityZoneNG1
flavor_name = os.environ.get("NOBUS_FLAVOR") or nobus.FlavorS1Small
image_name = os.environ.get("NOBUS_IMAGE") or "Ubuntu"

flavor = nobus.get_flavor_output(
    name_or_id=flavor_name,
    availability_zone=az,
    project_id=project_id,
)

image = nobus.get_image_output(
    name_or_id=image_name,
    availability_zone=az,
    project_id=project_id,
)

network = nobus.Network(
    "demo-net",
    network_name="pulumi-demo-net",
    subnet_cidr="10.42.0.0/24",
    router_name="pulumi-demo-router",
    availability_zone=az,
)

kp = nobus.KeyPair(
    "demo-key",
    name="pulumi-demo-key",
    availability_zone=az,
)

instance = nobus.Instance(
    "demo-vm",
    name="pulumi-demo-vm",
    image=image.image_id,
    flavor=flavor.flavor_id,
    key_name=kp.name,
    network_id=network.id,
    availability_zone=az,
)

volume = nobus.Volume(
    "demo-vol",
    name="pulumi-demo-vol",
    size=10,
    availability_zone=az,
)

nobus.VolumeAttachment(
    "demo-attach",
    volume_id=volume.id,
    instance_id=instance.id,
    availability_zone=az,
)

pulumi.export("instance_id", instance.id)
pulumi.export("private_ipv4", instance.private_ipv4)
pulumi.export("public_ipv4", instance.public_ipv4)
pulumi.export("network_id", network.id)
pulumi.export("volume_id", volume.id)
pulumi.export("key_name", kp.name)
