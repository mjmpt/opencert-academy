---
id: lpiweb-l-001
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-031.1
lang: en
title: Choose a development workflow and toolchain for a small web change
summary: Match a support request to a small development workflow, appropriate tools, and a language that
  fits the codebase.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/test-wde-objectives/
  title: Web Development Essentials exam objectives (LPI)
  checked: '2026-12-13'
  expect:
  - Software Development Basics
  - Awareness of important programming languages
- url: https://nodejs.org/learn/getting-started/introduction-to-nodejs
  title: Introduction to Node.js
  checked: '2026-12-13'
  expect:
  - JavaScript runtime
  - server-side code
- url: https://docs.python.org/3/tutorial/
  title: The Python Tutorial
  checked: '2026-12-13'
  expect:
  - interpreted
  - rapid application development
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
A regional library network asks its small web team to add opening hours to a service directory. The team has an existing JavaScript application, one staging environment, and a short maintenance window. The change needs to be understandable to the next support engineer and easy to back out if the directory displays incorrect hours.
:::

## What you need to know

### Requirements before code

Software development starts by defining observable behavior. “Add opening hours” is too broad to verify. A useful requirement names the page, the information source, the display rule, and an example. For instance: each branch page displays the weekday schedule supplied by the approved directory, and a branch with no verified schedule displays a clear contact instruction rather than invented hours. This statement constrains both implementation and review.

A development workflow turns that requirement into a sequence of small, inspectable actions: clarify the request, design a change, implement it, test it, review it, release it, then monitor the result. Teams may repeat steps when testing finds a defect. This iterative process limits the size of each decision. A small change is easier to diagnose than a large bundle of unrelated edits.

### Tools have different jobs

An editor changes source files. A terminal runs commands. A runtime executes a program. A browser displays the user interface and provides developer tools for inspecting markup, styles, network requests, and console errors. These roles can be combined in one application, but they remain distinct. A code editor does not prove that the program behaves correctly, and a browser rendering does not prove that server routes work.

A programming language describes operations and data using rules that a translator or runtime can process. In a compiled workflow, a compiler translates source into another form before execution. In an interpreted workflow, an interpreter or runtime executes source through its implementation. The distinction is useful, but modern tools may combine compilation, interpretation, and just-in-time compilation. Do not infer a language’s capabilities only from the word “compiled” or “interpreted.”

A runtime supplies an execution environment. Node.js runs JavaScript outside the browser, including server-side programs and command-line tools. A browser also runs JavaScript, but provides browser-specific objects such as the document and window. Python is an interpreted, general-purpose language often used for scripting and rapid application development. C is commonly compiled to native machine code. These are broad patterns, not exclusive use cases: language choice should consider the task, deployed environment, team familiarity, available libraries, and maintenance needs.

### Fit the choice to the project

For the library directory, retaining the application’s existing JavaScript stack usually reduces operational change. The team should not introduce Python simply because a short script could format data more quickly. A second runtime brings installation, patching, dependency, and handoff requirements. If the team has a separate data import job already written in Python, using Python there may be reasonable. The choice follows the system boundary and team capability.

Dependencies are external packages that provide reusable functionality. They can reduce repeated work, but each adds a version and maintenance decision. Before adding one, check whether the language or project already provides the needed capability. Record the selected version through the project’s established dependency mechanism. Avoid copying a package installation command from an old ticket without checking the current project instructions.

### Development and production environments

A development environment is where engineers edit and inspect changes. A test environment checks selected behavior under controlled conditions. Production serves real users. They can differ in data, permissions, configuration, and scale. The team should test with representative but non-sensitive data, then verify production-specific configuration during release. A successful local run does not establish that production has the correct schedule data or environment variables.

| Tool or concept | Main job | Example decision |
|---|---|---|
| Editor | Change and navigate source | Use the project’s configured editor settings |
| Runtime | Execute a program | Use the Node.js version documented by the application |
| Browser tools | Inspect client behavior | Check console errors and the rendered schedule |
| Test runner | Repeat checks consistently | Run the existing project test command |
| Version control | Record and compare changes | Commit the focused schedule update |

## How it works in practice

The team first locates the page component and the source of branch data. It confirms the fallback behavior with the service owner before editing. The developer then creates a branch so the change can be reviewed apart from unrelated work. A branch is a named line of development; it does not itself isolate files unless the repository uses separate worktrees.

Next, the developer changes the smallest relevant component and adds a test for a branch with known weekday hours and another branch with no verified hours. The test data is fictional and contains no patron information. The developer runs the project’s documented command, such as `npm test` if that is the repository’s configured script, and checks the page locally in a browser. The browser check catches issues such as a label wrapping awkwardly or a runtime error that the component test did not cover.

The reviewer compares the change with the requirement. They confirm that the schedule comes from the approved data field, that missing data follows the agreed fallback, and that the update did not expose unrelated records. After approval, the deployment process publishes the change. The team checks the production page and watches for support reports. This closes the loop between requirement and observed behavior.

A concise handoff might record: “Added weekday schedule display to branch pages. Verified populated and missing schedules in the component tests and staging browser. No data migration. Rollback is the prior application release.” This is more useful than recording only “fixed directory,” because the next operator can see what was checked and what the release affects.

:::predict Staging shows the approved weekday schedule and the missing-data fallback, but the live directory still shows yesterday’s hours after deployment. What does this evidence establish, and what should the team check next?

**Answer:** The component behavior passed in staging, but production behavior is still wrong. Check the deployed release and production data/configuration for the branch page, then verify the live result before closing the change.
:::

:::warning Common pitfalls
- **Starting with a preferred language instead of the requirement.** First identify behavior, runtime constraints, and the team that will maintain the change.
- **Treating an editor as a test environment.** Editing without executing leaves syntax and integration errors undiscovered.
- **Assuming browser JavaScript and Node.js expose identical APIs.** Check which environment executes the code and use its documented interfaces.
- **Adding a dependency for a small task without review.** Consider maintenance, security updates, and project conventions before introducing another package.
- **Testing only the happy path.** Include missing or malformed data when the requirement defines how those cases should appear.
- **Calling local success a production check.** Verify the deployed page and its real configuration after release.
:::

:::exam-lens Exam focus
- Distinguish source editor, runtime, browser, test runner, and version control roles.
- Choose a language and runtime based on task, environment, and maintenance constraints.
- Describe an iterative workflow from requirement through release feedback.
- Explain why a local check and a production check answer different questions.
:::

## Summary

- Start with observable behavior and turn it into a small change.
- Choose tools that fit the existing system and supportable team workflow.
- Use development, test, and production environments for different checks.
- Verify both expected data and defined fallback behavior.
- Record enough context for another operator to review and support the release.
