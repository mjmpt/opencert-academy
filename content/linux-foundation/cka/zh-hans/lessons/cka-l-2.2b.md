---
id: cka-l-2.2b
exam: cka
lang: zh-hans
title: "Secret：安全处理工作负载敏感数据"
summary: "按类型创建和使用 Secret，了解 RBAC 与加密的保护作用，并避免泄露值。"
---

## 场景

应用需要数据库凭据和 TLS 私钥。一名开发人员将两者写入 ConfigMap 并提交到 Git，一天内审计便发现了问题。管理员把值迁移到 Secret，仅挂载给需要它们的工作负载，限制 RBAC 读取，并轮换已暴露的凭据。CKA 场景会考查 Secret 处理规范，包括排障时也绝不输出实际值。

## 需要了解的内容

### Secret 使用 Base64 编码保存敏感数据

Secret 数据在 YAML 中使用 Base64 编码，便于传输，但编码不等于加密。类型包括保存通用值的 Opaque、保存证书和密钥对的 kubernetes.io/tls、保存仓库凭据的 kubernetes.io/dockerconfigjson，以及 service account token。kubectl create secret 支持从字面值、文件和 Docker registry 信息创建。StringData 可在 apply 文件中直接写明文，存储时再编码。场景中团队从证书和密钥文件创建 TLS Secret，并用 Opaque Secret 保存数据库凭据。无论是否编码，审计工具都会把提交到 Git 的 Secret 视为安全事件。

Base64 是编码，不是保护。Secret YAML 必须按敏感材料处理。

### 使用方式与 ConfigMap 类似

Secret 可以挂载为容器文件，或注入环境变量，更新语义也相同：卷文件会实时更新，环境变量在容器启动时固定。挂载的 Secret 文件默认使用受限权限。Service account image pull secret 可在 Pod 级别提供镜像仓库凭据。TLS Secret 可通过名称引用，用于 Ingress TLS 终止。场景中管理员只把 TLS Secret 挂载给 ingress controller Pod，应用 Pod 完全不接触凭据。减少暴露面是设计选择，应只把每个 Secret 提供给确实需要它的使用方。

只把 Secret 挂载给指定使用方。暴露面取决于设计。

### RBAC 和 etcd 加密可限制风险

在没有 resourceNames 等限制规则时，只要获得某命名空间中 get secrets 权限，就能读取其中所有 Secret。因此 RBAC 设计必须严格限制 Secret 读取。较重要的集群可使用 KMS provider 进行 etcd 静态数据加密。轮换时要更新 Secret、滚动重启使用方，并在凭据签发方撤销已经暴露的凭据。场景中的 Git 泄露要求直接在数据库端轮换密码，因为删除 ConfigMap 并不会从 Git 历史移除泄露内容。Secret 事故本质上是身份安全事故，不是 YAML 事故。

对 Secret 的 RBAC 读取应采用最严格的规则。

### 排障时不要输出 Secret 值

有授权的用户运行 kubectl get secret -o yaml 可以看到编码值，但一条命令就能解码，因此必须谨慎处理输出。考试环境可能只检查 Secret 是否存在和使用方行为，不要求查看实际值。kubectl describe pod 会显示 Secret 引用名称，足以验证结构。管理员可以通过列出容器文件检查挂载，而不要在工单中 cat 私钥。安全事件处理规范不允许把 Secret 值写入聊天、工单或录屏。知道哪些内容不该输出，是专业 CKA 操作习惯。

通过引用结构验证 Secret。值不要出现在工单或有记录的终端输出中。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。移除 Git 中已提交凭据后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把 Git 中已提交的凭据泄露视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

用 Secret 替换已提交的凭据，并轮换已暴露的值。

1. 从受保护的文件创建 Opaque 和 TLS Secret。db-password 只应包含所需字节，末尾不能有换行，不要将值提交到 Git。
2. 只在 ingress controller Pod 中挂载 TLS Secret。
3. 将数据库凭据作为环境变量注入应用 Pod。
4. 使用 resourceNames 规则限制 RBAC 对 Secret 的读取。
5. 在签发方轮换已暴露凭据，并滚动重启使用方。

```bash
kubectl create secret tls web-tls --cert=tls.crt --key=tls.key -n production
kubectl create secret generic db-creds --from-file=password=./db-password -n production
kubectl get secret web-tls -n production
kubectl describe pod -l app=ingress -n production | grep -i secret
```

从文件创建 Secret 可避免把值写进 shell history 和清单。TLS 类型会将证书和密钥放到 ingress 预期的键名下。Describe 输出可验证引用关系，而不打印值。限制 RBAC 并在签发方轮换凭据，才能处理原始 Git 提交造成的泄露，仅删除对象并不能撤销已泄露凭据。

| 类型 | 用途 | 键的要求 |
|---|---|---|
| Opaque | 通用凭据 | 任意键名 |
| kubernetes.io/tls | 证书和密钥对 | tls.crt 和 tls.key |
| dockerconfigjson | 镜像拉取凭据 | registry server 条目 |
| Service account token | API 身份验证 | 由系统管理的 token 类型 |

## 常见错误

- **将 Secret 提交到 Git。** 编码无法保护历史。泄露后要在签发方轮换凭据。
- **在工单中打印值。** 编码后的 Secret 仍可随处解码。只引用名称。
- **对所有人开放 get secrets。** 命名空间读取者可收集全部凭据。使用 resourceNames 限制。
- **到处挂载 Secret。** 每个使用方都会扩大暴露面。尽可能缩小挂载范围。
- **期待环境变量中的 Secret 实时更新。** 容器启动时值已固定。轮换后滚动重启 Pod。

## 考试重点

- 根据类型从字面值和文件创建 Secret。
- 只将 Secret 挂载或注入给指定使用方。
- 使用 RBAC resourceNames 限制 Secret 读取。
- 在凭据签发方轮换已暴露凭据，而不只是更新集群中的 Secret。

## 小结

- 处理 Git 中已提交的凭据前，先读取当前集群状态，再做变更。
- **Secret 使用 Base64 编码保存敏感数据：** YAML 中的数据经 Base64 编码便于传输，但编码不是加密。
- **使用方式与 ConfigMap 类似：** Secret 可挂载为容器文件或注入环境变量；卷文件会更新，环境变量则在容器启动时固定。
- **RBAC 和 etcd 加密可限制风险：** 没有 resourceNames 等限制时，拥有命名空间 get secrets 权限的人可读取该范围内所有 Secret。
- **排障时不要输出 Secret 值：** kubectl get secret -o yaml 会显示编码值，且解码很容易，因此必须妥善处理命令输出。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
