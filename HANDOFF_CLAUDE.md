# Claude Code 재개 안내

개인 기술 블로그를 장기 운영 가능한 CMS와 작성자 승인 중심의 AI 편집기로 개선한다. 먼저 AGENTS.md를 읽는다. CLAUDE.md는 같은 파일을 가리킨다. [현재 설계·담당·스킬](HANDOFF.md)과 [이슈·PR·검증 명령](WORK_PROGRESS.md)이 이 인계의 일부다. [Epic #5](https://github.com/InryeolChoi/inchoi_blog/issues/5)에서 변경된 상태를 대조한다.

1. git status -sb, git worktree list, gh pr list, gh issue list를 확인한다. 다른 에이전트가 같은 파일을 편집 중이면 중복 작업하지 않는다. 1차 main 병합은 09b7ab7이다. #33과 #34는 /tmp/blog-nav-integration의 test/issue-33-34-navigation에서 검증했다. #35·#36 및 통합 PR의 상태와 마지막 배포 SHA를 각각 확인한다.
2. Go 단일 바이너리와 SQLite Markdown, 공개 SSR과 Admin ProseMirror, OpenRouter 제안 후 작성자 승인 구조를 유지한다. 공개 편집 제거, 블록 이동·복제, 원문 파일, 분류 실패 보존, AI 생성·범위 검토, CI가 통합 PR에 포함됐다. Go 테스트·vet·빌드, 세 패키지 race, Chromium 16개 통과. 유료 모델·운영 환경은 검증하지 않았다.
3. 먼저 통합본의 개발 카드와 옛 주소 301, 네트워크 번호, 공개 편집기 제거를 격리 사본에서 재확인한다. 운영 배포를 추정하지 않는다. #12~#16은 닫힌 후속 후보이며 #15는 미저장 변경 복구다. 임시 DB에서 탭 이탈과 다중 편집 충돌을 재현하고 보존 정책을 먼저 정한다. #12의 근거 검토·작업 재개, #13 첨부 권한·백업, #14 미디어, #16 분류는 분리한다. 새 이슈가 필요하면 중복을 확인하고 이슈별 작업 트리와 PR로 관리한다.
4. main 직접 수정·병합·강제 푸시·운영 배포·운영 DB 변경·글/첨부 삭제·scripts/dump 수정·비밀 노출·유료 호출·권한 우회를 금지한다. 서버 시작부터 마이그레이션이 적용되므로 테스트 DB 경로를 명시한다. 스키마는 번호가 있는 새 SQL만 허용한다. rev, CSRF, 로그인, private·draft 경계와 원문을 지킨다. 미완료 PR은 Draft로 남긴다.
5. Claude의 독립 스킬 디렉터리에서 동일한 스킬은 확인되지 않았다. 사용 전 설치 여부를 다시 본다. codebase-design, tdd, code-review, handoff가 없다면 기존 경계 확인 → 실패 재현 → 최소 수정 → 독립 표준·요구 검토 → 검증 결과 기록 순서를 수동으로 따른다. 인증과 구독은 변경하지 않는다.
