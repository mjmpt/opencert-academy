---
id: jn-l-4.1
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-4.1]
lang: en
title: "Configuration basics: factory-default state, initial setup, and interface types and properties"
summary: "What a new Junos device looks like, the minimum configuration it needs before it can be managed, how interfaces are named, and which settings are physical and which are logical."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/junos-factory-default.html
    title: "Factory default configuration (Juniper documentation)"
    checked: 2026-11-24
    expect: ["load factory-default"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-fundamentals/topics/topic-map/device-interfaces.html
    title: "Device interfaces (Juniper documentation)"
    checked: 2026-11-24
    expect: ["ge-"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/task/routing-engine-single-initial-configuration.html
    title: "Initial configuration on a device with a single Routing Engine (Juniper documentation)"
    checked: 2026-11-24
    expect: ["host-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retailer receives 40 new Juniper branch devices for a store refresh. The deployment team must stage them in the warehouse before shipping. The ticket says: "Each device needs a hostname, root password, management address, default route, DNS and SSH, then must be reachable from the NOC. Document which interface does what." The engineer on the staging bench has used Junos before but never set up a device from a factory-default state. This lesson covers what that state looks like, the minimum initial configuration, and how Junos names and structures interfaces.
:::

## What you need to know

### The factory-default configuration

Every Junos device ships with a factory-default configuration. Its content depends on the platform. A router may have almost nothing beyond basic system settings, while a branch firewall or switch may already have interfaces, VLANs or DHCP enabled so it works out of the box. Common points across platforms:

- The `root` account exists with **no password**.
- You log in at the console as `root`, land in the shell and type `cli`.
- Junos refuses the first commit until **root authentication** is configured. This protects the device from going into service with an open root account.

`load factory-default` in configuration mode loads the factory-default configuration into the candidate, which is useful to rebuild a device from scratch. You must still set root authentication and commit. `request system zeroize` goes further: it erases all configuration and log files and returns the device to factory state. Use it before returning or reselling hardware.

### Minimum initial configuration

| Item | Statement | Why |
|---|---|---|
| Root password | `set system root-authentication plain-text-password` | Required before the first commit |
| Hostname | `set system host-name store-114` | Appears in the prompt, logs and SNMP |
| Management address | `set interfaces fxp0 unit 0 family inet address ...` (or `em0`, `me0`, a revenue port, depending on platform) | Remote access |
| Default route | `set routing-options static route 0.0.0.0/0 next-hop ...` | Reach the NOC from the management subnet |
| DNS | `set system name-server 10.0.0.53` | Resolve names for NTP, logs, tools |
| Remote access | `set system services ssh` | Manage over the network |
| Admin user | `set system login user ...` | Avoid working as root |

`plain-text-password` prompts twice for the password and stores only an encrypted hash in the configuration. You never type the password on the command line itself.

### Interface naming

Most physical interfaces follow the pattern **type-fpc/pic/port**:

- **type**: media and speed, such as `ge` (1-Gigabit Ethernet), `xe` (10-Gigabit Ethernet), `et` (25, 40, 100 Gigabit and higher), and older `fe` (Fast Ethernet).
- **fpc**: the slot number of the Flexible PIC Concentrator or line card. On fixed devices or Virtual Chassis members it is often the member number.
- **pic**: the Physical Interface Card number on that FPC.
- **port**: the port number on the PIC.

So `ge-0/0/3` is Gigabit Ethernet, FPC 0, PIC 0, port 3. Numbering starts at 0.

### Special and logical interface types

| Interface | Purpose |
|---|---|
| `lo0` | Loopback. Represents the device itself. Holds router ID addresses and the RE protection filter |
| `fxp0`, `em0`, `me0`, `vme` | Out-of-band management interfaces, depending on platform |
| `irb` | Integrated routing and bridging: the Layer 3 interface for a VLAN |
| `ae` | Aggregated Ethernet: several physical links bundled as one (LAG) |
| `st0` | Secure tunnel interface for route-based IPsec VPNs on SRX |
| `gr`, `ip`, `lt` | Tunnel and logical tunnel interfaces on platforms that support them |

### Physical and logical properties

A Junos interface has two levels.

- **Physical properties** belong to the interface itself: `description`, `mtu`, speed and duplex options (statement names vary by platform), `disable`, `vlan-tagging`, encapsulation.
- **Logical properties** belong to a **unit** under the interface, such as `ge-0/0/3.0`. A unit holds the protocol **family** (`inet` for IPv4, `inet6` for IPv6, `mpls`, `iso`, `ethernet-switching`) and the addresses and filters for that family.

Every interface that carries traffic needs at least one unit. On an untagged port it is usually `unit 0`. With VLAN tagging, each VLAN gets its own unit with a `vlan-id`.

## How it works in practice

### Staging one device

```text
root@% cli
root> configure
[edit]
root# set system root-authentication plain-text-password
New password:
Retype new password:
root# set system host-name store-114
root# set system login user netops class super-user authentication plain-text-password
root# set interfaces ge-0/0/0 description "MGMT to staging switch"
root# set interfaces ge-0/0/0 unit 0 family inet address 10.99.0.114/24
root# set routing-options static route 0.0.0.0/0 next-hop 10.99.0.1
root# set system name-server 10.0.0.53
root# set system services ssh root-login deny
root# commit check
configuration check succeeds
root# commit and-quit
```

This example uses a revenue port, `ge-0/0/0`, for staging management because the branch device in this example has no dedicated management port. On a router with `fxp0`, the address would go on `fxp0.0` instead. `root-login deny` blocks direct root login over SSH, so engineers must use their own accounts.

### Checking the result

```text
netops@store-114> show interfaces terse ge-0/0/0
Interface               Admin Link Proto    Local                 Remote
ge-0/0/0                up    up
ge-0/0/0.0              up    up   inet     10.99.0.114/24

netops@store-114> ping 10.0.0.53 count 3
```

`Admin up` means the interface is not disabled in the configuration. `Link up` means the physical layer is working. The `.0` line is the logical unit with its address.

### Bench checklist before shipping

A staged configuration is a claim about a particular hardware model, not a universal template. Before applying the example to the other 39 units, inventory the platform and inspect its interface list. A fixed branch router can expose a usable data port for staging, while another model may have `fxp0`, `em0`, or `me0` for out-of-band management. A name that is valid on one chassis may be absent on another. Record the selected management path with the serial number and deployment record so the field team does not connect a cable to a similarly named but unused port.

Keep the interface description aligned with the physical cabling plan. The description in the sample states that `ge-0/0/0` reaches the staging switch. The unit address identifies the IP endpoint on that physical path. When an engineer sees a failed ping, this distinction narrows the next check: the physical interface can be administratively enabled but have no link, while an address or route can be wrong even when link is up. Verify the unit line and the physical line separately with `show interfaces terse`.

Review the default route against the connected subnet. For the sample, `10.99.0.1` is in the `10.99.0.0/24` network configured on `ge-0/0/0.0`. This is a useful consistency check, but it does not prove that the next hop is actually present or forwarding. A ping to the gateway and a separate test toward an approved NOC target provide different evidence. DNS configuration also does not prove reachability to a named service; check both the configured resolver and the path to it.

Do not infer a sitewide management design from the warehouse example. Confirm the device family, management VLAN, address allocation, gateway, and permitted SSH source before reusing the template. The ticket should identify which values are common and which are per-device. Preserve the staged candidate until the reviewer has compared it with the approved inventory, then record the committed hostname and interface mapping for the field handoff.

:::predict Evidence: the staging device has no dedicated management port, `ge-0/0/0.0` is configured as `10.99.0.114/24`, and the default route points to `10.99.0.1`. Where does the address belong, and what does a successful unit check establish?
Answer: the IPv4 address belongs under unit 0 and `family inet`; the unit output proves the configured logical address, while a separate gateway or NOC test is still needed to prove reachability.
:::

:::warning Common pitfalls
- **Trying to commit before setting root authentication.** The commit fails on a factory-default device until a root password or key exists.
- **Putting an IP address directly on the physical interface.** Addresses belong under `unit <n> family inet` or `family inet6`.
- **Guessing the management interface name.** It differs by platform (`fxp0`, `em0`, `me0`, `vme`). Check with `show interfaces terse` first.
- **Reading `ge-1/0/0` as port 1.** The first number is the FPC or member, not the port.
- **Using `zeroize` when you only wanted a clean configuration.** Zeroize also erases logs and files. `load factory-default` affects only the candidate.
- **Leaving root SSH open.** Use named accounts and `root-login deny`.
:::

:::exam-lens Exam focus
- Describe the factory-default state and what must be set before the first commit.
- List the items of a minimum initial configuration.
- Decode an interface name into type, FPC, PIC and port.
- Identify special interfaces such as `lo0`, `fxp0`, `irb` and `ae`.
- Decide whether a setting is physical (interface level) or logical (unit level).
:::

## Summary

- A factory-default device has a root account with no password and needs root authentication before the first commit.
- `load factory-default` resets the candidate; `request system zeroize` erases the device.
- The minimum build: root password, hostname, admin user, management address, default route, DNS, SSH.
- Interface names follow type-fpc/pic/port, such as `ge-0/0/3`.
- Physical settings go on the interface; addresses and families go on a unit.
- `lo0` is the device itself; `irb` routes for VLANs; `ae` bundles links.
