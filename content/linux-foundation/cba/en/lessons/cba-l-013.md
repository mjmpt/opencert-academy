---
id: cba-l-013
exam: cba
objective_ids:
- cba-2.2
lang: en
title: Layer Backstage configuration for each environment
summary: Use configuration files and environment settings to make deployment differences visible and reviewable.
origin: ai-draft
sources:
- url: https://backstage.io/docs/conf/
  title: Static Configuration in Backstage
  checked: '2026-12-13'
  expect:
  - app-config.yaml
  - BACKSTAGE_ENV
- url: https://backstage.io/docs/golden-path/deployment/config-first/
  title: Config-first development
  checked: '2026-12-13'
  expect:
  - app-config.production.yaml
  - configuration files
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
A regional software company runs one Backstage image in staging and production. A release changed the backend URL in the shared file, and the staging login callback now points at production. The platform team needs environment-specific values while keeping the same reviewed application artifact.
:::

## What you need to know

### Configuration describes runtime behavior

Backstage reads configuration to set values used by the app and its plugins. The configuration is YAML, commonly held in `app-config.yaml`. It can include app URLs, backend settings, authentication providers, catalog locations, integrations, and other package-specific keys. The installed packages determine which keys the particular app understands. A configuration that looks plausible is not necessarily valid for every Backstage app.

Configuration should express differences in endpoints, credentials, enabled features, and similar runtime choices. Code should express new behavior. This boundary helps a team build an application image once and deploy it in several places. It also makes review clearer. A change to a database host can be reviewed as deployment data, while a changed plugin implementation is a code change with its own tests.

### Files are merged in a defined order

The standard base file is `app-config.yaml`. A local developer override can live in `app-config.local.yaml`, which generated projects commonly ignore in version control. Deployment files can use names such as `app-config.production.yaml`. Files can also be selected with repeated `--config` arguments. If config flags are supplied, explicitly include the base file when the app needs it. Supplying a custom list replaces the default file selection.

With no config flags, Backstage loads the base file and optional local override. Later and higher-priority sources replace earlier values. Objects merge recursively. Primitive values and arrays are replaced as a whole. A `null` value marks a setting absent rather than falling back to an earlier value. This matters when an operator expects a short environment overlay to preserve an array from the base file. An array in the later file replaces the earlier array.

For `BACKSTAGE_ENV`, a single environment name or a comma-separated sequence can select environment files. The base configuration loads first, followed by each named non-local file in order. Local files then load after the non-local files, including local files for the named environments. That gives a developer a way to override a selected environment on their machine. Production automation should make the selected environment explicit and should not rely on an accidental local file.

### Environment variables fill values at deployment

Configuration supports substitution such as `${POSTGRES_HOST}`. The process must have the variable when configuration is resolved. A missing variable can make the resolved value undefined, which usually produces a startup error or an invalid setting. The syntax `${HOST:-localhost:3000}` supplies a fallback when a variable is unset or empty. Use defaults only where that fallback is safe in the target environment.

`APP_CONFIG_` variables can override individual configuration keys. The portion after the prefix becomes the key path, with underscores converted to dots. For example, `APP_CONFIG_app_baseUrl` targets `app.baseUrl`. The value is parsed as JSON when possible, and otherwise treated as a string. That means boolean or numeric settings should be deliberately represented and tested. An unquoted value intended as the string `false` can be interpreted as a boolean. Backstage recommends using these overrides sparingly, for limited deployment adjustments rather than as an opaque replacement for configuration files.

### Configuration choices are not identity controls

A URL or credential setting tells a plugin where and how to connect. It does not by itself grant access. The service identity, network path, remote policy, and plugin behavior still determine whether the connection succeeds. Treat configuration review as one part of deployment review. A successful configuration parse does not prove that a database, identity provider, or catalog source is reachable or authorized.

## How it works in practice

The platform team keeps shared settings in the base file and puts production URLs and database connection values in a deployment overlay. Secrets are injected through the deployment environment, not committed as literal values. The exact keys must match the installed Backstage packages and deployment layout.

```yaml
# app-config.yaml
app:
  title: Engineering Portal
  baseUrl: http://localhost:3000

backend:
  baseUrl: http://localhost:7007
```

```yaml
# app-config.production.yaml
app:
  baseUrl: https://portal.example.org

backend:
  baseUrl: https://portal.example.org
  database:
    client: pg
    connection:
      host: ${POSTGRES_HOST}
      port: ${POSTGRES_PORT}
      user: ${POSTGRES_USER}
      password: ${POSTGRES_PASSWORD}
```

The deployment command names both files so the intended merge is visible:

```sh
node packages/backend --config app-config.yaml --config app-config.production.yaml
```

The operator first confirms the exact image digest and deployment revision. The release manifest supplies the four database variables through the platform's secret and configuration mechanisms. The change record identifies which names are secret references and which are ordinary settings. No secret values are printed into the deployment log. The operator then starts a canary instance and checks that the resolved public URLs, database connection, login flow, and backend health match the production design.

If the team instead selects `BACKSTAGE_ENV=staging,production`, it must understand that both named configurations participate in the load order. This is not a request to choose one of the two names. Each later configuration can replace values from earlier ones. For a simple deployment, selecting one environment file is easier to inspect. If several overlays are intentional, document their order and test the final resolved result.

Before promoting, run the configuration check for the project and inspect startup output. Also review the generated config documentation for the exact app, since installed plugins determine available keys. A staging smoke test checks behavior that static validation cannot: the chosen endpoint responds, credentials work, and the browser receives the intended frontend base URL. Store a sanitized record of the config filenames, revision, and environment variable names with the release evidence. Avoid attaching rendered configuration if it contains secrets.

| Configuration method | Best fit | Review point |
|---|---|---|
| Base `app-config.yaml` | Shared defaults and common behavior | Are values safe in every environment? |
| Environment-specific file | Stable differences such as production URLs | Is the selected file explicit in deployment? |
| Local override file | Individual developer settings | Is it excluded from source control when it holds local secrets? |
| `${VAR}` substitution | Deployment-provided values, including credentials | Does the deployment provide the variable at startup? |
| `APP_CONFIG_` override | A small targeted deployment override | Is parsing and key conversion understood? |

### Worked case: staging points at the production callback

A release candidate uses one reviewed application artifact in staging and production. After a configuration change, staging login returns to a production URL. The platform team compares the base file, the selected staging overlay, deployment arguments, and the resolved public URL visible in the browser. One engineer suspects that the staging file failed to load. Another suspects that a later source replaced the intended value. A third points to a stale frontend build. The evidence shows the deployment explicitly loads the base and staging files, but also sets an `APP_CONFIG_app_baseUrl` override with the production value. Because that override targets the same key, changing the YAML alone cannot fix the resolved setting.

The team removes the conflicting deployment override, records the expected source of the value, and restarts a canary with the same artifact. It verifies the browser-facing callback and backend URL in the canary before promotion. It also checks that no production overlay is included in the staging command. The explanation is supported by the resolved value and the deployment environment, not by guessing from filenames. If the overlay were absent, the loaded file list would expose that. If the browser retained an old value after correction, then artifact or cache behavior would deserve investigation. The practical lesson is to trace one setting through every selected source and verify the final behavior at the point where users encounter it.

:::predict The staging overlay contains the correct URL, but the browser gets the production URL. Which source should be traced next?
Inspect deployment overrides such as APP_CONFIG_app_baseUrl and verify the resolved value. Later configuration sources can override the file value.
:::

```oca-lab
{
  "id": "cba-l-013-config-trace",
  "type": "branch",
  "title": "Trace an environment URL to its source",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Staging resolves a production URL. Which source should you inspect first? Evidence: The staging files contain the staging URL, while deployment environment includes APP_CONFIG_app_baseUrl with the production URL.",
      "choices": [
        {
          "label": "Edit the YAML overlay again without checking the environment override.",
          "outcome": "The effective value still points at production.",
          "verdict": "avoid",
          "explain": "The deployment override still takes priority over the file."
        },
        {
          "label": "Remove or correct the conflicting deployment override, then verify the resolved URL in a canary.",
          "outcome": "The canary now reports the staging URL.",
          "verdict": "best",
          "explain": "The environment override targets the same key and takes precedence in the resolved configuration. Verify behavior after fixing the source.",
          "next": "verify"
        }
      ]
    },
    "verify": {
      "prompt": "The next deployment restores the production URL. The deployment template still sets the old value. What should change?",
      "choices": [
        {
          "label": "Fix the staging template and check the URL after a fresh deployment.",
          "outcome": "A replacement instance gets the intended URL.",
          "explain": "Correcting the persistent source prevents the override from being recreated.",
          "verdict": "best"
        },
        {
          "label": "Remove the variable from the current instance only.",
          "outcome": "The next replacement restores the incorrect URL.",
          "explain": "An instance edit leaves the deployment template unchanged.",
          "verdict": "avoid"
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming the last file replaces the whole document.** Objects merge, but arrays and primitive values replace their earlier values. Inspect the specific key type.
- **Passing one config flag and assuming the base file still loads.** Include the base file explicitly when using a custom config list.
- **Using multiple `BACKSTAGE_ENV` values as alternatives.** They stack in order, so later settings can override earlier ones.
- **Leaving a required variable unset.** Confirm names and injection at deployment time, then validate startup in a canary.
- **Moving every setting into environment variables.** Keep normal configuration legible in files and reserve overrides for small targeted changes.
- **Treating a valid YAML parse as a successful deployment.** Validate schema, then test connectivity, identity, and user-facing behavior.
:::

:::exam-lens Exam focus
- Identify the default configuration files and the role of local overrides.
- Predict which file or variable takes precedence for a setting.
- Distinguish object merging from whole-array replacement.
- Select file overlays or environment substitution for a deployment difference.
- Recognize that parsed configuration does not establish connectivity or authorization.
:::

## Summary

- Backstage configuration is YAML interpreted by the installed app and plugins.
- The base file provides shared values, with overlays supplying environment-specific changes.
- Config flags select the files explicitly, and a custom list should include the base file when needed.
- Objects merge deeply, while arrays and primitive values are replaced by higher-priority values.
- `${VAR}` and `APP_CONFIG_` support deployment values, but should be used deliberately.
- Validate the resolved setup and test runtime behavior before promotion.
