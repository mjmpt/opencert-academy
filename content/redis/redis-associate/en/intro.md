---
exam: redis-associate
lang: en
level: Associate
summary: Prepare across all five Redis Associate Developer domains, from data structures and caching to client handling and transactions.
audience: Python developers and administrators preparing for the Redis Associate Developer exam who can read Python
  and basic Redis commands.
goal: Choose a Redis structure that supports the application's reads and writes, then use redis-py to implement
  and check the model.
topics:
- Redis strings, hashes, JSON documents, lists, sets, and sorted sets
- Choosing structures from access patterns and update boundaries
- Python redis-py commands for common data modeling tasks
- Key design, type checks, and safe production troubleshooting
origin: ai-draft
status: draft
sources:
- url: https://redis.io/certifications/developer/
  title: Redis Associate Developer certification (Redis)
  checked: '2026-12-13'
  expect:
  - Redis Associate Developer
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python) (Redis)
  checked: '2026-12-13'
  expect:
  - Python client for Redis
---

The Redis Associate Developer exam is offered in English. At registration, candidates select a programming client track; this course follows the Python track with redis-py. The exam guide lists JavaScript with node-redis, Java with Jedis, Python with redis-py, and .NET/C# with StackExchange.Redis as separate client tracks. Those are not exam languages. The language of this course and exam is English.

This course covers the full Redis Associate Developer exam scope: data modeling with strings, hashes, JSON, lists, sets, and sorted sets; cache-aside and expiration; persistence, key lifecycle, and operational commands; client connections and protocol behavior; and atomic operations, pipelines, transactions, and WATCH. Python examples use redis-py, matching one of the exam guide’s client tracks. Choose structures by the operations the application actually performs, such as field reads, membership checks, ordered ranking, or document-path updates. Each model trades off convenient operations, representation, and client handling.

The examples assume a Redis server is already available and `redis-py` is installed. They teach data modeling and common commands. They do not cover every Redis product extension or replace operational documentation for a production deployment. Keep records small enough for their expected reads, use stable key names, and validate decisions with workload measurements in your own environment.
