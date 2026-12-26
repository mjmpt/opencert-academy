---
id: cks-l-009
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.5
lang: en
title: Checksum intake for Kubernetes platform binaries
summary: Build a repeatable intake step that binds a Kubernetes binary to its release and architecture,
  checks the published digest, and blocks installation when validation fails.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/
  title: Install and Set Up kubectl on Linux (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Download the same version of the binary and checksum.
  - sha256sum --check
- url: https://kubernetes.io/releases/download/
  title: Kubernetes release downloads
  checked: '2026-12-13'
  expect:
  - All binaries as well as container images are available for multiple operating systems as well as hardware
    architectures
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
A hospital platform team is preparing a controlled Kubernetes maintenance window. The change ticket names a specific `kubectl` version for the Linux x86-64 jump host, but the download cache also contains an ARM64 file from a development workstation. The release manager requires evidence that the file staged for installation matches the published release artifact. You need an intake procedure that fails closed before a privileged copy can place an unchecked binary on an administrator host.
:::

## What you need to know

### Identity is more than a filename

A filename such as `kubectl` does not identify a trustworthy artifact. Intake needs the intended component, exact release version, operating system, and CPU architecture. Kubernetes publishes separate component downloads by version and platform. A binary for one architecture may be a valid Kubernetes artifact yet still be unusable or wrong for the target host. Record these attributes in the change record and use them to construct the download location.

Version selection is a security and reliability decision. A moving alias such as `stable.txt` is useful when an operator intentionally wants the currently stable version. It is less suitable when a change was approved for a particular patch release. For a reproducible maintenance window, use the reviewed version explicitly for both the binary and its checksum. That prevents a release occurring between two downloads from producing a mismatched pair. Keep the upstream URL and the selected version alongside the digest in the deployment record.

### What a checksum establishes

A cryptographic checksum is a fixed length digest calculated from the bytes of a file. Comparing a locally calculated SHA-256 digest with the release's published digest detects a changed, incomplete, or incorrectly selected file, assuming the expected digest itself came from a trusted source. The check is useful for accidental corruption and for detecting a substitution when the checksum channel remains trustworthy. A checksum alone does not prove who published the checksum. If an attacker can replace both the binary and the checksum through the same compromised channel, the values can still match. For higher assurance, add signed artifact verification as described in the companion lesson.

The comparison is byte exact. Repacking, line ending conversion, or editing the executable changes the digest, even if a person believes the content is equivalent. Do not repair a mismatch by copying the expected digest into a local file or by disabling the check. Preserve the failed file for controlled incident handling only if policy requires it, and do not execute or install it. Obtain a fresh artifact and expected digest from the documented release source, then repeat validation in a clean staging directory.

### Match the release record

Kubernetes download pages list artifacts with their version, operating system, architecture, and component. The page also links to checksum and signature materials. Confirm these fields before fetching. A digest from a different version or architecture will correctly fail against the intended binary, but a careless operator could accidentally accept the wrong pair. Naming the staged files with the release and architecture, or using a dedicated directory for one artifact, reduces that risk. Record the command output, source URL, digest, and operator identity in the change ticket.

A successful digest check is one gate, not the whole deployment approval. The ticket should also establish why the binary is required, who approved it, what host receives it, and how to roll back. Verify the resulting client version after installation. The version output confirms what executable runs when invoking the command, while the digest check confirms the staged bytes matched the published digest. These checks answer separate questions.

### Choosing a validation method

| Method | Evidence produced | Best use | Limitation |
|---|---|---|---|
| SHA-256 checksum comparison | Local bytes match a published digest | Detecting corruption and mismatched downloads | Trust depends on the digest source |
| Version command | Executable reports its build version | Confirming the installed command is the intended release | Does not establish publisher or file integrity |
| Signed artifact verification | Signature validates under documented identity constraints | Establishing release signing identity and integrity | Requires signature tooling and correct identity policy |

## How it works in practice

The operator creates a clean staging directory with restricted write access, checks the approved change record, and sets explicit release variables. The following example downloads a specific Linux amd64 client and its matching checksum. Run it in a temporary working directory owned by the operator, not in a directory shared with unrelated jobs.

```sh
VERSION=v1.37.1
ARCH=amd64
BASE="https://dl.k8s.io/release/${VERSION}/bin/linux/${ARCH}"

curl -fsSLo kubectl "${BASE}/kubectl"
curl -fsSLo kubectl.sha256 "${BASE}/kubectl.sha256"
printf '%s  %s\n' "$(cat kubectl.sha256)" kubectl | sha256sum --check
```

The explicit version in `BASE` ensures that the executable and sidecar checksum refer to the same release. `curl -f` makes an HTTP error produce a failure rather than silently saving an error page as a file. The checksum utility reads the expected digest and calculates a digest from `kubectl`. The expected output is `kubectl: OK`. Any nonzero exit status or `FAILED` result stops the change. Do not continue to `install` after that point.

Before installation, compare the architecture and version with the ticket. The Kubernetes documentation notes that a `kubectl` client should be within one minor version difference of the cluster. Confirm the cluster version using the approved administrative process, then check the candidate client version. The version relationship is a compatibility check, not an integrity check. Do not select a different release merely to make the output look current; update the ticket and obtain approval if the approved artifact is unavailable.

```sh
file kubectl
./kubectl version --client --output=yaml
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl
/usr/local/bin/kubectl version --client
```

`file` helps detect a mistaken architecture or a text response saved under the executable name. The version command reports the client build. Installation occurs only after the checksum succeeds and the ticket fields match. Use the actual target path approved by local policy. Record the checksum value and command result before cleaning up staging material under the organization's retention procedure. Do not place an unverified executable in a privileged search path while deciding what to do with it.

For automation, make a failed command terminate the pipeline and ensure logs preserve the selected version, architecture, source URL, and validation status. Avoid scripts that fetch `stable.txt` twice without capturing its value once. A release can move between requests, which can create a binary and checksum pair from different versions. Capture the selected version in one variable, or pin the reviewed version. Do not use a check that merely prints a digest for a human to compare when the deployment pipeline can enforce a nonzero failure status.

:::warning Common pitfalls
- **Using a checksum from another release.** Pin the release once and fetch its binary and digest from that same version path.
- **Treating a matching digest as proof of publisher identity.** A checksum establishes equality with its expected value. Use signed verification when the required assurance includes the release signer.
- **Ignoring architecture.** A valid ARM64 artifact is not the right amd64 executable. Match the host architecture before installation.
- **Continuing after a failed check.** Treat a mismatch, missing checksum, HTTP error, or nonzero status as a hard stop.
- **Installing before validation.** Keep downloads in staging and copy into a privileged path only after the required checks pass.
- **Confusing reported version with integrity.** Checksum and version output provide different evidence, so capture both when policy requires them.
:::

:::exam-lens Exam focus
- Select the exact component, release, operating system, and architecture before downloading.
- Pair the binary with the checksum published for the same release path.
- Interpret a successful or failed SHA-256 comparison and stop on failure.
- Explain what a checksum can detect and why it does not independently authenticate its source.
- Distinguish artifact integrity evidence from a client version compatibility check.
:::

## Case evidence and resolution

Artifact intake evidence should bind the downloaded bytes to the approved change. The release manager's ticket specifies a Linux amd64 client and a pinned patch version, while the cache contains an ARM64 executable with the same filename. Keep each candidate in a clean staging directory and record its source URL, version, architecture, digest, and download time. Fetch the checksum from the same pinned release path as the binary. A mismatch can indicate corruption, a partial download, or a version and architecture mix-up; it is not permission to replace the expected digest with the calculated value. Check the file type and client version only after the checksum passes. Those checks help detect a wrong platform or version but do not establish integrity. If the reference digest source itself is in doubt, stop and follow the organization's trusted-source process before approving installation.

:::predict The staged client reports the approved version, but its SHA-256 comparison fails against the pinned release checksum. May the administrator install it?
No. Keep it out of the privileged path, recheck the version and architecture pairing, and retrieve the artifact and checksum from the same trusted pinned release source. Proceed only after a successful comparison and documented approval.
:::

```oca-lab
{
  "id": "cks-l-009-binary-intake-branch",
  "type": "branch",
  "title": "Release binary intake decision",
  "prompt": "Use the case evidence to choose a controlled administrative response.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The ticket requests Linux amd64 at a pinned version, but the staged kubectl checksum fails.",
      "choices": [
        {
          "label": "Block installation and retrieve the binary and digest from the same trusted pinned release path after checking platform and version.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The mismatched artifact stays out of service.",
          "explain": "The comparison is meaningful only for the digest of the same platform build and pinned release."
        },
        {
          "label": "Install because the filename and client version look correct.",
          "verdict": "avoid",
          "outcome": "An unverified executable could be installed.",
          "explain": "A familiar filename gives no evidence that the file matches the trusted release bytes."
        }
      ]
    },
    "verify": {
      "prompt": "The checksum passes. What remains before installation?",
      "choices": [
        {
          "label": "Treat the matching checksum as proof that the version is approved for the host.",
          "verdict": "avoid",
          "outcome": "A valid but unintended build could be deployed.",
          "explain": "A different architecture can match its own published digest. Compare the ticket with the selected artifact."
        },
        {
          "label": "Confirm ticket platform and version, record the digest result, and check client compatibility.",
          "verdict": "best",
          "outcome": "The installation decision is traceable.",
          "explain": "The release record establishes the approved build. Compatibility and digest checks answer separate questions."
        }
      ]
    }
  },
  "trademark": "Kubernetes is a registered trademark of The Linux Foundation in the United States and other countries. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

## Summary

- A staged binary must match the change record's component, version, operating system, and architecture.
- Download the digest from the same pinned release path as the executable.
- A matching SHA-256 digest detects byte changes relative to the expected digest.
- Trust in a checksum depends on protecting the source of the expected value.
- Verify the executable version after integrity validation, then install through an approved path.
- A failed or ambiguous check blocks deployment until the artifact is safely revalidated.
