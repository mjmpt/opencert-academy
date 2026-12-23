---
id: lfcs-l-034
exam: lfcs
exam_version: No version identifier published on the current official pages checked
objective_ids:
- lfcs-users-and-groups-5
lang: en
title: Resolve LDAP users and groups through SSSD
summary: Configure an SSSD LDAP identity domain, connect it to Linux name service lookups, and troubleshoot
  user and group resolution safely.
origin: ai-draft
sources:
- url: https://sssd.io/docs/quick-start.html
  title: SSSD Quick Start Guide
  checked: '2026-12-13'
  expect:
  - Quick Start LDAP
  - The bind user and the bind password are only necessary if
- url: https://manpages.debian.org/bookworm/sssd-common/sssd.conf.5.en.html
  title: sssd.conf(5), Debian Manpages
  checked: '2026-12-13'
  expect:
  - "the configuration file for SSSD"
  - "The file has an ini-style syntax and consists of sections and parameters"
- url: https://sssd.io/troubleshooting/basics.html
  title: "SSSD identity and authentication troubleshooting"
  checked: '2026-12-23'
  expect:
  - "getent passwd"
  - "caches identity information"
- url: https://man7.org/linux/man-pages/man1/getent.1.html
  title: "glibc getent NSS selection"
  checked: '2026-12-23'
  expect:
  - "Override all databases with the specified service"
- url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/9/html/configuring_authentication_and_authorization_in_rhel/configuring-sssd-to-use-ldap-and-require-tls-authentication_configuring-authentication-and-authorization-in-rhel
  title: "Red Hat Enterprise Linux 9 SSSD with LDAP and TLS"
  checked: '2026-12-23'
  expect:
  - "authselect select sssd with-mkhomedir"
  - "ldap_id_use_start_tls"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Directory identities are missing on one build host
A regional engineering company has added six Linux build servers and wants staff to use centrally managed LDAP accounts. The help desk can resolve a directory username on one host but not the others, and an administrator proposes copying `/etc/passwd` entries between systems. That would create divergent local identities and make account removal unreliable. The change request is to configure a supported client identity service, verify user and group lookups, and keep directory transport protected.
:::

## NSS, LDAP, SSSD and authentication

### Identity lookup is distinct from authentication

Linux programs request account information through the Name Service Switch (NSS). The system consults configured sources to answer questions such as a username's numeric UID, primary GID, home directory, and supplementary groups. LDAP stores directory objects and attributes. SSSD provides a local service that can retrieve and cache identity data from LDAP and other identity providers. Applications query the system interfaces rather than each implementing their own LDAP search logic.

Identity lookup and authentication are related but separate operations. NSS can return a user's UID and groups, while PAM and an authentication provider handle login checks. A successful `getent passwd` result proves that an identity record resolved. It does not prove that the account is permitted to log in, that its password is valid, or that its home directory exists. A user can also authenticate and still be denied by an access provider or service policy.

SSSD represents each identity source as a domain in `/etc/sssd/sssd.conf`. The `[sssd]` section names enabled domains and services. A `[domain/name]` section configures that domain's identity and authentication providers, LDAP URI, search base, schema behavior, and TLS settings. The LDAP provider is one configuration choice. Environments using Active Directory commonly use SSSD's AD provider, which handles AD-specific behavior. Avoid selecting a provider based only on the fact that the directory speaks LDAP.

### Stable numeric identity matters

Linux file ownership stores numeric user and group IDs, not usernames. If a directory user maps to UID 12040 on one host and UID 23040 on another, files may appear to have the wrong owner even though both names look correct. The identity source must provide consistent UID and GID values, or the chosen SSSD provider must apply a consistent mapping. Confirm the directory schema and mapping policy before enabling services on a fleet. Changing an established mapping later can make existing files appear owned by a different account.

Group membership can be nested or large. SSSD may cache identity and group data, so a change made in the directory may not be reflected immediately on a client. Use the supported cache invalidation or expiry process for the installed distribution, and verify lookups again. Do not edit `/etc/passwd` or `/etc/group` to mask an unresolved directory issue. A same-name local and remote account can produce confusing ownership and access decisions.

### Secure transport and configuration handling

A client must validate the LDAP server's certificate when using TLS. Configure the correct CA trust and require certificate validation. StartTLS upgrades an LDAP connection, while LDAPS begins with TLS; choose the mode supported by the service and configure it consistently. Do not enable both modes for one endpoint without a specific documented design. Protect any bind credentials as secrets and restrict access to the SSSD configuration file. A configuration that enables lookups over an unprotected channel can expose credentials or identity data.

Use the distribution's supported authentication configuration tool to connect SSSD with NSS and PAM. On current RHEL releases, Red Hat documents `authselect` for selecting authentication profiles. Directly overwriting generated PAM files can be lost during package updates or conflict with the selected profile. Validate the change with a second session or console access before closing the current administrative session.

| Layer | Responsibility | Useful check |
|---|---|---|
| LDAP directory | Stores account and group attributes | Verify the intended entry and numeric IDs with directory administrators |
| SSSD domain | Connects to the configured identity provider and caches data | Inspect SSSD service state and domain logs |
| NSS | Answers local user and group lookup requests | `getent passwd user` and `getent group group` |
| PAM and access policy | Determines authentication and login authorization | Test a controlled login and inspect policy configuration |
| Filesystem | Applies ownership and permission checks to numeric IDs | Check `stat`, groups, and access on a test path |

## Verify identity resolution on the new host

Assume the LDAP server is `ldap-id.example.net`, the directory base is `dc=example,dc=net`, and the CA certificate is installed at `/etc/openldap/cacerts/company-ca.pem`. These are sample names; use values confirmed by the directory team. A minimal SSSD LDAP domain can resemble the following. Exact package and profile commands vary by distribution, so follow its current integration guide:

```ini
[sssd]
services = nss, pam
domains = corp.example.net

[domain/corp.example.net]
id_provider = ldap
auth_provider = ldap
ldap_uri = ldap://ldap-id.example.net
ldap_search_base = dc=example,dc=net
ldap_id_use_start_tls = true
ldap_tls_reqcert = demand
ldap_tls_cacert = /etc/openldap/cacerts/company-ca.pem
```

The sample uses StartTLS and requires a trusted server certificate. If the server requires a service bind account for searches, configure it using the distribution's protected secret mechanism. Do not put an actual password into a ticket, source repository, or shell history. Check configuration ownership and mode according to the distribution's documented requirement before starting SSSD.

On an RHEL 9 host, select the supported SSSD profile with `authselect` as directed by the RHEL guide, then restart SSSD using the system service manager. Before restarting, validate syntax and retain console access. Check the service and domain status, then query NSS:

```sh
systemctl status sssd
sssctl domain-status corp.example.net
getent passwd builduser
getent group linux-builders
id builduser
```

A resolved passwd record should show a stable numeric UID, primary GID, home path, and shell. The `id` output should include the expected supplementary groups. Compare results across a known-good host and the new host. If `getent` returns nothing, establish whether DNS, routing, certificate trust, bind permissions, search base, filters, schema mappings, or SSSD domain activation is the failing layer. A successful ping only verifies an IP path; it says nothing about TLS negotiation or LDAP search permissions.

For a user who resolves but cannot authenticate, keep troubleshooting at the authentication and authorization layers. Check whether the account is locked or expired in the authoritative directory, whether the configured authentication provider is reachable, and whether an access provider or PAM rule denies the login. Do not solve an access denial by adding a local password entry with the same username. That obscures the actual policy failure and can produce an unintended local account path.

If directory data changed but the client still shows an old group list, first confirm the directory entry and the client domain status. Then use the supported SSSD cache management operation for that system, or allow the configured cache policy to refresh. Re-run `id` and `getent`. Record the host, user, timestamp, and before/after result so the directory team can compare client observations with its own logs. In a fleet rollout, pilot one host and one test account before selecting the profile on production systems.

SSSD troubleshooting guidance uses a keyed passwd lookup to check the client resolver. On a client with several identity sources, glibc's `getent -s sss` can select only the SSSD NSS service. Compare the result with a normal `getent passwd builduser` query to identify a possible local collision or source-order issue. A result from the SSSD path may come from its cache. Check domain status and verify any login through the approved PAM service after confirming the resolved UID and groups.

```console
$ getent -s sss passwd builduser
```

## Stale cache and inconsistent identity sources

- **Treating identity lookup as proof of login access.** Test NSS resolution and authentication policy as separate steps.
- **Copying remote users into local account files.** Keep one authoritative identity source and resolve collisions through account ownership.
- **Using inconsistent numeric IDs.** Verify UID and GID stability before users create files across multiple hosts.
- **Disabling TLS certificate checks to make a connection work.** Install the correct CA and require server validation.
- **Editing generated PAM configuration by hand.** Use the distribution's supported profile management workflow.
- **Assuming directory changes appear immediately.** Check cache behavior and verify refreshed group data with `id`.

:::exam-lens Trace identity, authentication and authorization
- Identify SSSD as the system service that connects Linux identity lookups to remote providers.
- Distinguish identity, authentication, and access provider responsibilities.
- Configure LDAP URI, search base, and TLS trust in the appropriate SSSD domain.
- Verify users and groups through NSS tools such as `getent` and `id`.
- Diagnose mapping and cache problems without creating conflicting local accounts.
:::

## Record the domain and numeric identity

- NSS applications obtain account and group records through configured name services.
- SSSD connects a Linux host to remote identity providers and can cache their data.
- LDAP lookup does not by itself prove a user can authenticate or log in.
- Stable UID and GID mapping is essential for consistent file ownership across hosts.
- Use validated TLS, protected configuration, supported PAM integration, and layer-by-layer checks.
