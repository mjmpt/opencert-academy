---
id: ocif-l-1.1
exam: oracle-1z0-1085-26
lang: ja
title: "OCI Distributed Cloud の概要: パブリック、Dedicated、Alloy、および Multicloud"
summary: "パブリッククラウドリージョン、OCI Dedicated Region、Oracle Alloy、およびネイティブ Multicloud インターコネクトを含む Oracle の Distributed Cloud ポートフォリオを理解します。"
---

:::brief 全社拡張計画ミーティング
あるグローバル製造グループは、欧州の自社施設で稼働する ERP データベース、Microsoft Azure 上でホストされている顧客向けポータル、そして迅速な弾力性を必要とする分析パイプラインを運用しています。各国の銀行規制により機密性の高い給与データは国内にとどめる必要がある一方、エンジニアリングチームはすべての環境で一貫した API と課金体系を求めています。Oracle Cloud Infrastructure (OCI) は、すべてのワークロードを単一のパブリックデータセンターへ集約するのではなく、Distributed Cloud 戦略によってこの分散要件に対応します。
:::

## OCI Distributed Cloud とは

従来のクラウド導入では、ベンダーの共有パブリックデータセンターへワークロードを移行するか、まったく異なる管理ツールを用いて独立したプライベートハードウェアを維持するかの二択になりがちでした。**OCI Distributed Cloud** は、OCI のクラウドサービス、コントロールプレーン、API、および料金体系を複数のデプロイ形態にわたって提供することで、その二択の制約を解消します。機能を削減したエッジアプライアンスを提供するのではなく、Oracle パブリックリージョン、顧客所有のデータセンター、パートナー運営施設、および他社ハイパースケーラーのクラウドの内部に、同一の OCI サービススタックを配置します。

1Z0-1085-26 試験に向けて、Distributed Cloud は次の 4 つの主要なデプロイの柱で構成されます。

1. **Public Cloud**: 一般的なワークロードや規制対象ワークロード向けに世界中で運用されている、Oracle 所有の商用、政府向け、および EU ソブリンリージョンです。
2. **Dedicated Cloud**: **OCI Dedicated Region** および **Oracle Alloy** により、顧客またはパートナー自身のデータセンター内部に完全な OCI リージョンを構築します。
3. **Hybrid Cloud**: オンプレミスに物理配置されながら Oracle によって管理される **Oracle Exadata Cloud@Customer** および **Compute Cloud@Customer** を使って、既存のデータセンターへ OCI 機能を拡張します。
4. **Multicloud**: **Microsoft Azure**、**Google Cloud**、および **Amazon Web Services (AWS)** のデータセンター内部に直接構築された、ネイティブかつ低遅延のデータベースおよびネットワーク統合です。

どの柱を選択しても、共通の OCI Identity and Access Management (IAM) パターン、Terraform 自動化、および統合された Oracle Universal Credits やクラウド課金の原則が適用されます。データベースを国内や他社クラウドプロバイダーのデータセンター内にとどめる必要があっても、運用ランブックを書き直す必要はありません。

## パブリッククラウド、政府向け、およびソブリンリージョン

**OCI Public Cloud** は、多くの組織にとって標準的な出発点です。Oracle が世界数十カ所の都市圏で物理データセンターを構築、保護、電力供給、保守します。顧客は仮想マシン、ベアメタルサーバー、オブジェクトストレージ、およびマネージドデータベースを従量課金またはコミット契約でオンデマンドにプロビジョニングし、厳格な論理分離とハードウェア分離を通じて共有マルチテナントインフラを利用します。

パブリッククラウドの基盤内には、厳格なコンプライアンス要件向けに分離された専用レルムも用意されています。

- **Government Cloud**: 米国および英国の公共機関と承認済み防衛関連企業向けに、物理的および論理的に分離されたリージョンです。利用には資格審査が必要であり、FedRAMP High や DoD Impact Levels などのフレームワークに適合した認証済み要員が運用を担当します。
- **Oracle EU Sovereign Cloud**: マドリードやフランクフルトなど欧州連合域内に厳格に配置され、EU 拠点の法人および要員によって運営されるリージョンです。顧客データと運用メタデータは EU 域内にとどまり、厳格な GDPR や欧州データ主権ポリシーを満たすとともに、Oracle の商用グローバルレルムから完全に分離されています。

Government リージョンや EU Sovereign リージョンはコントロールプレーンとネットワークを商用パブリックレルムから分離していますが、開発者は同一の OCI Console レイアウト、REST API、および CLI コマンドで操作できます。

## OCI Dedicated Region と Oracle Alloy

工場設備への超低遅延要件、国内データ保持法、またはデータ分類ポリシーなどの理由から、共有パブリックデータセンターに基幹ワークロードを置けない企業や通信事業者も存在します。**OCI Dedicated Region** は、顧客が選択したデータセンター内部に独立した完全な OCI クラウドリージョンを直接設置することでこの課題を解決します。

OCI Dedicated Region の特徴は次のとおりです。

- 顧客は物理的なデータセンターのスペース、電源、および冷却設備を所有または賃借します。
- Oracle はクラウドハードウェアとコントロールプレーンを所有、設置、監視、パッチ適用、およびリモート運用するマネージドサービスとして提供します。
- 顧客は他の顧客テナンシとリソースを一切共有せずに、Autonomous Database や Exadata を含む 100 以上の OCI パブリッククラウドサービスのフルカタログを利用できます。
- すべてのデータを顧客の物理境界内に 100% 保持したまま、同じ建物内のレガシーメインフレームや製造装置に対してサブミリ秒のローカル遅延を実現します。

**Oracle Alloy** は、専用リージョンのアーキテクチャを**サービスプロバイダー、システムインテグレーター、およびクラウドパートナー**向けにさらに拡張したモデルです。パートナーは自身のデータセンターに OCI インフラを導入し、自らがクラウドプロバイダーとなります。自社内部のワークロード専用に OCI を利用する Dedicated Region とは異なり、Alloy パートナーは次のことが可能です。

- 配下のエンド顧客向けに、クラウドコンソールのブランディング、サポート階層、および商用料金をカスタマイズする。
- ネイティブの OCI サービス上に、特定業界向けソフトウェアやソブリンコンプライアンス認証をバンドルする。
- Oracle が基盤となるクラウドソフトウェアスタックとハードウェアのライフサイクル更新を提供する一方で、パートナー自身が顧客への請求、データレジデンシー、および運用ガバナンスをローカルで管理する。

| Distributed Cloud サービス | 物理的な配置場所 | ハードウェアとコントロールプレーンの運用者 | サービス利用者 |
|---|---|---|---|
| **OCI Public Cloud** | Oracle 商用データセンター | Oracle | 一般のパブリッククラウド顧客 (マルチテナント) |
| **EU Sovereign Cloud** | Oracle EU 分離データセンター | Oracle EU 法人および要員 | 厳格な EU データレジデンシーを必要とする組織 |
| **OCI Dedicated Region** | 顧客データセンター | Oracle (マネージドクラウドサービス) | 単一企業の顧客 (シングルテナント) |
| **Oracle Alloy** | パートナーデータセンター | パートナー (Oracle インフラスタックを使用) | パートナーの配下顧客 |
| **Exadata Cloud@Customer** | 顧客データセンター | Oracle (データベースハードウェアのみ、完全なリージョンではない) | オンプレミスで Exadata を必要とする単一企業 |

:::exam-lens Dedicated Region と Exadata Cloud@Customer の違い
試験問題では、**OCI Dedicated Region** と **Oracle Exadata Cloud@Customer** の違いが頻繁に問われます。企業がコントロールプレーンにパブリック OCI リージョンを使いつつ、オンプレミスでマネージド Oracle Database と Exadata の性能だけを求めている場合は **Exadata Cloud@Customer** を選択します。一方で、コンピュート、VCN、オブジェクトストレージ、Kubernetes、データベースを含む OCI のフルサービスカタログとクラウドコントロールプレーン全体を自社データセンター内に保持する必要がある場合は、**OCI Dedicated Region** を選択します。
:::

## Azure、Google Cloud、および AWS との Multicloud 統合

多くの企業は、Microsoft Azure、Google Cloud、または AWS 上でアプリケーション層を稼働させながら、Real Application Clusters (RAC)、Exadata の性能、Autonomous Database の自動化といった Oracle Database の機能を活用しています。クラウドプロバイダー間でパブリックインターネット経由でデータベースクエリを転送すると、高遅延、セキュリティリスク、予測しにくいエグレス課金が発生します。

Oracle は **OCI Multicloud** によってこの問題に対応しており、主に次の 2 つのパターンがあります。

1. **Oracle Database@Azure、Oracle Database@Google Cloud、および Oracle Database@AWS**: Oracle がパートナーハイパースケーラーのデータセンター内部に OCI Exadata および Autonomous Database のハードウェアを物理的にコロケーション配置します。アプリケーションは Azure、Google Cloud、または AWS の仮想ネットワーク上でネイティブに稼働し、データセンター内のローカルファブリック経由でほぼゼロに近いネットワーク遅延で Oracle Database に接続します。データベースの管理や調達も、パートナー側クラウドのマーケットプレイス、統合請求、および IAM 連携を通じて行います。
2. **OCI-Azure Interconnect**: Oracle FastConnect と Azure ExpressRoute を介して、OCI リージョンと近隣の Microsoft Azure リージョンを専用のプライベート低遅延ネットワークリンクで接続します。アプリケーション層を Azure に残したまま、広範な OCI コンピュートや分析サービスをペアとなる OCI リージョンで稼働させる構成を、パブリックインターネットを経由せずに実現できます。

:::predict 欧州の金融規制当局から、顧客アカウント記録、サポートチケットのメタデータ、およびクラウドコントロールプレーン API のすべてを欧州連合域内に物理的に保持し、EU 居住のスタッフのみが運用するよう求められました。ただし、自社データセンターの構築は行わない方針です。どのデプロイオプションが最適ですか。
**Oracle EU Sovereign Cloud** が最適です。EU 域内の Oracle 管理データセンターで稼働し、商用レルムからコントロールプレーンを分離し、EU 拠点の法人および要員によって運用されるため、オンプレミスの Dedicated Region に伴う設備投資や施設契約を回避しながら要件を満たせます。
:::

## ハイブリッドクラウド拡張と適切な配置形態の選定

完全な Dedicated Region に加えて、**Oracle Compute Cloud@Customer** は、OCI API と互換性のあるローカル仮想マシンを必要とする遠隔拠点、防衛拠点、またはエッジ工場へ、ラック単位の OCI Compute、Block Storage、および File Storage を提供します。Compute Cloud@Customer と Exadata Cloud@Customer はいずれも (非接続型の構成が求められない限り) OCI パブリックリージョンをリモートコントロールプレーンとして利用するため、完全な Dedicated Region へ投資する前にオンプレミスから小規模に始めることができます。

:::warning Alloy と Dedicated Region を混同しないこと
**OCI Dedicated Region** と **Oracle Alloy** はどちらも Oracle のパブリックデータセンター外に完全な OCI インフラをデプロイします。判断の決め手は**誰がクラウドを販売しブランド化するか**です。自社の社内事業部門向けにプライベートクラウドを構築する企業は **OCI Dedicated Region** を使用します。外部の顧客に対して自社ブランドのクラウドサービスを再販する通信事業者、システムインテグレーター、または地域ホスティングパートナーは **Oracle Alloy** を使用します。
:::

`ocif-1.1` のアーキテクチャシナリオを検討する際は、要件をデプロイ形態へ直接対応付けてください。

- **最大の弾力性と最小の導入ハードル**: OCI Public Cloud。
- **米国または英国の機密区分および連邦政府要件**: OCI Government Cloud。
- **Oracle 施設上での厳格な欧州連合データ主権**: Oracle EU Sovereign Cloud。
- **企業自身の施設内における完全な OCI リージョン**: OCI Dedicated Region。
- **パートナーブランドによる地域クラウド再販**: Oracle Alloy。
- **Azure、Google Cloud、または AWS 内部での Oracle Exadata または Autonomous Database**: OCI Multicloud (`Oracle Database@Azure`、`@Google Cloud`、または `@AWS`)。
- **ローカルの完全なクラウドリージョンなしでのオンプレミス Oracle Database 性能**: Exadata Cloud@Customer。

Oracle が物理ハードウェアの配置場所と API の一貫性をどのように切り分けているかを理解しておけば、試験当日の Distributed Cloud に関する設問にも迷わず解答できます。
