---
exam: lfcs
lang: zh-hans
domain_names:
  lfcs-operations-deployment: "运维与部署"
  lfcs-networking: "网络"
  lfcs-storage: "存储"
  lfcs-essential-commands: "基本命令"
  lfcs-users-and-groups: "用户与组"
level: 副学士
summary: 通过命令行管理 Linux 服务、网络、存储和用户访问。
audience: 准备参加 LFCS 考试、能够使用 shell 并检查运行中系统的 Linux 管理员。
goal: 诊断 Linux 服务故障，实施有针对性的修复，并验证其在预期的重启或重新引导后仍然有效。
topics:
- 进程、服务单元、内核参数和部署
- 网络地址、路由、名称解析和数据包过滤
- 存储设备、文件系统、挂载和容量
- Shell 命令、日志和性能诊断
- 用户账户、组、权限和资源限制
sources:
- url: https://training.linuxfoundation.org/certification/linux-foundation-certified-sysadmin-lfcs/
  title: Linux Foundation Certified System Administrator (LFCS)
  checked: '2026-12-13'
  expect:
  - Operations Deployment
- url: https://docs.linuxfoundation.org/tc-docs/certification/instructions-lfcs-and-lfce
  title: LFCS and LFCE exam instructions
  checked: '2026-12-13'
  expect:
  - performance-based
---

LFCS 管理员直接在 Linux 命令行中工作，以保持系统可用、从故障中恢复并实施受控更改。考试大纲涵盖五个领域：运维部署、网络、存储、基本命令以及用户和组。本课程遵循完整大纲，包括软件包和服务管理、网络配置与故障排除、文件系统和交换空间、Git 和性能工具、账户管理、资源限制、访问控制列表以及由 LDAP 支持的身份管理。

课程采用实际维护场景，例如服务在更改后发生故障、主机失去网络连接、文件系统在部署期间空间耗尽，或用户遇到意外的访问拒绝。完成每项任务时，先记录当前状态，再实施范围有限的更改，并在之后检查系统。不同发行版的命令可能有所不同，因此在使用操作步骤前，请确认目标系统及其已安装的工具。请在可随时丢弃的虚拟机或其他受控环境中练习，尤其是在更改启动、存储、身份或网络设置之前。
