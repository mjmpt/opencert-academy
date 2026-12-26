---
id: lpiweb-l-011
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-033.2
lang: en
title: Selecting and resolving styles in a shared interface
summary: Use selectors, pseudo-classes, inheritance, specificity, and source order to diagnose a style
  conflict in a shared web interface.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Cascade/Specificity
  title: Specificity (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - specificity weight comes from the matching selector
  - universal selector
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Selectors/Pseudo-classes
  title: Pseudo-classes (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - lets you select elements based on information that lies outside of the document tree
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Cascade/Inheritance
  title: Inheritance (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - In CSS, inheritance controls what happens when no value is specified for a property on an element.
- url: https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Cascade/Introduction
  title: Introduction to the CSS cascade (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - cascading algorithm determines how to find the value to apply for each property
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
A regional clinic updates its appointment portal before a busy enrollment period. The shared stylesheet changes all links to navy, but the urgent appointment link remains gray after another team adds a hover rule. The support lead needs a reliable way to identify which selector matches, why its declaration wins, and how to fix the rule without adding brittle overrides.
:::

## What you need to know

### Selectors describe the target

A CSS rule has a selector and a declaration block. The selector identifies the elements that may receive the declarations. A type selector such as `a` matches anchor elements. A class selector such as `.urgent` matches any element whose class list contains `urgent`. An ID selector such as `#appointment` matches the element with that ID. Attribute selectors can target markup properties, while combinators describe relationships between elements.

For example, `nav a` selects anchors that are descendants of a `nav` element. `nav > a` narrows that to direct children. A compound selector such as `a.urgent` requires both the anchor type and the class. A selector list separated by commas applies the same declarations to each listed selector. Selection and priority are separate questions. First determine whether the element matches a selector. Then resolve competing declarations.

### Pseudo-classes select states

A pseudo-class is written with a colon and expresses a condition about an element. `:hover` matches while a pointing device is over an element. `:focus` matches the element receiving keyboard or other focus. `:visited` reflects a link's visit state, while `:disabled` describes a disabled control. Structural pseudo-classes such as `:first-child` select based on a position among siblings. These conditions let a stylesheet respond to state without adding or removing a class in JavaScript.

Do not treat hover as the only interaction state. A keyboard user may never hover with a pointer. A visible focus treatment helps users track the current control. A link should remain identifiable in its resting state, and focus should not depend only on a color change if that change is difficult to see. Pseudo-classes do not create new HTML elements; they conditionally match existing ones.

### Specificity compares matching selectors

When declarations have the same cascade origin, importance, and layer, specificity helps decide which declaration applies. A useful beginner model counts IDs, class-like selectors, and type selectors as three columns, compared from left to right. IDs contribute to the first column. Classes, attributes, and pseudo-classes contribute to the second. Type selectors and pseudo-elements contribute to the third. The universal selector and combinators add no specificity.

The selector `.portal a` has specificity `0-1-1`. The selector `#booking a` has `1-0-1`, so it is more specific because the first column is compared before later columns. Adding many type selectors cannot outweigh one ID. Specificity is not a score where all digits are summed. This is why a long selector with several classes can still lose to a selector containing an ID.

Some functional pseudo-classes have special rules. `:where()` contributes zero specificity, including the selectors inside it. `:is()`, `:not()`, and `:has()` take the specificity of their most specific argument. Learn these exceptions when inspecting modern stylesheets. Avoid increasing specificity merely to win one conflict. A selector tied to one page ID can make later maintenance harder because every override must match or exceed it.

### Inheritance and the cascade

Inheritance applies when an element has no specified value for a property that inherits by default. Text color and font properties commonly pass from a parent to descendants. Borders and margins do not automatically pass down. A child can inherit a value explicitly with the `inherit` keyword, but ordinary inheritance is not a general rule for every property.

The cascade resolves declarations in stages. Browser and author rules, importance, cascade layers, specificity, and source order can affect the result. For ordinary declarations from the same origin and layer with equal specificity, the later declaration wins. Source order is a final tie-breaker, not a way for a weak selector to defeat a more specific one. An inherited value also does not compete as if it were a direct declaration on the child. A direct declaration on that child takes precedence over a value inherited from its parent.

When a value surprises you, inspect the computed style and matched rules in browser developer tools. Check whether the rule matches, whether it is crossed out, and whether a later or more specific rule wins. Also check the property itself. A color declaration cannot fix a layout issue caused by `display`, and a parent font declaration may be overridden directly on a child.

### Comparison

| Mechanism | Example | What it expresses | Typical use |
|---|---|---|---|
| Type selector | `button` | Element name | A consistent baseline for controls |
| Class selector | `.urgent` | Reusable class membership | A shared visual role across pages |
| Pseudo-class | `button:focus` | Current state or condition | Keyboard focus feedback |
| Inheritance | `color` from parent | Missing child value follows parent | Consistent text color in a section |
| Specificity | `#booking a` | Priority among matching declarations | Diagnose why a rule wins |
| Source order | Later equal selector | Tie-break between equal declarations | Deliberate small overrides |

## How it works in practice

The portal has this markup and stylesheet. The urgent link should use the accessible brand color in every state and remain visible when a keyboard user tabs to it.

```html
<nav class="appointments">
  <a id="booking" class="urgent" href="/appointments">Book an appointment</a>
</nav>
```

```css
a {
  color: #17324d;
}

.appointments a {
  color: #58636f;
}

#booking {
  color: #8a1c24;
}

.urgent:hover {
  color: #58636f;
}
```

The link matches all four selectors. The `a` rule has type specificity `0-0-1`. `.appointments a` has `0-1-1`. `#booking` has `1-0-0`. `.urgent:hover` has `0-2-0`, because both the class and pseudo-class count in the class-like column. Compare columns from left to right. The ID rule wins in the resting state. While hovered, the pseudo-class rule still has no ID, so the ID rule remains more specific. The hover declaration therefore does not change the color.

The operations team should not add another ID selector to force a desired hover color. Instead, change the existing state rule to target the ID if this element truly has a unique visual role, or use a class-based design consistently if the same treatment is reused. For a reusable class approach, remove the ID color rule and define both states on the class:

```css
.urgent {
  color: #8a1c24;
}

.urgent:hover,
.urgent:focus-visible {
  color: #5f1118;
  text-decoration-thickness: 0.15em;
}
```

Before shipping, verify the resting, hover, and keyboard focus states in the browser. Confirm sufficient contrast with the actual background. Check the focus indicator rather than assuming a changed text color is enough. If the portal has a global `a:focus` rule, inspect it too. A selector with matching specificity that appears later can affect the result. Browser tools show the computed color and the declarations that produced it.

Now consider a text color set on the navigation container. A child link can inherit that color only if no winning declaration sets its own color. The direct `a` declaration in the example overrides inherited container color even when the parent selector appears later in the file. This distinction prevents a common misdiagnosis: inheritance supplies a fallback computed value, but it does not outrank a declaration directly matched to the child.

For a real maintenance ticket, record the element, its states, and the intended reusable role. Remove obsolete rules instead of accumulating selector chains. Retest a neighboring ordinary link to ensure the focused fix did not recolor every navigation item. This keeps the shared portal predictable for the next page owner.

:::predict Evidence: `#booking` sets `color: #8a1c24`, while `.urgent:hover` sets `#58636f`; the first selector has ID specificity and the second has only class-like specificity. Which rule controls hover, and what is the maintainable state fix?
Answer: `#booking` still wins because specificity is compared by columns before source order. Use a consistent class-based `.urgent` rule for the resting, hover, and `:focus-visible` states, then test contrast and focus visibility.
:::

```oca-lab
{
  "id": "lpiweb-l-011-cascade-repair",
  "type": "branch",
  "title": "Keep the appointment link readable in every state",
  "prompt": "Use selector evidence and the interaction state to choose a maintainable correction.",
  "start": "winner",
  "nodes": {
    "winner": {
      "prompt": "The link matches #booking { color: #8a1c24 } and .urgent:hover { color: #58636f }. Which declaration controls while the pointer is over it?",
      "choices": [
        {
          "label": "The ID rule wins because its ID specificity column outranks class-like specificity.",
          "verdict": "best",
          "outcome": "The intended hover color does not take effect.",
          "explain": "Compare specificity columns from left to right before source order.",
          "next": "repair"
        },
        {
          "label": "The hover rule wins because pseudo-classes always outrank IDs.",
          "verdict": "avoid",
          "outcome": "The predicted computed color is wrong.",
          "explain": "A pseudo-class counts in the class-like column, not above an ID."
        },
        {
          "label": "The later rule wins regardless of selector specificity.",
          "verdict": "avoid",
          "outcome": "The cascade comparison is incomplete.",
          "explain": "Source order resolves a tie after higher cascade factors and specificity."
        }
      ]
    },
    "repair": {
      "prompt": "The link needs a reusable treatment and a visible keyboard state. What should the team change and verify?",
      "choices": [
        {
          "label": "Add another ID selector and remove the outline to make states uniform.",
          "verdict": "avoid",
          "outcome": "The rule becomes harder to reuse and keyboard focus may disappear.",
          "explain": "Do not remove the focus indicator without an equally visible replacement."
        },
        {
          "label": "Set the color only on the parent navigation element.",
          "verdict": "avoid",
          "outcome": "A direct color declaration on the anchor can still win.",
          "explain": "Inherited values do not outrank a declaration matched directly to a child."
        },
        {
          "label": "Use a consistent .urgent rule for resting, hover, and focus-visible states, then check contrast and the focus indicator.",
          "verdict": "best",
          "outcome": "The state styling is understandable and supports keyboard review.",
          "explain": "A deliberate class strategy avoids escalating specificity for one page."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Adding selectors without checking matches.** Use developer tools to confirm the element matches the expected rule before changing specificity.
- **Adding specificity digits together.** Compare ID, class-like, and type columns from left to right.
- **Assuming the last rule always wins.** Source order breaks ties after earlier cascade decisions, including specificity.
- **Expecting every property to inherit.** Check the property behavior, then add a deliberate child declaration when needed.
- **Styling only `:hover`.** Include a visible keyboard focus state and test it with the keyboard.
- **Using `!important` for routine repairs.** Remove or revise the conflicting rule so later owners can understand the intended cascade.
:::

:::exam-lens Exam focus
- Choose selectors that match elements by type, class, ID, attributes, relationships, and state.
- Recognize pseudo-classes as conditions on existing elements.
- Compare specificity by selector categories, from IDs to class-like selectors to types.
- Explain when a child receives an inherited value and when a direct declaration overrides it.
- Apply source order only after higher-priority cascade factors and specificity are tied.
:::

## Summary

- Selectors determine which elements a CSS rule can affect.
- Pseudo-classes represent element state or other conditions without changing the markup.
- Specificity is compared in columns, not by adding all selector components together.
- Inheritance supplies values only for properties that inherit when no direct value is set.
- Source order resolves otherwise equal declarations, so inspect matched and computed styles before editing.
