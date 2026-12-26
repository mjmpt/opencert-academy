---
id: vcfarch-l-1.4
exam: vmware-vcf-architect
exam_version: 2V0-13.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-arch-1.4
title: Availability、Manageability、Performance、Recoverability、Security (AMPRS) を区別する
summary: ステークホルダーの非機能要件を AMPRS の 5 つの設計品質へ正確に分類し、VMware Cloud Foundation 9.0 アーキテクチャでのトレードオフを調整します。
scenario: 医療機関が臨床画像、請求、研究の各クラスタを VCF 9.0 へ統合するにあたり、Availability と Recoverability を混同せずに競合する非機能要件を分類するよう依頼しました。
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/10/28/application-versus-infrastructure-level-high-availability-with-vsan-in-vmware-cloud-foundation/
  title: Application Versus Infrastructure-Level High Availability with vSAN in VMware Cloud Foundation
  checked: 2026-12-18
  expect:
  - fault domain
- url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
  title: Why VCF 9.0 Improves IT Operations and Management
  checked: 2026-12-18
  expect:
  - network metrics and properties
  - network operations
- url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
  title: Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads
  checked: 2026-12-18
  expect:
  - unauthorized file changes
  - auto-remediates
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
---

:::brief シナリオ
地域医療機関の設計レビューで、3 人の部門責任者が互いに異なるチケットを提出しました。放射線科ディレクターは、単一のサーバーシャーシやラックが電源を失っても計画外の業務停止を起こさないことを求めています。コンプライアンス責任者は、臨床ワークロード全体での unauthorized file changes の自動検出とロールバックに加え、ランサムウェア事象の後 2 時間以内に患者請求システムを復旧できる検証済みバックアップを要求しています。一方で IT 運用ディレクターは、少人数の夜勤チームが迅速にインシデントを切り分けられるよう、ストレージの健全性とともに network metrics and properties を一覧表示する単一の運用ダッシュボードを求めています。

これらの発言はすべて非機能要件 (NFR) ですが、解決にはまったく異なるアーキテクチャ統制が必要です。VMware Cloud Foundation の設計手法では、すべての NFR を **AMPRS** フレームワーク (**Availability**、**Manageability**、**Performance**、**Recoverability**、**Security**) で分類します。正確に分類することで、適切な統制を設計し、誤った機能への二重投資を避け、経営層にトレードオフを明快に説明できます。
:::

## 知っておくべきこと

### AMPRS の 5 つの設計品質

**Availability (可用性)** は、コンポーネント障害や保守作業が発生してもシステムやサービスにアクセス可能で稼働状態を維持できる度合いを示します。*稼働し続けること* と単一障害点 (SPOF) の排除が焦点です。VCF 9.0 では、vSphere HA、冗長ホストアップリンク、デュアル ToR スイッチ、本番ワークロードを停止させずにホストやラック障害へ耐える vSAN の fault domain 構成などが該当します。目標は稼働率 (例: 99.95% や 99.99%) や耐障害水準 (例: N+1 ホスト障害への耐性) で示されます。

**Manageability (管理性)** は、プラットフォームのライフサイクル全体を通じて、展開、監視、パッチ適用、アップグレード、拡張、運用をどれだけ効率的に行えるかを示します。Day-2 運用、可視性、再現性、人的作業の削減が焦点です。VCF 9.0 では、一元化された fleet 運用、network operations を効率化する network metrics and properties を可視化する統合ダッシュボード、ライフサイクルの自動アップグレード、標準化された命名とタグ付け、手作業のチケットキューを排除する IaC テンプレートが含まれます。

**Performance (性能)** は、通常時およびピーク負荷時にプラットフォームがどれだけ高速かつ予測可能にワークロードを処理できるかを示します。スループット、レイテンシ、IOPS、CPU Ready 時間、メモリ競合、パケットロスが対象です。VCF 9.0 では、NVMe ストレージ階層、CPU オーバーコミット比率、NUMA アライメント、専用 NIC 帯域の割り当て、レイテンシ重視のデータベースをノイジーネイバーから守る QoS ポリシーなどが該当します。

**Recoverability (復旧性)** は、大規模障害、データ破損、サイト停止、サイバーインシデントが *発生した後* に、どれだけ迅速かつ確実にサービスを復元できるかを示します。基準となるのは **RPO** (Recovery Point Objective: 時間で表す最大許容データ損失) と **RTO** (Recovery Time Objective: サービス復旧までの最大許容時間) です。通常のコンポーネント障害中に停止を防ぐ Availability とは異なり、Recoverability は停止がすでに起きた後の復帰に焦点を当て、バックアップ、スナップショット、レプリケーション、オーケストレーションされた DR 計画、テスト済みの復旧手順書を使用します。

**Security (セキュリティ)** は、不正アクセス、改ざん、ポリシー違反からシステムとデータの機密性、完全性、可用性をどれだけ確実に保護できるかを示します。VCF 9.0 では、ID フェデレーションと MFA、最小権限の RBAC、転送時および保存時の暗号化、分離された仮想ネットワーク、マイクロセグメンテーション、証明書ライフサイクル自動化、unauthorized file changes を検出して構成ドリフトを auto-remediate する継続的コンプライアンス強制が含まれます。

### AMPRS の 5 つの品質の比較

| 品質 | 核心となる問い | 主な指標・目標 | 代表的な VCF 9.0 機能 | 要件例 |
| --- | --- | --- | --- | --- |
| Availability | 部品が故障してもサービスは動き続けるか。 | 稼働率 %、N+1/N+2 冗長性、SPOF 排除 | vSphere HA、vSAN fault domain 設計、冗長 NIC/ToR、DRS | 「臨床アプリは 1 ラック全損でも停止せずに継続稼働すること。」 |
| Manageability | 運用・監視・アップグレードはどれだけ容易か。 | MTTR、パッチ時間、運用者対ホスト比率 | 一元的な network operations、network metrics and properties、ライフサイクル自動化、タグ付け | 「運用者は単一コンソールからクラスタとネットワークの健全性を確認できること。」 |
| Performance | 負荷時にどれだけ高速かつ安定して応答するか。 | IOPS、レイテンシ (ms)、スループット (Gbps)、CPU Ready %、パケットロス | vSAN ESA、CPU/メモリサイジング、QoS 制限、25/100 GbE アップリンク | 「請求ピーク時もデータベース書き込みレイテンシを 2 ms 未満に維持すること。」 |
| Recoverability | 災害や破損後にどれだけ迅速・完全に復旧できるか。 | RPO、RTO、バックアップ成功率、DR テスト合格率 | イミュータブルバックアップ、レプリケーション、DR 自動フェイルオーバー、手順書 | 「請求 DB を RPO 15 分以内、RTO 2 時間以内で副サイトへ復旧すること。」 |
| Security | 脅威やドリフトからどれだけ保護されているか。 | 重大 CVE ゼロ、監査指摘数、ドリフト修復時間 | RBAC、MFA、マイクロセグメンテーション、暗号化、unauthorized file changes の自動修復 | 「不正な OS 設定ドリフトを継続的に検出し自動修復すること。」 |

### Availability と Recoverability の違い

実務でも認定試験でも最も混同しやすい組み合わせが **Availability** と **Recoverability** です。次の違いを確実に押さえてください。

- **Availability は障害を回避・隠蔽します**。これにより利用者は中断なし、あるいは最小限の中断で業務を続けられます (例: ラック障害でもストレージクォーラムを落とさないよう 3 つ以上の vSAN fault domain を構成する)。
- **Recoverability は障害や破損の後にサービスを復元します**。Availability では防げないランサムウェア攻撃、誤操作によるデータベース削除、広域停電などが対象です (例: イミュータブルバックアップから正常データをリストアする、または DR オーケストレーションでフェイルオーバーする)。

冗長化や高可用性はバックアップの代わりには **なりません**。管理者が誤って重要テーブルを削除した場合、同期レプリケーションはその削除を数ミリ秒で忠実に複製します。Recoverability は論理エラーや災害から守り、Availability はコンポーネント障害から守ります。

### AMPRS のトレードオフ調整

AMPRS の各品質は互いに引き合うことが多く、1 つの設計判断がある品質を高めながら別の品質に負担をかけます。

- **Security と Manageability**: 厳格なネットワーク分離、踏み台サーバー、手動のファイアウォール承認は影響範囲を縮小します (Security 向上) が、トラブルシューティングやセルフサービス提供を遅くします (Manageability 低下)。自動化と、ドリフトを auto-remediate する継続的コンプライアンス強制を組み合わせると、両方を保ちやすくなります。
- **Security と Performance**: ペイロード検査、強固な暗号化、詳細なパケットログを有効にすると、CPU オーバーヘッドとレイテンシが増加します (Performance 低下)。ハードウェアオフロードや適用範囲の限定で調整します。
- **Availability とコスト・Manageability**: fault domain の追加、2 サイト間レプリケーション、専用待機ハードウェアは稼働率を高めます (Availability 向上) が、設備投資と運用の複雑さが増えます。
- **Recoverability と Performance**: 高頻度のバックアップやスナップショットは RPO を短縮します (Recoverability 向上) が、繁忙時間帯にストレージ IOPS とネットワーク帯域を消費します (Performance 低下)。

## 実務での進め方

VCF 9.0 の設計判断を評価する際は、一貫した影響評価テーブルを使って 5 つの AMPRS 品質すべてに対する影響を評価します。

1. **すべての非機能要件に主な AMPRS 文字を 1 つ割り当てる。** 1 つの要件に 3 つの文字を付けないようにします。「暗号化されたバックアップを 1 時間以内に復旧する」のように 2 つの関心が混在している場合は、Security 要件 (暗号化) と Recoverability 要件 (RTO 1 時間) に分割します。
2. **その文字に対応する具体的な統制を設計する。** `A` は冗長性と fault domain 配置、`M` は統合可視化 (network operations 向けの network metrics and properties を含む) とライフサイクル自動化、`P` はキャパシティサイジングとレイテンシ予算、`R` は RPO/RTO バックアップおよび DR アーキテクチャ、`S` は ID 管理、セグメンテーション、暗号化、ドリフト自動修復に対応付けます。
3. **プラス面とマイナス面の両方の影響を明記する。** 主要な設計判断 (例: vSAN 保存時暗号化の有効化、2 クラスタの統合) ごとに、簡潔な根拠と Availability、Manageability、Performance、Recoverability、Security への影響を記述します。
4. **緩和策の要否を確認する。** 判断が AMPRS に *マイナス* の影響をもたらす場合 (例: 暗号化による性能低下) は、ステークホルダー承認のもとで受容するか、補完的な統制 (例: ハードウェア AES-NI オフロードと CPU 余力確保) を追加します。

:::predict 請求処理クラスタは通常運用で書き込みレイテンシ 2 ms の目標を満たしています。ラックのメンテナンス中にレイテンシが 5 ms に上昇しましたが、ワークロードは稼働を続け、直近のバックアップ復元テストも復旧目標を満たしました。サービスオーナーが報告したのは停止ではなく処理の遅延です。直接失敗している AMPRS 品質はどれですか。また、他の観測結果が分類を変えないのはなぜですか？
測定された書き込みレイテンシが目標の 2 ms を超えているため、直接失敗しているのは Performance です。サービスが稼働していたことと復元テストの成功は、それぞれ別の品質に関する証拠です。参考にはなりますが、メンテナンス中にレイテンシ要件を満たした証明にはなりません。
:::

:::warning よくある誤り
- **高可用性をバックアップの代替とみなす。** ストレッチクラスタや高い耐障害構成でも、ランサムウェア、マルウェア、運用者の誤削除からは守れません。必ず専用の Recoverability 統制を文書化します。
- **コンプライアンスを書類作業だけで済ませる。** 現代の Security 設計では、年次監査チェックリストだけでなく、unauthorized file changes を検出してドリフトを自動修復する継続的な技術統制が必要です。
- **サイジング時に Manageability を軽視する。** ハードウェア費を 5% 削るために過度に最適化したクラスタは、異なるハードウェア構成の混在、タグ標準の欠如、分断された network operations 監視ツールによって切り分け時間を倍増させる恐れがあります。
- **Performance 制限の下流影響を見落とす。** コスト削減のために過度に厳しい QoS 上限や高い CPU オーバーコミット比率を設定すると、フェイルオーバー時に連鎖的なレイテンシスパイクが発生し、Performance の妥協が Availability 障害へ発展します。
:::

メンテナンス中もクラスタが稼働していたため、可用性は保たれたと判断できます。ただし、それだけでは不十分です。可用性はコンポーネント障害時にサービスを使えるかを示します。ここでは応答時間の測定目標が 2 ms で、観測値は 5 ms です。可用性が失敗していなくても Performance 要件には違反しています。

復元テストは重要ですが、別の問いに答える証拠です。復旧目標を満たす復元は、障害後の復旧性を示します。メンテナンス中の遅延原因や、本番トランザクションが応答目標を満たすかは示しません。観測を同じ分類に混ぜると、レビュー資料で誤った合格判定につながります。各観測を別の行に記録し、それぞれの受け入れ証拠に結び付けます。

解決には範囲と測定方法の確認が必要です。2 ms の目標がメンテナンス中にも適用されるか、平均値かパーセンタイル上限かを確認し、同じ測定時間帯とワークロード構成で比較します。しきい値が確認できたら、メンテナンス時の競合や容量動作を調査し、設計または運用上の緩和策を評価します。この証拠だけでは原因を特定できないため、ストレージ、ネットワーク、CPU のいずれかを早まって原因と決めつけません。稼働継続は可用性の証拠、復元結果は復旧性の証拠、レイテンシ超過は担当者を割り当てる Performance 問題として記録します。

:::exam-lens 試験で問われる点
2V0-13.25 試験の `vmware-vcf-arch-1.4` では、要件や設計判断を **A**、**M**、**P**、**R**、**S** のどれかに分類させます。キーワードを確実に覚えてください。

- **Availability**: 稼働率、単一障害点なし、ホスト/ラック障害からの継続、N+1、fault domain、保守中の連続アクセス。
- **Manageability**: 管理の容易さ、単一コンソール、自動パッチ、命名規則の統一、network operations の可視性、network metrics and properties、MTTR 短縮。
- **Performance**: レイテンシ、スループット、IOPS、帯域幅、応答時間、CPU Ready、ノイジーネイバー回避、サイジング余力。
- **Recoverability**: RPO、RTO、バックアップ、リストア、ディザスタリカバリ、フェイルオーバーテスト、データ破損復旧、ランサムウェアからの復元。
- **Security**: RBAC、最小権限、暗号化、MFA、マイクロセグメンテーション、コンプライアンス強制、unauthorized file changes、自動修復、監査ログ。

トレードオフを問う問題では、どの品質が *改善され*、どの品質が *悪影響を受けるか* を正確に読み取ってください。
:::

## まとめ

- **AMPRS** は非機能要件を **Availability**、**Manageability**、**Performance**、**Recoverability**、**Security** の 5 つの設計品質へ分類します。
- **Availability** はコンポーネント障害中もワークロードを動かし続け、**Recoverability** は定義された RPO と RTO の目標に基づき停止や破損後にワークロードとデータを復元します。
- **Manageability** は統合ツール、自動化、明確な network operations 可視性によって運用負荷を下げ、**Performance** は予測可能な速度とレイテンシを保証し、**Security** は機密性、完全性、コンプライアンスを継続的に守ります。
- VCF 9.0 のすべての設計判断では、トレードオフを透明に保つため、AMPRS への影響と補完統制を明示的に文書化します。
