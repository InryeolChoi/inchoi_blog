package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDraftSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name, change string
		want         int
	}{
		{"normal", "", 200},
		{"edited", "UPDATE notes SET body='new'", 409},
		{"deleted", "DELETE FROM notes", 409},
		{"concurrent", "UPDATE notes SET status='generated', generated_post_id=(SELECT min(id) FROM posts)", 409},
		{"link failure", "CREATE TRIGGER fail_link BEFORE UPDATE ON notes BEGIN SELECT RAISE(ABORT,'link failed'); END", 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &store{db: testDB(t)}
			now := time.Now().UTC()
			note, err := s.createNote("memo", "original", now)
			if err != nil {
				t.Fatal(err)
			}
			var before, after int
			count := func(dest *int) {
				if err := s.db.QueryRow("SELECT count(*) FROM posts").Scan(dest); err != nil {
					t.Fatal(err)
				}
			}
			count(&before)
			fakeOpenRouter(t, "# New draft\n\nGenerated text")
			reply := http.DefaultClient.Transport
			http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if tc.change != "" {
					if _, err := s.db.Exec(tc.change); err != nil {
						t.Fatal(err)
					}
				}
				return reply.RoundTrip(r)
			})
			post, err := s.generateNoteDraft(context.Background(), OpenRouterConfig{APIKey: testKey}, note.ID, now, nil)
			count(&after)
			if tc.want == 200 {
				if err != nil {
					t.Fatal(err)
				}
				got, err := s.noteByID(note.ID)
				if err != nil || got.GeneratedSlug == nil || *got.GeneratedSlug != post.Slug || post.Status != "draft" || after != before+1 {
					t.Fatalf("draft link: %+v, %v", got, err)
				}
				return
			}
			if after != before {
				t.Errorf("posts changed: %d -> %d", before, after)
			}
			if err == nil {
				t.Fatal("expected generation failure")
			}
			if code, _ := generateErrStatus(httptest.NewRequest("POST", "/", nil), err); code != tc.want {
				t.Fatalf("status %d: %v", code, err)
			}
		})
	}
}

// 다시 생성할 때도 앞서 만든 글은 보존하고 연결만 바꾼다.
func TestRegenerateNoteKeepsFirstDraft(t *testing.T) {
	s := &store{db: testDB(t)}
	now := time.Now().UTC()
	note, err := s.createNote("memo", "original", now)
	if err != nil {
		t.Fatal(err)
	}
	generate := func(title string) *PostDetail {
		fakeOpenRouter(t, "# "+title+"\n\ntext")
		p, err := s.generateNoteDraft(context.Background(), OpenRouterConfig{APIKey: testKey}, note.ID, now, nil)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	first := generate("First draft")
	second := generate("Second draft")
	got, err := s.noteByID(note.ID)
	if err != nil || got == nil || got.GeneratedSlug == nil || *got.GeneratedSlug != second.Slug {
		t.Fatalf("note=%+v err=%v", got, err)
	}
	old, err := s.postBySlug(first.Slug)
	if err != nil || old == nil || old.ID != first.ID || old.Body != first.Body || old.ID == second.ID {
		t.Fatalf("old=%+v err=%v", old, err)
	}
}
