> # alp × LTSV × nginx メモ
>
> 目的: nginxのアクセスログをLTSV形式で出力し、alpでエンドポイント別に集計・可視化する。
>
> ## LTSVとは
> - 形式: 各フィールドが「ラベル:値」。フィールド同士はタブ区切り。
> - 例（[TAB]は実際はタブ文字）:  
>   time:10/Sep/2025:12:34:56 +0900[TAB]host:127.0.0.1[TAB]req:GET /items/123 HTTP/1.1[TAB]status:200[TAB]method:GET[TAB]uri:/items/123[TAB]reqtime:0.012[TAB]apptime:0.010[TAB]ua:curl/8.0.1
> - 利点: 人も機械も読みやすい。項目追加に強い。alpがそのまま解析可能。
>
> ## nginxの設定（LTSVログ出力）
> - `/etc/nginx/nginx.conf` の `http { ... }` 内に `log_format` と `access_log` を追加:
>
> ```nginx
> log_format ltsv "time:$time_local"
>                 "\thost:$remote_addr"
>                 "\tforwardedfor:$http_x_forwarded_for"
>                 "\treq:$request"
>                 "\tstatus:$status"
>                 "\tmethod:$request_method"
>                 "\turi:$request_uri"
>                 "\tsize:$body_bytes_sent"
>                 "\treferer:$http_referer"
>                 "\tua:$http_user_agent"
>                 "\treqtime:$request_time"
>                 "\tcache:$upstream_http_x_cache"
>                 "\truntime:$upstream_http_x_runtime"
>                 "\tapptime:$upstream_response_time"
>                 "\tvhost:$host";
>
> access_log /var/log/nginx/access.log ltsv;
> ```
>
> - 構文チェックとリロード:
>
> ```bash
> sudo nginx -t
> sudo systemctl reload nginx    # もしくは restart
> ```
>
> - 確認（タブ区切りになっているか）:
>
> ```bash
> tail -n 5 /var/log/nginx/access.log | sed -e 's/\t/[TAB]/g'
> ```
>
> ## alpの使い方（最小セット）
> - 合計時間降順、URIの数字を正規化して集計:
>
> ```bash
> alp ltsv \
>   --file /var/log/nginx/access.log \
>   --sort sum -r \
>   -m "/items/\d+","/users/\d+" \
>   -o count,method,uri,min,avg,max,sum,p95,p99
> ```
>
> - よく使うオプション:
>   - `--since '5m'`: 直近5分のみ解析
>   - `--qs-ignore-values`: クエリ文字列の値を無視して集約
>   - `--sort count|avg|max|sum|p90|p95|p99`: 並び替え指標
>
> ## 各LTSVフィールドの意味（この設定例）
> - `req`: 例 `GET /path HTTP/1.1`（alpは`method`と`uri`も利用）
> - `status`: HTTPステータス
> - `reqtime`: nginxが受けてから返すまでの総時間
> - `apptime`: 上流アプリ（upstream）の処理時間（プロキシ時のみ有効）
> - `runtime`: アプリが`X-Runtime`等を返す場合のみ値が入る
>
> ## ハマりどころ
> - ログの区切りは必ずタブ（スペース不可）。`log_format`内の`\t`を使う。
> - `apptime`が`-`のとき: 上流がいない/計測できない（静的配信や直結時）。その場合は`reqtime`を主指標に。
> - `forwardedfor`の先頭が実クライアントでない場合: `real_ip`関連の設定で補正（計測自体には必須ではない）。
> - ローテーション: 解析対象ファイルがローテートされていないか注意（`--since`利用やlogrotate設定の把握）。
>
> ## 次の一歩（おすすめ手順）
> 1) 設定反映後に5〜10分ベンチを実施  
> 2) 上記のalpコマンドでTop 10を取得  
> 3) 重いURIを特定し、該当処理のDBクエリを洗い出し（`EXPLAIN/EXPLAIN ANALYZE`）  
> 4) 複合インデックス/SQL修正を最小単位で適用→再計測  
>
> 出力（Top数行）を共有いただければ、具体的なインデックス案/SQLリライト案まで落とし込みます。
