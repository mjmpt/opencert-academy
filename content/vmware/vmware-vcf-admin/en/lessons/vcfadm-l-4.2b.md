---
id: vcfadm-l-4.2b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.2]
title: "Manage fleet identity and delegated access"
summary: "Configure centralized identity with clear scope, role mapping, and recovery access."
scenario: "A second VCF instance is joining a fleet. Operators need single sign-on, while regional teams must retain access only to their own workload domains. The identity team is changing an identity source during a planned maintenance window."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["single sign-on and centralized identity management", "supports diverse identity solutions", "identity source management"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["single sign-on and centralized identity management", "a single instance of vcf operations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Scenario

A second VCF instance is joining a fleet. Operators need single sign-on, while regional teams must retain access only to their own workload domains. The identity team is changing an identity source during a planned maintenance window.

Centralized identity simplifies access across VCF components, but it does not mean every user should receive global administrator permissions. Establish the identity source, authentication path, role mapping, and target scope before enabling access. Test a least-privilege operator account and preserve a documented recovery path for management access.

## What you need to know

### Centralized identity and single sign-on

VCF Operations fleet management provides centralized identity and Single Sign-On (SSO) capabilities across VCF and vCenter instances. The VCF 9 operations article describes identity source management and support for identity solutions including Active Directory Federation Services, Azure AD, Okta, Ping, and OAuth 2.0. Confirm the supported provider and protocol configuration for the installed release. Do not copy settings from a different version without checking the current documentation.

Identity centralization can reduce repeated account configuration, but users still need correct permissions in the destination component. Authentication answers who the user is. Authorization answers what that identity may do. Map provider groups to appropriate VCF, vCenter, or workload-domain roles. Avoid granting a broad role simply to make SSO functional.

### Keep authentication separate from authorization scope

A user can successfully authenticate to VCF Operations and still lack permission to operate on an instance. A role assigned in one vCenter does not automatically grant the same privilege in every other component. Design a role matrix that lists team, provider group, target component, scope, and permitted actions. Regional teams should have roles limited to their assigned instances or workload domains unless their duties require fleet-wide access.

Review inherited privileges and group nesting. A group intended for read-only access may receive additional permissions through a nested group or a broad assignment at a parent scope. Validate effective access using a test identity in each administrative role. Test both a permitted task and a prohibited task to ensure the boundary is working.

### Integrate a new instance safely

Before a new VCF instance joins the fleet, verify DNS and network reachability between the central management components and the identity provider. Confirm certificate trust, time synchronization, endpoint names, and required ports. Check whether the identity source is already configured at the fleet level and whether the new instance uses compatible identity settings. Avoid duplicating users or providers in ways that create ambiguous group mappings.

Plan the order of change. Record the current identity source configuration, impacted users, rollback steps, and test accounts. If the provider or certificate changes, verify the administration session will remain available or use a documented local recovery account where supported. Test login from the relevant access network before closing the change.

| Access control step | Administrator action | Verification |
|---|---|---|
| Identity provider | Confirm provider, protocol, endpoints, and trust | Authentication succeeds from the management network |
| Group mapping | Map provider groups to intended roles | Test user receives expected role and scope |
| Scope | Assign fleet, instance, or domain boundary deliberately | User can access authorized target only |
| Recovery | Document supported recovery account and rollback | Admin access remains available during provider change |
| Audit | Record change, test results, and ownership | Logs and change record identify actor and scope |

### Preserve a controlled recovery path

Central identity adds a dependency on provider availability and connectivity. Plan how administrators regain access if the provider is unreachable, certificates expire, or group synchronization is delayed. Use only supported recovery methods and protect recovery credentials. A local account should not become an undocumented permanent bypass around centralized identity.

Separate the troubleshooting checks by failure mode. If authentication fails before the user reaches VCF Operations, inspect provider reachability, DNS, time, certificate trust, and the identity broker or SSO service status. If the user signs in but receives an access denied message for a workload domain, authentication probably succeeded. Inspect group membership, role assignment, inherited privileges, and the selected instance or domain scope. If only one region fails, compare that region's route, DNS resolver, and certificate chain with the working region before changing the central identity configuration.

During a provider migration, compare the old and new identity source for group names, immutable identifiers, nested group behavior, and username format. A display-name match does not prove that the provider returns the same group identity. Test both a user who should retain access and a user who should lose access. Keep the results and the exact group-to-role mapping with the change record. This guards against accidental privilege expansion when a team is renamed or restructured.

For a maintenance window, use a short sequence with stop points: verify a recovery login, update one provider or certificate dependency, test one central operator, test one delegated operator, and then confirm rejected access. If any check fails, stop and use the approved rollback. Do not remove the previous provider mapping until the new path and recovery access are confirmed.

Monitor identity certificates and provider health. Before expiration or planned rotation, verify the replacement certificate chain and trust relationships. After a password, certificate, or identity-source change, test at least one administrative login and one delegated login. Keep an emergency contact and escalation path for the identity team in the runbook.

## How it works in practice

The fleet uses an enterprise identity provider. A new regional platform team needs access to its workload domain, while central operators retain fleet-level administration.

1. Confirm provider compatibility, protocol, endpoint names, certificates, DNS, NTP, and firewall connectivity from VCF Operations.
2. Create or verify a provider group for the regional platform team and map it to the narrowest required workload-domain role.
3. Keep fleet-wide roles assigned only to the central operations groups.
4. Test with one regional user: sign in, view the intended domain, perform an approved read or operational action, and confirm a fleet-wide action is denied.
5. Test a central operator account and verify access to the intended fleet functions.
6. Record provider settings, group mapping, effective role, test results, and rollback instructions.
7. Monitor authentication logs and provider health after the change window.

If the regional user can sign in but cannot see the domain, inspect authorization and target-scope mapping before resetting credentials. If users across the fleet cannot authenticate, check provider reachability, certificate validity, DNS, time, and service health. Separate an authentication failure from a permission failure so the wrong team is not asked to modify access.

## Common pitfalls

- Treating successful SSO as proof that the user has the correct component permissions.
- Mapping all identity groups to a fleet administrator role for convenience.
- Assuming provider settings and supported protocols are identical across VCF releases.
- Joining an instance before validating central endpoint, certificate, and identity-provider connectivity.
- Changing the identity source without a tested recovery path and rollback plan.
- Ignoring nested groups and inherited permissions during least-privilege review.
- Leaving emergency accounts undocumented or unmonitored.

## Exam focus

- Explain centralized identity and SSO in fleet management.
- Distinguish authentication from authorization and role scope.
- Map users to fleet, instance, or workload-domain responsibilities.
- Validate identity-provider connectivity and recovery before a change.

## Summary

- VCF Operations centralizes identity management and SSO across supported components.
- Identity-provider support and settings must be checked for the installed release.
- Authentication does not grant authorization. Map groups to the narrowest suitable role.
- Validate new-instance connectivity, certificate trust, time, and group mappings.
- Keep a documented and protected recovery path for identity service outages.
