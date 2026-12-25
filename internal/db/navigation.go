package db

// NavigationCTE는 공개 화면과 Admin이 공유하는 읽기 전용 분류 경로다.
// 이관 원본의 두 갈래가 모두 있을 때만 tooling 표지와 그 하위 분류를
// 리눅스 & 쉘 바로 아래에 나란히 둔다. 3단계 깊이와 기존 글·표지 ID를 유지한다.
// 글 공개 여부는 각 store에서, 삭제 가능 여부는 원본 categories에서 판단한다.
const NavigationCTE = `WITH RECURSIVE dev_tools AS (
    SELECT d.id AS dev_id, l.id AS linux_id, t.id AS tooling_id
    FROM categories d
    JOIN categories l ON l.parent_id = d.id AND l.slug = '리눅스-쉘'
    JOIN categories t ON t.parent_id = d.id AND t.slug = 'tooling'
    WHERE d.slug = 'dev' AND d.parent_id IS NULL
), nav_categories AS MATERIALIZED (
    SELECT c.id, c.name, c.slug, c.sort_order, c.cover_post_id, c.source_name,
           CASE WHEN c.id = p.tooling_id OR c.parent_id = p.tooling_id
                THEN p.linux_id ELSE c.parent_id END AS parent_id
    FROM categories c LEFT JOIN dev_tools p ON 1
) `
