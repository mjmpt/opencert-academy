---
id: dva3-l-1.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-1.1
lang: zh-hans
title: Amazon DynamoDB 数据建模：键、分区与项目操作
summary: 表、项目与属性、分区键与排序键、高基数键设计、核心项目操作、条件写入以及批处理限制。
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html
  title: DynamoDB core components
  checked: 2026-12-13
  expect:
  - partition key
  - sort key
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html
  title: Best practices for designing and using partition keys effectively
  checked: 2026-12-13
  expect:
  - partition key
  - uniform
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/WorkingWithItems.html
  title: Working with items and attributes
  checked: 2026-12-13
  expect:
  - getitem
  - putitem
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html
  title: Condition expressions
  checked: 2026-12-13
  expect:
  - condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - batchgetitem
  - batchwriteitem
---

:::brief 不良分区键设计将读取集中在单个数据组
一个电商团队将订单从关系型数据库迁移到 Amazon DynamoDB。最初的设计使用 `status` 作为分区键，理由是“我们总是需要列出未完成订单”。负载测试显示，即使表拥有充足的容量，在预期流量的一小部分下仍会出现限流。原因在于设计问题而非容量问题：所有未完成订单都集中在同一个键值下。您将学习 DynamoDB 如何存储数据，以及如何选择键以分散流量。
:::

## 建模 DynamoDB 分区键、排序键与项目操作

### 表、项目与属性

DynamoDB 是一种全托管的 NoSQL 键值和文档数据库。**表**（table）包含**项目**（item，类似行），而项目是一组**属性**（attribute，类似字段）。除键之外，模式是灵活的：每个项目都可以拥有不同的属性。属性值可以是标量（字符串、数字、二进制、布尔值、null）、文档（映射、列表）或集合。单个项目（包括属性名称和值）最大可达 400 KB。

### 主键

每个表都需要一个**主键**来唯一标识每个项目。主键有两种类型：

- **简单主键**：仅包含一个**分区键**。DynamoDB 对其值进行哈希计算，以决定项目所在的物理分区。
- **复合主键**：**分区键加上排序键**。具有相同分区键的项目存储在一起，并按排序键排序。两者的组合必须唯一。

键属性必须是字符串、数字或二进制类型的标量。

### 为什么分区键设计至关重要

DynamoDB 根据分区键的哈希值将数据与流量分布到各个分区。吞吐量并不会凭空均匀分摊：只有当请求分散在大量不同的分区键值上时，流量才会均衡。**高基数**分区键（具有许多不同的值，且被访问的频率大致相当）可实现均衡访问。**低基数**键或少数“热点”值会将读写请求集中到单个分区，导致该分区发生限流，而其余分区则处于空闲状态。文档建议您选择具有大量不同值的分区键，并均匀地请求这些键。

良好的分区键：`customerId`、`orderId`、`deviceId`、`userId`。不良的分区键：`status`、`date`（当所有人都在写入当天数据时）、`country`（如果某个国家/地区占主导地位）或常量。

如果您必须使用热点属性（例如当天日期）作为键，请使用**写入分片**：添加一个随机或计算得出的后缀（`2026-11-23#7`），将写入分散到 N 个逻辑键上，并在读取时读取全部 N 个键然后进行合并。

### 围绕访问模式进行设计

与关系型数据库不同，您需要**根据您将要提出的问题**来设计表。首先列出访问模式（“按 ID 获取订单”、“按最新优先列出客户的订单”、“获取订单的项目”），然后选择能够通过 `GetItem` 或 `Query` 回答每个模式的键和索引，而无需扫描。常见做法是使用带有通用 `PK` 和 `SK` 的复合键：

| PK | SK | Attributes |
|---|---|---|
| `CUSTOMER#42` | `PROFILE` | name, email |
| `CUSTOMER#42` | `ORDER#2026-11-20#9001` | total, status |
| `CUSTOMER#42` | `ORDER#2026-11-23#9017` | total, status |
| `ORDER#9017` | `ITEM#1` | sku, qty |

在 `PK = CUSTOMER#42` 和 `begins_with(SK, "ORDER#")` 上执行一次 `Query`，即可返回该客户按日期排序的订单。多个实体类型可以存放在同一个表中（单表风格），或者当访问模式简单时，也可以为每个实体使用一个表。考试要求您根据访问模式推理出键设计，而不是死记某一种风格。

### 核心项目操作

| 操作 | 作用 | 容量说明 |
|---|---|---|
| `PutItem` | 创建或完全替换一个项目 | 写入向上取整至 1 KB |
| `GetItem` | 通过完整主键读取一个项目 | 读取向上取整至 4 KB |
| `UpdateItem` | 更改部分属性，或在项目缺失时创建该项目 | 按更新前后较大者的大小计费 |
| `DeleteItem` | 移除一个项目 | 基于被删除项目的大小 |
| `BatchGetItem` | 从一个或多个表中读取最多 100 个项目 | 每个项目单独计算容量 |
| `BatchWriteItem` | 最多 25 个 `PutRequest` 或 `DeleteRequest` 项目（不支持更新） | 非原子操作，可能返回 `UnprocessedItems` |
| `Query` | 读取具有同一个分区键及可选排序键条件的项目 | 仅读取匹配的分区 |
| `Scan` | 读取整张表 | 成本高昂，避免在大表上使用 |

`UpdateItem` 支持**更新表达式**，包括原子计数器（`SET views = views + :one`）和列表追加，因此您无需先读取即可更改值。

### 条件写入与乐观锁

**条件表达式**使写入仅在条件成立时才成功。如果条件失败，DynamoDB 会返回 `ConditionalCheckFailedException`，并且仍会消耗写入容量。典型用途：`attribute_not_exists(PK)` 用于仅在项目为新建时插入（这也提供了幂等性），以及使用**版本属性**实现**乐观锁**：执行 `SET version = :new` 并附带 `ConditionExpression: version = :expected`。如果另一个写入者抢先一步，条件就会失败，您需要重新读取并重试。同时编辑同一条记录的两个人无法静默覆盖彼此的更改。

### 序列化

使用底层 API 时，值带有类型描述符（`{"N": "5"}`、`{"S": "abc"}`）。SDK 文档和资源接口（boto3 `resource`、JavaScript `DynamoDBDocumentClient`、Java 增强客户端）会自动为您转换原生类型。数字会以字符串形式发送以保持精度，而 Python 的 boto3 会返回 `Decimal`，这就是在转换之前对结果调用 `json.dumps` 会失败的原因。要存储对象，您可以将其序列化为映射，或者在从不查询其内部内容时，将其序列化为单个属性中的 JSON 字符串或压缩二进制 Blob。

**忽略项目大小限制。** 超过 400 KB 的项目会被拒绝。请将大型 Blob 存储在 S3 中，并在 DynamoDB 中保留指针。

## 围绕访问模式设计键以实现均匀分布

修复订单表。访问模式为“获取订单”、“按最新优先列出客户的订单”以及“列出仓库的未完成订单”。

```bash
aws dynamodb create-table \
  --table-name Orders \
  --attribute-definitions AttributeName=customerId,AttributeType=S \
                          AttributeName=orderKey,AttributeType=S \
  --key-schema AttributeName=customerId,KeyType=HASH \
               AttributeName=orderKey,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
```

使用 SDK 进行写入和读取：

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")

# insert only if it does not exist yet (idempotent create)
t.put_item(
    Item={"customerId": "42", "orderKey": "2026-11-23#9017",
          "total": 1999, "status": "OPEN", "version": 1},
    ConditionExpression="attribute_not_exists(customerId)",
)

# newest orders first for one customer
resp = t.query(
    KeyConditionExpression=Key("customerId").eq("42") & Key("orderKey").begins_with("2026-"),
    ScanIndexForward=False,
    Limit=20,
)

# optimistic locking: change status only if the version is still 1
t.update_item(
    Key={"customerId": "42", "orderKey": "2026-11-23#9017"},
    UpdateExpression="SET #s = :s, version = version + :one",
    ConditionExpression="version = :v",
    ExpressionAttributeNames={"#s": "status"},      # status is a reserved word
    ExpressionAttributeValues={":s": "SHIPPED", ":v": 1, ":one": 1},
)
```

请注意 `ExpressionAttributeNames`：DynamoDB 拥有保留字（`status`、`name`、`size` 等许多词），必须使用以 `#` 开头的占位符替换，否则调用将因验证错误而失败。

现在 `customerId` 是分区键。所有客户的订单都会分散到各个分区。“列出仓库的未完成订单”需要不同的键，下一课将通过**全局二级索引**来解决该问题，而不是将 `status` 放在基表的分区键中。

:::predict 为什么应在建表前先根据真实查询模式推导出 DynamoDB 键？
DynamoDB 仅对主键与二级索引建索引，贴合访问模式才能避免昂贵的全表 Scan。
:::

:::warning 避免选择 status 等低基数值作为分区键
- **低基数分区键**（`status`、`type`、日期）。会导致热点分区，在整体负载较低时即发生限流。
- **像 SQL 一样设计并依赖扫描。** 如果某个访问模式需要 `Scan`，请更改键或添加索引。
- **在表达式中使用保留字。** 请使用 `ExpressionAttributeNames`。
- **忘记 `BatchWriteItem` 不是原子操作。** 请采用退避策略重试 `UnprocessedItems`。
- **在需要更新时误用 `PutItem`。** 它会替换整个项目并擦除其他属性。
- **浮点数与 `Decimal`。** DynamoDB 数字是十进制数。输出 JSON 前需进行转换，并避免使用二进制浮点数表示金额（应以整数形式存储分）。
:::

:::exam-lens 区分 GetItem、PutItem、UpdateItem 与 ConditionExpression
- 根据访问模式列表选择分区键和排序键，并识别热点键设计。
- 了解主键类型以及项目大小限制。
- 使用条件写入实现幂等性和乐观锁，并能识别 `ConditionalCheckFailedException`。
- 选择合适的操作：完整键用 `GetItem`，单个分区用 `Query`，批量操作用 `BatchGetItem` 和 `BatchWriteItem`。
- 理解通过 SDK 文档接口进行的序列化以及保留字的处理。

核心要点：

- DynamoDB 表需要一个主键：仅分区键，或分区键加排序键。
- 只有当请求分散到大量分区键值上时，吞吐量才能均衡。请选择高基数键。
- 从访问模式出发进行设计。在分区上使用 `Query`，避免使用 `Scan`。
- 条件表达式可提供幂等插入和乐观锁。
- 批处理调用不是原子操作，可能会返回未处理的项目。
:::
