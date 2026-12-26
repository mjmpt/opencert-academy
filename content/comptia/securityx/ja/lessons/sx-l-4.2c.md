---
id: sx-l-4.2c
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-4.2
lang: ja
title: 修正検証、構成ドリフト制御、補完統制
summary: パッチと強化設定が実際に維持されていることを検証し、無許可の構成ドリフトを早期検知し、制約のあるシステム向けに期限付き補完統制を統制します。
origin: ai-draft
sources:
- url: https://www.comptia.org/en-us/certifications/securityx/
  title: CompTIA SecurityX certification page
  checked: 2026-12-22
  expect:
  - SecurityX (V5) exam objectives summary
- url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
  title: NIST SP 800-128, Guide for Security-Focused Configuration Management
  checked: 2026-12-22
  expect:
  - configuration management
- url: https://csrc.nist.gov/glossary/term/compensating_controls
  title: Compensating controls (NIST CSRC glossary)
  checked: 2026-12-22
  expect:
  - compensating
- url: https://www.cisecurity.org/cis-benchmarks
  title: CIS Benchmarks
  checked: 2026-12-22
  expect:
  - CIS Benchmarks
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: NIST SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning
  checked: 2026-12-22
  expect:
  - patch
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
運用チームが四半期ハードニングスプリントで120件の脆弱性チケットをクローズした2週間後、独立監査によって19台の本番サーバーが依然としてベースライン検査に失敗していることが判明しました。複数のサービスは更新済みライブラリを読み込むための再起動が行われておらず、1つのゴールデンVMイメージは古い構成のまま展開されており、規制対象のラボ分析装置は認証を無効にせずに6か月間ベンダーパッチを適用できませんでした。リスククローズの信頼性を保つため、信頼できる修正検証、自動構成ドリフト検知、正式に統制された補完統制を確立する必要があります。
:::

## 知っておくべきこと

### 修正完了の主張に独立検証が必要な理由

修正チケットのクローズはセキュリティ責任の終了ではなく、検証の開始です。デーモンがメモリ上で古いバイナリを実行し続けている場合、コンテナイメージが再ビルド・再デプロイされていない場合、または設定ファイルの構文エラーで再読み込みに失敗した場合、ディスクへソフトウェア更新を入れても稼働中システムは保護されません。同様に、非認証の外部スキャンでは見えるネットワークバナーしか確認できず、脆弱な内部パッケージ、不安全な権限、無効化された監査設定を見落とします。

独立検証では、認証付き再スキャン、構成コンプライアンス検査、ランタイムテレメトリーを使います。露出をクローズと記録する前に3つの条件を確認します。対象にパッチまたは強化設定が存在すること、稼働サービスが新しいアーティファクトで再起動・再デプロイ済みであること、そして今後のオートスケーリングで欠陥を再導入しないよう基本デプロイテンプレート（ゴールデンイメージ、コンテナDockerfile、またはIaCモジュール）に修正が含まれていることです。

### 強化ベースラインと構成ドリフト制御

構成ドリフト（configuration drift）は、緊急トラブルシューティング時の微調整、手動コンソール編集、自動化の失敗、不揃いなソフトウェア更新によって、稼働中システムが承認済みセキュリティベースラインから徐々に乖離するときに起きます。放置すると、ドリフトはサイレントにファイアウォールルールを開放し、TLS暗号設定を緩め、冗長デバッグを再有効化し、ログエージェントを停止させます。

NIST SP 800-128は、CIS Benchmarksなどの認知された標準でセキュリティ重視の構成ベースラインを定義し、承認済み逸脱を文書化し、無許可変更を継続監視することを重視しています。宣言的な望ましい状態ツール（Terraform、Ansible、Kubernetes Admission Policy、クラウド設定ルールなど）を読み取り専用コンプライアンス監査ツールと組み合わせます。可能な限り本番ホストは不変（immutable）として扱い、稼働マシンへ手動修正を加える代わりに検証済みビルドパイプラインからドリフトノードを置き換えます。

ドリフト検知が発報したら、イベントを2つの経路へ振り分けます。ストレージバケットの公開読み取り許可のような禁止された高リスク変更は即時ロールバックまたは是正へ、承認済みの緊急変更はコードリポジトリが現実と一致するよう変更管理照合へ回します。

### 説明可能な補完統制の設計

恒久パッチ適用やアーキテクチャ置換が直ちに不可能な場合があります。レガシーなOT（制御技術）、医療分析装置、ベンダーロックされた機器、認定済み決済端末では、無許可の変更が制限されることが多くあります。そのような場合、補完統制（compensating control）は、同じ脅威経路に対して同等の保護を達成する代替の技術的または運用的安全策によってリスクを低減します。

監査人やリスク委員会へ説明可能であるために、すべての補完統制は5つの基準を満たす必要があります。第1に、一般的な安心材料ではなく、緩和対象となる具体的な露出へ直接対処すること。第2に、ログやテスト証拠で独立検証できること。第3に、残留リスク計算とともにリスク台帳へ正式文書化されていること。第4に、経営層の承認と責任者氏名が紐付いていること。第5に、機器置換やベンダーアップグレードなどの長期修正計画とともに明示的な有効期限または見直し日を含むことです。

一般的な技術的補完統制には、許可されたピアホストのみに通信を制限するマイクロセグメンテーション、リバースプロキシやWAFによる仮想パッチ、厳格なIDゲート付き踏み台ホスト、読み取り専用のアプリケーション許可リスト、任意機能の無効化、迅速な封じ込めプレイブックを伴うSIEM監視強化があります。

### 修正クローズと統制オプションの比較

| メカニズム | 主な目的 | 最適な適用場面 | 残留リスクの考慮点 |
|---|---|---|---|
| 認証付き再スキャン | 脆弱パッケージや不備設定が存在しないことの確認 | パッチ・ハードニングチケットのクローズ時 | 有効な資格情報と再起動済みサービスが必要 |
| 不変イメージ再ビルド | 将来のデプロイが修正を確実に引き継ぐこと | コンテナ、クラウドオートスケーリング、VM | 古い稼働インスタンスは置換まで残存 |
| 宣言的ドリフト制御 | ベースラインからの乖離の検知と差し戻し | クラウドポリシー、サーバー、Kubernetes | 未マージのコンソール修正がドリフトを再発させる |
| 仮想パッチ（WAF/IPS） | 対象到達前に危険リクエストをフィルタリング | パッチ検証中の緊急緩和 | ソフトウェアの根本欠陥は残存 |
| ネットワークマイクロセグメンテーション | 到達可能ピアと横展開の制限 | レガシーOT、医療機器、EOL機器 | 許可済みピア経由のリスクは残る |
| 文書化リスク例外 | 統制下で一時的受容を追跡 | 技術修正や統制が不可能な場合 | 経営層承認と期限見直しが必須 |

## 実務での進め方

エンジニアリングチームは、手動チケットクローズを、ホストベースライン、イメージパイプライン、補完統制追跡にまたがる自動検証とドリフト照合ワークフローへ置き換えます。

まず変更ウィンドウ中のLinuxパッケージ更新後、稼働サービスが古い共有ライブラリを参照し続けていないか、あるいは計画的再起動が必要かを確認し、続いて強化ベースラインに対する認証付きコンプライアンススキャンを起動します。

```sh
# Confirm updated package version and active service start time
rpm -q openssl
systemctl show nginx --property=ActiveEnterTimestamp,MainPID

# Verify SSH daemon configuration against effective runtime parameters
sshd -T | grep -E '^(permitrootlogin|passwordauthentication|maxauthtries) '
```

第2に、四半期監査ではなく数分以内にクラウドストレージやファイアウォールのドリフトを捉えるため、プラットフォームチームはCI/CDおよび継続コンプライアンスジョブ内に宣言的なOPA（Open Policy Agent）Regoポリシーチェックを配置します。このルールは暗号化の省略、公開アクセス有効化、TLS最小要件違反の設定を拒否します。

```rego
package security.storage

deny[msg] {
  input.resource_type == "object_bucket"
  input.public_read == true
  msg := sprintf("Bucket %s must not allow public read access", [input.name])
}

deny[msg] {
  input.resource_type == "object_bucket"
  input.encryption_enabled == false
  msg := sprintf("Bucket %s must enable encryption at rest", [input.name])
}
```

第3に、6か月間ベンダーファームウェア更新を受け入れられない規制対象のラボ分析装置について、セキュリティチームは具体的な検証指標と厳格な見直し日を付けた正式な補完統制記録をリスク台帳に文書化します。

```yaml
exception_id: rc-2026-0084
asset_id: lab-analyzer-07
exposure_summary: "Vendor firmware frozen pending medical recertification"
residual_risk: medium
compensating_controls:
  - type: network_segmentation
    detail: "Isolated VLAN permitting TCP 443 only to lab-broker-01"
    verification_source: "firewall-flow-baseline"
  - type: enhanced_monitoring
    detail: "Real-time alert on any unauthorized peer or outbound DNS attempt"
    verification_source: "siem-rule-lab-isolation"
  - type: physical_and_usb
    detail: "Physical port locks and removable media disabled"
owner: clinical-engineering-director
approved_by: ciso-risk-committee
created: 2026-12-22
expires: 2027-06-22
remediation_plan: "Deploy vendor-certified firmware release v4.2 in Q2 2027"
```

30日ごとに自動ジョブが隔離ファイアウォールルールの有効性と未変更状態を検証します。ドリフトでルールが変更された場合は緊急アラートが自動起票されるため、補完統制がサイレントに劣化することはありません。

:::predict パッチダッシュボードではサーバー`acct-17`への適用が成功と表示されていますが、新しい認証済みインベントリでは古いパッケージバージョンが引き続き報告されています。構成管理でも必要なサービス設定が夜間に2回元へ戻っています。修復は完了していますか？
いいえ。ダッシュボード上の成功だけでは修復を確認できません。認証済みインベントリで実際のパッケージバージョンを再確認し、設定を戻す構成管理ジョブの所有者と変更履歴を調べます。承認済みの修正を再適用し、再起動や依存関係など必要な条件を満たした後、独立した検証を行います。技術的な確認と証拠を記録するまで、チケットを完了扱いにしません。
:::

:::warning よくある誤り
- 影響を受けるデーモンを再起動したりランタイム状態を確認したりせず、パッケージインストールの成功だけで脆弱性チケットをクローズすること。常にパッチ適用とサービス再読み込み確認および認証付き再スキャンをセットで行います。
- ゴールデンイメージやコンテナDockerfileを変更せず、稼働中インスタンスだけに手動パッチを当てること。将来のオートスケーリングや再ビルドで修正済みの露出が直ちに再発します。
- 補完統制が脆弱性を恒久的に消去すると考えること。補完統制は一時的に可能性または影響を低減するものであり、積極監視と将来の恒久修正が依然として必要です。
- 汎用ファイアウォールやアンチウイルス製品のような幅広いセキュリティツールを、無関係な欠陥の未文書化補完統制として扱うこと。各統制を具体的な露出経路へ直接対応付けます。
- 有効期限や検証要件のない恒久的な例外を許可すること。すべての例外を見直しカレンダーと経営層承認へ結び付けます。
- 望ましい状態コードリポジトリを更新せずに緊急コンソールホットフィックスを適用し、自動デプロイパイプラインが修正を差し戻したり隠れたドリフトを生んだりすること。
:::

:::exam-lens 試験のポイント
- 認証付き再スキャン、サービス再起動確認、ゴールデンイメージまたはIaCパイプライン更新を用いて修正を完全に検証します。
- 構成ドリフト、ベースライン強化標準（CIS Benchmarksなど）、宣言的な望ましい状態強制の役割を説明します。
- 提案された補完統制が、パッチ適用不可またはレガシー資産上の特定露出を適切に緩和するかを評価します。
- 所有者、残留リスク、経営層承認、監視、有効期限など、補完統制と例外に対するガバナンス要件を適用します。
- 仮想パッチや隔離といった一時的緩和と、恒久修正を区別します。
:::

## まとめ

- 修正は、メモリ上で有効であり、認証付きテストで確認され、ビルドテンプレートにも永続化されている場合にのみ検証完了とみなします。
- 構成ドリフトはセキュリティ姿勢をサイレントに悪化させます。強化ベースライン、不変再ビルド、継続的な望ましい状態検査が最も効果的です。
- 補完統制は即時パッチが不可能な制約付きレガシー/規制対象システムを保護しますが、リスク経路への適合と積極監視が条件です。
- すべての例外に、正式文書化、残留リスク受容、責任者、経営層承認、必須の有効期限が必要です。
- 補完統制の継続監視により、恒久置換の前に一時的安全策がサイレントに機能停止することを防ぎます。
