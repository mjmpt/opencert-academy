---
id: ace-l-3.3b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.3]
lang: en
title: "DNS and load balancer operations"
summary: "Operate load balancers and DNS: backend changes, health check tuning, certificates, Cloud CDN, logging and common failures."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/health-checks
    title: "Health checks overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["health check"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud dns"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["load balancer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
After Friday's release, customers see intermittent 502 errors from the shop. The load balancer shows one backend group as unhealthy, a certificate is due to expire, and the marketing team moved the site to a new IP and complains that some users still reach the old one. You need to read the load balancer's state, fix the cause and handle DNS changes without downtime.
:::

## Operating Cloud DNS and load balancers

### Reading load balancer health

Each backend service shows how many backends are healthy. A backend is marked **unhealthy** when probes fail more often than the **unhealthy threshold**, and healthy again after enough successes. Settings you can tune on a health check:

| Setting | Meaning |
|---|---|
| Check interval | Time between probes from each prober |
| Timeout | How long to wait for a response |
| Healthy threshold | Consecutive successes before marking healthy |
| Unhealthy threshold | Consecutive failures before marking unhealthy |
| Port and request path | What is probed, ideally a real readiness endpoint |

Probes come from Google ranges that the firewall must allow. If **all** backends are unhealthy, a global external Application Load Balancer returns 502 or 503. If only one zone is bad, traffic shifts to healthy backends according to capacity settings.

**Connection draining** (on backend services) gives a removed or unhealthy backend time to finish in-flight requests, up to a number of seconds. It prevents errors during rolling updates.

### Backend and capacity behavior

Backends have **balancing mode** (utilization, rate or connections) and a **capacity**. Traffic is sent to the closest region with capacity, then spills to others. **Session affinity** keeps a client on one backend when the application needs it, at the cost of uneven load. A **timeout** on the backend service controls how long the load balancer waits for a response, and long uploads or reports may need a larger value.

### Certificates

A **Google-managed certificate** is issued and renewed automatically for domains that point to the load balancer, and takes some time to become active after DNS is correct. A **self-managed certificate** requires you to upload new files before expiry. Use **Certificate Manager** to manage many certificates and wildcard cases. Monitoring can alert on days to expiry.

### Cloud CDN and Cloud Armor

**Cloud CDN** caches content at Google edge locations for a backend service or bucket, controlled by cache modes and headers. **Cloud Armor** applies WAF and DDoS rules, rate limits and geo rules at the edge. Both are enabled per backend service.

### DNS operations

In Cloud DNS you edit **record sets** in a **managed zone**. **TTL** (time to live) controls how long resolvers cache an answer. Plan changes: lower the TTL to 60 seconds a day before the change, switch the record, then raise the TTL later. **Routing policies** let you weight or geolocate answers, and failover policies point to a backup when a health check fails. Changes are applied in **transactions** so that several records change together.

## Check health probes, certificates and routing

Find which backends are unhealthy, and why:

```bash
gcloud compute backend-services get-health web-be --global
gcloud compute health-checks describe web-hc
gcloud compute firewall-rules list --filter="allowed.ports:8080" --format="table(name,sourceRanges.list(),targetTags.list())"
```

If the output shows `UNHEALTHY` for every instance in one MIG, compare the probe path with what the new release serves. A release that changed `/healthz` to `/health` would explain it. Fix the health check or the application, then watch recovery:

```bash
gcloud compute health-checks update http web-hc --request-path=/health --unhealthy-threshold=3 --timeout=5s
gcloud compute backend-services update web-be --global --connection-draining-timeout=60
```

Check certificate status and domain validation:

```bash
gcloud compute ssl-certificates describe web-cert --global --format="value(managed.status,managed.domainStatus)"
```

A status of `PROVISIONING` for a long time usually means the DNS record does not yet point to the load balancer's IP. Fix DNS and wait.

Move the site to a new IP with minimal user impact. Lower the TTL, change the record in one transaction, and verify:

```bash
gcloud dns record-sets update shop.retail.example. --zone=retail-zone --type=A --ttl=60 --rrdatas=203.0.113.20
gcloud dns record-sets list --zone=retail-zone --name=shop.retail.example.
dig +short shop.retail.example @ns-cloud-a1.googledomains.com
```

Keep the old IP serving traffic until the old TTL has expired everywhere, which explains users who still arrive at the old address. Enable request logging on the backend service so that you can see response codes and latency per request:

```bash
gcloud compute backend-services update web-be --global --enable-logging --logging-sample-rate=0.5
```

Query the logs for the 502s:

```bash
gcloud logging read 'resource.type="http_load_balancer" AND httpRequest.status=502' --limit=10 --format="value(timestamp,jsonPayload.statusDetails)"
```

The `statusDetails` field names the reason, for example `backend_connection_closed_before_data_sent_to_client` or `failed_to_connect_to_backend`, which separates a crash from a firewall problem.

### Typical symptoms

| Symptom | Likely cause | Fix |
|---|---|---|
| 502 with all backends unhealthy | Health check failing or firewall blocks probes | Check path, port and firewall ranges |
| 502 after idle period | Backend closes keep-alive earlier than the LB | Raise the server keep-alive above the LB timeout |
| 404 from the load balancer | URL map has no matching rule | Fix host or path rule |
| Certificate stuck provisioning | DNS not pointing to the LB | Update A record |
| Users see old site | Cached DNS | Wait for TTL, lower it before changes |

### Capacity and failover behavior to know

A global external Application Load Balancer sends each request to the closest backend with spare capacity, measured against the balancing mode you configured. If you set utilization to 80 percent of a group of three VMs and a zone fails, the load moves to the remaining zones until they reach their configured capacity, then spills to another region. Check that capacity settings allow for a failure, or customers will see errors during an incident that the design should have absorbed. Failover is automatic when health checks fail, while **failover groups** for internal passthrough balancers let you designate backup backends that take traffic when the active set drops below a threshold.

For internal Application Load Balancers, remember the proxy-only subnet and the regional scope. For passthrough Network Load Balancers, the client IP is preserved and return traffic goes straight from the backend, so the backend must accept traffic to the load balancer IP and firewall rules must target the real client ranges. A common exam item contrasts the proxy case, where the backend sees the proxy address and the real client IP arrives in the `X-Forwarded-For` header, with the passthrough case.

## Operational gotchas to watch for

- **Health check on the root page that needs a database.** One database blip removes every backend. Use a light check.
- **Changing DNS with a long TTL.** Rollback takes hours.
- **No logging on the backend service.** You then guess about 5xx causes.
- **Letting a managed certificate lapse by removing the DNS record.** Renewal needs the domain to keep pointing at the load balancer.
- **Session affinity everywhere.** It unbalances load and hides stateful design problems.
- **Removing a backend instantly.** Without connection draining, requests in flight fail.

:::warning Load balancer 502 errors usually point to backends or health checks
When an Application Load Balancer returns HTTP `502` or marks an entire backend pool `UNHEALTHY`, verify firewall rules permit Google Cloud health check probes (`35.191.0.0/16` and `130.211.0.0/22`), check that the backend actually listens on the configured **named port**, and confirm the health check request path returns HTTP `200`.
:::

Check **Cloud DNS** TTL values ahead of cutovers: lower TTLs (for example, 60 seconds) a day before a planned migration so clients pick up new target IPs quickly, then raise them afterward to reduce resolver traffic. Verify **SSL/TLS managed certificate** status stays `ACTIVE` well before DNS points production traffic to a new frontend IP.

:::exam-lens What the exam tests
- Diagnose unhealthy backends from health checks and firewall rules.
- Tune health checks, timeouts and connection draining.
- Understand managed certificate provisioning and DNS dependence.
- Plan DNS changes using TTLs.
- Read load balancer logs to find 5xx causes.
:::
