#!/bin/zsh
set -eu
umask 077
export PATH=/usr/bin:/bin:/usr/sbin:/sbin
binary="${0:A:h}/bin/hostbom"
if [[ ! -x "$binary" ]]; then
  print -u2 '実行ファイルが見つかりません。ZIP全体を展開してください。'
  exit 1
fi
folder=$(mktemp -d "$HOME/HostBOM-$(date +%Y%m%d-%H%M%S)-XXXXXX")
print 'Macの構成情報を収集しています。数分かかる場合があります。'
if ! "$binary" scan-report > "$folder/inventory.partial" 2> "$folder/versions.txt"; then
  print -u2 '収集が完了しませんでした。保存先のエラーを確認してください。'
  print -r -- "$folder/versions.txt"
  exit 1
fi
mv "$folder/inventory.partial" "$folder/inventory.json"
cat "$folder/versions.txt"
print -r -- "保存先  $folder/inventory.json"
print 'アプリ名やネットワーク設定が含まれるため、取り扱いにご注意ください。'
/usr/bin/open -R "$folder/versions.txt" || print 'Finderで上の保存先を開いてください。'
