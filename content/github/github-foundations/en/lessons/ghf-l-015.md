---
id: ghf-l-015
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.3
lang: en
title: Configure notifications to manage collaboration work
summary: Understand why GitHub sends notifications and tune delivery and inbox handling to keep important work visible.
origin: ai-draft
sources:
- url: https://docs.github.com/en/account-and-profile/managing-subscriptions-and-notifications-on-github/setting-up-notifications/about-notifications
  title: About notifications (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Notifications provide updates about the activity on GitHub that you've subscribed to
  - You can use the notifications inbox to customize, triage, and manage your updates
- url: https://docs.github.com/en/subscriptions-and-notifications/get-started/configuring-notifications
  title: Configuring notifications (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Choose the type of activity on GitHub that you want to receive notifications for
  - The notifications inbox in the GitHub web interface
  - Mark completed notifications as Done and remove them from your inbox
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
A platform engineer is assigned to review several pull requests and also watches a repository used by another team. Each morning, the engineer finds a crowded inbox containing review requests, issue mentions, release notices, and conversations that have already been handled. Some updates arrive by email, others in the GitHub inbox, and a few are missed on mobile. The engineer needs to understand which activity creates a subscription and configure a manageable delivery workflow.
:::

## What you need to know

### Notifications follow subscriptions and activity

GitHub notifications provide updates about activity to which an account is subscribed. A notification is not simply a copy of every event in every repository. A person may receive an update because they are participating in or subscribed to a conversation, are watching a repository, are assigned to an issue or pull request, or are mentioned. The reason label helps explain why an item appears. Different reasons can apply, and GitHub selects a displayed reason according to its rules.

A subscription controls interest in a scope of activity. A user can subscribe to a conversation, watch a repository, or receive updates due to direct participation and assignment. Watching a repository can produce broader updates than following one issue or PR. If a conversation no longer needs attention, the user can unsubscribe from that conversation. Unwatching a repository changes the broader subscription. The user should choose the narrowest scope that supports the work and inspect notification settings when unexpected volume persists.

A notification is a signal for workflow management, not proof that someone has completed a task. A review request requires the reviewer to inspect the PR. A mention may ask a question or merely provide context. A release notification may be informational. Open the source conversation and its state before taking action.

### Delivery can use the web inbox, mobile, and email

GitHub offers a notifications inbox in the web interface and an inbox in GitHub Mobile. The mobile inbox syncs with the web inbox. Notifications can also be delivered to an email client through a verified email address. Delivery choices are configured in notification settings. To use the GitHub and mobile inboxes, the relevant on-GitHub and email notification settings must be enabled as described in GitHub Docs. Users who rely on email should verify the destination address and understand how email synchronization is configured.

The inbox is designed for triage. Users can mark a completed notification as Done, save one for later, unsubscribe from a conversation, or create custom filters. Saved items remain available for later review. The inbox also lets a user inspect the issue or PR that generated an update and see why it was received. These actions help separate active work from information already handled.

Email is useful for workflows centered on a mail client and for durable personal archives, subject to that client's retention. It may also create a second place to manage updates. If the person reads an email but leaves the corresponding GitHub notification unread, the two queues can diverge unless the documented sync option is enabled and the email client supports the requirements. Pick a primary triage location and make the process explicit for the team.

### Configure signal, not just volume

A user can select the kinds of activity to receive and where to receive them. For example, an engineer might need review requests and mentions promptly but prefer less email for routine repository activity. Notification preferences can be configured at the account level and subscription choices can be adjusted for specific repositories or conversations. The exact controls depend on the activity and current GitHub interface, so use the notification settings pages rather than assuming every category has the same options.

Filters organize the inbox but do not alter the underlying issue, PR, or subscription. A custom filter can provide a view for review requests or a particular repository. Grouping by repository or date can reduce context switching. Marking something Done removes it from the active inbox view, but it does not close an issue or merge a PR. Saving means keep the notification accessible, not assign it to another person or change the source work item.

| Action | Inbox or subscription effect | Source work effect |
|---|---|---|
| Mark notification Done | Removes completed item from active inbox | Does not close the issue or merge the PR |
| Save notification | Keeps it flagged for later review | Does not assign or change the work item |
| Unsubscribe from a conversation | Stops future updates for that conversation | Does not close the conversation |
| Unwatch a repository | Reduces broad repository updates | Does not change repository visibility or access |
| Create an inbox filter | Organizes which notifications are shown together | Does not change subscription scope |

## How it works in practice

The engineer first opens the notification inbox and uses each item's reason label. A review request is actionable, a mention may need a response, and an update from a watched repository may be informational. The engineer opens each item that requires work, reviews the source state, and completes the requested action. After the review is submitted, the engineer marks the notification Done. If a release update needs later follow-up, they save it instead of leaving it mixed with immediate tasks.

Next, the engineer checks account notification settings. They enable delivery to the GitHub inbox and mobile inbox as needed and verify the email address before relying on mail delivery. They adjust selected activity types so that assigned review and direct mentions receive attention while broad repository updates use the desired channel. They avoid turning off every notification to solve temporary overload, because this can hide high-priority work along with low-value updates.

For the repository watched only for occasional releases, the engineer reviews whether watching the whole repository remains useful. If release updates are the only needed signal, they can change the subscription or use available notification controls to narrow what is received. In the active team repository, they keep the broader subscription if their role requires awareness. They create an inbox filter for notifications requiring review and another for saved items. The filters make triage repeatable but do not substitute for checking ownership and due dates in the team's project.

A practical routine is to review direct requests first, act in the source issue or PR, then mark the notification Done. Save items that need later attention and make the follow-up visible in the team's task system if another person must act. Periodically review watched repositories and subscriptions. Remove obsolete subscriptions rather than leaving them to generate noise indefinitely. For email workflows, confirm synchronization behavior using current GitHub settings and the mail client's support.

### Keep workflow ownership in the source record

Notifications tell a person that relevant activity happened. They are not a durable team assignment system by themselves. If an issue needs an owner or deadline, update the issue or project. If a PR needs review, use the repository's review workflow. A notification can be marked Done after the person handles the signal, even while the underlying work continues. This difference keeps inbox cleanup from being confused with project completion.

:::predict A reviewer wants fewer routine repository emails but still needs to see direct requests for review. What should the reviewer inspect before muting a busy thread?
Check why the notification arrived, the repository watch settings and the delivery preferences for review requests. Test the revised settings with a real request and confirm it reaches the intended inbox.
:::

:::warning Common pitfalls
- **Treating every notification as a new task.** Read the reason and source state before acting.
- **Watching every repository by default.** Choose subscription scope based on the work that requires attention.
- **Marking Done as closing the issue.** Done applies to the inbox notification, not the source conversation.
- **Saving an item without a follow-up plan.** Record ownership or due dates in the appropriate team work tracker.
- **Relying on email without checking the verified address and sync behavior.** Confirm delivery in current notification settings.
- **Creating filters to change subscriptions.** Filters organize the inbox; subscription settings control which updates are received.
:::

:::exam-lens Exam focus
- Explain that notifications correspond to subscribed or directly relevant activity.
- Identify the web, mobile, and email delivery choices.
- Distinguish inbox triage actions from changes to the underlying issue or pull request.
- Choose subscription and filter controls that reduce noise without hiding required work.
:::

## Summary

- Notifications signal relevant GitHub activity based on subscriptions and participation.
- The inbox supports triage, saved items, Done status, and custom filters.
- Delivery can include the web inbox, GitHub Mobile, and verified email.
- Inbox actions do not close, assign, or merge the source work.
- Review subscription scope regularly and keep team ownership in project records.
