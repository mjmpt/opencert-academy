---
id: cplus-l-5.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-5.3]
lang: en
title: "REST, SOAP, RPC, GraphQL and WebSocket: choosing an integration style"
summary: "Compares the shapes of REST, SOAP, RPC, GraphQL, WebSocket and event-driven integration, and turns a latency or fan-out requirement into one style choice."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Glossary/REST
    title: "REST (MDN)"
    checked: 2027-01-02
    expect:
      - "beginners can assume a rest api means an http service that can be called using standard web libraries and tools."
      - "services are deemed restful when they adhere to these constraints."
  - url: https://www.rfc-editor.org/rfc/rfc6455
    title: "RFC 6455, The WebSocket Protocol (IETF)"
    checked: 2027-01-02
    expect:
      - "a pong frame may be sent unsolicited."
      - "example: a data center might have a server that responds to websocket requests with an appropriate handshake and then passes the connection to another server to actually process the data frames."
  - url: https://graphql.org/learn/
    title: "GraphQL (GraphQL Foundation)"
    checked: 2027-01-02
    expect:
      - "lesson 13 federation learn how graphql federation enables modular, scalable apis by composing services into a unified schema."
  - url: https://www.w3.org/TR/soap12-part1/
    title: "SOAP Version 1.2 Part 1: Messaging Framework (W3C)"
    checked: 2027-01-02
    expect:
      - "using xml technologies, an extensible messaging framework"
      - "soap envelope"
  - url: https://www.w3.org/TR/wsdl20/
    title: "Web Services Description Language Version 2.0 (W3C)"
    checked: 2027-01-02
    expect:
      - "an xml language for describing web services"
  - url: https://www.rfc-editor.org/rfc/rfc5531
    title: "RPC: Remote Procedure Call Protocol Specification Version 2 (IETF)"
    checked: 2027-01-02
    expect:
      - "remote procedure call (rpc) version 2 protocol"
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/cloud-design-patterns/publish-subscribe.html
    title: "Publish-subscribe pattern (AWS)"
    checked: 2027-01-02
    expect:
      - "decouples a message sender"
      - "asynchronous communications"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Valemont University lab dashboard

A research lab at Valemont University feeds instrument readings into a student portal. The current integration calls four separate endpoints for one screen, and the page takes seconds to fill on the campus wireless network. A second team wants readings to appear on a wall display within a second of measurement, without the browser asking for updates every few seconds. The architect asks for a short written decision: which integration style each feature should use, and what each choice costs in latency, coupling, and operational work.

:::

## REST treats resources as addresses over HTTP

A REST API commonly uses HTTP and standard web tooling, but not every HTTP API follows all REST constraints. In a RESTful design, resources have identifiers and interactions follow the style's constraints. Requests are designed to be stateless, and HTTP methods commonly express operations such as reading or changing a resource. Responses can be cached when the response's cache directives and request allow it.

```http
GET /v1/instruments/17/readings?limit=2 HTTP/1.1
Host: portal.example.edu

200 OK
[{"id": 8841, "celsius": 21.4}, {"id": 8842, "celsius": 21.5}]
```

REST is widely used for HTTP APIs because standard tooling can call it. A screen that needs several related objects might make several calls, depending on how the API is designed. An endpoint can also return more fields than a particular screen uses, but that is not required by REST. HTTP caching can help when the response's cache directives and request allow it.

## SOAP and RPC call an operation by name

SOAP and RPC take an operation-oriented approach: the client invokes an operation rather than addressing a resource. SOAP defines an XML-based messaging framework with an envelope and extensible headers. A service description can use WSDL to describe its interface and messages. Security and transaction behavior depend on additional specifications and the service design; SOAP alone does not provide a universal message-security or transaction policy. The XML envelope and generated tooling can add payload and maintenance overhead.

RPC takes the idea more directly. The client invokes a remote procedure as if it were a local function, passing arguments and receiving a result. Implementations define the procedure interface and how values are represented on the wire. That interface couples the caller to the service: changing an argument or result can break callers unless the change remains compatible or a new interface version is introduced.

## GraphQL asks for the fields it needs

GraphQL puts a schema between client and server and lets the client select the fields it wants. Instead of several resource calls, a screen sends one query that walks from a starting object into related records and returns exactly the selected shape. The GraphQL documentation describes validation rules that check a query against the schema before it runs, so a malformed query fails early with a clear error rather than at the data layer.

```graphql
query ReadingScreen {
  instrument(id: 17) {
    name
    location { room }
    readings(limit: 3) { celsius takenAt }
  }
}
```

The same schema can be composed from several services through federation, which the GraphQL learning material describes as a way to build modular APIs into a single schema. That helps large organizations keep one entry point while teams own their types. The costs are real: the server must protect itself from expensive queries, and HTTP caching by URL no longer applies in the simple way it does for REST, so caching moves to the client or a normalized store.

## WebSocket keeps one connection open in both directions

WebSocket solves a different problem: the server needs to send data without waiting for a new request. RFC 6455 defines the protocol. A client sends an HTTP request that asks to upgrade the connection; the server replies with a handshake, and from then on both sides exchange frames over the same connection. A message on the wire can span one or more frames, and control frames carry ping and pong for liveness, with a pong allowed even when no ping asked for it.

```js
const socket = new WebSocket("wss://portal.example.edu/readings");
socket.addEventListener("message", (event) => {
  render(JSON.parse(event.data));
});
```

For the wall display, the gateway or a relay holds the connection and pushes each reading as a frame, so the delay is the network path rather than a polling interval. The price is state. A persistent connection occupies memory on the server, needs a load balancer that understands upgrades, and must reconnect after a network drop. For browser clients, authentication can be tied to the HTTP handshake, for example through existing session credentials, but the application must choose and enforce its authentication and authorization policy. A token that expires during a long connection also needs a deliberate policy.

## Event-driven integration separates producer from consumer

An event-driven design goes one step further: the producer announces that something happened, and consumers react when they are ready. The producer publishes to a broker, queue, or topic and does not know who reads it. The archive service and the wall display relay can both subscribe to the same stream of readings without the instrument gateway changing.

That decoupling can support fan-out when a broker or queue buffers delivery: a producer can publish without calling each consumer directly. It does not guarantee that a slow consumer can never affect the producer. Queue limits, backpressure, retries, and synchronous processing can still create coupling. Consumers should tolerate duplicate delivery when the system can retry messages, often by making handling idempotent. Teams also need a policy for repeated failures, such as a dead-letter queue, and version their event schema while old and new consumers coexist.

## Matching the style to the traffic

| Style | Shape of the interaction | Best fit | Main trade-off |
|---|---|---|---|
| REST | Request and response per resource over HTTP | Public CRUD APIs and simple lookups | Several calls per screen and fixed resource shapes |
| SOAP | XML message with a formal contract | Existing enterprise and regulated interfaces | Verbose payloads and heavier tooling |
| RPC | Remote function call with typed arguments | Internal service to service calls | Tight coupling to method signatures |
| GraphQL | One query selecting fields from a schema | Screens that need several related records | Server side query cost and caching effort |
| WebSocket | Persistent bidirectional connection with frames | Live dashboards and chat | Stateful connections and reconnect handling |
| Event-driven | Producer publishes, consumers react later | Fan-out to several independent consumers | Delivery guarantees and schema management |

The portal screen at Valemont illustrates the arithmetic. Four sequential REST calls at 250 ms each add 1000 ms before the screen is complete, and on a mobile radio each request also pays a connection setup cost. One GraphQL query that returns the same fields in a single round trip at 300 ms cuts roughly 700 ms from the load:

```text
four_calls = 4 x 250 ms = 1000 ms
one_query  = 300 ms
saving     = 1000 ms minus 300 ms = 700 ms per screen
```

That comparison is not an argument that GraphQL always wins. If the screen needs one object and the response is cacheable, a single REST call at 120 ms is simpler and faster to operate. The style follows the shape of the traffic.

:::exam-lens Matching the integration style to the traffic

Objective 5.3 tests whether you can match a communication need to a style. Use the shape of the exchange. A lookup or a create, read, update, delete operation fits REST. A screen that needs several related objects in one round trip fits GraphQL, which lets the client select fields. A live feed where the server must push without a new request fits WebSocket, which starts with an HTTP handshake and then carries frames both ways. Work that several consumers handle independently fits an event-driven design. The common wrong turn is choosing WebSocket for occasional polling or REST for a bidirectional live feed, and a second is treating GraphQL as a database query language rather than an API contract.

:::
