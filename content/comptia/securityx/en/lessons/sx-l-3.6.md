---
id: sx-l-3.6
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.6]
lang: en
title: "Defensive security automation with Infrastructure as Code, policy as code, and configuration management"
summary: "Replace drift-prone manual hardening with declarative IaC, admission-time policy enforcement, idempotent configuration management, and verified supply-chain controls."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/terraform/docs
    title: "Terraform documentation (HashiCorp)"
    checked: 2026-12-22
    expect: ["Terraform"]
  - url: https://kyverno.io/docs/introduction/
    title: "Kyverno introduction"
    checked: 2026-12-22
    expect: ["Kyverno"]
  - url: https://docs.ansible.com/ansible/latest/getting_started/get_started_ansible.html
    title: "Getting started with Ansible"
    checked: 2026-12-22
    expect: ["Ansible"]
  - url: https://slsa.dev/
    title: "Supply-chain Levels for Software Artifacts (SLSA)"
    checked: 2026-12-22
    expect: ["SLSA"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A growing SaaS company deploys microservices across three cloud regions and 12 Kubernetes clusters. After an external penetration test finds publicly readable storage buckets, over-privileged container pods, and SSH hardening drift across dozens of Linux hosts, leadership asks the security engineering team to prevent misconfigurations before they reach production rather than fixing them manually after quarterly audits. You must build an automated pipeline combining Infrastructure as Code (IaC), policy as code (PaC), and configuration management without slowing down legitimate releases.
:::

## What you need to know

### Declarative Infrastructure as Code and state security

Infrastructure as Code (IaC) describes networks, firewall rules, IAM policies, storage encryption, and compute resources in version-controlled files rather than manual console clicks. Tools such as Terraform, OpenTofu, CloudFormation, and Bicep use a declarative model: engineers specify the desired end state, and the engine calculates the exact sequence of API calls required to reconcile reality with code. Storing definitions in Git enables peer review, pull-request approvals, rollback history, and repeatable disaster recovery builds.

IaC introduces its own high-value security surface that engineers must harden carefully:

- **State files**: Terraform state files record resource mappings and can contain plaintext secrets or sensitive attributes. Store state remotely in an encrypted backend with versioning, strict IAM access, and state locking so concurrent runs do not corrupt infrastructure.
- **Secrets handling**: Never hard-code API tokens, database passwords, or private keys in `.tf` files or `.tfvars` commits. Inject credentials dynamically at runtime using short-lived workload identity federation and dedicated secrets managers.
- **Module provenance**: Pin provider versions and verify module checksums. Consuming unpinned third-party modules directly from public repositories exposes build pipelines to upstream tampering.
- **Drift detection**: Schedule non-mutating plan checks to identify manual console edits ("click-ops") that silently undo hardening rules outside Git.

### Policy as code for preventive guardrails

Policy as code (PaC) expresses security and compliance rules in testable, machine-readable policy languages so violations fail automatically during CI/CD checks or cluster admission. Common engines include Open Policy Agent (OPA) using Rego, Kyverno using Kubernetes-native YAML, and cloud-native guardrail engines such as AWS SCPs or Azure Policy.

Security architects typically layer PaC across three checkpoints:

1. **Shift-left static analysis (pre-merge)**: CI jobs inspect Terraform plans, Kubernetes manifests, and container definitions before merge. Developers receive rapid feedback explaining exactly which rule failed and how to remediate it.
2. **Admission control (deploy time)**: Cluster controllers such as Kyverno intercept API requests before workloads schedule. Even if someone bypasses CI, an admission policy blocks privileged containers, missing resource limits, or unsigned container images.
3. **Continuous audit (runtime)**: Detective evaluations monitor existing live resources for newly introduced policies or out-of-band modifications, feeding violations into ticketing and compliance dashboards.

When rolling out a new policy across mature teams, start in audit or warn mode to measure existing violations, collaborate with service owners to remediate legitimate exceptions through version-controlled allowlists, and then flip the rule to enforce mode.

### Configuration management and idempotency

While IaC excels at provisioning cloud infrastructure and networks, configuration management tools such as Ansible, Chef, or Puppet enforce operating system baselines, package versions, firewall settings, and daemon configurations inside servers. A foundational property of reliable configuration management is **idempotency**: running the same playbook twice against a compliant system produces the exact same end state without redundant restarts or unintended side effects.

Combining immutable infrastructure with configuration management minimizes drift even further. For ephemeral workloads, bake hardened OS baselines into golden machine images or minimal container images in CI, sign the artifacts using supply-chain frameworks aligned with SLSA principles, and replace instances instead of patching them in place. Reserve ongoing configuration management convergence for long-lived bare-metal systems, network appliances, and Windows or Linux fleet endpoints that cannot be recycled frequently.

### Guardrails for automation safety

Defensive automation amplifies both accuracy and mistakes. A flawed loop or bad variable can lock out administrators across hundreds of hosts in seconds. Build safety controls into every pipeline:

- **Dry-run and diff previews**: Require `terraform plan` or `ansible-playbook --check --diff` review before applying production changes.
- **Least-privilege runners**: Separate read-only PR validation identities from privileged deployment identities, and restrict deployment credentials to protected Git branches with required approvals.
- **Blast-radius limits**: Roll out changes progressively using canary rings, regional batching, or serial percentages (`serial: "20%"` in Ansible) paired with automated health checks and rollback triggers.
- **Supply-chain signing**: Require signed Git commits, locked dependency files, and build provenance attestations so attackers cannot inject rogue tasks into deployment pipelines.

### Comparison of defensive automation approaches

| Approach | Primary scope | Execution model | Key security benefit | Main operational risk |
|---|---|---|---|---|
| Infrastructure as Code (Terraform) | Cloud networks, IAM, KMS, storage, clusters | Declarative state reconciliation | Repeatable, peer-reviewed architecture with drift checks | Exposed state files or overly broad runner IAM roles |
| Policy as Code (OPA / Kyverno) | Pre-merge plans and Kubernetes admission | Automated rule evaluation (audit or enforce) | Blocks non-compliant configs consistently at scale | Overly strict un-staged rules disrupting valid releases |
| Config management (Ansible) | OS baselines, SSH, sysctl, local firewalls | Idempotent agentless or agent-based tasks | Eliminates manual configuration drift across servers | Bad variables applied rapidly across full fleet inventory |
| Immutable golden images | Base VMs and container workloads | Rebuild, sign, and replace in CI/CD | Removes live drift and shortens compromise persistence | Requires automated image pipelines and rebuild discipline |

## How it works in practice

The platform team enforces Kubernetes pod hardening with a Kyverno admission policy that blocks privileged containers, and automates Linux SSH baseline enforcement with an idempotent Ansible playbook targeting canary batches.

```yaml
# Kyverno ClusterPolicy: block privileged containers across non-exempt namespaces
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: disallow-privileged-containers
spec:
  validationFailureAction: Enforce
  background: true
  rules:
    - name: deny-privileged
      match:
        any:
          - resources:
              kinds: ["Pod"]
      validate:
        message: "Privileged containers are prohibited by security baseline."
        pattern:
          spec:
            containers:
              - =(securityContext):
                  =(privileged): false
```

```yaml
# Ansible hardening task snippet (idempotent SSH baseline)
- name: Enforce hardened OpenSSH configuration
  hosts: linux_servers
  become: true
  serial: "20%"
  tasks:
    - name: Deploy approved sshd drop-in baseline
      ansible.builtin.copy:
        dest: /etc/ssh/sshd_config.d/10-security-baseline.conf
        owner: root
        group: root
        mode: "0644"
        content: |
          PermitRootLogin no
          PasswordAuthentication no
          KbdInteractiveAuthentication no
          AllowAgentForwarding no
        validate: "/usr/sbin/sshd -t -f %s"
      notify: Reload sshd

  handlers:
    - name: Reload sshd
      ansible.builtin.service:
        name: sshd
        state: reloaded
```

Notice the `validate` parameter in the Ansible copy task: it tests SSH syntax before replacing the active file, preventing a typo from locking out fleet access. Running `serial: "20%"` limits blast radius while ensuring the first ring passes health checks before the remaining hosts converge.

:::predict A proposed infrastructure change would alter shared production settings, while the repository contains no verified plan output. What should the administrator require before approval?
Require a reviewed, version-controlled plan and policy checks before apply, with scoped credentials, a change window, and a tested rollback path.
:::

:::warning Common pitfalls
- Storing Terraform state files in unencrypted local folders or public buckets. Always use an encrypted remote backend with access control, versioning, and state locking.
- Deploying new policy-as-code rules directly in enforce mode without first measuring existing violations in audit mode. Unannounced hard blocks push engineers to request emergency bypasses.
- Writing shell scripts inside configuration management tools that append lines unconditionally instead of using idempotent modules. Duplicate lines break determinism and cause unexpected service restarts.
- Granting CI/CD pull-request validation jobs the same privileged deployment credentials used to mutate production. Separate read-only planning roles from protected apply roles.
- Allowing manual hotfixes in cloud consoles without backporting changes into Git. Unreconciled drift gets silently overwritten during the next automated deployment.
- Neglecting syntax validation and canary batching in automated hardening runs. A single broken firewall or SSH rule pushed to 100 percent of hosts creates an instant self-inflicted outage.
:::

:::exam-lens Exam focus
- Differentiate the roles of IaC (provisioning cloud infrastructure), PaC (enforcing rules automatically at CI or admission time), and configuration management (converging OS and software baselines).
- Apply idempotency, dry-run validation, canary batching, and least-privilege runner separation to prevent automation-driven outages or privilege escalation.
- Protect IaC state files, lock provider/module versions, and verify build provenance against software supply-chain threats.
- Select audit versus enforce rollout stages when adopting policy as code across existing production environments.
- Decide when immutable image rebuilds are preferable to in-place configuration patching.
:::

## Summary

- Declarative IaC turns security architecture into peer-reviewed, version-controlled artifacts capable of automated drift detection.
- Remote IaC state backends require encryption, strict IAM boundaries, locking, and complete avoidance of hard-coded secrets.
- Policy as code enforces guardrails consistently across CI checks, Kubernetes admission controllers, and continuous runtime audits.
- Idempotent configuration management paired with syntax validation and canary batching hardens OS baselines safely.
- Immutable golden images and verified supply-chain attestations further reduce runtime drift and tampering exposure.
