---
id: cplus-l-1.11
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.11]
lang: ja
title: "機械学習と IoT サービス、それぞれが担う仕事"
summary: "事前構築済みの AI 機能が答える狭い問い、画像 API が返すものとレビューを置く場所、センサーからゲートウェイとブローカーを経て保存に届く IoT の測定値をたどります。"
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2027-01-02
    expect:
      - "revises the guidelines in response to the july 2025"
      - "a set of guidelines for voluntary use"
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT (AWS)"
    checked: 2027-01-02
    expect:
      - "the cloud services that connect your iot devices"
      - "publish and subscribe to messages"
  - url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
    title: "What is Amazon Rekognition (AWS)"
    checked: 2027-01-02
    expect:
      - "detect objects, text, unsafe content"
  - url: https://docs.aws.amazon.com/rekognition/latest/dg/how-it-works-types.html
    title: "Understanding Rekognition's types of analysis (AWS)"
    checked: 2027-01-02
    expect:
      - "the types of analysis that the amazon rekognition image api"
      - "amazon rekognition custom labels can identify the objects and scenes in images that are specific to your business needs by training a machine learning model."
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/protocols.html
    title: "Device communication protocols (AWS IoT Core)"
    checked: 2027-01-02
    expect:
      - "publish and subscribe"
      - "protocol overhead"
  - url: https://airc.nist.gov/AI_RMF_Knowledge_Base/AI_RMF/
    title: "AI Risk Management Framework (NIST)"
    checked: 2027-01-02
    expect:
      - "intended for voluntary use"
      - "Govern, Map, Measure, and Manage"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Hollowbrook Dairy のコールド チェーン

Hollowbrook Dairy は温度センサーを付けたタンカーで牛乳を運びます。ドライバーは今、測定値を紙に記録しており、温まった積荷の苦情調査には 3 日かかります。どのタンカー、どの経路、どの時刻かを誰も言えないからです。運用マネージャーは、リアルタイムのアラート、検索できる履歴、納品書の印字バッチ コードを打ち直さずに読む方法を求めています。クラウド サービスの予算はありますが、データ サイエンスのチームはありません。

:::

## 事前構築済み AI サービスは 1 つの狭い問いに答える

クラウド プロバイダーの AI サービスは通常、学習させるモデルではなく API です。画像、テキスト、音声ファイルなどの入力を送ると、ラベル、文字起こし、翻訳文字列、スコアという構造化された答えが返ります。目標の分類はこれらの API に対応します。テキスト認識は画像内の文字を返し、テキスト翻訳は同じ文を別の言語で返し、画像認識は物体と場面を返し、感情分析は極性を返し、音声認識は文字起こしを返し、音声合成は音声を返し、生成 AI は生成したテキストやメディアを返します。

実務上の帰結は、作業がモデル構築から統合とレビューへ移ることです。Hollowbrook のスタッフは誰もモデルを学習しません。誰かがカメラか書類スキャナーを `API` に接続し、結果を保存し、答えが誤っていたら何が起きるかを決めます。

## 画像 API: Rekognition が返すもの

`Amazon Rekognition` は画像と動画を分析するマネージド サービスです。API には、物体や場面のラベル付け、文字検出、コンテンツ モデレーション、顔分析など、それぞれ別の処理があります。保存済み動画とストリーミング動画で利用できる処理は同じではありません。選ぶ前に、対象のメディア形式がその処理でサポートされるか確認します。`Rekognition Custom Labels` は別の機能で、業務固有の物体や場面を扱うため、ラベル付きの例を使ってチームがモデルを学習させます。事前構築済みのラベル検出ではありません。モデレーション応答には検出ラベルと信頼度が含まれ、カテゴリごとのしきい値を決める材料になります。

| 機能 | 入力 | 呼び出し側が使う出力 |
|---|---|---|
| テキスト検出 | 印字ラベルの写真 | 認識した文字列とその位置 |
| 物体と場面のラベル | 画像か動画のフレーム | 信頼度スコア付きのラベル |
| 不適切コンテンツ | ユーザーがアップロードした画像 | コンテンツ ラベルとスコア |
| 顔比較 | 2 つの顔画像 | 類似度スコアと一致の判断 |
| カスタム ラベル | 製品の画像 | 業務固有のクラス |

乳業では、テキスト検出が納品書のバッチ コードを読み、カスタム ラベルは返却クレートの写真の損傷を分類できます。どちらも `API` 呼び出しで、どちらも人かルールが判断すべき信頼度スコアを返します。

## 人のレビューが入る場所

`API` の結果が自動的に確認済みの事実になるわけではありません。処理によっては信頼度が返り、別の処理では検証を要する結果が返ります。文字検出は桁を読み違えることがあり、感情分析は皮肉を読み違え、モデレーションは見落としや誤検出を起こすことがあります。本番設計では、結果の確認方法、不確かなケースの送付先、苦情を後から調べるために入力ごとの応答を記録する方法を定めます。

ガバナンスは設計の一部で、後付けの書類ではありません。`NIST` は任意の AI リスク管理フレームワークを公開しており、2023 年の初版は、信頼性を最初の設計から開発、デプロイ、評価まで目標として扱うよう組織に求めています。フレームワークは改訂中で、`NIST` は 2026 年 12 月に更新草案を公開し、2027 年 2 月 8 日まで意見を募っています。小さなチームにとって実務的な版は短いものです。そのサービスを何に使い、どんなデータを見せ、低い信頼度の結果を誰がレビューし、誤った答えをどう直すかを書き留めます。モデルがゲートでの顔照合のように人について判断するなら、監査者が求めるのはその記録です。

## IoT はセンサーからクラウドまでの連鎖

IoT ソリューションは連鎖で、各リンクに仕事があります。センサーは温度、振動、位置、流量を測ります。ゲートウェイは 1 つ以上のセンサーから測定値を集め、多くの場合に短距離無線で受け、上り回線が落ちるとバッファし、クラウドへ転送します。クラウド側はメッセージを受け取り、経路付けし、保存し、アクションを起こします。

`AWS IoT Core` がその絵の中のマネージド サービスです。機器を他の機器と他の `AWS` サービスへ接続し、`MQTT` と `MQTT over WebSockets Secure` の publish と subscribe を支えるメッセージ ブローカーを動かします。機器は `HTTPS` でも publish できます。低電力長距離の機器には、`AWS IoT Core for LoRaWAN` が `LoRaWAN` 機器とゲートウェイを接続して管理し、`LoRaWAN` ネットワーク サーバーを運用する必要をなくします。機器向け `SDK` はプロトコルを手で組まずにメッセージを送受信させます。

```text
topic:  dairy/tanker-12/temperature
payload: {"ts": "2027-01-02T05:10:00Z", "c": 3.8, "battery": 91}
rule:   if c > 6.0 for 10 minutes, publish to the operations alert topic
```

トピックは経路付けのキーです。ブローカーは、トピックに一致する購読を持ち、アクセス ポリシーで許可された接続中の購読者へメッセージを届けます。そのため、機器が個々の利用者を知らなくても、アラート ルール、履歴ストア、ダッシュボードが同じ測定値を受け取れます。

## 機器と回線に合うプロトコルを選ぶ

プロトコルは制約に従います。低帯域の無線でバッテリー駆動のセンサーは、小さなメッセージと長いスリープが要ります。商用電源と携帯回線を持つゲートウェイは、`TLS` と大きなペイロードを使えます。

| プロトコル | パターン | 強み | 制約 |
|---|---|---|---|
| `MQTT` | `TCP` 上の publish と subscribe | 小さなメッセージ、多数の購読者 | 持続的な接続が要る |
| `MQTT over WSS` | `WebSocket` 上の publish と subscribe | プロキシとファイアウォールを通る | 素の `MQTT` よりオーバーヘッドが大きい |
| `HTTPS` | 要求と応答 | 使い慣れたツール、ステートレス | 機器は要求ごとに問い合わせるか送る |
| `LoRaWAN` | 長距離、低電力の無線 | 低電力で長距離のリンク向けに設計 | 小さなペイロードと低いメッセージ頻度が一般的な制約 |

設計の選択が 2 つ続きます。1 つ目、ゲートウェイが集約できるなら高頻度の生の測定値をクラウドへ送りません。1 分に 1 つの要約を報告するゲートウェイの方が安く、保存も簡単です。2 つ目、機器の資格情報をアプリケーションの資格情報と分けます。侵害されたセンサーは、自分のトピックにだけ publish できるべきです。

## サービスをアーキテクチャに置く

乳業の設計は今 4 つの部分を持ちます。センサーが温度をトピックへ publish します。ルールがトピックを見て、測定値がある時間しきい値を越えたらアラートを上げます。2 つ目のルールが納品書の画像を `Rekognition` へ送ってテキスト検出し、バッチ コードを出荷レコードの隣に書きます。人がアラートと、信頼度しきい値を下回る検出をレビューします。

その分担が目標の要点です。AI サービスは知覚、文字起こし、言語を扱い、IoT サービスは機器の識別、メッセージ輸送、経路付けを扱い、通常のコンピューティングとストレージが結果を保持してルールを動かします。要件が来たら、3 つの仕事のどれかを決めます。写真から文字を読む要件は知覚の仕事です。動くトラックから測定値を集める要件は輸送の仕事です。1 年分の測定値を保つ要件はストレージの仕事です。

:::exam-lens 知覚、輸送、記録保持

目標 1.11 は、現代的なサービスをソリューションに置くことを扱います。1 つの規則を使います。サービスがする仕事を名指しします。メディアから文字、ラベル、顔、音声を読むのは事前構築済み AI API、測定値を機器からクラウドへ運ぶのはブローカーとプロトコルを持つ IoT サービス、結果を保存して問い合わせるのは通常のストレージです。よくある誤りは、翻訳か文字起こしだけで足りる仕事に画像 API を選ぶこと、機器がデータベース ドライバーで接続すると考えることです。もう 1 つは、信頼度スコアを判断として扱うことです。スコアには、何かが動く前にしきい値とレビューの経路が要ります。

:::
