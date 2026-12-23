---
id: ace-l-2.3b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: en
title: "Firewall rules, routes and Cloud NAT"
summary: "Control traffic with VPC firewall rules and tags or service accounts, understand routing, and give private VMs outbound access with Cloud NAT."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/firewalls
    title: "VPC firewall rules (Google Cloud)"
    checked: 2026-11-23
    expect: ["implied", "priority"]
  - url: https://cloud.google.com/vpc/docs/routes
    title: "Routes (Google Cloud)"
    checked: 2026-11-23
    expect: ["routes"]
  - url: https://cloud.google.com/nat/docs/overview
    title: "Cloud NAT overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud nat"]
  - url: https://cloud.google.com/vpc/docs/using-firewalls
    title: "Use VPC firewall rules (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud compute firewall-rules create"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A web tier in `app-eu4` must accept HTTPS from the internet through a load balancer, the database tier must accept connections only from the web tier, and administrators must reach VMs without public IPs. The private VMs also need to download OS updates. A security review found a rule that allows SSH from `0.0.0.0/0`. You rebuild the rules and add outbound access.
:::

## Firewall evaluation, routes and Cloud NAT

### VPC firewall rules

VPC firewall rules allow or deny traffic to and from VM interfaces. They are **stateful**: when a connection is allowed in one direction, replies are allowed automatically. Each rule has a direction (ingress or egress), a priority from 0 to 65535 (lower number wins), an action (allow or deny), a target (which VMs the rule applies to), a source or destination, and protocols and ports.

Every VPC has two **implied rules** that you cannot delete: allow all egress, and deny all ingress, both at the lowest priority (65535). So by default VMs can reach out and nothing can reach in until you add allow rules. New projects with the `default` network also include rules such as `default-allow-ssh` and `default-allow-icmp`, which most teams remove.

**Targets** can be all instances in the network, instances with a specific **network tag**, or instances running as a specific **service account**. Service accounts are stronger than tags because only people with the right IAM permission can change which account a VM uses, while anyone who can edit a VM can change its tags. Sources can be IP ranges, tags or service accounts.

Firewall rules apply at the VM level, in the VPC. For rules shared across many projects, **firewall policies** can be attached to the organization or folders (hierarchical policies) or to a VPC, and they can use tag-like secure tags. Rule evaluation order: hierarchical policies, then VPC rules and network policies as configured, then the implied rules.

### Routes

A **route** says where to send packets for a destination range. Every VPC has a **system-generated default route** to the internet gateway (`0.0.0.0/0`) and a **subnet route** for each subnet that makes internal traffic work. You can add **custom static routes**, for example to send traffic to a network virtual appliance, and **dynamic routes** learned through Cloud Router and BGP from VPN or Interconnect. The most specific destination wins, and priority breaks ties. Deleting the default route removes internet access for VMs that use it, which is a documented way to isolate a network.

### Cloud NAT

A VM without an external IP cannot reach the internet for updates or external APIs. **Cloud NAT** provides outbound network address translation through a **Cloud Router**, with no VM in the data path. It lets private VMs and GKE nodes start outbound connections, but it does not allow unsolicited inbound connections from the internet. Cloud NAT is regional and applies to chosen subnets or all of them. It does not handle traffic to Google APIs when Private Google Access is on, because that traffic uses internal routes.

### Admin access without public IPs

**Identity-Aware Proxy (IAP) TCP forwarding** lets administrators reach SSH and RDP on private VMs after IAP checks their identity. The firewall must allow ingress from the IAP range `35.235.240.0/20` on the port. OS Login ties SSH access to IAM roles instead of manually managed keys.

## Trace ingress, egress and private outbound traffic

Remove the dangerous rule and create the targeted ones:

```bash
gcloud compute firewall-rules delete allow-ssh-anywhere -q

# HTTPS from Google Front Ends and health check ranges to web VMs (load balancer ranges)
gcloud compute firewall-rules create allow-lb-to-web \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:443 \
  --source-ranges=130.211.0.0/22,35.191.0.0/16 \
  --target-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Web tier to database tier only
gcloud compute firewall-rules create allow-web-to-db \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:5432 \
  --source-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com \
  --target-service-accounts=db-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Admin access through IAP
gcloud compute firewall-rules create allow-iap-ssh \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 --target-tags=admin-ssh
```

Connect through IAP:

```bash
gcloud compute ssh web-tool --zone=europe-west4-a --tunnel-through-iap
```

Give private VMs outbound access with a router and NAT gateway:

```bash
gcloud compute routers create nat-router --network=retail-vpc --region=europe-west4
gcloud compute routers nats create nat-eu4 --router=nat-router --region=europe-west4 \
  --auto-allocate-nat-external-ips --nat-all-subnet-ip-ranges --enable-logging
```

Test and debug. The **Connectivity Tests** tool analyses reachability by configuration without sending packets, and firewall rules logging records matches:

```bash
gcloud compute firewall-rules update allow-web-to-db --enable-logging
gcloud network-management connectivity-tests create web-to-db \
  --source-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1 \
  --destination-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/db-1 \
  --destination-port=5432 --protocol=TCP
```

### Rule priority example

| Priority | Direction | Action | Match | Result |
|---|---|---|---|---|
| 1000 | Ingress | Allow | tcp:443 from LB ranges | Web VMs reachable |
| 900 | Ingress | Deny | tcp:443 from 203.0.113.0/24 | Blocked, overrides priority 1000 |
| 65535 | Ingress | Deny | all (implied) | Everything else blocked |

The lower number wins, so the deny at 900 beats the allow at 1000 for that range.

The Terraform equivalent of one rule is `google_compute_firewall` with `allow { protocol = "tcp" ports = ["5432"] }`, `source_service_accounts` and `target_service_accounts`.

### Diagnosing a blocked connection

When the web tier cannot reach the database, work from the packet's point of view. First confirm both VMs are in the same VPC and that a route exists, which is automatic for subnets in one VPC. Second, list the ingress rules that target the database: does one allow tcp:5432 from the web tier's source (range, tag or service account)? Third, check priorities: a deny with a lower number than your allow wins. Fourth, check whether the destination VM actually listens on the port, because a firewall that allows traffic cannot help a service that is not running. A Connectivity Test covers the first three and reports the exact rule that drops the packet, and firewall rules logging shows live matches in Cloud Logging under the `compute.googleapis.com/firewall` log.

Egress deserves the same care. The implied allow-all egress is often replaced in regulated environments by an explicit deny-all egress rule at low priority plus narrow allows, for example to Google API ranges and the NAT path. If you add a deny egress, remember Private Google Access destinations, the metadata server at 169.254.169.254 and DNS, or VMs will stop booting properly. For an exam scenario that says a VM "cannot download packages", think first of Cloud NAT or a missing external IP, then egress rules, then DNS.

Hierarchical firewall policies add a second layer for security teams. A policy at the organization can allow IAP ranges everywhere and deny known-bad ranges, with a `goto_next` action to hand other traffic to the VPC rules. This lets administrators enforce a baseline without editing rules in every project, while project teams manage the application rules within it.

```oca-lab
{
  "id": "ace-l-2-3b-firewall-policy",
  "type": "policy",
  "title": "VPC Firewall ingress priority and network-tag audit",
  "prompt": "Configure the minimum rules so HTTPS reaches web-tier VMs, SSH works only from the IAP proxy range, and public SSH (0.0.0.0/0) stays denied.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "rules": [
    {
      "id": "fw-allow-https",
      "effect": "ALLOW",
      "subject": "0.0.0.0/0",
      "action": "tcp:443",
      "resource": "tag:web",
      "enabled": true
    },
    {
      "id": "fw-allow-ssh-iap",
      "effect": "ALLOW",
      "subject": "35.235.240.0/20",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": false
    },
    {
      "id": "fw-legacy-ssh-any",
      "effect": "ALLOW",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": true
    },
    {
      "id": "fw-deny-ssh-public",
      "effect": "DENY",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Public client connects on HTTPS 443",
      "subject": "0.0.0.0/0",
      "action": "tcp:443",
      "resource": "tag:web",
      "expect": "ALLOW",
      "explain": "Public HTTPS ingress to web-tagged VMs is allowed."
    },
    {
      "label": "Admin SSH via Identity-Aware Proxy (IAP)",
      "subject": "35.235.240.0/20",
      "action": "tcp:22",
      "resource": "tag:web",
      "expect": "ALLOW",
      "explain": "Enable the IAP range rule (35.235.240.0/20) for secure SSH forwarding."
    },
    {
      "label": "Public internet attempts direct SSH 22",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "expect": "DENY",
      "explain": "Disable the legacy 0.0.0.0/0 SSH rule and block public SSH."
    }
  ]
}
```

## Operational gotchas to watch for

- **Believing the VPC allows all internal traffic by default.** Only the `default` network ships with such a rule. Custom VPCs start with deny ingress.
- **Using tags for security boundaries.** Anyone who can edit an instance can add a tag. Use service accounts for sensitive tiers.
- **Forgetting health check ranges.** A load balancer marks backends unhealthy if probes from `130.211.0.0/22` and `35.191.0.0/16` are blocked.
- **Allowing SSH from the internet.** Use IAP forwarding and OS Login.
- **Expecting Cloud NAT to allow inbound.** It only handles outbound-initiated flows.
- **Same priority for allow and deny.** At equal priority, deny wins, so keep an intentional gap.

:::exam-lens What the exam tests
- Write a rule from requirements: direction, priority, target, source and ports.
- Know the implied rules and the effect of priority.
- Choose service-account targets for stronger isolation than tags.
- Provide outbound access to private VMs with Cloud NAT, and admin access with IAP.
- Use Connectivity Tests and firewall logs to diagnose blocked traffic.
:::
