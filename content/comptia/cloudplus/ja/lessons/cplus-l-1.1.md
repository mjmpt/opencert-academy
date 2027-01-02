---
id: cplus-l-1.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.1]
lang: ja
title: "必要な制御の範囲から IaaS、PaaS、SaaS、FaaS を選ぶ"
summary: "4 つのサービス モデルを、各層を誰が運用するかで切り分けます。それぞれで責任共有の境界がどこに落ちるかを示し、ワークロードの要件から 1 つのモデル選択を導きます。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/security/fundamentals/shared-responsibility
    title: "Shared responsibility in the cloud (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "you're responsible for your data"
      - "microsoft manages network security"
      - "you manage virtual machines, operating systems, and applications"
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (AWS)"
    checked: 2027-01-02
    expect:
      - "different levels of control, flexibility, and management"
      - "higher level services that provide abstraction"
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html
    title: "Understanding the Lambda execution environment lifecycle (AWS)"
    checked: 2027-01-02
    expect:
      - "lambda execution environment"
      - "open database connections"
      - "Lambda can reuse the environment"
  - url: https://docs.aws.amazon.com/lambda/latest/dg/provisioned-concurrency.html
    title: "Configuring provisioned concurrency (AWS)"
    checked: 2027-01-02
    expect:
      - "provisioned concurrency"

  - url: https://learn.microsoft.com/en-us/azure/azure-functions/flex-consumption-plan
    title: "Flex Consumption plan hosting (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "billing execution-time + always-ready instances"
      - "always ready baseline costs"
  - url: https://learn.microsoft.com/en-us/azure/azure-functions/functions-scale
    title: "Functions Scale (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "billing is based on number of executions, execution time, and memory used"
      - "cost of any always ready instances"
      - "the plan you choose also impacts the costs"
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "The NIST Definition of Cloud Computing (NIST SP 800-145)"
    checked: 2027-01-02
    expect:
      - "three service models, and four deployment models"
      - "the nist definition of cloud computing"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Meridian Street Clinic のポータル移行

Meridian Street Clinic は、地域のデータセンターで借りたラック上の 2 台の仮想マシン (VM) で患者ポータルを運用しています。ゲスト OS のパッチ適用に、技術者が毎月金曜日の大半を使います。クリニック唯一のシステム エンジニアは 8 月に不在です。診療マネージャーは 2 つの見積もりを持っています。完成品としてホストされるポータルと、マネージド アプリケーション プラットフォームです。理事会は 3 週間以内の判断を求め、1 つの問いを立てます。移行後に、セキュリティ パッチの適用漏れに誰が答えるのか。答えはサービス モデルで決まり、価格では決まりません。

:::

## プロバイダーの責任が終わる場所と顧客の責任が始まる場所

どのサービス モデルも、技術スタックを横切る 1 本の線として表せます。線の下ではプロバイダーがハードウェア、ハイパーバイザー、プラットフォームを運用します。線の上では、モデルが残したものを顧客が運用します。コード、構成、ID、データです。Microsoft の責任共有のページは、従来の各モデルでこの線を異なる位置に引き、どのモデルでも同じ 4 つの顧客の責務を挙げています。データ、エンドポイント、ユーザー アカウント、アクセス管理です。この責務は顧客に残りますが、それだけではありません。同ページはアプリケーション、ネットワーク、クライアント デバイスの責任も分けています。すべての層を一方だけの所有とみなさず、サービスごとの責任表を使ってください。プロバイダーは自ら運用するプラットフォームを保護し、顧客はワークロードとデータを構成して保護します。

Infrastructure as a Service (IaaS) では、顧客が仮想マシン (VM)、ゲスト OS、アプリケーションを保持します。プロバイダーは物理ホスト、データセンター ネットワーク、仮想化層を保持します。Microsoft のページがここに置く例は、Virtual Machines、ディスク ストレージ、仮想ネットワークです。

Platform as a Service (PaaS) では、プロバイダーが OS とランタイムも運用します。顧客はアプリケーションをアップロードして構成します。ページが挙げるプラットフォームの例は、App Service、Azure Functions、SQL Database、Storage で、顧客が管理するのは ID、データ、アプリケーションです。

Software as a Service (SaaS) では、顧客は Microsoft 365 や Dynamics 365 のような完成したアプリケーションを受け取り、テナントを管理します。ユーザー、アクセス許可、データ、そしてそこに接続するデバイスです。Function as a Service (FaaS) では、プロバイダーが実行プラットフォームを管理し、顧客は関数、トリガー、ID、設定を用意します。呼び出しごとに新しいプロセスやマシンが作られるとは限りません。プロバイダーはウォームな実行環境を再利用する場合がありますが、ローカル状態は永続ストレージではなく、再利用も保証されません。

| 層 | IaaS | PaaS | SaaS | FaaS |
|---|---|---|---|---|
| 物理ホスト、ネットワーク、ハイパーバイザー | プロバイダー | プロバイダー | プロバイダー | プロバイダー |
| ゲスト OS とランタイム | 顧客 | プロバイダー | プロバイダー | プロバイダー |
| アプリケーション コード | 顧客 | 顧客 | プロバイダー | 顧客 |
| 構成と設定 | 顧客 | 顧客 | 顧客 | 顧客 |
| データ、ID、エンドポイント、アカウント | 顧客 | 顧客 | 顧客 | 顧客 |
| Microsoft のページに挙げられた例 | Virtual Machines (VM) | App Service | Microsoft 365 | Azure Functions |

ページはさらに、アプリケーション、ネットワーク ルール、クライアント デバイスの責任がサービス モデルごとに異なることを示しています。アプリケーションでは、IaaS と PaaS は顧客がコードを用意して保護し、SaaS はプロバイダーがアプリケーションを運用します。SaaS の顧客もテナントを構成し、ID、アクセス、データを管理します。ネットワーク ルールでは、IaaS は顧客がファイアウォールとセグメンテーションを構成し、PaaS はプロバイダーが基準を提供して顧客がアプリケーション レベルのルールを構成し、SaaS はプロバイダーがネットワーク セキュリティを運用します。クライアント デバイスは、どのモデルでも顧客がエンドポイント保護を担当します。

## 要件をモデル選択として読む

チームが運用する必要がある最も下の層から考え、その下のすべてをプロバイダーに渡せるモデルを選びます。

ワークロードが特定のカーネル モジュール、監視エージェント、プラットフォームがホストしないライセンス付きデーモンを必要とするなら、答えは IaaS です。OS を保持するので、パッチの予定表と付随するハードニング基準も保持します。

開発者がサーバーに触れてはならない、またはリリースをメンテナンス ウィンドウではなく構成変更にしたいという制約があるなら、PaaS が合います。プロバイダーが OS とランタイムを運用し、チームはアプリケーションと設定を出荷します。

管理コンソール、ユーザー単位のライセンス、自社コードなしの業務機能という要件なら、SaaS が合います。残る作業は ID、データ、エンドポイントの制御です。

処理が短く、イベントで起動し、呼び出しのあいだに状態を保持するサーバーが不要なら、FaaS はプラットフォーム ファミリーの内側に収まります。

次の計算は多くの実例を決めます。事例にあるクリニックは仮想マシン 2 台を運用しています。月 2 回のパッチ サイクル、1 ホスト 1 サイクルあたり約 1 時間半なら、ゲスト OS のパッチ適用だけでこれだけの工数を費やします。

```text
guest_os_patching_hours = hosts x patches_per_month x hours_per_host
                        = 2 x 2 x 1.5
                        = 6 hours per month
```

6 時間は稼働日の 4 分の 3 にあたります。これはこの事例の条件を使った見積もりで、ベンダーの数値ではありません。後でクリニックに 12 台あると確認できた場合は、同じ前提で 36 時間になります。台数と計算を一致させてください。見積もりの価格表にはこの工数が出ていませんが、クリニックが減らしたいコストの 1 つです。マネージド モデルではゲスト OS のパッチ適用をプロバイダーへ移せる一方、アプリケーション構成、ID 管理、データ保護などの顧客作業は残ります。モデルごとに、どの定例作業が消え、どの作業は担当が変わるだけかを確認します。

## FaaS は PaaS より狭い約束です

FaaS は PaaS の単なる割引版ではありません。PaaS はアプリケーション コード向けのマネージド プラットフォームであり、実行方法はサービスによって異なります。常時実行するアプリケーションをホストする PaaS もあれば、Azure Functions のようにトリガーに応じてコードを実行するものもあります。FaaS はこのイベント駆動型の実行モデルを指し、呼び出しごとに新しいプロセスが作られる保証ではありません。関数を再利用された実行環境で動かすと、呼び出しの間にプロセス内データが残ることがあります。ただし、次の呼び出しが別の環境で実行されたり、以前の環境がリセットされた後に実行されたりする場合があります。ローカル状態が続くことを前提にしないでください。セッション データ、キュー、ファイルは外部ストアに置きます。

FaaS の料金はプロバイダーとホスティング プランによって異なります。呼び出し回数、実行時間、メモリ、その他の構成済みリソースが課金対象になる場合があり、無料枠も異なります。見積もりの前に現在の料金ページを確認してください。常時実行する容量を持たないプランでは、アイドル時の実行料金が発生しない場合があります。一方、常時利用可能な容量やプロビジョンド容量には、アイドル中も料金がかかることがあります。ウォーム環境の再利用で起動遅延が減る場合はありますが、再利用もアイドル時の無料も一律には保証されません。

クリニックにとって、予約リマインダーは良い関数です。予約が作成または変更されたときに起動し、メッセージを送り、終了します。ポータル自体は関数に向きません。セッションを保持し、ページを返し、プロセスが存在することを前提とします。1 つのチームが同じサブスクリプションで両方のモデルを使えます。

## 混在した構成ではコンポーネントごとに線が動きます

多くのソリューションはモデルを組み合わせており、Microsoft のページもそう明記しています。クリニックは SaaS の予約製品を購入し、それを PaaS の統合サービスに接続し、旧来の検査システム用に、IaaS のデータベースを VM 上に 1 つ残すかもしれません。コンポーネントごとに線は異なり、「これを誰がパッチするのか」の答えもコンポーネントごとに変わります。

実務上の習慣は、短い棚卸し表です。コンポーネントごとに、モデル、プロバイダーが運用する層、チームがなお行う作業、担当者を書きます。所有者のないコンポーネントが漏れます。この表があれば、理事会の問いも 1 文で答えられます。SaaS の予約製品はベンダーがパッチし、統合サービスはマネージド ランタイム上で動き、検査データベースは今もクリニックのパッチ ウィンドウを必要とします。

## 責任の表がなお残すもの

3 つの責務はどのモデルでも残ります。データの分類、保護、暗号化の選択、ガバナンス ルールは顧客に属します。作成と削除を含むユーザー アカウントは顧客に属します。ロールの割り当てと多要素ポリシーを含むアクセス制御は顧客に属します。Microsoft のページは、デプロイの種類にかかわらず保持する責任としてこれらを挙げており、その一覧は暗記できる長さです。

クリニックのリスクもここにあります。ポータルを SaaS に移すと、ゲスト OS のパッチ適用は予定表から消えます。患者記録を開ける人を四半期ごとに見直す作業は消えず、受付のエンドポイント保護も消えません。ベンダーが引き受けるものだけを挙げた移行計画では、これらの項目が担当者のいないまま残ります。

:::exam-lens ワークロードを正しいモデルに置く

目標 1.1 は、ワークロードをサービス モデルに当てはめ、各層の所有者を述べることを扱います。適用するルールは、チームが運用する必要がある最も下の層を見つけ、その下のすべてをプロバイダーに渡すモデルを選ぶことです。よくある誤りは、価格や習慣で選ぶこと、IaaS ではプロバイダーがゲスト OS にパッチを当てると答えることです。2 つ目の誤りは、FaaS をプラットフォーム ファミリーの外にある 4 つ目のデプロイ モデルとして扱うことです。実際には、その内側にあるより狭い実行単位です。PaaS でオペレーティング システムのパッチ適用を顧客に移す選択肢は、誤りとして排除してください。

:::

:::warning 決して移らない責務

チームが患者ポータルを SaaS 製品に移し、サーバーのパッチ予定表を廃止します。6 か月後、監査で退職した職員のアカウントが有効のまま残っているのが見つかります。契約は何も破られていません。アカウントのライフサイクルとアクセス レビューは、どのモデルでも顧客の責務でした。切り替えの前に、残る責務を移行チェックリストに書き、それぞれに担当者を決めてください。

:::
