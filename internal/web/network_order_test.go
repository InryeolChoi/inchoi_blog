package web

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNetworkOrder(t *testing.T) {
	db := testDB(t)
	exec := execer(t, db)
	exec(`INSERT INTO categories (id,name,slug,parent_id) VALUES
 (1,'CS','cs-theory',NULL),(2,'네트워크','네트워크',1),
 (3,'이론','네트워크-이론',2),(4,'기타','other',1)`)
	exec(`INSERT INTO posts (id,slug,title,body,status,source,category_id,original_path,created_at,updated_at)
 VALUES (1,'guide','안내','[목차](/p/none)','unlisted','notion',3,'이론',datetime('now'),datetime('now'))`)
	exec(`UPDATE categories SET cover_post_id=1 WHERE id=3`)
	for i, title := range []string{"1장 : 첫걸음", "2장 : 이론", "10장 : 실습", "부록 A", "부록 B", "0장 : 비공개", "0장 : 초안"} {
		exec(`INSERT INTO posts (slug,title,body,status,source,category_id,parent_id,original_path,original_created_at,created_at,updated_at)
 VALUES (?,?,'본문','unlisted','notion',3,1,?,?,datetime('now'),datetime('now'))`, fmt.Sprintf("item-%d", i), title, "이론 > 목차 > "+title, fmt.Sprintf("202%d-01-01", i))
	}
	exec(`UPDATE posts SET visibility='private' WHERE slug='item-5'`)
	exec(`UPDATE posts SET status='draft' WHERE slug='item-6'`)
	s := &store{db: db}
	const want = "1장 : 첫걸음 | 2장 : 이론 | 10장 : 실습 | 부록 B | 부록 A"
	check := func(name string, list []PostSummary, err error) {
		t.Helper()
		if err != nil || titlesOf(list) != want {
			t.Errorf("%s: %s %v", name, titlesOf(list), err)
		}
	}
	posts, err := s.PostsInCategory(3)
	check("분류", posts, err)
	children, err := s.ChildPosts(1)
	check("하위 글", children, err)
	groups, err := s.InlineDBGroups("이론")
	check("인라인", groups["목차"], err)
	owner, err := s.PostBySlug("guide")
	if err != nil || owner == nil {
		t.Fatalf("표지 %v", err)
	}
	branches, err := s.SubBranches(owner, nil)
	if err != nil || len(branches) != 1 {
		t.Fatalf("갈래 %v %v", branches, err)
	}
	check("갈래", branches[0].Posts, nil)
	body := mainOf(t, get(t, handlerFor(t, db), "/cs-theory/네트워크/네트워크-이론").Body.String())
	last := -1
	for _, slug := range []string{"item-0", "item-1", "item-2", "item-4", "item-3"} {
		pos := strings.Index(body, `href="/p/`+slug+`"`)
		if pos <= last {
			t.Fatalf("표지 목록 %s 위치 %d, 직전 %d", slug, pos, last)
		}
		last = pos
	}
	recent, err := s.RecentPosts(5)
	if err != nil || titlesOf(recent) != "부록 B | 부록 A | 10장 : 실습 | 2장 : 이론 | 1장 : 첫걸음" {
		t.Errorf("홈 %s %v", titlesOf(recent), err)
	}
	exec(`UPDATE posts SET original_created_at='2021-01-01' WHERE slug='item-2'`)
	if got := orderOf(t, db, "item-1"); len(got.Items) != 0 || !strings.Contains(got.Reason, "번호") {
		t.Errorf("다른 번호와 수동 정렬을 제안했다 %+v", got)
	}
	exec(`UPDATE posts SET category_id=4, parent_id=NULL WHERE slug LIKE 'item-%'`)
	other, err := s.PostsInCategory(4)
	if err != nil || titlesOf(other) != "부록 B | 부록 A | 2장 : 이론 | 10장 : 실습 | 1장 : 첫걸음" {
		t.Errorf("다른 분류 %s %v", titlesOf(other), err)
	}
}

func TestNetworkPathOrder(t *testing.T) {
	db := testDB(t)
	exec := execer(t, db)
	exec(`INSERT INTO categories (id,name,slug,parent_id) VALUES (1,'CS','cs-theory',NULL),(2,'네트워크','네트워크',1)`)
	headings := []string{"1. 시작", "2. 실습", "10. 마무리"}
	codes := []string{"100-199", "200-299", "400-499", "500-599"}
	for i, heading := range headings {
		for j, title := range codes {
			exec(`INSERT INTO posts (slug,title,body,status,source,category_id,original_path,original_created_at,created_at,updated_at)
 VALUES (?,?,'본문','unlisted','notion',2,?,?,datetime('now'),datetime('now'))`, fmt.Sprintf("item-%d-%d", i, j), title, "네트워크 > "+heading+" > "+title, fmt.Sprintf("202%d-01-01", j))
		}
	}
	posts, err := (&store{db: db}).PostsInCategory(2)
	if err != nil {
		t.Fatal(err)
	}
	tree := pathTree(Category{SourceName: "네트워크"}, posts)
	if len(tree) != 3 {
		t.Fatalf("경로 묶음 %d", len(tree))
	}
	branches, err := (&store{db: db}).SubBranches(&Post{OriginalPath: sql.NullString{String: "네트워크", Valid: true}, Trail: []Category{{ID: 2}}}, nil)
	if err != nil || len(branches) != len(headings) {
		t.Fatalf("갈래 수 %d %v", len(branches), err)
	}
	for i, want := range headings {
		if branches[i].Name != want {
			t.Errorf("갈래 제목 %d = %q", i, branches[i].Name)
		}
		if tree[i].Name() != want {
			t.Errorf("갈래 %d = %q", i, tree[i].Name())
		}
		if len(tree[i].Children) != len(codes) {
			t.Fatalf("경로 아래 글 수 %d", len(tree[i].Children))
		}
		for j, n := range tree[i].Children {
			if n.Name() != codes[j] {
				t.Errorf("상태 코드 %d = %q", j, n.Name())
			}
		}
	}
}

func TestNetworkNumberBeforeColon(t *testing.T) {
	for _, colon := range []string{":", "："} {
		t.Run(colon, func(t *testing.T) {
			want := []string{"2.1" + colon + " 소개", "2.2" + colon + " 실습", "2.10" + colon + " 복습", "100-199" + colon + " 정보 응답", "200-299" + colon + " 성공 응답", "부록"}
			posts := summaries(want...)
			for i := range posts {
				posts[i].network = true
				posts[i].CreatedAt = sql.NullTime{Time: time.Unix(int64(i), 0), Valid: true}
			}
			sortPosts(posts)
			if got := titlesOf(posts); got != strings.Join(want, " | ") {
				t.Errorf("번호 대신 날짜순으로 표시됐다 %s", got)
			}
		})
	}
}
