---
id: vault-l-2e
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-2e
lang: en
title: Configure policies through the UI and CLI
summary: Configure policies through the UI and CLI.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/policies
  title: Policies (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - Policies are deny by default
  - vault policy write
  - policies
- url: https://developer.hashicorp.com/vault/tutorials/get-started/learn-ui
  title: Learn to use the Vault UI (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - You can write a policy directly in the Vault UI
  - Create ACL policy
  - The Vault UI displays the policy in HCL format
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
A platform team receives approval to add a read policy for a deployment controller. The change must be reproducible, and the on-call operator needs to distinguish a saved policy from one that the controller actually uses. The team compares the CLI, UI, and HTTP API as authoring paths to the same ACL policy store.
:::

## What you need to know

### Policy publication is a complete-document operation

A policy has a name and a document containing path stanzas. Vault policy files can be written in HCL or JSON. The CLI command `vault policy write NAME PATH` sends the file contents for that name. Treat the file as the complete desired document, not a patch. Replacing an existing policy with a partial file can remove earlier grants from every token that receives that policy name.

The CLI workflow suits reviewed changes held in version control. The reviewer can inspect the exact diff, validate the HCL syntax, and approve a specific revision. After publication, `vault policy read NAME` retrieves the stored representation. Read-back proves what the server stores, while a client test proves what an identity can do. These are different outcomes and should have separate evidence in the change record.

### UI authoring and review

The Vault UI provides policy management for interactive administration. An operator selects the ACL policy area, opens the create or edit flow, names the policy, enters its rules, and saves. UI labels can vary by Vault version and edition, so follow the installed interface and its displayed navigation. The UI presents policy text in HCL format. Editing in a browser does not create an alternate policy system; CLI and API reads address the same named ACL policy.

An interactive editor is useful for a bounded change when the operator can review the whole document. It is less suitable as the sole record for a repeatable deployment because the exact saved text and its approval history can be harder to reconstruct. Before editing a shared name, retrieve the current document and identify its consumers. If the interface does not make the complete current policy clear, stop and inspect it through the CLI or API before saving.

### API automation

The system policies API supports listing, reading, creating, and updating ACL policies. Automation sends the policy document through an authenticated request to the relevant `/sys/policies/acl` endpoint. API credentials require policy-management authorization; ordinary application tokens should not be given this administrative scope. Use a protected automation identity and avoid printing its token or request headers in logs.

An HTTP success response reports that the operation was accepted. It does not evaluate whether the rules express the intended boundary. Automation should therefore retrieve the policy after writing and compare its stored text or normalized data with the approved input. A pipeline should also make the target Vault address and namespace explicit so that a correct policy is not accidentally published to the wrong environment.

### Names, attachment, and effect

Policy publication makes a policy available by name. It does not attach that name to every identity. An auth method role, token creation operation, or identity configuration determines policy assignment. A user can therefore encounter either of two distinct failures: the named document is absent or incorrect, or the document is correct but the authenticating identity did not receive it.

Changing a policy that is already attached changes authorization for current and future tokens that carry that policy name. This is why a cosmetic rename or an edit cannot be assumed harmless. Prefer a new policy name when two consumers need independent release timing. Move one consumer, verify its access, then retire the previous attachment after all intended consumers have migrated.

### Verification has two layers

First verify the authoring result with an administrative read. Compare the full document, including path patterns, capabilities, and any templated values, with the approved revision. Then authenticate as the actual application role and check the effective capabilities on an allowed path and a prohibited path. If a capability is unexpected, inspect attached and identity-derived policies before broadening the document.

The client test should use a non-sensitive test secret in a non-production environment. The administrative credential must not be used for this test because it bypasses the intended application boundary. Save the policy name, source revision, target namespace, read-back result, and safe test outcome. Exclude token strings and secret values from tickets and terminal transcripts.

## How it works in practice

A controller needs to read one deployment credential from a KV v2 mount at `kv/`. An approved file contains a single read grant. The operator validates the complete file, writes it under a stable name, and immediately reads that name back. A representative controller token then receives a capability check on the permitted location and a sibling path.

```hcl
# deploy-reader.hcl
path "kv/data/deploy/controller" {
  capabilities = ["read"]
}
```

```shell
vault policy write deploy-reader deploy-reader.hcl
vault policy read deploy-reader
vault token capabilities "$CONTROLLER_TOKEN" kv/data/deploy/controller
vault token capabilities "$CONTROLLER_TOKEN" kv/data/payroll/controller
```

The expected result includes `read` for the deployment credential and no capability for the payroll location, assuming no other policy grants it. If the second result shows access, inspect the token's complete policy set and its identity groups. Do not conclude that this policy is broad until you establish which matching grant produced the capability.

For UI authoring, open the ACL policies section in the installed Vault UI, select the create policy action, use the same policy name, enter the complete reviewed HCL, and save. Reopen the policy and inspect the saved text. Then use an independently authenticated controller token for the same positive and negative checks. The browser session used to administer Vault should not be copied into application configuration.

For API automation, the request body must represent the full policy document, and the request must target the intended Vault namespace. A pipeline should fail if read-back differs from the approved artifact. It should also report the policy name and revision without echoing authorization headers. These controls catch target mistakes and accidental truncation before a deployment rolls out.

A controlled rollout can be tested as a sequence. Publish under a new name, add that name to the controller's auth role, and obtain a fresh controller token. Confirm the positive read and negative sibling check. If the application succeeds, remove the old policy name from its role and authenticate again. Only then consider deleting the retired policy, after checking that no other consumer still references it. This sequence tests publication, assignment, and effective behavior as separate transitions.

A rollback also needs a defined boundary. Restoring a previous file can restore broader permissions. Keep the revision and the reason for rollback in the change record, and test the resulting access again. If a broad grant was active, a later policy correction does not undo actions taken while it was available; incident handling must assess those actions separately.

### Interface comparison

| Interface | Strong fit | Evidence to retain | Main risk |
|---|---|---|---|
| CLI | Reviewed files and repeatable changes | File revision and `vault policy read` output | Wrong local file or target context |
| UI | Interactive administration | Reopened saved policy and approved change reference | Browser edits may be difficult to reproduce |
| HTTP API | Controlled provisioning automation | Request revision and server read-back | Credential leakage or wrong namespace |

### Diagnostic follow-up

The policy file is correct locally, but the controller still cannot read the deployment credential after rollout. Read the stored policy back from the target Vault namespace and compare it with the approved artifact. Then confirm the controller's auth role actually assigns that policy and obtain a fresh representative token for capability checks. A saved ACL is not effective access until assigned to the identity, and an older issued token may retain its previous policy set. Verify the approved positive read and a sibling denial without exposing authorization headers. Do not delete the old policy until the replacement attachment and application behavior are confirmed.

:::predict The local policy file is correct, but the controller still lacks access after rollout. What three layers should be checked before retiring the old policy?
Compare the server read-back with the approved file, confirm the auth role assigns the policy in the intended namespace, and test a fresh representative token's capabilities and safe request. Publication, assignment, and effective behavior are separate states; retain the old policy until the replacement works.
:::

:::warning Common pitfalls
- **Treating a write as a merge.** A named policy write replaces its document, so review the entire resulting file.
- **Assuming policy creation assigns it.** Check the auth role or identity that supplies the policy name.
- **Checking only the command response.** Read back the policy and test with a representative client token.
- **Editing a shared name casually.** Identify all consumers because one edit changes authorization for each.
- **Using the administrator identity for a workload test.** Authenticate through the same method the application uses.
- **Leaving secrets in shell history or API logs.** Use protected credentials and redact request headers.
:::

:::exam-lens Exam focus
- Select a suitable interface for interactive, repeatable, or automated policy authoring.
- Use policy write and read operations to publish and inspect a named ACL policy.
- Distinguish storing policy text from attaching a policy to an identity.
- Explain why editing an existing name can affect multiple token holders.
- Verify the policy document and the client’s effective access independently.
:::

## Summary

- CLI, UI, and API manage named policies in the same ACL policy store.
- A policy write supplies the document for its name, so review the full content.
- Publication does not assign the name to an application identity.
- Read-back verifies stored policy text; a client test verifies effective access.
- A shared-name edit can change every consumer that receives that policy.
