---
id: cba-l-025
exam: cba
objective_ids:
- cba-4.1
lang: en
title: Place plugin work on the frontend or backend
summary: Classify Backstage plugin responsibilities and define a secure boundary between browser features and server
  capabilities.
origin: ai-draft
sources:
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - The frontend includes the core Backstage UI
  - The backend includes the backend plugins
- url: https://backstage.io/docs/frontend-system/architecture/plugins/
  title: Frontend Plugins (Backstage)
  checked: '2026-12-13'
  expect:
  - Frontend plugins are a foundational building block
  - Each plugin is typically shipped in a separate NPM package
- url: https://backstage.io/docs/backend-system/architecture/index/
  title: Backend System Architecture (Backstage)
  checked: '2026-12-13'
  expect:
  - Plugins provide the actual features
  - There can be no direct communication between plugins through code
- url: https://backstage.io/docs/plugins/
  title: Introduction to Plugins, legacy (Backstage)
  checked: '2026-12-13'
  expect:
  - This section covers plugin development using the old frontend system
  - For new development, please refer to the new frontend system
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CBA curriculum, unversioned
---

:::brief Scenario
A regional health network is adding an application ownership panel to its developer portal. The panel must render service metadata in a browser, while a separate integration retrieves deployment status from a protected internal API. The platform team needs to decide which work belongs in a frontend plugin, which belongs in a backend plugin, and how the two sides exchange information.
:::

## What you need to know

### The app, core, and plugins

Backstage separates the deployed app from the plugins that supply features. The app assembles core functionality and selected plugins into one organization-specific instance. A plugin packages a capability so teams can add it, configure it, and maintain it with clearer boundaries than edits scattered through the application. A plugin can be small, such as a card, or provide a larger feature with routes and supporting APIs.

The frontend is the user-facing part. It presents information and interaction in the browser. The backend is server-side software that wires backend plugins and services together. Databases hold application data. In a typical request, a user opens a page, frontend code renders a view, and an API request reaches the backend. The backend can then use its configured services or contact another system. Keeping these responsibilities distinct helps the team place code where it can be secured, tested, and operated appropriately.

### Frontend plugin responsibilities

A frontend plugin encapsulates browser functionality. It can contribute a page, navigation entry, APIs used by frontend code, or extensions to another plugin’s UI. For example, an ownership panel can add a card to a catalog entity page. The plugin describes what it contributes; the app composes those contributions into its extension tree and resolves routes.

In the current frontend system, a plugin instance is commonly created with `createFrontendPlugin` from `@backstage/frontend-plugin-api`. A package generally exports its plugin instance as the default export. Extensions provide the actual app features. A plugin ID identifies the plugin within an app, so duplicate IDs cannot be installed together. The plugin ID is therefore a design and integration concern, not merely a display label.

Browser code is not a safe place for credentials that must remain secret. A frontend plugin runs on a user’s device and can be inspected. It should call an appropriately protected backend API rather than embed a private service token. Authentication and authorization decisions still need to be enforced at the server boundary. Hiding a button in the frontend does not prevent a direct API request.

### Backend plugin responsibilities

A backend plugin implements server-side capabilities. It may expose an API, use configuration, access a database through services, or connect to an internal system. Backend plugins are designed as independent units. In the new backend architecture, plugins do not call each other directly through code. Communication between them occurs over the wire, such as through an API. That boundary reduces hidden coupling and makes deployment and ownership easier to reason about.

The backend instance is a deployment unit that wires plugins together. An organization can deploy one backend containing many features, or split features across backend deployments to meet scaling or isolation needs. A plugin does not automatically imply a separate process or container. The deployment choice belongs to the app operators and should follow operational needs, not the plugin’s name.

A frontend plugin and backend plugin can be part of one user feature, but they are separate components with separate responsibilities. The browser view handles rendering and user interaction. The backend handles trusted access to server resources and policy enforcement. A frontend plugin can make a request to a backend endpoint, but that does not make the frontend plugin itself a backend plugin.

### Where customization belongs

Use the layer that owns the behavior. A change to page layout, navigation, or a browser-rendered card belongs in the frontend. A change to server-side API behavior, database access, or a protected integration belongs in the backend. Some features require both. In that case, define the API contract and ownership between the layers instead of moving privileged logic into the browser.

The current and legacy systems use different architecture vocabulary and APIs. Existing installations may contain legacy plugins that still need maintenance. For new work, use the current frontend and backend system documentation and verify the installed app’s version and migration state before copying examples. Do not mix a legacy registration snippet with a new-system plugin simply because both use the word “plugin.”

| Need | Appropriate component | Reason |
|---|---|---|
| Add a catalog entity page card | Frontend plugin or extension | It renders an interactive view in the browser |
| Protect a token for an internal deployment API | Backend plugin and server configuration | The browser cannot keep a secret credential private |
| Add a server-side health endpoint | Backend plugin | It is an API capability served by the backend |
| Change a page title or navigation contribution | Frontend plugin configuration | It affects the app’s user-facing composition |
| Connect two backend capabilities | API communication | New backend plugins do not call each other directly through code |

## How it works in practice

The health network’s ticket asks for deployment status on each catalog entity. The team first assigns responsibilities. The frontend contribution adds a status card to the entity view. The backend contribution owns the integration credential, calls the internal deployment service, and returns only the fields the portal needs. The API contract identifies the entity reference, status value, timestamp, and error state. This contract lets each side change independently while preserving the user-facing behavior.

A simplified frontend plugin definition might look like this:

```ts
import { createFrontendPlugin } from '@backstage/frontend-plugin-api';
import { PageBlueprint } from '@backstage/frontend-plugin-api/alpha';
import { DeploymentStatusPage } from './DeploymentStatusPage';

const statusPage = PageBlueprint.make({
  params: {
    path: '/deployment-status',
    loader: () => import('./DeploymentStatusPage').then(m => <m.DeploymentStatusPage />),
  },
});

export default createFrontendPlugin({
  pluginId: 'deployment-status',
  title: 'Deployment Status',
  extensions: [statusPage],
});
```

This snippet illustrates a frontend contribution. It does not configure a backend credential, enforce access, or make the deployment API call safe by itself. The application must install the plugin and provide the backend route or API binding expected by the page. A production implementation should use the current extension and API patterns supported by the app version. A copied example that compiles in one app may not match another app’s migration state.

Before implementation, the team writes a small boundary table: data needed by the page, endpoint that provides it, identity or permission checks, timeout behavior, and owner for each component. The backend should reject unauthorized requests and avoid returning internal-only fields. The frontend should show loading, empty, and error states without displaying raw secrets or upstream response bodies. Logs should identify a traceable request without recording access tokens.

During review, ask whether the proposed code needs a browser, a trusted server, or both. If the code calls a protected API with a static key, move that call behind the backend. If it only changes a card’s presentation, adding a backend plugin creates unnecessary operational work. Then verify the app’s plugin registration and route binding so the frontend contribution is reachable. A route declared by a plugin still needs to be composed into the app.

For deployment, operators can keep both plugins in one backend installation when scale and isolation do not require a split. They can separate backend deployments when a feature needs distinct scaling or isolation. That choice changes network, availability, and operational responsibilities. It does not change the basic distinction between browser-facing frontend behavior and server-side backend behavior.

:::predict A scaffolder task creates a repository, but the resulting component never appears in the catalog. The task log shows the descriptor was written to a path different from the registered location. Which check best separates a generation problem from a catalog processing problem?
Compare the generated path and descriptor with the exact catalog location first. Until the location can read the generated file, there is no evidence that the processor received it. After correcting that mismatch, inspect processing status only if the entity remains absent.
:::

:::warning Common pitfalls
- **Putting credentials in frontend configuration.** Browser-delivered code is visible to users. Keep privileged credentials on the server and protect the API.
- **Treating a plugin as a deployment boundary.** A plugin is a feature boundary. Operators decide how many backend instances to deploy.
- **Expecting direct calls between backend plugins.** Design an API or another documented over-the-wire contract.
- **Adding a backend for a visual-only change.** Keep page rendering and navigation in the frontend when no trusted server behavior is needed.
- **Copying legacy examples into a current-system app.** Check the app’s architecture and use the matching documentation set.
:::

:::exam-lens Exam focus
- Classify a requirement as frontend, backend, or a feature that needs both.
- Explain why frontend code cannot protect a private credential.
- Describe how backend plugins communicate and what the backend instance wires together.
- Distinguish plugin boundaries from process or container deployment boundaries.
:::

## Summary

- Frontend plugins contribute browser features such as pages, navigation, and UI extensions.
- Backend plugins provide server-side capabilities and use backend services.
- New backend plugins communicate over the wire rather than by direct code calls.
- A single feature may have frontend and backend components with a clear API boundary.
- A Backstage app composes plugins, while operators choose backend deployment topology.
- Verify whether an app uses the current or legacy system before adopting examples.
