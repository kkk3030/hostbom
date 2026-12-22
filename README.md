# HostBOM

**日本語** · [English](README.en.md)

[開発方針・検討事項と品質基準](docs/considerations.md)

HostBOM は、Mac に入っているアプリやライブラリ、OS、ハードウェア、セキュリティ設定を調べるコマンドラインツールです。構成全体を JSON に、ソフトウェアの一覧を **CycloneDX 1.6 JSON** に出力できます。

スキャンは手動で実行し、結果は端末内で処理します。常駐、自動送信、CVE 照合、修正は行いません。**バージョンが不明な項目は、脆弱性の有無も未判定です。**

## Mac で始める

macOS 12 以降の Apple Silicon・Intel Mac を対象に開発中です。Windows・Linux では収集範囲が限られます。

### 実行ファイル入りの v0.4 開発版 ZIP をお持ちの方

1. ZIP 全体を展開し、`Start.command` と `bin` フォルダを同じ場所に置きます。
2. `Start.command` をダブルクリックします。Go や管理者権限は不要です。
3. 数分待つと Finder が開き、集計ファイル `versions.txt` が選択されます。詳細な `inventory.json` も同じフォルダにあります。実行ごとにホーム直下に新しい `HostBOM-…` フォルダを作ります。

開発版は Apple 未公証です。起動が制限された場合は、下の手順でソースからビルドできます。GitHub の **Code → Download ZIP** はソースコードの配布です。

### GitHub から使う方

Git と Go 1.22 以降があれば、ターミナルで次のコマンドを実行します。初回ビルド時に依存モジュールのダウンロードが必要な場合があります。

```sh
git clone https://github.com/kkk3030/hostbom.git
cd hostbom
go build -o hostbom ./cmd/hostbom
./hostbom version
./hostbom check
```

ソース ZIP の場合は、展開した `go.mod` のあるフォルダで `go build` 以降を実行します。利用できるコマンドは `./hostbom help` で確認できます。**v0.3 では `scan-report` は使えません。** バージョン集計は v0.4 開発版で追加しました。

`check` は実際に収集を行い、結果の概要を表示します。`PASS` は OS の版とビルド、機種、メモリ容量、少なくとも 1 件のアプリ名・版・識別子が取得できたことを示します。全項目の取得や安全性を保証しません。

## 目的別の使い方

| 目的 | コマンド |
| --- | --- |
| 取得状況を確認 | `./hostbom check` |
| 詳細な構成情報を表示 | `./hostbom scan` |
| ソフトウェア部品表（SBOM）を表示 | `./hostbom cyclonedx` |
| 信頼できる開発プロジェクトも調査 | `./hostbom check --project "$HOME/Projects/demo"` |

`--project` は `check`、`scan`、`cyclonedx` で使えます。例のパスを実在するプロジェクトに置き換えてください。

### 結果を保存する

リポジトリの外に非公開の保存先を作ります。各コマンドは個別にスキャンします。

```sh
umask 077
out=$(mktemp -d "$HOME/HostBOM-XXXXXX")
./hostbom scan > "$out/inventory.json"
./hostbom cyclonedx > "$out/bom.cdx.json"
echo "$out"
```

v0.4 で詳細と集計を同じスキャンから保存するには、上の `scan` 行を次の行に置き換えます。`scan-report` は標準出力に JSON、標準エラー出力に日本語の集計を書きます。

```sh
./hostbom scan-report > "$out/inventory.json" 2> "$out/versions.txt"
```

## 何を収集するか

| 分類 | 主な対象と制約 |
| --- | --- |
| OS・ハードウェア | macOS の版とビルド、機種、CPU、GPU、メモリ、ストレージ、NVMe、USB、ファームウェアの一部 |
| アプリ・パッケージ | 標準のアプリフォルダ、Homebrew の Cellar と Caskroom、pkg レシート、インストール履歴。履歴には削除済みの項目も含まれます |
| ライブラリ | Framework、dylib、アプリ内蔵ライブラリ、Mach-O の直接参照。静的リンクや実行時ロードは完全に復元できません |
| 開発環境 | Python 仮想環境、npm、Electron、Java、Go、Rust、Ruby、.NET、Mono、PHP、Composer。キャッシュやロックファイルは利用中の証明にはなりません |
| ブラウザ・仮想環境 | Chromium 系、Firefox、Safari の拡張候補、ローカル Docker ソケットから取得する一覧、仮想マシンのファイル形式。ゲスト OS 内部は調べません |
| システム設定 | サービス、自動起動設定、カーネル・システム拡張、ネットワーク、DNS、SIP、FileVault、ファイアウォール、Gatekeeper |

`inventory.json` の `coverage` でカテゴリ別の状態と理由を確認できます。`collected` は対象処理の成功、`partial` は限定的な取得、`not_detected` は探索範囲内で未検出、`unavailable` は取得できなかったことを示します。権限不足、解析失敗、時間切れなどは状態や `reason` に表示される場合があります。

CycloneDX 出力には、OS、アプリ、パッケージ、ライブラリなどの一部を収録します。設定、インストール履歴、未解決の参照は除外します。依存関係の完全なグラフは生成しません。

## v0.4 のバージョン集計の読み方

| 集計欄 | 意味 |
| --- | --- |
| 版あり | メタデータなどから取得した版。pkg レシートは記録時点の版です |
| 名前・配置から推定 | ファイル名や Homebrew のディレクトリ名などから推定した版 |
| ビルド番号のみ | `CFBundleVersion` のみ判明し、製品版は不明 |
| Mach-O 番号のみ | バイナリ内部の番号のみ判明。`imports` はリンク時点の参照です |
| 不明 | 利用できる版情報なし |

たとえば、Framework の `version` が `2.1`、`build` が `410` の場合、製品版は `2.1` です。`version_source` に取得元を記録します。`build` や `macho_versions` を製品版の代わりに SBOM に書き込むことはありません。同じ部品が複数のアプリから参照されるため、件数の合計は固有の製品数とは異なります。

## プライバシーと開発

構成情報にはアプリ名、拡張 ID、社内モジュール名、DNS 設定などが含まれます。**実機の JSON や SBOM を公開リポジトリや Issue に貼り付けないでください。** 相談には正常終了後の集計を使い、共有前に内容を確認してください。

変更後は `go test ./...` と `go vet ./...` を実行してください。[設計方針](docs/architecture.md) · [コントリビューションガイド](CONTRIBUTING.md)

ライセンスは未選定です。
