---
id: ghf-l-026
exam: github-foundations
objective_ids:
- ghf-6.1
lang: en
title: Protect account access with 2FA and passkeys
summary: Choose and maintain two-factor methods and passkeys while planning for recovery.
origin: ai-draft
sources:
- url: https://docs.github.com/en/authentication/securing-your-account-with-two-factor-authentication-2fa
  title: Securing your account with two-factor authentication (2FA) (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can set up your account on GitHub to require an authentication code in addition to your password when you
    sign in.
  - You can set up a variety of recovery methods to access your account if you lose your two-factor authentication
    credentials.
- url: https://docs.github.com/en/authentication/securing-your-account-with-two-factor-authentication-2fa/configuring-two-factor-authentication
  title: Configuring two-factor authentication (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Passkeys allow you to sign in securely to GitHub in your browser
  - passkeys satisfy both password and 2FA requirements
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Scenario
A nonprofit’s release engineer has a GitHub account that can publish signed releases and administer several repositories. The engineer enabled an authenticator app on a phone that is now being replaced, and asks whether a passkey can simplify sign-in without creating an account recovery risk. You need to explain the factors, enrollment choices, and recovery preparation before the old device is wiped.
:::

## What you need to know

### Two-factor authentication adds a second proof

Two-factor authentication, or 2FA, requires another proof in addition to the account password when signing in. The additional factor can be an authentication code, a security key, GitHub Mobile approval, or another supported method. The point is to make a stolen password insufficient by itself. A second factor helps only when the user protects it and can still access a recovery path.

GitHub describes several ways to configure 2FA. A time-based one-time password application generates codes. GitHub Mobile can approve a sign-in. A physical security key can authenticate in a compatible browser. SMS is supported only in certain countries, reflecting delivery limitations. The user should select methods that suit their threat model and devices, then verify them before depending on them for account access.

### Passkeys combine sign-in requirements

A passkey is a browser sign-in method associated with an authenticator, such as a platform authenticator or a compatible security key. GitHub documentation explains that when 2FA is enabled, a passkey satisfies both password and 2FA requirements, allowing sign-in in one step. Platform authenticators can include Windows Hello, Face ID, or Touch ID. A passkey’s convenience does not remove the need to plan for device loss or replacement.

GitHub’s setup documentation requires an account to have configured 2FA through a TOTP mobile application or SMS before adding a passkey. The settings path is Profile picture, Settings, Password and authentication, then Add a passkey. Authentication with the password or an existing method may be requested during setup. Since flows and labels can change, follow the current settings page rather than an old internal screenshot.

### Recovery is part of enrollment

Recovery codes and additional methods matter because an authenticator can be lost, damaged, or unavailable during travel. GitHub documents recovery methods and account recovery procedures. Keep recovery codes somewhere protected and separate from the primary device. Do not store them in a public repository, issue, or unprotected shared note. If the account belongs to an organization, loss of access may also prevent work on repositories, so the recovery plan has operational consequences.

When changing phones, first confirm that the new device can generate a code or approve a sign-in. Confirm a second method and recovery codes while the old method still works. Then remove or retire the old authenticator using the account’s current security settings. A user who deletes the authenticator app before confirming replacement access can be forced into recovery.

### Authentication differs by access channel

Browser sign-in prompts for the configured 2FA method when required. Command-line access uses its own authentication mechanism. For HTTPS Git operations, GitHub requires a personal access token in place of an account password. SSH operations use the configured SSH key; enabling 2FA does not change that SSH authentication flow. Do not paste an account password into a Git prompt or treat the browser passkey as an SSH key.

| Method | Typical use | Operational consideration |
|---|---|---|
| TOTP app | Enter a generated code in a browser flow | Keep a tested backup or recovery method |
| GitHub Mobile | Approve a browser sign-in | The signed-in mobile device must remain available |
| Security key | Authenticate in a compatible browser | Keep a second key or recovery option where practical |
| Passkey | Sign in with an enrolled authenticator | Protect device access and plan for device replacement |
| HTTPS token or SSH key | Authenticate Git/API tooling | Separate credential lifecycle from browser 2FA |

## How it works in practice

The release engineer still has the old phone and can sign in. They should not begin by deleting the authenticator. First, open the account’s Settings and Password and authentication area. Review the current 2FA methods and ensure recovery codes are available. If codes were previously downloaded, verify they are stored in the approved password manager or another restricted location. Generate a fresh set if needed, understanding that regenerating codes replaces the prior set.

Next, configure 2FA on the replacement device using the supported method. If choosing a TOTP app, scan the displayed QR code in that app and enter a generated code to complete registration. The code check confirms that the new app has the correct shared setup. Keep the old device active until the new method has been tested. If adding a passkey, follow the current GitHub setup sequence and complete the platform authenticator or security key prompt. GitHub may ask for an existing credential to authorize that change.

Test a fresh browser sign-in in a separate session before retiring the old phone. Confirm the new method works and verify the recovery codes remain accessible. Also test the release workflow separately. If it uses SSH, check the deployed SSH key and its access scope; browser 2FA enrollment does not configure command-line authentication. If it uses HTTPS, confirm the approved token is available through the team’s credential manager rather than a plaintext file.

After the checks pass, remove the old phone’s authenticator or revoke its access as appropriate. Record the date and method change in the organization’s access process without recording secrets. If the new device fails during setup, preserve the current working method and resolve the enrollment issue before wiping the old device.

For an incident involving a lost phone, use a remaining registered method or recovery code. If none are available, follow GitHub’s account recovery instructions. Organization owners should not ask the user to send recovery codes in chat. They should review the organization’s membership and repository access after account recovery, particularly if there is evidence that the device or session was compromised.

### Worked diagnostic: keep a working recovery path during device replacement

The engineer can still sign in with the old phone, so preserve that working method while enrolling the replacement. Confirm recovery codes are available in an approved protected location, configure the new supported factor, and test it in a separate browser session. Only after the new sign-in and recovery path work should the old authenticator be retired. Regenerating recovery codes replaces the previous set, so update the protected copy if that operation is needed.

Then check repository tooling separately. Browser 2FA enrollment does not configure SSH authentication, and HTTPS Git operations use an approved personal access token instead of an account password. Do not send recovery codes in chat or place them in an issue. If the new device setup fails, keep the old working method and resolve enrollment before wiping or replacing it.

:::predict Evidence: the engineer still signs in with the old phone but has not tested the replacement authenticator. The phone is scheduled for a factory reset today. What sequence reduces lockout risk?
Before resetting the old phone, confirm protected recovery codes, enroll the replacement method, and test a fresh sign-in in a separate session. Retire the old authenticator only after the new method and recovery path are confirmed. If setup fails, preserve the current working method and resolve the issue first.
:::

```oca-lab
{
  "id": "ghf-026-safe-authenticator-replacement",
  "type": "branch",
  "title": "Replace an authenticator without losing recovery",
  "prompt": "Synthetic account case: the release engineer can still sign in with the old phone, has not tested the replacement authenticator, and plans to factory-reset the old phone today. Choose the first action, then the safe completion check.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "What should happen before the old phone is reset?",
      "choices": [
        {
          "label": "Delete the current authenticator and rely on account recovery if needed.",
          "verdict": "avoid",
          "outcome": "Removing the only tested method before confirming replacement access can cause lockout.",
          "explain": "Keep a working method during enrollment."
        },
        {
          "label": "Confirm protected recovery codes and enroll the new method while the old one still works.",
          "verdict": "best",
          "outcome": "The current method remains available while replacement access is established.",
          "explain": "Recovery is part of enrollment, not an afterthought.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "What confirms it is safe to retire the old authenticator?",
      "choices": [
        {
          "label": "Test a fresh browser sign-in with the new method and confirm the recovery path remains accessible.",
          "verdict": "best",
          "outcome": "A successful new sign-in and protected recovery option reduce lockout risk.",
          "explain": "Test before removing the old method."
        },
        {
          "label": "Assume the setup is complete because the device displayed a passkey prompt.",
          "verdict": "avoid",
          "outcome": "Seeing a prompt does not establish successful enrollment or sign-in.",
          "explain": "Verify the actual sign-in path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Removing the old factor first.** Enroll and test the replacement before retiring a working method.
- **Treating a passkey as a recovery plan.** A lost device can still require a backup method or account recovery.
- **Saving recovery codes beside the device.** Store them in a protected location with separate access controls.
- **Confusing browser 2FA with Git authentication.** Use a token for HTTPS or an SSH key for SSH operations.
- **Assuming SMS works everywhere.** Check supported countries and prefer a reliable method for the user’s situation.
:::

:::exam-lens Exam focus
- Explain how 2FA adds a proof beyond the password.
- Recognize the available factor types and the role of passkeys.
- Plan recovery before replacing or losing an authenticator device.
- Distinguish browser sign-in from HTTPS token and SSH authentication.
:::

## Summary

- 2FA makes a password alone insufficient for a browser sign-in.
- Passkeys can satisfy both password and 2FA requirements when 2FA is enabled.
- Recovery codes and alternate methods should be verified before device replacement.
- Browser security methods do not replace HTTPS tokens or SSH keys for command-line access.
- Test new access before removing the old factor.
