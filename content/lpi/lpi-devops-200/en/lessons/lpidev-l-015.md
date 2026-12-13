---
id: lpidev-l-015
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.5
lang: en
title: Build an open source compliance workflow
summary: Make license, attribution, and provenance checks part of a repeatable software release.
origin: ai-draft
sources:
- url: https://opensource.org/licenses
  title: OSI Approved Licenses
  checked: '2026-12-13'
  expect:
  - allow software to be freely used, modified, and shared
  - must go through the Open Source Initiative’s license review process
- url: https://spdx.org/licenses/BSD-3-Clause.html
  title: BSD 3-Clause License, SPDX
  checked: '2026-12-13'
  expect:
  - Redistributions in binary form must reproduce
  - Neither the name of the copyright holder nor the names of its contributors may
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A small observability company ships a server package every month. Each release pulls libraries from several package registries, and a customer audit found a missing copyright notice in the prior bundle. The engineering lead needs a release process that catches license and provenance gaps without asking developers to memorize every license.

## What you need to know

### Inventory the software that actually ships

A software bill of materials or dependency inventory should describe components in the built artifact, not only direct declarations in a manifest. Transitive libraries can arrive through other packages. Generated code, copied snippets, fonts, and command-line utilities may also be included. Capture names, versions, package identifiers, source locations, checksums where available, and license evidence.

SPDX identifiers provide concise names for many standard licenses. A valid identifier improves data exchange, but it does not prove that the declared license applies to every file or that the project has authority to distribute it. Compare metadata with upstream license and notice files. Record “unknown” when evidence is missing. Do not silently substitute the most common license used by that project.

### Convert terms into release actions

The inventory is useful when it drives concrete tasks. A permissive license may require preservation of a copyright and license notice. BSD-3-Clause additionally restricts using the copyright holder or contributor names to endorse derived products without permission. Apache-2.0 has its own license-copy and NOTICE considerations. Copyleft licenses can require source availability or other recipient rights when covered software is distributed.

The release record should connect each action to the component and artifact. For example, “include upstream notice in `THIRD_PARTY_NOTICES`” is testable. “Compliant with open source” is too broad to verify. When a license is unusual, dual, modified, or unclear, route it to a designated reviewer before release. A scanner can flag a change from MIT to GPL; a person decides what that means for the product.

### Make ownership and evidence explicit

Assign an owner to each dependency change. The owner confirms the source, version, license evidence, and whether local modifications occurred. The reviewer checks policy and conditions. Release engineering verifies that required material is present in the final package. Keep the evidence with the source revision so an auditor can reconstruct why a version was approved.

A useful record has the artifact digest, source commit, component list, license identifiers, included notices, exceptions, review decisions, and the location of any corresponding source offer. Retain the record according to the organization’s release policy. This is operational traceability, not a substitute for legal advice.

### Comparison table

| Control | Detects or records | Does not decide |
|---|---|---|
| Package manifest | Declared direct dependencies | Complete shipped inventory |
| License scanner | Candidate identifiers and changes | Definitive interpretation of a combination |
| Notice bundle check | Expected files in a package | Whether the selected text is legally sufficient |
| Human review | Context and policy exceptions | Whether build output matches the approved record |
| Artifact inspection | What recipients actually receive | Rights the organization does not possess |

Controls work best together. A release can pass a scanner while omitting a notice from the installer. Conversely, a notice bundle can be complete while an unreviewed dependency has entered the build. Pair automated checks with artifact inspection and an accountable review path.

## How it works in practice

The observability company adds a dependency update to a pull request. Continuous integration generates an inventory from the resolved lock files and the final package staging directory. It compares the new inventory with the last approved release. A changed version, license identifier, source repository, or notice file creates a review item.

The contributor attaches the evidence:

```text
Package: metrics-client 3.8.1
Source: upstream tag v3.8.1
License: Apache-2.0
Notice file: present
Local patch: none
Target artifacts: linux package, container image
```

A reviewer verifies the upstream files and checks whether the package includes additional dependencies. The release job gathers required license texts and attribution notices into the distribution. A package test opens the archive and confirms that the notices directory exists and is not empty. A separate container check inspects the image filesystem. If the software is installed through a package manager, package metadata can point users to the documentation location.

When a dependency’s license changes, the build blocks pending review rather than copying the previous approval. The reviewer checks whether the new terms fit the product’s distribution and source delivery model. If the team cannot resolve the question, it pins the last approved version or selects another dependency while review proceeds. That is a release control, not a judgment that one license is inherently unacceptable.

At publication, the pipeline records checksums for artifacts and the inventory. It stores the exact notices bundle alongside each package. Support staff can then answer which component version and notice applied to a customer’s installation. If an upstream correction arrives later, the team can identify affected releases and decide on an appropriate response.

The monthly process also improves developer habits. A short contribution template asks for upstream URL, version, license file, modifications, and reason for selection. The template reduces back-and-forth, while policy documentation explains which changes need specialist review. Keep the instructions focused on actions. Developers should know when to stop and who to contact, rather than being asked to make legal interpretations outside their role.

### Handle exceptions without losing the audit trail

A blocked dependency does not need to create an informal side channel. The service owner can request an exception with a named business reason, affected versions, deployment scope, and expiration or review date. The approver records compensating actions, such as replacing the component before the next major release or publishing a required source archive. The exception should not change the inventory label to make a report appear clean.

When an upstream project offers dual licensing, keep both choices and the selection evidence. A package may be available under different terms for different uses, and the organization should record which grant it relies on. If an exception file accompanies a license, link it to the exact component and version. Do not copy an exception from a neighboring dependency because its wording looks similar.

A mature workflow also tests the notice presentation. Legal text can be technically present but difficult for a recipient to locate. The product documentation should explain the location, and the user interface should not truncate notices or turn them into an inaccessible image. The test can check expected files and the release reviewer can confirm that a recipient can read them.

Finally, incident response needs a path for new information. If a rights holder disputes provenance or the team finds a mislabeled dependency, preserve the affected artifact and inventory, notify the responsible owner, and assess which releases contain the component. Correcting a current package without knowing the historical scope leaves customer support unable to answer what was shipped.

## Common pitfalls

- **Scanning only direct dependencies.** Inspect the resolved and packaged dependency set.
- **Treating a license identifier as proof.** Check actual upstream files and component scope.
- **Generating notices without checking artifacts.** Inspect every published format.
- **Failing open on unknown licenses.** Block or escalate until someone resolves the evidence gap.
- **Keeping approval detached from versions.** Tie decisions to exact revisions and artifacts.

## Exam focus

- Describe the purpose and limits of an open source component inventory.
- Match license conditions to practical distribution tasks such as retaining notices.
- Explain why scanners support, but do not replace, compatibility analysis.
- Connect provenance records to repeatable releases and audit response.

## Summary

- Inventory the resolved components that reach each distributable artifact.
- Use exact identifiers and verify them against upstream license evidence.
- Translate terms into concrete notices, source, or review actions.
- Combine automated detection with human review and package inspection.
- Tie approval evidence to specific source and artifact versions.
