---
id: redis-l-008
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.4
lang: en
title: Rank changing items with Sorted Sets
summary: Use Sorted Sets for unique members ordered by score, with redis-py range and update operations.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/sorted-sets/
  title: Redis Sorted Sets
  checked: '2026-12-13'
  expect:
  - A Redis sorted set is a collection of unique strings (members) ordered by an associated score
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types
  checked: '2026-12-13'
  expect:
  - store a collection of unique strings with associated scores
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide
  checked: '2026-12-13'
  expect:
  - The Python client for Redis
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
A training platform shows a weekly leaderboard for maintenance teams. Each team should appear once, the platform must update a team’s score as new work closes, and operators need the top ten without downloading every score. A Python service currently stores score dictionaries in each web process. Different workers return different rankings because their local copies update at different times. A Redis Sorted Set gives the service one shared ranked collection with a score attached to each unique member.
:::

## What you need to know

### A member with a numeric score

A Sorted Set stores unique string members, each associated with a floating-point score. Redis orders members by score, and members with equal scores are ordered lexicographically by member value. This gives an application an ordered view without maintaining a separate sorted array in every worker. Adding the same member again updates its score rather than creating a second copy. That uniqueness makes a Sorted Set useful for rankings, priority indexes, scheduled tasks, and other collections where every member has an associated order value.

The score represents the ordering metric, not an arbitrary record. A team leaderboard may use points. A delayed-job index may use a due time. A “most recently active” list may use a timestamp represented as a number. Keep the primary record elsewhere if it has many fields; use the Sorted Set as an index from member to ordering score. Define score units and ranges explicitly. Redis scores are floating point, so avoid values that cannot be represented safely for the application’s precision requirements.

### Ranking direction and ranges

Sorted Set commands support ascending and descending order. `ZRANGE` reads by rank in ascending order, with rank zero representing the lowest score. `ZREVRANGE` returns the reverse ranking, so it is natural for a highest-score-first leaderboard. Newer Redis versions also support options on `ZRANGE` for reverse order and score ranges. Check the target Redis version and the redis-py command signature before choosing syntax for a deployed environment.

Rank ranges are inclusive. Therefore, a top-ten query uses ranks 0 through 9. A common error is to request 0 through 10 and show eleven entries. Score-range queries answer a different question from rank queries. A rank query asks for positions after ordering all members; a score query filters by numeric bounds. Use the one that matches the user requirement.

### Updates, ties, and identity

`ZADD` inserts members or changes their scores. In redis-py, `zadd` receives a mapping from member to score. Repeated updates for the same team replace its score unless an increment option is requested. `ZINCRBY` increments a member’s score and returns the resulting score. Choose overwrite or increment semantics based on the event model. If the event may be delivered twice, an increment can double-count; an overwrite based on a recomputed total may be safer.

Equal scores are valid. Redis uses member ordering to break ties, which is deterministic but may not match the product’s policy. If the application requires a secondary business sort, encode or calculate the ranking model deliberately. Do not assume insertion time breaks ties. If exact ties should display together, retrieve the score with each member and apply the presentation rule with enough information.

### Keep the index consistent

A Sorted Set often indexes records stored in a Hash, JSON document, or relational system. Updating the record and its score are separate operations unless the application uses a transaction or script. If an update can be interrupted between those writes, decide which value is authoritative and how to rebuild the index. A Sorted Set is useful because it supports ordered queries, but it does not automatically track changes in another datastore.

Expiration applies to the key as a whole in the common Sorted Set pattern. If a leaderboard key expires, all its members disappear with it. When each member needs independent lifecycle, use a design that explicitly handles member removal or a separate per-member structure. Also, deleting a member requires `ZREM`; changing a score to zero does not remove it. The distinction matters for rank counts and queries.

## How it works in practice

The platform receives authoritative weekly totals from its scoring service. It overwrites each team’s current total and reads the first ten teams in descending score order. In redis-py, `zadd` accepts a mapping with member keys and numeric score values. `zrevrange` can return scores with members so the response can display both values. The code below uses text members for readable output.

```python
import os
import redis

client = redis.Redis.from_url(
    os.environ["REDIS_URL"],
    decode_responses=True,
)

leaderboard = "training:weekly:2026-W50"

# These totals are recomputed by the authoritative scoring process.
client.zadd(leaderboard, {
    "team-north": 184.0,
    "team-coast": 211.0,
    "team-central": 184.0,
})

top_ten = client.zrevrange(leaderboard, 0, 9, withscores=True)
for team_id, score in top_ten:
    print(team_id, score)
```

First, scope the key to one competition period. That keeps last week’s members out of this week’s ranks and allows an explicit retention policy for the whole leaderboard. Second, overwrite totals from the scoring authority. This makes replaying the same total idempotent. Third, request ranks zero through nine because both endpoints count. Fourth, ask for scores with the results so the display does not issue one score lookup per team.

The example treats scores as numeric ranking values. If scores represent currency or another exact decimal quantity, decide how to encode precision before using floating-point scores. An integer minor unit such as cents can avoid fractional rounding for bounded values. If scores grow very large, validate that the chosen representation still preserves the distinctions the ranking needs.

For incremental events, the service could use `zincrby`, but that changes the retry and duplication behavior. A message acknowledged after the increment should not be processed twice without deduplication. A periodic reconciliation from authoritative totals can repair divergence. If the score update and event receipt must be atomic, model the idempotency marker and increment as one controlled Redis operation. Redis command atomicity for an individual command does not make an arbitrary sequence from multiple client calls atomic.

### Compare collection choices

| Structure | Stored relationship | Order | Typical query |
|---|---|---|---|
| List | Repeated values in sequence | Position order | Read or pop at an end, read a rank range |
| Set | Unique values | No defined order | Membership, cardinality, set algebra |
| Sorted Set | Unique member plus score | Score then member tie order | Top N, rank, score range |
| Hash | Fields mapped to values | No ranking semantics | Read or update attributes of one record |

### Operational checks

Before a migration, inspect a small known key in a non-production environment. Confirm the application’s member encoding, score direction, tie behavior, and the exact boundary of the requested page. Avoid `ZRANGE` or `ZREVRANGE` over the entire collection for a web request when only a page is needed. A leaderboard page should have a defined maximum size. If the business later asks for deeper pagination, consider stable cursor or snapshot behavior because ranks can shift while scores change.

When a team disappears, remove its member with `zrem`. When a team changes score, update the existing member. If an old key has the wrong Redis type, commands return a wrong-type error rather than converting it. Treat that as a schema or deployment issue. Do not blindly delete a production key to make an exception disappear. First confirm ownership, capture the intended recovery plan, and test the repair against a copy or staging dataset.

:::predict The dispatch dashboard shows team scores `north=42`, `south=42`, and `west=39`; the API’s top two sometimes returns south before north, while another worker returns north before south. The product owner says equal scores must be stable by team identifier. Which Redis behavior explains the difference, and what is the correct read to use?
Equal scores are ordered lexicographically by member, so the two workers should not disagree if they read the same Sorted Set and use the same direction. Inspect whether one code path reads the highest scores while the other reads the lowest scores, and compare the exact member strings. Use a descending score range for the top-ranked teams, and document the tie ordering as part of the API contract. Do not add a tiny score fraction to force a desired order. That changes ranking meaning and can collide with legitimate score values. A stable presentation can use an explicit secondary sort in application code if the required tie rule differs from Redis’s member ordering.
:::

```oca-lab
{
  "id": "redis-associate-008-ranking-triage",
  "type": "branch",
  "title": "Triage a leaderboard discrepancy",
  "prompt": "Use the observed scores and member identities to find a safe explanation and repair.",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "One shared leaderboard contains north=42, south=42, west=39. API logs show worker A used a descending range and worker B used an ascending range. What should the operator conclude first?",
      "choices": [
        {
          "label": "The readers request opposite score directions; align both on the documented top-score range and verify the returned members.",
          "next": "verify",
          "verdict": "best",
          "outcome": "A concrete read-path difference explains the mismatch",
          "explain": "The evidence identifies different range directions. Fix the query consistently before changing stored scores or rebuilding the data."
        },
        {
          "label": "Write a second copy of every member with a small score adjustment so both workers show the same order.",
          "verdict": "avoid",
          "outcome": "Ranking data is distorted and duplicates may be introduced",
          "explain": "The stored scores already provide the ranking. Artificial offsets conceal a read-direction defect and can alter real score comparisons."
        }
      ]
    },
    "verify": {
      "prompt": "Both workers now use the descending range. The response includes north then south at score 42, followed by west at 39. What should the team record?",
      "choices": [
        {
          "label": "Treat the order of equal scores as random and tell support to retry until the display looks right.",
          "verdict": "avoid",
          "outcome": "The observed contract remains unexplained",
          "explain": "Retries do not fix deterministic query differences. Equal-score ordering and requested direction should be understood and verified."
        },
        {
          "label": "Record the range direction and equal-score member ordering in the API behavior, then retain a regression check using the observed values.",
          "verdict": "best",
          "outcome": "The repaired behavior is reproducible and interpretable",
          "explain": "A small evidence-based check protects the ranking contract without inventing score precision or duplicating members."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a List for a live leaderboard.** Inserting at the correct rank requires application-side reordering. Store member scores in a Sorted Set.
- **Reading ranks 0 through 10 for ten results.** Both endpoints are included. Use 0 through 9.
- **Assuming equal scores follow insertion order.** Member value breaks ties lexicographically. Implement any different business policy explicitly.
- **Incrementing on replayable events without deduplication.** Retries can count an event twice. Use idempotent totals or a deduplication design.
- **Treating a score of zero as deletion.** The member remains present. Use `ZREM` when removal is intended.
- **Expecting a Sorted Set to update another record automatically.** Maintain the index and source record through a consistency strategy.
:::

:::exam-lens Exam focus
- Identify data that requires unique members with an associated ordering score.
- Distinguish rank-based range queries from score-based filtering.
- Apply ascending versus descending order to top or bottom ranking requests.
- Recognize inclusive rank boundaries and deterministic tie handling.
- Select overwrite, increment, or member removal according to update semantics.
:::

## Summary

- Sorted Sets combine unique members with numeric scores and ordered access.
- Use descending rank ranges for a highest-score-first top list.
- Rank boundaries are inclusive, so ten results use ranks zero through nine.
- Equal scores use member ordering unless the application implements another policy.
- Increment operations need a retry and deduplication plan when events can repeat.
- Maintain Sorted Set indexes consistently with their authoritative records.
