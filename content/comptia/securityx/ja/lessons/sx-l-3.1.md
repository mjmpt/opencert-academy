---
id: sx-l-3.1
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-3.1
lang: ja
title: エンタープライズのフェデレーション、SAML、OIDC、Kerberos、MFAのトラブルシューティング
summary: SAML 2.0アサーション、OpenID Connectフロー、Kerberosチケット、多要素認証システムにわたる認証障害を診断します。
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/4/final
  title: NIST SP 800-63-4, Digital Identity Guidelines
  checked: 2026-12-22
  expect:
  - Digital Identity Guidelines
- url: https://www.rfc-editor.org/rfc/rfc4120.html
  title: RFC 4120, The Kerberos Network Authentication Service (V5)
  checked: 2026-12-22
  expect:
  - Kerberos
- url: https://www.rfc-editor.org/rfc/rfc7522.html
  title: RFC 7522, Security Assertion Markup Language (SAML) 2.0 Profile for OAuth 2.0
  checked: 2026-12-22
  expect:
  - Security Assertion Markup Language
- url: https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc
  title: Microsoft Learn, OpenID Connect on the Microsoft identity platform
  checked: 2026-12-22
  expect:
  - OpenID Connect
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
週末の証明書ローテーションとIdPポリシー更新の後、月曜日の朝に3件の緊急チケットが起票されました。財務アナリストがSAML SSOでSaaS経費ツールへサインインできません。開発者はOpenID Connect（OIDC）による社内Webポータルへのサインイン時にリダイレクトエラーを受け取ります。支社のWindowsドメインユーザーはKerberos経由で社内ファイル共有へアクセスできませんが、ローカルアカウントでは動作します。IAMエンジニアは、アクセス復旧のためにセキュリティ統制を無効化するのではなく、各プロトコル障害を体系的に切り分ける必要があります。
:::

## 知っておくべきこと

### 体系的な認証トラブルシューティングの順序

ID障害はエンドユーザーにはどれも同じ「ログイン失敗」に見えますが、根本原因は異なるプロトコル境界に存在します。層ごとに問題を切り分けます。

1. 時刻同期: 時刻が許容範囲を超えてずれると、Kerberosチケット、SAMLの `NotBefore`/`NotOnOrAfter` 有効期間、OIDC JWTの `exp`/`nbf` クレーム、TOTPコードがすべて失敗します。
2. トランスポートとDNS: 期限切れのTLS証明書、OCSP確認の障害、古いDNSレコードにより、IdPメタデータ取得やKDCへの接続が失敗します。
3. 信頼と暗号: 署名証明書の不一致、クライアント側で未更新のローテーション済みJWKS鍵、誤ったService Principal Name（SPN）が原因となります。
4. ポリシーとクレーム: 属性の欠落、不正な `NameID` 形式、未承認のリダイレクトURI、MFA保証ルール未達などが発生します。

設定を変更する前に、クライアントとIdP双方のログから正確な相関ID、HTTPステータス、プロトコルエラーコード、タイムスタンプを必ず採取します。

### SAML 2.0フェデレーションのトラブルシューティング

SAML 2.0は、Identity Provider（IdP）が署名したXMLアサーションをService Provider（SP）が消費する仕組みです。エンタープライズの障害の大半は、次の5つの厳密な不一致に起因します。

- 証明書不一致: IdPがトークン署名証明書をローテーションした一方、SPのメタデータに期限切れまたは以前の公開証明書が残っている。
- Entity IDまたはACS URLの不一致: アサーション内のAssertion Consumer Service（ACS）URLや `Audience` 制限が、SPの期待値と末尾スラッシュやスキームを含め1文字単位で一致していない。
- クロックスキュー: アサーションの `NotBefore` や `NotOnOrAfter` 境界がSPの許容時刻差から外れている。
- クレームまたは `NameID` の不一致: SPがメールアドレスや不変IDでユーザーを対応付けているのに、IdPが一時識別子や大文字小文字、ドメイン修飾の異なる値を送信している。
- 暗号化またはバインディングエラー: SPが暗号化アサーションやHTTP-POSTバインディングを期待しているのに、IdPが平文アサーションを送信したり誤ったリレーステートを使ったりしている。

本番で修正を試すためにアサーション署名を削除したり、Audience検証を省略したりしてはいけません。代わりに、デコードしたアサーションのメタデータとSP構成メタデータを並べて比較します。

### OpenID Connect（OIDC）とOAuth 2.0のトラブルシューティング

OIDCはJSON Web Token（JWT）とRESTエンドポイントを使い、OAuth 2.0の上にID層を構築します。代表的な運用障害には次のようなものがあります。

- リダイレクトURI不一致: 認可サーバーが、登録済み値とスキーム、ホスト、ポート、パス、大文字小文字の異なる `redirect_uri` を拒否する。
- PKCEまたはstate検証エラー: パブリッククライアントで `code_verifier` が `code_challenge` と一致しない、またはプロキシやロードバランサーが `state` や `nonce` を保存するセッションCookieを破棄する。
- 発行者（`iss`）または対象者（`aud`）不一致: 別テナント、別環境、別クライアントアプリ向けに発行されたIDトークンやアクセストークンをAPIが拒否する。
- 鍵ローテーション（`kid`）エラー: クライアントがディスカバリエンドポイントから取得した古いJSON Web Key Set（JWKS）をキャッシュしたままで、新鍵で署名されたJWTを検証できない。
- スコープと同意の失敗: 必要なスコープ（`openid`、`profile`、`email`）の欠落や管理者同意ポリシーによる遮断がトークン発行を妨げる。

まずプロバイダーのディスカバリ文書（`/.well-known/openid-configuration`）を確認し、発行者URL、認可エンドポイント、JWKS URIがアプリケーション設定と一致しているかを確かめます。

### Kerberos認証のトラブルシューティング

Kerberos（RFC 4120）は、Key Distribution Center（KDC）が仲介する対称鍵チケットを使い、ネットワーク上でユーザーパスワードを送信せずに認証します。クライアントはAuthentication Service（AS）からTicket-Granting Ticket（TGT）を取得し、次にTicket-Granting Service（TGS）でサービスチケットと交換します。

よくあるエンタープライズ障害は次のとおりです。

- クロックスキュー: Kerberosは厳格な時刻差上限を強制します（Active DirectoryやMIT Kerberosでは通常デフォルトで5分）。正規NTPサーバーから遮断された支社拠点は直ちに失敗します。
- SPNの欠落または重複: サービスアカウントに適切な `HTTP/host.example.com` や `cifs/files.example.com` のSPNがない場合、または2つのアカウントが同じSPNを登録している場合、KDCは有効なチケットを発行できず、クライアントはレガシーNTLMへフォールバックするか完全に失敗します。
- 暗号化方式の不一致: KDC上でレガシーなRC4や古い暗号を無効化すると、キータブやコンピュータアカウントに古い鍵しか持たないサービスが停止します。
- 制約付き委任とDNSの問題: PTRやCNAMEの正規化に誤りがあると、クライアントが登録済みSPNと一致しない想定外のホスト名でチケットを要求します。

### MFAとフィッシング耐性認証器のトラブルシューティング

NIST SP 800-63-4は、より高い保証レベルにおいてフィッシング耐性認証器（FIDO2/WebAuthnハードウェアキーやパスキーなど）を重視しています。MFA障害は、TOTPの時計ずれ、社内Wi-Fiでのプッシュ通知送信遮断、SMS配信遅延、WebAuthn構成でのRP IDやオリジン不一致からよく発生します。ドメイン名変更後にWebAuthnが失敗した場合は、最初に依存パーティ識別子（`rpId`）と許可オリジンを確認します。障害時にMFAを全体無効化するのではなく、ハードウェアキーと厳格なアラートで保護した文書化済みの非常用（ブレークグラス）復旧アカウントを維持します。

### 認証プロトコルのトラブルシューティング比較

| プロトコル | 主なアーティファクト | よくある障害の根本原因 | 最初の診断確認 |
|---|---|---|---|
| SAML 2.0 | 署名付きXMLアサーション | IdP署名証明書の期限切れや不一致、ACSや `Audience` 不一致 | IdP署名証明書のサムプリントとSPメタデータを比較する |
| OIDC / OAuth 2.0 | JWT（`id_token`、`access_token`） | リダイレクトURI不一致、古いJWKSキャッシュ、誤った `iss`/`aud` | ディスカバリJSON、`kid` ヘッダー、トークンクレームを検査する |
| Kerberos V5 | 暗号化チケット（TGT、サービスチケット） | クロックスキュー、SPN重複や欠落、暗号化方式不一致 | NTP時刻差、`klist` チケット、SPN登録状況を確認する |
| MFA（TOTP / FIDO2） | OTPコードまたはWebAuthnアサーション | 時計ずれ、プッシュ送信遮断、WebAuthn `rpId` 不一致 | クライアント時刻同期、送信ファイアウォール、RPオリジンを確認する |

## 実務での進め方

IAMエンジニアは読み取り専用の確認コマンドを使い、月曜朝の3件のチケットを切り分けます。まず、影響を受ける支社端末で時刻同期とKerberosチケットを確認します。

```sh
# Check NTP sync status on Linux admin host or equivalent w32tm /query /status on Windows
chronyc tracking

# Inspect current Kerberos tickets and encryption types
klist -e

# Verify whether a service ticket can be acquired cleanly
kvno cifs/files01.corp.example.com
```

ドメインコントローラー側では、チケット発行を妨げる重複SPNの有無を確認します。

```text
setspn -X
setspn -Q cifs/files01.corp.example.com
```

次に、OIDCのリダイレクトおよび署名鍵の問題を診断するため、エンジニアはプロバイダーのディスカバリ文書を検査し、公開ログに秘密を露出させない形でJWTヘッダーをデコードして、稼働中のJWKSに `kid` が存在するか確認します。

```sh
curl -sS https://idp.corp.example.com/.well-known/openid-configuration \
  | jq '{issuer, authorization_endpoint, token_endpoint, jwks_uri}'

curl -sS https://idp.corp.example.com/.well-known/jwks.json \
  | jq '.keys[] | {kid, kty, use, alg}'
```

JWKSには日曜日のローテーションで生成された新しい `kid` が含まれていましたが、社内ポータルは古い鍵セットをキャッシュしたままでした。ポータルのJWKSキャッシュをクリアし、未知の `kid` を受け取った際に自動再取得する設定へ変更すると、OIDC障害は直ちに解消します。

3つ目に、財務SaaSツールのSAMLメタデータXMLをIdP側と比較したところ、SaaSテナントが古いトークン署名証明書のサムプリントを保持していることが分かります。古い証明書と並べて新しいIdP証明書をアップロードする（段階的ロールオーバー）ことで、署名検証を無効化せずに財務チームのSSOが復旧します。

:::predict フェデレーションのトレースでは、SAML応答を10:14:08 UTCに受信していますが、アサーションの有効期限は10:14:00 UTCです。DNSとアプリケーションのヘルスチェックは正常で、ユーザーはほかのサービスにはサインインできます。最も可能性の高い原因は何ですか？
サービスプロバイダーが評価した時点でアサーションが期限切れです。時刻のずれ、または誤った有効期間が最も考えられます。署名証明書を変更したりMFAを無効にしたりする前に、IDプロバイダーとサービスプロバイダーの時刻、アサーションのタイムスタンプ、許容される時刻差を確認します。
:::

:::warning よくある誤り
- 迅速に切り分けるためにSAML署名検証、OIDC発行者チェック、MFAポリシーを無効化すること。原因調査のために本番の検証を弱めてはいけません。
- 依存パーティ全体で新旧両証明書を事前配置する代わりに、IdP署名証明書を即時一括切り替えすること。
- リモート支社でのNTP時刻ずれを見落とすこと。数分のクロックスキューでKerberos、TOTP、短い有効期間のSAML/JWTが同時に停止します。
- サービスを別アカウントへ移行する際に重複SPNを登録し、Kerberosのサイレント失敗や不要なNTLMフォールバックを招くこと。
- ディスカバリエンドポイントから有効期限付きキャッシュで鍵を動的取得せず、静的なJWKSファイルをアプリケーション内にハードコードすること。
- トラブルシューティング中にシークレット、リフレッシュトークン、完全なSAMLアサーションを安全でないチケット管理システムや公開オンラインデコーダーへ渡すこと。
:::

:::exam-lens 試験のポイント
- 署名証明書ローテーション、ACS URL、`Audience` 制限、クロックスキュー、`NameID` クレームに関するSAML障害を診断します。
- `redirect_uri`、PKCE、`state`/`nonce`、`iss`/`aud`、古いJWKSキャッシュに起因するOIDC/OAuth障害を切り分けます。
- クロックスキュー、SPN欠落や重複、DNS正規化、暗号化方式不一致によるKerberos障害を解消します。
- TOTP、プッシュ通知、FIDO2/WebAuthnの依存パーティ制約にわたるMFA障害モードを区別します。
- 統制をバイパスせずに暗号検証を維持し、ログやチケット内の機密トークンを保護する安全なトラブルシューティング手順を適用します。
:::

## まとめ

- 認証トラブルシューティングは、時刻同期、DNSとTLS、暗号学的信頼情報、クレームとポリシールールの順で確認します。
- SAMLはEntity ID、ACS URL、署名証明書、属性マッピングの正確なメタデータ一致に依存します。
- OIDCは一致するディスカバリエンドポイント、リダイレクトURI、PKCEパラメータ、トークンクレーム、動的なJWKSローテーションに依存します。
- Kerberosには厳格な時刻同期、一意なSPN、互換性のある暗号化方式、信頼できるDNS解決が必要です。
- 統制を迂回せず、段階的な証明書ロールオーバー、オフライン検査ツール、保護された非常用手順を使ってトラブルシューティングを行います。
