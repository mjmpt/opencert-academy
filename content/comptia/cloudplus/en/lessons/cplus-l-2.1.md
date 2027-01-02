---
id: cplus-l-2.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.1]
lang: en
title: "Public, private, hybrid and community: who owns the hardware"
summary: "Names the cloud deployment models by who operates the hardware and who the tenants are, and shows how control, cost and compliance requirements point a workload to one model."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/security/fundamentals/shared-responsibility
    title: "Shared responsibility in the cloud (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "examples include microsoft 365, dynamics 365, and other cloud applications."
      - "for all cloud deployment types, you own your data and identities"
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (AWS)"
    checked: 2027-01-02
    expect:
      - "as cloud computing has grown in popularity, several different models and deployment strategies have emerged to help meet specific needs of different users."
      - "the deployment of resources on-premises, using virtualization and resource management tools, is sometimes called the private cloud"
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "The NIST Definition of Cloud Computing (NIST SP 800-145)"
    checked: 2027-01-02
    expect:
      - "this cloud model is composed of five essential characteristics, three service models, and four deployment models."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Three housing associations and one auditor's letter

Barrowfield Housing Association keeps its tenant records and finance system on four aging servers in a converted laundry room. Two other associations in the county share the problem, and the three have applied for a joint grant to build a shared tenant statistics platform. The state auditor asks one question in writing: once the grant is spent, which organization owns the machines holding tenant data, and who can be compelled to produce those records on demand? The answer differs for public, private, hybrid, community and on-premises deployment, and the three boards cannot agree on a budget until the models are named correctly.

:::

## Naming the models by where the hardware sits

A deployment model answers who the cloud infrastructure is provisioned for and which organizations share it. A public cloud is provisioned for open use by the general public, with customers separated by the provider's controls. A private cloud is provisioned for the exclusive use of one organization, although a third party may own or operate it. A hybrid cloud connects distinct cloud infrastructures so data or applications can move between them. A community cloud is provisioned for exclusive use by a group of organizations with shared concerns, such as mission, security or compliance requirements. On-premises describes location, not a cloud deployment model by itself. Infrastructure there counts as a private cloud only when it has the cloud characteristics described by NIST.

NIST SP 800-145 gives the reference vocabulary: the cloud model has five essential characteristics and is split into three service models and four deployment models, which are public, private, community and hybrid. AWS describes the same space in plainer terms and adds that on-premises deployment using virtualization is sometimes called the private cloud, while a cloud deployment runs entirely in the cloud and can be built on low-level infrastructure or on higher level managed services.

| Model | Hardware operated by | Tenants | Cost shape | Main risk |
|---|---|---|---|---|
| Public | Provider or provider contractor | Unrelated customers, separated by provider controls | Usage or commitment charges, no customer-owned datacenter required | Provider dependency and quota limits |
| Private | The organization or a hoster | One organization | Dedicated capacity, with costs based on ownership or contract | Capacity you pay for but do not use |
| Hybrid | Both, connected | One organization on both sides | Mixed, plus connection cost | Two estates to secure and staff |
| Community | One member, a hoster or jointly | Organizations with common concerns | Shared between members | Governance between the members |
| On-premises | The organization | One organization | Capital plus facilities | Customer retains physical facility and infrastructure duties |

## The responsibility matrix still applies

Ownership of hardware is not the same as ownership of duties. Microsoft's shared responsibility page compares on-premises, IaaS, PaaS and SaaS stacks and shows which party handles each area. In that matrix, customer data, configurations and settings, and identities and users stay with the customer. Microsoft manages physical hosts, the physical network and the physical datacenter for its IaaS, PaaS and SaaS offerings. This Azure-specific division does not define the responsibilities for every provider or privately operated cloud.

That is why the auditor's question has a two-part answer. Under a public deployment of the records platform, the housing associations can no longer produce the machines, but they still own and must produce the data and the access records. Under on-premises deployment, both the machines and the data sit in Barrowfield's own hands, along with every patch, door lock and cooling unit. Moving a workload changes which failures the provider absorbs, not who is accountable for the records.

## Community is a governance decision, not a discount

The community model is the one teams forget to consider and the one the grant seems designed for. Three associations with the same regulator, the same data classification and the same reporting duties are exactly the tenants a community cloud is defined for. One member can operate the platform, a hosting firm can operate it for the group, or the members can fund it jointly.

The trade is governance work. The three boards need a written agreement covering admission of new members, exit of a member with its data, incident responsibility, and what happens when the platform shuts down. None of that is cloud engineering, and none of it can be skipped. A community platform without a written operating agreement becomes one member's private cloud with accidental co-tenants.

:::warning The private cloud label that hides an ordinary server room

Teams sometimes rename a single unvirtualized server "our private cloud" to answer a policy question. The term implies self-service provisioning, resource pooling and measured usage, not a hypervisor on one host. Auditors and certification bodies check for the characteristics, not the label. If the estate has no self-service interface and no metering, describe it as on-premises infrastructure in the risk register, and reserve the private cloud term for the platform that will actually be built.

:::

## Hybrid as a deliberate design, not a halfway house

A hybrid deployment connects infrastructure and applications between cloud resources and resources that are not in the cloud, most often between a provider and existing on-premises systems. The connection is part of the design and needs its own budget: a site-to-site VPN over the internet for a start, or a dedicated circuit when the traffic or the compliance rules demand predictable bandwidth.

Hybrid earns its complexity in three cases. Bursting moves peak work to the public side while steady work stays local. Data gravity keeps a database next to systems that produce its inputs. Phased migration lands one subsystem at a time while the rest waits. A hybrid design without one of those reasons just doubles the number of things that can break.

## Costing the same platform in three models

The grant committee wants the platform's first five years costed in three shapes. Take Barrowfield's numbers. A private build needs four hosts at 7,400 each, replaced every five years, plus power and staff time. Public deployment prices the same workload per month. Community deployment splits a larger build among three tenants.

```text
private_cloud_annual_cost
  hosts:        4 x 7400 / 5 years      = 5920 per year
  power:        4 hosts x 0.4 kW x 8760 h = 14016 kWh
                14016 kWh x 0.28        = 3924 per year
  staff:        0.25 engineer x 52000   = 13000 per year
  total       5920 + 3924 + 13000       = 22844 per year

public_cloud (managed, same workload)    = 2100 per month x 12 = 25200
community_cloud (3 tenants, one build)
  build:        32000 / 5 years / 3 tenants  = 2133 per year
  running:      12000 per year / 3 tenants   = 4000 per year
  total        2133 + 4000                   = 6133 per year
```

The community shape is cheapest per association in this example, and its allocated cost falls if a fourth member shares the same total cost. It is also the only shape that requires the governance agreement from the section above. Cost comparisons between models are meaningless until they include staff time and the connection cost for hybrid, which is why the committee sees all three lines, not just the hosting quote.

:::exam-lens Picking a deployment model from a scenario

Objective 2.1 asks you to compare deployment models and place a workload. The decision rule: identify who operates the hardware, who shares it, and whether the design deliberately connects two estates. Public means provider-owned hardware shared with unrelated customers. Private means dedicated to one organization, whether a provider hosts it or not. Community means several organizations with common concerns share one platform. Hybrid means cloud and non-cloud resources are connected and work moves between them. The common wrong turn is calling any on-premises server a private cloud: the term needs the cloud characteristics, not just ownership.

:::

## Back to the grant

The three boards fund a community platform operated by a county hoster under a joint agreement, with Barrowfield's laundry room servers retired after the records migrate. The auditor's letter gets a two-line answer: the hoster operates the machines, the associations govern the shared platform under their agreement and remain responsible for their data, and each association can produce its own records within one working day. Naming the model did not move a single server, but it settled the question the grant depended on.
