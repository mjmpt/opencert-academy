---
id: ghs-l-4.4
exam: github-advanced-security
lang: ja
title: "CodeQL 運用のカスタマイズとスキャン失敗のトラブルシューティング"
summary: "CodeQL のメモリ・スレッド割り当てと依存関係キャッシュを調整し、空データベース、autobuild エラー、および SARIF アップロード失敗を体系的に診断します。"
---

:::brief モノレポ拡大に伴う夜間のビルド障害
あるロボティクス企業の C++ と Python のモノレポが 90 万行を超えた頃、夜間の CodeQL 実行が予測不能に失敗し始めました。月曜日にはビルドキャッシュ変更後に C++ ジョブが `No source code was seen during the build` で失敗し、火曜日には JavaScript ジョブがクエリ評価中にメモリ不足エラーを起こし、カスタムのサードパーティ SARIF ステップが `413 Payload Too Large` で失敗しました。こうした運用エラーを解決するには、コードスキャンを無効化するのではなく、的を絞ったワークフロー調整が必要です。
:::

## CodeQL のパフォーマンスとリソース割り当ての調整

大規模リポジトリは、データベース抽出と QL クエリ評価の両方で CPU、メモリ、ディスク I/O に負荷をかけます。リポジトリを分割したりクエリを減らしたりする前に、`github/codeql-action` で 3 つのワークフローレベルの最適化を適用します。

1. **メモリとスレッドの明示的な割り当て (`ram` と `threads`)**: デフォルトでは、`github/codeql-action/analyze` はホストメモリの控えめな割合を確保し、すべての論理コアを使用します。標準の 2 vCPU / 7 GB GitHub ホストランナーでは、大規模な TypeScript や C++ データベースが JVM ヒープを使い果たしたりスワップスラッシングを起こしたりすることがあります。より大きな GitHub ホストランナー (8 コア / 32 GB など) に切り替え、`ram` (MB 単位) と `threads` を明示的に調整することで、スレッド競合を抑えつつメモリ不足による強制終了を防げます。
2. **生成コード、ベンダーコード、テストディレクトリの除外 (`paths-ignore`)**: ワークフロートリガーだけでなく、CodeQL 設定ファイル (`.github/codeql/codeql-config.yml`) 内で `paths-ignore` を設定します。`vendor/**`、`dist/**`、`third_party/**`、および生成された protobuf 出力を除外すると、アプリケーションロジックを省くことなくデータベースサイズとクエリ実行時間を劇的に削減できます。
3. **CodeQL データベースではなくビルド依存関係をキャッシュする**: Maven、Gradle、npm、Cargo の依存関係には `actions/cache` (または `setup-java` / `setup-node` の組み込みキャッシュ) を使用し、`manual` または `autobuild` ステップがパッケージのダウンロードに数分かける代わりに数秒で復元できるようにします。古い CodeQL データベースを異なるコミット間で再利用してはなりません。部分的なデータベースではファイル横断のデータフロー変更を見落とすためです。

```yaml
- name: Initialize CodeQL
  uses: github/codeql-action/init@v3
  with:
    languages: c-cpp
    build-mode: manual
    ram: 24576
    threads: 4
    config-file: ./.github/codeql/codeql-config.yml

- name: Build without reusing stale object files
  run: |
    cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
    cmake --build build --clean-first

- name: Perform CodeQL Analysis
  uses: github/codeql-action/analyze@v3
  with:
    ram: 24576
    threads: 4
    upload-database: false
```

CMake ビルドの `--clean-first` フラグに注目してください。コンパイル済みの `.o` オブジェクトファイルの増分キャッシュがなぜ CodeQL を壊すのでしょうか。それは、CodeQL がビルドフェーズ中のコンパイラ呼び出しを計装してソース構文と型を取り込むためです。以前のワークフロー実行で作成されたキャッシュ済み `.o` 成果物がすでに存在するためにビルドツールが `.cpp` ファイルの再コンパイルをスキップすると、CodeQL はそれらのソースファイルを一切認識できなくなります。

:::warning キャッシュされたビルド出力は空の CodeQL データベースを引き起こす
CI 実行間でコンパイル済みオブジェクトディレクトリ (`build/`、`target/`、`.gradle/caches/build-cache`) をキャッシュすると、`make`、`gradle`、`cmake` がコンパイルを完全にスキップすることがあります。CodeQL ビルドウィンドウ中にコンパイルされたファイルがゼロになると、`analyze` は **`No source code was seen during the build`** で失敗します。依存関係ダウンロードのキャッシュは有効にしたまま、CodeQL ジョブでは必ずクリーンビルドを実行する (またはビルド出力キャッシュを無効化する) ようにしてください。
:::

## 一般的な障害モードと根本原因

CodeQL またはサードパーティスキャンジョブが失敗した場合は、正確なエラーシグネチャを根本原因と照合します。

| エラーの症状 | 考えられる根本原因 | 是正アクション |
|---|---|---|
| `No source code was seen during the build` | ビルドツールがコンパイルをスキップ (キャッシュされた `.o` ファイル)、誤った作業ディレクトリ、または未対応のコンパイララッパー | クリーンビルドを実行 (`--clean-first` / `mvn clean`)、`build-mode: manual` を確認、または対応言語で `build-mode: none` を検証 |
| `We were unable to automatically build your code` | `autobuild` がカスタムビルドスクリプト、プライベートレジストリ認証、または不足している OS ライブラリを推論できなかった | 必要な OS 依存関係をインストールし、`build-mode` を `manual` に切り替えて正確なビルドコマンドを呼び出す |
| メモリ不足 (`Java heap space` / exit 137) | コードベースまたはクエリスートがランナーの RAM を超過 | より大きなランナーへ移行し、`ram` を設定して `threads` を下げ、`paths-ignore` で `dist/` や `vendor/` を除外 |
| `SARIF file is too large` / HTTP 413 | 非圧縮アップロードまたは gzip 圧縮後 SARIF が 10 MB を超過 | アップロード前に SARIF を gzip 圧縮、モノレポスキャンをディレクトリと `category` ごとに分割、またはノイジーな非セキュリティルールをフィルタリング |
| `Resource not accessible by integration` (HTTP 403) | ジョブに `security-events: write` が不足している、または信頼できないフォークコンテキストで実行されている | 信頼できるブランチ/PR 実行のジョブ `permissions` に `security-events: write` を追加 |
| `analyze` でのデータベースアップロード失敗またはタイムアウト | ネットワークプロキシ、大きすぎるデータベースバンドル、または GHES のディスク制限 | データベース成果物の保存が不要なら `upload-database: false` を設定し、ランナーの送信 HTTPS アクセスを確認 |

## 診断ワークフローとトラブルシューティングラボ

ログだけでは即座に原因を特定できない場合は、`github/codeql-action/init@v3` に `debug: true` を渡す (またはリポジトリシークレット `ACTIONS_STEP_DEBUG` を `true` に設定する) ことで **CodeQL デバッグログ** を有効にし、一時的に `analyze@v3` に `upload: false` を設定して、生成された SARIF 成果物を `actions/upload-artifact` でローカル確認します。また、ダウンロードしたデータベースバンドル上で `codeql database print-baseline` コマンドを使用すれば、CodeQL が実際に抽出したファイルを確認することもできます。

以下の対話型トラブルシューティング決定木を進めて、ロボティクスモノレポにおける複合的な障害を診断しましょう。

```oca-lab
{
  "id": "ghs-l-4-4-troubleshoot-branch",
  "type": "branch",
  "title": "失敗する CodeQL および SARIF スキャンを診断する",
  "prompt": "ロボティクスモノレポで夜間に 2 つのジョブが失敗しました。セキュリティカバレッジを弱めることなく各根本原因を修正する診断アクションを選択してください。",
  "trademark": "GitHub ドキュメントに基づくブラウザシミュレーション。GitHub、CodeQL、および GitHub Advanced Security は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、承認も受けていません。",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "C++ CodeQL ジョブが analyze 中に次のエラーで失敗しました: 'Error: No source code was seen during the build.' YAML を見ると、cmake --build build の実行前に actions/cache が ./build ディレクトリを復元しています。正しい修正方法はどれですか。",
      "choices": [
        {
          "label": "CodeQL のトレース中にすべての C++ 翻訳単位がコンパイルされるよう、./build のオブジェクトキャッシュを削除する (または --clean-first を渡す)",
          "next": "step2",
          "verdict": "best",
          "outcome": "コンパイラトレースが復旧",
          "explain": "CodeQL は init と analyze の間のコンパイラ呼び出しを監視します。キャッシュされたオブジェクトファイルがあるとコンパイルがスキップされ、空のデータベースが生成されます。"
        },
        {
          "label": "./build キャッシュを有効にしたまま、C++ マトリックスジョブを build-mode: autobuild に切り替える",
          "verdict": "avoid",
          "outcome": "障害が継続",
          "explain": "既存のオブジェクトファイルがコンパイラの実行を妨げている場合、autobuild でも失敗するかファイルを見落とし、カスタム CMake フラグには依然として手動コマンドが必要です。"
        },
        {
          "label": "github/codeql-action/analyze@v3 に continue-on-error: true を追加する",
          "verdict": "avoid",
          "outcome": "サイレントな死角が発生",
          "explain": "analyze エラーを無視すると空のデータベースが隠蔽され、C++ コードベースがスキャンされないままになります。"
        }
      ]
    },
    "step2": {
      "prompt": "次に、サードパーティのコンテナスキャナーステップが REST API 経由で非圧縮の 38 MB SARIF ファイルをアップロードし、HTTP 413 (SARIF file is too large) を受け取りました。最初に何を変更すべきですか。",
      "choices": [
        {
          "label": "SARIF ペイロードを gzip 圧縮して base64 エンコードする (または github/codeql-action/upload-sarif@v3 を使用する) とともに、大きすぎるコンポーネントを個別の category で分割する",
          "verdict": "best",
          "outcome": "10 MB gzip 制限内でペイロードが受理",
          "explain": "GitHub は gzip 圧縮後の SARIF アップロードに対して 10 MB の制限を適用します。JSON を圧縮すると通常 38 MB は 4 MB 未満になり、category ごとに分割することで各 run を保存上限 5,000 件未満に抑えられます。"
        },
        {
          "label": "SARIF は非圧縮のままにして、ワークフロージョブの timeout-minutes を 120 に増やす",
          "verdict": "avoid",
          "outcome": "HTTP 413 が継続",
          "explain": "タイムアウト設定を変えても、gzip 圧縮後 10 MB のペイロード制限は変わりません。"
        },
        {
          "label": "重大度に関係なく、JSON 配列を先頭 100 件だけに機械的に切り捨てる",
          "verdict": "avoid",
          "outcome": "重大なアラートが欠落",
          "explain": "無作為な切り捨ては重大度の高い検出結果を破棄してしまいます。まず gzip 圧縮し、その上でコンポーネントまたは重大度ごとに適切に run を分割してください。"
        }
      ]
    }
  }
}
```

:::exam-lens データベース抽出エラーとクエリ評価エラーの見分け方
GH-500 では、**抽出の失敗** (`No source code was seen during the build`、`autobuild` の失敗、キャッシュされた `.o` ファイル、不足している SDK) と、**クエリ評価またはアップロードの失敗** (`OutOfMemoryError`、タイムアウト、gzip 圧縮後 10 MB 超による `413 Payload Too Large`、`security-events: write` 不足による `403`) を区別してください。抽出エラーは `init` と `analyze` の間 (クリーンビルド、`manual` モード、OS 依存関係) で修正し、評価およびアップロードエラーはランナーサイズ、`ram`/`threads`、`paths-ignore`、gzip 圧縮、およびジョブ `permissions` で修正します。
:::

## 繰り返し発生する CodeQL および SARIF 障害の診断チェックリスト

リポジトリがプルリクエスト間で断続的に失敗し始めた場合は、タイムアウト値を闇雲に引き上げるのではなく、ワークフローログを順を追って確認してください。

| ワークフローログの症状 | 考えられる根本原因 | 的を絞った是正策 |
|---|---|---|
| `No source code was seen during the build` | コンパイラがソースファイルをスキップした、またはビルドキャッシュが `.o` 成果物を復元した | CodeQL 実行中のオブジェクトキャッシュを無効化するか、`init` と `analyze` の間でクリーンビルドコマンドを実行する |
| `Error: CodeQL database creation timed out` | フィルタリングされていない生成ディレクトリ、ベンダーバンドル、またはランナー CPU のスペック不足 | `codeql-config.yml` に `paths-ignore` エントリを追加し、言語を並列マトリックスジョブに分割する |
| `analyze` 中の `java.lang.OutOfMemoryError` | 深いデータフロークエリの評価中にデフォルトの RAM 割り当てが枯渇 | より大きなランナーへ移行し、`github/codeql-action/init@v3` に明示的な `ram` と `threads` の値を渡す |
| アップロード時の HTTP `413` または `Too many results` | 非圧縮 SARIF ペイロードが gzip 圧縮後 10 MB 上限を超過、または検出結果が 5,000 件超 | `upload-sarif@v3` 経由でペイロードを gzip 圧縮し、スキャナーまたはモジュールごとに個別の `category` タグを割り当てる |
| HTTP `403 Resource not accessible by integration` | ワークフロートークンのスコープ不足または制限されたブランチルール | ジョブレベルで `security-events: write` (および `contents: read`) を付与し、プライベートリポジトリでは `actions: read` を確認する |

定期スキャンのたびに CodeQL CLI バージョン、ランナーメモリ、およびデータベースサイズを記録しておくと信頼できるベースラインとなり、コンパイラのアップグレード、クエリパックのバージョン更新、または新しいモノレポパッケージの追加直後にパフォーマンス劣化を即座に検知できます。

:::predict 確認前に予測してみましょう: リポジトリでは Java 用に `mvn test-compile` を使った `build-mode: manual` を使用しており、ワークフローは Maven コンパイル中ではなく **Perform CodeQL Analysis** ステップ (`analyze@v3`) 中に `Java heap space` で失敗しました。この障害に対処する設定はどれですか。
`init@v3` および `analyze@v3` における **`ram`** の調整 (さらにメモリ容量の大きいランナーへの移行、および生成ソースに対する `paths-ignore` の適用) です。Maven 自体はすでに成功しているため CodeQL データベースは作成されており、メモリ不足は `analyze@v3` 中の CodeQL クエリエバリュエーター内部で発生しています。
:::

ロボティクスモノレポに立ち返ると、`--clean-first` で古いオブジェクトファイルキャッシュを排除し、生成ファイル向けの `paths-ignore` ルールと明示的な `ram: 24576` を備えたランナーへ JavaScript/C++ をアップグレードし、`upload-sarif@v3` でサードパーティ検出結果を gzip 圧縮することで、カバレッジを犠牲にすることなく夜間の 3 つの障害すべてを解消できました。
