---
id: oci-l-4.2
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-4.2]
lang: en
title: "OCI dynamic groups, matching rules and instance or resource principals"
summary: "How dynamic groups authenticate Compute instances and OCI services without stored API keys using All or Any matching rules, instance principals, and resource principals."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Identity/Tasks/managingdynamicgroups.htm
    title: "Managing Dynamic Groups (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Dynamic Groups"]
  - url: https://docs.oracle.com/iaas/Content/Identity/Tasks/callingservicesfrominstances.htm
    title: "Calling Services from an Instance (Oracle)"
    checked: 2026-12-30
    expect: ["Calling Services from an Instance"]
  - url: https://docs.oracle.com/iaas/Content/Identity/Concepts/policies.htm
    title: "How Policies Work (Oracle)"
    checked: 2026-12-30
    expect: ["How Policies Work"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Static Key Removal Ticket
A security scan found an OCI API private key and user config file baked into an application Compute image so nightly batch workers can upload reports to Object Storage. Because the image is cloned across autoscaled instances, rotating or revoking that user key breaks production jobs, and keeping static credentials on disk violates security policy. You must migrate the batch workers to **instance principals** backed by a **dynamic group** and remove all local API keys.
:::

## Dynamic groups and passwordless OCI principals

A **dynamic group** is a special IAM group whose members are OCI cloud resources rather than human users. Membership is computed dynamically by evaluating a **matching rule** against resource attributes such as compartment OCID, instance OCID, resource type, or defined tags.

Instead of saving an IAM user's RSA private key inside `~/.oci/config`, a Compute instance or serverless workload uses an X.509 certificate and short-lived session token issued automatically by OCI:

- **Instance principal**: Authenticates a Compute instance calling OCI APIs using the instance's identity certificate obtained from the instance metadata service (`http://169.254.169.254/opc/v2/`).
- **Resource principal**: Authenticates non-Compute OCI services (such as OCI Functions, Autonomous Database, Data Science, or DevOps pipelines) calling other OCI APIs without user credentials.

Dynamic groups reside inside an **identity domain**. Creating a dynamic group alone grants zero permissions. Just like a standard group of human users, a dynamic group receives permissions only when you write an IAM policy referencing `dynamic-group <name>` (or `dynamic-group '<DomainName>'/'<name>'` for a non-default identity domain).

## Writing matching rules: All vs Any, instance vs resource attributes

When you create a dynamic group, you choose a match mode and write one or more matching rules:

- **`Any`**: A resource joins the dynamic group if it matches **at least one** rule in the block.
- **`All`**: A resource joins the dynamic group only if it satisfies **every** rule in the block.

Choosing between `All` and `Any` is a frequent cause of over-privileged instances. If you want only production instances tagged `App=Batch` inside compartment `AppProd`, using `Any` admits **every** instance in `AppProd` plus every instance across the tenancy carrying `App=Batch`. Combining both conditions with `All` restricts membership strictly to the intersection.

| Matching rule pattern | What it matches | Typical principal type |
|---|---|---|
| `instance.id = 'ocid1.instance.oc1.iad.aaaa...'` | One specific Compute instance | Instance principal |
| `instance.compartment.id = 'ocid1.compartment.oc1..aaaa...'` | Every Compute instance inside the named compartment | Instance principal |
| `All {instance.compartment.id = 'ocid1.compartment...', tag.Operations.Role.value = 'batch'}` | Instances in that compartment that also carry the defined tag | Instance principal |
| `All {resource.type = 'fnfunc', resource.compartment.id = 'ocid1.compartment...'}` | All OCI Functions deployed in the named compartment | Resource principal |
| `resource.type = 'autonomousdatabase'` | Autonomous Database resources across the tenancy (usually narrowed with compartment or tag) | Resource principal |

Notice the attribute prefixes. Compute-specific rules use `instance.id` and `instance.compartment.id`, whereas OCI Functions, Vaults, API Gateways, and other PaaS services use `resource.type` and `resource.compartment.id`.

:::predict Predict before checking: you create a dynamic group `batch-dg` with `All {instance.compartment.id = '<AppProd_OCID>'}` and confirm a worker VM is running inside `AppProd`. You run `oci os object put --auth instance_principal ...` from the VM and receive HTTP 404 or `NotAuthorizedOrNotFound`. What is missing?
An IAM policy granting `batch-dg` permission on Object Storage in the target compartment. A dynamic group only defines identity membership; without an `Allow dynamic-group batch-dg to ...` policy statement, the instance principal has implicit deny on all OCI APIs.
:::

## How instance principals authenticate from a Compute VM

When an application running on a Compute instance invokes the OCI CLI with `--auth instance_principal` or initializes an SDK `InstancePrincipalsSecurityTokenSigner`, the authentication flow runs entirely over the local link-local metadata endpoint:

1. The CLI or SDK requests the instance's leaf certificate, intermediate certificate, and private key from `http://169.254.169.254/opc/v2/identity/`.
2. Using the private key, the client calls the OCI Auth Service to exchange the instance X.509 certificate for a short-lived security token scoped to the dynamic groups whose matching rules include that instance.
3. The client signs API requests (such as `PutObject`) with the ephemeral token, and OCI IAM evaluates all `Allow dynamic-group` policies attached to the target compartment or tenancy.

Because OCI requires the instance metadata header `Authorization: Bearer Oracle` on v2 metadata requests, unauthenticated requests without that header are rejected locally, and credentials never touch the instance's boot volume. Unlike static user API keys, which stay valid until an administrator deletes them, instance principal certificates and security tokens rotate automatically in the background without restarting the Compute instance or updating application config files.

## Resource principals for Functions, Autonomous Database, and DevOps

Compute instances are not the only workloads that call OCI APIs. Serverless functions, Autonomous Databases, Data Science notebooks, and OCI DevOps build pipelines do not expose a Compute instance metadata endpoint to user code, so they authenticate as **resource principals** instead.

1. **Dynamic group matching**: Write the matching rule using `resource.type` and `resource.compartment.id` (for example, `All {resource.type = 'fnfunc', resource.compartment.id = '<FunctionsCompartment_OCID>'}`).
2. **IAM policy grant**: Grant `dynamic-group <name>` the exact permissions needed on target resources, such as `Allow dynamic-group fn-processors-dg to read objects in compartment InboundUploads`.
3. **SDK signer selection**: Inside Python, Java, or Go function code, call the resource principals signer (`oci.auth.signers.get_resource_principals_signer()` in Python) rather than the instance principals signer.

| Principal feature | Instance principal | Resource principal |
|---|---|---|
| Workload platform | OCI Compute VMs and bare-metal hosts | OCI Functions, Autonomous Database, Vaults, DevOps, Data Science |
| Dynamic group attribute | `instance.id`, `instance.compartment.id` | `resource.type`, `resource.id`, `resource.compartment.id` |
| Credential delivery | Local v2 IMDS (`169.254.169.254/opc/v2/`) | Managed service environment variables and runtime token endpoint |
| OCI CLI flag | `--auth instance_principal` | `--auth resource_principal` |

When troubleshooting a dynamic group inside a **custom identity domain**, remember that dynamic groups are scoped to the identity domain where you create them. If you create `app-workers-dg` inside a custom domain named `WorkloadsDomain`, every IAM policy referencing it must use the domain prefix: `Allow dynamic-group 'WorkloadsDomain'/'app-workers-dg' to ...`.

## Interactive lab: inspect dynamic groups and instance principal auth

Walk through the guided OCI CLI workflow below on `app-worker-01` to inspect the instance's compartment OCID from metadata, verify the `app-workers-dg` matching rule, check the Object Storage policy, and execute an upload using `--auth instance_principal`.

```oca-lab
{
  "id": "oci-l-4-2-dynamic-group-cli",
  "type": "terminal",
  "guidedCLI": true,
  "title": "Verify Dynamic Group and Instance Principal Access",
  "prompt": "Guided OCI CLI simulation on app-worker-01. Run each step in order to verify the instance compartment, dynamic group rule, IAM policy, and instance principal upload.",
  "hostTitle": "opc@app-worker-01:~",
  "envBadge": "OCI CLI simulation",
  "welcome": "Connected to app-worker-01 (simulated OCI Compute instance).\nVerify metadata, dynamic group membership, IAM policy, and instance_principal upload.",
  "placeholder": "Enter the OCI CLI or curl command for the active step",
  "inputLabel": "Simulated OCI worker terminal",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "tasks": [
    {
      "id": "step1",
      "prompt": "Query the OCI v2 instance metadata endpoint for this VM's compartmentId.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "curl -s -H \"Authorization: Bearer Oracle\" http://169.254.169.254/opc/v2/instance/compartmentId",
      "accept": [
        "^curl\\s+.*169\\.254\\.169\\.254/opc/v2/instance/compartmentId$"
      ],
      "output": "ocid1.compartment.oc1..aaaaaaaaprodappworkers"
    },
    {
      "id": "step2",
      "prompt": "List dynamic groups in the tenancy root to inspect the matching rule for app-workers-dg.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci iam dynamic-group list --compartment-id ocid1.tenancy.oc1..aaaaaaaatenancyroot",
      "accept": [
        "^oci\\s+iam\\s+dynamic-group\\s+list\\s+--compartment-id\\s+ocid1\\.tenancy\\.oc1\\.\\.aaaaaaaatenancyroot$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"compartment-id\": \"ocid1.tenancy.oc1..aaaaaaaatenancyroot\",\n      \"id\": \"ocid1.dynamicgroup.oc1..aaaaaaaworkersdg\",\n      \"lifecycle-state\": \"ACTIVE\",\n      \"matching-rule\": \"Any {instance.compartment.id = 'ocid1.compartment.oc1..aaaaaaaaprodappworkers'}\",\n      \"name\": \"app-workers-dg\"\n    }\n  ]\n}"
    },
    {
      "id": "step3",
      "prompt": "List IAM policies in the AppStorage compartment to verify the Allow statement for app-workers-dg.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci iam policy list --compartment-id ocid1.compartment.oc1..aaaaaaaastorage",
      "accept": [
        "^oci\\s+iam\\s+policy\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.aaaaaaaastorage$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"id\": \"ocid1.policy.oc1..aaaaaaastoragepol\",\n      \"lifecycle-state\": \"ACTIVE\",\n      \"name\": \"AppWorkers-Object-Write\",\n      \"statements\": [\n        \"Allow dynamic-group app-workers-dg to manage objects in compartment AppStorage where target.bucket.name='exports-prod'\"\n      ]\n    }\n  ]\n}"
    },
    {
      "id": "step4",
      "prompt": "Upload /var/log/nightly.json to bucket exports-prod using instance principal authentication.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci os object put --auth instance_principal -bn exports-prod --file /var/log/nightly.json --name nightly.json",
      "accept": [
        "^oci\\s+os\\s+object\\s+put\\s+--auth\\s+instance_principal\\s+-bn\\s+exports-prod\\s+--file\\s+/var/log/nightly\\.json\\s+--name\\s+nightly\\.json$"
      ],
      "output": "{\n  \"etag\": \"9f8c7a21-4b11-4091-a210-81c922e4f001\",\n  \"last-modified\": \"Wed, 30 Dec 2026 17:10:00 GMT\",\n  \"opc-content-md5\": \"d41d8cd98f00b204e9800998ecf8427e\"\n}"
    }
  ]
}
```

## Creating dynamic groups and policies via the OCI CLI

When provisioning a new dynamic group from an administrator workstation against your home region, pass the matching rule string and target identity domain or tenancy compartment:

```bash
# Create a dynamic group matching instances in AppWorkers AND tagged Role=batch
oci iam dynamic-group create \
  --compartment-id "$TENANCY_OCID" \
  --name "app-workers-dg" \
  --description "Batch worker Compute instances in AppWorkers" \
  --matching-rule "All {instance.compartment.id = '$APP_WORKERS_COMPARTMENT_OCID', tag.Operations.Role.value = 'batch'}"

# Attach a least-privilege policy in AppStorage for that dynamic group
oci iam policy create \
  --compartment-id "$APP_STORAGE_COMPARTMENT_OCID" \
  --name "AppWorkers-Object-Write" \
  --description "Allow batch workers to manage objects in exports-prod" \
  --statements '["Allow dynamic-group app-workers-dg to manage objects in compartment AppStorage where target.bucket.name='\''exports-prod'\''"]'
```

For an OCI Function using a **resource principal**, replace `instance.compartment.id` with `All {resource.type = 'fnfunc', resource.compartment.id = '$FUNCTIONS_COMPARTMENT_OCID'}`, then initialize `oci.auth.signers.get_resource_principals_signer()` inside the Python function code. No `~/.oci/config` file is needed in the container image.

:::warning Dynamic group operational pitfalls
- **Storing static API keys on instances "as a backup"**: Leaving `~/.oci/config` on a Compute VM risks accidental fallback to user credentials and violates passwordless security hygiene. Delete static keys once `--auth instance_principal` is verified.
- **Using `Any` when `All` was intended**: Writing `Any {instance.compartment.id = '...', tag.Env.value = 'prod'}` grants membership to every VM in that compartment even if it lacks the tag, and every tagged VM in other compartments.
- **Missing domain prefix for custom-domain dynamic groups**: If a dynamic group is created inside a custom identity domain named `AppsDomain`, the IAM policy must reference `dynamic-group 'AppsDomain'/'app-workers-dg'`.
- **Neglecting clock sync**: Instance principal token requests are signed with timestamps; severe NTP clock drift on a custom Linux VM image causes `NotAuthenticated` failures.
:::

:::exam-lens Exam focus: dynamic groups and principals (oci-4.2)
For `oci-4.2`, remember three rules: (1) use **dynamic groups + IAM policies** whenever Compute instances (instance principals) or PaaS services like Functions (resource principals) must call OCI APIs without storing credentials on disk; (2) **`All { ... }`** requires every rule to match whereas **`Any { ... }`** matches if any single rule matches; and (3) Compute uses `instance.id` / `instance.compartment.id`, while Functions and other services use `resource.type` / `resource.compartment.id`.
:::
