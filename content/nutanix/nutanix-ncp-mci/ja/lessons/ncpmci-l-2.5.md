---
id: ncpmci-l-2.5
exam: nutanix-ncp-mci
exam_version: NCP-MCI 7.5
objective_ids:
- ncpmci-2.5
lang: ja
title: ワークロードを保護する
summary: Flow Network Security のマイクロセグメンテーション、Categories、セキュリティポリシー、監視モードを使い、横方向移動や不正アクセスから VM とアプリを保護します。
scenario: A security team asks you to isolate a three-tier payment application on AHV so compromised web servers cannot scan database ports directly
  or communicate with unrelated development VMs.
origin: ai-draft
sources:
- url: https://www.nutanix.com/products/flow
  title: Nutanix Flow
  checked: 2026-12-18
  expect:
  - flow network security
  - microsegmentation
  - distributed firewall
  - prism central
- url: https://www.nutanix.com/products/ahv
  title: Nutanix AHV
  checked: 2026-12-18
  expect:
  - software-defined firewalls, microsegmentation
  - managed entirely through nutanix prism
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ペネトレーションテストの結果、フラットな VLAN 上で侵害された Web VM がすべてのデータベースサーバーや内部管理サブネットへ到達できることが判明しました。全アプリを別 VLAN と物理ファイアウォール経由へ再設計すると数か月かかります。代わりに Prism Central で Nutanix Flow Network Security を有効化し、Categories でワークロードを分類し、Monitor モードで実通信を観察してから AHV ホスト上で最小権限の分散ファイアウォールポリシーを強制します。
:::

## 知っておくべきこと

### マイクロセグメンテーションと分散ステートフルファイアウォール

従来の境界ファイアウォールはデータセンター出入り（南北通信）を検査しますが、内部 VM 間通信（東西通信）は制限されないことが多くあります。Nutanix Flow Network Security は、全 AHV ホストに組み込まれた分散ステートフルファイアウォールによってアプリ中心のマイクロセグメンテーションを提供します。

適用はハイパーバイザー内の vNIC レイヤーで行われるため、ゲスト内ファイアウォールエージェント、多数の IP ベース ACL、中央物理アプライアンスへのヘアピンルーティングは不要です。VM が別 AHV ホストへライブマイグレーションしても、セキュリティポリシーは保護の空白なしで自動追従します。

### Category ベースのセキュリティポリシー設計

Flow Network Security は Prism Central Categories と密接に連携します。多数の静的 IP アドレスに紐付く脆いルールを書く代わりに、次のような論理 Category を VM に付与します。

- `AppType:Payments`
- `AppTier:Web`、`AppTier:App`、`AppTier:DB`
- `Environment:Production`、`Environment:Development`

一つの Application Security Policy で `AppType:Payments` グループを保護し、`AppTier:Web` への HTTPS（TCP 443）、`Web` から `App` への API ポート、`App` から `DB` への SQL ポートのみを明示許可できます。新しい Web サーバーを同じ Categories で展開すれば、同じルールが即時適用されます。

### Flow Network Security のポリシー種別

Flow は運用目的に応じた複数ポリシー種別を提供します。

- **Application Security Policy:** 特定アプリグループのインバウンド、アプリ内階層間、アウトバウンド通信を制御します。
- **Isolation Policy:** 指定した二つの Category 間の全通信を遮断します（例: `Environment:Development` から `Environment:Production` への通信禁止）。
- **Quarantine Policy:** 侵害が疑われる VM を即座にネットワークから隔離しつつ、調査チーム向けの限定アクセスを残せます。

### Monitor モードと Enforce モード

稼働中の本番アプリで、新規作成したセキュリティポリシーを最初から Enforce モードにしないでください。Flow には二つの運用モードがあります。

- **Monitor モード:** パケットを破棄せず、ポリシーに一致または違反する検出通信フローを記録・可視化します。バックアップエージェントや NTP サーバーなど未文書化の依存関係を確認し、安全に許可ルールを修正できます。
- **Enforce モード:** 明示許可された通信のみを通し、不正接続を実際に遮断します。

本番ポリシーを Enforce モードへ切り替える前に、定期ジョブ（日次バックアップ、バッチ、監視ポーリング）を含め十分な期間 Monitor モードで観察してください。

### ポリシー優先順位と緊急隔離

競合するポリシーの評価順を把握します。Quarantine ポリシーは脅威封じ込めのため即座に優先され、一般的な許可ルールより先に VM を隔離します。Isolation ポリシーも明示設定された場合に一般アプリ内許可より優先されます。ランサムウェア発生時に迅速に隔離でき、かつ日常の変更管理を弱めないよう、Quarantine 適用や Enforce 切り替えの RBAC 権限保持者を文書化します。

コンプライアンス監査で Flow ポリシーを検査する際は、アクティブポリシー一覧を出力し、規制対象の各アプリ層に明示的な Enforce モードルールがあり、トラブル調査で残った広範な `allow any` 例外が放置されていないことを確認します。拒否フローログもアプリ担当者と定期確認し、設定ミスや不正な横方向スキャンを早期発見します。マイクロセグメンテーションを定期パッチ、最小権限 IAM、変更不可バックアップと組み合わせることで、管理対象 AHV クラスター全体で強固な多層防御を実現します。

| Flow ポリシー種別 | 主な目的 | 運用への影響 |
|---|---|---|
| Application Security Policy | 階層間の最小権限ルール | 承認済みのインバウンド、階層間、アウトバウンドのみ許可 |
| Isolation Policy | 環境間の厳格な境界 | 二つの Category グループ間通信を遮断（Prod と Dev など） |
| Quarantine Policy | インシデント封じ込め | 侵害疑い VM を即座に隔離 |
| Monitor モード | 安全なルール検証と発見 | 通信を止めずにフローを観察・記録 |
| Enforce モード | 能動的ゼロトラスト保護 | 未承認フローをホスト vNIC で遮断 |

## 実務での動作

3 層決済アプリ向けにマイクロセグメンテーションを安全に導入する手順です。

1. Prism Central で Flow Network Security が有効かつライセンス済みであり、対象 VM が管理対象 AHV クラスター上にあることを確認します。
2. 対象アプリの全 VM に一貫した Categories（`AppType:Payments` および `Web`/`App`/`DB` の `AppTier`）を付与します。
3. 想定ポート（Web 443、App API、DB ポート）と必須インフラサービス（DNS、NTP、バックアップ、SIEM）の許可ルールを含む Application Security Policy を作成します。
4. 最初は必ず **Monitor モード** でポリシーを適用します。
5. バックアップウィンドウやバッチ実行を含む数日間にわたってフロー可視化マップを観察し、正当な通信漏れを特定・許可します。
6. 計画変更ウィンドウでポリシーを Monitor モードから **Enforce モード** へ切り替えます。
7. アプリ動作を確認し、禁止された横方向通信（Web から DB への直接接続など）が実際に遮断されることを検証します。ベースラインを記録し、アラート時の Quarantine 適用手順を共有します。

### ポリシーを強化する前にフローを確認する

ポリシー確認は証拠に基づく作業です。Monitor モードで見えるフローが、必ず業務上必要とは限りません。送信元と宛先の Category、プロトコル、ポート、時刻、担当サービスをアプリまたは基盤の所有者と確認します。短時間の昼間観測では見つからなくても、週次バックアップ通信は正当な場合があります。Web 層から DB 層への反復通信は、アプリの不具合や広すぎるクライアント設定かもしれません。通信量だけでなく、用途と変更記録で判断します。

提案ポリシーに、週次レポート時間帯だけ Web VM から TCP 5432 の DB サービスへ接続する記録があるとします。文書化されたレポート経路の可能性も、古いジョブや意図しない資格情報の可能性もあります。許可する前に所有者へプロセスを特定してもらい、バッチ予定と時刻を照合し、App 層が要求を仲介する設計か確認します。Web ノードが古いクライアントなら、ルールを広げずそのクライアントを修正します。経路が承認済みなら、送信元 Category、宛先 Category、サービスを適切に限定し、更新したポリシーを再度観察します。

Category の正確さもルール構文と同じように重要です。本番 Category がない VM は正しいポリシーでも保護できず、広すぎる Category の VM は別サービス向けの権限を継承することがあります。適用前に台帳と Prism Central の所属を照合し、新規 VM、復旧用コピー、環境間を移動した VM も含めます。Category 変更の担当者を定め、ラベルを一度きりの移行作業でなくワークロードのライフサイクルに組み込みます。

合意済みの検証計画を伴う変更ウィンドウで Enforce に切り替えます。利用者向け処理、ヘルスチェック、DNS、NTP、バックアップ、監視、管理アクセスを確認します。直前のポリシー状態と切り戻し承認者を明確にします。必要な通信が拒否されたら、イベント詳細から正確な送信元、宛先、サービスを特定します。原因を調査しながら、範囲を絞ってレビューしたルールを追加するか、最後に承認されたモードへ戻して復旧します。広い許可ルールで原因を隠し、無関係な経路を開かないでください。

:::predict Monitor の確認中、Web Category の VM が週次レポート時だけ TCP 5432 で DB に接続しています。サービス所有者はプロセスを特定できず、文書化された設計では DB アクセス元は App 層です。恒久的な Web から DB への許可ルールを追加すべきですか？
いいえ。フローは調査中のままにし、所有者に予期しないクライアントを特定または削除してもらいます。時刻が定期的というだけでは正当な依存関係の証明にならず、文書化された階層設計では DB アクセスは App Category の役割です。所有者が必要な例外を確認し、ポリシー記録上の送信元を修正した場合に限り、範囲を絞ったルールを追加します。
:::

:::warning よくある誤り
- **本番環境で最初から Enforce モードにする。** Monitor モードを省略すると、バックアップエージェント、ログ転送、ディレクトリ参照など未文書化依存が停止しがちです。
- **Categories の代わりに静的 IP アドレスを使う。** IP ベースルールは VM 再構築やサブネット変更で壊れますが、Categories はワークロードに追従します。
- **共有インフラサービスを忘れる。** 通信を絞る前に DNS、NTP、Active Directory、バックアップ、監視経路を明示許可してください。
- **広すぎる Category に無関係なワークロードを入れる。** 汎用タグは意図しない露出や通信遮断を起こします。
- **Flow ポリシーの RBAC を管理しない。** 編集・無効化権限をセキュリティ担当に限定し、誤削除を防ぎます。
:::

:::exam-lens 試験で注目する点
- Flow Network Security がヘアピンやゲストエージェントなしで AHV ホスト上に分散ステートフルファイアウォールを提供する仕組みを説明します。
- Application Security、Isolation、Quarantine 各ポリシーの目的を区別します。
- 依存関係を安全に発見するため、常に Enforce モード前に Monitor モードを推奨します。
- Categories によりセキュリティルールがライブマイグレーションやスケールアウト後も VM に追従する仕組みを理解します。
:::

## まとめ

- Flow Network Security は AHV ホストに分散ステートフルファイアウォールを組み込み、不正な東西移動を防ぎます。
- Categories は脆い IP アドレスではなくワークロード属性へセキュリティポリシーを直接結び付けます。
- 階層間制御に Application Security、環境分離に Isolation、脅威封じ込めに Quarantine を使います。
- すべての本番ポリシーは Enforce モード前に Monitor モードで検証してください。
- 厳格な許可リスト設計では DNS、NTP、バックアップ、監視通信を忘れずに含めます。
