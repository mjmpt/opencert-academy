---
id: ghf-l-016
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.4
lang: en
title: Choose a sharing surface for code and project documentation
summary: Compare Gists, repository Wikis, and GitHub Pages when a team needs to share snippets, maintain project
  guidance, or publish a static site.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/editing-and-sharing-content-with-gists/creating-gists
  title: Creating gists
  checked: '2026-12-13'
  expect:
  - Gists provide a simple way to share code snippets
- url: https://docs.github.com/en/communities/documenting-your-project-with-wikis/about-wikis
  title: About wikis
  checked: '2026-12-13'
  expect:
  - host documentation for your repository in a wiki
- url: https://docs.github.com/en/pages/getting-started-with-github-pages/about-github-pages
  title: What is GitHub Pages?
  checked: '2026-12-13'
  expect:
  - static site hosting service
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
A small software vendor receives three requests during a release week. Support wants a short reproducible command example, engineers need a lasting guide to the service architecture, and marketing wants a public status and product information site. The team needs to choose a GitHub sharing feature for each request without treating a public URL as access control.
:::

## What you need to know

### Gists share focused files

A Gist is suited to one or a few code snippets, notes, or small files that benefit from a direct shareable page. GitHub documents that every Gist is a Git repository, so it can be cloned and forked. This makes revision history and reuse possible without making the snippet a full project repository. A support engineer can publish a minimal reproduction, then update the same Gist as the example changes.

GitHub distinguishes public and secret Gists. Public Gists appear in Discover and are visible to other users. A secret Gist does not appear there, but anyone who knows or receives its URL can view it. “Secret” therefore means unlisted, not private. Do not put credentials, customer records, security findings, or proprietary source in a secret Gist. For sensitive material, use an approved private repository or another controlled system.

A Gist is not a general documentation portal. It works well for a small self-contained example. It is less suitable for a maintained manual with navigation, ownership, and multiple related topics. Before sharing a code example, remove tokens and internal hostnames, check that sample values are safe, and explain the expected environment.

### Wikis keep long-form project guidance near a repository

A repository Wiki is designed for documentation about that project. Teams can use it for usage instructions, design notes, or principles that grow beyond the README. The README provides a quick orientation; the Wiki can hold longer material. Wiki pages use Git-backed editing and contribution, which gives maintainers a familiar place to revise shared project knowledge.

A Wiki is associated with its repository, which makes the relationship clear to contributors who are already working there. That association does not guarantee that the information is current. Assign an owner, review operational pages after releases, and link from the README to the pages a new contributor needs. A Wiki is not automatically a rendered product site with a custom information architecture. Consider a separate documentation framework or Pages site when the audience and publishing needs differ from repository contributors.

### Pages publishes static websites from repository content

GitHub Pages hosts a website directly from a repository. The service publishes HTML, CSS, and JavaScript files, and it can optionally run a build process. This supports a project site, personal site, or organization site. A team can keep source files under version control and use a deployment workflow to publish a generated static site.

Pages is for static output. Browser code may make a site interactive, but Pages itself does not run a server-side application or provide a database. Do not design a private support console or credential-handling service as a Pages-only site. Choose an application host for server-side processing. Check repository visibility and Pages publishing settings before placing material in a site, and review the published result as an external visitor.

The three features overlap because all can expose information related to a project. Decide by the shape and lifecycle of the content: a snippet, a project manual, or a website. In every case, use repository permissions and the appropriate hosting system to protect information that must not be public.

## How it works in practice

The support lead has an example showing how to call a public API. The engineering lead owns the deployment runbook. Marketing owns a static site with release notes and links. A practical routing decision looks like this:

| Need | Suitable feature | Review question |
|---|---|---|
| A focused example or small file | Gist | Is every value safe to share with anyone who gets the URL? |
| Long-form guidance for repository contributors | Wiki | Who owns accuracy after each release? |
| A navigable static site | GitHub Pages | Is the output static, and is the publishing source intentional? |

For the support example, create a Gist only after replacing real credentials and customer identifiers with clearly fake values. Select public visibility if broad discovery is appropriate. Select secret visibility only when an unlisted URL is sufficient; do not treat it as an authorization boundary. Send the link with a short explanation of tested prerequisites.

For the runbook, add a Wiki page organized around the team's operational tasks. Link it from the README and include the release version or review date in the body. Have a second maintainer verify commands against the current deployment. If a change affects a command, update the Wiki in the same change window as the code or release note.

For the marketing site, store the site's source in a repository and configure Pages to publish the intended branch or workflow output. Review generated links, assets, and content at the published URL. A static site can still contain stale or accidentally exposed information, so publication review remains necessary.

:::predict A team has a small reusable example, an internal maintenance handbook and a public documentation site. Should all three be published in a public Gist?
No. A Gist can suit the shareable example. Keep the handbook in an access-controlled project space and publish only approved public material through Pages. Verify access separately for each destination.
:::

```oca-lab
{
  "id": "ghf-016-review",
  "type": "branch",
  "title": "Choose a documentation destination",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The maintainers need a collection of editable reference pages associated with their project. The repository has Wikis enabled. Which option fits?",
      "choices": [
        {
          "label": "Use the repository Wiki and verify who may read and edit it.",
          "verdict": "best",
          "outcome": "Maintainers have a project reference space.",
          "explain": "A Wiki can organize several related pages with navigation between them.",
          "next": "second"
        },
        {
          "label": "Put the entire handbook into an unrelated public snippet.",
          "verdict": "avoid",
          "outcome": "The handbook leaves its intended project context.",
          "explain": "A public snippet does not meet the stated access and organization needs."
        }
      ]
    },
    "second": {
      "prompt": "A separate release guide is approved for the public. The team wants a static site built from repository content. Which service should it evaluate?",
      "choices": [
        {
          "label": "Use an issue assignment to publish the static site.",
          "verdict": "avoid",
          "outcome": "The assignment records ownership only.",
          "explain": "An issue can track the publishing task but does not build the site."
        },
        {
          "label": "Evaluate GitHub Pages and check the published site as a reader.",
          "verdict": "best",
          "outcome": "The release guide has a publication path.",
          "explain": "Pages serves static content. Checking the resulting URL verifies what readers receive."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a secret Gist as private. Anyone with the URL can view it, so use a real access-controlled location for confidential content.
- Putting a multi-page manual in disconnected snippets. Use the repository Wiki or a maintained documentation site with navigation.
- Expecting Pages to execute backend code. Publish static assets there and host server-side behavior elsewhere.
- Assuming repository association makes Wiki content current. Assign an owner and review it after relevant changes.
- Publishing generated Pages output from an unintended source. Confirm the configured branch or workflow artifact before enabling publication.
- Sharing examples before removing secrets. Review snippets and static files for credentials, customer data, and internal-only details.

Before choosing, ask who must maintain the material and how readers arrive at it. A snippet often begins in a support reply and should stay small enough to understand without a project tour. A Wiki page is easier to find beside source code and can grow as maintainers add procedures. A Pages site is more suitable when readers need a deliberate public entry point with navigation and a consistent presentation. These are operational distinctions, not guarantees of correctness or confidentiality. A link can outlive its original ticket, and a public site can be indexed or copied. Make the intended audience explicit in the content, avoid publishing information that should expire, and establish a review path for material that informs production work. If the documentation includes a command that changes infrastructure, require the same review discipline as a code change. If it only explains a stable concept, a lighter editorial review may be enough. In either case, check links and examples after the underlying feature changes.
:::

:::exam-lens Exam focus
- Match a small shareable code example to Gists.
- Distinguish an unlisted secret Gist from an access-controlled private resource.
- Identify a repository Wiki as a place for project-specific long-form documentation.
- Recognize Pages as static website hosting from repository content.
- Select a feature based on content size, audience, and publishing behavior.
:::

## Summary

- Gists are Git repositories for sharing focused files and snippets.
- Public Gists are discoverable; secret Gists are accessible to anyone with their URL.
- Wikis hold longer documentation associated with a repository.
- Pages publishes static websites from repository files, optionally after a build.
- None of these choices replaces access controls for confidential material.
