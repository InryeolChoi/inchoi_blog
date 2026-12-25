# Blog Modernization 검증과 병합 순서

[상위 이슈](https://github.com/InryeolChoi/inchoi_blog/issues/5) · 기준 2d6cff7 · 기능 통합 effb292 · 2026-12-25 KST. 아래 PR의 커밋을 통합 PR에 포함했다. 운영 배포는 별도다. 최신 상태는 gh pr list와 git worktree list로 대조한다.

|이슈|PR|브랜치|검증한 변경|
|---|---|---|---|
|[#8](https://github.com/InryeolChoi/inchoi_blog/issues/8)|[#17](https://github.com/InryeolChoi/inchoi_blog/pull/17)|test/issue-8-pr-ci|PR에서 배포 권한 없이 Go 회귀 검사 실행|
|[#7](https://github.com/InryeolChoi/inchoi_blog/issues/7)|[#18](https://github.com/InryeolChoi/inchoi_blog/pull/18)|fix/issue-7-ai-stream|AI 응답이 잘리거나 손상되면 초안 저장 중단|
|[#9](https://github.com/InryeolChoi/inchoi_blog/issues/9)|[#19](https://github.com/InryeolChoi/inchoi_blog/pull/19)|fix/issue-9-note-transaction|글감 변경 충돌을 감지하고 초안과 연결을 원자적으로 저장|
|[#20](https://github.com/InryeolChoi/inchoi_blog/issues/20)|[#23](https://github.com/InryeolChoi/inchoi_blog/pull/23)|fix/issue-20-category-preserve|분류 조회 실패 시 기존 글 분류 보존|
|[#10](https://github.com/InryeolChoi/inchoi_blog/issues/10)|[#24](https://github.com/InryeolChoi/inchoi_blog/pull/24)|feat/issue-10-markdown|Admin에서 Markdown 원문 편집과 파일 가져오기·내보내기 지원|
|[#6](https://github.com/InryeolChoi/inchoi_blog/issues/6)|[#25](https://github.com/InryeolChoi/inchoi_blog/pull/25)|refactor/issue-6-admin-only|공개 글과 분류의 쓰기 기능을 Admin으로 통합|
|[#11](https://github.com/InryeolChoi/inchoi_blog/issues/11)|[#26](https://github.com/InryeolChoi/inchoi_blog/pull/26)|feat/issue-11-block-actions|Admin 블록 이동·복제·삭제와 키보드 실행 취소|
|[#22](https://github.com/InryeolChoi/inchoi_blog/issues/22)|[#27](https://github.com/InryeolChoi/inchoi_blog/pull/27)|fix/issue-22-ai-content|AI 요청에서 자료와 지시 분리 및 생성 본문 검증|
|[#21](https://github.com/InryeolChoi/inchoi_blog/issues/21)|[#28](https://github.com/InryeolChoi/inchoi_blog/pull/28)|feat/issue-21-ai-selection|원문에서 선택한 부분만 AI 수정 요청|
|[#29](https://github.com/InryeolChoi/inchoi_blog/issues/29)|[#30](https://github.com/InryeolChoi/inchoi_blog/pull/30)|test/issue-29-browser|임시 서버 브라우저 검사|

1차 통합 [#32](https://github.com/InryeolChoi/inchoi_blog/pull/32)는 09b7ab7로 main에 병합됐다. #27은 #18, #28은 #24를 기반으로 작성했다. 통합 PR에 원본 커밋을 모두 포함해 선행 관계를 유지했다. #30 검사는 전체 기능을 포함한 바이너리에서 실행한다. 1차 병합은 자동 배포를 생략했다. 이후 main 푸시는 기존대로 배포를 시작한다.

## 후속 분류 수정

|이슈|PR|브랜치와 커밋|검증한 변경|
|---|---|---|---|
|[#33](https://github.com/InryeolChoi/inchoi_blog/issues/33)|[#35](https://github.com/InryeolChoi/inchoi_blog/pull/35)|fix/issue-33-network-order · 0d83809|장·절과 상태 코드 순서, 형제 순서, 비공개 제외|
|[#34](https://github.com/InryeolChoi/inchoi_blog/issues/34)|[#36](https://github.com/InryeolChoi/inchoi_blog/pull/36)|feat/issue-34-tooling · 36d9735|tooling 통합 경로, 표지·글 수, 옛 주소, Admin 삭제 경고|

[통합 PR #37](https://github.com/InryeolChoi/inchoi_blog/pull/37)은 9ac1e9f로 [배포](https://github.com/InryeolChoi/inchoi_blog/actions/runs/51703267698)됐다. 공개 편집기 제거와 네트워크 세 갈래의 번호순을 운영에서 확인했다.

[#38](https://github.com/InryeolChoi/inchoi_blog/issues/38)의 fix/issue-38-linux-root에서 분류 방향을 바로잡았다. 2026-12-24 백업의 격리 사본에서 375·1280px 라이트·다크로 리눅스 & 쉘 카드와 본문 세 목록, tooling·클라우드 링크, 이전 주소의 상대 링크 기준을 확인했다. 마이그레이션은 없다. 이전 바이너리로 돌아가면 tooling이 다시 상위에 나타난다.

## 실제 검증

- Go 1.27.5 darwin/arm64. 초기 제한 환경에서는 httptest 바인딩이 거절됐다. loopback 허용 환경에서 기준과 통합본 모두 통과했다. 통합본은 테스트 있는 12개 패키지 통과, go vet와 CGO 없는 빌드 통과, admin·web·markdown race 통과. #17은 GitHub Actions check도 통과했다. 나머지 PR의 개별 원격 CI 통과를 뜻하지 않는다.
- 임시 SQLite에서 글감 수정·삭제·다른 생성·연결 트리거 실패를 주입했다. 수정 전 네 경우 모두 글 수가 2에서 3으로 늘었다. 수정 후 정상 생성만 연결되고 이전 글은 보존된다. 실제 동시 사용자 부하 측정은 하지 않았다.
- AI 응답 손상·잘림·한도·외부 오류 문구와 HTML 출력 거절을 모의 전송으로 확인했다. 기존 렌더링, 첨부 저장·서빙, private·draft와 CSRF, 등록 애니메이션 테스트도 포함한다. 실서비스 OAuth·모델 품질·버킷 복구·전체 이관 원문 비교는 범위 밖이다.
- Chromium에서 375/1280px × 라이트/다크 × 네 시나리오 통과. 원문 가져오기 취소·빈 파일·직렬화 용량·CRLF 내보내기·저장 충돌, 블록 이동·복제·실행 취소·다시 실행, 선택 수정 전송·거절·승인·작업 중 편집, 공개 링크·분류 실패와 해제를 확인했다. 기존 코드에서 503 후 제목만 고치면 categoryId가 1에서 null로 바뀌었다. macOS의 실행 취소는 ⌘Z다. 실제 터치 기기와 다른 엔진은 확인하지 않았다.

## 재검증

통합 작업 트리에서 다음을 실행한다. 브라우저 검사는 DOM 선택과 다운로드를 확인하기 위해 별도 설치된 Playwright와 Chromium을 사용한다. Node 모듈 검색 경로 밖이면 PLAYWRIGHT_PATH에 playwright 패키지의 절대 경로를 지정한다. 앱과 CI에 npm 단계를 추가하지 않는다.

```sh
go test -count=1 ./...
go vet ./...
go test -race ./internal/admin ./internal/web ./internal/markdown
CGO_ENABLED=0 go build -o /tmp/blog-check ./cmd/blog
node scripts/admin-browser.cjs /tmp/blog-check
git diff --check 2d6cff7...HEAD
```

## 화면 자료

임시 예시 글로 촬영한 375px 화면이다. [공개 글](docs/review/public.png) · [블록 메뉴](docs/review/blocks.png) · [원문 편집](docs/review/source.png) · [AI 선택 검토](docs/review/selection.png).
