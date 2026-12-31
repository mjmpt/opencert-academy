---
id: cisa-l-5A9
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A9]
title: "Assess mobile, wireless, and IoT security"
summary: "A field sensor uses wireless connectivity and an old shared credential, while its owner cannot confirm whether the vendor still provides security updates or whether the device can be isolated."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Mobile, Wireless, and Internet-of-Things Devices"]
  - url: https://csrc.nist.gov/pubs/sp/800/213/final
    title: "IoT Device Cybersecurity Guidance for the Federal Government"
    checked: 2026-12-31
    expect: ["IoT device cybersecurity", "acquisition and implementation of IoT devices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A field sensor uses wireless connectivity and an old shared credential. Its owner cannot confirm whether the vendor still provides security updates or whether the device can be isolated. The sensor supports a business process, but it does not appear in the central endpoint inventory.
:::

## Understand device and wireless risk

Mobile, wireless, and Internet of Things (IoT) devices extend information systems beyond traditional managed desktops and servers. They may be portable, physically exposed, vendor-operated, intermittently connected, or difficult to update. Their security depends on the device, application, network, management service, data, and physical environment.

Identify the device population and purpose. Include smartphones, tablets, rugged field equipment, sensors, cameras, controllers, wearables, and other connected products that process or transmit organizational data. Determine who owns them, where they operate, what they connect to, and what business activity depends on them. Unknown devices can bypass normal patching and monitoring.

The field sensor is absent from inventory. Trace procurement, deployment, network registration, vendor support, and data flow. Determine whether it can affect safety, operations, customer information, or other systems. Its small size does not imply low risk if a compromised device can alter measurements or serve as a bridge to a trusted network.

## Evaluate mobile device management

Review enrollment, ownership model, configuration, application controls, encryption, authentication, remote access, updates, and loss response. Distinguish organization-owned devices from personally owned devices because management and privacy expectations may differ. Confirm that users understand the rules and that exceptions are documented.

Mobile management should allow administrators to identify compliance status and take proportionate action. Check whether stale devices, unsupported operating systems, rooted or jailbroken devices, and missing management profiles are detected. Determine how access changes when a device is lost, an employee leaves, or a supplier engagement ends.

Evaluate how organizational and personal information are separated where relevant. Review remote wipe scope and approval, backup behavior, local storage, and support access. Controls should reduce exposure while respecting applicable privacy and labor requirements. An organization should not claim a device is managed merely because a management application is installed.

## Review wireless access and segmentation

Map wireless networks, access points, authentication methods, guest access, administrative paths, and connections to wired resources. Confirm that business, guest, operational technology, and device networks are separated where the risk analysis requires it. Test representative paths or review technical evidence to verify that separation is enforced.

Review how network credentials and device identities are provisioned, changed, and revoked. Shared credentials make attribution and selective removal difficult. Determine whether legacy devices support stronger authentication or whether compensating network restrictions and monitoring are in place. Avoid assuming that a hidden network name or physical remoteness provides meaningful security.

Wireless monitoring should identify unauthorized access points, unusual connections, and policy violations according to the environment. Determine who reviews alerts and what response is possible. Field environments may have limited bandwidth or intermittent connectivity, so central monitoring gaps should be understood and addressed with practical safeguards.

## Assess IoT lifecycle and supplier support

IoT devices often have long service lives and constrained update mechanisms. Review secure procurement requirements, supported configuration, update delivery, vulnerability reporting, end-of-support notices, and replacement planning. Confirm that the organization knows who is responsible for firmware and how updates are tested and deployed.

Examine device identity, default settings, credentials, interfaces, ports, services, and remote administration. Determine whether devices can be uniquely identified and whether unnecessary functions are disabled. The auditor should inspect actual configuration or trusted evidence rather than rely only on a product brochure.

Supplier dependencies may include cloud dashboards, mobile apps, update servers, data processing, and support access. Review contracts and architecture for data use, incident notice, access, retention, and service termination. A vendor service can become a single point of failure or a route into internal systems. Evaluate how access is monitored and removed.

| Device concern | Evidence | Example audit question |
| --- | --- | --- |
| Inventory | Procurement, network and management records | Does the owner know every connected device? |
| Identity | Credential and provisioning records | Can activity be attributed to one device? |
| Update support | Vendor notices and deployment evidence | What happens when security updates end? |
| Network path | Segmentation rules and connection tests | Can the device reach unrelated systems? |
| Response | Isolation and replacement procedure | Can the organization contain a compromised unit? |

## Test the field sensor scenario

Trace the sensor's identity, network segment, communication destinations, data sensitivity, and operational role. Review credentials and determine whether the vendor can still update the device. Check whether logs reveal configuration changes and whether the sensor can be isolated without causing an unsafe process interruption.

If the device cannot support updates, determine whether management has accepted the risk and applied compensating controls, such as a restricted network path, monitored gateway, or replacement plan. Verify that controls are active. A written exception without a date or accountable owner does not resolve the exposure.

Evaluate whether sensor data is validated before it affects business decisions. A device may transmit plausible but manipulated values. Compare readings, maintenance records, and downstream actions where appropriate. Ensure that incident procedures include preserving evidence and restoring trustworthy measurements.

## Reach a risk-based conclusion

Combine inventory, configuration, wireless, endpoint management, supplier, and operational evidence. Distinguish technical limitations from control failures and management decisions. Report whether device ownership and support are clear, whether access is constrained, and whether monitoring and response can act in time.

For this case, recommendations might establish inventory ownership, replace shared credentials where feasible, restrict the network path, validate update support, and define isolation and replacement procedures. Follow-up should test a device and its actual connections, and confirm the business owner understands the residual risk.

## Plan for device end of life

Device support should be evaluated throughout procurement and operation. Record the vendor's support commitments, update delivery path, expected service life, and replacement trigger. Establish how owners learn that a model or firmware line is no longer supported. For devices that cannot be upgraded, document risk acceptance, network restrictions, monitoring, and a funded plan to retire or replace them.

Test isolation without creating an unsafe business interruption. Identify who can disconnect the device, what process depends on it, and how the team confirms that data remains trustworthy after reconnection. A recovery exercise should include vendor escalation and alternate measurement or manual operations when device failure could affect safety or production.

:::exam-lens Include nontraditional endpoints
Evaluate mobile management, wireless access, device identity, lifecycle support, supplier dependencies, monitoring, and containment. A device is part of the security boundary when it can process data or connect to a business service.
:::
