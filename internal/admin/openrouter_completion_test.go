package admin

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestIncompleteDraftLeavesNoteAndPostsUnchanged(t *testing.T) {
	const piece = `data: {"choices":[{"delta":{"content":"# 초안\n\n일부"}}]}` + "\n\n"
	const done = "data: [DONE]\n\n"
	for _, tc := range []struct {
		name, response string
		stream         bool
	}{
		{"EOF", piece, true},
		{"broken chunk", piece + "data: {\n\n" + done, true},
		{"error", piece + `data: {"error":{"message":"private detail"}}` + "\n\n" + done, true},
		{"missing choices", piece + "data: {}\n\n" + done, true},
		{"length", piece + `data: {"choices":[{"finish_reason":"length"}]}` + "\n\n" + done, true},
		{"filtered", `{"choices":[{"message":{"content":"일부"},"finish_reason":"content_filter"}]}`, false},
		{"provider error", `{"error":{"message":"private detail"}}`, false},
		{"title only", `{"choices":[{"message":{"content":"# 제목"}}]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := New(testDB(t), nil, OpenRouterConfig{APIKey: testKey})
			if err != nil {
				t.Fatal(err)
			}
			note, err := s.store.createNote("글감", "메모", time.Now())
			if err != nil {
				t.Fatal(err)
			}
			count := func() int {
				var n int
				if err := s.store.db.QueryRow("SELECT count(*) FROM posts").Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			before := count()
			old := http.DefaultClient
			http.DefaultClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.response))}, nil
			})}
			t.Cleanup(func() { http.DefaultClient = old })
			var progress func(int)
			if tc.stream {
				progress = func(int) {}
			}
			post, err := s.store.generateNoteDraft(context.Background(), s.openRouter, note.ID, time.Now(), progress)
			if err == nil || post != nil {
				t.Error("불완전한 응답으로 초안을 생성했다")
			}
			if err != nil && strings.Contains(err.Error(), "private detail") {
				t.Error("오류에 외부 응답이 노출됐다")
			}
			after, err := s.store.noteByID(note.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(after, note) || count() != before {
				t.Fatal("글감이나 글 목록이 바뀌었다")
			}
		})
	}
}

func TestOpenRouterCompletionLimits(t *testing.T) {
	const stop = "data: {\"choices\":[{\"finish_reason\":\"stop\"}]}\n\ndata: {\"choices\":[],\"usage\":{}}\n\ndata: [DONE]\n\n"
	chunk := func(text string) string { return `data: {"choices":[{"delta":{"content":"` + text + `"}}]}` + "\n\n" }
	stream := func(data string) (string, error) {
		text, _, err := readOpenRouterStream(context.Background(), strings.NewReader(data), time.Now(), func(int) {})
		return text, err
	}
	read := func(data string) (string, error) {
		return readOpenRouterJSON(context.Background(), &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(data))})
	}
	large := strings.Repeat("a", maxRouterText)
	if text, err := stream(chunk(large) + stop); err != nil || text != large {
		t.Fatalf("한도 내 스트림 실패 %v", err)
	}
	if text, err := stream(chunk(large) + chunk("가") + stop); err != errRouterTooLarge || text != "" {
		t.Fatalf("누적 스트림 크기 제한 실패 %v", err)
	}
	if _, err := read(`{"choices":[{"message":{"content":"` + large + `가"}}]}`); err != errRouterTooLarge {
		t.Fatalf("JSON 본문 크기 제한 실패 %v", err)
	}
	const valid = `{"choices":[{"message":{"content":"본문"},"finish_reason":"stop"}]}`
	if text, err := read(valid); err != nil || text != "본문" {
		t.Fatalf("정상 응답 실패 %v", err)
	}
	if _, err := read(valid + strings.Repeat(" ", maxRouterJSON-len(valid)) + "x"); err != errRouterTooLarge {
		t.Fatalf("JSON 잘림 감지 실패 %v", err)
	}
}
