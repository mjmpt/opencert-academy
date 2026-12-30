---
id: oci-l-1.1b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-1.1]
lang: en
title: "Launching, configuring, and connecting to OCI Compute instances"
summary: "Provision OCI Compute instances with boot volumes, cloud-init user data, IMDSv2 metadata endpoints, and SSH key pairs, and troubleshoot instance access safely."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/launchinginstance.htm
    title: "Creating an Instance (Oracle)"
    checked: 2026-12-30
    expect: ["Creating an Instance"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/accessinginstance.htm
    title: "Connecting to an Instance (Oracle)"
    checked: 2026-12-30
    expect: ["Connecting to an Instance"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/gettingmetadata.htm
    title: "Getting Instance Metadata (Oracle)"
    checked: 2026-12-30
    expect: ["Getting Instance Metadata"]
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/bootvolumes.htm
    title: "Working with Boot Volumes (Oracle)"
    checked: 2026-12-30
    expect: ["Working with Boot Volumes"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/managingkeypairs.htm
    title: "Managing Key Pairs on Linux Instances (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Key Pairs on Linux Instances"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Broken startup script on a private app node
After a routine deployment, a new Linux instance in a private subnet fails to register with the internal configuration service, and SSH attempts time out because the engineer tested with the wrong username and missed a firewall rule. To diagnose why the bootstrap script failed without rebuilding the whole stack, you need to inspect the instance configuration from the OCI CLI, query its Instance Metadata Service (IMDSv2), and verify how its boot volume and SSH keys are provisioned.
:::

## Core launch settings and placement

Launching an OCI Compute instance requires decisions across compute, networking, storage, and identity. When you create an instance via the Console, CLI, or Terraform, you specify:

- **Compartment and placement**: The compartment that holds the instance resource, the **availability domain** (AD), and optionally a **fault domain** (FD) within that AD. Each availability domain contains three fault domains that separate physical hardware, power, and networking to reduce correlated failures.
- **Image and shape**: The platform, custom, or Marketplace image for the operating system, paired with a compatible VM or bare metal shape.
- **Networking (VCN, subnet, and VNIC)**: The target Virtual Cloud Network and subnet. Public subnets allow assigning an ephemeral or reserved public IPv4 address to the primary VNIC, while private subnets restrict the instance to private IP addresses only.
- **SSH keys and initialization script**: One or more public SSH keys for Linux access, plus optional `user_data` (cloud-init script) executed on first boot.

Default SSH login usernames depend on the platform image you select. On Oracle Linux and CentOS-based OCI platform images, the default privileged user is **`opc`**. On Canonical Ubuntu platform images, the default user is **`ubuntu`**. Connecting as `root` directly fails on standard OCI Linux images because root SSH login is disabled by default; you connect as `opc` or `ubuntu` and escalate with `sudo`.

## Boot volumes and termination behavior

Every OCI Compute instance boots from a remote Block Volume service **boot volume** (except bare metal or DenseIO configurations using specific boot modes, though standard VMs and bare metal instances use managed boot volumes). OCI creates the boot volume automatically when the instance launches.

Several operational rules apply to boot volumes:

- **Minimum custom size**: If you specify a custom boot volume size at launch, it must be at least the image's default size or **50 GB** for Linux images (**256 GB** for Microsoft Windows images), whichever is larger.
- **Preservation on termination**: By default, terminating a compute instance **preserves its boot volume** along with its OS configuration and local data. To delete the boot volume automatically when the instance terminates, you must explicitly select the option to permanently delete the attached boot volume during termination.
- **Detaching and recovery**: Because boot volumes live independently of the compute instance lifecycle, you can detach a boot volume from a stopped (or terminated) instance and attach it as a secondary data volume to a healthy recovery instance. This lets administrators repair broken `/etc/fstab` entries, corrupted SSH configurations, or misconfigured network scripts without losing data.
- **Resizing and cloning**: You can expand a boot volume online or offline (and then extend the guest OS partition and filesystem), or clone it to launch a new instance with an identical OS disk.

:::warning Leftover boot volumes after automated tests
Because OCI preserves boot volumes by default when an instance is terminated, automation scripts that create and terminate ephemeral test instances without passing `--preserve-boot-volume false` accumulate orphaned boot volumes that continue to consume storage quota and incur storage charges.
:::

## Cloud-init and Instance Metadata Service v2 (IMDSv2)

At launch, you can pass startup scripts or configuration directives using the `user_data` metadata field, which **cloud-init** executes during initial boot on Linux instances (or Cloudbase-Init on Windows). Common uses include installing packages, writing configuration files, mounting file systems, or registering the host with a management service. Avoid placing long-term secrets or static passwords inside `user_data`, because any local process inside the guest OS can read instance metadata.

Inside a running instance, software and troubleshooting scripts query instance attributes through the **Instance Metadata Service (IMDS)** at the link-local IPv4 address `169.254.169.254` (or `fd00:c1::a9fe:a9fe` on IPv6-only VNICs). OCI enforces **IMDSv2** security rules on `/opc/v2/` endpoints:

- **Mandatory authorization header**: Every request to `/opc/v2/` must include `-H "Authorization: Bearer Oracle"`. Requests missing this header are rejected.
- **No proxy forwarding headers**: Requests containing headers such as `X-Forwarded-For`, `Forwarded`, or `X-Forwarded-Host` are denied to prevent server-side request forgery (SSRF) via reverse proxies.
- **Legacy v1 deprecation**: Legacy `/opc/v1/` endpoints are disabled on modern instances and return `404 Not Found` when IMDSv1 is turned off.

| IMDSv2 Endpoint | Information returned |
|---|---|
| `http://169.254.169.254/opc/v2/instance/` | Instance OCID, compartment OCID, AD, fault domain, region, shape, and state |
| `http://169.254.169.254/opc/v2/instance/metadata/` | Custom metadata key-value pairs and `ssh_authorized_keys` |
| `http://169.254.169.254/opc/v2/vnics/` | Attached VNIC IDs, private IPs, MAC addresses, and subnet OCIDs |
| `http://169.254.169.254/opc/v2/identity/` | Instance identity X.509 certificate and intermediate CA bundle |

## Managing SSH keys and connecting safely

When you launch a Linux instance, you supply one or more SSH public keys (`.pub`). OCI injects those keys into `/home/opc/.ssh/authorized_keys` (or `/home/ubuntu/.ssh/authorized_keys` on Ubuntu) during initial boot. If a team member rotates keys or leaves the project after launch, updating the `ssh_authorized_keys` metadata field on a running instance does **not** automatically overwrite `~/.ssh/authorized_keys` on an already-provisioned disk unless an agent or configuration script pulls metadata changes. Instead, an administrator connects with an existing valid key (or via the **Oracle Cloud Agent** / **OCI Bastion** / serial console) to update `~/.ssh/authorized_keys` directly.

For instances placed in **private subnets** with no public IP address, connect through:

1. **OCI Bastion service**: Creates time-limited, IAM-authenticated SSH sessions to private instances using the Bastion plugin on Oracle Cloud Agent (no public bastion VM to patch). You create a Bastion resource in the private subnet's VCN, start a managed SSH or port-forwarding session for a target instance OCID, and connect with a generated SSH command using a short-lived session key.
2. **Site-to-Site VPN or FastConnect**: Connects from your corporate network directly to the instance's private IP over private routing via a Dynamic Routing Gateway (DRG).
3. **Instance Console Connection (Serial Console)**: Provides out-of-band serial console access via SSH key authentication when guest networking or firewall rules lock out standard SSH. After creating a console connection on the instance details page, you establish an SSH tunnel to the regional console endpoint to view boot messages, enter single-user recovery mode, or fix broken `iptables` or `firewalld` rules.

## Inspecting cloud-init logs and repairing boot failures

When a startup script in `user_data` fails to install a package or register the node, inspect the guest logs before tearing down the instance. On Oracle Linux and Ubuntu images, cloud-init writes its execution log to `/var/log/cloud-init-output.log` and detailed stage status to `/var/log/cloud-init.log`. Comparing those logs against the base64-decoded `user_data` returned by IMDSv2 or `oci compute instance get` quickly reveals syntax errors, missing DNS resolution, or blocked egress to yum or apt repositories.

If a bad kernel parameter, corrupted `/etc/fstab`, or blocked firewall prevents SSH from starting at all, follow the OCI boot volume recovery workflow:

1. Stop the broken instance in the Console or via `oci compute instance action --action SOFTSTOP`.
2. Detach its boot volume from the stopped instance.
3. Attach that boot volume as a **paravirtualized** or **iSCSI** data volume to a healthy Linux recovery instance in the same availability domain.
4. Mount the root partition on the recovery instance, repair `/etc/fstab` or `/home/opc/.ssh/authorized_keys`, unmount cleanly, detach the volume, and reattach it as the boot volume on the original instance before starting it again.

```bash
# Create an instance with cloud-init user-data and a 100 GB boot volume
oci compute instance launch \
  --compartment-id ocid1.compartment.oc1..appprod \
  --availability-domain "Uocm:PHX-AD-1" \
  --shape "VM.Standard.E5.Flex" \
  --shape-config '{"ocpus":2,"memoryInGBs":16}' \
  --image-id ocid1.image.oc1.phx.exampleol9 \
  --subnet-id ocid1.subnet.oc1.phx.examplepriv \
  --assign-public-ip false \
  --boot-volume-size-in-gbs 100 \
  --ssh-authorized-keys-file ~/.ssh/id_ed25519.pub \
  --user-data-file ./bootstrap.yaml
```

## Hands-on CLI and metadata verification

Use the read-only lab below to practice the exact sequence used during an access or bootstrap incident: list instances in the application compartment, inspect a specific instance's shape and lifecycle state, and query IMDSv2 from inside the guest host.

```oca-lab
{
  "id": "oci-l-1-1b-instance-metadata-terminal",
  "type": "terminal",
  "title": "Inspect an OCI Compute instance and query IMDSv2",
  "prompt": "Run read-only OCI CLI checks to identify the private app instance, inspect its details, and query IMDSv2 from inside the simulated host.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "promptText": "oci-admin@lab:~$",
  "hostTitle": "OCI CLI and Guest Shell (read-only fixture)",
  "envBadge": "Simulated local fixture",
  "welcome": "Read-only troubleshooting session for compartment ocid1.compartment.oc1..appprod. No live OCI API calls are made.",
  "helpText": "Complete each step in order: list instances in the compartment, fetch the app-node-01 instance record, then query IMDSv2 using the required Oracle header.",
  "commands": {
    "curl -sS http://169.254.169.254/opc/v2/instance/": "HTTP 401 Unauthorized: Missing Authorization: Bearer Oracle header for IMDSv2.",
    "curl -sS -H \"Authorization: Bearer Oracle\" http://169.254.169.254/opc/v1/instance/": "HTTP 404 Not Found: Legacy IMDSv1 endpoint is disabled on this instance."
  },
  "tasks": [
    {
      "id": "oci-list-instances",
      "prompt": "Task 1: List all compute instances in compartment ocid1.compartment.oc1..appprod.",
      "hint": "oci compute instance list --compartment-id ocid1.compartment.oc1..appprod",
      "accept": [
        "^oci\\s+compute\\s+instance\\s+list\\s+(--compartment-id|-c)\\s+ocid1\\.compartment\\.oc1\\.\\.appprod(\\s+--all|\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"availability-domain\": \"Uocm:PHX-AD-1\",\n      \"display-name\": \"app-node-01\",\n      \"fault-domain\": \"FAULT-DOMAIN-2\",\n      \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n      \"lifecycle-state\": \"RUNNING\",\n      \"shape\": \"VM.Standard.E5.Flex\"\n    }\n  ]\n}",
      "success": "The instance list confirms app-node-01 is RUNNING in AD-1, FAULT-DOMAIN-2, using VM.Standard.E5.Flex.",
      "diagnostics": [
        {
          "match": "^oci\\s+compute\\s+instance\\s+list$",
          "why": "oci compute instance list requires --compartment-id (or -c) specifying ocid1.compartment.oc1..appprod."
        },
        {
          "match": "^oci\\s+compute\\s+instance\\s+get",
          "why": "Start by listing instances in the compartment to verify the instance OCID before calling get."
        }
      ]
    },
    {
      "id": "oci-get-instance",
      "prompt": "Task 2: Retrieve full configuration details for instance ocid1.instance.oc1.phx.appnode01.",
      "hint": "oci compute instance get --instance-id ocid1.instance.oc1.phx.appnode01",
      "accept": [
        "^oci\\s+compute\\s+instance\\s+get\\s+--instance-id\\s+ocid1\\.instance\\.oc1\\.phx\\.appnode01(\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": {\n    \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n    \"display-name\": \"app-node-01\",\n    \"lifecycle-state\": \"RUNNING\",\n    \"shape\": \"VM.Standard.E5.Flex\",\n    \"shape-config\": {\"ocpus\": 2.0, \"memory-in-gbs\": 16.0},\n    \"metadata\": {\"user_data\": \"I2Nsb3VkLWNvbmZpZw==\"}\n  }\n}",
      "success": "The instance record confirms 2 OCPUs, 16 GB RAM, and base64-encoded user_data attached at launch.",
      "diagnostics": [
        {
          "match": "^oci\\s+compute\\s+instance\\s+get$",
          "why": "Pass --instance-id ocid1.instance.oc1.phx.appnode01 to retrieve the specific instance record."
        }
      ]
    },
    {
      "id": "oci-imds-v2-check",
      "prompt": "Task 3: Query the IMDSv2 instance metadata endpoint from inside the guest host with the required Bearer header.",
      "hint": "curl -H \"Authorization: Bearer Oracle\" -L http://169.254.169.254/opc/v2/instance/",
      "accept": [
        "^curl\\s+.*-H\\s+[\"']Authorization:\\s*Bearer\\s+Oracle[\"'].*http://169\\.254\\.169\\.254/opc/v2/instance/?$",
        "^curl\\s+.*http://169\\.254\\.169\\.254/opc/v2/instance/?.*-H\\s+[\"']Authorization:\\s*Bearer\\s+Oracle[\"'].*$"
      ],
      "output": "{\n  \"availabilityDomain\": \"Uocm:PHX-AD-1\",\n  \"faultDomain\": \"FAULT-DOMAIN-2\",\n  \"compartmentId\": \"ocid1.compartment.oc1..appprod\",\n  \"displayName\": \"app-node-01\",\n  \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n  \"region\": \"phx\",\n  \"shape\": \"VM.Standard.E5.Flex\",\n  \"state\": \"Running\"\n}",
      "success": "IMDSv2 returned the verified instance identity and placement metadata using the mandatory Bearer Oracle authorization header.",
      "diagnostics": [
        {
          "match": "169\\.254\\.169\\.254/opc/v1",
          "why": "Use /opc/v2/instance/ rather than the legacy /opc/v1 path, which is disabled on IMDSv2-enforced instances."
        },
        {
          "match": "^curl\\s+.*169\\.254\\.169\\.254",
          "why": "IMDSv2 rejects requests without -H \"Authorization: Bearer Oracle\"."
        }
      ]
    }
  ]
}
```

:::exam-lens Boot volume and metadata exam checks
On `1Z0-1072-26`, expect questions that test three practical behaviors together: `Authorization: Bearer Oracle` on `169.254.169.254/opc/v2/` for metadata retrieval, the default `opc` or `ubuntu` login user over SSH or Bastion, and detaching a preserved boot volume to repair a misconfigured OS disk on a recovery instance.
:::
