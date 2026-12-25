// Package curation은 사람이 손으로 정한 분류 결정을 담는다.
//
// cmd/categorize는 original_path가 알려주는 것만 안다. 노션에서 어디에 뒀느냐와
// 블로그에서 어디에 두고 싶으냐가 다를 때가 있고, 그 차이를 여기 적어둔다.
//
// 두 도구가 같은 표를 봐야 한다:
//   - cmd/regroup이 이대로 DB를 고친다.
//   - cmd/categorize는 여기 있는 것을 자기 계획과 다르다고 트집잡지 않는다.
//     (categorize는 이미 있는 카테고리의 parent_id를 덮지 않지만, 검증은 따로다.)
//
// 표에서 빼면 다음 categorize 실행이 "경로와 다르다"고 실패한다. 되돌리려면
// regroup으로 제자리에 옮긴 뒤에 뺀다.
package curation

import (
	"fmt"
	"strings"
	"time"
)

// Move는 노션 2단계 카테고리를 경로가 정한 곳이 아닌 다른 분류 밑으로 옮긴 것이다.
type Move struct {
	// SourceName은 옮길 카테고리의 source_name이다.
	// 경로에서 온 이름이라 사람이 이름을 바꿔도 그대로다.
	SourceName string
	// ToSlug는 새 부모 카테고리의 slug다. 사람이 만든 최상위나 중간 분류를 가리킨다.
	ToSlug string
	Why    string
}

// 아래 열둘은 노션 최상위 "수학 & 통계" 밑에 한 덩어리로 있던 것을 사람이
// 이론·응용·머신러닝 세 갈래로 가른 결과다. 갈래는 노션에 없는 층이라
// `ToSlug`가 최상위가 아니라 **사람이 둔 중간 층**을 가리킨다.
//
// regroup이 이대로 옮기고, categorize는 이걸 "경로와 다르다"고 트집잡지 않는다.
var Moves = []Move{
	{SourceName: "선형대수", ToSlug: "수리통계-이론", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "최적화이론", ToSlug: "수리통계-이론", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "수리통계1", ToSlug: "수리통계-이론", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "수리통계2", ToSlug: "수리통계-이론", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "확률과정론", ToSlug: "수리통계-이론", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "이산수학", ToSlug: "수리통계-이론", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "탐색적 자료분석", ToSlug: "수리통계-응용", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "회귀분석", ToSlug: "수리통계-응용", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "다변량분석", ToSlug: "수리통계-응용", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "핸즈온 머신러닝 2", ToSlug: "머신러닝", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},
	{SourceName: "자연어처리 (1) : BERT와 GPT", ToSlug: "머신러닝", Why: "데이터 & 수리를 세 갈래로 가르면서 옮겼다"},

	// 웹 프로그래밍 77편을 서버 & API / 클라이언트 & UI 두 갈래로 갈랐다.
	// 배운 순서가 Django → Spring이고 HTML/CSS·React·로그인·웹소켓은 곁다리로
	// 붙어 있어서, 한 갈래 안에서는 무엇이 줄기인지 보이지 않았다.
	{SourceName: "Django", ToSlug: "서버-api", Why: "웹 프로그래밍을 두 갈래로 가르면서 옮겼다"},
	{SourceName: "Spring", ToSlug: "서버-api", Why: "웹 프로그래밍을 두 갈래로 가르면서 옮겼다"},
	{SourceName: "Node.js", ToSlug: "서버-api", Why: "웹 프로그래밍을 두 갈래로 가르면서 옮겼다"},
	{SourceName: "Javascript", ToSlug: "클라이언트-ui", Why: "웹 프로그래밍을 두 갈래로 가르면서 옮겼다"},
	{SourceName: "React", ToSlug: "클라이언트-ui", Why: "웹 프로그래밍을 두 갈래로 가르면서 옮겼다"},
	// 모바일은 개발 직속 5편짜리 갈래였다. Swift/UIKit도 결국 화면을 그리는
	// 쪽이라 클라이언트 밑으로 내린다 — 갈래 이름을 "프론트엔드"가 아니라
	// "클라이언트 & UI"로 둔 이유가 이것이다.
	{SourceName: "모바일 프로그래밍", ToSlug: "클라이언트-ui", Why: "웹 프론트와 모바일은 둘 다 화면을 그리는 쪽이라 한 갈래로 묶었다"},
	// 클라우드는 `가상화기술` 밑에 Docker와 나란히 있었는데, 그 열세 편은
	// 가상화가 아니라 **기계를 빌려 쓰는 절차**다(인스턴스 만들기, SSH 키,
	// 방화벽, code-server·RStudio 깔기). 개발 도구를 모아둔 tooling이 제자리다.
	// **부모가 노션에서 온 2단계 분류다** — regroup의 moveTarget 참고.
	{SourceName: "클라우드 탐구생활", ToSlug: "tooling", Why: "가상화가 아니라 기계를 빌려 쓰는 절차라 개발 도구 쪽이 맞다"},
}

// PostMove는 글 하나를 경로가 정한 곳이 아닌 다른 카테고리에 붙이는 것이다.
//
// categorize는 이걸 경로 처리보다 먼저 본다. 그래서 옮긴 글의 경로는 카테고리를
// 만드는 데 아예 쓰이지 않는다. 어떤 카테고리의 글이 전부 옮겨지면 그 카테고리는
// 계획에서 사라지고, DropCategories가 남은 빈 행을 지운다.
type PostMove struct {
	// NotionPageID는 옮길 글이다. posts의 멱등 키다.
	NotionPageID string
	// ToSlug는 붙일 카테고리의 slug다. 어느 층이든 상관없다.
	ToSlug string
	Title  string // 사람이 읽으라고 적어두는 것. 대조에 쓰지 않는다.
}

// PostMoves는 사람이 정한 글 이동이다. 왜 옮기는지는 묶음마다 적어둔다.
var PostMoves = []PostMove{
	// tooling을 Git과 CI/CD로 나눴다. CI/CD 갈래는 regroup의 topics가 만든다.
	{NotionPageID: "10e0901b-87f1-8037-8450-e3f1c2e42f07", ToSlug: "ci-cd", Title: "Github Action"},

	// 웹 프로그래밍 직속 글 열둘. 분류가 없어지므로 갈 곳을 정해준다.
	//
	// **입구 글 다섯은 같은 이름의 하위 분류로 내려보내고 그 분류의 표지로 삼는다**
	// (Covers). école 42에서 쓴 방법과 같다 — 안 그러면 `서버 & API` 화면에
	// `Django` 글과 `Django` 분류가 나란히 서서 같은 곳으로 가는 길이 두 벌이 된다.
	{NotionPageID: "6c8d3a3f-d398-4029-ab5c-92388eb194d1", ToSlug: "django", Title: "Django"},
	{NotionPageID: "4c00e9ea-5f92-4a36-b851-cd1c306aac52", ToSlug: "spring", Title: "Spring"},
	{NotionPageID: "b253d89d-0d82-459d-94a7-27a7dad05036", ToSlug: "node-js", Title: "Node.js"},
	{NotionPageID: "6f267d09-77fe-4cd9-aef5-2bdb47ba49de", ToSlug: "javascript", Title: "Javascript"},
	{NotionPageID: "4d9af5a1-cd10-419b-8c89-17a8b40a93f7", ToSlug: "react", Title: "React"},

	// 나머지 일곱은 제 분류가 없다. 성격대로 붙인다.
	// 로그인·인증과 웹소켓은 서버가 하는 일이다.
	{NotionPageID: "544a27a7-2c8e-42ff-9b37-59f86ebbdc69", ToSlug: "서버-api", Title: "Rest 프레임워크"},
	{NotionPageID: "9713e08a-f32b-4953-a827-9a55c241b667", ToSlug: "서버-api", Title: "쿠키와 세션"},
	{NotionPageID: "b1d6e4c4-d5ef-4f95-abc4-9bd87d471f94", ToSlug: "서버-api", Title: "인증과 인가"},
	{NotionPageID: "902c6a9a-059e-4fe8-ada0-e0b28152f780", ToSlug: "서버-api", Title: "OAuth 인증"},
	{NotionPageID: "2c7583ba-e6c0-41b7-9c4e-5d827f2a587d", ToSlug: "서버-api", Title: "2FA 인증"},
	{NotionPageID: "c329efdd-d626-43dc-a779-e292ecdec402", ToSlug: "서버-api", Title: "웹소켓이란?"},
	// HTML & CSS는 `클라이언트 & UI`에 직접 붙어 있었다. 그런데 그 화면은
	// 하위 분류 셋(Javascript·React·모바일)을 세워두고 **글은 이 한 편뿐**이라,
	// 갈래 목록 아래에 홀로 남은 줄이 어디에도 안 속한 것처럼 보였다.
	// 브라우저에서 도는 것을 다루는 갈래가 이미 Javascript라 거기로 내린다.
	{NotionPageID: "1e7119a0-53e2-4267-877b-b64f4fd434a3", ToSlug: "javascript", Title: "HTML & CSS"},

	// 자기소개 한 편은 `소개` 분류에 직접 붙인다.
	//
	// 노션 최상위 페이지 `최인렬 (Inryeol Choi)`가 categorize를 거치면 같은 이름의
	// 카테고리가 되는데, 그 밑에 남는 글은 이 자기소개 한 편뿐이다. 그러면 `소개`를
	// 눌렀을 때 본문이 펴지고 그 아래 "하위 분류"에 같은 글 한 건짜리 갈래가 또
	// 나온다 — 눌러도 같은 글로 되돌아오는 길이다. 글을 `소개`에 직접 붙이면
	// 표지 글이라 목록에서도 빠지고, 빈 껍데기가 된 카테고리는 DropCategories가 지운다.
	{NotionPageID: "1080901b-87f1-80d2-811a-eba467c2c160", ToSlug: "intro", Title: "최인렬 (Inryeol Choi)"},

	// 아래 6건은 노션에서 자기소개 페이지 밑 "프로젝트" 목록에 있던 껍데기다.
	// 본문이 0바이트고, 실제 내용은 école 42 밑의 별도 글에 있다. 그래도 지우지
	// 않는다(이 프로젝트는 글을 지우지 않는다). 과제 목록 링크 모음 성격이라
	// 프로젝트 최상위에 직접 붙인다.
	{NotionPageID: "f4847474-a809-47a4-a9a7-7db997b66bf1", ToSlug: "project", Title: "FT_IRC"},
	{NotionPageID: "ddd3c9db-d3e4-40f7-8878-8da7f5c9d1fd", ToSlug: "project", Title: "Inception"},
	{NotionPageID: "1080901b-87f1-80d6-82e2-c81d4d9b4401", ToSlug: "project", Title: "MiniShell"},
	{NotionPageID: "1080901b-87f1-800c-b1d5-f98d79010552", ToSlug: "project", Title: "PhiloSopher"},
	{NotionPageID: "5fd73f8a-648d-4b15-88be-c3612e0c3262", ToSlug: "project", Title: "Where42"},
	{NotionPageID: "e210fa33-6030-430e-8a7b-58d1026b1ba7", ToSlug: "project", Title: "심심조각"},

	// école 42 표지에는 아래 17편이 하위 분류의 입구처럼 적혀 있지만, 경로만 보면
	// école 42에 직접 붙는 글이라 같은 이름의 하위 분류와 화면에서 두 벌로 보였다.
	// 각 글을 제 하위 분류로 옮겨 표지로 쓴다(Covers 참고).
	{NotionPageID: "c7bcee75-28c5-4945-b5c3-f8e24e79e5e7", ToSlug: "c", Title: "C"},
	{NotionPageID: "5c84aeb4-c3d9-4341-a66b-acc71487be94", ToSlug: "cpp-part-1", Title: "Cpp part.1"},
	{NotionPageID: "0016e85a-614f-426c-ae62-f46427a7b719", ToSlug: "netpractice", Title: "Netpractice"},
	{NotionPageID: "5b239f6c-32bb-4a4a-921b-00db117abc3d", ToSlug: "shell", Title: "Shell"},
	{NotionPageID: "c4e6e521-2c48-460b-91d8-54d8452f2096", ToSlug: "born2beroot", Title: "born2beroot"},
	{NotionPageID: "92ab7921-feb3-4604-b9ce-171a3b8a4629", ToSlug: "cub3d", Title: "cub3D"},
	{NotionPageID: "90a0bf6c-e299-4158-8e13-d367d96298e5", ToSlug: "exam02", Title: "exam02"},
	{NotionPageID: "96b38479-74a3-4983-a9d9-c5530a9b94c8", ToSlug: "exam03", Title: "exam03"},
	{NotionPageID: "f6ceedec-0c40-4a30-8b97-05c05868e6f7", ToSlug: "fdf-fil-de-fer", Title: "fdf (fil de fer)"},
	{NotionPageID: "97c6e452-91e6-4c19-9769-802b6be9a982", ToSlug: "ft-irc-server", Title: "ft_irc (server)"},
	{NotionPageID: "62d53e5d-77fb-4a4e-b789-9a59ef3a70e4", ToSlug: "ft-printf", Title: "ft_printf"},
	{NotionPageID: "38315c40-5daf-4387-bae3-bde27387b43f", ToSlug: "get-next-line", Title: "get_next_line"},
	{NotionPageID: "4786e824-c744-4c32-8886-729e8e8c9bc6", ToSlug: "inception", Title: "inception"},
	{NotionPageID: "dcbbd10e-b50a-4a1d-8a4a-237426aa7249", ToSlug: "libft", Title: "libft"},
	{NotionPageID: "518ea6e1-306c-4cfa-8b3e-6ac182c16e14", ToSlug: "minishell", Title: "minishell"},
	{NotionPageID: "cdf4ecb8-ecdb-4cda-9dbc-d74722213449", ToSlug: "philosopher", Title: "philosopher"},
	{NotionPageID: "250631b1-6ac8-4e58-8dc2-eec4ecaca254", ToSlug: "pipex", Title: "pipex"},

	// 노션에서 `최적화이론 > 수업 : 통수 & 선계`에 섞여 있던 글 16편이다. 그중
	// 선형대수 11편만 선형대수로 옮기고, 선형계획·심플렉스·쌍대정리·라그랑주는
	// 최적화이론에 둔다. 최적화 표지의 옛 수업 묶음 링크 자체는 BodyEdits로 뺀다.
	//
	// `수학적 최적화`에는 같은 제목의 별도 draft가 일부 있지만 대부분 본문이
	// 0바이트인 껍데기다(노션에서 목차만 만들고 내용을 안 쓴 것). 내용이 있는 이
	// 선형대수 글은 선형대수로 옮기고, 내용 있는 최적화 글과 별도 draft는 모두
	// 최적화이론에 둔다 — 이 프로젝트는 글을 지우지 않는다.
	{NotionPageID: "2cb48833-6e6e-4b48-9f74-2855ef3c63db", ToSlug: "선형대수", Title: "고유값과 대각화"},
	{NotionPageID: "c520daf4-6db6-44cd-9767-d0f0c560caa2", ToSlug: "선형대수", Title: "내적공간"},
	{NotionPageID: "f69e826a-2112-4dbe-861d-8b61e0c136a5", ToSlug: "선형대수", Title: "벡터"},
	{NotionPageID: "8ef5464f-7a44-41c5-9850-f9804ff9cf2f", ToSlug: "선형대수", Title: "벡터공간"},
	{NotionPageID: "2275909f-ed86-40c7-ba47-198768145ded", ToSlug: "선형대수", Title: "선형변환"},
	{NotionPageID: "f77c0e4e-dd54-4a4a-9534-e9f8ca1846a8", ToSlug: "선형대수", Title: "특이값 분해"},
	{NotionPageID: "c76070b0-c71d-45ba-82d7-a542f7dbab89", ToSlug: "선형대수", Title: "피봇연산"},
	{NotionPageID: "5ef93000-4852-4af7-84cf-37c78b9b3774", ToSlug: "선형대수", Title: "피봇연산과 대각화"},
	{NotionPageID: "9e966d0e-e821-46e5-b5d4-64aae905748d", ToSlug: "선형대수", Title: "피봇연산과 역행렬"},
	{NotionPageID: "7555c053-d6d0-404c-9282-43b737a4c063", ToSlug: "선형대수", Title: "행렬"},
	{NotionPageID: "4e2f7f05-8d33-46bb-8285-833973dd7747", ToSlug: "선형대수", Title: "행렬식과 역행렬"},
	{NotionPageID: "404c96b3-e53c-4edb-88ee-8ef0f717ce79", ToSlug: "최적화이론", Title: "라그랑주 승수법"},
	{NotionPageID: "ad882859-b0f2-41d9-9552-c7c14cf0b559", ToSlug: "최적화이론", Title: "선형계획법"},
	{NotionPageID: "ff7a1343-68d1-4465-9df0-ea48a0a2565b", ToSlug: "최적화이론", Title: "심플렉스 알고리즘"},
	{NotionPageID: "e96b9abf-d1de-4790-8656-7ba4a57c4d89", ToSlug: "최적화이론", Title: "쌍대정리: 선형"},
	{NotionPageID: "eedb3add-e5e1-4b8a-a1d3-41bc80e00162", ToSlug: "최적화이론", Title: "심플렉스와 n분위수"},

	// 아래 열다섯 건은 노션 2단계 페이지의 **목차 글**이다. 사람이 "데이터 & 수리"를
	// 세 갈래로 가르면서 이 글들이 붙어 있던 중간층(`수학 & 통계`,
	// `머신러닝 & 딥러닝`)이 없어졌다. 각자 제 분류로 내려보낸다 — 분류를 누르면
	// 목록이 아니라 그 소개가 먼저 펴지게 하려는 것이다(Covers 참고).
	//
	// `데이터분석 기초 : R언어`와 `파이썬`은 대응하는 분류가 없어서 응용 갈래에
	// 직접 붙인다.
	{NotionPageID: "5d2a5e48-0d85-4fc5-94d3-280cbeef87ee", ToSlug: "data-math", Title: "수학 & 통계"},
	{NotionPageID: "ad1ef256-4567-4b9f-b57e-6f16486d0606", ToSlug: "선형대수", Title: "선형대수"},
	{NotionPageID: "660e3d79-427d-40f7-b98a-6f8be0a5f787", ToSlug: "최적화이론", Title: "최적화이론"},
	{NotionPageID: "0b6791d6-adfe-48d8-a91d-54e620d708c3", ToSlug: "이산수학", Title: "이산수학"},
	{NotionPageID: "7032b31f-d9ff-4365-83dc-b77ad8382d24", ToSlug: "수리통계1", Title: "수리통계1"},
	{NotionPageID: "59d18904-4ed5-4f0a-ba61-17ec86d9fc7b", ToSlug: "수리통계2", Title: "수리통계2"},
	{NotionPageID: "3280fbb3-019d-47dd-bc94-f1e433c99efc", ToSlug: "확률과정론", Title: "확률과정론"},
	{NotionPageID: "ab031d71-5474-4a03-bc3f-124391842de7", ToSlug: "탐색적-자료분석", Title: "탐색적 자료분석"},
	{NotionPageID: "7bb6bd36-9ad9-4ef8-8b2f-827080fad9f3", ToSlug: "회귀분석", Title: "회귀분석"},
	{NotionPageID: "cb02b6b8-6f29-479d-a791-25f1cd748b78", ToSlug: "다변량분석", Title: "다변량분석"},
	{NotionPageID: "79157a77-bc76-4b48-9aaa-370c95fc9658", ToSlug: "수리통계-응용", Title: "데이터분석 기초 : R언어"},
	{NotionPageID: "1ab1ecd4-d96b-4f1c-8c67-3e68cadca1c6", ToSlug: "수리통계-응용", Title: "데이터분석 기초 : 파이썬"},
	{NotionPageID: "226b7998-bd88-4892-88aa-1227dc89b5f0", ToSlug: "머신러닝-기초이론", Title: "핸즈온 머신러닝 2"},
	{NotionPageID: "86071a86-939b-49f0-8b73-b8a96a04afc1", ToSlug: "머신러닝", Title: "머신러닝 & 딥러닝"},
	// 백준·solved.ac 문제 104편을 알고리즘 갈래로 옮긴다. 노션에서 온
	// `단계별로 풀기 1~9 / 10~25 / 알고리즘 강의 / 기타`는 **푼 순서지 무엇을
	// 배웠나가 아니라서**, 어떤 문제를 어디서 찾을지에 아무 도움이 안 됐다.
	// 갈래는 regroup의 topics가 만든다(cmd/regroup/main.go).

	// 수학 & 정수론 21편
	{NotionPageID: "343073eb-2ca0-435b-aeef-07d31cbcc2a4", ToSlug: "bj-수학", Title: "1065번: 한수"},
	{NotionPageID: "34c60be2-c29f-4e07-8aed-6766d05434e1", ToSlug: "bj-수학", Title: "1193번: 분수찾기"},
	{NotionPageID: "273e48e2-4106-4fb7-b443-7085108942e7", ToSlug: "bj-수학", Title: "1712번: 손익분기점"},
	{NotionPageID: "f5cd548b-af18-4bd1-b0eb-6f34ee762ec8", ToSlug: "bj-수학", Title: "1929번: 소수 구하기 ★"},
	{NotionPageID: "080ad60a-4f5d-4cb2-9d2c-162472b347e0", ToSlug: "bj-수학", Title: "1978번: 소수 찾기"},
	{NotionPageID: "047f4d60-417e-4450-848d-3f265ab46cfa", ToSlug: "bj-수학", Title: "2004번: 조합 0의 갯수"},
	{NotionPageID: "2b123c28-4395-4e49-a4ac-c703f046e2f8", ToSlug: "bj-수학", Title: "2292번: 벌집"},
	{NotionPageID: "07d9b945-daa4-4427-b176-96caa72c816d", ToSlug: "bj-수학", Title: "2581번: 소수"},
	{NotionPageID: "5ad8d8a7-f18c-46a3-972f-e5dbac292962", ToSlug: "bj-수학", Title: "2740번: 행렬 곱셈"},
	{NotionPageID: "1d25094b-f5b5-44dc-ada2-769398a57c73", ToSlug: "bj-수학", Title: "2839번: 설탕 배달"},
	{NotionPageID: "7f894944-5007-4dbb-9748-ceeabbc87682", ToSlug: "bj-수학", Title: "2869번: 달팽이는 올라가고 싶다"},
	{NotionPageID: "bfb7e154-1cf6-4f7d-b031-311457f015e0", ToSlug: "bj-수학", Title: "2981번 : 검문"},
	{NotionPageID: "55ae66db-2997-446f-b482-cec559b70d2c", ToSlug: "bj-수학", Title: "4673번: 셀프 넘버"},
	{NotionPageID: "dcd20ac8-1eba-4b80-9cf7-bf812db74b04", ToSlug: "bj-수학", Title: "4948번: 베르트랑 공준 ★"},
	{NotionPageID: "2886bb21-7bd3-4a3e-961c-cc43f9d03719", ToSlug: "bj-수학", Title: "9020번: 골드바흐의 추측 ★"},
	{NotionPageID: "1aa7fba0-1c32-45ab-b4ee-e5a540f9859e", ToSlug: "bj-수학", Title: "10250번: ACM 호텔"},
	{NotionPageID: "9a9f1169-ad03-41b9-b668-956ce41a7994", ToSlug: "bj-수학", Title: "11005번: 진법 변환"},
	{NotionPageID: "cd5f5ca4-42c4-4615-98b2-8d2598820b4c", ToSlug: "bj-수학", Title: "11051 - 이항계수2"},
	{NotionPageID: "638d1bbe-9f56-41a2-a1e3-f7f2cdc8a611", ToSlug: "bj-수학", Title: "11401번: 이항계수 3"},
	{NotionPageID: "6dc7d75f-dba8-4eb7-bf94-ab2fa34bb74a", ToSlug: "bj-수학", Title: "11653번: 소인수분해"},
	{NotionPageID: "7e30eac9-c9d4-45b2-8ed5-b86664eb7149", ToSlug: "bj-수학", Title: "15596번: 정수 n개의 합"},

	// 문자열 14편
	{NotionPageID: "740cbe64-f7d8-418a-804a-ff4ca6c037ed", ToSlug: "bj-문자열", Title: "1152번: 단어의 갯수"},
	{NotionPageID: "1b4eb3c3-df26-425e-bd0d-5151e6bf7b52", ToSlug: "bj-문자열", Title: "1157번: 단어공부"},
	{NotionPageID: "493c974b-8231-491a-a8a7-5ed7cdbc279f", ToSlug: "bj-문자열", Title: "1316번: 그룹 단어 체커"},
	{NotionPageID: "b5f07590-ab28-4397-8efa-7cd7017a8efd", ToSlug: "bj-문자열", Title: "2675번: 문자열 반복"},
	{NotionPageID: "12fe3e6d-888c-43bf-b37d-32dcb85e6da3", ToSlug: "bj-문자열", Title: "2908번: 상수"},
	{NotionPageID: "479e4b93-2aa7-43ae-837f-2d18ccf3af88", ToSlug: "bj-문자열", Title: "2941번: 크로아티아 알파벳"},
	{NotionPageID: "ae616e5d-ceb5-4c39-8a89-03965eec8971", ToSlug: "bj-문자열", Title: "5525. IOIOI"},
	{NotionPageID: "0a5f5c14-9879-48de-a000-e5ec528913b1", ToSlug: "bj-문자열", Title: "5622번: 다이얼"},
	{NotionPageID: "e919d5c9-98ef-4e96-982f-a0e6a45976e0", ToSlug: "bj-문자열", Title: "9093번: 단어 뒤집기"},
	{NotionPageID: "474a15a2-01f3-47ef-8aa4-6acc85639b35", ToSlug: "bj-문자열", Title: "10718번: We love Kriii"},
	{NotionPageID: "35cf9470-87c0-4b8a-81d2-11bd8ad93170", ToSlug: "bj-문자열", Title: "10809번: 알파벳 찾기"},
	{NotionPageID: "126cc69b-4f17-48f0-a092-17a842c82980", ToSlug: "bj-문자열", Title: "11654번: 아스키코드"},
	{NotionPageID: "e3a60743-5ac3-4a5b-829f-eae0bcf6f02f", ToSlug: "bj-문자열", Title: "11720: 숫자의 합"},
	{NotionPageID: "fdfa9155-d46a-40cb-b332-f22d62b2a7ca", ToSlug: "bj-문자열", Title: "16139: 인간-컴퓨터 상호작용"},

	// 자료구조 12편
	{NotionPageID: "d4715eb0-33e1-4a13-a4c8-3807fa2bbf7f", ToSlug: "bj-자료구조", Title: "1620번: 나는야 포켓몬 마스터 이다솜"},
	{NotionPageID: "5dd861fc-8ee4-4403-8eb9-382a03506a2c", ToSlug: "bj-자료구조", Title: "1927번: 최소 힙"},
	{NotionPageID: "cf83f154-e4b7-4911-85b6-fcc91b935ef1", ToSlug: "bj-자료구조", Title: "7662. 이중 우선순위 큐"},
	{NotionPageID: "91eab84f-98d9-4053-84a1-bf2b03a53cb6", ToSlug: "bj-자료구조", Title: "9012번: 괄호"},
	{NotionPageID: "ca098252-f3c4-47b1-880b-a8dcdc9ef51b", ToSlug: "bj-자료구조", Title: "10828번: 스택"},
	{NotionPageID: "d6bef331-d3d5-472e-95a6-50ecc57a6a84", ToSlug: "bj-자료구조", Title: "10866번: 덱"},
	{NotionPageID: "4db62a58-7ff1-4b9c-a0ad-a253cd79fe55", ToSlug: "bj-자료구조", Title: "11279번: 최대 힙"},
	{NotionPageID: "dea3c9be-751a-4148-b48a-fb5b61a8d0df", ToSlug: "bj-자료구조", Title: "11286번: 절댓값 힙"},
	{NotionPageID: "18c0f92c-a431-4834-b2b7-fd08f298cd00", ToSlug: "bj-자료구조", Title: "11723 : 집합"},
	{NotionPageID: "4ecf99eb-34cb-49f2-bce5-0453aa27895c", ToSlug: "bj-자료구조", Title: "14425번: 문자열 집합"},
	{NotionPageID: "88e30ad2-732b-4280-97de-2d37e2a52145", ToSlug: "bj-자료구조", Title: "17219: 비밀번호 찾기"},
	{NotionPageID: "8b559be0-5d3b-4ff1-8fe3-99ebbed84415", ToSlug: "bj-자료구조", Title: "17298번: 오큰수"},

	// 그래프 탐색 13편
	{NotionPageID: "3b9f4b44-0cd1-449e-b7a5-df30c15c15d8", ToSlug: "bj-그래프-탐색", Title: "1012번 : 유기농 배추"},
	{NotionPageID: "5c416732-28d4-4700-a563-f6dc650f930a", ToSlug: "bj-그래프-탐색", Title: "1260번: DFS와 BFS"},
	{NotionPageID: "db7c7294-c748-4d05-af79-ef3ee94aecd2", ToSlug: "bj-그래프-탐색", Title: "1697번: 숨바꼭질"},
	{NotionPageID: "301eb8ed-7659-46d3-9735-9598400a3d04", ToSlug: "bj-그래프-탐색", Title: "2178번 : 미로 탐색"},
	{NotionPageID: "39eb82b7-9eff-44f1-9b89-7501412a3396", ToSlug: "bj-그래프-탐색", Title: "2606번: 바이러스 (1)"},
	{NotionPageID: "fe589456-79c9-47af-9a6f-ccf178f69e81", ToSlug: "bj-그래프-탐색", Title: "2667번 : 단지번호붙이기"},
	{NotionPageID: "5ec69f4e-c6d5-45d2-96c8-7c0787f7135d", ToSlug: "bj-그래프-탐색", Title: "7576번: 토마토"},
	{NotionPageID: "5a5fd66e-1ba4-47ea-9eba-bc28df675a94", ToSlug: "bj-그래프-탐색", Title: "11724번: 연결 요소의 갯수"},
	{NotionPageID: "576f7762-0339-4da2-af1d-ed9084ca1dd8", ToSlug: "bj-그래프-탐색", Title: "13023번: ABCDE"},
	{NotionPageID: "14432cf4-7afc-4497-9ecb-f3d4d131f1f7", ToSlug: "bj-그래프-탐색", Title: "24444번: 알고리즘 수업 - 너비 우선 탐색 1 (1)"},
	{NotionPageID: "9c61e683-0406-49b9-8331-5cf6262828da", ToSlug: "bj-그래프-탐색", Title: "24445번: 알고리즘 수업 - 너비 우선 탐색 2 (1)"},
	{NotionPageID: "56507c0c-756a-4ca8-ac0c-0bd88189f99b", ToSlug: "bj-그래프-탐색", Title: "24479번: 알고리즘 수업 - 깊이 우선 탐색 1 (1)"},
	{NotionPageID: "b727a1a0-4584-4bc3-8e11-8ef1c5207f8f", ToSlug: "bj-그래프-탐색", Title: "24480번: 알고리즘 수업 - 깊이 우선 탐색 2 (1)"},

	// 동적 계획법 10편
	{NotionPageID: "324d9a42-4414-4347-8ed9-25bea4d59baa", ToSlug: "bj-동적-계획법", Title: "1149번: RGB거리"},
	{NotionPageID: "d58da33b-6e40-444e-a819-18cd7bf70156", ToSlug: "bj-동적-계획법", Title: "1463번: 1로 만들기"},
	{NotionPageID: "579a5f7d-9ed0-4a1f-a3b2-308e26e525c7", ToSlug: "bj-동적-계획법", Title: "1912번: 연속합"},
	{NotionPageID: "c556894d-1b67-443d-95a4-b911a508cf9f", ToSlug: "bj-동적-계획법", Title: "2156번: 포도주 시식"},
	{NotionPageID: "7f5dd5f6-7aa7-460a-b7bf-ab8b7621fda3", ToSlug: "bj-동적-계획법", Title: "2579번: 계단 오르기"},
	{NotionPageID: "037847da-9b64-460c-87e6-7c00486846f7", ToSlug: "bj-동적-계획법", Title: "2775번: 부녀회장이 될테야"},
	{NotionPageID: "2e88f497-9a8a-4062-a4f2-dd1e60e22211", ToSlug: "bj-동적-계획법", Title: "9095번: 1,2,3 더하기"},
	{NotionPageID: "dfc1452d-ac45-47cd-8128-35daae8ea763", ToSlug: "bj-동적-계획법", Title: "10844번: 쉬운 계단 수"},
	{NotionPageID: "e29d13f6-0e49-40fe-a5ad-b34b2b705815", ToSlug: "bj-동적-계획법", Title: "11726번: 2 x N 타일링"},
	{NotionPageID: "2b124b70-ed68-44af-8162-ab8ed346ade5", ToSlug: "bj-동적-계획법", Title: "15988번: 1,2,3 더하기 3"},

	// 브루트포스 & 백트래킹 10편
	{NotionPageID: "deb4d179-1290-4ec5-847f-572729b90f91", ToSlug: "bj-브루트포스", Title: "1107번: 리모콘"},
	{NotionPageID: "888e14e6-6ed1-4187-979b-0b93d42e6164", ToSlug: "bj-브루트포스", Title: "1182번: 부분수열의 합"},
	{NotionPageID: "15ba8179-3c55-485f-b3eb-632e84e12d4e", ToSlug: "bj-브루트포스", Title: "2231번: 분해합"},
	{NotionPageID: "ba1d4e2c-b520-4e4e-a6c2-ee339b508f6c", ToSlug: "bj-브루트포스", Title: "2798번: 블랙잭"},
	{NotionPageID: "b3581380-9343-41dc-b1ea-fc2ab0350320", ToSlug: "bj-브루트포스", Title: "7568번: 덩치"},
	{NotionPageID: "1c4be9f9-c3fd-4466-a3ee-2d0bad47a369", ToSlug: "bj-브루트포스", Title: "14888번: 연산자 끼워넣기"},
	{NotionPageID: "7d7f4858-16c1-4281-9895-e1a48b6abab3", ToSlug: "bj-브루트포스", Title: "15649번: N과 M(1)"},
	{NotionPageID: "50ec9545-543b-43d2-8147-7f4180b74dd1", ToSlug: "bj-브루트포스", Title: "15650번: N과 M(2)"},
	{NotionPageID: "f970ea8d-acdb-41bd-9ebc-6d6d3f412a4c", ToSlug: "bj-브루트포스", Title: "15651번: N과 M(3)"},
	{NotionPageID: "8327f5f2-11ac-4591-9e0e-54ec5c3ceded", ToSlug: "bj-브루트포스", Title: "15652번: N과 M(4)"},

	// 분할정복 & 재귀 12편
	{NotionPageID: "317cf497-b5f4-4535-89e2-08bb66071639", ToSlug: "bj-분할정복", Title: "1074번: Z"},
	{NotionPageID: "5a871d87-b6fb-4a24-928e-3b4912e44b6b", ToSlug: "bj-분할정복", Title: "1629번: 곱셈"},
	{NotionPageID: "7768b638-9a23-4e8a-862b-d208713b3584", ToSlug: "bj-분할정복", Title: "2447번: 별 찍기-10 ☆"},
	{NotionPageID: "afb0bd53-9aff-4012-8437-4bba95d189a2", ToSlug: "bj-분할정복", Title: "2630번 : 색종이 만들기"},
	{NotionPageID: "025a7f59-6a34-44e9-84d3-9a4d2382ff99", ToSlug: "bj-분할정복", Title: "10815번: 숫자 카드"},
	{NotionPageID: "0f92490e-0920-4cc4-9a24-3342c4d96c86", ToSlug: "bj-분할정복", Title: "10816번: 숫자카드 2"},
	{NotionPageID: "71e1f074-bd20-4895-aa83-e75cfd8b580c", ToSlug: "bj-분할정복", Title: "10830번: 행렬 제곱"},
	{NotionPageID: "cb331f79-dec8-43db-a347-8ce1f80953fb", ToSlug: "bj-분할정복", Title: "10870번: 피보나치 수열 5"},
	{NotionPageID: "1f4a720f-c97a-4283-b164-1fff1be0c0d3", ToSlug: "bj-분할정복", Title: "10872번: 팩토리얼"},
	{NotionPageID: "b342e6f4-b38b-4941-bc5a-f3cda5610514", ToSlug: "bj-분할정복", Title: "11444번: 피보나치 수 3"},
	{NotionPageID: "f242c2da-d406-46af-a35f-8cb497b860fa", ToSlug: "bj-분할정복", Title: "11729번: 하노이 탑 이동순서 ☆"},
	{NotionPageID: "0f7ff5ad-b56b-4122-acec-0aa71d704fb6", ToSlug: "bj-분할정복", Title: "17478번: 재귀함수가 뭔가요?"},

	// 정렬 6편
	{NotionPageID: "bdef66d0-2c61-4fe7-93ec-5af618891732", ToSlug: "bj-정렬", Title: "1427번: 소트인사이드"},
	{NotionPageID: "b16d9dab-9bec-405d-85f2-170d4cd66288", ToSlug: "bj-정렬", Title: "2108번: 통계학"},
	{NotionPageID: "df46638d-1349-4df4-aac3-38f9ba0dc8bc", ToSlug: "bj-정렬", Title: "2750번: 수 정렬하기"},
	{NotionPageID: "496f1a6e-ea42-418e-bbaf-87b23c1edbe7", ToSlug: "bj-정렬", Title: "2751번: 수 정렬하기 2"},
	{NotionPageID: "26137cc2-935a-4e4a-a9b0-1716700be2f8", ToSlug: "bj-정렬", Title: "10989번: 수 정렬하기 3"},
	{NotionPageID: "ce719417-48c7-4447-a23b-1208a4abbcd0", ToSlug: "bj-정렬", Title: "11650번: 좌표 정렬하기"},

	// 누적 합 3편
	{NotionPageID: "eac878bf-79c2-4687-9950-ea8e81d5a463", ToSlug: "bj-누적-합", Title: "2559: 수열"},
	{NotionPageID: "707adbe8-2cb3-4149-9957-d939f423397e", ToSlug: "bj-누적-합", Title: "10986번: 나머지 합"},
	{NotionPageID: "749f971e-cc0b-4b70-a358-ce44ea6cfc64", ToSlug: "bj-누적-합", Title: "11659: 구간 합 구하기"},

	// 기하 3편
	{NotionPageID: "9cd6dead-7590-45d5-848a-941447d4abba", ToSlug: "bj-기하", Title: "어린왕자 : 1004번"},
	{NotionPageID: "d8ac33a0-5a03-4589-9903-725c6c180c23", ToSlug: "bj-기하", Title: "하키 : 1358번"},
	{NotionPageID: "4f646fbf-d572-4ead-8a9a-275589e7b309", ToSlug: "bj-기하", Title: "참외밭 : 2477번"},
	// 네트워크 표지 본문이 가리키던 입구 글 셋. **같은 이름의 하위 분류로
	// 내려보내 그 분류의 표지로 삼는다**(Covers) — école 42에서 쓴 방법과 같다.
	// 안 그러면 `네트워크` 화면에 입구 글 이름과 같은 이름의 하위 분류가
	// 나란히 서서 같은 곳으로 가는 길이 두 벌이 된다.
	{NotionPageID: "55abb689-6d32-4c4f-9949-94b868e6aaec", ToSlug: "네트워크-이론", Title: "네트워크 이론"},
	{NotionPageID: "8188d988-ae1f-4bb8-b677-62d13490b036", ToSlug: "소켓-프로그래밍", Title: "소켓 프로그래밍"},
	{NotionPageID: "c8c7eeac-71b2-43fb-87a8-0fa9901a2536", ToSlug: "http-완벽-가이드", Title: "HTTP 완벽 가이드"},

	// 운영체제 표지 본문이 가리키던 입구 글 여섯. 네트워크·école 42와 **똑같은
	// 자리**다 — 여섯 편이 운영체제에 직접 붙어 있고 같은 이름의 하위 분류가
	// 따로 있어서, 한 화면에 목차와 `하위 분류`가 같은 여섯 이름을 두 벌로 세웠다.
	{NotionPageID: "33c90690-98c3-432f-ac34-2557d6df5747", ToSlug: "part-1-운영체제란", Title: "Part 1 : 운영체제란?"},
	{NotionPageID: "aa769806-17eb-4db9-ade2-ab7a237e467c", ToSlug: "part-2-프로세스-관리", Title: "Part 2 : 프로세스 관리"},
	{NotionPageID: "bb163855-556e-4292-9245-1f35e4a6f7ad", ToSlug: "part-3-프로세스-동기화", Title: "part 3 : 프로세스 동기화"},
	{NotionPageID: "a0791942-b3aa-41bb-b73b-44f727155d68", ToSlug: "part-4-메모리-관리", Title: "part 4 : 메모리 관리"},
	{NotionPageID: "9fc39617-ae2b-4c10-b307-2113fef7707f", ToSlug: "part-5-저장장치", Title: "part 5 : 저장장치"},
	{NotionPageID: "61d3c830-c878-4ccf-b401-8c57a9a10f85", ToSlug: "part-6-파일-시스템", Title: "part 6 : 파일 시스템"},

	// 노션의 `Projects` 한 분류에 **서로 다른 두 서비스**의 코드 분석이 절 두
	// 개로 들어 있었다. where42는 Xcode로 만든 앱이고 심심조각은 스프링 서버라
	// 한 이름 아래 둘 이유가 없다. regroup이 만든 두 갈래로 나눈다.
	{NotionPageID: "a82c5952-ce31-4670-a56e-7fbcccb5199e", ToSlug: "where42", Title: "코드분석 (1) : 기본"},
	{NotionPageID: "1050901b-87f1-805a-8138-c284ec864dbc", ToSlug: "where42", Title: "코드분석 (2) : View"},
	{NotionPageID: "1050901b-87f1-809c-bdad-ecf1a4fc9ece", ToSlug: "where42", Title: "코드분석 (3) : View"},

	// 표지 글도 심심조각으로 간다. 남는 본문이 심심조각 서버를 옮기는 메모라
	// (LightSail 컨테이너의 AI·Nginx·스프링) 그 갈래의 것이 분명하다.
	{NotionPageID: "10d0901b-87f1-80b2-881f-effe3c29eff5", ToSlug: "심심조각", Title: "Projects"},
	{NotionPageID: "10e0901b-87f1-800d-a76a-c7aea7486da0", ToSlug: "심심조각", Title: "코드분석 (1)"},
	{NotionPageID: "10f0901b-87f1-804b-8d57-ed2c843a1475", ToSlug: "심심조각", Title: "코드분석 (2) : AI"},
	{NotionPageID: "10f0901b-87f1-80bf-b23b-d5d6ede71715", ToSlug: "심심조각", Title: "코드분석 (3) : 다이어리"},
	{NotionPageID: "1130901b-87f1-8072-abc4-c96c2cda3df1", ToSlug: "심심조각", Title: "코드분석 (4) : 레포트"},
	{NotionPageID: "1130901b-87f1-80d4-9e49-d27e6297547f", ToSlug: "심심조각", Title: "코드분석 (5) : 사용자"},
	{NotionPageID: "1140901b-87f1-8093-a12a-e364f769afbc", ToSlug: "심심조각", Title: "코드분석 (6) : filter"},
}

// PostMetadataEdit는 노션 원본과 다르게 공개 아카이브에서 쓸 제목·작성일·순서다.
// notion_page_id가 멱등 키라 다시 이관해도 같은 글에 적용된다. `OriginalTitle`은
// 표를 잘못 적었거나 덤프 제목이 바뀌었을 때 조용히 엉뚱한 글을 고치지 않게 한다.
type PostMetadataEdit struct {
	NotionPageID  string
	OriginalTitle string
	Title         string
	// OriginalCreatedAt가 비어 있으면 노션 원본 작성일을 그대로 둔다 —
	// **순서만 사람이 정한 글**이 이 경우다(다변량분석 : 코드 12편).
	OriginalCreatedAt string // YYYY-MM-DD, UTC. 비면 원본 유지
	SortOrder         int
	// Group은 이 글이 속한 수동 묶음의 이름이다. **표에 손으로 적지 않고
	// concatMetadataEdits가 찍는다** — 묶음마다 스물몇 줄에 같은 값을 반복하면
	// 언젠가 한 줄이 어긋난다.
	//
	// sort_order는 묶음 **안에서만** 0부터 세므로, 이 이름이 다르지 않으면
	// 두 묶음의 0번이 같은 자리를 다투는 것으로 보인다(cmd/sortorder의 중복 검사).
	Group string
}

// linearAlgebraMetadataEdits의 선형대수 순서는 일반적인 교과서 흐름을 따른다:
// 벡터 → 행렬/소거 → 벡터공간 → 선형변환 → 역행렬 → 내적 → 고유값 → SVD.
// 최적화 주제는 넣지 않는다. 날짜는 사용자의 요청대로 2022년 3~8월 안에서 순서가
// 뒤집히지 않게 임의로 배정했다.
var linearAlgebraMetadataEdits = []PostMetadataEdit{
	{NotionPageID: "f69e826a-2112-4dbe-861d-8b61e0c136a5", OriginalTitle: "벡터", Title: "1. 벡터", OriginalCreatedAt: "2022-03-12", SortOrder: 0},
	{NotionPageID: "7555c053-d6d0-404c-9282-43b737a4c063", OriginalTitle: "행렬", Title: "2. 행렬", OriginalCreatedAt: "2022-03-26", SortOrder: 1},
	{NotionPageID: "c76070b0-c71d-45ba-82d7-a542f7dbab89", OriginalTitle: "피봇연산", Title: "3. 피봇연산", OriginalCreatedAt: "2022-04-09", SortOrder: 2},
	{NotionPageID: "8ef5464f-7a44-41c5-9850-f9804ff9cf2f", OriginalTitle: "벡터공간", Title: "4. 벡터공간", OriginalCreatedAt: "2022-04-23", SortOrder: 3},
	{NotionPageID: "2275909f-ed86-40c7-ba47-198768145ded", OriginalTitle: "선형변환", Title: "5. 선형변환", OriginalCreatedAt: "2022-05-07", SortOrder: 4},
	{NotionPageID: "4e2f7f05-8d33-46bb-8285-833973dd7747", OriginalTitle: "행렬식과 역행렬", Title: "6. 행렬식과 역행렬", OriginalCreatedAt: "2022-05-21", SortOrder: 5},
	{NotionPageID: "9e966d0e-e821-46e5-b5d4-64aae905748d", OriginalTitle: "피봇연산과 역행렬", Title: "7. 피봇연산과 역행렬", OriginalCreatedAt: "2022-06-04", SortOrder: 6},
	{NotionPageID: "c520daf4-6db6-44cd-9767-d0f0c560caa2", OriginalTitle: "내적공간", Title: "8. 내적공간", OriginalCreatedAt: "2022-06-18", SortOrder: 7},
	{NotionPageID: "2cb48833-6e6e-4b48-9f74-2855ef3c63db", OriginalTitle: "고유값과 대각화", Title: "9. 고유값과 대각화", OriginalCreatedAt: "2022-07-02", SortOrder: 8},
	{NotionPageID: "5ef93000-4852-4af7-84cf-37c78b9b3774", OriginalTitle: "피봇연산과 대각화", Title: "10. 피봇연산과 대각화", OriginalCreatedAt: "2022-07-16", SortOrder: 9},
	{NotionPageID: "f77c0e4e-dd54-4a4a-9534-e9f8ca1846a8", OriginalTitle: "특이값 분해", Title: "11. 특이값 분해", OriginalCreatedAt: "2022-07-30", SortOrder: 10},
}

// optimizationPracticeOrderEdits는 `최적화이론` 표지 밑 실전 글 다섯 편의
// **화면 순서만** 사람이 정한다(2026-09-02). 제목과 작성일은 원본 그대로다.
//
// 다섯 편 모두 노션 `created_time`이 분 단위로 겹쳐서(`sortorder`가 못 가르는
// 자리) 이름 자연 정렬로 세워졌었다 — 라그랑주 → 선형계획법 → 심플렉스
// 알고리즘 → 심플렉스와 n분위수 → 쌍대정리: 선형.
//
// **2026-09-08에 배우는 차례로 다시 세웠다.** 선형계획법(문제) → 심플렉스
// 알고리즘(푸는 법) → 쌍대정리(그 이론) → 심플렉스와 n분위수(응용) →
// 라그랑주 승수법(제약이 등식인 다른 갈래)이다. 그전에는 `선형계획법`만
// 맨 앞으로 올리고 나머지 넷은 가나다순 그대로였다.
var optimizationPracticeOrderEdits = []PostMetadataEdit{
	{NotionPageID: "ad882859-b0f2-41d9-9552-c7c14cf0b559", OriginalTitle: "선형계획법", Title: "선형계획법", SortOrder: 0},
	{NotionPageID: "ff7a1343-68d1-4465-9df0-ea48a0a2565b", OriginalTitle: "심플렉스 알고리즘", Title: "심플렉스 알고리즘", SortOrder: 1},
	{NotionPageID: "e96b9abf-d1de-4790-8656-7ba4a57c4d89", OriginalTitle: "쌍대정리: 선형", Title: "쌍대정리: 선형", SortOrder: 2},
	{NotionPageID: "eedb3add-e5e1-4b8a-a1d3-41bc80e00162", OriginalTitle: "심플렉스와 n분위수", Title: "심플렉스와 n분위수", SortOrder: 3},
	{NotionPageID: "404c96b3-e53c-4edb-88ee-8ef0f717ce79", OriginalTitle: "라그랑주 승수법", Title: "라그랑주 승수법", SortOrder: 4},
}

// graphAlgorithmOrderEdits는 `알고리즘 : 그래프 (심화)` 일곱 편의 **화면
// 순서만** 사람이 정한다(2026-09-02). 제목과 작성일은 원본 그대로다.
//
// 일곱 편 모두 제목에 앞 번호가 없어 이름 자연 정렬로 서 있었다 —
// BFS · DFS · 그래프 탐색 유형 · 다익스트라 · 백트래킹 · 연결 요소. 그러면
// **DFS/BFS의 응용인 `연결 요소`와 `백트래킹`이 가중치 그래프 알고리즘인
// `다익스트라`보다 뒤에** 온다. 배우는 차례와 어긋난다.
//
// 기초(DFS·BFS) → 그 둘로 푸는 문제 유형 → 응용(연결 요소·백트래킹) →
// 가중치 그래프 → 다익스트라 순으로 다시 세운다.
var graphAlgorithmOrderEdits = []PostMetadataEdit{
	{NotionPageID: "05bbcd19-a3c5-4901-8ac6-d8c1061207cc", OriginalTitle: "DFS: 깊이 우선 탐색", Title: "DFS: 깊이 우선 탐색", SortOrder: 0},
	{NotionPageID: "c9a588c1-d98a-430b-92e2-ececa30c7e77", OriginalTitle: "BFS: 너비 우선 탐색", Title: "BFS: 너비 우선 탐색", SortOrder: 1},
	{NotionPageID: "3bc18a6c-1108-4996-abc7-8bee7262a80f", OriginalTitle: "그래프 탐색 유형", Title: "그래프 탐색 유형", SortOrder: 2},
	{NotionPageID: "79d7bd37-3128-49aa-b225-16b6e3e40229", OriginalTitle: "연결 요소", Title: "연결 요소", SortOrder: 3},
	{NotionPageID: "a9a4cdb3-555c-4ee6-9750-8d3b5151cdee", OriginalTitle: "백트래킹(backtracking)", Title: "백트래킹(backtracking)", SortOrder: 4},
	{NotionPageID: "57fc8387-caff-4b32-a6c3-7ec5723e9e21", OriginalTitle: "가중치 그래프", Title: "가중치 그래프", SortOrder: 5},
	{NotionPageID: "0f4a0c87-a897-4a6e-9b24-bc172f8aa0a0", OriginalTitle: "다익스트라 알고리즘", Title: "다익스트라 알고리즘", SortOrder: 6},
}

// multivariateCodeOrderEdits는 `다변량분석 : 코드` 인라인 데이터베이스 12편의
// **화면 순서만** 노션 원본과 같게 고정한다. 제목과 작성일은 원본 그대로다 —
// Title은 OriginalTitle과 같고 OriginalCreatedAt는 비워서 노션 날짜를 유지한다.
//
// 필요한 이유: 이 목록은 표지 글 본문의 인라인 DB 링크가 펼치는데, 그 행의
// sort_order는 created_time 순위라 신뢰도가 낮고(주성분(1)이 인자(1)보다 늦게
// 만들어졌다), 제목에 앞 번호도 없어서 sortPosts의 자연 정렬이 가나다순으로
// 세워 버린다. 사람이 정한 순서가 곧 노션 화면 순서다.
//
// 주의: `정준분석 : 코드 `의 끝 공백은 노션 원본 제목 그대로다. 지우면 대조에
// 실패해 import가 멈춘다.
var multivariateCodeOrderEdits = []PostMetadataEdit{
	{NotionPageID: "ec0b947d-bbf6-499f-8645-b5fe394d10bc", OriginalTitle: "다변량분석?", Title: "다변량분석?", SortOrder: 0},
	{NotionPageID: "394c5783-db1f-42b9-9476-a539bcbde6a4", OriginalTitle: "확률분포와 자료행렬", Title: "확률분포와 자료행렬", SortOrder: 1},
	{NotionPageID: "71436e58-812a-4685-ad88-4f4a37a24536", OriginalTitle: "주성분분석 : 코드 (1)", Title: "주성분분석 : 코드 (1)", SortOrder: 2},
	{NotionPageID: "8216bed7-2ce5-4555-8466-e321e8fb849c", OriginalTitle: "주성분분석 : 코드 (2)", Title: "주성분분석 : 코드 (2)", SortOrder: 3},
	{NotionPageID: "0a86612d-5f9e-4724-b2e1-373fd4a8d013", OriginalTitle: "인자분석 : 코드 (1)", Title: "인자분석 : 코드 (1)", SortOrder: 4},
	{NotionPageID: "bf3bee60-ca47-4f8e-b426-a82e989db0cd", OriginalTitle: "인자분석 : 코드 (2)", Title: "인자분석 : 코드 (2)", SortOrder: 5},
	{NotionPageID: "2dba98b9-d19c-4975-980b-1eeab3b8478f", OriginalTitle: "인자분석 : 코드 (3)", Title: "인자분석 : 코드 (3)", SortOrder: 6},
	{NotionPageID: "214d7452-4645-4cdf-8deb-8df6dfa7e74a", OriginalTitle: "인자분석 : 코드 (4)", Title: "인자분석 : 코드 (4)", SortOrder: 7},
	{NotionPageID: "bf5789a3-3a6b-48b9-b674-b8dd0838a27d", OriginalTitle: "정준분석 : 코드 ", Title: "정준분석 : 코드 ", SortOrder: 8},
	{NotionPageID: "765af940-662e-46a8-bbc7-4772ef58189c", OriginalTitle: "대응분석 : 코드", Title: "대응분석 : 코드", SortOrder: 9},
	{NotionPageID: "88ce9e1d-247f-4f58-86ce-1c30c01e27fd", OriginalTitle: "군집분석 : 코드", Title: "군집분석 : 코드", SortOrder: 10},
	{NotionPageID: "0cf2df56-37f2-4acc-ac3c-9a37513275de", OriginalTitle: "판별분석 : 코드", Title: "판별분석 : 코드", SortOrder: 11},
}

// PostMetadataEdits는 사람이 제목·작성일·순서(또는 순서만)를 정한 글 전체다.
// **import가 DB에 넣기 직전에 적용하고 sortorder(-only all)가 같은 표로 덮는다.**
// 웹은 이 표를 모른다 — DB의 sort_order를 읽을 뿐이라, 표를 고친 뒤에는
// 파이프라인을 다시 돌려야 화면이 바뀐다.
var PostMetadataEdits = concatMetadataEdits(metadataGroups()...)

// metadataGroups는 사람이 순서를 정한 묶음들이다. **묶음 목록을 함수로 두는
// 이유는 테스트가 같은 목록을 볼 수 있게 하기 위해서다** — 예전에는 테스트가
// 묶음 이름을 하나하나 더한 덧셈식을 들고 있어서, 묶음을 더할 때마다 거기도
// 같이 고쳐야 했다.
func metadataGroups() []metadataGroup {
	return []metadataGroup{
		{"linear-algebra", linearAlgebraMetadataEdits},
		{"multivariate-code", multivariateCodeOrderEdits},
		{"optimization-practice", optimizationPracticeOrderEdits},
		{"graph-algorithms", graphAlgorithmOrderEdits},
	}
}

// metadataGroup은 이름 하나와 그 묶음의 글들이다.
type metadataGroup struct {
	name  string
	edits []PostMetadataEdit
}

// concatMetadataEdits는 묶음들을 합치면서 각 글에 묶음 이름을 찍는다.
func concatMetadataEdits(groups ...metadataGroup) []PostMetadataEdit {
	var out []PostMetadataEdit
	for _, g := range groups {
		for _, e := range g.edits {
			e.Group = g.name
			out = append(out, e)
		}
	}
	return out
}

// PostTitleEdit는 작성일과 순서는 그대로 두고 제목만 바꾸는 예외다.
// 노션 원본 제목을 덮어쓰므로 import를 다시 돌려도 같은 제목을 유지한다.
type PostTitleEdit struct {
	NotionPageID  string
	OriginalTitle string
	Title         string
}

// PostTitleEdits의 네 건은 수리통계2 참고자료 제목 끝에 붙은 불필요한 `(1)`을 뺀다.
var PostTitleEdits = []PostTitleEdit{
	{NotionPageID: "df333507-a679-4beb-b165-285ae3bf42fc", OriginalTitle: "분포별 가능도함수 (1)", Title: "분포별 가능도함수"},
	{NotionPageID: "805825dd-084e-4612-9465-a2054a0d2004", OriginalTitle: "확률함수와 커널 (1)", Title: "확률함수와 커널"},
	{NotionPageID: "d9fe0a39-89cd-48b6-84ee-0efaa78cf67b", OriginalTitle: "수리통계2 - 과제 (1)", Title: "수리통계2 - 과제"},
	{NotionPageID: "1f3d0731-e367-4d0d-8239-94d92d6d02d5", OriginalTitle: "수리통계2 - 시험 (1)", Title: "수리통계2 - 시험"},
	// `네트워크 이론 (2)`를 없앴으므로 `(1)`도 뜻을 잃었다. 분류 이름은
	// cmd/regroup의 renames가 함께 바꾼다. 원본 제목 끝에 공백이 있다.
	{NotionPageID: "55abb689-6d32-4c4f-9949-94b868e6aaec", OriginalTitle: "네트워크 이론 (1) ", Title: "네트워크 이론"},
	// `Projects`가 심심조각 하나만 가리키게 됐다. 제 갈래의 표지라 이름도 그것이다.
	{NotionPageID: "10d0901b-87f1-80b2-881f-effe3c29eff5", OriginalTitle: "Projects", Title: "심심조각"},
}

// PostTitleByID는 제목만 바꾸는 예외를 notion_page_id로 찾는다.
func PostTitleByID() map[string]PostTitleEdit {
	out := make(map[string]PostTitleEdit, len(PostTitleEdits))
	for _, edit := range PostTitleEdits {
		out[edit.NotionPageID] = edit
	}
	return out
}

// PostMetadataByID는 수동 메타데이터를 notion_page_id로 찾는다.
func PostMetadataByID() map[string]PostMetadataEdit {
	out := make(map[string]PostMetadataEdit, len(PostMetadataEdits))
	for _, edit := range PostMetadataEdits {
		out[edit.NotionPageID] = edit
	}
	return out
}

// ApplyPostMetadata는 import가 DB에 넣기 직전에 수동 제목·날짜·순서를 적용한다.
// 적용 대상이 아니면 받은 값을 그대로 돌려준다.
func ApplyPostMetadata(pageID, title string, createdAt *time.Time) (string, *time.Time, *int, error) {
	edit, ok := PostMetadataByID()[pageID]
	if !ok {
		if titleEdit, titleOK := PostTitleByID()[pageID]; titleOK {
			if title != titleEdit.OriginalTitle && title != titleEdit.Title {
				return "", nil, nil, fmt.Errorf("%s: 제목 표의 원본 제목 %q와 실제 제목 %q가 다르다",
					pageID, titleEdit.OriginalTitle, title)
			}
			return titleEdit.Title, createdAt, nil, nil
		}
		return title, createdAt, nil, nil
	}
	if title != edit.OriginalTitle && title != edit.Title {
		return "", nil, nil, fmt.Errorf("%s: 메타데이터 표의 원본 제목 %q와 실제 제목 %q가 다르다",
			pageID, edit.OriginalTitle, title)
	}
	order := edit.SortOrder
	if edit.OriginalCreatedAt == "" {
		// 순서만 사람이 정한 글이다. 작성일은 노션 원본을 그대로 둔다.
		return edit.Title, createdAt, &order, nil
	}
	date, err := time.Parse("2006-01-02", edit.OriginalCreatedAt)
	if err != nil {
		return "", nil, nil, fmt.Errorf("%s: 수동 작성일 %q: %w", pageID, edit.OriginalCreatedAt, err)
	}
	return edit.Title, &date, &order, nil
}

// StatusEdit는 사람이 status를 직접 정한 글이다.
//
// **status는 원래 덤프 분석이 정한다.** `notion-page-status.csv`가 블록 수를 보고
// 5개 미만이면 draft, 아니면 unlisted를 준다. 그 어림짐작이 틀리는 자리가 있다 —
// **본문은 짧지만 다른 글을 묶는 마디**가 그렇다. 공개 서버가 draft를 가리면
// 그런 마디가 사라지면서 밑에 매달린 글이 통째로 평평해진다.
//
// 여기 적으면 CSV 위에 얹는다. DB를 손으로 고치면 다음 `import -db`가 CSV 값으로
// 되돌리므로 안 된다 — BodyEdits와 같은 성질이다.
type StatusEdit struct {
	// NotionPageID는 status를 정할 글이다. posts의 멱등 키다.
	NotionPageID string
	// Status는 draft/unlisted/published 중 하나다.
	Status string
	Title  string // 사람이 읽으라고 적어두는 것. 대조에 쓰지 않는다.
	Why    string
}

var StatusEdits = []StatusEdit{
	// 지금은 비어 있다. 여기 있던 빅데이터 분석기사의 두 마디(개념정리·실전문제)는
	// 커리어 분류를 통째로 없애면서 DropPosts로 갔다.
	// 네트워크의 입구 글 둘. **표지로 쓰려면 보이는 글이어야 한다** —
	// store.coverSlug가 notHidden을 거치므로 draft인 표지는 없는 것과 같고,
	// 그러면 본문 링크가 분류 URL로 안 바뀌어 같은 이름이 두 벌로 나온다.
	{
		NotionPageID: "55abb689-6d32-4c4f-9949-94b868e6aaec",
		Status:       "unlisted",
		Title:        "네트워크 이론",
		Why:          "네트워크 이론 분류의 표지 글이다. draft면 표지가 무효라 분류 이름이 본문과 목록에 두 벌로 나온다",
	},
	{
		NotionPageID: "c8c7eeac-71b2-43fb-87a8-0fa9901a2536",
		Status:       "unlisted",
		Title:        "HTTP 완벽 가이드",
		Why:          "HTTP 완벽 가이드 분류의 표지 글이다. 같은 이유로 보이는 글이어야 한다",
	},
	{
		NotionPageID: "9fc39617-ae2b-4c10-b307-2113fef7707f",
		Status:       "unlisted",
		Title:        "part 5 : 저장장치",
		Why:          "part 5 : 저장장치 분류의 표지 글이다. draft면 표지가 무효라 여섯 중 이 하나만 목록에 두 벌로 남는다",
	},
	{
		NotionPageID: "57fc8387-caff-4b32-a6c3-7ec5723e9e21",
		Status:       "unlisted",
		Title:        "가중치 그래프",
		Why:          "본문이 한 줄뿐이라 draft였다. 내용을 채웠으므로 공개한다",
	},
}

// ApplyStatus는 CSV가 준 status 위에 사람이 정한 값을 얹는다.
func ApplyStatus(pageID, status string) string {
	for _, e := range StatusEdits {
		if e.NotionPageID == pageID {
			return e.Status
		}
	}
	return status
}

// DropCategory는 사람이 없애기로 한 카테고리다.
//
// 이 프로젝트는 글을 지우지 않지만 카테고리는 분류일 뿐이라 지울 수 있다.
// regroup이 **글도 자식도 없을 때만** 지운다. 그렇지 않으면 에러로 멈춘다 —
// 딸린 것을 조용히 잃지 않기 위해서다.
//
// **자식이 먼저다.** 표에 적힌 순서대로 지우므로, 부모를 자식보다 먼저 적으면
// "하위 분류가 남아 있다"고 멈춘다.
type DropCategory struct {
	SourceName string
	Why        string
}

var DropCategories = []DropCategory{
	{
		SourceName: "Projects",
		Why: "노션의 한 분류에 where42와 심심조각 두 서비스가 절로 섞여 있었다. " +
			"regroup이 만든 두 갈래로 글을 전부 옮겼으므로 남는 것이 없다",
	},
	{
		SourceName: "최인렬 (Inryeol Choi)",
		Why: "사람이 만든 `소개` 분류와 이름만 다른 같은 층이다. 자기소개 글은 " +
			"PostMoves로 소개에 직접 붙였고, 프로젝트 글 여섯 건은 이미 /project로 " +
			"올라가 남는 것이 없다",
	},
	{
		SourceName: "프로젝트",
		Why:        "/project 밑에 같은 이름이라 프로젝트 > 프로젝트로 겹친다. 글은 PostMoves로 위로 올렸다",
	},
	{
		SourceName: "웹 프로그래밍",
		Why: "서버 & API와 클라이언트 & UI 두 갈래가 이 자리를 대신한다. 하위 분류 " +
			"다섯은 Moves로 두 갈래에 나눠 붙였고, 직속 글 열셋은 PostMoves로 " +
			"내려보내거나(입구 글은 같은 이름 분류의 표지로) 표지 한 편만 뺐다",
	},
	{
		SourceName: "시스템 프로그래밍",
		Why:        "컴퓨터 시스템 분류 전체를 내용 부족으로 없애기로 했다. 글은 DropPosts로 뺐다",
	},
	{
		SourceName: "컴퓨터 구조 : 이론",
		Why:        "컴퓨터 시스템 분류 전체를 내용 부족으로 없애기로 했다. 세 글 모두 빈 페이지라 DropPosts로 뺐다",
	},
	{
		SourceName: "컴퓨터 시스템",
		Why:        "내용이 너무 적어 CS 이론의 독립 갈래로 남기지 않기로 했다. 하위 분류와 글을 먼저 뺐다",
	},
	{
		SourceName: "머신러닝 : 기초이론",
		Why:        "글 열 건이 핸즈온 머신러닝 2와 겹쳐서 뺐다(DropPosts). 그 자리를 핸즈온이 대신한다",
	},
	{
		SourceName: "수학 & 통계",
		Why: "사람이 데이터 & 수리를 이론·응용·머신러닝 세 갈래로 갈라서 이 중간층이 " +
			"할 일이 없어졌다. 밑에 있던 분류는 세 갈래로 나눠 붙였고 직접 붙어 있던 " +
			"목차 글은 PostMoves로 제 분류에 내려보냈다",
	},
	{
		SourceName: "머신러닝 & 딥러닝",
		Why:        "머신러닝 갈래가 그 자리를 대신한다. 밑에 있던 것은 전부 옮겼다",
	},
	{
		SourceName: "전주시 데이터 분석",
		Why:        "전주 데이터분석 밑의 하위 분류. 같이 없앤다",
	},
	{
		SourceName: "전주 데이터분석",
		Why:        "프로젝트 전체를 블로그에 남기지 않기로 했다. 글은 DropPosts로 뺐다",
	},
	{
		SourceName: "취업 준비",
		Why:        "커리어 분류를 통째로 없앤다. 글은 DropPosts로 뺐다",
	},
	{
		SourceName: "빅데이터 분석기사",
		Why:        "커리어 분류를 통째로 없앤다. 글은 DropPosts로 뺐다",
	},
	{
		SourceName: "기술면접 : 예상",
		Why:        "커리어 분류를 통째로 없앤다. 글은 DropPosts로 뺐다",
	},
	{
		SourceName: "취업박람회",
		Why:        "커리어 분류를 통째로 없앤다. 글은 DropPosts로 뺐다",
	},
	// 옛 백준 묶음 넷(2026-09-02). `단계별로 풀기 1~9 / 10~25 / 알고리즘 강의 /
	// 기타 백준 문제`는 **푼 순서지 무엇을 배웠나가 아니다.** 문제 104편은
	// PostMoves가 알고리즘 갈래로 옮겼고, 그 갈래는 regroup의 topics가 만든다.
	{
		SourceName: "백준 단계별로 풀기: 1번 ~ 9번",
		Why:        "푼 순서로 묶인 분류다. 문제는 알고리즘 갈래로 옮겼다",
	},
	{
		SourceName: "백준 단계별로 풀기: 10번 ~ 25번",
		Why:        "푼 순서로 묶인 분류다. 문제는 알고리즘 갈래로 옮겼다",
	},
	{
		SourceName: "알고리즘 강의",
		Why:        "강의 진도로 묶인 분류다. 문제는 알고리즘 갈래로 옮겼다",
	},
	{
		SourceName: "기타 백준 문제",
		Why:        "\"기타\"는 분류가 아니다. 다섯 편 전부 알고리즘 갈래로 옮겼다",
	},
	// 빈 마디 둘(2026-09-02). `알고리즘: 이론` 아래 `기초 (1)` 7편과 `(2)` 2편이
	// **전부 본문 0바이트**라 함께 뺐다. 남는 것이 없으므로 분류도 없앤다 —
	// 덤프가 만든 마디라 0으로 남으면 그대로 막다른 길이다.
	{
		SourceName: "알고리즘 : 기초 (1)",
		Why:        "그 아래 글 일곱이 전부 본문 0바이트라 함께 뺐다. 남는 글이 없다",
	},
	{
		SourceName: "알고리즘 : 기초 (2)",
		Why:        "그 아래 글 둘이 전부 본문 0바이트라 함께 뺐다. 남는 글이 없다",
	},
}

// Cover는 사람이 만든 분류에 붙인 표지 글이다.
//
// categorize는 노션 최상위 19개에만 표지를 이어준다(경로가 자기 제목뿐인 글).
// 그 위에 얹은 8개는 source_name이 NULL이라 categorize가 아예 안 건드리는 층이다.
//
// categories.cover_post_id는 UNIQUE다. 한 글은 한 카테고리의 표지만 될 수 있어서,
// 여기 적는 건 표지를 "새로 만드는" 게 아니라 "옮기는" 것이다. regroup이 옛 자리를
// 먼저 비운다.
type Cover struct {
	// Slug는 표지를 붙일 카테고리 slug다.
	Slug string
	// NotionPageID는 표지로 쓸 글이다. posts의 멱등 키라 slug보다 안정적이다.
	NotionPageID string
	Why          string
}

var Covers = []Cover{
	{
		Slug: "intro", NotionPageID: "1080901b-87f1-80d2-811a-eba467c2c160",
		Why: "소개를 누르면 목록이 아니라 자기소개가 바로 나와야 한다",
	},

	// 웹 프로그래밍의 입구 글 다섯. PostMoves로 같은 이름의 하위 분류에 내려보내고
	// 그 분류의 표지로 삼는다. 들어가면 입구 본문과 세부 글을 한 화면에서 본다.
	{Slug: "django", NotionPageID: "6c8d3a3f-d398-4029-ab5c-92388eb194d1", Why: "Django 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "spring", NotionPageID: "4c00e9ea-5f92-4a36-b851-cd1c306aac52", Why: "Spring 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "node-js", NotionPageID: "b253d89d-0d82-459d-94a7-27a7dad05036", Why: "Node.js 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "javascript", NotionPageID: "6f267d09-77fe-4cd9-aef5-2bdb47ba49de", Why: "Javascript 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "react", NotionPageID: "4d9af5a1-cd10-419b-8c89-17a8b40a93f7", Why: "React 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},

	// 아래 열셋은 노션 2단계 페이지의 목차 글이다. 중간층이 없어지면서 각자 제
	// 분류로 내려왔고(PostMoves), 그 분류의 표지로 삼는다.
	{Slug: "data-math", NotionPageID: "5d2a5e48-0d85-4fc5-94d3-280cbeef87ee", Why: "수학 & 통계 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "머신러닝", NotionPageID: "86071a86-939b-49f0-8b73-b8a96a04afc1", Why: "머신러닝 & 딥러닝 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "선형대수", NotionPageID: "ad1ef256-4567-4b9f-b57e-6f16486d0606", Why: "선형대수 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "최적화이론", NotionPageID: "660e3d79-427d-40f7-b98a-6f8be0a5f787", Why: "최적화이론 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "이산수학", NotionPageID: "0b6791d6-adfe-48d8-a91d-54e620d708c3", Why: "이산수학 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "수리통계1", NotionPageID: "7032b31f-d9ff-4365-83dc-b77ad8382d24", Why: "수리통계1 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "수리통계2", NotionPageID: "59d18904-4ed5-4f0a-ba61-17ec86d9fc7b", Why: "수리통계2 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "확률과정론", NotionPageID: "3280fbb3-019d-47dd-bc94-f1e433c99efc", Why: "확률과정론 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "탐색적-자료분석", NotionPageID: "ab031d71-5474-4a03-bc3f-124391842de7", Why: "탐색적 자료분석 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "회귀분석", NotionPageID: "7bb6bd36-9ad9-4ef8-8b2f-827080fad9f3", Why: "회귀분석 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "다변량분석", NotionPageID: "cb02b6b8-6f29-479d-a791-25f1cd748b78", Why: "다변량분석 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},
	{Slug: "머신러닝-기초이론", NotionPageID: "226b7998-bd88-4892-88aa-1227dc89b5f0", Why: "핸즈온 머신러닝 2 분류를 누르면 목록보다 소개가 먼저 보여야 한다"},

	// école 42 표지의 원형별 목차와 같은 이름의 하위 분류가 따로 보여 중복됐다.
	// 입구 글을 해당 분류의 표지로 삼으면 부모 목차는 분류로 바로 들어가고,
	// 하위 분류에서는 소개 본문과 세부 글을 한 화면에서 볼 수 있다.
	{Slug: "c", NotionPageID: "c7bcee75-28c5-4945-b5c3-f8e24e79e5e7", Why: "école 42의 C 입구 글을 C 분류 표지로 쓴다"},
	{Slug: "cpp-part-1", NotionPageID: "5c84aeb4-c3d9-4341-a66b-acc71487be94", Why: "école 42의 Cpp part.1 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "netpractice", NotionPageID: "0016e85a-614f-426c-ae62-f46427a7b719", Why: "école 42의 Netpractice 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "shell", NotionPageID: "5b239f6c-32bb-4a4a-921b-00db117abc3d", Why: "école 42의 Shell 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "born2beroot", NotionPageID: "c4e6e521-2c48-460b-91d8-54d8452f2096", Why: "école 42의 born2beroot 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "cub3d", NotionPageID: "92ab7921-feb3-4604-b9ce-171a3b8a4629", Why: "école 42의 cub3D 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "exam02", NotionPageID: "90a0bf6c-e299-4158-8e13-d367d96298e5", Why: "école 42의 exam02 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "exam03", NotionPageID: "96b38479-74a3-4983-a9d9-c5530a9b94c8", Why: "école 42의 exam03 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "fdf-fil-de-fer", NotionPageID: "f6ceedec-0c40-4a30-8b97-05c05868e6f7", Why: "école 42의 fdf 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "ft-irc-server", NotionPageID: "97c6e452-91e6-4c19-9769-802b6be9a982", Why: "école 42의 ft_irc 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "ft-printf", NotionPageID: "62d53e5d-77fb-4a4e-b789-9a59ef3a70e4", Why: "école 42의 ft_printf 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "get-next-line", NotionPageID: "38315c40-5daf-4387-bae3-bde27387b43f", Why: "école 42의 get_next_line 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "inception", NotionPageID: "4786e824-c744-4c32-8886-729e8e8c9bc6", Why: "école 42의 inception 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "libft", NotionPageID: "dcbbd10e-b50a-4a1d-8a4a-237426aa7249", Why: "école 42의 libft 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "minishell", NotionPageID: "518ea6e1-306c-4cfa-8b3e-6ac182c16e14", Why: "école 42의 minishell 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "philosopher", NotionPageID: "cdf4ecb8-ecdb-4cda-9dbc-d74722213449", Why: "école 42의 philosopher 입구 글을 해당 분류 표지로 쓴다"},
	{Slug: "pipex", NotionPageID: "250631b1-6ac8-4e58-8dc2-eec4ecaca254", Why: "école 42의 pipex 입구 글을 해당 분류 표지로 쓴다"},
	// 네트워크의 하위 분류 셋. 입구 글이 그 분류의 표지가 되면 표지 본문의
	// 링크가 분류 URL로 바뀌고(linkCoveredChildCategories), 이미 안내한
	// 하위 분류는 아래 목록에서 빠진다.
	{
		Slug: "네트워크-이론", NotionPageID: "55abb689-6d32-4c4f-9949-94b868e6aaec",
		Why: "네트워크 표지가 이미 이 이름을 안내한다. 목록에 같은 이름이 두 벌로 나오지 않게 한다",
	},
	{
		Slug: "소켓-프로그래밍", NotionPageID: "8188d988-ae1f-4bb8-b677-62d13490b036",
		Why: "〃",
	},
	{
		Slug: "http-완벽-가이드", NotionPageID: "c8c7eeac-71b2-43fb-87a8-0fa9901a2536",
		Why: "〃",
	},

	// 운영체제의 하위 분류 여섯. 같은 이유다.
	{Slug: "part-1-운영체제란", NotionPageID: "33c90690-98c3-432f-ac34-2557d6df5747", Why: "운영체제 표지가 이미 이 이름을 안내한다. 목록에 같은 이름이 두 벌로 나오지 않게 한다"},
	{Slug: "part-2-프로세스-관리", NotionPageID: "aa769806-17eb-4db9-ade2-ab7a237e467c", Why: "〃"},
	{Slug: "part-3-프로세스-동기화", NotionPageID: "bb163855-556e-4292-9245-1f35e4a6f7ad", Why: "〃"},
	{Slug: "part-4-메모리-관리", NotionPageID: "a0791942-b3aa-41bb-b73b-44f727155d68", Why: "〃"},
	{Slug: "part-5-저장장치", NotionPageID: "9fc39617-ae2b-4c10-b307-2113fef7707f", Why: "〃"},
	{Slug: "part-6-파일-시스템", NotionPageID: "61d3c830-c878-4ccf-b401-8c57a9a10f85", Why: "〃"},

	// 데이터베이스 표지는 노션 글이 그대로 남았는데, 그 아래 스무 편은
	// GitHub 정리로 갈아치웠다(DropPosts). 그래서 경로가 이 글을 표지로 세우던
	// 근거가 사라져 categorize의 계획에서 빠졌다 — 표지는 그대로 두기로 한
	// 결정이므로 사람 표에 적는다.
	{
		Slug: "데이터베이스", NotionPageID: "f3203051-811a-4342-9edb-10a4bef313a5",
		Why: "노션 표지는 남기고 본문 스무 편만 GitHub 정리로 갈아치웠다. 경로가 더는 이 글을 표지로 세우지 않는다",
	},

	{
		Slug: "심심조각", NotionPageID: "10d0901b-87f1-80b2-881f-effe3c29eff5",
		Why: "옛 `Projects` 표지 글이다. 목록 두 벌을 덜어내면 심심조각 서버 메모만 남으므로 그 갈래의 표지로 쓴다",
	},
}

// MovedSourceNames는 사람이 옮긴 카테고리의 source_name 집합이다.
func MovedSourceNames() map[string]bool {
	out := make(map[string]bool, len(Moves))
	for _, m := range Moves {
		out[m.SourceName] = true
	}
	return out
}

// CoverPageIDs는 사람이 표지로 지정한 글의 notion_page_id 집합이다.
func CoverPageIDs() map[string]bool {
	out := make(map[string]bool, len(Covers))
	for _, c := range Covers {
		out[c.NotionPageID] = true
	}
	return out
}

// PostMoveBySlug는 옮길 글 → 목표 카테고리 slug 대응이다.
func PostMoveBySlug() map[string]string {
	out := make(map[string]string, len(PostMoves))
	for _, m := range PostMoves {
		out[m.NotionPageID] = m.ToSlug
	}
	return out
}

// ── 본문에서 덜어낸 것 ──────────────────────────────────────────────────

// DropPost는 사람이 이관하지 않기로 한 글이다.
//
// **이 프로젝트는 원칙적으로 글을 지우지 않는다.** 공개 여부는 삭제가 아니라
// status로 가린다. 여기 적는 것은 그 원칙의 예외이고, 그래서 이유를 함께 적는다.
//
// **DB에서 행만 지우면 안 된다.** 덤프에 있는 한 다음 `import -db`가 다시 넣는다.
// 여기 적어두면 변환 단계에서 아예 건너뛰므로 몇 번을 다시 이관해도 안 돌아온다.
type DropPost struct {
	// NotionPageID는 안 넣을 글이다. posts의 멱등 키다.
	NotionPageID string
	Title        string // 사람이 읽으라고 적어두는 것. 대조에 쓰지 않는다.
	Why          string
}

var DropPosts = []DropPost{
	{
		NotionPageID: "1678930f-1003-4482-81be-699992b904bc",
		Title:        "(제목 없음)",
		Why: "회귀분석 > 회귀분석 : 코드 밑에 제목도 본문도 없이 남은 빈 페이지다. " +
			"목록에서 자리만 차지하고 눌러도 볼 것이 없다",
	},

	// 아래 열 건은 `머신러닝 : 기초이론` 카테고리에 있던 글이다. 다섯은 본문이
	// 0바이트고 나머지도 78~852자인데, 그 내용이 `핸즈온 머신러닝 2`(29편)와
	// 겹친다. 그 자리를 핸즈온이 대신하기로 해서 뺀다.
	{
		NotionPageID: "0f2d8cfe-d06d-4319-8413-3844000a8c23",
		Title:        "나이브 베이즈",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "83f17a2c-04a6-4665-ac26-ea5a344b2f1a",
		Title:        "SVM",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "4e464ba1-26cb-4374-b3d1-565f1b9d7802",
		Title:        "신경망",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "5453a9cc-b816-4bdc-875f-53ae9c164eba",
		Title:        "결정 트리",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "cbda5963-ead6-4591-8928-9ec58822aed6",
		Title:        "앙상블 학습",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "bc1c20f0-3945-450c-b855-8d9323df8e82",
		Title:        "KNN",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "fb869234-0a1d-46f8-9418-c137644612c8",
		Title:        "분류모델 평가",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "d0250380-964c-4123-b73c-347129499957",
		Title:        "k-means",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "88c63e84-59bc-4a26-8f30-21ffe0b307a9",
		Title:        "회귀학습",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},
	{
		NotionPageID: "6a1f9122-3ed0-4860-8f7b-fb28edc8e478",
		Title:        "예측모델 평가",
		Why:          "머신러닝 : 기초이론에 있던 글. 절반이 빈 글이고 나머지도 핸즈온 머신러닝 2와 내용이 겹친다",
	},

	// 전주 데이터분석 프로젝트 전체. 분류까지 통째로 없앤다.
	{
		NotionPageID: "6e1fa7b1-7fbe-4071-96ed-83e866015d63",
		Title:        "전주 데이터분석",
		Why:          "전주 데이터분석 프로젝트. 블로그에 남기지 않기로 했다",
	},
	{
		NotionPageID: "1069fbc9-488d-49d3-ae11-cd26a3bcb00f",
		Title:        "데이터가 필요해요!",
		Why:          "전주 데이터분석 프로젝트. 블로그에 남기지 않기로 했다",
	},
	{
		NotionPageID: "7f180bda-3097-443b-8a34-b8aec0d9e684",
		Title:        "중간 점검 - 방향 확인하기",
		Why:          "전주 데이터분석 프로젝트. 블로그에 남기지 않기로 했다",
	},
	{
		NotionPageID: "7f550d90-029e-43ae-957c-45ebe62d565b",
		Title:        "분석 배경",
		Why:          "전주 데이터분석 프로젝트. 블로그에 남기지 않기로 했다",
	},
	{
		NotionPageID: "7fc6dc5d-ae7a-4f03-97b2-214e54f6b72d",
		Title:        "어떤 모델이 좋을까요~?",
		Why:          "전주 데이터분석 프로젝트. 블로그에 남기지 않기로 했다",
	},
	{
		NotionPageID: "eef0901f-9d98-45dd-a47b-09c60dcf8c32",
		Title:        "가설을 설정해 봅시다!",
		Why:          "전주 데이터분석 프로젝트. 블로그에 남기지 않기로 했다",
	},
	{
		NotionPageID: "ffc452d1-8681-471f-802b-2f6361257996",
		Title:        "결론!",
		Why:          "전주 데이터분석 프로젝트. 블로그에 남기지 않기로 했다",
	},

	// 선형대수 카테고리의 draft 일곱 건. 노션에서 목차만 만들고 내용을 안 쓴
	// 자리라 본문이 0바이트고, 들어오는 링크도 없다.
	{
		NotionPageID: "8e4b2948-c366-491c-9dd0-1028c95b7a68",
		Title:        "고유값과 대각화",
		Why:          "선형대수 : 이론 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 최적화이론에서 옮겨와 있어 목록에 두 벌로 보였다",
	},
	{
		NotionPageID: "8dcfb67d-88f8-4722-8564-9fa418d3ab8b",
		Title:        "내적공간",
		Why:          "선형대수 : 이론 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 최적화이론에서 옮겨와 있어 목록에 두 벌로 보였다",
	},
	{
		NotionPageID: "5d08e0e6-64c1-477a-9553-ab62c790a817",
		Title:        "벡터공간",
		Why:          "선형대수 : 이론 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 최적화이론에서 옮겨와 있어 목록에 두 벌로 보였다",
	},
	{
		NotionPageID: "85e0d2ed-36ce-4470-a6c5-fcbb63edb984",
		Title:        "선형변환",
		Why:          "선형대수 : 이론 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 최적화이론에서 옮겨와 있어 목록에 두 벌로 보였다",
	},
	{
		NotionPageID: "8c662a18-7c27-420c-91ad-3f08dfda5ea5",
		Title:        "연립방정식과 행렬",
		Why:          "선형대수 : 이론 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 최적화이론에서 옮겨와 있어 목록에 두 벌로 보였다",
	},
	{
		NotionPageID: "da5db854-62ab-4549-8e18-bef999251c10",
		Title:        "표준형",
		Why:          "선형대수 : 이론 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 최적화이론에서 옮겨와 있어 목록에 두 벌로 보였다",
	},
	{
		NotionPageID: "c3e17917-ff6c-4a06-80a9-f1e618354549",
		Title:        "행렬식",
		Why:          "선형대수 : 이론 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 최적화이론에서 옮겨와 있어 목록에 두 벌로 보였다",
	},

	// 핸즈온 머신러닝 2 표지 끝의 한 건짜리 `연습문제 2` 절. 표지 본문에서
	// 제목과 링크도 BodyEdits로 함께 덜어내므로 상세 글도 이관하지 않는다.
	{
		NotionPageID: "358b2929-84e3-406f-8575-0e19534153d0",
		Title:        "교차검증과 과대적합",
		Why:          "핸즈온 머신러닝 2 끝의 한 건짜리 연습문제 2 절을 없애기로 했다",
	},

	// `컴퓨터 시스템` 전체. 표지 한 편과 시스템 프로그래밍 13편,
	// 컴퓨터 구조의 빈 페이지 3편뿐이라 독립 갈래를 통째로 없앤다.
	{NotionPageID: "e849a962-3039-446d-b187-0bad30806c94", Title: "컴퓨터 시스템", Why: "내용이 너무 적어 컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "ddbdbae0-05c1-4448-bca6-9077d49fe917", Title: "공유 메모리", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "acc837f3-86ef-48f9-ae92-194a89ac3830", Title: "멀티 프로세스", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "cde2478b-cf91-4f8c-9c2c-cc4d539f8d69", Title: "메모리 매핑", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "42763dc8-dc5c-4788-8d44-2a0084f5e23e", Title: "세마포어", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "2ee4aa56-d58d-4594-8038-81e051a82c51", Title: "시그널", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "ba54d5a3-31ac-4637-a55e-420f113498a0", Title: "시스템 정보 확인", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "f5c628f7-8450-447a-960e-09a01edb7a49", Title: "시스템 프로그래밍이란?", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "7b1b64ba-bd37-4202-b38a-c17afe380a29", Title: "파이프", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "3f6a30ce-bf2b-457a-8ee9-7a4d98ff1659", Title: "파일 입출력", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "db5009e7-55a7-4614-aff9-22a09faaec15", Title: "파일과 디렉토리", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "df8aed14-9c58-4e35-a68f-2ad82f70ed74", Title: "파일이란?", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "730fefc8-33ec-4021-87c1-5282904c05c7", Title: "표준 입출력", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "d46052e4-26b7-4004-a0e8-6bcb91f8feda", Title: "프로세스 : 개요", Why: "컴퓨터 시스템 분류 전체를 없애기로 했다"},
	{NotionPageID: "2c224d59-221f-4fdf-8428-998ff9c8df0d", Title: "(제목 없음)", Why: "컴퓨터 구조 : 이론 밑의 빈 페이지다"},
	{NotionPageID: "b9a67d80-4be7-473f-a715-cd0b6310b520", Title: "(제목 없음)", Why: "컴퓨터 구조 : 이론 밑의 빈 페이지다"},
	{NotionPageID: "dfd45512-9cf2-4e24-be50-2759963c7141", Title: "(제목 없음)", Why: "컴퓨터 구조 : 이론 밑의 빈 페이지다"},

	// `R언어 : 시각화` 인라인 데이터베이스의 행 다섯 건. 전부 본문이 0바이트인
	// draft다. 같은 내용을 실제로 쓴 글은 한 층 위의 `기본 시각화1`(고수준 함수),
	// `기본 시각화2`(저수준 함수), `그래프 꾸미기`에 있어서 목록에 두 벌로 보였다.
	// 다섯을 다 빼면 그 데이터베이스에 남는 행이 없어지므로 R 표지의 묶음 링크도
	// BodyEdits로 함께 없앤다.
	{NotionPageID: "d8902603-ff1f-4100-875f-e05b676dc864", Title: "ggplot", Why: "R언어 : 시각화 밑의 빈 껍데기(0바이트 draft)"},
	{NotionPageID: "b8085cd9-6538-4bc8-9a05-e6321289b175", Title: "고수준 함수", Why: "R언어 : 시각화 밑의 빈 껍데기(0바이트 draft). 알맹이는 기본 시각화1에 있다"},
	{NotionPageID: "63a80b68-62c5-45af-8efb-f9a2169732a6", Title: "저수준 함수", Why: "R언어 : 시각화 밑의 빈 껍데기(0바이트 draft). 알맹이는 기본 시각화2에 있다"},
	{NotionPageID: "5ea820b2-d90b-4e85-bca1-c1e34049f428", Title: "그래프 그리기", Why: "R언어 : 시각화 밑의 빈 껍데기(0바이트 draft)"},
	{NotionPageID: "2ad16805-6163-4314-a553-971ee01038c5", Title: "그래프 꾸미기", Why: "R언어 : 시각화 밑의 빈 껍데기(0바이트 draft). 같은 제목의 알맹이가 한 층 위에 따로 있다"},

	// `파이썬 : 데이터 시각화` 인라인 데이터베이스의 제목 없는 행 세 건.
	// 제목도 본문도 없어서 목록에서 `(제목 없음)`으로만 보이고 눌러도 볼 것이 없다.
	// 같은 데이터베이스의 엑셀 글 네 건은 내용이 있어 그대로 둔다.
	// 웹 프로그래밍 표지 글. 본문이 기초 이론 / 프레임워크 / 로그인 / 웹소켓
	// 링크 목록과 내용 없는 `## 실전 프로젝트` 제목뿐이라, 그 목차가 하던 일을
	// 서버 & API와 클라이언트 & UI 두 갈래가 그대로 대신한다.
	{NotionPageID: "9e9d8b9b-cfe9-46cd-9b1c-9207e79dde46", Title: "웹 프로그래밍", Why: "두 갈래로 가르면서 이 목차 글이 할 일이 없어졌다"},

	{NotionPageID: "02718d05-11b3-4c7a-9b29-f874cd586a98", Title: "(제목 없음)", Why: "파이썬 : 데이터 시각화 밑의 빈 페이지다"},
	{NotionPageID: "540f7a7e-b96b-4713-9bc6-03f755a86583", Title: "(제목 없음)", Why: "파이썬 : 데이터 시각화 밑의 빈 페이지다"},
	{NotionPageID: "c2c5b971-7a1a-4eee-a026-94a5bda068a2", Title: "(제목 없음)", Why: "파이썬 : 데이터 시각화 밑의 빈 페이지다"},

	// 커리어 50편. 분류를 통째로 없애기로 했다(취업 준비 1, 빅데이터
	// 분석기사 42, 기술면접 : 예상 6, 취업박람회 1). 노션 덤프에는 그대로
	// 남아 있으므로 되돌리려면 이 묶음을 지우면 된다.
	{
		NotionPageID: "72bccec8-bdd2-4e23-92ad-8d017c7f4ebf",
		Title:        "기본질문 / 인성질문",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "fcbf7afd-019e-440a-b81a-c412e6aaf127",
		Title:        "질문 : Docker and Cloud",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "37acc14d-b91b-4da3-a883-09a1f26985cc",
		Title:        "질문 : FT_IRC & Network",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "558ca531-1859-4a13-82a2-e870fe6e1238",
		Title:        "질문 : NLP with BERT and GPT",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "1150901b-87f1-8045-ac4d-e3b8245254fa",
		Title:        "질문 : 심심조각",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "4c1fa3c8-3809-42ce-961d-67128a2d2d46",
		Title:        "질문 : 필로소퍼 / 미니쉘",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "e26d0dde-3713-4a9d-830f-03bd3ff703d8",
		Title:        "(제목 없음)",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "e5c22877-d326-4bbb-85f8-e5dd77746338",
		Title:        "(제목 없음)",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "006faf85-e3c8-4454-b870-1e46183f5685",
		Title:        "1-1 : 빅데이터의 개념 및 활용",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "d489f2e0-062a-4136-a650-a4ec36bc225e",
		Title:        "1-1. 데이터 정제",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "5785cbb2-c7bf-4d7b-94c4-c981ad78655f",
		Title:        "1-1. 분석모형 평가",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "c158c39f-310b-4930-9708-bc1fd27346a1",
		Title:        "1-1. 분석절차 수립",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "4518ab2e-913e-41be-9266-19c0bf7aed88",
		Title:        "1-2 : 빅데이터 기술 및 제도",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "2491504a-f8ea-48d0-b695-61675cb79dd9",
		Title:        "1-2. 분석 변수 처리",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "5b86e6f7-dc71-4459-b221-597a9550933c",
		Title:        "1-2. 분석모형 개선",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "ab114ab2-c170-43f2-bbae-94728d076829",
		Title:        "1-2. 분석환경 구축",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "324b5cfc-891f-44a3-a87f-48223d36a3da",
		Title:        "2-1 : 분석방안 수립  ",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "c14ff59b-3afd-4e2c-aa6a-00882b48ca20",
		Title:        "2-1. 데이터 탐색의 기초",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "2ef8da5b-adb5-4c2b-afae-00f7d4bcaf11",
		Title:        "2-1. 분석결과 해석",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "29bf03af-2eb0-4183-8c15-fea550ef7185",
		Title:        "2-1. 분석기법",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "3df9447a-5fea-484d-9cb5-e105981fa2c4",
		Title:        "2-2 : 분석작업 계획 수립",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "18c5652d-9a36-4cc1-ba8a-1f639e11b661",
		Title:        "2-2. 고급 데이터 탐색",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "ac07f8e4-7a39-4e31-bacb-1d811ccf80df",
		Title:        "2-2. 고급 분석기법",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "6b93ac1e-834d-4b93-88d0-2bf01a791e81",
		Title:        "2-2. 분석결과 시각화",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "4ef6b461-19d6-4a1e-abaa-feb7a538c198",
		Title:        "2-3. 분석결과 활용",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "227a751c-d030-4925-b8b2-2047cb459f7a",
		Title:        "3-1 : 데이터 수집 및 저장",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "e1df6b62-dbeb-412b-8af4-def773643dca",
		Title:        "3-1. 기술통계",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "fedb6543-b712-49dc-aae9-075b12f130a3",
		Title:        "3-2 : 데이터 적재 및 저장",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "622704eb-ebe0-4640-b9ef-350fe2017c03",
		Title:        "3-2. 추론통계",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "e6fdf9a4-1884-49ce-8c0c-cf01721e1bb0",
		Title:        "[Ch1] 데이터 전처리",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "62f18a53-f71e-4a3f-9586-e66b3aa12300",
		Title:        "[Ch1] 분석 모형 설계",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "60c2343e-c340-4f56-a22a-c01d3600a11f",
		Title:        "[Ch1] 빅데이터의 이해",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "6e7f4758-c5c8-4fa9-889f-3da16623b1e0",
		Title:        "[Ch2] 데이터 분석 계획",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "8a9bc879-bc85-4234-9241-40f2ff943d53",
		Title:        "[Ch2] 데이터 탐색",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "ece9a902-068c-41eb-a390-21fc53fd78e4",
		Title:        "[Ch2] 분석기법 적용",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "a31318fb-7ad9-4c8e-a1d2-79c50f97bb6a",
		Title:        "[Ch3] 데이터 수집 및 저장 계획",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "684ab7ff-6284-468c-9d1b-7d8001ec3256",
		Title:        "[Ch3] 통계기법 이해",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "250c89b8-b6c1-4353-ba0a-f68ef44f6e07",
		Title:        "개념정리",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "a2fde93b-dbaf-49b3-8364-d61e84410195",
		Title:        "기출문제 4회",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "89d46c33-3bc9-44d2-8682-09f4a1d33e1a",
		Title:        "기출문제 5회",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "1f11f1c3-ae29-4e5b-a352-b9c323e4ba89",
		Title:        "기출문제 6회",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "613e1e48-8c37-4fb1-9229-18e46168d1e0",
		Title:        "기출문제 7회",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "a2f4b890-1f50-4390-acfc-871e612dce31",
		Title:        "빅데이터 분석기사",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "236908fd-251a-4f13-8520-d01eaa04e1f1",
		Title:        "실전문제",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "742c3a5e-d35c-449f-81f3-e7540de1dd75",
		Title:        "암기사항 (1과목)",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "d934873b-1bc1-4936-940f-6ee5c8c027d1",
		Title:        "암기사항 (2과목)",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "08c2ce51-1c61-4928-bc0f-124327a5a59d",
		Title:        "암기사항 (3과목)",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "792c4300-7446-4b1e-b18b-c1337a0e8225",
		Title:        "암기사항 (4과목)",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "9f697d2b-c63e-49f2-ac01-658c0af22a5c",
		Title:        "취업 준비",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},
	{
		NotionPageID: "00dca451-0f12-4d78-9304-8f7f30d3b7a9",
		Title:        "AWS 특강",
		Why:          "커리어 분류를 통째로 없앤다. 더 이상 둘 자리가 아니다",
	},

	// 백준 정리(2026-09-02). 아래 35편은 알고리즘: 실전에서 뺀다.
	// **본문이 없거나, 같은 글이 두 벌이거나, 묶음 노릇만 하던 글이다.**
	// 갈래를 알고리즘별로 다시 짜면서 그 묶음이 할 일이 없어졌다.

	// 본문이 0바이트인 draft 스물셋. 제목만 있고 풀이가 없다.
	{NotionPageID: "db81f269-933b-43a5-b1bd-4d5440106f91", Title: "9935. 문자열 폭발", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "15b18403-8539-4577-845d-23cb1d79105d", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "1bd823eb-c0b5-4a91-9efd-57c1a3828c32", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "4153cfc0-7c51-4e23-9997-d672d85656b4", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "6cca921c-ce7d-4ac2-9a72-7c4704e32b0e", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "a10e69e8-1b50-49b5-9080-39f7eae502ee", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "ba73c27b-5c93-474e-bf66-1fa689e4915b", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "c273549f-1f3e-4371-8374-5ee5ae9fbb17", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "c493f81c-f4a9-4307-9385-14704a39dfc8", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "9ad798cd-0a6a-49bf-94f3-c87614f803ab", Title: "1018번: 체스판 다시 칠하기", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "6b9454c9-bad6-4ce1-af21-a081ae0c6ba4", Title: "10814번: 나이순 정렬", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "3bf57c9d-afb7-49b7-8717-0b0a397a28c0", Title: "11050 - 이항계수1", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "69014fa0-4d5c-4075-83e0-3a63ecedfac5", Title: "11651번: 좌표 정렬하기 2", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "e9bc1539-bc13-4134-ac99-2abc39240ae5", Title: "1181번: 단어 정렬", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "21911996-0e15-4428-a03f-89c6275de9dc", Title: "1436번: 영화감독 숌 ", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "b0ffce4c-b691-4688-b12a-29314ee4ef8f", Title: "18870번: 좌표 압축", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "90173894-bc1e-466b-a6bf-20ebeaf2510c", Title: "배수와 약수", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "e5aac369-f0b2-495e-9ae6-0c2e04694a93", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "5318856d-79d4-4544-8121-a3aab5cd889e", Title: "11650번: 좌표 정렬하기", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "40f50707-1ecb-40be-92e2-1ffd7f4d4cab", Title: "11651번: 좌표 정렬하기 2", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "1debd88e-c96d-4041-96a9-968ae3dfa18b", Title: "15562번: N과 M (4)", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "92ee2a08-4247-400a-a0d9-f9aa434c5102", Title: "2343번: 기타 레슨", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},
	{NotionPageID: "e979044e-4285-4a1f-bb07-2373e9387305", Title: "6603번 : 로또", Why: "본문이 0바이트다. 제목만 있고 풀이가 없다"},

	// 사실상 빈 글 셋.
	{NotionPageID: "8a6417c8-53bd-4748-b0a7-c2f7ef05c026", Title: "2156번", Why: "본문이 16자뿐이다. 같은 문제 `2156번: 포도주 시식`이 따로 있다"},
	{NotionPageID: "8197ef99-9e8e-4093-b515-b49b849efa45", Title: "10869번: 사칙연산", Why: "본문이 26자뿐이라 풀이가 없다"},
	{NotionPageID: "d817e9c5-214b-4e33-9bec-b272ada5ad99", Title: "1676번: 팩토리얼 0의 갯수", Why: "본문이 97자뿐이라 풀이가 없다"},

	// 묶음 노릇만 하던 글 넷. 본문이 링크 목록뿐인데, 그 묶음을 없애는 것이
	// 이번 정리다. 문제 글은 전부 갈래로 옮겨 갔다(PostMoves).
	{NotionPageID: "280175b6-b807-492e-8f07-df2d1d473d9e", Title: "백준 단계별로 풀기: 1번 ~ 9번", Why: "본문이 링크 목록뿐인 묶음 글이다. 문제를 알고리즘 갈래로 다시 나누면서 이 묶음이 할 일이 없어졌다"},
	{NotionPageID: "e1e64d65-4583-49e2-822e-558ea7065e78", Title: "백준 단계별로 풀기: 10번 ~ 25번", Why: "본문이 링크 목록뿐인 묶음 글이다. 문제를 알고리즘 갈래로 다시 나누면서 이 묶음이 할 일이 없어졌다"},
	{NotionPageID: "12f9d271-71f2-428a-a14e-70d272b92746", Title: "알고리즘 강의", Why: "본문이 링크 목록뿐인 묶음 글이다. 문제를 알고리즘 갈래로 다시 나누면서 이 묶음이 할 일이 없어졌다"},
	{NotionPageID: "9f46eca0-ca27-4695-a501-e5db127ed8b6", Title: "기타 백준 문제", Why: "본문이 링크 목록뿐인 묶음 글이다. 문제를 알고리즘 갈래로 다시 나누면서 이 묶음이 할 일이 없어졌다"},

	// 같은 문제가 두 벌인 것 다섯. 강의판과 단계별판이 따로 있었다.
	// **긴 쪽을 남긴다** — 짧은 쪽은 대개 코드만 있고 풀이가 없다.
	{NotionPageID: "915d1768-fedd-4a57-b60a-42a13ce391dd", Title: "15988번: 1,2,3 더하기 3 (1)", Why: "15988번: 1,2,3 더하기 3 — 본문이 글자까지 같은 두 벌 중 한쪽"},
	{NotionPageID: "0d8c3f5e-a291-44da-b8b1-09bba3a1895e", Title: "10815번: 숫자카드", Why: "10815번: 숫자카드 — 같은 문제 두 벌 중 짧은 쪽(663자 < 1390자)"},
	{NotionPageID: "864b56a3-3651-45c4-aa8f-49b8699d8ccf", Title: "10844번: 쉬운 계단수", Why: "10844번: 쉬운 계단수 — 같은 문제 두 벌 중 짧은 쪽(391자 < 1102자)"},
	{NotionPageID: "2ccbb826-9a4e-4340-a553-ffbb283073c1", Title: "2447번: 별 찍기 - 10", Why: "2447번: 별 찍기 - 10 — 같은 문제 두 벌 중 짧은 쪽(903자 < 1733자)"},
	{NotionPageID: "324f3e0b-3e8b-4685-9ccf-5cb82bcc68cd", Title: "2667번: 단지번호붙이기", Why: "2667번: 단지번호붙이기 — 같은 문제 두 벌 중 짧은 쪽(1063자 < 2161자)"},

	// `알고리즘: 이론`의 빈 글 열다섯(2026-09-02). 전부 본문이 0바이트다.
	// **`시간복잡도`만 draft가 아니라 unlisted였다** — 제목만 있는 빈 페이지가
	// 공개 화면에 그대로 나가고 있었다.
	{NotionPageID: "2fdef346-d6d7-484f-9eb5-d6247f66a602", Title: "벨만포드 알고리즘", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "5f959cfb-c78f-4603-ac9e-ae989629b7f2", Title: "플로이드-워셜 알고리즘", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "32f2c96f-69b7-4019-a19d-27b09fd838d2", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "54224490-08e4-4ab6-80c4-530e5e88bb63", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "c88d843c-bc1d-4a63-b718-fb46211aa6ed", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "ee7a17d9-6730-43bf-9bb2-e140db8650d6", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "f6d2c6b3-e60d-48cd-bf78-410e5ce60f8e", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "dab68c85-2fb5-4c1e-8b86-c691f5a9e2ed", Title: "레드-블랙 트리", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "2e237a49-aa42-45b0-aac5-1e6ad54f821a", Title: "이진트리", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "c16a4d8d-22b2-498d-bcf2-58db9c819cb6", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "c72a0966-aa49-4237-a641-6aaaec5429b4", Title: "(제목 없음)", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "5e5820a8-fb42-4b3d-9926-5fdf086cff92", Title: "동적계획법", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "9cf067d5-606b-4391-96cd-0d6f9e2ac459", Title: "최소공배수", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "d394cf76-5612-4f6b-896d-73c7de79b21c", Title: "Big-O Notation", Why: "본문이 0바이트다. 제목만 있고 내용이 없다"},
	{NotionPageID: "f6d59063-e30e-47e4-ae44-0b69426b45c3", Title: "시간복잡도", Why: "본문이 0바이트다. 제목만 있고 내용이 없다 (draft가 아니라 공개 화면에 빈 페이지로 나가고 있었다)"},
	{
		NotionPageID: "14e265f9-f285-4302-905e-42783a4a769c",
		Title:        "네트워크 이론 (2)",
		Why: "본문이 \"advanced ver. : 하향식 접근으로 알아보는 네트워크\" 한 줄(37자)뿐이고 " +
			"딸린 글도 분류도 없다. 앞으로 읽을 책 이름을 적어둔 껍데기다",
	},

	// 데이터베이스 노션 글 스무 편(2026-09-02). **같은 책 정리를 GitHub
	// 저장소(`InryeolChoi/Database-System-Concepts`)에서 다시 옮겨오면서
	// 대체한다** — 그쪽이 분량도 크고(전체 48만 자) 그림 40장이 함께 온다.
	// 둘 다 남기면 같은 내용이 두 벌로 보인다.
	//
	// 되돌리려면 이 묶음을 지우면 된다. 덤프는 그대로 있다.
	{NotionPageID: "16c0901b-87f1-8057-b537-d88e8d37fe53", Title: "관계형 모델 설계", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "16c0901b-87f1-80d9-acbc-f889e6a590a8", Title: "SQL의 소개", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "16c0901b-87f1-80a6-8ed9-f0c5c3eb50b6", Title: "중급 SQL (1)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1790901b-87f1-807f-a403-f09cccd1d93d", Title: "중급 SQL (2)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1880901b-87f1-8011-b679-e4b78259ef46", Title: "중급 SQL (3)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "16c0901b-87f1-8065-b5a2-ec396a3773e8", Title: "고급 SQL", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "16d0901b-87f1-80da-a45e-ec60c83d6240", Title: "2단원 연습문제", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "16f0901b-87f1-8016-9c75-da1ef968c6af", Title: "3단원 연습문제", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1880901b-87f1-8091-b34b-cf10b90f4abc", Title: "4단원 연습문제", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1890901b-87f1-80a7-b446-e1881af546d4", Title: "E-R 모델 기반 설계 (1)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1aa0901b-87f1-8013-add5-f2ee2c342ab3", Title: "E-R 모델 기반 설계 (2)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1b20901b-87f1-80ed-b517-f5af0d895db7", Title: "E-R 모델 기반 설계 (3)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "18e0901b-87f1-802f-94d1-d40a91ffc815", Title: "관계형 DB 설계 (1)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1bd0901b-87f1-8021-b1de-ee41a458e3e5", Title: "관계형 DB 설계 (2)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1c80901b-87f1-80ba-9f3a-caf38aac9fae", Title: "복합 데이터 타입", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1cf0901b-87f1-80c0-bae8-c30ecc36b238", Title: "빅데이터 다루기", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1ff0901b-87f1-8048-a21d-d399e5d64ae0", Title: "물리적 저장 장치 시스템", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1f80901b-87f1-8037-80b7-e03f77b84ca8", Title: "데이터 저장 장치 구조", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "1f80901b-87f1-8080-8640-ec5dd787d989", Title: "인덱싱 (1) - 순서 인덱스", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},
	{NotionPageID: "2100901b-87f1-804c-ae6d-f6a88ef102c5", Title: "인덱싱 (2)", Why: "GitHub 저장소의 같은 단원 정리로 대체했다"},

	// 수리통계1의 중복 아홉(2026-09-03). **노션 원본에 같은 글이 두 벌 있었다** —
	// 2022-08~09에 만든 `확률분포 정리` 절을 2022-12-30에 `6. 분포의 활용 : 예시`로
	// 통째로 복사한 것이라 본문 sha256까지 같다(CLAUDE.md "데이터 현황").
	//
	// **나중에 복사한 쪽이 아니라 원본 쪽을 뺀다.** `6. 분포의 활용 : 예시`는
	// 번호가 붙은 차례(1~6) 안에 있어 흐름이 자연스럽고, `확률분포 정리`는
	// 그 여덟 편만 나열하는 인덱스라 남길 값이 따로 없다. 인덱스 글도 함께
	// 뺀다 — 가리킬 글이 전부 없어지면 빈 목록만 남는다.
	{NotionPageID: "d2ccf8df-6689-45f0-b582-ab2d7297bf4c", Title: "F분포", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "543561ed-18b6-459d-a663-d0d0926d4529", Title: "t분포", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "22378dd5-c04a-4d40-a42b-55ef11030f80", Title: "다변량 정규분포", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "1b038bf0-1c47-4314-a358-50c8340927d7", Title: "다항분포", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "9dc43255-9c1e-4ce0-90f3-c094b75a028b", Title: "베타분포", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "cd4a6e90-cc4a-4680-9def-f0c698994270", Title: "이변량 정규분포", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "5d7c0098-022c-444d-9d3d-e33727a9478c", Title: "중심극한정리 증명", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "81d8f957-a42e-4cb9-8aa3-8e3e86edaf92", Title: "카이제곱분포", Why: "`6. 분포의 활용 : 예시` 밑에 본문이 글자까지 같은 글이 있다"},
	{NotionPageID: "7288abaa-f7df-485e-9215-49224c2e18f1", Title: "확률분포 정리", Why: "그 여덟 편만 나열하던 인덱스 글이다. 가리킬 글이 전부 없어졌다"},

	// 운영체제의 빈 글 아홉(2026-09-06). 전부 본문이 0바이트인 draft다.
	// `1장 연습문제`·`2장 연습문제`·`4장 연습문제`는 Part 1·2 표지가 링크로
	// 안내하고 있어서 눌러도 빈 페이지였고, 나머지는 자식도 표지도 없는
	// 낱개 stub이다. `os_stub_edits.go`가 표지의 안내 링크 셋을 함께 걷는다.
	{NotionPageID: "1e5e9a22-76f7-4421-a4c4-bdacbefad57b", Title: "1장 연습문제", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "446f5151-2c25-450a-bcbd-62b08fb64bd4", Title: "2장 연습문제", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "55cb1dec-e3dd-46d4-9abf-7c91c650e5c3", Title: "운영체제와 서비스 (2)", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "9815cb37-76f9-4ed9-9618-c21c3563f542", Title: "운영체제와 서비스 (1)", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "b6dce69d-21aa-4168-8c6b-b203e475df75", Title: "운영체제의 제작과 실행", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "119a12c1-cd78-413f-a170-e4279357a2b3", Title: "쓰레드 : OS별 예시", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "1b0f487f-35fb-4818-bcc7-0abbabbc23ae", Title: "4장 연습문제", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "4d5f6a33-5685-4d7b-a9da-fcdca2fc91a0", Title: "7. 예시 : ARM", Why: "본문이 0바이트인 draft다"},
	{NotionPageID: "b1accc3b-c214-4f1c-b177-8831dc21e880", Title: "6. 예시 : 인텔", Why: "본문이 0바이트인 draft다"},
}

// Dropped는 이 글을 이관에서 빼야 하는지다.
func Dropped(pageID string) bool {
	for _, d := range DropPosts {
		if d.NotionPageID == pageID {
			return true
		}
	}
	return false
}

// DropImage는 덤프에는 남아 있지만 블로그 DB에는 넣지 않을 이미지다.
// 본문 참조만 지우면 `/img/{sha256}`를 아는 경우 파일은 계속 열리므로,
// 공개하지 않기로 한 개인 사진은 BLOB도 함께 제외한다.
type DropImage struct {
	SHA256 string
	Why    string
}

var DropImages = []DropImage{
	{
		SHA256: "0f9f83dcd63eb36d2bbc1c616342d8a8d2edfc29b6ba318debc159bcbf336128",
		Why:    "자기소개에서 증명사진을 공개하지 않기로 했다. BodyEdits가 본문 참조도 지운다",
	},
}

func DroppedImage(sha256 string) bool {
	for _, image := range DropImages {
		if image.SHA256 == sha256 {
			return true
		}
	}
	return false
}

// BodyEdit는 사람이 본문에서 지우거나 바꾸기로 한 줄이다.
//
// 위의 표들과 달리 이건 분류가 아니라 **본문**을 고친다. 그래서 보는 쪽도
// 다르다 — cmd/import가 변환 직후에 적용한다(categorize·regroup이 아니다).
//
// **이관 시점에 적용하는 이유.** DB의 body를 손으로 고쳐두면 `import -db`를
// 다시 돌릴 때 변환 결과가 덮어써서 되살아난다. relink 재작성이 날아가는 것과
// 같은 성질이다. 여기 적어두면 몇 번을 다시 이관해도 같은 결과가 나온다.
//
// 덤프는 고정이라 변환 결과도 고정이다. 그래서 Remove가 안 맞으면 그건
// 표가 낡았거나 변환기가 바뀐 것이다 — 조용히 넘어가지 않고 에러를 낸다.
type BodyEdit struct {
	// NotionPageID는 고칠 글이다. posts의 멱등 키라 slug보다 안정적이다.
	NotionPageID string
	// Remove는 지우거나 바꿀 원본 줄이다. 변환 결과에 **그 줄 전체가 정확히**
	// 있어야 한다.
	// 조각이 아니라 줄 단위인 이유: 문장 중간을 지우면 앞뒤가 어떻게 이어지는지
	// 표만 보고는 알 수 없다.
	Remove string
	// Replace가 비어 있으면 Remove 줄을 지우고, 값이 있으면 그 줄로 바꾼다.
	Replace string
	Title   string // 사람이 읽으라고 적어두는 것. 대조에 쓰지 않는다.
	Why     string
}

// baseBodyEdits는 글 하나짜리 손질을 모아둔 기본 표다. 최종 `BodyEdits`는
// body_edits.go가 이 표와 글별 표들을 합쳐서 만든다 — `BodyAppends`와 같은 꼴이다.
var baseBodyEdits = []BodyEdit{
	{
		NotionPageID: "660e3d79-427d-40f7-b98a-6f8be0a5f787",
		Remove:       "[수업 : 통수 & 선계](/p/5f629e77-097e-40c4-a7d8-bbaa492c782f)",
		Title:        "최적화이론",
		Why:          "옛 수업 묶음은 없애고 선형대수 11편과 최적화 5편을 각 분류에서 직접 노출한다",
	},
	{
		NotionPageID: "1080901b-87f1-80d2-811a-eba467c2c160",
		Remove:       "![](/img/0f9f83dcd63eb36d2bbc1c616342d8a8d2edfc29b6ba318debc159bcbf336128)",
		Title:        "최인렬 (Inryeol Choi)",
		Why:          "블로그 자기소개에서 증명사진을 노출하지 않기로 했다",
	},
	{
		NotionPageID: "ad1ef256-4567-4b9f-b57e-6f16486d0606",
		Remove:       "[Untitled](/p/1e8accad-7dac-4eb2-8da7-383a404b3ee5)",
		Title:        "선형대수",
		Why:          "이름 없는 인라인 데이터베이스라 눌러도 404다. 목록 맨 위에서 자리만 차지한다",
	},
	{
		NotionPageID: "bd74e69e-56fa-4d0b-a4f5-4239749a8566",
		Remove:       "[R언어 : 시각화](/p/54d12411-e657-465e-b236-7a5e41b9e3eb)",
		Title:        "R",
		Why: "그 데이터베이스의 행이던 다섯 건을 DropPosts로 뺐다. " +
			"이제 눌러도 빈 목록이라 링크째 없앤다",
	},
	{
		NotionPageID: "ad1ef256-4567-4b9f-b57e-6f16486d0606",
		Remove:       "[선형대수 : 이론](/p/22206acc-5b0e-445c-8e09-52ef3a41cf4a)",
		Title:        "선형대수",
		Why: "그 데이터베이스의 행이던 글 일곱 건을 DropPosts로 뺐다. " +
			"이제 눌러도 빈 목록이라 링크째 없앤다",
	},
	{
		NotionPageID: "1080901b-87f1-80d2-811a-eba467c2c160",
		Remove:       "[프로젝트](/p/fd9d12dc-83de-4424-9428-0f26582130bc)",
		Title:        "최인렬 (Inryeol Choi)",
		Why: "자기소개 끝의 인라인 데이터베이스 링크다. 홈이 이 글을 통째로 " +
			"펴는데, 프로젝트로 가는 길은 사이드바에 이미 있어서 자리만 차지한다",
	},
	{
		NotionPageID: "226b7998-bd88-4892-88aa-1227dc89b5f0",
		Remove:       "## 연습문제 2",
		Title:        "핸즈온 머신러닝 2",
		Why:          "끝의 한 건짜리 연습문제 2 절을 없애기로 했다",
	},
	{
		NotionPageID: "226b7998-bd88-4892-88aa-1227dc89b5f0",
		Remove:       "[교차검증과 과대적합](/p/358b2929-84e3-406f-8575-0e19534153d0)",
		Title:        "핸즈온 머신러닝 2",
		Why:          "연습문제 2 절과 그 안의 유일한 링크를 함께 없앤다",
	},
	{
		NotionPageID: "226b7998-bd88-4892-88aa-1227dc89b5f0",
		Remove:       "- 통계와 수학에 관한 지식이 많이 필요하다. 모르면 [여기, 저기](/0d24cebd0bc1496b99b64885cb5be2a6) [클릭!](/5d2a5e480d854fc594d3280cbeef87ee)",
		Replace:      "- 통계와 수학에 관한 지식이 많이 필요하다. 모르면 [클릭!](/5d2a5e480d854fc594d3280cbeef87ee)",
		Title:        "핸즈온 머신러닝 2",
		Why:          "404가 나는 여기, 저기 링크를 없애고 정상적인 데이터 & 수리 링크 하나만 남긴다",
	},
	{
		NotionPageID: "59d18904-4ed5-4f0a-ba61-17ec86d9fc7b",
		Remove:       "[분포별 가능도함수 (1)](/p/df333507-a679-4beb-b165-285ae3bf42fc)",
		Replace:      "[분포별 가능도함수](/p/df333507-a679-4beb-b165-285ae3bf42fc)",
		Title:        "수리통계2",
		Why:          "참고자료 제목 끝의 불필요한 (1)을 뺀다",
	},
	{
		NotionPageID: "59d18904-4ed5-4f0a-ba61-17ec86d9fc7b",
		Remove:       "[확률함수와 커널 (1)](/p/805825dd-084e-4612-9465-a2054a0d2004)",
		Replace:      "[확률함수와 커널](/p/805825dd-084e-4612-9465-a2054a0d2004)",
		Title:        "수리통계2",
		Why:          "참고자료 제목 끝의 불필요한 (1)을 뺀다",
	},
	{
		NotionPageID: "59d18904-4ed5-4f0a-ba61-17ec86d9fc7b",
		Remove:       "[수리통계2 - 과제 (1)](/p/d9fe0a39-89cd-48b6-84ee-0efaa78cf67b)",
		Replace:      "[수리통계2 - 과제](/p/d9fe0a39-89cd-48b6-84ee-0efaa78cf67b)",
		Title:        "수리통계2",
		Why:          "참고자료 제목 끝의 불필요한 (1)을 뺀다",
	},
	{
		NotionPageID: "59d18904-4ed5-4f0a-ba61-17ec86d9fc7b",
		Remove:       "[수리통계2 - 시험 (1)](/p/1f3d0731-e367-4d0d-8239-94d92d6d02d5)",
		Replace:      "[수리통계2 - 시험](/p/1f3d0731-e367-4d0d-8239-94d92d6d02d5)",
		Title:        "수리통계2",
		Why:          "참고자료 제목 끝의 불필요한 (1)을 뺀다",
	},
	{
		NotionPageID: "5d2a5e48-0d85-4fc5-94d3-280cbeef87ee",
		Remove:       "[빅데이터 분석기사](/p/a2f4b890-1f50-4390-acfc-871e612dce31)",
		Title:        "수학 & 통계",
		Why: "커리어 분류를 통째로 없애면서 그 표지 글도 뺐다. 남겨두면 대상이 " +
			"posts에 없는 slug가 되어 눌러도 404이고, 렌더러가 그걸 노션 인라인 " +
			"데이터베이스로 알아봐 엉뚱한 목록을 펼 수 있다",
	},

	// Mermaid 설명 글의 예제 넷. 글쓴이가 노션에서 **인라인 코드 하나에 여러
	// 줄을 넣고** 그 안에 `<div class="mermaid">`를 적어뒀다. 그 시절 블로그의
	// mermaid 렌더러가 그 div를 찾아 그렸던 것이라 원본에서는 뜻이 있었지만,
	// 여기서는 그냥 깨진다 — CommonMark의 코드 스팬은 이 모양으로 짝이 안 맞고,
	// 결국 백틱 하나가 글자로 남고 도형 소스가 문단으로 흘러나온다. 화면에서
	// 실제로 그렇게 보였다.
	//
	// **울타리 코드 블록으로 바꾼다.** 여는 줄과 닫는 줄만 갈아끼우면 사이의
	// 소스는 손대지 않아도 되고, ```mermaid는 이 사이트가 다이어그램으로
	// 그리는 형태다(static/mermaid.js). 줄 단위로만 고친다는 원칙에 그대로 맞는다.
	//
	// **같은 줄이 두 번 나와서 항목도 두 벌이다.** replaceLine은 첫 번째 것만
	// 바꾸므로, 두 번 적으면 앞엣것이 바뀐 뒤 뒤엣것이 걸린다.
	{
		NotionPageID: "8f4d7fa8-c2ee-41f8-910c-63df6c33b5ec",
		Remove:       "`<div class=\"mermaid\">",
		Replace:      "```mermaid",
		Title:        "Mermaid",
		Why:          "인라인 코드에 담긴 예제라 백틱이 글자로 새어 나왔다. 울타리 코드 블록이라야 다이어그램으로 그려진다",
	},
	{
		NotionPageID: "8f4d7fa8-c2ee-41f8-910c-63df6c33b5ec",
		Remove:       "</div>`",
		Replace:      "```",
		Title:        "Mermaid",
		Why:          "위 예제를 닫는 줄",
	},
	{
		NotionPageID: "8f4d7fa8-c2ee-41f8-910c-63df6c33b5ec",
		Remove:       "`<div class=\"mermaid\">",
		Replace:      "```mermaid",
		Title:        "Mermaid",
		Why:          "둘째 예제. 같은 줄이 두 번 나오므로 항목도 두 벌이다",
	},
	{
		NotionPageID: "8f4d7fa8-c2ee-41f8-910c-63df6c33b5ec",
		Remove:       "</div>`",
		Replace:      "```",
		Title:        "Mermaid",
		Why:          "둘째 예제를 닫는 줄",
	},

	// `알고리즘: 실전` 표지. 본문이 없어지는 묶음 글 넷과 solved_ac 세 편으로
	// 가는 링크 목록뿐이었다. 그 묶음을 없애는 것이 이번 정리라, 남겨두면 대상이
	// posts에 없는 slug가 되어 눌러도 404이고 렌더러가 노션 인라인 데이터베이스로
	// 알아봐 엉뚱한 목록을 펼 수 있다. 문제로 가는 길은 이제 갈래 열이 맡는다.
	{
		NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e",
		Remove:       "# 백준 문제 도전기",
		Replace:      "백준과 solved.ac에서 푼 문제를 알고리즘 갈래로 나눠 모았다.",
		Title:        "알고리즘: 실전",
		Why:          "제목이 분류 이름과 같은 말을 두 번 한다. 그 자리에 이 분류가 무엇인지 적는다",
	},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "### 백준 - 단계별로 풀기", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "[백준 단계별로 풀기: 1번 ~ 9번](/p/280175b6-b807-492e-8f07-df2d1d473d9e)", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "[백준 단계별로 풀기: 10번 ~ 25번](/p/e1e64d65-4583-49e2-822e-558ea7065e78)", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "### 백준 - 알고리즘 강의", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "[알고리즘 강의](/p/12f9d271-71f2-428a-a14e-70d272b92746)", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "### 백준 - 기타 문제", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "[기타 백준 문제](/p/9f46eca0-ca27-4695-a501-e5db127ed8b6)", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "## solved_ac 도전기", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "### 3단계 뚫어보기", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "[7662. 이중 우선순위 큐](/p/cf83f154-e4b7-4911-85b6-fcc91b935ef1)", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "[9935. 문자열 폭발](/p/db81f269-933b-43a5-b1bd-4d5440106f91)", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},
	{NotionPageID: "949b2561-a17f-443a-a586-ed6cb429260e", Remove: "[5525. IOIOI](/p/ae616e5d-ceb5-4c39-8a89-03965eec8971)", Title: "알고리즘: 실전", Why: "없어지는 묶음 글로 가는 링크이거나 그 묶음의 제목이다"},

	// `알고리즘: 이론` 표지. 하위 마디 여섯으로 가는 목록인데, `기초 (1)`과
	// `기초 (2)`는 그 아래 글 아홉이 **전부 본문 0바이트**라 통째로 없앴다.
	// 남겨두면 펼칠 것이 없어 링크가 글자로 풀리고, 그 자리는 막다른 길이 된다.
	{NotionPageID: "bab05ef2-8d1b-44a1-995b-41971e6cccc4", Remove: "[알고리즘 : 기초 (1)](/p/6a1964c7-fa99-4045-9944-99f701c238a2)", Title: "알고리즘: 이론", Why: "그 아래 글 아홉이 전부 본문 0바이트라 분류를 없앴다. 펼칠 것이 없는 목록이다"},
	{NotionPageID: "bab05ef2-8d1b-44a1-995b-41971e6cccc4", Remove: "[알고리즘 : 기초 (2)](/p/b18bed3d-bf63-44b5-a9ef-1d4483752268)", Title: "알고리즘: 이론", Why: "그 아래 글 아홉이 전부 본문 0바이트라 분류를 없앴다. 펼칠 것이 없는 목록이다"},
	// `1. 확률`의 조건부확률 절에 있던 apption.co 임베드. **이미 죽은 외부
	// 링크다** — 그 자리에 결합확률·조건부확률을 직접 보여주는 그림을 넣는다
	// (`internal/web/static/anim.js`의 joint-probability).
	//
	// 본문은 바로 아래에서 "노란색 부분을 결합확률", "초록색 부분을 주변확률"
	// 이라고 설명하는데 정작 볼 그림이 없었다. 그림이 그 두 문장을 다시
	// 이어 준다.
	//
	// **본문에는 이름만 들어간다.** 렌더러가 html.WithUnsafe()라 본문에
	// <script>를 쓰면 이미 실행되므로, 임의 JS를 담는 길은 열지 않는다
	// (CLAUDE.md "정해둔 것 ④").
	{
		NotionPageID: "3afca6f5-eb55-4276-98fb-9b7c2fab863c",
		Remove:       "[https://apption.co/embeds/349a18d1](https://apption.co/embeds/349a18d1)",
		Replace:      ":::anim joint-probability",
		Title:        "1. 확률",
		Why:          "apption.co 임베드가 이미 죽어서 눌러도 아무것도 안 나온다. 결합·주변·조건부확률을 직접 보여주는 그림으로 바꾼다",
	},
}

// ApplyBodyEdits는 한 페이지의 변환 결과에 BodyEdits와 BodyAppends를 적용한다.
//
// 지운 줄 자리에 빈 줄이 겹치면 하나로 줄인다. 안 그러면 마크다운에 빈 줄이
// 둘 남아 문단 사이가 벌어진다.
//
// 적힌 줄을 못 찾으면 에러다. 표가 낡았는데 조용히 넘어가면, 지웠다고 믿는
// 것이 본문에 그대로 남아 있게 된다.
func ApplyBodyEdits(pageID, body string) (string, error) {
	out := body
	for _, e := range BodyEdits {
		if e.NotionPageID != pageID {
			continue
		}
		var next string
		var ok bool
		if e.Replace == "" {
			next, ok = removeLine(out, e.Remove)
		} else {
			next, ok = replaceLine(out, e.Remove, e.Replace)
		}
		if !ok {
			return "", fmt.Errorf("본문에서 고칠 줄을 못 찾았다 (%s %q): %q",
				e.NotionPageID, e.Title, e.Remove)
		}
		out = next
	}
	for _, e := range BodyAppends {
		if e.NotionPageID != pageID {
			continue
		}
		next, err := appendBody(out, e.Marker, e.Markdown)
		if err != nil {
			return "", fmt.Errorf("본문에 덧붙일 내용을 적용하지 못했다 (%s %q): %w",
				e.NotionPageID, e.Title, err)
		}
		out = next
	}
	return out, nil
}

// appendBody는 본문 끝에 마크다운을 한 번만 덧붙인다. 같은 결과에 다시 적용해도
// 중복되지 않아야 하고, marker만 있는데 내용이 다르면 사람이 고쳐둔 것을 덮지 않고
// 에러로 멈춘다.
func appendBody(body, marker, markdown string) (string, error) {
	appendix := strings.TrimSpace(markdown)
	if marker == "" || appendix == "" {
		return "", fmt.Errorf("marker와 markdown은 비어 있을 수 없다")
	}
	if strings.Contains(body, marker) {
		if strings.HasSuffix(strings.TrimSpace(body), appendix) {
			return body, nil
		}
		return "", fmt.Errorf("marker %q가 이미 있지만 덧붙일 내용과 다르다", marker)
	}
	base := strings.TrimRight(body, "\n")
	if base == "" {
		return appendix + "\n", nil
	}
	return base + "\n\n" + appendix + "\n", nil
}

// replaceLine은 줄 하나를 정확히 찾아 바꾼다. 첫 번째 것만 바꾼다.
func replaceLine(body, target, replacement string) (string, bool) {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if strings.TrimRight(line, " \t") != target {
			continue
		}
		lines[i] = replacement
		return strings.Join(lines, "\n"), true
	}
	return body, false
}

// removeLine은 그 줄 하나를 지운다. 첫 번째 것만 지운다.
func removeLine(body, target string) (string, bool) {
	lines := strings.Split(body, "\n")
	for i, l := range lines {
		if strings.TrimRight(l, " \t") != target {
			continue
		}
		lines = append(lines[:i:i], lines[i+1:]...)
		// 지운 자리에서 빈 줄이 겹치면 하나로 줄인다.
		if i > 0 && i < len(lines) && lines[i-1] == "" && lines[i] == "" {
			lines = append(lines[:i:i], lines[i+1:]...)
		}
		// 첫 줄을 지웠다면 그 뒤의 문단 구분용 빈 줄도 필요 없다.
		if i == 0 && len(lines) > 0 && lines[0] == "" {
			lines = lines[1:]
		}
		return strings.Join(lines, "\n"), true
	}
	return body, false
}

// BodyEditPageIDs는 본문을 고칠 글의 notion_page_id 집합이다.
// 표가 낡았는지 보려고 cmd/import가 쓴다.
func BodyEditPageIDs() map[string]bool {
	out := make(map[string]bool, len(BodyEdits)+len(BodyAppends))
	for _, e := range BodyEdits {
		out[e.NotionPageID] = true
	}
	for _, e := range BodyAppends {
		out[e.NotionPageID] = true
	}
	return out
}
