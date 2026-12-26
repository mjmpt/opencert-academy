---
id: lpiweb-l-009
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-032.4
lang: en
title: Build a reliable service request form
summary: Choose form controls, names, labels, validation, and submission behavior for a small service
  request workflow.
origin: ai-draft
sources:
- url: https://html.spec.whatwg.org/multipage/forms.html
  title: HTML Standard, Forms
  checked: '2026-12-13'
  expect:
  - A form is a component of a web page that has form controls
  - To label a control, the label element is used
- url: https://www.w3.org/WAI/tutorials/forms/
  title: W3C WAI Forms Tutorial
  checked: '2026-12-13'
  expect:
  - Labeling Controls
  - Grouping Controls
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional internet provider receives hundreds of installation requests through a shared mailbox. Staff cannot tell which building a request concerns, and callers often omit a usable contact method. The web team must collect only the details dispatch needs, make controls understandable to keyboard and screen reader users, and send a predictable set of named values to the server.
:::

## What you need to know

### Form structure and the submission contract

An HTML form groups interactive controls and defines how their submitted data is sent. A form does not create a database record by itself. The server must receive the request, validate it, apply authorization and business rules, and persist or route the data. HTML supplies a browser interface and a standard submission mechanism. JavaScript may improve feedback, but a working basic form should not depend on script for its essential operation.

The `action` attribute identifies the destination URL. The `method` attribute selects a submission method. For an ordinary data-changing request, `method="post"` is a common choice. A GET form puts successful control values in the URL query, which can suit searches and filters. Query values may appear in browser history, logs, copied links, and analytics, so avoid GET for secrets or private details. The method is not a security boundary. Server code still validates every value and protects sensitive actions.

### Controls, names, and values

Choose a control that matches the value. A text input is suitable for a building identifier. `type="email"` gives the browser a useful input mode and basic validity check for an email-shaped value. It does not prove that the mailbox exists. `type="tel"` can request a telephone-friendly keyboard on some devices, but telephone formats vary by region, so do not impose an unsuitable pattern.

A successful control generally needs a `name`. When a form is submitted, the browser sends name and value pairs for eligible controls. A `label` associates explanatory text with a control. Wrapping the control in its label is one way to create that association. An explicit `for` attribute that matches the control's `id` is another. Placeholder text is a hint, not a substitute for a persistent label. A placeholder can disappear after typing and may have low contrast.

Use `required` for a field that must be present. Use `minlength`, `maxlength`, `min`, or `max` only when those rules reflect the service's actual requirements. Client-side constraints improve the interaction but can be bypassed. The server must repeat important validation because an HTTP client can send values without using the page. Tell users what to correct in text, keep the message near the relevant field, and do not rely on color alone.

### Group related choices

Radio buttons represent one selection from a set. Give related radio controls the same `name` so the browser treats them as a group, and use distinct `value` values. Place the group in `fieldset` and identify it with `legend`. Checkboxes represent independent selections. A checkbox group may allow none, one, or several choices depending on the service rule. Do not use several same-named checkboxes when the receiver expects only one value unless the server contract explicitly handles multiple values.

Buttons also have behavior. A submit button submits its form. A button with `type="button"` does not submit by default and is useful for a scripted action. Be explicit about type when a button is inside a form, because an omitted type can make it a submit button. A reset button restores initial values and can discard work, so include one only when there is a clear user need.

### Accessibility is part of correctness

A visible label gives people a stable name for a control. It also enlarges the clickable target when it is associated with a checkbox or radio control. Instructions should explain a required format before the user submits. A group legend communicates context that a standalone option label cannot provide. Keep visual order, DOM order, and keyboard order aligned. After submission, provide a clear success message or an error summary with links or focus guidance that helps the user reach invalid fields.

| Need | Suitable markup | Important limit |
|---|---|---|
| One line of free text | `input` with a suitable type and name | Server validates meaning and length |
| One selection from several | Same-name radio inputs in a fieldset | Distinct values identify each choice |
| Independent selections | Checkboxes with meaningful values | Receiver must handle multiple values |
| Longer explanation | `textarea` with label and name | Do not use placeholder as the only instruction |
| Submit request | Submit button in the form | Server must authenticate or authorize as needed |

## How it works in practice

Dispatch asks for a site code, contact email, installation window, and optional access constraints. The operations lead confirms that a caller must choose one window, while access notes are optional. The team creates a minimal form and agrees on names with the receiving endpoint before styling it.

```html
<form action="/service-requests" method="post">
  <p>
    <label for="site-code">Building site code</label>
    <input id="site-code" name="site_code" required maxlength="24">
  </p>
  <p>
    <label for="contact-email">Contact email</label>
    <input id="contact-email" name="contact_email" type="email" required>
  </p>
  <fieldset>
    <legend>Preferred installation window</legend>
    <label><input type="radio" name="window" value="morning" required> Morning</label>
    <label><input type="radio" name="window" value="afternoon"> Afternoon</label>
    <label><input type="radio" name="window" value="evening"> Evening</label>
  </fieldset>
  <p>
    <label for="access-notes">Access constraints (optional)</label>
    <textarea id="access-notes" name="access_notes" rows="4" maxlength="500"></textarea>
  </p>
  <button type="submit">Send installation request</button>
</form>
```

The labels have stable text and are associated with their controls. The radio group uses one name and distinct values, so the submitted request contains one chosen window. The optional notes field has a clear label and a limit that the server should also enforce. The form does not claim that email syntax proves deliverability. Dispatch can send a confirmation message separately.

In review, inspect the data contract. The endpoint should expect `site_code`, `contact_email`, `window`, and optionally `access_notes`. Confirm whether the route is protected against spam and whether the request contains personal information that requires restricted logging. A POST request does not automatically prevent cross-site request forgery or abuse. Those protections belong to the application architecture. Avoid exposing submitted values in a redirect URL or an error page.

Next test the form without a mouse. Tab should reach each control in a sensible order. Space should operate the radio option and checkboxes. Screen reader output should announce each control's label and the radio group legend. Submit with required values absent and confirm that the browser identifies a missing field. Then submit deliberately malformed data directly to a test endpoint to verify server-side checks. Browser validation is useful, but it is not the final authority.

When a request fails validation on the server, preserve safe values where practical and return concise field-level guidance. Do not silently erase the entire form. Avoid echoing raw user input into HTML without output encoding. A safe response can state that the site code is unknown and invite the user to check it, without reflecting an untrusted string as markup. If a form has sensitive fields, review how the application logs request bodies and how long those logs remain available.

:::predict Evidence: dispatch requires a site code, contact email, exactly one installation window, and optional access notes; the current draft has placeholder-only prompts and two controls without `name`. What must be corrected before the endpoint contract can be tested?
Answer: associate persistent labels with every control, add contract-matching `name` values, group the window radios under one shared name with distinct values, and keep server validation authoritative.
:::

:::warning Common pitfalls
- **Using placeholder text as the only label.** Add a visible `label` associated with the control.
- **Leaving out `name`.** Give every submitted control a name that matches the server contract.
- **Treating `required` as server validation.** Repeat security and business checks on the server.
- **Giving radio buttons different names.** Use one shared name for a single-choice group and different values.
- **Putting private details in a GET request.** Use an appropriate submission design and protect the endpoint.
- **Relying only on color for errors.** Provide text that identifies the field and the correction.
:::

:::exam-lens Exam focus
- Match text, email, radio, checkbox, and textarea controls to the data being collected.
- Explain how `action`, `method`, `name`, and `value` affect a form submission.
- Distinguish browser validation from server-side validation.
- Use labels and fieldset legends to expose control purpose and group context.
:::

## Summary

- A form defines an interface and a submission contract, while the server performs authoritative processing.
- Named successful controls contribute values to the submitted request.
- Labels, instructions, and legends help users understand and operate controls.
- Native validation improves usability but does not replace server checks.
