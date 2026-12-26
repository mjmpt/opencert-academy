---
id: ghf-l-033
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.3
lang: en
title: Following the people and organizations behind projects
summary: Identify how following GitHub users and organizations surfaces public activity and can support ongoing
  project discovery.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/exploring-projects-on-github/following-people
  title: Following people
  checked: '2026-12-13'
  expect:
  - receive notifications about their activity
  - public activity on your personal dashboard
- url: https://docs.github.com/en/get-started/exploring-projects-on-github/following-organizations
  title: Following organizations
  checked: '2026-12-13'
  expect:
  - public activity on your personal dashboard
  - currently in public preview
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
A municipal IT group relies on an open-source accessibility toolkit and a cloud-native logging project. Staff need a low-effort way to notice public project activity from maintainers and organizations they trust. The team also wants to avoid mistaking a feed of updates for a formal support or security alerting channel.
:::

## What you need to know

### What following does
Following a person on GitHub lets a user receive notifications about that person’s activity and discover projects in their communities. GitHub documents that public activity from followed users appears on the follower’s personal dashboard. If someone followed stars a public repository, GitHub may recommend that repository to the follower. Following is therefore a discovery and awareness feature, not a way to access private work or receive every event from every repository.

Following an organization can surface its public activity on the follower’s dashboard. GitHub’s documentation describes activity such as new discussions, sponsorships, and repositories. The organization-following feature is marked as a public preview in the documentation, which means its availability or behavior may change. Teams should confirm the current interface before writing a long-lived procedure around it.

A follow relationship is personal to the signed-in user. It does not subscribe an entire company, change repository permissions, or create an administrative relationship. It does not make the followed person responsible for a request. If the team needs a reliable notification for a particular repository event, use the repository notification settings or the organization’s approved monitoring process instead.

### Following as a discovery signal
Following selected maintainers can help a learner see what projects and communities they discuss or contribute to. Following an organization can provide a view of its public repositories and community activity. A user can later unfollow an account if the activity is no longer useful. A manageable follow list should reflect specific learning or operational interests rather than every account encountered.

Activity feeds are selective and contextual. A dashboard can help a user notice relevant public updates, but it should not be treated as a complete audit log. Users should navigate to the repository or profile for context before acting on an update. A star, follow, or recommendation is not a security review. A project can be active and still not meet the organization’s requirements for license, support, or risk.

### Personal curation and organizational use
A staff member can maintain a personal follow list for learning. A platform team can share a written list of upstream organizations to monitor, but each member’s personal feed remains a separate user experience. For continuity, record important projects in a team-owned dependency inventory and define who reviews releases and security notices. That inventory is more durable than relying on one employee’s dashboard.

Following also differs from starring. Following a person or organization surfaces activity from that account. Starring a repository or topic saves it and can help discover related work. Users can combine both: follow maintainers for activity and star repositories they plan to revisit. Each action supports discovery; neither action replaces issue subscriptions, a vulnerability process, or internal approval.

## How it works in practice

The team’s lead identifies two maintainer accounts and one organization associated with the software it uses. Each engineer reviews the profiles and confirms they are the intended accounts. In the profile page, the engineer selects Follow. For the organization, the engineer opens its page and uses the Follow control if the feature is available to the account.

The team then distinguishes the personal feed from operational controls. One engineer stars the toolkit repository as a reminder to evaluate it during the next platform review. The dependency owner subscribes to relevant repository notifications using the repository’s notification controls. A separate internal process checks vendor security advisories and validates new releases before deployment.

A small review note can capture purpose without turning following into policy:

```text
Account: upstream-tooling
Follow reason: observe public project announcements
Repository to assess: accessibility-toolkit
Operational owner: Web Platform
Release review: dependency update process
Security monitoring: approved advisory workflow
```

When a dashboard shows a new repository or discussion, the engineer opens the original page and checks its date, author, and relevance. If the item concerns a planned feature, the engineer can read the discussion and decide whether to participate. If it appears to concern a vulnerability, the engineer verifies it through the project’s official advisory or release information and the organization’s security process. The feed provides a prompt to investigate, not the final evidence.

## Comparison

| Feature | What it surfaces or stores | Typical use |
|---|---|---|
| Follow a person | Public activity and related project discovery | Keep up with a maintainer’s public work |
| Follow an organization | Public organization activity on a personal dashboard | Notice repositories and community activity |
| Star a repository | Saved repository or topic | Revisit work and discover related projects |
| Repository notifications | Events from selected repositories | Track work relevant to a specific project |
| Internal dependency inventory | Team-owned record and review ownership | Manage operational and security decisions |

:::predict Evidence: an engineer follows the accessibility toolkit maintainer and sees a public post on their dashboard, while the team needs a reliable alert for a repository security release. What does the feed establish, and where should the team define the alert?
Answer: the feed provides selective awareness of public activity, not a complete event log or formal security alert. Use repository notification settings or the approved monitoring process and record the project in the team dependency inventory.
:::

```oca-lab
{
  "id": "ghf-l-033-follow-vs-monitor",
  "type": "branch",
  "title": "Use personal discovery without losing operational alerts",
  "prompt": "Use the synthetic dashboard and release evidence to distinguish awareness from dependable monitoring.",
  "start": "dashboard-signal",
  "nodes": {
    "dashboard-signal": {
      "prompt": "A staff member follows the maintainer of an accessibility toolkit and sees a public activity item on their dashboard. The team asks whether this proves that every security release will be noticed. What is the correct interpretation?",
      "choices": [
        {
          "label": "Treat the dashboard item as proof that the company is subscribed to every security event for that project.",
          "verdict": "avoid",
          "outcome": "The team mistakes a personal feed for an organization-wide monitoring control.",
          "explain": "A follow relationship belongs to the signed-in user and is not a complete event stream."
        },
        {
          "label": "Treat it as selective personal awareness, open the repository for context, and do not treat the feed as a complete audit or alert channel.",
          "verdict": "best",
          "outcome": "The team uses the dashboard as discovery while keeping its operational expectation realistic.",
          "explain": "Following can surface public activity but does not deliver every repository event.",
          "next": "reliable-alert"
        }
      ]
    },
    "reliable-alert": {
      "prompt": "The dependency is business-relevant, and the team must reliably review security releases even when the staff member is away. What should it establish?",
      "choices": [
        {
          "label": "Add the project to a team-owned dependency inventory, name a release reviewer, and use repository notifications or the approved monitoring process for the required events.",
          "verdict": "best",
          "outcome": "Responsibility and alerting survive changes to one person's dashboard.",
          "explain": "The inventory and approved process provide continuity beyond personal curation."
        },
        {
          "label": "Ask the maintainer to post every security update publicly and rely on the followed user's dashboard as the only record.",
          "verdict": "avoid",
          "outcome": "The team depends on a personal, selective feed and an unagreed maintainer obligation.",
          "explain": "Following does not create a service commitment or guarantee complete notifications."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a personal feed as a company subscription.** Each user’s follow relationship is personal; document team ownership separately.
- **Assuming all project events appear.** Use repository notifications and formal monitoring for required signals.
- **Treating recommendations as endorsements.** Assess license, security, maintenance, and fit independently.
- **Confusing following with starring.** Following is about account activity; stars save repositories or topics.
- **Relying on a preview feature as a fixed control.** Check current documentation because preview behavior may change.
:::

:::exam-lens Exam focus
- Explain what following people does for public activity and project discovery.
- Identify organization activity that can appear on a personal dashboard.
- Distinguish following users and organizations from starring repositories.
- Recognize that following does not grant access or replace repository notifications and formal monitoring.

### Managing signal and attention
A useful follow list is selective. If an engineer follows dozens of accounts without a clear interest, dashboard activity becomes harder to review. A team can periodically remove accounts that no longer relate to its learning goals or maintained dependencies. This is personal curation, not an access review: unfollowing does not remove repository permissions, revoke tokens, or alter organization membership.

For operational continuity, write down the specific upstream project and the team role responsible for reviewing changes. The account activity feed can help that person notice an announcement, but a second person should be able to continue the work from the dependency inventory and established monitoring process. That division keeps discovery convenient while leaving required response duties in systems the team actually owns.
:::

## Summary

- Following people surfaces their public activity and can reveal projects in their communities.
- Following organizations can surface public organizational activity on a personal dashboard.
- Stars save repositories and topics for later discovery.
- Follow lists are personal discovery tools, not complete audit or security alert channels.
- Teams should keep operational ownership and required notifications in durable processes.
