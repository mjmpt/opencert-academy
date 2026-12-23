---
id: netp-l-5.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.5]
lang: en
title: "Network troubleshooting tools and commands"
summary: "Which tool to use for which problem: ping, traceroute, nslookup and dig, ipconfig and ip, arp, netstat and ss, tcpdump and Wireshark, nmap, iperf, Wi-Fi analyzers, cable and spectrum tools, and device show commands."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["tracert"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/netstat
    title: "netstat (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["netstat"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-11-24
    expect: ["ip"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss(8), Linux manual page"
    checked: 2026-11-24
    expect: ["socket"]
  - url: https://man7.org/linux/man-pages/man8/traceroute.8.html
    title: "traceroute(8), Linux manual page"
    checked: 2026-11-24
    expect: ["traceroute"]
  - url: https://learn.microsoft.com/en-us/powershell/module/nettcpip/test-netconnection?view=windowsserver2025-ps
    title: "Test-NetConnection (NetTCPIP) (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["TcpTestSucceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Intermittent packet loss requires hop-by-hop CLI verification
A new junior network technician joins a managed service provider. In the first week, she gets tickets like "server slow", "can't reach the partner site", "is port 443 open on the new firewall?" and "Wi-Fi drops in the warehouse". She knows the commands' names but not which one answers which question. Her mentor gives her a rule: name the question first, then pick the tool that answers exactly that question. This lesson is that toolkit.
:::

## Select ping, traceroute, dig, arp, ss, tcpdump, and nmap

### Command-line tools

| Question | Windows | Linux / macOS |
|---|---|---|
| What is my address, mask, gateway, DNS? | `ipconfig /all` | `ip addr`, `ip route`, `resolvectl status` (or `ifconfig` on older systems) |
| Can I reach that host? | `ping` | `ping` |
| Which path do packets take, where does it stop? | `tracert`, `pathping` (adds loss per hop) | `traceroute`, `mtr` |
| Does the name resolve, to what? | `nslookup` | `dig`, `nslookup`, `host` |
| Which MAC is behind that IP on my segment? | `arp -a` | `ip neigh` |
| Which connections and listening ports does this host have? | `netstat -ano` | `ss -tulpn`, `netstat` |
| Is a TCP port open on a remote host? | `Test-NetConnection host -Port 443` | `nc -zv host 443`, `nmap -p 443 host` |
| What is my hostname and MAC? | `hostname`, `getmac` | `hostname`, `ip link` |
| Release or renew DHCP, flush DNS | `ipconfig /release`, `/renew`, `/flushdns` | `dhclient`, `resolvectl flush-caches` |

### Analysis and discovery tools

- **Protocol analyzers** (Wireshark, tcpdump) capture and decode packets: TCP handshakes, retransmissions, DNS answers, TLS errors. Use display filters such as `tcp.analysis.retransmission` or `dns`.
- **Port scanners** (nmap) find open ports and services; use only on systems you are authorized to scan.
- **Throughput testers** (iperf3) measure real bandwidth between two endpoints.
- **Wi-Fi analyzers** show SSIDs, channels, signal strength and interference; **spectrum analyzers** show non-Wi-Fi interference.
- **Bandwidth speed testers** measure internet throughput, but results depend on the test server.
- **NetFlow/IPFIX collectors**, **SNMP monitors** and **syslog servers** for history (see the monitoring lesson).

### Hardware tools

Cable tester and certifier, toner and probe, TDR and OTDR, light meter, fiber inspection scope, loopback plugs, multimeter, and crimpers and punch-down tools for repairs (see the cabling lesson).

### Network device commands

Most switches and routers have similar "show" commands. Names vary by vendor, but common ones on Cisco-style CLIs:

| Command | Shows |
|---|---|
| `show interfaces` / `show interfaces status` | Link state, speed, duplex, errors |
| `show ip interface brief` | Interface addresses and up/down state |
| `show mac address-table` | Which MAC is on which port |
| `show vlan brief`, `show interfaces trunk` | VLAN membership and trunks |
| `show ip route` | Routing table |
| `show arp` | IP-to-MAC mappings |
| `show cdp neighbors` / `show lldp neighbors` | Directly connected devices |
| `show spanning-tree` | Root bridge, port roles and states |
| `show logging` | Recent events |
| `show power inline` | PoE status |
| `show running-config` | Current configuration |

**LLDP** (IEEE 802.1AB) and **CDP** (Cisco) let devices advertise their name, port and capabilities to neighbors, which helps you find where a cable goes.

### Building a habit

Keep a personal list of the commands you use most with example outputs from a healthy network. Knowing what a normal `traceroute`, `show interfaces` or `ss` output looks like on your own network is what lets you spot the abnormal line quickly during an incident.

```oca-lab
{
  "id": "netp-l-5-5-tools-terminal",
  "type": "terminal",
  "title": "Run multi-layer CLI diagnostics",
  "prompt": "Inspect the ARP neighbor cache, active listening sockets, and DNS lookup results. Results are simulated; no device configuration is changed and no DNS request is sent.",
  "trademark": "Simulated browser lab aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "arp",
      "prompt": "Display Layer 2 IP-to-MAC neighbors on eth0.",
      "hint": "ip neigh show dev eth0",
      "accept": [
        "^ip\\s+neigh\\s+show\\s+dev\\s+eth0\\s*$"
      ],
      "output": "192.0.2.1 dev eth0 lladdr 00:1a:2b:3c:4d:5e REACHABLE"
    },
    {
      "id": "ss",
      "prompt": "List listening TCP and UDP sockets with numeric ports.",
      "hint": "ss -tuln",
      "accept": [
        "^ss\\s+-tuln\\s*$"
      ],
      "output": "Netid State  Recv-Q Send-Q Local Address:Port Peer Address:Port\\nudp   UNCONN 0      0      0.0.0.0:68       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:22       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:443      0.0.0.0:*"
    },
    {
      "id": "dig",
      "prompt": "Resolve the A record for app.example.com and show only answers.",
      "hint": "dig app.example.com A +noall +answer",
      "accept": [
        "^dig\\s+app\\.example\\.com\\s+A\\s+\\+noall\\s+\\+answer\\s*$"
      ],
      "output": "app.example.com. 300 IN A 203.0.113.25"
    }
  ],
  "hostTitle": "netops@diag-lab:~ - bash (SSH)",
  "promptText": "[netops@diag-lab ~]$",
  "envBadge": "RHEL 9 | simulated read-only CLI"
}
```

## Interpret CLI outputs accurately during active incidents

The junior technician's first tickets, solved with the right tool:

1. **"Can't reach the partner site"**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

The path stops after the provider's router. `pathping` confirms 100 percent loss at hop 4. She opens a ticket with the provider, with the traceroute attached.

2. **"Is port 443 open on the new firewall?"**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

Done in one command, no guesswork.

3. **"Server slow"**: on the Linux server, `ss -tn state established | wc -l` shows 4,800 connections, and `ss -tnp` shows most belong to one client IP. A Wireshark capture shows the client retrying a failed API call in a tight loop. The application team fixes the client.

4. **"Wi-Fi drops in the warehouse"**: a Wi-Fi analyzer shows signal at -80 dBm near the racks and a neighbor's AP on the same channel. The ticket moves to the wireless team with screenshots.

5. **"Which port is the label printer on?"**: from the printer's MAC address (on its config page), `show mac address-table address 0011.2233.4455` shows `Gi1/0/17`, and `show lldp neighbors` confirms the uplink path.

For a Windows ticket that says a web portal is unavailable, test the exact destination and TCP port from the affected workstation:

```
PS C:\> Test-NetConnection portal.example.com -Port 443
ComputerName     : portal.example.com
RemoteAddress    : 203.0.113.25
RemotePort       : 443
TcpTestSucceeded : False
```

This is a simulated example. `TcpTestSucceeded : False` means the TCP connection did not complete from that source at that time; it does not identify the firewall as the cause. Check name resolution, the route and selected source interface, the listener, and policy at each boundary. If the lookup returns a different address than the application team expects, resolve DNS first. If DNS is correct but the route points through a backup VPN, compare with a known-good workstation and document the source addresses before asking the firewall team to review logs. A successful port test proves only that a TCP handshake completed, not that TLS, authentication, or the web application is healthy. If the handshake succeeds but the portal still fails, use the approved browser or application health check and save its status and timestamp in the ticket.

For an authorized switch check, capture a baseline before changing anything: record the device prompt and privilege level, run the matching read-only `show interfaces status` and `show logging` commands, and paste the relevant lines into the change ticket. On Linux, `ss -tuln` lists listening sockets but does not prove that a remote firewall allows them. `ip neigh` only shows local-link neighbor information. `dig app.example.com A` asks DNS for an A record, while `dig app.example.com AAAA` asks for IPv6; a correct DNS answer does not prove that the service is reachable. These boundaries prevent a tool from being treated as broader evidence than it provides.

Verify whether a router simply rate-limits ICMP TTL-exceeded replies before blaming a hop that forwards subsequent hops cleanly with zero packet loss.

:::predict Which tool captures live packets on an interface for deep header inspection in Wireshark or the shell?
`tcpdump` captures raw packets from a network interface so you can inspect headers, flags, and retransmissions.
:::

:::warning Avoid assuming one ICMP timeout in traceroute means that hop dropped your traffic
- **Ping as the only test.** ICMP may be blocked or allowed differently from the application. Test the actual port.
- **Reading traceroute timeouts as failures.** Some routers do not answer traceroute probes but forward traffic. Look at where the path really stops.
- **Scanning without permission.** Port scans can be against policy or law. Get authorization.
- **Capturing on the wrong interface or without a SPAN.** You see only part of the traffic.
- **Speed tests to a random server.** Results vary; use iperf3 between your own endpoints for real numbers.
- **Not saving outputs.** Paste command outputs into the ticket; they are the evidence.
- **Running commands on the wrong device.** In a busy incident it is easy to type into the wrong SSH window. Set descriptive hostnames and prompts on every device, and check the prompt before running anything that changes state, such as clearing counters or shutting interfaces.
:::

:::exam-lens Match diagnostic commands to OSI layers and symptom evidence
- Choose the right command for a question: ipconfig or ip, ping, tracert or traceroute, pathping or mtr, nslookup or dig, arp, netstat or ss.
- Choose analysis tools: protocol analyzer, port scanner, iperf, Wi-Fi and spectrum analyzers.
- Know common device show commands and what LLDP and CDP reveal.
- Match hardware tools to physical problems.

Key takeaways:

- Name the question first, then choose the tool that answers it.
- Addressing: ipconfig or ip; reachability: ping; path: traceroute; names: nslookup or dig.
- Connections and ports: netstat or ss, Test-NetConnection, nc, nmap.
- Packet captures show what really happens on the wire.
- Device show commands and LLDP or CDP reveal ports, VLANs, routes and neighbors.
- Paste command outputs into the ticket, because they are the evidence for the next person who works on it.
:::
