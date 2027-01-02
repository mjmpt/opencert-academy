---
id: cplus-l-3.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-3.4]
lang: ja
title: "パッチ、更新、そしてリソースの運用終了"
summary: "重大度とバージョンの変化によるパッチと更新の管理、各インスタンス状態のデータと課金への影響、サポート終了と運用終了を分ける廃止の手順を扱います。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/serverupgrade.html
    title: "Upgrade an EC2 Windows instance (AWS)"
    checked: 2027-01-02
    expect: ["an in-place upgrade operates on an existing instance"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "EC2 instance state changes (AWS)"
    checked: 2027-01-02
    expect:
      - "an instance enters the pending state when it is launched or when it is started after being in the stopped state."
      - "instance state description instance usage billing pending the instance is preparing to enter the running state."
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
    title: "AWS Systems Manager Patch Manager (AWS)"
    checked: 2027-01-02
    expect:
      - "aws doesn't test patches before making them available in patch manager."
      - "patch manager provides predefined patch baselines that you can use for your patching operations; however, these predefined configurations are provided as examples and not as recommended best practices."
  - url: https://learn.microsoft.com/en-us/azure/update-manager/overview
    title: "Azure Update Manager overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "flexible patching options : schedule updates within customer-defined maintenance for both azure virtual machines (vms) and azure arc-connected machines."
      - "use automatic guest patching to automatically apply updates to azure vms without requiring manual intervention."
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "Guide for Enterprise Patch Management Planning (NIST SP 800-40 Rev. 4)"
    checked: 2027-01-02
    expect:
      - "enterprise patch management is the process of identifying, prioritizing, acquiring, installing, and verifying the installation of patches, updates, and upgrades throughout an organization."
      - "preventive maintenance through enterprise patch management helps prevent compromises, data breaches, operational disruptions, and other adverse events."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Pinehurst Credit Union の監査指摘

Pinehurst Credit Union の監査人が会員サービス層をサンプリングし、1 日の午後で 2 件の指摘を記録します。6 台のサーバーが、前四半期にベンダーのサポートが終了した OS リリースで動いており、そのうち 1 台は 3 月から停止したまま、レポート用に残したというメモが付いています。停止中のサーバーは毎月ストレージ料金を生み続け、そのデータが必要かどうか誰も言えません。理事会は次の検査までにこの層を準拠させたいと考えています。チームの最初の判断は見た目より小さいものです。その 6 台それぞれについて、パッチを当てるか、アップグレードするか、廃止するかです。

:::

## パッチは期限付きの変更

NIST SP 800-40 は、エンタープライズのパッチ管理を 5 つの手順のサイクルとして説明します。特定、優先順位付け、入手、インストール、そしてインストールされたものを確認します。5 つの動詞で、最後の 1 つがチームが飛ばすものです。確認では、220 ノードのうち 214 にパッチが当たり、残る 6 台がレポートの届かないロード バランサーの背後にあると分かります。

同じ出版物は、パッチ適用を予防保守、つまり例外ではなく事業を行うコストとして位置づけます。この位置づけは予算の議論で効きます。パッチ ウィンドウは終了日のあるプロジェクトではなく、繰り返す運用コストであり、毎月機能開発と競合します。

優先順位付けには重大度の信頼できる情報源が要ります。Patch Manager は、更新通知やパッチについてソフトウェア ベンダーが報告する重大度レベルを読み、共通脆弱性評価システムや国立脆弱性データベースのような外部の評価から重大度を導かないとドキュメントに述べています。優先順位付けのモデルが CVSS を使うなら、ツールがやったと仮定せず自分で対応付けます。

すべての計画に入れるべき警告が 1 つあります。Patch Manager のページは、AWS がパッチをサービスの提供前にテストしないと述べています。修正は OS ベンダーが公開し、クラウド プロバイダーは検証しないので、後述のテスト リングは任意の追加作業ではありません。

## マイナー更新、サービス パック、メジャー アップグレード

マイナー更新は同じメジャー バージョンの中にとどまります。セキュリティ修正、サービス パック、ポイント リリースです。Patch Manager は Windows にサービス パックを、Linux にマイナー バージョン アップグレードをインストールします。メジャー アップグレードは、サポート タイムラインの違う新しいリリースへ移り、同ツールはまったく行いません。ドキュメントは境界を名指しします。Windows Server 2016 から 2019、Red Hat Enterprise Linux 7 から 8 は範囲外です。

メジャー バージョンを変更する場合は、別途テストとロールバックを計画します。EC2 の Windows Server では、現在のバージョンから移行先へのインプレース アップグレードが可能か、役割やアプリケーションも対応しているかを確認します。対応していれば、複製した環境で試します。並行移行の場合は、新しいイメージをデプロイし、設定とデータを移して動作を確認してからトラフィックを切り替えます。以前の環境はロールバック期間が終わるまで残します。

テストはリングの連なりとして働きます。カナリア リングは小さく最初に走り、第 2 リングは代表的な一部を覆い、最後のリングが残りすべてです。ウィンドウは平均ではなく最も遅いリングに合わせる必要があります。220 ノードのフリート、ノードあたり 12 分、8 ノード並列の計算は次のとおりです。

```text
batches = nodes / parallel
        = 220 / 8
        = 27.5, rounded up to 28 batches

window  = batches x minutes_per_node
        = 28 x 12
        = 336 minutes
        = 5 hours 36 minutes
```

```yaml
# maintenance window for the member services ring
window:
  ring: 1
  name: memberservices-canary
  start: "2027-01-10T01:00:00Z"
  duration_hours: 2
  targets: 6
  reboot: automatic
  rollback: restore-from-snapshot
```

5 時間 36 分のウィンドウは正直な計算で、会員向けサービスへの要求としては無理があります。通常の答えは、より大きな割合のフリートを並列にパッチするか、フリートを別の夜のリングに分けることです。どちらも計画を変えますが、ウィンドウが推測ではなく測定されるという事実は変えません。

Azure Update Manager は同じ領域を別の語彙で覆います。顧客が定義するメンテナンス ウィンドウ内で、Azure の VM と他の環境の Arc 接続マシンの更新をスケジュールし、Azure の VM に手動の介入なしで更新を適用する自動ゲスト パッチ適用を提供します。再起動なしの重要な更新へのホットパッチ、24 時間ごとの定期評価、Windows Server Update Services や Linux パッケージ リポジトリ経由で公開された更新もサポートします。

## 停止中や終了したインスタンスがまだ生むコスト

ライフ サイクル管理は、コストとデータ喪失が交わる場所です。EC2 インスタンスは状態を移り、課金の列は直感的ではありません。実行中のインスタンスは課金されます。停止中、停止済み、シャットダウン中のインスタンスはインスタンス使用料が課金されず、終了したものは再起動できません。ドキュメントは、インスタンスの状態にかかわらず課金が続くリソースもあり、EBS ボリュームと Elastic IP アドレスを例に挙げています。

| 状態 | 意味 | インスタンス使用料の課金 | データへの影響 |
|---|---|---|---|
| pending | 起動または開始の後、実行状態に入る準備 | いいえ | なし |
| running | 利用可能 | はい | なし |
| stopping | 停止の準備 | いいえ | インスタンス ストアのデータは停止と開始を越えて保たれない |
| stopped | シャットダウンされ利用不可、再起動可能 | いいえ | EBS ボリュームは停止後も残り課金される |
| shutting-down | 終了の準備 | いいえ | なし |
| terminated | 完全に削除され起動不可 | いいえ | ルートとアタッチされたボリュームは削除設定による |

3 月から停止している Pinehurst のサーバーは典型的な例です。コンピュートの料金はゼロで、だから誰も気づかず、EBS ボリュームはそれ以降毎月課金されています。同じページは、終了したインスタンスに適用されていたリザーブド インスタンスは期間の終わりまで課金され続けると記しています。リソースを終了しても、その背後のコミットメントが終わるとは限りません。

## 一時データと永続データが再構築のコストを決める

パッチの判断の大半を左右する区別は、データが操作を生き延びるかどうかです。一時ストレージはインスタンスに結び付きます。インスタンス ストア ボリュームはインスタンスの停止と開始で失われます。インスタンスが別のハードウェアに置かれる可能性があるからです。永続ストレージはインスタンスより長く生きます。EBS ボリューム、Azure のマネージド ディスク、共有ファイル システム、オブジェクト バケットです。

2 つの帰結があります。1 つ目は、再構築はステートレスな層では安く、状態を誤った場所に持つものでは高くつきます。アップロードをEC2 インスタンスストアに書くサーバーは次の停止でそれを失うので、アップグレード計画は先にデータを移すか、喪失を受け入れる必要があります。2 つ目は、停止したインスタンスはデータ保護の戦略ではないということです。ボリュームはまだ存在し金もかかりますが、本番データと同じアカウント、同じリージョン、同じ削除リスクにさらされています。

コンテナーは同じ点を鋭くします。コンテナー イメージは定義から再構築され、書き込み可能な層はコンテナーとともに消えます。生き延びる必要があるものはマウントされた永続ボリュームに入れます。これは、コンテナー プラットフォームがコンテナーの中をパッチするのではなく、コンテナーを置き換えてパッチできる理由でもあります。そうした作り方のフリートでは、パッチは新しいイメージ タグとローリング置き換えで、ウィンドウは時間ではなく分で測れます。

## サポート終了は日付、運用終了は判断

サポート終了は公開された日付です。その後にベンダーは修正の出荷を止め、後から見つかった脆弱性は未修正のままになります。運用終了は組織がそのリソースを使うのをやめる時点で、日付の付いた判断です。両者の間には、遅れの 1 か月ごとに増えるリスクがあり、同じく増える監査指摘があります。

廃止は手順の連なりで、削除ボタンではありません。リソースとその依存関係を棚卸しします。DNS レコード、ロード バランサーのターゲット、まだそこを指すバックアップ ジョブも含みます。データをどうするかを決めます。エクスポート、アーカイブ、または該当する保持規則の下での削除です。そこへ届く ID、鍵、サービス アカウントを無効にしてアクセスを外します。次にリソースとボリュームを削除し、繰り返す料金が止まったことを確認します。最後に証拠を残します。日付、承認者、データの処分、消えたコスト行です。

その最後の手順が、片付けを監査できる引退に変えます。リソースより長く残るコミットメントも捕まえます。存在しないサーバーのために買ったリザーブド インスタンスは、財務のレビューが 6 か月後に見つける行項目で、「なぜまだ払っているのか」への答えは、更新時に書くより廃止時に書く方が簡単です。

:::exam-lens バージョンの変化、状態の変化、ライフ サイクル

ここには保守に見えてそうでないものが 3 つあります。1 つ目は変更の大きさです。マイナー更新やサービス パックはリリースの中にとどまり自動化できますが、メジャー アップグレードはサポートの境界を越え、サポート対象のアップグレード手順または移行手順が必要です。2 つ目はリソースの状態です。停止したインスタンスはコンピュートの料金がかからず、ボリュームにはかかり続け、インスタンス ストアのデータを失っています。3 つ目はライフ サイクルの判断です。サポート終了はベンダーの日付、運用終了は自分たちの判断で、廃止にはデータの処分と証拠の記録が必要です。よくある誤りは、パッチ ツールがメジャー アップグレードを行うと考えること、停止したインスタンスがローカル ディスクを守ると考えることです。

:::

:::warning 家賃を払い続ける停止中のサーバー

チームが休暇の前に開発サーバーを止め、1 月に再開するつもりでした。誰も再開しません。コンピュートの料金がレポートから消えるので、リソースはコスト レビューから落ちますが、アタッチされたボリュームとリザーブド インスタンスのコミットメントは課金を続けます。数か月後の片付けで、古い資格情報、未パッチのソフトウェア、誰も特定できないデータが見つかります。停止するインスタンスには所有者と有効期限を設定します。

:::

## 監査指摘に戻る

Pinehurst は 6 台すべての扱いを決めます。所有者が保存方針を確認した後、停止中の 1 台の記録をアーカイブし、復元できることを確かめてから古いボリュームを削除します。別の 2 台はワークロードをマネージド プラットフォームに移して廃止します。残る 3 台には新しいイメージを適用します。火曜の夜にまず 1 台で試し、カナリアの結果を確認してから最後の 2 台の作業を計画します。

検査レポートは日付、承認者、止まったコスト行を記録します。次の指摘はすでに予測できます。フリートは次の監査サイクルの前にもう一度アップグレードが必要で、予定はすでにカレンダーに入っています。これが保守プログラムと慌ただしさの違いです。
