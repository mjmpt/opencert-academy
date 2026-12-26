---
id: sscp-l-2.1
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-2.1]
lang: en
title: "Authentication methods and their strengths"
summary: "Authentication proves an identity claim using knowledge, possession, inherence or context. Multifactor authentication combines independent factors so one theft is not enough. Password policy and throttling limit guessing, while password managers support unique secrets. Biometrics and tokens need fall back design that does not quietly weaken the whole system. Authentication logs and lockout behaviour reveal attacks against accounts."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/b/final
    title: "NIST SP 800-63B, Digital Identity Guidelines (NIST)"
    checked: 2026-12-10
    expect: ["Digital Identity Guidelines"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html
    title: "OWASP Authentication Cheat Sheet (OWASP)"
    checked: 2026-12-10
    expect: ["Authentication"]
  - url: https://csrc.nist.gov/glossary/term/authentication
    title: "NIST glossary, authentication (NIST)"
    checked: 2026-12-10
    expect: ["authentication"]
  - url: https://www.rfc-editor.org/rfc/rfc6238.txt
    title: "RFC 6238, TOTP One Time Password Algorithm (IETF)"
    checked: 2026-12-10
    expect: ["Time-Based One-Time Password Algorithm"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Attackers try thousands of common passwords against staff email accounts during one night, and the help desk sees a spike of lockouts the next morning. Management asks whether longer passwords alone would have stopped the attempt, and whether the firm should buy fingerprint readers for every desk. This lesson explains what each authentication factor proves, why combining independent factors changes the maths, and which supporting controls such as throttling, breach screening and logging must sit beside password rules.
:::

## What you need to know

### Factors of authentication

Authentication verifies a claimed identity by checking evidence the claimant presents. Something known includes passwords and PINs. Something possessed includes smart cards, hardware keys, phone authenticator apps and tokens that generate codes. Something inherent includes biometrics such as fingerprints, faces and iris patterns, which measure the person rather than a secret they carry. Context signals such as usual location, device and sign in time can raise or lower confidence, though context alone rarely authenticates. A single factor system fails when that one thing is stolen, guessed or shared. Multifactor authentication, usually shortened to MFA, combines at least two different factor types, so an attacker must compromise separate categories. A phished password plus a push approval to a stolen phone still fails the separation test if both arrived through the same device, which is why phishing resistant methods that bind the proof to the genuine site matter for sensitive accounts. Exam stems test factor counting carefully. A password plus a security question is still one knowledge factor. A card plus its PIN is possession plus knowledge, a true two factor pair.

### Passwords done properly

Passwords remain the most common knowledge factor, so their supporting rules decide real security. Length resists guessing better than tricky composition rules, and passphrases built from several words are easier to type and harder to brute force. Screening new passwords against known breached lists removes secrets attackers already possess. Storage must use a slow salted hash designed for passwords, never plain text or a fast general hash, so a database theft does not hand attackers usable passwords. Rate limiting and lockout or delay after failures slow online guessing, while alerting on bursts reveals campaigns. Reuse is the quiet killer: one breached site password tried across email, banking and work accounts causes most account takeovers. Password managers solve reuse by generating a unique secret per site, and organisations should make them easy to adopt. Forced rotation on a calendar encourages predictable increments such as Summer2025 becoming Summer2026, so many standards now require change on evidence of compromise rather than by date. Exam answers should pair length, breach screening, safe storage and throttling, and treat composition theatre as weak.

### Tokens, biometrics and fall backs

Possession factors range from phone apps that compute time based codes, described in RFC 6238, to hardware keys that answer cryptographic challenges from the genuine origin. Time based one time codes expire in about thirty seconds and resist replay, but a phisher can relay a live code during a call. Push approvals add convenience and a number matching prompt can stop fatigue attacks where victims approve unexpected requests. Hardware keys resist phishing best because the browser and origin are bound into the proof, at the cost of device purchase and replacement handling. Biometrics add convenience and cannot be forgotten, yet they are probabilistic, uneven across users, and impossible to reissue after a template theft. A fingerprint is also not a secret in the password sense, since traces are left everywhere. Fall back design decides real strength. If a lost biometric reader offers a single weak question, attackers simply choose the fall back path. Every recovery route, help desk reset and break glass account needs authentication at least as strong as the main route, with alerts on use.

### Operating authentication day to day

Daily operation decides whether good methods stay good. Provisioning enrols factors securely, recovery proves identity before resetting them, and leaver processes remove enrolments with the account. Help desk identity proofing deserves special care because social engineers attack resets, not sign in screens. Logs record successes, failures, factor types, devices and source addresses, feeding alerts for password spraying, impossible travel and approval fatigue patterns. Lockout policy balances security against denial of service: an attacker who can lock every account by failing sign ins harms availability, so progressive delays and risk based challenges often beat hard locks for internet facing services. Dormant accounts, shared service accounts and test accounts need inventory and either MFA enrolment or isolation, because attackers hunt the weakest enrolment in the estate. In exam stems, follow the recovery path and the exception list. The weakest account that can reach the asset defines the real authentication strength, whatever the policy document claims.

## How it works in practice

The firm responds to the password spraying night with layered authentication changes. The extract below shows the settings and logs used by the duty administrator.

```text
Authentication hardening extract, staff email service
Sign in protections now active:
  Breached password screening on signup and password change
  Progressive delay after 5 failures, alert after 50 failures per minute estate wide
  MFA required for email, VPN and finance systems, authenticator app or hardware key
  Number matching prompt on push approvals to reduce approval fatigue
Logs reviewed each morning:
2026-12-09 02:14:10  user=a.smith svc=imap src=203.0.113.44 result=fail reason=bad_password
2026-12-09 02:14:31  user=b.jones  svc=imap src=203.0.113.44 result=fail reason=bad_password
2026-12-09 02:21:05  user=a.smith svc=webmail src=198.51.100.9 result=success factor=mfa_push
Help desk reset rule: verify with manager call back plus government ID check for finance staff
```

The response layers independent defences instead of arguing about password length alone. Breach screening removes known secrets, delays slow the spray, MFA defeats the passwords that still land, and number matching blunts approval fatigue. Log review focuses on patterns across accounts from one source, which is how spraying differs from one forgetful user. Note the reset rule: help desk proofing was tightened for finance staff because attackers prefer the recovery door. For the exam, count factor types before accepting an MFA claim, then inspect storage, throttling, recovery and logging. Strong enrolment with a weak reset path is a weak system wearing a strong label.

### Comparison

| Method | Factor type | Main weakness to manage |
| --- | --- | --- |
| Password or passphrase | Knowledge | Reuse, phishing and guessing without screening and throttling |
| Time based code app | Possession | Live code relay during phishing calls |
| Hardware security key | Possession with origin binding | Cost, loss handling and device replacement checks |
| Push approval with number matching | Possession plus user context | Approval fatigue if prompts lack matching numbers |
| Fingerprint or face | Inherence | Cannot be reissued, varies by user, needs strong fall back |

Count independent factor types, not the number of prompts. Two knowledge questions are one factor, and a weak recovery path can reduce any method to one factor.

:::predict A portal asks for a password and a second memorized PIN. How many different factor categories are represented?
Both secrets are knowledge factors. To satisfy a requirement for distinct factor categories, verify that another category, such as possession of a registered authenticator, is actually required.
:::

```oca-lab
{
  "id": "sscp-2.1-review",
  "type": "branch",
  "title": "Check the recovery path",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Normal login requires a registered authenticator. The recovery desk accepts only a memorized answer. Which path needs review?",
      "choices": [
        {
          "label": "Test only whether normal login prompts for the authenticator.",
          "verdict": "avoid",
          "outcome": "Recovery remains outside the test.",
          "explain": "A prompt on normal login cannot establish how replacements are authorized."
        },
        {
          "label": "Assess how the desk verifies identity before replacing the authenticator.",
          "verdict": "best",
          "outcome": "The review covers the enrollment decision.",
          "explain": "Recovery can determine who receives the next trusted factor.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "An approved replacement has been enrolled. Which evidence should close the case?",
      "choices": [
        {
          "label": "Close when the shipment tracking page says delivered.",
          "verdict": "avoid",
          "outcome": "The account binding is unknown.",
          "explain": "Delivery does not demonstrate enrollment or revocation."
        },
        {
          "label": "Confirm the old device is revoked and the replacement works for the verified user.",
          "verdict": "best",
          "outcome": "Only the intended device remains usable.",
          "explain": "Both removal and enrollment must be verified."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Counting a password plus a security question as two factors.
- Imposing complex composition rules while ignoring breached password screening and reuse.
- Storing passwords with a fast hash or in plain text after a database incident.
- Buying biometrics while the fall back reset path accepts a single weak question.
- Enforcing MFA everywhere except dormant, shared and help desk reset accounts.
:::

:::exam-lens Exam focus
- Classify methods as knowledge, possession, inherence or context correctly.
- Require independent factor types and phishing resistant options for sensitive access.
- Apply length, breach screening, safe salted storage and throttling to passwords.
- Secure enrolment, recovery and help desk resets to the main authentication standard.
- Use authentication logs to detect spraying, fatigue approvals and impossible travel.
:::

## Summary

- Authentication proves an identity claim using knowledge, possession, inherence or context.
- Multifactor authentication combines independent factors so one theft is not enough.
- Password policy and throttling limit guessing, while password managers support unique secrets.
- Biometrics and tokens need fall back design that does not quietly weaken the whole system.
- Authentication logs and lockout behaviour reveal attacks against accounts.
