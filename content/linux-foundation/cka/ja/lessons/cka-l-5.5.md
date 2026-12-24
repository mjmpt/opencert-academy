---
id: cka-l-5.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: ja
title: "Serviceとnetworking pathのtroubleshooting"
summary: "DNS、endpoint、selector、port、kube-proxyの層を順に辿り、Service障害を診断します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service have any EndpointSlices?", "Does the Service work by IP?"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["targetPort", "EndpointSlices"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/
    title: "EndpointSlices (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["publishNotReadyAddresses", "serving"]
---

:::brief Service 名は解決できるがアプリケーションが応答しない
reports API はローカルの readiness プローブに応答しています。別の namespace の利用者は Service マニフェスト更新後から接続失敗を受け取っています。前のリリースではコンテナの名前付きポートも変更されました。障害箇所が名前解決、バックエンド選択、バックエンド接続、Service 経由の転送のどれなのかを特定します。
:::

## 影響を受けているクライアントから問題を再現する

クライアント Pod、namespace、ノード、Service ホスト名、プロトコル、要求ポートを記録します。最初に同じ呼び出し元から確認します。管理者の端末では DNS が異なり、クラスタ IP への経路もない場合があります。別の namespace にある正常な診断 Pod でも、NetworkPolicy の扱いが違うことがあります。障害時のアイデンティティとトラフィック経路に一致する承認済みクライアントから読み取り専用チェックを実行します。API 上の Service オブジェクトを取得し、公開されているポートとアドレスを確認します。[Debug Services の手順](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/)でも `hostnames` Service を使って同じ順序で調査しています。

```bash
kubectl -n reports get service reports-api -o yaml
kubectl -n clients exec report-client -- nslookup reports-api.reports.svc.cluster.local
```

この例ではクラスタドメインが `cluster.local` であり、クライアントイメージに `nslookup` が含まれていることを前提としています。実際のクラスタ DNS サフィックスは設定またはクライアントのリゾルバー設定から取得します。返されたアドレスを期待する Service アドレスと比較します。通常の ClusterIP Service に対する DNS 応答は名前解決の成立を示すだけで、バックエンドの Ready 状態やアプリケーション応答は別に確認する必要があります。

短縮名が失敗して完全修飾名が成功する場合は、CoreDNS を変更する前に namespace と検索リストを確認します。例ではクライアントが `clients`、Service が `reports` にあります。両 namespace から非修飾名を試すと別の Service を選ぶか異なる結果になり得ます。どちらも失敗する場合は、同じクライアントから既知の内部 DNS 名をテストし DNS 経路を調査します。

## selector から EndpointSlices を辿る

Service の selector は EndpointSlice controller がその Service 向けにどの Pod を対象にするかを決めます。Deployment 名と同じだろうと仮定せず、実際の selector を使います。EndpointSlice はまとめて確認します。大規模な Service、異なるアドレスファミリ、解決先 targetPort の違いによって複数の slice が存在することがあります。[公式手順の slice 照会](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#does-the-service-have-any-endpointslices)は Service 名ラベルで絞り込みます。下の例では namespace、Service 名、ワークロードラベルだけをチケットに合わせています。

```bash
kubectl -n reports get pods -l app=reports-api -o wide --show-labels
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api -o yaml
```

最初の照会は実際の Service が `app=reports-api` を選択する前提です。異なる場合は確認した selector を使ってください。Pod が API に表示され自身の controller のチェックを通っていても、Service にマッチしていない場合があります。slice は存在するのに利用可能なバックエンドがない場合は、マッチした Pod、readiness、ポート解決を比較します。[EndpointSlices リファレンス](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/#conditions)には serving、terminating、ready の情報が個別に説明されています。全アドレスを等しく利用可能とみなさず、対象バックエンドの条件を読みます。未準備アドレスを公開する設定の Service では、公開エンドポイントの readiness の扱いが異なります。

`targetPort` が文字列の場合は、選択された Pod のコンテナポート名と解決済みの slice ポートを比較します。ロールアウト中は、同じポート名でも Pod のバージョンによって異なる番号へ解決されることがあります。アプリケーションが実際に待受している番号と slice が持つ番号を照合します。`targetPort` が数値の場合は、その番号を待受ソケットおよびプロトコルと比較します。別ポートの readiness テストは成功していても、トラフィック用ソケットが間違っていることがあります。

:::predict Service はポート 80 を公開し、選択されたバックエンドはポート 8080 を報告しています。Pod IP への直接確認ではどちらのポートを使いますか。
Pod IP のポート `8080` を使います。Pod IP を直接指定するとアプリケーションの待ち受けポートに接続します。ポート `80` は Service の経路で使用し、Kubernetes が選択したバックエンドに転送します。
:::

## 同じリクエストでバックエンド経路と Service 経路を比較する

公式の例では Service の入り口ポートと個別バックエンドのポートをそれぞれプローブします。以下は承認済みクライアントから比較用リクエストを送る例です。例示の Pod アドレスと Service アドレスは実際の調査で得た値に置き換えます。安全なアプリケーションヘルスルートと `curl` を含むクライアントイメージを使います。

```bash
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://10.244.2.17:8080/health
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://10.96.14.20:80/health
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://reports-api.reports.svc.cluster.local:80/health
```

| 同じクライアントからの結果 | 次に収集する証拠 |
|---|---|
| DNS が失敗し Service IP は成功する | クライアントリゾルバー、DNS Service、DNS 到達性、namespace 検索設定 |
| 適格なバックエンドが解決済みポートで失敗する | アプリケーション待受アドレス、ポート、プロトコル、承認済み Pod ネットワーク経路 |
| バックエンド IP は成功し Service IP が失敗する | Service ポート、slice、トラフィックポリシー、クライアントノード、実際の Service 実装 |
| 内部経路は成功し外部経路が失敗する | 外部リスナー、ヘルスチェック、クラスタ入り口までの経路 |

Pod への直接リクエストは宛先アドレスを変え、Service がリマップしている場合はポートも変わります。そのため NetworkPolicy や実装固有の変換で結果が異なる場合があります。同じアプリケーションパスでテストし、プロトコル選択時は Service 固有の TLS やバーチャルホスト要件も考慮します。1 つの Pod の結果だけでクラスタ全体の結論を出さないでください。断続的な障害では、失敗したバックエンドと正常と期待されるバックエンドを比較します。

リクエストがタイムアウトしたのか、接続失敗したのか、詳細付きのアプリケーションステータスを返したのかを記録します。有効な HTTP 応答があればリクエストは HTTP リスナーへ到達しています。404 はヘルスパスやバーチャルホストの誤りを、503 はバックエンドまたはプロキシの問題を示唆します。どちらの component が応答したかは応答内容とサーバー側証跡で判断します。curl の `-f` フラグは HTTP エラーを失敗扱いにするため、区別が重要な場合は実際のステータスコードを別に記録します。承認済みのヘルスエンドポイントに認証がない場合、確認できるのはヘルス経路だけです。続けて期待するアカウントとリクエスト設定で元の操作を確認します。

ローリングデプロイでは、レプリカ切り替え前のサンプルが後のリクエストと同じ EndpointSlice 構成に対応しているかをメモします。1 つのバックエンドの成功は、適格な全バックエンドがマップされたポートで待受している証拠になりません。両バージョンが稼働中ならそれぞれを確認します。

## 転送層の診断範囲を限定し修正を検証する

Service と slice の状態を確認してから初めて転送実装を調査します。公式ガイドは kube-proxy を使うクラスタも扱っていますが、別の component で Service 転送を実装する環境もあるため、クラスタ設定で実際の実装を特定します。1 つのノードからだけ失敗する場合はクライアントの配置を確認し、アイデンティティ、DNS、ポリシー、ワークロードが同等の別ノードから許可されたチェックを繰り返します。配置依存のルーティングを意図外とみなす前に、ローカルのトラフィックポリシーを確認します。比較範囲を絞って component ステータスとログを確認します。

ロールアウトで Service ポートの誤りが混入した場合は、ソースマニフェストから意図した設定を修正します。反映後の Service と関連する全 EndpointSlice が待受ポートと一致することを確認します。その後、元のクライアントから元の Service 名で失敗していたのとまったく同じリクエストを繰り返します。トラフィック分散中に問題が出た場合は複数の適格レプリカで確認します。名前解決や Pod の Ready だけでは失敗したアプリケーションリクエストの完了とはなりません。

:::exam-lens Service ポートとバックエンドポートを区別する
実際の Service と slice を確認します。影響を受けているクライアントからバックエンドと Service を別々にテストし、観測された失敗が経路のどこを指しているかを特定します。
:::
