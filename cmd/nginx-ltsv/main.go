package main

import (
    "errors"
    "flag"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"
)

const ltsvSnippet = `    log_format ltsv "time:$time_local"
                    "\thost:$remote_addr"
                    "\tforwardedfor:$http_x_forwarded_for"
                    "\treq:$request"
                    "\tstatus:$status"
                    "\tmethod:$request_method"
                    "\turi:$request_uri"
                    "\tsize:$body_bytes_sent"
                    "\treferer:$http_referer"
                    "\tua:$http_user_agent"
                    "\treqtime:$request_time"
                    "\tcache:$upstream_http_x_cache"
                    "\truntime:$upstream_http_x_runtime"
                    "\tapptime:$upstream_response_time"
                    "\tvhost:$host";`

func main() {
    var (
        path           string
        dryRun         bool
        noBackup       bool
        accessLogPath  string
        stdoutOnly     bool
    )

    flag.StringVar(&path, "path", "/etc/nginx/nginx.conf", "書き換える nginx.conf のパス")
    flag.BoolVar(&dryRun, "dry-run", false, "書き換えを行わず結果のみ表示")
    flag.BoolVar(&noBackup, "no-backup", false, "バックアップファイルを作らない")
    flag.StringVar(&accessLogPath, "access-log-path", "/var/log/nginx/access.log", "access_log の出力先パス")
    flag.BoolVar(&stdoutOnly, "stdout", false, "変更後内容を標準出力にも表示")
    flag.Usage = func() {
        fmt.Fprintf(os.Stderr, "nginx-ltsv: nginx.conf にLTSV log_formatとaccess_logを追加/置換するツール\n")
        fmt.Fprintf(os.Stderr, "Usage: %s [--path /etc/nginx/nginx.conf] [--dry-run] [--no-backup] [--access-log-path /var/log/nginx/access.log] [--stdout]\n", filepath.Base(os.Args[0]))
        flag.PrintDefaults()
    }
    flag.Parse()

    original, err := os.ReadFile(path)
    if err != nil {
        fatal("read file: %v", err)
    }
    updated, changed, err := rewrite(string(original), accessLogPath)
    if err != nil {
        fatal("rewrite failed: %v", err)
    }

    if !changed {
        fmt.Println("no change: すでにLTSV設定とaccess_logが適用済みの可能性があります")
    }

    if dryRun {
        if stdoutOnly {
            fmt.Print(updated)
        } else {
            fmt.Println("----- BEFORE -----")
            fmt.Print(string(original))
            fmt.Println("\n----- AFTER ------")
            fmt.Print(updated)
        }
        return
    }

    if !noBackup {
        backup := fmt.Sprintf("%s.bak-%s", path, time.Now().Format("20060102-150405"))
        if err := os.WriteFile(backup, original, 0644); err != nil {
            fatal("backup write: %v", err)
        }
        fmt.Println("backup:", backup)
    }

    if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
        fatal("write file: %v", err)
    }
    fmt.Println("written:", path)
}

func fatal(format string, a ...any) {
    fmt.Fprintf(os.Stderr, format+"\n", a...)
    os.Exit(1)
}

// rewrite modifies the http { ... } block:
// - ensures a log_format ltsv block exists (inserts at top of http block if missing)
// - ensures an access_log ... ltsv; directive exists (replaces first access_log or inserts)
func rewrite(content string, accessLogPath string) (string, bool, error) {
    start, end, err := locateHTTPBlock(content)
    if err != nil {
        return "", false, err
    }
    head := content[:start]
    httpBlock := content[start:end]
    tail := content[end:]

    changed := false
    // normalize line endings for processing
    block := httpBlock

    if !strings.Contains(block, "log_format ltsv") {
        // insert ltsvSnippet after opening line 'http {' and following newline
        idx := strings.Index(block, "{")
        if idx == -1 {
            return "", false, errors.New("http block open brace not found")
        }
        insertPos := idx + 1
        // find next newline after '{'
        if nl := strings.Index(block[insertPos:], "\n"); nl != -1 {
            insertPos = insertPos + nl + 1
        }
        block = block[:insertPos] + ltsvSnippet + "\n\n" + block[insertPos:]
        changed = true
    }

    // Ensure access_log ... ltsv;
    lines := strings.Split(block, "\n")
    replaced := false
    for i, line := range lines {
        trim := strings.TrimSpace(line)
        if strings.HasPrefix(trim, "access_log ") {
            // keep original indent
            indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
            lines[i] = fmt.Sprintf("%saccess_log %s ltsv;", indent, accessLogPath)
            replaced = true
            changed = true
            // replace only first occurrence in http block
            break
        }
    }
    if !replaced {
        // insert before closing '}' of http block
        // find last non-empty line index before '}'
        // here we simply append just before the last '}'
        // locate closing brace in current block representation
        lastBrace := -1
        for i := len(lines) - 1; i >= 0; i-- {
            if strings.Contains(lines[i], "}") {
                lastBrace = i
                break
            }
        }
        if lastBrace == -1 {
            return "", false, errors.New("http block closing brace not found")
        }
        // Determine indentation from previous directive line or use 4 spaces
        indent := "    "
        for j := lastBrace - 1; j >= 0; j-- {
            t := strings.TrimSpace(lines[j])
            if t != "" && !strings.HasPrefix(t, "#") {
                indent = lines[j][:len(lines[j])-len(strings.TrimLeft(lines[j], " \t"))]
                break
            }
        }
        // insert
        newLine := fmt.Sprintf("%saccess_log %s ltsv;", indent, accessLogPath)
        lines = append(lines[:lastBrace], append([]string{newLine, ""}, lines[lastBrace:]...)...)
        changed = true
    }

    block = strings.Join(lines, "\n")
    updated := head + block + tail
    return updated, changed, nil
}

// locateHTTPBlock finds the first top-level 'http { ... }' block and returns
// the start index (at 'http') and end index (just after the matching '}').
func locateHTTPBlock(s string) (int, int, error) {
    // simple scan: find 'http' followed by optional spaces and '{'
    idx := -1
    for {
        pos := strings.Index(s[idx+1:], "http")
        if pos == -1 {
            return 0, 0, errors.New("http block not found")
        }
        pos = idx + 1 + pos
        // ensure token boundary
        prevOK := pos == 0 || isBoundary(s[pos-1])
        // skip if in comment line
        lineStart := strings.LastIndex(s[:pos], "\n") + 1
        if lineStart < 0 {
            lineStart = 0
        }
        commented := strings.HasPrefix(strings.TrimSpace(s[lineStart:pos]), "#")
        rest := s[pos+len("http"):]
        // find '{' after optional spaces
        braceOff := skipSpaces(rest)
        if prevOK && !commented && braceOff < len(rest) && rest[braceOff] == '{' {
            idx = pos
            break
        }
        idx = pos
        if idx+1 >= len(s) {
            return 0, 0, errors.New("http block not found")
        }
    }
    // find the opening '{'
    open := idx + len("http")
    open += skipSpaces(s[open:])
    if open >= len(s) || s[open] != '{' {
        return 0, 0, errors.New("malformed http block")
    }
    // scan for matching '}'
    depth := 0
    i := open
    for ; i < len(s); i++ {
        switch s[i] {
        case '{':
            depth++
        case '}':
            depth--
            if depth == 0 {
                // include trailing newline if present
                end := i + 1
                if end < len(s) && s[end] == '\n' {
                    end++
                }
                return idx, end, nil
            }
        }
    }
    return 0, 0, errors.New("unterminated http block")
}

func skipSpaces(s string) int {
    i := 0
    for i < len(s) {
        if s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' {
            i++
            continue
        }
        break
    }
    return i
}

func isBoundary(b byte) bool {
    switch b {
    case ' ', '\t', '\n', '\r', '{', '}', ';', '(', ')':
        return true
    }
    return false
}
