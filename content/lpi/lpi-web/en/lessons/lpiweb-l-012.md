---
id: lpiweb-l-012
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-033.3
lang: en
title: Choosing CSS properties and units for a readable service page
summary: Apply common typography, color, spacing, border, and sizing properties with units that behave predictably
  across screens.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Values_and_units
  title: CSS values and units (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - Relative length units
  - Root font-relative length units
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/box-sizing
  title: box-sizing (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - content-box
  - border-box
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/font-size
  title: font-size (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - Sets the size of the font
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/color
  title: color (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - sets the foreground color value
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
A public library launches a room-booking page that works on staff desktops but feels cramped on patron phones. The content team requests a wider form, readable labels, and clear separation between sections. The front-end administrator must choose properties and units that express those goals without fixing every dimension to one screen size.
:::

## What you need to know

### Declarations pair properties with values

CSS declarations name a property and a value, separated by a colon and terminated by a semicolon. A declaration block groups declarations between braces. Properties describe aspects such as text color, font size, border, padding, width, and display. Values can be keywords, numbers with units, colors, functions, or combinations defined for that property. A syntactically valid value still needs to make sense for the intended design.

For example, `color: #19324a` sets foreground text color, while `background-color: white` sets a background. `font-size: 1rem` controls text size. `margin` creates space outside an element's border, and `padding` creates space between its content and border. `border` draws an edge. Knowing which property controls which part avoids using a margin to create a colored interior or changing a parent's width to fix child spacing.

### Length units

CSS has absolute and relative length units. `px` is a CSS pixel and is useful for small, controlled details such as a one-pixel border. It is not necessarily one physical screen pixel. Relative units respond to a context. `em` is relative to the computed font size of the element for many properties, while `rem` is relative to the root element's font size. Percentages are resolved according to the property's definition and the relevant containing context. Viewport units such as `vw` relate to viewport dimensions.

Choose a unit based on the behavior you want. A `rem` font size can scale with a user's root text preference. A percentage width can adapt to its container. A fixed pixel width can overflow a narrow viewport if no constraint is applied. Relative units are not universally superior: a one-pixel border or a precisely aligned icon edge may be appropriate in pixels. Think about the context of each property and test the result at realistic viewport sizes.

Unitless numbers are also valid for certain properties. `line-height: 1.5` sets a multiplier based on font size and is often useful for readable text. Do not add a unit to a value whose syntax expects a number. The property reference defines accepted value types, initial behavior, and whether the property is inherited. When a declaration is ignored, inspect syntax and the allowed value grammar before changing the layout.

### Text and color properties

`font-family` provides an ordered list of preferred font families and fallback choices. `font-size` sets the size of text. `font-weight` selects a weight supported by the font. `line-height` controls line box height, which affects paragraph readability and vertical rhythm. `text-align` aligns inline content within its block. These properties affect text presentation, but they do not replace semantic HTML such as headings or labels.

The `color` property sets foreground color and is commonly inherited by text descendants. `background-color` paints an element's background. CSS color values can use named colors, hexadecimal notation, RGB functions, and other supported forms. A design should preserve readable contrast for body text, control labels, and focus treatments. Color alone should not be the only indication that a field is invalid or a link is interactive. Pair it with text, shape, or another clear visual cue.

### Box and spacing properties

For a block element, `width` and `height` interact with padding and borders according to `box-sizing`. With the initial `content-box` model, the declared width describes the content box. Padding and borders add to the rendered outer size. With `border-box`, the declared width includes content, padding, and border. Neither model includes margins in the declared width. This difference often explains why a form that is set to 100% becomes wider than its parent.

Use `max-width` to constrain a wide component while allowing it to shrink. Set `width: 100%` only when the component should fill its containing block, and account for its box sizing. `min-height` can preserve room for a control without forcing a fixed height that clips larger text. Margins separate neighboring boxes; padding gives content breathing room inside a box. Borders communicate boundaries and can also add to size under `content-box`.

### Comparison

| Goal | Property or unit | Example | Why it fits |
|---|---|---|---|
| Adapt text to root scaling | `font-size` with `rem` | `font-size: 1rem` | Uses root font size as context |
| Set a subtle edge | `border` with `px` | `border: 1px solid #8793a0` | A small fixed edge is predictable |
| Keep a form within a readable column | `width` and `max-width` | `width: 100%; max-width: 42rem` | Fills small containers and limits large ones |
| Separate label from input | `margin` or `gap` | `margin-bottom: 0.5rem` | Controls space between boxes |
| Increase text legibility | `line-height` | `line-height: 1.5` | Adds vertical space relative to text size |

## How it works in practice

The library has a booking form that overflows its narrow panel because padding and a border are added outside its 100% content width. The administrator wants the form to fill available space, stop growing beyond a sensible reading width, and retain flexible text sizing.

```html
<main class="booking-panel">
  <h1>Reserve a study room</h1>
  <form class="booking-form">
    <label for="date">Reservation date</label>
    <input id="date" name="date" type="date">
    <button type="submit">Check availability</button>
  </form>
</main>
```

```css
* {
  box-sizing: border-box;
}

body {
  color: #1b2b3a;
  font-family: system-ui, sans-serif;
  line-height: 1.5;
}

.booking-panel {
  width: min(100% - 2rem, 44rem);
  margin-inline: auto;
  padding: 1.25rem;
  background-color: #f3f6f8;
}

.booking-form {
  display: grid;
  gap: 0.75rem;
}

.booking-form input {
  width: 100%;
  min-height: 2.75rem;
  padding: 0.5rem;
  border: 1px solid #687786;
  border-radius: 0.25rem;
  font: inherit;
}
```

The universal selector applies `border-box` to the elements in the page. A form control declared at 100% width therefore includes its padding and border inside that width. The panel's `min()` value chooses the smaller of the available width after two root-relative spacing units and 44 root-relative units. This leaves a gutter on narrow screens while constraining the content on wide screens. The panel is centered with logical inline margins, which work for left-to-right and right-to-left writing directions.

The body establishes a foreground color, a system font fallback list, and a unitless line height. The form uses grid layout and `gap` to keep consistent distance between controls. Input padding improves the space around its content, while a border marks the control boundary. The `font: inherit` shorthand gives the input the same font characteristics as surrounding text. The input's minimum height preserves room for interaction but does not prevent it from becoming taller when text scaling or browser settings require more space.

Check the page at a narrow phone width and a wide desktop width. Confirm that the panel does not touch the viewport edge, that the input does not overflow, and that enlarged text remains visible. Test the browser's zoom and text resizing behavior. Inspect computed dimensions when the visible width differs from the declared one. Remember that margins sit outside the border and that a percentage resolves against a containing block, not automatically against the entire monitor.

Avoid specifying fixed heights for labels or text fields unless the design has a strong reason. Text can wrap, fonts differ, and users may enlarge content. Prefer a minimum size when the control needs a baseline and let content determine extra height. If a button needs a particular color, set its foreground and background deliberately and verify contrast. Do not assume the text color will make the background readable or vice versa.

During review, change one class at a time and inspect the effect in the browser. If a value has no effect, confirm that the selector matches and the declaration is valid. If the control is too wide, calculate the box model before reducing its width.

:::predict Evidence: the booking input is `width: 100%` with padding and a border, and the panel keeps a 2rem gutter and caps its width at 44rem; staff also test enlarged text. Which sizing check explains overflow without sacrificing the mobile gutter?
Answer: confirm `border-box` applies to the input and inspect its containing block and computed width; retain the `min()` cap and verify the panel and control at narrow and wide sizes with enlarged text.
:::

:::warning Common pitfalls
- **Treating a CSS pixel as a hardware pixel.** Use `px` for controlled details, not as a guarantee about physical display pixels.
- **Using fixed widths for responsive content.** Prefer a fluid width with a maximum constraint for common content panels.
- **Forgetting the box model.** Check whether padding and border are inside or outside the declared width.
- **Using `em` without checking context.** Nested font-relative sizing can compound; choose `rem` when root-relative sizing is intended.
- **Setting fixed heights on text content.** Use natural height or a minimum height to avoid clipping enlarged or wrapped text.
- **Communicating state only with color.** Add a clear label, message, icon, or other cue and retain readable contrast.
:::

:::exam-lens Exam focus
- Match common presentation goals to properties such as `color`, `font-size`, `margin`, `padding`, `border`, `width`, and `line-height`.
- Distinguish absolute units from relative units and choose based on the intended context.
- Explain how `content-box` and `border-box` change the rendered width and height.
- Recognize that percentages depend on property-specific context and that viewport units refer to viewport dimensions.
- Diagnose invalid values and competing declarations with browser developer tools.
:::

## Summary

- A CSS declaration connects a named property to a value allowed by that property's syntax.
- Relative units help dimensions respond to root text size, container size, or viewport size.
- The box-sizing model determines whether padding and border are included in declared dimensions.
- Typography, color, spacing, and border properties solve different presentation needs.
- Test responsive widths, text scaling, contrast, and actual rendered dimensions before closing the change.
