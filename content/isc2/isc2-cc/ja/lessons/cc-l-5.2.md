---
id: cc-l-5.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.2]
lang: ja
title: "セキュリティ運用：ハードニング、パッチ管理、構成管理・変更管理、ロギング"
summary: "システムの安全を維持する日常運用として、セキュアベースラインを用いたハードニング、パッチ管理、構成管理と変更管理、ログの収集・保護・レビュー、そしてそれらを統合する SIEM を解説します。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/patch_management
    title: "Patch management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["patch management"]
  - url: https://csrc.nist.gov/glossary/term/log_management
    title: "Log management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["log management"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-12-23
    expect: ["enterprise patch management"]
  - url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
    title: "Security information and event management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security information and event management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 未承認のファイアウォール編集がピーク時間帯に障害を起こす
ある物流企業が、既知の重大な脆弱性を抱えた VPN アプライアンスを経由してランサムウェアの被害に遭いました。そのパッチは 7 週間前から公開されていました。調査の過程で、そのアプライアンスがどのファームウェアバージョンで稼働しているか誰も把握していなかったこと、同僚がチケットなしで管理設定を変更していたこと、さらにアプライアンスのログが 24 時間でローテーションされて攻撃初日の記録が失われていたことが判明しました。新しい運用セキュリティ責任者は、次の攻撃を阻止するか少なくとも可視化できるよう、基本運用の立て直しを命じられました。
:::

## 堅牢化、パッチ適用、変更管理、ログ記録を連携させる

### ハードニング

**ハードニング（Hardening）**は、攻撃者が侵入し得る経路の集合である**攻撃対象領域（attack surface）**を縮小します。代表的な手順は次のとおりです。

- **不要なサービス、ポート、ソフトウェア、アカウント**を削除または無効化する。
- **デフォルトパスワード**や初期設定を変更する。
- SMBv1 や TLS 1.0 などの古いプロトコルの無効化、ホストファイアウォールの有効化といった**安全な構成設定**を適用する。
- 管理アクセスを制限し、専用の管理者アカウントを使用する。
- ロギングと時刻同期を有効にする。

組織はシステム種別ごとに文書化された最小構成である**セキュアベースライン（secure baselines）**を定義します。業界ベンチマークやベンダーのセキュリティガイドが構築に役立ちます。新しいシステムはテンプレートやイメージを使ってベースラインから構築します。

### パッチ管理

**パッチ管理（Patch management）**は、欠陥の修正や機能追加を行うパッチ（更新プログラム）を特定、入手、テスト、適用、検証するプロセスです。一般的な手順は次のとおりです。

1. **インベントリ（Inventory）**：すべてのシステムとソフトウェアのバージョンを把握する。
2. **監視（Monitor）**：ベンダーのアドバイザリや脆弱性情報を監視する。
3. **評価と優先順位付け（Assess and prioritize）**：深刻度、露出度（インターネット公開システムを最優先）、悪用の有無で優先順位を決める。
4. **テスト（Test）**：可能な限り非本番環境で検証する。
5. **展開（Deploy）**：計画されたメンテナンスウィンドウ内で段階的に適用する。
6. **検証（Verify）**：多くの場合脆弱性スキャンを用いて、パッチが適用されたことを確認する。
7. **文書化（Document）**：記録を残し、例外を管理する。

インターネットに公開されているシステム向けの緊急パッチ、特に実際に悪用が確認されているものについては、数日または数時間以内の**緊急変更（emergency change）**が必要になる場合があります。パッチを適用できない場合は、アクセス制限などの**補完的コントロール（compensating controls）**を講じながら恒久対策を計画します。

### 構成管理

**構成管理（Configuration management）**は、ライフサイクル全体を通じてシステムを既知の承認済み状態に維持します。これには次の要素が含まれます。

- 各システムの**構成ベースライン（configuration baseline）**。
- ハードウェア、ソフトウェア、バージョン、所有者を記録する**構成管理データベース（CMDB）**または台帳。
- **ドリフト検知（Drift detection）**：実際の設定をベースラインと比較し、差異を警告するツール。

### 変更管理

**変更管理（Change management）**は、変更によって障害やセキュリティ上の隙間が生じないよう、システムへの変更をどのように申請、評価、承認、実施、レビューするかを統制します。一般的な手順は次のとおりです。

1. **申請（Request）**：内容、理由、計画を記載する。
2. **影響およびリスク評価（Impact and risk assessment）**：セキュリティへの影響も含めて評価する。
3. **承認（Approval）**：適切な承認者が承認する。重要な変更の場合は**変更諮問委員会（CAB：Change Advisory Board）**が承認することが多い。
4. **テスト（Testing）**と**ロールバック計画（rollback plan）**の準備。
5. **実施（Implementation）**：予定されたメンテナンスウィンドウで実行する。
6. **レビューと文書化（Review and documentation）**：ベースラインを更新する。

変更の種類には、**標準変更（standard）**（事前承認済みの低リスク・定型作業）、**通常変更（normal）**（評価と承認が必要）、**緊急変更（emergency）**（迅速な承認を伴う緊急修正で、事後に文書化）があります。無許可の変更はそれ自体がセキュリティイベントです。

### ロギングと監視

**ログ（Logs）**はログイン、失敗、権限変更、構成変更、ネットワーク接続、アプリケーションエラーなどのイベントを記録します。**ログ管理（Log management）**はログの生成、転送、保存、分析、廃棄を扱います。推奨される運用は次のとおりです。

- 重要なイベント（認証、管理操作、セキュリティツールのアラート）を記録する。
- イベントを相関分析できるよう、システム間で**時刻を同期（NTP）**する。
- 攻撃者が容易に消去できないよう、送信元システムから切り離して**ログを集約（Centralize）**する。
- アクセス制御や必要に応じて追記専用（write-once）ストレージで**完全性を保護**する。
- 調査や法的義務に十分な期間、ログを**保持**する。
- 自動および人手によって**レビュー**する。

**SIEM（Security Information and Event Management）**は、多数のソースからログを収集して正規化し、イベントを相関分析してアラートを発報し、調査を支援します。多くの SIEM には対応手順を自動化する **SOAR** 機能も備わっています。

### その他の日常運用

- 定期的な**脆弱性スキャン**（セキュリティテストのレッスンで詳述）。
- **エンドポイント保護**の管理。
- **バックアップ**の確認とリストアテスト。
- **アカウントの棚卸し**と休眠アカウントの削除。

### 監視ツールの監視

セキュリティツールは静かに停止することがあります。エージェントがログ送信を止めたり、スキャナーが認証情報を失ったり、更新後に SIEM ルールが壊れたりする場合があります。優れた運用チームは自らのツールの健全性も監視します。たとえば、ログソースが 1 時間以上無音になった際のアラート、スキャナーの網羅率に関する週次レポート、すべての新規サーバーが SIEM に登録されているかの確認などです。攻撃者は早い段階でロギングを無効化しようとするため、突然ログが途絶えたこと自体がインシデントの兆候になり得ます。

## ベースラインと集中監査証跡を保護する

運用責任者が導入したプログラムは次のとおりです。

```text
Inventory: CMDB of all servers, network devices, appliances, firmware versions
Hardening: baseline per type (Windows server, Linux, network appliance)
  - Defaults changed, unused services off, admin access from jump host only
  - Drift check weekly; alerts to the owner
Patching SLAs
  - These deadlines are this organization’s risk-based targets, not universal NIST deadlines
  - Critical + internet-facing or actively exploited: 72 hours (emergency change)
  - Critical internal: 14 days; High: 30 days; others: next monthly cycle
  - Verification scan after each cycle; exceptions need compensating control
Change management
  - All config changes through tickets; CAB weekly; standard changes pre-approved
  - Unauthorized change detected by drift tool = security incident
Logging
  - All appliances, servers and identity systems send logs to the SIEM
  - NTP on every device; 13 months retention; admins cannot delete logs
  - SIEM alerts: VPN logins from new countries, admin changes outside windows
```

### 何が変わっていたか

インベントリがあれば、脆弱な VPN アプライアンスはファームウェアバージョンとともに台帳へ登録されていたはずです。アドバイザリと照合され、悪用実績のあるインターネット公開機器として 72 時間以内にパッチが適用されていたでしょう。管理設定の変更にはチケットが必要となり、無許可の編集はドリフト検知ツールが警告を発していたはずです。ログも 24 時間ではなく 1 年以上にわたり SIEM に保存されていたはずです。

### 最初の成果

導入から 2 か月後、インターネットに公開された重大な脆弱性へのパッチ適用期間は 49 日から 3 日へと短縮されました。ドリフト検知ツールは古い TLS 設定が残っていた 12 台のサーバーを発見し、いずれも標準変更によって修正されました。



脆弱性の発見、パッチテスト、ベースラインからの逸脱確認、変更チケットを結ぶ、繰り返し可能な運用サイクルを作ります。リスクの高い更新を展開する前に、ロールバック手順が機能することを確かめ、展開直後の予期しないエラーを監視で検知できるか確認します。認証、ファイアウォール、構成変更のログを、時刻同期された改ざん耐性のある集中基盤へ転送します。これにより、複数ホストの出来事を調査担当者が確実に並べて再構成できます。ハードニング、パッチ適用、ロギングの定常運用は、多くのインシデントを未然に防ぎ、本番時間帯の予期しない障害も短時間で調査できるようにします。

VPNアプライアンスでは、セキュリティ責任者が作業日程を決める前に、実際の機種とファームウェアをベンダーアドバイザリと照合します。インベントリの情報だけでは古い可能性があります。変更チケットには、影響するサービス、承認済みメンテナンス時間、テスト済みバックアップ、復旧手順、業務オーナー、承認者を記録します。可能なら代表的な非本番機器に先に更新を適用します。その後、本番変更を段階的に行い、VPNの可用性、管理者アクセス、認証ログを確認します。展開後は報告されたファームウェア版を確認し、組織の脆弱性チェックを再実行して、アプライアンス設定を承認済みベースラインと比較します。ログソースが時刻同期済みのイベントを送り続け、期待するテストイベントがSIEMへ届くことも確かめます。ベンダーのリリースノート、チケット、検証出力、例外記録をまとめて保管します。NIST SP 800-40 Rev. 4 は、企業のパッチ管理をパッチの特定、優先順位付け、取得、インストール、検証として説明しますが、すべての組織に共通する期限は定めていません。上記の72時間、14日、30日はこの会社が選んだ目標であり、文書化したリスク判断と適用される義務に基づいて調整します。

:::predict セキュリティログをローカルサーバーだけでなく集中基盤へ転送すべきなのはなぜですか。
集中ログによりシステム横断の相関分析が可能になり、サーバー侵害時のローカル削除や改ざんからログを守れるためです。
:::

:::warning ロールバック計画や記録のない緊急変更を避ける
- **完全なインベントリがないため**、パッチが適用されないシステムが残ること。
- **パッチ適用後に検証を行わないこと。**
- **緊急変更の事後記録を残さないこと。**
- 攻撃者が削除できる**機器ローカルにのみログを保存すること。**
- **誰も確認しないログを収集するだけになること。**
:::

:::exam-lens 堅牢な変更管理が防げる問題を特定する
- ハードニングとセキュアベースラインを説明する。
- パッチ管理のプロセスと優先順位付けを説明する。
- 構成管理とドリフト検知を説明する。
- 変更管理の手順と変更の種類を説明する。
- ログ管理の推奨事項と SIEM の役割を説明する。

主なポイント:

- ハードニングはセキュアベースラインを用いて攻撃対象領域を縮小します。
- パッチ管理にはインベントリ、優先順位付け、テスト、展開、検証が必要です。
- 構成管理はシステムを承認済みのベースライン状態に保ちます。
- 変更管理は変更を評価、承認、記録します。
- 集約され、時刻同期され、保護されたログを SIEM へ送ることで検知と調査が可能になります。
:::
