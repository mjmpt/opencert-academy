---
id: dva3-l-4.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
- dva3-1.2
lang: ja
title: 'Lambdaのパフォーマンス: コールドスタート、同時実行数、VPCアクセス'
summary: 実行環境のライフサイクル、コールドスタートとその低減方法、予約済み同時実行数とプロビジョニング済み同時実行数、メモリのチューニング、プライベートなVPCリソースへの接続について説明します。
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html
  title: Understanding the Lambda execution environment lifecycle
  checked: 2026-12-13
  expect:
  - init
  - cold start
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
  title: Understanding Lambda function scaling
  checked: 2026-12-13
  expect:
  - reserved concurrency
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency and provisioned concurrency
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html
  title: Giving Lambda functions access to resources in an Amazon VPC
  checked: 2026-12-13
  expect:
  - subnets
  - security groups
- url: https://docs.aws.amazon.com/lambda/latest/dg/best-practices.html
  title: Best practices for working with Lambda functions
  checked: 2026-12-13
  expect:
  - handler
---

:::brief VPC 接続 Lambda がコールドスタートと下流接続枯渇に直面
チェックアウトAPIはLambdaで動いています。09:00に最初の顧客が4秒の応答時間を経験しますが、その後はすべて高速になります。フラッシュセールの最中には関数が同時実行数の上限に達し、同じアカウント内の他の関数がスロットリングされ始めます。さらに、プライベートなRDSデータベースを読み取る関数は、誰かがVPCに接続した後で公開の決済APIに到達できなくなります。これらは3つの異なるLambdaの動作であり、それぞれに文書化された設定項目があります。
:::

## コールドスタート、プロビジョンド同時実行、VPC 接続を扱う

### 実行環境のライフサイクル

Lambdaは、コードを**実行環境**の中で実行します。実行環境とは、ランタイム、コード、レイヤーを含む分離されたサンドボックスです。実行環境の一生には3つのフェーズがあります。

1. **Init**: Lambdaが実行環境を起動し、拡張機能とランタイムを読み込み、**ハンドラーの外側**でコード(インポート、クライアントの作成、グローバル変数)を実行します。
2. **Invoke**: イベントに対してハンドラーが実行されます。
3. **Shutdown**: 一定期間使われなかった後、Lambdaが実行環境を終了します。

**コールドスタート**とは、先にInitフェーズを実行しなければならない呼び出しのことです。**ウォーム**な呼び出しは既存の実行環境を再利用するため、Initをスキップします。再利用は保証されないので、正しさをそれに依存させてはいけません。ただし速度のためには活用すべきです。SDKクライアント、データベース接続、読み込み済みの設定は**ハンドラーの外側**で作成し、実行環境ごとに一度だけ構築されるようにしてください。

コールドスタートを長くする要因には、大きなパッケージやイメージ、重いインポート、ランタイムの起動の遅さ(Javaや.NETは、調整しない限りPythonやNode.jsより起動が遅くなります)、ネットワークのセットアップ、シークレットの取得などInit内で行う処理があります。依存関係を減らす、インポートを遅らせる、軽量なランタイムを選ぶ、メモリを増やす(CPUが増えるため初期化が速くなります)、事前ウォーム用の機能(プロビジョニング済み同時実行数、対応ランタイムではSnapStart)を使う、といった方法で短縮できます。

### 同時実行数

**同時実行数**とは、同時にリクエストを処理している実行環境の数です。1つの実行環境は一度に1つのリクエストしか処理しません。すべての実行環境が使用中のときにリクエストが届くと、Lambdaは上限まで新しい実行環境を作成します。

- リージョンごとの**アカウント同時実行数のクォータ**です(クォータのページでは既定値が1,000と示されており、引き上げ可能です)。すべての関数がこの枠を共有します。
- 関数ごとの**スケーリングレート**です(関数ごとに10秒あたり1,000個の実行環境)。

需要がこの上限を超えると、Lambdaは**スロットリング**を行います。同期的な呼び出し元は`429`(`TooManyRequestsException`)を受け取り、非同期のイベントはキューに入れられて再試行され、ポーリング型のソースは処理速度が落ちます。

関数が使える分を決める設定は2つあります。

| 設定 | 役割 | コスト | 使う場面 |
|---|---|---|---|
| **予約済み同時実行数** | 関数にアカウントの枠の一部を保証し、**その数で上限も設けます**。0に設定すると関数を停止できます。 | 無料 | 重要な関数がリソースを奪われないように守る、または下流のデータベースへの接続が多くなりすぎないように抑える |
| **プロビジョニング済み同時実行数** | 指定数の実行環境を初期化済みの状態で待機させ、それらの呼び出しではコールドスタートが発生しないようにします | プロビジョニングした分の料金 | 予測可能なピークがあり、レイテンシに敏感なトラフィック |

プロビジョニング済み同時実行数は、`$LATEST`ではなく**バージョンまたはエイリアス**に適用します。Application Auto Scalingでスケジュールを設定できます(たとえば09:00の前に増やし、夜間に減らします)。プロビジョニング数を超えるリクエストは、通常のオンデマンドの実行環境を使います。

### メモリのチューニング

メモリの量はCPUの量を決めます。関数は、メモリを増やしても同じかそれより安いコストで**速く**動くことがあります。料金はメモリ量と実行時間の積で決まるためです。最適なポイントを見つける方法は、複数のメモリサイズで関数を実行し、実行時間とコストを比較することです。オープンソースのAWS Lambda Power Tuningツールは、Step Functionsを使ってこの作業を自動化します。CloudWatchでは、REPORTのログ行に`Max Memory Used`が表示されるため、割り当てが過剰になっていないかを確認できます。

### プライベートリソースへの接続: VPC内のLambda

デフォルトでは、関数はAWSが管理するネットワーク内で動きます。このネットワークはインターネットへの送信アクセスを持ちますが、VPC内のプライベートサブネットには到達できません。RDSインスタンス、ElastiCacheクラスター、内部サービスに到達するには、関数に**サブネット**と**セキュリティグループ**を指定してVPCに接続します。Lambdaは、それらのサブネットにElastic Network Interfaceを作成します(Hyperplaneを通じて、実行環境間で共有されます)。

VPCに接続された関数はデフォルトのインターネットアクセスを失います。その関数は**あなたの**サブネットのルートテーブルを使います。インターネットへの送信呼び出しを行うには、関数を**プライベートサブネット**に置き、パブリックサブネットにある**NATゲートウェイ**へのルートを設定します。AWSサービスについては、**VPCエンドポイント**を作成すればNATを経由せずに済みます。S3とDynamoDBにはゲートウェイエンドポイント、ほとんどの他のサービス(Secrets ManagerやSQSなど)にはインターフェイスエンドポイントを使います。また、セキュリティグループが送信トラフィックを許可していること、そして接続先のセキュリティグループが関数のセキュリティグループからの受信を許可していることを確認してください。

プライベートリソースが必要でない限り、関数をVPCに接続しないでください。セットアップが増えるうえ、NATゲートウェイには時間単位と1GBあたりの料金がかかります。

### データベース接続

各実行環境は自分の接続を保持します。数百の同時実行環境があると、リレーショナルデータベースの接続数が不足することがあります。**Amazon RDS Proxy**は接続をプールして共有するため、関数がデータベースの接続を使い果たすことを防げます。関数の予約済み同時実行数を設定して、並列度を制限することもできます。

**ウォーム再利用を前提にすること。** 速度のためにキャッシュし、正しさのためには決してキャッシュに頼らないでください。

```oca-lab
{
  "id": "dva3-l-4-3b-lambda-perf-triage",
  "type": "branch",
  "title": "Lambda のコールドスタートと VPC タイムアウトを診断する",
  "prompt": "VPC 内の Lambda が Secrets Manager 呼び出しでタイムアウトし、朝のピークに Init Duration が急増します。修正策を選んでください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "start": "vpc",
  "nodes": {
    "vpc": {
      "prompt": "関数は NAT ゲートウェイも VPC エンドポイントもないプライベートサブネットにあります。タイムアウトの原因は何ですか。",
      "choices": [
        {
          "label": "Secrets Manager への経路がないため、インターフェース VPC エンドポイントまたは NAT を追加する",
          "next": "cold",
          "verdict": "best",
          "outcome": "VPC 内から Secrets Manager への接続性が回復しました",
          "explain": "プライベートサブネットは NAT か VPC エンドポイントなしでは公開 AWS エンドポイントへ到達できません。"
        },
        {
          "label": "Lambda の予約済み同時実行数を 500 に増やす",
          "verdict": "avoid",
          "outcome": "500 件すべてが経路不足でタイムアウトし続けます",
          "explain": "同時実行上限を変えても VPC ルーティング不足は解消しません。"
        }
      ]
    },
    "cold": {
      "prompt": "接続は回復しましたが、朝の急増時に数秒の Init Duration が出ています。コールドスタートへの直接対策はどれですか。",
      "choices": [
        {
          "label": "ピーク時間帯にプロビジョンド同時実行を有効化し、SDK 初期化をハンドラー外へ移す",
          "verdict": "best",
          "outcome": "事前初期化された環境が急増トラフィックを処理しました",
          "explain": "プロビジョンド同時実行が環境を事前起動しコールド初期化を省きます。"
        },
        {
          "label": "起動コスト節約のためメモリを 128 MB に下げる",
          "verdict": "avoid",
          "outcome": "CPU 低下で初期化がさらに遅くなりました",
          "explain": "メモリ削減は初期化時の CPU 割り当ても減らします。"
        }
      ]
    }
  }
}
```

## 接続を再利用し NAT または VPC エンドポイントの到達性を確認する

09:00の遅延を調べます。CloudWatch Logsでは、コールドスタートはREPORT行の`Init Duration`に表れます。

```
REPORT RequestId: 7a1f... Duration: 112.40 ms Billed Duration: 113 ms
Memory Size: 512 MB Max Memory Used: 98 MB Init Duration: 3412.55 ms
```

Initの時間が約3.4秒であれば、重いインポートや大きなパッケージが原因である可能性があります。クライアントの作成はハンドラーの外に移し、めったに使わないライブラリは遅延読み込みにします。

```python
import os, json
import boto3                               # runs once per environment

ssm = boto3.client("ssm")
_config = None                             # cached after the first call

def get_config():
    global _config
    if _config is None:                    # lazy, once per environment
        _config = json.loads(ssm.get_parameter(Name=os.environ["CFG"])["Parameter"]["Value"])
    return _config

def handler(event, context):
    cfg = get_config()
    import pandas as pd                    # only on the code path that needs it
    ...
```

朝の予測可能なトラフィックに備えて、エイリアスにプロビジョニング済み同時実行数を設定し、負荷の大きい関数の上限を決めます。

```bash
aws lambda put-provisioned-concurrency-config \
  --function-name checkout --qualifier prod \
  --provisioned-concurrent-executions 20

aws lambda put-function-concurrency \
  --function-name report-export --reserved-concurrent-executions 50
```

VPCの問題については、関数からプライベートサブネットのルートでNATゲートウェイに届くようにするか(または、呼び出すAWSサービス向けのインターフェイスVPCエンドポイントを用意します)。そのうえで関数を接続します。

```bash
aws lambda update-function-configuration --function-name orders-db \
  --vpc-config SubnetIds=subnet-0a1,subnet-0b2,SecurityGroupIds=sg-0f3
```

次に、それらのサブネットのルートテーブルで`0.0.0.0/0`がNATゲートウェイに向いていることを確認します。実行ロールには、マネージドポリシーの`AWSLambdaVPCAccessExecutionRole`の権限も必要です(ネットワークインターフェイスを作成および削除するためです)。

フラッシュセールへの対策は次のとおりです。Service Quotasでリクエストしてアカウントのクォータを引き上げ、チェックアウトのエイリアスにプロビジョニング済み同時実行数を設定し、バッチ関数に予約済み同時実行数を設定してチェックアウトの枠が奪われないようにします。

:::predict 予約済み同時実行（reserved concurrency）は AWS Lambda のコールドスタートを解消しますか。
いいえ。予約済み同時実行は最大同時実行数を確保・制限するだけで、事前初期化を行うのはプロビジョンド同時実行です。
:::

:::warning プライベートリソースが不要なのに Lambda を VPC へ接続しない
- **ハンドラーの中でクライアントを作成すること。** 呼び出しのたびに初期化の時間がかかり、接続を使い尽くすおそれがあります。
- **`$LATEST`にプロビジョニング済み同時実行数を設定すること。** サポートされていません。バージョンまたはエイリアスを使ってください。
- **予約済み同時実行数を保証だけだと考えること。** これは厳しい上限でもあります。低すぎる値を設定すると、自分の関数がスロットリングされます。
- **関数をVPCに接続してインターネットへのアクセスを失うこと。** NATゲートウェイかVPCエンドポイントを追加してください。関数のインターフェイスにはパブリックIPがないため、パブリックサブネットがあっても解決しません。
- **タイムアウトだけを調整すること。** メモリはCPUを制御します。複数のメモリサイズで測定してください。
- **プロキシなしで、呼び出しごとに新しいデータベース接続を開くこと。** 同時実行数によって接続数が掛け算で増えます。RDS Proxyを使ってください。
:::

:::exam-lens 予約済み同時実行とプロビジョンド同時実行を区別する
- InitとInvoke、コールドスタートを説明し、初期化コードをどこに置くかを判断できるようにします。
- 症状から、予約済み同時実行数とプロビジョニング済み同時実行数のどちらを選ぶかを決められるようにします。枠の不足や保護が問題なのか、コールドスタートのレイテンシが問題なのかを見分けます。
- スロットリング(`429`)を、クォータ、予約済み同時実行数、または前段のキューによって解決できるようにします。
- Lambda関数にプライベートネットワークへのアクセスを与え、NATまたはVPCエンドポイントで送信アクセスを復旧させます。
- 測定によってメモリをチューニングし、接続数の圧迫にはRDS Proxyを使います。

重要なポイント:

- 初期化コードは実行環境ごとに1回だけ実行されます。クライアントの作成と設定の読み込みはハンドラーの外側で行ってください。
- 同時実行数は、並列に動いている実行環境の数です。アカウントの枠は共有され、既定のクォータは1,000です。
- 予約済み同時実行数は保証と上限を兼ねます。プロビジョニング済み同時実行数はコールドスタートをなくしますが、費用がかかります。
- VPCへの接続はプライベートリソースが必要な場合に限り、送信呼び出しのためのNATまたはエンドポイントを計画してください。
- メモリを増やすとCPUも増えます。測定してチューニングしてください。
:::
