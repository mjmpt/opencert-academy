---
id: lpidev-l-013
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.5
lang: en
title: Read license obligations at the distribution boundary
summary: Identify license terms in dependencies and preserve required notices when shipping a service.
origin: ai-draft
sources:
- url: https://spdx.org/licenses/MIT.html
  title: MIT License, SPDX
  checked: '2026-12-13'
  expect:
  - Short identifier
  - shall be included in all copies or substantial portions
- url: https://spdx.org/licenses/Apache-2.0.html
  title: Apache License 2.0, SPDX
  checked: '2026-12-13'
  expect:
  - Apache License 2.0
  - You must give any other recipients of the Work or Derivative Works a copy of this License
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
A regional health software vendor is preparing an appliance image for customer sites. The image includes a command-line utility under MIT terms and a Java library under Apache License 2.0. The release checklist has a single field called “open source approved,” but no one has verified what the shipped image must contain.
:::

## What you need to know

### A license is a set of permissions and conditions

Copyright normally gives the rights holder control over copying, modification, and distribution. A license grants defined permissions subject to stated conditions. “Open source” does not mean that every license has identical terms, nor that attribution can be skipped because the software is free to download. A team should identify the exact license version and the work it covers before deciding how to package it.

A repository may contain several independently licensed components. The root license might cover the project’s own code while a vendored directory has its own notice. A package manifest can identify a license expression, but the expression is only as reliable as the metadata and review behind it. Read the upstream license file and relevant notices when the consequence matters. Record the component, version, source, license identifier, and any local modifications in the inventory.

### Permissive terms still have conditions

MIT permits broad use, modification, and distribution. Its central operational condition is preserving the copyright and permission notice in copies or substantial portions. That requirement applies even when the code is embedded into a larger commercial product. A compiled binary may not display a notice by itself, so distributors commonly include a third-party notices file or equivalent documentation with the package.

Apache-2.0 also permits use, modification, and distribution, but its notice mechanics are more detailed. Recipients need a copy of the license. Modified files must carry prominent notices stating that they were changed. If the upstream work includes a NOTICE file, its relevant attribution notices must be retained in an appropriate readable place. Apache-2.0 also includes an express patent license and a termination condition tied to patent litigation. Do not reduce these differences to “both are permissive.”

### Distribution is the practical checkpoint

An internal source checkout and a customer appliance raise different operational questions. The team should map where copies cross an organizational boundary: downloadable installers, container images, firmware bundles, hosted source archives, and customer support media. Distribution can also occur through a partner who receives the package. Decide what accompanies each form and make the process repeatable.

A notice file should name the component and license, retain the text required by that license, and preserve upstream copyright notices. It should not imply that the project authors own third-party code. If a binary is delivered without source, the required notices may still need to accompany the binary. Put them somewhere the recipient actually receives, such as a package directory, an “About” panel, or an included documentation archive.

### Comparison table

| License pattern | Typical packaging action | Review point |
|---|---|---|
| MIT | Include copyright and permission notice | Verify the notice travels with copies |
| Apache-2.0 | Include license, preserve applicable NOTICE text, mark modified files | Check upstream NOTICE and modifications |
| GPL family | Analyze corresponding source and other distribution obligations | Escalate integration and delivery model questions |

The table is a triage aid, not a legal conclusion. License versions and exceptions matter. A dependency may also combine files under different terms, and its repository-level statement may not cover every asset.

## How it works in practice

The release engineer starts with a component manifest and checks the actual package inputs. Suppose the appliance contains `fastlog` under MIT and `wirecodec` under Apache-2.0. The team records pinned versions and obtains the license and notice files from those same source revisions. It checks whether `wirecodec` ships an upstream NOTICE file and whether local patches changed source files.

The release pipeline can assemble a directory before signing the appliance:

```text
third-party-notices/
  fastlog-MIT.txt
  wirecodec-Apache-2.0.txt
  NOTICE
```

The filenames are organizational choices. The content must retain the upstream legal text rather than replacing it with a short paraphrase. The build should fail if an approved component lacks its expected license metadata. A human reviewer still resolves ambiguous files, dual licensing, exceptions, and missing provenance.

For `fastlog`, preserve the copyright line and permission notice in the shipped notices bundle. For `wirecodec`, include the Apache license text, carry relevant NOTICE attributions, and mark patched files with a clear change notice where the license requires it. Then inspect the final installer, not merely the source repository. A notice generated in a build directory but omitted from the signed image does not reach customers.

The team validates each distribution channel separately. The appliance includes the notices partition; the container image includes `/usr/share/doc/product/third-party-notices`; the support download contains the same inventory. A release manifest links each artifact hash to the source revision and notices bundle. This is useful during an audit because staff can answer which terms applied to the exact shipped artifact.

Finally, the engineer records unresolved questions rather than guessing. A library may include generated code, test fixtures, fonts, or bundled subcomponents with separate terms. The owner asks the upstream maintainer or legal reviewer to resolve those cases before release. This workflow treats a scanner as a detector, not as the authority that interprets a license.

### Preserve evidence through rebuilds

The health vendor has two independent build pipelines because the appliance and its container are assembled by different teams. The owner defines one canonical inventory format and allows each pipeline to add artifact-specific paths. This avoids a common mismatch where the appliance notices include a component that the container build no longer uses, while a newly added transitive library appears only in the container. The release manager compares each output against its own resolved dependency graph.

A clean rebuild is useful because developers sometimes copy a license file manually during an urgent release. That manual step can be lost when a later pipeline regenerates the package. Instead, treat license text and attribution as versioned inputs, keep their origin recorded, and make the package assembly step deterministic. If upstream changes a NOTICE file between releases, the new content should appear in the generated distribution after review.

The team also checks whether documentation describes a dependency as included when it is only an optional plugin. This distinction helps support answer customer questions and keeps the inventory aligned with shipped code. When the plugin is downloaded separately, that separate delivery path still needs its own review.


### Worked diagnostic: the notices bundle does not match the shipped image

A release review finds that the appliance contains `wirecodec` version 4.2, but the attached notices bundle lists version 4.1. The source inventory for the release also lacks the digest of the final appliance. The build log shows that the package manager resolved a newer transitive version after the inventory was generated. This is a provenance and packaging mismatch. The current evidence does not establish which license materials or notices belong with the artifact that will reach customers.

Hold the release and preserve the candidate appliance, package-manager resolution output, source revision, build run, artifact digest, and generated notices bundle. Reconstruct the resolved component list from the exact build inputs and compare it with the packaged filesystem. Check the upstream license and notice files for the exact component versions involved, recording their source references and checksums. Do not infer the contents from the previous release or replace a license file with a summary. If any license text, notice, or component provenance is missing or ambiguous, document the gap and escalate it to the designated legal reviewer before release.

After the reviewer resolves the question, record the decision and the required artifact action in the release evidence. Rebuild the notices from versioned inputs, regenerate the artifact, and inspect the final package to verify the intended files travel with it. Record the new package digest and inventory together. The check is complete only when the evidence describes the artifact actually being distributed, not just the source repository or an earlier build.
:::predict Evidence: the appliance contains `wirecodec` 4.2, but its notices bundle lists 4.1 and the final appliance digest is absent from the inventory. What should happen before publication?
Hold release, preserve the candidate artifact and build evidence, reconstruct exact resolved components, and document the missing provenance. Escalate ambiguous license or notice questions to the designated legal reviewer.
:::

:::warning Common pitfalls
- **Treating a permissive license as no-conditions.** Preserve required copyright and license notices.
- **Keeping notices only in the source checkout.** Check the customer artifact after packaging.
- **Assuming the root license covers vendored files.** Inventory components and inspect their own metadata.
- **Dropping an upstream NOTICE file.** Check Apache-2.0 materials and carry applicable attributions.
- **Trusting a scanner’s guessed license.** Confirm the license against the exact upstream revision.
:::

:::exam-lens Exam focus
- Distinguish permissions from the conditions attached to those permissions.
- Recognize that MIT and Apache-2.0 both allow broad reuse but have different notice workflows.
- Identify the point where a recipient receives a copy as a key compliance control.
- Explain why component-level provenance is needed in a product with multiple dependencies.
:::

## Summary

- Open source licenses grant permissions with conditions that differ by license and version.
- MIT notice preservation and Apache-2.0 license and NOTICE handling are not interchangeable.
- Distribution artifacts must carry the relevant notices to recipients.
- A component inventory should tie versions and licenses to the actual release.
- Automated detection supports review but does not settle ambiguous legal questions.
