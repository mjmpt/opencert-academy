---
id: soa-l-2.1b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-2.1]
lang: en
title: "Scheduled and predictive scaling for known demand"
summary: "Scheduled actions for known events, predictive scaling for daily and weekly patterns, and how they combine with dynamic policies."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-08
    expect: ["scheduled scaling", "recurrence"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-predictive-scaling.html
    title: "Predictive scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-08
    expect: ["predictive scaling", "forecast"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A ticketing company sells seats for a concert every Thursday at 12:00 local time. Traffic jumps tenfold within five minutes, and the reactive policy on the booking tier needs about ten minutes to add enough capacity. Last Thursday the queue stalled for eight minutes. The change ticket asks you to add capacity before the sale starts, keep the reactive policy for surprises, and make sure the group returns to its normal size after the sale. The team also wants the group to learn the normal weekday pattern without someone editing it each week.
:::

## What you need to know

### Why reactive scaling is not enough

A target tracking or step policy reacts to a metric that has already changed. The group needs time to see the metric, decide, launch instances, wait for the warm-up, and then bring the metric down. For a gradual rise in load, that is fine. For a sudden spike at a known time, the users arrive before the capacity does. Scheduled and predictive scaling solve this by changing capacity before the metric moves.

### Scheduled scaling

A **scheduled action** changes the minimum, maximum or desired capacity of a group at a fixed time. You can run it once, or on a **recurrence** defined by a cron-style expression. Each scheduled action stores the new values. When the action runs, the group moves to those values, and any dynamic policy still works inside the new limits.

Scheduled actions suit events you already know: a sale, a batch window, a month-end report, a maintenance window in which you want the minimum lower. They do not learn anything. If the event moves, you must change the schedule.

Two details matter in exams and in practice:

- A scheduled action sets values, so it can lower the minimum as well as raise it. Plan the return to normal. A scheduled action at 18:00 that sets the minimum to 20 should be paired with one at 22:00 that sets it back to 4.
- Time zones matter. Set the time zone of the schedule to the business time zone, or the sale starts at the wrong hour.

### Predictive scaling

**Predictive scaling** uses machine learning on the history of a metric, usually CPU or request count, to forecast the load for the next period. It then schedules capacity changes ahead of the forecast. Predictive scaling needs historical data. A new group with no history does not get useful forecasts until the pattern has been observed over days or weeks.

The documentation describes how to evaluate a predictive scaling policy before you rely on it, and how to override the forecast when you know better. Compare the forecast with the real need for a week or two, then rely on it when the forecast matches the pattern you expect.

Predictive scaling is well suited to repeating daily and weekly patterns, such as a business application that is busy on weekday mornings. It is less suited to one-off events. Use a scheduled action for those.

### Combining the three approaches

A mature group uses several layers at once:

- **Predictive scaling** for the normal daily and weekly curve.
- **Scheduled actions** for known exceptions, such as a sale or a launch.
- **A dynamic policy** (target tracking) for anything nobody predicted.

The layers work together because every scaling action respects the group's minimum and maximum. A scheduled action can raise the minimum for the sale, and the dynamic policy then adds more above that floor if the demand is higher than planned.

### Comparing the approaches

| Approach | Trigger | Learns from data | Best for |
|---|---|---|---|
| Target tracking | A metric crosses a target | No | Unpredicted changes |
| Scheduled action | A fixed time | No | Known events with a date and time |
| Predictive scaling | A forecast | Yes | Repeating daily and weekly patterns |

## How it works in practice

The ticketing booking tier is `booking-tier`. The plan has three parts. Before the sale, a scheduled action raises the minimum to 30 instances at 11:30 and sets the desired capacity to 30. After the sale, a second action lowers the minimum back to 6 at 14:00. The target tracking policy remains active the whole time.

With the AWS CLI v2:

```bash
aws autoscaling put-scheduled-update-group-action \
  --auto-scaling-group-name booking-tier \
  --scheduled-action-name thursday-sale-up \
  --recurrence "30 11 * * 4" \
  --time-zone "Europe/Madrid" \
  --min-size 30 --max-size 40 --desired-capacity 30

aws autoscaling put-scheduled-update-group-action \
  --auto-scaling-group-name booking-tier \
  --scheduled-action-name thursday-sale-down \
  --recurrence "0 14 * * 4" \
  --time-zone "Europe/Madrid" \
  --min-size 6 --max-size 40
```

The `--recurrence` value is a cron expression with five fields: minute, hour, day of month, month, and day of week. Check the day-of-week numbering in the CLI reference before you apply it. The second action does not set the desired capacity, so the group moves down to the new minimum only when the metrics allow it.

Verify the schedule with `aws autoscaling describe-scheduled-actions --auto-scaling-group-name booking-tier`. Then review the group's activity history on the Thursday after the change, and compare the actual start time with the planned 12:00 sale.

For the weekly pattern, the team creates a predictive scaling policy and reviews its forecast for two weeks. The forecast shows capacity rising on weekday mornings before the users arrive. Once the team trusts the forecast, the policy stays on, and the target tracking policy remains for surprises.

### Pitfalls of the schedule

The scheduled action must finish before the sale. Thirty instances take time to boot and to pass health checks. Start the action earlier than the sale by the boot and warm-up time, not at the sale time itself. The 30-minute lead in the example covers a boot time of about ten minutes plus the health check window.


## Reading the sale-day evidence

At 11:52 on Thursday, the booking service has 18 healthy instances and a target tracking policy that usually adds four instances after sustained CPU demand. The calendar record says the sale opens at noon, but the scaling activity log shows the group did not begin adding capacity until 12:07 last week. Average CPU reached 86 percent at 12:03, and the queue depth peaked four minutes later. These timestamps support a capacity timing problem. They do not prove that the launch schedule was the only cause. A deployment at 11:55 could also have consumed capacity, and an unhealthy target group could have made healthy instances appear unavailable.

Compare the explanations against evidence before changing the policy. The deployment record shows no release between 11:40 and 12:20. The load balancer target health log shows all registered targets healthy before the sale. The scaling activity history records the first desired-capacity increase only after the CPU threshold was crossed. That makes late reactive action the strongest explanation. The known event should have a scheduled capacity increase before noon, with a matching reduction after the sale. The reactive policy remains useful for demand above the forecast. Predictive scaling is relevant only if historical data shows a recurring pattern with enough stable observations. It should not be treated as a substitute for scheduling a one-off event whose time is already known.

The operator should check minimum, maximum, and desired capacity together. Raising desired capacity above the maximum does not create the intended headroom. The schedule must use the Auto Scaling group’s configured time zone and account for daylight saving changes if local time is used. Record the expected start and end in the change ticket, then compare actual capacity and queue depth during the next sale. If the queue still grows while healthy capacity is available, investigate application throughput or downstream limits instead of increasing instances blindly.

:::predict At 11:52 the group has 18 healthy instances, the sale starts at noon, and last week reactive scaling began at 12:07; the release log is clear and target health stayed green. What should the operator change first?
Schedule the known capacity increase to complete before noon, confirm the group maximum allows it, and retain the reactive policy for demand beyond the planned level. The evidence isolates late reactive action as the immediate gap. A calendar-backed schedule addresses known demand while the existing dynamic policy still handles variation. Recheck queue depth and scaling activities during the next sale to test the diagnosis.
:::

:::warning Common pitfalls
1. **Scheduling the scale-up at the event time.** The instances arrive after the users. Start the action early enough to cover the boot and warm-up time.
2. **Forgetting the scale-down.** A raised minimum stays raised all week and costs money. Pair every scheduled increase with a decrease.
3. **Wrong time zone.** A schedule in UTC fires an hour away from a local event during daylight saving changes. Set the time zone explicitly.
4. **Turning on predictive scaling without history.** A new group has no pattern to learn. Review the forecast before you rely on it.
5. **Treating a scheduled action as a dynamic policy.** It does not react to demand. Keep a target tracking policy as the safety net.
:::

:::exam-lens Exam focus
- Create a scheduled action with a recurrence and a time zone, and set the minimum, maximum and desired capacity.
- Decide when a scheduled action is the right choice instead of a dynamic policy.
- Explain what predictive scaling forecasts, and why it needs historical data.
- Explain how a predictive scaling forecast is reviewed before the team relies on it.
- Combine predictive scaling, scheduled actions and dynamic policies in one design.
:::

## Summary

- Dynamic policies react to a metric. Scheduled and predictive scaling act before the metric moves.
- A scheduled action sets capacity at a fixed time, using a recurrence and a time zone.
- Predictive scaling forecasts repeating patterns from history. Review the forecast before you rely on it.
- Start scheduled scale-ups early enough to cover boot and warm-up time.
- Always pair a scheduled increase with a return to normal.
- Keep a dynamic policy as the safety net for demand nobody predicted.
