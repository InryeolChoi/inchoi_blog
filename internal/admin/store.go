package admin

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/inryeol/blog/internal/curation"
	"github.com/inryeol/blog/internal/db"
	"github.com/inryeol/blog/internal/importer"
)

// store는 admin이 보는 DB다.
//
// **internal/web의 store와 일부러 따로 둔다.** 공개 쪽은 draft를 어디에서도
// 안 보여주는 것이 규칙이고(notHidden), admin은 반대로 **draft가 주인공**이다.
// 같은 조회를 플래그로 갈라 쓰면 언젠가 공개 쪽에 draft가 샌다 — 두 개의 다른
// 시선이지 한 조회의 옵션이 아니다.
type store struct{ db *sql.DB }

// PostRow는 목록에 한 줄로 찍을 글이다. 본문은 안 싣는다 — 1,356편의 본문을
// 다 실으면 목록 한 번에 수십 MB가 나간다.
type PostRow struct {
	ID     int64  `json:"id"`
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Status string `json:"status"`
	// Visibility는 누가 볼 수 있나다(migrations/007). status와 축이 다르다 —
	// 이건 "어디까지 썼나"가 아니라 "허용된 계정만 볼 것인가"다.
	Visibility string     `json:"visibility"`
	Category   string     `json:"category"`
	BodyBytes  int        `json:"bodyBytes"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	CreatedAt  *time.Time `json:"createdAt"`
}

// PostDetail은 편집 폼을 채울 글 하나다.
//
// 목록에 없는 것들이 여기 다 있어야 한다. 글 하나를 실제로 고치려면 본문만으로
// 부족하다 — 어느 분류에 붙어 있고, 어느 글의 자식이고, 형제 사이 몇 번째인지가
// 전부 posts의 다른 칸에 있다.
type PostDetail struct {
	PostRow
	Body string `json:"body"`

	// Rev는 **덮어쓰기 사고를 막는 표**다. 불러올 때 준 값을 저장할 때 그대로
	// 돌려받아, DB의 지금 값과 다르면 거절한다. 두 탭에서 같은 글을 열어
	// 각각 저장하면 나중 것이 앞의 것을 통째로 지우는데, 그게 조용히 일어난다.
	//
	// updated_at을 **글자 그대로** 쓴다. time.Time으로 오가면 JSON 왕복에서
	// 정밀도가 깎여 멀쩡한 저장이 거절당한다.
	Rev string `json:"rev"`

	// Source는 이 글이 어디서 왔는지다. notion이면 재이관이 본문을 덮으므로
	// 화면이 경고를 띄운다.
	Source       string  `json:"source"`
	NotionPageID *string `json:"notionPageId"`
	// Managed는 사람이 정한 예외(internal/curation)가 이 글의 제목·날짜·순서나
	// 본문을 관리하고 있는지다. 그렇다면 여기서 고쳐도 다음 재이관이 되돌린다.
	Managed bool `json:"managed"`

	CategoryID *int64 `json:"categoryId"`
	ParentID   *int64 `json:"parentId"`
	// ParentSlug는 부모 글의 slug다. 폼이 id가 아니라 이걸 주고받는다 —
	// 사람이 알아볼 수 있는 값이어야 잘못 붙였을 때 눈에 띈다.
	ParentSlug  string `json:"parentSlug"`
	ParentTitle string `json:"parentTitle"`
	SortOrder   int    `json:"sortOrder"`
	// SortOrderManual은 **이 순서를 사람이 정했는지**다(migrations/005).
	// 거짓이면 공개 화면이 sort_order를 안 본다 — 이관이 채운 값은
	// created_time 순위라 못 믿기 때문이다(web.sortPosts). 그래서 편집기에서
	// 순서를 적는 것만으로는 화면이 안 바뀌고, 이 칸까지 켜야 바뀐다.
	SortOrderManual bool `json:"sortOrderManual"`

	PublishedAt *time.Time `json:"publishedAt"`
}

// CategoryRow는 메타 패널의 분류 선택지 하나다.
type CategoryRow struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Depth int    `json:"depth"`
	Path  string `json:"path"`
}

// Statuses는 status가 가질 수 있는 값이다. 스키마의 CHECK과 같아야 한다.
//
//	draft    아직 안 쓴 자리      — 공개 서버에서 숨긴다
//	unlisted 아카이브 본문        — 보인다
//	published 골라 앞에 세운 글   — 보인다 (+ 나중에 홈에)
var Statuses = []string{"draft", "unlisted", "published"}

// Visibilities는 visibility가 가질 수 있는 값이다.
//
//	public  누구나 본다 (기본값)
//	private **허용된 GitHub 계정으로 로그인해야 보인다**
//
// 스키마에 CHECK이 없다(migrations/007). 값이 늘어날 수 있는 칸이라 검증은
// 여기서 한다 — `posts.source`와 같은 판단이다.
var Visibilities = []string{"public", "private"}

// validVisibility는 사람이 보낸 값이 표에 있는지 본다. **모르는 값은 거절한다** —
// 오타 하나가 `visibility = "prvate"`로 들어가면 그 글은 비공개가 아니라
// **아무 조건에도 안 걸리는 공개 글**이 된다.
func validVisibility(v string) bool {
	for _, ok := range Visibilities {
		if v == ok {
			return true
		}
	}
	return false
}

func nullTime(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

// listPosts는 글 전체를 최근 수정순으로 돌려준다.
//
// 이번 단계는 뼈대라 검색도 필터도 페이지 나누기도 없다. 다만 **limit은 건다** —
// 1,356행을 한 번에 JSON으로 말면 브라우저가 목록을 그리기 전에 멈춘다.
func (s *store) listPosts(limit int) ([]PostRow, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.slug, p.title, p.status, p.visibility,
		       coalesce(c.name, ''), length(p.body),
		       p.updated_at, p.original_created_at
		FROM posts p
		LEFT JOIN categories c ON c.id = p.category_id
		ORDER BY p.updated_at DESC, p.id DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []PostRow{} // nil이면 JSON이 null이 된다. 빈 목록은 []여야 한다.
	for rows.Next() {
		var p PostRow
		var updated, created sql.NullTime
		if err := rows.Scan(&p.ID, &p.Slug, &p.Title, &p.Status, &p.Visibility,
			&p.Category, &p.BodyBytes, &updated, &created); err != nil {
			return nil, err
		}
		p.UpdatedAt, p.CreatedAt = nullTime(updated), nullTime(created)
		out = append(out, p)
	}
	return out, rows.Err()
}

// postBySlug는 편집할 글 하나를 본문까지 가져온다. 없으면 (nil, nil)이다.
func (s *store) postBySlug(slug string) (*PostDetail, error) {
	var p PostDetail
	var updated, created, published sql.NullTime
	var notionID sql.NullString
	var categoryID, parentID sql.NullInt64
	err := s.db.QueryRow(`
		SELECT p.id, p.slug, p.title, p.status, p.visibility,
		       coalesce(c.name, ''), length(p.body),
		       p.updated_at, p.original_created_at, p.body,
		       cast(p.updated_at AS TEXT),
		       p.source, p.notion_page_id,
		       p.category_id, p.parent_id, p.sort_order, p.sort_order_manual, p.published_at,
		       coalesce(pp.slug, ''), coalesce(pp.title, '')
		FROM posts p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN posts pp ON pp.id = p.parent_id
		WHERE p.slug = ?`, slug).
		Scan(&p.ID, &p.Slug, &p.Title, &p.Status, &p.Visibility,
			&p.Category, &p.BodyBytes, &updated, &created, &p.Body,
			&p.Rev, &p.Source, &notionID,
			&categoryID, &parentID, &p.SortOrder, &p.SortOrderManual, &published,
			&p.ParentSlug, &p.ParentTitle)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.UpdatedAt, p.CreatedAt = nullTime(updated), nullTime(created)
	p.PublishedAt = nullTime(published)
	if notionID.Valid {
		p.NotionPageID = &notionID.String
		p.Managed = curationManages(notionID.String)
	}
	if categoryID.Valid {
		p.CategoryID = &categoryID.Int64
	}
	if parentID.Valid {
		p.ParentID = &parentID.Int64
	}
	return &p, nil
}

// curationManages는 사람이 정한 예외가 이 글을 관리하고 있는지다.
//
// **여기 걸린 글은 admin에서 고쳐도 다음 `import -db`가 되돌린다.** 제목·날짜·
// 순서는 curation의 표가 이기고 본문은 변환 결과가 통째로 덮는다. 화면이
// 그걸 미리 말해줘야 한다 — 저장은 되는데 다음 이관에 사라지는 것이
// 가장 나쁜 결과다.
func curationManages(pageID string) bool {
	if _, ok := curation.PostMetadataByID()[pageID]; ok {
		return true
	}
	if _, ok := curation.PostTitleByID()[pageID]; ok {
		return true
	}
	for _, e := range curation.BodyEdits {
		if e.NotionPageID == pageID {
			return true
		}
	}
	for _, a := range curation.BodyAppends {
		if a.NotionPageID == pageID {
			return true
		}
	}
	return false
}

// categories는 메타 패널이 쓸 분류 목록이다. 87개뿐이라 전부 읽어 Go에서
// 경로를 만든다 — web.NavTree가 한 번의 조회로 트리를 그리는 것과 같다.
func (s *store) categories() ([]CategoryRow, error) {
	rows, err := s.db.Query(db.NavigationCTE + `SELECT id, name, slug, parent_id, sort_order FROM nav_categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type node struct {
		row    CategoryRow
		parent sql.NullInt64
		order  int
	}
	byID := map[int64]*node{}
	var all []*node
	for rows.Next() {
		n := &node{}
		if err := rows.Scan(&n.row.ID, &n.row.Name, &n.row.Slug, &n.parent, &n.order); err != nil {
			return nil, err
		}
		byID[n.row.ID] = n
		all = append(all, n)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 경로는 이름을 위로 거슬러 이어붙인다. 깊이가 3으로 막혀 있으므로
	// (마이그레이션 002의 트리거) 여기서 도는 일은 없지만, 그래도 횟수를 센다 —
	// 트리거가 지키는 것을 코드가 믿고 도는 자리를 만들지 않는다.
	for _, n := range all {
		path, cur, depth := n.row.Name, n, 0
		for cur.parent.Valid && depth < 8 {
			p, ok := byID[cur.parent.Int64]
			if !ok {
				break
			}
			path, cur, depth = p.row.Name+" > "+path, p, depth+1
		}
		n.row.Depth, n.row.Path = depth, path
	}

	out := make([]CategoryRow, 0, len(all))
	for _, n := range all {
		out = append(out, n.row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// createCategory는 분류 하나를 만들고 (경로까지 채운) 그 행을 돌려준다.
//
// **부모가 있으면 먼저 있는지 본다.** 없는 id를 그냥 넣으면 FK가 막긴 하지만
// 그 오류 글자는 사람이 읽을 말이 아니다. slug는 이름에서 만들고, 이미 쓰는
// slug면 사람이 고칠 수 있는 잘못으로 돌려준다(글 slug가 겹칠 때와 같은 판단).
func (s *store) createCategory(name string, parentID *int64) (*CategoryRow, error) {
	slug := importer.Slugify(name)
	if slug == "" {
		return nil, bad("분류 이름 %q에서 slug를 만들지 못했다", name)
	}

	if parentID != nil {
		var n int
		if err := s.db.QueryRow(`SELECT count(*) FROM categories WHERE id = ?`, *parentID).Scan(&n); err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, bad("부모 분류가 없다 (id=%d)", *parentID)
		}
	}

	res, err := s.db.Exec(`INSERT INTO categories (parent_id, name, slug, sort_order) VALUES (?, ?, ?, 0)`,
		parentID, name, slug)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "UNIQUE") && strings.Contains(msg, "categories.slug"):
			return nil, bad("그 이름의 분류가 이미 있다 (slug %q)", slug)
		case strings.Contains(msg, "최대 3단계까지만 허용"):
			return nil, bad("분류는 3단계까지만 만들 수 있다. 이 부모 밑에는 못 넣는다")
		default:
			return nil, err
		}
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	cats, err := s.categories()
	if err != nil {
		return nil, err
	}
	for i := range cats {
		if cats[i].ID == id {
			return &cats[i], nil
		}
	}
	return nil, fmt.Errorf("분류를 만들었는데 (id=%d) 다시 찾지 못했다", id)
}

// renameCategory는 기존 URL과 글의 분류 연결을 유지하고 표시 이름만 바꾼다.
func (s *store) renameCategory(ctx context.Context, id int64, name string) error {
	return s.db.QueryRowContext(ctx, `UPDATE categories SET name = ? WHERE id = ? RETURNING id`,
		name, id).Scan(&id)
}

// deleteCategory는 분류 하나를 지운다.
//
// **비어 있지 않으면 기본은 경고만 하고 멈춘다.** force가 거짓인데 글이나
// 하위 분류가 있으면 그 수를 담은 badInput을 돌려준다 — 화면이 이 문구로
// "그래도 지울까?" 확인을 띄우고, 사람이 그러겠다고 하면 force=true로 다시
// 부른다.
//
// **force일 때 무엇이 되나.** 글은 카테고리를 지우면 FK의 ON DELETE SET
// NULL로 자동으로 무분류가 된다(migrations/001). 하위 분류는 parent_id가
// ON DELETE RESTRICT라 그대로 두면 DB가 삭제를 막으므로, 먼저 부모를 지우기
// 전에 parent_id를 비워 최상위로 올린다 — 트리가 끊기는 대신 한 단계 위로
// 올라온다.
func (s *store) deleteCategory(id int64, force bool) error {
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM categories WHERE id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return bad("그런 분류가 없다 (id=%d)", id)
	}

	var posts, children int
	if err := s.db.QueryRow(`SELECT count(*) FROM posts WHERE category_id = ?`, id).Scan(&posts); err != nil {
		return err
	}
	if err := s.db.QueryRow(`SELECT count(*) FROM categories WHERE parent_id = ?`, id).Scan(&children); err != nil {
		return err
	}

	// 통합 분류 하나를 지우면 실제 자식이 없어도 공개 경로와 옛 링크가 바뀐다.
	if !force {
		var breaksNavigation bool
		if err := s.db.QueryRow(db.NavigationCTE+`
			SELECT EXISTS (SELECT 1 FROM dev_tools WHERE ? IN (dev_id, linux_id, tooling_id))`, id).Scan(&breaksNavigation); err != nil {
			return err
		}
		if breaksNavigation {
			return bad("리눅스와 tooling의 통합 경로와 옛 주소 연결이 해제된다. 직속 글 %d편은 무분류가 되고 원본 하위 분류 %d개는 최상위로 올라간다. 그래도 지울까?", posts, children)
		}
	}
	if !force && (posts > 0 || children > 0) {
		switch {
		case posts > 0 && children > 0:
			return bad("이 분류에 글이 %d편, 하위 분류가 %d개 있다. 지우면 글은 무분류가 되고 하위 분류는 최상위로 올라간다. 그래도 지울까?", posts, children)
		case posts > 0:
			return bad("이 분류에 글이 %d편 있다. 지우면 그 글들이 무분류가 된다. 그래도 지울까?", posts)
		default:
			return bad("이 분류 밑에 하위 분류가 %d개 있다. 지우면 하위 분류가 최상위로 올라간다. 그래도 지울까?", children)
		}
	}

	if children > 0 {
		if _, err := s.db.Exec(`UPDATE categories SET parent_id = NULL WHERE parent_id = ?`, id); err != nil {
			return err
		}
	}
	if _, err := s.db.Exec(`DELETE FROM categories WHERE id = ?`, id); err != nil {
		return err
	}
	return nil
}

// counts는 status별 글 수다. 목록 머리에 찍어서 지금 무엇이 얼마나 있는지 보인다.
func (s *store) counts() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT status, count(*) FROM posts GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for _, st := range Statuses {
		out[st] = 0
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[st] = n
	}
	return out, rows.Err()
}
