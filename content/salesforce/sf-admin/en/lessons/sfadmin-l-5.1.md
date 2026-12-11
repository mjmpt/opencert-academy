---
id: sfadmin-l-5.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-5.1]
lang: en
title: Chatter feeds, groups, and collaboration governance
summary: "Configure Chatter feeds, groups, profiles, and moderation so collaboration stays visible, safe, and useful."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Teams collaborate in email threads nobody can find later, customer sensitive discussion leaks into a broad group, and executives ask why Chatter looks empty despite heavy daily use. The administrator separates internal collaboration from customer channels, tightens group membership, and tunes feed visibility, proving sensitive topics stay in the right rooms while project work gains a searchable home.

## What you need to know

### Feeds follow people, records, and groups

Chatter feeds stream posts attached to users, records, and groups. Record feeds keep discussion beside the work. Group feeds keep project conversation together. User feeds aggregate follows. Empty executive views often mean the executive follows few sources, not that collaboration stopped. The fix tuned follow recommendations and pinned critical groups instead of mandating posting quotas that produced noise.

Empty feeds usually mean thin follows, not silent teams. Fix follows and pins before quotas.

### Groups need membership discipline

Public groups welcome everyone in the org. Private groups restrict visibility to members. Group owners manage membership and content. The sensitive leak came from a public group created for convenience holding pricing discussion. Converting sensitive collaboration to private groups with owners and removing broad membership restored safety. Group purpose and audience belong in the group description so future members read the room correctly.

Public groups are org visible announcements. Sensitive work needs private groups with owners.

### Profiles and permissions bound the room

Chatter permissions on profiles and permission sets decide who can post, comment, create groups, and send messages. Removing create group rights from broad profiles while keeping posting rights stopped group sprawl without silencing collaboration. Customer visible sharing has separate controls and must never ride on internal group convenience. The administrator charted each permission against team needs before changing any profile.

Posting rights and group creation rights are separate decisions. Chart them per team before tightening.

### Moderation keeps signal above noise

Group owners and moderators remove off topic posts, merge duplicate threads, and pin answers. Without moderation, feeds fill with questions answered in email instead. The governance fix named moderators for the ten largest groups, pinned onboarding answers, and reviewed flag queues weekly. Collaboration quality is a gardening habit, and the exam tests picking moderation over more features when feeds feel empty or noisy.

Unmoderated groups decay into noise. Name moderators and pin answers that stop repeat questions.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the Chatter governance cleanup and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Tighten group privacy and permissions, then seed follows and pins so feeds show real work. Executives judge the result in their own feed, so the proof session uses an executive account rather than the administrator account that already follows everything.

1. Audit the largest groups for purpose, privacy, audience, and owner coverage.
2. Move sensitive discussion to private groups and correct broad memberships.
3. Chart Chatter permissions per profile and remove group creation where sprawl hurts.
4. Name moderators, pin repeat answers, and clear the flagged queue with owners.
5. Verify executive feeds show followed groups and record discussion as a standard user.

```sql
SELECT Id, Name, Type, OwnerId FROM CollaborationGroup WHERE IsArchived = false LIMIT 15
SELECT Id, Name, IsActive FROM User WHERE IsActive = true LIMIT 5
SELECT ParentId, COUNT(Id) posts FROM FeedItem GROUP BY ParentId ORDER BY posts DESC LIMIT 10
```

The queries map the collaboration estate. Groups list type and owner, exposing public groups holding sensitive work and ownerless groups drifting. Active users sample the audience. FeedItem groupings by parent show where discussion actually concentrates. Governance then follows evidence: privacy fixes target the exposed groups, moderation targets the busy ones, and follow tuning targets the empty executive view.

| Chatter part | Audience rule | Governance habit |
|---|---|---|
| Record feed | Follows record visibility | Post on the record of work |
| Public group | Whole org can see | Announcements only |
| Private group | Members only | Sensitive project work |
| Profile permissions | Capability per team | Chart before tightening |

## Common pitfalls

- **Discussing pricing in public groups.** Org visible means org visible. Private groups with owners for sensitive work.
- **Mandating posts to fill feeds.** Quotas breed noise. Fix follows, pins, and moderation instead.
- **Leaving large groups ownerless.** Membership and content drift. Name owners and moderators.
- **Removing posting rights to stop sprawl.** Creation rights cause sprawl. Separate the permissions.
- **Mixing customer channels with internal feeds.** Audiences differ legally. Separate controls explicitly.

## Exam focus

- Place discussion on records, in private groups, or in public announcements deliberately.
- Govern groups with owners, membership discipline, and pinned answers.
- Separate posting, commenting, and group creation permissions per profile.
- Tune follows and moderation when feeds look empty or noisy.

## Summary

- **Feeds follow people, records, and groups**: Chatter feeds stream posts attached to users, records, and groups.
- **Groups need membership discipline**: Public groups welcome everyone in the org.
- **Profiles and permissions bound the room**: Chatter permissions on profiles and permission sets decide who can post, comment, create groups, and send messages.
- **Moderation keeps signal above noise**: Group owners and moderators remove off topic posts, merge duplicate threads, and pin answers.
- Prove the end state as an affected user and record before and after values in the ticket.
