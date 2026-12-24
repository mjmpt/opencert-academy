---
id: mist-l-1.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-1.1]
lang: en
title: "Juniper Mist cloud-native architecture and AI fundamentals"
summary: "Mist cloud-native microservices architecture, AI and machine learning concepts, regional cloud instances, survivability, and assurance capabilities."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14358
    title: "Mist AI, Associate (JNCIA-MistAI) Certification Overview (HPE Networking)"
    checked: 2026-12-23
    expect: ["JN0-253", "Mist cloud fundamentals"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/ref/firewall-ports-to-open.html
    title: "Juniper Mist Firewall Ports and IP Addresses for Firewall Configuration"
    checked: 2026-12-23
    expect: ["api-ws.eu.mist.com (TCP 443)", "api.eu.mist.com (TCP 443)", "manage.eu.mist.com"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/automation-integration/topics/topic-map/api-endpoint-url-global-regions.html
    title: "API Endpoints and Global Regions (HPE Mist)"
    checked: 2026-12-23
    expect: ["EMEA 02", "manage.gc3.mist.com", "EMEA 03", "manage.ac6.mist.com"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/automation-integration/topics/topic-map/use-postman.html
    title: "Use Postman to Make Your First API Call (HPE Mist)"
    checked: 2026-12-23
    expect: ["Orgs / Sites / getOrgSites", "Error 401", "host"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/api/http/api/orgs/sites/list-org-sites/
    title: "List Org Sites (HPE Mist API Reference)"
    checked: 2026-12-23
    expect: ["List Org Sites"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/task/ap-config-persistence.html
    title: "Enable Configuration Persistence (HPE Mist)"
    checked: 2026-12-23
    expect: ["stores its full configuration on board", "continue providing wireless service"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/concept/access-point-faq.html
    title: "Access Point FAQ (HPE Mist)"
    checked: 2026-12-23
    expect: ["send AP statistics every 2 seconds", "configuration persistence"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-aiops/shared-content/topics/topic-map/wireless-sle.html
    title: "Wireless Service-Level Expectations (HPE Mist)"
    checked: 2026-12-23
    expect: ["Monitor > Service Levels", "Time to Connect", "Success Rate"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/topic-map/wireless-network-overview.html
    title: "Overview of HPE Mist Networking Wi-Fi Assurance"
    checked: 2026-12-23
    expect: ["microservices architecture", "machine-learning (ML)"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/marvis/mist-aiops/topics/concept/marvis-vna.html
    title: "Marvis Virtual Network Assistant Overview (HPE Mist)"
    checked: 2026-12-23
    expect: ["Conversational Assistant", "actionable insights"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Retail architecture review ticket

An enterprise retail group runs 180 stores on aging on-premises wireless controllers. Every firmware upgrade requires a weekend maintenance window, and when a controller pair fills its state table during holiday traffic, stores go dark together. Helpdesk staff spend hours pulling CLI logs after users complain that Wi-Fi "felt slow" two days earlier. Management opens an architecture review ticket asking how moving to Juniper Mist Cloud changes controller scaling, outage survival when a store loses its internet circuit, and reactive troubleshooting. You need to explain the Mist cloud-native microservices model, where AI and machine learning sit in the pipeline, which regional cloud instance fits a multinational footprint, and what happens to store Wi-Fi if the WAN drops.

## Mist cloud architecture, AI, and survivability

### Microservices versus controllers and first-generation clouds

Traditional enterprise wireless deployments rely on physical or virtual WLAN controllers. Controllers scale in fixed hardware steps, couple the control plane and data plane tightly, and force disruptive upgrade windows because a single monolithic software image serves every site. First-generation cloud WLAN tools moved management to virtualized servers in the cloud, yet still ran monolithic software stacks that behaved like virtual controllers hosted off-site.

Juniper Mist is built on a **cloud-native microservices architecture** using containers. Each platform capability runs as an independent service: radio resource management, location calculation, telemetry ingestion, client state tracking, and configuration management scale independently based on demand. Because services are decoupled, Mist can update platform services independently of the AP data path. A cloud service update is not the same operation as changing AP firmware or WLAN configuration, so the change record should identify which layer is changing and what client impact is expected.

### Regional Mist Cloud instances

Juniper Mist operates multiple regional cloud instances so organizations can keep management traffic and telemetry near their physical sites or satisfy data-residency policies. When you create an account on the global sign-in page, you choose a region, and each cloud instance has its own admin portal, API host, and WebSocket endpoint:

- **Americas**: Global 01 (`manage.mist.com`), Global 02 (`manage.gc1.mist.com`), Global 03 (`manage.ac2.mist.com`), Global 04 (`manage.gc2.mist.com`), Global 05 (`manage.gc4.mist.com`), and USGov 01.
- **EMEA**: EMEA 01 (`manage.eu.mist.com`), EMEA 02 (`manage.gc3.mist.com`), EMEA 03 (`manage.ac6.mist.com`), and EMEA 04 (`manage.gc6.mist.com`).
- **APAC**: APAC 01 (`manage.ac5.mist.com`) and APAC 02 (`manage.gc5.mist.com`).

Your email address and active cloud name appear at the top of the UI and in the browser tab so admins managing multiple regions know which cloud they are viewing. If an account only belongs to one cloud, the global sign-in page sends the user straight there after remembering their email.

### AI concepts and machine learning in Mist

Artificial Intelligence (AI) in networking means systems that infer root causes, predict user experience degradation, and automate operational decisions instead of forcing engineers to correlate raw syslog lines by hand. Machine Learning (ML) is the data-driven subset of AI where algorithms learn baselines and patterns directly from large volumes of telemetry rather than relying solely on static rules.

In Juniper Mist, AI and ML rely on three foundations:

1. **Telemetry collection**: Mist APs send statistics to Mist Cloud at two-second intervals. Other managed devices contribute their own operational data. The time series gives the service a recent view of client and infrastructure behavior; it does not mean every symptom is automatically caused or resolved by AI.
2. **Analysis and service levels**: Under `Monitor > Service Levels`, an operator can examine wireless SLEs for a selected site and time range. A poor Time to Connect result is a starting point for checking association, authorization, DHCP, and internet-service evidence. Compare the affected site and time range with a known-good period before changing RF or authentication settings.
3. **Assistance and automation**: Marvis provides conversational queries and recommended troubleshooting actions. Radio Resource Management can use observed conditions to support channel and power decisions. Treat an automated recommendation as evidence to assess against site constraints and change control, not as permission to bypass validation.

### Benefits of cloud-based management and local survivability

Cloud management removes on-premises controller sizing, hardware lifecycle replacements, and per-site management appliances. Administrators use a shared portal and documented APIs for configuration and monitoring. The API host is regional, and an API token still has an authorization scope. A successful portal sign-in does not prove that a token is authorized for every organization or site.

A common worry during cloud migration is what happens when a branch WAN link fails. Configuration persistence and ordinary cloud connectivity are separate concerns. With persistence enabled, an AP stores its full configuration on board and can reboot from that saved configuration when it cannot reach Mist Cloud. Without it, the AP stores only critical information such as a static IP; after power loss, it must reach the cloud to retrieve the full configuration. This does not make every cloud-dependent operation available during an outage, so test the local forwarding and authentication design separately.

### Mist Cloud capabilities and use cases

The Mist platform applies one shared AI engine and microservices cloud across multiple enterprise networking domains:

- **Wi-Fi Assurance**: Automates wireless operations, RRM, Service-Level Expectations (SLEs), and dynamic packet captures.
- **Wired Assurance**: Brings Day 0 onboarding, Day 1 template configuration, and Day 2 switch telemetry and SLEs to Juniper EX and QFX switches.
- **WAN Assurance**: Monitors and manages Juniper SRX and Session Smart Router (SSR) SD-WAN edges with application-level link visibility.
- **Routing Assurance**: Extends AIOps observability to enterprise routing infrastructure.
- **Access Assurance**: Provides cloud-native Network Access Control (NAC) using RadSec, 802.1X, MAB, and Multi-PSK.
- **Marvis VNA**: Surfaces proactive Marvis Actions, conversational troubleshooting, and Marvis Minis synthetic testing.
- **Location-based Services**: Uses directional Virtual Bluetooth LE (vBLE) arrays in Mist APs for Asset Visibility and mobile User Engagement without battery beacons.
- **Open Programmability**: Exposes every dashboard action through RESTful APIs, WebSockets, and Webhooks.

## Pilot verification: region, service levels, and persistence

To answer the architecture ticket, you map the retail group's stores into regional Mist clouds, check cloud reachability from a pilot store, verify AP Config Persistence, and test API access against the chosen regional cloud host.

Step 1: Confirm the Mist organization’s cloud region from the portal address bar before choosing an API host. The portal and API host use corresponding names: for example, `manage.eu.mist.com` maps to `api.eu.mist.com`, while `manage.gc3.mist.com` maps to `api.gc3.mist.com`. Do not infer the region only from a store’s physical location; use the organization’s actual portal region and applicable residency requirements.

Step 2: Verify that the pilot store firewall permits outbound TCP 443 to the selected regional portal, API, and WebSocket endpoints. For the EMEA 01 pilot, the current firewall reference lists `manage.eu.mist.com`, `api.eu.mist.com`, and `api-ws.eu.mist.com`. Resolve them from the management VLAN and test the API TLS handshake; do not approve a firewall request from a hostname copied from a different region:

```bash
# Check DNS and TLS reachability to EMEA 01 Mist Cloud endpoints
dig +short manage.eu.mist.com
dig +short api.eu.mist.com
dig +short api-ws.eu.mist.com

# Verify the chain and hostname on port 443 from the store
set -o pipefail
openssl s_client -connect api.eu.mist.com:443 -servername api.eu.mist.com \
  -verify_hostname api.eu.mist.com -verify_return_error </dev/null 2>/dev/null | \
  grep -E "Verify return code|subject="
```

Step 3: For the pilot store, open `Organization > Site Configuration`, select the site, and review `AP Config Persistence`. Enable it only under the approved change plan, then confirm the setting was saved. The feature keeps the AP’s last known configuration available for a reboot without cloud reachability; it does not replace WAN redundancy or local DHCP, DNS, authentication, and switching checks. Record a controlled outage test that verifies the AP comes back with the expected WLAN configuration and that client traffic reaches only the approved local services.

Step 4: In `Monitor > Service Levels`, select the pilot site, a fixed 24-hour window, and the Time to Connect SLE. Record the success rate and inspect the classifier for any affected clients. Compare the same weekday and business-hour range after the approved change; a higher success rate is evidence of improvement, while a changed sample size or a different client mix means the comparison needs qualification. Do not change several WLAN settings at once, because that removes the ability to attribute the result.

Step 5: Verify the read-only sites endpoint with an authorized organization token and the organization ID from the same regional portal. The following is a live command pattern; replace the environment variables with approved values, and never paste a token into a lesson, ticket, or shell history:

```bash
# Read organization sites on the regional Mist API host with an authorized token
set -o pipefail
curl --fail-with-body -sS -H "Authorization: Token ${MIST_ORG_TOKEN}" \
  "https://api.eu.mist.com/api/v1/orgs/${MIST_ORG_ID}/sites?limit=100&page=1" | jq '.[] | {id, name, timezone}'
```

In this example, `GET` is a read operation and the route is the endpoint-specific plural path `/api/v1/orgs/{org_id}/sites`. A response is an array of site records; the `id`, `name`, and `timezone` fields let an operator check that the expected site is in the expected organization. An empty array is a valid result for an organization with no sites or a scope mismatch, so check the organization ID and portal region before concluding that onboarding data is missing. A `401` points to authentication, while `403` or `404` requires checking token scope, organization ID, and regional host. Do not retry by changing organization IDs at random.

### Read-only regional API check

The console below is a synthetic fixture. It does not contact a Mist organization and contains no live credential. Its output models the documented `GET /api/v1/orgs/{org_id}/sites` response shape. The command shown here uses the fixture’s EMEA 01 host and approved training org ID. The environment variable is a placeholder for an authorized token in a real deployment; the browser fixture never sends it over the network.

```bash
curl --fail-with-body -sS -H "Authorization: Token ${MIST_ORG_TOKEN}" \
  "https://api.eu.mist.com/api/v1/orgs/6b61b119-0cf0-4ed8-b668-4ba78a1cf042/sites?limit=100&page=1"
```

First compare the portal region with the API hostname, then inspect the returned IDs and time zone before marking the clinic site present.

```oca-lab
{
  "id": "mist-l-1-1-sites-read",
  "type": "terminal",
  "title": "Read-only Mist organization site check",
  "prompt": "Verify the EMEA 01 host and read the sites for the approved clinic organization. The fixture is synthetic and read-only.",
  "trademark": "Synthetic browser API fixture based on HPE Mist public API documentation. Juniper Networks and HPE are trademarks of their respective owners. OpenCert Academy is not affiliated with or endorsed by HPE.",
  "hostTitle": "operator@mist-api-lab: ~ (read-only fixture)",
  "envBadge": "Synthetic API response, no cloud connection",
  "promptText": "[operator@mist-api-lab ~]$",
  "cwd": "/home/operator",
  "welcome": "Synthetic Mist API fixture. Confirm region and organization scope before interpreting the site list.",
  "helpText": "Use Hint for the current read-only task. This fixture never sends a network request or displays a credential.",
  "tasks": [
    {
      "id": "mist-sites-emea-read",
      "prompt": "Use the documented plural sites route on the EMEA 01 API host and the approved clinic org ID. Inspect the returned site names and time zones.",
      "hint": "curl --fail-with-body -sS -H \"Authorization: Token ${MIST_ORG_TOKEN}\" \"https://api.eu.mist.com/api/v1/orgs/6b61b119-0cf0-4ed8-b668-4ba78a1cf042/sites?limit=100&page=1\"",
      "accept": [
        "^curl\\s+--fail-with-body\\s+-sS\\s+-H\\s+[\"]Authorization: Token \\$\\{MIST_ORG_TOKEN\\}[\"]\\s+[\"]https://api\\.eu\\.mist\\.com/api/v1/orgs/6b61b119-0cf0-4ed8-b668-4ba78a1cf042/sites\\?limit=100&page=1[\"]$"
      ],
      "output": "[\n  {\n    \"id\": \"0a1f72c8-1abc-4f16-86a8-ec6f63e2d17a\",\n    \"name\": \"Clinic-North\",\n    \"org_id\": \"6b61b119-0cf0-4ed8-b668-4ba78a1cf042\",\n    \"timezone\": \"Europe/Paris\"\n  },\n  {\n    \"id\": \"91b76ec4-cd38-4691-8a77-1bbf0d375250\",\n    \"name\": \"Clinic-South\",\n    \"org_id\": \"6b61b119-0cf0-4ed8-b668-4ba78a1cf042\",\n    \"timezone\": \"Europe/Madrid\"\n  }\n]",
      "success": "The synthetic GET returned two clinic sites with the expected org_id and time zones. The check is read-only and the fixture did not contact Mist Cloud.",
      "diagnostics": [
        { "match": "^curl\\s+.*https://api\\.mist\\.com/.*$", "why": "This fixture is scoped to EMEA 01. Global 01 uses a different API host; select the endpoint that matches the organization's portal region." },
        { "match": "^curl\\s+.*https://api\\.(gc1|ac2|gc2|gc4|gc3|ac6|gc6|ac5|gc5|gc7)\\.mist\\.com/.*$", "why": "This fixture is scoped to EMEA 01. Match the API host to the organization's portal region before interpreting a response." },
        { "match": "^curl\\s+.*api\\.eu\\.mist\\.com/api/v1/orgs/77777777-7777-4777-8777-777777777777/sites.*$", "why": "This synthetic request uses a different org_id. Use only the approved clinic organization ID in this fixture; do not probe unrelated organizations." },
        { "match": "^curl\\s+.*(-X\\s+(POST|PUT|DELETE)|--data(-binary)?).*", "why": "This exercise is a read-only GET. Remove state-changing method or request-body options." },
        { "match": "^curl\\s+.*api\\.eu\\.mist\\.com/api/v1/orgs/6b61b119-0cf0-4ed8-b668-4ba78a1cf042/site(\\?|$).*", "why": "The current endpoint reference documents the plural route /sites. Check the path before reading the result." }
      ]
    }
  ]
}
```

### Architecture comparison

| Attribute | On-premises controller | First-generation cloud WLAN | Juniper Mist Cloud |
|---|---|---|---|
| Control plane architecture | Hardware/VM appliance pair | Monolithic cloud server | Containerized microservices |
| Feature & bug-fix upgrades | Planned downtime windows | Batch server maintenance | Cloud services can be updated independently of the AP data path |
| Telemetry model | Periodic SNMP polling | Periodic controller stats | AP statistics sent at two-second intervals plus other telemetry |
| Troubleshooting model | Manual CLI and log review | Static threshold alerts | Service-level measurements, classifiers, and Marvis assistance |
| Survivability during WAN loss | Local controller required | AP local bridging if configured | Local bridging + AP Config Persistence |
| Programmability | Partial CLI/SNMP/API | Limited admin endpoints | Documented REST API, WebSocket, and Webhook interfaces for supported operations |

## Architecture risks to rule out

- **Treating a cloud disconnect as proof that all local services still work.** Configuration persistence can let the AP reboot and continue wireless service, but client forwarding, DHCP, authentication, DNS, and guest workflows depend on the local design. Test each required dependency during a controlled pilot.
- **Leaving AP Config Persistence disabled on remote sites.** Without AP Config Persistence enabled, an AP that loses both power and WAN connectivity retains only bootstrap settings (such as a static IP) and cannot serve WLANs until it reaches the Mist Cloud again.
- **Hardcoding `api.mist.com` for every organization worldwide.** Each regional cloud instance has its own portal and API host. Derive the API host from the organization’s actual portal region and use the official endpoint mapping.
- **Treating a service-level result as the root cause.** A classifier narrows the investigation. Compare the site, client group, and time range, then test the suspected association, authorization, DHCP, or internet dependency before changing configuration.
- **Treating Mist Cloud as Wi-Fi only.** The same cloud platform manages wired EX/QFX switches, SRX/SSR WAN edges, routing observability, cloud NAC, and vBLE location services.

## JN0-253 objective checks

- Distinguish Juniper Mist's containerized **microservices** architecture from hardware controllers and monolithic first-generation clouds.
- Explain how AP telemetry, service-level measurements, classifiers, and Marvis assistance can help operators investigate client experience.
- Know the regional Mist Cloud instances (Americas, EMEA, APAC) and how account selection works.
- Explain **AP Config Persistence** and local survivability behavior during WAN or power outages.
- Map Mist Cloud services (Wi-Fi Assurance, Wired Assurance, WAN Assurance, Routing Assurance, Access Assurance, Marvis, Location Services) to enterprise use cases.

## Architecture decision summary

- Juniper Mist uses a cloud-native microservices architecture, separating cloud service responsibilities from the AP data path.
- Mist operates multiple regional cloud instances. Match the API host to the actual portal region; current endpoint names include Global 01 through Global 05, EMEA 01 through EMEA 04, and APAC 01 through APAC 03.
- Mist APs send statistics at two-second intervals. Service-level measurements and Marvis troubleshooting help operators investigate client experience with contextual telemetry.
- Enabling AP Config Persistence lets Mist APs retain full configuration across power cycles even when WAN connectivity to the cloud is unavailable.
- One Mist Cloud platform provides wireless, wired, WAN, routing, Access Assurance, location services, and documented APIs for supported operations.
