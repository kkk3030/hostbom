# HostBOM

HostBOM is a local-first host inventory and SBOM generation project. Its goal is to collect the configuration of a computer and export a portable, machine-readable inventory.

> **Status:** Initial development. Partial macOS inventory and CycloneDX 1.6 JSON export.

## Goals

- Collect operating system, hardware, installed applications, and package metadata.
- Normalize information across macOS, Windows, and Linux.
- Export a local JSON inventory and a CycloneDX BOM.
- Report collection coverage, missing permissions, and unsupported components rather than implying a complete inventory.
- Run on demand without a server, persistent agent, or external network calls.

## Non-goals

- CVE matching, vulnerability databases, and vulnerability lifecycle management.
- Endpoint monitoring, malware detection, remote management, or automatic remediation.
- Collecting secrets, credentials, browsing history, or document contents.
- Claiming exhaustive coverage of every installed component.

An external scanner can consume the exported BOM when vulnerability assessment is needed.

## Initial development

macOS is the first target. Windows and Linux are planned after the collection model and output format stabilize.

```sh
go run ./cmd/hostbom help
go run ./cmd/hostbom scan
```

On macOS, scan reports the OS version and build, hardware model (`hardware.model`) and physical memory in bytes (`hardware.memory_bytes`). Missing fields are omitted. Hardware coverage is `collected` for both fields, `partial` for one, and `unavailable` for neither. Other platforms report `not_implemented` for hardware.

On macOS, `scan` looks for .app directories under `/Applications` and `/System/Applications`, skipping symlinks and embedded apps. It reads Info.plist with plutil and reports name, version and bundle_id without installation paths. A missing version or identifier, traversal error or timeout makes coverage partial. If neither root can be scanned, coverage is unavailable. Empty lists are omitted.

Do not commit real host inventory exports: they may contain identifying or security-relevant metadata.

## Documentation

- [Architecture and scope](docs/architecture.md)
- [Contribution guidance](CONTRIBUTING.md)

## 日本語概要

PC全体の構成情報を収集し、標準化して出力するローカル完結型ツールを目指します。最初はmacOSから開発し、Windows・Linuxへ段階的に拡張します。脆弱性管理機能は対象外です。

## License

Not yet selected. The repository is public, but an open-source license will be chosen before an official release.

## MacBookでの動作確認

macOS 12以降で、展開したフォルダからターミナルで `./hostbom check` を実行します。Goや管理者権限は不要です。開発用ビルドはAppleの公証を受けていません。起動が制限される場合は、同梱のsourceでGo 1.22以降を使い、次の手順で確認できます。

```sh
cd source
go test ./...
go run ./cmd/hostbom check
```

PASS（終了コード0）はOSバージョン・ビルド、機種、メモリ容量と、少なくとも1件のアプリ名・バージョン・識別子を取得できたことを示します。FAIL（1）は必要な情報が不足、SKIP（2）はmacOS以外です。partialは一部取得、unavailableは取得不可です。全件取得は保証しません。

Homebrewは任意です。/opt/homebrew と /usr/local の Cellar と Caskroom のディレクトリ名から種類・名前・バージョンを推定します。残存ディレクトリを含むことがあり、独自のインストール先は対象外です。brew は実行しません。

詳細は `./hostbom scan` で表示できます。アプリ一覧などを含むため、共有する場合は check の結果だけにしてください。

## 0.2 の拡張項目

`./hostbom check` は全収集処理を実行し、状態・件数・理由だけを表示します。PASS は基本項目だけの判定です。拡張処理には最大120秒のコンテキスト期限を設定しています。ファイル操作等で超える場合があります。

```sh
umask 077
./hostbom scan > inventory.json
./hostbom cyclonedx > bom.cdx.json
```

各コマンドは別々に収集します。scan の details は次の情報を含みます。DNSやソフトウェア名などを含むため、出力ファイルは非公開で保管してください。

- system_profiler の CPU・GPU・ストレージ・NVMe・USB・ファームウェアの選択項目とインストール履歴。pkgutil のレシートIDは現在のインストールを保証しません。
- システムと標準アプリの Framework・dylib、主要フォルダのアプリ実行ファイルから読み取った Mach-O の直接参照名。imports の value は参照元です。静的リンク、実行時ロード、共有キャッシュ内部、推移的な依存の解決は対象外です。
- Python、npm、Java、Ruby、Go、Rust の標準配置の一部。キャッシュ・ファイル名からの推定を含み、プロジェクト内や任意の仮想環境は探索しません。
- ロード済み拡張、launchctl の現在のドメイン、LaunchAgents・LaunchDaemons のファイル名。ログイン項目全体は含みません。
- インターフェース名・MTU・フラグ、DNSサーバー、SIP、FileVault、ファイアウォール、Gatekeeperの状態。
- Chrome・Edge・Brave・Firefox・Safariの拡張候補。有効状態は判定しません。
- Dockerのローカルソケットでイメージとコンテナの一覧を読みます。イメージIDの短縮値とコンテナの状態だけを残します。VMware Fusion・Parallels・VirtualBox・UTMは標準フォルダ内の形式別検出のみです。内部にはアクセスしません。

collected は指定した取得処理の成功を示します。selected_paths_only は限定した場所だけの調査、no_visible_matches は未検出です。権限不足で見えない場合もあります。command_failed はコマンド失敗、timeout は時間切れ、no_matching_output は解析できる行がないことを示します。

CycloneDX 1.6 JSON は OS、アプリ、Homebrew、Python・npm・Ruby、Framework・dylib の抜粋です。ファイル名から推定した候補を含みます。未解決の依存関係、設定、機器、インストール履歴は含みません。脆弱性の判定は行いません。

## 0.3 開発環境と内蔵コンポーネント

macOS で展開したフォルダから実行します。通常は標準配置だけを調べます。特定の開発プロジェクトを追加するときだけ、末尾に `--project` とそのディレクトリを指定します。自分が管理する信頼できるプロジェクトに限定してください。

```sh
./hostbom version
./hostbom check
umask 077
./hostbom scan > inventory.json
./hostbom cyclonedx > bom.cdx.json
./hostbom check --project "$HOME/Projects/demo"
```

- bundled_java は JDK/JRE の release と JAR の Maven メタデータを読み、なければファイル名から推定します。java_cache は Maven・Gradle のキャッシュです。
- go_build は Mach-O 内の Go ビルド情報、rust_build は cargo-auditable 形式の圧縮メタデータを読みます。通常の Rust バイナリでは依存情報が残らない場合があります。
- browser_extensions は Chrome、Chrome Beta、Chromium、Edge、Brave、Vivaldi、Arc、Firefox の選択したプロファイル内の ID とバージョンを記録します。設定上の有効状態が不明なら unknown です。番号はスキャン内の区別用です。Safari は safari_extensions に分離し、有効状態は判定しません。閲覧履歴・Cookie は対象外です。
- node_runtime は Electron、Node、package.json、app.asar 内のパッケージを対象にします。venv は Python の仮想環境の印と dist-info、dotnet は .deps.json と Mono などのファイル、php は実行ファイル等、composer_installed は Composer installed.json、bundled_libraries はライブラリのファイル名等です。
- Cargo.lock と composer.lock は cargo_lock、composer_lock に記録します。これらと java_cache は CycloneDX に含めません。SBOM は候補を含む一覧で、依存関係の完全なグラフは生成しません。
- 追加探索には60秒、ルートごとに30万エントリの上限があります。リンクは再帰探索しません。拡張項目は not_detected（対象範囲で未検出）、permission_denied、parse_error、unsupported（制限超過を含む）、timeout を区別します。一部取得時は partial と理由を表示します。探索全体のエラーは複数の関連カテゴリに表示される場合があります。
- check の PASS は従来どおり基本項目のみです。scan と cyclonedx は非公開のモジュール名や拡張IDを含む可能性があるので、結果の共有には check を使ってください。
