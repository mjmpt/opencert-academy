---
id: sx-l-3.8
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-3.8
lang: ja
title: 保存時および通信時の暗号化適用、TLS 1.3、エンベロープ暗号化階層
summary: 認証付き対称暗号モードを選定し、TLS 1.3とmTLS通信経路を強化し、KMSエンベロープ暗号化階層によってストレージ保護を拡張します。
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/fips/197/final
  title: FIPS 197, Advanced Encryption Standard (AES)
  checked: 2026-12-22
  expect:
  - advanced encryption standard
- url: https://csrc.nist.gov/pubs/sp/800/38/d/final
  title: NIST SP 800-38D, Galois/Counter Mode (GCM) and GMAC
  checked: 2026-12-22
  expect:
  - Galois/Counter Mode
- url: https://csrc.nist.gov/pubs/sp/800/111/final
  title: NIST SP 800-111, Guide to Storage Encryption Technologies
  checked: 2026-12-22
  expect:
  - storage encryption
- url: https://docs.aws.amazon.com/kms/latest/developerguide/kms-cryptography.html
  title: AWS KMS cryptographic details
  checked: 2026-12-22
  expect:
  - envelope encryption
- url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
  title: NIST SP 800-52 Rev. 2, TLS Implementation Guidelines
  checked: 2026-12-22
  expect:
  - TLS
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
EC物流プラットフォームが、出荷マニフェスト、顧客請求書、ドライバーのテレメトリーをオブジェクトストレージ、マネージドリレーショナルデータベース、分散Kubernetesマイクロサービスに保存しています。最近のアーキテクチャレビューで、完全性検証のないレガシーCBCモードのファイル暗号化、クラスター内での平文HTTPによるマイクロサービス間通信、そしてアプリケーション環境変数に保存された単一の静的AES鍵で40 TBのオブジェクトデータを暗号化している問題が見つかりました。通信保護を再設計し、認証付き暗号モードを選定し、スケーラブルなエンベロープ暗号化階層を実装する必要があります。
:::

## 知っておくべきこと

### 認証付き暗号と暗号モードの選定

対称暗号は大容量データを効率的に保護しますが、危険な暗号モードを選ぶとAES-256（FIPS 197）を使っても機密性が損なわれます。従来のECB（Electronic Codebook）モードは同一平文ブロックを同一暗号文ブロックへ変換するため、構造やパターンが露出します。CBC（Cipher Block Chaining）はパターンを隠しやすくしますが、標準では完全性や真正性を提供せず、認証のないパディングや不適切なエラー処理と組み合わされると改ざんやパディングオラクル脆弱性にさらされます。

現代のエンタープライズ設計では、機密性と完全性検証を1つの構造で提供する**AEAD（Authenticated Encryption with Associated Data）**モードが必須です。

- **AES-GCM（NIST SP 800-38D）**: カウンターモード暗号とGalois Hash認証を組み合わせます。ハードウェアアクセラレーション（`AES-NI`）により現代のCPUで高速に動作します。**重要な運用ルール**: 同じAES-GCM鍵でnonce/IVを決して再利用しないでください。nonce再利用は機密性と認証タグ完全性の両方を致命的に破壊します。ランダム96ビットnonceの衝突限界より十分早く鍵をローテーションするか、決定論的カウンター割り当てを使います。
- **ChaCha20-Poly1305**: AESハードウェアアクセラレーションを持たないCPU（古いモバイルや組み込み機器など）上で高速かつ定数時間で動作する現代的なAEAD代替方式です。
- **AES-XTS**: 保存サイズを増やさずにセクター単位で独立暗号化するブロックレベルのディスク・ボリューム暗号化向け標準です。XTSは認証タグを持たない機密性のみのモードである点に注意し、改ざん検知が必要な場合は完全性管理やファイルシステム検査を組み合わせます。

AEADは、テナントID、テーブル名、暗号化コンテキストなどの**AAD（Additional Authenticated Data）**を暗号化せずに認証することもできます。復号時に呼び出し側が完全一致するAADを渡さないと復号が失敗します。暗号文をテナントコンテキストに結び付けることで、攻撃者がTenant Aの暗号化ブロブをTenant Bのアカウントへ複製する攻撃を防げます。

### TLS 1.3とmTLSによる通信時暗号化の強化

現代の通信暗号化は**TLS 1.3**（RFC 8446）を標準とし、更新待ちのレガシークライアントにのみ強化された**TLS 1.2**を許可します（NIST SP 800-52 Rev. 2準拠）。TLS 1.3は静的RSA鍵交換、CBC暗号、SHA-1、圧縮を削除して従来の脆弱性を排除しました。すべてのTLS 1.3鍵交換は一時的なDiffie-Hellman（ECDHEまたはハイブリッドPQC）を使用し、**PFS（Perfect Forward Secrecy）**を保証します。サーバーの長期秘密署名鍵が数年後に漏えいしても、過去に記録されたネットワークセッションを後から復号することはできません。

TLS 1.3はハンドシェイク遅延も1往復（1-RTT）へ短縮しました。オプションの**0-RTTアーリーデータ**機能は接続再開をさらに高速化しますが、単独では完全なリプレイ保護を備えていないため、状態変更を行うHTTPメソッド（`POST`、`PUT`、`DELETE`）では0-RTTを無効化する必要があります。

クラウドクラスターやハイブリッド接続内の東西（east-west）サービス間通信には、**mutual TLS（mTLS）**でサーバーとクライアント双方の証明書を検証します。自動化されたワークロードID（短命X.509証明書など）と組み合わせると、セグメント化されたネットワーク内部であっても不正コンテナや誤ルーティング通信が内部APIを呼び出すことを防げます。レイヤー3では**IPsec**（IKEv2 + AEAD付きESP）が信頼できないWAN上の拠点間VPNトンネルを保護し、レイヤー2では**MACsec**がデータセンタースイッチ間のラインレートハードウェア暗号化を提供します。

### 多層的な保存時暗号化

保存時暗号化は、どのレイヤーで暗号処理を実行するかによって異なる脅威境界へ対処します（NIST SP 800-111）。

- **フルディスク / ボリューム暗号化**: 電源断または物理的に盗難されたドライブや廃棄ハードウェアを保護します。ホストが起動してボリュームをマウントすると、許可されたOSプロセスは透過的に復号済みファイルを読み取れます。
- **データベースTDE（Transparent Data Encryption）**: アプリケーションを変更せずに、データベースのデータファイル、ログ、バックアップスナップショットを自動暗号化します。オフラインのディスク盗難を防ぎますが、侵害されたアプリアカウントやDBAが平文テーブルへ`SELECT *`を実行する行為は阻止できません。
- **アプリケーションレベル（列/フィールド）暗号化**: 特に機微な属性（SSN、トークン、医療メモなど）をデータベースへ書き込む前にアプリケーション内で暗号化します。DBAやバックアップ担当者にも暗号文しか見えませんが、専用技術を使わない限り暗号化列では標準の範囲検索や全文索引が利用できなくなります。

### エンベロープ暗号化階層

40 TBのオブジェクトデータをネットワーク越しに中央のHSMやKMS APIへ送るのは低速かつ高コストであり、APIペイロード上限にも突き当たります（例: AWS KMSの直接暗号化は4 KBが上限）。**エンベロープ暗号化（envelope encryption）**は、2層（または多層）の鍵階層によって拡張性と鍵ローテーションのボトルネックを両方解消します。

1. **DEK（Data Encryption Key）**をファイル、オブジェクト、またはデータベースセグメントごとに生成し、AES-256-GCMを用いてローカルのメモリ/CPU速度で大容量データを暗号化します。
2. KMSまたはFIPS検証済みHSMの内部に保持された**KEK（Key Encryption Key）**が、平文のDEKを暗号化（ラップ）します。
3. アプリケーションは**暗号化データとラップ済みDEK**およびメタデータ（鍵ID、バージョン、AADコンテキスト）を一緒に保存し、直ちにメモリから平文DEKを消去します。

復号時、アプリケーションは小さなラップ済みDEKのみをKMS/HSMへ送ります。KMSはIAMポリシーとAAD暗号化コンテキストを検証し、DEKをアンラップしてTLS越しに一時返却します。KEKをローテーションする際も、40 TBの保存オブジェクトを再暗号化せず、小さなラップ済みDEKを再ラップするだけで済むため運用負荷が軽くなります。

### 暗号化レイヤーとモードの比較

| メカニズム | レイヤー / 範囲 | 主な緩和対象脅威 | 完全性 / PFS | 防げないこと |
|---|---|---|---|---|
| AES-256-GCM | オブジェクト、ファイル、ペイロードAEAD | 開示および暗号文改ざん | 組み込みAEADタグ | 同一鍵でのnonce再利用 |
| TLS 1.3 + mTLS | レイヤー4/7ネットワーク通信 | 盗聴、MITM、不正内部クライアント | AEAD + 必須PFS | 侵害済みエンドポイントやアプリロジック |
| IPsec / MACsec | レイヤー3 WAN / レイヤー2リンク | スイッチ間や通信回線での盗聴 | 完全性検証 + トンネル認証 | カプセル化解除後の許可ホストによる悪用 |
| ボリューム / TDE暗号化 | 保存時のディスクおよびDBファイル | ドライブの物理盗難やオフラインバックアップ漏えい | 通常は機密性のみ | 特権を持つ稼働中SQLクエリや侵害済みアプリロール |
| フィールド単位エンベロープ暗号化 | 特定の機微列・フィールド | 無許可のDBA、バックアップ、クロステナント閲覧 | AEAD + 紐付きAADコンテキスト | 復号権限を持つアプリケーションの侵害 |

## 実務での進め方

プラットフォームチームはNGINXでTLS 1.3の強化（APIに対する0-RTTアーリーデータの無効化とOCSP Staplingの有効化）を徹底し、テナントコンテキストメタデータを紐付けたエンベロープ暗号化を構成します。

```nginx
# Hardened TLS 1.3 / 1.2 transport configuration for API ingress
server {
    listen 443 ssl;
    http2 on;
    server_name api.logistics.example;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers off;
    ssl_ciphers ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305;
    ssl_early_data off;

    ssl_stapling on;
    ssl_stapling_verify on;
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
}
```

```json
{
  "envelope_version": "2",
  "algorithm": "AES-256-GCM",
  "kek_id": "arn:aws:kms:us-east-1:111122223333:key/alias/invoice-kek",
  "encryption_context_aad": {
    "tenant_id": "tenant-8492",
    "classification": "restricted-financial",
    "record_type": "invoice_pdf"
  },
  "wrapped_dek_b64": "<kms-ciphertext-blob>",
  "nonce_b64": "<unique-96-bit-random-nonce>",
  "ciphertext_tag_b64": "<aead-ciphertext-and-auth-tag>"
}
```

エンベロープ暗号化の展開時には、次の3つの運用安全策を確認します。

1. 特定のDEKの下で行う各暗号化操作で常に新しい一意のnonceを生成し、乱数生成器の健全性を検証します。
2. 暗号文が別顧客のテナント間でリプレイされないよう、KMS復号呼び出し時に`encryption_context_aad`の完全一致を必須にします。
3. 未暗号化の内部セグメントに機微ペイロードが露出しないよう、TLS終端ポイントをエンドツーエンドで監査します（ロードバランサーとバックエンドポッド間をmTLSで再暗号化）。

:::predict 基盤には認証されていないCBC暗号化ファイル、平文の内部HTTP、40 TBに共用する固定鍵があります。チームはどの変更を行うべきですか？
保存データには認証付き暗号モードを使い、サービス間通信にはmTLSを導入します。データごとのDEKを管理対象KEKでラップするエンベロープ暗号化を採用します。
:::

```oca-lab
{
  "id": "sx-l-3-8-branch",
  "type": "branch",
  "title": "共用データ暗号鍵を置き換える",
  "prompt": "提示された証拠に基づいて、安全な管理操作を選んでください。",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "ストレージレビューで、アプリケーションの環境変数に固定鍵が1つあり、整合性検査のない旧式CBC暗号文が見つかりました。 最初に何をしますか。",
      "choices": [
        {
          "label": "同じ鍵を使い続け、復旧を検証せずにファイルをその場で新しいモードへ切り替える。",
          "verdict": "avoid",
          "outcome": "唯一のコピーが読み取れなくなるおそれがあります。",
          "explain": "上書き変換に失敗した場合、検証済みの復旧手段がありません。"
        },
        {
          "label": "鍵のラップを承認済みKMSへ移し、段階的な検証と切り戻しを伴う認証付き再暗号化を計画する。",
          "verdict": "best",
          "next": "verify",
          "outcome": "アプリケーション環境から鍵管理を分離できます。",
          "explain": "ラッピングを管理することで長期使用する鍵の直接露出を抑えます。"
        }
      ]
    },
    "verify": {
      "prompt": "鍵管理の準備ができました。移行をどう検証しますか。",
      "choices": [
        {
          "label": "すべてのオブジェクトを一度に変換し、旧コピーを直ちに削除する。",
          "verdict": "avoid",
          "outcome": "変換障害が起きると、検証済みの復旧用コピーが残らないおそれがあります。",
          "explain": "段階的な変換と復元確認により、移行中のデータ可用性を守れます。"
        },
        {
          "label": "代表的なデータセットで試行し、認証付き復号と復元の動作を確認してから、計画的な展開を行います。",
          "verdict": "best",
          "outcome": "変換範囲を広げる前に、チームは正確性と復旧を検証します。",
          "explain": "代表的な試行により、データと復旧手順が引き続き利用できる証拠を得られる。"
        }
      ]
    }
  }
}
```

:::warning よくある誤り
- 新規アプリケーション暗号化でECBモードや未認証CBCモードを使用すること。常にAES-256-GCMやChaCha20-Poly1305などのAEAD構成を選びます。
- 同じAES-GCM鍵でnonce/IVを再利用すること。nonce再利用は機密性と認証タグの両方を破壊します。
- データベースTDEやボリューム暗号化が侵害済みアプリアカウントやDBAによる無許可`SELECT`クエリを防げると思い込むこと。高影響の属性にはフィールド単位暗号化と厳格な最小権限を追加します。
- エンベロープ暗号化を使わず大容量ファイルをKMS API呼び出しで直接暗号化すること。ローカルでDEKを生成し、ラップ済みDEKのみをKMSへ送ります。
- 状態変更を行うAPIエンドポイントでTLS 1.3の`0-RTT`アーリーデータを有効のままにすること。アプリ層で明示的に緩和しない限り、アーリーデータには完全なリプレイ保護がありません。
- エッジロードバランサーでTLSを終端し、共有の内部VPCやクラスターサブネットで平文HTTPを送ること。内部サービス間はmTLSでエンドツーエンド暗号化を強制します。
:::

:::exam-lens 試験のポイント
- 適切な暗号モード（AES-GCM、ChaCha20-Poly1305、AES-XTS）を選定し、ECBや未認証CBCが危険な理由を説明します。
- mTLS、IPsec、MACsecと並べて、TLS 1.3のセキュリティ改善点（必須の一時的PFS、レガシー暗号削除、1-RTT高速化、0-RTTリプレイ注意点）を説明します。
- それぞれが対処する脅威境界に応じて、ボリューム暗号化、データベースTDE、アプリケーションのフィールド単位暗号化を区別します。
- エンベロープ暗号化（大容量データを暗号化するDEK、KMS/HSM内でDEKをラップするKEK、暗号文をコンテキストへ紐付けるAAD）を図解・説明します。
- 運用上、nonceの一意性とエンドツーエンドのTLS終端方針が重要な理由を説明します。
:::

## まとめ

- AEADモード（AES-256-GCM、ChaCha20-Poly1305）は機密性と完全性の両方を保護しますが、厳格なnonce一意性が必須です。
- TLS 1.3はPFSと最新暗号を必須とします。状態変更リクエストでは0-RTTを無効化し、内部の東西通信にはmTLSを強制します。
- 保存時暗号化レイヤーは意図的に選びます。ボリューム暗号化とTDEはオフライン媒体を守り、フィールド単位暗号化は特権を持つ稼働中クエリから機微値を保護します。
- エンベロープ暗号化は、AAD暗号化コンテキストに紐付け、中央KMS/HSMのKEKでラップされたローカルDEKで大容量データを暗号化することで容易に拡張できます。
- 強固な暗号とHSTS、バックエンドリンクの再暗号化、検証済みの鍵ローテーション手順を組み合わせます。
