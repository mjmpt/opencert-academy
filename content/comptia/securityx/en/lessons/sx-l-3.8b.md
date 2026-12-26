---
id: sx-l-3.8b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.8]
lang: en
title: "Data protection controls: tokenization, data masking, DLP, and privacy-enhancing cryptography"
summary: "Minimize sensitive data exposure across applications, analytics, and egress channels using tokenization, FPE, masking, DLP, and modern privacy-enhancing techniques."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/38/g/upd1/final
    title: "NIST SP 800-38G Rev. 1, Methods for Format-Preserving Encryption"
    checked: 2026-12-22
    expect: ["format-preserving"]
  - url: https://csrc.nist.gov/pubs/sp/800/175/b/r1/final
    title: "NIST SP 800-175B Rev. 1, Guideline for Using Cryptographic Standards"
    checked: 2026-12-22
    expect: ["cryptographic"]
  - url: https://learn.microsoft.com/en-us/purview/dlp-learn-about-dlp
    title: "Learn about data loss prevention (Microsoft Learn)"
    checked: 2026-12-22
    expect: ["data loss prevention"]
  - url: https://csrc.nist.gov/pubs/sp/800/186/final
    title: "NIST SP 800-186, Recommendations for Discrete Logarithm-Based Cryptography"
    checked: 2026-12-22
    expect: ["elliptic curve"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail healthcare enterprise feeds production billing tables into a non-production analytics warehouse and customer support portal. Support agents need to confirm the last four digits of an account number, analysts need aggregate regional trends without viewing patient names, and compliance teams want to stop raw payment card numbers from leaving email or endpoint channels. Standard full-database encryption alone cannot solve these workflow needs because authorized application screens display plaintext values. You must select the right mix of tokenization, format-preserving encryption, masking, DLP, and privacy-enhancing controls.
:::

## What you need to know

### Tokenization versus encryption and format-preserving encryption

Although tokenization and encryption both replace readable sensitive values, they work fundamentally differently:

- **Tokenization** substitutes a sensitive element (such as a primary account number) with a random, mathematically unrelated surrogate **token**. The original value lives strictly inside a tightly segmented, audited **token vault**. A token does not directly reveal the original value, and downstream billing, analytics, and reporting servers can hold the token instead. Tokenization is widely used to shrink PCI DSS compliance scope.
- **Standard encryption** transforms plaintext into ciphertext mathematically using a key. Anyone possessing the ciphertext and the key can recover the plaintext without querying a central vault. Standard AEAD ciphertext is binary and longer than the input, which can break legacy fixed-width database columns.
- **Format-preserving encryption (FPE, NIST SP 800-38G Rev. 1)** bridges compatibility gaps by encrypting data into ciphertext that preserves the input's exact length and character set (for example, encrypting a 16-digit card number into another 16-digit number). FPE lets legacy schemas keep validation rules intact. Use an approved implementation and include its key management and access requirements in the design review.

Use **vaulted tokenization** when shrinking regulatory scope or eliminating mathematical exposure is paramount. Use **FPE** only when legacy fixed-format systems prevent token vaults or wider encrypted columns.

### Data masking, pseudonymization, and anonymization

When non-production teams, support desks, or analysts interact with datasets, minimizing plaintext exposure prevents accidental leaks and reduces insider risk:

- **Static data masking** permanently replaces sensitive fields inside a copied dataset (such as cloning production into staging or QA environments). Developers test schema logic and query plans on realistic but sanitized values; originals never exist in the lower environment.
- **Dynamic data masking** keeps the underlying production database intact while redacting or obfuscating fields at query time based on the caller's role or context (for example, showing a billing agent `XXXX-XXXX-XXXX-4210` while permitting an automated payment processor to read the full value). Dynamic masking can reduce routine exposure on screens, but it does not encrypt the stored value or replace database authorization.
- **Pseudonymization** replaces direct identifiers with consistent pseudonyms while storing the mapping table separately under strict access controls. Under privacy regimes such as GDPR, pseudonymized data remains personal data because re-identification is possible with the mapping key.
- **True anonymization** strips direct and indirect quasi-identifiers (combining ZIP code, birth date, and rare diagnosis) irreversibly so individuals cannot be re-identified even when joining external datasets.

### Data Loss Prevention (DLP) architecture

Data Loss Prevention (DLP) detects, monitors, and enforces policy rules against unauthorized transmission or storage of classified information. Accurate DLP starts with reliable **data classification and labeling** (sensitivity labels, regex patterns, exact data match fingerprints, and checksum validators such as the Luhn check for payment cards) so policies avoid drowning admins in false positives.

Enterprise DLP spans three complementary enforcement points:

1. **Data in use (Endpoint DLP)**: Agents monitor local actions such as copying sensitive rows to USB drives, printing restricted contracts, pasting source code into unapproved browser tools, or screensharing labeled files.
2. **Data in motion (Network and SaaS/Email DLP)**: Inline gateways, email security engines, and API-connected CASB tools inspect outbound attachments, cloud sharing links, and external messages, blocking, encrypting, or applying approval workflows before sensitive files depart.
3. **Data at rest (Storage and repository DLP)**: Scheduled scanners inspect file shares, cloud buckets, wikis, and code repositories to discover orphaned secrets, mislabeled spreadsheets, or overly broad public sharing permissions.

Roll out DLP policies incrementally: start in **monitor/audit mode** to tune classification thresholds and identify legitimate business workflows, proceed to **user coaching (policy tips)** that warn staff and require justification, and advance to **hard blocking** for clearly prohibited transfers such as unencrypted restricted datasets leaving the corporate domain.

### Privacy-enhancing cryptography (PEC)

When organizations must compute statistics, verify attributes, or collaborate across trust boundaries without exposing underlying raw records, privacy-enhancing cryptographic techniques extend traditional protection:

- **Differential privacy**: Adds calibrated statistical noise to aggregate query outputs so analysts measure population trends accurately while mathematically bounding whether any single individual's record was included in the dataset.
- **Homomorphic encryption**: Enables certain mathematical operations (such as sums or linear evaluations) to run directly on encrypted ciphertexts, returning an encrypted result that only the key owner can decrypt. Fully homomorphic encryption (FHE) remains computationally heavier than plaintext processing, so architects apply it selectively to high-value privacy workflows rather than general-purpose analytics.
- **Secure multi-party computation (SMPC)**: Splits secret inputs across multiple independent parties so they jointly compute an aggregate result (such as overlapping fraud indicators between banks) without any single participant observing another's raw input.
- **Zero-knowledge proofs (ZKPs)**: Allow a prover to demonstrate mathematically that a claim holds true (for example, proving an account holder meets an age threshold or holds a valid credential) without revealing the underlying secret attribute itself.

### Comparison of data protection techniques

| Control | Reversible? | Keeps format? | Primary defense | Key limitation |
|---|---|---|---|---|
| Vaulted tokenization | Yes (via vault only) | Optional | Eliminates mathematical exposure; shrinks audit scope | Vault availability, latency, and backup governance |
| Format-preserving encryption (FPE) | Yes (with key) | Yes | Compatibility option for fixed-width legacy schemas | Requires an approved implementation and key protection |
| Static data masking | No (in target copy) | Usually | Protects dev, test, and QA clones permanently | Requires automated refresh pipelines and referential integrity |
| Dynamic data masking | Yes (view-time rule) | Yes | Limits casual screen exposure for support roles | Vulnerable to inference probes; not encryption |
| Data Loss Prevention (DLP) | N/A (policy engine) | N/A | Blocks accidental or unauthorized egress and sharing | False positives if classification labels are weak |
| Differential privacy | No (noisy aggregate) | N/A | Prevents single-record re-identification in analytics | Trades slight statistical accuracy for privacy budget |

## How it works in practice

The team combines SQL dynamic masking for customer support views with an automated DLP classification policy rule ensuring unencrypted payment card numbers and internal secret markers cannot depart via email or cloud sharing links.

```sql
-- Dynamic data masking for a support view (limits casual screen exposure)
CREATE TABLE billing_accounts (
    account_id     INT PRIMARY KEY,
    customer_email VARCHAR(120) MASKED WITH (FUNCTION = 'email()'),
    card_last_four CHAR(4) NOT NULL,
    card_token     CHAR(36) NOT NULL, -- Vaulted surrogate token, not PAN
    ssn_masked     CHAR(11) MASKED WITH (FUNCTION = 'partial(0,"XXX-XX-",4)')
);

-- Support role reads masked values; only dedicated unmask service holds UNMASK
GRANT SELECT ON billing_accounts TO role_support_tier1;
```

```yaml
# Illustrative DLP policy baseline (staged from audit to coach to block)
policy_name: "Restrict-External-PCI-And-Secrets"
enforcement_mode: "BlockWithOverrideAudit"
locations: ["email_egress", "cloud_share", "endpoint_usb"]
classifiers:
  - type: "payment_card_number"
    validation: ["luhn_check", "keyword_proximity"]
    min_confidence: "high"
    threshold_count: 5
  - type: "sensitivity_label"
    values: ["Confidential-Restricted", "Patient-PHI"]
actions:
  external_recipient: "block_and_notify_soc"
  internal_unapproved_share: "coach_user_and_require_business_justification"
  audit_log: "central_siem_without_raw_payload"
```

When designing the analytics feed, replace the dynamic view with an ETL pipeline applying **static data masking and de-identification** before data ever lands in the warehouse. Verify that DLP alert logs record metadata (user, rule matched, file hash, destination) without copying the full leaked sensitive payload into lower-trust SIEM indices.

:::predict Support needs only the last four account digits, analytics needs trends, and payment numbers must not leave endpoint or email channels. What controls meet those needs?
Use role-based dynamic masking for support, statically masked or de-identified analytics feeds, and staged DLP policies to detect and restrict sensitive egress.
:::

:::warning Common pitfalls
- Treating dynamic data masking as equivalent to encryption or strong authorization. The database still stores the original value, so apply least privilege and restrict access to the underlying data.
- Copying raw production databases to developer or staging environments and planning to mask them "later." Always apply static masking inside the extraction pipeline before non-production storage receives data.
- Deploying DLP straight into hard-block mode across the entire company without a tuning period. High false-positive rates disrupt legitimate invoicing and drive staff toward shadow channels.
- Calling pseudonymized datasets "anonymous." If a separately held lookup table or combination of quasi-identifiers can re-identify individuals, privacy regulations still treat the dataset as personal data.
- Logging raw matched sensitive values inside DLP incident alerts. Record rule IDs, counts, and redacted context so the security monitoring platform does not become an unprotected duplicate vault.
- Choosing FPE without confirming that the implementation, key handling, and access controls meet the organization's approved requirements.
:::

:::exam-lens Exam focus
- Compare vaulted tokenization, standard AEAD encryption, and format-preserving encryption (NIST SP 800-38G) for scope reduction and legacy compatibility.
- Distinguish static masking (permanent obfuscation for non-production copies), dynamic masking (role-based view redaction), pseudonymization, and true anonymization.
- Map DLP controls across endpoint (in use), network/email/SaaS (in motion), and repository scanning (at rest), emphasizing accurate classification and staged rollout.
- Recognize core privacy-enhancing cryptography concepts: differential privacy, homomorphic encryption, secure multi-party computation (SMPC), and zero-knowledge proofs (ZKPs).
- Explain why masking does not replace encryption or authorization, and protect the underlying data and alert logs.
:::

## Summary

- Tokenization replaces sensitive values with random surrogates backed by an isolated vault, which can shrink compliance scope.
- Format-preserving encryption keeps legacy lengths and character sets intact when vaulting is impractical, while static and dynamic masking reduce routine exposure across non-production and support workflows.
- Effective DLP depends on accurate data classification and staged rollout across endpoint, network/email, and storage enforcement points.
- Pseudonymized data remains re-identifiable and regulated; true anonymization requires removing both direct and indirect quasi-identifiers.
- Privacy-enhancing cryptography (differential privacy, homomorphic encryption, SMPC, ZKPs) enables collaborative analytics and verification without disclosing raw records.
