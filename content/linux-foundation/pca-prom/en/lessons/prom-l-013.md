---
id: prom-l-013
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-fundamentals-exposition
lang: en
title: Exposing application metrics safely
summary: Read Prometheus text exposition and diagnose malformed metric output before enabling a scrape.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/instrumenting/exposition_formats/
  title: Exposition formats (Prometheus)
  checked: '2026-12-13'
  expect:
  - Prometheus Text Format
  - The last line must end with a line feed character
  - HTTP Content-Type
- url: https://prometheus.io/docs/instrumenting/writing_clientlibs/
  title: Writing client libraries (Prometheus)
  checked: '2026-12-13'
  expect:
  - Clients MUST implement the text-based exposition format
  - Labels are one of the most powerful aspects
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
A regional online retailer is adding a checkout latency metric to a small Go service. Prometheus discovers the service, but the first scrape fails after a deployment changed the response header and generated malformed sample lines. The on-call administrator needs to recognize valid exposition, correct the endpoint, and distinguish format errors from a service discovery problem.
:::

## What you need to know

### The endpoint contract

Prometheus obtains samples by making an HTTP request to a target's metrics endpoint. An instrumented application or exporter returns a representation that Prometheus can parse. The exposition format is the wire contract between the producer and scraper. A page that looks plausible in a browser is not sufficient: syntax, escaping, content type, and sample uniqueness all affect ingestion.

Prometheus supports its line-oriented text format and also protobuf exposition. The text format is common for human inspection and simple endpoint checks. It is UTF-8 and uses line feed separators. Its response content type identifies the format and version. Current Prometheus documentation describes text using `text/plain` with a version parameter, commonly `version=0.0.4`. Starting with Prometheus 3.0, a target must return a valid supported content type; a missing or invalid header can cause the scrape to fail. Therefore, a proxy that strips the header can break a previously valid endpoint even when the response body did not change.

Do not confuse exposition with scrape configuration. Exposition describes what the target returns. Scrape configuration describes where and how Prometheus requests it. If the target is down or unreachable, troubleshoot networking and discovery. If the target responds but reports a parse error, inspect the body and response headers.

### Metadata and samples

Text exposition is line-oriented. A comment beginning with `#` is ordinarily ignored. Two comment forms carry metadata. A `HELP` line gives a metric name and explanatory text. A `TYPE` line declares one of the supported metric types, such as counter, gauge, histogram, summary, or untyped. A `TYPE` declaration must appear before the first sample for that metric. Only one `HELP` and one `TYPE` line may exist for a given metric name in the exposition.

A sample line contains a metric name, optional labels in braces, a numeric value, and optionally a timestamp. Labels are key-value dimensions. For example, method and response code can distinguish request series without inventing a separate metric name for every combination. Label values are quoted strings. Backslash, quote, and newline characters must be escaped inside label values. The value is a floating-point number; special values such as `NaN`, `+Inf`, and `-Inf` are syntactically valid, although an application should not use them to conceal failed instrumentation.

Each combination of metric name and labels must identify a unique sample line in a single exposition. Duplicate combinations make ingestion behavior undefined. Keep metric names and labels stable, and avoid putting unbounded user input such as raw URLs, account identifiers, or request IDs in labels. That is a cardinality design issue as well as an exposition concern: every distinct label set creates another time series.

### Compound metric conventions

Histograms and summaries are represented through related sample names. A histogram named `checkout_duration_seconds` uses bucket samples ending in `_bucket`, a `_sum` sample, and a `_count` sample. Every histogram includes a `le="+Inf"` bucket, and its value equals the count. Bucket bounds appear in increasing numerical order. A summary uses quantile-labeled samples under the base name, plus `_sum` and `_count` samples. These conventions let readers and tools interpret related observations together.

Metadata does not replace correct values. A `TYPE` line that says `counter` cannot make a value behave like a counter if application code resets it unexpectedly. Likewise, a `HELP` line should describe what is measured and its unit. Use client libraries when available because they implement the format and provide instrumentation primitives. Hand-building text may be useful for a tiny controlled exporter, but it transfers escaping and consistency responsibilities to the author.

### Format choices

| Choice | Typical use | Operational consideration |
|---|---|---|
| Prometheus text | Human-readable endpoint and common client output | Easy to inspect, but needs correct line syntax and escaping |
| Prometheus protobuf | Binary exposition with a schema | Less readable by eye, with structured encoding |
| OpenMetrics text | Interoperable text format with additional conventions | Uses its own content type and terminates the document with `# EOF` |

The scraper and target negotiate or select supported protocols according to configuration and response headers. Do not label one payload as another format merely to satisfy a proxy. Validate the actual format and content type together.

## How it works in practice

The checkout team exposes a counter and a histogram. The first review checks a direct response from the application host, before editing the Prometheus job. A simplified valid text response is:

```text
# HELP checkout_requests_total Completed checkout requests.
# TYPE checkout_requests_total counter
checkout_requests_total{result="accepted"} 18
checkout_requests_total{result="rejected"} 2
# HELP checkout_duration_seconds Time spent completing checkout.
# TYPE checkout_duration_seconds histogram
checkout_duration_seconds_bucket{le="0.25"} 12
checkout_duration_seconds_bucket{le="1"} 17
checkout_duration_seconds_bucket{le="+Inf"} 20
checkout_duration_seconds_sum 8.4
checkout_duration_seconds_count 20
```

The last line ends with a line feed. Each label set is unique. The histogram buckets are ordered and cumulative: the `+Inf` bucket equals the count. In an actual HTTP response, the endpoint also returns a content type that identifies the exposition protocol. The team checks it with an HTTP client and inspects headers, not only the rendered body.

The deployed response instead has two defects. A reverse proxy changed the content type to `application/json`, and the generator emitted the same `result="accepted"` series twice. The administrator first requests the endpoint directly from the target and through the proxy. The direct response has the expected text content type and unique samples. The proxied response has the JSON header, so the proxy route is implicated. The team corrects proxy header preservation, then fixes the generator to aggregate accepted events before rendering one sample per label set.

An operational validation sequence is:

1. Confirm the configured target address and metrics path from the Prometheus target page or scrape configuration.
2. Request that exact path from a host with equivalent network access. Save the response headers and body as incident evidence.
3. Check that the response content type matches the actual exposition format and that the body has the expected syntax.
4. Inspect `HELP` and `TYPE` placement, numeric values, quoting, escaping, and duplicate name-label combinations.
5. For histograms, check bucket ordering, the positive infinity bucket, and agreement between that bucket and `_count`.
6. Retry a scrape and confirm that the target is healthy and the expected series appear.

If the body is correct but the target remains down, stop changing exposition and investigate reachability, TLS, authentication, and scrape path configuration. If parsing fails, retain the exact response and compare it with the format rules. This split avoids a common incident pattern where an administrator changes service discovery to compensate for a parser error.

:::predict A metric explorer shows `queue_depth{team="billing"}` at 7 before a deployment and `queue_depth{team="payments"}` at 7 afterward. The numeric value and metric name are identical, but the label changed. An engineer wants to join the two as one continuous series. How should the operator interpret this data model evidence?
A time series identity includes the metric name and its complete label set. Changing `team` creates a different series identity even when the value is unchanged. Investigate whether the deployment changed instrumentation or ownership metadata, and handle the two series explicitly in analysis. Do not silently treat the label change as continuity of one series.
:::

:::warning Common pitfalls
- **Treating every comment as metadata.** Only `HELP` and `TYPE` have defined metadata meaning in the text format. Other comments are ignored.
- **Putting `TYPE` after the first sample.** Move it before samples for that metric so parsers can interpret the family correctly.
- **Repeating a sample with identical labels.** Make the producer emit one value per unique series identity.
- **Using a valid body with the wrong response header.** Check content type as well as bytes, especially through proxies.
- **Hand-writing histogram buckets inconsistently.** Keep bounds ordered and make the `+Inf` bucket equal the count.
- **Encoding changing request IDs as labels.** Use bounded dimensions; put event-specific investigation data in logs or traces.
:::

:::exam-lens Exam focus
- Identify the parts of a text sample line and the role of optional labels and timestamps.
- Explain what `HELP` and `TYPE` metadata communicate and where `TYPE` belongs.
- Diagnose a scrape parse failure by checking payload syntax and content type.
- Recognize the bucket, sum, and count samples in a classic histogram exposition.
:::

## Summary

- Exposition is the target-to-scraper data contract; scrape configuration is a separate concern.
- Text responses use line-oriented samples, optional metadata, and escaped label values.
- A unique metric name and label set identifies one series in an exposition.
- The content type must accurately identify the supported response format.
- Histogram buckets, sum, and count follow linked naming and consistency conventions.
