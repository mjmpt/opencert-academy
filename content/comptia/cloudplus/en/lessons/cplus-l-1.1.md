---
id: cplus-l-1.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.1]
lang: en
title: "Choosing IaaS, PaaS, SaaS or FaaS from the control you need"
summary: "Separates the four service models by who operates each layer, shows where the shared responsibility line falls in each, and turns a workload requirement into one model choice."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/security/fundamentals/shared-responsibility
    title: "Shared responsibility in the cloud (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "you're responsible for your data"
      - "microsoft manages network security"
      - "you manage virtual machines, operating systems, and applications"
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (AWS)"
    checked: 2027-01-02
    expect:
      - "different levels of control, flexibility, and management"
      - "higher level services that provide abstraction"
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "The NIST Definition of Cloud Computing (NIST SP 800-145)"
    checked: 2027-01-02
    expect:
      - "three service models, and four deployment models"
      - "the nist definition of cloud computing"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Meridian Street Clinic portal move

Meridian Street Clinic runs its patient portal on two virtual machines in a rented rack at a local datacenter. Guest operating system patches take a technician most of a Friday each month, and the clinic's only systems engineer is away in August. The practice manager holds one quote for the portal hosted as a finished product and a second for a managed application platform. The board wants a decision in three weeks and asks a single question: after the move, who answers for a missed security patch? The reply depends on the service model, not on the price.

:::

## Where the provider's job ends and yours starts

Every service model is a line drawn across the technology stack. Below the line the provider runs hardware, hypervisor, and platform. Above it, you run what the model leaves: code, configuration, identities, and data. Microsoft's shared responsibility page draws that line in a different place for each classic model, and it lists the same four customer duties in all of them: data, endpoints, user accounts, and access management. Those four do not move, whichever model you pick.

Under infrastructure as a service, the customer keeps the virtual machine, the guest operating system, and the application. The provider keeps the physical hosts, the datacenter network, and the virtualization layer. Virtual Machines, disk storage, and virtual networks are the examples the Microsoft page places here.

Under platform as a service, the provider also runs the operating system and the runtime. The customer uploads an application and configures it. App Service, Azure Functions, SQL Database, and Storage are the platform examples the page gives.

Under software as a service, the customer receives a finished application, such as Microsoft 365 or Dynamics 365, and administers the tenant: users, permissions, data, and the devices that reach it. Under function as a service, the provider runs the runtime, starts an instance when an event arrives, and removes it when the work is done. The customer supplies the function, its trigger, its identity, and its settings.

| Layer | IaaS | PaaS | SaaS | FaaS |
|---|---|---|---|---|
| Physical hosts, network, hypervisor | Provider | Provider | Provider | Provider |
| Guest operating system and runtime | Customer | Provider | Provider | Provider |
| Application code | Customer | Shared | Shared | Customer |
| Configuration and settings | Customer | Customer | Customer | Customer |
| Data, identities, endpoints, accounts | Customer | Customer | Customer | Customer |
| Example named on the Microsoft page | Virtual Machines | App Service | Microsoft 365 | Azure Functions |

The page also splits three areas that are shared rather than owned, which is what the Shared entries in that table mark. Applications: under IaaS the customer owns the deployed application; under PaaS and SaaS the provider runs part of the stack, while the customer still owns application configuration, code security, and access permissions. On network rules: under IaaS the customer configures firewalls and segmentation; under PaaS the provider supplies a baseline and the customer configures application-level rules; under SaaS the provider runs network security. Client devices: in every model the customer handles endpoint protection.

## Reading a requirement as a model choice

Work from the lowest layer your team must operate, then pick the model that gives everything below it away.

If the workload needs a specific kernel module, a monitoring agent, or a licensed daemon the platform will not host, the answer is IaaS. You keep the operating system, so you keep the patch calendar and the hardening baseline that goes with it.

If the constraint is that developers must not touch servers, or that a release should be a configuration change rather than a maintenance window, PaaS fits. The provider runs the operating system and the runtime; the team ships an application and its settings.

If the requirement is a business function with an administrative console, a license per user, and no code from your side, SaaS fits. The remaining work is identity, data, and endpoint control.

If the work is short, triggered by an event, and needs no server to hold state between calls, FaaS fits inside the platform family.

The arithmetic below decides many real cases. A clinic with twelve virtual machines, two patch cycles a month, and about an hour and a half per host per cycle spends this much staff time on guest patching alone:

```text
guest_os_patching_hours = hosts x patches_per_month x hours_per_host
                        = 12 x 2 x 1.5
                        = 36 hours per month
```

Thirty-six hours is four and a half working days. No price list in the two quotes shows that number, and it is the number the clinic is actually trying to buy back. If a model removes the guest operating system from the customer's list, it removes that line too. Ask the same question for each model you compare: which recurring task disappears, and which one only changes owner?

## FaaS is a narrower promise than PaaS

FaaS is easy to misread as a discount on PaaS. The difference is the unit of work. A PaaS service usually hosts a process that stays up and answers requests; a function is started by an event, runs, and ends. Between invocations the function holds no local state, so session data, queues, and files belong in an external store.

That shape buys two things. Capacity follows events, so a quiet night costs nothing to run. The provider also makes the scaling decisions that would otherwise be a team's job. It imposes limits as well: an execution has a time limit, a burst of events can arrive faster than instances start, and a first call after a quiet period is slower than a warm one.

For the clinic, an appointment reminder is a good function. It fires when a booking is created or changed, sends a message, and finishes. The portal itself is a poor function: it holds sessions, serves pages, and expects a process to be there. One team can use both models in the same subscription.

## Mixed stacks move the line per component

Many solutions combine models, and the Microsoft page says so directly. A clinic may buy a SaaS scheduling product, connect it to a PaaS integration service, and keep one IaaS database for a legacy laboratory system. Each component has its own line, and the answer to "who patches this?" differs from component to component.

The practical habit is a short inventory. For each component, write the model, the layer the provider operates, the tasks your team still performs, and the named owner. A component with no owner is the one that gets missed. This inventory also makes the board's question answerable in a sentence: the SaaS scheduling product is patched by the vendor, the integration service runs on a managed runtime, and the laboratory database still needs the clinic's patch window.

## What the responsibility table still hands you

Three duties survive every model. Data classification, protection, encryption choices, and governance rules belong to the customer. User accounts, including creation and removal, belong to the customer. Access controls, including role assignments and multifactor policies, belong to the customer. Microsoft's page lists them as responsibilities you retain whatever the deployment type, and that list is short enough to memorize.

That is also where the clinic's risk sits. Moving the portal to SaaS removes guest patching from the calendar. It does not remove the quarterly review of who can open a patient record, and it does not remove endpoint protection on the reception desk. A migration plan that lists only what the vendor takes over will leave those items unassigned.

:::exam-lens Placing a workload on the right model

Objective 1.1 covers matching a workload to a service model and stating who owns each layer. The rule to apply: find the lowest layer the team must operate, and choose the model that hands everything below it to the provider. The common wrong turn is choosing by price or by habit, or answering that the provider patches the guest operating system in IaaS. A second wrong turn is treating FaaS as a fourth deployment model outside the platform family, when it is a narrower execution unit inside it. If an option moves operating system patching to the customer under PaaS, reject it.

:::

:::warning The duty that never transfers

A team moves a patient portal to a SaaS product and cancels the server patch calendar. Six months later an audit finds departed staff accounts still enabled. Nothing in the contract was broken: account lifecycle and access review were customer duties in every model. Write the retained duties into the migration checklist before cutover, and name a person for each one.

:::
