---
id: cplus-l-3.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-3.2]
lang: en
title: "Scaling policies: horizontal, vertical, scheduled and event-driven"
summary: "Shows how horizontal and vertical scaling differ, maps the six scaling approaches to the signal each one reads, and works through the limits, warmup and scale-in delays that decide whether a policy holds under load."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/azure-monitor/autoscale/autoscale-overview
    title: "Autoscale overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "when the conditions in the rules are met, one or more autoscale actions are triggered, adding or removing vms."
      - "autoscale scales out if any of the rules are met."
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-simple-step.html
    title: "Dynamic scaling for Amazon EC2 (AWS)"
    checked: 2027-01-02
    expect:
      - "then, create a step scaling policy that defines how to scale your group when the alarm threshold is breached."
      - "when an alarm is breached, amazon ec2 auto scaling initiates the scaling policy associated with that alarm."
  - url: https://cloud.google.com/compute/docs/autoscaler
    title: "Autoscaling groups of instances (Google Cloud)"
    checked: 2027-01-02
    expect:
      - "an autoscaler adds or deletes instances from a managed instance group based on the group's autoscaling policy."
      - "although compute engine has both managed and unmanaged instance groups, only managed instance groups can be used with an autoscaler."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Calder Valley Foods delivery rush

Every weekday at 07:00, Calder Valley Foods opens delivery slots for the next day and order traffic triples within four minutes. The platform team has been watching the graph and adding twelve virtual machines by hand at 07:20, then removing them at 11:00. Last Monday the on-call engineer was in a lift when the graph turned red, and the site took orders slowly for 25 minutes. Finance has one complaint about the same habit: the machines stay up through a quiet afternoon. A change window on Thursday is booked to replace the manual routine with a policy.

:::

## Adding copies is not the same as adding size

Two directions exist, and they solve different problems. Horizontal scaling changes how many instances run the same work. Vertical scaling keeps the count constant and gives each instance more capacity: more memory, faster CPU, more disk or network. Azure's autoscale documentation makes the distinction directly, and it also states that its autoscale feature does not perform vertical scaling at all. That is a service boundary, not a statement about every cloud platform.

The trade-offs are different in kind. Horizontal scaling is limited by the application rather than by hardware: a stateless service can run forty copies, while a service that keeps sessions in local memory will send users to the wrong copy. Vertical scaling has no such problem with sessions and hits a ceiling instead. Azure's page notes that larger hardware may not exist in every region and that a resize can require a restart. A restart is downtime unless something else is serving traffic during it.

| Question | Horizontal scaling | Vertical scaling |
|---|---|---|
| What changes | Number of instances | Size of each instance |
| Typical trigger | Request rate, CPU per instance, queue depth, schedule | A known capacity ceiling, a resize window |
| Limit | Application state and coordination | Largest instance type available in the region |
| Effect on a running process | New copies start beside the old ones | The instance usually restarts |
| Cost shape | Grows with the number of copies | Grows with the size of one copy |
| Failure mode | Copies start too slowly to absorb the spike | The resize window becomes an outage |

## Six ways a policy can decide it is time to act

The objectives list six approaches, and the useful way to read them is by what each one watches.

Triggered scaling reacts to a threshold crossing. A rule says that average CPU above 70 percent adds instances, and the action fires when the metric crosses it. It is simple and always reacts after the load has arrived.

Load-based scaling works from a measure of demand rather than resource use. Google Cloud's autoscaler compares actual utilization with a target you set, and its documentation uses 75 percent CPU as an example. The group stays near that level because each evaluation moves it again.

Event-driven scaling starts from a signal that work is waiting. A queue length above a threshold and a message arriving on a topic are both events. This is the only approach that reacts to backlog rather than to load already in progress, which is why queue consumers scale well on it.

Scheduled scaling follows the calendar. Azure's rules can be time-based, for example every Saturday at 8 am, and Google Cloud allows a scaling schedule with a start time, a duration and a recurrence, up to 128 schedules per instance group. A schedule fits a pattern known in advance where being late is expensive.

Trending, or predictive, scaling forecasts. Azure's predictive autoscale uses machine learning on historical CPU patterns for scale sets with cyclical workloads, and Google Cloud's predictive mode adds instances ahead of predicted load. Google recommends it where the application takes a long time to initialize and the load follows daily or weekly cycles.

Manual scaling is a person changing the count. It fits a one-off event or a capacity test and fails as an operating model, because the person has to be awake.

| Approach | Signal it reads | Good fit | Where it fails |
|---|---|---|---|
| Triggered | A metric crossing a threshold | A single resource metric that tracks load closely | Fires after the spike has started |
| Load | Utilization compared with a target | Web tiers behind a load balancer | Oscillates if the target is set too low |
| Event | Queue depth or a message arriving | Worker pools and batch consumers | Idle when the queue is empty and the work is not |
| Scheduled | Time of day, day of week | Predictable peaks such as the 07:00 slot release | A peak that arrives off schedule |
| Trending | Historical pattern, forecast ahead | Slow-starting applications with weekly cycles | A pattern break such as a promotion |
| Manual | A person reading a dashboard | A one-off event or a test | Any incident that starts at 03:00 |

## A step policy, read out loud

Amazon EC2 Auto Scaling offers two dynamic policies in this family: simple scaling, which applies one adjustment and then waits through a cooldown, and step scaling, which applies a different adjustment depending on how far the metric went past the threshold. Step scaling is built on CloudWatch alarms: you create the alarm, then the policy that the alarm invokes. The AWS documentation gives the shape below, where each step is defined by a lower bound, an upper bound and an amount to add.

```yaml
# shape of a scale-out policy; step values from the AWS documentation example
alarm:
  metric: group_cpu_utilization
  threshold_percent: 60
steps:
  - lower: 60
    upper: 75
    add_instances: 10
  - lower: 75
    upper: 85
    add_instances: 30
  - lower: 85
    add_instances: 40
limits:
  minimum: 4
  maximum: 20
```

Read that policy against the 07:00 rush. The group starts the morning at 6 instances, each carrying about 120 orders per minute, so it can take 720 orders per minute. The slot release produces 1,800 orders per minute.

```text
needed_instances = orders_per_minute / orders_per_instance
                 = 1,800 / 120
                 = 15 instances

capacity_at_maximum = 20 x 120
                    = 2,400 orders per minute
```

Two things follow from those numbers. The group needs 15 instances and its maximum allows 20, so the ceiling is not the constraint. The step, however, is: a breach at 75 percent adds 30 instances to 6, which would be 36, and the group stops at its maximum of 20. That is the behavior you want on a bad morning, and it is why the maximum comes from the capacity arithmetic rather than from habit.

## Minimums, maximums and the delay on the way down

Scaling out is fast and scaling in is slow, on purpose. Google Cloud's autoscaler ignores usage data from instances still inside their initialization period when it decides to add capacity, because a new instance that has not finished starting looks idle. The default initialization period is 60 seconds and the page recommends measuring the real startup time rather than trusting the default. For scale-in decisions the same documentation keeps a stabilization period, 10 minutes by default and configurable between 0 seconds and one hour, so the group holds capacity for the peak seen in that window instead of deleting instances the moment load dips.

AWS expresses the same idea through warmup and cooldown: desired capacity is what you want the group to have, and current capacity is what has finished warmup and is ready to serve. A policy that counts instances still warming up will believe the group is larger than it is.

Azure's rule logic adds one detail that catches people. With several rules in a profile, scale-out happens if any rule is met, while scale-in happens only if all of them are met. The documentation describes this as an OR for scaling out and an AND for scaling in. Adding capacity early is cheap, removing it early is not. Google Cloud resolves multiple signals by calculating a recommendation per signal and taking the largest number, which produces the same conservative outcome.

## When only vertical scaling fits

Some workloads cannot be split. A relational database with a single writer, a licensed application priced per socket, or a reporting job that holds a large in-memory data set all resist horizontal copies. For those, vertical scaling is the answer, planned around a window: stop, resize, start, verify. Because Azure's autoscale does not perform that operation, the resize is a scheduled change with a rollback, not a rule.

A mixed design is common and worth saying out loud. The stateless web tier scales horizontally on a load target, the database underneath scales vertically in a planned window, and the nightly export runs as an event-driven worker pool that drops to zero when the queue is empty. A single policy applied to all three would be wrong for at least two of them.

:::exam-lens Direction, then signal, then limit

This objective tests two separations. The first is direction: horizontal changes the count of instances, vertical changes the size of one, and a policy that adds instances is not vertical however the capacity is described. The second is the signal: a threshold, a target utilization, a queue event, a calendar, a forecast or a person. The common wrong turn is to treat scheduling and event-driven scaling alike, because both act without a threshold crossing; a schedule knows the time and an event knows the backlog. A second wrong turn is to ignore the ceiling: a step that adds more instances than the maximum allows does not add them, and a group stuck at its maximum is still overloaded.

:::

:::warning The policy that scales in too early

A team sets a scale-in rule on average CPU and watches the group shrink two minutes after a spike passes, then grow again when the next batch arrives. The cause is usually a short scale-in window and no stabilization period, so the group deletes instances still absorbing traffic. Set the minimum from measured peak load, lengthen the scale-in window, and confirm a new instance is ready before the policy counts it.

:::

## Back to the 07:00 slot release

The Thursday change replaces the manual routine with a target utilization policy on the web tier, a scheduled rule that raises the minimum at 06:45 on weekdays, and a maximum of 20 instances derived from the 2,400 orders per minute arithmetic. The database keeps its planned resize window and is left out of the policy entirely.

On the following Monday the group reaches 15 instances by 07:04 and is back to 6 by 10:30. Nobody opens a console to make that happen, and the afternoon is quiet on the invoice as well as on the graph. The team's next task is a capacity test that pushes past 2,400 orders per minute, because a maximum nobody has tested is a guess with a number attached.
