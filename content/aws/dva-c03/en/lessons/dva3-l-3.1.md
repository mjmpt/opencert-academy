---
id: dva3-l-3.1
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-3.1, dva3-3.3]
lang: en
title: "Preparing deployment artifacts: packaging, AWS SAM and CloudFormation templates"
summary: "Build Lambda zip and container image packages, describe infrastructure with AWS SAM and CloudFormation, use parameters, outputs and intrinsic functions, and manage dependencies and configuration per environment."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/describe-stacks.html
    title: "AWS CLI describe-stacks command reference"
    checked: 2026-12-23
    expect: ["describe-stacks", "OutputValue"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-zip.html
    title: "Deploying Lambda functions as .zip file archives"
    checked: 2026-12-13
    expect: ["deployment package", "zip"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/images-create.html
    title: "Create a Lambda function using a container image"
    checked: 2026-12-13
    expect: ["container image"]
  - url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/what-is-sam.html
    title: "What is the AWS Serverless Application Model (AWS SAM)?"
    checked: 2026-12-13
    expect: ["serverless application model", "transform"]
  - url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/sam-cli-command-reference-sam-build.html
    title: "sam build"
    checked: 2026-12-13
    expect: ["sam build"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/template-anatomy.html
    title: "CloudFormation template sections"
    checked: 2026-12-13
    expect: ["parameters", "outputs"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/intrinsic-function-reference.html
    title: "Intrinsic function reference (CloudFormation)"
    checked: 2026-12-13
    expect: ["fn::getatt", "ref"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-13
    expect: ["repository"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
    title: "Content Domain 3: Testing and Deployment (DVA-C03)"
    checked: 2026-12-13
    expect: ["Build and manage container images for deployment", "Use API Gateway features and resources"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-comparison.html
    title: "Comparison of DVA-C02 and DVA-C03"
    checked: 2026-12-13
    expect: ["Amazon API Gateway stages and custom domains", "Amazon API Gateway stages and custom domains"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-tag-mutability.html
    title: "Image tag mutability (Amazon ECR)"
    checked: 2026-12-13
    expect: ["tag mutability", "Image tag mutability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft

---

:::brief Deployment fails because template references unbundled code
A team ships an order service as three Lambda functions, an API Gateway API and a DynamoDB table. Today a developer zips the code on a laptop and uploads it in the console. Last week a deployment failed in production because the laptop had a newer version of a library than the one tested, and nobody could say which code was running. The change ticket asks for a repeatable artifact: the same package built once, stored with a version, and deployed by a template to dev, test and prod with only the settings changing. This lesson covers how to prepare that artifact and the template that deploys it.
:::

## Package artifacts with AWS SAM and CloudFormation templates

### What an artifact is

An **artifact** is the output of a build that a deployment consumes: a Lambda `.zip` file, a container image in Amazon ECR, a JAR for Elastic Beanstalk, a static site bundle, plus the template that describes the infrastructure. A good artifact is **immutable** (never rebuilt for the next environment), **versioned** (a commit hash or build number in its name or tag) and **self-contained** (dependencies included, no download at run time).

### Lambda deployment packages

Lambda accepts two package types:

- **.zip file archive**: your code plus dependencies. You can upload it directly or through Amazon S3 for larger packages. Shared dependencies can go into **Lambda layers**, which are versioned zip archives mounted under `/opt` and reused across functions. Build dependencies for the Lambda runtime's operating system and architecture (`x86_64` or `arm64`): a native library compiled on a Mac does not run in Lambda.
- **Container image**: up to a much larger size than a zip package, stored in Amazon ECR, built from an AWS base image or any image that implements the Lambda Runtime API. Use it when you already build containers, need large dependencies, or want the same image tooling as the rest of the company. You cannot use layers with a container image function: add the content to the image instead.

### Amazon ECR

Amazon ECR is a managed container registry. Repositories hold images by tag and digest. Useful settings: **tag immutability** (a tag such as `1.4.2` cannot be overwritten), **image scanning** for known vulnerabilities, **lifecycle policies** to delete old untagged images, and repository policies for cross-account pulls. Deploy by digest or by an immutable tag, never by `latest`, so you know exactly what runs.

### AWS CloudFormation basics

A CloudFormation **template** (JSON or YAML) declares resources, and a **stack** is one deployed instance of it. Template sections you use as a developer:

- `Parameters`: inputs such as `Stage` or `MemorySize`, with types, allowed values and defaults.
- `Mappings`: lookup tables, for example per-Region AMI IDs.
- `Conditions`: create a resource only in prod, for example.
- `Resources`: the only required section.
- `Outputs`: values to show or export, such as the API URL. `Export` makes an output importable by other stacks with `Fn::ImportValue`.

**Intrinsic functions** connect resources: `Ref` returns a parameter value or a resource's main identifier, `Fn::GetAtt` returns an attribute (such as a table's stream ARN), `Fn::Sub` builds strings with variables, `Fn::Join`, `Fn::If` for conditions, `Fn::FindInMap` for mappings.

### AWS SAM

The **AWS Serverless Application Model** is an extension of CloudFormation for serverless apps. A template with `Transform: AWS::Serverless-2016-10-31` can use short resource types such as `AWS::Serverless::Function`, `AWS::Serverless::Api` and `AWS::Serverless::SimpleTable`, which SAM expands into full CloudFormation resources (function, role, permissions, event source mappings). The **SAM CLI** builds, tests locally and deploys:

- `sam build` resolves dependencies for each function (from `requirements.txt`, `package.json` and so on) in the right runtime, optionally inside a container that matches Lambda (`--use-container`).
- `sam package` (or `sam deploy`, which packages automatically) uploads artifacts to S3 or ECR and rewrites the template to point at them.
- `sam deploy` creates a change set and deploys the stack. `samconfig.toml` stores per-environment settings.

### Configuration per environment

The same artifact moves through environments, so anything that differs must come from outside the package: template parameters, environment variables set by the template, Parameter Store or AppConfig values, Lambda aliases (`dev`, `prod`) and API Gateway stages. A build that bakes `prod` URLs into the code is not reusable.

### Packaging options compared

| Option | Best for | Watch out for |
|---|---|---|
| Lambda .zip | Most functions, fast cold starts for small packages | Package size limits, build for the right architecture |
| Lambda layer | Shared libraries across functions | Version pinning, not for container image functions |
| Container image in ECR | Large dependencies, existing Docker tooling | Image size affects pull, use an AWS base image or the Runtime API |
| Elastic Beanstalk source bundle | Web apps on managed EC2 platforms | Platform version must match |
| ECS task with ECR image | Long-running containers | Task definition revision per release |

### Container images, configuration, and API stages

DVA-C03 explicitly includes managing container images for deployment. Build from a reviewed Dockerfile, include only runtime dependencies, and keep build tools out of the final image where a multi-stage build fits. Push the image to an Amazon ECR repository. Use a release tag that identifies the build, record the image digest for an immutable reference, and configure repository tag mutability and lifecycle rules to match the release process. A mutable tag such as `latest` can be useful for a moving development channel. A production deployment should identify the exact image that passed tests.

Keep environment values outside the artifact. AWS AppConfig can deliver application configuration, and Systems Manager Parameter Store or Secrets Manager can hold values that require protected access. API Gateway stages give a REST API stage-specific invocation URLs. Stage variables can select a matching Lambda alias or integration setting. A custom domain can map a public path to an API stage. These settings let one API definition serve dev and prod while preserving separate endpoints and configuration. Confirm each deployed stage points to the intended alias, domain mapping, and account resources before a release.

```oca-lab
{
  "id": "dva3-l-3-1-cfn-output-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "artifact.yaml",
  "title": "Show the bucket name in CloudFormation stack outputs",
  "prompt": "Update artifact.yaml so ArtifactsBucket uses Type: AWS::S3::Bucket and Outputs exposes BucketName using !Ref ArtifactsBucket.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nDescription: Build artifact bucket\nResources:\n  ArtifactsBucket:\n    Type: TODO\nOutputs:\n  BucketName:\n    Value: TODO\n",
  "hint": "Set Type: AWS::S3::Bucket and Value: !Ref ArtifactsBucket",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every TODO placeholder with the valid CloudFormation resource type or intrinsic reference."
    }
  ],
  "tests": [
    {
      "name": "Declares AWS::S3::Bucket resource",
      "mustMatch": "^ {4}Type: +(?:AWS::S3::Bucket|\"AWS::S3::Bucket\"|\\x27AWS::S3::Bucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "S3 bucket resource declared cleanly.",
      "failMsg": "Set Type: AWS::S3::Bucket under ArtifactsBucket."
    },
    {
      "name": "Returns BucketName with !Ref ArtifactsBucket",
      "mustMatch": "^ {4}Value: +!Ref +(?:ArtifactsBucket|\"ArtifactsBucket\"|\\x27ArtifactsBucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "Output resolves the created bucket name dynamically.",
      "failMsg": "Set Value: !Ref ArtifactsBucket under Outputs.BucketName."
    }
  ]
}
```

After the stack finishes deploying, open its **Outputs** tab in the CloudFormation console or run the read-only AWS CLI command below. Replace `artifact-store-dev` and the Region with your stack details.

```bash
aws cloudformation describe-stacks \
  --stack-name artifact-store-dev --region us-east-1 \
  --query 'Stacks[0].Outputs[?OutputKey==`BucketName`].OutputValue | [0]' \
  --output text
```

An example result is `artifact-store-dev-artifactsbucket-ht4tvjc7w9`. If this query returns no bucket name for an existing stack, inspect the full `Outputs` list and check that the deployed template uses the exact key `BucketName`.

## Manage parameters, outputs, and repeatable artifact paths

The team adds a SAM template to the repository:

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Transform: AWS::Serverless-2016-10-31
Parameters:
  Stage:
    Type: String
    AllowedValues: [dev, test, prod]
Globals:
  Function:
    Runtime: python3.13
    Architectures: [arm64]
    Timeout: 10
    Environment:
      Variables:
        TABLE_NAME: !Ref OrdersTable
        STAGE: !Ref Stage
Resources:
  OrdersTable:
    Type: AWS::Serverless::SimpleTable
  CreateOrderFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: src/create_order/
      Handler: app.handler
      AutoPublishAlias: live
      Policies:
        - DynamoDBCrudPolicy:
            TableName: !Ref OrdersTable
      Events:
        Create:
          Type: Api
          Properties:
            Path: /orders
            Method: post
Outputs:
  ApiUrl:
    Value: !Sub "https://${ServerlessRestApi}.execute-api.${AWS::Region}.amazonaws.com/Prod/orders"
```

The build and deploy steps, run by the pipeline rather than a laptop:

```bash
sam build --use-container          # dependencies built in a Lambda-like container
sam deploy --stack-name orders-dev \
  --parameter-overrides Stage=dev \
  --resolve-s3 --capabilities CAPABILITY_IAM --no-confirm-changeset
```

`sam build` writes the built functions under `.aws-sam/build`. `sam deploy` uploads each function's zip to an S3 bucket with a content hash in the key, rewrites `CodeUri` to that S3 location and deploys the stack. The same built output is deployed to test and prod with `Stage=test` and `Stage=prod`. `AutoPublishAlias: live` publishes a new Lambda version on each change and points the `live` alias to it, which later lessons use for traffic shifting.

For the reporting function, which needs a large data library, the team uses a container image instead:

```bash
aws ecr create-repository --repository-name orders-report \
  --image-tag-mutability IMMUTABLE --image-scanning-configuration scanOnPush=true
docker build -t orders-report:1.4.2 .
docker tag orders-report:1.4.2 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
```

In the SAM template that function uses `PackageType: Image` with an `ImageUri` pointing at the immutable tag.

:::predict What is the purpose of `sam package` (or uploading artifacts to S3) before deploying a CloudFormation stack?
It uploads local code and nested artifacts to S3 and rewrites the template to reference those S3 URIs so CloudFormation can deploy repeatably.
:::

:::warning Avoid hardcoding account IDs or local paths inside templates
- **Rebuilding the artifact for each environment.** You test one build and ship another. Build once, promote the same artifact.
- **Native dependencies built on the wrong platform.** Use `sam build --use-container` or build on the same architecture as the function (`arm64` or `x86_64`).
- **Hard-coded environment values in code.** Use parameters, environment variables from the template, or Parameter Store.
- **Deploying `latest` images.** You lose track of what runs and rollbacks become guesswork. Use immutable tags or digests.
- **Forgetting `CAPABILITY_IAM` or `CAPABILITY_NAMED_IAM`.** A template that creates IAM roles fails to deploy without the acknowledgment.
- **Layers on container image functions.** Not supported. Put the files in the image.
:::

:::exam-lens Sequence sam build, package, and deploy artifacts properly
- Choose between a zip package, a layer and a container image for a Lambda function.
- Read and write SAM and CloudFormation templates: parameters, outputs, `Ref`, `Fn::GetAtt`, `Fn::Sub`, exports.
- Know what `sam build`, `sam package` and `sam deploy` do and where artifacts are stored.
- Keep environment-specific configuration outside the artifact.
- Use ECR settings (immutable tags, scanning, lifecycle) to manage container artifacts.

Key takeaways:

- An artifact is built once, versioned, immutable and promoted through environments.
- Lambda takes zip packages (with optional layers) or container images from ECR.
- CloudFormation templates declare resources; parameters, conditions and outputs make them reusable.
- SAM shortens serverless templates, and the SAM CLI builds, packages and deploys them.
- Environment settings come from parameters, variables, Parameter Store, aliases and stages, not from the code.
- ECR immutable tags and scanning make container artifacts traceable and safer.
:::
