---
id: lpiweb-l-008
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-032.3
lang: en
title: Connect pages with links and embed useful resources
summary: Build reliable links, in-page destinations, and accessible image embeds for a maintenance knowledge
  site.
origin: ai-draft
sources:
- url: https://html.spec.whatwg.org/multipage/links.html
  title: HTML Standard, Links
  checked: '2026-12-13'
  expect:
  - links to other resources
  - hyperlink
- url: https://html.spec.whatwg.org/multipage/embedded-content.html
  title: HTML Standard, Embedded Content
  checked: '2026-12-13'
  expect:
  - picture element is a container which provides multiple sources
  - img element
- url: https://www.w3.org/WAI/tutorials/images/
  title: WAI Tutorials, Images
  checked: '2026-12-13'
  expect:
  - Informative images
  - null text alternative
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
A hospital operations team publishes a maintenance knowledge site for staff. A page includes links to related procedures, a shortcut to its “Rollback” section, and a diagram of the affected network path. Staff report that several links lead to the wrong file after a directory move, while screen reader users cannot tell what the diagram communicates. The administrator must make destinations explicit, durable, and understandable without relying on the picture alone.
:::

## What you need to know

### Hyperlinks connect a source to a destination

An `a` element with an `href` attribute creates a hyperlink. The destination can be a full URL, a relative URL, or a fragment identifier. The text between the opening and closing tags should tell a user what will happen or where the link leads. “Open the network rollback procedure” is more useful than “click here,” especially when links are read out of context in a screen reader's link list.

An absolute URL includes its scheme and host, such as `https://docs.example.org/runbooks/network.html`. A relative URL is resolved from the current document's URL. If `maintenance.html` is in `/ops/changes/`, `../runbooks/network.html` moves up one directory and then into `runbooks`. A leading slash refers to the site root. A site installed beneath `/portal/` can break root-relative links that assume the domain root, so confirm the deployment path first.

Fragments point to an element within a document. A link such as `fragment link to rollback` navigates to an element whose `id` is `rollback`. A cross-document fragment can combine a document path with a fragment, such as `runbook.html#rollback`. IDs must be unique within a document. If an ID changes during editing, search for incoming fragment links and update them. Browsers can navigate to a fragment, but they cannot guess which heading an author meant.

### Make links understandable and safe to maintain

Link purpose comes from its text and context. Descriptive text such as “router change procedure” is easier to scan than “click here.” Avoid linking a whole paragraph when a concise phrase works.

A link can request a new browsing context with `target="_blank"`, which may surprise users. Use it only with a clear reason and communicate the behavior. Modern HTML treats `_blank` as implying `noopener`. Do not use a link as a button for an action that does not navigate.

URLs are identifiers, not labels. File or directory changes can break relative references. Review links during a move and test after deployment because base paths can differ. Internal links need stable routes or deliberate relative paths. External links need a complete scheme and trusted host. Avoid secrets or temporary tokens in URLs that may enter browser history or logs.

### Add in-page anchors deliberately

An in-page link is a hyperlink whose fragment identifies a destination in the same document. Put the destination ID on the target, often a heading. A cross-document fragment combines a path and fragment, such as `runbook.html#rollback`. IDs must be unique. If an ID changes, update incoming links. The destination ID omits `#`; the link uses it to signal a fragment.

```html
<nav aria-label="Runbook sections">
  <a fragment link to rollback>Rollback steps</a>
  <a href="#verification">Verification</a>
</nav>
<section aria-labelledby="rollback">
  <h2 id="rollback">Rollback</h2>
  <p>Restore the last approved routing configuration.</p>
</section>
<section aria-labelledby="verification">
  <h2 id="verification">Verification</h2>
  <p>Confirm that staff can reach the service.</p>
</section>
```

The destination ID is unique, and the visible link text describes its destination. If a sticky header obscures the target, CSS such as `scroll-margin-top` can improve the landing position. This presentation adjustment does not change the fragment relationship.

### Embed images as content

The `img` element embeds an image. Its `src` identifies the resource; `alt` supplies an alternative that reflects the image's role. For an informative diagram, describe its key relationship. For decoration, use an empty alternative (`alt=""`) so assistive technology can skip it. A linked image needs alternative text that explains the link's purpose.

Alternative text conveys information or function relevant in context, not every visual detail. A complex diagram may need concise alt text plus a nearby explanation or data table. Repeating page content makes the page tedious; leaving an informative image's alternative blank removes useful information. Ask what the image supports and what a user needs to know if it is unavailable.

The `width` and `height` attributes communicate intrinsic dimensions and help a browser reserve layout space. They do not replace responsive CSS. The `picture` element can provide image sources for conditions such as viewport size or supported format, while the contained `img` remains the displayed image. This selection mechanism does not make an image accessible by itself. The chosen image still needs an appropriate alternative.

### Compare destination and resource patterns

| Markup pattern | Destination or role | Suitable use |
|---|---|---|
| `href="https://example.org/guide"` | External document | Vendor maintenance guide |
| `href="../runbooks/network.html"` | Relative document path | Nearby internal procedure |
| `fragment link to rollback` | Current document fragment | Jump to a named section |
| `src="images/topology.png"` | Image resource | Network diagram in the page |
| `<picture>` with `source` and `img` | Candidate image resources | Different image formats or layouts |

## How it works in practice

The administrator maps each link to its destination. The maintenance page is at `/ops/changes/router.html`; the shared runbook is at `/ops/runbooks/router.html`. From the current page, `../runbooks/router.html` resolves correctly. The site also serves under `/portal/`, so a link beginning `/ops/` would leave that prefix. The team chooses the relative form and verifies it in both environments.

The administrator adds a unique `id` to each destination heading and writes a table of contents with fragment links. They use descriptive text rather than a sequence of “more” links. Then they open each link with the keyboard, check the browser's address bar after fragment navigation, and test the deployed page to catch broken paths. An automated link checker can find many missing resources, but a human still needs to confirm that the link points to the correct procedure and that its purpose is clear.

For the network image, the administrator determines that the arrows and labels show a path between a clinic subnet and a monitoring gateway. A concise alternative captures that relationship. If the arrows show several routes and status values, the page also includes a nearby text list of the relevant routes. That extra text carries the details that would be awkward to compress into one alt attribute.

```html
<p>
  Follow the <a href="../runbooks/router.html">router change runbook</a>
  before starting the maintenance window.
</p>
<p><a fragment link to rollback>Jump to rollback</a></p>
<figure>
  <img src="images/clinic-route.png" width="960" height="540"
       alt="The clinic subnet routes through Gateway A to central monitoring.">
  <figcaption>Approved traffic path for the clinic network.</figcaption>
</figure>
<h2 id="rollback">Rollback</h2>
<p>Restore the previous route and verify monitoring before closing the change.</p>
```

The team does not copy the entire caption into `alt`. Alternative text gives the key relationship; the caption supplies context for all readers. A decorative icon beside a clearly worded link may use empty alt text. A linked image without accompanying text needs an alternative that describes its destination or action. The team checks that the image loads and that the alternative matches its information.

:::predict Evidence: the page is `/ops/changes/router.html`, the shared procedure is `/ops/runbooks/router.html`, and the site is also mounted below `/portal/`; the rollback heading has `id="rollback"`. Which link and target checks keep navigation inside both deployments and make the fragment reliable?
Answer: use `../runbooks/router.html` from the change page, retain one matching `id="rollback"`, and test the fragment after deployment under both base paths.
:::

```oca-lab
{
  "id": "lpiweb-l-008-destination-audit",
  "type": "branch",
  "title": "Repair a moved runbook link",
  "prompt": "The page runs under two deployment prefixes. Follow the evidence before changing the markup.",
  "start": "path",
  "nodes": {
    "path": {
      "prompt": "The source is /ops/changes/router.html, the target file is /ops/runbooks/router.html, and one deployment adds /portal/. What should the link use?",
      "choices": [
        {
          "label": "Use /ops/runbooks/router.html because the target is inside ops.",
          "verdict": "avoid",
          "outcome": "The prefixed deployment can leave the portal route.",
          "explain": "A leading slash starts at the origin root."
        },
        {
          "label": "Use fragment link to rollback to reach the shared runbook.",
          "verdict": "avoid",
          "outcome": "The fragment stays in the current document.",
          "explain": "A cross-document destination needs a document path."
        },
        {
          "label": "Use ../runbooks/router.html and check it in both mounted environments.",
          "verdict": "best",
          "outcome": "The link resolves relative to the source page in either deployment.",
          "explain": "A root-relative /ops path would ignore the /portal/ mount.",
          "next": "fragment"
        }
      ]
    },
    "fragment": {
      "prompt": "The destination loads, but the jump sometimes stops at the wrong section. The markup contains two elements with the rollback id. What should the maintainer do?",
      "choices": [
        {
          "label": "Rename only the link text and leave both IDs unchanged.",
          "verdict": "avoid",
          "outcome": "The duplicate target ambiguity remains.",
          "explain": "Visible link purpose does not repair destination identity."
        },
        {
          "label": "Keep one unique rollback id, update incoming fragments, and retest after deployment.",
          "verdict": "best",
          "outcome": "The fragment has one clear destination in the deployed document.",
          "explain": "IDs must be unique; a valid URL alone cannot choose the intended duplicate."
        },
        {
          "label": "Add another #rollback link in the table of contents.",
          "verdict": "avoid",
          "outcome": "More links still point to the duplicate identifier.",
          "explain": "Repair the target and its references together."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using `href` and `src` interchangeably.** Links use `href` for navigation; image elements use `src` to identify an image resource.
- **Using vague link text.** Name the procedure, section, or destination so it remains clear out of context.
- **Writing a fragment that has no target.** Match the fragment to a unique destination `id` and recheck it after edits.
- **Assuming root-relative URLs work in every deployment.** Test the site at its real base path, including any prefix directory.
- **Leaving useful images without alternatives.** Describe the relevant information, and provide longer detail nearby for complex diagrams.
- **Filling alt text with irrelevant visual details.** State the function or essential information in context; use an empty alternative for decoration.
:::

:::exam-lens Exam focus
- Choose between absolute, relative, and fragment URLs for a stated destination.
- Connect an anchor link to an element with a matching unique `id`.
- Distinguish navigation through an `a` element from embedding with an `img` element.
- Select alternative text according to whether an image is informative, decorative, or functional.
- Explain when `picture` offers image source choices and why it does not replace `img`.
:::

## Summary

- An `a` element with `href` creates a hyperlink to a document or fragment.
- Relative paths depend on the current document URL and the site's deployment layout.
- Fragment links require a matching, unique element ID.
- `img` embeds an image and needs alternative text appropriate to its purpose.
- `picture` can guide resource selection, while the contained image remains the displayed content.
