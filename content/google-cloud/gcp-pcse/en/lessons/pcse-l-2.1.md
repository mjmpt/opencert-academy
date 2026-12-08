---
id: pcse-l-2.1
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-2.1]
lang: en
title: "Designing and configuring perimeter security"
summary: "Protect Google Cloud network perimeters with Cloud NGFW rules and L7 inspection, Identity-Aware Proxy, Cloud Armor WAF, Secure Web Proxy, Certificate Authority Service, Cloud DNSSEC, and API restrictions."
origin: ai-draft
sources:
  - url: https://cloud.google.com/firewall/docs/about-firewalls
    title: "Cloud NGFW overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud ngfw"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["identity-aware proxy"]
  - url: https://cloud.google.com/armor/docs/cloud-armor-overview
    title: "Cloud Armor overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud armor", "waf"]
  - url: https://cloud.google.com/secure-web-proxy/docs/overview
    title: "Secure Web Proxy overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["secure web proxy"]
  - url: https://cloud.google.com/certificate-authority-service/docs/ca-service-overview
    title: "Certificate Authority Service overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["certificate authority service"]
  - url: https://cloud.google.com/dns/docs/dnssec
    title: "DNSSEC overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["dnssec"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A financial services team runs an external customer portal behind a global external Application Load Balancer and an internal admin dashboard on Compute Engine VMs. During a penetration test, the testers report four weaknesses: the public portal lacks OWASP SQL injection and DDoS rate-limiting protection, engineers open SSH port 22 on public IP addresses to administer backend VMs, outbound workloads can fetch arbitrary executables from any internet domain, and internal microservices use self-signed TLS certificates without a managed root of trust. You must build a layered perimeter defense covering ingress, egress, L7 inspection, DNS integrity, certificates, and API surface reduction.

## What you need to know

### Public vs private IP addressing and minimizing exposure

The first perimeter rule on Google Cloud is minimizing public IP exposure:

- **Private RFC 1918 and internal IPs**: Workloads inside a VPC communicate using internal IPv4 addresses without internet exposure. Enforce organization policy `constraints/compute.vmExternalIpAccess` so VMs cannot obtain ephemeral or static external IP addresses unless explicitly exempted.
- **Public IP exposure**: Reserve external IPs strictly for managed perimeter entry points such as external **Application Load Balancers**, Cloud NAT gateways, or VPN endpoints, rather than individual backend VMs.

### Cloud Next Generation Firewall (Cloud NGFW) and L7 inspection

**Cloud NGFW** provides stateful packet filtering and advanced **Layer 7 (application-layer) inspection** across Google Cloud VPCs:

- **Hierarchical firewall policies**: Attached at the Organization or Folder level so security teams enforce baseline deny or `goto_next` rules across all downstream VPCs without project owners overriding them.
- **Global and regional network firewall policies**: Replace legacy VPC firewall rules with policy objects supporting IAM-governed **tags** (`--target-secure-tags`) instead of unverified network tags, plus FQDN objects and geolocation matching.
- **Cloud NGFW Enterprise (Intrusion Prevention Service, IPS)**: Uses `SecurityProfile` and `SecurityProfileGroup` resources to perform deep **Layer 7** inspection (signature-based IPS, threat prevention, and TLS inspection when configured) on east-west, north-south, or internet traffic via firewall endpoints without manually routing packets through third-party NVA appliances.

### Identity-Aware Proxy (IAP)

**Identity-Aware Proxy (IAP)** implements zero-trust application access without a traditional VPN:

- **HTTPS web apps**: Placed in front of Application Load Balancers, App Engine, or Cloud Run. IAP verifies user identity (Google account or Workforce Identity Federation) and evaluates **Access Context Manager** conditions (device posture, IP, geo) before forwarding traffic to the backend. Backend requests include a signed JWT header (`X-Goog-IAP-JWT-Assertion`) so the app can verify IAP authentication.
- **TCP forwarding (SSH and RDP)**: Engineers tunnel SSH or RDP over HTTPS through `35.235.240.0/20` (Google's IAP TCP forwarding range) directly to VMs that have **no external IP address**. Only a firewall rule allowing ingress from `35.235.240.0/20` plus the `roles/iap.tunnelResourceAccessor` IAM permission is required.

### Google Cloud Armor

**Google Cloud Armor** attaches to external Application Load Balancers (and Cloud CDN / Media CDN) at Google's global network edge to block attacks before traffic reaches your VPC:

- **DDoS protection**: Standard provides always-on L3/L4 volumetric and protocol DDoS protection; Cloud Armor Enterprise adds Managed Protection Plus, adaptive protection (ML-based L7 anomaly detection), and DDoS response support.
- **WAF rules**: Preconfigured CEL rulesets protect against OWASP Top 10 threats (SQL injection `sqli-v33-stable`, cross-site scripting `xss-v33-stable`, LFI, RCE).
- **Rate limiting and bot/geo controls**: Throttle abusive IPs or API clients by IP, cookie, header, or ASN, and allow/deny traffic by country code or reCAPTCHA Enterprise tokens.

### Secure Web Proxy

While Cloud Armor protects **ingress** to your applications, **Secure Web Proxy (SWP)** secures **egress** HTTP and HTTPS traffic from VPC workloads to the internet without giving VMs public IPs:

- **FQDN and URL-list filtering**: Allow outbound HTTPS traffic only to approved domains (for example `pypi.org` or `packages.cloud.google.com`) rather than allowing `0.0.0.0/0` on port 443.
- **TLS inspection**: Optional TLS interception lets SWP inspect full URL paths, headers, and HTTP methods inside encrypted outbound HTTPS connections.
- **Identity-aware egress rules**: Match outbound traffic by **source service account** or **secure tag**, not just source CIDR.

### Certificate Authority Service and Cloud DNS security

- **Certificate Authority Service (CAS)**: A scalable, managed private PKI for issuing X.509 certificates to internal microservices, mutual TLS (mTLS) meshes, or Secure Web Proxy TLS inspection. You deploy a **Root CA** (typically offline/long-lived in a DevOps or Enterprise tier pool) and **Subordinate CAs** for daily workload issuance with short lifetimes.
- **Cloud DNS security**: Enable **DNSSEC** on public Cloud DNS managed zones to sign DNS records cryptographically and prevent DNS spoofing or cache poisoning. For private networks, use **Cloud DNS response policies** (DNS firewall) to block known malware or C2 domain lookups and log queries via Cloud DNS logging.

### Continually monitoring and restricting configured APIs

Every enabled Google Cloud API expands your attack surface. Use **Service Usage** (`gcloud services`) and organization policies (`constraints/serviceuser.services` or `constraints/gcp.restrictServiceUsage`) to allowlist only approved APIs per environment, audit enabled APIs continuously, and disable unused services.

### Comparing perimeter security controls

| Control | Traffic direction | Primary layer | Core protection |
|---|---|---|---|
| Cloud Armor | Ingress to external load balancers | L3/L4 and L7 (HTTP/S) | Edge DDoS defense, OWASP WAF, rate limiting, geo blocking |
| Identity-Aware Proxy (IAP) | Ingress from users/admins | L7 (HTTPS) & TCP tunnel | Zero-trust identity + device-aware access; SSH/RDP without public IPs |
| Cloud NGFW + Enterprise | East-west & north-south VPC | L3/L4 and L7 (IPS) | Hierarchical policies, secure tags, FQDN rules, signature-based IPS |
| Secure Web Proxy | Egress to internet | L7 (HTTP/HTTPS) | Domain/URL allowlisting, TLS inspection, service-account-aware egress |
| Certificate Authority Service | Internal / mTLS | PKI / X.509 | Private root and subordinate CAs for mTLS and SWP inspection |
| Cloud DNSSEC & response policies | DNS resolution | DNS | Cryptographic zone signing (public) and malicious domain blocking (private) |

## How it works in practice

You remediate all four penetration-test findings systematically.

First, attach a **Cloud Armor** security policy with OWASP SQLi/XSS WAF rules and IP rate limiting to the customer portal's backend service:

```bash
# Create a Cloud Armor security policy
gcloud compute security-policies create portal-waf-policy \
  --description="WAF and rate limiting for customer portal"

# Add preconfigured WAF rule to block SQL injection
gcloud compute security-policies rules create 1000 \
  --security-policy=portal-waf-policy \
  --expression="evaluatePreconfiguredWaf('sqli-v33-stable')" \
  --action=deny-403

# Add rate-limiting rule (throttle clients exceeding 100 requests per minute)
gcloud compute security-policies rules create 2000 \
  --security-policy=portal-waf-policy \
  --src-ip-ranges="*" \
  --action=throttle \
  --rate-limit-threshold-count=100 \
  --rate-limit-threshold-interval-sec=60 \
  --conform-action=allow \
  --exceed-action=deny-429 \
  --enforce-on-key=IP

# Attach the policy to the external Application Load Balancer backend service
gcloud compute backend-services update portal-backend \
  --security-policy=portal-waf-policy \
  --global
```

Second, eliminate public SSH access on admin VMs by removing their external IP addresses and configuring **IAP TCP forwarding**:

```bash
# Allow SSH only from Google's IAP TCP forwarding IP range
gcloud compute firewall-rules create allow-ssh-from-iap \
  --network=prod-vpc \
  --direction=INGRESS \
  --action=allow \
  --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 \
  --target-tags=iap-ssh

# Grant the ops group IAP tunnel permission on the specific admin VM
gcloud iap web add-iam-policy-binding \
  --resource-type=compute \
  --zone=us-central1-a \
  --instance=admin-bastion-01 \
  --member="group:sec-ops@bank.example" \
  --role="roles/iap.tunnelResourceAccessor"

# Connect securely without an external IP
gcloud compute ssh admin-bastion-01 --zone=us-central1-a --tunnel-through-iap
```

Third, deploy a **Secure Web Proxy** policy in `us-central1` allowing egress only to approved package registries (`pypi.org`) for VMs running the `build-worker` service account, and remove default `0.0.0.0/0` egress access via Cloud NGFW.

Fourth, stand up a **Certificate Authority Service** CA pool (`internal-sub-ca-pool`) in DevOps tier to issue short-lived mTLS certificates for internal services, enable **DNSSEC** on the public Cloud DNS zone (`gcloud dns managed-zones update public-zone --dnssec-state=on`), and restrict enabled project APIs via `constraints/gcp.restrictServiceUsage`.

## Common pitfalls

- **Opening `0.0.0.0/0` on TCP port 22 for SSH instead of using IAP.** Public SSH invites automated brute-force attacks. Always remove external IPs and allow ingress only from `35.235.240.0/20` with `roles/iap.tunnelResourceAccessor`.
- **Enabling Cloud Armor without attaching it to a backend service.** Creating a security policy does nothing until you bind it to the target external load balancer backend service.
- **Using Cloud Armor for outbound VPC egress filtering.** Cloud Armor only inspects inbound traffic hitting external load balancers. Use **Secure Web Proxy** or Cloud NGFW FQDN rules for egress control.
- **Confusing network tags with IAM-governed secure tags in firewall rules.** Any user with `compute.instances.setTags` can attach a legacy network tag to a VM and gain firewall exceptions. Use Cloud NGFW firewall policies with **secure tags** governed by IAM.
- **Skipping WAF preview mode before blocking in production.** Turning on strict OWASP rules (`sqli-v33-stable`) without `--preview` can block legitimate application payloads with false positives. Test in preview mode first and inspect logs.

## Exam focus

- Choose **Cloud Armor** for edge DDoS protection, OWASP WAF filtering, geolocation blocking, and rate limiting on external Application Load Balancers.
- Choose **Identity-Aware Proxy (IAP)** for zero-trust web app access (integrating Access Context Manager) and **IAP TCP forwarding (`35.235.240.0/20`)** for SSH/RDP to private VMs without public IPs.
- Know when to use **Cloud NGFW** (hierarchical policies, secure tags, L7 IPS via firewall endpoints) versus **Secure Web Proxy** (egress HTTP/HTTPS FQDN filtering, TLS inspection, service-account-aware rules).
- Use **Certificate Authority Service** for managed private PKI (mTLS, internal certs), **Cloud DNSSEC** for public zone integrity, and **Service Usage restrictions** to minimize enabled APIs.

## Summary

- Minimize public IP exposure with `compute.vmExternalIpAccess`, reserving external IPs for managed perimeter gateways.
- Cloud Armor provides edge DDoS and L7 WAF defenses for external load balancers, while Secure Web Proxy governs outbound HTTP/HTTPS egress by FQDN and workload identity.
- Identity-Aware Proxy provides identity-aware and device-aware access to web apps and keyless SSH/RDP tunneling over `35.235.240.0/20` to private VMs.
- Cloud NGFW enforces hierarchical firewall policies, IAM-governed secure tags, and L7 IPS inspection.
- Certificate Authority Service, Cloud DNSSEC, and Service Usage API restrictions harden internal trust, name resolution, and service attack surface.
