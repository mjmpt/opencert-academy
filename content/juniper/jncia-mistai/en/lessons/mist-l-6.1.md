---
id: mist-l-6.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-6.1]
lang: en
title: "Mist location services and virtual beacon evidence"
summary: "Distinguish Asset Visibility from Engagement and use a site-scoped read to verify virtual beacon definitions without claiming location accuracy."
origin: ai-draft
sources:
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/location-services/topics/task/add-virtual-beacons.html
    title: "Add virtual beacons"
    checked: 2026-12-23
    expect: ["Location", "Live View"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/location-services/topics/concept/mist-loc-svcs-overview.html
    title: "Mist location services overview"
    checked: 2026-12-23
    expect: ["location"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/automation-integration/topics/task/use-mist-api-reference.html
    title: "Use the Mist API reference"
    checked: 2026-12-23
    expect: ["API reference", "region"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital's mobile application team reports that a check-in prompt is shown at the wrong room. The network team wants to know whether the virtual beacon record exists at the intended floorplan location before involving the app team. A read-only check can confirm the saved definition. It cannot prove that a handset received a proximity event or that the map coordinates match the physical room. Your job is to separate configuration, subscription, and observed location behavior.

## What you need to know

### Two location use cases

Mist location services include **Asset Visibility** and **Engagement**. Asset Visibility helps locate Wi-Fi clients and compatible BLE-tagged assets. Engagement supports app experiences such as wayfinding and proximity messaging through an application integrated with the Mist SDK. They serve different workflows and may require different subscriptions. Check the organization's actual subscription and the site's enabled services before troubleshooting a missing result.

Mist APs provide BLE sensing capabilities used by the location service. A BLE asset tag advertises according to its own configuration; an app-based engagement experience depends on the client app and its integration. Turning on Bluetooth on a phone does not, by itself, make that phone a supported advertising asset tag. Avoid treating the two products as interchangeable or assuming that a visible floorplan object means a client app has received it.

### Virtual beacons are software definitions

A virtual beacon (vBeacon) is a software object placed on a floorplan, rather than a separate battery-powered transmitter. The current workflow is in **Location > Live View**: choose the site and floorplan, then view or manage vBeacons on that map. The object can contain identifiers and placement-related properties. The user-facing app behavior depends on its own supported integration and configuration.

A vBeacon record can be present while its floorplan position is wrong, while a relevant service subscription is absent, or while the mobile app does not consume the intended beacon. A cloud record is not a measurement of handset position. Before claiming a location fault, validate the site and floorplan, inspect the map placement, confirm relevant service entitlements, and obtain client-side evidence from the app owner.

### Read one site's definitions

The official [Juniper Mist API workspace](https://www.postman.com/juniper-mist/mist-systems-s-public-workspace/documentation/sbkq1fm/mist-cloud-apis-2608-1-0?entity=request-224925-84448469-b2a0-4211-b0c1-3f15bfac6056) documents the `getSiteVirtualBeacons` site-scoped read:

```http
GET /api/v1/sites/:site_id/vbeacons
```

Use the API host that matches the real Mist portal region. HPE's API reference explains how to select the regional API endpoint and use the API reference. Do not assume every customer uses the global host. Keep the site ID from the ticket's verified site record, use a read-only credential with access only as broad as the task needs, and avoid putting tokens in shell history or lesson output.

A simulated request, with the host and identifiers clearly replaced, is:

```bash
curl --fail-with-body -sS -H "Authorization: Token ${MIST_READ_TOKEN}" \
  "https://${MIST_API_HOST}/api/v1/sites/${SITE_ID}/vbeacons"
```

Here `MIST_API_HOST` is the regional API hostname for the tenant, `SITE_ID` is the site's UUID, and `MIST_READ_TOKEN` is a protected local environment value. Never use a guessed UUID or copy a real tenant token into a ticket. The endpoint returns the site's virtual beacon collection. A record may include fields such as `uuid`, `major`, `minor`, `name`, `map_id`, `x`, and `y`. Verify the current response schema in the API reference before building an integration around it.

## How it works in practice

The ticket says “the Cardiology prompt appears near Radiology.” Keep the test read-only:

1. Confirm the customer tenant and portal region. Resolve the actual API hostname from that portal, then confirm the site ID from the ticket's site record. Do not substitute a different region or a similarly named test site.
2. In **Location > Live View**, select that site and the intended floorplan. Inspect the vBeacon name and displayed map placement. Record which floorplan was selected.
3. If using the API, issue the documented `GET /api/v1/sites/:site_id/vbeacons` for that site. Inspect only the relevant object's identity and placement fields. A successful response proves that the endpoint returned a definition, not that the app received an event.
4. Compare the returned `map_id` and coordinates with the portal floorplan and the app team's observation. Ask the app team for the test client, app version, time, and observed behavior. Keep the output synthetic in training records.
5. If the record points to another map or an unexpected area, capture the evidence and route a proposed correction through the normal change process. Do not make an edit while doing a verification read.

**Simulated output for training only:**

```json
[
  {
    "uuid": "00000000-0000-4000-8000-000000000001",
    "major": 410,
    "minor": 7,
    "name": "Cardiology-Check-In",
    "map_id": "00000000-0000-4000-8000-000000000002",
    "x": 42.5,
    "y": 18.2
  }
]
```

This output says that the simulated site collection includes one named definition associated with a synthetic map UUID. In the documented collection response, `x` and `y` are pixel coordinates. They still need to be compared with the selected floorplan. This does not prove a real location or successful phone notification.

Separate identity matching from delivery testing. First, match the returned beacon UUID and its major and minor identifiers to the intended beacon shown for the confirmed site. Then compare `map_id` with the floorplan selected in **Location > Live View**. A matching name is insufficient because names can be reused or changed; a matching identifier still does not establish that the object is positioned on the intended room. If the returned `map_id` belongs to another floor, record the returned identifier, selected site, and floorplan evidence. Do not edit the record during the read. Submit a correction through the site's change process, then repeat the same scoped GET and verify the corrected map association in Live View.

A separate client test is needed to evaluate delivery. Ask the application owner to identify the test device, app version, time window, and expected room. Have them observe whether the integrated app receives the intended beacon or prompt while the tester is at the mapped location. Compare that observation with the beacon identity and placement already checked. If the app does not receive it, investigate its Mist SDK integration and relevant service entitlement with the application team. Do not report the API record as proof of SDK delivery, and do not infer delivery failure from a map mismatch alone. These separate checks make the ticket actionable: one verifies the configuration identity, another verifies its map association, and the final one records actual client behavior.

```oca-lab
{
  "id": "mist-l-6-1-vbeacon-read",
  "type": "branch",
  "title": "Verify a virtual beacon without changing it",
  "prompt": "The app team reports a misplaced check-in prompt. Choose the next action for a read-only investigation.",
  "trademark": "HPE and Juniper are trademarks of Hewlett Packard Enterprise and Juniper Networks. OpenCert Academy is independent and is not affiliated with or endorsed by HPE or Juniper Networks.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "You have the confirmed tenant and site. Which API path is the documented site collection read?",
      "choices": [
        {"label": "GET /api/v1/sites/:site_id/vbeacons using the tenant's regional API host", "next": "d2", "verdict": "best", "outcome": "Scoped read selected", "explain": "The documented collection endpoint scopes the read to one site. Resolve the regional host from the actual portal."},
        {"label": "POST to /api/v1/sites/:site_id/vbeacons to check whether the object is present", "verdict": "avoid", "outcome": "Write path selected", "explain": "POST is not the documented read path and can create a resource. Do not use a write operation for evidence gathering."},
        {"label": "GET /api/v1/orgs/:org_id/vbeacons and infer the exact site from the response", "verdict": "avoid", "outcome": "Wrong scope", "explain": "The cited collection is site-scoped. Keep the test tied to the verified site in the ticket."}
      ]
    },
    "d2": {
      "prompt": "The response contains the beacon name, map_id, and coordinates. What can you conclude?",
      "choices": [
        {"label": "A definition was returned; compare its map placement and obtain app-side evidence before claiming delivery", "verdict": "best", "outcome": "Conclusion matches evidence", "explain": "A stored object is not proof of correct physical placement or a client app receiving a proximity event."},
        {"label": "The client definitely received the prompt at the correct physical location", "verdict": "avoid", "outcome": "Claim exceeds evidence", "explain": "The API read establishes definition data only. It does not measure phone location or verify app behavior."}
      ]
    }
  }
}
```

## Troubleshooting decision table

| Observation | Supported conclusion | Next evidence |
|---|---|---|
| GET returns a vBeacon record | A definition is present in the selected site's response | Compare `map_id` and placement in **Location > Live View** |
| No matching record appears | The selected site response did not include that match | Verify site, region, permissions, name, and current API schema |
| Map placement looks correct | Portal depicts the definition at that map location | Test with the app team and capture client/time evidence |
| Client did not show a prompt | A user-visible experience failed | Check app integration, service entitlement, client test, and relevant event evidence |

## Common pitfalls

- **Using a write method to verify a record.** Keep this task to the documented scoped GET.
- **Hardcoding a universal API hostname.** Mist API endpoints are regional; use the portal's region.
- **Treating virtual beacon existence as proof of location accuracy.** Compare the floorplan and app observation.
- **Assuming Asset Visibility and Engagement are the same service.** Confirm the requirement and subscription for the specific use case.
- **Treating simulated values as production output.** The example is fabricated training data.

## Exam focus

Explain the distinct purpose of Asset Visibility and Engagement. Identify **Location > Live View** as the portal place to inspect vBeacons on a selected site and floorplan. Recognize `GET /api/v1/sites/:site_id/vbeacons` as a read of one site's collection, use the customer's regional API host, and avoid extrapolating from record existence to subscription, position accuracy, or app delivery.

## Summary

Virtual beacons are software definitions displayed on a selected floorplan. A site-scoped GET can verify the returned definition, while **Location > Live View** supports map inspection. Neither proves the client's physical position or app behavior. Confirm tenant, region, site, map, service entitlement, and client evidence before reporting a cause. Keep investigation commands read-only and use simulated output in training.
