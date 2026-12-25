// 선택 검사. Node 22+, 별도 설치된 Playwright와 Chromium이 필요하다.
// CGO_ENABLED=0 go build -o /tmp/blog-check ./cmd/blog
// node scripts/admin-browser.cjs /tmp/blog-check
const { chromium } = require(process.env.PLAYWRIGHT_PATH || "playwright");
const fs = require("node:fs");
const assert = require("node:assert/strict");
const { createHash, randomBytes } = require("node:crypto");
const { spawn } = require("node:child_process");
const { once } = require("node:events");
const { createServer } = require("node:net");
const { tmpdir } = require("node:os");
const { join, resolve } = require("node:path");
const { setTimeout: delay } = require("node:timers/promises");

async function run(browser, scenario, width, colorScheme) {
  const listener = createServer().listen(0, "127.0.0.1");
  await once(listener, "listening");
  const addr = "127.0.0.1:" + listener.address().port;
  await new Promise((done) => listener.close(done));
  const url = "http://" + addr;
  const dir = fs.mkdtempSync(join(tmpdir(), "cms-browser-"));
  // 각 경우가 별도 DB와 요청 한도를 사용한다. 환경변수와 기존 DB 경로는 전달하지 않는다.
  // 포트를 다시 바인딩하는 사이 다른 서버가 차지해도 그쪽에 쓰지 않는다.
  const marker = randomBytes(32);
  const name = createHash("sha256").update(marker).digest("hex") + ".mp4";
  fs.mkdirSync(join(dir, "files"));
  fs.writeFileSync(join(dir, "files", name), marker);
  const srv = spawn(
    resolve(process.argv[2]),
    ["-admin", "-admin-no-auth", "-db", join(dir, "test.db"), "-addr", addr],
    { cwd: dir, env: {}, stdio: "ignore" },
  );
  const stopped = once(srv, "exit").catch((e) => e);
  try {
    let ready = false;
    for (let n = 0; n < 80; n++) {
      if (srv.exitCode !== null || !srv.pid) break;
      try {
        const res = await fetch(url + "/files/" + name, {
          redirect: "error",
          signal: AbortSignal.timeout(1000),
        });
        if (
          res.ok &&
          res.headers.get("content-length") === String(marker.length) &&
          marker.equals(Buffer.from(await res.arrayBuffer()))
        ) {
          ready = true;
          break;
        }
      } catch {}
      await delay(100);
    }
    assert.ok(ready && srv.exitCode === null, "임시 서버를 시작하지 못했습니다");
    const p = await browser.newPage({ viewport: { width, height: 850 }, colorScheme });
    p.setDefaultTimeout(6000);
    const errors = [];
    p.on("pageerror", (e) => errors.push(e.message));
    await p.route("**/*", (r) => (new URL(r.request().url()).origin === url ? r.continue() : r.abort()));
    await scenario(p, url, width, colorScheme);
    assert.deepEqual(errors, []);
    await p.close();
    console.log("PASS", scenario.name, width, colorScheme);
  } finally {
    srv.kill();
    await stopped;
    fs.rmSync(dir, { recursive: true, force: true });
  }
}
async function markdownFiles(p, url, width, colorScheme) {
  await p.goto(url + "/admin/new");
  const btn = (name) => p.getByRole("button", { name, exact: true });
  await p.locator(".ProseMirror").first().waitFor();
  await btn("원문 편집").click();
  const raw = p.getByLabel("마크다운 원문");
  await raw.fill("old");
  const chooseBytes = (buffer) =>
    p.locator('input[accept*=".md"]').setInputFiles({ name: "try.md", mimeType: "text/markdown", buffer });
  await chooseBytes(Buffer.alloc(600000, 92));
  await p.getByText(/저장 요청이 1MB/).waitFor();
  assert.equal(await raw.inputValue(), "old");
  p.once("dialog", (d) => d.accept());
  await chooseBytes(Buffer.alloc(0));
  await p.waitForFunction(() => document.querySelector(".ad-pane-doc textarea").value === "");
  await raw.fill("old");
  const sample =
    "# 한글\r\n\r\n~~~go\r\nvar i int\r\n~~~\r\n\r\n$$\r\nx+y\r\n$$\r\n\r\n<details>test</details>\r\n\r\n:::anim sort-bubble\r\n";
  const pick = () =>
    p
      .locator('input[accept*=".md"]')
      .setInputFiles({ name: "sample.md", mimeType: "text/markdown", buffer: Buffer.from(sample) });
  const dismissed = p.waitForEvent("dialog").then((d) => d.dismiss());
  await pick();
  await dismissed;
  assert.equal(await raw.inputValue(), "old");
  p.once("dialog", (d) => d.accept());
  await pick();
  await p.waitForFunction(() => document.querySelector(".ad-pane-doc textarea").value.startsWith("# 한글"));
  await btn("블록 편집").click();
  const [file] = await Promise.all([p.waitForEvent("download"), btn("내보내기").click()]);
  assert.equal(fs.readFileSync(await file.path(), "utf8"), sample);
  await btn("원문 편집").click();
  assert.equal(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  await p.locator("#ad-title").fill("case-" + width + colorScheme);
  const res = p.waitForResponse((r) => r.request().method() === "POST" && r.url().endsWith("/posts"));
  await p.keyboard.press("Control+s");
  const resp = await res;
  assert.equal(resp.status(), 201);
  const saved = await resp.json();
  assert.equal(saved.body, sample);
  // 두 번째 편집기의 정적 자산 요청 전에 서버 요청 한도 회복을 기다린다.
  await delay(2100);
  await p.goto(url + "/admin/edit/" + saved.slug);
  await btn("원문 편집").click();
  assert.equal(await raw.inputValue(), sample.replaceAll("\r", ""));
  await raw.fill("unsaved");
  const other = await p.request.put(url + "/api/admin/posts/" + saved.slug, {
    headers: { Origin: url },
    data: { title: saved.title, slug: saved.slug, body: "other", status: "draft", rev: saved.rev },
  });
  assert.equal(other.status(), 200);
  const conflict = p.waitForResponse((r) => r.request().method() === "PUT");
  await p.keyboard.press("Control+s");
  assert.equal((await conflict).status(), 409);
  assert.equal(await raw.inputValue(), "unsaved");
}
async function blockActions(p, url, width, colorScheme) {
  await p.goto(url + "/admin/new");
  const btn = (name) => p.getByRole("button", { name, exact: true });
  await p.locator(".ProseMirror").first().waitFor();
  const blocks = ["##  Heading ##", "<details>raw</details>", "*   one\n*   two"];
  const text = (...ids) => ids.map((i) => blocks[i]).join("\n\n");
  await btn("원문 편집").click();
  const raw = p.getByLabel("마크다운 원문");
  await raw.fill(text(0, 1, 2));
  await btn("블록 편집").click();
  const check = async (...ids) => {
    const [file] = await Promise.all([p.waitForEvent("download"), btn("내보내기").click()]);
    assert.equal(fs.readFileSync(await file.path(), "utf8"), text(...ids));
    await p.locator(".ProseMirror").first().focus();
  };
  const key = (k) => p.keyboard.press(k);
  await key("Control+Home");
  await key("Alt+ArrowDown");
  await check(1, 0, 2);
  await key("ControlOrMeta+z");
  await check(0, 1, 2);
  await key("ControlOrMeta+Shift+z");
  await check(1, 0, 2);
  await key("Alt+Shift+ArrowDown");
  await check(1, 0, 0, 2);
  await key("ControlOrMeta+z");
  await check(1, 0, 2);
  await p.locator(".ProseMirror h2").first().hover();
  await p.locator("#block-tools summary").click();
  const up = p.locator("[data-block-action=up]");
  await up.waitFor();
  assert.equal(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  await up.click();
  await check(0, 1, 2);
}
async function revision(p, url, width, colorScheme) {
  const slug = "case-" + width + colorScheme;
  const sample = "before 😀\r\n\r\n한국어\r\n두 줄\r\n\r\nafter";
  const saved = await (
    await p.request.post(url + "/api/admin/posts", {
      headers: { Origin: url },
      data: { title: slug, slug, status: "draft", body: sample },
    })
  ).json();
  assert.equal(saved.body, sample);
  const requests = [];
  let hold;
  const held = new Promise((resolve) => (hold = resolve));
  await p.route("**/ai-revise", async (r) => {
    requests.push(r.request().postDataJSON());
    if (requests.length === 3) await held;
    await r.fulfill({ json: { title: "changed title", body: "제안" } });
  });
  await p.goto(url + "/admin/edit/" + slug);
  const btn = (name) => p.getByRole("button", { name, exact: true });
  await btn("원문 편집").click();
  await p.locator(".ad-ai-edit summary").click();
  const check = p.getByLabel("원문에서 선택한 부분만 수정");
  await check.check();
  await p.locator(".ad-ai-instruction").fill("다듬기");
  const raw = p.getByLabel("마크다운 원문");
  const ask = () => btn("AI 수정안 받기").click();
  await ask();
  assert.equal(requests.length, 0);
  const select = () =>
    raw.evaluate((e) => e.setSelectionRange(e.value.indexOf("한국"), e.value.indexOf("줄") + 3));
  await select();
  await ask();
  await btn("취소").click();
  assert.equal(requests[0].body, "한국어\r\n두 줄\r\n\r\n");
  assert.equal(await raw.inputValue(), sample.replaceAll("\r", ""));
  await select();
  await ask();
  await btn("편집기에 적용").waitFor();
  await btn("편집기에 적용").click();
  assert.equal(await p.locator("#ad-title").inputValue(), slug);
  const [file] = await Promise.all([p.waitForEvent("download"), btn("내보내기").click()]);
  assert.equal(fs.readFileSync(await file.path(), "utf8"), sample.replace("한국어\r\n두 줄", "제안"));
  await check.uncheck();
  await ask();
  await p.getByRole("button", { name: /AI가 수정하는 중/ }).waitFor();
  await raw.fill("newer");
  hold();
  await p.getByText(/동안 편집 내용이 바뀌었다/).waitFor();
  assert.equal(await raw.inputValue(), "newer");
  assert.equal((await (await p.request.get(url + "/api/admin/posts/" + slug)).json()).body, sample);
}
async function categories(p, url, width, colorScheme) {
  const req = p.request,
    headers = { Origin: url };
  const suffix = width + colorScheme;
  const cat = await (
    await req.post(url + "/api/admin/categories", { headers, data: { name: "cat-" + suffix } })
  ).json();
  assert.ok(cat.id);
  const slug = "post-" + suffix;
  const saved = await (
    await req.post(url + "/api/admin/posts", {
      headers,
      data: { slug, title: slug, body: "hello", status: "published", categoryId: cat.id },
    })
  ).json();
  assert.equal(saved.categoryId, cat.id);
  {
    for (const path of ["/p/" + slug, "/cat-" + suffix]) {
      await p.goto(url + path);
      assert.equal(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
      assert.equal(
        await p.locator('[data-inline-edit],script[src*="inline-edit"],[contenteditable=true]').count(),
        0,
      );
      if (path.startsWith("/p/"))
        await p
          .locator('a[href="/admin/edit/' + slug + '"]')
          .first()
          .waitFor();
      else await p.locator('a[href="/admin/data"]').first().waitFor();
    }
  }
  await p.route("**/api/admin/categories", (r) =>
    r.fulfill(
      colorScheme === "dark"
        ? { status: 503, json: { error: "test" } }
        : { status: 200, json: { categories: [] } },
    ),
  );
  await p.goto(url + "/admin/edit/" + slug);
  await p.locator("#ad-title").fill("changed");
  async function save() {
    const answer = p.waitForResponse((r) => r.request().method() === "PUT");
    await p.keyboard.press("Control+s");
    const resp = await answer;
    assert.equal(resp.status(), 200);
    return resp.json();
  }
  assert.equal((await save()).categoryId, cat.id);
  await p.unroute("**/api/admin/categories");
  if (colorScheme === "dark") {
    // 새로고침은 캐시를 비우므로 같은 탭의 목록에서 다시 연다.
    await p.locator("dialog[open]").waitFor();
    await p.keyboard.press("Escape");
    await p.locator(".ad-back").click();
    await p.locator("a.ad-title").click();
    await p.locator("#ad-category option").filter({ hasText: cat.name }).waitFor({ state: "attached" });
  } else {
    // 성공했지만 오래된 응답은 페이지를 새로 열어 갱신한다.
    await delay(2300);
    await p.reload();
  }
  await p.locator(".ad-meta summary").click();
  await p.locator("#ad-category").selectOption("");
  assert.equal((await save()).categoryId, null);
}
async function main() {
  assert.ok(process.argv[2], "테스트할 blog 바이너리 경로가 필요합니다");
  const browser = await chromium.launch();
  try {
    for (const scenario of [markdownFiles, blockActions, revision, categories])
      for (const width of [375, 1280])
        for (const theme of ["light", "dark"]) await run(browser, scenario, width, theme);
  } finally {
    await browser.close();
  }
}
main().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
