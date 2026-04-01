package testdb

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const defaultDSN = "app:app@tcp(127.0.0.1:13306)/app_test?parseTime=true&multiStatements=true"

func Open(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		dsn = defaultDSN
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("DB接続の初期化に失敗しました: %v", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Second)

	if err := waitForPing(db, 30*time.Second); err != nil {
		t.Fatalf("DBへ接続できませんでした。docker compose up -d の直後は初期化待ちが必要です: %v", err)
	}

	return db
}

func waitForPing(db *sql.DB, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if err := db.Ping(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(1 * time.Second)
	}
	return lastErr
}

func ApplySchema(t *testing.T, db *sql.DB, schemaFile string) {
	t.Helper()

	sqlText, err := os.ReadFile(schemaPath(schemaFile))
	if err != nil {
		t.Fatalf("スキーマファイルの読み込みに失敗しました: %v", err)
	}

	if strings.TrimSpace(string(sqlText)) == "" {
		t.Fatalf("スキーマファイルが空です: %s", schemaFile)
	}

	if !strings.Contains(string(sqlText), "DELIMITER") {
		if _, err := db.Exec(string(sqlText)); err != nil {
			t.Fatalf("スキーマ適用に失敗しました: %v", err)
		}
		return
	}

	// DELIMITER を含むため、文分割して順番に実行する
	for _, stmt := range splitSQLStatements(string(sqlText)) {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("スキーマ適用に失敗しました。stmt=%q err=%v", stmt, err)
		}
	}
}

func schemaPath(fileName string) string {
	_, thisFile, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	return filepath.Join(root, "sql", fileName)
}

func splitSQLStatements(sqlText string) []string {
	lines := strings.Split(sqlText, "\n")
	delimiter := ";"
	var stmts []string
	var b strings.Builder

	flush := func() {
		stmt := strings.TrimSpace(b.String())
		if stmt != "" {
			stmts = append(stmts, stmt)
		}
		b.Reset()
	}

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		upper := strings.ToUpper(trim)
		if strings.HasPrefix(upper, "DELIMITER ") {
			flush()
			delimiter = strings.TrimSpace(trim[len("DELIMITER "):])
			continue
		}

		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(line)

		content := b.String()
		if strings.HasSuffix(strings.TrimSpace(content), delimiter) {
			stmt := strings.TrimSpace(content)
			stmt = strings.TrimSuffix(stmt, delimiter)
			stmt = strings.TrimSpace(stmt)
			if stmt != "" {
				stmts = append(stmts, stmt)
			}
			b.Reset()
		}
	}

	flush()
	return stmts
}

func MustCreateRoot(t *testing.T, db *sql.DB, table string) int64 {
	t.Helper()

	query := fmt.Sprintf("INSERT INTO %s (parent_id, title) VALUES (NULL, 'root')", table)
	result, err := db.Exec(query)
	if err != nil {
		t.Fatalf("root作成に失敗しました: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("root ID取得に失敗しました: %v", err)
	}
	return id
}
