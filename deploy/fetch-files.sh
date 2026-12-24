#!/usr/bin/env bash
# 로컬(맥)에서 돌린다. **서버의 첨부 파일 중 아직 없는 것만 backups/files/로 받는다.**
#
#   ./deploy/fetch-files.sh
#
# 동영상·발표 자료는 DB가 아니라 서버의 /var/lib/blog/files에 있다
# (internal/filestore). 백업은 버킷에 매일 따로 된다(deploy/backup-offsite.sh).
# 여기는 로컬에서 볼 사본을 받는 곳이고, deploy/fetch-db.sh가 끝에 부른다.
#
# 파일 이름이 곧 내용의 sha256이다. 그래서 이미 있는 이름은 다시 받지 않고,
# 받은 것이 온전한지도 이름과 견줘서 안다. 서버에서 사라진 것을 지우지 않는다.
set -euo pipefail

ZONE=${ZONE:-us-west1-a}
PROJECT=${PROJECT:-statcode}
INSTANCE=${INSTANCE:-playground}
DEST=${DEST:-backups}/files
REMOTE_DIR=/var/lib/blog/files

cd "$(dirname "$0")/.."
mkdir -p "$DEST"

echo "== 첨부 파일 =="
# 디렉터리는 첫 업로드 때 생긴다. 없는 것은 사고가 아니라 "아직 없다"이다.
LIST=$(gcloud compute ssh "$INSTANCE" --zone="$ZONE" --project="$PROJECT" \
  --tunnel-through-iap --command="if [ -d $REMOTE_DIR ]; then ls -1 $REMOTE_DIR; fi" | tr -d '\r')

GOT=0
HAVE=0
while IFS= read -r name; do
  [[ $name =~ ^[0-9a-f]{64}\.[a-z0-9]+$ ]] || continue
  if [[ -f $DEST/$name ]]; then
    HAVE=$((HAVE + 1))
    continue
  fi
  # 받는 도중에 끊긴 것이 진짜 이름으로 남으면 다음에 "이미 있다"가 된다.
  # </dev/null이 없으면 gcloud가 목록의 나머지 줄을 먹어 하나만 받고 끝난다.
  gcloud compute scp "$INSTANCE:$REMOTE_DIR/$name" "$DEST/.part" \
    --zone="$ZONE" --project="$PROJECT" --tunnel-through-iap </dev/null
  SUM=$(shasum -a 256 "$DEST/.part" | cut -d' ' -f1)
  if [[ $SUM != "${name%%.*}" ]]; then
    echo "내용이 이름과 다르다: $name (받은 것 $SUM)" >&2
    exit 1
  fi
  mv "$DEST/.part" "$DEST/$name"
  GOT=$((GOT + 1))
done <<< "$LIST"
echo "  $DEST: 새로 받음 $GOT · 이미 있음 $HAVE"
