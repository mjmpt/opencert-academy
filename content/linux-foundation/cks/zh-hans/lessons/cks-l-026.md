---
id: cks-l-026
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.4
lang: zh-hans
title: 为 Kubernetes 容器应用 AppArmor 配置文件
summary: 准备节点配置文件，并为工作负载附加 AppArmor 策略，同时检查强制执行情况和应用兼容性。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tutorials/security/apparmor/
  title: Restrict a Container's Access to Resources with AppArmor (Kubernetes)
  checked: '2026-12-13'
  expect:
  - appArmorProfile
  - localhostProfile
- url: https://kubernetes.io/docs/tutorials/security/seccomp/
  title: Restrict a Container's Syscalls with seccomp (Kubernetes)
  checked: '2026-12-13'
  expect:
  - seccompProfile
  - RuntimeDefault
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
一家媒体公司运行着一项缩略图服务，该服务应从已挂载的输入目录读取图像，并将结果写入单独的输出目录。内部审查发现，该进程可以访问节点上无关的路径。Linux 团队提议使用 AppArmor，Kubernetes 团队需要一种安全的方法，在工作节点池中分发、选择并验证配置文件。
:::


:::predict 启用 AppArmor 强制模式后，一个容器无法写入其缓存目录，但同 Pod 的另一个容器正常；审计记录显示第一个容器配置路径下的写入被拒绝，并且所有符合条件的节点都已加载该配置文件。应采取什么针对性措施？
核对被拒绝的路径与该容器的预期缓存目录，只为实际需要的路径补充最小写入规则，并审查配置文件后在目标节点验证。不要放宽同 Pod 的其他容器或整个主机的策略。
:::

## 需要了解的内容

### AppArmor 的作用

AppArmor 是一种 Linux 安全模块，通过配置文件对每个程序实施访问控制。配置文件可以限制策略所描述的文件操作、能力及其他资源相关操作。Kubernetes 可以为容器请求一个配置文件，但强制执行取决于主机支持情况以及配置文件是否可用。仅有 API 对象无法将策略安装到每个节点的内核中。

AppArmor 和 seccomp 解决的是相关但不同的问题。AppArmor 侧重于与程序配置文件关联的访问规则，例如程序可以访问哪些路径。seccomp 则过滤系统调用。策略可以同时使用两者，因为它们减少的是不同类型的暴露面。两者都不能取代 Kubernetes 授权、Pod 安全设置或主机补丁管理。

在 Linux 节点上，内核和用户空间必须支持 AppArmor，并且在选择该配置文件的容器启动之前，必须先将配置文件加载到节点上。在多节点集群中，工作负载可能会被调度到任何符合条件的节点。因此，配置文件部署属于节点生命周期管理，而不仅仅是应用清单管理。配置自动化应在池中的每个节点安装并加载经过审核的配置文件，并在这些节点接收工作负载之前验证其就绪状态。

Kubernetes 在容器安全上下文中提供 AppArmor 配置文件选择项。使用结构化配置文件字段时，类型为 `Localhost` 的配置文件会指定一个安装在节点上的配置文件。`RuntimeDefault` 会在支持时选择运行时的默认 AppArmor 配置文件。未受限设置会让该容器不受 AppArmor 限制。应选择适用范围最窄的设置，并确认其在所用集群版本中的行为。不要未经核对特定版本的文档，就将旧版基于注解的示例复制到当前清单中。

### 配置文件设计与兼容性

实用的配置文件应从服务的合法行为开始设计。列出进程读取、写入和执行的路径，并包含其所需的运行时库和临时位置。缩略图工作进程可能会读取 `/srv/incoming`、写入 `/srv/rendered`，并从标准系统目录加载共享库。在可行的情况下，配置文件应拒绝对这些需求以外位置的访问，同时允许正常启动、日志记录和健康状态报告。

配置文件设计必须考虑挂载和进程身份。如果 Unix 所有权或模式位拒绝访问，路径规则本身并不会授予访问权限。反过来，普通文件权限也无法阻止 AppArmor 所描述的所有其他资源访问。应同时验证这两个层面。如果应用要写入已挂载的卷，应在 Pod 中测试实际挂载路径和应用用户。不要仅为消除拒绝记录而使用宽泛通配符；应明确路径为何必要，以及是否可以采用更精确的规则。

在受控的策略开发阶段，配置文件可以在 complain 模式下运行，根据主机的 AppArmor 工具和策略设置记录违规行为，而不予拒绝。complain 模式不是最终的强制执行状态。仅应在隔离的验证阶段使用该模式，审查事件后切换到强制执行配置文件，并重新运行工作负载测试。加载配置文件的具体命令因发行版而异，因此应使用操作系统文档所述的 AppArmor 工具和节点映像自动化流程。

| 控制措施 | 主要边界 | 审查时的示例问题 |
|---|---|---|
| AppArmor | 程序对配置文件所描述的主机可见资源的访问 | 此进程可以访问哪些已挂载路径或主机路径？ |
| seccomp | 进程可用的系统调用 | 此进程需要哪些内核入口？ |
| Unix 权限 | 文件的所有权和模式检查 | 哪个用户和组可以读取或写入此文件？ |

## 实际工作方式

平台团队首先通过操作系统配置系统准备 AppArmor 配置文件。团队与服务负责人一起审查策略，将其加载到目标池中的每个节点，并验证该配置文件名称是否存在。举例来说，假设获批的本地配置文件名为 `thumbnail-worker`。Kubernetes 清单会为应用容器选择该配置文件：

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: thumbnail-worker
  namespace: media
spec:
  replicas: 2
  selector:
    matchLabels:
      app: thumbnail-worker
  template:
    metadata:
      labels:
        app: thumbnail-worker
    spec:
      containers:
      - name: worker
        image: registry.example.invalid/thumbnail-worker:2026.12.4
        securityContext:
          appArmorProfile:
            type: Localhost
            localhostProfile: thumbnail-worker
```

这是一种清单模式，并非完整的 AppArmor 策略。应通过节点支持的工具安装配置文件。确认每台符合条件的主机上都存在该配置文件且其已加载，其中也包括自动扩缩容创建的节点。仅有源文件不能证明配置文件已进入内核。

接下来，操作员在测试命名空间中应用 Deployment，并检查 Pod 获准后的安全上下文和节点分配情况。然后，他们验证容器能否启动，并运行一组测试：读取已知输入、写入缩略图、输出日志、响应健康探针，以及安全处理格式错误的图像。他们还会使用服务的常规测试工具尝试访问预期应被拒绝的路径，例如尝试读取无关的已挂载位置，且不使用真实敏感数据。目标是验证策略行为，而不是探测未获授权的资源。

```sh
kubectl -n media apply -f thumbnail-worker.yaml
kubectl -n media get pods -l app=thumbnail-worker -o wide
kubectl -n media describe pod <pod-name>
kubectl -n media logs <pod-name> -c worker
```

`describe` 输出有助于在启动失败时关联容器和节点。在节点上，管理员使用其发行版提供的 AppArmor 状态和日志工具，确认配置文件已加载并检查拒绝记录。仅靠 Kubernetes 日志可能无法提供所需的内核级详细信息。访问节点日志应遵循组织的管理访问控制规定。

发布时，应从一个金丝雀副本开始，同时监控面向用户的错误和节点拒绝记录。如果无法处理有效图像，应找出涉及的操作和路径，确定服务是否应该拥有该访问权限，然后在审核流程中修改配置文件。应使用相同的节点映像和容器摘要重新测试。金丝雀副本保持健康后，再逐步扩展 Deployment，并确认新调度的 Pod 只会落到已准备好的节点上。保留先前版本的配置文件，以便在受控情况下回滚。

节点预配是关键依赖。团队通常使用不可变节点映像或配置管理，在启动时安装配置文件并加载它们。配置文件发布应有版本或校验和，且只有在预期配置文件已加载后，节点才应被标记为就绪。如果在节点池准备好之前更新 Deployment，可能会导致看似应用回归的启动失败。应按以下顺序进行变更：准备节点、验证配置文件状态，然后更新工作负载。

### 检查最终状态

操作员应检查正在运行的 Pod、分配到的节点，以及该节点上的配置文件状态。确认容器未继承意外的覆盖设置，并且工作负载使用预期的映像。检查安全配置文件在准入后是否仍保留在实时对象中。对于 Deployment，应确保其 Pod 模板包含该字段，因为控制器会根据该模板创建替换 Pod。

AppArmor 策略并不能让容器变得无害。它无法修复有漏洞的应用代码、恶意映像内容、过多的 Kubernetes 权限或暴露的服务。应将映像来源控制和最小权限原则与运行时限制结合使用。对于确实需要不同访问权限的工作负载，应保留有负责人和审核日期的例外流程文档。

:::warning 常见陷阱
- **尚未在所有节点加载本地配置文件就选择它。** 将调度与节点准备工作关联，并测试自动扩缩容替换节点。
- **以为清单会安装主机策略。** Kubernetes 负责选择配置文件；节点管理负责提供并加载配置文件。
- **将过时的注解复制到当前模板中。** 使用集群版本支持的当前结构化安全上下文。
- **通过允许宽泛路径来消除拒绝记录。** 确认所需操作，并将规则缩小到实际可行的最小访问范围。
- **让开发用配置文件继续处于 complain 模式。** 在生产发布前切换到强制执行模式并重新运行功能检查。
- **将 AppArmor 视为 Unix 权限或 seccomp 的替代品。** 在各自的边界上验证这些控制措施的组合效果。
:::

:::exam-lens 考试重点
- 说明使用 `Localhost` AppArmor 配置文件的节点前提条件。
- 确定容器的 AppArmor 选择项应放在 Pod 模板的什么位置。
- 比较 AppArmor 资源访问规则与 seccomp 系统调用过滤。
- 通过关联 Pod、分配的节点、配置文件加载状态和内核证据来诊断故障。
:::

## 总结

- AppArmor 使用 Linux 配置文件限制程序对资源的访问。
- Kubernetes 为容器选择配置文件，节点管理负责安装和加载配置文件。
- 每个符合条件的节点在接受调度之前都必须具有一致的本地配置文件。
- 在强制执行模式下测试实际应用路径，并通过审核修改策略。
- 将 AppArmor 与 seccomp 和常规权限结合起来，控制不同的边界。
