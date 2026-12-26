---
id: cba-l-014
exam: cba
objective_ids:
- cba-2.2
lang: en
title: Validate Backstage settings and protect secrets
summary: Use the app's configuration schema to catch invalid settings and keep sensitive values on the backend.
origin: ai-draft
sources:
- url: https://backstage.io/docs/conf/
  title: Static Configuration in Backstage
  checked: '2026-12-13'
  expect:
  - backstage-cli config:check
  - schema
- url: https://backstage.io/docs/next/conf/writing/
  title: Writing Backstage Configuration Files
  checked: '2026-12-13'
  expect:
  - frontend-visible config
  - APP_CONFIG_
- url: https://backstage.io/docs/golden-path/deployment/config-first/
  title: Config-first development
  checked: '2026-12-13'
  expect:
  - POSTGRES_PASSWORD
  - secrets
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
A healthcare software team adds a token for a source control integration to its Backstage configuration. The backend starts, but a review finds the token in a config value that is exposed to the browser. At the same time, a misspelled plugin key is silently ignored in a developer's local run. The team needs a safe way to validate settings and to keep server credentials out of frontend configuration.
:::

## What you need to know

### The installed app defines the available schema

Backstage configuration is not a universal list of keys that every installation accepts. The available settings depend on the packages and plugins installed in the app. Each package can describe its configuration requirements with a schema. A schema can mark a key as required, set a type, constrain values, or indicate whether configuration is intended for the frontend. This lets a project validate its own configuration rather than rely on a generic example from another installation.

The Backstage CLI provides `config:check` to validate configuration against the schemas known to the app. The command should run in the context of the right project and with the intended configuration files. A clean check means the configuration passed the available schema checks. It does not prove that the configured URL exists, that a database accepts the credentials, or that a user is authorized to call an external service. Those are runtime checks.

The CLI can also generate configuration documentation for the app. Use that output to find which keys exist, whether they are required, and whether they are needed by the frontend. This is especially useful after installing a plugin. Do not copy a key from a different Backstage app without checking whether the corresponding package is present and whether the key belongs in this app's schema.

### Frontend-visible values are public

The browser must receive some configuration to render links, identify public endpoints, or initialize frontend plugins. A setting marked as frontend-visible can be included in configuration delivered to the browser. It must therefore be treated as public, even if its value came from an environment variable or a file that is private on the server. A secret does not become safe merely because it was injected during deployment.

Credentials used by backend integrations belong in backend-side configuration and should be accessed only by the backend component that needs them. Keep frontend settings limited to information a user may inspect. Review the schema's visibility markers and the actual runtime path that serves frontend configuration. The public entry point behavior may differ from the main entry point, so verify the project's configured endpoints rather than assuming one global view.

For secret values, environment substitution can keep the literal out of a tracked YAML file. For example, a backend password can be resolved from `${POSTGRES_PASSWORD}` when the process starts. The deployment system must supply the variable securely. Avoid printing the resolved configuration, logging tokens, or copying rendered settings into an issue. Secret handling also includes rotation, access controls, and limiting which workloads can read a value.

### Schema validation and security review answer different questions

Schema validation checks structure and declared constraints. Security review checks whether a value should be present, who can read it, and whether its permissions are narrow enough. A configuration can be structurally correct and still expose a credential. Conversely, a secret may be correctly stored but the configuration can fail because the key name or value type is wrong.

Use a layered review. First, identify the configuration sources and precedence. Second, run schema checks against the release configuration. Third, inspect visibility and secret handling. Fourth, test connections and user-facing behavior in a protected environment. Keep those results tied to the same revision and deployment variable set. A test against a developer's local config does not certify the production release.

### Environment overrides need deliberate types

`APP_CONFIG_` overrides are parsed as JSON if possible, otherwise as strings. For example, an unquoted `false` can become a boolean. If the desired value is the literal string `false`, the docs show wrapping it as a quoted JSON string. Underscores after the prefix are converted to dots in the configuration path, so check the final path carefully. Use environment overrides for small adjustments and keep the main structure in readable files.

Environment substitution inside YAML uses `${NAME}` and can support a fallback form `${NAME:-default}`. The fallback is appropriate only when the default cannot redirect a production deployment to an unintended endpoint or weaken a control. For credentials, a missing value should normally cause deployment failure rather than silently selecting a shared default. The project schema and plugin behavior determine which missing values are rejected, so test them explicitly.

## How it works in practice

The team moves the integration credential to a backend-only key and keeps only the public service URL in frontend-visible configuration. The exact integration key names vary by plugin, so the following is a shape illustration. The project schema and generated config documentation must confirm each key before use.

```yaml
# app-config.production.yaml
integrations:
  github:
    - host: github.example.org
      token: ${GITHUB_INTEGRATION_TOKEN}

app:
  baseUrl: https://portal.example.org

backend:
  baseUrl: https://portal.example.org
```

The release pipeline injects `GITHUB_INTEGRATION_TOKEN` through its secret store. It does not write the value into the repository or print it in the job log. A reviewer checks the plugin's schema and confirms the token setting is not listed as frontend-visible. The reviewer also checks that the config sent to the browser contains public URLs only.

The validation sequence uses the actual production overlay and the same app revision that will be deployed:

```sh
yarn backstage-cli config:docs --help
yarn backstage-cli config:check --config app-config.yaml --config app-config.production.yaml
```

CLI command options can vary with the installed Backstage CLI version, so the operator confirms the command's help output in the project before adopting a pipeline invocation. A typical run reports configuration keys that do not match a known schema, have the wrong type, or omit a required value. The operator fixes the source file or declared environment input, not a generated browser bundle. Then the pipeline reruns the check from a clean checkout.

The team adds a test deployment using a token with only the required repository read permissions. It verifies the plugin can reach the source host and that an unauthorized repository remains inaccessible. It checks startup logs and browser network responses for accidental credential exposure. It does not dump all process environment values as a debugging shortcut. Once the canary succeeds, the production rollout follows the normal change approval and secret rotation procedures.

| Check | Detects | Does not establish |
|---|---|---|
| YAML parsing | Indentation and basic file syntax | That a key is recognized by a plugin |
| `config:check` | Schema, type, and required-key issues covered by known schemas | Network access, authentication success, or safe permissions |
| Config documentation | Available app-specific keys and visibility metadata | That a specific deployment value is secret-free |
| Canary connection test | Connectivity and whether the integration can perform its task | That every permission is necessary or narrowly scoped |
| Browser response review | Values actually exposed to frontend users | That backend logs or deployment records contain no secrets |

### Worked case: a passing schema check with an exposed token

A plugin integration works in a test deployment, and `config:check` passes. A security reviewer then sees the integration token in a browser-delivered configuration response. The development team argues that the value comes from a deployment secret and that validation accepted it. Those facts answer different questions. Secret injection describes where the process obtained the value. Schema validation describes whether the configuration matches constraints known to the app. Neither proves that the configured key is hidden from the frontend.

The team first identifies the exact key and the package schema that defines it. It then traces whether the key is marked for frontend visibility and inspects the actual response served to the browser. The evidence confirms that the credential was placed under a frontend-visible path. The team moves the credential to the backend integration configuration supported by the installed plugin, leaves only the public endpoint information in frontend-visible configuration, and repeats schema validation. A protected canary verifies the backend integration with a least-privilege token. A browser response review confirms the secret is absent. Logs are checked without printing process environment values. If the schema check had failed, the key name or type would need correction first. Here, the schema was satisfied, but the security boundary was wrong. The resolution combines structural validation, visibility review, and a runtime test because each catches a different class of failure.

:::predict Schema validation passes, but a token appears in browser configuration. What does the passing check establish?
It establishes only that known schema constraints passed. Trace frontend visibility and inspect the browser response to find and remove the exposure.
:::

:::warning Common pitfalls
- **Treating a generic example as the app's schema.** Generate config docs or inspect the installed plugin schema for the target app.
- **Putting a credential in a frontend-visible key.** Trace visibility metadata and inspect browser-delivered configuration.
- **Assuming environment injection makes every value private.** A value can still be forwarded to the browser by its configuration path.
- **Using `config:check` as an end-to-end test.** Follow schema validation with controlled connectivity and authorization checks.
- **Printing all environment variables while debugging.** Log variable names or presence safely, never secret contents.
- **Using a permissive fallback for a missing production secret.** Fail deployment clearly and provision the required value through the secret store.
:::

:::exam-lens Exam focus
- Explain why configuration schema depends on the installed packages.
- Choose the CLI schema check to find invalid or missing configuration keys.
- Distinguish a structural check from a live connectivity and authorization test.
- Identify frontend-visible settings as public values.
- Select environment substitution and deployment secret handling for backend credentials.
:::

## Summary

- Backstage apps and plugins define the configuration keys they support.
- `config:check` validates values against schemas available to the project.
- Generated config documentation helps identify keys and frontend visibility.
- Anything delivered to the browser must be treated as public.
- Environment substitution can keep secret literals out of tracked YAML, but deployment must inject them safely.
- Combine schema checks, visibility review, and canary tests before production rollout.
