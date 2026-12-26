---
id: lpiweb-l-013
exam: lpi-web
objective_ids:
- lpi-web-033.4
lang: en
title: Diagnose a crowded service dashboard with CSS layout rules
summary: Use the box model, normal flow, positioning, and media queries to correct a dashboard that clips
  on narrow screens.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Box_model/Introduction
  title: Introduction to the CSS box model (MDN)
  checked: '2026-12-13'
  expect:
  - content area
  - padding area
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/position
  title: position (MDN)
  checked: '2026-12-13'
  expect:
  - positioned according to the normal flow
  - nearest positioned ancestor
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/CSS_flow_layout/Flow_layout_and_overflow
  title: Flow layout and overflow (MDN)
  checked: '2026-12-13'
  expect:
  - normal flow
  - overflow
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Media_queries/Using
  title: Using media queries (MDN)
  checked: '2026-12-13'
  expect:
  - media query
  - viewport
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
A regional utility's support team opens its incident dashboard on both a wall display and phones carried by field technicians. A new status badge overlaps ticket text, while the ticket cards become wider than the phone viewport. The web administrator needs to identify which dimensions come from the box model, which elements remain in document flow, and where a responsive rule should change the layout.
:::

## What you need to know

### The box model

A browser lays out an element as a box. The content area holds text, images, or child elements. Padding separates that content from the border. The border surrounds the padding and content. Margin creates space outside the border and separates the box from nearby boxes. These layers explain why a CSS width can appear smaller than the space an element consumes.

With the default `content-box` sizing, a declared width applies to the content area. If a card has `width: 320px`, 16 pixels of padding on both sides, and a 1-pixel border on each side, its border box is 354 pixels wide. Add margins and the occupied horizontal space grows further. A row of cards can therefore overflow even when the declared widths seem to fit.

`box-sizing: border-box` changes the accounting: the declared width includes content, padding, and border. It is often useful for predictable component sizing. It does not include margins, and it does not force children to fit. A fixed-width child, long unbreakable string, or large image can still overflow its parent. Inspect both the element's computed styles and its actual rendered dimensions when the visible result differs from the source declaration.

Margins also behave differently from padding. Vertical margins between ordinary block boxes can collapse, so the gap may be the larger margin rather than the sum. Padding remains inside the border and does not collapse. A debugging rule that adds padding to a card may change its total size under `content-box`; a rule that adds margin changes the separation from neighbors. Choose the layer that expresses the intended relationship.

### Normal flow and overflow

Normal flow is the browser's default placement of content. Block elements generally stack in the block direction, while inline content forms lines and wraps as space allows. A later block usually begins after the earlier block's occupied space. This makes normal flow resilient: if a ticket summary gains a line, following content moves rather than being painted on top of it.

Overflow occurs when content does not fit its box. Text can wrap at available break opportunities, but a long identifier or URL may resist wrapping. A fixed height can hide extra lines. `overflow: auto` can create a scrollable region, while `overflow: hidden` clips content. Clipping is not a layout repair when users need the missing information. Prefer allowing the card to grow, wrapping long tokens where appropriate, and using scrolling only for a region that is intentionally bounded.

### Positioning

The `position` property changes how an element participates in layout. `static` is the normal-flow default. `relative` keeps the element's original place in flow but allows offsets from that position. It is commonly used to establish a containing block for an absolutely positioned badge. `absolute` removes the element from normal flow and positions it against a containing block, often the nearest ancestor whose position is not `static`. Without such an ancestor, the containing block may be farther away than expected.

A badge with `position: absolute` does not reserve space. If it covers the ticket title, moving it with a `top` or `right` offset only moves the overlap. Either place the badge in flow, reserve room for it, or use a layout system that allocates a separate column. `fixed` positioning anchors an element to a viewport-related reference and is commonly used for persistent controls. `sticky` behaves like normal flow until a scroll threshold, then sticks within its scrolling context. Neither should be selected just because an element appears in the wrong place at one screen size.

### Responsive layout

Responsive design adapts a layout to its available space and user context. A media query applies declarations only when a condition matches, such as a viewport being at or below a chosen width. The breakpoint should follow the content: if three columns no longer have enough room for readable cards, the layout can become one column. The number is a design decision that should be checked with real content, not copied from a device label.

Flexible widths, grid or flex layouts, and wrapping often solve more than a fixed breakpoint. A responsive page should not depend on a single known phone width. Test a range of viewport sizes, longer translated labels, zoom, and text enlargement. The viewport metadata in HTML also matters on mobile because it tells the browser how to relate the page layout to the device viewport.

| Technique | Layout behavior | Useful when | Watch for |
|---|---|---|---|
| Normal flow | Later content follows earlier content | Text and cards should grow naturally | Fixed dimensions can still cause overflow |
| Relative positioning | Keeps its flow slot, then offsets painting | Small visual adjustment or anchor for a child | Offset can create overlap without changing nearby layout |
| Absolute positioning | Removed from normal flow and anchored to a containing block | A decorative or compact overlay with reserved space | Does not reserve its own space |
| Media query | Applies a rule when a condition matches | Columns or spacing need to change at a content breakpoint | A breakpoint does not fix bad base sizing |

## How it works in practice

The administrator reproduces the defect with one ticket containing a long incident identifier. Browser developer tools show that each card uses `content-box`, a fixed width, and horizontal padding. The status badge is absolutely positioned relative to the page because the ticket card has no positioning context. On a narrow viewport, the card's border box exceeds its grid track, and the badge paints over the title.

First, make sizing predictable and allow the grid to shrink within its container. Then establish the intended badge anchor and make the narrow layout use one column. The following is a small illustrative pattern. The selected breakpoint is based on the dashboard's content and must be checked in the target browsers.

```css
* {
  box-sizing: border-box;
}

.ticket-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1rem;
}

.ticket-card {
  position: relative;
  min-width: 0;
  padding: 1rem;
  border: 1px solid #8793a1;
}

.ticket-card__title {
  overflow-wrap: anywhere;
  padding-inline-end: 5rem;
}

.ticket-card__status {
  position: absolute;
  inset-block-start: 1rem;
  inset-inline-end: 1rem;
}

@media (max-width: 48rem) {
  .ticket-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
```

The universal `border-box` rule makes card width calculations easier to reason about. `minmax(0, 1fr)` allows a grid track to shrink below a long child's min-content width. `min-width: 0` makes the card itself eligible to shrink in its grid item context. `overflow-wrap: anywhere` provides break opportunities for long identifiers. The title's end padding reserves space for the badge; in a right-to-left interface, logical properties such as `padding-inline-end` and `inset-inline-end` follow writing direction. The media query changes the column count when the three-card layout no longer fits comfortably.

Next, inspect the page at widths just above and below the breakpoint. Check whether the status badge remains legible and whether the title wraps without being obscured. Use the computed-style panel to confirm the media query matched, then use the box model view to check the border box. If the card still expands, inspect child content, grid minimum sizing, intrinsic image dimensions, and unbreakable text. Avoid adding `overflow: hidden` until you know that clipping is acceptable for every user and every card state.

Finally, verify the ordinary document order. Disable the badge positioning rule temporarily. If the title and badge then appear in a sensible sequence, retaining normal flow may be simpler than overlay positioning. If the visual badge must occupy the card corner, keep it absolute but reserve title space. This distinguishes a deliberate overlay from an accidental dependence on painting order.

### Change review checklist

Before releasing the correction, compare the rendered page at a wide desktop size, a narrow mobile size, and an intermediate width. Check keyboard focus and zoom because fixed heights and overlays can hide focused controls. Use real ticket text, including a long identifier and a multi-line summary. Confirm that no horizontal page scrollbar appears and that any intended scroll region is obvious. Keep the viewport and browser used for the check in the change record so a later report can be reproduced.

:::predict Evidence: the ticket card uses `content-box`, fixed width, and padding; its badge is absolute against the page, and the long incident ID makes the grid wider than a phone viewport. Which layout changes address the causes while preserving the title?
Answer: use predictable border-box sizing, let the grid track and card shrink with `minmax(0, 1fr)` and `min-width: 0`, anchor the badge to the card, and reserve title space or keep the badge in flow.
:::

:::warning Common pitfalls
- **Adding padding without revisiting width.** With `content-box`, padding increases the outer width. Use `border-box` when declared dimensions should include padding and border.
- **Treating a positional offset as a layout fix.** Offsets can move painted content while leaving surrounding flow unchanged. Check whether the element should instead use normal flow or allocated grid space.
- **Anchoring an absolute child to the wrong box.** An absolute element uses its containing block, commonly the nearest positioned ancestor. Establish that ancestor intentionally and inspect its bounds.
- **Hiding overflow to remove a scrollbar.** Clipping can conceal identifiers, controls, or focus indicators. Find the oversized child or adapt the layout first.
- **Choosing breakpoints by device names.** A named phone size does not describe the point where this content stops fitting. Test the actual dashboard at several widths.
- **Testing only one ticket.** Long text and translated labels expose minimum sizing and wrapping defects that short sample content hides.
:::

:::exam-lens Exam focus
- Distinguish content, padding, border, and margin when calculating a box's rendered size.
- Explain how `content-box` and `border-box` affect declared dimensions.
- Identify whether an element remains in normal flow under common `position` values.
- Predict which containing block anchors an absolutely positioned element.
- Select a responsive technique that adapts columns or widths to available viewport space.
:::

## Summary

- The box model accounts for content, padding, border, and margin, with sizing behavior controlled by `box-sizing`.
- Normal flow lets content growth move later content naturally.
- Absolute positioning removes an element from flow, so overlays need deliberate space and anchoring.
- Overflow can reveal sizing problems, and clipping can hide useful content.
- Responsive rules should follow the content's fit and be checked across a range of viewports.
