package curation

// toolingSplitEdits는 Git(옛 tooling) 표지에서 `# 프로젝트 도구` 절을 걷는다.
// Github Action은 CI/CD로 옮겼고(PostMoves), 남는 Github Project는 빈 초안이다.
// 운영 DB에는 migrations/010_split_tooling.sql이 같은 손질을 한다.
var toolingSplitEdits = toolingSplitRemovals(
	"# 프로젝트 도구",
	"> 코딩 / 프로그래밍 프로젝트를 도와줄 수 있는 도구.",
	"[Github Project](/p/10e0901b-87f1-803b-8723-f1a10be11406)",
	"[Github Action](/p/10e0901b-87f1-8037-8450-e3f1c2e42f07)",
)

func toolingSplitRemovals(lines ...string) []BodyEdit {
	edits := make([]BodyEdit, 0, len(lines))
	for _, line := range lines {
		edits = append(edits, BodyEdit{
			NotionPageID: "f4eec29c-5cf9-4e3b-9b29-bf7f43bf413b",
			Remove:       line,
			Title:        "tooling",
			Why:          "CI/CD를 제 분류로 갈랐다",
		})
	}
	return edits
}
