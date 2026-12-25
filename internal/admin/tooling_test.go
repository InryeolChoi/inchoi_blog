package admin

import "testing"

func TestDevToolingPaths(t *testing.T) {
	s := &store{db: testDB(t)}
	_, err := s.db.Exec(`INSERT INTO categories(id,parent_id,name,slug) VALUES
	(2,1,'tooling','tooling'),(3,1,'리눅스 & 쉘','리눅스-쉘'),(4,3,'CLI','cli')`)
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
	for id, name := range map[int64]string{3: "리눅스 & 쉘", 4: "CLI"} {
		want := "개발 > tooling > " + name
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
	if err := s.db.QueryRow("SELECT parent_id FROM categories WHERE id=4").Scan(&parent); err != nil || parent != 3 {
		t.Fatalf("원래 분류가 변경됨: %d %v", parent, err)
	}
}
