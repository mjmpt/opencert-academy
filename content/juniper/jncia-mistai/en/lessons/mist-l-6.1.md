---
id: mist-l-6.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-6.1]
lang: en
title: "Location-based Services: Mist vBLE, asset visibility, and engagement"
summary: "Mist patented virtual Bluetooth LE antenna array architecture, machine-learning location estimation, Asset Visibility, and vBLE User Engagement."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/location-introduction/
    title: "Location Introduction (Mist Documentation)"
    checked: 2026-12-08
    expect: ["virtual beacons", "Mist SDK"]
  - url: https://www.mist.com/documentation/location-how-it-works/
    title: "Location How It Works (Mist Documentation)"
    checked: 2026-12-08
    expect: ["eight unique directional antennas", "intercept"]
  - url: https://www.mist.com/documentation/asset-tracking/
    title: "Asset Tracking (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Asset Visibility", "vBLE Engagement", "listen mode"]
  - url: https://www.mist.com/documentation/virtual-beacons/
    title: "Virtual Beacons (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Virtual beacons", "immediate/near/far"]
  - url: https://www.mist.com/documentation/enable-bluetooth-services-per-site/
    title: "Enable Bluetooth Services per Site (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Engagement", "Asset Visibility"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional hospital wants two location capabilities across its main medical building without bolting hundreds of battery-powered Bluetooth beacons onto walls and replacing batteries every year. First, biomedical staff lose time every shift hunting for infusion pumps and mobile ultrasound carts across three wings. Second, patients arriving with the hospital's iOS or Android mobile app need indoor turn-by-turn wayfinding and automatic check-in notifications when they enter specific clinic waiting rooms. You need to explain how Juniper Mist's Virtual Bluetooth LE (vBLE) array works without physical beacons or RF calibration surveys, and how **Asset Visibility** and **vBLE User Engagement** differ in licensing, AP radio behavior, and client setup.

## What you need to know

### Mist vBLE architecture and machine learning

Traditional indoor location systems relied either on coarse Wi-Fi RSSI trilateration or on physical battery-operated BLE beacons that required manual placement, reprogramming, and battery maintenance. Juniper Mist embeds a patented **Virtual Bluetooth LE (vBLE)** antenna array directly inside Mist APs (and dedicated BT11 BLE beacons).

How Mist vBLE calculates location:

- **Directional multi-beam array**: Unlike single-antenna BLE designs, Mist uses a single transmitter driving **eight unique directional antennas**. Each directional beam produces a probability surface, and the Mist Cloud combines all probability surfaces to pinpoint the most likely coordinates on a scaled floorplan.
- **Unsupervised machine learning without site surveys**: For each directional beam and device type, Mist continuously derives two path-loss constants: **path loss exponent (`ple`)** and **intercept** (expected signal strength at 1 meter from the antenna), accounting for AP orientation and ceiling height. As devices move, ML updates individualized path-loss formulas per mobile model (such as iPhone vs Android tablet) automatically, eliminating periodic BLE calibration surveys.
- **Site enablement**: Bluetooth services are enabled per site (`Enable Bluetooth Services`) once licensed, and can be disabled on individual APs if required. Note that **Engagement** and **Asset Visibility** are **two separate subscriptions**.

### vBLE User Engagement and Virtual Beacons

**vBLE User Engagement** delivers indoor blue-dot wayfinding, proximity messaging, and dwell analytics for mobile devices running an application integrated with the **Mist SDK** (iOS or Android).

- **How it works**: The Mist AP's vBLE array operates in **transmit mode**, broadcasting directional BLE signals. The mobile app's Mist SDK collects BLE RSSI readings plus mobile phone sensor data and sends them to the Mist Cloud every second while the user moves.
- **Virtual Beacons (vBeacons)**: Instead of mounting physical hardware beacons, admins place unlimited software **Virtual Beacons** anywhere on a floorplan (`Location > Live View > Beacons and Zones`) or automate them via REST API (for example, creating a 3 PM conference room beacon and replacing it at 5 PM for the next session).
- **Proximity callbacks**: When a user's app enters a vBeacon's configured range (**immediate**, **near**, or **far**), the Mist SDK fires a notification callback (`onNotificationReceived` on Android, `didReceiveNotificationMessage` on iOS) to display a lock-screen or in-app message.

### Asset Visibility

**Asset Visibility** locates and monitors physical equipment, Wi-Fi clients, and BLE-tagged assets (medical pumps, wheelchairs, warehouse pallets, hospital beds) on floorplans and across defined **Zones**.

- **How it works**: Mist APs operate in **listen mode** to receive periodic BLE advertisement "chirps" from third-party BLE tags (such as Blue Vision, Kontakt.io, or Radius Networks tags). Mist recommends configuring tags above **100 ms** chirp intervals and **0 dBm** transmit power, balancing update responsiveness against tag battery life.
- **Combined mode**: If a site enables **both** Asset Visibility and vBLE Engagement, the AP array splits time as a **part-time transmitter and part-time listener**; if Asset Visibility is the primary or sole use case, running in **listen mode** avoids unnecessary BLE transmissions.
- **Live View and automation**: In `Location > Live View`, admins inspect named assets, current zone placement, **Location History**, and **RF Glasses** debugging overlays. In production deployments, organizations pull zone transitions and tag coordinates programmatically using Mist **APIs and Webhooks** (`location` / `BLE Asset RSSI` topics).
- **Important phone caveat**: Turning on Bluetooth on a standard smartphone does **not** make the phone broadcast as a BLE tag; phones actively receive unless a third-party app explicitly configures them to transmit BLE advertisements.

## How it works in practice

Configure both Asset Visibility and vBLE User Engagement for the hospital's main wing:

Step 1: Verify the organization holds both **Asset Visibility** and **Engagement** subscriptions (`Organization > Subscriptions`), upload scaled floorplan images under `Location > Live View`, place APs accurately with ceiling height and orientation, and check **Enable Bluetooth Services** in Site Configuration.

Step 2: Configure the biomedical team's BLE asset tags at `> 100 ms` chirp intervals and `0 dBm` power, map tag MAC addresses to asset names (for example `Pump-ICU-04`), define `ICU-Wing` and `Storage-Bay` zones in Live View, and verify tag visibility with `Location History` and `RF Glasses`.

Step 3: Create a Virtual Beacon for the Cardiology Waiting Room via UI (`Location > Live View > Beacons and Zones`) or query/manage vBeacons via the Mist REST API:

```bash
# Create a Virtual Beacon for Cardiology check-in via Mist REST API
curl -sS -X POST \
  -H "Authorization: Token ${MIST_ORG_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Cardiology-Check-In",
    "message": "Welcome to Cardiology. Tap to complete mobile check-in.",
    "url": "https://hospital.example.org/checkin",
    "power": 18,
    "power_mode": "custom",
    "map_id": "a4386034-a10f-461a-99ef-33bc478b02a8",
    "x_m": 42.5,
    "y_m": 18.2
  }' \
  "https://api.mist.com/api/v1/sites/${MIST_SITE_ID}/vbeacons"
```

```json
// Example vBeacon stats record returned by GET /api/v1/sites/:site_id/stats/vbeacons
{
  "name": "Cardiology-Check-In",
  "uuid": "00000000-0000-1000-8000-000000000000",
  "major": 0,
  "minor": 0,
  "message": "Welcome to Cardiology. Tap to complete mobile check-in.",
  "power": 18,
  "power_mode": "custom",
  "x_m": 42.5,
  "y_m": 18.2
}
```

Step 4: Subscribe an asset-management webhook to receive real-time BLE asset zone updates without polling the dashboard.

### vBLE User Engagement vs Asset Visibility

| Dimension | vBLE User Engagement | Asset Visibility |
|---|---|---|
| Primary goal | Mobile wayfinding, proximity alerts, engagement analytics | Locating tagged physical assets & Wi-Fi/BLE clients |
| AP vBLE array mode | Transmit mode (broadcasts directional BLE beams) | Listen mode (or part-time listener/transmitter if combined) |
| Client / tag requirement | Mobile app integrating the **Mist SDK** | Physical BLE asset tags (>100 ms interval, 0 dBm recommended) |
| Key configuration items | Virtual Beacons (vBeacons), `immediate`/`near`/`far` zones | Named BLE assets, Zones, Location History, RF Glasses |
| Subscription | Dedicated Engagement subscription | Dedicated Asset Visibility subscription |

## Common pitfalls

- **Assuming one BLE subscription covers both Asset Visibility and User Engagement.** Mist licenses **Engagement** and **Asset Visibility** as two separate subscriptions.
- **Expecting employee or visitor smartphones with Bluetooth turned on to show up as tracked BLE asset tags.** Phones receive BLE by default and do not advertise like BLE asset tags unless a specialized app makes them transmit.
- **Installing physical battery beacons alongside Mist APs for vBeacon messaging.** Mist's vBLE array and software Virtual Beacons replace physical battery beacons and can be created, moved, or deleted dynamically via the dashboard or REST API.
- **Running manual periodic BLE calibration walks whenever furniture or partitions move.** Mist's machine learning continuously updates per-device `ple` and `intercept` path-loss models automatically.
- **Relying on manual `Live View` inspection instead of APIs/Webhooks for production asset tracking.** Live View and `RF Glasses` are great for validation and debugging, while production workflows use Mist APIs and Webhooks.

## Exam focus

- Explain Mist's **vBLE antenna array** (single transmitter driving eight unique directional antennas), probability surfaces, and unsupervised ML (`ple` path loss exponent and `intercept` at 1 meter) without calibration surveys.
- Contrast **vBLE User Engagement** (AP transmits, Mist SDK on mobile app sends RSSI + sensor telemetry every second, Virtual Beacons with `immediate`/`near`/`far` proximity) and **Asset Visibility** (AP listens for BLE tag chirps, zones, location history, RF Glasses).
- Know that **Engagement** and **Asset Visibility** require separate subscriptions and change the AP array's transmit/listen behavior.
- Remember that standard phones with Bluetooth enabled do not act as advertising BLE tags without an app explicitly transmitting.

## Summary

- Mist APs integrate an 8-beam directional vBLE antenna array and ML path-loss modeling (`ple` and `intercept`) to locate devices without battery beacons or site surveys.
- Engagement and Asset Visibility are licensed separately and control whether the AP array transmits, listens, or splits time between both modes.
- vBLE User Engagement uses the Mist SDK in mobile apps and software Virtual Beacons (`immediate`/`near`/`far`) for wayfinding and proximity notifications.
- Asset Visibility tracks BLE asset tags (recommended >100 ms interval, 0 dBm) across floorplan zones using Live View, RF Glasses, APIs, and Webhooks.
