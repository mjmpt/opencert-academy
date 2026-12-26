---
id: pcse-l-4.1
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-4.1
lang: ja
title: インフラストラクチャとアプリケーションのセキュリティの自動化
summary: Artifact AnalysisによるCI/CDでのCVEスキャンの自動化、GKEおよびCloud RunでのBinary Authorizationの強制、VM ManagerによるVMおよびコンテナイメージの強化、Security PostureとSHAカスタムモジュールによるドリフト検出を行います。
origin: ai-draft
sources:
- url: https://cloud.google.com/artifact-registry/docs/analysis
  title: Artifact Analysis and vulnerability scanning (Google Cloud)
  checked: 2026-12-08
  expect:
  - artifact analysis
- url: https://cloud.google.com/binary-authorization/docs/overview
  title: Binary Authorization overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - binary authorization
- url: https://cloud.google.com/compute/docs/os-patch-management
  title: About VM Manager Patch (Google Cloud)
  checked: 2026-12-08
  expect:
  - patch
- url: https://cloud.google.com/security-command-center/docs/security-posture-overview
  title: Security posture overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - security posture
- url: https://cloud.google.com/security-command-center/docs/custom-modules-sha-overview
  title: Overview of custom modules for Security Health Analytics (Google Cloud)
  checked: 2026-12-08
  expect:
  - security health analytics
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
あるSaaSエンジニアリングチームは、Google Kubernetes Engine（GKE）とCloud Run上でマイクロサービスを運用し、並行してレガシーのCompute Engine VMも運用しています。先月、手動レビューをすり抜けた3つの本番問題が発生しました。開発者が重大なOpenSSL CVEを含むコンテナイメージをノートPCから直接本番GKEにプッシュしたこと、20台のCompute Engine VMで緊急のOSカーネルパッチ適用が6週間遅れたこと、そしてエンジニアがコンソール上で手動でファイアウォールルールを緩和したことで承認済みのTerraformベースラインからのインフラストラクチャドリフトが発生したことです。パイプライン全体で脆弱性スキャン、デプロイメントアテステーション、OSイメージ強化とパッチ適用、態勢ドリフト検出を自動化する必要があります。
:::

## 押さえておくべきこと

### Artifact AnalysisによるCI/CDでの自動CVEスキャン

**Artifact Registry**と**Artifact Analysis**（旧Container Analysis）は、ビルドおよびデプロイのライフサイクル全体でコンテナイメージと言語パッケージを保護します。

- **自動脆弱性スキャン**: Artifact Registryにコンテナイメージをプッシュすると（またはCI/CDでオンデマンドスキャンを実行すると）、Artifact AnalysisはOSパッケージおよびサポートされている言語依存関係（Go、Java、Node.js、Python、Rust、Ruby、.NET）を検査して既知の**CVE**を検出し、イメージの**SHA-256ダイジェスト**に紐づいた脆弱性メタデータ（`VULNERABILITY`オカレンス）を書き込みます。
- **CI/CDパイプラインゲート（`gcloud artifacts docker images scan` / Cloud Build）**: 本番レジストリへプッシュする*前に*Cloud Build内でオンデマンドスキャンを実行するか、`CRITICAL`または`HIGH`の修正可能なCVEが検出された場合に昇格をブロックします。
- **SLSAビルド来歴**: Cloud Buildは、どのソースリポジトリコミット、ビルダー、ビルドステップがそのアーティファクトを生成したかを検証する署名付き**SLSA来歴（provenance）**メタデータを自動生成し、アテステーションをArtifact Analysisに保存します。

### Binary Authorizationによるデプロイ信頼の強制

脆弱性スキャンだけでは、誰かがDocker Hubからスキャンされていないイメージやサードパーティ製イメージをデプロイするのを阻止できません。**Binary Authorization**は、**GKE**および**Cloud Run**（およびGKE Enterprise）向けのデプロイ時アドミッション制御サービスです。

- **ダイジェストベースの強制**: Binary Authorizationは、PodやCloud Runリビジョンの起動を許可する前に、不変の**SHA-256ダイジェスト**（`:latest`のような可変タグは不可）でコンテナイメージをポリシーと照合します。
- **アテスターと暗号署名**: **アテスター（attestor）**は、Cloud KMS非対称署名鍵ペア（またはPKIX鍵）を保持する信頼された検証機関（QAスキャナー、脆弱性ゲート、Cloud Build SLSAベリファイアなど）を表します。必要なすべてのアテスターからの有効な暗号学的**アテステーション**を持つイメージのみがアドミッションを通過します。
- **評価モードと緊急時対応（Break-glass）**:
  - `ALWAYS_ALLOW`または`REQUIRE_ATTESTATION`（`ENFORCED_BLOCK_AND_AUDIT_LOG`）、およびデプロイを中断せずに新しいポリシーをテストするための`DRYRUN_AUDIT_LOG_ONLY`。
  - **組み込みとユーザー管理**: `built-by-cloud-build`アテスターチェックおよび`gcloud container binauthz attestors`経由で作成されたカスタムアテスターをサポートします。
  - **Break-glass**: `alpha.image-policy.k8s.io/break-glass`アノテーションを追加すると、Cloud Audit Logsに明確な緊急時アラートを記録しつつ緊急時のPod起動を許可できます。

### VMおよびコンテナイメージの強化とパッチ適用

- **Packer / Cloud BuildによるゴールデンVMイメージ**: 最小ベースイメージから強化されたCompute Engineイメージを定期的にビルドし（CISベンチマーク、root SSH無効化、OS Login有効化、不要パッケージ削除）、専用の中央`golden-images`プロジェクトに保存して、`constraints/compute.trustedImageProjects`経由でプロジェクトを制限し、VMが承認されたイメージプロジェクトから*のみ*起動できるようにします。
- **Shielded VM**: **セキュアブート**、**vTPM**、**整合性モニタリング**を有効にし（`constraints/compute.requireShieldedVm`で強制）、起動時のブートキットやルートキットを検出します。
- **VM Manager（OS Config）**: SSHアクセスなしでLinuxおよびWindows VMフリート全体のOSインベントリ、**OSパッチ管理**（`gcloud compute os-config patch-jobs execute`または定期的な**パッチデプロイ**）、および**OSポリシー**を自動化します。
- **コンテナの強化**: 最小限/distrolessのベースイメージ（`gcr.io/distroless/...`またはGoogle Cloudのキュレーション済みイメージ）を使用し、非rootユーザーとしてコンテナを実行し、実行中のコンテナ内でパッチを当てるのではなくベースイメージ更新時にイメージを自動的に再ビルドします。

### 大規模環境でのポリシーとドリフト検出の管理

マルチプロジェクト組織でドリフトを防ぐには、予防的ガードレールと継続的な態勢検出を組み合わせます。

- **Cloud Security Posture Management（CSPM）/ Security Postureサービス**: バージョン管理された**態勢テンプレート**（組み込みおよびカスタムの**組織ポリシー**と**Security Health Analytics**検出器を組み合わせたYAMLバンドル）を定義し、組織またはフォルダレベルでデプロイして、誰かが帯域外でポリシーや非準拠リソースを変更した際に継続的に**ドリフト**を検出します。
- **カスタム組織ポリシー**: 非準拠のTerraform変更やコンソール変更を作成*前に*ブロックします（予防的制御）。
- **Security Health Analytics（SHA）用カスタムモジュール**: Google Cloudリソースタイプに対するカスタムCELルールを使用して、Security Command Centerの組み込みの脆弱性/構成ミス検出器を拡張します（検出的制御）。たとえば、Cloud KMS鍵にローテーション期間が設定されていない場合や、Compute Engineファイアウォールルールが広範なインバウンドを許可している場合にSCC検出結果をトリガーします。
- **IaC検証**: `terraform apply`を実行する前に、プルリクエストパイプライン内でTerraformプランを検証します（`gcloud beta terraform vet`またはSCC IaC Validation）。

### 予防的と検出的のサプライチェーンおよび態勢制御の比較

| 制御 | ステージ | 強制または検出 | 主なメカニズム |
|---|---|---|---|
| Artifact Analysis | ビルド / レジストリ | CVEを検出 | コンテナとOS/言語パッケージをスキャンしメタデータを保存 |
| Binary Authorization | デプロイ時（GKE / Cloud Run） | 強制（またはドライラン） | イメージSHA-256ダイジェスト上のKMS署名アテステーションを検証 |
| `compute.trustedImageProjects` | VM作成時 | 強制 | 未承認のパブリック/外部イメージからのVM起動をブロック |
| VM Manager Patch | ランタイムVMフリート | 更新を強制 | OS Configエージェント経由でのスケジュールされたOSパッチ適用とOSポリシー強制 |
| カスタム組織ポリシー | リソース作成/更新時 | 強制（またはドライラン） | API呼び出し時に構成ミスのあるリソースをブロックするCEL制約 |
| Security PostureとSHAカスタムモジュール | デプロイ後の継続監視 | ドリフトと欠陥を検出 | 稼働中の階層と態勢YAMLを比較しSCC検出結果を生成 |

## 実際の仕組み

3つのギャップすべてを解決するエンドツーエンドの自動パイプラインと態勢構成を構築します。

まず、Cloud Build（`cloudbuild.yaml`のステップロジック）で**Artifact Analysis**スキャンと**Binary Authorization**アテステーション署名を自動化し、本番GKEクラスタで`vuln-attestor`を必須にします。KMS非対称署名鍵を作成し、アテスターを登録して、Binary Authorizationポリシー（`binauthz-policy.yaml`）を構成します。

```yaml
# binauthz-policy.yaml
defaultAdmissionRule:
  evaluationMode: REQUIRE_ATTESTATION
  enforcementMode: ENFORCED_BLOCK_AND_AUDIT_LOG
  requireAttestationsBy:
    - projects/prod-sec-01/attestors/vuln-attestor
globalPolicyEvaluationMode: ENABLE
admissionWhitelistPatterns:
  - namePattern: "gcr.io/google_containers/*"
```

（`DRYRUN_AUDIT_LOG_ONLY`でテストした後に）アテスターを作成し、Binary Authorizationポリシーをインポートします。

```bash
# Create the Binary Authorization attestor backed by a Cloud KMS asymmetric signing key
gcloud container binauthz attestors create vuln-attestor \
  --attestation-authority-note=vuln-note \
  --attestation-authority-note-project=prod-sec-01 \
  --project=prod-sec-01

# Apply the Binary Authorization policy to block unattested images
gcloud container binauthz policy import binauthz-policy.yaml \
  --project=prod-sec-01

# Enforce Binary Authorization on the production GKE cluster
gcloud container clusters update prod-gke-cluster \
  --zone=us-central1-a \
  --binauthz-evaluation-mode=PROJECT_SINGLETON_POLICY_ENFORCE \
  --project=prod-app-01
```

Cloud Runについても同様に、`gcloud run services update`で`--binary-authorization=default`を渡すと同じプロジェクトポリシーが強制されます。

2番目に、`env=prod`ラベルが付いたVMを対象とする定期的な週次パッチデプロイを作成して**VM Manager**（`osconfig.googleapis.com`）でCompute Engineフリート全体のOSパッチ適用を自動化します（また`constraints/compute.trustedImageProjects`を使用してVM作成をゴールデンイメージに制限します）。

```bash
# Create a recurring weekly OS patch deployment every Sunday at 02:00 UTC
gcloud compute os-config patch-deployments create prod-weekly-patch \
  --instance-filter-group-labels="env=prod" \
  --recurring-schedule-frequency=weekly \
  --recurring-schedule-weekly-day=SUNDAY \
  --recurring-schedule-time-of-day="02:00:00" \
  --recurring-schedule-time-zone="UTC" \
  --duration=3600s \
  --project=prod-app-01
```

3番目に、`Production`フォルダにアタッチされたカスタム**Security Health Analytics**モジュール（`sha-custom-firewall.yaml`）を含む**Security Posture**をデプロイし、手動のファイアウォールドリフトや過度に許可的なルールが即座にSCC検出結果を生成するようにします。

```yaml
# Custom SHA module detecting Compute firewall rules allowing 0.0.0.0/0 on port 22
predicate:
  expression: "resource.direction == 'INGRESS' && resource.sourceRanges.exists(r, r == '0.0.0.0/0') && resource.allowed.exists(a, a.IPProtocol == 'tcp' && (!has(a.ports) || a.ports.exists(p, p == '22')))"
resourceSelector:
  resourceTypes:
    - compute.googleapis.com/Firewall
severity: CRITICAL
description: "Detects VPC firewall rules allowing SSH from 0.0.0.0/0."
```

これを**Security Postureデプロイ**（`gcloud scc posture-deployments create`）と組み合わせることで、承認済みの組織ポリシーまたはSHA検出器からの逸脱がSecurity Command Centerで態勢ドリフトとしてフラグ付けされます。

:::warning よくある落とし穴
- **Binary AuthorizationやGKEマニフェストで可変のコンテナタグ（`:latest`）を参照すること。** Binary Authorizationは不変の**SHA-256ダイジェスト**（`image@sha256:...`）に紐づくアテステーションを検証します。可変タグを参照するデプロイは検証に失敗するか、決定論的な検証をバイパスしてしまいます。
- **Binary AuthorizationでGoogleシステムイメージの許可リストへの登録を忘れること。** `globalPolicyEvaluationMode: ENABLE`やシステムイメージパターン（`gke.gcr.io/*`、`us-docker.pkg.dev/gke-release/*`）を含めずに`defaultAdmissionRule`を`REQUIRE_ATTESTATION`に設定すると、GKEコントロールプレーンのアドオンのスケジューリングがブロックされるおそれがあります。
- **OS ConfigエージェントやIAM権限なしでVM Manager Patchを有効にすること。** VM Managerには`osconfig.googleapis.com`、ゲストVM内で実行されている`osconfig-agent`、およびメタデータフラグ`enable-osconfig=TRUE`が必要です。
- **予防的な組織ポリシーと検出的なSHAカスタムモジュールを混同すること。** 組織ポリシーは作成/更新時に非準拠のAPIリクエストをブロックするのに対し、Security Health Analyticsカスタムモジュールは既存および新規のリソースを継続的に監視し、API呼び出しをブロックすることなくSCC検出結果を発行します。両方を併用してください。
- **`DRYRUN_AUDIT_LOG_ONLY`を無期限に有効なままにすること。** ドライランはロールアウト中にアテスターを安全に検証しますが、未承認イメージを実際に停止するには`ENFORCED_BLOCK_AND_AUDIT_LOG`に切り替える必要があります。
:::

:::predict リリースイメージのダイジェストは`sha256:7ac4...`で、スキャンレポートには修正可能なHIGHの検出結果が1件あります。本番GKEポリシーは脆弱性アテステーションを必須としています。ビルドジョブは完了しましたが、このダイジェストに対するアテステーションはありません。スキャンレポートがあることを理由にリリースを許可すべきですか？
いいえ。スキャンレポートは審査の証拠ですが、設定されたアドミッション要件を満たしません。リリースをブロックしたまま、チームの文書化された重大度ポリシーに従ってください。必要に応じて修正または再ビルドし、昇格前にこのダイジェストそのものに対する必須のアテステーションを作成して検証します。タグや別のダイジェストに対するアテステーションでは、デプロイ対象が審査済み成果物であることを証明できません。
:::

:::exam-lens 試験のポイント
- サプライチェーンフローを把握する: **Cloud Build**（ビルドしてSLSA来歴を出力）-> **Artifact Registry + Artifact Analysis**（プッシュ時/オンデマンドでCVEをスキャン）-> **Attestor**（Cloud KMSでアテステーションに署名）-> **Binary Authorization**（**GKE**と**Cloud Run**でダイジェストベースのアドミッションを強制）。
- 自動化されたVM OSパッチ適用とOSポリシー強制には**VM Manager**（`os-config`）、ブート整合性には**Shielded VM**、ゴールデンイメージの強制には`compute.trustedImageProjects`を使用する。
- **Security Posture**（ドリフト検出を備えた宣言型の組織ポリシー + SHAバンドル）、**カスタム組織ポリシー**（予防的なCELガードレール）、および**Security Health Analyticsカスタムモジュール**（SCC検出結果を生成する検出的なCELルール）を区別する。
- Binary Authorizationの**break-glass**の仕組み（`alpha.image-policy.k8s.io/break-glass`アノテーションにより、監査イベントを記録しつつ緊急時にアドミッションをバイパスする）を把握する。
:::

## まとめ

- Artifact AnalysisはCI/CDおよびArtifact Registry内でOSと言語依存関係全体のCVEスキャンを自動化し、Cloud Buildは署名付きSLSA来歴を提供します。
- Binary Authorizationは、不変のSHA-256イメージダイジェストに紐づく暗号学的アテステーションを使用して、GKEおよびCloud Run上でデプロイ時のアドミッション制御を強制します。
- ゴールデンイメージパイプライン（`compute.trustedImageProjects`）、Shielded VM、VM Managerパッチデプロイにより、手動SSHなしでCompute Engineフリートの強化とパッチ適用を維持します。
- Security Postureテンプレート、カスタム組織ポリシー、Security Health Analyticsカスタムモジュールは、組織およびフォルダ規模で構成ドリフトを検出および防止します。
