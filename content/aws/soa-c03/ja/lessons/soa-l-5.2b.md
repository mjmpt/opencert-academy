---
id: soa-l-5.2b
exam: soa-c03
exam_version: exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)
objective_ids:
- soa-5.2
lang: ja
title: Route 53 Resolver エンドポイント、転送ルール、パブリック DNS クエリログの設定
summary: Resolver のインバウンドとアウトバウンドのエンドポイントと転送ルールで、オンプレミスネットワークと VPC の間の名前解決を行い、パブリック DNS クエリを CloudWatch Logs に記録します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resolver.html
  title: Resolving DNS queries between VPCs and your network
  checked: 2026-12-08
  expect:
  - Inbound Resolver endpoints
  - Outbound Resolver endpoints
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/query-logs.html
  title: Public DNS query logging
  checked: 2026-12-08
  expect:
  - Public DNS query logging
  - CloudWatch Logs
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resolver-dns-firewall-overview.html
  title: How Resolver DNS Firewall works
  checked: 2026-12-08
  expect:
  - DNS Firewall
  - associate
review:
  expert:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ある会社が、データセンターを VPN で VPC に接続しています。クラウド上の開発者は、オンプレミスの ERP システムのホスト名を解決できず、オンプレミスのサーバーは、VPC 内のプライベートデータベースの名前を解決できません。ネットワークチームは、セキュリティレビューから過去 30 日間の DNS の証拠を求められているため、クラウドのワークロードがどの名前を照会しているかも把握する必要があります。変更作業は次の火曜日です。両方向の名前解決を設定し、レビューで指定されたパブリックゾーンのクエリログを有効にする必要があります。

このレッスンは、試験のドメイン 5.2 に含まれるハイブリッドネットワークの DNS の部分を扱います。Route 53 Resolver は、VPC の DNS クエリに応答します。インバウンドエンドポイントは、オンプレミスのクライアントが VPC のリゾルバーに照会できるようにします。アウトバウンドエンドポイントと転送ルールは、選んだドメインのクエリを VPC からオンプレミスの DNS サーバーへ送ります。クエリログは、パブリックホステッドゾーンに対して Route 53 が応答したクエリを記録します。
:::

## 押さえておくべきこと

### Route 53 Resolver と VPC リゾルバー

すべての VPC には、VPC 内のリソースとパブリックの名前に対する DNS クエリに応答する組み込みのリゾルバーがあります。Route 53 Resolver は、そのリゾルバーの背後にあるサービスです。VPC に関連付けられたプライベートホステッドゾーンを解決するために、VPC 内で DNS サーバーを動かす必要はありません。VPC の外の名前については、権威 DNS サーバーがオンプレミスにある場合に、リゾルバーのエンドポイントとルールが必要です。

リゾルバーは 2 つの方向を扱います。オンプレミスから AWS 内の名前へのクエリはインバウンドのクエリです。AWS からオンプレミスの名前へのクエリはアウトバウンドのクエリです。それぞれの方向には、独自のエンドポイントの種類が必要です。

### インバウンドエンドポイントとアウトバウンドエンドポイント

Resolver のドキュメントでは、2 種類のエンドポイントを定義しています。インバウンドの Resolver エンドポイントは、オンプレミスネットワークまたは別の VPC から、ご自身の VPC への DNS クエリを許可します。オンプレミスの DNS サーバーは、AWS の名前に対するクエリを、インバウンドエンドポイントの IP アドレスに転送します。アウトバウンドの Resolver エンドポイントは、ご自身の VPC から、オンプレミスネットワークまたは別の VPC への DNS クエリを許可します。エンドポイントは、対象の DNS サーバーへクエリを送信します。

各エンドポイントはサブネットに配置され、それらのサブネットに IP アドレスを持ちます。このレッスンの例では、異なるアベイラビリティーゾーンの 2 つのサブネットを使います。各エンドポイントはセキュリティグループを使い、そのグループは使う方向で、ポート 53 の DNS トラフィックを許可する必要があります。正確な要件は、Resolver のドキュメントで確認してください。

### 転送ルール

転送用の Resolver ルールは、アウトバウンドエンドポイントに、どのドメインをどのターゲット IP アドレスへ送るかを指示します。ドキュメントによると、Resolver ルールでは、ドメイン名ごとに 1 つの転送ルールを作成し、DNS クエリを転送したいドメインを指定できます。ルールは VPC に関連付けられるため、その VPC のすべてのリソースがルールに従います。`corp.example.com` のルールは、そのドメインのクエリをオンプレミスの DNS サーバーへ送ります。ほかの名前のクエリは、通常の VPC の解決に従います。

よくある障害はルールの欠落です。その場合、オンプレミスの名前はパブリックの DNS の回答に解決されるか、まったく回答されません。テストでは、VPC 内のインスタンスから名前を照会し、ルールと関連付けを確認します。

### パブリック DNS クエリログ

Route 53 のクエリログは、ホステッドゾーンに対して Route 53 が応答した DNS クエリを記録します。パブリック DNS クエリログのページでは、クエリログを設定すると、Route 53 がログを CloudWatch Logs に送ると説明されています。ログは CloudWatch Logs のツールで読み、保持期間を変更でき、ログを Amazon S3 にエクスポートすることもできます。このページでは、クエリログには DNS リゾルバーが Route 53 に送ったクエリだけが含まれることも説明されています。そのため、ワークロードが行うすべてのクエリが表示されるわけではありません。

ログには、クエリ名、クエリの種類、NoError や ServFail などの応答コードが表示されます。これらはレビューの証拠になります。ただし、キャッシュを経由したクライアントの完全な経路は示しません。

### Resolver DNS Firewall

Resolver DNS Firewall は、VPC から出る DNS クエリをドメイン名でフィルタリングする、別の制御です。ドメインリストとルールをルールグループにまとめ、そのルールグループを VPC に関連付けます。DNS Firewall のページでは、この関連付けの手順が説明されています。DNS Firewall のルールグループは、VPC に関連付けられるまで何もしません。

### 比較

| 必要な機能 | 機能 | 方向 | 実行される場所 |
|---|---|---|---|
| オンプレミスのクライアントが AWS のプライベートな名前を解決する | インバウンドエンドポイント | オンプレミスから VPC へ | VPC 内のサブネット |
| VPC のリソースがオンプレミスの名前を解決する | 転送ルールを持つアウトバウンドエンドポイント | VPC からオンプレミスへ | VPC 内のサブネット |
| パブリックなクエリの証拠 | パブリック DNS クエリログ | Route 53 の応答 | CloudWatch Logs |
| ドメインで送信 DNS をフィルタリングする | Resolver DNS Firewall | VPC からインターネットへ | VPC に関連付けたルールグループ |

## 実際の仕組み

異なるアベイラビリティーゾーンの 2 つのサブネットに、インバウンドエンドポイントとアウトバウンドエンドポイントを作成します。以下のコマンドは、サブネットとセキュリティグループのプレースホルダー ID を使います。作成リクエスト ID は、リクエストごとに一意である必要があります。

```bash
aws route53resolver create-resolver-endpoint \
  --creator-request-id inbound-2026-12-10 \
  --security-group-ids sg-0dns0example \
  --direction INBOUND \
  --ip-addresses SubnetId=subnet-0a0example,Ip=10.10.1.10 SubnetId=subnet-0b0example,Ip=10.10.2.10

aws route53resolver create-resolver-endpoint \
  --creator-request-id outbound-2026-12-10 \
  --security-group-ids sg-0dns0example \
  --direction OUTBOUND \
  --ip-addresses SubnetId=subnet-0a0example SubnetId=subnet-0b0example
```

上記のコマンドのアウトバウンドエンドポイントには固定の IP アドレスを指定していないため、Route 53 Resolver が割り当てます。転送ルールはアウトバウンドエンドポイントを使うため、出力からエンドポイント ID を記録してください。

次に、オンプレミスのドメインの転送ルールを作成します。ターゲット IP アドレスはオンプレミスの DNS サーバーです。

```bash
aws route53resolver create-resolver-rule \
  --creator-request-id rule-corp-2026-12-10 \
  --rule-type FORWARD \
  --domain-name corp.example.com \
  --target-ips Ip=192.168.50.2,Port=53 \
  --resolver-endpoint-id rslvr-out-0example \
  --name corp-example-forward

aws route53resolver associate-resolver-rule \
  --resolver-rule-id rslvr-rr-0example \
  --vpc-id vpc-0app0example
```

ルールは、関連付けの後にその VPC で有効になります。その VPC のインスタンスから、オンプレミスの名前に対して `dig` でテストし、回答がオンプレミスのサーバーから来ていることを確認します。

最後に、レビューで指定されたゾーンのパブリッククエリログを有効にします。ログ用に CloudWatch Logs のロググループを作成し、ホステッドゾーン ID とロググループの ARN を指定してクエリログの設定を作成します。本番環境で適用する前に、クエリログのページで正確なリージョンの要件を確認してください。

```bash
aws route53 create-query-logging-config \
  --hosted-zone-id Z0EXAMPLE123456 \
  --cloud-watch-logs-log-group-arn arn:aws:logs:us-east-1:111122223333:log-group:/aws/route53/shop.example.com
```

転送のテストの出力とエンドポイント ID の一覧を、変更記録に残してください。オンプレミスの IP アドレスを、公開される文書に貼り付けないでください。

```oca-lab
{
  "id": "soa-52b-resolver-path-branch",
  "type": "branch",
  "title": "DNS クエリの経路をたどる",
  "prompt": "Resolver の証拠をもとに次に行う管理上の確認を選びます。",
  "start": "vpc-query",
  "nodes": {
    "vpc-query": {
      "prompt": "VPC のワークロードはパブリック名を解決できますが、files.corp.example の検索は失敗します。VPC にはアウトバウンド Resolver エンドポイントと corp.example のルールがあります。最初に何を確認すべきですか？",
      "choices": [
        {
          "label": "プライベート名にはインバウンド転送が必要なので、新しいインバウンドエンドポイントで VPC Resolver を置き換える。",
          "verdict": "avoid",
          "outcome": "提案されたエンドポイントの方向はクエリの送信元と宛先に合っていません。",
          "explain": "クエリは VPC ワークロードから発生し、オンプレミス DNS に送られます。アウトバウンドエンドポイントと一致する転送ルールがこの方向に使われます。インバウンドエンドポイントは外部ネットワークから VPC に送信されるクエリを受信します。"
        },
        {
          "label": "転送ルールがこの VPC に関連付けられ、ターゲット IP が承認済みのオンプレミス DNS サーバーであることを確認する。",
          "verdict": "best",
          "outcome": "この確認で、この VPC が一致するサフィックスを意図した Resolver に送るかを検証できます。",
          "explain": "パブリック名の解決により VPC Resolver が利用可能だとわかります。失敗は社内サフィックスに限られるため、ルールの関連付けとターゲットアドレスが確認すべき証拠です。",
          "next": "return-path"
        }
      ]
    },
    "return-path": {
      "prompt": "ルールは関連付け済みで正しい DNS サーバーを指定していますが、クエリログにはタイムアウトまで応答がありません。次にどの証拠を確認すべきですか？",
      "choices": [
        {
          "label": "設定されたターゲットアドレスについて、エンドポイントのセキュリティグループ、ネットワーク到達性、オンプレミス DNS の応答経路を確認する。",
          "verdict": "best",
          "outcome": "調査対象が転送クエリの送信と応答の両方に広がります。",
          "explain": "正しいルールは意図した転送判断を示しますが、パケットがターゲットに届くことや応答が戻れることまでは証明しません。タイムアウトの時間帯にエンドポイント設定とネットワーク経路の両方向を比較してください。"
        },
        {
          "label": "同じ転送ルールをもう1つ追加し、重複ルールで応答欠落が直ると考える。",
          "verdict": "avoid",
          "outcome": "ルールの重複では応答がない理由を説明できません。",
          "explain": "既存の一致するルールは関連付け済みで、想定したサーバーをターゲットにしています。残る証拠は通信経路またはサーバー応答に関するものです。同じルールを追加しても失敗した区間を検証できず、曖昧さが増します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **VPC からオンプレミスへのクエリにインバウンドエンドポイントを使うこと。** インバウンドは VPC に届くクエリ用です。外に出るクエリには、転送ルールを持つアウトバウンドを使います。
- **転送ルールを作成し、関連付けを忘れること。** VPC に関連付けられていないルールは、その VPC に効果がありません。
- **エンドポイントのセキュリティグループでポート 53 をブロックすること。** 必要なクエリの方向で、ポート 53 を許可してください。
- **クエリログにすべての DNS クエリが表示されると期待すること。** パブリックのクエリログは、リゾルバーがゾーンについて Route 53 に送ったクエリを記録します。
- **DNS Firewall のルールグループを関連付けずに作成すること。** ルールグループは、VPC に関連付けられるまで何もフィルタリングしません。
- **VPC の外からテストすること。** 転送ルールは、関連付けられた VPC のリソースからのクエリに適用されるため、VPC の内側からテストしてください。
:::

:::predict VPC のワークロードはパブリック名を解決できますが、corp.example へのクエリはタイムアウトします。転送ルールは VPC に関連付けられ、オンプレミス DNS の IP アドレスも正しく登録されています。次に何を調べますか？
アウトバウンドエンドポイントのセキュリティグループ、転送先アドレスへのネットワーク経路、オンプレミス DNS サーバーが応答を返すかを確認します。ルールは転送先を選びますが、クエリと応答が経路を通れることまでは保証しません。
:::

:::exam-lens 試験のポイント
- AWS の名前を照会するオンプレミスのクライアントにはインバウンドエンドポイントを、オンプレミスの名前を照会する VPC のクライアントには転送ルールを持つアウトバウンドエンドポイントを選ぶ。
- 転送ルールを VPC に関連付ける必要がある理由を説明する。
- パブリック DNS クエリログは CloudWatch Logs にログを送り、そのログにはリゾルバーが Route 53 に送ったクエリが表示されることを知っておく。
- Resolver DNS Firewall（ドメイン名でフィルタリング）とクエリログ（クエリを記録）を区別する。
- 名前が解決しない場合は、方向、転送ルール、その関連付け、エンドポイントのセキュリティグループを確認してトラブルシューティングする。
:::

## まとめ

- Route 53 Resolver は、VPC の DNS クエリに応答します。インバウンドエンドポイントはオンプレミスからのクエリを受け取り、アウトバウンドエンドポイントは VPC からのクエリを送ります。
- 転送ルールは、1 つのドメインを選んだターゲットの DNS サーバーへ送り、VPC に関連付ける必要があります。
- エンドポイントには VPC 内のサブネットと、ポート 53 の DNS を許可するセキュリティグループが必要です。
- パブリック DNS クエリログは、クエリログを CloudWatch Logs に送ります。そこでログを読み、保持期間を設定できます。
- Resolver DNS Firewall は、そのルールグループを VPC に関連付けた後、DNS クエリをドメイン名でフィルタリングします。
