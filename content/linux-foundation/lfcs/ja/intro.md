---
exam: lfcs
lang: ja
domain_names:
  lfcs-operations-deployment: "運用とデプロイ"
  lfcs-networking: "ネットワーク"
  lfcs-storage: "ストレージ"
  lfcs-essential-commands: "基本コマンド"
  lfcs-users-and-groups: "ユーザーとグループ"
level: アソシエイト
summary: コマンドラインから Linux のサービス、ネットワーク、ストレージ、ユーザーアクセスを管理します。
audience: シェルを使用し、稼働中のシステムを調査できる、LFCS の準備をしている Linux 管理者。
goal: Linux サービスの障害を診断し、対象を絞った修正を適用して、想定される再起動またはリブート後も維持されることを確認します。
topics:
- プロセス、サービスユニット、カーネルパラメーター、デプロイ
- ネットワークアドレス、ルート、名前解決、パケットフィルタリング
- ストレージデバイス、ファイルシステム、マウント、容量
- シェルコマンド、ログ、パフォーマンス診断
- ユーザーアカウント、グループ、権限、リソース制限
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

LFCS 管理者は Linux のコマンドラインで直接作業し、システムの可用性を維持し、障害から復旧し、管理された変更を適用します。試験範囲は、運用デプロイ、ネットワーク、ストレージ、必須コマンド、ユーザーとグループの5つの分野にわたります。このコースでは、パッケージとサービスの管理、ネットワークの設定とトラブルシューティング、ファイルシステムとスワップ、Git とパフォーマンスツール、アカウント管理、リソース制限、アクセス制御リスト、LDAP によるアイデンティティ管理を含む、試験範囲全体を扱います。

レッスンでは、変更後にサービスが失敗する、ホストがネットワークに到達できなくなる、デプロイ中にファイルシステムの空き容量がなくなる、ユーザーが予期しないアクセス拒否を受ける、といった実践的な保守状況を扱います。各タスクでは、現在の状態を記録し、範囲を絞った変更を適用してから、システムの状態を確認してください。コマンドはディストリビューションによって異なる場合があるため、手順を実行する前に対象システムとインストール済みツールを確認してください。特にブート、ストレージ、アイデンティティ、ネットワークの設定を変更する前には、使い捨ての仮想マシンやその他の管理された環境で練習してください。
