import assert from "node:assert/strict";

// 在独立的开发数据库上运行，因为测试会创建真实账号和帖子。
const base = process.argv[2] ?? "http://127.0.0.1:8081";
const username = "smoke_" + Date.now();
const password = "BluebellSmoke-2026";
const auth = {};

async function request(path, { method = "GET", data, token, code = 1000 } = {}) {
  const headers = {};
  if (data !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers.Authorization = "Bearer " + token;
  const response = await fetch(base + "/api/v1" + path, {
    method, headers, body: data === undefined ? undefined : JSON.stringify(data),
  });
  const json = await response.json();
  assert.equal(response.status, 200, path);
  assert.equal(json.code, code, path + " " + JSON.stringify(json));
  return json.data;
}

async function step(title, verify) {
  await verify();
  console.log("PASS " + title);
}

await step("TC-01 健康检查与 Swagger", async () => {
  assert.equal(await (await fetch(base + "/ping")).text(), "pong");
  const response = await fetch(base + "/swagger/doc.json");
  assert.equal(response.status, 200);
  assert.ok((await response.json()).paths["/posts2"]);
});
await step("TC-02 注册、重复注册、错误密码及正确登录", async () => {
  const signup = { username, password, re_password: password };
  await request("/signup", { method: "POST", data: signup });
  await request("/signup", { method: "POST", data: signup, code: 1002 });
  await request("/login", {
    method: "POST", data: { username, password: "wrong" }, code: 1004,
  });
  auth.token = await request("/login", { method: "POST", data: { username, password } });
  assert.ok(auth.token);
});

const oldPost = { community_id: 1, title: "从标准库开始学 Go", content: "从一个可以运行的小程序出发，逐步认识 Go 的包、错误和测试。" };
let oldID;
let newID;
let otherID;
await step("TC-03 游客读社区，创建帖子需要登录并校验社区", async () => {
  assert.ok((await request("/community")).some((item) => item.id === 1));
  assert.equal((await request("/community/1")).name, "Go");
  await request("/post", { method: "POST", data: oldPost, code: 1006 });
  await request("/post", {
    method: "POST", data: { ...oldPost, community_id: 99999 },
    token: auth.token, code: 1008,
  });
  oldID = await request("/post", { method: "POST", data: oldPost, token: auth.token });
  // 等到下一个自然秒，使时间排序与热度排序各自可判定。
  await new Promise((done) => setTimeout(done, 1350));
  newID = await request("/post", {
    method: "POST",
    data: { ...oldPost, title: "如何定位一次 HTTP 请求失败" },
    token: auth.token,
  });
  otherID = await request("/post", {
    method: "POST",
    data: { ...oldPost, community_id: 2, title: "用具体例子理解切片" },
    token: auth.token,
  });
  assert.match(oldID, /^[0-9]+$/);
});

function vote(direction, code = 1000) {
  return request("/vote", {
    method: "POST", data: { post_id: oldID, direction }, token: auth.token, code,
  });
}

await step("TC-04 赞成、重复、反对切换、取消以及票数展示", async () => {
  assert.equal((await request("/post/" + oldID)).vote_num, 0);
  await vote("1");
  await vote("1", 1001);
  assert.equal((await request("/post/" + oldID)).vote_num, 1);
  await vote("-1");
  assert.equal((await request("/post/" + oldID)).vote_num, 0);
  await vote("0");
  await vote("1");
});

await step("TC-05 分区过滤、时间与热度、分页及稳定组装", async () => {
  const recent = await request("/posts2?page=1&page_size=2&community_id=1&order=time");
  const hot = await request("/posts2?page=1&page_size=2&community_id=1&order=score");
  assert.deepEqual(recent.map((post) => post.id), [newID, oldID]);
  assert.equal(hot[0].id, oldID);
  assert.ok(hot.every((post) => post.community.id === 1 && post.id !== otherID));
  assert.equal(hot[0].author_name, username);
  assert.equal(hot[0].vote_num, 1);
  const next = await request("/posts2?page=2&page_size=1&community_id=1&order=time");
  assert.equal(next[0].id, oldID);
  assert.deepEqual(await request("/posts2?page=999&page_size=1&community_id=1"), []);
});

await step("TC-06 非法查询与不存在的帖子", async () => {
  await request("/posts2?page_size=0", { code: 1001 });
  await request("/posts2?order=oops", { code: 1001 });
  await request("/post/9223372036854775807", { code: 1009 });
});
