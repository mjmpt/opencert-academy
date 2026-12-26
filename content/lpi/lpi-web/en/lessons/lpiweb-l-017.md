---
id: lpiweb-l-017
exam: lpi-web
objective_ids:
- lpi-web-034.4
lang: en
title: Updating a page through DOM events
summary: Connect browser events to deliberate DOM updates while preserving accessible, safe page behavior.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/API/Document_Object_Model
  title: Document Object Model (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - change the document's structure, style, or content
- url: https://developer.mozilla.org/en-US/docs/Web/API/EventTarget/addEventListener
  title: EventTarget addEventListener method (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - sets up a function that will be called whenever the specified event is delivered to the target
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: 1.0 (objectives version 1.0.0)
---

:::brief Scenario
A community clinic maintains a web page showing whether a vaccination appointment slot is open. Staff currently edit a status label in the HTML whenever a slot changes. The service desk asks for a small client-side control that updates the label and its visual state when an authorized staff member selects a new status. The page must remain understandable when JavaScript fails and must not turn staff input into executable markup.
:::

## What you need to know

### The DOM is the page as objects

A browser parses HTML and exposes a document object model, or DOM. It is a tree of nodes and objects representing the document. JavaScript can find a node, inspect its properties, and request changes to its text, attributes, or style-related classes. The DOM is a browser interface. It is not the same thing as the original HTML source file, and changing a DOM node does not automatically rewrite that source file on the server.

A script commonly selects an element with `document.querySelector()`. A selector such as `#slot-status` targets the element with that ID. The method returns the first matching element, or `null` when no element matches. Treat that nullable result deliberately. A script may run on another page that does not contain the control, or a template edit may rename it. Checking before use turns an opaque exception into a controlled decision.

The DOM API separates content from behavior. HTML establishes the initial status and controls. JavaScript adds behavior after the document is available. CSS defines the appearance of state classes. This division helps an operator locate the defect: incorrect initial content belongs in markup, a missed interaction belongs in event logic, and an unreadable state belongs in styling.

### Events describe user or browser activity

An event is an object describing something that happened, such as a button click, a form submission, or a selected value changing. An event target is the object on which a listener is registered. `addEventListener()` registers a callback on an event target. The callback runs when that target receives the named event. A target may have more than one listener, which makes the method easier to compose than assigning one `onclick` property.

For a select control, the `change` event is useful when the selected value has changed. For a button action, `click` communicates the user action. Choose the event that matches the control and task. Do not register an event handler by writing a string of JavaScript into an HTML attribute when an external script can attach a listener. Keeping behavior in script makes review and maintenance easier.

Events can bubble from a descendant to an ancestor. This permits event delegation: one listener on a parent can handle events from multiple children. For a small form, a listener on the form itself is often a reasonable place to process submission. Avoid registering the same listener repeatedly each time a component is refreshed. Duplicate registration can cause one user action to run the callback multiple times.

### Content, attributes, and classes have different uses

Use `textContent` when placing plain text into an element. It treats the supplied value as text. By contrast, `innerHTML` parses a string as markup. If the string contains untrusted content, parsing it as markup can create an injection risk. For a status message assembled from a control value, text is the intended output.

Attributes configure an element in the document, while properties expose current object state. For example, an input's current `value` property is the value the user selected or entered. The original HTML `value` attribute may represent an initial value and can differ after interaction. Read the current property when responding to an event.

Classes are a useful boundary between behavior and presentation. `classList.add()`, `remove()`, and `toggle()` change class membership. A stylesheet can then map a class such as `is-open` to a color or icon. This is often clearer than setting several inline style properties in JavaScript. Keep the text label meaningful because color alone is not enough to convey status to users who cannot distinguish the colors.

### Initial HTML remains important

A page should contain a sensible initial state before the script runs. The script can enhance the page when it loads, but the label should not start as a blank element that only becomes meaningful after JavaScript succeeds. Include a helpful initial value and use semantic controls, labels, and headings. This makes the page more resilient to delayed or unavailable scripts and provides context to assistive technology.

The `defer` attribute on an external script allows the browser to download the script while parsing the document and execute it after parsing completes. Alternatively, place the script after the relevant markup. Either approach can ensure the target elements exist when the script queries them. A null check still protects against markup changes and partial pages.

## How it works in practice

The clinic page contains a select control and a status region. The select options use fixed values, so the script does not need to trust arbitrary free-form text. The status text is updated through `textContent`, and a class indicates whether appointments are available.

```html
<label for="slot-choice">Appointment status</label>
<select id="slot-choice">
  <option value="open">Open</option>
  <option value="full">Fully booked</option>
</select>
<p id="slot-status" class="status">Open</p>
<script src="status.js" defer></script>
```

```js
const choice = document.querySelector("#slot-choice");
const status = document.querySelector("#slot-status");

if (choice && status) {
  choice.addEventListener("change", (event) => {
    const selected = event.currentTarget.value;
    const isOpen = selected === "open";

    status.textContent = isOpen ? "Open" : "Fully booked";
    status.classList.toggle("is-open", isOpen);
    status.classList.toggle("is-full", !isOpen);
  });
}
```

The listener reads `currentTarget`, the element on which this callback was registered. It does not depend on a particular child of the event target. The code maps the select's known values to fixed display text. That choice avoids interpreting a user-controlled string as HTML. The CSS can distinguish the classes while the text still carries the actual meaning.

```css
.status.is-open { color: #155724; }
.status.is-full { color: #6b1f1f; }
```

Test both paths. Select Open and check that the text and class agree. Select Fully booked and check the reverse. Also inspect the page before changing the control. If no status element exists, the guard prevents a null-reference exception, but the missing markup should still be corrected. Browser developer tools help verify the actual DOM and see script errors. A test should check both the visible message and the relevant class, since a class-only update can leave stale text.

If status values later come from a server, validate them against an allowed set before mapping them to labels. The interface should not assume any network response is valid merely because the endpoint is internal. If the server can update the status concurrently, explain whether the select represents a saved value or only a local preview. A client-side DOM change does not persist data to a server by itself.

## Comparison

| Technique | Appropriate use | Operational concern |
|---|---|---|
| `textContent` | Display a plain status label | Does not interpret markup |
| `innerHTML` | Insert a deliberately constructed HTML fragment | Untrusted strings can become markup |
| `classList` | Add or remove a presentation state | Keep meaningful text for users |
| Inline event attribute | Small demonstration only | Couples behavior to markup and complicates review |
| `addEventListener()` | Register an event callback in script | Avoid registering duplicates during rerenders |

### Worked diagnostic: the label and state class must agree

The appointment selector changes from `open` to `full`. The listener reads `event.currentTarget.value`, writes `Fully booked` with `textContent`, removes `is-open`, and adds `is-full`. A browser check finds the text updated but the green open styling remains. That evidence narrows the defect to class-state handling, not event registration or value selection. Verify both class toggles on each path and check the initial markup before any change event. Keep the text label as well as color so the state remains understandable without color perception. If a later API supplies a status string, validate it against the allowed values before mapping it to display text; do not insert arbitrary values through `innerHTML`.

:::predict After selecting `full`, the status text reads `Fully booked`, but the element still has class `is-open` and no `is-full`. What should the next test inspect?
Inspect the `classList.toggle` calls and assert both class memberships for the `full` and `open` paths, including the initial state. The event and text update already occurred, so the remaining mismatch is the presentation-state class. Keep the label meaningful and use `textContent` for plain status text.
:::

```oca-lab
{
  "id": "lpiweb-l-017-keep-dom-status-safe-and-consistent",
  "type": "branch",
  "title": "Keep the appointment status safe and consistent",
  "prompt": "Use the live select value and verify text plus class state.",
  "trademark": "Illustrative browser DOM exercise based on web platform APIs.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The select contains fixed values `open` and `full`. A change handler must show the selected status. Which update preserves the value as plain text?",
      "choices": [
        {"label": "Map `event.currentTarget.value` to a fixed label and assign it to `status.textContent`.", "verdict": "best", "outcome": "The listener reads the current control and the browser displays the label as text.", "explain": "This does not parse the value as markup.", "next": "second"},
        {"label": "Read the original `value` attribute and insert the value with `innerHTML`.", "verdict": "avoid", "outcome": "The original attribute may not track the live choice, and innerHTML parses markup.", "explain": "Use the live property and textContent for a plain label."},
        {"label": "Change only the status color and leave the text as Open.", "verdict": "avoid", "outcome": "A person selecting full still sees stale text, and color alone is not a sufficient status label.", "explain": "Update text and presentation state together."}
      ]
    },
    "second": {
      "prompt": "The full choice updates the label to `Fully booked`. Which follow-up assertion checks the complete state change?",
      "choices": [
        {"label": "Check `textContent`, confirm `is-full` is present and `is-open` absent, then reverse those checks for open.", "verdict": "best", "outcome": "The test verifies both the accessible text and the matching class for each state.", "explain": "Checking only text or only class can miss a partially updated DOM."},
        {"label": "Check only that the click or change callback ran once.", "verdict": "avoid", "outcome": "A callback can run while updating the wrong node or leaving stale state.", "explain": "Assert the user-visible result and relevant class membership."},
        {"label": "Remove the guard for missing elements because the normal page contains them.", "verdict": "avoid", "outcome": "Partial markup or script timing can still leave a query result null.", "explain": "Keep the guard and test that the required page markup exists."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Selecting a missing element and assuming it exists.** Check the result or correct script timing, then investigate unexpected missing markup.
- **Reading the original attribute instead of the current control value.** Use the live element property when handling user changes.
- **Using `innerHTML` for a status string.** Use `textContent` for plain text and avoid turning values into markup.
- **Changing only the color.** Update a visible text label as well, so the state is not conveyed by color alone.
- **Attaching a listener on every refresh.** Register it once or remove the old listener as part of component teardown.
- **Assuming the DOM update saves the status remotely.** A browser-side change only affects the current document unless a separate request persists it.
:::

:::exam-lens Exam focus
- Explain that the DOM represents a document as nodes that scripts can inspect and change.
- Choose an event appropriate to the user's control, such as `change` for a changed selection.
- Use `addEventListener()` to connect an event to a callback.
- Distinguish text updates, attribute changes, and class changes.
- Recognize why `textContent` is suitable for plain text and safer than parsing untrusted markup.
:::

## Summary

- JavaScript interacts with the page through the DOM object tree.
- Event listeners connect browser activity to callback code.
- Read current control properties when handling interaction.
- Use text and classes for clear, maintainable state updates.
- A DOM change alone does not save data on a server.
