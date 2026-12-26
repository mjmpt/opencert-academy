---
id: ccst-l-3.4
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-3.4]
lang: en
title: "Setting up and checking connectivity on client operating systems"
summary: "Demonstrate how to set up and check network connectivity on Windows, Linux, macOS, Android, and iOS using everyday utilities and wireless settings."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Windows Commands)"
    checked: 2026-12-09
    expect: ["subnet mask", "default gateway", "Dynamic Host Configuration Protocol (DHCP)"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Windows Commands)"
    checked: 2026-12-09
    expect: ["Internet Control Message Protocol", "ping"]
  - url: https://man7.org/linux/man-pages/man8/ip-address.8.html
    title: "ip-address(8) Linux manual page"
    checked: 2026-12-09
    expect: ["protocol address management", "ip address command"]
  - url: https://man7.org/linux/man-pages/man8/ping.8.html
    title: "ping(8) Linux manual page"
    checked: 2026-12-09
    expect: ["send ICMP ECHO_REQUEST to network hosts", "ICMP protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new starter kit arrives with a Windows laptop, a Linux workstation, a Mac borrowed from design, an Android phone, and an iPhone for testing. Each device must join the office Wi-Fi, take an address by DHCP, resolve the file server name, and prove reachability before the handover ticket closes. The settings screens differ wildly. The logic is identical everywhere: join the correct network, obtain an address, confirm the gateway, confirm DNS, confirm the destination. Entry level competence means walking any of these systems through the same five checks without hunting for identical menus.
:::

## What you need to know

### The five checks that never change

Check one is association or link. On wired networks the link light and negotiated speed prove the cable path. On Wi-Fi the client must associate with the intended service set identifier and authenticate. Check two is addressing. DHCP should supply an IPv4 address, mask, gateway, and DNS server, or a managed profile should supply equivalent settings. A 169.254 fallback address on Windows signals DHCP failure even when association succeeds. Check three is gateway reachability, normally a ping to the default gateway address.

Check four is name resolution. Ping the destination by name. Success by address with failure by name isolates DNS. Check five is destination reachability by the real service port, such as browsing an internal web page or opening a file share by name. Operating system utilities differ, yet each exposes address data, gateway data, resolver data, and test tools. Technicians who memorise outcomes instead of menu paths transfer between platforms without friction.

Wireless client settings deserve early attention. Band preference, private address rotation on phones, VPN automatic connection rules, and expired certificates each imitate network failure. A phone connected to the wrong hidden network at a strong signal beats the correct network at a weak signal in the client logic on some defaults. Naming the connected network in the ticket prevents hours of server side invention. Photograph the Wi-Fi screen when a user cannot describe the state in network terms.

### Windows, Linux, and macOS utilities

Windows exposes address data through Settings, Control Panel network views, and the ipconfig command. ipconfig shows IPv4 and IPv6 addresses, masks, gateways, and DNS servers in compact form. ipconfig /all adds DHCP state, lease times, MAC address, and adapter details. ping tests echo reachability. tracert reveals routed hops. nslookup queries a chosen DNS server directly. netsh wlan show interfaces reports the connected Wi-Fi network, band, channel, signal, and receive or transmit rates, which is the fastest way to confirm that the laptop joined the intended network at a sane rate.

Linux exposes the same facts through the ip command family. ip address show lists interfaces, addresses, and link state. ip route show lists default and connected routes. ip neighbor show lists resolved link layer addresses. ping sends ICMP echo requests with count control. resolvectl status on systemd based systems shows per interface DNS servers, caches, and learned domains. Graphical network managers mirror these facts in settings panels. Command output belongs in tickets because screenshots of panels are harder to compare across visits.

macOS places network state under System Settings and the Network preference panes, with the built in duties of each interface, including Wi-Fi, Ethernet, VPN, and adapters from docks. Terminal tools include ifconfig for interface detail, route -n get default for the default gateway, ping for echo tests, and scutil plus networksetup commands for deeper inspection. Holding the Option key while opening the Wi-Fi menu reveals channel, band, and negotiated rates on supported versions. The platform names differ. The five checks remain the checklist.

### Android and iOS client checks

Android shows the connected Wi-Fi network name, signal strength detail, frequency band, link speed, and the IP address, gateway, prefix, and DNS assignments under the network details view for the saved connection. Airplane mode, mobile data fallback, VPN profiles, and per app private DNS settings can redirect traffic away from the office path. Testing with mobile data temporarily disabled proves whether the office Wi-Fi path itself works. Battery saver rules that pause background networking explain mail delays that vanish while the phone screen stays awake.

iOS shows the joined network, Wi-Fi assist behaviour, private Wi-Fi address rotation, and gateway related detail in a less exposed layout than desktop systems. Settings views confirm connection, while a self test page on the local network proves reachability from the device. Rotating private addresses are normal privacy features and must be distinguished from faults. A corporate network that authenticates by hardware address must account for rotation or use certificate based access instead. Naming the feature correctly ends many false escalations.

Support sequencing stays constant across mobile systems. Confirm the network name. Disable fallback paths for one test. Read the assigned address and gateway. Reach a local test host by address. Reach it by name. Try the real application. Record band and signal where available. Branch offices inherit the same discipline: a fault that follows one phone is a client profile problem, while a fault that follows every phone in one room is a WLAN or gateway problem.

## How it works in practice

Run the five checks on Windows first, then mirror them on Linux. Packet traces are unnecessary when address, gateway, resolution, and destination tests all pass.

```
Windows
ipconfig /all
ping 192.168.20.1
ping fileserver
netsh wlan show interfaces

Linux
ip address show
ip route show
ping -c 4 192.168.20.1
ping -c 4 fileserver
ip -s link show
```

Windows ipconfig output names adapter, DHCP state, address, mask, gateway, and DNS. A 169.254 address would stop the sequence at check two. Linux ip route shows the default route through the same gateway. Replies to the gateway address prove checks one through three. A successful name ping adds check four because resolution completed. Linux link statistics expose error counters that hint at cabling or radio trouble when they climb. The same five verdicts now exist on two platforms with two vocabularies.

| Platform | Address view | Gateway view | Name test |
| --- | --- | --- | --- |
| Windows | ipconfig and ipconfig /all | Shown per adapter | ping name, nslookup |
| Linux | ip address show | ip route show default | ping name, resolvectl status |
| macOS | Network settings, ifconfig | route get default | ping name, lookups in Terminal |
| Android | Wi-Fi network details | Details view fields | Browser or ping app by name |
| iOS | Wi-Fi settings and details | Local test page proof | Browser by local name |

:::predict A Windows laptop has a valid address and gateway, and ping by IP succeeds while ping by the file server name fails. Which check should come next?
Compare the configured DNS server and run a name lookup, because the successful IP test already shows that the path to the destination works.
:::

:::warning Common pitfalls
- Testing by name first and declaring DNS broken when association never completed.
- Trusting mobile data fallback as proof that office Wi-Fi works.
- Ignoring private address rotation and band data on modern phones.
- Accepting a 169.254 address as assigned addressing.
- Recording screenshots without network name, address, or gateway text.
:::

:::exam-lens Exam focus
- Five checks: join, address, gateway, resolution, destination.
- ipconfig /all adds DHCP lease evidence on Windows.
- ip address and ip route mirror the same facts on Linux.
- Disable fallback paths for one clean mobile test.
- Record network name, band, rate, address, gateway, and DNS.
:::

## Summary

- Platforms differ in menus and agree in logic.
- Address evidence separates DHCP faults from routing faults.
- Name tests isolate resolver failures after IP success.
- Wireless details prevent wrong network confusion.
- A passing wired test still beats wireless speculation.
