---
id: lpiweb-l-018
exam: lpi-web
objective_ids:
- lpi-web-035.1
lang: en
title: Starting a Node.js project with npm
summary: Run a JavaScript application with Node.js and manage its project package metadata and dependencies through
  npm.
origin: ai-draft
sources:
- url: https://nodejs.org/learn/getting-started/introduction-to-nodejs
  title: Introduction to Node.js (Node.js Learn)
  checked: '2026-12-13'
  expect:
  - Node.js is an open-source and cross-platform JavaScript runtime environment
- url: https://docs.npmjs.com/cli/v11/commands/npm-install/
  title: npm install (npm Docs)
  checked: '2026-12-13'
  expect:
  - Install the dependencies to the local node_modules folder
- url: https://docs.npmjs.com/cli/v11/commands/npm-init/
  title: npm init (npm Docs)
  checked: '2026-12-13'
  expect:
  - write a package.json for you
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: 1.0 (objectives version 1.0.0)
---

:::brief Scenario
A small municipal records team has a JavaScript script that parses a daily export in a browser console. The team needs to run it on a Linux server each night and add a maintained date-formatting package. A second administrator must be able to set up the same project from its repository without guessing which directory to run commands in or which dependencies are required.
:::

## What you need to know

### Node.js runs JavaScript outside the browser

Node.js is a cross-platform JavaScript runtime. It runs JavaScript using the V8 engine outside a browser and provides APIs for server and system tasks. A script can read command-line arguments, access files, or make network requests, subject to the operating system account and permissions under which the process runs. Running code under Node.js does not make unsafe code safe. Review the project and dependencies before executing them, especially when they come from outside the organization.

The `node` executable starts a JavaScript file when given its path. The current working directory matters for relative paths, configuration lookup, and package resolution. A team should document its expected working directory and use a process manager or scheduler with an explicit directory and environment. A script that works in an interactive shell can fail under a scheduler if it expects a different directory or relies on an unset environment variable.

Node.js is separate from the browser runtime. Browser objects such as `window` and `document` are not automatically available in a normal Node.js process. Node.js provides its own built-in modules and runtime globals. Some JavaScript syntax is shared, but the available APIs depend on the execution environment. Use the Node.js documentation for server-side APIs rather than assuming a browser example can run unchanged.

### npm describes and installs project packages

npm is the package manager commonly distributed with Node.js. A package project uses `package.json` to record metadata, scripts, and dependency declarations. `npm init` can create this file interactively, and `npm init -y` accepts defaults without the questionnaire. Review generated values instead of treating them as policy. In a team repository, name, version, license, privacy, and scripts should reflect the actual project.

A dependency is a package that application code needs at runtime. A development dependency supports tasks such as linting or testing but is not needed to run the deployed application. `npm install package-name` adds a package to the project and, by default, records it in `dependencies`. `npm install --save-dev package-name` records it in `devDependencies`. Run these commands from the intended project directory so npm updates the correct manifest.

The `node_modules` directory contains installed package files. It can be recreated from the project metadata and lockfile, so it is generally not the hand-maintained source of dependency intent. `package-lock.json` records a concrete dependency resolution for the project. When its resolved versions satisfy the ranges in `package.json`, npm uses those recorded versions. Commit the lockfile for an application so that another install can reproduce the selected dependency tree. Review lockfile changes along with manifest changes.

### Scripts and repeatable commands

A package can define named commands in the `scripts` object. For example, a `start` script can launch the application. Running `npm run start` executes the configured script in the package context. npm also has command handling for `start`, `test`, and other standard script names. A script is a convenience layer, not a sandbox: it can run any command permitted to the current account. Read unfamiliar scripts before running them.

Use a package script to make the intended entry point visible to teammates and schedulers. Avoid relying on globally installed project tools when the project can declare them locally. Local dependencies are resolved within the project and their versions can be managed with the manifest and lockfile. A global install may be useful for command-line tools used across projects, but it does not make the project itself reproducible.

Node.js releases and npm CLI versions evolve. In production, choose and document a supported Node.js version for the application, then use a consistent runtime in development, CI, and deployment. The project manifest may declare an engine range as a compatibility signal, but operators still need to provision the intended runtime. Confirm `node --version` and `npm --version` when diagnosing a machine that behaves differently from CI.

## How it works in practice

The records team creates a project directory, initializes the package metadata, installs a dependency, and provides a named start command. The sample entry point prints a small report. The package used here is illustrative; teams should verify the chosen package and its maintenance status before using it.

```sh
mkdir records-job
cd records-job
npm init -y
npm install dayjs
npm pkg set scripts.start="node app.js"
```

Create `app.js` in the same directory:

```js
const dayjs = require("dayjs");

const generatedAt = dayjs().format("YYYY-MM-DD HH:mm");
console.log(`Records export check created at ${generatedAt}`);
```

Run the script using npm:

```sh
npm run start
```

The direct runtime command is also available:

```sh
node app.js
```

Both commands launch the JavaScript entry file. The npm script records the team's selected entry point in `package.json`, which provides a repeatable command for a README, scheduler, or deployment definition. The install step changes the manifest and lockfile and creates the local installation directory. Inspect those changes before committing. `npm run` lists available project scripts, which helps diagnose a mistyped script name.

To prepare a clean checkout, install the project's declared dependencies from its directory. For an application, `npm ci` is a common CI choice when a lockfile is committed because it expects the lockfile and performs a clean install. For this objective, know the core flow: `npm install` installs dependencies declared by the project, and the lockfile records a resolved tree. Do not copy a `node_modules` folder from a developer laptop as the deployment plan.

The scheduled job should use an explicit working directory, a known Node.js executable, and a service account with only the required filesystem permissions. Its logs should include failures and a nonzero exit status should alert the operator. A successful command start does not prove that the report reached its destination. Verify the output artifact or downstream status as part of the job's operational check.

## Comparison

| Method | What it does | Suitable use |
|---|---|---|
| `node app.js` | Starts a JavaScript file directly | Simple local execution or diagnosis |
| `npm run start` | Runs the declared package script | Documented team entry point |
| `npm install` | Installs project dependencies and updates metadata as needed | Developing or refreshing an application checkout |
| `npm install --save-dev tool` | Records a package as a development dependency | Tools used for development and checks |
| Global package install | Installs a tool outside one project | Shared command-line utility, with separate version management |

### Worked diagnostic: the npm script and direct launch use different entry points

The project manifest defines `start` as `node app.js`, while the scheduler runs `node report.js` from a shared jobs directory. A local `npm run start` succeeds from the project root, but the scheduled command reports that its entry file is missing. Compare the command, working directory, and declared script before changing dependencies. `npm run start` invokes the exact command recorded in the package manifest from the project context; direct `node` runs the file named on the command line. Set the scheduler's working directory and entry point deliberately, then verify the generated artifact or downstream status. If the correct entry point cannot load an installed package, inspect the project dependency declaration and clean install state rather than copying `node_modules` from another machine.

:::predict The manifest's `start` script runs `node app.js` successfully from the project root, but a scheduler runs `node report.js` from a shared directory and reports a missing file. What should be verified first?
Compare the scheduler's working directory and command with the manifest's `start` script and actual entry file. Direct `node` does not choose the npm script automatically. Set an explicit project directory and launch command, then confirm the output artifact rather than treating process startup alone as success.
:::

:::warning Common pitfalls
- **Running from the wrong directory.** Change to the project root and confirm the manifest and entry file are there.
- **Assuming browser APIs exist in Node.js.** Check whether the code uses browser-only objects and select a Node-compatible API or a browser runtime.
- **Installing a dependency globally for one application.** Declare application dependencies in the project so setup is repeatable.
- **Ignoring the lockfile.** Review and commit application lockfile changes so a clean install uses the intended resolution.
- **Running an unfamiliar package script as a harmless shortcut.** Inspect its command first because scripts execute with the caller's permissions.
- **Relying on an interactive shell's environment.** Set working directory, runtime, and required environment explicitly in the scheduler or service configuration.
:::

:::exam-lens Exam focus
- Distinguish the Node.js runtime from a browser environment.
- Use `node` to execute a JavaScript file from the command line.
- Explain how `package.json` records project scripts and dependency declarations.
- Choose `dependencies` for runtime packages and `devDependencies` for development tools.
- Explain the purpose of npm installation and the project lockfile.
:::

## Summary

- Node.js runs JavaScript outside the browser and supplies runtime APIs.
- The current directory influences command behavior and project discovery.
- npm metadata records scripts and dependency intent.
- A lockfile records concrete dependency resolution for repeatable installs.
- Review scripts and packages because they execute with the operator's permissions.
