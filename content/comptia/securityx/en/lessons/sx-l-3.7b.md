---
id: sx-l-3.7b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.7]
lang: en
title: "Key lifecycle, cryptographic agility, and standards migration"
summary: "Inventory cryptographic use, manage keys through their lifecycle, and plan standards changes with supported services and vendors."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management: General"
    checked: 2026-12-22
    expect: ["key management", "key-inventory management", "originator-usage period"]
  - url: https://csrc.nist.gov/pubs/cswp/39/upd1/considerations-for-achieving-crypto-agility/final
    title: "Considerations for Achieving Crypto Agility: Strategies and Practices (NIST CSWP 39-upd1)"
    checked: 2026-12-22
    expect: ["cryptographic (crypto) agility", "replace and adapt cryptographic algorithms"]
  - url: https://csrc.nist.gov/pubs/ir/8547/final
    title: "NIST IR 8547, Transition to Post-Quantum Cryptography Standards"
    checked: 2026-12-22
    expect: ["approach to transitioning", "post-quantum digital signature algorithms", "key-establishment schemes"]
  - url: https://csrc.nist.gov/pubs/fips/203/final
    title: "FIPS 203, Module-Lattice-Based Key-Encapsulation Mechanism Standard"
    checked: 2026-12-22
    expect: ["ML-KEM"]
  - url: https://csrc.nist.gov/pubs/fips/204/final
    title: "FIPS 204, Module-Lattice-Based Digital Signature Standard"
    checked: 2026-12-22
    expect: ["ML-DSA"]
  - url: https://csrc.nist.gov/pubs/fips/205/final
    title: "FIPS 205, Stateless Hash-Based Digital Signature Standard"
    checked: 2026-12-22
    expect: ["SLH-DSA"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A telecommunications company retains billing records for 15 years and signs firmware for equipment that may stay in service for a decade. The operations team finds key and certificate settings in several application repositories, device profiles, and a hardware security module. No one owns a complete inventory. The security architect must document where cryptography is used, maintain safe key lifecycles, and plan supported standards changes without interrupting billing or equipment updates.
:::

## What you need to know

### Manage keys through a defined lifecycle

Cryptographic key management includes the policies, roles, controls, and records that protect keying material. NIST SP 800-57 describes key lifecycle stages and the safeguards associated with each stage. Teams should define who may request, approve, create, use, back up, rotate, recover, deactivate, and destroy each kind of key.

During the pre-operational stage, define the key's purpose, allowed algorithms, generation method, owners, backup needs, and expected lifetime. Approved services should create keys using the organization's validated cryptographic modules. Operators should not generate business keys in ad hoc scripts or put key material into tickets, source control, or general-purpose storage.

During the operational stage, enforce access controls, separate duties, log administrative actions, and review usage. A cryptoperiod defines a period in which a key may be used for a particular purpose. NIST distinguishes originator use, such as protecting new information, from recipient use, such as processing information that was protected earlier. This distinction helps teams stop new use without losing access to retained records.

When a key is deactivated, remove it from new operations and retain it only for approved recovery or verification needs. Record who can use it and when retention ends. Destroy the key and its copies when no business, legal, or recovery requirement remains. Include backups, replicas, caches, and HSM copies in the destruction plan. Keep an auditable record of the lifecycle action without retaining the key itself.

### Separate key purposes and protect recovery

Use separate keys for different purposes. A data encryption key should not also sign software or authenticate an administrator. A key encryption key that protects other keys has its own access policy and lifecycle. Separation limits the effect of an operational mistake and makes review easier.

Recovery requirements need their own design. Some organizations keep controlled recovery copies for data encryption keys so retained information can be restored after staff turnover or service failure. They use strong access controls, dual approval, and tested procedures. Signing keys used to establish authorship require a different policy. A recovery copy that lets another person sign as the original owner can undermine accountability. Record which key types may be recoverable and who authorizes each recovery.

Rotation alone does not mean every old key can be deleted. A billing archive may still depend on a deactivated key. Before destruction, map data and backups to the key versions that protect them. Confirm the retention period, recovery tests, and legal requirements. If data has been reprotected under a new key, verify the migration before removing the old key.

### Build a cryptographic inventory and support change

Cryptographic agility is the ability to change cryptographic components through planned, controlled updates. It depends on knowing where cryptography is used and avoiding unnecessary coupling between business logic and a particular implementation. A cryptographic inventory can record the system, owner, purpose, protocol, algorithm family, key or certificate reference, library or hardware provider, data retention period, dependencies, and review date. It must not contain private keys, passwords, or other secret material.

Inventory more than application source code. Review TLS endpoints, VPNs, identity services, code signing, email protection, storage encryption, HSMs, trusted platform modules, client software, and supplier appliances. Compare discovery results with owners and product documentation. Record unknowns as work items rather than treating an incomplete scan as proof that no cryptography is present.

Use provider APIs and centrally managed configuration where they fit the system. Keep algorithm selection, certificate profiles, key size policy, and provider settings in approved configuration or managed services. Applications can then use a stable interface while administrators update a supported implementation. A cryptographic bill of materials, or CBOM, can help track these components and their dependencies.

### Plan standards migration with current guidance

NIST has published post-quantum standards for key establishment and digital signatures. FIPS 203 specifies ML-KEM for key encapsulation. FIPS 204 specifies ML-DSA for digital signatures. FIPS 205 specifies SLH-DSA, another standardized digital signature scheme. These names help administrators recognize what a product, library, certificate service, or hardware module claims to support. They do not prove that the surrounding service is ready for production use.

NIST IR 8547 describes NIST's transition approach. Use its current guidance alongside applicable policy, procurement rules, and vendor roadmaps. First identify which systems depend on affected public-key functions. Next record system owners, data retention, hardware and library dependencies, and replacement lead times. Then ask product providers about supported configurations, interoperability, validation status, and update schedules. Test changes in a representative staging environment and review results with application and operations owners before a production plan is approved.

Transition planning includes more than choosing a new algorithm name. Certificates, protocol versions, HSM firmware, device support, managed service settings, monitoring, and recovery procedures may all require changes. Some products may not support a new standard yet. Track that dependency and apply the organization's approved risk process. Do not design a custom cryptographic construction or enable an undocumented combination to work around a product gap.

| Work item | Record or decision | Evidence to keep |
|---|---|---|
| Key lifecycle | Purpose, owner, usage period, recovery rule, and destruction date | Approved policy and lifecycle events |
| Cryptographic inventory | System, function, algorithm family, provider, and dependencies | CBOM or controlled inventory with owner confirmation |
| Standards transition | Target standard, vendor support, and affected systems | Product documentation and approved test result |
| Production rollout | Change scope, user impact, rollback condition, and review date | Change record, monitoring result, and owner sign-off |

## How it works in practice

The architect creates one inventory record for the billing archive and one for the firmware signing service. The archive record identifies its owner, data retention period, storage service, key provider, backup dependency, and recovery contact. The signing record identifies the build service, current signing provider, equipment trust chain, vendor, and supported update path. Neither record contains key values.

The team then checks the inventory with the service owners and providers. The archive owner confirms which old records still require recovery. The firmware owner learns that a device family needs a future vendor update before the signing service can change. The team records that dependency, asks the provider for a supported schedule, and does not change the production signer on its own.

For a supported service, engineers test a standards update in staging. They verify that the library and HSM configuration are supported, that clients can complete the approved workflow, and that logs identify the provider and key version without exposing secrets. They also test backup restoration and the documented rollback. The change board reviews evidence before rollout. After deployment, the owner checks service health and records any compatibility issue in the inventory.

:::predict The inventory shows a signing key nearing rotation, but its recovery copy and permitted uses are unclear. What should the key owner verify before rotating it?
Confirm the key purpose, owner, approved backup and recovery controls, dependencies, and staged rotation procedure; record the new key and retire the old one according to policy.
:::

:::warning Common pitfalls
- **Putting secret material in an inventory.** Record references and metadata. Keep key material inside approved cryptographic services.
- **Using one key for unrelated purposes.** Separate encryption, signing, authentication, and key wrapping responsibilities.
- **Deleting a deactivated key before checking retained data.** Map archives and backups to key versions and verify recovery first.
- **Assuming a product supports a standard because its name appears on a roadmap.** Confirm the supported version, configuration, and validation status with the provider.
- **Changing application code and HSM settings at the same time without staging.** Test each dependency and keep a rollback path.
- **Inventing a cryptographic combination to work around a missing feature.** Track the gap and use approved, documented implementations.
:::

:::exam-lens Exam focus
- Match key creation, use, deactivation, recovery, and destruction to a documented lifecycle.
- Explain why key separation and controlled recovery protect service continuity and accountability.
- Identify useful fields in a cryptographic inventory or CBOM without including secrets.
- Recognize the administrative roles of FIPS 203 ML-KEM, FIPS 204 ML-DSA, and FIPS 205 SLH-DSA.
- Plan a standards change around provider support, dependencies, testing, approval, monitoring, and rollback.
:::

## Summary

- Key management needs owners, access rules, usage periods, recovery steps, and verified destruction.
- Keep keys for different purposes separate and protect recovery copies with accountable controls.
- A cryptographic inventory identifies where algorithms, protocols, libraries, certificates, and hardware are used.
- Use current NIST transition guidance and product documentation to plan standards changes.
- Validate supported configurations in staging, then record approval, rollout evidence, and follow-up work.
