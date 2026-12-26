---
id: lpiweb-l-006
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-032.1
lang: en
title: Building a complete HTML document shell
summary: Assemble the document skeleton and use language, encoding, viewport, title, and metadata correctly.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Structuring_content/Basic_HTML_syntax
  title: Basic HTML syntax (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - Anatomy of an HTML document
  - The charset attribute specifies the character encoding your document will use
- url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Structuring_content/Webpage_metadata
  title: What's in the head? Web page metadata (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - metadata information such as the page <title>
  - handle displaying any language
- url: https://html.spec.whatwg.org/multipage/semantics.html
  title: HTML Living Standard, document metadata
  checked: '2026-12-13'
  expect:
  - The title element represents the document's title or name
  - actual character encoding used to encode the document must be UTF-8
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
A community health organization launches a new clinic information page. Accented names display incorrectly on one workstation, the browser tab says “Untitled,” and mobile visitors must zoom out to read the page. The developer asks you to review the document shell before the team adds navigation and styling.
:::

## What you need to know

### The document outline

HTML describes a document's structure and content. A reliable page begins with a doctype, followed by the root `html` element, a `head` for metadata, and a `body` for content presented in the page. The doctype is written `<!doctype html>` and tells the browser to use modern HTML parsing behavior. It is not a closing tag and does not wrap the document.

The `html` element is the document root. Its `lang` attribute identifies the primary language of the page, such as `en` or `en-US`. A correct language declaration helps assistive technology choose pronunciation rules and gives browsers and other tools a useful default. It should describe the text that actually dominates the page. A multilingual page may still need language attributes on passages that use another language.

The `head` holds information about the document and references to resources. Most of it is not shown as page content. The `body` holds the material users read or interact with: headings, paragraphs, images, forms, and other content elements. Putting a page heading in `head` does not make it the visible page heading. Putting a title in the body does not set the browser tab title.

### Character encoding and metadata

Character encoding maps stored bytes to characters. If the editor saves a file as UTF-8 but the browser interprets it with a different encoding, names such as “José” or “Māori” may appear as replacement symbols or garbled sequences. Declare UTF-8 with `<meta charset="utf-8">` near the beginning of `head`, and save the file using that encoding. The declaration is useful only when it agrees with the actual bytes and any transport-level metadata.

The `title` element gives the document its title or name. Browsers display it in the tab and may use it for bookmarks or history. Use a concise, page-specific title. “Clinic services | Northside Health” is more useful than “Home” when someone has many tabs open. The title is not the same as the first visible heading, though good pages make the two communicate the same subject.

The viewport declaration tells mobile browsers how to size the layout viewport. A common starting value is `<meta name="viewport" content="width=device-width, initial-scale=1">`. Without a viewport setting, a mobile browser may lay the page out at a wider virtual width and scale it down. The viewport setting does not itself make a layout responsive; CSS and content structure still need to adapt.

Metadata can also include a description, links to stylesheets, icons, and other declarations. Metadata should be accurate and relevant. A meta description may be used by search services as a summary, but it does not guarantee a particular search result. Resource references belong in the head when they describe or support the document, while visible page material belongs in the body.

### Syntax and nesting

An element is generally written with a start tag, content, and an end tag. For example, `<p>Clinic hours are listed below.</p>`. Tags use angle brackets, and element names are not case-sensitive in HTML, but lowercase is the conventional form. Attributes appear in a start tag and provide additional information, commonly as `name="value"`. Quote attribute values consistently. Quoting avoids ambiguity when values contain spaces and improves readability.

Elements must be nested so their boundaries are clear. A paragraph containing emphasized words closes the emphasis element before it closes the paragraph: `<p>Call <em>before</em> visiting.</p>`. Some elements are void and have no end tag, such as `meta` and `link`. Do not invent closing tags for them. Browsers often repair malformed markup, but their error recovery can produce a tree different from what the author intended. Use a validator during review instead of relying on the browser to hide syntax mistakes.

Whitespace and indentation do not normally change the meaning of ordinary HTML text, but consistent indentation makes nested structure visible to maintainers. Comments use `<!-- comment -->` and are not displayed as page text. Comments should explain a useful implementation detail, not duplicate the content. Source code is delivered to the browser, so comments must not contain credentials or private notes.

| Document part | Typical element | Purpose | Common review question |
|---|---|---|---|
| Parsing mode preamble | `<!doctype html>` | Selects modern HTML parsing behavior | Is it at the top of the file? |
| Root and language | `<html lang="en">` | Wraps the document and identifies its primary language | Does the language match the content? |
| Metadata | `<head>` | Holds title, encoding, viewport, and resource references | Is metadata outside visible content? |
| Visible document | `<body>` | Holds user-facing page content | Is the page material inside the body? |

## How it works in practice

For the clinic page, create `index.html` in the project directory and save it as UTF-8. Add the structural shell first, then test in a desktop and a mobile browser. Keep the title specific to the page and the `lang` value aligned with the page's primary language.

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Clinic services | Northside Health</title>
    <meta name="description" content="Services and opening information for Northside Health clinics.">
  </head>
  <body>
    <h1>Clinic services</h1>
    <p>Find opening information and contact details for each location.</p>
  </body>
</html>
```

First, confirm the editor's file encoding is UTF-8. Add a test name with characters used by the organization and reopen the saved file in a browser. If the characters are wrong, check both the saved bytes and the early charset declaration. Changing only the declaration cannot repair a file saved in another encoding.

Next, review the document tree. The doctype precedes the root element. The `head` contains metadata, and the `body` contains the heading and paragraph that appear on screen. The title uses the service name so the tab remains identifiable. The language declaration is on the root. The viewport declaration establishes a viewport width matching the device width, while CSS will later control the actual responsive layout.

Finally, validate the markup and inspect the page at a narrow width. A validator can report misplaced elements, malformed attributes, or missing required structure. Browser developer tools let you inspect the parsed DOM and computed viewport. If the mobile view is still too wide, look for fixed-width content or oversized resources. Do not remove the viewport declaration to mask a layout defect; fix the layout that causes horizontal overflow.

:::predict The file bytes are saved as Windows-1252, but the document declares `<meta charset="utf-8">`; names with accents appear corrupted. What should the developer verify before changing the markup?

**Answer:** Verify the saved byte encoding and the transport metadata. The declaration must match the bytes; changing only the declaration cannot convert a file saved using another encoding.
:::

:::warning Common pitfalls
- **Putting visible content in `head`.** Keep page text and headings in `body`; reserve `head` for metadata and resource declarations.
- **Assuming the charset declaration converts the file.** Save the source using the declared encoding and check transport metadata if characters still fail.
- **Leaving out `lang`.** Set the primary language on the root so tools can interpret the text appropriately.
- **Using a generic or empty title.** Give each document a concise title that distinguishes it in tabs and bookmarks.
- **Treating viewport metadata as responsive CSS.** It establishes the viewport; layout rules and flexible content still need to adapt.
- **Trusting browser repair.** Validate the source because malformed nesting may be silently rearranged during parsing.
:::

:::exam-lens Exam focus
- Recognize the doctype, root, head, and body and explain their distinct roles.
- Place character encoding, title, viewport, and other metadata in the head.
- Explain why the declared encoding and saved file encoding must agree.
- Use `lang` to identify a document's primary language.
- Distinguish the browser title from the visible heading and viewport metadata from responsive styling.
:::

## Summary

- A basic document uses a doctype, `html`, `head`, and `body` in that order.
- The root language, UTF-8 encoding, descriptive title, and viewport are practical baseline metadata.
- The browser tab title is supplied by `title`; visible content belongs in `body`.
- UTF-8 must match how the file is actually saved.
- Validate HTML instead of relying on browser error recovery.
