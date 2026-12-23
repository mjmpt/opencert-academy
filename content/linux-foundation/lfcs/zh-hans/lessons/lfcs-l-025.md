---
exam: lfcs
lang: zh-hans
id: lfcs-l-025
title: 构建并排查 systemd 服务
summary: 创建服务单元、激活服务，并通过 systemd 状态和 journal 输出追踪启动故障。
---

:::brief 将库存接收程序交由服务管理
一家区域食品配送商在 Linux 服务器上运行一个小型库存接收程序。操作员从 shell 启动时，该程序可以正常工作，但重启后不会自动运行，而且会话关闭后错误输出也会消失。运维工单要求将其配置为受管理的服务，提供清晰的启动结果和有用的故障证据。
:::

## 服务类型、启动和安装

服务单元描述 systemd 如何启动和监管进程。单元文件会指定可执行文件、必要时指定其工作目录和运行身份、依赖项，以及进程退出后的行为。对于在前台持续运行的常规程序，`Type=exec` 很有用，因为如果执行二进制文件本身失败，systemd 会报告启动失败。`Type=simple` 会在进程启动后立即将其视为已启动，此时 systemd 尚未确认 `execve()` 调用成功。只有当程序实现了通知协议时，才使用能够感知就绪状态的类型。自行派生的守护进程可能需要 `Type=forking`，但前台模式通常更易于监管。

系统单元文件通常位于 `/etc/systemd/system`，而供应商提供的单元通常位于 `/usr/lib/systemd/system` 或 `/lib/systemd/system` 下，具体取决于发行版。本地管理员所做的更改应放在 `/etc/systemd/system`。单元包含多个区段，例如 `[Unit]`、`[Service]` 和 `[Install]`。`Description=` 用于标识单元。`ExecStart=` 指定命令。`WorkingDirectory=` 控制其工作目录。`User=` 和 `Group=` 用于指定进程运行所用的账户。`Restart=on-failure` 可以在非正常退出后恢复服务，但连续故障会受到启动速率限制。重启策略无法修复错误配置或缺失文件。

Systemd 不会将 `ExecStart=` 解释为 shell 命令行。它会解析参数并直接执行程序。因此，`>`、`&&`、管道和变量展开等 shell 运算符不会像由 shell 处理时那样生效。如果确实需要 shell 行为，请使用适当的命令字符串显式调用 shell，同时考虑引号处理和注入风险。优先使用专用可执行文件及其参数。

单元文件存在并不意味着 systemd 已加载该文件。添加或更改单元后，运行 `systemctl daemon-reload`。这会要求管理器重新读取单元定义，但不会启动服务。`systemctl start` 会立即启动服务。`systemctl enable` 会在启动时通过单元的安装链接安排激活。启用状态和当前运行状态是分开的：单元可能已启用但已停止，也可能正在运行但未启用。

| 操作 | 用途 | 常用命令 |
|---|---|---|
| 重新加载单元定义 | 让 systemd 重新读取已更改的文件 | `systemctl daemon-reload` |
| 立即启动 | 请求立即激活 | `systemctl start inventory-receiver.service` |
| 设置为开机启动 | 将单元连接到其安装目标 | `systemctl enable inventory-receiver.service` |
| 检查状态 | 查看已加载状态和近期状态 | `systemctl status inventory-receiver.service` |
| 读取单元日志 | 检查服务消息 | `journalctl -u inventory-receiver.service` |

## 验证并运行接收服务单元

接收程序安装在 `/opt/inventory/bin/receiver`，从 `/var/lib/inventory/incoming` 读取文件，并以专用的 `inventory` 账户运行。软件包管理员已创建该账户，并授予其访问数据目录的权限。本地单元文件可按如下方式编写：

```ini
[Unit]
Description=Inventory file receiver
After=network.target

[Service]
Type=exec
User=inventory
Group=inventory
WorkingDirectory=/var/lib/inventory
ExecStart=/opt/inventory/bin/receiver --watch /var/lib/inventory/incoming
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

`After=network.target` 指定与该目标的排序关系。仅设置排序不会将其他单元加入事务，也不能证明远程网络服务可访问。如果程序需要特定服务，请根据实际需求声明相应依赖项，并在应用程序中为临时远程故障加入重试机制。

创建文件后，请检查拼写、路径、账户所有权和可执行权限。然后要求 systemd 重新加载单元定义，并启用和启动服务：

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now inventory-receiver.service
sudo systemctl status inventory-receiver.service
sudo journalctl -u inventory-receiver.service -b --no-pager
```

`--now` 选项会将启用操作与启动请求合并。`status` 可简要显示单元是否已加载、是否已启用、是否处于活动状态、主进程以及简短的日志尾部。`journalctl -u` 会将日志查询范围限定为该单元。`-b` 会将范围限定为本次启动，这有助于追踪启动时发生的故障。服务可能报告 `active (running)`，但应用程序仍无法通过功能检查，因此应视情况验证其监听套接字或测试事务。

发生故障时，在收集证据之前不要反复重启。先查看 `systemctl status`，然后查看单元日志。诸如“No such file or directory”的消息通常指向可执行文件或工作目录错误。“Permission denied”可能表示文件权限、账户访问权限或安全策略存在问题。进程以非零状态退出时，应检查应用程序自身的日志和参数以追踪原因。运行 `systemctl cat inventory-receiver.service` 可查看 systemd 组合出的单元定义，包括 drop-in 覆盖项。修正单元文件后，再次启动之前请运行 `daemon-reload`。编辑单元不会影响已经运行的进程；评估运行影响后，应显式重启服务。

如果服务因反复故障触及启动限制，`systemctl reset-failed inventory-receiver.service` 会清除已记录的失败状态和启动速率计数器，但不会修复故障原因。应先修正二进制文件路径、配置、权限或依赖项，然后再重置并启动服务。使用 `systemctl disable` 可取消开机启用。禁用服务不会停止当前正在运行的服务，除非同时使用 `--now`。

systemd 257 文档介绍了安装前检查单元文件的 `systemd-analyze verify`。它可以标记未知指令、无法解析的必需单元，以及缺失或不可执行的命令。在已准备接收程序可执行文件和单元依赖的代表性测试主机上运行。随后用服务配置的账户测试实际服务，因为解析文件无法验证接收目录访问权限或样本文件处理能力。将模拟的预检错误与上方的 `ExecStart=` 路径比较。

```oca-lab
{
  "id": "lfcs-025-inventory",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "发现缺失的 ExecStart 可执行文件",
  "prompt": "模拟缺少可执行文件的测试配置。不会安装或启动任何服务单元。",
  "promptText": "[learner@inventory ~]$",
  "hostTitle": "learner@inventory:~",
  "envBadge": "模拟",
  "welcome": "模拟缺少可执行文件的测试配置。不会安装或启动任何服务单元。",
  "tasks": [
    {
      "id": "verify-unit",
      "prompt": "对本地副本运行单元预检。",
      "hint": "使用 systemd-analyze verify ./inventory-receiver.service。",
      "accept": [
        "^systemd\\-analyze\\s+verify\\s+\\./inventory\\-receiver\\.service$"
      ]
    }
  ],
  "scripts": {
    "systemd-analyze": {
      "stderr": "inventory-receiver.service: Command /opt/inventory/bin/receiver is not executable: No such file or directory"
    }
  }
}
```

## 执行语法与重启限制

- **忘记 `daemon-reload`。** 管理器可能会继续使用之前加载的定义。每次更改单元文件后都要重新加载。
- **混淆启用和启动。** 启用影响未来启动时的激活。启动请求当前立即激活。如果两者都需要，请使用 `enable --now`。
- **在 `ExecStart` 中使用 shell 语法。** 重定向和管道不会自动交由 shell 处理。应直接指定可执行文件，或显式调用经过仔细引号处理的 shell。
- **对前台进程使用 `Type=forking`。** Systemd 可能会等待一个永远不会出现的派生进程或 PID 文件。应根据程序的启动行为选择合适的 `Type=`。
- **未检查日志就设置自动重启。** 重启循环可能会掩盖最初的有效错误，并触发速率限制。重试前先检查首次故障。
- **将 `After=` 当作依赖项。** 只有当两个单元都在事务中时，排序才会控制执行顺序。需要依赖关系时，应另外添加依赖项。

:::exam-lens 单元加载和应用就绪
- 区分单元安装、管理器重新加载、立即启动和开机启用。
- 根据应用程序是否在前台运行、自行派生或报告就绪状态来选择服务类型。
- 使用状态信息和按单元筛选的 journal 输出定位启动错误。
- 了解重启策略有助于从故障中恢复，但无法修复损坏的可执行文件、权限问题或配置错误。
:::

## 记录服务单元与应用证据

- systemd 服务单元指定进程的启动方式，以及管理器如何跟踪进程。
- `daemon-reload` 会读取已更改的定义；`start` 和 `enable` 的作用不同。
- 与自行派生的守护进程相比，前台程序更易于监管。
- `systemctl status` 和 `journalctl -u` 提供最初的故障排查证据。
- 清除故障原因后，再重置启动限制或启用自动恢复。
