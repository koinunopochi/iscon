# nginx-ltsv 書き換えツール

nginx の `http { ... }` ブロックに LTSV 形式の `log_format` と `access_log` を追加/置換する最小ツールです。alp での集計を前提としたフィールド構成にします。

## 使い方

```bash
make build
sudo bin/nginx-ltsv --path /etc/nginx/nginx.conf

# 文法チェックとリロード（手動）
sudo nginx -t
sudo systemctl reload nginx
```

オプション:

```
--path /etc/nginx/nginx.conf     # 対象ファイル
--access-log-path /var/log/nginx/access.log
--dry-run                         # 書き換えず BEFORE/AFTER を表示
--stdout                          # --dry-run時、AFTERのみ出力
--no-backup                       # バックアップを作らない
```

## 処理内容

- `http { ... }` ブロック内に `log_format ltsv` が無ければ挿入します。
- `access_log ...` を見つけたら `access_log /var/log/nginx/access.log ltsv;` に置換します。
- `access_log` が無ければ http ブロック末尾（`}` の直前）に追加します。
- 既に LTSV が設定済みなら変更は行いません（`no change` を表示）。

## 注意

- 本ツールはシンプルな文字列ベースの書き換えです。複雑な include や if などには対応していません。
- 変更前に `*.bak-YYYYMMDD-HHMMSS` のバックアップを作成します（`--no-backup` で無効化）。
- 反映後は必ず `nginx -t` で文法チェックを行い、`systemctl reload nginx` 等でリロードしてください。

