---
id: netp-l-1.8
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.8]
lang: en
title: "Modern network environments: SDN, SASE, IoT and automation"
summary: "Software-defined networking, infrastructure as code, zero trust, SASE, IoT and operational technology, VXLAN and other trends that change how networks are built."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["software"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-12-23
    expect: ["zero trust"]
  - url: https://www.rfc-editor.org/rfc/rfc6241
    title: "RFC 6241, NETCONF (IETF)"
    checked: 2026-12-23
    expect: ["netconf"]
  - url: https://docs.ansible.com/projects/ansible/latest/playbook_guide/playbooks_checkmode.html
    title: "Validating tasks: check mode and diff mode (Ansible Community Documentation)"
    checked: 2026-12-23
    expect: ["check mode", "diff mode"]
  - url: https://docs.ansible.com/projects/ansible/latest/collections/cisco/ios/ios_config_module.html
    title: "Ansible Cisco IOS configuration module"
    checked: 2026-12-23
    expect: ["Apply templated configuration using content parameter", "set of commands"]
  - url: https://docs.ansible.com/projects/ansible/latest/network/user_guide/platform_ios.html
    title: "Ansible Cisco IOS platform connection settings"
    checked: 2026-12-23
    expect: ["network_cli", "cisco.ios.ios"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Branch rollout automates VLAN policy with SDN and SASE
A retailer opens ten new stores a month. Each store needs a router, Wi-Fi, card readers, cameras and smart shelf sensors. Configuring each site by hand takes a technician a day and produces small differences that cause outages. The head of IT wants new stores to come online from a template, to isolate the card readers from the cameras, and to let store staff reach cloud applications without a VPN to head office. The tools are the "modern network" topics: SDN and automation, zero trust, SASE and IoT segmentation.
:::

## Compare SDN, SD-WAN, SASE, IaC, and segmented IoT networks

### Software-defined networking (SDN)

SDN separates the **control plane** (where decisions are made) from the **data plane** (where packets are forwarded). A **controller** programs the devices through APIs. A third layer is the **management plane** used for configuration. Benefits are central policy, faster change and visibility.

- **Northbound API**: from applications to the controller (often REST).
- **Southbound API**: from the controller to devices (NETCONF, RESTCONF, OpenFlow, gNMI).
- **Overlay and underlay**: the physical IP network is the underlay, tunnels such as VXLAN form the overlay and carry virtual segments. VXLAN uses a 24-bit network identifier (VNI), giving about 16 million segments compared with 4094 VLANs.
- **Data center fabrics** use EVPN with VXLAN. **SD-WAN** applies the same idea to the WAN.

### Infrastructure as code and automation

Configuration is stored as text in version control, reviewed and applied by tools, which gives repeatable and auditable changes.

- **Templates and variables** produce each device's configuration from one source.
- **Orchestration** coordinates many steps across devices. **Automation** performs one task.
- **Tools** include Ansible, Terraform and Python scripts, which talk to devices over SSH, NETCONF or REST APIs. NETCONF (RFC 6241) provides standard operations for retrieving and editing configuration.
- **Data formats**: JSON, YAML and XML.
- **Zero-touch provisioning (ZTP)** lets a new device fetch its configuration and firmware at first boot.
- **Configuration drift** is the gap between the intended and the actual configuration. Compare and remediate it automatically.

### Zero trust architecture

Zero trust assumes no implicit trust based on network location. NIST SP 800-207 describes continuous verification of every access request using identity, device posture and context, with a policy decision point and policy enforcement point for each resource. The goals: least privilege, microsegmentation and no flat internal network. **Zero trust network access (ZTNA)** gives a user access to a specific application instead of the whole network.

### SASE and SSE

**Secure access service edge (SASE)** combines WAN capabilities (SD-WAN) with cloud-delivered security: secure web gateway, cloud access security broker (CASB), ZTNA and firewall as a service. **Security service edge (SSE)** is the security half. Traffic from branches and remote users goes to the nearest provider point of presence instead of hairpinning through headquarters.

### IoT and operational technology

Internet of Things devices (cameras, sensors, smart displays, building controls) are numerous, often have weak security and rarely get updates. Segment them on their own VLAN or SSID with strict allow lists. Common wireless technologies are Zigbee, Z-Wave, Bluetooth Low Energy and Wi-Fi. **Operational technology (OT)** and **SCADA/ICS** systems control physical processes, use special protocols such as Modbus, and need strong isolation from the corporate network.

### Other evolving use cases

- **IPv6 adoption** and **dual stack**.
- **Edge and fog computing** place processing near the data source to reduce latency.
- **5G and private cellular** provide low-latency wireless WAN and campus networks.
- **Network as a service** and **cloud-managed networking** reduce on-premises controllers.
- **Software-defined access** and **NAC** assign users and devices to groups automatically.

### Comparison table

| Approach | Problem it solves | Key idea |
|---|---|---|
| SDN | Slow, inconsistent changes | Central controller and APIs |
| IaC / automation | Manual errors, drift | Config as code in version control |
| Zero trust | Flat internal trust | Verify every request, least privilege |
| SASE | Backhaul and tool sprawl | Cloud-delivered networking and security |
| IoT segmentation | Weak devices | Isolate and restrict by policy |

## Keep legacy OT and IoT endpoints isolated from corporate LANs

The retailer builds a store template.

1. **Variables** file for a store (YAML):

```yaml
store: S0412
wan_ip: 203.0.113.42/30
vlans:
  - { id: 10, name: pos,      subnet: 10.4.12.0/26 }
  - { id: 20, name: cameras,  subnet: 10.4.12.64/26 }
  - { id: 30, name: guest,    subnet: 10.4.12.128/25 }
```

2. A template renders the router and switch configuration, and an automation tool pushes it. A simplified Ansible task:

Use `inventory.yml` to select the IOS XE canary. Supply lab device credentials separately using your inventory settings. This example uses `cisco.ios` 11.7.1 and the `ansible.netcommon` connection collection.

```yaml
stores:
  hosts:
    S0412:
      ansible_host: 192.0.2.12
  vars:
    ansible_connection: ansible.netcommon.network_cli
    ansible_network_os: cisco.ios.ios
```

Save the play as `check.yml` and the short IOS XE configuration below as `templates/store.j2`. This example changes a description. Keep the existing VLAN assignment on the port.

```yaml
- name: Review the POS access port configuration
  hosts: stores
  gather_facts: false
  tasks:
    - name: Compare intended template to the device configuration
      cisco.ios.ios_config:
        content: "{{ lookup('ansible.builtin.template', 'templates/store.j2') }}"
      register: proposed
    - name: Show proposed commands in check mode
      ansible.builtin.debug:
        var: proposed.commands
      when: ansible_check_mode
```

```text
interface GigabitEthernet1/0/20
 description POS checkout
```

3. With **ZTP** the router fetches its file on first boot, so no technician needs to log in.
4. **Segmentation**: firewall rules allow `pos` to reach only the payment gateway on TCP 443, allow `cameras` to reach only the video server, and deny every path between them.
5. **SASE**: store traffic to cloud applications exits locally to the nearest security point of presence, without crossing head office.
6. **Verification** of the intended policy:

```
$ ansible-playbook -i inventory.yml check.yml --limit S0412 --check
changed: [S0412]
ok: [S0412] => {
    "proposed.commands": [
        "interface GigabitEthernet1/0/20",
        "description POS checkout"
    ]
}
```

This simulated result shows the planned configuration commands. The task supports check mode and does not apply the commands in that mode. Add a separate, explicitly configured running-to-intended comparison when the change review requires a before-and-after diff. The retailer opens a ticket for unexpected planned changes.

When a camera was found talking to the Internet, the segmentation made it a one-line fix: add the deny rule on the `cameras` VLAN and push it to all stores in minutes.

When adopting Infrastructure as Code for switch and firewall configs, store templates in version control, validate changes in a lab sandbox, and require peer review before pushing to production fleets.

### Stage an automated rollout and keep a rollback path

For each store rollout, the change request should name the template revision, affected sites, owner, maintenance window, expected VLANs, and recovery commit. A reviewer checks the rendered configuration before it reaches production. Run `ansible-playbook -i inventory.yml check.yml --syntax-check`, then use check mode on one canary store. Restrict changes to the intended interface and review the reported commands before applying anything. Do not use a check run as the only verification. After approval, deploy to the canary, confirm the POS segment can reach the payment gateway on TCP 443, confirm cameras reach only their recorder, and test that the two zones cannot reach one another. Check controller health and device configuration after the push. If an unexpected route or broad allow rule appears, stop the batch and restore the last reviewed template through the normal change process. Expand the rollout in small groups only after the canary passes. Keep the diff, test results, approval, and rollback revision with the ticket so later stores use the same validated baseline.

:::predict Which architectural shift separates the control plane from the data plane for centralized programming?
Software-defined networking (SDN) centralizes control-plane policy decisions while forwarding devices execute high-speed data-plane rules.
:::

:::warning Avoid connecting unmanaged IoT sensors directly to user or server VLANs
- **Automating a bad design.** Automation multiplies mistakes as quickly as it multiplies good changes. Test in a lab or with check mode first.
- **Treating zero trust as one product.** It is a strategy built from identity, device posture, segmentation and monitoring.
- **Leaving IoT on the main VLAN.** One compromised camera then reaches the point-of-sale network.
- **Exposing the controller.** An SDN controller with a weak password controls the whole network. Protect it with MFA and a management network.
- **Ignoring API credentials.** Store tokens in a vault, not in scripts.
- **Assuming SASE removes the need for SD-WAN or good local design.** It complements them.
:::

:::exam-lens Identify modern network paradigms and automation benefits
- Explain control, data and management planes and where an SDN controller fits.
- Name uses of VXLAN, infrastructure as code, ZTP and drift detection.
- Describe zero trust and distinguish it from perimeter security.
- Recognize SASE, SSE, ZTNA and CASB components.
- Choose segmentation for IoT and OT devices.

Key takeaways:

- SDN centralizes decisions in a controller and programs devices through APIs.
- Infrastructure as code and ZTP make network changes repeatable and auditable.
- Zero trust verifies each request and limits access to the application.
- SASE delivers WAN and security from the cloud close to users.
- IoT and OT devices belong in isolated segments with minimal access.
:::
