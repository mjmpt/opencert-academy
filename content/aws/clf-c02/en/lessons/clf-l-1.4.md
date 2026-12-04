---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: en
title: "Cloud economics: fixed vs variable cost, licensing and right-sizing"
summary: "What changes in the budget after a move to AWS, which costs disappear, how licensing choices affect the bill, and why right-sizing, automation and managed services save money."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A manufacturing company compares two five-year budgets. The on-premises budget has a server refresh, a new storage array, power, cooling, rack space and two engineers who spend half their week on hardware. The AWS estimate from the pricing calculator has a monthly line for compute, storage and data transfer. The CFO notices the AWS estimate looks cheaper but suspects it leaves things out, and she also wonders whether the company's existing database licenses can move. She asks the IT manager which numbers are comparable, what each side hides, and how to keep the AWS bill from growing after the move.

## What you need to know

### Fixed cost and variable cost

- **Fixed cost (on premises)**: you buy hardware up front and pay for it whether you use it or not. You size for the expected peak plus a margin, so most of the year some capacity is idle.
- **Variable cost (AWS)**: you pay per second, hour, request or GB for what you use. If usage falls, the bill falls.

Fixed costs are often **capital expenses (CapEx)**: assets bought and depreciated over several years. Cloud costs are usually **operating expenses (OpEx)**: paid as you go from the operating budget. The shift changes how finance plans, because the bill now moves with the business.

### What drives the AWS bill

The How AWS Pricing Works whitepaper names three fundamental drivers of cost: **compute**, **storage** and **outbound data transfer**. Inbound data transfer from the internet is generally not charged. Data sent out to the internet is charged per GB. Most other charges are variations of these three, such as requests to an API or provisioned throughput on a database.

### Total cost of ownership

A fair comparison looks at the **total cost of ownership (TCO)**. On premises, many costs never appear on the server quote:

| Cost item | On premises | On AWS |
|---|---|---|
| Server and storage hardware | Bought up front, refreshed every few years | Included in the hourly or per-GB price |
| Datacenter space, power, cooling | Lease and utility bills | Included |
| Physical security | Guards, badges, cameras | Included (AWS responsibility) |
| Hardware maintenance contracts | Yearly | Not needed |
| Staff time on racking, cabling, disk swaps | Real but often hidden | Moves to higher-value work |
| Software licenses | Bought separately | Bring your own or license included |
| Operating system patching, application work | Your staff | Still yours on EC2; less with managed services |

Staff time is the line most often left out. If two engineers spend half their week on hardware, that is one full-time salary that the AWS estimate does not show as a saving unless someone writes it down.

### Licensing strategies

- **Bring your own license (BYOL)**: you use licenses you already own on AWS, if the license terms allow it. Some licenses are tied to physical sockets or cores. **Dedicated Hosts** give you a physical server for your use only, with visibility of sockets and cores, which helps meet those terms.
- **License included**: the hourly price already includes the license, for example Windows Server on Amazon EC2 or some database engines on Amazon RDS. You stop tracking license counts, and you pay only while the resource runs.

Which is cheaper depends on the licenses you already own and their terms. The exam expects you to know both options exist and why Dedicated Hosts matter for BYOL.

### Right-sizing

**Right-sizing** means matching resource size and type to the real workload. A server at 8 percent average CPU on a large instance wastes most of what you pay for. In the cloud you can change the instance type with a stop and start, so right-sizing is a routine task rather than a hardware project. AWS Compute Optimizer and the recommendations in AWS Cost Explorer show instances that are larger than their load needs.

### Automation and managed services

- **Automation** saves money by turning things off when nobody uses them. Development environments that stop at 7 p.m. and start at 7 a.m. run about half the hours of the week.
- **Infrastructure as code** with AWS CloudFormation lets you delete a whole test environment after a project and rebuild it later, so you do not pay for it in between.
- **Managed services** such as Amazon RDS, Amazon ECS on AWS Fargate or AWS Lambda remove patching, backups and server management from your team. The hourly price can be higher than a bare EC2 instance, but the total cost is often lower once staff time is counted.

## How it works in practice

The IT manager rebuilds the comparison so both sides count the same things.

```text
Five-year comparison (planning units, not list prices)

On premises
  Hardware refresh (year 1)          400
  Storage array (year 1)             150
  Power, cooling, space (5 years)    250
  Maintenance contracts (5 years)    100
  Staff time on hardware (5 years)   300
  Total                             1200

AWS (after right-sizing)
  Compute, steady workloads          380
  Compute, dev/test (stopped nights)  90
  Storage                            140
  Outbound data transfer              60
  Managed database (patching moved)  180
  Total                              850

Not in either total: application support staff (same on both sides)
```

### Steps that keep the AWS number honest

1. **Measure before sizing.** The team collects four weeks of CPU and memory data from the current servers. Most run below 20 percent, so the AWS estimate uses smaller instance types than a one-to-one copy.
2. **Separate steady from variable use.** The ERP servers run every hour and are good candidates for a Savings Plan later. Test servers get a stop schedule.
3. **Decide licensing per product.** The database licenses are per core, so the team compares BYOL on Dedicated Hosts against license-included Amazon RDS. The operating system licenses move to license included.
4. **Count outbound data.** The company sends drawings to suppliers every day, so the estimate includes outbound data transfer, which a first draft had left out.
5. **Review monthly.** After the move, Cost Explorer and Compute Optimizer are checked each month and any idle resource has an owner who explains it or removes it.

## Common pitfalls

- **Comparing a server quote with an AWS estimate.** Compare total cost of ownership: space, power, maintenance and staff time belong on the on-premises side.
- **Copying server sizes one to one.** On-premises servers are sized for peak and growth; measure real use and right-size.
- **Forgetting outbound data transfer.** Inbound is generally free; outbound to the internet is a cost driver.
- **Assuming BYOL is always cheaper.** Some licenses need Dedicated Hosts or have cloud terms; license included can be simpler and cheaper.
- **Leaving non-production running all night.** Scheduling and deleting unused environments is one of the easiest savings.

## Exam focus

- Explain the difference between fixed and variable cost and the CapEx to OpEx shift.
- Identify which costs disappear or move after a migration, including datacenter and hardware staff costs.
- Know the three main cost drivers: compute, storage and outbound data transfer.
- Recognize BYOL, license included and the role of Dedicated Hosts for per-socket or per-core licenses.
- Describe how right-sizing, automation and managed services reduce cost.

## Summary

- On premises is mostly fixed, up-front cost; AWS is variable, pay-as-you-go cost.
- Compute, storage and outbound data transfer drive most of an AWS bill.
- A fair comparison counts total cost of ownership, including staff time.
- BYOL and license included are both options; Dedicated Hosts support socket-based licenses.
- Right-sizing, schedules, infrastructure as code and managed services keep the bill matched to real use.
