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

:::brief Scenario
A financial services team runs an external customer portal behind a global external Application Load Balancer and an internal admin dashboard on Compute Engine VMs. During a penetration test, the testers report four weaknesses: the public portal lacks OWASP SQL injection and DDoS rate-limiting protection, engineers open SSH port 22 on public IP addresses to administer backend VMs, outbound workloads can fetch arbitrary executables from any internet domain, and internal microservices use self-signed TLS certificates without a managed root of trust. You must build a layered perimeter defense covering ingress, egress, L7 inspection, DNS integrity, certificates, and API surface reduction.
:::

:::predict An admin VM has no external IP, its VPC firewall allows TCP 22 only from `35.235.240.0/20`, the administrator's IAP tunnel succeeds, but the guest login is denied; the administrator can still open the internal operations web app through IAP. Which next check directly fits the failure boundary?
Check the VM guest login path, including the administrator's OS Login or approved guest account configuration and required login permissions. The successful tunnel shows the IAP and network path are working, while the separate web app access does not prove guest OS login is configured. Do not widen the firewall or add a public IP.
:::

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

:::warning Common pitfalls
- **Opening `0.0.0.0/0` on TCP port 22 for SSH instead of using IAP.** Public SSH invites automated brute-force attacks. Always remove external IPs and allow ingress only from `35.235.240.0/20` with `roles/iap.tunnelResourceAccessor`.
- **Enabling Cloud Armor without attaching it to a backend service.** Creating a security policy does nothing until you bind it to the target external load balancer backend service.
- **Using Cloud Armor for outbound VPC egress filtering.** Cloud Armor only inspects inbound traffic hitting external load balancers. Use **Secure Web Proxy** or Cloud NGFW FQDN rules for egress control.
- **Confusing network tags with IAM-governed secure tags in firewall rules.** Any user with `compute.instances.setTags` can attach a legacy network tag to a VM and gain firewall exceptions. Use Cloud NGFW firewall policies with **secure tags** governed by IAM.
- **Skipping WAF preview mode before blocking in production.** Turning on strict OWASP rules (`sqli-v33-stable`) without `--preview` can block legitimate application payloads with false positives. Test in preview mode first and inspect logs.
:::

:::exam-lens Exam focus
- Choose **Cloud Armor** for edge DDoS protection, OWASP WAF filtering, geolocation blocking, and rate limiting on external Application Load Balancers.
- Choose **Identity-Aware Proxy (IAP)** for zero-trust web app access (integrating Access Context Manager) and **IAP TCP forwarding (`35.235.240.0/20`)** for SSH/RDP to private VMs without public IPs.
- Know when to use **Cloud NGFW** (hierarchical policies, secure tags, L7 IPS via firewall endpoints) versus **Secure Web Proxy** (egress HTTP/HTTPS FQDN filtering, TLS inspection, service-account-aware rules).
- Use **Certificate Authority Service** for managed private PKI (mTLS, internal certs), **Cloud DNSSEC** for public zone integrity, and **Service Usage restrictions** to minimize enabled APIs.
:::

## Summary

### Triage the perimeter from observed traffic

The support ticket reports two separate symptoms: customers see bursts of rejected HTTPS requests at the portal, and administrators need access to private virtual machines. A third finding is that build workers can reach unapproved external package destinations. These symptoms cross distinct enforcement points. Start with request logs and the resource path. Identify whether the portal request reached the external load balancer backend, whether the administrator is accessing a web application or opening an SSH tunnel, and whether the build worker's destination is HTTP or HTTPS. A single perimeter product cannot cover every path.

For a portal request, inspect the Cloud Armor security policy attached to the relevant backend service and review its matched rule and preview or enforcement outcome. A policy object that is not attached does not protect the backend. A rate limit may also treat many users behind one corporate NAT as one source, so compare the observed key and request distribution with the business pattern before increasing or decreasing a threshold. A WAF match can be a real malicious request or a legitimate payload that resembles a rule signature. Preserve the log evidence, test a narrow preview adjustment where supported, and obtain application owner validation before changing production enforcement.

For administrator access, distinguish an identity-aware web app request from a TCP connection to a VM. IAP access to a web application and IAP TCP forwarding solve different access paths. For a private VM, verify that the instance has no unnecessary external address, that the firewall permits the IAP TCP forwarding source range on the required port, and that the user has the required tunnel and VM login permissions. If a tunnel opens but login fails, the cause may be guest OS identity configuration rather than the network path. Do not open SSH broadly to test a suspected IAM issue.

For build egress, Cloud Armor is not the appropriate control because it protects supported load balancer traffic. Secure Web Proxy can apply HTTP and HTTPS destination controls, including workload identity conditions in supported configurations. Cloud NGFW is relevant for network firewall policy and supported layer 7 inspection. Determine whether the destination is a domain, an IP, or a non-HTTP protocol, then choose the control that sees that traffic. Certificate Authority Service supports private certificate issuance and DNSSEC protects DNS response integrity; neither is an egress filtering substitute. Organization policy can reduce exposed service surface but does not inspect each request.

Every change needs a validation path. For a WAF update, test representative application requests and inspect backend health. For IAP, test from an authorized administrator identity and confirm an unauthorized identity remains denied. For egress, verify that the required package registry succeeds and an unapproved destination is denied in the intended enforcement point. Keep logs, policy version, affected resources, approver, and rollback step with the change record. This separates a routing or health problem from an authorization problem and avoids broad exceptions that hide the actual cause.



```oca-lab
{
  "id": "pcse-21-perimeter-triage-branch",
  "type": "branch",
  "title": "Triage perimeter access and egress",
  "start": "portal",
  "nodes": {
    "portal": {
      "prompt": "A customer portal reports rejected requests after a policy change. The external load balancer is healthy, and Cloud Armor logs show a specific rule matched the requests. What is the next safe diagnostic step?",
      "choices": [
        {"label": "Disable every security policy rule and leave the backend exposed", "verdict": "avoid", "outcome": "The rejection symptom may disappear while unrelated protections are removed.", "explain": "A broad disablement destroys the evidence boundary and removes controls that did not match the reported requests."},
        {"label": "Review matched request samples with the application owner and validate a narrow preview adjustment", "verdict": "best", "outcome": "The team can distinguish a false positive from an unwanted request before enforcement changes.", "explain": "The healthy backend and matching rule focus investigation on the policy decision. A narrow, reviewed preview change preserves useful evidence and limits impact.", "next": "egress"}
      ]
    },
    "egress": {
      "prompt": "Build workers can reach an unapproved HTTPS package host. Cloud Armor has no matching inbound load balancer event for these connections. Which control should the network team assess?",
      "choices": [
        {"label": "Assess Secure Web Proxy policy for the worker identity and approved destination set", "verdict": "best", "outcome": "The egress request is evaluated at a control designed for outbound web traffic.", "explain": "The evidence describes outbound HTTPS. Secure Web Proxy is suited to HTTP and HTTPS destination policy, with workload identity conditions in supported configurations."},
        {"label": "Add a Cloud Armor rule to the portal backend and assume it filters worker egress", "verdict": "avoid", "outcome": "The workers' outbound connections remain outside the portal backend policy path.", "explain": "Cloud Armor protects supported load balancer traffic. A backend policy does not govern unrelated outbound connections from build workers."}
      ]
    }
  }
}
```

- Minimize public IP exposure with `compute.vmExternalIpAccess`, reserving external IPs for managed perimeter gateways.
- Cloud Armor provides edge DDoS and L7 WAF defenses for external load balancers, while Secure Web Proxy governs outbound HTTP/HTTPS egress by FQDN and workload identity.
- Identity-Aware Proxy provides identity-aware and device-aware access to web apps and keyless SSH/RDP tunneling over `35.235.240.0/20` to private VMs.
- Cloud NGFW enforces hierarchical firewall policies, IAM-governed secure tags, and L7 IPS inspection.
- Certificate Authority Service, Cloud DNSSEC, and Service Usage API restrictions harden internal trust, name resolution, and service attack surface.
