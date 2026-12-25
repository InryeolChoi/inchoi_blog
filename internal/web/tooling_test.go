package web

import (
	"net/url"
	"strings"
	"testing"
)

func TestDevTooling(t *testing.T) {
	db := testDB(t)
	exec := execer(t, db)
	exec(`INSERT INTO categories(id,parent_id,name,slug,source_name) VALUES
 (1,NULL,'개발','dev',NULL),(2,1,'tooling','tooling','소프트스킬'),(3,1,'리눅스 & 쉘','리눅스-쉘','리눅스 & 쉘'),
 (4,3,'CLI','cli','CLI'),(5,2,'클라우드','cloud','클라우드')`)
	exec(`INSERT INTO posts(id,category_id,title,slug,body,created_at,updated_at,source,status,visibility) VALUES
 (1,2,'Git','git','Git 안내',datetime('now'),datetime('now'),'native','published','public'),
 (2,3,'Linux','linux','Linux 안내',datetime('now'),datetime('now'),'native','unlisted','public'),
 (3,4,'Vim','vim','vim',datetime('now'),datetime('now'),'native','published','public'),
 (4,5,'Cloud','cloud','cloud',datetime('now'),datetime('now'),'native','published','public'),
 (5,4,'Private','secret','private',datetime('now'),datetime('now'),'native','published','private'),
 (6,4,'Draft','draft','draft',datetime('now'),datetime('now'),'native','draft','public')`)
	exec("UPDATE categories SET cover_post_id=id-1 WHERE id IN (2,3)")
	h := handlerFor(t, db)
	linux := url.PathEscape("리눅스-쉘")
	page := get(t, h, "/dev").Body.String()
	if main := mainOf(t, page); strings.Count(main, `class="deck-card"`) != 1 || !strings.Contains(main, `href="/dev/tooling"`) || !strings.Contains(main, `data-count="4"`) {
		t.Error("통합 카드와 공개 글 수 확인 실패")
	}
	for _, part := range []string{sideOf(t, page), mainOf(t, get(t, h, "/dev/tooling").Body.String())} {
		for _, slug := range []string{"cli", linux, "cloud"} {
			if !strings.Contains(strings.ToLower(part), `href="/dev/tooling/`+strings.ToLower(slug)+`"`) {
				t.Errorf("통합 경로 누락: %s", slug)
			}
		}
	}
	for path, content := range map[string]string{"/dev/tooling": "Git 안내", "/dev/tooling/" + linux: "Linux 안내", "/dev/tooling/cli": "Vim", "/p/vim": "/dev/tooling/cli"} {
		rec := get(t, h, path)
		if rec.Code != 200 || !strings.Contains(mainOf(t, rec.Body.String()), content) {
			t.Errorf("%s: %d, %q 누락", path, rec.Code, content)
		}
	}
	for old, newPath := range map[string]string{linux: linux, linux + "/cli": "cli"} {
		rec := get(t, h, "/dev/"+old+"?ref=test")
		if rec.Code != 301 || rec.Header().Get("Location") != "/dev/tooling/"+newPath+"?ref=test" {
			t.Errorf("옛 주소 %s: %d %s", old, rec.Code, rec.Header().Get("Location"))
		}
	}
	if rec := get(t, h, "/dev/"+linux+"/cloud"); rec.Code != 404 {
		t.Error("기존에 없던 주소도 리디렉션됨")
	}
	sitemap := get(t, h, "/sitemap.xml").Body.String()
	if !strings.Contains(sitemap, "/dev/tooling/cli") || strings.Contains(sitemap, "/dev/"+linux) || strings.Contains(sitemap, "/p/secret") || strings.Contains(sitemap, "/p/draft") {
		t.Error("사이트맵 확인 실패")
	}
}

func TestLinuxWithoutTooling(t *testing.T) {
	db := testDB(t)
	execer(t, db)(`INSERT INTO categories(id,parent_id,name,slug) VALUES
	(1,NULL,'개발','dev'),(2,1,'리눅스 & 쉘','리눅스-쉘'),(3,2,'CLI','cli')`)
	h := handlerFor(t, db)
	for _, path := range []string{"/dev/리눅스-쉘", "/dev/리눅스-쉘/cli"} {
		if got := get(t, h, path).Code; got != 200 {
			t.Fatalf("%s: %d", path, got)
		}
	}
}
