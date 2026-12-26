---
id: cks-l-006
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.3
lang: zh-hans
title: 验证和维护 Ingress 证书
summary: 诊断主机名、Secret 和控制器之间的不匹配，并规划证书续期，同时避免泄露私钥。
origin: ai-draft
sources:
- url: https://kubernetes.github.io/ingress-nginx/user-guide/tls/
  title: HTTPS redirects and default certificates
  checked: '2026-12-13'
  expect:
  - By default the controller redirects HTTP clients to the HTTPS port 443 using a 308 Permanent Redirect response if TLS is enabled for that
    Ingress
  - This can be disabled globally using ssl-redirect
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: Ingress | Kubernetes
  checked: '2026-12-13'
  expect:
  - TLS will not work on the default rule
  - The Ingress resource only supports a single TLS port, 443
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
某公共福利机构接到报告，称其预约网站在按计划轮换证书后显示浏览器证书警告。网站仍能响应请求，控制器也报告 Ingress 存在。值班管理员需要判断问题出在主机名选择、Secret 还是控制器，然后在不泄露私钥的情况下恢复服务。
:::

## 需要了解的内容

### 证书通过多个相互关联的名称进行选择

客户端通过解析目标地址并在支持时通过 SNI 提供服务器名称来开始 HTTPS 连接。Ingress 控制器选择 TLS 端点和证书，然后在 TLS 协商完成后使用 HTTP 主机和路径规则路由请求。这些选择彼此相关，但相互独立。有效证书可能用于错误的主机，而正确的主机路由仍可能使用无效或过期的证书。

先检查配置的主机名。将用户输入的 DNS 名称与 Ingress TLS 主机、Ingress 规则主机以及证书涵盖的名称进行比较。如果这些值不一致，请确定哪个名称应作为规范名称，并更正相关配置。除非组织有意采用这种设计且能够安全涵盖其名称，否则不要通过使用宽泛的兜底证书来解决名称不匹配问题。

Kubernetes Ingress API 按名称引用 Secret。Secret 必须位于 Ingress 所在的命名空间中，并包含预期的证书和私钥数据。Secret 即使存在，也可能无法使用：密钥可能与证书不匹配，证书链可能不完整或顺序不符合控制器要求，或者证书可能不涵盖该主机。Kubernetes 对象存在，并不代表控制器已成功导入该对象或客户端会信任它。检查控制器事件和日志中的导入错误，同时避免将 Secret 内容写入日志或终端记录。

### 控制器特定行为和回退

Ingress API 有意将具体实现留给控制器。Ingress-NGINX 文档说明了对不匹配已配置服务器名称的请求使用回退证书的行为。如果没有配置默认证书，它可以使用自签名证书。这解释了为什么连接可能成功建立，但浏览器仍会显示警告。出现回退行为并不能证明主机专用 Secret 已正确引用。

重定向行为也因实现而异。Ingress-NGINX 文档区分了不含 `tls` 部分的 Ingress 与包含 `tls` 部分的 Ingress。其默认证书行为和重定向行为不应泛化到其他实现。确认已安装的控制器、其版本和配置，以及为该主机选中的具体 Ingress。然后分别测试 HTTP 和 HTTPS。

### 通过受控交接进行轮换

续期证书时，应保留已知可用的回滚路径，同时检查替换证书。确认证书中的名称和有效期，确保密钥与证书匹配，并通过获批的密钥管理流程交付两者。通过受支持的机制更新 Secret，然后验证控制器已加载该证书，且客户端能看到替换后的证书。一些证书自动化系统会替你更新 Secret，但仍需明确续期责任人、告警机制和故障处理方式。

诊断期间避免导出私钥。元数据和证书的敏感级别不同：可以检查公开证书，但私钥必须受到访问控制。对 Secret 读取使用受限的 RBAC，在管理工作站上设置安全的文件权限，并控制 shell 历史记录。如果密钥已泄露，应将其视为已泄露密钥，并遵循组织的吊销和替换流程。

| 症状 | 可能需要检查的区域 | 安全的下一步检查 |
|---|---|---|
| 浏览器报告名称不匹配 | 主机规则、TLS 主机或证书名称 | 比较所有主机名并检查公开证书 |
| 控制器提供自签名证书 | 主机不匹配或选择了回退证书 | 检查准确的主机名、class、Secret 引用和控制器日志 |
| 控制器日志报告密钥不匹配 | 证书和私钥对 | 更新 Secret 前验证替换证书和密钥是否匹配 |
| HTTPS 正常，但 HTTP 仍可访问 | 控制器重定向策略 | 验证控制器特定的重定向设置并测试 HTTP |
| Ingress 存在，但流量到达另一个服务 | class、主机或路径选择 | 检查 IngressClass、规则、事件和控制器归属 |

## 实际操作方式

该机构的 Ingress 名为 `appointments`，位于命名空间 `public-services`，应提供 `appointments.example.gov` 服务。先检查元数据和资源配置。以下命令不会打印 Secret 的私有数据：

```sh
kubectl get ingress appointments -n public-services -o yaml
kubectl get secret appointments-tls -n public-services \
  -o custom-columns=NAME:.metadata.name,TYPE:.type
kubectl describe ingress appointments -n public-services
kubectl get ingressclass
```

将 `spec.tls[].hosts` 和 `spec.rules[].host` 的值与用户报告的主机名进行比较。确认 `secretName` 是预期的 Secret，并确认 IngressClass 由预期的控制器提供服务。根据集群实际情况，使用相应的部署名称和命名空间读取近期命名空间事件以及控制器日志。查找指出 Secret 缺失、证书无效或密钥不匹配的消息。不要将 Secret 导出为 YAML 并贴入工单或共享终端会话。

接下来检查客户端收到的证书。使用获批的测试环境和公共端点。下面的命令会使用预期的 SNI 名称请求证书，不会显示私钥。将示例地址替换为实际端点。

```sh
openssl s_client -connect 203.0.113.70:443 \
  -servername appointments.example.gov -showcerts </dev/null
```

使用常规证书检查工具检查证书的主题备用名称、颁发者证书链和有效期。如果端点位于负载均衡器之后，请确认连接到达了为此 Ingress 提供服务的预期控制器。测试其他地址可能会发现旧端点，而非 Kubernetes 配置缺陷。如果 DNS 尚未确定，请使用可以显式设置 SNI 的测试客户端，并记录目标地址。

如果 Secret 引用错误，请准备清单修正，使用获批的 Secret 名称，并确保 TLS 和规则中的主机都明确匹配预期主机。如果 Secret 正确但证书已过期，请遵循续期系统的文档化更新流程。对于手动管理的 Secret，请使用 Kubernetes TLS Secret 命令，通过受保护的证书和密钥文件创建替换 Secret，然后验证其类型以及控制器是否重新加载。根据服务情况在合适的维护窗口内安排更新，并且只保留密钥策略允许的回滚数据。

更正后，执行一组简短的验证测试。通过 HTTPS 测试规范主机名，确认提供的是预期证书，并验证应用路由到达正确的后端。测试 HTTP，以确定控制器是否按照策略重定向或阻止 HTTP。最后，使用受控端点测试一个无关主机名，以了解回退行为。记录结果、时间戳、证书到期时间和续期责任人，但不要记录私钥数据。

:::warning 常见问题
- **将浏览器警告直接当作诊断结论。** 警告可能表示使用了回退证书、证书过期或名称不匹配。检查证书身份和控制器证据。
- **认为 Ingress `ADDRESS` 就能证明控制器运行正常。** 验证控制器 class 的归属、事件、端点可达性以及所选证书。
- **读取 Secret 数据进行故障排查。** 从元数据和控制器日志入手。只有在必要时才使用受保护的证书检查流程。
- **将回退证书当作永久解决方案。** 配置主机专用 TLS Secret，并测试准确的 SNI 名称。
- **认为不同控制器的重定向行为相同。** 阅读已安装实现的文档并直接测试 HTTP。
- **轮换时没有指定责任人或到期告警。** 记录责任归属，并在当前证书过期前验证续期。
:::

:::exam-lens 考试重点
- 沿着主机匹配、Secret 引用和控制器选择的路径追查证书警告。
- 区分默认或回退证书与主机专用证书。
- 诊断 Kubernetes API 中的 TLS 配置与具体实现行为之间的差异。
- 在保护私钥材料的同时验证证书轮换和 HTTPS 行为。
:::

## 案例证据与处理

证书续期是有明确截止时间的生命周期任务。盘点每个 Ingress 主机名、Secret 负责人、证书到期时间、签发流程和重新加载行为。证书申请成功并不能证明控制器正在提供续期后的证书。续期后检查 Secret 中证书的日期和名称，确认控制器已观察到更新，并从客户端路径对每个主机名发起 TLS 请求。如果只有一个主机失败而其他主机正常，应比较它的规则和 Secret 映射，不要轮换所有证书。私钥应留在获批的 Secret 处理流程内，工单只保留公开证书详情、事件消息和命令状态。计划轮换时，应制定回退方案，且只有旧证书仍符合策略时才恢复使用。通过这些检查可以判断故障出在签发、Secret 内容、控制器观察还是主机名路由。

:::predict Secret 中已有续期证书，但外部客户端仍看到旧到期时间。再次申请证书前应验证什么？
检查相关 Ingress 是否引用该 Secret，控制器是否已观察到更新；然后从客户端路径查询准确主机名实际提供的证书。这样可以区分续期失败与重新加载或路由延迟。
:::

## 总结

- 对于预期端点，SNI、Ingress TLS 主机、规则主机和证书名称必须一致。
- Secret 即使存在，也可能无效、不匹配、已过期，或被所选控制器忽略。
- 回退证书和重定向行为取决于控制器。
- 在不泄露私钥数据的情况下检查已提供的证书和控制器证据。
- 安全的证书轮换包括验证替换证书、检查重新加载、测试端点并指定续期责任人。
