---
id: cplus-l-4.6
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.6]
lang: ja
title: "イベントとベースラインを読み、暗号通貨マイニングとゾンビ インスタンスを見つける"
summary: "実際のイベント ソースから監視ベースラインを作り、CPU の張り付き、新しいアウトバウンド接続、不審なコンソール サインインといった逸脱を、暗号通貨マイニングからランサムウェア、DDoS までの攻撃タイプに対応づけます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty (AWS)"
    checked: 2027-01-02
    expect:
      - "amazon guardduty is a threat detection service that continuously monitors, analyzes, and processes aws data sources and logs in your aws environment."
      - "unauthorized cryptomining activity in your amazon elastic compute cloud (amazon ec2) instances and container workloads."
      - "data exfiltration and destruction that can lead to a ransomware event."
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail (AWS)"
    checked: 2027-01-02
    expect:
      - "aws cloudtrail lake is a managed data lake for capturing, storing, accessing, and analyzing user and api activity on aws for audit and security purposes."
      - "the cloudtrail console provides a user interface for performing many cloudtrail tasks such as: viewing recent events and event history for your aws account."
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/security_iam_id-based-policy-examples.html
    title: "Identity-based policy examples for AWS CloudTrail (AWS)"
    checked: 2027-01-02
    expect:
      - "this policy grants permissions to view the cloudtrail console"
      - "cloudtrail:lookupevents"
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-lake-service-availability-change.html
    title: "CloudTrail Lake availability change (AWS)"
    checked: 2027-01-02
    expect:
      - "existing customers can continue to use the service as normal"
      - "cloudtrail lake will only receive critical bug fixes and security updates"
  - url: https://www.cisa.gov/topics/cyber-threats-and-advisories
    title: "Cyber Threats and Advisories (CISA)"
    checked: 2027-01-02
    expect:
      - "by staying current on threats and risk factors, cisa helps ensure our nation is protected against serious cyber dangers."
  - url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog/reducing-significant-risk-known-exploited-vulnerabilities
    title: "Reducing the Significant Risk of Known Exploited Vulnerabilities (CISA)"
    checked: 2027-01-02
    expect:
      - "prioritize remediation of the listed vulnerabilities to reduce the likelihood of compromise by known threat actors"
      - "the vulnerability has been actively exploited in the wild"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief ラボ クラスターと週末の請求書

Kellerman College は材料科学のラボ向けに共有の計算クラスターを運用しています。仮想マシン 60 台で、成績評価の期間のあいだはほとんどが遊休し、費用は中央の予算に計上されます。四半期の最初の月曜日に、財務部門からチケットが届きます。週末の計算費用は通常の 3 倍で、どのラボもジョブを実行したと申告していません。クラスターのエンジニアが監視ダッシュボードを開くと、金曜の夜から 5 台が CPU を使い切り、どのラボも見覚えのないプロセスが動いています。インシデント レビューの問いは単純です。このクラスターの平常は何だったか、いつ平常でなくなったか、誰または何が始めたかをどのログが示すか。

:::

## ベースラインは測定された習慣であり、ベンダーの既定値ではない

ベースラインが実在しなければ、逸脱の比較に意味はありません。Kellerman のような共有クラスターでは、ベースラインは平常の 1 週間にわたる CPU、メモリ、ネットワーク エグレス、API 呼び出し率、コンソール サインインの記録されたパターンと、各マシンが開けておくべきポートです。インシデントのすべては比較です。この土曜と他のすべての土曜、このマシンと同じグループの他のマシンです。

週末の数字が逸脱を具体的にします。

```text
weekday cpu baseline   = (62 + 58 + 61 + 57 + 60) / 5 = 59.6 percent
weekend cpu baseline   = 12 percent
observed saturday cpu  = 96 percent sustained on 5 of 60 machines
deviation              = 96 minus 12 = 84 points above the weekend profile
```

ベースラインを使えるものにする性質が 2 つあります。アラートと同じソースから来ている必要があります。そうしてこそ比較が同じ土台に載ります。計画された変更のたびに測り直す必要もあります。規模が 2 倍になったクラスターは、自分の平常を変えるからです。

## マイニング業者を見つけた請求の急増

不正な暗号通貨マイニングは、おとなしいワークロードが高額になる典型的な経路です。このインシデントのパターンはそれに近いものです。予定のないマシンが CPU を使い切り続け、プロセスは終了させても再起動し、費用は従量の請求に載ります。Amazon GuardDuty のような脅威検知サービスは、検知するシナリオとしてまさにこれを挙げています。EC2 インスタンスとコンテナー ワークロードでの不正な暗号通貨マイニングで、脅威インテリジェンスと機械学習でログとトラフィック ソースを処理して見つけます。

入口の探索は監査証跡を通ります。CloudTrail はユーザー、ロール、サービスが行った操作を、コンソール、コマンド ライン、API のアクティビティまで記録するので、誰または何が、どのリソースに、いつ、どの操作をしたかにログが答えます。Kellerman のエンジニアは金曜より前の数日を、インスタンスの作成、セキュリティ グループの変更、新しい鍵の追加の API 呼び出しで絞り込み、足場を見つけます。放置されたテスト用の仮想マシンで、まだ到達でき、古い Web アプリケーションが動いていました。

## ゾンビ インスタンスと、それが開いたままにするポート

5 台のマイニング マシンは、他人のために働く侵害されたインスタンスと説明するのが最も適切です。同じパターンが大きな規模になるとボットネットです。多くのマシンが別々の持ち主に属しながら 1 人の攻撃者に応答します。ボットネットに加わったマシンは見分けられる兆候を示します。事業上の理由のないアドレスに、しばしば奇妙なポートで、しばしば規則的なリズムで、しばしばラボの誰も働いていない時間に接続します。

不要な開いたポートは症状であり原因でもあります。どのサービスも必要としないポートは、OS の応答以外に何もない扉で、スキャナーが見つけます。Kellerman の修復リストは、したがってすべての検知をポート レビューと対にします。持ち主のないものを閉じ、残りを必要とする範囲に絞り、期待する状態を記録して次の逸脱を測れるようにします。フロー レベルのログが証拠を与え、検知サービスの背後の脅威インテリジェンス フィードが宛先を示します。

## アラートが届いたときに監査証跡を読む

CloudTrail にはイベントを扱う 3 つの経路があり、インシデントが 1 週間を超える場合はその制限が重要です。イベント履歴は、1 つの AWS リージョンにおける過去 90 日分の管理イベントを、閲覧、検索、ダウンロードできる不変の記録として提供します。利用可否はアカウントの権限でも制御されます。すべてのアカウント利用者が見られる、またはデータイベントも完全に含むと考えてはいけません。Trail はチームが管理するストレージへ継続的な記録を配信できます。CloudTrail Lake はイベント データ ストア向けのマネージド クエリ サービスですが、2026 年 5 月 31 日以降、新規顧客は利用を開始できません。既存顧客は引き続き利用できますが、AWS によると受け取るのは重大なバグ修正とセキュリティ更新だけです。Lake を前提に設計する前に、顧客として利用可能か確認します。耐久性のある監査記録には、適切なイベント選択、保持期間、アクセス制御、削除への保護を備えた Trail またはイベント データ ストアを構成し、配信と取得を検証します。

| 保持の経路 | 期間 | 誰が届くか | 向く用途 |
|---|---|---|---|
| イベント履歴 | リージョンごとの過去 90 日間の管理イベント | 必要なイベント参照権限を持つ主体 | 最近のインシデントを最初に調べる |
| 保護されたストレージへの Trail | ストレージとライフサイクル設定による | 保存先とログへの権限を持つ主体 | イベント履歴の期間を超える継続記録 |
| CloudTrail Lake のイベント データ ストア | 既存顧客のみ。保持は構成による | クエリ権限を持つ許可済みユーザー | 既存顧客がイベント フィールドを横断して検索 |

Kellerman College では、対応者にイベント参照権限があれば、イベント履歴を使って最近のマイニング侵入経路を調べられます。ただし、それだけでは長期アーカイブになりません。大学は保護されたストレージへの Trail を構成し、保持とアクセスを別々に定義して、変更後に必要なイベントを取得できるか試すべきです。既存の CloudTrail Lake 顧客はイベント データ ストアを引き続き利用できますが、新規顧客は公表済みの期限後に Lake を新たな構成として選べません。

## 症状を攻撃タイプに対応づける

インシデント レビューは 1 つの所見を、ラボが行動できる分類に変えます。各症状には最も可能性の高い原因と、それを確認または打ち消す最初のチェックがあります。

| ログの症状 | 攻撃タイプの候補 | 最初のチェック |
|---|---|---|
| 遊休マシンで CPU が使い切り、再起動の多い不明なプロセス | 暗号通貨マイニング | 不正なマイニングの検知所見、プロセス一覧 |
| ファイルの改名や暗号化、支払いを求めるメモ | ランサムウェア | マルウェア所見、隔離、ランサムウェア対応の指針に従う |
| 1 つのエンドポイントが多数の送信元 IP からのトラフィックで飽和 | DDoS | 緩和ログ、エッジでのしきい値超過 |
| 新しい場所からのコンソール サインインと、その後の API 呼び出しの急増 | 侵害された資格情報 | そのセッションの操作の監査証跡 |
| 既知の悪いアドレスへの規則的なアウトバウンド接続 | ボットネット内のゾンビ インスタンス | 宛先の評判、マシンの隔離 |
| 似たページに資格情報を入力するユーザー | フィッシング、ソーシャル エンジニアリング | メール ログ、影響アカウントのリセット |

このうち 2 つは二度見する価値があります。データの持ち出しと破壊はランサムウェアの事象につながるので、ランサムウェアの案件はマルウェアの掃除だけでなくデータの扱いの案件でもあります。フィッシングは人の攻撃です。技術ログは結果を示しますが、入口は行動するよう説得された人です。

## 所見を変更に変える

CISA はアラートと勧告を公開し、Known Exploited Vulnerabilities カタログを脆弱性の優先順位付けに使う情報源として管理しています。この架空の事例では、カタログに該当すると判断する前に、製品、バージョン、CVE が正確に一致するか確認します。CISA は、掲載された脆弱性への対応を優先して侵害リスクを下げるよう勧めています。掲載情報は緊急度の判断材料ですが、露出、利用可能な修正、組織の対応手順を確認する代わりにはなりません。

:::warning 学期を待つパッチ

ラボは試験中でウィンドウが危険に感じられるため修正を先送りします。マイニングの運用は試験で止まりません。同じ古いアプリケーションの他のマシンへ広がり、次の請求は 2 倍になります。パッチを可能な限り早いウィンドウに予定し、それまで露出したポートを閉じ、先送り自体を名前のある担当者と日付を持つリスク判断として扱います。修復の道のない検知は、同じインシデントへの定期購入です。

:::

:::exam-lens 証拠から攻撃を名付ける

目標 4.6 は、イベントから攻撃を名付け、対応を選ぶことを求めます。証拠を形として読みます。遊休マシンでの持続的な計算と従量費用は暗号通貨マイニングを示します。1 つのエンドポイントに向かう大量トラフィックは DDoS を示します。暗号化されたファイルと支払い要求はランサムウェアを示します。正しい資格情報が誤った場所から使われていれば、漏えいまたはフィッシングされた資格情報です。攻撃者の基盤へ通信するマシンはゾンビ インスタンスです。よくある誤りは、すべての急増を障害として扱ってワークロードを再起動することです。監査証跡の証拠を壊し、足場を残します。片付ける前に、誰が何をいつ行ったかを見つけ出してください。

:::
