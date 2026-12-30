---
id: ocif-l-1.1b
exam: oracle-1z0-1085-26
lang: ja
title: "パブリック、ソブリン、専用、および Multicloud オプションの比較"
summary: "OCI Public Cloud、EU Sovereign Cloud、Dedicated Region、Oracle Alloy、および Multicloud におけるコンプライアンス、遅延、運用管理、請求のトレードオフを評価します。"
---

:::brief マルチリージョンアーキテクチャ審査会
あるヘルスケア SaaS ベンダーが、海外展開に向けて 3 つの製品ティアを準備しています。主力の分析プラットフォームは最小限の初期投資で弾力的な GPU コンピュートを必要とし、ドイツの病院向けモジュールは EU 域内のみの運用要員とメタデータ保存を保証する必要があり、北米の請求エンジンはすでに Microsoft Azure AKS クラスタ上で稼働しており低遅延での Oracle Exadata アクセスを求めています。1 つの画一的なデプロイモデルを選ぶと、これら 3 つの要件のうち少なくとも 2 つを満たせません。
:::

## Distributed Cloud モデル間の判断基準

アーキテクトが **OCI Distributed Cloud** のオプションを評価する際、すべてのオプションが同一の OCI コントロールプレーンアーキテクチャ上で動作するため、サービスの技術機能自体は似通って見えます。実際の違いは次の **5 つの運用およびガバナンス基準**に集約されます。

1. **データレジデンシーと主権**: 法律や社内規定により、ユーザーデータやコントロールプレーンのメタデータの保管場所、あるいは物理サーバーに触れられる要員が制限されているか。
2. **最小コミットメントと導入規模**: 従量課金の弾力的な消費から始められるか、それとも専用ハードウェアラックと複数年のキャパシティ契約が必要か。
3. **運用オーナーシップ**: Oracle がすべてを管理するか、Oracle が顧客の建物内でハードウェアを管理するか、あるいはパートナーが顧客関係とブランディングを保有するか。
4. **既存システムとのネットワーク遅延**: クラウドのワークロードをレガシーメインフレームと同じ部屋に置く必要があるか、あるいは他社ハイパースケーラーのデータセンター内部に置く必要があるか。
5. **調達と請求**: Oracle Universal Credits による直接契約、パートナー契約、または Azure、Google Cloud、AWS マーケットプレイス内での統合請求のいずれを望むか。

すべてのシナリオをこれら 5 つの軸で評価することで、パブリッククラウド向けのワークロードを過剰設計したり、コンプライアンス要件を過小評価したりする失敗を防げます。

## Public Cloud と Sovereign Cloud の比較

多くの新規クラウドプロジェクトは **OCI Public Cloud** から始まります。ハードウェアのリードタイムがゼロで、最小ラック要件もなく、世界数十カ所の都市圏リージョンで 100 以上のサービスへ即座にアクセスできるためです。パブリッククラウドでは、Oracle の Free Tier、Pay As You Go 課金、およびグローバルネットワーキングバックボーンをフルに活用できます。

これに対して、**Oracle EU Sovereign Cloud** と **OCI Government Cloud** は、物理的な設置場所と運用要員の両方を厳格に制限します。

- **コントロールプレーンの分離**: 商用 OCI Console のログインや商用 IAM レルムからは、EU Sovereign Cloud や Government Cloud のレルム内のリソースを参照したり管理したりできません。
- **要員と法的な境界**: 審査済みの域内スタッフまたはセキュリティクリアランスを持つ要員のみが物理インフラを運用し、サポートチケットに対応します。
- **コンプライアンス整合**: 個別のインフラホスティング契約を独自に結ぶ代わりに、Oracle のソブリンまたは政府向けコンプライアンス体制をそのまま継承できます。

一般的な商用リージョンで自国のデータレジデンシー規則を満たせる場合は Public Cloud を選択してください。厳格なレルム分離や現地運用者の国籍・クリアランス要件が法規や規制ポリシーで義務付けられている場合にのみ、EU Sovereign Cloud または Government Cloud へ移行します。

## Dedicated Region、Alloy、および Cloud@Customer の比較

OCI パブリックリージョンが存在しない特定の企業データセンターや国の外部へワークロードを出せない場合、3 つのオンプレミスまたはパートナーホスト型モデルが選択肢となります。それぞれの適用境界を理解しておくことが重要です。

| 比較項目 | OCI Dedicated Region | Oracle Alloy | Exadata Cloud@Customer | Compute Cloud@Customer |
|---|---|---|---|---|
| **コントロールプレーンの場所** | 顧客データセンター内部 | パートナーデータセンター内部 | OCI Public Region (リモート) | OCI Public Region (リモート) |
| **サービスの網羅性** | OCI フルサービスカタログ | OCI フルサービスカタログ | Oracle Database と Exadata のみ | OCI Compute、Block、および File Storage |
| **ブランディングと再販** | Oracle ブランド、社内利用 | パートナーブランド、外部再販 | Oracle ブランド、社内利用 | Oracle ブランド、社内利用 |
| **主な購入者** | 大企業または政府機関 | サービスプロバイダー、通信事業者、SIer | データベース中心の企業 | エッジや遠隔拠点のコンピュートチーム |
| **初期設置規模** | 専用リージョン一式のラック | パートナーリージョン一式のラック | Exadata ラック単位 | モジュラーラック単位 |

**OCI Dedicated Region** と **Cloud@Customer** の運用上のトレードオフに注目してください。

- **OCI Dedicated Region** はクラウドコントロールプレーン全体をローカルに保持します。外部インターネット回線が切断されても、ローカルの API 呼び出し、IAM 評価、プロビジョニングは境界内で継続動作します。ただし、完全なクラウドリージョンを成立させるための十分なデータセンタースペース、電源、冷却設備、およびコミット利用額が必要です。
- **Exadata Cloud@Customer** および **Compute Cloud@Customer** は、管理コントロールプレーンを近隣の OCI Public Cloud リージョンに置くため、はるかに小さい設置規模で建物内に特化型ハードウェアサービスを提供できます。

:::exam-lens Cloud@Customer では不十分なケースの見極め
シナリオに「**クラウドのコントロールプレーン通信が建物の外へ一切出てはならない**」または「**自社データセンター内で Autonomous Database と OCI Object Storage および Kubernetes の両方が必要**」と記載されている場合、`Exadata Cloud@Customer` は要件を満たせません。ローカルの完全な OCI コントロールプレーンとフルサービスカタログを提供できるのは、**OCI Dedicated Region** (またはパートナーの **Oracle Alloy** リージョン) のみです。
:::

## Multicloud データベースモデルとインターコネクトモデルの比較

マルチクラウド環境では、一夜にして AWS、Azure、または Google Cloud からすべてのアプリケーションを移行することはまれです。多くの場合、既存アプリケーションのすぐ近くに Oracle データベース機能を配置したいという要望が生じます。OCI はクラウド間を橋渡しする 2 つの明確な手段を提供しています。

1. **コロケーション配置型データベースサービス (`Oracle Database@Azure`、`Oracle Database@Google Cloud`、`Oracle Database@AWS`)**:
   - Exadata または Autonomous Database のハードウェアが、パートナー側クラウドのデータセンター建屋内部に物理的に設置されます。
   - 遅延はデータセンター内と同等 (通常 2 ミリ秒未満) になるため、通信頻度の高い ERP や財務アプリをクエリの書き換えなしで Azure、Google Cloud、または AWS 上に維持できます。
   - 請求およびプロビジョニングはホスト側クラウドのポータルとマーケットプレイスに統合され、既存のクラウド利用コミットメント枠にも算入されます。
2. **プライベートインターコネクト (`OCI-Azure Interconnect` または FastConnect パートナーリンク)**:
   - アプリケーションは Azure (または他社クラウド) に残し、より広範な OCI サービス (OCI Compute、AI インフラ、Object Storage など) を専用ファイバーで接続された OCI リージョンで実行します。
   - 遅延はコロケーション配置よりわずかに大きくなります (同一都市圏内のデータセンター間通信) が、パブリックインターネット経路を完全に回避でき、インターネット VPN と比較してクラウド間のエグレスコストを抑えられます。

| Multicloud 要件 | 最適な OCI 選択肢 | 適合する理由 |
|---|---|---|
| 既存の Azure VM が同一施設内で Exadata RAC を必要とする | **Oracle Database@Azure** | Azure データセンター内にハードウェアが配置され、Azure で統合請求される |
| 既存の Google Cloud GKE クラスタが Autonomous Database を必要とする | **Oracle Database@Google Cloud** | ネイティブな GCP ネットワーキングとマーケットプレイス調達に対応する |
| 既存の AWS ワークロードが AWS 内で Oracle Exadata を必要とする | **Oracle Database@AWS** | 直接の VPC アタッチメントと AWS Marketplace 請求に対応する |
| Azure Web 層が OCI GPU コンピュートとプライベート通信する必要がある | **OCI-Azure Interconnect** | リージョン間を FastConnect と ExpressRoute のプライベートブリッジで接続する |

:::predict ある地域の通信事業者が、自社ブランド名で国内向けのソブリンクラウドを構築し、地元のスタートアップ企業へ現地通貨で請求し、クラウドオーケストレーションソフトウェアをゼロから開発せずに OCI Compute、Kubernetes、および Autonomous Database を提供したいと考えています。どのモデルが適合しますか。
**Oracle Alloy** が適合します。パートナーは自身のデータセンター内で OCI クラウドインフラを運用し、独自のブランディングと料金体系を適用して、配下の顧客へ OCI サービスを直接販売できます。
:::

## 対話型判断ラボ: Distributed Cloud モデルの選定

以下のアーキテクチャ審査チケットに沿って、各ワークロード要件を過剰プロビジョニングせずに満たす適切な OCI Distributed Cloud オプションを選択してください。

```oca-lab
{
  "id": "ocif-l-1-1b-distributed-cloud-branch",
  "type": "branch",
  "title": "要件に合った OCI Distributed Cloud モデルの選定",
  "prompt": "3 つの国際デプロイチケットを確認し、過剰構成にならずに各制約を満たす OCI Distributed Cloud オプションを選択してください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "start": "ticket1",
  "nodes": {
    "ticket1": {
      "prompt": "チケット 1: ドイツの病院向けソフトウェアチームが、データセンターを自社保有することなく従量課金の弾力性を維持したまま、厳格な EU データレジデンシーと EU 居住の運用要員を求めています。",
      "choices": [
        {
          "label": "Oracle EU Sovereign Cloud にデプロイする",
          "next": "ticket2",
          "verdict": "best",
          "outcome": "プライベートハードウェアなしで EU レジデンシーと要員要件を満たす",
          "explain": "Oracle EU Sovereign Cloud は、EU 拠点の法人および要員が運用する EU データセンター内にデータとメタデータを分離します。"
        },
        {
          "label": "商用コロケーション施設に OCI Dedicated Region を構築する",
          "next": "ticket2",
          "verdict": "avoid",
          "outcome": "SaaS チームにとって不要なデータセンター契約になる",
          "explain": "Dedicated Region では、大規模なキャパシティ契約を伴う物理クラウドリージョンインフラを自社施設内に設置する必要があります。"
        },
        {
          "label": "フランクフルトの商用 OCI Public Cloud リージョンにデプロイする",
          "next": "ticket2",
          "verdict": "avoid",
          "outcome": "厳格な EU 限定の法的および運用者分離を満たせない",
          "explain": "商用パブリックリージョンはソブリン EU レルムを提供するのではなく、グローバルなコントロールプレーンとグローバルサポート要員を共有します。"
        }
      ]
    },
    "ticket2": {
      "prompt": "チケット 2: 北米の請求アプリが Azure AKS 上で稼働しており、統合された Azure 請求のもとで Oracle Exadata への 2 ms 未満のアクセスを必要としています。",
      "choices": [
        {
          "label": "Azure データセンター内部に Oracle Database@Azure をプロビジョニングする",
          "next": "ticket3",
          "verdict": "best",
          "outcome": "ネイティブな Azure ネットワーキングと請求を備えたコロケーション Exadata",
          "explain": "Oracle Database@Azure は Azure データセンター内部で直接 OCI Exadata インフラを実行し、Azure 経由で課金します。"
        },
        {
          "label": "パブリックインターネット上の IPsec VPN で Azure と OCI を接続する",
          "next": "ticket3",
          "verdict": "avoid",
          "outcome": "高遅延とインターネットエグレス課金が発生する",
          "explain": "インターネット VPN は予測不可能な遅延を招き、ネイティブな Azure マーケットプレイス統合も利用できません。"
        },
        {
          "label": "本社オフィスに Exadata Cloud@Customer を設置する",
          "next": "ticket3",
          "verdict": "avoid",
          "outcome": "Azure AKS との物理的距離が増えてしまう",
          "explain": "オンプレミスの Exadata は Azure データセンターの外に配置されるため、AKS クラスタとの間の遅延が増加します。"
        }
      ]
    },
    "ticket3": {
      "prompt": "チケット 3: 国内の通信事業者が、自社のデータセンターから地元企業顧客向けに自社ブランドのクラウドコンピュートとデータベースを再販したいと考えています。",
      "choices": [
        {
          "label": "Oracle Alloy を採用する",
          "verdict": "best",
          "outcome": "パートナー運用かつホワイトラベル化されたクラウドサービスの再販",
          "explain": "Oracle Alloy を使用すると、パートナーは自社データセンターで完全な OCI プラットフォームを稼働させながら、ブランディング、パッケージ、請求をカスタマイズできます。"
        },
        {
          "label": "OCI Dedicated Region を発注する",
          "verdict": "avoid",
          "outcome": "単一企業の社内利用のみに制限される",
          "explain": "Dedicated Region はホワイトラベルのパートナー再販プラットフォームではなく、1 つの組織向けの Oracle マネージドプライベートクラウドを提供します。"
        },
        {
          "label": "Compute Cloud@Customer をデプロイする",
          "verdict": "avoid",
          "outcome": "フルカタログ、ローカルコントロールプレーン、および再販ツールが欠けている",
          "explain": "Compute Cloud@Customer はマルチテナントのパートナークラウドではなく、パブリック OCI リージョンから管理されるエッジコンピュートラックを提供します。"
        }
      ]
    }
  }
}
```

## デプロイ選定におけるよくある落とし穴

:::warning コントロールプレーンと所有権の見落としやすい制約に注意
- **Multicloud ではアプリケーションの OCI 移行が必須だと誤解する**: `Oracle Database@Azure`、`@Google Cloud`、および `@AWS` を使用する場合、アプリケーションはホスト側クラウドにとどまったまま、ローカルで OCI データベース技術を利用できます。
- **Oracle Alloy と OCI Dedicated Region を混同する**: どちらも Oracle 施設外に完全な OCI リージョンをデプロイしますが、Alloy は自社ブランドでクラウドサービスを再販するパートナー向けに設計されており、Dedicated Region は 1 つの組織の社内利用向けです。
- **Dedicated Region の最小導入規模を見落とす**: 利用額が小さいスタートアップや小規模部門に Dedicated Region を推奨してはいけません。小規模で弾力的な構成には、パブリックリージョンやソブリンリージョンの方がはるかに経済的です。
:::

OCI Distributed Cloud の選択肢から最適なものを選ぶ作業は、ハードウェアをどこに置く必要があるか、運用と請求を誰が管理する必要があるか、そしてワークロードに必要なのは OCI のフルサービスかデータベースのコロケーションだけか、という 3 つの質問を順番に確認することで確実に判断できます。
