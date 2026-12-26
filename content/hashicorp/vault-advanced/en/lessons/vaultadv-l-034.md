---
id: vaultadv-l-034
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-7a
lang: en
title: Connect authentication aliases to Vault identities
summary: Interpret entities, aliases, and groups when access spans multiple authentication methods.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/identity
  title: Identity concepts (HashiCorp)
  checked: '2026-12-13'
  expect:
  - This representation of a consolidated identity is called an Entity
  - An entity cannot have more than one alias for a particular authentication backend
- url: https://developer.hashicorp.com/vault/docs/secrets/identity
  title: Identity secrets engine (HashiCorp)
  checked: '2026-12-13'
  expect:
  - entity
  - group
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
A financial services company uses LDAP for employees and OIDC for its engineering portal. A staff member can authenticate through either method, but audit staff need one stable Vault identity and one consistent set of additional access policies. The access team must understand how aliases, entities, and groups relate before changing the identity records.
:::

## What you need to know

### Entities and aliases

Vault Identity represents a recognized client as an entity. An entity can have zero or more aliases. Each alias connects an identity in an authentication method to the Vault entity. For example, an LDAP username and an OIDC subject can be aliases for one person. This lets Vault associate activity from different login paths with one entity identifier, which is recorded with authenticated token activity in audit data.

An alias is tied to an auth mount through its mount accessor and alias name. The same auth method type mounted at two different paths has different accessors. A username that appears in two mounts is therefore not automatically the same alias. An entity cannot have more than one alias for a particular authentication backend. Separate aliases from different mounts can be associated with one entity, but do not merge two aliases from the same backend mount onto one entity.

When a client authenticates through a supported credential backend, Vault can create an entity and attach an alias if no matching identity record exists. Operators may also pre-create and manage entities. Vault does not automatically synchronize all identity details from every provider. Treat Identity as Vault's identity association layer, not a complete replacement for the external directory.

### Groups and policies

Groups organize entities for shared policy assignment. An internal group is managed in Vault. An external group can map an identity provider's group through an auth method alias. Group membership may provide policies to entity tokens. The membership and alias mapping determine which group association is applied, so a group name by itself does not authenticate a user or grant access.

Entity policies and group policies add capabilities to the policies already attached to the token. They do not erase or replace the token's own policy set. When troubleshooting access, inspect the identity entity, aliases, group membership, and token policies together. An entity edit can affect already issued tokens because identity policies are evaluated during requests. That flexibility makes identity administration security-sensitive.

| Identity object | Represents | Typical use |
|---|---|---|
| Alias | One login identity at a specific auth mount | Link an LDAP username or OIDC subject |
| Entity | Consolidated Vault client identity | Associate multiple login paths and audit activity |
| Internal group | Vault-managed collection of entities | Apply shared policies to selected entities |
| External group alias | External group identity mapped into Vault | Associate provider group membership with a Vault group |
| Token policy | Capabilities attached to the token | Baseline authorization for that token |

### Trust boundaries

Permissions to edit entities, aliases, and memberships can become privilege escalation paths. A person who can change an alias may bind a login to a more privileged entity. A person who can change group membership may add their entity to a group with broader policies. Limit write access to identity management endpoints and separate routine read access from identity administration.

Use stable identity claims. A display name can change or be duplicated, while a provider subject or immutable directory identifier is often more suitable for matching. Confirm the alias name source for each auth method. Some methods allow configuration of the identity claim; others use a method-specific identifier. Do not assume a Vault alias always equals the username shown in an external console.

Identity records may be shared or local in Enterprise replication configurations depending on the auth mount and metadata behavior. Evaluate how local auth mounts and related aliases replicate before relying on identity data in a secondary. The identity object model remains useful, but replication scope and policy behavior need independent review.

## How it works in practice

Suppose an engineer first logs in through LDAP and receives entity ID `e-123`. The operator later needs that same person to authenticate through OIDC. The desired result is one entity with aliases for two different auth mounts. Inspect the accessors rather than assuming the paths identify the backend. A representative inventory uses the CLI to list entities and inspect the chosen record:

```sh
vault list identity/entity/id
vault read identity/entity/id/e-123
vault list identity/entity-alias/id
vault read sys/auth
```

The exact returned fields depend on the auth methods and identity configuration. The operational task is to verify the entity ID, alias name, and mount accessor. A safe workflow records the OIDC subject and the OIDC mount accessor, then creates or updates the alias under the intended entity using the identity API. Review the resulting record before allowing the user to test both login methods. Do not attach an alias based only on a matching email address unless the organization has confirmed that field is authoritative and unique.

For group access, map the external group using the method's supported group claim or configure an internal group and manage membership in Vault. Assign the least set of policies that meets the team's task. After login, inspect the token's identity and effective capabilities against representative paths. A successful login only proves authentication; it does not prove that the intended alias, group, or policy association was selected.

When an employee changes teams, update membership through the approved identity workflow. Review which policies arrive through the entity and group. Remove stale membership and verify that the user cannot perform the former team's operations with a newly authenticated token. Since entity and group policy association can influence requests using an existing entity token, consider token lifetime and revocation as part of incident response. Do not rely on waiting for a long-lived token to expire when a privilege change requires immediate action.

If two auth mounts represent distinct populations, do not merge their aliases just because their usernames match. First confirm that they identify the same person, then verify the aliases belong to different mount accessors. If the aliases originate from the same mount, the documented entity constraint prevents two aliases for that backend on one entity. Resolve the upstream identity mapping instead of creating an ambiguous record.

## Worked case: A person appears twice

An employee signs in through two approved auth methods during a migration. The identity view shows two aliases, each tied to its own auth mount, and both aliases are associated with one entity. A team group grants a read policy to the entity. The employee can read the team path through either login, while another employee with an alias on only one auth method cannot use the other login. An administrator suggests deleting the duplicate alias because one human should have one alias. The evidence instead shows the intended model: aliases represent auth-method-specific identities and can connect to one entity; the entity is the stable person or workload record where shared identity policies can apply. Before any cleanup, compare alias mount accessors and entity associations. Removing an alias can disrupt the corresponding login association. Confirm that both aliases belong to the same intended person, that the group membership is correct, and that policy assignment is attached at the proper identity layer. Test each login with a non-sensitive capability check. If two aliases were accidentally merged, correct the entity association through the approved identity workflow; do not broaden policies to compensate for a mistaken mapping.

:::predict Two auth-method aliases are linked to one verified employee entity, and both logins receive the same group policy. What explains this result?
Each alias is specific to its auth method, while the shared entity connects those aliases and can receive identity group policy. Preserve the mapping after verifying ownership; deleting an alias would remove a valid login association.
:::

:::warning Common pitfalls
- **Treating an alias as the entity.** The alias represents one auth-method identity; the entity consolidates identities.
- **Ignoring mount accessors.** A path or auth type alone can misidentify which login backend owns an alias.
- **Assuming directory synchronization is automatic.** Explicitly manage identity associations or configure supported provisioning.
- **Treating identity policies as replacements for token policies.** Evaluate both policy sources when calculating access.
- **Granting broad write access to identity endpoints.** Alias and membership changes can attach greater privileges.
- **Merging on a mutable display field.** Use a trusted, stable identifier and verify ownership before linking accounts.
:::

:::exam-lens Exam focus
- Explain how multiple authentication identities can map to one Vault entity.
- Distinguish an alias, entity, internal group, and external group alias.
- Use mount accessors when analyzing alias ownership.
- Recognize that entity and group policies add to token policies.
- Identify identity write permissions as a possible privilege escalation route.
:::

## Summary

- An entity is Vault's consolidated representation of a client, and aliases connect auth identities to it.
- Alias identity depends on both alias name and authentication mount accessor.
- Groups organize entities for shared policy application.
- Identity policies supplement token policies and can influence existing entity tokens.
- Protect entity, alias, and membership changes as privileged operations.
