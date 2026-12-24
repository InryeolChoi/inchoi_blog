#!/usr/bin/env bash
# /opt/blog/backup-offsite.sh — 인스턴스에서 돈다. blog-backup이 성공하면 이어서 돈다.
#
# DB 백업과 첨부 파일 중 **버킷에 아직 없는 것만** 올린다. 하루 실패해도
# 인스턴스에 7벌이 남아 있어서 다음 날 밀린 것까지 올라간다.
#
# 이 기계의 계정은 버킷에 새로 쓰고 읽을 수만 있고 **덮거나 지우지 못한다.**
# 기계가 뚫려도 이미 올라간 백업은 남는다. 오래된 DB 백업은 버킷의 수명주기가
# 지운다(deploy/README.md). gcloud를 깔지 않고 curl로 API를 부른다.
set -euo pipefail

BUCKET=${BLOG_BACKUP_BUCKET:-statcode-blog-backup}
DB_DIR=${BLOG_BACKUP_DIR:-/var/backups/blog}
FILES_DIR=${BLOG_FILES_DIR:-/var/lib/blog/files}
API=https://storage.googleapis.com
META=http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token

# 토큰은 한 시간이면 끝나므로 파일마다 새로 받는다. GCS_TOKEN은 시험용이다.
auth() {
  local t=${GCS_TOKEN:-}
  [[ -n $t ]] || t=$(curl -fsS -m 10 -H 'Metadata-Flavor: Google' "$META" |
    sed -n 's/.*"access_token" *: *"\([^"]*\)".*/\1/p')
  [[ -n $t ]] || { echo "토큰을 못 받았다" >&2; return 1; }
  printf 'Authorization: Bearer %s\n' "$t"
}

NEW=0
HAVE=0
# put <파일> <접두사>. 이름은 우리가 만든 것뿐이라 주소에 그대로 써도 된다.
put() {
  local file=$1 name header code want got
  name=$2/$(basename "$file")
  header=$(auth)
  code=$(curl -sS -m 60 --retry 3 -o /dev/null -w '%{http_code}' -H @<(echo "$header") \
    "$API/storage/v1/b/$BUCKET/o/${name//\//%2F}")
  case $code in
    200) HAVE=$((HAVE + 1)); return ;;
    404) ;;
    *) echo "$name 확인 실패: HTTP $code" >&2; return 1 ;;
  esac
  # -T는 파일을 흘려 보낸다. --data-binary는 통째로 메모리에 올린다.
  # ifGenerationMatch=0은 "없을 때만 쓴다"이다.
  got=$(curl -fsS --speed-limit 1 --speed-time 60 -X POST -T "$file" -H @<(echo "$header") \
    -H 'Content-Type: application/octet-stream' \
    "$API/upload/storage/v1/b/$BUCKET/o?uploadType=media&ifGenerationMatch=0&name=${name//\//%2F}" |
    sed -n 's/.*"md5Hash" *: *"\([^"]*\)".*/\1/p')
  want=$(openssl dgst -md5 -binary "$file" | openssl base64)
  [[ $got == "$want" ]] || { echo "$name: 올라간 내용이 다르다 ($got != $want)" >&2; return 1; }
  echo "offsite: gs://$BUCKET/$name"
  NEW=$((NEW + 1))
}

shopt -s nullglob
for f in "$DB_DIR"/blog-*.db.gz; do put "$f" db; done
# 점으로 시작하는 올리는 중인 파일(.upload-*)은 여기 안 걸린다.
for f in "$FILES_DIR"/*.*; do put "$f" files; done
echo "offsite: 새로 올림 $NEW · 이미 있음 $HAVE"
