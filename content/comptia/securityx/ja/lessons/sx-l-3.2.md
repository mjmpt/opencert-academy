---
id: sx-l-3.2
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-3.2
lang: ja
title: 'エンタープライズのエンドポイントとサーバーの堅牢化: MAC、ベースライン、完全性'
summary: 強制アクセス制御、堅牢化された構成ベースライン、攻撃対象領域の縮小、ファイル完全性監視を用いてワークステーションとサーバーを強化します。
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/123/final
  title: NIST SP 800-123, Guide to General Server Security
  checked: 2026-12-22
  expect:
  - Guide to General Server Security
- url: https://www.cisecurity.org/cis-benchmarks
  title: Center for Internet Security, CIS Benchmarks
  checked: 2026-12-22
  expect:
  - CIS Benchmarks
- url: https://man7.org/linux/man-pages/man8/selinux.8.html
  title: Linux manual pages, selinux(8)
  checked: 2026-12-22
  expect:
  - SELinux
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
ある物流企業が規制監査に備え、40台の新しいLinuxアプリケーションサーバーを展開し、200台の現場用ノートPCを刷新しました。デプロイ後のスキャンにより、SSHパスワード認証が有効であること、未使用の印刷およびファイル共有デーモンが全インタフェースで待ち受けていること、インストーラースクリプトによってSELinuxがpermissiveモードへ切り替えられていること、ノートPC間でディスク暗号化が一貫していないことが判明しました。セキュリティエンジニアリングチームは、業務を停止させずに監査に合格し、不正な改ざんへ耐える再現可能なサーバーおよびエンドポイント堅牢化ベースラインを定義する必要があります。
:::

## 知っておくべきこと

### セキュア構成ベースラインと攻撃対象領域の縮小

NIST SP 800-123は、本番投入前にすべてのサーバーをOS層から保護することを推奨しています。ベンダーの堅牢化ガイド、DISA STIG、またはCIS Benchmarksに基づく文書化およびテスト可能なベースラインから始めます。ロール別にベースライン階層を分けます。公開Webサーバー、社内データベースホスト、現場用ノートPCは中核的な保護を共有しつつ、許可サービスとネットワーク公開範囲が異なります。

攻撃対象領域の縮小では、ホストが業務機能を果たすのに不要なものをすべて削除します。

- 不要なパッケージ、コンパイラ、レガシーネットワーククライアント、デモアプリケーションをアンインストールします。
- 未使用のデーモン、待ち受けポート、スケジュールタスク、周辺機器インタフェース（例えば固定サーバー上のBluetoothや未使用USBストレージ）を無効化します。
- SSH、WinRM、RDPなどの管理インタフェースを、鍵ベースまたは証明書ベース認証およびフィッシング耐性MFAを備えた専用管理ネットワークへ制限します。
- デフォルト拒否の受信ポリシーと制御された送信アクセスを持つホストベースファイアウォールを強制します。

ベースラインをコード（Ansible、Terraform、Group Policy Objects、MDMプロファイル）として管理し、新規構築へ同一構成を適用するとともに構成ドリフトを継続的に検知します。

### サーバー上のMandatory Access Control（MAC）

従来のDiscretionary Access Control（DAC）は、ファイル所有者が設定するUnix権限ビットやWindows ACLに依存します。ユーザーアカウントやrootで動作するサービスが侵害された場合、DACだけではそのユーザーが所有する無関係なファイルやrootがアクセス可能なファイルの読み取りをほとんど阻止できません。

Mandatory Access Control（MAC）は、ファイル所有権とは独立して、管理者が定義したシステム全体のポリシーをカーネル内で強制します。Linuxでは、2つの主要なLinux Security ModuleがMACを提供します。

- SELinux: プロセス、ファイル、ソケット、ポートにセキュリティコンテキストラベル（`user:role:type:level`）を付与します。targetedポリシーの下では、ネットワークデーモンが制限されたドメインで動作します。root所有のWebワーカーであっても、ポリシーが明示的に型遷移を許可しない限りSSH鍵やデータベースディレクトリへアクセスできません。
- AppArmor: 特定のバイナリを承認済みのファイル、ケイパビリティ、ネットワーク操作に制限するパスベースのプロファイルを適用します。パスベースルールはカスタムアプリ向けの作成が速いことが多い一方、リネームやシンボリックリンクには慎重なプロファイル管理が必要です。

アプリケーションの拒否ログを黙らせるためだけにSELinuxを `disabled` や恒久的な `permissive` モードへ置いてはいけません。監査ログで不足している正確な権限やファイルラベルを調べ、ラベルまたは限定的なbooleanを適切に調整し、強制モードを維持します。

### エンドポイント堅牢化とプラットフォーム完全性

企業のエンドポイントは、物理的紛失、信頼できないネットワーク、ユーザー操作のリスクに直面します。ファームウェア、OS、ローカルデータにわたってエンドポイント堅牢化を重ねます。

- 中央の管理プラットフォームに復旧キーをエスクローしたフルディスク暗号化（BitLocker、FileVault、またはLUKS）。
- Trusted Platform Module（TPM）に裏付けられたSecure Bootとメジャーブートにより、起動時のブートローダーとOSカーネルの完全性を確認する。
- 最小権限のローカルアカウント: 通常ユーザーをローカルAdministratorや広範な `sudo` グループから外し、まれな保守作業にはJust-In-Time（JIT）昇格を使う。
- OSサンドボックス、メモリ保護機能（ASLR、DEP/NX、制御フロー保護）、危険なレガシープラグインや未承認拡張機能を遮断する堅牢化されたブラウザポリシー。

### File Integrity Monitoring（FIM）と改ざん可視化

File Integrity Monitoringは、重要ファイル（例えば `/etc/passwd`、`/etc/ssh/sshd_config`、カーネルモジュール、ブートローダーファイル、WindowsのSystem32バイナリ）の暗号ハッシュ、権限、所有権、タイムスタンプを記録します。稼働中の状態を正常なベースラインと比較することで、不正な構成変更、想定外のバイナリ置換、改ざんされた起動スクリプトを浮き彫りにします。

実効的なFIMには変更ウィンドウとの連携が必要です。正規のパッチ適用が対応するチケット参照なしに何千ものハッシュ変更を発生させるとアラート嵐が起きます。承認済みのデプロイ識別子に紐づく変更のみを想定内として抑制し、ローカルのroot権限で証拠が消去されないようFIMアラートを直ちにホスト外の改ざん不可の集中ログへ転送します。

### エンドポイントおよびサーバー堅牢化の比較

| 統制 | 対処する主な課題 | 運用上の利点 | 保守上の考慮点 |
|---|---|---|---|
| コード化されたCIS / STIGベースライン | 不整合なデフォルト設定と不要な開放ポート | 再現可能な構築と自動ドリフト検知 | ベンダーアプリ向けの例外管理が必要 |
| SELinux（ラベルベースMAC） | 欠陥後の過剰なプロセス権限 | DACに依存しないカーネル強制の閉じ込め | ファイルラベルとカスタムbooleanの保守が必要 |
| AppArmor（パスベースMAC） | 未制限のアプリケーションバイナリ | バイナリパスごとの読みやすいプロファイル | プロファイル精度が正規ファイルパスに依存する |
| フルディスク暗号化 + TPM | 物理盗難やオフラインディスク改ざん | 保存データとブートチェーンの完全性を保護 | 信頼できるキーエスクローと復旧訓練が必要 |
| File Integrity Monitoring | 不正なファイルや構成の変更 | 重要システムパスの改ざんを検知 | 計画済みパッチウィンドウとのアラート相関が必要 |

## 実務での進め方

物流チームは宣言的構成を使ってLinuxアプリケーションサーバーを堅牢化します。まずSELinux強制状態を確認し、カスタムのSSHデーモンドロップイン構成ファイル（`/etc/ssh/sshd_config.d/10-hardening.conf`）を検査します。

```ini
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
AllowGroups ops-ssh
X11Forwarding no
AllowTcpForwarding no
MaxAuthTries 3
ClientAliveInterval 300
ClientAliveCountMax 2
```

次に、変更ウィンドウ中にSELinuxをenforcingモードへ戻し、カスタムアプリケーションディレクトリへ永続的なファイルコンテキストラベルを適用して、`sshd` 構文とアクティブな待ち受けポートを確認します。

```sh
# Validate SSH configuration before reloading
sudo sshd -t && sudo systemctl reload sshd

# Verify SELinux mode and restore proper contexts on web content
getenforce
sudo semanage fcontext -a -t httpd_sys_content_t "/srv/logistics(/.*)?"
sudo restorecon -Rv /srv/logistics

# Confirm only required TCP/UDP sockets are listening
ss -tulnp

# Initialize an AIDE file integrity baseline after approved hardening
sudo aide --init
sudo cp /var/lib/aide/aide.db.new.gz /var/lib/aide/aide.db.gz
```

アプリケーションが非標準の待ち受けポート（例えばTCP 8443）を必要とする場合は、SELinuxを無効化するのではなく `semanage port` でそのポートを登録します。最後に、更新したAIDEデータベースのダイジェストをホスト外の改ざん不可ログシステムへ保管し、変更管理カレンダーに連携した日次の自動完全性チェックをスケジュールします。

:::predict サーバーのベースラインでシステムバイナリの変更が報告されました。同時刻の承認済み保守チケットには、ベンダー署名付き更新が記録されています。サービスは正常です。管理者は直ちに旧ファイルへ戻すべきですか？
まず、インストール済みパッケージのバージョン、ベンダー署名、変更記録、その更新で想定されるファイルハッシュを検証します。正規のパッチで変更を説明できる一方、未承認の変更の可能性も残ります。アラートの証拠を保持し、完全性検査に失敗した場合、または変更が未承認の場合にのみ復元します。
:::

```oca-lab
{
  "id": "sx32-integrity-baseline",
  "type": "branch",
  "title": "ファイル整合性アラートに対処する",
  "prompt": "管理上の証拠を使って、承認済みパッケージ更新と原因不明の整合性変更を区別します。",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "メンテナンス時間中にFIMがサービスバイナリの変更を報告しました。チケットにはベンダー更新とありますが、インストール済みファイルの署名は未確認です。最初に何をしますか？",
      "choices": [
        {
          "label": "アラートの詳細を保存せず、直ちに以前のバイナリへ戻す。",
          "verdict": "avoid",
          "outcome": "制御上のギャップが残る",
          "explain": "承認済みの更新を取り消す可能性があり、有用な証拠も失われます。"
        },
        {
          "label": "アラートを保存し、パッケージのバージョンと署名を検証して、ファイルを承認済み更新の記録と比較する。",
          "verdict": "best",
          "outcome": "証拠に基づく管理された判断",
          "explain": "整合性、来歴、変更の証拠を関連付けることで、予定された保守と原因不明の変更を区別できます。",
          "next": "release"
        }
      ]
    },
    "release": {
      "prompt": "署名とバージョンは承認済みパッケージと一致しますが、ベースラインには古いバージョンが記録されています。適切な完了処理は何ですか？",
      "choices": [
        {
          "label": "アラートの再発を防ぐため、サーバーのファイル整合性監視を無効にする。",
          "verdict": "avoid",
          "outcome": "制御上のギャップが残る",
          "explain": "監視を無効にすると可視性が失われ、古いベースラインも修正されません。"
        },
        {
          "label": "パッケージの証拠と所有者のレビューを記録した後、承認済みベースラインを更新する。",
          "verdict": "best",
          "outcome": "証拠に基づく管理された判断",
          "explain": "ベースラインには検証済みの承認状態を反映し、監査可能な理由を記録します。"
        }
      ]
    }
  },
  "trademark": "防御的な管理業務を題材にした演習です。CompTIAおよびSecurityXはCompTIA, Inc.の商標です。OpenCert AcademyはCompTIAと提携または推薦関係にありません。"
}
```

:::warning よくある誤り
- アプリケーションが拒否されたときにSELinuxを `disabled` に設定したり恒久的な `permissive` のままにしたりすること。監査ログで拒否コンテキストを診断し、最も狭いポリシーまたはラベル修正を作成します。
- ステージング試験なしに本番へ堅牢化ベンチマークを一括適用すること。厳格な暗号、監査ルール、アカウントロックアウトしきい値が重要アプリケーションを停止させる場合があります。
- ユーザーがログイン中の状態でもディスク暗号化だけで完全に保護されると思うこと。フルディスク暗号化はオフラインのディスク盗難を防ぎ、MAC、最小権限、ランタイム統制が稼働中セッションを保護します。
- 通常のワークステーションユーザーをローカル管理者やパスワードなし `sudo` グループに残すこと。広いローカル権限はベースラインを損ない、セキュリティエージェントの無効化や構成ドリフトを加速させます。
- FIMベースラインを監視対象ホスト上だけに保管すること。root権限を持つ管理者や侵害サービスが、システムファイルとローカルの参照データベースの双方を改ざんできます。
- 構築時に一度だけ堅牢化し、継続的ドリフト検知を行わないこと。手動の緊急編集が監査までの間にベースライン準拠を静かに侵食します。
:::

:::exam-lens 試験のポイント
- サーバーとエンドポイントのロールに合わせた攻撃対象領域の縮小と構成ベースライン（CIS Benchmarks、STIG、NIST SP 800-123）を適用します。
- DACとMACを区別し、SELinux（ラベルベース）およびAppArmor（パスベース）の閉じ込めを選択またはトラブルシューティングします。
- エンドポイント上でディスク暗号化、Secure Boot、TPMアテステーション、最小権限ローカルアカウント、OSメモリ保護を組み合わせます。
- ベースラインをホスト外で保護し、承認済み変更ウィンドウとアラートを相関付けるFile Integrity Monitoringワークフローを設計します。
- 自動ドリフト監視と文書化された期限付き例外を用いて、堅牢化をコードとして運用します。
:::

## まとめ

- セキュアベースラインは露出サービスを減らし、強い認証を強制し、環境全体のホスト構成を標準化します。
- Mandatory Access Controlは、従来のファイル権限やrootアカウントでは不十分な場合でもカーネル内でプロセスを閉じ込めます。
- エンドポイント保護は、ディスク暗号化、Secure Boot、TPMに裏付けられた完全性、最小権限、メモリ防御を重ねます。
- File Integrity Monitoringは、参照ベースラインをホスト外に安全保管し変更管理と連携させたときに不正変更を検知します。
- 緊急編集が監査対応状態を静かに崩さないよう、ベースラインをコードで管理し継続的に監視します。
