---
id: ccna-l-4.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.4]
lang: ja
title: "DNS レコードの診断: A、AAAA、CNAME、MX、NS、PTR"
summary: "各 DNS レコード種別の役割、名前解決の仕組み、変更後に名前解決が失敗する理由、Windows、macOS、Linux、IOS デバイスから名前解決をテストする方法を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain Names: Implementation and Specification (IETF)"
    checked: 2026-11-25
    expect: ["MX", "PTR", "CNAME"]
  - url: https://www.rfc-editor.org/rfc/rfc3596
    title: "RFC 3596, DNS Extensions to Support IP Version 6 (IETF)"
    checked: 2026-11-25
    expect: ["AAAA"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief ホスティング切替後の障害: 4 種類の DNS 停止が同時に発生
Web ショップは土曜日に新しいホスティング プロバイダーへ移行しました。月曜日、ヘルプデスクには 4 件のチケットが届いています。一部の顧客はまだ古いサイトに到達しています。IPv6 ネットワークの顧客は、ショップを全く表示できません。ショップ独自のメールボックスに送信される注文確認メールが届かなくなりました。ファイアウォール チームは、ログにはショップのサーバーの IP アドレスしか表示されず、名前が表示されないと報告しています。ネットワーク エンジニアは、各 DNS レコードを確認して障害を見つけ、変更すべき内容を書き出すよう求められています。
:::

## DNS record と名前解決の基本

### 名前解決の仕組み

クライアントは、設定された **リゾルバー** (多くの場合、ローカルの DNS サーバーまたは ISP のサーバー) に名前を問い合わせます。リゾルバーがキャッシュに答えを持っていない場合、ルート サーバーに問い合わせ、次にトップレベル ドメインのサーバーに問い合わせ、最後に **NS** レコードで見つかったゾーンの **権威** サーバーに問い合わせます。回答には **TTL** (Time to Live) が付いて返され、リゾルバーとクライアントがその回答をどれだけの時間キャッシュしてよいかを示します。キャッシュがあるため DNS は高速ですが、そのために変更が反映されるまでに時間がかかります。

### レコードの種類

| レコード | 対応付け | 例 |
|---|---|---|
| **A** | 名前から IPv4 アドレスへ | `shop.example. A 203.0.113.80` |
| **AAAA** | 名前から IPv6 アドレスへ | `shop.example. AAAA 2001:db8::80` |
| **CNAME** | 別の名前へのエイリアス (正式名) | `www.shop.example. CNAME shop.example.` |
| **MX** | ドメインのメール サーバー。優先度の値付き | `shop.example. MX 10 mail.shop.example.` |
| **NS** | ゾーンの権威ネーム サーバー | `shop.example. NS ns1.provider.example.` |
| **PTR** | IP アドレスから名前へ (逆引き) | `80.113.0.203.in-addr.arpa. PTR shop.example.` |

### 障害の原因になる規則

- **CNAME** は、ほかのレコードと同じ名前を持てません。そのため、ゾーンの頂点 (`shop.example`) は、NS レコードと SOA レコードが必要なので CNAME にできません。
- **MX** レコードは、IP アドレスを直接指すのではなく、必ず **名前** を指します。その名前には独自の A レコードまたは AAAA レコードが必要です。優先度の値が小さいほうが優先されます。
- **PTR** レコードは逆引きゾーンに置かれます。IPv4 では `in-addr.arpa` (オクテットの順序を逆にする)、IPv6 では `ip6.arpa` (ニブルの順序を逆にする) です。逆引きゾーンは通常、アドレス ブロックの所有者が管理します。たとえばホスティング プロバイダーです。
- **NS** レコードは、親ゾーン (レジストラーで設定) とゾーン自体の両方で一致していなければなりません。一致しないと、委任が壊れます。

### 症状と考えられる原因

| 症状 | 考えられる原因 |
|---|---|
| 一部のユーザーが古いサーバーに到達する | A レコードが古い、または TTL の期限切れまでキャッシュされた回答が残っている |
| IPv4 は動くが IPv6 ユーザーが失敗する | AAAA レコードがまだ古いアドレスを指している |
| メールが届かなくなる | MX がアドレスのない名前、または古いホストを指している |
| ログに IP しか表示されない | 新しいアドレスに PTR レコードがない |
| ドメイン全体が失敗する | レジストラーの NS 設定が誤っている、または委任が壊れている |

### ツール

| プラットフォーム | コマンド |
|---|---|
| Windows | `nslookup`、`Resolve-DnsName`、`ipconfig /displaydns`、`ipconfig /flushdns` |
| macOS と Linux | `dig`、`host`、`nslookup` |
| Cisco IOS | `ip domain lookup`、`ip name-server`、続けて `ping name` または `traceroute name` |

### 再帰的な回答と権威ある回答

キャッシュから回答するリゾルバーは、権威のない回答を返します。ゾーンの NS レコードに指定されたサーバーは、権威のある回答を返します。`nslookup` は、回答がキャッシュからのものである場合に「Non-authoritative answer」と表示します。`dig` は、回答が権威のあるものである場合に `aa` フラグを表示します。この 2 つを比較すると、レコードが発生源で誤っているのか、キャッシュ上で古いだけなのかを最も早く判断できます。

### 検索ドメイン

クライアントは、短い名前に検索ドメインを付け加えることがよくあります。そのため、`fileserver` は `fileserver.corp.example` になります。検索サフィックスが誤っていたり欠けていたりすると、完全な名前は動くのに短い名前だけが失敗します。Windows では `ipconfig /all` でサフィックスの一覧を確認できます。Linux では、リゾルバーの設定に記載されています。

## 各 OS と IOS XE で DNS を調べる

### 各レコードの確認



権威サーバーには新しい A レコードがありますが、公開リゾルバーは依然として古いアドレスを返しています。古いレコードの TTL は 86,400 秒 (1 日) でした。AAAA レコードは一度も更新されていません。MX は、すでに停止している旧ホストのメール サーバーを指したままです。新しいアドレスには PTR がありません。

### 修正内容

1. AAAA レコードを新しい IPv6 アドレスに更新する。
2. MX を `10 mail.shop.example.` に変更し、`mail.shop.example` の A レコードを作成する。
3. ホスティング プロバイダーに、203.0.113.80 と IPv6 アドレスの PTR レコードを作成してもらう。
4. 古い A レコードの TTL が切れるまで待つ。次の移行では、変更の前日に TTL を 300 秒まで下げる。

### IOS ルーターからのテスト



名前を解決しないはずのルーターでは、`no ip domain lookup` を設定すると、入力を誤ったコマンドをホスト名として扱い、DNS の応答を待つことを防げます。`ip host` は、デバイス自身に静的な名前エントリを作成します。

### クライアントのキャッシュの消去

修正後、ヘルプデスクの担当者は、まだ古いサイトに到達している Windows クライアントで `ipconfig /flushdns` を実行します。ほかの場所のリゾルバーは、キャッシュされた TTL が切れると更新されます。

:::predict authoritative zone に `portal.example.com A 203.0.113.20` を追加した直後、一部 client が旧 address を得て、別 client は `NXDOMAIN` を見る場合、何を比べますか？
client の recursive resolver、cache TTL、authoritative server の回答を分けて確認します。古い positive answer は TTL が切れるまで残り、negative answer も negative caching により一時的に残ることがあります。複数 resolver と client cache を別々に調べます。
:::

:::warning DNS のよくある誤解
- CNAME owner に他の data を併置しません。apex は通常 SOA/NS を持つため CNAME にできません。
- MX は mail host の名前を参照し、A/AAAA address を直接置きません。
- PTR query は reverse zone に対して行い、forward A/AAAA と一致するか確認します。
- `NXDOMAIN` と `SERVFAIL` は異なります。前者は名前不存在、後者は resolver/authority 処理失敗を示します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.4 DNS
- A、AAAA、CNAME、MX、NS、PTR の用途と制約を対応させます。
- recursive cache、TTL、authoritative answer と negative caching を区別します。
- OS と IOS XE の lookup tool で client/server 側の回答を検証します。
:::

## DNS query と診断の出力例

```text
$ dig shop.example A +short
198.51.100.40                     # Stale cached A record (old 86,400 s TTL still expiring)

$ dig @ns1.newhost.example shop.example A +short
203.0.113.80                      # Authoritative server already serves new IPv4 cleanly

$ dig shop.example AAAA +short
2001:db8:old::40                  # Forgotten AAAA record -> IPv6 shoppers hit dead old host

$ dig shop.example MX +short
10 mail.oldhost.example.          # Stale MX -> inbound store emails bounce

$ dig -x 203.0.113.80 +short
                                  # Empty -> hosting provider must add PTR in in-addr.arpa
```
