import * as pulumi from "@pulumi/pulumi";
import * as nobus from "@brimble/nobus";

const projectId = process.env.NOBUS_PROJECT_ID;
const az = process.env.NOBUS_AVAILABILITY_ZONE || nobus.AvailabilityZoneNG1;
const flavorName = process.env.NOBUS_FLAVOR || nobus.FlavorS1Small;
const imageName = process.env.NOBUS_IMAGE || "Ubuntu";

const flavor = nobus.getFlavorOutput({
    nameOrId: flavorName,
    availabilityZone: az,
    projectId,
});

const image = nobus.getImageOutput({
    nameOrId: imageName,
    availabilityZone: az,
    projectId,
});

const network = new nobus.Network("demo-net", {
    networkName: "pulumi-demo-net",
    subnetCidr: "10.42.0.0/24",
    routerName: "pulumi-demo-router",
    availabilityZone: az,
});

const kp = new nobus.KeyPair("demo-key", {
    name: "pulumi-demo-key",
    availabilityZone: az,
});

const instance = new nobus.Instance("demo-vm", {
    name: "pulumi-demo-vm",
    image: image.imageId,
    flavor: flavor.flavorId,
    keyName: kp.name,
    networkId: network.id,
    availabilityZone: az,
});

const volume = new nobus.Volume("demo-vol", {
    name: "pulumi-demo-vol",
    size: 10,
    availabilityZone: az,
});

new nobus.VolumeAttachment("demo-attach", {
    volumeId: volume.id,
    instanceId: instance.id,
    availabilityZone: az,
});

export const instanceId = instance.id;
export const privateIpv4 = instance.privateIpv4;
export const publicIpv4 = instance.publicIpv4;
export const networkId = network.id;
export const volumeId = volume.id;
export const keyName = kp.name;
