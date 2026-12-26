---
id: cks-l-029
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.2
lang: zh-hans
title: 保护 Kubernetes Secret 在存储和工作负载使用期间的安全
summary: 通过加密、收窄访问范围、谨慎交付和轮换，减少 Secret 数据暴露。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/secrets-good-practices/
  title: Good practices for Kubernetes Secrets
  checked: '2026-12-13'
  expect:
  - Secret objects are stored unencrypted in etcd
  - Base64 encoding is not an encryption method
- url: https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/
  title: Encrypting Confidential Data at Rest
  checked: '2026-12-13'
  expect:
  - The first provider in the list is used to encrypt resources written into the storage
  - Performing a replace operation for each Secret will encrypt that content at rest
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家地区医疗服务提供商在其部署团队使用的代码仓库中发现了数据库密码。Kubernetes 中存在相应的 Secret 对象，但团队从未确认是否启用了 etcd 加密，也不清楚哪些服务账号可以读取该对象。你获准在变更窗口内控制此次暴露、建立防护措施，并替换凭据，同时避免将其打印到日志或命令历史中。
:::


:::predict 加密配置上线后，某个 Secret 已被重写，但经批准的存储审计仍发现较早的 Secret 记录使用旧 provider。新密钥对应的 provider 排在首位，旧解密密钥仍可用。安全的下一步是什么？
继续受控重写，并测量仍由旧 provider 加密的记录数量，同时保留旧解密路径。只有在审计确认所有范围内的 Secret 均已重写且可通过新提供程序读取后，才按文档化流程退役旧密钥。
:::

## 需要了解的内容

### Secret 是敏感数据，但不会自动受到保护

Kubernetes Secret 对象用于存储密码、令牌和密钥等机密值。其 API 类型表明了这一用途，并允许工作负载通过受支持的机制使用这些值。但仅凭 Secret 对象本身，无法保证数据在存储时的机密性，也无法限制哪些身份可以获取这些值。在默认集群中，etcd 中的 Secret 数据不会在静态存储时加密。清单中的 Base64 字符串只是编码，因此任何能读取该文件的人都可以还原其值。

应分别看待三个控制点：谁可以通过 API 获取 Secret、其存储形式如何受到保护，以及哪些容器会收到该值。静态数据加密可防范存储暴露，例如 etcd 卷被复制。RBAC 限制 API 操作。Pod 配置限制向工作负载交付数据。这些控制措施都无法阻止已获授权的应用在读取值后将其写入日志。

### 收窄 API 权限和工作负载访问范围

Kubernetes 指南建议将 `watch` 和 `list` 访问权限限制给高度特权组件，并且仅在正常运行确有需要时授予 `get`。`list` 的权限范围尤其广，因为响应可能包含许可范围内的所有 Secret 值。即使用户没有直接读取 Secret 对象的权限，只要能创建挂载该 Secret 的 Pod，就可能让该 Pod 泄露其内容。审查 Secret 读取权限时，也要检查 Pod 创建权限。

由于 Secret 对象属于命名空间，使用不同命名空间有助于建立实用的访问边界。但命名空间本身并不能构成完整的租户安全边界。拥有广泛集群权限的主体可以跨越命名空间边界，工作负载也仍可能将数据发送到其他位置。应将服务账号绑定到应用所需的最小角色。避免向应用身份授予对 Secret 的广泛 `get`、`list` 或 `watch` 权限。

### 静态数据加密和密钥操作

API 服务器在其加密配置中使用有序的提供程序列表。列表中的第一个提供程序用于新的写入操作。读取已有数据时也会考虑列表中的提供程序，因此在数据被重写或迁移之前，必须保留解密已存储值所需的密钥或提供程序。为后续写入启用加密不会自动重写现有 Secret 对象。通过受控的替换操作，可以让现有对象经配置的提供程序重新写入。

密钥处理关系到可用性。如果 API 服务器无法访问解码已存储数据所需的密钥，客户端就无法读取这些资源。应安全备份密钥、限制对密钥的访问，并规划在所有 API 服务器实例上分阶段轮换。切勿将生产密钥材料粘贴到课程命令、工单、Shell 历史记录或源代码仓库中。请使用平台批准的密钥管理和 Secret 分发流程。

### 交付和生命周期

仅将 Secret 挂载到需要它的容器中。在含有 sidecar 的 Pod 中，不要假设所有容器都需要相同的访问权限。环境变量和挂载文件各有运维方面的权衡。应用读取凭据后，需要采取措施，避免将其写入日志、崩溃报告、调试端点或不可信目标。即使值看起来经过了编码，也不要将包含真实值的 Secret 清单提交到源代码管理系统。

如果组织已经运行外部 Secret 存储，受支持的集成可以将选定的值交付给获授权的 Pod，而无需将其来源数据放入普通清单中。这也会带来相应的权限、可用性和轮换方面的考量。集群仍需控制哪些工作负载身份可以请求每个值。

## 实际操作

在变更窗口期间，首先盘点使用情况，但不要打印数据。确认受影响 Secret 所属的命名空间以及引用它的工作负载，识别服务账号，并检查其 RBAC 绑定。例如，列出元数据和引用，而不是解码 `.data`：

```sh
kubectl -n payments get secret
kubectl -n payments describe deployment billing-api
kubectl -n payments get role,rolebinding
kubectl auth can-i get secrets --as=system:serviceaccount:payments:billing-api -n payments
```

`auth can-i` 检查适用于特定身份和动词，但不能替代对组成员身份、Pod 创建权限或集群范围绑定的审查。通过批准的节点管理渠道检查 API 服务器启动配置，并确认加密提供程序配置指向 `secrets`。不要仅凭存在配置文件就推断已启用加密，列表中的第一个提供程序至关重要。

最简加密配置大致如下。下面的密钥是占位符，不可复制到集群中：

```yaml
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources:
      - secrets
    providers:
      - aescbc:
          keys:
            - name: active-key
              secret: <protected-key-material>
      - identity: {}
```

此示例仅用于说明顺序。应根据集群版本和环境，选择经批准的提供程序和密钥管理方案。将配置一致地分发到每台 API 服务器，在部署期间保留解密路径，并在重写对象前确认 API 健康状况。对于范围较小且受控的迁移，在加密生效后，管理员可以通过 API 重写受影响的 Secret。避免将其值输出到终端：

```sh
kubectl -n payments get secret billing-db -o yaml | kubectl replace -f -
kubectl -n payments get secret billing-db -o jsonpath='{.metadata.resourceVersion}'
```

对于大规模迁移，请遵循 Kubernetes 任务中的流程，并将工作划分为可管理的范围。写入成功只能证明 API 接受了更新，并不能单独证明底层值已加密。应根据集群记录的审计流程，验证加密配置、API 服务器运行状态和迁移状态。

接下来，按照事件处理流程从源代码仓库及可访问的历史记录中移除已暴露的凭据。在数据库端撤销或轮换该凭据，通过经批准的受保护渠道更新 Kubernetes Secret，并协调应用重新加载的行为。确认应用已重新连接，然后移除临时访问权限，并审查审计事件，检查是否存在意外读取。如果轮换失败，应保留恢复服务的选项，同时避免恢复使用已泄露的凭据。

## 对比

| 控制措施 | 防范的风险 | 单独使用时无法提供的保护 |
| --- | --- | --- |
| Secret 动词上的 RBAC | 不必要的 API 读取和大范围枚举 | 无法防范可挂载该值的已授权 Pod 创建者 |
| 静态数据加密 | etcd 或复制存储中的明文值 | 解密后对 API 读取者的限制 |
| 收窄 Pod 交付范围 | 不需要该值的容器收到它 | 无法防范应用日志记录或向外披露 |
| 外部 Secret 集成 | 普通清单中的静态值 | 除非工作负载身份的权限范围受到限制，否则无法自动实现最小权限 |

:::warning 常见陷阱
- 将 Base64 数据当作加密。不要将真实 Secret 值放入清单或代码仓库。
- 只检查 `get` 权限。还要检查 `list`、`watch`、Pod 创建权限和广泛绑定。
- 以为新启用的加密会重写旧对象。应执行并验证受控迁移。
- 在每台 API 服务器都能解密使用旧密钥写入的数据之前，就移除旧密钥。应分阶段轮换，并保留受保护的恢复副本。
- 将凭据挂载到 Pod 中的每个容器。仅向需要它的容器授予访问权限。
- 只在 Kubernetes 中轮换密码。应在后端服务中更改密码，并验证应用已恢复。
:::

:::exam-lens 考试重点
- 区分 Secret 对象类型与实际的加密和访问控制。
- 理解 `list` 权限为何会暴露值，以及 Pod 创建为何会形成间接访问路径。
- 确认用于处理新写入的有序提供程序，并了解重写现有对象的必要性。
- 选择最小权限交付方式，将值仅交付给需要它的特定工作负载组件。
- 在运维计划中纳入轮换、密钥可用性和应用行为。
:::

```oca-lab
{
  "id": "cks-029-secret-migration",
  "title": "完成 Secret 加密迁移",
  "type": "branch",
  "start": "coverage",
  "nodes": {
    "coverage": {
      "prompt": "新提供程序排在首位，旧密钥仍可用，且审计证据发现了旧 Secret 记录。应如何决定迁移方案？",
      "choices": [
        {
          "label": "由于新写入使用首位 provider，现在就移除旧密钥。",
          "verdict": "avoid",
          "outcome": "暂停退役密钥。",
          "explain": "现有记录可能仍需使用旧密钥解密；provider 顺序本身不会重写这些记录。"
        },
        {
          "label": "继续受控重写并统计剩余的旧提供程序记录，同时保留旧解密路径。",
          "verdict": "best",
          "next": "retire",
          "outcome": "迁移继续进行，同时保留可恢复的读取路径。",
          "explain": "重写会通过当前启用的提供程序存储现有对象；退役密钥前需要覆盖情况的证据。"
        }
      ]
    },
    "retire": {
      "prompt": "经批准的审计现已确认，范围内的每个 Secret 都已重写，并且可以通过新提供程序读取。接下来应如何处理？",
      "choices": [
        {
          "label": "按照已记录的备份和部署流程退役旧密钥，然后验证 API 读取和健康状况。",
          "verdict": "best",
          "outcome": "在检查恢复方案后，移除了已不再需要的解密依赖。",
          "explain": "完成迁移验证并受控处理密钥后，才能退役旧密钥；之后还要检查 API 可用性。"
        },
        {
          "label": "删除所有 Secret，再从 Shell 历史记录中重新创建，以确保使用新加密方式。",
          "verdict": "avoid",
          "outcome": "否决了具有破坏性的重新创建操作。",
          "explain": "这会带来数据丢失和凭据泄露风险；经批准的 API 重写已提供迁移路径。"
        }
      ]
    }
  }
}
```

## 总结

- 除非配置了静态数据加密，否则 Secret 值默认以未加密形式存储在 etcd 中。
- Base64 是可逆编码，不提供机密性。
- RBAC、存储加密和 Pod 交付分别解决不同的暴露路径。
- 配置加密后，需要有计划地重写现有对象。
- 应在后端服务中轮换已泄露的凭据，并防止应用将其写入日志。
