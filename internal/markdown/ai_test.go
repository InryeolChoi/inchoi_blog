package markdown

import "testing"

func TestValidateAIContent(t *testing.T) {
	for _, body := range []string{
		"<div>블록</div>", "본문 <br> 계속", "[<b>자료</b>](https://example.org)",
		"[링크](javascript:example)", "![그림](data:text/html,example)", "<file:///example>",
		"[예][ref]\n\n[ref]: javascript:example", "[예](javascript&colon;example)",
	} {
		if err := ValidateAIContent(body); err == nil {
			t.Errorf("거절하지 않았다 %q", body)
		}
	}
	for _, body := range []string{
		"일반 [링크](/p/topic)와 ![그림](/img/example)", "[자료](https://example.org)",
		"`<b>`와 `[예](javascript:example)`", "```html\n<div>본문</div>\n```", "    <div>들여쓰기</div>",
		"$a < b$", ":::anim example",
	} {
		if err := ValidateAIContent(body); err != nil {
			t.Errorf("본문 %q 거절 %v", body, err)
		}
	}
}
