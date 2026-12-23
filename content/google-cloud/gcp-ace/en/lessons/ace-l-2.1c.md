---
id: ace-l-2.1c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: en
title: "Cloud Run and Cloud Run functions for serverless workloads"
summary: "Deploy containers and functions to Cloud Run, set scaling, ingress and authentication, and decide between serverless and VM or GKE hosting."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/deploying
    title: "Deploying to Cloud Run (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud run deploy"]
  - url: https://cloud.google.com/run/docs/configuring/min-instances
    title: "Set minimum instances for services (Google Cloud)"
    checked: 2026-11-23
    expect: ["minimum"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud run functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A marketing team needs a small API that receives form submissions, stores them and sends a confirmation email. Traffic is near zero overnight and spikes after campaigns. They have no appetite for patching servers. A separate requirement: when a file lands in a bucket, a short piece of code must resize it. You decide how to host each piece and deploy them.
:::

## Cloud Run services and functions architecture

### Cloud Run

**Cloud Run** runs stateless containers and scales them from zero to many instances based on incoming requests, then back to zero when idle. You supply a container image (or source code that Google builds into one) and Cloud Run provides the HTTPS endpoint, certificates, autoscaling and revision management. You pay for the resources used while handling requests or, if you choose instance-based billing, while instances are running.

Important properties:

- **Services** respond to HTTP requests and get a stable URL. **Jobs** run to completion without serving requests, which suits batch tasks. **Worker pools** exist for pull-style background processing.
- A **revision** is an immutable snapshot of code and configuration. Each deploy creates a new revision. Traffic can be split between revisions for canary releases or rolled back instantly.
- **Concurrency** sets how many requests one instance handles at once. The default is 80 requests per instance, and you can set it lower for CPU-heavy code.
- **Minimum instances** keeps a number of instances warm to avoid cold starts, at a cost. **Maximum instances** caps scaling to protect downstream systems and spending.
- **Ingress** controls who can reach the service (all, internal, or internal plus load balancer). **Authentication** is required by default, and you grant `roles/run.invoker` to callers. A public API allows unauthenticated access, which means granting that role to `allUsers`.

### Cloud Run functions

**Cloud Run functions** (formerly Cloud Functions 2nd gen) lets you deploy a single function in a supported language and have it run in response to an HTTP request or an event, such as a Cloud Storage object finalize or a Pub/Sub message. It uses Cloud Run and Eventarc underneath, so the same revision, scaling and IAM ideas apply. Choose functions for small, single-purpose glue code and Cloud Run services for full applications and custom containers.

### Choosing a platform

| Need | Choose |
|---|---|
| Event glue code, a few lines | Cloud Run functions |
| Stateless container with HTTP | Cloud Run service |
| Batch task that ends | Cloud Run job |
| Full Kubernetes control, many services, sidecars | GKE |
| Long-lived state, custom OS, licensed software | Compute Engine |

Serverless platforms have limits: request timeouts, no persistent local disk, and a container that must listen on the port in `PORT`. Anything that violates these needs a VM or GKE.

## Deploy serverless containers and triggers

Deploy the form API from source. Cloud Run builds the container for you:

```bash
gcloud run deploy form-api \
  --source=. \
  --region=europe-west4 \
  --no-allow-unauthenticated \
  --min-instances=0 --max-instances=20 \
  --concurrency=80 \
  --set-env-vars=BUCKET=ecom-forms-dev \
  --service-account=form-api-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

Because the service denies unauthenticated calls, give the website's service account permission to invoke it:

```bash
gcloud run services add-iam-policy-binding form-api --region=europe-west4 \
  --member="serviceAccount:web-frontend-sa@ecom-web-dev-4822.iam.gserviceaccount.com" \
  --role="roles/run.invoker"
```

To release a new version gradually, deploy with no traffic, then split:

```bash
gcloud run deploy form-api --source=. --region=europe-west4 --no-traffic --tag=canary
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=LATEST=10
```

If the canary misbehaves, send all traffic back to the previous revision:

```bash
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00007-abc=100
```

Deploy the resize function, triggered when a file finalizes in a bucket:

```bash
gcloud functions deploy resize-image \
  --gen2 --runtime=python312 --region=europe-west4 \
  --source=. --entry-point=resize \
  --trigger-event-filters="type=google.cloud.storage.object.v1.finalized" \
  --trigger-event-filters="bucket=ecom-uploads-dev" \
  --service-account=resize-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

The service account needs permission to read from the bucket and write results. For a batch task that runs once a night, use a Cloud Run job and trigger it with Cloud Scheduler:

```bash
gcloud run jobs create nightly-report --image=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/report:1.0 --region=europe-west4
gcloud scheduler jobs create http nightly-report-trigger --schedule="0 2 * * *" --location=europe-west4 \
  --uri="https://run.googleapis.com/v2/projects/ecom-web-dev-4822/locations/europe-west4/jobs/nightly-report:run" \
  --http-method=POST --oauth-service-account-email=scheduler-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

In Terraform, a service is a `google_cloud_run_v2_service` resource with a `template` block that holds the image, scaling and service account.

### Cold starts

A scale-to-zero service has a delay on the first request after idle time, when an instance must start. Set `--min-instances=1` for user-facing latency-sensitive services, accept the extra cost, and keep container start-up work small.

### Secrets, networking and triggers

Do not put passwords in environment variables in source control. Cloud Run can mount values from **Secret Manager** as environment variables or files, and the service account needs `roles/secretmanager.secretAccessor` on those secrets only:

```bash
gcloud run services update form-api --region=europe-west4 \
  --set-secrets=SMTP_PASSWORD=smtp-password:latest
```

By default a Cloud Run service reaches the internet but not your VPC. To call a private database or an internal service, attach **Direct VPC egress** or a **Serverless VPC Access connector** and choose which traffic goes through the VPC (private ranges only, or all). Ingress is a separate setting: `internal` allows only callers inside the project's VPC and some Google services, and `internal-and-cloud-load-balancing` is the setting to use behind an external load balancer.

For event-driven designs there are three common triggers. **Eventarc** routes events from Google services (a Cloud Storage object finalize, an audit log entry) to a function or service. **Pub/Sub push subscriptions** deliver messages to an HTTPS endpoint, which Cloud Run can receive with an OIDC token that proves the sender. **Cloud Scheduler** calls a URL or starts a job on a cron schedule. Whichever you use, the calling identity needs the invoker role on the target, which is the most common cause of a 403 in a new setup.

Finally, remember that serverless does not remove the need to design for failure. Events can be delivered more than once, so handlers should be **idempotent**: processing the same file twice should give the same result, not two charges or two emails. Return a non-success status for failures you want retried, and a success status for messages you want to drop.

## Operational gotchas to watch for

- **Allowing unauthenticated access by default.** Start private and add `allUsers` only for intentionally public services.
- **Writing to local disk and expecting it to persist.** Instances are ephemeral. Store data in Cloud Storage or a database.
- **No maximum instances.** A traffic burst can overwhelm a database that has a connection limit. Cap instances.
- **Using functions for large applications.** Move them to a Cloud Run service when they grow.
- **Using the default service account.** Give each service its own account with narrow roles.
- **Forgetting that a container must listen on `PORT`.** Cloud Run injects the port number, usually 8080.

:::warning Cloud Run instances are stateless and ephemeral
Any file written to a Cloud Run container's local filesystem vanishes when the instance scales to zero or restarts. Persist uploaded files in **Cloud Storage**, structured state in **Cloud SQL** or **Firestore**, and session tokens in managed cache services.
:::

:::predict An internal webhook receiver spikes from zero requests at night to 400 concurrent requests during business hours. How can you cut cold-start latency on Cloud Run without running idle VMs 24 hours a day?
Set `min-instances` to `1` during peak paths (or keep `0` for non-urgent async handlers) and configure **concurrency** so a single warm container handles multiple simultaneous HTTP requests efficiently.
:::

Remember the modern naming captured in the exam guide: event-driven serverless functions are branded **Cloud Run functions** (formerly Cloud Functions). Both Cloud Run services and Cloud Run functions scale automatically, integrate natively with Eventarc and Pub/Sub, and accept IAM invoker bindings to protect private endpoints.

:::exam-lens What the exam tests
- Choose between Cloud Run, Cloud Run functions, GKE and Compute Engine from workload traits.
- Deploy a service from an image or source, set scaling and make it public or private.
- Roll out and roll back with revisions and traffic splitting.
- Pick Cloud Run jobs for work that ends, and Scheduler or Eventarc triggers for starts.
- Grant `roles/run.invoker` to the correct caller.
:::
