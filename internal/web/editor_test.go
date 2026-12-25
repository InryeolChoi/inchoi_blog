package web

import (
	"net/http"
	"strings"
	"testing"
)

// 이 파일이 지키는 것은 하나다: **고치는 길은 기본으로 닫혀 있고, 로그인이
// 확인된 요청에만 열린다.**
//
// web은 "읽기 전용 공개 페이지"라고 못박아 둔 패키지다. 여기에 쓰기로 가는
// 문이 생겼으므로, 그 문이 실수로 열리는 일이 없다는 것을 코드가 아니라
// 테스트가 지켜야 한다.

const editMarks = "Admin 편집 링크"

func hasEditLink(body string) bool {
	return strings.Contains(body, `href="/admin/edit/`)
}

func TestAdminEditLinkIsAbsentWithoutTheOption(t *testing.T) {
	h := handlerFor(t, seedTestDB(t))
	for _, path := range []string{"/", "/p/list-post", "/dev", "/dev/language"} {
		if hasEditLink(get(t, h, path).Body.String()) {
			t.Errorf("%s: 옵션 없이 %s가 나갔다", path, editMarks)
		}
	}
}

func TestAdminEditLinkIsAbsentForAnonymousReaders(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "" }))
	for _, path := range []string{"/p/list-post", "/dev/language"} {
		if hasEditLink(get(t, h, path).Body.String()) {
			t.Errorf("%s: 로그인하지 않은 요청에 %s가 나갔다", path, editMarks)
		}
	}
}

func TestAdminEditLinkAppearsForTheLoggedInWriter(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "InryeolChoi" }))
	for _, page := range []struct{ path, slug string }{
		{"/p/list-post", "list-post"},
		{"/dev/language", "cover-language"},
	} {
		body := get(t, h, page.path).Body.String()
		if !strings.Contains(body, `href="/admin/edit/`+page.slug+`"`) {
			t.Errorf("%s: %s가 없다", page.path, editMarks)
		}
	}

	if hasEditLink(get(t, h, "/dev").Body.String()) {
		t.Error("표지 본문이 없는 카테고리에 편집 링크가 나갔다")
	}
}

// **요청마다 다시 묻는다.** 한 번 로그인한 것을 서버가 기억해두고 그 뒤로
// 계속 열어두면, 세션이 풀린 뒤에도 화면이 열린 채로 남는다.
func TestEditorIsDecidedPerRequest(t *testing.T) {
	calls := 0
	logged := true
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string {
		calls++
		if logged {
			return "InryeolChoi"
		}
		return ""
	}))

	if !hasEditLink(get(t, h, "/p/list-post").Body.String()) {
		t.Fatal("로그인 상태인데 안 나온다")
	}
	logged = false
	if hasEditLink(get(t, h, "/p/list-post").Body.String()) {
		t.Error("세션이 풀렸는데도 편집 링크가 나간다")
	}
	if calls < 2 {
		t.Errorf("물어본 횟수가 %d다. 요청마다 다시 물어야 한다", calls)
	}
}

// 로그인한 요청에도 공개 글의 draft 노출 규칙을 적용한다.
func TestEditorDoesNotUnhideDrafts(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "InryeolChoi" }))
	if rec := get(t, h, "/p/draft-post"); rec.Code != http.StatusNotFound {
		t.Errorf("로그인했더니 draft가 %d로 보인다. 404여야 한다", rec.Code)
	}
}

// ── 새 글로 가는 길 ──────────────────────────────────────────────
//
// **분류 화면에만 둔다.** 이 버튼이 사이드바의 admin 링크보다 더 아는 것은
// "이 분류" 하나뿐이라, 넘길 분류가 없는 곳(홈·글 상세)에서는 같은 곳으로
// 가는 길을 한 벌 더 그리는 것이 된다.

// 로그인한 계정에만 분류를 선택한 새 글 링크를 보낸다.
func TestNewPostLinkIsAbsentForAnonymousReaders(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "" }))
	for _, path := range []string{"/", "/dev", "/dev/language", "/p/list-post"} {
		if body := get(t, h, path).Body.String(); strings.Contains(body, "/admin/new") {
			t.Errorf("%s: 로그인하지 않았는데 새 글 링크가 나갔다", path)
		}
	}
}

// 옵션을 아예 안 준 서버에서는 더더욱 없다. `-admin` 없이 뜬 배포가 그렇다.
func TestNewPostLinkIsAbsentWithoutTheOption(t *testing.T) {
	h := handlerFor(t, seedTestDB(t))
	if body := get(t, h, "/dev").Body.String(); strings.Contains(body, "/admin/new") {
		t.Error("옵션을 안 줬는데 새 글 링크가 나갔다")
	}
}

// 로그인하면 분류 화면에 나온다. **표지도 글도 없는 분류에도 나와야 한다** —
// 거기가 원래 길이 통째로 없던 자리다.
func TestNewPostLinkAppearsOnCategoryPages(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "InryeolChoi" }))
	for _, path := range []string{"/dev", "/dev/language"} {
		body := get(t, h, path).Body.String()
		if !strings.Contains(body, `href="/admin/new?category=`) {
			t.Errorf("%s: 새 글 링크가 없다", path)
		}
		// 한 화면에 한 벌이다. 사이드바·상단 바에도 두면 같은 버튼이 두 번 나온다.
		if n := strings.Count(body, `href="/admin/new?category=`); n != 1 {
			t.Errorf("%s: 새 글 링크가 %d개다. 한 벌이어야 한다", path, n)
		}
	}
}

func TestCategoryAdminLinkRequiresEditorAndCategory(t *testing.T) {
	db := seedTestDB(t)
	anonymous := handlerFor(t, db, WithEditor(func(*http.Request) string { return "" }))
	editor := handlerFor(t, db, WithEditor(func(*http.Request) string { return "InryeolChoi" }))
	for _, page := range []struct {
		path string
		want bool
	}{
		{"/dev", true},
		{"/dev/language", true},
		{"/p/list-post", false},
		{"/", false},
	} {
		const link = `href="/admin/data"`
		if strings.Contains(get(t, anonymous, page.path).Body.String(), link) {
			t.Errorf("%s: 익명 요청에 분류 관리 링크가 나갔다", page.path)
		}
		if got := strings.Contains(get(t, editor, page.path).Body.String(), link); got != page.want {
			t.Errorf("%s: 분류 관리 링크 표시 여부가 %t이어야 한다", page.path, page.want)
		}
	}
}

// **넘길 분류가 없는 화면에는 안 나온다.** 홈과 글 상세가 그렇다.
// 글 상세는 activeCat이 차 있어도(사이드바를 펼치느라) 분류 화면이 아니다 —
// 그 둘을 가르지 못하면 이 규칙이 조용히 무너진다.
func TestNewPostLinkIsAbsentWhereThereIsNoCategoryToCarry(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "InryeolChoi" }))
	for _, path := range []string{"/", "/p/list-post"} {
		if body := get(t, h, path).Body.String(); strings.Contains(body, "/admin/new") {
			t.Errorf("%s: 넘길 분류가 없는데 새 글 링크가 나갔다", path)
		}
	}
}

// **분류를 미리 골라 넘긴다.** 안 그러면 방금 보던 것을 잊고 admin에서
// 분류를 처음부터 다시 고르게 된다.
func TestNewPostLinkCarriesTheCategory(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "InryeolChoi" }))
	body := get(t, h, "/dev").Body.String()
	if !strings.Contains(body, "/admin/new?category=") {
		t.Error("분류 화면인데 분류를 안 넘긴다")
	}
}

func TestNewPostURLNeedsBothLoginAndCategory(t *testing.T) {
	for _, c := range []struct {
		name   string
		editor string
		cat    int64
		want   string
	}{
		{"로그인 + 분류", "InryeolChoi", 12, "/admin/new?category=12"},
		{"로그인했지만 넘길 분류가 없다", "InryeolChoi", 0, ""},
		{"분류는 있지만 로그인하지 않았다", "", 12, ""},
		{"둘 다 없다", "", 0, ""},
	} {
		if got := newPostURL(c.editor, c.cat); got != c.want {
			t.Errorf("%s: newPostURL(%q, %d) = %q, 원하는 값 %q", c.name, c.editor, c.cat, got, c.want)
		}
	}
}

func TestPublicPagesDoNotLoadWriteTools(t *testing.T) {
	h := handlerFor(t, seedTestDB(t), WithEditor(func(*http.Request) string { return "InryeolChoi" }))
	for _, path := range []string{"/", "/dev", "/dev/language", "/p/category-post"} {
		body := get(t, h, path).Body.String()
		for _, marker := range []string{
			`data-inline-edit=`,
			`id="category-rename"`,
			`/inline-edit.js"`,
			`/palette.js"`,
			`/math-live.js"`,
			`/category-rename.js"`,
		} {
			if strings.Contains(body, marker) {
				t.Errorf("%s: 공개 화면에 편집 도구 %q가 나갔다", path, marker)
			}
		}
	}

	body := get(t, h, "/p/category-post").Body.String()
	for _, asset := range []string{"npm/katex@", "npm/@highlightjs/"} {
		if strings.Contains(body, asset) {
			t.Errorf("수식과 코드가 없는 글에 %q가 나갔다", asset)
		}
	}

	for _, name := range []string{"inline-edit.js", "palette.js", "math-live.js", "category-rename.js"} {
		if rec := get(t, h, "/static/"+name); rec.Code != http.StatusNotFound {
			t.Errorf("공개 경로에서 %s가 응답한다: HTTP %d", name, rec.Code)
		}
	}
}
