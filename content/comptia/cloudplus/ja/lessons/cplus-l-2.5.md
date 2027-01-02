---
id: cplus-l-2.5
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.5]
lang: ja
title: "要件リストから、サイジング済みで価格の付いたリソース一式へ"
summary: "ストレージ、性能、セキュリティ、コスト、可用性、コンプライアンス、ネットワーク、コンピュートの要件のリストを、具体的なリソースに変える方法を、クォータとサイジングの計算とともに示します。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/architecture/framework/
    title: "Microsoft Azure Well-Architected Framework (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "as solution architects, you want to build reliable, secure, and performant workloads that maximize the value of investment in azure infrastructure."
      - "reliability ensures that the workload meets the uptime and recovery targets by building redundancy and resiliency at scale."
  - url: https://cloud.google.com/docs/overview
    title: "Google Cloud documentation overview (Google Cloud)"
    checked: 2027-01-02
    expect:
      - "projects any google cloud resources that you allocate and use must belong to a project."
      - "the google cloud cli lets you manage development workflow and google cloud resources directly from the command line."
  - url: https://learn.microsoft.com/en-us/azure/quotas/quotas-overview
    title: "Azure quotas overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "many azure services have quotas, which are the assigned number of resources for your azure subscription."
      - "there's no cost associated with requesting a quota increase."
      - "non-adjustable quotas : these are quotas which have a hard limit, usually determined by the scope of the subscription."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Pelmore Dairy がセンサー基盤の要件を書き出す

Pelmore Dairy は 1,400 台のタンクと冷蔵室のセンサーから 30 秒ごとに温度と湿度の測定値を集めています。現在のベンダー基盤は置き換えられ、運用委員会は買い物リストではなく要件リストを書きました。測定値を 2 年分オンラインで暗号化して保つこと、夜間バッチの集計を 05:00 のシフト開始前に終えること、週次レポートはプロバイダーのマネージド ウェアハウスで実行すること、データはすべて元の国に置くこと、月額の上限を守ること、1 台のサーバーの障害で取り込みが止まらないことです。基盤エンジニアは承認までに、このリストを名前の付いたリソース、リージョン、月額見積もり、クォータの確認に変える必要があります。

:::

## 各要件は製品ではなく判断になります

要件リストは、各行にテストがあるときだけ役に立ちます。委員会の 6 行は 7 つの判断になります。何かをデプロイする前に境界を選ぶ必要があるため、アカウントの所有権の行を加えます。

| 要件 | 導かれる判断 | 通すべきテスト |
|---|---|---|
| 2 年分の測定値をオンラインで暗号化 | ライフサイクルによる階層化と保存時の暗号化を備えたオブジェクト ストレージ | 最も古い測定値が 1 回の要求で読める |
| 夜間バッチを 05:00 までに終える | 時間枠内に終わるようサイジングしたバッチ コンピュート | ジョブが期限前に余裕をもって完了する |
| 週次レポートをマネージド ウェアハウスで | パッチを当てるサーバーのないマネージド分析サービス | レポートの所有者が基盤へのアクセスなしで実行できる |
| データは国の中に置く | 国境内で選んだリージョンと可用性ゾーン | ストレージとコンピュートが同じ承認済み地理にある |
| 月額の上限 | 従量課金のサービス、予算アラート、遊休の予約容量なし | 現在の量の 1.5 倍でも予測が上限内 |
| 1 台のサーバー障害で取り込みが止まらない | 2 つのゾーンにそれぞれ 2 インスタンス、ヘルス チェック、取り込みと処理の間のキュー | 1 インスタンスが停止しても測定値を受け付ける |
| 運用チームがアカウントを所有する | プロジェクトまたはサブスクリプションの境界、ID と課金の所有権 | ID、課金、データの所有者が名前で決まっている |

Well-Architected Framework は同じ作業を 5 つの柱として説明します。信頼性、セキュリティ、コスト最適化、運用の卓越性、性能効率です。委員会が要件に費用がかかる理由を尋ねるとき、柱が助けになります。信頼性は、大規模な冗長化によってワークロードが稼働時間と復旧の目標を満たすことを確実にします。セキュリティはデータの保護を扱います。コスト最適化は支出を予算内に保ちます。性能効率はスケーリングと変更のテストを扱います。どの柱にも当てはまらない要件は、ふつう制約ではなく好みです。

## プロジェクト、サブスクリプション、アカウントの境界

どのプロバイダーも、何かをデプロイする前にリソースを所有権の境界にまとめます。Google Cloud では、作成するすべてのリソースがプロジェクトの中にあり、プロジェクトはその権限、設定、メタデータをまとめる単位です。各プロジェクトは 1 つの課金アカウントに対応し、複数のプロジェクトが同じアカウントに請求できるので、費用と権限を運ぶ単位はプロジェクトです。Azure で同等の境界はサブスクリプションで、クォータはサブスクリプションごとに割り当てられます。

境界を早く選ぶと、後からの移行を防げます。センサー基盤を独自のプロジェクトまたはサブスクリプションに置くと、委員会はその請求だけを見られ、運用チームの権限は基盤の境界で止まります。基盤が後で別のシステムに届く必要があるなら、プロジェクト間のアクセスは意図的に与えます。たとえば Google Cloud の共有 VPC やピアリングで与え、すべてを 1 つのプロジェクトに入れることでは与えません。

場所の規則も同じ形です。Google Cloud ではゾーンが障害の領域で、一部のリソースはそこから出られません。ディスクは同じゾーンのコンピューターにしか接続できないので、インスタンスをゾーンにまたがって置く設計は、ストレージをどう共有または複製するかも計画する必要があります。ネットワークやディスク イメージのようなグローバル リソースは、その線の上にあります。Azure での同じ考え方はリージョンと可用性ゾーンの組で、コンプライアンス要件がそのどれを許すかを決めます。

## クォータも要件です

クォータは、サブスクリプションに割り当てられたリソースの数で、仮想マシン (VM)、ストレージ アカウント、ネットワーク リソースなどです。プロバイダーは、顧客を誤った消費と予期しない需要から守るためにクォータを設定します。すべてのサブスクリプションは各クォータの既定値から始まり、クォータを無視した設計は設計時ではなくデプロイ時に失敗します。

Azure は、増加を要求できる調整可能なクォータと、通常はサブスクリプションのスコープで決まる厳しい上限を持つ調整不可能なクォータを分けています。増加の要求に費用はかかりません。料金は使ったリソースから来ます。だからクォータの確認は早く安くできます。設計が必要とする数を並べ、現在の使用量と比べ、変更ウィンドウの前に調整可能なものの増加を要求します。クォータのページは、使用量がしきい値に達したときのアラートにも対応し、突然の失敗を警告に変えます。

```text
pelmore intake estimate
readings per day   = 1400 sensors x (86400 / 30 s) = 1400 x 2880 = 4,032,000
bytes per reading  = 120 bytes average
daily volume       = 4,032,000 x 120 = 483,840,000 bytes = 483.8 MB
two years          = 483.8 MB x 730 days = 353.2 GB before replication
instances needed   = 2 zones x 2 instances = 4 compute instances
batch window       = 02:00 to 05:00 = 3 hours
batch rate         = 483.8 MB / 10800 s = 44.8 KB per second average
```

計算が示すのは、基盤はコンピュートでは小さく、ストレージでは中程度だということです。4 インスタンス、マネージド ウェアハウス、複製前で約 350 GB は控えめな設計です。リスクは大きさではなく、期限とコンプライアンスの規則にあります。その結論が、委員会がサイジングの作業から得るべきものです。

## 価格とクォータの確認とともに一式を示す

完成した設計は、各リソースの名前、サイズ、リージョン、それが果たす要件、推定月額コストを記します。次の見積もりは演習用に作った単価を使います。実際の提出では、その日のプロバイダーの価格表を引用します。

```text
monthly estimate (example unit prices)
  4 compute instances x 78          = 312
  object storage 530 GB x 0.02     = 10.60
  managed warehouse, small tier     = 240
  network egress, 50 GB x 0.09      = 4.50
  total                             = 567.10 per month
  ceiling                           = 700 per month, headroom 132.90
quota check
  compute instances required 4, current usage in region 18, default quota 20
  -> request quota of at least 22, then add a documented safety margin
```

複製とオーバーヘッドを含める前の 2 年分の生データ量は、10 進単位で約 353.2 GB です。現在量の 1.5 倍では、必要なストレージは約 529.8 GB です。修正後の 530 GB の見積もりは、この例の月額上限内に収まります。クォータの例では、現在 18 インスタンスを使用し、設計で 4 つ追加するため、安全余裕を加える前でも少なくとも 22 が必要です。理由を示さず 40 を選ぶのではなく、計画上のピークを満たすクォータを申請します。

## 要件が衝突するとき

要件はときに衝突し、設計はその取引を隠すのではなく示す必要があります。低いコスト上限は厳しい可用性要件と衝突しえます。2 つのゾーンは 1 つより費用がかかるからです。コンプライアンス規則は、承認されたリージョンで提供されないマネージド サービスと衝突しえます。そうなったら衝突を書き留め、勝つ要件を名指しし、その取引を誰が受け入れたかを記録します。予算に合わせるために要件を静かに落とす設計は、後でレビューに失敗します。たいていは金を使ったあとです。

:::exam-lens 要件をリソースの選択に変える

目標 2.5 では要件の一式が与えられ、適切なリソースが問われます。判断の規則は、製品を選ぶ前に各要件をテストできる性質に変えることです。コンプライアンスはリージョンを、多くの場合ストレージの種類も決めます。可用性はゾーンとインスタンスの数を決めます。性能はバッチの時間枠またはスループットを決めます。コストは上限を決め、遊休の予約容量を除外します。セキュリティは暗号化とアクセスの境界を決めます。次に、選んだ数に対してクォータを確認します。よくある間違いは、実際には並列性や時間枠の問題である性能要件に答えるため大きいインスタンス サイズを選ぶことや、選んだリージョンで設計が当たるクォータを無視することです。

:::
