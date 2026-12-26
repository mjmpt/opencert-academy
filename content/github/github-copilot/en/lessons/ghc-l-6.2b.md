---
id: ghc-l-6.2b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-6.2]
lang: en
title: "Troubleshooting suggestions, content exclusions, and network issues"
summary: Diagnose and resolve missing GitHub Copilot suggestions, unexpected content exclusions, outdated clients, TLS proxy errors, and firewall blocks.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-common-issues
    title: "Troubleshooting common issues with GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["diagonal line through it", "older clients cannot communicate", "status page"]
  - url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-network-errors
    title: "Troubleshooting network errors for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot-proxy.githubusercontent.com/_ping", "api.githubcopilot.com/_ping", "--verbose"]
  - url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-firewall-settings
    title: "Troubleshooting firewall settings for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["firewall", "allowlist", "urls, ports, and protocols"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Monday morning brings three urgent support tickets to your platform helpdesk: Developer A sees no inline completions inside `config/billing.ts` while Python files in another repo work fine; Developer B cannot get Copilot Chat or completions to connect at all behind the corporate VPN; Developer C updated repository content exclusions twenty minutes ago, yet a teammate still receives completions in an excluded file. You need a systematic troubleshooting playbook for suggestions, content exclusions, and corporate network connectivity.
:::

## What you need to know

### Diagnosing missing suggestions and client issues

When inline suggestions or Copilot Chat fail to appear, check issues in order from local client state to service availability:

1. **GitHub Status page**: Before changing local settings, check GitHub's Status page for active incidents affecting GitHub Copilot or specific AI models.
2. **Extension and IDE version**: GitHub updates Copilot extensions frequently. **Older clients cannot communicate with GitHub Copilot servers**, so always verify the extension is updated to the latest stable release across every workstation.
3. **Per-language or global disablement**: Check the bottom status bar icon. If completions were disabled globally or for the current language (such as Markdown or YAML), re-enable them from the status icon menu.
4. **Account / GHE.com sign-in**: Confirm the user is signed into the account holding the Copilot seat (and for Enterprise Managed Users on `*.ghe.com`, confirm the enterprise endpoint settings were updated before signing in).
5. **Organization policy restrictions**: If Chat or Agent mode is missing while inline completions work, check whether an organization or enterprise policy disabled that feature or IDE surface.

### Troubleshooting content exclusions

Unexpected exclusion behavior falls into two opposite cases:

- **Suggestions stopped in certain files (unexpectedly blocked)**: Look at the Copilot status icon in the IDE. If the icon has a **diagonal line through it**, a content exclusion rule matches the current file (or an open context rule applies). Hover over the icon to read the tooltip identifying whether a **repository** rule or an **organization** rule triggered the exclusion. Remember that excluded files also cannot inform suggestions in other files.
- **Content exclusions are not being applied (file still gets suggestions)**:
  1. Verify **scope**: Repository-level exclusions apply *only* to organization-owned repositories with Copilot enabled, not personal repositories. Organization-level exclusions apply only to users holding a seat from that organization.
  2. Check **client support**: Editors such as Vim/Neovim and Azure Data Studio do not enforce content exclusions, and older extension versions may ignore new exclusion rules.
  3. Check **pattern syntax and propagation**: Verify case-insensitive `fnmatch` path syntax (for example `"/dir/**"` rather than an unintended relative pattern) and allow propagation time or restart the IDE session.

### Resolving proxy, firewall, and TLS certificate errors

Corporate VPNs, HTTP proxies, TLS-inspecting firewalls, and DNS filters frequently break Copilot traffic. GitHub documents exact diagnostic endpoints to isolate completions versus Chat/agent connectivity:

- **Inline completions endpoint test**: `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` (expects HTTP `200`).
- **Copilot Chat endpoint test**: `curl --verbose https://api.githubcopilot.com/_ping` (expects HTTP `200`).
- **Testing through an HTTP proxy**: Add `-x http://YOUR-PROXY-URL:PORT -i -L` to `curl --verbose` to verify proxy routing and authentication.
- **Diagnosing certificate revocation / corporate CA issues**: If `curl` fails with a certificate or revocation error and only succeeds when testing with `--insecure`, the workstation or IDE lacks the corporate proxy's root/intermediate CA certificate in its trust store. **Do not leave `--insecure` or disabled SSL checks in production**; instead, install the organization CA certificate into the OS/Node/IDE trust store and verify corporate firewall allowlists permit required GitHub Copilot URLs, ports (HTTPS `443`), and protocols.

| Symptom | Most likely cause | Diagnostic command or UI check | Resolution |
| --- | --- | --- | --- |
| Status icon has diagonal slash | File matched repo or org content exclusion | Hover over status icon for tooltip | Expected if sensitive; otherwise adjust `fnmatch` pattern in GitHub settings |
| Exclusions ignored in repo | Personal repo, unsupported IDE (Neovim), or bad glob | Check repo owner, IDE matrix, and `fnmatch` pattern | Move repo to org, use supported IDE, fix path syntax |
| Extension fails to connect on old IDE | Deprecated Copilot extension version | Check IDE Extensions / Plugins version | Update IDE and GitHub Copilot extension/plugin |
| Completions fail on VPN / proxy | Blocked `copilot-proxy.githubusercontent.com` or proxy auth | `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` | Allowlist URLs/ports or configure `-x` HTTP proxy in IDE |
| Chat fails while completions work (or TLS error) | Blocked `api.githubcopilot.com` or untrusted proxy CA | `curl --verbose https://api.githubcopilot.com/_ping` | Allowlist chat endpoint and install corporate root CA cert |

## How it works in practice

Walk through the three helpdesk tickets using a repeatable diagnostic sequence.

For **Developer A** (no completions in `config/billing.ts`):

1. Ask Developer A to look at the bottom status bar icon in VS Code or JetBrains.
2. They report a **diagonal slash** over the Copilot icon; hovering displays `Excluded by organization policy: *.ts` or `*/config/**`.
3. Confirm with the org owner whether `config/billing.ts` belongs in the exclusion list. If `config/billing.ts` is non-sensitive application routing while `config/billing-keys.json` holds secrets, narrow the org/repo `fnmatch` rule from `"/config/**"` to `"/config/*-keys*"`.

For **Developer B** (no connection behind corporate VPN):

```sh
# 1. Test direct reachability to completions and chat ping endpoints
curl --verbose https://copilot-proxy.githubusercontent.com/_ping
curl --verbose https://api.githubcopilot.com/_ping

# 2. Test via the corporate HTTP proxy
curl --verbose -x http://proxy.corp.example.com:8080 -i -L https://copilot-proxy.githubusercontent.com/_ping
```

If `curl` reports `unable to get local issuer certificate` or a certificate revocation failure:

1. Test once temporarily with `--insecure` strictly to confirm the failure is TLS inspection rather than a firewall drop.
2. Export the corporate proxy root CA `.pem` file and register it in the developer OS trust store (and `NODE_EXTRA_CA_CERTS` if needed by Node-based extensions or Copilot CLI), then re-run `curl --verbose` *without* `--insecure` until it returns `HTTP/2 200`.
3. Collect IDE diagnostic logs (**Output > GitHub Copilot** in VS Code or **Help > Show Log** in JetBrains) if escalation to corporate networking or GitHub Support is needed.

For **Developer C** (exclusion not applying): check that the repo is owned by the Copilot-enabled organization (not a personal fork), verify the developer is using a supported IDE (not Neovim), inspect the `fnmatch` rule syntax, and reload the IDE window.

### Worked diagnostic: isolate the failing endpoint

Treat the two documented ping endpoints as separate tests. In the support scenario, inline completions work while Chat does not. A successful response from copilot-proxy.githubusercontent.com/_ping proves reachability to that tested endpoint only; it does not prove api.githubcopilot.com/_ping is reachable through the same proxy, allowlist, or TLS path. Capture each command's status and certificate error separately, with time and network context, before asking networking staff to change a rule.

For Developer A, the diagonal slash and tooltip are stronger evidence of an exclusion than absence of suggestions alone. Confirm whether the named rule is intended for that path and whether the file is in scope. For Developer C, distinguish propagation or client support from a pattern mismatch: verify repository ownership, supported editor, path pattern, extension version, and reload before editing the exclusion. These checks avoid removing a control merely to make one person's completion reappear.

If a verbose request fails certificate validation and succeeds only when checking is disabled, use that result to identify a trust-chain issue for escalation. Do not leave insecure mode or disabled strict-SSL as the fix. Have the responsible network administrator provide the approved corporate CA and confirm it is trusted by the relevant OS, IDE, or Node-based component; then repeat endpoint checks with normal validation. Keep logs free of credentials and tokens when sharing them in a ticket.

:::predict Evidence: Developer B gets HTTP 200 from copilot-proxy.githubusercontent.com/_ping, but api.githubcopilot.com/_ping reports an untrusted issuer and succeeds only with insecure certificate checking. What does this establish, and what is the safe next step?
It establishes that the tested completions endpoint is reachable and that Chat has a certificate-trust problem on this path. It does not establish that disabling verification is safe. Have networking staff correct the approved CA trust configuration, then retest the Chat endpoint with certificate validation enabled.
:::

:::warning Common pitfalls
- **Disabling SSL verification permanently (`--insecure` or `http.proxyStrictSSL: false`)**: Leaving TLS validation off exposes OAuth tokens and proprietary source code to interception; always install the proper CA certificate instead.
- **Testing only `github.com` reachability when troubleshooting Copilot**: Copilot uses dedicated endpoints (`copilot-proxy.githubusercontent.com` and `api.githubcopilot.com`); `github.com` working does not prove firewall allowlists cover Copilot.
- **Expecting content exclusions to work on a personal fork of an org repo**: Forking an organization repository to a personal namespace removes repository-level content exclusions.
- **Forgetting to update old IDE extensions before debugging**: Outdated extension builds lose server protocol compatibility and trigger misleading connection errors.
- **Confusing per-language completion disablement with content exclusions**: Per-language disablement turns off completions for a language (e.g., all `.md` files) without showing the content-exclusion diagonal slash tooltip.
:::

:::exam-lens Exam focus
- Recognize the **diagonal slash** on the IDE Copilot status icon and tooltip as the indicator of an active **content exclusion**.
- Know why **content exclusions** might not apply (personal repo instead of org-owned repo, unsupported client like Vim/Neovim, wrong `fnmatch` pattern, outdated extension).
- Recall the diagnostic endpoints **`https://copilot-proxy.githubusercontent.com/_ping`** (completions) and **`https://api.githubcopilot.com/_ping`** (Chat), and how `curl --verbose` with `-x` proxy flags isolates firewall, proxy, and TLS certificate issues.
- Know the initial triage steps for missing suggestions: GitHub Status page, updating outdated extensions, checking per-language toggles, and verifying org policies.
:::

## Summary

- Missing Copilot suggestions often trace back to GitHub service incidents, outdated IDE extensions, per-language toggles, or organization policies.
- An active content exclusion displays a diagonal line across the IDE status icon with a tooltip naming the governing rule.
- Content exclusions do not apply to personal repositories or unsupported editors like Vim/Neovim, and require valid case-insensitive `fnmatch` patterns.
- Troubleshoot corporate proxy, firewall, and TLS inspection issues using `curl --verbose` against `copilot-proxy.githubusercontent.com/_ping` and `api.githubcopilot.com/_ping`, plus IDE diagnostic logs.
