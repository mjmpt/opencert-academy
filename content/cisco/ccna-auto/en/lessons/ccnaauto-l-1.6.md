---
id: ccnaauto-l-1.6
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-1.6]
title: "Use MVC and Observer patterns to separate responsibilities"
summary: "An operations dashboard shows device inventory and health events."
scenario: "An operations dashboard shows device inventory and health events. A new requirement adds a filtered view and sends a notification when a site loses connectivity. The team wants to add both features without mixing display code, network state, and event delivery."
sources:
  - url: https://developer.cisco.com/site/svm/documents/svm-ios-framework/
    title: "Cisco StadiumVision Mobile iOS framework"
    checked: 2026-12-19
    expect: ["Model View Controller (MVC) design pattern separates aspects", "Model, View and Controller"]
  - url: https://www.cisco.com/c/en/us/td/docs/cloud-systems-management/network-automation-and-management/Catalyst-Center-Platform-Documentation/3-3-x/user-guide/cisco-catalyst-center-platform-ug-3-3-x/b-dnac-platform-ug-3-3-x-chapter-0111/t_work_with_event_notifications.html
    title: "Configure event notifications, Cisco Catalyst Center Platform 3.3.x"
    checked: 2026-12-23
    expect: ["event notification", "webhook"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An operations dashboard shows device inventory and health events. A new requirement adds a filtered view and sends a notification when a site loses connectivity. The team wants both features without mixing display code, network state, and event delivery. Separating these responsibilities makes the change easier to test and less likely to break another consumer of the same inventory.
:::

## What you need to know
### MVC divides an application's user interface roles
Model-View-Controller (MVC) is a design pattern that separates an application's data and rules from its presentation and the input-handling logic. The model represents the application state and operations on it. The view presents information to a user. The controller handles user input or coordinates an action that updates the model and chooses what the view should display.

The separation allows multiple views to use the same model. An inventory model might provide device name, site, and reachability. A table view can show all records, while a site view filters them. The views should not each maintain a separate copy of the authoritative state. Otherwise, a device update can appear in one screen and remain stale in another.

MVC is a way to organize responsibilities, not a required three-process deployment. In a small application, the parts may be modules or classes inside one program. Frameworks may use different names or assign details differently. The useful question is which code owns state, which code renders it, and which code reacts to user actions. Keep API calls and device changes behind clear interfaces so a view does not send configuration directly when a button is clicked.

MVC improves reuse and testability when boundaries are real. A model can be tested using input records without launching a graphical interface. A view can be checked with known model data. A controller can be tested for routing an action to the right operation. If all three layers share mutable variables and call each other arbitrarily, the pattern's name alone does not provide isolation.

### Observer separates an event source from its listeners
The Observer pattern connects a publisher or subject to one or more observers. Observers register interest in an event or state change. When that event occurs, the source notifies the observers. The publisher does not need to hard-code every action that a consumer will take. A monitoring component might notify a dashboard, a ticketing adapter, and an audit logger when a device changes state.

This pattern is useful when consumers can change independently of the component that detects an event. Adding a new notification listener should not require rewriting the source's core state logic. In platform APIs, subscription and notification mechanisms often implement an Observer-like relationship. A consumer registers a callback or notification endpoint, and the platform sends information when a selected event occurs.

Observer also creates operational questions. A listener can be unavailable, slow, or incorrectly configured. The source and listener need a defined event shape, delivery expectation, retry behavior, and way to detect gaps. Do not assume that receiving a notification proves the underlying device is still in the same state when the handler runs. The listener may need to query current state before taking action.

Synchronous notification calls listeners during the publisher's operation. A slow listener can delay the publisher or other listeners. Asynchronous delivery queues or sends a notification separately, which can reduce coupling in time but introduces delivery delay and duplicate or out-of-order events. The application must decide whether to retry, deduplicate, acknowledge, or reconcile state. The pattern describes who communicates; it does not by itself guarantee reliable event processing.

| Pattern | Main roles | Useful outcome | Design concern |
| --- | --- | --- | --- |
| MVC | Model, view, controller | Separate state, presentation, and input handling | Layers can become tightly coupled if they share state without clear interfaces |
| Observer | Publisher or subject, observers or listeners | Notify multiple consumers when an event occurs | Slow or unavailable listeners and duplicate or delayed events need handling |

### Patterns solve different design problems
MVC organizes a user-facing application into responsibilities. Observer coordinates notifications between a source and interested consumers. They can appear together. A controller may subscribe to a model event and update the view when a device state changes. A dashboard can also publish user actions to a controller, which asks a service to update the model.

Do not use Observer merely to avoid deciding where a function belongs. A direct function call is easier to understand when there is one known caller and no need for dynamic subscriptions. Observer becomes more useful when listeners register independently or the source should not know each consumer. Conversely, do not make a view responsible for event delivery, authentication, and device configuration simply because a framework makes it possible.

### Make ownership and failure visible
Document who owns authoritative device state, who can change it, which events are emitted, and what the listener may do. Keep read-only notifications separate from commands that modify the network. A connectivity event may be informational. A handler that automatically changes routing requires stronger authorization, safeguards, idempotency, and audit evidence.

When a listener fails, consider whether the event can be replayed or whether the system must reconcile current state. When a view fails to render, that should not corrupt the model. When the controller rejects an action, the user should receive a clear result and the model should remain consistent. These failure boundaries help the team decide where to log, retry, and test.

## How it works in practice
For the dashboard, keep a model object for the current inventory, a view that formats it, and a controller that coordinates user filters. A separate event source can notify listeners about state changes. A small Python example illustrates the observer relationship without tying it to a Cisco product API:

```python
class EventSource:
    def __init__(self):
        self.listeners = []

    def subscribe(self, listener):
        self.listeners.append(listener)

    def publish(self, event):
        for listener in self.listeners:
            listener(event)

def write_audit_entry(event):
    print("audit:", event["device"], event["state"])

events = EventSource()
events.subscribe(write_audit_entry)
events.publish({"device": "edge-07", "state": "unreachable"})
```

In a real integration, validate the event schema before passing it to listeners. Define whether a listener exception stops delivery to later listeners. If events arrive asynchronously, record an event identifier and processing result so retries can avoid duplicate side effects. Keep event handlers narrow. A handler can create an alert or enqueue an approved workflow, while a separate guarded process performs any network change.

Test each boundary with a separate goal. Check that the model represents inventory correctly. Verify that a view renders a model fixture. Confirm that a controller applies a filter without changing unrelated state. Test that the publisher notifies registered listeners. In an integration environment, confirm that the platform subscription sends an event with the documented fields. Include an unavailable listener and a repeated event if those conditions affect the operational response.

:::warning Common pitfalls
- Treating MVC as three separate servers. It is a responsibility pattern and can exist inside one process.
- Letting every view keep its own inventory copy. Share an authoritative model or refresh through a defined service.
- Making a controller or view perform hidden configuration changes. Keep write operations explicit and guarded.
- Assuming an Observer notification is current, ordered, or delivered exactly once. Confirm platform guarantees and handle gaps or duplicates.
- Using Observer for one fixed function call. A direct call may be simpler when consumers do not register independently.
- Allowing one failing listener to silently prevent required audit or alert delivery. Define and test failure handling.
:::

:::exam-lens Exam focus
- Identify the model, view, and controller responsibilities in a user-facing workflow.
- Explain why MVC can let different views reuse the same application state.
- Identify a publisher and its observers in an event-notification workflow.
- Compare the decoupling benefits with delivery, ordering, and listener-failure concerns.
:::

:::predict The dashboard's filtered inventory view shows the latest model state, but the event subscriber reports two identical `site-unreachable` notifications for `branch-14`; which responsibilities should handle the display and duplicate event separately?
The view should render the model state selected through the controller, while the event handling path should identify or tolerate repeated notifications using the event identity or documented delivery behavior. A duplicate notification is not evidence that the view owns event delivery or that the model should be copied into a second store.
:::

## Summary
- MVC separates application state, presentation, and input coordination.
- Observer lets an event source notify registered consumers without hard-coding every consumer action.
- The patterns address different problems and can be used together.
- Notifications do not automatically guarantee delivery, ordering, or current device state.
- Keep network changes explicit and test each responsibility at its boundary.
