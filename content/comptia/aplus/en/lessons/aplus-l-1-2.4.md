---
id: aplus-l-1-2.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.4]
lang: en
title: "Services on networked hosts: servers, appliances and legacy or embedded systems"
summary: "What common network servers do (DNS, DHCP, file, print, mail, web, AAA, syslog, proxy), what internet appliances such as load balancers and UTM devices add, and how to handle legacy, embedded and IoT systems."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131 Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1034
    title: "RFC 1034 Domain Names: Concepts and Facilities"
    checked: 2026-11-24
    expect: ["domain"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424 The Syslog Protocol"
    checked: 2026-11-24
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc2865
    title: "RFC 2865 Remote Authentication Dial In User Service (RADIUS)"
    checked: 2026-11-24
    expect: ["radius"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new IT coordinator at a school inherits a small server room and a spreadsheet that lists "DC01, FS01, PRN01, a Linux box called 'logs', a proxy, a load balancer for the website, and an old PC that runs the bell system". The head teacher wants to know what each one does, which ones are critical, and whether the bell PC running Windows 7 is a problem. Knowing what each service does helps you document, protect and troubleshoot them.
:::

## What you need to know

### Core network services

- **DNS server**: resolves names to IP addresses. Internal DNS often runs on domain controllers so clients can find directory services.
- **DHCP server**: hands out IP address, subnet mask, default gateway and DNS servers from a **scope**. Uses **leases** that clients renew. **Reservations** give a device the same address each time.
- **File server**: stores shared folders with permissions, often over SMB. **Network-attached storage (NAS)** appliances do the same job.
- **Print server**: shares printers, holds drivers and queues jobs.
- **Mail server**: sends and receives mail (SMTP) and stores mailboxes (IMAP or vendor protocols). Many organizations now use cloud mail.
- **Web server**: hosts websites and web applications over HTTP and HTTPS.
- **Directory server**: holds users, groups and computers, such as Active Directory domain controllers queried with LDAP and Kerberos.
- **AAA server**: **authentication, authorization and accounting** for network access, typically **RADIUS** or **TACACS+**, used by Wi-Fi (WPA2/WPA3-Enterprise), VPNs and network device logins.
- **Syslog server**: collects logs from network devices and servers in one place. Logs feed a **SIEM** for correlation and alerts.
- **Database server**: stores data for applications.
- **Time server (NTP)**: keeps clocks in sync, which matters for Kerberos sign-in and log correlation.

### Internet appliances

- **Spam gateway**: filters mail before it reaches mailboxes.
- **Unified threat management (UTM)**: one box combining firewall, IPS, antivirus, web filtering and VPN. Good for small sites, with performance limits when every feature is on.
- **Load balancer**: spreads requests across several servers, checks their health and removes failed ones. Improves availability and capacity.
- **Proxy server**: makes web requests on behalf of clients. Used for content filtering, caching and logging. A **transparent proxy** needs no client settings.

### Legacy and embedded systems

**Legacy systems** run old operating systems or software that no longer gets security updates, often because a business application or a machine depends on them. **Embedded systems** are computers built into devices: bell systems, building controls, medical devices, printers. **Supervisory control and data acquisition (SCADA)** and industrial control systems run factories and utilities. **IoT devices** include cameras, smart TVs, thermostats and sensors.

These devices are hard to patch and often have weak default settings. Protect them with:

- **Network segmentation**: put them in their own VLAN with firewall rules that allow only what they need.
- **No direct internet exposure.**
- **Changing default passwords** and disabling unused services.
- **Inventory and documentation**, including the vendor support status.
- A **replacement plan** with the business.

### Comparison

| Service | Protocol / port | What breaks if it fails |
|---|---|---|
| DNS | UDP/TCP 53 | Names do not resolve; "internet is down" |
| DHCP | UDP 67/68 | New devices get APIPA addresses (169.254.x.x) |
| File (SMB) | TCP 445 | Shared drives disappear |
| AAA (RADIUS) | UDP 1812/1813 | Enterprise Wi-Fi and VPN logins fail |
| Syslog | UDP 514 (or TCP) | Logs stop arriving; incidents go unseen |
| NTP | UDP 123 | Clock drift; Kerberos sign-in errors |

### Where services run today

Many of these services no longer run on a server in the closet. DNS filtering, mail, file sharing and even DHCP for branch sites may come from cloud services or from the firewall itself. That changes troubleshooting: if a cloud mail service is down, there is nothing to restart locally, and the right move is to check the provider's status page and tell users what is happening. It also changes documentation. The service inventory should record where each service runs (on-premises server, appliance or cloud), who supports it, how to reach the vendor, and what depends on it. A short dependency note such as "Wi-Fi login depends on RADIUS on DC01, which depends on DC01 being reachable over VLAN 99" saves time during an outage. When you change a core service, such as moving DHCP from a server to the firewall, update the inventory, the network diagram and the DHCP reservations in the same change, and test from a client before closing the ticket.

## How it works in practice

Document the school's systems as a simple table, then check each service from a client:

```text
C:\> ipconfig /all
   DHCP Server . . . . . . . . . . . : 10.10.0.10
   DNS Servers . . . . . . . . . . . : 10.10.0.10
                                       10.10.0.11
   Lease Obtained. . . . . . . . . . : Monday 08:01
C:\> nslookup fs01
Server:  dc01.school.local
Address: 10.10.0.10
Name:    fs01.school.local
Address: 10.10.0.20
```

For the Windows 7 bell PC: confirm with the vendor whether a supported version exists; meanwhile move it to an isolated VLAN, remove internet access, disable unneeded services, and keep an offline backup of its configuration. Record the risk and the plan in the ticket and the risk register.

Keep this inventory in the documentation system, not in one person's spreadsheet, and review it at least once a year or after any major change to the server room.

### Reconstruct the school’s morning incident

At 08:05 a teacher reports that the class folder will not open. A colleague suggests restarting DC01 because its address appears twice in the diagnostic output. Separate the observations first. The client obtained a lease at 08:01. The name lookup returned the address of FS01. Neither observation includes an attempt to open the class folder. Record when the lookup ran and which client produced it.

:::predict Another teacher opens the same folder from an adjacent desk. Which comparison would help before restarting a shared service?
Ask the affected teacher to sign in on a known working workstation and open the same folder. Have the teacher enter their own credentials. If the failure follows the account, check the assigned access with the folder owner. If it stays with the first workstation, compare its saved path and current network settings with the working one.
:::

Add the affected group, service owner and test result to the inventory. This gives the next shift a way to distinguish a single access request from a wider file service outage.

:::warning Common pitfalls
- **Running DHCP on two devices in the same subnet by accident.** Clients get wrong gateways; a home router plugged into the office is a common cause.
- **Ignoring time sync.** Clock drift breaks Kerberos and makes logs useless.
- **Leaving IoT devices on the main network.** One compromised camera can reach everything.
- **Treating a load balancer as a backup.** It spreads load; it does not protect data.
- **Forgetting logs.** Without a syslog server, device logs roll over and vanish.
:::

:::exam-lens Exam focus
- Describe what DNS, DHCP, file, print, mail, web, directory, AAA, syslog and database servers do.
- Explain UTM, spam gateways, load balancers and proxy servers.
- Identify legacy, embedded, SCADA and IoT systems and how to reduce their risk.
- Recognize symptoms when a core service fails.
:::

## Summary

- DNS and DHCP are the services everything else depends on.
- AAA servers such as RADIUS control access to Wi-Fi, VPNs and devices.
- Syslog centralizes logs; NTP keeps them meaningful.
- Load balancers and proxies sit in front of servers and clients.
- Isolate legacy, embedded and IoT systems and plan their replacement.
