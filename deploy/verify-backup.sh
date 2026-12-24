#!/usr/bin/env bash
# 버킷의 최신 백업으로 블로그를 **실제로 되살려 본다.** 안 되면 0이 아닌 값으로 끝난다.
#
#   go build -o /tmp/blog ./cmd/blog
#   GCS_TOKEN=$(gcloud auth print-access-token) ./deploy/verify-backup.sh /tmp/blog
#
# .github/workflows/verify-backup.yml이 매일 부른다. 서버 밖에서 도는 것이
# 요점이다 — 서버가 죽었거나 timer가 멈춘 것은 서버 자신이 알려줄 수 없다.
#
# **저장소가 공개라 로그도 공개다.** DB에는 draft와 비공개 글이 있으므로 제목·slug·
# 주소를 찍지 않고 개수와 상태만 찍는다.
set -euo pipefail

BIN=${1:?blog 바이너리 경로를 줘라}
BUCKET=${BLOG_BACKUP_BUCKET:-statcode-blog-backup}
MAX_AGE_HOURS=${MAX_AGE_HOURS:-48}
PORT=${PORT:-8099}
API=https://storage.googleapis.com/storage/v1/b/$BUCKET/o
: "${GCS_TOKEN:?버킷을 읽을 토큰이 없다}"

WORK=$(mktemp -d)
PID=
cleanup() {
  [[ -z $PID ]] || kill "$PID" 2>/dev/null || true
  rm -rf "$WORK"
}
trap cleanup EXIT
die() { echo "실패: $*" >&2; exit 1; }
gcs() { curl -fsS --retry 3 -H @<(printf 'Authorization: Bearer %s\n' "$GCS_TOKEN") "$@"; }

# list <접두사>. 한 번에 1000개까지만 주므로 끝까지 넘긴다.
list() {
  local page='' json
  while :; do
    json=$(gcs "$API?prefix=$1&fields=nextPageToken,items(name)&pageToken=$page")
    jq -r '.items[]?.name' <<< "$json"
    page=$(jq -r '.nextPageToken // "" | @uri' <<< "$json")
    [[ -n $page ]] || break
  done
}

echo "== 1. 최신 백업 =="
NAMES=$(list db/)
LATEST=$(grep -E '^db/blog-[0-9]{8}T[0-9]{6}Z\.db\.gz$' <<< "$NAMES" | sort | tail -1) || true
[[ -n $LATEST ]] || die "버킷에 DB 백업이 없다"
# 올라간 시각이 아니라 이름의 시각을 본다. 밀렸다 올라간 옛 백업은 새것이 아니다.
AGE=$(jq -nr --arg n "$LATEST" \
  '((now - ($n | capture("blog-(?<t>[0-9TZ]+)").t | strptime("%Y%m%dT%H%M%SZ") | mktime)) / 3600) | floor')
echo "  $LATEST (${AGE}시간 전)"
((AGE < MAX_AGE_HOURS)) || die "최신 백업이 ${AGE}시간 전 것이다. 서버의 blog-backup·blog-offsite를 봐라"

echo "== 2. 풀고 검사 =="
gcs -o "$WORK/blog.db.gz" "$API/${LATEST//\//%2F}?alt=media"
gunzip "$WORK/blog.db.gz"
q() { sqlite3 "file:$WORK/blog.db?immutable=1" "$1"; }
CHECK=$(q 'pragma integrity_check' | head -1)
[[ $CHECK == ok ]] || die "DB가 손상됐다"
POSTS=$(q 'select count(*) from posts')
((POSTS > 0)) || die "글이 하나도 없다"
echo "  무결성 ok · 글 $POSTS · 이미지 $(q 'select count(*) from images')"

echo "== 3. 첨부 파일 =="
q "select body from posts where body like '%/files/%'" |
  { grep -oE '/files/[0-9a-f]{64}\.[a-z0-9]+' || true; } | cut -c2- | sort -u > "$WORK/used"
list files/ | sort -u > "$WORK/have"
MISSING=$(comm -23 "$WORK/used" "$WORK/have" | wc -l | tr -d ' ')
echo "  글이 쓰는 것 $(wc -l < "$WORK/used" | tr -d ' ') · 버킷에 있는 것 $(wc -l < "$WORK/have" | tr -d ' ')"
((MISSING == 0)) || die "글이 쓰는 첨부 ${MISSING}개가 버킷에 없다"

echo "== 4. 띄워 본다 =="
"$BIN" -db "$WORK/blog.db" -files "$WORK/files" -addr "127.0.0.1:$PORT" > "$WORK/log" 2>&1 &
PID=$!
code() { curl -s -m 20 -o /dev/null -w '%{http_code}' "$1" || true; }
for _ in $(seq 30); do
  [[ $(code "http://127.0.0.1:$PORT/robots.txt") == 200 ]] && break
  sleep 1
done
# 포트를 다른 서버가 쓰고 있었으면 엉뚱한 곳이 200을 준다.
kill -0 "$PID" 2>/dev/null || die "블로그가 뜨지 않았다"
[[ $(code "http://127.0.0.1:$PORT/") == 200 ]] || die "홈이 안 열린다"

# sitemap에는 공개 글만 있다. 처음부터 끝까지 고르게 열 편을 뽑는다.
curl -fsS "http://127.0.0.1:$PORT/sitemap.xml" | grep -oE '/p/[^<]+' > "$WORK/pages" || die "공개 글이 없다"
STEP=$(($(wc -l < "$WORK/pages") / 10 + 1))
OPENED=0
while IFS= read -r path; do
  [[ $(code "http://127.0.0.1:$PORT$path") == 200 ]] || die "안 열리는 글이 있다"
  OPENED=$((OPENED + 1))
done < <(awk -v s="$STEP" 'NR % s == 1 || s == 1' "$WORK/pages")
((OPENED > 0)) || die "열어 본 글이 없다"
echo "  홈과 글 ${OPENED}편이 열렸다"
echo "되살릴 수 있다."
