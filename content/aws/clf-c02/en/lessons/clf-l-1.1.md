---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: en
title: "Why companies move to AWS: the six advantages of cloud computing"
summary: "Variable cost, economies of scale, no capacity guessing, speed, no datacenter upkeep and global reach, plus high availability, elasticity and agility, each tied to a real decision."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional retailer runs its web shop on six servers in a rented rack. Every November the shop slows down during the holiday sale, and twice last year the checkout page timed out for an hour. Every February the same servers sit at 10 percent load. The rack lease and a hardware refresh both come up next year, and the vendor quote for new servers is on the finance director's desk. She opens a ticket for the IT lead: "Before I sign this quote, tell me in plain words what changes if the shop moves to AWS, and which of those changes we can measure."

The IT lead needs to answer with the benefits AWS itself describes, map each one to a line in the budget or a past incident, and avoid promising things the cloud does not do on its own.

## What you need to know

### The six advantages in one table

AWS describes six advantages of cloud computing in its overview whitepaper. The exam expects you to match each one to a business situation, so learn them as decisions, not slogans.

| Advantage | What it means in practice | Retailer example |
|---|---|---|
| **Trade fixed expense for variable expense** | No up-front purchase of servers. You pay for what you use, when you use it | No server quote to sign; the bill follows traffic |
| **Benefit from massive economies of scale** | AWS buys and operates at a scale no single company reaches, so the price per unit is lower | Compute per hour costs less than the retailer could build it for |
| **Stop guessing capacity** | Add or remove capacity in minutes instead of buying for the peak | No more sizing six servers for one month a year |
| **Increase speed and agility** | New resources are a few clicks or one command away | A test copy of the shop for the new search feature the same afternoon |
| **Stop spending money running and maintaining data centers** | Staff time moves from racking and cabling to work customers notice | The two people who swap disks work on the shop instead |
| **Go global in minutes** | Deploy in AWS Regions around the world with a few clicks | A storefront for customers in another country without a datacenter contract there |

### Trade fixed expense for variable expense

On premises, the retailer pays for six servers whether the shop sells one item or ten thousand. That is a **fixed expense** and often a **capital expense (CapEx)**: money spent up front on assets that lose value. On AWS the shop pays per second or per hour for the instances that run, per GB for storage, and per GB for data sent out. That is a **variable expense**, usually treated as an **operating expense (OpEx)**. When traffic drops in February, so does the bill. When an experiment fails, the team deletes the resources and stops paying.

### Benefit from massive economies of scale

AWS runs millions of servers for hundreds of thousands of customers. Buying hardware, power and network capacity at that scale lowers the unit cost, and AWS has passed lower prices on over time. The retailer cannot negotiate that kind of price for six servers. Note what this advantage is not: it is not about the retailer using fewer resources. That is right-sizing, a separate idea covered in the cloud economics lesson.

### Stop guessing capacity

When you buy hardware, you guess. Guess too high and you pay for idle servers in February. Guess too low and checkout times out in November. In the cloud you can start small and add capacity when you need it, often automatically. This is the advantage that answers the retailer's two holiday outages.

### Increase speed and agility

A new server on premises needs a purchase order, a delivery, racking, cabling and an operating system install. That can take weeks. On AWS the same server is ready in minutes. Because resources are cheap to create and cheap to delete, teams try more ideas. A failed experiment costs a few hours of compute, not a server that sits in the corner for four years.

### Stop spending money running and maintaining data centers

Running a datacenter means power, cooling, physical security, spare parts and people on call to replace a failed disk. AWS takes on that work. The retailer's staff can spend their time on the product, the shop's speed and its customers. AWS calls this focusing on the work that differentiates your business.

### Go global in minutes

AWS has Regions on several continents. Each Region contains several **Availability Zones**, which are isolated locations with their own power and networking. A company can deploy the same application in another Region to serve users there with lower latency, without signing a lease abroad.

### High availability, elasticity and agility

The exam task statement names three related benefits. They sound alike, so compare them carefully.

| Benefit | Question it answers | How AWS delivers it |
|---|---|---|
| **High availability** | Does the workload keep running when a component fails? | Copies in more than one Availability Zone, load balancers that send traffic only to healthy servers |
| **Elasticity** | Does capacity follow demand automatically, up and down? | Amazon EC2 Auto Scaling adds instances at the peak and removes them after |
| **Agility** | How fast can we go from idea to running test? | On-demand resources, managed services, infrastructure as code |

**Scalability** is close to elasticity. A scalable system can grow to handle more load. An elastic system grows and shrinks on its own as load changes. Every elastic system is scalable, but a system you scale by hand once a year is scalable and not elastic.

## How it works in practice

The IT lead writes a one-page comparison for the finance director. The numbers are planning units, not prices, so the comparison stays valid when prices change.

```text
Today (on premises)
  Servers bought for peak:          6
  Average use outside November:     10 percent
  Hardware refresh every 4 years:   1 quote, paid up front
  Staff time on hardware:           about 1 day per week

Proposed (AWS, single Region, two Availability Zones)
  Baseline web servers:             2 (one per Availability Zone)
  November peak:                    up to 8, added by Auto Scaling
  Database:                         managed, with a standby in the second zone
  Up-front hardware cost:           none
  Staff time on hardware:           none

What finance will see
  Monthly bill rises in November, falls from January
  No refresh quote in year 4
```

### Mapping each line to an advantage

- No up-front quote and a bill that follows traffic: **trade fixed expense for variable expense**.
- Two servers most of the year and eight in November: **stop guessing capacity**, delivered through **elasticity**.
- One server in each of two Availability Zones and a database standby: **high availability**. If one zone has a problem, the other keeps the shop open.
- A staging copy of the shop built from a template in minutes: **speed and agility**.
- No disk swaps or rack visits: **stop spending money running data centers**.

### Checking the global footprint

The IT lead shows the director how the Regions and zones look from an account. In the AWS Management Console the Region selector in the top bar lists the Regions. From a terminal:

```text
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

The command lists the zone names of one Region. Each one is a separate failure domain the shop can use.

### What to measure after the move

The finance director asked for measurable results. The IT lead commits to four numbers for the first year: monthly cost per order, minutes of checkout downtime, time to create a test environment, and staff hours spent on hardware. Each number ties back to one advantage, so the review in twelve months is a comparison, not an opinion.

## Common pitfalls

- **Confusing economies of scale with saving by using less.** Economies of scale are AWS's lower unit prices. Turning off idle servers is right-sizing, which is your own work.
- **Mixing up elasticity and high availability.** Elasticity follows demand. High availability survives failure. A design can have one without the other.
- **Assuming the cloud is always cheaper.** A server left running at full size all year can cost more than planned. The advantage is that you can match cost to use, not that cost falls on its own.
- **Thinking one server in the cloud is highly available.** High availability comes from your design, such as copies in two Availability Zones, not from the word cloud.
- **Treating "go global" as moving data abroad by default.** Data stays in the Region you choose. Going global is an option, not an automatic copy.

## Exam focus

- Match a business statement to one of the six advantages, for example "no up-front investment" to variable expense.
- Tell elasticity, scalability, high availability and agility apart in a short scenario.
- Recognize that economies of scale lower AWS prices, while right-sizing lowers your own waste.
- Explain the CapEx to OpEx shift in plain words.
- Know that Availability Zones are the building block for high availability inside a Region.

## Summary

- AWS names six advantages: variable expense, economies of scale, no capacity guessing, speed and agility, no datacenter upkeep, and global reach.
- Variable expense means paying for what runs, usually as operating expense.
- Elasticity changes capacity with demand automatically. High availability keeps a workload running through failures.
- Agility is the short time from idea to running experiment, with a low cost for failure.
- Regions and Availability Zones make global reach and high availability possible, but your design has to use them.
