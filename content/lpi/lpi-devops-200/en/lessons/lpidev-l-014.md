---
id: lpidev-l-014
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.5
lang: en
title: Evaluate compatibility across dependency licenses
summary: Compare license conditions and integration facts before approving a dependency combination.
origin: ai-draft
sources:
- url: https://spdx.org/licenses/GPL-3.0-only.html
  title: GNU GPL version 3, SPDX
  checked: '2026-12-13'
  expect:
  - pass on to the recipients the same freedoms
  - you must show them these terms
- url: https://spdx.org/licenses/MPL-2.0.html
  title: Mozilla Public License 2.0, SPDX
  checked: '2026-12-13'
  expect:
  - Source Code Form
  - Modifications
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A logistics company plans to embed a GPL-licensed command-line utility in a proprietary dispatch product. The utility runs as a separate process and exchanges JSON over a local socket. A developer says the design is safe because the programs are separate, while procurement has only recorded “GPL” in a spreadsheet.
:::

## What you need to know

### Compatibility is a fact-specific review

License compatibility asks whether the permissions and conditions attached to the combined or distributed work can all be satisfied. It is not a universal ranking of licenses. The exact license version, exception, component boundary, modification, and delivery model can change the analysis. Record identifiers precisely, such as `GPL-3.0-only` versus `GPL-3.0-or-later`; do not collapse them to “GPL.”

A component’s license and the project’s preferred license are separate facts. A project may offer alternatives, or different files may carry different terms. A package manager’s metadata can be incomplete. Confirm the source repository, release tag, file headers, and any exception statement. If the license evidence conflicts, pause approval and ask an authorized reviewer to resolve it.

### Copyleft and source obligations

Copyleft licenses condition distribution of covered works on preserving specified freedoms and notices. GPLv3 explains obligations associated with conveying covered software, including providing recipients the license and making corresponding source available under its terms. The required form and delivery mechanism depend on the situation and exact provisions. A team should not infer that network access, internal use, or a separate process automatically settles the question.

The GPL text distinguishes the covered work from separate works, but whether a combined product forms one work can depend on technical and legal details. Process boundaries, communication protocols, linking, shared data structures, and distribution packaging are facts for review. A JSON socket is useful architecture evidence, not a magic license shield. Keep a diagram and dependency map to make the facts reviewable.

The GNU Lesser GPL, Affero GPL, and GPL have different scopes and conditions. An exception can alter how specified components may be combined. Never transfer an answer from one family member or version to another without checking the actual text.

### File-level and weak copyleft

MPL-2.0 uses a file-oriented concept of covered software. Its obligations attach to covered files and modifications under its terms, while a larger work may contain separate files under other terms. That distinction can support combinations that are handled differently from a whole-work copyleft model, but it does not mean “no obligations.” The team still needs to preserve notices and make source available for covered modifications as required by the license.

Permissive licenses such as MIT and BSD-3-Clause usually impose notice conditions rather than reciprocal source terms. Apache-2.0 adds its own requirements, including treatment of NOTICE materials and modified files. Compatibility is still affected by patent terms, attribution, trademark restrictions, and other dependencies. A package composed only of permissive components can still fail policy if attribution is missing or provenance is unknown.

### Comparison table

| License family | Review emphasis | Evidence to collect |
|---|---|---|
| MIT or BSD | Preserve required notices and disclaimers | Exact license text and copyright notices |
| Apache-2.0 | License copy, applicable NOTICE, changed-file notices | Upstream NOTICE and patch record |
| MPL-2.0 | Covered files and modifications | File map, source changes, distribution form |
| GPLv3 | Covered work, source obligations, conveyance facts | Architecture, packaging, source delivery plan |

This summary is for issue spotting. The license text controls, and a qualified reviewer should answer unresolved compatibility questions.

## How it works in practice

The logistics team first identifies the exact utility release and confirms its license. It records that the source tag carries GPL-3.0-only, checks whether an exception applies, and captures the package’s build instructions. It then maps the product boundary: the utility is a separate executable, launched by the dispatch service, and communicates through documented JSON messages. The installer distributes both executables in one customer bundle.

The engineering record should be factual and neutral:

```text
Component: route-helper 4.2
License evidence: GPL-3.0-only in upstream tag v4.2
Modification: local patch changes output formatting
Integration: separate process, JSON over Unix socket
Distribution: both programs in one customer installer
Unresolved: treatment of combined distribution and corresponding source
```

This does not decide the legal result. It gives the reviewer the details needed to do so. The team must also determine whether the local patch is conveyed and how recipients can obtain the corresponding source if required. It should not treat an internal source mirror as satisfying a customer-facing obligation without checking the license terms and delivery arrangement.

The review compares alternative designs. Replacing the utility with a permissively licensed implementation may reduce obligations, but the team must verify that the replacement actually has acceptable terms and equivalent functionality. Keeping it as an optional separately downloaded tool changes the facts but does not itself guarantee compatibility. Removing the dependency is another option. The decision record names the approver, selected version, required notices, and any source delivery step.

For an MPL-2.0 library, the same team would map the exact files and changes. If a fix modifies an MPL-covered source file, that modified file remains central to the source review. Separate product files can have separate licenses, but the team should not merge code or copy substantial sections without reassessing the boundary. The release bundle should include the required license notices and source access method for covered material.

The dependency gate can automate evidence collection: license identifier, source URL, version, checksum, notice-file presence, and whether local patches exist. A policy rule can reject missing or unreviewed identifiers. It cannot reliably decide every combined-work question. Escalate when the combination, exception, patent terms, or distribution model is uncertain. After approval, include the conditions in release tasks and re-open review when an upgrade changes the license or architecture.


### Worked diagnostic: an integration fact is missing from the review record

A dependency review for `route-helper` records `GPL-3.0-only` and says “separate process,” but does not state whether the utility and dispatch product are distributed in one installer. The package manifest confirms both executables are present in the customer bundle. The architecture diagram shows JSON over a local socket, and a local patch changes the utility's output. These are concrete facts the reviewer needs. They do not, on their own, establish a legal conclusion about the combination.

Pause the approval decision and complete the factual record: exact upstream version and license evidence, patch diff, process and communication boundary, package contents, customer delivery path, and any source or notice materials currently included. Preserve the manifest, hashes, diagram, build record, and proposed release artifact. Do not characterize the bundle as compatible or incompatible based only on the process boundary. Send the complete record to the designated legal reviewer and ask which release actions or additional evidence are required. If the reviewer identifies a gap, track it to an owner and keep the release decision open until the required response is documented.

When a decision arrives, attach it to the exact component version and artifact. Update the inventory and release checklist with the reviewer-approved action, then inspect the candidate package to verify that the documented materials are present. Reopen review if the version, patch, packaging, or delivery model changes. This process keeps engineering observations separate from legal interpretation.
:::predict Evidence: the customer installer contains both the GPL-3.0-only utility and dispatch product, but the review record says only “separate process.” What is the next appropriate action?
Complete and preserve the exact version, patch, architecture, package, and delivery facts, then escalate them to the designated legal reviewer. Do not infer a conclusion from the process boundary.
:::

:::warning Common pitfalls
- **Treating a process boundary as decisive.** Record the integration facts and obtain review of the actual combination.
- **Writing only “GPL” in the inventory.** Preserve exact version and any “only” or “or later” choice.
- **Assuming weak copyleft means no source obligations.** Map covered files and modifications.
- **Approving an upgrade from the old version’s review.** Recheck license files and exceptions for every pinned release.
- **Using a scanner result as legal advice.** Use it to find evidence, then resolve the conditions.
:::

:::exam-lens Exam focus
- Explain that license compatibility depends on license terms and how works are combined and distributed.
- Distinguish permissive, file-oriented copyleft, and stronger reciprocal licensing patterns.
- Identify source availability and notice duties as potential distribution requirements.
- Recognize why exact license versions and exceptions matter.
:::

## Summary

- Compatibility is a review of actual terms, versions, modifications, and delivery facts.
- Architecture facts inform analysis but do not independently determine a legal outcome.
- GPL and MPL use different copyleft models and need distinct review questions.
- Maintain a provenance record and revisit it when components or delivery change.
- Escalate ambiguous combinations instead of treating automated labels as conclusions.
