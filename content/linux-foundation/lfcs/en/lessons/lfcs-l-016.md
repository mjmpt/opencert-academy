---
id: lfcs-l-016
exam: lfcs
objective_ids:
- lfcs-networking-8
lang: en
title: Put a reverse proxy and load balancer in front of services
summary: Route client requests through a proxy, distribute them across backends, and verify health and request handling.
origin: ai-draft
sources:
- url: https://nginx.org/en/docs/http/ngx_http_proxy_module.html
  title: Module ngx_http_proxy_module (nginx)
  checked: '2026-12-13'
  expect:
  - allows passing requests to another server
  - proxy_pass
- url: https://nginx.org/en/docs/http/load_balancing.html
  title: Using nginx as HTTP load balancer (nginx)
  checked: '2026-12-13'
  expect:
  - defaults to round-robin
  - least-connected
- url: https://www.haproxy.com/documentation/haproxy-configuration-tutorials/reliability/health-checks/
  title: Health checks (HAProxy)
  checked: '2026-12-13'
  expect:
  - only healthy servers are kept in the load balancing rotation
  - active health check
- url: https://nginx.org/en/docs/http/ngx_http_upstream_module.html#server
  title: "nginx HTTP upstream server parameters"
  checked: '2026-12-23'
  expect:
  - "max_fails"
  - "fail_timeout"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Move a storefront behind a redundant entry point
A small online retailer has two application servers behind one public Linux gateway. During the lunch rush, operators need a single client endpoint, a way to distribute HTTP requests, and a way to remove a failed application instance from service. The administrator must configure request forwarding without exposing backend ports directly and must distinguish a reverse proxy from a network-level router.
:::

## Reverse proxy, balancing and upstream health

### The proxy is the client's application endpoint

A reverse proxy accepts a request on behalf of an upstream application. The client connects to the proxy, and the proxy makes a separate connection to a backend. The backend can remain on a private address space with firewall rules that accept traffic only from the proxy. This creates a useful control point for TLS termination, access logging, request routing, and backend selection. It does not by itself make the proxy highly available. If the single proxy host fails, clients still lose the entry point unless a separate availability design exists.

The proxy must preserve the information the application needs. For HTTP applications, that often includes the original host and client address. Proxy headers are input from a client unless the proxy replaces or validates them. The backend should trust forwarding headers only from known proxy addresses. Otherwise, a client may claim a false source address or scheme. Configure a clear trust boundary across the proxy and application rather than treating a header name as proof of authenticity.

### Load balancing selects among upstreams

A load balancer distributes requests or connections across multiple backends. nginx's HTTP upstream module supports round-robin by default, least-connected selection, and IP-hash behavior. Round-robin is straightforward when backends have similar capacity and request duration. Least-connected can help when requests remain open for different lengths of time. IP hash can provide a degree of client affinity, but it does not replace shared sessions or application-level state management.

Load balancing only improves service when the application can safely run on multiple instances. A local session file on one backend can make a later request fail when it reaches another server. Shared session storage, stateless application design, or a deliberate affinity scheme may address this. Database schema changes and background jobs also need coordination. The proxy cannot make incompatible application versions safe to run together.

A basic nginx configuration defines a named upstream and forwards a location to it. When no alternative method is configured, nginx distributes requests using round-robin. The proxy module passes requests to another server, while the upstream configuration determines the backend group. Keep routing rules narrow so one location does not accidentally expose an administrative path or send static assets to the wrong service.

### Health is more than a listening port

Health checks help a load balancer decide whether a backend should receive traffic. A TCP check establishes that a port accepts a connection. It does not establish that the application can serve a valid request or reach its database. An HTTP check can evaluate a response status or content, but its endpoint must accurately represent readiness. A shallow health endpoint may return success while a critical dependency is unavailable. A costly endpoint can create unnecessary backend load.

Active checks periodically probe servers; passive checks observe real traffic failures. When failure and success thresholds are configured, a backend can be removed and later restored after a sequence of checks. Tune checks to fit the service's response time and failure behavior. Too-sensitive thresholds can cause flapping, while slow checks can leave a broken server in rotation. Confirm the exact features and defaults for the chosen proxy version before relying on them.

| Design choice | Useful when | Limitation to plan for |
|---|---|---|
| Reverse proxy | Hide backend addresses and centralize HTTP handling | Proxy becomes a critical entry point |
| Round-robin | Similar backends and broadly similar request costs | Does not consider current active work |
| Least-connected | Requests have uneven durations | Connection count may not equal CPU or application load |
| IP hash | A service needs simple client affinity | Client address changes and uneven distribution can create problems |
| TCP health check | Confirm a backend port accepts connections | Application may still be unable to serve correctly |
| HTTP health check | Validate an application endpoint | Endpoint and thresholds must represent real readiness |

## Validate the nginx configuration and backend path

The retailer's services listen on `10.20.4.21:8080` and `10.20.4.22:8080`. The proxy has a public-facing interface and a private interface on the backend subnet. The firewall permits client traffic to the proxy and permits backend traffic from the proxy host only. In this example, the proxy configuration includes an upstream group and a forwarding location.

```nginx
http {
    upstream shop_app {
        server 10.20.4.21:8080;
        server 10.20.4.22:8080;
    }

    server {
        listen 80;
        server_name shop.example.test;

        location / {
            proxy_pass http://shop_app;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
        }
    }
}
```

The sample host name is reserved for documentation. Replace it with the service's actual name only in the authorized environment.

Before reloading, run the proxy's configuration test command, inspect the service logs, and retain the prior known-good configuration. Make a request through the public name and inspect the response and access log. Then test each backend through the proxy's controlled path. A direct backend request from an administrator may help isolate the application, but it does not prove that the proxy route, headers, TLS, or client DNS are correct.

For availability, use the proxy's documented health-check mechanism and a readiness endpoint owned by the application team. For example, a check should fail when the application cannot perform the essential operation the endpoint represents. Do not equate ICMP reachability with HTTP readiness. After enabling checks, observe the backend state and test with one backend intentionally stopped in a lab or approved window. Confirm that existing requests behave as expected and new requests continue through the remaining server.

Treat the proxy host as a security boundary. Restrict its administrative access, keep backend listeners off public interfaces, and log enough context to correlate a client request with an upstream response. Avoid logging credentials or sensitive request bodies. Monitor connection errors, response codes, backend latency, and resource use. If the proxy itself saturates CPU, connections, file descriptors, or bandwidth, adding application servers will not solve the bottleneck.

### Trace a failed request systematically

When a user reports a timeout, test each hop in sequence. Resolve the service hostname from a client network and confirm that it returns the intended proxy address. Test the proxy listener from that client. On the proxy host, inspect the service status and listening sockets, then review the access and error logs for the request time. Status and upstream timing fields can narrow the failure to the proxy or backend, depending on the log format.

Next verify the private path from the proxy to each backend. Confirm the route, firewall decision, listener address, and application response. A service bound only to `127.0.0.1` cannot accept a connection from a separate proxy host. Test the exact backend port from the proxy.

If one backend fails while the other works, compare application versions, configuration, certificates, and dependency access. If both fail, suspect a shared issue such as a proxy configuration error, DNS resolution from the proxy, or a common database outage. Preserve timestamps and request identifiers so the application team can correlate logs. Avoid repeatedly retrying state-changing requests because a client timeout does not prove that the backend never completed the operation.

The nginx upstream module documents passive handling of unsuccessful communication through `max_fails` and `fail_timeout`. With two upstream servers, `max_fails=3 fail_timeout=30s` sets a threshold of three failures in 30 seconds and a 30-second period of unavailability after the threshold is met. The proxy's next-upstream settings determine what it counts as a failure. The block above represents the `http` part of a larger nginx configuration and should be merged into that context. Use the complete configuration for `nginx -t`, and check readiness with a documented application endpoint independent of passive status.

```console
$ sudo nginx -t
```

## Bad health evidence and proxy boundaries

- **Forwarding to a public backend address.** Use a controlled private route and firewall rules that limit backend access.
- **Assuming the proxy validates every forwarded header.** Replace or trust client metadata only at a defined proxy boundary.
- **Using IP hash as durable session storage.** Client address affinity can change; design application state explicitly.
- **Checking only that a TCP port opens.** Add an application-level readiness check when service health depends on more than a listener.
- **Making health checks too aggressive.** Match intervals and thresholds to normal latency and recovery behavior.
- **Reloading untested configuration.** Run the syntax check and preserve a rollback path before activation.

:::exam-lens Separate proxy routing from backend readiness
- Trace a client request through a reverse proxy to one of several backend servers.
- Compare round-robin, least-connected, and IP-hash selection based on workload needs.
- Explain what a TCP or HTTP health check establishes and what it cannot establish.
- Diagnose the proxy, firewall, backend listener, headers, and application as separate layers.
:::

## Record proxy and service checks

- A reverse proxy receives requests for backend services and forwards them.
- A load balancer selects among upstream servers using a configured method.
- Health checks determine whether a backend remains eligible for traffic.
- Proxy headers require a clear trust boundary between clients, proxy, and application.
- Validate configuration and test through the client-facing route before closing a change.
