package admin

import (
	"strings"
	"testing"
)

func TestDevToolingPaths(t *testing.T) {
	s := &store{db: testDB(t)}
	_, err := s.db.Exec(`INSERT INTO categories(id,parent_id,name,slug) VALUES
	(2,1,'tooling','tooling'),(3,1,'리눅스 & 쉘','리눅스-쉘'),(4,3,'CLI','cli'),(5,2,'클라우드','cloud')`)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.categories()
	if err != nil {
		t.Fatal(err)
	}
	stats, err := s.stats()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range stats.Cats {
		if r.ID == 2 && r.Children != 0 || r.ID == 3 && r.Children != 3 {
			t.Errorf("화면 경로와 하위 수 불일치: %+v", r)
		}
	}
	for _, id := range []int64{2, 3, 1} {
		if err := s.deleteCategory(id, false); err == nil || !strings.Contains(err.Error(), "통합 경로") {
			t.Fatalf("분류 %d 통합 해제 경고 누락: %v", id, err)
		}
	}
	for id, name := range map[int64]string{2: "tooling", 4: "CLI", 5: "클라우드"} {
		want := "개발 > 리눅스 & 쉘 > " + name
		var picker, data string
		for _, r := range rows {
			if r.ID == id && r.Depth == 2 {
				picker = r.Path
			}
		}
		for _, r := range stats.Cats {
			if r.ID == id {
				data = r.Path
			}
		}
		if picker != want || data != want {
			t.Errorf("분류 %d: %q / %q, 기대 %q", id, picker, data, want)
		}
	}
	var parent int64
	if err := s.db.QueryRow("SELECT parent_id FROM categories WHERE id=5").Scan(&parent); err != nil || parent != 2 {
		t.Fatalf("원래 분류가 변경됨: %d %v", parent, err)
	}
}
