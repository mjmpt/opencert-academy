---
id: ccnaauto-l-2.7
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-2.7
title: Basic、token、API key認証を選ぶ
summary: APIドキュメントに従って認証方式を選び、資格情報を保護します。
scenario: A network automation job can read inventory but fails when it submits a change. The engineer must identify which credential scheme the
  API expects, send it in the right place, and protect it in a scheduled job.
sources:
- url: https://developer.cisco.com/docs/catalyst-center/2-3-7-7/authentication/
  title: Authentication, Cisco Catalyst Center API
  checked: 2026-12-19
  expect:
  - token-based authentication
  - X-Auth-Token
- url: https://developer.cisco.com/docs/thousandeyes/authentication/
  title: Authentication, ThousandEyes API
  checked: 2026-12-19
  expect:
  - HTTP bearer authentication scheme
  - Authorization
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
origin: ai-draft
status: draft
---
:::brief シナリオ
定期実行の変更スクリプトがコントローラーから機器一覧を読み取り、別のサービスからテスト結果を取得します。最初の要求は401で拒否されました。後者は `Authorization` ヘッダーのtokenを受け付けますが、前者はまず短時間有効なtokenを取得する方式です。エンジニアは各APIの認証手順を確認し、資格情報を分けて扱う必要があります。
:::

:::predict Catalyst CenterのtokenエンドポイントはBasic資格情報を受け付け、X-Auth-Tokenを返します。その値を `Authorization: Bearer` で送ったリソース要求は401になりました。文書化された手順に沿う修正は何ですか？
取得したtokenはCatalyst Centerのリソース要求で `X-Auth-Token` ヘッダーに入れます。別サービス用のBearer形式は、その方式を文書化しているAPIだけで使います。
:::

## 知っておくこと
### 認証は呼び出し側を識別する
認証はサービスが呼び出し側の身元を確認する処理です。認可は認証済みの呼び出し側が実行できる操作を決めます。正しい資格情報を使っていても、アカウントやtokenに必要な権限がなければ操作は拒否されます。診断では両者を区別します。401は資格情報がない、または無効である状態を示すことがあります。403は身元が確認されていても操作権限がない状態を示すことがあります。詳細な挙動はAPI仕様に従います。

製品名、SDKのサンプル、ブラウザーで成功した要求から認証方式を推測しないでください。対象APIのバージョンと操作について、方式、token取得手順、ヘッダー名やパラメーター、資格情報の有効期間、必要な権限、失効手順を確認します。プロキシ、ベースURL、テナント、コントローラーの版によって認証先が異なる場合もあります。

### Basic認証はユーザー名とパスワードを送る
HTTP Basic認証はユーザー名とパスワードをBase64でエンコードし、`Authorization` ヘッダーに入れます。エンコードは暗号化ではありません。傍受されたBasic資格情報は復元できます。証明書を正しく検証するHTTPSを使い、意図したホストにだけ送信します。URL、ソースファイル、チケット、シェル履歴、デバッグログに資格情報を含めてはいけません。

Cisco Catalyst Centerなど、一部のCisco APIはtoken取得時だけBasic認証を使います。Catalyst Centerでは認証エンドポイントにBasic資格情報をPOSTし、応答からアクセストークンを取得します。その後の要求では `X-Auth-Token` ヘッダーにtokenを入れます。これは二段階の方式です。最初の資格情報はtoken要求を認証し、tokenは後続のAPI操作を認証します。tokenには有効期間があるため、長時間動作するクライアントは製品の仕様に従って期限切れを検出し、再取得します。

tokenエンドポイントでBasicを使うからといって、リソース要求すべてにBasic資格情報を送らないでください。ヘッダー方式が違えば、ユーザー名とパスワードが正しくても失敗します。コントローラーのtokenを、APIが明示していないのにBearer tokenとして送るのも誤りです。ヘッダー名と値の形式はAPI契約の一部です。

### カスタムtokenとBearer token
tokenはサービスまたは管理者が発行する資格情報です。ユーザー、アプリケーション、役割、テナント、制限された権限を表す場合があります。Bearer tokenは、保有する者がそのtokenの権限を使える方式です。一般的な形式は `Authorization: Bearer <token>` ですが、Cisco APIには `X-Auth-Token` など別のヘッダーもあります。カスタムtokenは、OAuthアクセストークンや別のCisco製品のtokenと自動的に互換性を持つわけではありません。

tokenの発行元、権限、有効期間、更新可否、失効方法を確認します。期限切れtokenは401になることがあります。必要な権限がないtokenでは403になる場合があります。時刻のずれや誤ったAPIホストも、tokenが有効に見えるのに使えない原因になります。文書化されている場合は発行元、対象サービス、scope、ホスト、有効期限を照合します。tokenをデコードして、未文書化のフィールドをサポート済みのインターフェイスと見なさないでください。

ThousandEyes APIは、API keyまたはOAuth Bearer tokenを `Authorization` ヘッダーで使う方法を説明しています。ドキュメントでは、本番自動化向けの組織レベルAPI keyと、試験や探索向けのユーザー関連OAuth tokenを区別しています。これは製品固有の選択です。すべてのAPI keyがBearer形式を使うわけではなく、すべてのOAuth tokenが無人ジョブに適するわけでもありません。

### API keyは統合アプリケーションを識別する
API keyは、APIがアプリケーション、組織、またはユーザーのコンテキストに関連付ける資格情報です。APIによって、専用ヘッダー、Bearer値、または別の場所に入れるため、製品の手順に従います。keyはセッショントークンより長く有効なことがあり、権限範囲、保管、ローテーション、失効が特に重要です。

利用可能な最小権限を使います。開発用と本番用の資格情報を分けます。サービスが対応し、担当者の退職後も自動化を継続する必要があるなら、組織管理の統合IDを優先します。不要なkeyは削除し、漏えいの疑いがある場合や組織の規則に従って更新します。交換時は新しいkeyを発行し、保護された実行環境を更新し、統合の動作を確認してから古いkeyを失効させます。要求の失敗を調べる際にkeyを表示しないでください。

### 実行環境で資格情報を安全に扱う
秘密情報をリポジトリに保存しません。開発スクリプトでは、環境変数から資格情報を読み込めます。本番ランナーでは、対応するsecret storeまたはworkload identityを使います。保存値を読める人を制限します。プロセス一覧やジョブログに表示される可能性がある場合はコマンド引数に資格情報を渡さないでください。Authorizationヘッダーとtoken応答はログから除外します。

通常の診断出力にはメソッド、ホスト、パス、ステータス、安全な相関IDを残し、資格情報は隠します。API keyをクエリー文字列に入れてはいけません。URLはアクセスログ、ブラウザー履歴、監視システム、サポートチケットに複製されやすいためです。証明書を検証するHTTPSを使います。証明書検証を無効にすると中継者に資格情報を見られるおそれがあり、通常の回避策にしてはいけません。

| 方式 | よくある要求形式 | 運用上の注意 |
| --- | --- | --- |
| Basic | `Authorization: Basic ...` | エンコードからパスワードを復元可能。通信とアカウントを保護する |
| カスタムtoken | `X-Auth-Token` など製品固有のヘッダー | 発行元、有効期間、ヘッダー、権限を守る |
| Bearer token | `Authorization: Bearer ...` | 保有者が付与されたアクセスを使える |
| API key | 製品指定のヘッダーまたはBearer値 | 範囲を絞り、安全に保管し、更新と失効を行う |

### 認証失敗を順番に診断する
まずAPIホスト、パス、バージョン、TLS接続を確認します。次に要求の認証方式とヘッダーをドキュメントに照合します。プロセスが資格情報を読み込んでいるか、値が空、途中切れ、誤った引用符、不要な空白を含まないか調べます。tokenの期限と対象コントローラーまたは組織を確認します。最後にアカウントと操作の権限を確認します。

無効な資格情報を無制限に再試行しないでください。サービスによっては連続した未認証要求がアカウントロックや送信元制限を引き起こします。ジョブを止め、方式を修正し、ベンダーの復旧手順に従います。資格情報がログやGit履歴に入った可能性があれば漏えいとして扱い、失効または更新し、複製先を確認します。最新コミットから行を削除しても、過去のGitコミットから秘密情報は消えません。

## 実務での手順
Basic資格情報をカスタムtokenに交換するコントローラーでは、token取得とリソースアクセスを分けます。

```python
import os
import requests

base = os.environ["CATALYST_CENTER_URL"].rstrip("/")
session = requests.Session()
session.verify = True
auth = session.post(
    f"{base}/dna/system/api/v1/auth/token",
    auth=(os.environ["CC_USERNAME"], os.environ["CC_PASSWORD"]),
    timeout=20,
)
auth.raise_for_status()
token = auth.headers.get("X-Auth-Token")
if not token:
    raise RuntimeError("authentication response did not contain a token")
result = session.get(
    f"{base}/dna/intent/api/v1/network-device",
    headers={"X-Auth-Token": token},
    timeout=20,
)
result.raise_for_status()
```

エンドポイントと応答は、利用中のコントローラーリリースに合わせます。この例ではパスワード、token、応答全体を表示しません。本番クライアントではtoken期限切れ、安全な読み取り再試行、ページング、構造化APIエラーも処理します。別サービスでは、そのドキュメントを確認してから認証処理を変更します。

:::warning よくある誤り
- Base64を暗号化と考える。認証情報をHTTPSで保護します。
- すべてのCisco製品が同じtokenヘッダーや有効期間を使うと思い込む。
- 認証成功と変更権限を混同する。
- API keyをURLに入れたり、設定ファイルにコミットしたりする。
- トラブルシュート中に要求ヘッダーやtoken応答を記録する。
- 401を何度も再試行し、ロック制御を発生させる。
- 開発、試験、本番で広範囲な資格情報を使い回す。
:::

:::exam-lens 試験で確認すること
- APIドキュメントから方式と資格情報の配置場所を特定する。
- Basic認証にHTTPSが必要な理由を説明する。
- 最初のBasic認証と後続のカスタムtokenヘッダーを区別する。
- Bearer形式とtoken保護の必要性を認識する。
- 安全な保管、最小権限、ローテーション、失効を選択する。
- 認証の失敗と権限不足を区別する。
:::

## まとめ
- 認証は呼び出し側を識別し、認可は許可される操作を決めます。
- Basic認証は資格情報をエンコードしますが、暗号化しません。
- コントローラーはBasic資格情報をカスタムアクセストークンに交換する場合があります。
- Bearer形式とAPI keyの場所は製品ドキュメントに従います。
- 秘密情報はソースコード外で保管し、アクセスを制限し、ログから除き、漏えい時に更新します。
