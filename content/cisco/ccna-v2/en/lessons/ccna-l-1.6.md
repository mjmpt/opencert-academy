---
id: ccna-l-1.6
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.6]
lang: en
title: "Troubleshooting client connectivity on Windows, macOS and Linux, wired and wireless"
summary: "A layered method and the commands on Windows, macOS and Linux to check IP configuration, gateway reachability, DNS and wireless security settings."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "Microsoft Learn, ipconfig"
    checked: 2026-11-23
    expect: ["ipconfig"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A user calls the help desk: "The network is down." The laptop shows connected to Wi-Fi, the browser says the page cannot be found, and a colleague on the same SSID is fine. You must decide in a few minutes whether the fault is the wireless link, the IP settings, the gateway, DNS or the application. The user might run Windows, macOS or Linux, so you need the commands for all three.

## What you need to know

### Work up the layers

Start at the bottom and stop at the first thing that fails.

1. **Link**: is the interface up and connected, with the right SSID and security?
2. **IP configuration**: address, mask, gateway, DNS. Is it from DHCP or static?
3. **Local network**: can the host reach the gateway? Does ARP resolve the gateway?
4. **Remote network**: can it reach an Internet address by IP?
5. **Name resolution**: does a name resolve?
6. **Application**: does the specific service respond?

The point of the order is that each step proves the one below it. A name that fails to resolve while pings by IP work is a DNS fault and no amount of Wi-Fi work will fix it.

### Command equivalents

| Task | Windows | macOS | Linux |
|---|---|---|---|
| Show IP configuration | `ipconfig /all` | `ifconfig` or `networksetup -getinfo Wi-Fi` | `ip address` or `nmcli device show` |
| Renew DHCP | `ipconfig /release` then `/renew` | System Settings, or `sudo ipconfig set en0 DHCP` | `sudo dhclient -r` and `sudo dhclient`, or restart NetworkManager |
| Show routes and gateway | `route print` | `netstat -rn` | `ip route` |
| DNS servers | `ipconfig /all` | `scutil --dns` | `resolvectl status` or `cat /etc/resolv.conf` |
| Test a name | `nslookup name` | `dig name` or `nslookup name` | `dig name` or `host name` |
| Trace the path | `tracert` | `traceroute` | `traceroute` or `tracepath` |
| ARP table | `arp -a` | `arp -a` | `ip neighbor` |
| Wireless status | `netsh wlan show interfaces` | Wireless Diagnostics, `wdutil info` | `iw dev wlan0 link` or `nmcli device wifi` |

Interface names differ: Ethernet0 or Wi-Fi on Windows, en0 on macOS, eth0, enp3s0 or wlan0 on Linux.

### What each result tells you

| Observation | Meaning |
|---|---|
| Address 169.254.x.x (or fe80 only) | DHCP failed, or the router does not send RAs |
| Valid address, no gateway | Missing default route. Gateway never offered or typed wrongly |
| Gateway not in the same subnet as the address | Wrong mask or wrong gateway |
| Ping gateway fails | L2 problem, VLAN, wrong SSID or a port issue. Check ARP |
| Ping 8.8.8.8 works, name fails | DNS settings or DNS server fault |
| Name resolves but page fails | Firewall, proxy or application |
| Duplicate address warning | Another host uses the address |

Do not use only ping for the application layer. Use a TCP test, such as `Test-NetConnection host -Port 443` on Windows or `nc -vz host 443` on macOS and Linux.

### Wireless security parameters on the client

When the client cannot join, check:

- **SSID** exactly right, including case.
- **Security type** and cipher match the SSID (WPA2 or WPA3, personal or enterprise).
- **Passphrase** correct, or for enterprise the right credentials and certificate trust.
- **Band** supported by the adapter (some clients cannot use 6 GHz or certain DFS channels).
- **Saved profile** old: if the SSID changed from WPA2 to WPA3 the old profile may need removal.
- **Time and date** on the client: certificate checks fail when the clock is wrong.

## How it works in practice

Windows laptop, Wi-Fi connected, pages do not load.

```
C:\> ipconfig /all
Wireless LAN adapter Wi-Fi:
   DHCP Enabled. . . . . . . . . . . : Yes
   IPv4 Address. . . . . . . . . . . : 10.20.8.77(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . : 10.20.8.1
   DNS Servers . . . . . . . . . . . : 10.20.30.53

C:\> ping 10.20.8.1
Reply from 10.20.8.1: bytes=32 time=3ms TTL=255

C:\> ping 1.1.1.1
Reply from 1.1.1.1: bytes=32 time=18ms TTL=57

C:\> nslookup www.example.com
DNS request timed out.
    timeout was 2 seconds.
*** Request to UnKnown timed out
```

The gateway and the Internet reply, so layers 1 to 4 are fine. DNS fails. Check the DNS server from another host and, if the DNS server in DHCP is wrong, test a known good server:

```
C:\> nslookup www.example.com 10.20.30.54
Name:    www.example.com
Address: 93.184.216.34
```

The second server answers, so the first one is down or unreachable. Change the DHCP option, or tell the DHCP server to hand out both. On Linux the equivalent checks:

```
$ ip -brief address
wlan0   UP   10.20.8.91/24
$ ip route
default via 10.20.8.1 dev wlan0
$ resolvectl status wlan0 | grep 'DNS Servers'
         DNS Servers: 10.20.30.53
$ dig +short www.example.com @10.20.30.54
```

On macOS:

```
% networksetup -getinfo Wi-Fi
DHCP Configuration
IP address: 10.20.8.62
Subnet mask: 255.255.255.0
Router: 10.20.8.1
% scutil --dns | grep nameserver
  nameserver[0] : 10.20.30.53
```

### When the wired port is the problem

If the host is on Ethernet and cannot reach the gateway, move to the switch:

```
SW1# show interfaces status | include Gi1/0/8
Gi1/0/8   user-205    connected    20         a-full a-1000 10/100/1000BaseTX
SW1# show mac address-table interface Gi1/0/8
SW1# show ip dhcp snooping binding
```

An empty MAC table means no frames arrive: check cable and port. A MAC in the wrong VLAN means the access VLAN is wrong.

## Common pitfalls

- **Starting with the browser.** You learn nothing about the layer that fails.
- **Testing only by name.** A DNS fault looks like a total outage. Always ping an IP address too.
- **Renewing the address before reading it.** First note the old address, gateway and DNS, then renew.
- **Forgetting VPN and proxy settings.** A full-tunnel VPN client can change the default route and DNS.
- **Assuming the wireless fault is radio.** If the client has an address, authentication and the radio are working.
- **Using different commands on a different OS and misreading them.** `ifconfig` on Linux may be missing, use `ip`.

## Exam focus

- Choose the next command in a layered method and read its output.
- Interpret `ipconfig /all`, `ip address` and `ifconfig` style output to find a missing gateway, wrong mask, DNS fault or 169.254 address.
- Pick the right fix for a wireless join failure from the security parameters.
- Recognize the equivalent command on Windows, macOS and Linux.

## Summary

- Troubleshoot bottom up: link, IP configuration, gateway, remote IP, DNS, application.
- 169.254.x.x means DHCP failed.
- Ping by IP and by name separately to split routing from DNS.
- Windows, macOS and Linux have equivalent tools: ipconfig, ifconfig or networksetup, ip.
- A client that has an IP address has passed wireless authentication.
