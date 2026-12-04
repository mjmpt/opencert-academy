---
id: aplus-l-2-2.10
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.10]
lang: en
title: "Browser installation and security settings"
summary: "How to install browsers from trusted sources, verify downloads, manage extensions and plug-ins, use password managers, secure connections and certificates, pop-up blockers, privacy settings, clearing data, private browsing, sync and proxy settings."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/
    title: "Microsoft Defender SmartScreen (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smartscreen"]
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446 The Transport Layer Security (TLS) Protocol Version 1.3"
    checked: 2026-11-24
    expect: ["tls"]
  - url: https://www.cisa.gov/secure-our-world/use-strong-passwords
    title: "Use strong passwords (CISA)"
    checked: 2026-11-24
    expect: ["password"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A user's browser has three toolbars, a search engine she did not choose, constant pop-ups and a warning on the company payroll site that "Your connection is not private". She also saves all her passwords in a text file on the desktop. You need to clean up the browser, explain the certificate warning, set up secure password storage and apply settings that stop this from happening again.

## What you need to know

### Installing browsers safely

- Download only from the **vendor's official site** or the OS app store.
- Verify the installer: Windows shows the **digital signature** in file properties; vendors may publish **hashes** (SHA-256) to compare with `Get-FileHash`.
- In organizations, deploy browsers with management tools so versions and settings are controlled.

### Extensions and plug-ins

Extensions add features but can read and change web pages, including those with passwords and banking data. Install only from the browser's **official store**, check the publisher and permissions, remove unused ones, and use policy to allow only approved extensions. Malicious or hijacked extensions are a common cause of redirects and pop-ups. Old plug-in technologies such as Flash are gone; modern browsers do not need them.

### Password managers

Browser **built-in password managers** and dedicated password manager apps store unique passwords securely, fill them only on the right site (which helps against phishing), and can generate strong passwords. Protect the manager with a strong master password and MFA. Never store passwords in text files or spreadsheets.

### Secure connections and certificates

**HTTPS** uses TLS to encrypt traffic and verify the server's identity with a **certificate** issued by a trusted certificate authority. Browsers show a padlock or site information icon. Warnings appear when:

- The certificate is expired.
- The name does not match the site.
- The certificate is self-signed or from an untrusted authority.
- Something is intercepting traffic (an on-path attack, or a captive portal).

Do not click through certificate warnings on sites that handle credentials. Report them to IT. In companies, internal sites may use certificates from an **internal CA** that company devices trust.

### Settings to know

| Setting | Purpose |
|---|---|
| Pop-up blocker | Stops unwanted windows; allow exceptions for trusted business sites |
| Clear browsing data | Removes cache, cookies and history; fixes some site errors |
| Clear cache | Forces fresh copies of pages |
| Private/incognito browsing | Does not keep history or cookies after closing; does not hide activity from the network or employer |
| Sync | Syncs bookmarks, passwords and settings across devices with a signed-in profile |
| Ad blockers and tracking prevention | Reduce ads and tracking scripts |
| Proxy settings | Direct traffic through a company proxy |
| Secure DNS (DNS over HTTPS) | Encrypts DNS lookups |
| Safe browsing / SmartScreen | Warns about known malicious sites and downloads |
| Default search engine and home page | Often changed by adware; reset to the approved setting |

### Profiles

Browsers support separate **profiles** for work and personal use, keeping cookies, passwords and extensions apart. Company policy can require signing in to a work profile.

### Managing browsers in a business

In organizations, browsers are configured centrally rather than one by one. Group Policy and MDM can set the home page and search engine, force-install or block extensions, turn on SmartScreen or safe browsing, require sign-in to a work profile, control password saving and sync, and set the proxy. Browser updates should be automatic, because browsers are one of the most attacked applications on a PC. Keep the number of supported browsers small, usually one main browser and one backup, so policies and testing stay manageable. When a business web application needs an old browser feature, record it as a risk and ask the vendor for a modern version rather than keeping an insecure browser configuration for everyone.

### Cookies and site data

Cookies store sign-in sessions and preferences. Clearing them signs the user out of sites and can fix login loops and stale pages. Third-party cookies are used for tracking across sites and are increasingly blocked by default. When troubleshooting a single site, clear its data only, rather than everything.

## How it works in practice

```text
1. Remove unknown extensions: browser menu > Extensions > remove the three toolbars
2. Reset browser settings to default (restores search engine, home page, startup pages)
3. Uninstall related programs in Settings > Apps; run a full Defender scan
4. Certificate warning on payroll site:
   - View certificate: issued to "payroll-portal.example", site is "payroll.example.com" -> name mismatch
   - Do not proceed; report to IT security; confirm correct URL from the intranet link
   - Result: user had bookmarked a look-alike phishing domain -> delete bookmark, reset passwords
5. Password manager: enable the company password manager, import from browser,
   delete the desktop text file securely, turn on MFA for the manager
6. Settings: pop-up blocker on, SmartScreen on, tracking prevention balanced,
   extensions limited to the approved list by policy
```

Verify a downloaded browser installer hash:

```text
PS> Get-FileHash .\BrowserSetup.exe -Algorithm SHA256
Algorithm Hash
SHA256    3A7F...C91D
```

Compare it with the hash on the vendor's site.

### Troubleshooting browsers

For slow or broken browsers: update the browser, disable extensions one by one, clear cache and cookies for the affected site, try a new profile, and reset settings. If a site works in a private window but not normally, an extension or stored cookie is the likely cause. If no site works, check the proxy setting and network.

Record what you removed and changed in the ticket, so the same cleanup can be repeated if the problem returns.

Follow up with the user a week later to confirm no pop-ups returned.

## Common pitfalls

- **Clicking through certificate warnings** on login pages.
- **Installing extensions from unknown sources.**
- **Saving passwords in files** or reusing them.
- **Believing private browsing hides activity** from employers or networks.
- **Disabling the pop-up blocker entirely** for one site instead of adding an exception.

## Exam focus

- Install browsers from trusted sources and verify signatures and hashes.
- Manage extensions and plug-ins, and use password managers.
- Understand secure connections, certificates and warnings.
- Configure pop-up blockers, clearing data, private browsing, sync, ad blockers, proxy and secure DNS.

## Summary

- Install browsers and extensions only from official sources.
- Use a password manager with MFA; never text files.
- Certificate warnings on credential pages mean stop and report.
- Reset browsers hijacked by adware and remove unknown extensions.
- Private browsing is not anonymity.
