---
id: lpiweb-l-007
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-032.2
lang: en
title: Give a service page a meaningful content structure
summary: Use semantic elements and a logical heading hierarchy to make an incident update page easier
  to navigate and maintain.
origin: ai-draft
sources:
- url: https://html.spec.whatwg.org/multipage/sections.html
  title: HTML Standard, Sections
  checked: '2026-12-13'
  expect:
  - The article element represents a complete, or self-contained, composition
  - The nav element represents a section of a page that links to other pages or to parts within the page
- url: https://www.w3.org/WAI/tutorials/page-structure/
  title: WAI Tutorials, Page Structure
  checked: '2026-12-13'
  expect:
  - Add headings and nest them logically
  - Page Regions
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
A regional utility posts outage notices on a public status page. After a redesign, keyboard users report that the page is hard to scan, and the support team cannot tell where one incident ends and another begins. The HTML uses generic `div` elements and bold text for every title. The web administrator will reorganize the page so its parts and heading relationships are explicit.
:::

## What you need to know

### Meaningful elements describe the role

HTML elements communicate structure as well as appearance. A `header` can identify introductory material for a page or a section. A `nav` groups important navigation links. A `main` element identifies the page's dominant content. A `footer` can contain information about the page or its enclosing section. These elements give browsers, assistive technology, and other software useful landmarks. CSS can change their appearance, but a color or font does not give a generic container the same meaning.

Use a `div` when a generic grouping is needed and no more specific element fits. Do not select a semantic element solely because its default style looks convenient. For example, `nav` is meant for a significant group of navigation links, not every collection of links in an article. A `section` groups content that forms a thematic part of a document, commonly with its own heading. A `article` element represents content that can stand as a composition, such as a self-contained incident report that could be reused or distributed on its own. A notice inside a list of notices may qualify as an article; a wrapper used only to apply layout generally does not.

Semantic structure helps people orient themselves. A screen reader can expose landmarks and headings so a reader can move directly to the main content or a relevant section. A person using a keyboard can avoid stepping through every link at the top of a long page. Meaningful markup can also help browser reading modes and indexing tools identify the main content. It does not replace good wording, visible focus, or keyboard support. Those require their own design and testing.

### Build a heading hierarchy

Headings label the content that follows them. Use heading elements from `h1` through `h6` according to the nesting of the content, not according to desired font size. CSS controls visual size. A page title can be an `h1`; major topics can use `h2`; a subsection inside one of those topics can use `h3`. A heading at a deeper level should have a parent at the next level. Do not jump from `h2` to `h4` simply to make the text look smaller.

Heading text should describe the section. “Current incidents” tells a user what to expect. “Blue box” describes presentation, not content. A heading should not be used only to make a phrase bold. If a phrase is not a section label, use ordinary text and style it as needed. Conversely, do not avoid heading elements because their default appearance is too large. A stylesheet can handle the appearance while the document retains its useful outline.

Browsers do not repair a poor hierarchy into the structure an author intended. Assistive tools expose the headings that exist, so inspect their sequence rather than relying on a screenshot. A hierarchy need not contain every level. A page with one title and peer sections can use one `h1` followed by `h2` headings.

### Choose the section element that fits

Use `main` for the central page content. A typical document has a site header and navigation, followed by main content and then a footer. The header and footer can also appear inside an article or section when they describe that part. This distinction helps when an incident report needs its own update time or attribution, separate from the website footer.

Use `article` when a unit has independent meaning. In the status page, each outage report has a title, affected service, impact, and update history. The report remains understandable when shared by itself, so `article` is a reasonable choice. Use `section` to divide a larger document into thematic groups, such as “Current incidents” and “Resolved incidents.” A section is not a generic replacement for every `div`; it should identify a meaningful part of the content, usually with a heading.

Use `aside` for related content that is separate from the main flow, such as a service-contact panel. Choose elements by purpose, not layout. HTML communicates meaning; CSS Grid or Flexbox handles columns and spacing. The document remains understandable when styling changes.

### Distinguish navigation from content links

A page can contain links inside an article without turning the article into navigation. Site-wide status links belong in a `nav`; a source link in an incident report remains part of its content. Multiple navigation regions may be useful for distinct purposes. Label them when users need to tell them apart.

The structure should match the page's actual information. Put primary notices in `main`; place related contact options in a section or aside based on their relationship to the notice. If each incident stands on its own, give each report an article heading. A good structure tells an auditor what each part does without requiring CSS clues.

## How it works in practice

The team inventories the page before changing markup. It has current and resolved notices, each with its own update record. The team keeps the visual layout but assigns elements according to those relationships:

```html
<header>
  <p>Regional utility service status</p>
  <nav aria-label="Status sections">
    <a href="#current">Current incidents</a>
    <a href="#resolved">Resolved incidents</a>
  </nav>
</header>
<main>
  <h1>Service status</h1>
  <section id="current" aria-labelledby="current-heading">
    <h2 id="current-heading">Current incidents</h2>
    <article>
      <h3>North district water telemetry delay</h3>
      <p>Operators are receiving meter readings late.</p>
      <section aria-labelledby="updates-heading">
        <h4 id="updates-heading">Updates</h4>
        <p>Technicians are checking the district gateway.</p>
      </section>
    </article>
  </section>
  <section id="resolved" aria-labelledby="resolved-heading">
    <h2 id="resolved-heading">Resolved incidents</h2>
    <p>No incidents have been moved here today.</p>
  </section>
</main>
<footer><p>Status information is maintained by operations.</p></footer>
```

The team chooses the page title, section titles, then incident title. This produces the sequence `h1`, `h2`, `h3`, and `h4` because each heading belongs within the preceding topic. If “Updates” is not a distinct theme, use a paragraph lead-in instead of creating another section. The element should reflect the content relationship.

Next, the administrator tests with CSS disabled. Content remains ordered and headings still explain the page. A keyboard test confirms that links and fragment targets work. A screen reader heading list should show a useful sequence rather than repeated “details” or missing levels. Each navigation label should identify its purpose.

Finally, the team validates a resolved incident after moving it. Its article heading remains meaningful, and the section label supplies broader context. A screenshot cannot show whether bold text is a real heading or whether a main region is exposed to assistive technology. Reviewing markup and the browser accessibility tree reveals those issues.

### Compare structural elements

| Element | Use when | Example on the status page |
|---|---|---|
| `main` | Identifying the dominant page content | Current and resolved incident groups |
| `nav` | Grouping important navigation links | Links to incident sections |
| `section` | Grouping a themed part of the document | Current incidents |
| `article` | Marking a self-contained composition | One outage report |
| `aside` | Marking related but separate material | Service contact panel |
| `div` | Grouping content without a more specific semantic role | Layout wrapper for a card grid |

:::predict The outage titles look bold and large, but the screen reader heading list contains no incident headings and no main landmark. What should the administrator change and then verify?

**Answer:** Use heading elements that follow the page’s content hierarchy and add the appropriate `main` and incident structure. Then inspect the accessibility tree or heading list and test keyboard navigation; visual styling alone does not provide those semantics.
:::

:::warning Common pitfalls
- **Using `div` for every region.** Choose a semantic element where its meaning fits, then keep generic wrappers for layout-only groups.
- **Using headings to control font size.** Keep the heading level tied to the content hierarchy and style its size with CSS.
- **Skipping heading levels for appearance.** Nest headings by relationship. A peer topic after an `h2` should normally also be an `h2`.
- **Making every link group a navigation landmark.** Reserve `nav` for significant navigation and distinguish multiple navigation purposes.
- **Using `section` as a styled box.** Add a meaningful theme and usually a heading, or choose a generic wrapper.
- **Treating semantic markup as a full accessibility check.** Test keyboard behavior, labels, contrast, and content independently.
:::

:::exam-lens Exam focus
- Select `main`, `nav`, `section`, and `article` based on what content represents.
- Explain why meaningful page regions help users orient and navigate.
- Arrange headings according to content relationships rather than their visual size.
- Distinguish a self-contained article from a thematic section or generic layout wrapper.
:::

## Summary

- Semantic elements communicate the purpose of page regions.
- `main` identifies dominant content, while `nav` groups important navigation links.
- Sections group related topics and articles represent self-contained compositions.
- Heading levels describe nesting and should not be selected for font size.
- Review the document structure with CSS disabled and with assistive navigation tools.
