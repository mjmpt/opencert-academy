---
id: ghc-l-6.1b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-6.1]
lang: en
title: "Output ownership, contractual protections, and limitations"
summary: Understand ownership of GitHub Copilot suggestions, customer responsibility for generated code, and eligibility requirements under the Copilot Copyright Commitment.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/training/modules/github-copilot-management-and-customizations/
    title: "Management and customization considerations with GitHub Copilot (Microsoft Learn)"
    checked: 2026-12-18
    expect: ["contractual protections in github copilot", "disabling matching public code", "github copilot plans"]
  - url: https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features
    title: "GitHub Terms for Additional Products and Features (GitHub Docs)"
    checked: 2026-12-18
    expect: ["github generative ai services terms", "microsoft's product terms", "section j"]
  - url: https://docs.github.com/en/copilot/responsible-use/inline-suggestions
    title: "Application card: GitHub Copilot inline suggestions (GitHub Docs)"
    checked: 2026-12-18
    expect: ["public code matching", "limitations", "human review"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Legal counsel at an enterprise software vendor reviews your Copilot Business deployment before signing off on company-wide use. They ask three direct questions: does GitHub claim any copyright or license ownership over code produced using Copilot suggestions, what happens if an open-source author claims Copilot generated code resembling their repository, and what technical settings must stay turned on so the organization keeps contractual IP protection. You need to explain output ownership, customer responsibility, and contractual protections accurately.
:::

## What you need to know

### Ownership and responsibility for Copilot outputs

Across GitHub Copilot plans, GitHub's terms follow two foundational principles:

1. **You retain ownership of your code and suggestions you accept**: GitHub does **not** claim ownership over Copilot suggestions or the resulting code in your repositories. Output generated in response to your prompts and incorporated into your project belongs to you (governed by the applicable GitHub Generative AI Services Terms, Microsoft Product Terms when purchased through Microsoft, or Section J of GitHub Terms of Service for individual plans).
2. **You remain responsible for what you ship**: Because generative outputs are probabilistic and you own the final codebase, **you retain full responsibility** for verifying code correctness, security, license compatibility, and compliance with project requirements before merging or distributing software.

### Contractual protections and the Copilot Copyright Commitment

Under Microsoft and GitHub's **Copilot Copyright Commitment** (part of the contractual IP indemnification protections for commercial Copilot services):

- **What it covers**: If a third party sues an eligible commercial customer for copyright (or covered IP) infringement based on using GitHub Copilot or the output it generates, GitHub/Microsoft defends the customer and covers resulting adverse judgments or settlements under the governing commercial terms.
- **Who is eligible**: Protection applies to **paid commercial and enterprise plans** (such as **Copilot Business** and **Copilot Enterprise**) governed by commercial generative AI / product terms. It does **not** cover free tiers (such as Copilot Free) or unmanaged consumer usage outside the commercial terms.
- **Required mitigations (guardrails must stay enabled)**: To remain eligible for IP indemnification, customers **must not disable the built-in safety filters and required mitigations**, specifically keeping the **Suggestions matching public code** filter enabled (`Block`), respecting content filters, and **not intentionally prompting Copilot to reproduce copyrighted or infringing third-party works** or supplying inputs they lack rights to use.

### Practical limitations of outputs and legal safeguards

Even with contractual IP protection on commercial plans, engineering teams must understand practical output boundaries:

- **No originality guarantee across short snippets**: Standard idioms (such as a 5-line `for` loop or standard sorting comparator) naturally appear identically across thousands of projects; the ~150-character duplication filter targets substantial verbatim or near-verbatim matches rather than trivial expressions.
- **Unfiltered surfaces or disabled blocking**: If an organization switches `Suggestions matching public code` to `Allow`, or uses a surface/tool where `Block` mode is not enforced, developers must inspect `[Public Code References]` citations and verify license compatibility (for example GPL vs MIT/Apache) before accepting matching blocks.
- **Copyright law varies by jurisdiction**: While GitHub does not claim rights in your outputs, pure AI-generated text without sufficient human authorship may carry jurisdictional nuances regarding copyright registration; human engineering design, editing, and curation remain central.

| Topic | Commercial Business / Enterprise | Individual Free / Pro | Operational requirement |
| --- | --- | --- | --- |
| Does GitHub own Copilot output? | No; customer owns "Your Code" | No; user owns "Your Code" | User/org remains responsible for review and QA |
| Copilot Copyright Commitment / IP indemnity | Covered under commercial terms | Not covered by commercial enterprise indemnity | Purchase via Business/Enterprise commercial agreement |
| Public code matching filter (`Block`) | Required mitigation for indemnification | Configurable by user (recommend `Block` for proprietary work) | Keep set to `Block` at enterprise/org policy level |
| Intentional infringement / bad-faith inputs | Excluded from protection | Prohibited by Acceptable Use / Terms | Train developers never to prompt for verbatim copyrighted code |

## How it works in practice

Ensure your organization preserves full contractual protection and clear ownership records with four concrete governance steps:

1. **Lock `Suggestions matching public code` to `Blocked` at the enterprise level**: Open **Enterprise > AI controls > Copilot > Policies** and select **Disabled** (meaning matching public code is blocked and cannot be allowed by individual orgs). This guarantees the required mitigation stays active across every seat.
2. **Keep safety and content filters intact**: Do not attempt to bypass proxy or toxicity filters, and do not enable unapproved third-party wrappers that route prompts outside GitHub's managed Copilot safeguards.
3. **Train developers on acceptable prompting**: Document in internal engineering guidelines that engineers must never paste proprietary third-party code they are not licensed to use or ask Copilot to "reproduce library X verbatim."
4. **Verify license exposure when testing `Allow` in open-source sandboxes**: If a separate open-source lab org intentionally uses `Allow` mode, require engineers to inspect `[Public Code References]` logs and confirm license compatibility before committing suggested blocks.

Document these four controls in your security and legal sign-off memo, referencing the exact governing terms link (`GitHub Generative AI Services Terms` or `Microsoft Product Terms` depending on billing channel) alongside your enterprise policy audit snapshot (`action:copilot`).

### Worked diagnostic: separate output ownership from review responsibility

A team should make two statements when Copilot contributes to a change: who owns accepted code under applicable terms, and who is accountable for checking it before release. Output ownership and developer responsibility are separate principles. A claim that the user owns output does not establish that the code is correct, secure, compatible with project licensing, or suitable for release. Review does not transfer ownership to the tool.

For a commercial-plan question, verify the plan and governing terms before applying the Copyright Commitment. Confirm the required public-code matching mitigation and other stated safeguards remain enabled, and route legal interpretation through designated counsel. Do not promise that a commitment covers every output, plan, jurisdiction, or dispute. Keep the operational note factual: plan type, policy state, review evidence, and terms reference. Avoid recording assumptions as contractual guarantees.

A code review can then focus on the artifact. Inspect the diff, generated tests, dependencies, public-code references where available, and security findings. Ask the author to explain behavior not supported by tests. If the team intentionally experiments with Allow in a separate open-source sandbox, keep that activity distinct from proprietary work and follow its license review process. This connects contractual controls to human engineering checks without treating either as a substitute for the other.

:::predict Evidence: a commercial seat has the public-code filter blocked, but the diff has no test for an authorization branch and the author says the company owns it, so it is ready. What conclusion is supported?
The policy evidence addresses a stated mitigation, but it does not establish correctness or readiness. Review the authorization behavior and its tests before merging. Ownership and contractual protections do not replace the developer's responsibility to verify code.
:::

:::warning Common pitfalls
- **Setting `Suggestions matching public code` to `Allow` on a commercial Business/Enterprise org while assuming IP indemnity still applies unconditionally**: Disabling required public-code filtering voids a key condition of the Copilot Copyright Commitment.
- **Using Copilot Free or personal Pro seats for commercial product work**: Consumer and free plans lack enterprise administrative controls and commercial contractual IP indemnification.
- **Thinking GitHub owns code generated by Copilot**: GitHub explicitly disclaims ownership over generated suggestions; responsibility for testing, licensing, and shipping rests with the customer.
- **Assuming the Copilot Copyright Commitment covers intentional infringement**: Prompting Copilot to copy a specific copyrighted codebase or feeding unlicensed inputs disqualifies protection.
- **Ignoring license citations in surfaces where `Allow` is active**: Accepting flagged GPL-3.0 matches into a proprietary closed-source repository creates avoidable license contamination.
:::

:::exam-lens Exam focus
- Know that **customers retain ownership** of Copilot-generated code and **full responsibility** for validating, testing, and shipping it.
- Understand the **Copilot Copyright Commitment** / contractual IP protections: applies to paid commercial tiers (**Copilot Business** and **Copilot Enterprise**), not free/consumer tiers, and requires keeping **built-in safety mitigations** (especially blocking suggestions matching public code) enabled without intentional misuse.
- Identify which governing terms apply across plans (`GitHub Generative AI Services Terms`, `Microsoft Product Terms`, and `Section J` of GitHub Terms of Service).
:::

## Summary

- GitHub does not claim ownership over Copilot suggestions or your resulting code; developers and organizations remain accountable for every line shipped.
- Commercial plans (Copilot Business and Enterprise) include contractual IP protection under the Copilot Copyright Commitment when required guardrails remain active.
- Keeping public-code matching set to `Block` and avoiding intentional infringement are essential conditions for indemnification coverage.
- Always pair contractual protections with technical controls: content exclusions, CodeQL, dependency review, and human peer review.
