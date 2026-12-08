---
id: mist-l-2.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-2.1]
lang: en
title: "Juniper Mist cloud accounts, roles, and authentication methods"
summary: "Creating Mist cloud user accounts, assigning role-based access control permissions, and securing logins with two-factor authentication or SAML 2.0 SSO."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/administrator-roles/
    title: "Administrator Roles (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Super User", "Network Admin", "Helpdesk", "Observer", "Installer"]
  - url: https://www.mist.com/documentation/administrator-roles-for-switches/
    title: "Administrator Roles for Switches (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Switch Template", "cable test"]
  - url: https://www.mist.com/documentation/two-factor-authentication-mobile-authenticator/
    title: "Two Factor Authentication with Mobile Authenticator (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Two-factor Authentication", "authenticator app"]
  - url: https://www.mist.com/documentation/mist-sso-faq/
    title: "Mist SSO FAQ (Mist Documentation)"
    checked: 2026-12-08
    expect: ["SAML2.0", "NameID", "FirstName"]
  - url: https://www.mist.com/documentation/march-29th-2024-updates/
    title: "March 29th 2024 Updates (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Super Observer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An IT security audit flags your Mist organization for having 14 admins all assigned the `Super User` role, sharing local passwords without two-factor authentication, and relying on manual deprovisioning when contractors leave. At the same time, a tier-1 helpdesk engineer accidentally deleted a site WLAN while trying to bounce a client session, and a field cabling contractor asked for dashboard access just to place APs on a floorplan. You are tasked with redesigning Mist cloud access: mapping each team member to a least-privilege role, turning on authenticator-based 2FA for local break-glass admins, and rolling out SAML 2.0 Single Sign-On (SSO) tied to your corporate Identity Provider (IdP).

## What you need to know

### Mist user accounts and authentication methods

A Mist user registers on the regional Admin Portal (for example, `https://manage.mist.com`) by clicking **Create Account**, submitting their email and details, and clicking the email verification link. Once active, the same Mist account provides access to both the Mist Dashboard and the Mist Support Portal, and the user can manage password or personal preferences under the person icon (`My Account`).

Based on how it authenticates, a Mist user account belongs to exactly **one of three types**:

1. **Local Mist account**: Username and password stored in Mist Cloud.
2. **SSO account**: Authenticates through a SAML 2.0 Identity Provider (IdP), such as Okta, Microsoft Entra ID, Google Workspace, or ADFS.
3. **OAuth2 account**: Authenticates through an OAuth2 provider.

An account can only use one authentication type at a time. Keeping at least one local `Super User` account as a break-glass fallback is common practice so admins are not locked out if the corporate IdP becomes unreachable.

### Two-factor authentication (2FA)

For local Mist accounts, Mist supports **Two-factor Authentication (2FA)** using a mobile Time-based One-Time Password (TOTP) authenticator app such as Google Authenticator. Under `My Account`, the user checks **Enable Two Factor Authentication**, scans the displayed QR code with the authenticator app, and enters the generated token to activate 2FA.

Mist's built-in 2FA supports **authenticator apps only**; it does not send 2FA codes by SMS or email. During login, Mist validates the password first and then prompts for the rotating authenticator token. If a user replaces or loses their phone, they can recover access from the sign-in page using **Forgot your password?** to reset their password via the email recovery link (or via API).

### SAML 2.0 Single Sign-On (SSO) details

Mist supports any IdP compliant with **SAML 2.0** for Admin SSO (as well as guest access and PPSK self-provisioning). Key operational rules from Mist's SSO behavior include:

- **IdP-initiated vs SP-initiated login**: Mist supports both, with one critical requirement: the **very first login** for an SSO user must be **IdP-initiated**. For SP-initiated logins, the Entity ID configured in the IdP must match the Assertion Consumer Service (ACS) URL.
- **Signed assertions**: Both the SAML response and assertion must be signed by the IdP.
- **Case-sensitive attributes**: Mist looks for four exact attribute names in the SAML assertion: `NameID` (required, formatted as email or `unspecified`), `Role` (required unless `default_role` is configured via API), `FirstName`, and `LastName`. Incorrect capitalization causes missing names (displayed as `? ?`) or failed role mapping.

### Mist administrator roles and RBAC

A `Super User` views and invites administrators under `Organization > Administrators`. Mist enforces role-based access control (RBAC) across the organization and individual sites (or Site Groups):

- **Super User**: Unrestricted read/write access to the entire organization, including billing/subscriptions, organization settings, templates, claiming devices, and managing administrators.
- **Network Admin (All Sites Access)**: Read/write access to all sites and site-level features, plus limited organization-level access to **Audit Logs** and **Inventory** (where `Assign to Site` and `Rename` live). Can open and update support tickets from the GUI. For switches, can adopt switches, run utility tools (ping, traceroute, cable test, bounce port), access the switch shell, reboot, and assign switch templates to sites, but cannot claim or release switches, edit Switch Templates, or view the switch management root password.
- **Network Admin (Site Group or Specific Sites Access)**: Read/write access limited to assigned sites. Cannot configure organization-level features, cannot view Inventory or claim APs/switches, and has no access to support tickets from the GUI.
- **Helpdesk**: Read-only access to allowed sites (`Monitor`, `Clients`, `Access Points`, `Location`, `Analytics`, `Network` tabs), plus targeted troubleshooting actions on wireless APs and clients: locate, upgrade, or reboot a single AP; reconnect or reauthorize a Wi-Fi client; run RF Environment; start/stop/rename RF Recordings; and start/stop manual packet captures (PCAP). On switches, Helpdesk cannot run utility tools (ping, traceroute, cable test, bounce port), access the switch shell, reboot, or edit switch config.
- **Observer**: Read-only access to allowed sites (and read-only Inventory access if granted All Sites). No write actions and no organization-level configuration.
- **Super Observer**: Monitor-only access across the **entire organization** (all sites), including read-only visibility into templates and `Organization` pages under Access, WAN, Wired, and Wireless, except the `Administrators` page. Same API access level as Observer.
- **Installer**: Minimum access for field deployment. Can claim APs to the organization, assign APs to sites, and place APs on floorplan maps, but cannot unclaim or remove APs. Installers use the **API and Mist AI mobile app** (no native Admin Web UI access), and site/AP access expires after a timed grace period (7 days by default after last modification).
- **Switch Port Operator**: Limited role (also supported with SSO and MSP) for viewing and managing switch port configurations within permissions granted by a `Super User`.

## How it works in practice

To remediate the security audit, you map each team into least-privilege Mist roles and configure SAML 2.0 SSO with exact attribute capitalization.

Step 1: Assign roles in `Organization > Administrators` (or via SAML `Role` assertions):

- Two lead architects stay **Super User** (one local account with mobile authenticator 2FA kept for break-glass recovery).
- Regional engineers get **Network Admin (Specific Sites Access)** scoped to their regional Site Groups.
- Tier-1 NOC staff get **Helpdesk (All Sites)** so they can run manual PCAPs, reconnect clients, and reboot a hung AP without changing WLANs.
- Security auditors get **Super Observer** so they can inspect templates and policies org-wide without edit rights or access to the `Administrators` page.
- Field contractors get **Installer** so they can claim and place APs with the Mist AI app during the 7-day installation window.

Step 2: Configure SAML 2.0 attribute mapping in the corporate IdP so `Role`, `NameID`, `FirstName`, and `LastName` match Mist's exact casing:

```xml
<!-- Sample SAML 2.0 AttributeStatement excerpt for Mist Admin SSO -->
<saml:AttributeStatement>
  <saml:Attribute Name="NameID">
    <saml:AttributeValue>alex.rivera@example.com</saml:AttributeValue>
  </saml:Attribute>
  <saml:Attribute Name="Role">
    <saml:AttributeValue>helpdesk:all_sites</saml:AttributeValue>
  </saml:Attribute>
  <saml:Attribute Name="FirstName">
    <saml:AttributeValue>Alex</saml:AttributeValue>
  </saml:Attribute>
  <saml:Attribute Name="LastName">
    <saml:AttributeValue>Rivera</saml:AttributeValue>
  </saml:Attribute>
</saml:AttributeStatement>
```

Step 3: Have each new SSO user perform their **first login from the IdP portal** (IdP-initiated SSO) before bookmarking the Mist portal for SP-initiated login, and verify existing local admins enable TOTP 2FA under `My Account`.

### Mist administrator roles comparison

| Role | Org-level write access | Site-level write access | Support tickets & Inventory | Primary interface |
|---|---|---|---|---|
| Super User | Full (all settings, admins, templates) | Full | Full tickets & claim/unclaim | Admin UI & API |
| Network Admin (All Sites) | Audit Logs only (assign/rename in Inventory) | Full sites, switch tools & shell | Open/update tickets; cannot claim/release | Admin UI & API |
| Network Admin (Specific Sites) | None | Assigned sites & switch tools/shell | No tickets; no Inventory | Admin UI & API |
| Helpdesk | None | Single AP actions, client reconnect, PCAP | Read Inventory if All Sites; no switch tools | Admin UI & API |
| Observer | None | Read-only (assigned sites) | Read Inventory if All Sites | Admin UI & API |
| Super Observer | Read-only org pages (except Administrators) | Read-only (all sites) | Read-only Inventory | Admin UI & API |
| Installer | Claim AP to org (7-day grace period) | Assign AP to site, place on map | Cannot unclaim/remove APs | Mist AI App & API only |

## Common pitfalls

- **Giving Helpdesk staff the Network Admin role just to run packet captures or bounce clients.** `Helpdesk` already includes manual PCAPs, RF recordings, single-AP reboots, and Wi-Fi client reconnect/reauthorize without risking WLAN configuration edits.
- **Expecting Helpdesk to run switch cable tests or port bounces.** Wired utility tools (`ping`, `traceroute`, `cable test`, `bounce port`) and switch shell access require `Network Admin` or `Super User`.
- **Testing SP-initiated SSO before the user's first IdP-initiated login.** Mist requires the very first login for a new SSO user to be IdP-initiated, and SP-initiated login fails if the IdP Entity ID does not match the ACS URL.
- **Misspelling SAML attribute casing (`firstname` instead of `FirstName`).** SAML attribute names in Mist are case-sensitive; wrong casing leaves user names as `? ?` or breaks role assignment.
- **Trying to enable SMS or email 2FA in Mist.** Mist local 2FA only works with TOTP mobile authenticator apps, not SMS or email codes.
- **Giving an Installer Admin Web UI instructions.** Installers have no access to the native Admin Web UI and must use the Mist AI mobile app or API within their timed grace period.

## Exam focus

- Identify the three Mist account authentication types (local, SAML 2.0 SSO, OAuth2) and know that one account uses one type.
- Know the requirements for Mist 2FA (mobile authenticator app only, no SMS/email) and SAML 2.0 SSO (signed assertion/response, first login IdP-initiated, exact attribute names `NameID`, `Role`, `FirstName`, `LastName`).
- Distinguish every Mist role (`Super User`, `Network Admin` All Sites vs Specific Sites, `Helpdesk`, `Observer`, `Super Observer`, `Installer`, `Switch Port Operator`), especially what `Helpdesk` can trigger vs what requires `Network Admin`, and how `Installer` works.

## Summary

- Mist accounts are created on the regional portal and use one authentication type: local password, SAML 2.0 SSO, or OAuth2.
- Built-in Mist 2FA requires a mobile authenticator app (TOTP) and does not support SMS or email codes.
- SAML 2.0 SSO requires signed assertions, IdP-initiated first login, and exact case-sensitive attributes (`NameID`, `Role`, `FirstName`, `LastName`).
- RBAC separates `Super User`, `Network Admin` (All Sites vs Specific Sites), `Helpdesk`, `Observer`, `Super Observer`, `Installer`, and `Switch Port Operator`.
- `Helpdesk` can troubleshoot wireless clients and APs (including manual PCAPs) without write access, while switch utility tools and shell access require `Network Admin` or higher.
