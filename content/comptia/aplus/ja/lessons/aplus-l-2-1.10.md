---
id: aplus-l-2-1.10
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.10]
lang: ja
title: "サポート技術者のための macOS 機能とツール"
summary: "macOS でのアプリのインストールと削除、設定管理、Time Machine でのバックアップ、FileVault での暗号化、Spotlight・Finder・ターミナル・ディスクユーティリティ・キーチェーン・Mission Control・iCloud の使い方、および一般的なサポート作業を解説します。"
origin: ai-draft
sources:
  - url: https://support.apple.com/guide/mac-help/back-up-your-mac-with-time-machine-mh35860/mac
    title: "Back up your Mac with Time Machine (Apple Support)"
    checked: 2026-11-24
    expect: ["time machine"]
  - url: https://support.apple.com/guide/mac-help/protect-data-on-your-mac-with-filevault-mh11785/mac
    title: "Protect data on your Mac with FileVault (Apple Support)"
    checked: 2026-11-24
    expect: ["filevault"]
  - url: https://support.apple.com/guide/terminal/welcome/mac
    title: "Terminal User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["terminal"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief シナリオ
Windows のみを運用していた建築設計事務所が、MacBook を使用するデザイナーを 2 名採用しました。Windows に慣れたヘルプデスクのもとへ、バックアップの設定、ディスク暗号化の有効化、デザインアプリのインストール、見当たらないファイルの検索、Wi-Fi パスワードを何度も尋ねてくる Mac の修復といった最初の macOS チケットが届きました。Windows のほとんどの概念には macOS 側に対応する機能があり、重要なのは Apple がそれをどこに配置しているかを知ることです。
:::

## 押さえておくべきこと

### macOS の基本操作

- **Finder**: Windows のエクスプローラーに相当するファイルマネージャーです。サイドバーには「よく使う項目」、iCloud Drive、場所、ネットワーク共有が表示されます。
- **Dock**: 画面下部にあり、アプリランチャーと起動中アプリの表示を兼ねます。
- **メニューバー**: 画面上部にあり、アクティブなアプリのメニューとステータスアイコン（Wi-Fi、バッテリー、コントロールセンター）が表示されます。
- **Spotlight**（Command + Space）: アプリ、ファイル、設定などを横断検索します。
- **Mission Control**: 開いているすべてのウィンドウと **Spaces**（複数の仮想デスクトップ）を一覧表示します。
- **システム設定**（旧称: システム環境設定）: Windows の「設定」と「コントロールパネル」に相当します。
- **ジェスチャー**: トラックパッド上の複数本指スワイプで Spaces の切り替えや Mission Control の表示などが行えます。

### アプリケーションのインストールと削除

- **App Store**: 管理された入手元であり、アプリは自動更新されます。
- **DMG**（ディスクイメージ）ファイル: 開いてから、アプリを **Applications（アプリケーション）** フォルダへドラッグします。
- **PKG** ファイル: セットアップウィザードを実行するインストーラパッケージであり、ドライバやバックグラウンドサービスを導入するアプリでよく使われます。
- **アンインストール**: アプリケーションフォルダからアプリをゴミ箱へドラッグするか、ベンダーが提供している場合は専用アンインストーラ（ドライバや常駐サービスを含むアプリ向け）を使用します。
- **Gatekeeper** はダウンロードされたアプリが Apple によって署名および公証されているか検証し、未署名のアプリはデフォルトでブロックします。

### バックアップと暗号化

- **Time Machine** は Mac 全体を外付けドライブまたは対応ネットワークストレージへバックアップし、ディスク容量が一杯になるまで過去 24 時間分は 1 時間ごと、過去 1 か月分は毎日、それ以前の月は毎週のバックアップを保持します。単一ファイルの復元も Mac 全体の復元も可能です。
- **FileVault** は起動ディスクを暗号化します。復旧キーは安全に保管してください。組織では MDM で復旧キーをエスクロー（預託保管）します。

### ディスクとシステムツール

- **ディスクユーティリティ（Disk Utility）**: ディスクの検証・修復（First Aid）、消去、フォーマット（APFS、Mac OS 拡張、exFAT）、パーティション分割を行います。
- **アクティビティモニタ（Activity Monitor）**: タスクマネージャーに相当し、プロセスごとの CPU、メモリ、エネルギー、ディスク、ネットワークを確認でき、強制終了も行えます。
- **コンソール（Console）**: システムログを確認します。
- **ターミナル（Terminal）**: コマンドライン（デフォルトは zsh シェル）です。`ls`、`cd`、`ps`、`top` など多くの Linux 互換コマンドが使えます。
- **強制終了**（Command + Option + Esc）: 応答しないアプリを閉じます。
- **Boot Camp**: 古い Intel Mac で Windows をネイティブ実行するための機能です。Apple シリコン搭載 Mac では代わりに仮想化を使用します。

### アカウント、パスワード、iCloud

- **キーチェーンアクセス（Keychain Access）**はパスワード、証明書、鍵を保存します。Wi-Fi パスワードの入力が何度も求められる症状は、キーチェーン内の古い Wi-Fi エントリを削除して再接続すると解決することが多くあります。
- **iCloud** はファイル（iCloud Drive）、写真、パスワード、設定を同期し、紛失時の「探す（Find My）」も提供します。
- **Apple Account**（旧称: Apple ID）は iCloud や App Store へのサインインに使用します。会社支給の Mac は MDM に登録し、個人の Apple Account に頼らずに管理できるようにすべきです。

### 押さえておくべきシステム設定項目

| 作業内容 | システム設定内の場所 |
|---|---|
| ディスプレイと配置 | ディスプレイ |
| ネットワークと Wi-Fi | ネットワーク、Wi-Fi |
| プリンタ | プリンタとスキャナ |
| プライバシーとアプリの権限 | プライバシーとセキュリティ |
| ユーザーとグループ | ユーザーとグループ |
| アップデート | 一般 > ソフトウェアアップデート |
| アクセシビリティ | アクセシビリティ |
| Time Machine | 一般 > Time Machine |

### Windows から macOS へ移行するユーザーへの案内

プラットフォームを乗り換えるユーザーからは同じ質問が寄せられます。Command キーが Windows の Ctrl キーに相当する操作の大半を担います（Command + C、V、Z、S）。右クリックはトラックパッドの 2 本指クリックまたは Control + クリックです。スクリーンショットは Command + Shift + 3、4、または 5 を使います。ウィンドウ左上の緑ボタンでフルスクリーンになり、ウィンドウメニューにはタイル配置オプションもあります。ネットワークドライブは Finder の**サーバへ接続**からマウントし、サインイン時に自動再接続するよう**ログイン項目**へ追加できます。プリンタは通常、ベンダー製ドライバなしで AirPrint により動作します。初日にこれらをまとめた 1 ページの早見表を渡しておくと、多くの問い合わせを防げます。

### アップデートとサポート状況

Apple は各 macOS バージョンに対して一定期間セキュリティアップデートを提供しており、通常は最新バージョンとその 2 つ前までが対象です。古い Mac はやがて最新の macOS をインストールできなくなります。資産一覧で macOS のバージョンとモデル年式を追跡し、セキュリティアップデートを受けられなくなる Mac の買い替えを計画してください。

## 実際の仕組み

デザイナー用 MacBook の初期セットアップ手順は次のとおりです。

```text
1. Enroll in the company MDM (automated enrollment or profile install)
2. System Settings > General > Software Update: install updates
3. Privacy & Security > FileVault: turn on; recovery key escrowed to MDM
4. Install design apps from the vendor PKG pushed by MDM; check Gatekeeper accepts them
5. Connect the external SSD; Time Machine: Add Backup Disk, encrypt backups
6. Add printers in Printers & Scanners; map the file server: Finder > Go > Connect to Server
   smb://fs01.firm.local/projects
7. Test Spotlight: Command + Space, type a project name
```

繰り返される Wi-Fi パスワード要求の修復手順は次のとおりです。

```text
- Keychain Access > search the SSID > delete the old entry
- System Settings > Wi-Fi > forget the network > rejoin with the current password
```

ターミナルでディスク空き容量と実行中プロセスを確認します。

```text
$ df -h
$ top -o cpu
```

### Mac の一般的なサポート報告を切り分ける

一度に複数の設定を変えず、症状に応じて次の確認項目を選びます。Mac が Wi-Fi パスワードを繰り返し要求する場合、ユーザーが正しいネットワークに接続し、現在の資格情報を使っているか確認します。Keychain Access から古い Wi-Fi パスワードを削除し、Wi-Fi 設定でそのネットワークを削除してから、現在のパスワードで再接続します。再び要求される場合は、さらに資格情報を消す前に、管理対象 Wi-Fi プロファイルやアクセスポイントが異なる設定を配布していないか確認します。ネットワーク名と結果を記録し、パスワードはチケットに書かないでください。

ユーザーがファイルを見つけられない場合、Spotlight の故障と決めつける前に Finder の場所とサインイン中のアカウントを確認します。ファイルがローカル、ネットワーク共有、iCloud Drive のどこにあるはずかを特定します。ネットワーク接続と同期状態を確認してから、想定される場所を検索します。同期とバックアップの目的は異なります。iCloud は複数端末でファイルを利用可能にしますが、Time Machine は別の復元手段です。Mac を消去または再割り当てする前に、バックアップ先が接続され、最近のバックアップが完了していることを確認します。

アプリケーションが開かない場合、App Store、ベンダーの DMG、または PKG インストーラのどれから入手したかを記録します。配布元と想定される署名または公証の状態を確認します。ドライバーやバックグラウンドサービスを入れるアプリには、ベンダー提供のアンインストーラを使います。修復または削除の前に、ユーザーデータがローカル保存されるか、どこで保護されるかを確認してください。会社の Mac では、ユーザー退職後ではなく、引き継ぎの一環として MDM 登録と FileVault 復旧キーのエスクローを確認します。

### Mac のリカバリ

**macOS 復旧（macOS Recovery）**（Apple シリコンでは電源ボタン長押し、Intel では Command + R）では、ディスクユーティリティ、Time Machine からの復元、macOS の再インストール、ターミナルを利用できます。Mac が正常に起動しない場合や、再割り当ての前に初期化する必要がある場合に使用します。社用 Mac では、MDM からリモートでロックや消去を行うことも可能です。

:::warning よくある落とし穴
- **FileVault 復旧キーをユーザーの手元だけに置くこと。** MDM にエスクロー保管してください。
- **バックグラウンドサービスやドライバを導入したアプリをゴミ箱へドラッグして削除すること。** ベンダーのアンインストーラを使用してください。
- **出所不明のアプリに対して Gatekeeper を迂回すること。**
- **iCloud をバックアップとして頼ること。** 同期はバックアップではないため、Time Machine または管理されたバックアップを使用してください。
- **MDM なしで会社端末に個人の Apple Account を使わせること。** 再割り当てが困難になります。
:::

:::predict デザイナーの Mac は再起動のたびに Wi-Fi パスワードを要求します。ネットワーク名は正しく、Keychain Access にはその SSID の古いパスワードが保存されています。最初に macOS を再インストールすべきでしょうか。
いいえ。古い Wi-Fi 資格情報を削除し、Wi-Fi 設定からネットワークを削除して、現在のパスワードで再接続します。再び要求される場合は、大きな変更をする前に管理対象ネットワーク設定とアクセスポイントを確認します。再起動後に Mac が再接続できることを確かめ、パスワードを漏らさず結果を記録してください。
:::

:::exam-lens 試験のポイント
- App Store、DMG、PKG ファイルを使ったアプリのインストールと削除方法を理解する。
- バックアップには Time Machine、暗号化には FileVault を使用する。
- Finder、Spotlight、Mission Control、Dock、ターミナル、ディスクユーティリティ、アクティビティモニタ、キーチェーン、強制終了の用途を把握する。
- ディスプレイ、ネットワーク、プリンタ、プライバシー、ユーザー、アップデートのためのシステム設定を構成する。
:::

## まとめ

- システム設定が macOS の管理中心です。
- アプリは App Store、DMG、または PKG から導入し、Gatekeeper が署名を検証します。
- Time Machine がバックアップ、FileVault が暗号化を担い、MDM が復旧キーを保管します。
- 繰り返されるパスワード要求の多くはキーチェーンの整理で解決します。
- macOS 復旧は修復、復元、再インストールに使用します。
