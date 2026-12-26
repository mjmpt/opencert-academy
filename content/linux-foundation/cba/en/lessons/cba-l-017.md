---
id: cba-l-017
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-2.4
lang: en
title: Trace a request through the Backstage frontend
summary: Follow the frontend app, extensions, and plugin routes to diagnose a missing catalog page without confusing
  browser UI with backend work.
origin: ai-draft
sources:
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - The frontend includes the core Backstage UI
  - app extension tree
- url: https://backstage.io/docs/frontend-system/architecture/app/
  title: App Instances (Backstage)
  checked: '2026-12-13'
  expect:
  - responsible for wiring things together
  - No real work is done at the point of creating the app
- url: https://backstage.io/docs/frontend-system/architecture/plugins/
  title: Frontend Plugins (Backstage)
  checked: '2026-12-13'
  expect:
  - encapsulate and provide functionality for a Backstage app
  - createFrontendPlugin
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
A regional engineering group reports that its Backstage catalog page disappeared after a frontend package update. The backend catalog API still answers health checks, and other pages load. You need to identify which frontend pieces assemble the page and where to inspect the route before rolling back unrelated backend services.
:::

## What you need to know

### The app is the composition point

Backstage documentation separates core, app, and plugins. Core supplies shared framework functionality. The app is the deployed instance that an organization maintains. Plugins provide product features, either reusable across organizations or specific to one company. These names describe responsibilities, not necessarily three separate servers.

The frontend app is responsible for wiring frontend features into a coherent interface. An app instance alone does not implement the catalog, search, or scaffolder behavior. It receives features from plugins and composes their extensions. The app resolves how these pieces appear together. This distinction helps narrow an outage: a missing navigation entry can be a frontend composition or route issue even when the backend plugin is healthy.

In the newer frontend system, an extension is a building block in the app. Extensions attach to parent extensions and can consume or provide typed data. The app wires them into an app extension tree. Rendering that tree produces the visible app structure. A plugin can contribute one or more extensions, such as a page, navigation item, or content slot. A failure at one composition point may affect a page without implying that every plugin is unavailable.

### Pages, plugins, and routes

A frontend plugin encapsulates features for an app. Its contributions can include pages, navigation elements, APIs, and content used by another plugin. Plugins are commonly distributed as NPM packages, but an organization may also develop one inside its workspace. The plugin identifier distinguishes it inside a Backstage app. Installing two plugin instances with the same ID is not supported.

Routes connect plugin features. A plugin can declare routes that it provides and external routes that it wants to use. The app binds those relationships to concrete locations. This indirection means one plugin can link to another feature without hard-coding every deployment's URL. If a link is broken, inspect the route declaration and the app's route binding. Do not assume the backend endpoint is responsible for every navigation failure.

The architecture overview describes the UI as a thin client-side wrapper around plugins. Plugins provide features within the app, and a plugin may be reachable at a dedicated URL. For example, the catalog is commonly registered at `/catalog`. That URL is a user-facing route. It does not by itself tell you which backend endpoint a page will call or whether the browser can authenticate to it.

### Browser and server responsibilities

The frontend executes in the user's browser. It presents views and invokes APIs as needed. The backend is the server-side part that wires backend plugins and core services together. Databases host Backstage data. A browser page can render its shell while an API request fails, or a backend may be healthy while the frontend never registers the page. Treat these as separate observations during troubleshooting.

Do not equate the app extension tree with the React component tree, even though they are related. Backstage documents a parallel relationship: extension composition determines app structure, while React components render UI elements. Understanding the boundary makes diagnosis more precise. A page may be absent because its feature was not installed, because the extension was not included or resolved, because a route was not bound, or because rendering failed after the route loaded.

### Frontend composition choices

An application can install features explicitly or use feature discovery with the Backstage CLI. Compatible dependencies are detected during compilation and included in the app bundle. This is a build-time mechanism, not a server-side scan when a user opens a page. If a plugin is missing, verify package installation and the app's installation method before changing runtime services.

The architecture overview also describes extension overrides, which can replace an existing extension or provide a higher-priority one. Record intentional overrides and test them against the plugin version they target.

| Concern | Frontend owner | Typical diagnostic evidence |
|---|---|---|
| Page and navigation composition | App and frontend plugins | App feature list, extension registration, route bindings |
| User-visible rendering | Browser UI and React components | Browser console, failed chunk, rendering error |
| Server API behavior | Backend plugin and services | Request status, backend logs, service configuration |
| Persisted catalog data | Backend and database | Entity response, ingestion status, database health |

## How it works in practice

Suppose the catalog route vanished after a dependency update. Start by reproducing the symptom in a browser and record the URL, user identity, and browser console error. Then compare the deployed frontend bundle and package lock with the last known working release. Do not rotate credentials or restart the database until evidence points there.

For a frontend app using the documented app-instance pattern, the composition may look conceptually like this:

```tsx
import ReactDOM from 'react-dom/client';
import { createApp } from '@backstage/frontend-defaults';
import { catalogPlugin } from '@backstage/plugin-catalog';

const app = createApp({
  features: [catalogPlugin],
});

const root = app.createRoot();
const mount = document.getElementById('root');

if (!mount) {
  throw new Error('Missing frontend root element');
}

ReactDOM.createRoot(mount).render(root);
```

This example shows explicit feature installation. It is not a universal configuration for every Backstage release or app. Check the versioned app and plugin guidance before copying it into production. The essential diagnostic question is whether the catalog feature is part of the app's compiled feature set.

Use a controlled review sequence:

1. Confirm the browser can load the frontend bundle and the URL is the expected catalog route.
2. Check whether the catalog plugin package is present in the app dependency graph.
3. Determine whether the app installs that feature explicitly or through CLI feature discovery.
4. Inspect the plugin's provided page extension and the app's route bindings.
5. Check browser console and network errors while opening the route.
6. If the page renders but data is absent, inspect the API request and backend logs separately.

For an extension-based page, a plugin declaration identifies its page path and exports the plugin instance. Review route declarations and bindings together. A registered `/catalog` page does not guarantee that the backend API is reachable, and a healthy backend does not guarantee the page was bundled.

Write the incident note with each layer's status. For example: “Frontend bundle loaded; catalog plugin dependency present; catalog route absent; no catalog API request occurred.” This evidence points to composition or route registration. If the route renders and the request returns an authorization error, the frontend composition is working and investigation should move to identity and backend authorization.

For production changes, compare the actual deployed artifact with the source configuration. A developer may have installed a package locally without updating the production workspace lockfile, or a build pipeline may omit dependencies used only by the app. Reproduce the build from the same commit and dependency lock before making a configuration change. Validate the fix in a staging environment by checking both route registration and a representative catalog response.

### Worked trace: a route loads, but its data panel does not

A developer reports that `/catalog/default/component/invoice-api` opens in the browser, but the ownership panel spins indefinitely. The frontend team first checks the route registration. The URL maps to the catalog entity page, and the browser console shows the page bundle loaded. A second hypothesis is that the entity does not exist. A direct catalog search returns `invoice-api` with an owner reference. The remaining evidence points toward the request made by the panel, rather than a missing route or entity.

The operator uses the browser network panel to record the failing request path and status, then correlates its timestamp with backend logs. The core entity response succeeds, while a request associated with the ownership view returns an authorization error. The frontend route and plugin extension are working well enough to render the panel. The failure occurs after rendering, when the browser calls a backend capability. The team checks the identity used in the test session and the access policy for that endpoint. It finds that the test account is not in the group expected by the policy.

The team adds the account through its normal access review, signs in again, and repeats the request. The ownership panel now displays the owner. It records the request path, status before and after, relevant group decision, and the test identity class. It avoids putting session tokens in the ticket. This is stronger evidence than “works on my machine” because it shows which boundary failed and which one changed.

The case illustrates a practical trace: browser URL, frontend route, rendered extension, network request, backend route, and returned data. A visible page can be partially healthy. A successful top-level response does not imply every plugin request succeeded. Conversely, a spinner does not prove a frontend rendering defect. When diagnosing, ask what the browser actually requested, which service answered, and what status or payload came back. That sequence narrows the search without assuming the failing component from the visible symptom alone.

:::predict A catalog entity is returned successfully, the ownership panel renders, and its separate request receives an authorization error. Which layer deserves the next check?
Inspect the identity and access policy used for the ownership request, then correlate it with the backend route log. The route and entity responses already work, so changing frontend route composition would not explain the authorization result. Retest with an approved account after the policy decision is corrected.
:::

:::warning Common pitfalls
- **Treating every Backstage component as a separate server.** Core, app, and plugin are responsibility boundaries. Check the deployment topology before restarting a workload.
- **Treating a URL as proof that a feature is installed.** A route must be contributed and bound by the app. Inspect the compiled app and route configuration.
- **Blaming the API for a page that never loads.** A browser with no API request has not reached the backend data path. Diagnose bundling and routing first.
- **Assuming a successful page shell proves data access.** The page can render while API requests fail. Inspect the request status and backend logs independently.
- **Mixing legacy and current frontend patterns.** Follow the app's actual Backstage version and architecture. Do not combine examples from different generations without checking compatibility.
- **Applying an override without recording it.** Overrides can replace default extensions. Track the reason and validate the extension against plugin updates.
:::

:::exam-lens Exam focus
- Explain that the app composes features supplied by frontend plugins.
- Distinguish the app extension tree from backend services and stored data.
- Trace a user-facing page through plugin contribution, app composition, route binding, and browser rendering.
- Use browser and backend evidence to identify which side of the client/server boundary needs investigation.
:::

## Summary

- The app wires frontend features together; plugins supply user-facing capabilities.
- Extensions form an app extension tree that is rendered into the browser interface.
- Routes let plugins connect features while the app resolves concrete destinations.
- A missing page and a failing API are different symptoms with different evidence.
- Check the app's feature installation method, route registration, and browser errors before changing backend services.
