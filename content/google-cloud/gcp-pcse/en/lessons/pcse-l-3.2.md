---
id: pcse-l-3.2
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-3.2]
lang: en
title: "Managing encryption at rest, in transit, and in use"
summary: "Select between Google default encryption, CMEK, Cloud HSM, and Cloud EKM, manage key rotation, revocation, and import, configure Cloud Storage object lifecycle policies, and enable Confidential Computing."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/security/encryption/default-encryption
    title: "Default encryption at rest (Google Cloud)"
    checked: 2026-12-08
    expect: ["default encryption"]
  - url: https://cloud.google.com/docs/security/encryption-in-transit
    title: "Encryption in transit (Google Cloud)"
    checked: 2026-12-08
    expect: ["encryption in transit"]
  - url: https://cloud.google.com/kms/docs/cmek
    title: "Customer-managed encryption keys (CMEK) (Google Cloud)"
    checked: 2026-12-08
    expect: ["cmek"]
  - url: https://cloud.google.com/kms/docs/ekm
    title: "Cloud External Key Manager (Google Cloud)"
    checked: 2026-12-08
    expect: ["external key manager"]
  - url: https://cloud.google.com/kms/docs/hsm
    title: "Cloud HSM (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud hsm"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["confidential computing"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Google Cloud)"
    checked: 2026-12-08
    expect: ["object lifecycle management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A European banking regulator audits a fintech's Google Cloud environment and flags three requirements. First, core ledger data in Cloud Storage, BigQuery, and Persistent Disks cannot rely solely on Google-managed default keys; the bank must control key rotation and have a cryptographic kill switch, with one ultra-sensitive regulatory vault requiring keys stored entirely outside Google Cloud inside the bank's on-premises HSM. Second, temporary transaction staging objects in Cloud Storage must transition to lower-cost archival storage and be purged cleanly after retention expires, even if encrypted with rotated keys. Third, an analytics workload processing unencrypted fraud models in memory must protect data **in use** from infrastructure-level inspection. You must choose the right encryption model and key lifecycle design for each requirement.
:::

## What you need to know

### Encryption at rest: default encryption, CMEK, CSEK, and Cloud EKM

Google Cloud encrypts **all customer data at rest by default** using envelope encryption (Data Encryption Keys, DEKs, encrypted by Key Encryption Keys, KEKs, typically AES-256), with no configuration needed. When regulations demand greater customer control over KEKs, choose from the following models:

- **Google-managed default encryption**: Google creates, stores, and rotates KEKs automatically. Zero operational overhead, zero extra KMS cost, no customer kill switch.
- **Customer-Managed Encryption Keys (CMEK)** via **Cloud KMS**: You own and manage the KEK inside Cloud KMS (choosing location, rotation schedule, IAM permissions, and disable/destroy lifecycle). Google Cloud services call Cloud KMS via their service agent (`roles/cloudkms.cryptoKeyEncrypterDecrypter`) to wrap/unwrap DEKs. Disabling or destroying a CMEK key version makes data unreadable (after cache/buffer windows).
- **Customer-Supplied Encryption Keys (CSEK)**: Supported on Compute Engine disks and Cloud Storage (legacy/specialized path). You provide a raw 256-bit AES key on every API call or VM start; Google never stores your key on disk. High operational risk because losing the key permanently loses the data.
- **Cloud External Key Manager (Cloud EKM)**: Your KEK remains **outside Google Cloud** in a supported third-party EKM partner or on-premises HSM (connected over VPC or the internet). Google Cloud services send wrap/unwrap requests to your external key manager and never persist the KEK inside Google infrastructure. Supports **Key Access Justifications**, showing *why* a key is requested (and letting you auto-deny unauthorized justifications).

### Software keys, Cloud HSM, and key import

Inside Cloud KMS, you select a **protection level** when creating a CryptoKey (note: protection level cannot be changed after creation):

- **Software (`SOFTWARE`)**: Keys generated and stored in Cloud KMS software modules, encrypted at rest by Google's KMS hierarchy. Best for general CMEK workloads with low latency and low cost.
- **Hardware (`HSM` / Cloud HSM)**: Keys are generated, stored, and used strictly inside FIPS 140-2 Level 3 validated hardware security modules managed by Google. Choose Cloud HSM when regulations require FIPS 140-2 Level 3 hardware backing without running external key infrastructure.
- **External (`EXTERNAL` / `EXTERNAL_VPC`)**: Used by Cloud EKM when keys must remain in customer-owned external HSMs.
- **Key import (BYOK)**: Cloud KMS lets you import your own key material generated on-premises (`import-job`), wrapped in transit using RSA-OAEP / AES-KWP so it is protected before reaching Cloud KMS. Note: imported keys do **not** support automatic Cloud KMS rotation schedules; you import a new key version manually when rotating.

### Key rotation, revocation, and Cloud KMS governance

- **Symmetric key rotation**: Only updates the **primary key version** used to encrypt **new** data. Existing ciphertexts remain encrypted under older key versions, so **never destroy old key versions** unless you intentionally want cryptographic erasure or have re-encrypted all objects with the new primary key version.
- **Key revocation and destruction**: Cloud KMS enforces a **24-hour (minimum) scheduled destruction delay** (configurable up to 120 days) when you request key version destruction, giving you a safety window to restore (`restore`) an accidentally scheduled key before permanent cryptographic erasure. Disabling a key version takes effect immediately (within service caching intervals) and is reversible.
- **Keyring and key separation**: Put KMS keyrings in a dedicated **security/KMS project** separate from data projects (`prod-data-01`), and enforce separation of duties so `roles/cloudkms.admin` cannot access data buckets and data owners cannot destroy KMS keys. Also enforce `constraints/gcp.restrictNonCmekServices` or CMEK org policies (`constraints/gcp.restrictCmekCryptoKeyProjects`).

### Encryption in transit

Google Cloud encrypts data **in transit** at two layers:

- **User to Google Front End (GFE)**: TLS 1.2/1.3 over the internet.
- **Inside Google's network**: Data moving between Google data centers over the WAN is automatically authenticated and encrypted at the network/transport layer (ALTS, IPsec, or TLS depending on path), and **Compute Engine VPC traffic** between VMs inside Google's physical network is encrypted transparently at the network layer without customer setup. For regulated workloads requiring end-to-end application encryption or customer-controlled certificates, layer **mTLS** (via Cloud Service Mesh / Certificate Authority Service) or **HA VPN / MACsec**.

### Encryption in use: Confidential Computing

Even with encryption at rest and in transit, data is normally decrypted in host RAM while the CPU processes it. **Confidential Computing** encrypts **data in use** inside hardware-based **Trusted Execution Environments (TEEs)** using CPU memory encryption technologies such as **AMD SEV / SEV-SNP** and **Intel TDX**:

- **Confidential VMs**: Protect VM memory in RAM with hardware-generated ephemeral keys managed inside the CPU, isolating guest memory from the hypervisor and host OS. Enable on supported machine families (`n2d`, `c2d`, `c3`, `c3d`, `c4`) with `--confidential-compute-type`.
- **Confidential GKE Nodes**: Enable Confidential VMs across GKE worker node pools to protect container workloads in memory.
- **Confidential Space**: Combines TEEs with cryptographic **attestation** so multiple organizations can run joint analytics or ML training on sensitive data without exposing plaintext data or models to one another or the workload operator.

### Cloud Storage object lifecycle policies

**Object Lifecycle Management** automates retention, storage class transitions (`Standard` -> `Nearline` -> `Coldline` -> `Archive`), and deletion (`Delete` action) based on object age, creation date, or noncurrent version count. Combine lifecycle deletion rules with **Bucket Lock (retention policies)** or **Object Holds** when compliance requires WORM (Write Once, Read Many) immutability before deletion is permitted, and verify that rotating CMEK keys does not interfere with lifecycle transitions (note: re-encrypting objects to a new CMEK key version creates a new object generation/cost if you rewrite existing objects).

### Comparing encryption models at rest and in use

| Model | Key storage & owner | Hardware / TEE guarantee | Kill switch / revocation | Best use case |
|---|---|---|---|---|
| Google default encryption | Google-managed | Google infrastructure | No | Standard workloads with no key-control mandate |
| Cloud KMS CMEK (Software) | Google Cloud KMS (customer lifecycle) | Software KMS | Disable/destroy version | Regulatory CMEK control, rotation, centralized audit |
| Cloud HSM CMEK | Google Cloud KMS FIPS 140-2 L3 HSM | FIPS 140-2 Level 3 HSM | Disable/destroy version | Mandated HSM hardware backing in cloud |
| Cloud EKM | External partner or on-prem HSM | Customer-controlled external | Revoke external key / justify | Strict sovereignty; keys never leave customer premises |
| Confidential VM / Space | CPU hardware memory encryption + attestation | AMD SEV-SNP / Intel TDX TEE | Attestation policy / key release | Encryption **in use**; multi-party analytics & AI privacy |

## How it works in practice

You implement the three regulatory controls for the fintech platform.

First, create a dedicated KMS keyring in the isolated `sec-kms-01` project (in `europe-west4` matching your data residency), create a **Cloud HSM** key with a 90-day automatic rotation period for standard ledger CMEK, and bind Cloud Storage's service agent to use it:

```bash
# Create a KMS keyring in europe-west4 inside the dedicated KMS project
gcloud kms keyrings create ledger-keyring \
  --location=europe-west4 \
  --project=sec-kms-01

# Create an HSM-backed CMEK key with 90-day automatic rotation and 30-day destroy schedule
gcloud kms keys create ledger-hsm-key \
  --keyring=ledger-keyring \
  --location=europe-west4 \
  --purpose=encryption \
  --protection-level=hsm \
  --rotation-period=90d \
  --next-rotation-time="2027-03-08T00:00:00Z" \
  --destroy-scheduled-duration=30d \
  --project=sec-kms-01

# Grant the Cloud Storage service agent permission to encrypt/decrypt with this key
gcloud kms keys add-iam-policy-binding ledger-hsm-key \
  --keyring=ledger-keyring \
  --location=europe-west4 \
  --member="serviceAccount:service-222222222222@gs-project-accounts.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter" \
  --project=sec-kms-01
```

For the ultra-sensitive regulatory vault where keys must stay outside Google Cloud, create an **external-VPC** key (`--protection-level=external-vpc`) linked to your **Cloud EKM** connection and enable Key Access Justifications.

Second, configure **Object Lifecycle Management** (`lifecycle.json`) on the Cloud Storage staging bucket (`gs://fintech-ledger-staging`) to move files to Archive after 30 days and delete them after 365 days:

```json
{
  "lifecycle": {
    "rule": [
      {
        "action": { "type": "SetStorageClass", "storageClass": "ARCHIVE" },
        "condition": { "age": 30 }
      },
      {
        "action": { "type": "Delete" },
        "condition": { "age": 365 }
      }
    ]
  }
}
```

Apply the lifecycle policy and set the bucket's default CMEK key:

```bash
gcloud storage buckets update gs://fintech-ledger-staging \
  --default-encryption-key="projects/sec-kms-01/locations/europe-west4/keyRings/ledger-keyring/cryptoKeys/ledger-hsm-key" \
  --lifecycle-file=lifecycle.json \
  --project=prod-fintech-01
```

Third, deploy the fraud model inference workload on a **Confidential VM** using AMD SEV-SNP (`--confidential-compute-type=SEV_SNP`) so model weights and customer records stay encrypted in memory during execution:

```bash
gcloud compute instances create fraud-scorer-cvm \
  --zone=europe-west4-a \
  --machine-type=n2d-standard-8 \
  --confidential-compute-type=SEV_SNP \
  --maintenance-policy=TERMINATE \
  --shielded-secure-boot \
  --no-address \
  --image-family=ubuntu-2204-lts \
  --image-project=ubuntu-os-cloud \
  --project=prod-fintech-01
```

:::predict An audit ticket says a ledger bucket's current CMEK version rotated yesterday, but reads of older objects still use prior versions and succeed; what does this evidence establish, and what must the administrator retain?
Rotation selected a new primary version for new encryption operations. Successful reads show older ciphertext still depends on its earlier key versions. Retain those enabled versions while data encrypted under them remains, or first re-encrypt the affected objects and verify the resulting generations before scheduling any old version for destruction.
:::

```oca-lab
{
  "id": "pcse-l-3-2-ledger-key-response",
  "type": "branch",
  "title": "Respond to a ledger key alert",
  "prompt": "Use object and key-version evidence to choose a reversible, controlled response.",
  "start": "read-failure",
  "nodes": {
    "read-failure": {
      "prompt": "A ledger object read began failing after an operator disabled its CMEK version. The object generation is unchanged and no rewrite is recorded. What is the safest immediate response while investigating?",
      "choices": [
        {
          "label": "Delete the unreadable object and rely on the lifecycle rule to create a replacement later.",
          "verdict": "avoid",
          "outcome": "The only known ciphertext copy may be lost without addressing key availability.",
          "explain": "A lifecycle rule does not recreate deleted ledger data, and the object still needs its original key version to decrypt. Preserve the object and coordinate key-version recovery under the approved change process."
        },
        {
          "label": "Confirm the exact key version and object dependency, then restore that version if authorized and verify reads before making further changes.",
          "next": "archive-transition",
          "verdict": "best",
          "outcome": "The reversible key state is checked against the unchanged ciphertext.",
          "explain": "The unchanged generation and absent rewrite indicate the original ciphertext still depends on its prior key version. Restore only the identified version through the authorized process, then verify access and record the dependency."
        }
      ]
    },
    "archive-transition": {
      "prompt": "A separate staging object is due to move to Archive tomorrow. The bucket policy shows the transition rule, while a compliance hold is active on that object. What should operations expect?",
      "choices": [
        {
          "label": "Treat the lifecycle action as guaranteed and remove the hold now so the object changes class on schedule.",
          "verdict": "avoid",
          "outcome": "A retention control is removed to force a storage optimization.",
          "explain": "An active hold is a compliance control and must be handled under its governing approval. Do not remove it to accelerate a class transition. Confirm the hold's purpose and allowed lifecycle behavior with the records owner."
        },
        {
          "label": "Keep the hold, verify the object's applicable lifecycle conditions, and coordinate any later transition with the records owner.",
          "verdict": "best",
          "outcome": "The retention requirement remains intact while lifecycle eligibility is reviewed.",
          "explain": "The object-specific hold is material evidence that deletion or transition timing needs review. Preserve it and validate the rule and retention requirements before scheduling operational changes."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Destroying old CMEK key versions immediately after rotation.** Rotating a Cloud KMS key only changes the primary version for new writes; existing data remains wrapped by previous key versions. Destroying an older version before re-encrypting makes historical data permanently unreadable.
- **Expecting automatic rotation to work on imported (BYOK) keys.** Cloud KMS automatic rotation works only for Google-generated KMS keys (`SOFTWARE` or `HSM`). Imported keys and Cloud EKM keys must be rotated via external key manager workflows or new imports.
- **Putting Cloud KMS keys in the same project as the data and granting `roles/owner` or `roles/cloudkms.admin` to app teams.** Separate KMS administration into a dedicated security project so app teams cannot revoke keys or disable audit trails.
- **Omitting `--maintenance-policy=TERMINATE` when creating Confidential VMs.** Confidential VMs do not support live migration because memory keys reside inside the physical CPU; creation fails unless `TERMINATE` is configured.
- **Forgetting that Cloud KMS keys must reside in the same location as the protected resource.** A key in `us-central1` cannot encrypt a bucket or BigQuery dataset in `europe-west4` (multi-regional resources require matching multi-region or `global` keys where supported).
:::

:::exam-lens Exam focus
- Choose among **Google default encryption** (zero config), **CMEK** (customer rotation, IAM control, disable/destroy), **Cloud HSM** (FIPS 140-2 Level 3 hardware), **Cloud EKM** (keys stay outside Google Cloud + Key Access Justifications), and **CSEK** (key sent on every call, never stored by Google).
- Know Cloud KMS key lifecycle facts: **rotation only affects new writes**, **24-hour minimum scheduled destruction window** (`restore` possible before expiry), and **protection level cannot change after creation**.
- Use **Confidential Computing** (`Confidential VMs`, `Confidential GKE Nodes`, `Confidential Space`) whenever a scenario requires encrypting **data in use** (in RAM) or multi-party attestation.
- Combine **Object Lifecycle Management** with retention policies (`Bucket Lock`) to manage storage tiering, compliance immutability, and scheduled deletion.
:::

## Summary

- Google Cloud encrypts data at rest and in transit by default; CMEK, Cloud HSM, and Cloud EKM give customers progressive control over key custody, hardware backing, and external sovereignty.
- Always isolate Cloud KMS keyrings in a separate security project, match key location to resource location, and retain older key versions until existing ciphertexts are re-encrypted.
- Confidential Computing (Confidential VMs, Confidential GKE Nodes, and Confidential Space) uses hardware TEEs (AMD SEV-SNP / Intel TDX) and attestation to protect data in use in RAM.
- Cloud Storage Object Lifecycle Management automates class transitions and expiration deletions alongside CMEK and retention policies.
