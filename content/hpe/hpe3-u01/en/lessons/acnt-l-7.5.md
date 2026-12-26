---
id: acnt-l-7.5
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-7.5]
lang: en
title: "Deploying a WLAN with the Central wizard"
summary: "Wizards sequence site, SSID, security, VLAN and activation. Security method follows the user group requirement. VLAN mapping decides client addressing and policy reach. Review before activation protects the change window. Verification proves association, addressing and reachability."
origin: ai-draft
sources:
  - url: https://developer.arubanetworks.com/central/docs/wlan-configurations.md
    title: "WLAN Configurations workflows for Classic Central (HPE)"
    checked: 2026-12-10
    expect: ["UI wizard"]
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-10
    expect: ["Wireless LAN"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-12-10
    expect: ["Wi-Fi 6"]
  - url: https://standards.ieee.org/ieee/802.1Q/6047/
    title: "IEEE 802.1Q, Virtual Bridged Local Area Networks (IEEE)"
    checked: 2026-12-10
    expect: ["Virtual Bridged Local Area Networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A technician must stand up a staff WLAN at a new branch before Monday trading. Devices are claimed and assigned, but no wireless network exists yet. The cloud wizard walks through stages in a fixed order, and rushing to the SSID name before site and security decisions are settled creates a network nobody can join securely. The staged flow, followed slowly, produces a working and documented WLAN in one sitting.
:::

:::predict WLAN deployment prompt: A client joins BranchStaff successfully but receives an address from the guest subnet. Which deployment setting is the strongest first suspect?
Check the SSID to VLAN mapping and the AP uplink trunk allowance. Association proves the radio and authentication path, not correct client network placement.
:::


## What you need to know

### Wizard stages in order

Vendor provisioning wizards sequence decisions so later stages inherit earlier answers. A typical Aruba Central WLAN creation flow moves through selecting the site and devices, naming the wireless network or SSID, choosing band and radio settings, applying security methods, assigning the network to VLANs for client traffic, setting client and application policies, scheduling or activating the change, and reviewing a summary before commit. Exact screens vary by release and platform generation, so the exam tests stage logic rather than button names. The logic is dependency order. Site decides which APs receive the WLAN. SSID identity decides what clients search for. Security decides how clients authenticate. VLAN mapping decides where client traffic lands on the wired network. Activation decides when the push reaches APs. Skipping ahead breaks inheritance, for example configuring security before knowing whether the site needs certificate based or password based access.

### SSID and security decisions

The SSID is the visible network name clients select, and naming discipline avoids confusion with neighbouring networks and legacy convenience names. Security method selection dominates the join experience. Open networks suit captive guest portals with isolation. Pre shared key modes suit small internal uses with passphrase governance. Enterprise 802.1X modes suit organisations with directory backed or certificate backed identity, which is the professional default for staff WLANs. Band choices follow: 5 GHz for capacity where clients support it, 2.4 GHz for range and legacy reach, 6 GHz where WiFi 6E or 7 clients exist. The exam may present a requirement sentence, such as staff devices authenticate against company accounts and guests reach the internet only, expecting enterprise security for staff and a separate guest SSID mapped to a guest VLAN. Matching SSID, security and VLAN per user group is the design core that the wizard stages enforce.

### VLAN mapping and client addressing

Wireless clients land on wired VLANs through the AP uplink design. The wizard VLAN assignment says which site VLAN carries a given SSID traffic, affecting DHCP scopes, gateway choices and inter VLAN policy exactly as wired VLAN design does. Staff SSID traffic lands in the staff VLAN with directory reachability. Guest SSID traffic lands in an isolated guest VLAN routed to the internet and denied internal destinations. AP uplinks must trunk the mapped VLANs to switches while management stays consistent with site design. After activation, clients receive addresses from the correct scope, proving the mapping end to end. Exam stems test the mapping sentence directly: clients associate but receive wrong subnet addresses, pointing at VLAN assignment on the SSID or uplink trunk allowed lists. Wireless deployment is wired design plus radio settings, and the wizard order reflects that truth by placing VLAN mapping before activation.

### Activation, verification and handover

Staged wizards end with review and scheduled or immediate activation across selected devices. Verification follows the management rhythm used throughout this course: confirm APs report the new WLAN, associate a test client, confirm the expected SSID appears, authenticate with the intended method, receive an address in the correct VLAN subnet, reach the gateway, then reach an application appropriate to that user group. Documentation closes the change: SSID name, band settings, security method summary without secrets, VLAN mapping, site scope and activation time recorded in the ticket. Rollback thinking belongs in the review stage, noting which prior WLAN definition returns if verification fails. Exam items may ask for the next wizard stage given a partially completed flow, or the verification that proves a stage worked. Answer with stage order and evidence, the same pairing discipline as switch configuration, now applied through a cloud console.

## How it works in practice

The branch staff WLAN is created stage by stage. The notes mirror wizard order, with the verification belonging to each stage recorded beside it.

```text
Wizard run (new branch staff WLAN)
 Stage 1 Site and devices: Branch-04 APs selected
   verify: claimed APs listed under the site
 Stage 2 SSID: BranchStaff, 5 GHz preferred, 2.4 GHz on
   verify: name matches the naming standard
 Stage 3 Security: enterprise 802.1X for staff accounts
   verify: authentication method matches requirement
 Stage 4 VLAN mapping: staff SSID -> VLAN 10 (staff subnet)
   verify: site trunk allows VLAN 10, DHCP scope exists
 Stage 5 Review and activate: push to Branch-04 APs
   verify: test client joins, gets staff address,
           reaches gateway, reaches file service
Guest WLAN (separate run): portal security,
 VLAN 40 internet only, same verification pattern
```

Following stage order produced a joinable staff network whose clients landed in the correct subnet on the first test. The guest network followed as a separate deliberate run rather than an afterthought checkbox, keeping its isolation policy explicit. Wizard discipline is really dependency discipline with a graphical interface: site before SSID, security before activation, mapping before verification claims. Radio settings inside the wizard deserve the same staged care. Choosing bands and channel widths at the SSID stage interacts with the site channel plan set elsewhere in the platform, so a wide channel selected casually can undo careful reuse planning. Review the combined result before activation, not each screen in isolation.

### Comparison

| Stage | Decision made | Proof it worked |
| --- | --- | --- |
| Site and devices | Which APs receive this WLAN | APs listed managed under the site |
| SSID and bands | Visible name and radio bands offered | Test client sees the SSID |
| Security | Open, key based or enterprise access | Intended authentication succeeds |
| VLAN mapping | Wired subnet carrying client traffic | Client address in the expected scope |
| Review and activate | Scope and timing of the push | Per AP status after activation |
| Verification | End to end client test | Gateway and application reachability |

Stages inherit decisions in order. Verification evidence belongs to each stage, not only to the final test.

:::warning Common pitfalls
- Creating an SSID before choosing the site and devices that receive it.
- Selecting open security for a staff network that needs authenticated access.
- Mapping the SSID to a VLAN the uplink trunk does not allow.
- Activating without a review of scope, devices and timing.
- Declaring success on association alone without address and application tests.
:::

:::exam-lens Exam focus
- Order wizard stages by decision dependency.
- Match SSID, security method and VLAN per user group.
- Verify each stage with its own evidence.
- Close with client address, gateway and application tests.
:::

### Evidence review: wrong client subnet
The BranchStaff client completes enterprise authentication and associates to the expected AP. Its DHCP lease, however, belongs to the guest range. The DHCP server is responding, so a total DHCP outage is unlikely. The strongest candidates are an incorrect SSID VLAN assignment or a trunk that omits the staff VLAN and falls back according to the site design. Compare the intended mapping in the reviewed wizard summary, the AP uplink allowed VLAN list, and the lease gateway. A second client on another AP helps establish whether the fault is site wide or limited to one uplink. Correct the smallest confirmed mismatch in an approved change window, then repeat association, authentication, address, gateway and application checks. A successful join alone is not acceptance evidence for a WLAN deployment.

## Summary

- Wizards sequence site, SSID, security, VLAN and activation.
- Security method follows the user group requirement.
- VLAN mapping decides client addressing and policy reach.
- Review before activation protects the change window.
- Verification proves association, addressing and reachability.
