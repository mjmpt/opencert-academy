---
id: ocif-l-3.2
exam: oracle-1z0-1085-26
lang: ja
title: "Cloud Guard、Security Zones、および Vault キー管理"
summary: "OCI Cloud Guard が設定ミスを検出および修復する仕組み、Security Zones が安全でないリソース変更を防止する仕組み、および OCI Vault がキーとシークレットを保護する仕組みを学びます。"
---

:::brief セキュリティ運用の朝のトリアージ
リリースの忙しい週に、開発者が誤って Object Storage バケットをパブリック読み取りアクセスに設定し、別のチームが制限された本番コンパートメント内にパブリック IP 付きで Compute VM を作成しました。さらに、セキュリティコンプライアンス要件により、顧客管理の HSM 内でデータベースマスター暗号化キーをローテーションすることが義務づけられています。四半期ごとの手動監査に頼っていては、これらの問題の検知が遅すぎます。OCI はこれらのリスクを正確に検出、防止、保護するために、**Cloud Guard**、**Security Zones**、および **Vault** を提供しています。
:::

## OCI Cloud Guard: 継続的な姿勢監視と修復

**OCI Cloud Guard** は、OCI テナンシ内のセキュリティ設定ミスや不審なユーザー・リソースアクティビティを継続的に監視し、自動または手動の修復をトリガーするクラウドセキュリティポスチャ管理 (CSPM) サービスです。

`ocif-3.2` では、Cloud Guard の 4 つの中核コンポーネントを理解することが不可欠です。

1. **ターゲット (Targets)**: Cloud Guard が監視するコンパートメントの範囲を定義します (通常はすべてのリージョンで子コンパートメント全体をカバーするためルートコンパートメントを指定します)。
2. **ディテクタレシピ (Detector Recipes)**: 構成状態とアクティビティログを継続的に検査して **Problems (問題)** を特定するルールです。Oracle は以下をカバーするマネージドレシピを提供しています。
   - **Configuration Detectors (構成ディテクタ)**: パブリックな Object Storage バケット、ポート 22 で `0.0.0.0/0` を許可する Security List、MFA 未設定の IAM ユーザー、未暗号化または未管理のリソースなど、安全でない設定を検出します。
   - **Activity Detectors (アクティビティディテクタ)**: 悪意のある IP からの API 呼び出し、監査ログ記録の停止、異常な IAM 権限変更など、OCI Audit ログ内の不審な操作を検出します。
   - **Threat Detectors (脅威ディテクタ)**: アカウント侵害やデータ持ち出しの兆候を示す異常パターンを相関分析します。
3. **問題とリスクスコア (Problems and Risk Score)**: 各検出結果は重大度 (Critical、High、Medium、Low、Minor) を持つ Problem を生成し、テナンシ全体の統合 **Risk Score** に反映されます。
4. **レスポンダレシピ (Responder Recipes)**: ディテクタが Problem を特定した際にトリガーされる自動修復アクションを定義します。たとえば、パブリックバケットを自動的にプライベートへ戻す、侵害された Compute インスタンスを停止する、不審な IAM ユーザーのキーを無効化またはローテーションする、OCI Events および Notifications 経由でアラートを送信するといった処理を行います。

なお、**Cloud Guard は検出的かつ事後対応的 (detective and reactive)** です。リソースが作成または変更された*後* (あるいは不審なアクティビティが発生した後) に設定ミスを発見し、通知や修復を実行します。

## OCI Security Zones: 予防的なポリシーガードレール

Cloud Guard が設定ミスを発生*後*に検出して修復するのに対し、**OCI Security Zones** は作成時または更新時に**予防的 (preventive)** に機能します。

**Security Zone** は、コンパートメント (およびその子コンパートメント) を厳格なセキュリティポリシーで構成された **Security Zone Recipe** に関連付けます。ユーザー、Terraform スクリプト、または API クライアントがレシピのポリシーに違反する形で Security Zone 内のリソースを作成または変更しようとすると、**OCI はリソースが作成または変更される前にその API 操作をブロックします**。

Oracle マネージドの Security Zone レシピで強制される予防ルールの例は以下のとおりです。

- Object Storage バケットを**パブリック**にすることを拒否する。
- (指定されている場合) **カスタマーマネージド Vault 暗号化キー**なしで Security Zone 内にリソースを作成することを拒否する。
- 機密リソースを Security Zone コンパートメントからセキュリティレベルの低いコンパートメントへ**移動**することを拒否する。
- 制限されたサブネット上でパブリック IP アドレスや安全でないインターネット向けルールを作成することを拒否する。
- Block Volume およびデータベースの自動バックアップを必須にする。

| セキュリティサービス | 主な適用タイミング | 適用範囲 | 中核アクション |
|---|---|---|---|
| **OCI Cloud Guard** | **検出的 / 事後対応的** (変更後に継続監視) | テナンシまたは選択したコンパートメントターゲット | **Problems** を検出し、**Risk Score** を算出し、**Responders** を実行 |
| **OCI Security Zones** | **予防的** (作成・更新前に非準拠 API 呼び出しをブロック) | コンパートメントとそのサブコンパートメント | **Security Zone Recipe** に違反する操作を拒否 |
| **OCI Vault** | **暗号ライフサイクル保護** | HSM キーとシークレットを保持するリージョナルボールト | **CMKs** の保管、データキーの暗号化、アプリケーション **Secrets** の管理 |

:::exam-lens Cloud Guard と Security Zones の使い分け
`ocif-3.2` に向けて、これら 2 つのサービスの明確な対比を整理しておきましょう。
- **既存のパブリックバケットを検出し、テナンシ全体の不審なログイン活動を監視し、検出結果を自動修復したい** → **OCI Cloud Guard**。
- **そもそも本番コンパートメント内で (管理者であっても) パブリックバケットの作成やパブリック IP 付き VM の起動を一切実行させないようにブロックしたい** → **OCI Security Zones**。
Security Zones で機密コンパートメントに予防的ガードレールを強制しつつ、Cloud Guard でテナンシ全体のセキュリティ姿勢を監視するのがベストプラクティスです。
:::

## OCI Vault: 暗号化キーおよびシークレット管理

**OCI Vault** は、**FIPS 140-2 / 140-3 Level 3 認定の Hardware Security Modules (HSMs)** を基盤として、**マスター暗号化キー**と**シークレット** (パスワード、API トークン、証明書、SSH キー) を一元的に保存および管理するマネージド暗号サービスです。

知っておくべき OCI Vault の主要概念は以下のとおりです。

- **Vault (ボールト)**: キーとシークレットを保持するリージョナルな論理コンテナです。OCI では 2 種類のボールトを提供しています。
  - **Virtual Private Vault**: 厳格なコンプライアンス要件や高スループットの暗号処理向けに、テナンシ専用の**独立した HSM パーティション**を提供します。
  - **Default (Shared) Vault**: 顧客間で論理的に分離して共有されるマルチテナント HSM インフラストラクチャ上で動作し、低コスト (専用 HSM パーティションの時間課金なし) で利用できます。
- **マスター暗号化キー (Master Encryption Keys)**: Block Volume、Object Storage、File Storage、Autonomous Database、OKE などの OCI サービスと連携し、Oracle マネージドキーではなく **Customer-Managed Keys (CMKs)** を強制するために使用します。OCI Vault 内でキーを生成するほか、**自身のキーをインポート (BYOK)** し、オンデマンドまたは自動でキーバージョンをローテーションしたり、キーを無効化や削除スケジュールして即座にアクセスを失効させたりできます。
- **ソフトウェア保護キーと HSM 保護キー**: マスター暗号化キーは、HSM に保存する方法 (平文のまま HSM の外に出ない) と、低コストな開発・テスト用途向けのソフトウェア保護から選択できます。
- **Secrets (シークレット)**: データベースパスワードやサードパーティ API キーなどの暗号化された認証情報を Vault 内に保管し、アプリケーションがソースコードや環境変数ファイルにハードコードする代わりに、IAM 認証された API 経由で動的に取得できるようにします。

## Vault のエンベロープ暗号化によるデータ保護の仕組み

OCI Vault は**エンベロープ暗号化 (envelope encryption)** を使用しており、各サービスがテラバイト単位のディスクブロックやオブジェクト全体をネットワーク経由で HSM に送信することなく高速に暗号化できるようにしています。

1. ユーザーは OCI Vault 内に **Master Encryption Key (MEK)** を作成します (HSM 内で生成するか、BYOK でインポートします)。MEK が平文で HSM の境界外に出ることはありません。
2. Object Storage や Block Volume がデータを書き込む際、ローカルで **Data Encryption Key (DEK)** を生成し、AES-256 で実際のデータバイトを暗号化します。
3. OCI Vault は、HSM 内の Master Encryption Key を使用してこの小さな DEK を暗号化し、暗号化された DEK をリソースメタデータと一緒に保存します。
4. 認可されたワークロードがデータを読み取る際、サービスは OCI Vault を呼び出してメモリ内で DEK の暗号化を解除します。管理者が Vault 内の Master Encryption Key を無効化または失効させると、依存するすべてのボリュームやバケットで DEK の復号が即座に失敗します。

自動化されたコンプライアンス検証のために、セキュリティチームは OCI コンソールまたは CLI から Vault キーのメタデータと Security Zone の状態を照会し、すべての本番ボリュームがデフォルトキーではなく想定どおりの Vault OCID を参照していることを確認します。

## 対話型判断ラボ: Cloud Guard、Security Zones、および Vault

以下の 3 つのセキュリティ運用チケットを順に確認し、各要件を直接解決する OCI サービスを選択してください。

```oca-lab
{
  "id": "ocif-l-3-2-security-services-branch",
  "type": "branch",
  "title": "セキュリティ制御と Cloud Guard、Security Zones、Vault の対応付け",
  "prompt": "規制対象の本番コンパートメントに関する 3 つのセキュリティ要件をトリアージし、適切な OCI セキュリティサービスを選択してください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "start": "t1",
  "nodes": {
    "t1": {
      "prompt": "チケット 1: コンプライアンス要件により、ProdFinance コンパートメント内で開発者やスクリプトがパブリックな Object Storage バケットを作成することを一切禁止し、API 呼び出し自体を即座に拒否する必要があります。",
      "choices": [
        {
          "label": "ProdFinance にパブリックバケットを禁止するレシピを設定した Security Zone を作成する",
          "next": "t2",
          "verdict": "best",
          "outcome": "予防的制御により作成前にパブリックバケットをブロック",
          "explain": "OCI Security Zones はリクエスト時にポリシーを評価し、非準拠のリソース作成や更新を拒否します。"
        },
        {
          "label": "Security Zones を使わずに Cloud Guard Detector Recipes のみを有効化する",
          "next": "t2",
          "verdict": "avoid",
          "outcome": "事後検出のみのため修復前の一瞬はバケットがパブリックになる",
          "explain": "Cloud Guard は作成 API 呼び出しを事前にブロックするのではなく、発生後に設定ミスを検出して修復します。"
        },
        {
          "label": "OCI Vault Secrets 内に警告メモを保存する",
          "next": "t2",
          "verdict": "avoid",
          "outcome": "Vault はキーとシークレットを管理するものでありバケットポリシー強制は行わない",
          "explain": "OCI Vault は暗号化キーとシークレットを扱うサービスであり、コンパートメント構成のガードレールは提供しません。"
        }
      ]
    },
    "t2": {
      "prompt": "チケット 2: SOC チームは、構成ドリフトをスコア化し、異常な国からの不審な IAM ログインをアラート通知し、露出したユーザーキーを自動無効化できるテナンシ全体の単一ダッシュボードを求めています。",
      "choices": [
        {
          "label": "Configuration、Activity、および Threat の Detector/Responder レシピで OCI Cloud Guard を構成する",
          "next": "t3",
          "verdict": "best",
          "outcome": "継続的な CSPM 検出、リスクスコア算出、および自動修復を実現",
          "explain": "Cloud Guard はコンパートメント全体の構成と Audit アクティビティを継続的に検査し、Risk Score を割り当てて Responder レシピを実行します。"
        },
        {
          "label": "すべてのサブネットに OCI Bastion をデプロイする",
          "next": "t3",
          "verdict": "avoid",
          "outcome": "Bastion は SSH とポートフォワーディングを保護するものでありテナンシ全体の CSPM ではない",
          "explain": "OCI Bastion は一時的なプライベート SSH アクセスを提供するサービスであり、IAM ログインや構成ドリフトの監視は行いません。"
        },
        {
          "label": "すべての Compute VNIC に NSG をアタッチする",
          "next": "t3",
          "verdict": "avoid",
          "outcome": "NSG は VCN パケットトラフィックのみをフィルタリングする",
          "explain": "Network Security Group は VCN のインバウンドおよびアウトバウンドパケットを制御するものであり、テナンシ全体のポスチャスコアや IAM 異常検出は行いません。"
        }
      ]
    },
    "t3": {
      "prompt": "チケット 3: 監査人から、データベースパスワードをソースコード外へ安全に保管し、専用 HSM パーティション上に配置された顧客管理の HSM キーで Block Volume を暗号化することが求められています。",
      "choices": [
        {
          "label": "Customer-Managed Keys (CMKs) と Secrets を保持する OCI Virtual Private Vault を作成する",
          "verdict": "best",
          "outcome": "CMKs 向けの専用 HSM パーティションと一元化された Secrets 管理を実現",
          "explain": "Virtual Private Vault はカスタマーマネージド暗号化キー用の分離された HSM パーティションを提供し、アプリケーションシークレットも安全に管理します。"
        },
        {
          "label": "デフォルトの Oracle マネージド Block Volume 暗号化を使い、パスワードを Compute メタデータに保存する",
          "verdict": "avoid",
          "outcome": "顧客 HSM キー所有権を満たさず平文メタデータが露出する",
          "explain": "デフォルト暗号化では Oracle マネージドキーが使用され、インスタンスメタデータは VM 内部から読み取れるため Vault Secret のような保護になりません。"
        },
        {
          "label": "Vault を作成せずに Security Zone のみを有効化する",
          "verdict": "avoid",
          "outcome": "Security Zones はポリシーを強制するがキーやシークレットは保管しない",
          "explain": "Security Zones がカスタマーマネージドキーを要求する場合も Vault が必要であり、Security Zones 自体は暗号化キーの生成や保管を行いません。"
        }
      ]
    }
  }
}
```

:::predict 開発者が Security Zone コンパートメント内に新しいアプリケーションをデプロイし、パブリックな Object Storage バケットを起動しようとしました。コンソールにバケットが表示される前に、認可またはポリシー違反エラーでリクエストが即座に失敗しました。このリクエストをブロックした OCI サービスはどれですか。
**OCI Security Zones** がリクエストをブロックしました。Security Zones は API 評価時にコンパートメント上で予防的セキュリティポリシーを強制し、非準拠の作成や更新が有効になる前に拒否します。
:::

:::warning 整理しておくべき運用上の注意点
- **Cloud Guard Responders は有効化しない限り無断で自動実行されない**: Cloud Guard を設定する際は、テスト中に自動アクションがアプリケーションチームを驚かせないよう、レスポンダを通知のみにするか自動修復にするかを確認してください。
- **Vault キー削除には安全用の待機期間がある**: OCI Vault でアクティブなマスター暗号化キーを削除すると、完全に破棄されたキーで暗号化されたデータが二度と復号できなくなるのを防ぐため、設定可能な削除保留待機期間 (7 日から 30 日) が強制されます。
:::

予防的なコンパートメントガードレールとしての **Security Zones**、テナンシ全体の検出と修復を担う **Cloud Guard**、そして専用 HSM でのキー所有とシークレット管理を行う **OCI Vault** を組み合わせることで、本番環境のコンプライアンスを継続的に維持できます。
