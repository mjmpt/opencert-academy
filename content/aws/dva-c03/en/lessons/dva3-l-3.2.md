---
id: dva3-l-3.2
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-3.2, dva3-3.1]
lang: en
title: "Testing in development environments: SAM local, Lambda versions and aliases, API Gateway stages"
summary: "Test code before production: run Lambda functions and APIs locally with the SAM CLI, use test events and mocks, separate environments with Lambda versions, aliases and API Gateway stages and stage variables."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-using-invoke.html
    title: "Introduction to testing with sam local invoke"
    checked: 2026-12-13
    expect: ["sam local invoke", "event"]
  - url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/using-sam-cli-local-start-api.html
    title: "Introduction to testing with sam local start-api"
    checked: 2026-12-13
    expect: ["sam local start-api"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-versions.html
    title: "Manage Lambda function versions"
    checked: 2026-12-13
    expect: ["$latest", "version"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
    title: "Create an alias for a Lambda function"
    checked: 2026-12-13
    expect: ["alias", "weight"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/stage-variables.html
    title: "Use stage variables for a REST API in API Gateway"
    checked: 2026-12-13
    expect: ["stage variable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug reaches staging because local tests skipped alias routing
A developer changes the discount logic in an order function. The only way to test today is to deploy to the shared dev account and click through the app, which takes ten minutes per try, and twice this month an untested change reached the function that production traffic uses because everyone deploys to `$LATEST`. The team lead opens a ticket: developers must test locally with realistic events, each environment must call its own version of the code, and the API must route dev, test and prod traffic to the matching function without separate code. This lesson shows the tools for that.
:::

## Test locally with SAM CLI, Lambda versions/aliases, and API stages

### Levels of testing for serverless code

- **Unit tests** run the handler's logic with mocked AWS calls (for example `botocore.stub.Stubber` or `moto` in Python, `aws-sdk-client-mock` in JavaScript). They are fast and run on every commit.
- **Local integration tests** run the function in a Lambda-like container with the SAM CLI, using sample events, optionally against real dev resources.
- **Cloud integration tests** call the deployed API or function in a dev or test stage, because some behavior (IAM permissions, event source mappings, VPC access, service quotas) only shows up in AWS.

The exam expects you to know which tool fits which level, and that local emulation does not test IAM policies.

### Testing locally with the SAM CLI

- `sam local invoke` runs one function once in a Docker container that mimics the Lambda runtime, with an event file (`-e event.json`) and environment variable overrides (`--env-vars env.json`).
- `sam local generate-event` creates sample events for many sources, for example `sam local generate-event s3 put` or `sam local generate-event apigateway aws-proxy`, which you then edit.
- `sam local start-api` runs a local HTTP server that routes requests to your functions as API Gateway would, so you can test with `curl` or a browser. Code changes are picked up without restarting the server for interpreted runtimes.
- `sam local start-lambda` exposes a local endpoint that the SDK or AWS CLI can call as if it were the Lambda service, which suits automated tests.
- `sam sync --watch` pushes code changes to a dev stack in the cloud within seconds, a fast way to test against real resources (for development stacks only, not production).

Local runs use the credentials of your profile when the code calls AWS, so the function can touch real resources. Point local tests at dev resources.

### Lambda versions

When you **publish a version**, Lambda takes a snapshot of the function's code and configuration and gives it a sequential number (1, 2, 3). A published version is immutable. `$LATEST` is the editable, unpublished copy. A version has its own ARN (`arn:aws:lambda:region:account:function:orders:7`), so a client that calls version 7 always gets the same code.

### Lambda aliases

An **alias** is a named pointer to a version, for example `dev`, `test` and `prod`, with its own ARN (`arn:aws:lambda:region:account:function:orders:prod`). Event sources, API Gateway integrations and other services should call an alias, never `$LATEST`. Promoting a release means updating the alias to a new version; rolling back means pointing it back. An alias can also have a **weighted routing configuration**: send, for example, 90 percent of invocations to version 7 and 10 percent to version 8. That is the basis of canary deployments (covered in the CI/CD lessons). Permissions for an alias are separate: a resource policy that allows API Gateway to call `orders:prod` does not allow it to call `orders:dev`.

### API Gateway stages and stage variables

A REST API **deployment** is a snapshot of the API configuration, and a **stage** (`dev`, `test`, `prod`) is a named reference to a deployment with its own URL, settings, logging, throttling and cache. **Stage variables** are name-value pairs attached to a stage, like environment variables for the API. A Lambda integration can use a stage variable in the function ARN, for example `arn:aws:lambda:eu-west-1:111122223333:function:orders:${stageVariables.lambdaAlias}`, so the `dev` stage calls the `dev` alias and the `prod` stage calls the `prod` alias with one API definition. API Gateway needs permission on each alias it calls.

### How the pieces map

| Environment concern | Lambda | API Gateway |
|---|---|---|
| Immutable snapshot | Published version | Deployment |
| Named pointer per environment | Alias (`dev`, `prod`) | Stage (`dev`, `prod`) |
| Per-environment settings | Environment variables per version | Stage variables, stage settings |
| Gradual traffic shift | Weighted alias | Canary release on a stage |
| Rollback | Point alias to the previous version | Point stage to the previous deployment |

### Test data and mocks

API Gateway can return **mock integrations** (a response without any backend), useful for front-end teams before the backend exists. For data, use separate tables or buckets per environment (named by the template's `Stage` parameter), seeded with synthetic records, never copies of production personal data.

## Promote immutable versions instead of pointing aliases at $LATEST

The developer tests the discount change locally:

```bash
sam build
sam local generate-event apigateway aws-proxy --method POST --path /orders \
  --body '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}' > events/create.json
sam local invoke CreateOrderFunction -e events/create.json --env-vars env.dev.json
```

`env.dev.json` points the function at the dev table:

```json
{ "CreateOrderFunction": { "TABLE_NAME": "orders-dev", "STAGE": "dev" } }
```

Then the whole API runs locally for a quick manual test:

```bash
sam local start-api --env-vars env.dev.json
curl -X POST http://127.0.0.1:3000/orders -d '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}'
```

Unit tests mock DynamoDB so they run in milliseconds in the pipeline. After merge, the pipeline deploys and publishes a version, then moves aliases:

```bash
aws lambda publish-version --function-name orders --description "discount fix"
# returns "Version": "8"
aws lambda update-alias --function-name orders --name dev --function-version 8
# after tests pass in dev and test:
aws lambda update-alias --function-name orders --name prod --function-version 8
```

On the API side, the `dev` stage has the stage variable `lambdaAlias=dev` and the `prod` stage has `lambdaAlias=prod`. The integration URI uses `${stageVariables.lambdaAlias}`, and the team grants API Gateway permission to invoke each alias:

```bash
aws lambda add-permission --function-name "orders:prod" \
  --statement-id apigw-prod --action lambda:InvokeFunction \
  --principal apigateway.amazonaws.com \
  --source-arn "arn:aws:execute-api:eu-west-1:111122223333:a1b2c3d4e5/prod/POST/orders"
```

If version 8 misbehaves in prod, `update-alias --function-version 7` rolls back in seconds without a new build.

:::predict Why should an API Gateway production stage point to a Lambda alias backed by a published version rather than `$LATEST`?
Published versions are immutable, so an alias gives predictable routing and instant rollback without risking accidental edits to `$LATEST`.
:::

:::warning Avoid editing $LATEST in place while validating a release
- **Pointing integrations at `$LATEST`.** Any deploy changes production behavior. Use aliases.
- **Expecting local tests to catch IAM problems.** Local runs use your own credentials. Test permissions in a deployed dev stage.
- **Forgetting the permission for each alias.** API Gateway gets a 500 error ("invalid permissions") when the stage variable points to an alias it may not invoke.
- **Editing a published version.** Versions are immutable. Change `$LATEST` and publish a new version.
- **Using production data in dev.** Use synthetic data and separate resources per stage.
- **Redeploying the API but not the stage.** REST API changes take effect only after you create a deployment for the stage.
:::

:::exam-lens Distinguish immutable Lambda versions from mutable aliases
- Pick the SAM CLI command for local testing of a function (`sam local invoke`) or an API (`sam local start-api`), and know how to generate events.
- Explain Lambda versions versus aliases, and use aliases for environments and rollback.
- Use API Gateway stages and stage variables to route each stage to a Lambda alias.
- Know when to use mocks (unit tests, API mock integrations) and when a deployed test environment is needed.
- Recognize weighted aliases as the way to test a new version with a share of traffic.

Key takeaways:

- Test in layers: unit tests with mocks, local runs with the SAM CLI, then deployed dev and test stages.
- `sam local invoke`, `generate-event`, `start-api` and `start-lambda` cover local testing.
- A Lambda version is an immutable snapshot; an alias is a movable, permission-scoped pointer to one or two versions.
- API Gateway stages point at deployments, and stage variables let one API call a different alias per stage.
- Promotion and rollback are alias and stage updates, not rebuilds.
:::
