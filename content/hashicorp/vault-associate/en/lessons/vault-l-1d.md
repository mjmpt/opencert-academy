---
id: vault-l-1d
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-1d]
lang: en
title: "Entities and groups connect identities to policy"
summary: "An entity provides a stable Vault identity representation."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/concepts/identity
    title: Identity (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Vault provides an identity management solution through the Identity secrets engine . For more information about the Identity secrets engine
  - url: https://developer.hashicorp.com/vault/docs/auth
    title: Auth Methods (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Auth methods can be enabled/disabled using the CLI or the API.

review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An engineering team has moved its help desk from LDAP login to OIDC. The first access review now shows two Vault records for a few engineers, while other accounts have inherited an unexpected team grant. The administrator must decide which aliases belong to the same person, then confirm how team membership contributes permissions.

## What you need to know

### Entities and aliases describe different layers

An entity is Vault's consolidated representation of a client. It can connect accounts from separate authentication backends. An alias records one backend-specific identity associated with that entity. For example, an LDAP username and an OIDC subject can be aliases for one employee, provided the mapping is supported by authoritative identity data.

The auth mount matters. Vault identifies an alias using its name and the accessor of the mount that authenticated it. Two mounts of the same method can represent different directories or tenants. Matching the text `alex` across those mounts does not establish that the accounts belong to the same person. Use a stable provider identifier, the mount accessor, and an approved identity source when linking records.

Vault can create an entity after a successful login when an entity does not already exist. That behavior is useful because authentication can proceed without pre-provisioning every user. It also explains why migrations may leave duplicates: the new provider can create another entity before an operator correlates its alias with the existing record. Entity data is managed explicitly. It is not a live copy of every directory attribute.

An entity identifier can be associated with a token and included in audit records. This supports attribution across logins, but identity correlation is not itself a complete access grant for a request. Entity policies add to token policies. Review both sources when estimating effective permissions.

### Groups express shared membership

A group can contain entities and other groups. Policies on a group are inherited by its members, including membership through nested groups. That can reduce repeated policy assignment for a team, but nested membership makes the grant path less visible. During review, inspect direct membership, subgroup relationships, and each relevant policy.

Internal groups have membership managed in Vault. An operator adds or removes members. This can fit a small controlled set, but the membership workflow must be included in joiner, transfer, and departure procedures.

External groups map to a group outside Vault through an alias. For example, an LDAP group can be represented by an external Vault group. Vault can refresh membership during login or token renewal. A removal upstream does not necessarily appear immediately in Vault. The next login or renewal updates the relationship, so administrators must account for that interval during incident response.

Group membership and alias modification are sensitive operations. A principal that can edit its own alias or add itself to a privileged group may obtain permissions indirectly. Protect identity write endpoints with narrow policies and audit changes to memberships and mappings.

### Compare identity objects

| Object | Question it answers | Operational decision |
|---|---|---|
| Alias | Which account from this auth mount logged in? | Match the provider identity and mount accessor |
| Entity | Which consolidated Vault client does this login represent? | Correlate only accounts with verified common ownership |
| Internal group | Which entities did an operator place together? | Assign a membership owner and review cadence |
| External group | Which outside group supplies membership? | Verify its alias and refresh behavior |
| Policy | Which Vault paths and operations are permitted? | Review token, entity, and inherited group grants |

## How it works in practice

Suppose the directory account is `mira.chen` and OIDC emits the immutable subject `00u8f2-example`. The team first lists entity records, then reads candidate entity details. It checks each alias name and mount accessor against the LDAP and OIDC configuration. If records are separate, an authorized administrator merges them only after the identity owner confirms both accounts belong to Mira. The change ticket records the source identifiers and destination entity ID, but no credential or token.

For inspection, the Vault CLI exposes identity paths. Exact fields depend on the response and server version, so inspect the returned JSON rather than assuming display names are unique.

```text
vault list identity/entity/id
vault read identity/entity/id/<entity-id>
vault list identity/group/id
vault read identity/group/id/<group-id>
vault read identity/entity-alias/id/<alias-id>
```

Next, the reviewer follows each policy path. If `engineering-read` is attached to a group, confirm the intended entity is a member and that the policy path matches the secrets engine API path. Test with a representative low-privilege token against a non-sensitive path. Also test a path that should remain forbidden. A successful administrative read does not prove the member's effective access.

For an externally managed group, the team records the external alias and the next login or renewal needed to refresh a change. For an internal group, it identifies the Vault owner who receives joiner and leaver requests. The access review closes only when membership and the effective policy set agree with the roster.

### Evidence and outcome

Before remediation, the review spreadsheet contains two records for one employee and a stale alias from the retired LDAP mount. After verification, the approved aliases resolve to one entity, and the obsolete alias is removed only after the OIDC path succeeds. The entity belongs to the intended engineering group, and the effective test confirms read access to the team configuration path while a neighboring payroll path remains denied. This evidence demonstrates correlation and authorization separately.

## Common pitfalls

- **Merging on display name alone.** Compare stable provider identifiers and mount context before changing an alias relationship.
- **Assuming aliases from one mount can all belong to one entity.** Check the identity model's per-mount constraints before planning a merge.
- **Treating a group as an authentication method.** The user still authenticates through a configured backend; the group affects authorization context.
- **Expecting an external removal to take effect at once.** Account for refresh on a later login or renewal and consider the incident's urgency.
- **Reviewing only token policies.** Entity and group policies can add grants, so inspect inherited membership too.
- **Giving broad identity write access to simplify administration.** Restrict alias and membership changes because they can change effective privileges.

## Exam focus

- Distinguish an entity's consolidated identity from a backend-specific alias.
- Explain why the mount accessor is part of alias identification.
- Compare operator-managed internal membership with external group mapping.
- Trace how entity and nested group policies contribute to a token's permissions.
- Identify when identity changes can create an indirect authorization escalation.

## Summary

- An entity consolidates a client's recognized identity in Vault.
- An alias represents that client's account at a particular auth mount.
- Internal groups use Vault-managed membership; external groups map outside membership.
- Entity and group policies contribute grants alongside token policies.
- Verify identifiers, mount context, membership refresh, and effective access after a change.
