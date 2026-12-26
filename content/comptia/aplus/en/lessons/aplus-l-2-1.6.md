---
id: aplus-l-2-1.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.6]
lang: en
title: "Windows client networking: domains, shares, mapped drives, VPN and proxy"
summary: "How to join a Windows PC to a domain or workgroup, share folders and printers, map network drives, set static IP and DNS, configure VPN and proxy settings, and choose the right network profile and firewall settings."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/identity/ad-ds/get-started/virtual-dc/active-directory-domain-services-overview
    title: "Active Directory Domain Services overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["active directory"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/file-server/file-server-smb-overview
    title: "SMB overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smb"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/network-security/windows-firewall/
    title: "Windows Firewall overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A dental group opens a new branch with eight PCs. Each PC must join the company domain, map the shared "Patients" drive as P:, use the branch's static DNS servers, and connect to head office over VPN when staff work from home. One PC at reception must share a label printer with two others. On the first test, a PC cannot find the domain and another says "Windows cannot access \\fs01\patients". This lesson covers the client-side network settings behind these tasks.
:::

## What you need to know

### Workgroups and domains

- A **workgroup** is a peer-to-peer group of PCs, each with its own local accounts. Fine for very small offices; hard to manage at scale.
- A **domain** uses a central directory, such as **Active Directory Domain Services**, to manage users, computers and policies. Users sign in with domain accounts on any joined PC, and Group Policy applies settings centrally. Joining requires Windows Pro or higher, DNS that can find the domain controllers, and an account allowed to join computers.
- Cloud-managed devices may instead be joined to **Microsoft Entra ID** and managed with MDM.

### Shared resources

- **File shares** use SMB. Share a folder with **Properties > Sharing > Advanced Sharing**, set share permissions, and set NTFS permissions on the Security tab. The effective access is the most restrictive of the two.
- **Administrative shares** such as `C$` and `ADMIN$` exist by default for administrators.
- **Printer sharing**: in printer properties, share the printer so others can connect to `\\pcname\printer`.
- **Mapped drives** give a share a drive letter: `net use P: \\fs01\patients /persistent:yes`, File Explorer's **Map network drive**, or Group Policy drive maps.

### IP settings

Clients normally use DHCP. For servers, printers or special cases, set a static IP in **Settings > Network & internet > Ethernet > IP assignment > Edit** or in `ncpa.cpl` adapter properties: IP address, subnet mask (prefix length), gateway and DNS servers. In domains, clients must use internal DNS servers that know the domain, not a public DNS service.

### Network profiles

Windows assigns each network a profile:

- **Public**: for untrusted networks; discovery and sharing are off; stricter firewall rules.
- **Private**: for trusted home or office networks; discovery can be on.
- **Domain**: detected automatically when a domain controller is reachable.

A wrongly set Public profile blocks file and printer sharing on an office network.

### VPN, proxy and metered connections

- **VPN**: add a connection in **Settings > Network & internet > VPN** (built-in client) or install the vendor's client. Settings include server address, type (IKEv2, SSTP, L2TP/IPsec or vendor-specific) and authentication (certificate, username and password, MFA).
- **Proxy**: set in **Settings > Network & internet > Proxy**, either automatic (script or detection) or manual (address and port, with exceptions).
- **Metered connection**: limits background data use on cellular or hotspot connections.

### Firewall

Windows Defender Firewall has separate settings per profile. Allow an app through the firewall in **Windows Security > Firewall & network protection > Allow an app**, or create detailed rules in **Windows Defender Firewall with Advanced Security** (`wf.msc`).

### NTFS and share permissions together

Share permissions apply only when the folder is reached over the network; NTFS permissions apply both locally and over the network. Share permissions are simple: Read, Change and Full Control. NTFS permissions are more detailed: Read, Read & execute, List folder contents, Write, Modify and Full Control, plus special permissions. A common, manageable design gives the share "Full Control" or "Change" to authenticated users and does the real control with NTFS groups, so there is one place to manage access. Permissions inherit from parent folders by default; breaking inheritance on many subfolders makes access hard to audit. Assign permissions to groups, not individual users, so a new hire needs only a group membership. When a user reports access denied, check the effective access on the folder's **Security > Advanced > Effective Access** tab, which shows the combined result of all groups.

### Troubleshoot in layers before changing access

When a PC cannot find a domain, begin with basic connectivity and name resolution. Check the adapter's address, gateway, and DNS servers, then query the domain name using the configured DNS. A public resolver can answer public names while knowing nothing about a private directory. Do not change several values at once: correct the internal DNS path, renew or validate the address if needed, and repeat the lookup before attempting a join. If name resolution works but the join fails, check time, credentials, permissions, and whether the computer account already exists.

A successful ping is not proof that a file share is reachable, and a failed ping does not always prove that SMB is down. Check the name and route, then test the required service port and attempt the share with the user's approved identity. If the SMB connection succeeds but Windows reports access denied, investigate the user or group membership and both share and NTFS permissions. Do not open the firewall or grant Full Control as a first response. Change only the permission layer that blocks the intended task and verify effective access.

Mapped-drive failures can also come from stale credentials or a drive letter already in use. Record the exact UNC path, account context, error, and whether the user is on-site or connected over VPN. A mapping made under an administrator account may not appear in the user's session. Remove only the conflicting mapping or saved credential identified during diagnosis, then reconnect as the intended user. Test access to the actual folder, not only whether the drive letter appears.

### Set network profiles and remote access deliberately

A Public profile is a safer default for untrusted networks, while Private is appropriate only for a trusted location where the organization permits discovery or sharing. Do not change a profile merely to make a connection work. Confirm the network identity and apply the organization's intended policy. DomainAuthenticated is detected when Windows can recognize the domain network; it is not a profile to force manually to repair DNS.

A VPN can provide a route to internal resources, but its connection status alone does not confirm that DNS, authorization, or the target service works. Check the VPN client state, assigned routes and DNS behavior using approved diagnostics, then test the specific internal name and service. Proxy settings affect web requests and may not apply to every application. Avoid disabling a proxy or firewall to work around one failure; compare a known working path and make a scoped, approved change. Record the old and new values so the change can be reversed.

## How it works in practice

**PC cannot find the domain.**

```text
C:\> ipconfig /all
   DNS Servers . . . . . . . . . . . : 8.8.8.8
C:\> nslookup dental.local
*** can't find dental.local: Non-existent domain
```

Public DNS cannot resolve the internal domain. Set DNS to the branch DNS servers (or fix the DHCP option), then join:

```text
PS> Set-DnsClientServerAddress -InterfaceAlias "Ethernet" -ServerAddresses 10.30.0.10,10.30.0.11
PS> Add-Computer -DomainName dental.local -Credential dental\it.join -Restart
```

**"Windows cannot access \\fs01\patients".**

```text
C:\> ping fs01           -> replies
PS> Test-NetConnection fs01 -Port 445   -> TcpTestSucceeded : True
C:\> net use P: \\fs01\patients
System error 5 has occurred. Access is denied.
```

The network path works; access is denied. The user is not in the "Patients-RW" group. Add the user, sign out and back in to refresh group membership, map the drive again.

**Sharing the reception label printer.** Printer properties > Sharing > Share as "Labels". Set the network profile to Private or Domain, confirm "File and printer sharing" is allowed in the firewall, then connect from the other PCs to `\\reception01\Labels`. A better long-term fix is to move the printer to the network or a print server so it does not depend on one PC.

### Checking the network profile

```text
PS> Get-NetConnectionProfile
Name             : dental.local
NetworkCategory  : DomainAuthenticated
```

If it shows Public on the office network, the PC cannot reach a domain controller or the network was misclassified. Fix DNS and connectivity first; for non-domain networks, change it in Settings.

Record each PC's join date, IP settings and mapped drives in the branch documentation.

```oca-lab
{
  "id": "aplus-l-2-1-6-network-triage",
  "type": "branch",
  "title": "Troubleshoot two branch office connections",
  "prompt": "Choose the next check for each ticket using the evidence provided.",
  "start": "domain",
  "nodes": {
    "domain": {
      "prompt": "A PC cannot join the domain. `ipconfig /all` lists DNS server `8.8.8.8`. The command `nslookup dental.local` returns `Non-existent domain`. What should you check first?",
      "choices": [
        {
          "label": "Check DHCP options or the adapter settings, configure the approved internal DNS server and retest the lookup.",
          "next": "share",
          "verdict": "best",
          "outcome": "The PC can query the internal DNS service.",
          "explain": "A public resolver may answer internet queries without knowing the private domain. Confirm internal resolution before retrying the join."
        },
        {
          "label": "Retry the join repeatedly and allow all inbound traffic.",
          "verdict": "avoid",
          "outcome": "The DNS failure remains unresolved.",
          "explain": "The lookup failed. Opening inbound traffic adds exposure without correcting the resolver configuration."
        }
      ]
    },
    "share": {
      "prompt": "`fs01` resolves and `Test-NetConnection fs01 -Port 445` returns `TcpTestSucceeded : True`. The command `net use P: \\\\fs01\\patients` reports `System error 5: Access is denied`. What should you check next?",
      "choices": [
        {
          "label": "Confirm the approved account and group memberships, then inspect effective share and NTFS permissions.",
          "verdict": "best",
          "outcome": "The investigation moves to authorization.",
          "explain": "Name resolution and TCP connectivity succeeded. Check both permission layers and retest the approved task with the same account."
        },
        {
          "label": "Disable the firewall to enable access from every subnet.",
          "verdict": "avoid",
          "outcome": "The change removes protection without evidence.",
          "explain": "The SMB port is reachable. Review the share and NTFS permissions before proposing any network change."
        }
      ]
    }
  },
  "trademark": "Illustrative troubleshooting exercise. Windows is a trademark of Microsoft Corporation. OpenCert Academy is not affiliated with or endorsed by Microsoft."
}
```

:::warning Common pitfalls
- **Public DNS on domain clients.** Domain join and sign-in fail; use internal DNS.
- **Public network profile in the office.** Sharing and discovery stop working.
- **Share permissions and NTFS permissions out of step.** Users get less access than expected.
- **Mapping drives with a user's saved credentials** for another account. Clear with `net use * /delete` and map again.
- **Sharing printers from a user's PC.** It goes offline whenever that PC sleeps.
:::

:::predict The PC resolves `fs01` and `Test-NetConnection fs01 -Port 445` returns `TcpTestSucceeded : True`. Mapping `\\fs01\patients` returns `System error 5: Access is denied`. Should you change DNS or open port 445 in the firewall?
No. Name resolution works and the SMB service port is reachable. Check the user's approved account, group membership, and both share and NTFS permissions. Correct only the permission that blocks the intended access, then test the share again as that user. The evidence does not justify a broader firewall change.
:::

:::exam-lens Exam focus
- Join a PC to a domain or workgroup and know the requirements.
- Share files and printers and map network drives.
- Configure IP addressing, DNS, gateways, network profiles, proxy, VPN and metered connections.
- Allow applications through the Windows firewall.
:::

## Summary

- Domains centralize accounts and policy; workgroups do not.
- Domain clients must use internal DNS.
- Effective share access is the more restrictive of share and NTFS permissions.
- Network profile (Public, Private, Domain) changes firewall and sharing behavior.
- Configure VPN and proxy in Settings or with vendor clients.
