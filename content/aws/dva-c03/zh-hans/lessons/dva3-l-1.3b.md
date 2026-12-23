---
id: dva3-l-1.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: zh-hans
title: DynamoDB 索引、Query 与 Scan 对比以及读取一致性
summary: 全局二级索引与本地二级索引、投影、Query 与 Scan 行为、分页与筛选，以及强一致性读取与最终一致性读取。
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GSI.html
  title: Global secondary indexes
  checked: 2026-12-13
  expect:
  - global secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/LSI.html
  title: Local secondary indexes
  checked: 2026-12-13
  expect:
  - local secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.html
  title: Querying tables in DynamoDB
  checked: 2026-12-13
  expect:
  - query
  - key condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Scan.html
  title: Scanning tables in DynamoDB
  checked: 2026-12-13
  expect:
  - scan
  - filter
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.ReadConsistency.html
  title: DynamoDB read consistency
  checked: 2026-12-13
  expect:
  - strongly consistent
  - eventually consistent
---

:::brief 慢管理查询依赖了昂贵的 DynamoDB Scan
上一课中的订单表以 `customerId` 和 `orderKey` 作为键。现在仓库需要“所有状态为 `OPEN` 的订单，按最早优先排列”，而客服需要“该客户按总额排序的订单”。一名开发人员提议每晚运行一次带筛选条件的 `Scan`。该表有 8000 万个项目，因此这种扫描会读取全部数据，费用高昂且速度缓慢。您将使用二级索引和 `Query`，并解释为什么筛选条件无法降低扫描成本。您还将解决一个错误报告：用户更新地址后，在短时间内仍看到旧地址。
:::

## 对比 LSI、GSI、Query 与 Scan 以及读一致性

### Query 与 Scan

- **`Query`** 使用**分区键值**（必须提供等值条件）以及可选的排序键条件（`=`、`<`、`>`、`between`、`begins_with`）来查找项目。它仅读取该分区的匹配范围，因此成本取决于返回的数据量。结果默认按排序键升序排列，使用 `ScanIndexForward=false` 则为降序。
- **`Scan`** 会读取表或索引中的**每一个项目**，然后再进行可选的筛选。这是成本最高的读取方式，仅适用于小表、一次性作业或导出。**并行扫描**（`Segment` 和 `TotalSegments`）可将工作拆分给多个工作进程。

**筛选表达式**（用于 `Query` 或 `Scan`）是在项目被读取**之后**才应用的。您仍然会为所有被读取的数据消耗读取容量。它只减少返回给客户端的数据量。筛选不能替代良好的键设计。

两种操作每次调用最多返回 **1 MB** 数据。达到该限制时，响应会包含 `LastEvaluatedKey`。您在下一次调用中将其作为 `ExclusiveStartKey` 传入即可继续读取。忽略该字段的循环将返回不完整的数据。`Limit` 限制的是每页评估的项目数，而不是总数。`ProjectionExpression` 只返回您请求的属性，这可节省带宽，但不能节省读取容量。

### 全局二级索引 (GSI)

**GSI** 是一种与基表具有**不同分区键和可选排序键**的索引。它允许您按其他属性进行查询。需要牢记的要点：

- GSI 拥有自己的键模式、**自己的预置吞吐量**（在预置模式下），并且可以随时添加或删除。
- 默认情况下，一个表最多可以有 **20** 个 GSI。
- GSI 读取**仅支持最终一致性**。您无法在 GSI 上请求强一致性。
- 对基表的写入会异步复制到 GSI。如果 GSI 跟不上（写入容量不足），它会**限流基表的写入**。请谨慎规划 GSI 的写入容量。
- GSI 键无需唯一。
- **稀疏索引**：只有包含索引键属性的项目才会出现在索引中。仅在“未完成”订单上设置该属性，并在订单关闭时将其移除，即可获得一个只包含未完成订单的小型索引。这正是仓库需求的解决方案。

### 本地二级索引 (LSI)

**LSI** 具有**与表相同的分区键，但不同的排序键**。要点如下：

- 必须在**创建表时**创建。之后无法再添加。
- 一个表最多可以有 **5** 个 LSI。
- 它与基表共享吞吐量。
- 它支持**强一致性**读取。
- 它将单个项目集合（具有相同分区键值的全部项目）的大小限制为 10 GB。

当您需要在同一个分区键内按另一种排序顺序查询且需要强一致性，并且在设计表时就已经明确该需求时，请使用 LSI。否则，GSI 更加灵活。

### 投影

对于每个索引，您可以选择要复制到索引中的属性：

| 投影 | 复制内容 | 权衡 |
|---|---|---|
| `KEYS_ONLY` | 索引键和表键 | 体积最小、成本最低，但需要第二次 `GetItem` 来获取其他属性 |
| `INCLUDE` | 键加上指定的属性 | 折中方案 |
| `ALL` | 所有属性 | 体积最大、读取最快，消耗更多存储空间和写入容量 |

如果查询请求了未投影的属性，LSI 会从基表中获取这些属性（需额外付费），而 GSI 无法做到这一点，因此只返回已投影的属性。

### 读取一致性

DynamoDB 将数据存储在多个可用区中。写入之后，读取可以是：

- **最终一致性**（默认）：在写入后可能立即返回略微过时的数据，但仅消耗一半的读取容量，并具有最高的可用性。
- **强一致性**（`ConsistentRead=true`）：返回最新已提交的写入，消耗最终一致性读取两倍的容量，延迟可能更高，且在 GSI 上或全局表的跨区域读取中不可用。
- **事务性**读取使用 `TransactGetItems`，成本是强一致性读取的两倍。

针对该错误报告：用户更新了地址，随后的读取是最终一致性的，命中了尚未完成同步的副本。将该单次读取改为强一致性读取，或直接从写入响应（`ReturnValues`）中读取最新值即可。

**在请求路径中使用 `Scan`。** 这种方式无法扩展。请添加索引。

## 按需选择强一致性读取与最终一致性读取

为未完成订单添加一个稀疏 GSI。只有未完成订单带有 `openSince` 属性：

```bash
aws dynamodb update-table --table-name Orders \
  --attribute-definitions AttributeName=warehouseId,AttributeType=S \
                          AttributeName=openSince,AttributeType=S \
  --global-secondary-index-updates '[{
    "Create": {
      "IndexName": "open-by-warehouse",
      "KeySchema": [
        {"AttributeName":"warehouseId","KeyType":"HASH"},
        {"AttributeName":"openSince","KeyType":"RANGE"}],
      "Projection": {"ProjectionType":"INCLUDE","NonKeyAttributes":["total","customerId"]}
    }
  }]'
```

（在处于预置容量模式的表上，您还需为新索引传入 `ProvisionedThroughput`。）按最早优先的顺序查询该索引，并分页遍历所有结果：

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")
items, start = [], None
while True:
    kwargs = dict(
        IndexName="open-by-warehouse",
        KeyConditionExpression=Key("warehouseId").eq("W7"),
        ScanIndexForward=True,                 # ascending by openSince
    )
    if start:
        kwargs["ExclusiveStartKey"] = start
    resp = t.query(**kwargs)
    items += resp["Items"]
    start = resp.get("LastEvaluatedKey")
    if not start:
        break
```

当订单发货时，使用 `REMOVE openSince` 从项目中移除 `openSince`。该订单随即从索引中消失。索引保持较小体积，查询成本低廉，且无需执行扫描。

在基表上对单个项目执行强一致性读取：

```python
t.get_item(Key={"customerId": "42", "orderKey": "2026-11-23#9017"}, ConsistentRead=True)
```

如果在 GSI 上设置 `IndexName` 并同时传入 `ConsistentRead=True`，调用将会因验证错误而失败。

为了对比成本，下面是一个扫描筛选示例：

```python
t.scan(FilterExpression="#s = :o",
       ExpressionAttributeNames={"#s": "status"},
       ExpressionAttributeValues={":o": "OPEN"})
```

这会读取整张表（每页最多 1 MB，包含许多页），并对读取的每一个项目收取容量费用，尽管最终只返回未完成订单。

:::predict 查询 Amazon DynamoDB 全局二级索引（GSI）时能否请求强一致性读取？
不能。由于基表更新异步复制到索引，GSI 仅支持最终一致性读取。
:::

:::warning 避免在延迟敏感请求路径中执行 Scan
- **用筛选替代键设计。** 筛选表达式不会减少消耗的容量。
- **忽略 `LastEvaluatedKey`。** 您只拿到了前 1 MB 数据，却以为那就是全部。
- **期望从 GSI 获得强一致性。** GSI 不支持强一致性。请读取基表，或接受短暂的数据延迟。
- **GSI 预置容量不足。** 其限流会拖慢基表的写入。请使用按需模式或合理预置容量。
- **计划以后再添加 LSI。** LSI 必须在创建表时就存在。
- **到处都投影 `ALL`。** 这会成倍增加存储和写入成本。请仅投影查询所需的属性。
:::

:::exam-lens 识别 GSI 仅支持最终一致性的场景
- 根据需求（新分区键、相同分区键、强一致性、稍后创建）选择 GSI 或 LSI。
- 区分 `Query` 和 `Scan`，解释筛选真正节省了什么，并使用 `LastEvaluatedKey` 进行分页。
- 选择能以最低成本满足查询需求的投影类型。
- 选择最终一致性读取或强一致性读取，并说明其对容量的影响。
- 识别稀疏索引以及 GSI 对写入造成的背压（限流影响）。

核心要点：

- `Query` 使用分区键。`Scan` 读取全部数据。筛选在读取之后应用。
- 每次调用最多返回 1 MB 的一页数据。使用 `LastEvaluatedKey` 继续读取。
- GSI：不同的键、可随时创建、最多 20 个、仅支持最终一致性、拥有独立容量。
- LSI：相同分区键、不同排序键、仅创建表时创建、最多 5 个、支持强一致性读取。
- 最终一致性读取的成本是强一致性读取的一半。
:::
