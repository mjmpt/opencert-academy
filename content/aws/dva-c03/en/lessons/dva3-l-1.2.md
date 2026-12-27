---
id: dva3-l-1.2
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.2]
lang: en
title: "Configuring AWS Lambda functions"
summary: Handler, runtime, memory, timeout, environment variables, layers, versions and aliases, extensions and execution roles, with the documented limits.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-common.html
    title: "Configuring Lambda function options"
    checked: 2026-12-13
    expect: ["memory", "timeout"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-27
    expect: ["10,240", "environment variables"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-envvars.html
    title: "Using Lambda environment variables"
    checked: 2026-12-13
    expect: ["environment variables", "encryption"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-layers.html
    title: "Managing Lambda dependencies with layers"
    checked: 2026-12-13
    expect: ["layers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
    title: "Lambda function aliases"
    checked: 2026-12-13
    expect: ["alias", "weighted"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html
    title: "Defining Lambda function permissions with an execution role"
    checked: 2026-12-13
    expect: ["execution role"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lambda deployment fails due to mismatched handler and timeout
A developer deploys a new image-resize function. It works with a 3 MB test picture, then times out on a 40 MB photo, reads the wrong database in staging because the connection string is hard-coded, and fails with "access denied" when it writes the result to S3. In a code review you walk through each setting that a Lambda function has, and which of them solves each symptom.
:::

## Configure handler, runtime, memory, timeout, and environment variables

### The pieces of a function

An AWS Lambda function is your code plus its configuration. The main settings:

- **Runtime**: the language environment, for example Python, Node.js, Java, .NET, Ruby, or a custom runtime. Choose a supported, current version.
- **Handler**: the entry point Lambda calls, written as file and function, for example `app.handler` (file `app.py`, function `handler`). A wrong handler string gives an "unable to import module" or "handler not found" error.
- **Architecture**: `x86_64` or `arm64`. Arm (Graviton) is usually cheaper per unit of work if your dependencies support it.
- **Memory**: 128 MB to 10,240 MB in 1 MB steps. Lambda gives CPU power in proportion to memory, and a function with 1,769 MB has the equivalent of one vCPU. More memory alone does not guarantee more network bandwidth.
- **Timeout**: how long one invocation may run. The quotas page lists a maximum of 1,800 seconds (30 minutes) for an on-demand Lambda Event Function invocation. The default for a new function is short (3 seconds in the console), which is why long jobs fail until you raise it. Set it only as high as needed. A bound protects you from paying for a stuck call.
- **Ephemeral storage (`/tmp`)**: 512 MB by default, configurable up to 10,240 MB. It is local to one execution environment and is not shared or durable.
- **Execution role**: the IAM role that the function assumes. It gives the function its permissions to call AWS services. It also needs the permission to write logs to CloudWatch Logs, which the basic execution policy provides.
- **Resource-based policy**: controls **who may invoke** the function (for example S3 or API Gateway). Do not confuse it with the execution role, which controls **what the function may do**.

### Environment variables

Environment variables hold configuration separate from the code: a table name, a log level, a stage name. Together they are limited to 4 KB per function. Lambda encrypts them at rest with an AWS-managed key by default, and you can choose a **customer managed KMS key** for extra control. For secrets such as passwords, an environment variable is not the best place, because anyone with read access to the configuration can see it. Store secrets in AWS Secrets Manager or SSM Parameter Store and fetch them at startup (see the security lessons). Reading configuration from the environment lets the same package run in dev, test and prod.

### Deployment package: ZIP or container image

You deploy code as a **.zip archive** (50 MB zipped when uploaded directly, 250 MB unzipped including layers) or as a **container image** from Amazon ECR (up to 10 GB). Use an image for large dependencies such as machine learning libraries or when your team already builds containers. Larger zip files go through S3.

### Layers

A **layer** is a zip archive with libraries, a custom runtime or other files that you attach to functions. It is extracted to `/opt`. A function can use up to five layers. Layers keep the function package small, let many functions share one dependency, and let you update a library in one place. Each function version points to a specific layer **version**, so attaching a new layer version needs a new function configuration.

### Versions and aliases

Every function has `$LATEST`, which you can edit. **Publishing a version** takes an immutable snapshot of code and configuration with a number (1, 2, 3). An **alias** is a named pointer to a version, such as `prod` or `staging`. Event sources and callers use the alias ARN, so you promote a release by moving the alias without changing any caller. An alias can split traffic between two versions by **weights**, for example 90% to version 5 and 10% to version 6, which gives you a canary release.

### Extensions

**Lambda extensions** run alongside your function in the same environment to integrate monitoring, security or configuration tools, for example a layer that ships telemetry or caches secrets. They start in the init phase and can run during and after the invocation.

### Triggers and destinations

A **trigger** is what invokes the function: API Gateway, S3, SQS, EventBridge, a stream and many others. **Destinations** send the result of an asynchronous invocation, success or failure, to another service (covered in the error handling lesson).

**A layer built for the wrong runtime or architecture.** A native library compiled for x86_64 fails on arm64.

```oca-lab
{
  "id": "dva3-l-1-2-lambda-sam-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "template.yaml",
  "title": "Configure an AWS Lambda function in AWS SAM",
  "prompt": "Update template.yaml so OrderFunction sets Handler: app.lambda_handler, MemorySize: 512, and Timeout: 30.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nTransform: AWS::Serverless-2016-10-31\nResources:\n  OrderFunction:\n    Type: AWS::Serverless::Function\n    Properties:\n      CodeUri: src/\n      Runtime: python3.12\n      Handler: TODO\n      MemorySize: TODO\n      Timeout: TODO\n",
  "hint": "Replace the three TODO placeholders with: Handler: app.lambda_handler, MemorySize: 512, Timeout: 30",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every TODO placeholder with the required SAM property value."
    }
  ],
  "tests": [
    {
      "name": "Sets Handler to app.lambda_handler",
      "mustMatch": "^ {6}Handler: +(?:app\\.lambda_handler|\"app\\.lambda_handler\"|\\x27app\\.lambda_handler\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "Handler matches the Python module and entry function.",
      "failMsg": "Set Handler: app.lambda_handler."
    },
    {
      "name": "Allocates 512 MB memory",
      "mustMatch": "^ {6}MemorySize: +512(?: +#.*)? *\\r?$",
      "okMsg": "MemorySize set to 512 MB for balanced CPU and cost.",
      "failMsg": "Set MemorySize: 512."
    },
    {
      "name": "Sets Timeout to 30 seconds",
      "mustMatch": "^ {6}Timeout: +30(?: +#.*)? *\\r?$",
      "okMsg": "Timeout configured to 30 seconds.",
      "failMsg": "Set Timeout: 30."
    }
  ]
}
```

## Initialize reusable SDK clients outside the handler function

Fix the three symptoms from the scenario.

1. **Timeout and memory.** Large photos need CPU and time. Raise memory (which also raises CPU) and timeout, then measure. Setting 2,048 MB and a 60-second timeout is a typical first try.
2. **Configuration per environment.** Replace the hard-coded database name with an environment variable.
3. **Permission.** Add to the **execution role** a statement that allows `s3:PutObject` on the output bucket prefix.

With the AWS CLI v2:

```bash
aws lambda update-function-configuration \
  --function-name image-resize \
  --memory-size 2048 --timeout 60 \
  --environment 'Variables={TABLE_NAME=thumbs-staging,LOG_LEVEL=INFO}'

aws lambda publish-version --function-name image-resize --description "resize v6"

aws lambda create-alias --function-name image-resize \
  --name prod --function-version 5

# send 10 percent of prod traffic to version 6
aws lambda update-alias --function-name image-resize --name prod \
  --function-version 5 \
  --routing-config 'AdditionalVersionWeights={"6"=0.1}'
```

The policy added to the role:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::photo-uploads/*"
  },{
    "Effect": "Allow",
    "Action": ["s3:PutObject"],
    "Resource": "arn:aws:s3:::photo-thumbs/*"
  }]
}
```

In code, read the environment once, outside the handler, so a warm environment reuses it:

```python
import os, boto3

TABLE = os.environ["TABLE_NAME"]           # read once per environment
dynamodb = boto3.resource("dynamodb")      # clients created outside the handler
table = dynamodb.Table(TABLE)

def handler(event, context):
    # per-invocation work only
    return {"remaining_ms": context.get_remaining_time_in_millis()}
```

The `context` object exposes the function name, version, request id and `get_remaining_time_in_millis()`, which is useful to stop long loops before the timeout hits. After promoting version 6 to 100% of the alias, rolling back is a one-line alias update, and the callers never changed.

### Settings at a glance

| Setting | Limit or default to remember | Effect |
|---|---|---|
| Memory | 128 to 10,240 MB | CPU scales with memory |
| Timeout | Up to 1,800 seconds | On-demand invocation |
| Environment variables | 4 KB in total | Configuration, not a secret store |
| Layers | Up to 5 per function | Shared dependencies in `/opt` |
| `/tmp` | 512 to 10,240 MB | Not durable, not shared |
| Zip package | 50 MB zipped, 250 MB unzipped | Use S3 for larger ZIP uploads. The unzipped limit still applies. |
| Container image | Up to 10 GB | Pushed to ECR |

:::predict In AWS Lambda, what resource also scales proportionally when you increase configured memory?
Allocated CPU power scales proportionally with configured memory, which can shorten execution duration for compute-heavy functions.
:::

:::warning Avoid storing durable state in the temporary /tmp filesystem
- **Confusing the execution role and the resource policy.** "Access denied" calling S3 from the function is an execution role problem. "Access denied" when S3 or API Gateway invokes the function is a resource policy problem.
- **Putting secrets in plain environment variables.** They are readable by anyone with configuration access. Use a secret store.
- **Setting only the timeout.** A CPU-bound function stays slow at low memory. Raise memory to speed it up, and cost may even drop because it runs shorter.
- **Pointing triggers at `$LATEST`.** It changes under you. Use a published version or an alias.
- **Creating SDK clients inside the handler.** You pay the setup on every call. Create them in global scope.
- **Treating `/tmp` as storage.** It disappears with the environment. Use S3, EFS or DynamoDB for durable data.
:::

:::exam-lens Connect memory sizing to CPU allocation and runtime limits
- Choose which setting fixes a symptom: memory for CPU-bound slowness, timeout for long jobs, handler for import errors, execution role for outbound permission.
- Use environment variables for configuration and know their size limit and KMS option, and use a secret store for credentials.
- Use versions and aliases (with weighted routing) for releases and rollback.
- Package choices: zip, layers, container image, and the limits that decide between them.
- Understand that each Lambda setting's limits come from the quotas page, and that CPU scales with memory.

Key takeaways:

- A function is code plus runtime, handler, architecture, memory, timeout, role, storage and environment variables.
- Memory drives CPU. Timeout is bounded. Environment variables total 4 KB and can use a customer managed KMS key.
- Layers share dependencies, up to five per function, mounted at `/opt`.
- Versions are immutable. Aliases point to versions and can split traffic by weight.
- The execution role defines what the function can do, the resource-based policy defines who can invoke it.
:::
