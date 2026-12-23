---
exam: lfcs
lang: zh-hans
id: lfcs-l-002
title: 诊断进程并管理 systemd 服务
summary: 从单元状态追踪服务的进程、日志、资源使用情况和受控恢复。
---

:::brief 薪资服务故障与残留的辅助进程
一次计划中的配置更新后不久，某区域工资核算应用停止接受连接。服务单元报告失败，但一个辅助进程仍然可见并消耗 CPU。管理员必须确定单元是否启动失败、主进程是否已退出，以及安全重启是否会保留有用的诊断证据。
:::

## 服务单元状态和进程证据

### 服务不只是一个进程

服务管理器跟踪单元及其期望状态。进程是一个正在运行的执行实例，具有 PID、父子关系、凭据、打开的文件和资源使用情况。服务单元可以管理一个进程，也可以管理一组相关进程。因此，在 `ps` 输出中存在某个进程，并不能证明服务运行正常；服务状态为失败，也不能保证其所有子进程都已消失。

`systemctl status` 简要显示单元状态、最近的日志消息，以及通常情况下的主 PID。`systemctl show` 可以显示机器可读的属性，例如 `ActiveState`、`SubState`、`MainPID` 和 `Result`。使用 `systemctl cat` 检查单元及其 drop-in 配置文件。这些命令回答的问题各不相同：status 提供摘要，show 显示属性，cat 则显示配置来源。

### 进程检查和信号

使用 `ps` 获取进程快照。在调查服务时，应包含 PID、PPID、用户、状态、运行时间、CPU、内存和命令。`pgrep -a` 可以按进程名称缩小搜索范围；如果已安装，`pstree -ap` 可以显示父子进程关系。进程名称可能含糊不清，因此在向 PID 发送信号前，应对照可执行文件路径、单元 cgroup、用户和命令参数进行确认。

信号用于请求进程执行某种操作。`SIGTERM` 请求进程终止，并让它有机会进行清理。`SIGKILL` 无法被捕获或忽略，会立即停止进程。优先使用服务管理器的 stop 或 restart 操作，因为它了解单元的进程组和已配置的生命周期。只有在确认进程所有者和目标，且管理器无法安全处理情况时，才适合直接使用 `kill`。避免将 `kill -9` 作为首选响应。它可能导致写入未完成，或使外部工作处于不确定状态。

### 单元状态和服务类型

systemd 服务的 `Type=` 设置告知管理器，启动何时达到定义的里程碑。对于 `Type=exec`，服务二进制文件执行后即视为启动成功。对于 `Type=notify`，程序会发出就绪信号。对于 `Type=forking`，初始进程会派生子进程后退出，而 PID 文件可以帮助识别持续运行的主进程。服务类型配置错误可能导致服务过早显示为就绪，或无法可靠地跟踪其进程。

`ActiveState=active` 表示该单元根据其模型处于活动状态。这并不能证明应用层运行正常。守护进程可能处于活动状态，却监听错误的地址或返回错误。相反，oneshot 单元可能按设计完成任务后变为非活动状态。在将某种状态判定为服务中断之前，应检查单元类型和预期行为。

| 观察结果 | 说明 | 接下来可以检查 |
|---|---|---|
| 单元处于失败状态 | 管理器记录了失败情况 | `systemctl status`、日志、`Result` 和退出状态 |
| 主 PID 为零 | 当前没有正在运行的受跟踪主进程 | 单元类型、最近的日志、重启策略和进程列表 |
| 停止后进程仍然存在 | 可能有子进程或无关进程仍在运行 | 检查 cgroup、PPID、命令和单元配置 |
| 单元处于活动状态但客户端失败 | 管理器认为服务处于活动状态 | 监听器、应用日志、依赖项和健康检查端点 |

### 日志和恢复控制

`journalctl -u name.service` 可筛选某个单元的日志条目。添加 `-b` 可限定为当前启动周期，或添加 `--since` 指定时间边界。将时间戳与变更记录及服务重启事件进行关联。`systemctl reset-failed` 会清除失败计数器和状态标记，但不会修复故障原因。除非先修正配置，否则重启服务也无法纠正错误配置。

重启前，先保存有用的状态快照和相关时间段的日志。确认服务是否为有状态服务，以及重启是否会中断正在进行的工作。检查 `Restart=`、启动限制、依赖项和最近的配置修改。如果二进制文件立即退出，反复重启会产生大量干扰信息，并掩盖第一个有用的错误。找出原因并解决后，再重启一次，并验证管理器状态和应用行为。

## 用 journal 跟踪薪资服务故障

工资核算工单标明服务名称为 `payroll-api.service`，并报告其于 14:05 UTC 发生故障。管理员首先捕获单元状态和最近的消息：

```text
$ systemctl status payroll-api.service
$ systemctl show payroll-api.service -p ActiveState -p SubState -p MainPID -p Result
$ journalctl -u payroll-api.service --since '2026-12-13 13:55:00 UTC' --no-pager
```

状态输出显示启动失败和退出状态。日志记录了应用在首次重启时出现的配置解析错误。操作员在做任何更改前，先读取生效的单元配置和 drop-in 配置文件：

```text
$ systemctl cat payroll-api.service
$ systemctl show payroll-api.service -p Type -p Restart -p FragmentPath
```

随后检查进程列表，查看是否有辅助进程残留。一个可移植且聚焦的命令是：

```text
$ ps -eo pid,ppid,user,stat,etime,%cpu,%mem,args --sort=-%cpu | head
```

假设 PID 2480 是由服务启动的辅助进程，但其父进程已经退出。管理员不会立即杀死所有名称相似的进程，而是对照 PID、PPID、完整命令、用户和服务 cgroup。如果该辅助进程属于此单元且已挂起，先使用管理器的 stop 操作，并观察它是否退出：

```text
$ sudo systemctl stop payroll-api.service
$ systemctl status payroll-api.service
```

如果进程仍然存在，在发送终止信号前，先确认该 PID 仍指向同一个可执行文件。PID 可能会被重新使用。如果应用需要执行清理，优先使用平滑终止。只有在配置的停止超时时间已过且运行策略允许时，才升级处理。任何强制终止操作前都应记录原因。

使用应用自身安全的验证命令修正并验证配置错误。然后，管理员启动服务，并检查其状态、日志以及监听器或健康检查端点。`systemctl start` 成功返回，说明管理器已接受启动操作。但这并不能证明工资核算请求现在已成功处理。通过一条小型合成请求或应用文档中规定的健康检查，可以获得相应证据。

最终工单记录了第一条故障消息、配置修正、进程清理、重启时间和健康检查结果。这个顺序很重要。如果操作员先重启、之后才收集证据，临时日志可能会轮转，或故障状态可能已经消失。简明的证据记录有助于区分真正成功的恢复与暂时变绿后再次崩溃的情况。

systemd 257 手册区分磁盘上的服务单元文件与服务管理器中加载的配置。更改服务单元定义或 drop-in 后，`systemctl daemon-reload` 会重新加载定义并重建依赖关系。应用自身配置的变更应按该应用的重载或重启流程执行。在薪资服务工单中，对照 `systemctl cat` 和 `systemctl show`，确认管理器是否已读取磁盘文件。如果启动频率限制阻止重启，先保存原始故障信息并修正原因，再使用 `systemctl reset-failed`。该命令重置服务单元的启动频率和服务重启计数器。

```oca-lab
{
  "id": "lfcs-002-payroll",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "检查已停止的 systemd 服务",
  "prompt": "只读终端模拟。薪资服务启动失败，留下异常结果，且没有受跟踪的主进程 PID。",
  "promptText": "[learner@payroll ~]$",
  "hostTitle": "learner@payroll:~",
  "envBadge": "模拟",
  "welcome": "只读终端模拟。薪资服务启动失败，留下异常结果，且没有受跟踪的主进程 PID。",
  "tasks": [
    {
      "id": "show",
      "prompt": "显示服务的 ActiveState、SubState、MainPID 和 Result 属性。",
      "hint": "用 systemctl show，按所列顺序为每个属性指定 -p。",
      "accept": [
        "^systemctl\\s+show\\s+payroll\\-api\\.service\\s+\\-p\\s+ActiveState\\s+\\-p\\s+SubState\\s+\\-p\\s+MainPID\\s+\\-p\\s+Result$"
      ]
    },
    {
      "id": "journal",
      "prompt": "不通过分页器读取本次启动中 payroll-api.service 的消息。",
      "hint": "使用 journalctl -u payroll-api.service -b --no-pager。",
      "accept": [
        "^journalctl\\s+\\-u\\s+payroll\\-api\\.service\\s+\\-b\\s+\\-\\-no\\-pager$"
      ]
    }
  ],
  "commands": {
    "systemctl show payroll-api.service -p ActiveState -p SubState -p MainPID -p Result": "MainPID=0\nResult=exit-code\nActiveState=failed\nSubState=failed",
    "journalctl -u payroll-api.service -b --no-pager": "Dec 23 14:05:07 payroll payroll-api[2481]: config: missing backend_url\nDec 23 14:05:07 payroll systemd[1]: payroll-api.service: Failed with result 'exit-code'."
  }
}
```

## 服务信号与升级处理

- **把进程名称当作身份标识。** 操作前确认 PID、可执行文件、用户、父进程和单元归属。
- **先使用 `SIGKILL`。** 先尝试管理器的 stop 操作或平滑终止，让应用有机会完成清理。
- **假定活动状态意味着运行正常。** 验证服务负责人预期的监听器或应用响应。
- **把清除失败状态当作修复。** `reset-failed` 只会清除管理器的记录；应诊断原始故障。
- **忽略 `Type=`。** 在判断短时运行或派生出的进程是否异常前，先读取单元类型。
- **保存证据前就重启。** 更改服务状态前，先捕获状态和相关时间段的日志。

:::exam-lens 进程控制与就绪状态
- 检查服务的活动状态、主 PID、结果、单元定义和日志。
- 将进程层级和资源使用情况与服务故障或性能下降联系起来。
- 根据目标对象和恢复阶段，选择合适的管理器操作或信号。
- 区分进程存在、服务就绪和应用运行正常。
:::

## 验证薪资服务已恢复

- systemd 单元跟踪生命周期状态；`ps` 检查进程快照。
- 应结合查看单元状态、主 PID、进程树和日志。
- `Type=` 控制管理器如何判断启动已完成。
- 对于服务管理器负责的服务，优先使用服务管理器操作；只有在理由充分时才使用强制信号。
- 重启或清除失败状态前，先保存诊断证据。
- 管理器报告成功后，通过应用层检查确认恢复情况。
