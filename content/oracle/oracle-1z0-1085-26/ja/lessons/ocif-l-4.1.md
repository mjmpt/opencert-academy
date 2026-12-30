---
id: ocif-l-4.1
exam: oracle-1z0-1085-26
lang: ja
title: "OCI 料金モデル: Free Tier、Pay As You Go、Universal Credits、BYOL"
summary: "OCI Free Tier (Always Free および Free Trial)、Pay As You Go、Oracle Universal Credits (Annual Flex)、および Bring Your Own License (BYOL) モデルを比較します。"
---

:::brief クラウド調達のキックオフ
中堅ソフトウェア企業が OCI への移行を計画しており、3 つの異なる予算プロファイルを抱えています。2 週間にわたり Autonomous Database をテストする開発者サンドボックスチーム、予測不可能なトラフィック急増があるスタートアップの分析アプリ、そして既存のオンプレミス Oracle Database Enterprise Edition ライセンスをクラウドへ持ち込むエンタープライズ ERP 移行です。適切な OCI 購入モデルを選ばないと、未使用のコミットメントが無駄になったり、大きなライセンス割引を逃したりすることになります。
:::

## OCI Free Tier: Always Free と Free Trial

OCI を評価したいユーザーは、新規の商用テナンシ内で 2 つの異なる利用枠を組み合わせた **OCI Free Tier** を通じて、初期購入なしで始めることができます。

1. **Free Trial**: ほとんどの OCI サービス (コンピュート、ストレージ、ネットワーキング、データベース、AI/分析サービス) で **30 日間**有効な期間限定のプロモーションクレジット枠です。30 日間の期間が終了するかトライアルクレジットを使い切ると、有料アカウントへ明示的にアップグレードしない限り、トライアル専用の有料リソースは一時停止および回収されます。
2. **Always Free**: テナンシが Always Free クォータの範囲内に留まっている限り、**有効期限がなく**継続課金も発生しない恒久的なコアクラウドリソース群です。Always Free リソースには、**ホームリージョン**内での制限付き Ampere Arm または AMD Micro Compute インスタンス、Block Volume 容量、Object Storage および Archive Storage 容量、Autonomous Database インスタンス、Load Balancer 帯域幅、および送信データ転送クォータが含まれます。

試験に向けて、次の 2 つの運用制限を覚えておいてください。

- Always Free リソースは**ホームリージョン**内にプロビジョニングされます (米国政府クラウドリージョンでは利用できません)。
- Always Free リソースには厳格な容量上限があります。有料アカウントへアップグレードすると、Always Free リソースは引き続き無料で維持したまま、無料枠を超える追加使用分に対してのみ課金されます。

## Pay As You Go (PAYG)

**Pay As You Go (PAYG)** は、**初期コミットメントなし**かつ**最低利用額なし**で利用できる OCI の柔軟な従量課金モデルです。必要に応じて Compute、Storage、Networking、および PaaS サービスをプロビジョニングし、各請求サイクルの終了時に実際の計測使用量 (秒単位のコンピュート課金、GB/月単位のストレージ課金、または時間単位のデータベース使用量) のみに対して請求を受けます。

次の場合に Pay As You Go を選択します。

- ワークロードが新規、季節変動型、実験的、または変動が非常に大きい場合。
- 年間利用額契約を結ぶことなく、チームが Free Trial から移行したい場合。
- Free Tier で許可される以上のサービスリミットへ即座にアクセスする必要がありつつ、ペナルティなしでゼロまでスケールダウンできる自由を残したい場合。

## Oracle Universal Credits (Annual Flex)

予測可能または拡大中のエンタープライズクラウド基盤向けには、**Oracle Universal Credits** により、事前購入した**年間金額コミットメント** (一般的に **Annual Flex** と呼ばれます) と引き換えに割引料金が提供されます。

- **OCI サービス横断で利用可能なプリペイドプール**: 特定の VM シェイプ、リージョン、または単一の PaaS サービスにクレジットを固定するのではなく、どの商用リージョンでもほぼすべての対象 OCI IaaS または PaaS サービスに対して割引レートで 1 つの統合クレジット残高を取り崩せます。
- **アーキテクチャの変化に応じた柔軟性**: 年度の途中でチームが古い Compute VM を廃止して OCI Kubernetes Engine や Autonomous Database へ支出をシフトしても、契約を再交渉することなく同じ Universal Credits 残高で新しいサービスを自動的にカバーできます。
- **超過時の扱い**: 契約期間終了前に年間コミットプールを超える消費が発生しても、本番ワークロードが停止することはなく、契約レートでスムーズに継続利用できます (コミットプールを超えた使用分は、稼働中リソースを中断せずに合意済みの超過レートまたは Pay As You Go レートで請求されます)。

| 料金モデル | 事前コミットメント | 契約期間 | 対象サービスと柔軟性 | 最適なシナリオ |
|---|---|---|---|---|
| **Always Free** | なし | 継続 (有効期限なし) | ホームリージョン内の厳選されたコアサービス | OCI の学習、プロトタイプ、小規模な個人ツール |
| **Free Trial** | なし | 30 日間のプロモーション期間 | クレジット上限までの幅広い OCI サービスカタログ | 概念実証 (PoC)、短期評価 |
| **Pay As You Go (PAYG)** | なし | 月次従量課金 | 全 OCI カタログ、実際の消費分のみ支払い | 予測不能なワークロード、スタートアップ、変動する開発/テスト |
| **Universal Credits (Annual Flex)** | 年間支出の事前コミット | 年間 / 複数年契約 | 全 OCI カタログを割引料金で利用、サービス間の自由な切り替え | 安定した支出がある本番エンタープライズワークロード |

:::exam-lens Universal Credits と Pay As You Go の比較
`ocif-4.1` の試験シナリオでは、**Pay As You Go** と **Universal Credits (Annual Flex)** が対比されます。
- **事前コミットメントが不要**で、消費後のみ厳密に課金される仕組みが必要 → **Pay As You Go**。
- Compute、Storage、Database サービス間で支出を自由に移動できる柔軟性を保ちつつ、**年間支出コミットメントと引き換えに割引料金**を得たい → **Universal Credits (Annual Flex)**。
:::

## Bring Your Own License (BYOL)

オンプレミスで Oracle Database、WebLogic、またはその他の対象 Oracle ソフトウェアを運用している組織は、多くの場合、有効な **Software Update License and Support を伴う Oracle Technology ライセンス**を保有しています。**Bring Your Own License (BYOL)** では、それらの既存オンプレミスプロセッサライセンスを、同等の OCI PaaS サービス (Autonomous Database、Base Database Service、Exadata Database Service、Oracle Analytics Cloud など) や Marketplace VM へ適用できます。

知っておくべき BYOL の主な動作は以下のとおりです。

- **低いクラウド従量単価**: OCI で PaaS データベースを作成する際、ライセンスタイプを **License Included** から **Bring Your Own License (BYOL)** に切り替えると、基盤のクラウドインフラストラクチャと管理自動化に対してのみ課金され、Oracle ソフトウェアライセンス自体への二重払いを避けられます。
- **License Included**: 既存の Oracle ソフトウェアライセンスを保有しておらず、ハードウェアとソフトウェアライセンスの両方をカバーする単一の統合クラウド料金を希望する場合に最適です。
- **Dedicated VM Host との組み合わせ**: 物理ホスト境界を必要とするサードパーティ製または Oracle のコア単位ライセンスソフトウェアでは、BYOL を **Dedicated Virtual Machine Hosts (DVMH)** や **Bare Metal** シェイプと組み合わせることで、コアカウントを明確かつ監査可能な状態に保てます。

## OCI Support Rewards と世界共通の均一価格

OCI Foundations (`ocif-4.1`) では、さらに 2 つの料金面の差別化要因が頻繁に出題されます。

1. **世界共通の均一価格 (Uniform global pricing)**: 北米、欧州、南米、アジア太平洋のどこにデプロイするかによって単価を変えるプロバイダとは異なり、**OCI は世界中のすべての商用パブリックリージョンで同一のサービス料金を請求します**。チームは東京、フランクフルト、サンパウロなど顧客に近いリージョンへデプロイしても地域プレミアムを支払う必要がありません。
2. **Oracle Support Rewards**: 対象のオンプレミス Oracle テクノロジーサポート契約も支払っている Universal Credits 顧客は、OCI の利用 1 ドルごとに **Support Rewards** クレジットを自動的に獲得し、オンプレミスの Oracle サポート費用を削減できます (対象プログラムの Unlimited License Agreement 顧客では最大 100 パーセント削減)。

:::predict ある企業は、有効なオンプレミスの Oracle Database Enterprise Edition プロセッサライセンスを保有しており、今後 24 か月かけて VM と OKE の間でコンピュート容量を移行させながら、2 つのデータベースを OCI Autonomous Database へ移行する計画です。総コストを最小化する組み合わせはどれですか。
複数サービスにわたるコミット型クラウド支出割引のために **Oracle Universal Credits (Annual Flex)** を利用し、さらに Autonomous Database で **Bring Your Own License (BYOL)** を組み合わせることで、チームは License Included 料金ではなくクラウドインフラストラクチャ料金のみを支払うことができます。
:::

:::warning Free Tier と BYOL の落とし穴に注意
- **恒久的な本番ワークロードで Free Trial クレジットに依存しない**: 30 日間のトライアル期間が終了すると、有料アカウントへアップグレードしない限り有料専用サービスは停止します。
- **BYOL を切り替える前に必ず BYOL ライセンスの適格性を確認する**: OCI コンソールで BYOL を選択すると OCI の時間単価は下がりますが、法的には有効な Oracle サポートが付帯した適切な規模のオンプレミスライセンスを保有している必要があります。
- **最新のサービス単価は Oracle の料金ページで確認する**: 具体的な単価や Always Free のクォータは更新されることがあるため、暗記した数値に頼らず必ず [Oracle Cloud Pricing](https://www.oracle.com/cloud/pricing/) で最新値を確認してください。
:::

評価には Free Tier、変動するワークロードには Pay As You Go、コミット済みの企業支出には Universal Credits、既存ソフトウェアライセンスには BYOL をそれぞれ割り当てることで、クラウド調達をビジネス要件に直接整合させることができます。
