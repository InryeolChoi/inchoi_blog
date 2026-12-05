package web

import (
	"regexp"
	"strings"
	"testing"
)

func TestCategoriesListNewestFirst(t *testing.T) {
	sqlDB := testDB(t)
	exec := execer(t, sqlDB)

	// 두 분류에 **같은 글들**을 넣는다. 제목 자연 정렬과 날짜순이 정반대가
	// 되도록 지어서, 규칙이 실제로 갈리는지 한 화면에서 견준다.
	exec(`INSERT INTO categories (id, name, slug, sort_order) VALUES (1, '라이프', 'life', 0)`)
	exec(`INSERT INTO categories (id, name, slug, sort_order) VALUES (2, '개발', 'dev', 1)`)
	post := func(id int, slug, title, date string, cat int) {
		exec(`INSERT INTO posts (id, slug, title, body, status, source, category_id,
		                         sort_order, sort_order_manual, original_created_at, created_at, updated_at)
		      VALUES (?, ?, ?, '본문', 'unlisted', 'notion', ?, 0, ? = '2024-01-01', ?, datetime('now'), datetime('now'))`,
			id, slug, title, cat, date, date)
	}
	for i, c := range []int{1, 2} {
		post(10+i*10, "a-"+itoa(c), "가 글", "2024-01-01", c)
		post(11+i*10, "b-"+itoa(c), "나 글", "2025-06-01", c)
		post(12+i*10, "c-"+itoa(c), "다 글", "2023-03-01", c)
	}

	srv, err := New(sqlDB)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h := srv.Handler()

	titles := func(path string) []string {
		t.Helper()
		body := mainOf(t, get(t, h, path).Body.String())
		out := []string{}
		for _, m := range regexp.MustCompile(`/p/[^"]+">([^<]+)</a>`).FindAllStringSubmatch(body, -1) {
			out = append(out, m[1])
		}
		return out
	}

	for _, path := range []string{"/life", "/dev"} {
		if got := strings.Join(titles(path), " "); got != "나 글 가 글 다 글" {
			t.Errorf("%s 글 순서는 %q다. 최근 글부터인 %q여야 한다", path, got, "나 글 가 글 다 글")
		}
	}
}

// 날짜 없는 글은 뒤로 보낸다. 어느 날짜 옆에 놓을지 알 방법이 없다 —
// 번호 없는 글을 번호 있는 글 사이에 안 끼우는 것과 같은 판단이다.
func TestCategoryPutsUndatedPostsLast(t *testing.T) {
	sqlDB := testDB(t)
	exec := execer(t, sqlDB)
	exec(`INSERT INTO categories (id, name, slug, sort_order) VALUES (1, '라이프', 'life', 0)`)
	exec(`INSERT INTO posts (id, slug, title, body, status, source, category_id, sort_order,
	                         original_created_at, created_at, updated_at)
	      VALUES (1, 'dated', '날짜 있는 글', '본문', 'unlisted', 'notion', 1, 0,
	              '2020-01-01', datetime('now'), datetime('now'))`)
	exec(`INSERT INTO posts (id, slug, title, body, status, source, category_id, sort_order,
	                         created_at, updated_at)
	      VALUES (2, 'undated', '날짜 없는 글', '본문', 'unlisted', 'notion', 1, 0,
	              datetime('now'), datetime('now'))`)

	srv, err := New(sqlDB)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	body := mainOf(t, get(t, srv.Handler(), "/life").Body.String())
	if strings.Index(body, "날짜 있는 글") > strings.Index(body, "날짜 없는 글") {
		t.Errorf("날짜 없는 글이 앞에 왔다:\n%s", body)
	}
}

func TestSiblingOrderOnlyIncludesMatchingDates(t *testing.T) {
	sqlDB := seedFlat(t)
	exec := execer(t, sqlDB)
	exec(`UPDATE posts SET original_created_at = '2025-02-01' WHERE slug IN ('a-post', 'c-post')`)
	exec(`UPDATE posts SET original_created_at = '2024-01-01' WHERE slug = 'b-post'`)

	if got := orderOf(t, sqlDB, "c-post"); got.Reason != "" || !same(siblingTitles(got), []string{"가 글", "다 글"}) {
		t.Errorf("작성 시각이 같은 두 글만 정렬할 수 있어야 한다: %+v", got)
	}
	if got := orderOf(t, sqlDB, "b-post"); got.Reason == "" || len(got.Items) != 0 {
		t.Errorf("작성 시각이 다른 글과 순서를 바꿀 수 없어야 한다: %+v", got)
	}
}

func TestNestedAndChildPostListsUseNewestFirst(t *testing.T) {
	sqlDB := seedFlat(t)
	exec := execer(t, sqlDB)
	exec(`UPDATE posts SET parent_id = 1, original_created_at = '2025-01-01' WHERE slug = 'a-post'`)
	exec(`UPDATE posts SET parent_id = 1, original_created_at = '2025-02-01' WHERE slug = 'c-post'`)
	h := handlerFor(t, sqlDB)
	for _, path := range []string{"/dev", "/p/b-post"} {
		body := mainOf(t, get(t, h, path).Body.String())
		old, recent := strings.Index(body, `href="/p/a-post"`), strings.Index(body, `href="/p/c-post"`)
		if recent < 0 || old <= recent {
			t.Errorf("%s: 최신 하위 글이 먼저 나와야 한다 (recent=%d old=%d)", path, recent, old)
		}
	}
}

func itoa(n int) string { return string(rune('0' + n)) }
