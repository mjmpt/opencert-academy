---
id: lpiweb-l-010
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-033.1
lang: en
title: Apply CSS with a readable and accessible cascade
summary: Distinguish inline, embedded, and external CSS while using syntax and comments that support accessible
  page presentation.
origin: ai-draft
sources:
- url: https://www.w3.org/Style/CSS/
  title: W3C Cascading Style Sheets
  checked: '2026-12-13'
  expect:
  - used for adding style
  - fonts, colors, spacing
- url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Styling_basics/Getting_started
  title: Getting started with CSS (MDN)
  checked: '2026-12-13'
  expect:
  - CSS rules
  - external stylesheet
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
A public library has a maintenance portal with inconsistent page colors and a small set of unreadable notices. Staff copied style declarations into several pages to meet a deadline. The support team now wants one maintainable visual baseline, a focused exception for a warning panel, and a way to confirm that the design remains usable when users enlarge text or use keyboard focus.
:::

## What you need to know

### CSS rule syntax

CSS describes presentation through rules. A style rule has a selector followed by a declaration block. The selector identifies the elements to match. A declaration has a property, a colon, a value, and a semicolon. Curly braces enclose declarations. Comments use `/*` and `*/` and can explain why a non-obvious choice exists. A comment does not affect the rendered style, but stale comments mislead maintainers, so update them with the rule.

```css
.notice {
  color: #172554;
  background-color: #e0f2fe;
}
```

Here `.notice` selects elements with the class `notice`; `color` and `background-color` are properties. CSS can be invalid at the declaration or rule level. A misspelled property or malformed value is ignored by the browser, while other valid declarations can still apply. Use browser developer tools to inspect matched rules and computed values rather than assuming every line in a stylesheet took effect.

### Three ways to apply CSS

An external stylesheet is a separate file linked from the document head with a `link` element and `rel="stylesheet"`. It is a practical default for shared site presentation because multiple pages can use the same rules. A browser can cache the file, and a maintainer can review the styles apart from content. The path must be correct, and a deployment must include the stylesheet with suitable content type and access controls.

An embedded stylesheet uses a `style` element in a document. It can suit a single page or a small self-contained demonstration, but repeated copies become hard to maintain. Inline CSS uses a `style` attribute on an element. It can express a local declaration, but distributing presentation across markup makes consistency, review, and overrides harder. Security policies may also restrict inline styles. The right method depends on scope and operational constraints, but shared site rules usually belong in an external file.

| Method | Where declarations live | Useful case | Maintenance concern |
|---|---|---|---|
| External | Separate `.css` file linked by HTML | Shared site or application styles | File path, loading, and version coordination |
| Embedded | `style` element in one document | One-page prototype or isolated page | Repeated rules drift across pages |
| Inline | Element `style` attribute | Narrow one-off value when policy permits | Markup mixes content and presentation |

### Cascade and inheritance at a high level

A page can receive declarations from several style sources and matching rules. The cascade determines which applicable declaration wins. Source, importance, layer, specificity, and order all matter in defined ways. For this lesson, avoid trying to repair a disagreement by adding a large number of inline declarations. Inspect the competing rules, identify why the current declaration wins, and make the narrowest maintainable correction. Inherited properties such as text color can flow from a parent to descendants, while many layout properties do not inherit in that manner.

The browser also applies user-agent styles. A heading, link, or button has useful baseline behavior before author CSS is added. Resetting every default can remove visual cues and interaction affordances. Start from semantic HTML, add deliberate author styles, and test the result. If the CSS fails to load, the document should remain understandable. Meaning and structure belong in HTML rather than being communicated only through visual decoration.

### Accessibility considerations

CSS can improve legibility and focus visibility, but it cannot repair missing semantics. Keep text contrast sufficient against its background. Do not indicate state only by color; pair color with text, an icon with an accessible name, or another perceivable cue. Preserve visible keyboard focus for links and controls. Avoid removing outlines without replacing them with an equally visible indicator. Let content reflow when text is enlarged or the viewport narrows. Fixed heights, clipped overflow, and tiny text can hide essential information.

Do not use CSS to make the visual order contradict the reading and keyboard order without a strong reason. A layout that looks correct to a mouse user can be confusing when navigated by keyboard or assistive technology. Test actual interactions, including hover, focus, visited links, disabled controls, and error messages. Review prefers-reduced-motion behavior when animations communicate or attract attention. CSS changes presentation; the underlying control semantics and accessible names still come from the document and its APIs.

## How it works in practice

The library portal has three pages. The maintainer removes copied rules and creates a shared stylesheet. Each page links it in the document head. A warning panel gets a class instead of a one-off style attribute. The heading and link colors are checked against the backgrounds, and keyboard focus remains visible.

```html
<head>
  <meta charset="utf-8">
  <title>Maintenance portal</title>
  <link rel="stylesheet" href="/assets/portal.css">
</head>
<body>
  <main>
    <h1>Planned maintenance</h1>
    <p class="notice">The catalog will be unavailable from 20:00 to 20:30.</p>
    <a href="/status">Check service status</a>
  </main>
</body>
```

```css
/* Shared defaults for readable portal pages. */
body {
  color: #1f2937;
  background-color: #ffffff;
  font-family: system-ui, sans-serif;
  line-height: 1.5;
}

.notice {
  color: #172554;
  background-color: #dbeafe;
  border-inline-start: 0.25rem solid #1d4ed8;
  padding: 1rem;
}

a:focus-visible {
  outline: 0.2rem solid #7c2d12;
  outline-offset: 0.2rem;
}
```

The stylesheet groups shared defaults and an intentional exception. The comment describes the purpose, not every property. The warning has both wording and visual styling, so meaning is not encoded by blue alone. `border-inline-start` follows text direction, which is preferable to assuming that every reader uses left-to-right text. The focus rule makes keyboard location visible. The exact colors still require contrast testing against the rendered backgrounds.

The maintainer checks the Network panel for a successful stylesheet response and inspects computed styles on the notice. Then the team tests zoom, keyboard navigation, and a narrow viewport. At high zoom, the text should wrap without horizontal scrolling for ordinary content, and the notice should grow with its text rather than clipping it. A screenshot is not enough: test focus movement and confirm the status link remains usable when focus is on it.

During review, compare the cost of each application method. If the warning appears on every page, place its class in the external file. If a demonstration uses one isolated style rule, embedded CSS may be clear. Avoid silently adding a `style` attribute to production content because future maintainers will not know whether it is an exception or an accidental override. Record the reason when a narrow exception is necessary.

A stylesheet can fail because of a bad path, a response error, a restrictive content security policy, or malformed CSS. Diagnose each separately. First verify that the browser requested the expected URL and received the file. Then inspect console errors and computed rules. If the stylesheet is blocked, the page still needs understandable headings, links, and form labels. This separation is useful in outage handling: restoring the style file should not be confused with repairing content or a broken server action.

:::predict Evidence: the library has three pages, the shared `/assets/portal.css` request succeeds, copied declarations drift between pages, and keyboard focus must stay visible. Which repair should be reviewed first?
Answer: move shared presentation into the external stylesheet, keep the warning as a semantic class-based exception, then verify computed styles, contrast, zoom, and focus in the browser.
:::

:::warning Common pitfalls
- **Mixing property and value order.** Write `property: value;` inside a declaration block.
- **Duplicating shared rules in page markup.** Move reusable rules to one external stylesheet.
- **Treating comments as CSS declarations.** Enclose explanatory text in `/* ... */`.
- **Removing keyboard outlines without a replacement.** Preserve a visible focus treatment.
- **Using color as the only state cue.** Add text or another perceivable indicator.
- **Assuming CSS creates semantics.** Put document structure and meaning in HTML.
:::

:::exam-lens Exam focus
- Recognize a selector, declaration block, property, value, and CSS comment.
- Compare external, embedded, and inline application methods.
- Explain why CSS presentation must preserve contrast and keyboard focus.
- Diagnose a missing style by checking file loading and the browser's computed rules.
:::

## Summary

- CSS rules match elements and assign presentation properties and values.
- External files suit shared styles, while embedded and inline methods have narrower uses.
- The cascade resolves competing declarations, so inspect the winning rule before overriding it.
- Accessible styling keeps focus visible, supports readable contrast, and preserves meaning in the HTML.
