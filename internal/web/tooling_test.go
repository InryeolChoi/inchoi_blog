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
 (1,2,'Git','git','Git 안내 [옆 글](sibling)',datetime('now'),datetime('now'),'native','published','public'),
 (2,3,'Linux','linux','Linux 안내',datetime('now'),datetime('now'),'native','unlisted','public'),
 (3,4,'Vim','vim','vim',datetime('now'),datetime('now'),'native','published','public'),
 (4,5,'Cloud','cloud','cloud',datetime('now'),datetime('now'),'native','published','public'),
 (5,4,'Private','secret','private',datetime('now'),datetime('now'),'native','published','private'),
 (6,4,'Draft','draft','draft',datetime('now'),datetime('now'),'native','draft','public')`)
	exec("UPDATE categories SET cover_post_id=id-1 WHERE id IN (2,3)")
	h := handlerFor(t, db)
	root := "/dev/" + url.PathEscape("리눅스-쉘")
	page := get(t, h, "/dev").Body.String()
	main := mainOf(t, page)
	if strings.Count(main, `class="deck-card"`) != 1 || !strings.Contains(main, `href="`+root+`"`) || !strings.Contains(main, `data-count="4"`) || !strings.Contains(main, "리눅스 &amp; 쉘") {
		t.Error("리눅스 & 쉘 카드와 공개 글 수 확인 실패")
	}
	for _, part := range []string{sideOf(t, page), mainOf(t, get(t, h, root).Body.String())} {
		for _, slug := range []string{"cli", "tooling", "cloud"} {
			if !strings.Contains(part, `href="`+root+"/"+slug+`"`) {
				t.Errorf("통합 경로 누락: %s", slug)
			}
		}
	}
	for path, content := range map[string]string{root: "Linux 안내", root + "/tooling": "Git 안내", root + "/cli": "Vim", root + "/cloud": "Cloud", "/p/vim": root + "/cli", "/p/git": root + "/tooling"} {
		rec := get(t, h, path)
		if rec.Code != 200 || !strings.Contains(mainOf(t, rec.Body.String()), content) {
			t.Errorf("%s: %d, %q 누락", path, rec.Code, content)
		}
	}
	// 이전 버전의 301을 브라우저가 기억하고 있으면 여기서 다시 돌려보낼 수 없다.
	for old, canonical := range map[string]string{"/dev/tooling": root + "/tooling", "/dev/tooling/" + url.PathEscape("리눅스-쉘"): root, "/dev/tooling/cli": root + "/cli", "/dev/tooling/cloud": root + "/cloud"} {
		rec := get(t, h, old+"?ref=test")
		if !strings.Contains(rec.Body.String(), `<base href="`+canonical+`">`) {
			t.Errorf("옛 주소 %s에서 본문 상대 링크의 기준 경로 누락", old)
		}
		if rec.Code != 200 || rec.Header().Get("Link") != "<"+canonical+`>; rel="canonical"` || mainOf(t, rec.Body.String()) != mainOf(t, get(t, h, canonical).Body.String()) {
			t.Errorf("옛 주소 %s: %d %s", old, rec.Code, rec.Header().Get("Link"))
		}
	}
	for _, bad := range []string{"/dev/tooling/missing", "/dev/tooling/tooling", root + "/리눅스-쉘"} {
		if rec := get(t, h, bad); rec.Code != 404 {
			t.Errorf("없는 주소 %s: %d", bad, rec.Code)
		}
	}
	sitemap := get(t, h, "/sitemap.xml").Body.String()
	if !strings.Contains(sitemap, root+"/tooling") || !strings.Contains(sitemap, root+"/cloud") || strings.Contains(sitemap, "/dev/tooling") || strings.Contains(sitemap, "/p/secret") || strings.Contains(sitemap, "/p/draft") {
		t.Error("사이트맵 확인 실패")
	}
}

func TestToolingWithoutLinux(t *testing.T) {
	db := testDB(t)
	execer(t, db)(`INSERT INTO categories(id,parent_id,name,slug) VALUES (1,NULL,'개발','dev'),(2,1,'tooling','tooling'),(3,2,'cloud','cloud')`)
	h := handlerFor(t, db)
	for _, path := range []string{"/dev/tooling", "/dev/tooling/cloud"} {
		if rec := get(t, h, path); rec.Code != 200 || rec.Header().Get("Link") != "" {
			t.Errorf("%s: %d", path, rec.Code)
		}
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

func TestLinuxCardsBeforeCover(t *testing.T) {
	db := testDB(t)
	exec := execer(t, db)
	exec(`INSERT INTO categories(id,parent_id,name,slug) VALUES
	 (1,NULL,'개발','dev'),(2,1,'tooling','tooling'),(3,1,'리눅스 & 쉘','리눅스-쉘'),
	 (4,2,'클라우드 탐구생활','클라우드-탐구생활'),(8,2,'CI/CD','ci-cd'),(5,3,'CLI와 쉘, 터미널','cli와-쉘-터미널'),
	 (6,3,'리눅스 이론','리눅스-이론'),(7,3,'리눅스 활용','리눅스-활용')`)
	exec(`INSERT INTO posts(id,category_id,title,slug,body,created_at,updated_at,source,status,visibility) VALUES
	 (1,3,'Linux','linux','[CLI](/p/cli)',datetime('now'),datetime('now'),'native','unlisted','public'),
	 (2,5,'CLI','cli','터미널',datetime('now'),datetime('now'),'native','published','public'),
	 (3,5,'숨김','secret','숨김',datetime('now'),datetime('now'),'native','published','private'),
	 (4,5,'초안','draft','초안',datetime('now'),datetime('now'),'native','draft','public')`)
	exec("UPDATE categories SET sort_order=24 WHERE id=5")
	exec("UPDATE categories SET sort_order=25 WHERE id=6")
	exec("UPDATE categories SET sort_order=26 WHERE id=7")
	exec("UPDATE categories SET cover_post_id=1 WHERE id=3")
	h := handlerFor(t, db)
	root := "/dev/" + url.PathEscape("리눅스-쉘")
	for _, path := range []string{root, "/dev/tooling/" + url.PathEscape("리눅스-쉘")} {
		main := mainOf(t, get(t, h, path).Body.String())
		for _, class := range []string{"deck-card", "deck-name", "deck-icon", "deck-blurb", "deck-count"} {
			if n := strings.Count(main, `class="`+class+`"`); n != 6 {
				t.Fatalf("%s %s = %d", path, class, n)
			}
		}
		last := -1
		for _, slug := range []string{"cli와-쉘-터미널", "리눅스-이론", "리눅스-활용", "tooling", "ci-cd", "클라우드-탐구생활"} {
			link := root + "/" + url.PathEscape(slug)
			if at := strings.Index(main, `href="`+link+`"`); at < last {
				t.Errorf("카드 순서가 다르다: %s", slug)
			} else {
				last = at
			}
			if strings.Count(main, `href="`+link+`"`) != 1 || get(t, h, link).Code != 200 {
				t.Errorf("카드 연결 실패: %s", link)
			}
		}
		if strings.Contains(main, "<article>") || strings.Contains(main, "listbox") || strings.Count(main, `data-count="1"`) != 1 || strings.Count(main, `data-count="0"`) != 5 {
			t.Error("표지 중복 또는 공개 글 수 오류")
		}
	}
	if !strings.Contains(mainOf(t, get(t, h, "/p/linux").Body.String()), `href="/p/cli"`) {
		t.Error("원래 표지 글에 접근할 수 없다")
	}
	// 카드에 포함되지 않는 직속 글을 새로 작성하면 글 목록도 볼 수 있어야 한다.
	exec(`INSERT INTO posts(category_id,title,slug,body,created_at,updated_at,source,status) VALUES
	 (3,'새 글','extra','새 글',datetime('now'),datetime('now'),'native','published')`)
	if !strings.Contains(mainOf(t, get(t, h, root).Body.String()), `href="/p/extra"`) {
		t.Error("직속 글이 사라졌다")
	}
}
