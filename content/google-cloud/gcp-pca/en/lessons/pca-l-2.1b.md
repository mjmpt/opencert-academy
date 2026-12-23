---
id: pca-l-2.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.1]
lang: en
title: "Network security and VPC design: firewalls, Cloud Armor, Cloud NAT and private access"
summary: "How to protect Google Cloud networks: VPC design for internet and private access, Cloud NAT, Private Google Access, hierarchical and network firewall policies, Cloud NGFW intrusion prevention, Cloud Armor and secure administrative access."
origin: ai-draft
sources:
  - url: https://cloud.google.com/firewall/docs/firewall-policies-overview
    title: "Firewall policies overview"
    checked: 2026-11-24
    expect: ["firewall polic"]
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks"
    checked: 2026-11-24
    expect: ["vpc"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-11-24
    expect: ["load balancer"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview"
    checked: 2026-11-24
    expect: ["identity-aware proxy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security audit restricts egress and shields public apps with Cloud Armor
A health-tech startup passed its first penetration test with findings: several VMs have external IP addresses with SSH open to the internet, the public web app has no protection against application-layer attacks, backend VMs download updates directly from the internet with public IPs, and firewall rules differ between projects because each team writes its own. The startup handles patient data, so the architect must redesign network security before the next audit.
:::

## Harden VPCs with firewalls, Cloud Armor, Cloud NAT, and Private Google Access

### Internet exposure

- **External IP addresses** should exist only on load balancers and the few resources that must be reachable from the internet. Backend VMs, GKE nodes and databases use internal IPs.
- An organization policy (`compute.vmExternalIpAccess`) can restrict which VMs may have external IPs.
- **Cloud Load Balancing** with Google Cloud Armor is the front door for web applications.

### Outbound access without public IPs

- **Cloud NAT** gives VMs and GKE nodes without external IPs outbound internet access (for updates, external APIs) through managed NAT, with static outbound IPs if partners need allowlists. It does not allow unsolicited inbound connections.
- **Private Google Access** lets internal-only VMs reach Google APIs and services (Cloud Storage, BigQuery) without public IPs.
- **Private Service Connect** endpoints give private access to Google APIs and published services through internal IPs.

### Firewalls

- **Hierarchical firewall policies** at the organization and folders enforce baseline rules everywhere (for example deny SSH from the internet, allow health check ranges).
- **Global and regional network firewall policies** apply rules to VPC networks, with targets by **secure tags** or service accounts rather than IP lists.
- **Cloud Next Generation Firewall (Cloud NGFW)** tiers add features such as FQDN and geolocation objects, threat intelligence lists and, in the Enterprise tier, **intrusion prevention** with Layer 7 inspection.
- **Firewall Rules Logging** and Firewall Insights help find unused or overly broad rules.

### Edge protection

**Google Cloud Armor** attaches security policies to external load balancers: preconfigured WAF rules (for example for SQL injection and cross-site scripting), rate limiting, IP and geo rules, bot management and adaptive protection that detects layer 7 DDoS patterns. Network-level DDoS protection is built into Google's edge for traffic through its load balancers.

### Secure administrative access

**Identity-Aware Proxy (IAP)** TCP forwarding lets administrators reach SSH and RDP on internal VMs after IAM authentication, without public IPs or bastion VMs. Firewall rules only need to allow IAP's IP range. Combined with OS Login, access is tied to individual identities and logged.

### Data exfiltration controls

For sensitive data, **VPC Service Controls** create service perimeters around Google-managed services (BigQuery, Cloud Storage), so data cannot be copied to projects outside the perimeter even with valid credentials. This is covered in the security lessons, but it is part of network design for regulated workloads.

### Reviewing and maintaining firewall policies

Firewall rules grow over time, and old broad rules are a common audit finding. Build a review into operations:

- Turn on **Firewall Rules Logging** for rules that allow sensitive traffic and for deny rules, so you can see what is used and what is blocked.
- Use **Firewall Insights** to find rules with no hits, shadowed rules (covered by an earlier rule) and overly permissive rules.
- Give every rule a description with its purpose, owner and ticket reference, and remove rules whose owner cannot be found after a review cycle.
- Manage firewall policies as code (Terraform) so changes are reviewed in pull requests and history is kept.
- Test the effect of changes with **Connectivity Tests** in Network Intelligence Center, which simulate whether a packet would be allowed between two endpoints before you change production.

A quarterly review that removes unused rules keeps the policy readable and reduces the risk that an old exception opens a path an attacker can use.

```oca-lab
{
  "id": "pca-l-2-1b-vpc-firewall",
  "type": "policy",
  "evaluation": "first-match",
  "title": "VPC firewall rule check (first-match)",
  "prompt": "Allow HTTPS (443) from internet and health checks from 130.211.0.0/22 while blocking SSH (22) from the public internet.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "rules": [
    {
      "id": "deny-ssh-public",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "vpc/app-vms",
      "enabled": false
    },
    {
      "id": "allow-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "vpc/web-lb",
      "enabled": true
    },
    {
      "id": "allow-hc",
      "effect": "ALLOW",
      "subject": "gcp_hc",
      "action": "tcp:8080",
      "resource": "vpc/app-vms",
      "enabled": true
    },
    {
      "id": "allow-ssh-broad",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "vpc/app-vms",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Internet client reaches HTTPS on web-lb",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "vpc/web-lb",
      "expect": "ALLOW",
      "explain": "HTTPS traffic matches allow-https."
    },
    {
      "label": "Load balancer health check probes app-vms:8080",
      "subject": "gcp_hc",
      "action": "tcp:8080",
      "resource": "vpc/app-vms",
      "expect": "ALLOW",
      "explain": "Health check probes match allow-hc."
    },
    {
      "label": "Internet client attempts SSH on app-vms:22",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "vpc/app-vms",
      "expect": "DENY",
      "explain": "Enable deny-ssh-public above allow-ssh-broad (first-match)."
    }
  ]
}
```

## Separate public ingress from private outbound access

The architect's redesign:

1. **Remove external IPs**: an organization policy denies external IPs on VMs except for an approved list (none needed after the redesign).
2. **Outbound**: Cloud NAT on each region's router for update downloads; Private Google Access on all subnets.
3. **Admin access**: IAP TCP forwarding with OS Login; a hierarchical rule allows TCP 22 and 3389 only from the IAP range `35.235.240.0/20` and denies them from everywhere else.
4. **Firewall policy model**: a hierarchical policy at the organization for baseline denies, a global network firewall policy per Shared VPC with rules targeting secure tags (`app=web`, `app=api`, `app=db`).
5. **Web front end**: global external Application Load Balancer with a Cloud Armor policy using preconfigured WAF rules, rate limiting per client IP and adaptive protection.
6. **IPS**: Cloud NGFW Enterprise inspection for traffic between the web and API tiers.
7. **Perimeter**: VPC Service Controls around projects that store patient data.

Hierarchical firewall rule for admin access through IAP:

```bash
gcloud compute firewall-policies rules create 1000 \
  --firewall-policy=org-baseline --organization=123456789012 \
  --direction=INGRESS --action=allow --layer4-configs=tcp:22,tcp:3389 \
  --src-ip-ranges=35.235.240.0/20 --description="Allow IAP TCP forwarding"
gcloud compute firewall-policies rules create 1100 \
  --firewall-policy=org-baseline --organization=123456789012 \
  --direction=INGRESS --action=deny --layer4-configs=tcp:22,tcp:3389 \
  --src-ip-ranges=0.0.0.0/0 --description="Deny SSH and RDP from anywhere else"
```

An administrator connects with `gcloud compute ssh vm-api-1 --tunnel-through-iap`, authenticated by IAM and logged.

Enable VPC Flow Logs and firewall rule logging on critical subnets so network security teams can verify blocked attempts and tune least-privilege rules quickly.

:::predict How do private GCE instances download OS patches without receiving external IP addresses?
Cloud NAT provides outbound-only internet translation while Private Google Access routes calls to Google APIs over internal paths.
:::

:::warning Avoid assigning public IP addresses to backend database or app VMs
- **Public IPs for outbound updates.** Use Cloud NAT and Private Google Access.
- **Bastion VMs with public SSH.** They are a target. Use IAP TCP forwarding.
- **Rules based on IP lists for workloads.** They break as instances change. Use secure tags or service accounts.
- **Project-by-project firewall rules for baselines.** Teams drift apart. Use hierarchical policies.
- **No WAF on public apps.** Network firewalls do not stop application attacks. Use Cloud Armor.
- **Relying on network controls alone for data.** Valid credentials can still copy data out. Add VPC Service Controls and IAM.

- **Allowing all egress by default.** Malware and data leaks use outbound paths. Restrict egress to required destinations with FQDN rules where possible.
:::

:::exam-lens Combine hierarchical firewalls, Cloud Armor WAF, and private egress
- Design internet exposure through load balancers and remove unnecessary external IPs.
- Use Cloud NAT, Private Google Access and Private Service Connect for private outbound and API access.
- Apply hierarchical and network firewall policies, secure tags and Cloud NGFW features.
- Protect web apps with Cloud Armor and use IAP for administrative access.

Key takeaways:

- Only load balancers should face the internet; everything else uses internal IPs.
- Cloud NAT and Private Google Access give outbound and API access without public IPs.
- Hierarchical policies enforce baselines; network policies and secure tags control workload traffic.
- Cloud Armor protects applications at the edge; Cloud NGFW adds inspection inside.
- IAP gives identity-based admin access without bastions.
- Review firewall policies regularly with logging and Firewall Insights.
:::
