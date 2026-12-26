---
id: sx-l-3.7
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-3.7
lang: ja
title: エンタープライズPKIアーキテクチャ、証明書ライフサイクル、OCSP/CRL失効、信頼ガバナンス
summary: 耐障害性の高いCA階層を設計し、ACMEでライフサイクル運用を自動化し、信頼性の高い失効運用と暗号信頼ガバナンスを確立します。
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc5280
  title: RFC 5280, Internet X.509 Public Key Infrastructure Certificate and CRL Profile
  checked: 2026-12-22
  expect:
  - certificate
- url: https://www.rfc-editor.org/rfc/rfc6960
  title: RFC 6960, X.509 Internet Public Key Infrastructure Online Certificate Status Protocol
  checked: 2026-12-22
  expect:
  - Online Certificate Status Protocol
- url: https://www.rfc-editor.org/rfc/rfc8555
  title: RFC 8555, Automatic Certificate Management Environment (ACME)
  checked: 2026-12-22
  expect:
  - ACME
- url: https://csrc.nist.gov/pubs/sp/800/57/pt2/r1/final
  title: 'NIST SP 800-57 Part 2 Rev. 1, Recommendation for Key Management: Best Practices'
  checked: 2026-12-22
  expect:
  - key management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ある大手銀行グループでは、単一のオンラインルート認証局（CA）がTLSサーバー証明書、VPN利用者証明書、内部コード署名バイナリに直接署名しています。過去1年間に2回、証明書の期限切れが顧客向けAPIの障害を引き起こし、最近の監査ではCAガバナンスと日常運用の分離不足が指摘されました。オフラインルートを持つ階層型構造へPKIを再設計し、厳格な証明書プロファイルと失効ワークフローを定義し、自動化された証明書ライフサイクル管理を導入する必要があります。
:::

## 知っておくべきこと

### 2階層および3階層のCA階層

PKI（Public Key Infrastructure）は、RFC 5280で規定されたX.509証明書によってIDと公開鍵を結び付け、信頼の起点を作ります。単一のルートCAをオンラインに置くと、信頼基盤全体が危険にさらされます。そのサーバーが侵害された場合、組織内のすべての検証者が同時にルート証明書を信頼解除して差し替える必要が生じます。

階層型CA構造は、信頼アンカーと日常の発行業務を分離してリスクを隔離します。

- **オフラインルートCA**: 物理的に保護された環境へ保管し、定期的なセレモニーの間は電源を切り、秘密鍵はFIPS 140-3 HSM内で保護します。署名対象は下位（中間）CA証明書と自身の長期CRL（Certificate Revocation List）のみです。企業ネットワークに接続しないため、リモートからの侵害を防げます。
- **ポリシーCA（任意の第3階層）**: 大規模な規制対象組織では、ルートに触れずに地域や事業部門ごとのCertificate Policy（CP）やパス長制約を適用するため、オフラインのポリシーCAを配置します。
- **発行（下位）CA**: 内部TLSサーバー、利用者/端末認証、コード署名といった特定用途向けにエンドエンティティ証明書を発行するオンラインサーバーです。用途ごとに発行CAを分離しておけば、Webサーバー用発行CAが侵害されても有効なコード署名証明書を発行されずに済みます。

すべてのPKIは2つのガバナンス文書に依存します。**Certificate Policy（CP）**はPKIが支える保証レベルと業務目的を定め、**Certification Practice Statement（CPS）**は方針を実現するための運用手順、物理管理、鍵セレモニー、監査を詳述します。

### 証明書プロファイル、拡張、信頼検証

検証者（relying party）は信頼済みルートまでの署名チェーンだけを確認するわけではありません。RFC 5280に従い、適切な検証では有効期限、失効状態、名前、重要拡張を検査します。

- **Subject Alternative Name（SAN）**: 現代のTLSサーバー検証では必須です。ブラウザはホスト名一致の確認に従来のCommon Name（CN）を使いません。
- **Key Usage（KU）およびExtended Key Usage（EKU）**: 鍵に許可する用途を制限します（例: `serverAuth`、`clientAuth`、`codeSigning`、`keyCertSign`）。`clientAuth`用の証明書はTLSサーバー証明書やCA署名者として受け入れてはいけません。
- **Basic Constraints**: 証明書がCAかどうか（`CA:TRUE`）を示し、発行CAが配下に無許可の下位CAを作成するのを防ぐ`pathLenConstraint`を指定します。
- **Authority Information Access（AIA）およびCRL Distribution Points（CDP）**: クライアントが中間CA証明書、OCSPレスポンダー、CRLファイルを取得するためのHTTPエンドポイントを公開します。
- **Name Constraints**: 相互認証やパートナー発行CAにおいて、発行先を許可されたDNSドメインやIP範囲のみに厳格に制限する場合に有用です（例: 地域パートナーCAに`.partner.example`のみ署名を許可）。

Certificate pinningはクライアントを特定の証明書や公開鍵ハッシュへ直接結び付けます。不正なパブリックCAへの露出は減らせますが、予備ピンや迅速なアプリ更新経路を用意していないと緊急ローテーション時に深刻な障害を招きます。現代の多くのエンタープライズ設計では、短命証明書、CAA DNSレコード（ドメイン向けに発行できるパブリックCAを制限）、Certificate Transparency（CT）監視を組み合わせることで、壊れやすいpinningに頼らない安全なガバナンスを実現します。

### 失効メカニズム: CRL、OCSP、OCSP Stapling

秘密鍵の侵害、端末の盗難、あるいは有効期限前のサーバー廃止が起きた際、CAは失効状態を迅速に公開する必要があります。

- **Certificate Revocation List（CRL）**: 失効したシリアル番号を定期的に公開するCA署名付き一覧です。オフライン環境で機能し、接続ごとのコールバックが不要ですが、大規模環境ではサイズが増大し、失効からクライアントの次回更新まで遅延が生じます。差分CRL（Delta CRL）は前回のベースCRLからの変更分のみを載せてダウンロード量を減らします。
- **Online Certificate Status Protocol（OCSP、RFC 6960）**: クライアントが単一証明書のステータス（`good`、`revoked`、`unknown`）をOCSPレスポンダーへリアルタイム照会できます。ただし、クライアントからの直接照会はハンドシェイク遅延を増やし、プライバシー漏えい（クライアントの訪問先をCAが把握できる）を招き、レスポンダーの可用性へ強く依存します。
- **OCSP Stapling**: ステータス取得の責任をWebサーバー側へ移します。サーバーがCAから有効期限付きの署名済みOCSP応答を取得・キャッシュし、TLSハンドシェイク内へ添付（staple）します。クライアントはCAレスポンダーへ連絡せず、オフラインでCA署名を検証できます。staplingにTLSの`Must-Staple`拡張を組み合わせると、攻撃者が添付応答を削除してソフトフェイル迂回を誘発することを防げます。
- **ソフトフェイルとハードフェイル**: 多くのブラウザは可用性を保つため、OCSPレスポンダーへ到達できない場合にソフトフェイルを既定動作とします。これは失効済み証明書を受け入れるリスクを伴います。高い保証が求められる内部mTLSサービスでは、ハードフェイルを構成するか、数時間から数日程度の極めて短い有効期間を採用し、脆いリアルタイム照会に頼らず失効リスク期間を自然に縮小します。

### 自動化された証明書ライフサイクル管理

表計算シートやカレンダーのリマインダーは、エンタープライズ規模では確実に破綻します。短命証明書は侵害鍵の影響範囲を縮小し、失効インフラへの負担を大幅に減らしますが、自動化が前提です。

**ACME（RFC 8555）**は、`http-01`、`dns-01`、`tls-alpn-01`といった暗号学的ドメイン検証チャレンジを使い、発行・更新・失効を自動化する標準プロトコルです。内部インフラでは、ワークロードIDシステム（SPIFFE/SPIREなど）や内部ACMEサーバーが、数時間から数日単位の証明書をサービスやコンテナへ直接発行します。証明書ライフサイクル管理（CLM）プラットフォームは、発行者、所有者、SAN、鍵アルゴリズム、配置先エンドポイント、有効期限までの日数を一元管理し、更新しきい値を超える前にエンジニアへ通知します。

### 証明書ステータスと信頼メカニズムの比較

| 方式 | ステータス確認方法 | 遅延とプライバシー | 可用性リスク | 適した用途 |
|---|---|---|---|---|
| CRL（および差分CRL） | クライアントが失効シリアル一覧の署名済みファイルを取得 | 定期的な一括取得、具体的なアクセス先は非公開 | 中（`nextUpdate`までキャッシュ） | エンタープライズAD CS、閉域網、オフライン検証 |
| 直接OCSP照会 | クライアントが証明書ごとにCAレスポンダーへ照会 | ハンドシェイクRTTが増加、訪問先がCAへ露出 | 高（稼働中レスポンダーへの依存） | staplingに非対応のレガシークライアント |
| OCSP Stapling | サーバーが署名済みステータスをキャッシュしTLSへ添付 | クライアントの追加RTTゼロ、プライバシーを保護 | 低（サーバーが非同期に再試行） | 公開Webサーバーおよび現代的なAPIゲートウェイ |
| 短命証明書（ACME / SPIFFE） | 自動再発行により長い失効期間を置き換える | 高速な更新、CRL/OCSPへの依存を最小化 | 耐障害性の高い自動発行パイプラインが必要 | クラウドネイティブのマイクロサービス、コンテナ、内部mTLS |
| CAA DNSレコード | パブリックCAが署名前にDNSを確認 | 発行時のみ確認、クライアント影響なし | 低（標準のDNS名前解決） | 無許可のパブリックCAによる証明書発行防止 |

## 実務での進め方

証明書プロファイルの監査や、サーバーのチェーンとOCSP Stapling動作の検証では、変更検証およびトラブルシューティング時に標準的なOpenSSLコマンドを実行します。

```bash
# 1. Inspect X.509 certificate chain details, SANs, Basic Constraints, and EKU
openssl x509 -in api-server.pem -noout -text | grep -A 3 -E "Issuer:|Validity|Subject Alternative Name|Basic Constraints|Key Usage|Extended Key Usage"

# 2. Verify complete chain trust against the approved enterprise root bundle
openssl verify -CAfile corp-root-ca.pem -untrusted corp-issuing-ca.pem api-server.pem

# 3. Verify live TLS 1.3 handshake and confirm OCSP stapling response is attached
openssl s_client -connect api.corp.example:443 -servername api.corp.example -status -brief </dev/null

# 4. Illustrative DNS CAA record restricting public issuance to one approved CA
# api.corp.example.  IN CAA  0 issue "letsencrypt.org"
# api.corp.example.  IN CAA  0 iodef "mailto:pki-alerts@corp.example"
```

新しい階層型構造を展開する際は、段階的な手順で移行します。

1. 立会いの下で行うセレモニーでFIPS 140-3 HSM内にオフラインルートCAの鍵ペアを生成し、CP/CPSベースラインへ署名して、ルート公開証明書のみをエクスポートします。
2. 発行CAが本番トラフィックを処理する前に、新しいルート証明書をエンドポイント、コンテナベースイメージ、信頼ストアへ配布します。
3. 厳格なテンプレート、Name Constraints、CDP/AIA URLを設定した用途別発行CA（TLS、クライアント/端末認証、コード署名で分離）を稼働させます。
4. 外部および内部サービスを自動ACME更新へオンボードし、残存有効期間30%で監視アラートが発報するように構成します。
5. ステージング環境で発行CAの鍵侵害を想定した演習を行い、失効情報の公開、迅速な再発行、信頼ストアのロールバックを確認します。

:::predict オンラインのルートCAがTLS、VPN、コード署名の証明書を発行しており、証明書の期限切れでAPI障害が起きました。両方の問題に対処する構成変更は何ですか？
保護されたオフラインルートを維持し、用途ごとに分離した発行CAと厳格なプロファイルを作成します。更新を自動化し、証明書の有効期限を監視します。
:::

```oca-lab
{
  "id": "sx-l-3-7-branch",
  "type": "branch",
  "title": "証明書サービスのレジリエンスを回復する",
  "prompt": "提示された証拠に基づいて、安全な管理操作を選んでください。",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "発行CA証明書は20日後に期限切れとなります。台帳には自動更新されないサービスが3つあり、OCSPレスポンダーの待機系は未検証です。 最初に何をしますか。",
      "choices": [
        {
          "label": "サービスを監視付き更新の対象にし、失効検証の適用を変更する前にレスポンダーのフェイルオーバーをテストする。",
          "verdict": "best",
          "next": "verify",
          "outcome": "更新漏れの検知と継続性の検証が可能になります。",
          "explain": "発行元の期限切れと応答装置の停止には別々のリスクがあります。"
        },
        {
          "label": "すべてのクライアントで直ちにハードフェイル検証を有効にする。",
          "verdict": "avoid",
          "outcome": "応答装置の停止が全クライアントに影響しかねません。",
          "explain": "代替の応答経路はまだ検証していません。"
        }
      ]
    },
    "verify": {
      "prompt": "更新と切り替えの検証が完了しました。新しいプロファイルをどう導入しますか。",
      "choices": [
        {
          "label": "1回の変更時間帯ですべてのサービスを新しいプロファイルへ移行する。",
          "verdict": "avoid",
          "outcome": "プロファイルまたはチェーンの問題が、サービス全体に一度に影響するおそれがあります。",
          "explain": "段階的な対象群により、広範な移行前に運用上の証拠を得られます。"
        },
        {
          "label": "用途別の発行CAプロファイルを段階導入し、有効期限と証明書チェーンを確認しながら少数のサービスを移行します。",
          "verdict": "best",
          "outcome": "広範な移行の前に、パイロットでプロファイルと更新経路を検証します。",
          "explain": "段階的な対象群で影響を抑えながら、プロファイルや信頼チェーンの問題を発見できる。"
        }
      ]
    }
  }
}
```

:::warning よくある誤り
- 証明書発行を簡単にする目的でルートCAをオンライン稼働させること。1度の侵害で全社的なルート差し替えが必要になります。ルートはHSMのクォーラム統制下で厳格にオフライン維持します。
- サーバー認証、クライアント認証、コード署名を兼ねた多目的証明書を発行すること。専用テンプレートごとに最小限のKey UsageとEKU拡張を強制します。
- 有効期限の追跡を表計算シートや個人メールのリマインダーに頼ること。ACMEやCLMツールで検出と更新を自動化し、期限切れ前に更新失敗を通知します。
- SAN拡張からDNS名を省略し、従来のCommon Nameフィールドで現代のTLSクライアントに受け入れられると期待すること。すべてのサーバー証明書にSANを明示的に設定します。
- 冗長なレスポンダーの可用性やキャッシュ動作を確認せずにOCSP Must-Stapleやハードフェイルを有効化すること。計画外のレスポンダー停止で正当なクライアントが締め出されます。
- 公開ドメインをCAAレコードやCertificate Transparency監視なしで運用すること。事前監視を行えば、なりすまし攻撃へ拡大する前に無許可発行を検知できます。
:::

:::exam-lens 試験のポイント
- CPおよびCPSガバナンス文書を踏まえ、オフラインルートと用途別発行CAの階層構造を設計します。
- 検証とトラブルシューティングの文脈でX.509拡張（SAN、Basic Constraints、パス長、Key Usage、EKU、Name Constraints、CDP、AIA）を解釈します。
- CRL、差分CRL、直接OCSP、OCSP Stapling、Must-Staple、およびソフトフェイルとハードフェイルの挙動を比較します。
- ACME自動化、短命証明書、CAAレコード、Certificate Transparencyが障害および不正発行リスクをどう減らすかを説明します。
- 侵害された発行CAの安全な廃止、失効、復旧演習の計画を立てます。
:::

## まとめ

- 階層型PKIはオフラインルートCAをHSM内に隔離しつつ、TLS、クライアント認証、コード署名などの用途別に独立したオンライン発行CAを割り当てます。
- RFC 5280検証では、署名、有効期限、失効、SAN、Basic Constraints、および厳格なEKU分離を確認します。
- OCSP Staplingはクライアント側のプライバシー漏えいと照会遅延をなくし、短命証明書は失効遅延による露出期間を縮小します。
- ACMEなどの自動ライフサイクルツールは脆い表計算シートを置き換え、証明書期限切れによる障害を防ぎます。
- ガバナンス文書（CP/CPS）、CAA DNSレコード、CT監視、そして演習済みの失効手順により、エンタープライズの信頼基盤を堅固に維持します。
