---
id: pcse-l-1.3
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-1.3]
lang: en
title: "Managing authentication"
summary: "Configure Cloud Identity password and session management policies, implement SAML 2.0 single sign-on and OAuth controls, and enforce 2-step verification with phishing-resistant security keys."
origin: ai-draft
sources:
  - url: https://support.google.com/a/answer/139399
    title: "Enforce and monitor password requirements for users (Google Workspace Help)"
    checked: 2026-12-08
    expect: ["password"]
  - url: https://support.google.com/a/answer/60224
    title: "About SSO (Google Workspace Help)"
    checked: 2026-12-08
    expect: ["saml", "sso"]
  - url: https://support.google.com/a/answer/175197
    title: "Protect your business with 2-Step Verification (Google Workspace Help)"
    checked: 2026-12-08
    expect: ["2-step verification"]
  - url: https://cloud.google.com/docs/authentication
    title: "Authentication for Google Cloud APIs and services (Google Cloud)"
    checked: 2026-12-08
    expect: ["authentication", "oauth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Following a credential-stuffing alert against a contractor portal, your security operations center asks you to harden authentication across your Google Cloud organization. An assessment shows three gaps: Cloud Identity users have no minimum password length enforced and never have to re-authenticate their web or `gcloud` CLI sessions, several unvetted third-party web applications hold broad OAuth scopes to read project data, and 2-step verification (2SV) is optional with SMS codes allowed for privileged administrators. You must establish strict password, session, SSO, OAuth, and 2SV controls tailored by organizational unit and group.
:::

## What you need to know

### Password policies in Cloud Identity

When Cloud Identity handles passwords directly (for example, for break-glass super administrators, cloud-native users, or organizations without third-party SSO), configure strong password policies in the Google Admin console by **organizational unit (OU)** or group:

- **Minimum and maximum length**: Set a strong minimum password length (for example 12 or 16 characters; Google supports up to 100 characters) and enforce password strength checks that reject weak or common passwords.
- **Password reuse and expiration**: Prevent password reuse (at least the last 5 to 24 passwords). For expiration, modern guidance avoids arbitrary frequent forced rotation unless compromise is suspected, focusing instead on length, compromised-password detection, and mandatory 2SV.
- **Sync vs SSO behavior**: Remember that if users sign in through a third-party **SAML 2.0** IdP, password complexity and lockout rules are enforced by the third-party IdP during login, except for super administrators and SSO-exempt accounts who authenticate directly to Google.

### Session management policies

Session length controls how often users must re-authenticate to Google Cloud services, reducing the window of exposure if a browser session cookie or local `gcloud` credential cache is stolen:

- **Google Cloud session control (re-authentication policy)**: Available in the Admin console under Security -> Access and data control -> Google Cloud session control (with Cloud Identity or Workspace). You can require re-authentication for the **Google Cloud console**, **Google Cloud CLI (`gcloud`)**, and Google Cloud SDKs after a chosen period (such as 1 hour, 8 hours, 12 hours, or 16 hours) or require re-authentication on every session.
- **Web session duration**: Controls general Google web session lifetimes across OUs or groups (from 1 hour up to 14 days or more).
- **Balancing security and usability**: Apply shorter session durations (for example 4 to 8 hours) to privileged OUs and production administrator groups, while giving general users a standard workday window (for example 12 or 16 hours) so re-authentication prompts do not push engineers toward unsafe workarounds.
- **SAML interaction**: When Google Cloud session control triggers re-authentication for an SSO user, Google redirects the user back to the third-party IdP to verify their identity (if the IdP session is still active, configure IdP-side session lifetimes or `ForceAuthn` behavior accordingly).

### Setting up SAML 2.0 SSO and OAuth controls

Authentication flows across human sign-in and programmatic API access rely on **SAML 2.0** and **OAuth 2.0 / OIDC**:

- **SAML 2.0 for Single Sign-On**: Cloud Identity acts as the **Service Provider (SP)** and your corporate IdP (Entra ID, Okta, Ping) acts as the **Identity Provider (IdP)**. You configure the IdP's Sign-in page URL, Sign-out page URL, and X.509 verification certificate in the Google Admin console (either as the organization-wide default SSO profile or using **SSO profiles assigned to specific OUs or groups**). Group-based SSO profiles let you migrate pilot teams or keep break-glass groups on Google authentication without disrupting everyone else.
- **Network masks (deprecated/legacy consideration)**: Older single-profile setups used network masks, whereas modern Cloud Identity SSO profiles target OUs and groups cleanly.
- **OAuth 2.0 for Google Cloud APIs and third-party apps**: When developers use `gcloud auth login`, Application Default Credentials (`gcloud auth application-default login`), or third-party SaaS tools, OAuth 2.0 issues access and refresh tokens scoped to Google Cloud APIs (`cloud-platform` scope).
- **API Controls (OAuth App Access Control)**: In the Google Admin console under Security -> Access and data control -> API controls, restrict which third-party apps can request OAuth tokens for Google Cloud services. Set Google Cloud APIs to **Restricted** so unapproved third-party apps cannot obtain user consent for sensitive scopes; explicitly allowlist only vetted applications (`Trusted`).

### Configuring and enforcing 2-step verification (2SV)

**2-Step Verification (2SV)** is the most effective defense against phishing and credential stuffing. Google Cloud Identity supports multiple verification factors with very different security levels:

- **Security keys (FIDO2 / WebAuthn / Titan)**: Hardware keys or platform authenticators bound cryptographically to the origin domain. They are **phishing-resistant** because a fake login domain cannot trigger a valid assertion. Require **Only security keys** for super administrators, organization admins, and production operators.
- **Google prompt**: Push notification to an enrolled mobile device. Stronger than SMS, convenient for general users, but still vulnerable to MFA fatigue if not paired with number matching.
- **Authenticator app (TOTP)**: Time-based one-time passcodes generated locally on a device.
- **SMS and voice calls**: Vulnerable to SIM swapping and telecom interception. Disable SMS/voice codes for privileged accounts and phase them out across the organization.

When turning on 2SV enforcement for existing users, always set a **new-user enrollment period** (for example 7 to 14 days) and communicate instructions before changing enforcement from **Off** to **On**, so legitimate employees do not get locked out on enforcement day. Generate and securely store **backup verification codes** or require two enrolled security keys per admin in case one key is lost.

### Comparing 2-step verification methods

| 2SV Method | Phishing resistance | Vulnerability risk | Recommended audience |
|---|---|---|---|
| Security keys (FIDO2 / Titan) | High (origin-bound) | Hardware loss (mitigate with 2 keys) | Super admins, IAM/security admins, prod ops |
| Google prompt | Medium | Device theft or prompt fatigue | General corporate staff |
| Authenticator app (TOTP) | Low-Medium | Real-time phishing proxy | General staff without security keys |
| SMS or voice call | Low | SIM swapping, SS7 interception | Emergency fallback only; avoid for admins |

## How it works in practice

You implement a tiered authentication hardening plan across OUs and groups in Cloud Identity, then verify programmatic OAuth and session controls for `gcloud`.

1. **Create a dedicated Privileged Admins group and OU**: Place break-glass super admins and production security engineers in targeted groups (`sec-admins@bank.example`) and OUs so stricter policies do not block onboarding teams.
2. **Enforce password and 2SV policies**:
   - In the Admin console -> Security -> Authentication -> Password management: set minimum length to `14`, enforce password strength, and keep password reuse disabled.
   - In Security -> Authentication -> 2-Step Verification: enable enforcement for all OUs with a 7-day enrollment grace period. On the `Privileged Admins` OU, set allowed methods to **Only security key** (disabling SMS, voice, and TOTP) and require two registered keys per admin.
3. **Configure SSO profile assignment**:
   - Under Security -> Authentication -> SSO with third-party IdP: upload the IdP's X.509 certificate, entity ID, and sign-in URL into a named SSO profile, and assign that profile to the `Workforce` OU while leaving the `Break-Glass` OU assigned to **None (Sign in directly with Google)**.
4. **Enforce Google Cloud session control**:
   - Under Security -> Access and data control -> Google Cloud session control: set re-authentication frequency to `4 hours` for `sec-admins@bank.example` and `12 hours` for general developers, applying to both the Cloud console and `gcloud` CLI.
5. **Lock down OAuth app access**:
   - Under Security -> Access and data control -> API controls -> Manage Google Services: mark **Google Cloud** as **Restricted** so unverified third-party OAuth apps are blocked, then add vetted CI/CD or BI tools to the **Trusted** list by their OAuth Client ID.

Developers verify their updated authentication workflow on the CLI:

```bash
# Authenticate user interactively (respects SSO profile, 2SV, and Cloud session control)
gcloud auth login --update-adc

# Inspect the active authenticated account and credential scope
gcloud auth list
gcloud config get-value account

# If an admin session expires after 4 hours, re-authenticate cleanly
gcloud auth login --force
```

Finally, verify your IAM audit logs (`login` audit events in Admin console reporting and Cloud Audit Logs) to confirm no admin logins occur without `FIDO2` security key challenges and that restricted third-party OAuth client requests are blocked.

:::predict A privileged administrator reports that a security key prompt appeared during enrollment, but the sign-in log for the failed console session shows a successful SAML response from the corporate IdP followed by a Google session denial. Other users in the same OU can sign in. Which layer should the administrator inspect first?
Inspect the administrator's Google-side 2SV enrollment and privileged policy assignment first. The IdP assertion succeeded, and the failure occurs after that event, so changing the SAML certificate or relaxing the IdP policy is not supported by this evidence. Confirm the account's assigned OU or group policy and registered security keys through the approved recovery process.
:::

### Diagnose the authentication boundary from event order

Authentication controls are easier to troubleshoot when each system is treated as a separate boundary. A user password is checked by Google when Google handles sign-in, or by the external IdP when a SAML profile sends the user there. Google Cloud session control can require another authentication step after an initial sign-in. OAuth app controls govern whether an application can obtain or use authorized scopes. 2SV adds a factor to the interactive identity flow. These controls overlap in a user experience, but a failure at one stage does not prove that every other stage is misconfigured.

In the case above, the successful SAML response narrows the search. Confirm the event timestamps and the account that received the assertion. Then check whether the account is in the intended privileged OU or group, whether the policy requires a security key, whether the user has enrolled the required key, and whether a session reauthentication condition was reached. A successful response from an IdP does not establish that Google accepted the complete session. Likewise, a user saying “the password is correct” does not establish that the account satisfied 2SV or session policy.

A competing explanation is an IdP certificate or audience mismatch. That usually appears earlier in the federation exchange and would tend to affect more than one person assigned the same profile. Another possibility is that an administrator is in an unexpected group and received a stricter policy than peers. Compare the effective assignments rather than assuming that the OU label alone describes all policy. Do not remove the security requirement simply to restore access. Use a documented recovery method, confirm the account identity, and retain the audit trail.

For OAuth incidents, distinguish user sign-in from application authorization. A user can successfully authenticate and still be blocked from granting an app a sensitive scope because the app is not trusted under API controls. Record the client identity, requested scopes, resource, and policy decision. If the application is a required business tool, review its publisher, ownership, data handling, and minimum necessary scopes before allowlisting it. A blanket change from Restricted to permissive access hides the cause and increases exposure for every user.

Session controls also need precise interpretation. A browser prompt may be caused by a Cloud session reauthentication policy, a general web session limit, or the IdP's own session lifetime. A cached CLI credential is a different client context from a browser session. When a user reports that the console works but a command fails, record the command, account, active credential context, and time of failure. Avoid asking users to repeatedly authorize until the evidence is captured, because repeated prompts can obscure the original event sequence and encourage unsafe approval habits.

Policy rollout should use a pilot population with a known recovery contact. Communicate enrollment steps before requiring 2SV, verify that each privileged person has the required phishing-resistant authenticator, and confirm backup recovery arrangements. Test both a normal sign-in and a recovery scenario. For a SAML change, include a test user in the assigned group and a protected emergency account outside the external dependency. Keep the prior configuration and change record available until the pilot confirms the expected result.

SMS and voice methods provide weaker protection against account takeover than origin-bound security keys. They can still appear in legacy populations or recovery settings, so inventory the actual methods available to each user group. Do not infer the applied setting from a policy screenshot alone. Verify the user's effective enrollment options and the logged challenge type. For privileged access, a phishing-resistant factor should be the expected path, and recovery should require an accountable administrative process.

A useful incident note records the identity, assigned policy, event sequence, client type, IdP result, Google decision, factor result, and corrective action. This separates observed facts from hypotheses. In this example, the evidence points to Google-side factor or policy state because the SAML assertion succeeded and the denial followed it. If the account's assignment and enrollment are correct, compare the exact denial reason with session-control events before changing any SSO configuration.

:::warning Common pitfalls
- **Enabling 2SV enforcement immediately without an enrollment period.** Users who have not yet registered a second factor are locked out on the spot and overwhelm the helpdesk. Always announce and configure a new-user enrollment window first.
- **Allowing SMS or voice 2SV for privileged administrators.** SIM-swapping attacks bypass SMS codes easily. Restrict administrators to FIDO2 security keys (`Only security key`).
- **Forgetting that super administrators bypass SAML SSO.** Tightening password and MFA policies only inside Okta or Entra ID leaves Google Cloud super admin accounts unprotected unless you also enforce strong Cloud Identity password length and FIDO2 2SV on Google's side.
- **Ignoring `gcloud` CLI and OAuth tokens when setting web session timeouts.** Setting only general web session duration leaves long-lived `gcloud` CLI sessions or third-party OAuth refresh tokens active. Configure **Google Cloud session control** and **API Controls (OAuth App Access Control)** together.
- **Enrolling only one hardware security key per admin.** If an admin loses their single key, recovery requires super admin intervention or temporary bypass codes. Require at least two registered security keys per privileged user.
:::

:::exam-lens Exam focus
- Know how **Cloud Identity password policies** and **Google Cloud session control** apply by organizational unit (OU) and group, and how session control affects both console and `gcloud` CLI sessions.
- Understand **SAML 2.0 SSO** roles (Google as Service Provider, external IdP as Identity Provider), **SSO profiles by OU/group**, and the rule that **super administrators bypass third-party SSO**.
- Use **API Controls (OAuth App Access Control)** to block untrusted third-party apps from accessing Google Cloud APIs.
- Choose **security keys (Only security key)** for phishing-resistant 2SV on privileged accounts, and configure enrollment windows when rolling out 2SV.
:::

## Summary

- Password policies in Cloud Identity protect accounts that authenticate directly to Google, especially SSO-exempt break-glass super administrators.
- Google Cloud session control enforces periodic re-authentication across the Cloud console, `gcloud` CLI, and Google Cloud SDKs.
- SAML 2.0 SSO profiles can be scoped to specific OUs or groups, allowing safe staged rollouts while keeping break-glass accounts independent of the external IdP.
- OAuth App Access Control (`Restricted` Google Cloud APIs plus an explicit allowlist) prevents unvetted third-party apps from harvesting Cloud tokens.
- Enforcing 2SV with FIDO2 security keys provides phishing-resistant authentication for administrators and high-risk users.
