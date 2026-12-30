---
id: ghs-l-3.2
exam: github-advanced-security
lang: ja
title: "サプライチェーンアラート、EPSS 優先順位付け、Dependabot security updates、およびキャンペーン"
summary: "CVSS、EPSS 悪用予測、到達可能性解析を用いて Dependabot アラートをトリアージし、Dependabot security updates で最小限のパッチを自動化して、Security campaigns で大規模な修復を調整します。"
---

:::brief 60 個のマイクロサービスにわたる月曜朝の CVE ラッシュ
週末の間に 2 つの新しい脆弱性が GitHub Advisory Database に登録されました。アドバイザリ A はドキュメント生成ツールのみが使用する `devDependencies` 内の XML パーサーで CVSS スコア 9.8 ですが、EPSS スコアは 0.1% です。アドバイザリ B は 28 個の本番サービスで稼働する HTTP ルーターで CVSS スコア 7.5 ですが、EPSS スコアが 84% であり実環境での積極的な悪用が確認されています。CVSS 深刻度だけをトリアージのキューにすると、エンジニアは悪用されていない開発ツールを先に対応し、本番 API を無防備のまま放置してしまいます。
:::

## Dependabot アラートが発火しコンテキストを提示する仕組み

**Dependabot alerts** はリポジトリのデフォルトブランチ上の dependency graph を監視し、パッケージバージョンが **GitHub Advisory Database** 内の既知の脆弱性に一致するたびにメンテナーへ通知します。アラートはリポジトリの **Security** タブに表示され、Organization の **Security Overview** ビューへ集約されます。

各 Dependabot アラートは、エンジニアが修正を書く前に必要なコンテキストを保持しています。

- **影響を受けるマニフェストまたはスナップショットパス**: 依存関係を導入している正確な `package-lock.json`、`go.sum`、または送信されたビルドターゲットを示します。
- **アドバイザリメタデータ**: **GHSA** および **CVE** 識別子、**CVSS** 深刻度 (`Critical`、`High`、`Moderate`、`Low`)、**EPSS** スコア、影響範囲、**最初のパッチ適用済みバージョン (first patched version)** を一覧表示します。
- **依存関係スコープ**: エコシステムのロックファイルがスコープメタデータを保持している場合、パッケージが `runtime` (本番) と `development` (ビルド/テスト専用) のどちらのスコープにあるかを示します。
- **脆弱な呼び出し / 到達可能性 (Reachability)**: サポート対象の言語およびアドバイザリについては、単に親パッケージをインストールしているだけでなく、コードベースが実際に脆弱な関数をインポートして呼び出しているかどうかを GitHub が解析します。

## CVSS、EPSS、および到達可能性による優先順位付け

CVSS だけに頼ると、欠陥が到達可能かつ悪用可能であると仮定した理論上の最悪影響を測るため、深刻なアラート疲れを引き起こします。**CVSS**、**EPSS (Exploit Prediction Scoring System)**、**依存関係スコープ**、および **到達可能性** を組み合わせることで、エンジニアリング工数を本当のリスクへ集中させられます。

| 優先順位付けシグナル | 測定内容 | 強み | 単体使用時の限界 |
|---|---|---|---|
| **CVSS 深刻度** | 本質的な技術的影響 (機密性、完全性、可用性) | コンプライアンス SLA 向けの標準化された基準 | 実環境でエクスプロイトが存在するか、コードが到達可能かを無視する |
| **EPSS 確率およびパーセンタイル** | 30 日以内に CVE が実環境で悪用されるデータ駆動の確率 | High (7.x) の CVSS でも活発に武器化された CVE を強調表示 | CVE が対象であり、公開されたばかりのゼロデイは数値が急上昇する可能性がある |
| **依存関係スコープ (`runtime` 対 `dev`)** | パッケージが本番に配布されるか、テスト/ツールのみで動作するか | ビルド専用ツールの優先度を迅速に下げられる | CI で実行される開発パッケージでもビルドパイプラインリスクになり得る |
| **到達可能性 (脆弱な呼び出し)** | リポジトリコードが脆弱なシンボルを呼び出しているかの静的チェック | 未使用の推移的関数に対する誤った緊急対応を削減 | 一部の言語とアドバイザリのみサポート |

月曜朝のシナリオでは、アドバイザリ B (`runtime`、CVSS 7.5、EPSS 84%) が即座にアドバイザリ A (`devDependencies`、CVSS 9.8、EPSS 0.1%) より優先されます。GitHub UI または Security Overview で EPSS しきい値 (`epss_percentage:>0.5` や EPSS 順ソート) とスコープ (`scope:runtime`) を使って Dependabot アラートを直接絞り込み・並べ替えできます。

:::exam-lens Dependabot security updates と version updates の選択
GH-500 では、**Dependabot security updates** と **Dependabot version updates** を明確に区別してください。
- **Dependabot security updates** は **`dependabot.yml` ファイルを必要としません** (`assignees`、`labels`、`groups` のような `dependabot.yml` オプションで PR をカスタマイズすることは可能です)。オープンな Dependabot アラートが存在するとき**のみ**自動実行され、破壊的変更を最小限に抑えるため脆弱なパッケージのみを **最小パッチ適用バージョン** へ更新しようとします。
- **Dependabot version updates** はリポジトリに `.github/dependabot.yml` をチェックインする必要があり、脆弱性が **ゼロ** であっても依存関係を最新リリースに保つためスケジュールに従って PR を作成します。
:::

## Dependabot security updates による修正の自動化

**Dependabot security updates** が有効になっていると、GitHub は新しい Dependabot アラートごとに影響を受けるマニフェストとロックファイルを脆弱でない最小バージョンへ更新するプルリクエストの作成を試みます。運用および試験問題で押さえるべき主な仕組みは次のとおりです。

- **互換性スコア (Compatibility scores)**: Dependabot がセキュリティアップデート PR を作成すると、まったく同じバージョン更新を行ったパブリック GitHub リポジトリ全体の CI テスト合格率から算出された **互換性スコア** が表示されます。99% の互換性スコアはレビュアーが迅速にマージを判断する自信につながります。
- **グループ化されたセキュリティアップデート (Grouped security updates)**: 1 つのマルチパッケージフレームワークアドバイザリに対して 15 本もの別々のセキュリティ PR でリポジトリを溢れさせる代わりに、**grouped security updates** は関連パッチをより少ないプルリクエストにまとめます (Organization の Security Configurations または `.github/dependabot.yml` で設定)。
- **推移的依存関係の更新**: 脆弱なライブラリが推移的である場合、Dependabot は直接の親パッケージを更新して安全なバージョンを引き込むか、親のバージョン制約がパッチ済みバージョンを許容する場合はロックファイルの解決結果を直接更新します。
- **非アクティブなリポジトリでの自動停止**: コンピュートリソースを節約し古い PR の乱立を防ぐため、GitHub は長期間の非アクティブ期間 (例: コミット、PR 操作、セキュリティアップデートのマージがないまま 90 日経過) が続いたリポジトリで Dependabot アップデートを自動的に無効化します。

:::warning `dependabot.yml` だけではセキュリティアラートを無効化できない理由
`.github/dependabot.yml` に `ignore` ルールを追加すると、無視対象となった依存関係やメジャー更新に対する **アップデートプルリクエスト** の作成は止まりますが、**Dependabot アラート** 自体は却下するか **auto-triage rule** で処理しない限り Security タブにオープンし続けます。`dependabot.yml` が制御するのは (生成された PR のマージによってアラートが自動クローズされる点を除けば) アラート生成ではなくプルリクエスト自動化であることを常に意識してください。
:::

## Security campaigns による大規模修復の調整

緊急のアドバイザリが 8 つの異なるチームが所有する 28 個の本番リポジトリに影響する場合、個別のアラート通知はメールフィルターに埋もれてしまいます。**Security campaigns** (GitHub Code Security または Secret Protection を備えた GitHub Team および Enterprise Organization で利用可能) を使うと、security manager は対象アラートを追跡可能な修復キャンペーンへまとめられます。

1. Organization 全体でオープンなアラートを絞り込み (例: 本番リポジトリの `runtime` Dependabot アラートや高 EPSS アラート)、それらを選択して明確な **タイトル**、**修復ガイダンス**、**キャンペーンマネージャー**、**期限** を備えたキャンペーンを作成します。
2. GitHub がリポジトリメンテナーに通知し、各リポジトリの Security タブと **Security Overview** 内にキャンペーン進捗バーを表示します。
3. チームが Dependabot security update PR をマージすると、アラートは自動的に `fixed` としてクローズされ、スプレッドシートでの手動追跡なしにキャンペーン完了率がリアルタイムで更新されます。

:::predict 確認前に予測してみましょう: ある Organization が `npm` バージョンアップデート向けに `.github/dependabot.yml` 内で `open-pull-requests-limit: 5` を設定しており、リポジトリには現在 5 本のオープンなバージョンアップデート PR があります。その状態で `express` にクリティカルな CVE が見つかり Dependabot アラートが発生しました。Dependabot security updates はその `open-pull-requests-limit` によってブロックされますか。
Dependabot **security updates** には `dependabot.yml` で **version updates** 向けに構成された `open-pull-requests-limit` とは独立した独自のプルリクエスト上限 (デフォルトで最大 10 本の同時オープンセキュリティアップデート PR) があります (セキュリティアップデート動作を慎重に上書きしない限り)。ただし、互換性のない親パッケージ制約のためにセキュリティアップデート PR がきれいに解決できない場合は、直接の親を手動でアップグレードする必要があります。
:::

## CLI による EPSS 照会とセキュリティアップデートの有効化

セキュリティチームは `gh api` を使用して Organization 全体の高 EPSS オープンアラートを検査し、Dependabot security updates の有効化状況を確認します。

```bash
# Org 内のオープンな runtime Dependabot アラートを EPSS スコア降順で一覧表示する
gh api --paginate "orgs/octo-cloud/dependabot/alerts?state=open&scope=runtime" \
  --jq '[.[] | {
    repo: .repository.name,
    pkg: .security_vulnerability.package.name,
    severity: .security_vulnerability.severity,
    epss_pct: (.security_advisory.epss.percentage // 0),
    patched: .security_vulnerability.first_patched_version.identifier
  }] | sort_by(-.epss_pct) | .[:10]'

# 特定のリポジトリで Dependabot security updates を有効化する
gh api --method PUT repos/octo-cloud/api-gateway/automated-security-fixes
```

`PUT /repos/{owner}/{repo}/automated-security-fixes` により、すでに Dependabot alerts が有効になっているリポジトリ群に対してプログラムから Dependabot security updates をオンにできる点に注目してください。

## 月曜朝の CVE ラッシュの解消

EPSS 主導のトリアージと自動アップデートを適用することで、60 個のマイクロサービスへのアラート波を整理して対応できます。

- **即時対応 (アドバイザリ B、CVSS 7.5、EPSS 84%、`runtime`)**: `/orgs/{org}/dependabot/alerts?state=open&scope=runtime` を照会し、影響を受けた 28 個の API リポジトリすべてで **Dependabot security updates** が有効であることを確認した上で、48 時間期限の **Security campaign** を開始し、サービス所有者が互換性スコアの高い最小バージョン PR を優先してマージできるようにします。
- **計画対応 (アドバイザリ A、CVSS 9.8、EPSS 0.1%、`dev`)**: XML パーサーが CI で信頼できない入力を処理しているか確認し、該当しない場合は本番チームを呼び出すのではなく、通常のスプリント内での依存関係メンテナンスでパッチを計画します。
