---
id: pcpp1-l-035
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-4.1
lang: en
title: Choosing a network interface for a service integration
summary: Distinguish application protocols, transport sockets, addressing, and client-server roles before selecting
  a Python networking interface.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/socket.html
  title: socket, Low-level networking interface
  checked: '2026-12-23'
  expect:
  - A pair (host, port) is used for the AF_INET address family
  - "Set blocking or non-blocking mode of the socket"
- url: https://docs.python.org/3/library/urllib.request.html
  title: urllib.request, Extensible library for opening URLs
  checked: '2026-12-23'
  expect:
  - module defines functions and classes which help in opening URLs
  - The optional timeout parameter specifies a timeout in seconds
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A service design needs a documented integration boundary

A regional logistics company needs a nightly Python job to read shipment status from a partner's HTTPS API. A separate internal diagnostic tool must check whether a TCP service is listening on a known host and port. The team must choose an interface that matches each task and explain why a successful connection does not by itself prove that the application request succeeded.

## Addresses, transports, and application contracts

### Client and server roles

Network communication has participants with different responsibilities. A server waits for incoming requests at an address, while a client initiates communication with a server. Those roles describe a particular exchange, not a permanent property of a computer. A host can run a server for one connection and act as a client for another. In the shipment example, the partner API is the server and the scheduled Python job is the client.

An address identifies where a client should reach a server. For an IPv4 TCP endpoint, Python's `socket` interface represents the address as a host and an integer port, such as `("api.partner.example", 443)`. The hostname may resolve to an address through DNS. Resolution can return multiple addresses, and the selected address can depend on system configuration. For repeatable diagnostics, use a known numeric address when appropriate, while retaining the hostname for normal HTTPS requests so certificate and virtual-host behavior can work correctly.

### Protocol layers and service choice

An application protocol defines the meaning and format of messages. HTTP specifies methods, headers, status codes, and message bodies. HTTPS is HTTP protected by TLS. TCP supplies a reliable, ordered byte stream between endpoints. IP routes packets between hosts. A socket is the programming interface that exposes transport communication to Python; it does not automatically define the meaning of application data.

Use a higher-level HTTP client for ordinary web APIs. Python's `urllib.request` can open URLs and provides facilities for HTTP behavior such as redirects and cookies. Its `urlopen` function accepts a timeout for blocking operations. For lower-level protocols or custom framing, the `socket` module gives control over the connection and byte exchange. The choice is about the job's abstraction level. A raw TCP connection to port 443 does not perform TLS or issue an HTTP request merely because the port is commonly used for HTTPS.

### Addressing and transport

An IP address identifies a network interface at the IP layer. A port identifies a transport endpoint on that host. A TCP connection is commonly identified by its local and remote addresses and ports. A client normally asks the operating system to choose a temporary local port, then connects to a server's known port. The server binds to an address and port and listens for clients. Firewalls, routing, DNS, and service configuration can each prevent a connection even when the Python code is syntactically valid.

TCP and UDP have different delivery models. TCP establishes a connection and provides an ordered byte stream. Applications must still define message boundaries, because one `recv` call does not necessarily correspond to one complete application message. UDP sends separate datagrams without establishing a TCP-style stream. It can suit protocols that handle loss or timing at the application layer, but it does not guarantee delivery or ordering. Do not select TCP or UDP based only on a port number; follow the protocol specification.

### REST and sockets are different concepts

REST describes constraints for designing networked application interfaces. HTTP APIs often use resource-oriented URLs and methods such as GET, POST, PUT, PATCH, and DELETE. These methods express application intent. Sockets provide lower-level endpoint communication. A REST client can use sockets underneath, but writing socket code does not automatically make a system RESTful. Likewise, an HTTP request can be sent by a standard library client without the application managing socket lifecycle itself.

For an API integration, the team should distinguish network reachability from application correctness. A successful TCP handshake shows that a connection was established to an endpoint at that time. It does not show that the API accepted credentials, that a path exists, that a response has valid JSON, or that a shipment record is current. Each layer needs a suitable check and a useful error report.

### Comparison of interfaces

| Need | Suitable interface | What it handles | What the application still handles |
|---|---|---|---|
| Read a partner HTTP API | `urllib.request` or another HTTP client | URL request and HTTP response handling | API semantics, validation, retries, and business decisions |
| Exchange a custom TCP message | `socket` | Transport connection and byte operations | Framing, encoding, protocol rules, and timeouts |
| Send independent datagrams | UDP socket | Datagram send and receive operations | Loss, ordering, retries, and message validation |
| Check whether a port accepts TCP | TCP socket connection attempt | Connect success or operating-system error | Whether the application protocol is healthy |

## Inspect a locally configured service URL

For the shipment job, use an HTTP interface and set a finite timeout. The following example makes a GET request and reads a bounded response. Production code should also validate the returned status and payload shape, and should avoid logging secrets from response headers.

```python
from urllib.request import urlopen

url = "https://api.partner.example/v1/shipments/active"

try:
    with urlopen(url, timeout=8) as response:
        status = response.status
        body = response.read(64_000)
except TimeoutError:
    print("Partner API did not respond before the deadline")
except OSError as exc:
    print(f"Network or protocol failure: {exc}")
else:
    if status == 200:
        print(f"Received {len(body)} bytes")
    else:
        print(f"Unexpected HTTP status: {status}")
```

The context manager closes the response when processing ends. A timeout limits how long a blocking network operation waits, but it is not an end-to-end job deadline across every operation in a larger workflow. If the code parses JSON afterward, parsing errors need their own handling. If the endpoint returns a non-success HTTP response, Python can raise `HTTPError`, which is also a `URLError` subclass and carries status information. The error path should report the endpoint and status without printing credentials.

For a controlled TCP diagnostic, a socket connection can test whether a service endpoint accepts a connection:

```python
import socket

target = ("192.0.2.40", 8443)

try:
    with socket.create_connection(target, timeout=3) as connection:
        print(f"TCP connection established to {connection.getpeername()}")
except TimeoutError:
    print("Connection attempt timed out")
except OSError as exc:
    print(f"Connection failed: {exc}")
```

The address uses the documentation-only TEST-NET-1 range, so substitute an approved internal test endpoint before running a diagnostic. `create_connection` makes a TCP connection attempt; it does not send an HTTP request. The `with` block closes the socket even if the body raises an exception. A successful result should be recorded as transport reachability, not as confirmation that a particular API operation works.

For troubleshooting, record the hostname or numeric address used, the port, the timestamp, the timeout, and the exception class. Compare DNS resolution from the job host with resolution from an operator workstation. A different result can explain why a local test succeeds while a scheduled service fails. Confirm routing and firewall policy with the responsible network team. Do not respond to a timeout by increasing the timeout indefinitely. First determine whether the delay is expected and whether the job has an overall execution budget.

## Parse a configured URL without making a network request

The [Python urllib.parse reference](https://docs.python.org/3/library/urllib.parse.html#urllib.parse.urlsplit) documents splitting a URL into scheme, network location, path, query, and fragment. The fixture uses a syntactically complete loopback URL and checks the application contract independently.

```python
from urllib.parse import urlsplit

configured = "http://127.0.0.1:8080/reports?view=summary"
parts = urlsplit(configured)
assert parts.scheme == "http"
assert parts.hostname == "127.0.0.1" and parts.port == 8080
assert parts.path == "/reports" and parts.query == "view=summary"
print(parts.path)
```

The scheme describes the application protocol the client intends to use. The hostname and port describe an endpoint, while the path and query select an application resource and view. Splitting the string does not open a socket or prove that a service is listening. Treat parsing as one check on a configured URL. A deployment that requires HTTPS or an allowlisted host needs separate validation of those requirements before connecting.

## Keep address parsing separate from service validation

- **Treating a port check as an application test.** A TCP handshake says nothing about credentials, URL paths, or response content. Test the actual API operation separately.
- **Using raw sockets for routine HTTP work.** This forces the application to implement HTTP details that a client library already handles. Choose sockets when the protocol requires that level of control.
- **Assuming a socket sends complete messages.** TCP is a byte stream. Define framing and continue receiving until the application message is complete.
- **Leaving blocking operations without a timeout.** A stalled peer can hold a worker indefinitely. Set a deadline that fits the job's service expectations.
- **Confusing host and port.** DNS resolves a hostname to an address, while a port selects the service endpoint on that host. Check both when diagnosing connection failures.

## Recognize network layers and boundaries for the exam

- Explain the client-server roles in a described exchange.
- Distinguish an application protocol such as HTTP from a transport socket.
- Recognize IPv4 socket addresses as host and port pairs.
- Select a high-level HTTP client for an HTTP API and a socket for lower-level exchange.
- Interpret a connection success as reachability evidence rather than proof of application health.

## Check the interface contract before connecting

- A client initiates a request, and a server accepts requests at an endpoint.
- IP addressing identifies the host interface, while a port identifies a transport service.
- TCP provides a byte stream, so applications must define message framing.
- REST describes application interface constraints; it is not a socket type.
- Use an HTTP client for web APIs and set a finite timeout for blocking work.
- A TCP connection test checks reachability, not the full application transaction.
