-- tooling을 Git과 CI/CD 두 분류로 나눈다. 데이터만 바꾸고 스키마는 그대로다.
--
-- tooling은 slug를 유지한 채 이름만 Git으로 바꾼다. 옛 주소와 표지가 그대로 산다.
-- CI/CD는 그 아래에 두며, 화면에서는 internal/db/navigation.go가 리눅스 & 쉘
-- 바로 아래로 올린다. 빈 DB와 tooling이 없는 DB에서는 아무 일도 하지 않는다.
-- 같은 결정은 재이관용으로 cmd/regroup과 internal/curation에도 적혀 있다.

UPDATE categories SET name = 'Git' WHERE slug = 'tooling' AND name = 'tooling';

INSERT INTO categories (parent_id, name, slug, sort_order)
SELECT id, 'CI/CD', 'ci-cd', 0 FROM categories
WHERE slug = 'tooling' AND parent_id IS NOT NULL
ON CONFLICT (slug) DO NOTHING;

UPDATE posts
SET category_id = (SELECT id FROM categories WHERE slug = 'ci-cd'),
    updated_at = datetime('now')
WHERE notion_page_id = '10e0901b-87f1-8037-8450-e3f1c2e42f07'
  AND category_id = (SELECT id FROM categories WHERE slug = 'tooling');

-- Git 표지에서 CI/CD로 떠난 글의 절을 걷는다. 웹에서 이미 고쳤으면 건드리지 않는다.
UPDATE posts
SET body = replace(body, '# 프로젝트 도구

> 코딩 / 프로그래밍 프로젝트를 도와줄 수 있는 도구.

[Github Project](/p/10e0901b-87f1-803b-8723-f1a10be11406)

[Github Action](/p/10e0901b-87f1-8037-8450-e3f1c2e42f07)', ''),
    updated_at = datetime('now')
WHERE id = (SELECT cover_post_id FROM categories WHERE slug = 'tooling')
  AND instr(body, '[Github Action](/p/10e0901b-87f1-8037-8450-e3f1c2e42f07)') > 0
  AND instr(body, '# 프로젝트 도구') > 0;
