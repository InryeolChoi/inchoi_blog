# Blog Modernization 인수인계

[상위 이슈 #5](https://github.com/InryeolChoi/inchoi_blog/issues/5)와 [검증·PR 표](WORK_PROGRESS.md)를 함께 본다. 2026-12-25 KST 기준으로 main은 2d6cff7, 작업 브랜치는 모두 별도다. 운영 접속이나 데이터 변경은 없었다.

## 재개 위치

- 문서 브랜치 docs/issue-5-modernization, 통합 브랜치 test/issue-5-integration. 기능 통합 effb292에 브라우저 검사까지 합친 커밋은 1be1c8e다. 통합 브랜치는 검증용이다. 병합은 이슈별 PR에서 진행한다.
- 로컬은 /tmp/blog-m번호와 /tmp/blog-integration이다. 임시 경로는 재부팅 뒤 사라질 수 있다. git worktree list와 git status -sb부터 확인한다. 경로가 없으면 git fetch origin 후 해당 원격 브랜치의 새 작업 트리를 만든다. 미커밋 변경을 지우거나 기존 브랜치를 강제로 이동하지 않는다.
- 첫 확인은 실제 글을 수정하지 않고 임시 DB에 합성 글을 만들어 원문과 블록을 오가는 것이다. macOS에서는 Alt가 Option이다. Alt+위/아래로 이동, Alt+Shift+아래로 복제한다. 원문을 바꾸고 블록 모드로 돌아가면 블록 실행 취소 이력이 새로 시작한다. 원문 파일은 본문만 포함하고 기존 raw HTML을 허용하므로 신뢰하는 파일만 사용한다.

## 구조 검토와 결정

|영역|근거와 결정|
|---|---|
|편집·렌더링|internal/web은 조회와 Admin 링크, internal/admin은 편집과 저장, internal/markdown은 공개 렌더링을 맡는다. 중복 분할 API를 제거했다. 기존 ProseMirror와 Goldmark를 유지해 변환 비용을 피한다.|
|본문|DB의 Markdown 문자열과 전체 교체 PUT, rev를 유지한다. editor.js의 sourceId는 한 번 불러온 문서에서 원문 재사용을 위한 값이다. 영속 ID나 AI 식별자로 쓰지 않는다. 순서는 문서 순서다. 별도 블록 JSON·버전 컬럼·백필은 없다.|
|분류|categories는 주 탐색, parent_id와 형제 순서는 글 계층이다. tags·post_tags는 스키마에 있지만 관리 흐름에서는 쓰지 않는다. status와 visibility를 분리하고 series·project는 필요가 확인될 때까지 새 테이블을 보류한다. 기존 slug와 분류는 유지한다.|
|검색·성능|internal/admin/admin.go의 listLimit은 2000이다. store.listPosts는 분류를 JOIN하고 수정순으로 제한한다. 브라우저 필터는 그 밖의 행을 찾지 못한다. 001의 status·category·parent 인덱스와 실제 쿼리 계획을 비교한 뒤 페이지 나누기를 검토한다. N+1이나 운영 지연은 실측하지 않았다.|
|AI|openrouter.go의 SSE는 [DONE]을 요구하며 종료 사유가 있다면 stop만 허용한다. 글감 생성은 응답 후 조건부 연결과 draft 저장을 함께 커밋한다. 같은 slug 재생성은 409다. 기존 글 수정은 제안 → 적용 → 명시적 저장을 거친다. 선택 모드는 제목·요청·선택 원문을 외부에 전송하며 선택 외 본문을 보내지 않는다.|
|안전|AI 입력 지시와 참고 자료를 분리하고 출력의 HTML과 위험 링크를 Goldmark로 검사한다. 코드 예제는 보존한다. 기존 HTML을 포함한 전체 수정안도 거절될 수 있다. 단편 검사는 조합된 본문 전체의 안전을 보장하지 않는다. 임의 JS 실행 기능은 추가하지 않았다. 등록한 :::anim만 쓴다.|
|첨부와 복원|internal/filestore 파일은 DB 밖에 있다. 영상은 metadata만 미리 읽는다. /files와 /img URL은 글 권한과 독립적이다. deploy/verify-backup.sh는 DB integrity_check와 버킷 파일명 대조를 한다. 첨부 바이트 복원까지 검증한 결과는 없다.|

## 다음 작업

1. [#15](https://github.com/InryeolChoi/inchoi_blog/issues/15)에서 편집 이탈 경고, 복구와 이전 버전 보존을 다룬다. 계정·기기별 보존 범위를 합의하기 전에는 민감한 초안을 브라우저에 영구 저장하지 않는다. 복원은 최신 rev를 확인한 다음 새 저장으로 처리한다.
2. [#12](https://github.com/InryeolChoi/inchoi_blog/issues/12)는 메모·대상 독자·목표 → 작성자가 선택한 기존 글과 출처 → 목차 승인 → 초안 → 사실과 경험 검토 → 범위별 수정 → 작성자 승인 순으로 확장한다. 확인되지 않은 주장은 검토 항목에 남긴다. 현재는 원문 비교이고 줄 단위 diff, 작업 재개, 검색 도구, 근거와 토큰별 비용 기록은 남았다. 스타일 자료 공유 범위와 호출 예산은 작성자가 정한다.
3. [#13](https://github.com/InryeolChoi/inchoi_blog/issues/13)은 공유 첨부 권한·고아 보고·복원 표본 비용, [#14](https://github.com/InryeolChoi/inchoi_blog/issues/14)는 크기·정렬·캡션·PDF·재시도와 격리, [#16](https://github.com/InryeolChoi/inchoi_blog/issues/16)은 검색과 분류다. 전용 드래그 핸들, 실기기와 긴 문서 성능도 미검증이다.
4. main push는 자동 배포를 시작한다. 배포 승인 전에는 병합하지 않는다. 승인 후 [운영 원칙](docs/operations.md)과 [배포 절차](deploy/README.md)에 따라 백업·복원 검사 상태를 확인하고 바이너리만 배포한다. 추가 SQL은 없다. 문제 시 해당 PR을 역순 revert하고 다시 배포한다. 이전 바이너리를 자동 보관하지 않는다. DB 업로드로 되돌리지 않는다.

## 사용한 스킬과 역할

- Codex Lead는 GPT-6 계열이며 세부 모델 식별자는 표시되지 않았다. 공통 계약, 글감 트랜잭션, 원문과 선택 수정, 브라우저 검사, 통합과 GitHub를 맡았다. AI와 블록 구현은 GPT-6.3 Astra, 공개 편집 정리와 원문 리뷰는 GPT-6.2 Sol, 운영 조사·CI·분류 보존과 검증 리뷰는 GPT-6.1 Terra가 맡았다. 세 서브에이전트는 모두 medium으로 지정했다. 6.3 Sol은 모델 목록에 없었다.
- codebase-design은 조사팀과 Lead가 기존 저장·렌더링 경계를 재사용하는 데 적용했다. tdd는 글감·응답·공개 경로·분류·블록과 원문에서 실패를 먼저 확인하는 데 썼다. principle-prove-it-works는 로컬 산출물과 실제 GitHub 검사 결과를 구별하는 데 적용했다.
- code-review는 규칙과 요구사항을 구분했다. #9는 Terra와 Astra가 별도로 검토했다. #10·#21은 가용 슬롯에 맞춰 Sol이 두 관점을 확인했다. 파일 크기, 빈 파일, 줄바꿈 손실과 캐시 재조회 검사를 보완했다. handoff는 중복 대신 링크를 사용했고 임시 폴더 저장 권고보다 사용자 지정 파일을 우선했다. 다음에도 tdd, code-review, codebase-design을 권한다.
- 사용량·비용·초기화 시각을 조회하는 도구는 없었다. 대리 작업 상태와 실행 오류를 확인했고 사용량 경고는 관찰하지 않았다. Claude Code 2.1.354의 비대화형 옵션과 로그인 상태를 확인했다. 인계 조건이 발생하지 않아 모델 호출이나 별도 실행 로그는 없다.
