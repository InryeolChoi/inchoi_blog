package db_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/inryeol/blog"
	"github.com/inryeol/blog/internal/db"
)

// 010은 이미 글이 있는 DB를 고치므로, 009까지 적용한 뒤 자료를 넣고 돌려본다.
func TestSplitToolingMigration(t *testing.T) {
	all := blog.MigrationsFS()
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })

	before := fstest.MapFS{}
	names, err := fs.Glob(all, "00*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		data, err := fs.ReadFile(all, name)
		if err != nil {
			t.Fatal(err)
		}
		before[name] = &fstest.MapFile{Data: data}
	}
	if _, err := db.Migrate(sqlDB, before); err != nil {
		t.Fatal(err)
	}

	const action = "[Github Action](/p/10e0901b-87f1-8037-8450-e3f1c2e42f07)"
	body := "# Git / Github\n\n[Git](/p/git)\n\n# 프로젝트 도구\n\n> 코딩 / 프로그래밍 프로젝트를 도와줄 수 있는 도구.\n\n" +
		"[Github Project](/p/10e0901b-87f1-803b-8723-f1a10be11406)\n\n" + action
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := sqlDB.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO categories(id,parent_id,name,slug) VALUES (1,NULL,'개발','dev'),(2,1,'tooling','tooling')`)
	exec(`INSERT INTO posts(id,category_id,title,slug,body,notion_page_id,created_at,updated_at,source,status) VALUES
	 (1,2,'표지','cover',?,'cover',datetime('now'),datetime('now'),'notion','unlisted'),
	 (2,2,'Github Action','action','x','10e0901b-87f1-8037-8450-e3f1c2e42f07',datetime('now'),datetime('now'),'notion','unlisted')`, body)
	exec(`UPDATE categories SET cover_post_id=1 WHERE id=2`)

	if _, err := db.Migrate(sqlDB, all); err != nil {
		t.Fatal(err)
	}
	var name, moved, got string
	if err := sqlDB.QueryRow(`SELECT (SELECT name FROM categories WHERE id=2),
		(SELECT c.slug FROM posts p JOIN categories c ON c.id=p.category_id WHERE p.id=2),
		(SELECT body FROM posts WHERE id=1)`).Scan(&name, &moved, &got); err != nil {
		t.Fatal(err)
	}
	if name != "Git" || moved != "ci-cd" {
		t.Errorf("이름 %q, 글 분류 %q", name, moved)
	}
	if strings.TrimSpace(got) != "# Git / Github\n\n[Git](/p/git)" {
		t.Errorf("표지 본문 = %q", got)
	}
}
