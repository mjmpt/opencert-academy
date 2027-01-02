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

Triggered scaling applies an action when a monitored condition crosses a threshold. A rule might add instances when average CPU exceeds 70 percent. It responds to the configured signal, which can be a resource metric or a queue-depth metric.

Load-based scaling adjusts capacity to keep a workload near a selected utilization or throughput target. Google Cloud's autoscaler compares actual utilization with a target you set, and its documentation uses 75 percent CPU as an example. The group stays near that level as evaluations adjust capacity. The distinction from a simple threshold rule is the target the policy tries to maintain, not whether the input is resource usage.

Event-driven scaling reacts to discrete work signals, such as a message arriving on a topic, or to a backlog signal such as queue depth. These approaches can overlap: a queue-depth threshold can be configured as a triggered rule, while an event-based worker can react to arrivals. Choose the policy by the signal and control behavior the platform supports.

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

Read that policy against the 07:00 rush. The group starts the morning at 6 instances, each carrying about 120 orders per minute, so it can take 720 orders per minute. The slot release triples demand to 2,160 orders per minute.

```text
needed_instances = orders_per_minute / orders_per_instance
                 = 2,160 / 120
                 = 18 instances

capacity_at_maximum = 20 x 120
                    = 2,400 orders per minute
```

The group needs 18 instances, and its maximum allows 20, so the capacity ceiling can cover this stated demand. The step size still needs a cap: if the 75 percent alarm fires while the group has 6 instances, adding 30 requests 36, but the configured maximum stops the group at 20. The group can then serve up to 2,400 orders per minute at the stated per-instance rate. That is a configured limit, not a guarantee that every instance is healthy or that startup completes before the peak.

```oca-lab
{
  "id": "cplus-l-3.2-scale-rules",
  "type": "branch",
  "title": "Read scale rules and capacity limits",
  "prompt": "Use the supplied policy and measurements to decide what the autoscaler can do.",
  "start": "peak",
  "nodes": {
    "peak": {
      "prompt": "The group has 8 instances and a maximum of 22. Each serves 150 orders per minute. Demand triples from 1,200 to 3,600 orders per minute. The scale-out step requests 18 more instances. What capacity result should the operator record?",
      "choices": [
        {
          "label": "The 18-instance step is applied to eight, so 26 instances handle all 3,600 orders per minute despite the maximum.",
          "verdict": "avoid",
          "outcome": "The calculation ignores the group maximum.",
          "explain": "The step requests an increase, but the configured maximum limits desired capacity to 22."
        },
        {
          "label": "At the cap, 22 instances provide 3,300 orders per minute, below the 3,600 demand.",
          "next": "scalein",
          "verdict": "best",
          "outcome": "The configured ceiling and its assumptions are visible.",
          "explain": "Demand needs 24 instances at the stated rate. The request for 26 is capped at 22, which yields 3,300 orders per minute only if those instances are ready and serving. That is 300 below the stated demand."
        }
      ]
    },
    "scalein": {
      "prompt": "Later, CPU is 18 percent. The profile minimum is 8. Its only scale-in rule is CPU below 25 percent. A separate scale-out rule is CPU above 75 percent. What explains a group that stays at 8?",
      "choices": [
        {
          "label": "The rule engine treats a false scale-out condition as a blocker, so the group keeps all 8 until CPU rises above 75 percent.",
          "verdict": "avoid",
          "outcome": "A rule for adding capacity is misread as a scale-in gate.",
          "explain": "Scale-out rules govern adding capacity. They do not become scale-in conditions. The stated minimum explains why the group stays at 8."
        },
        {
          "label": "CPU is below the 25 percent scale-in threshold, but the minimum is 8; the scale-out rule is separate.",
          "verdict": "best",
          "outcome": "The observed floor follows from the minimum setting.",
          "explain": "At 18 percent CPU the sole scale-in rule is true. The minimum prevents capacity falling below 8. A scale-out rule is not an additional condition that must be met for scale-in."
        }
      ]
    }
  }
}
```

## Minimums, maximums and the delay on the way down

Scaling out is fast and scaling in is slow, on purpose. Google Cloud's autoscaler ignores usage data from instances still inside their initialization period when it decides to add capacity, because a new instance that has not finished starting looks idle. The default initialization period is 60 seconds and the page recommends measuring the real startup time rather than trusting the default. For scale-in decisions the same documentation keeps a stabilization period, 10 minutes by default and configurable between 0 seconds and one hour, so the group holds capacity for the peak seen in that window instead of deleting instances the moment load dips.

AWS expresses the same idea through warmup and cooldown: desired capacity is what you want the group to have, and current capacity is what has finished warmup and is ready to serve. A policy that counts instances still warming up will believe the group is larger than it is.

Azure's rule logic adds one detail that catches people. Scale-out rules are evaluated for adding capacity: scaling out happens if any scale-out rule is met. Scale-in is evaluated against the scale-in rules: it happens only if all scale-in rules are met, and the minimum capacity still applies. A scale-out rule is not an extra scale-in condition. Adding capacity early is usually less risky than removing it too early. Google Cloud similarly calculates a recommendation per signal and selects the largest recommendation, which is conservative about removing capacity.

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

On the following Monday the group reaches 18 instances by 07:04 and is back to 6 by 10:30. Nobody opens a console to make that happen, and the afternoon is quiet on the invoice as well as on the graph. The team's next task is a capacity test that pushes past 2,400 orders per minute, because a maximum nobody has tested is a guess with a number attached.
