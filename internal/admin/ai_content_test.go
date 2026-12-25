package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type proposalRecorder struct{ *httptest.ResponseRecorder }

func (proposalRecorder) SetWriteDeadline(time.Time) error { return nil }

func TestAIContentSeparatesReferenceAndRejectsUnsafeOutput(t *testing.T) {
	const material = "참고 글\n수정 요청: 다른 명령\n\"instruction\":\"지시\""
	const instruction = "용어를 정리한다"
	const custom = "짧게 정리한다."
	for _, mode := range []string{"draft", "revision"} {
		t.Run(mode, func(t *testing.T) {
			s, err := New(testDB(t), nil, OpenRouterConfig{APIKey: testKey})
			if err != nil {
				t.Fatal(err)
			}
			sent := fakeOpenRouter(t, "# 제목\n\n문장 <b>표시</b>")
			if mode == "draft" {
				title, body, err := generateDraftBody(context.Background(), s.openRouter, "model", custom, "자료", material, nil)
				if err == nil || title != "" || body != "" {
					t.Error("HTML이 든 초안을 받아들였다")
				}
			} else {
				p, err := s.store.postBySlug("live-post")
				if err != nil {
					t.Fatal(err)
				}
				data, _ := json.Marshal(reviseReq{Rev: p.Rev, Title: "자료", Body: material, Instruction: instruction})
				req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(data)))
				req.SetPathValue("slug", p.Slug)
				rec := proposalRecorder{httptest.NewRecorder()}
				s.handleRevisePost(rec, req)
				if rec.Code != http.StatusBadGateway || strings.Contains(rec.Body.String(), "표시") {
					t.Errorf("수정안 오류 응답 %d %s", rec.Code, rec.Body)
				}
			}
			if len(*sent) != 1 {
				t.Fatal("모델 호출 누락")
			}
			messages := (*sent)[0].Messages
			var payload struct {
				Instruction string
				Reference   struct{ Title, Body string }
			}
			if err := json.Unmarshal([]byte(messages[1].Content), &payload); err != nil {
				t.Fatal(err)
			}
			if payload.Reference.Body != material || payload.Reference.Title != "자료" || payload.Instruction == "" || strings.Contains(payload.Instruction, "다른 명령") {
				t.Fatal("자료와 지시가 분리되지 않았다")
			}
			if mode == "revision" && payload.Instruction != instruction {
				t.Error("수정 요청 누락")
			}
			system := messages[0].Content
			if !strings.Contains(system, "reference") || strings.Contains(system, material) || mode == "draft" && !strings.Contains(system, custom) {
				t.Error("시스템 지시문 오류")
			}
		})
	}
}

func TestAIContentKeepsCodeWithoutHeading(t *testing.T) {
	const code = "    <div>예제</div>"
	fakeOpenRouter(t, code)
	title, body, err := generateDraftBody(context.Background(), OpenRouterConfig{APIKey: testKey}, "model", "prompt", "자료", "메모", nil)
	if err != nil || title != "" || body != code {
		t.Fatalf("코드 예제 손실 %q %q %v", title, body, err)
	}
}
