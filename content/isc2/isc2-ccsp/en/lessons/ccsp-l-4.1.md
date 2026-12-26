---
id: ccsp-l-4.1
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.1]
lang: en
title: "Training and awareness for cloud application security"
summary: "How to build application security awareness for cloud developers: cloud development basics, common pitfalls, and common vulnerability lists such as the OWASP Top 10, ASVS, API Security Top 10, LLM Top 10 and SANS Top 25."
origin: ai-draft
sources:
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10"
    checked: 2026-11-24
    expect: ["web application security risks"]
  - url: https://owasp.org/www-project-application-security-verification-standard/
    title: "OWASP Application Security Verification Standard"
    checked: 2026-11-24
    expect: ["asvs"]
  - url: https://owasp.org/API-Security/
    title: "OWASP API Security Project"
    checked: 2026-11-24
    expect: ["api security"]
  - url: https://genai.owasp.org/llm-top-10/
    title: "OWASP Top 10 for LLM Applications"
    checked: 2026-11-24
    expect: ["llm"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A fintech's developers moved from a monolith on-premises to microservices on a public cloud. In six months, security found: a storage bucket URL hard-coded and publicly readable, an API that returned other customers' data when an ID in the URL was changed, secrets in container images, and a new chatbot that could be tricked into revealing its system prompt. The CISO asks the cloud security manager for an application security awareness program that changes how developers work, not just a yearly slide deck.
:::

## What you need to know

### Cloud development basics developers must know

- **Shared responsibility**: the provider secures the platform; developers own code, configuration, identities and data handling.
- **Identity for code**: use workload identities and roles, never embedded keys.
- **Configuration is code**: storage, networks and permissions defined in templates; mistakes there are security bugs.
- **APIs everywhere**: every service is reachable through APIs; authentication and authorization on each call.
- **Ephemeral infrastructure**: logs must leave instances; state must not live on them.
- **Managed services**: understand their security settings (encryption, network exposure, logging) before using them.

### Common pitfalls in cloud development

Hard-coded secrets, overly broad IAM roles for services, public storage, missing authorization checks between microservices ("internal means trusted"), verbose error messages, insecure defaults copied from tutorials, dependency sprawl, and logging sensitive data.

### Vulnerability lists to teach

| List | Focus | Use in training |
|---|---|---|
| OWASP Top 10 | Most critical web application risks (for example broken access control, injection, security misconfiguration) | Baseline awareness for all web developers |
| OWASP ASVS | Detailed verification requirements by level | Requirements and code review checklists |
| OWASP API Security Top 10 | API-specific risks (for example broken object level authorization, broken authentication) | Teams building APIs and microservices |
| OWASP Top 10 for LLM Applications | Risks such as prompt injection, sensitive information disclosure, excessive agency | Teams building AI features |
| SANS / CWE Top 25 | Most dangerous software weaknesses | Language-level secure coding |

### Effective awareness programs

- **Role-based**: different content for backend, frontend, data, AI and platform engineers.
- **Practical**: hands-on labs with the company's own stack, secure coding katas, capture-the-flag events.
- **Just in time**: feedback in pull requests and pipelines, linking findings to short explanations.
- **Security champions**: developers in each team with extra training who help peers.
- **Measured**: track vulnerability types found in reviews and production, and adjust training.

### Making awareness part of daily work

Training sessions are only the start. The habits that prevent vulnerabilities come from daily work: code review checklists that ask about authorization and input validation, pipeline messages that explain why a build failed and how to fix it, internal documentation with secure examples for common tasks (calling an API with a workload identity, storing a secret, uploading a file safely), and short monthly sessions where champions present a real finding from the company's own code. New developers should complete the baseline module in their first weeks and pair with a champion on a security-relevant change.

### Covering infrastructure and configuration

In the cloud, many of the worst incidents come from configuration rather than code: a storage bucket opened to the public, a role with wildcard permissions, a database without network restrictions. Include infrastructure as code in awareness training, with examples of insecure and secure templates, and show developers the policy checks that run in the pipeline and why they exist. Platform teams can provide secure modules (a bucket module that is private and encrypted by default) so the secure choice is also the easiest one.

### Leaders and product owners

Product owners decide priorities. Give them short training on the cost of security defects, on reading threat models, and on accepting or rejecting risk, so that security work is planned rather than squeezed in at the end.

## How it works in practice

The manager's program:

1. **Baseline module** (two hours, hands-on) on cloud development basics and the OWASP Top 10, using the company's own sample service with planted bugs.
2. **API track** for microservice teams: the API Security Top 10 with exercises on object-level authorization, the bug that exposed customer data.
3. **AI track** for the chatbot team: the LLM Top 10, prompt injection exercises, and design patterns for limiting what the model can access.
4. **Champions**: one per team, monthly meeting, early access to tools, time allocated in sprints.
5. **Pipeline feedback**: secret scanning and infrastructure checks comment on pull requests with links to the relevant training page.
6. **Metrics**: number of findings per category per quarter; broken access control issues drop from 14 to 3 in two quarters.

Example of the access control flaw used in training:

```python
# Vulnerable: trusts the ID in the URL
@app.get("/accounts/{account_id}")
def get_account(account_id: str, user=Depends(current_user)):
    return db.get_account(account_id)

# Fixed: checks that the account belongs to the caller
@app.get("/accounts/{account_id}")
def get_account(account_id: str, user=Depends(current_user)):
    account = db.get_account(account_id)
    if account is None or account.owner_id != user.id:
        raise HTTPException(status_code=404)
    return account
```

### Leadership support

Awareness programs work when managers give time for training and treat security findings as part of quality. Include security goals in team objectives, celebrate fixes, and avoid blame for found vulnerabilities, so developers report and fix issues openly.

:::predict The fintech found a public bucket, cross-customer API reads and secrets in images. Which training signal should the CISO prioritize first, and how should teams prove it changed behavior?
Prioritize authorization checks in API work because the observed flaw exposed another customer's records when an identifier changed. Pair role-specific practice with a review prompt that asks whether the caller is entitled to the exact object, then make the pipeline feedback point to that practice when a relevant check fails. The bucket and image findings need separate configuration and secret-handling examples, since one generic lesson will not teach all three habits. Track findings by category across reviews and production, compare the trend over successive quarters, and inspect fixes for regressions. A lower count is useful only when teams still report findings and the measure reflects actual exposure, not suppressed reporting.
:::

```oca-lab
{
  "id": "ccsp-appsec-training-v1",
  "type": "branch",
  "title": "Choose a training response",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A review finds an API returning another customer’s record when a caller changes an ID. Which training action should the manager prioritize?",
      "choices": [
        {
          "label": "Repeat the general annual security slide deck.",
          "verdict": "avoid",
          "outcome": "The observed API behavior remains unaddressed.",
          "explain": "Generic awareness does not rehearse the missing authorization check."
        },
        {
          "label": "Practice object-level authorization and add a review check for caller ownership.",
          "verdict": "best",
          "outcome": "Teams learn the specific control behind the observed exposure.",
          "explain": "The finding concerns access to each requested object.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The pipeline flags a similar change. What feedback best supports learning?",
      "choices": [
        {
          "label": "Suppress the result so the sprint can finish.",
          "verdict": "avoid",
          "outcome": "The risky change can proceed without review.",
          "explain": "Schedule pressure does not resolve the security requirement."
        },
        {
          "label": "Show a short explanation and link to the relevant secure API example.",
          "verdict": "best",
          "outcome": "The developer gets timely, actionable guidance.",
          "explain": "Just-in-time feedback connects the finding with the task."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Generic yearly slides.** They do not change behavior. Use practical, role-based training.
- **Teaching only the OWASP Top 10.** API, cloud configuration and AI risks need their own content.
- **Assuming internal services are trusted.** Every call needs authentication and authorization.
- **No feedback loop.** Training ignores real findings. Use metrics to target content.
- **Champions without time.** The role becomes a title. Allocate time.
- **Blaming developers.** Issues get hidden. Keep a learning culture.

- **Training content that never changes.** Attack techniques and the company's stack evolve. Review the content every year against recent findings and incidents.
:::

:::exam-lens Exam focus
- Identify cloud development basics and common pitfalls.
- Know the purpose of the OWASP Top 10, ASVS, API Security Top 10, LLM Top 10 and SANS/CWE Top 25.
- Design effective, role-based awareness programs with champions and metrics.
:::

## Summary

- Cloud developers own code, configuration, identities and data handling.
- Common pitfalls include hard-coded secrets, broad roles and missing authorization.
- OWASP and SANS lists give a shared vocabulary for risks.
- Practical, role-based training with champions and pipeline feedback changes behavior.
- Measure findings to improve the program.
- Build habits through checklists, pipeline feedback, secure examples and secure-by-default platform modules.
- Give product owners and leaders short security training so security work is planned.
