"use strict";

// 只保存当前标签页的登录状态。接口返回的帖子 ID 始终按字符串处理。
const state = {
  token: sessionStorage.getItem("bluebell.token") ?? "",
  username: sessionStorage.getItem("bluebell.username") ?? "",
  communities: [],
  communityID: 0,
  page: 1,
  size: 8,
  order: "time",
  signup: false,
  resume: null,
  feedRequest: null,
  detailRequest: null,
  postID: "",
};
const el = (selector, parent = document) => parent.querySelector(selector);
const timeFormat = new Intl.DateTimeFormat("zh-CN", { dateStyle: "medium", timeStyle: "short" });
const feed = el("#feed");
const authDialog = el("#auth-dialog");
const composeDialog = el("#compose-dialog");
const detailDialog = el("#detail-dialog");
const authForm = el("#auth-form");
const composeForm = el("#compose-form");

async function api(path, options = {}) {
  const { method = "GET", data, signal } = options;
  const headers = {};
  if (data !== undefined) headers["Content-Type"] = "application/json";
  if (state.token) headers.Authorization = "Bearer " + state.token;
  const response = await fetch("/api/v1" + path, {
    method, headers, signal, body: data === undefined ? undefined : JSON.stringify(data),
  });
  const body = await response.json();
  if (body.code === 1000 && response.ok) return body.data;
  if (body.code === 1006 || body.code === 1007) clearSession();
  const message = typeof body.msg === "string" ? body.msg : Object.values(body.msg ?? {}).join("；");
  throw new Error(message || "请求失败，请稍后再试");
}

function writeFeedback(selector, message, tone = "error") {
  const node = el(selector);
  node.textContent = message;
  node.dataset.tone = tone;
}

function clearSession() {
  state.token = "";
  state.username = "";
  sessionStorage.removeItem("bluebell.token");
  sessionStorage.removeItem("bluebell.username");
  updateAccount();
}

function updateAccount() {
  el("#account").textContent = state.token ? state.username + " · 退出" : "登录 / 注册";
}

function showEmpty(title, description, action, label) {
  const panel = document.createElement("section");
  panel.className = "empty";
  const heading = document.createElement("h3");
  heading.textContent = title;
  const detail = document.createElement("p");
  detail.textContent = description;
  panel.append(heading, detail);
  if (action) {
    const button = document.createElement("button");
    button.className = "button primary";
    button.type = "button";
    button.textContent = label;
    button.addEventListener("click", action);
    panel.append(button);
  }
  feed.replaceChildren(panel);
}

function selectCommunity(id) {
  state.communityID = id;
  state.page = 1;
  renderCommunities();
  const selected = state.communities.find((community) => community.id === id);
  el("#board-title").textContent = selected?.name ?? "社区广场";
  el("#board-copy").textContent = selected ? "浏览 " + selected.name + " 中的讨论。" : "在这里分享问题、经验和日常发现。";
  loadFeed();
}

function renderCommunities() {
  const list = el("#communities");
  list.replaceChildren();
  for (const community of [{ id: 0, name: "全部讨论" }, ...state.communities]) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "community-button";
    button.setAttribute("aria-pressed", String(state.communityID === community.id));
    const mark = document.createElement("span");
    mark.className = "community-symbol";
    mark.setAttribute("aria-hidden", "true");
    mark.textContent = community.id ? community.name[0] : "⌂";
    button.append(mark, document.createTextNode(community.name));
    button.addEventListener("click", () => selectCommunity(community.id));
    list.append(button);
  }
}

async function loadCommunities() {
  try {
    state.communities = await api("/community");
    el("#community-note").textContent = "";
    renderCommunities();
  } catch (error) {
    el("#community-note").textContent = "社区加载失败：" + error.message;
  }
}

function byline(post) {
  const created = new Date(post.create_time);
  return (post.author_name || "未知作者") + (Number.isNaN(created.getTime()) ? "" : " · " + timeFormat.format(created));
}

function voteLabel(post) {
  return post.vote_num + " 赞成";
}

function renderPost(post) {
  // 内容来自用户，统一用 textContent 放进页面。
  const card = el("#post-template").content.cloneNode(true);
  el(".post-community", card).textContent = post.community?.name ?? "社区 " + post.community_id;
  el(".post-byline", card).textContent = byline(post);
  el(".post-excerpt", card).textContent = post.content;
  el(".post-votes", card).textContent = voteLabel(post);
  const title = el(".post-title", card);
  title.textContent = post.title;
  title.addEventListener("click", () => openPost(post.id));
  return card;
}

async function loadFeed() {
  // 连续切换社区或排序时取消旧查询，避免旧结果盖掉新页面。
  state.feedRequest?.abort();
  const request = new AbortController();
  state.feedRequest = request;
  const query = new URLSearchParams({ page: state.page, page_size: state.size, order: state.order });
  if (state.communityID) query.set("community_id", state.communityID);
  el("#feed-status").textContent = "正在加载帖子";
  el("#pagination").hidden = true;
  showEmpty("正在加载", "正在获取社区帖子。");
  try {
    const posts = await api("/posts2?" + query, { signal: request.signal });
    if (request.signal.aborted) return;
    if (posts.length === 0) {
      if (state.page === 1) {
        showEmpty("这里还没有帖子", "可以发布一条讨论，或切换社区查看其他帖子。", openComposer, "发布帖子");
      } else {
        showEmpty("这一页没有帖子", "可以返回上一页继续浏览。");
      }
    } else {
      feed.replaceChildren(...posts.map(renderPost));
    }
    el("#feed-status").textContent = "已加载 " + posts.length + " 条帖子";
    el("#pagination").hidden = state.page === 1 && posts.length < state.size;
    el("#page-number").textContent = "第 " + state.page + " 页";
    el("#previous").disabled = state.page <= 1;
    el("#next").disabled = posts.length < state.size;
  } catch (error) {
    if (request.signal.aborted) return;
    el("#feed-status").textContent = "帖子加载失败";
    showEmpty("帖子加载失败", error.message, loadFeed, "重试");
  }
}

function setAuthMode(signup) {
  state.signup = signup;
  el("#auth-heading").textContent = signup ? "注册 Bluebell" : "登录 Bluebell";
  el("#auth-submit").textContent = signup ? "注册" : "登录";
  el("#auth-switch").textContent = signup ? "已有账号？去登录" : "没有账号？去注册";
  el("#confirm-row").hidden = !signup;
  authForm.elements.re_password.required = signup;
  authForm.elements.password.autocomplete = signup ? "new-password" : "current-password";
  writeFeedback("#auth-feedback", "");
}

function openAuth(resume = null) {
  state.resume = resume;
  setAuthMode(false);
  if (!authDialog.open) authDialog.showModal();
}

async function openComposer() {
  if (!state.token) {
    openAuth(openComposer);
    return;
  }
  if (!state.communities.length) await loadCommunities();
  const select = composeForm.elements.community_id;
  select.replaceChildren(new Option("选择一个社区", ""));
  for (const community of state.communities) {
    select.add(new Option(community.name, String(community.id)));
  }
  select.value = state.communityID ? String(state.communityID) : "";
  writeFeedback("#compose-feedback", state.communities.length ? "" : "暂时没有可用社区");
  if (!composeDialog.open) composeDialog.showModal();
}

function renderDetail(post) {
  el("#detail-heading").textContent = post.title;
  const meta = document.createElement("p");
  meta.className = "post-meta";
  meta.textContent = [post.community?.name, byline(post), voteLabel(post)].filter(Boolean).join(" · ");
  const content = document.createElement("p");
  content.className = "detail-body";
  content.textContent = post.content;
  el("#detail").replaceChildren(meta, content);
  el("#vote-controls").hidden = false;
}

async function openPost(id) {
  state.postID = id;
  state.detailRequest?.abort();
  const request = new AbortController();
  state.detailRequest = request;
  el("#detail-heading").textContent = "帖子详情";
  el("#detail").textContent = "加载中…";
  el("#vote-controls").hidden = true;
  writeFeedback("#detail-feedback", "");
  if (!detailDialog.open) detailDialog.showModal();
  try {
    const post = await api("/post/" + encodeURIComponent(id), { signal: request.signal });
    if (!request.signal.aborted) {
      renderDetail(post);
    }
  } catch (error) {
    if (!request.signal.aborted) {
      el("#detail").textContent = "";
      writeFeedback("#detail-feedback", error.message);
    }
  }
}

el("#account").addEventListener("click", () => {
  if (state.token) clearSession();
  else openAuth();
});
el("#compose").addEventListener("click", openComposer);
el("#auth-switch").addEventListener("click", () => setAuthMode(!state.signup));
document.querySelectorAll("[data-close]").forEach((button) => {
  button.addEventListener("click", () => button.closest("dialog").close());
});
document.querySelectorAll("[data-order]").forEach((button) => {
  button.addEventListener("click", () => {
    state.order = button.dataset.order;
    state.page = 1;
    document.querySelectorAll("[data-order]").forEach((tab) => {
      tab.setAttribute("aria-pressed", String(tab === button));
    });
    loadFeed();
  });
});
el("#previous").addEventListener("click", () => { state.page--; loadFeed(); });
el("#next").addEventListener("click", () => { state.page++; loadFeed(); });

authForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const submit = el("#auth-submit");
  submit.disabled = true;
  el("#auth-switch").disabled = true;
  const data = Object.fromEntries(new FormData(authForm));
  try {
    if (state.signup) {
      await api("/signup", { method: "POST", data });
      setAuthMode(false);
      writeFeedback("#auth-feedback", "注册成功，现在可以登录。", "ok");
    } else {
      const { username, password } = data;
      state.token = await api("/login", { method: "POST", data: { username, password } });
      state.username = username;
      sessionStorage.setItem("bluebell.token", state.token);
      sessionStorage.setItem("bluebell.username", state.username);
      updateAccount();
      authDialog.close();
      authForm.reset();
      const resume = state.resume;
      state.resume = null;
      if (resume) await resume();
    }
  } catch (error) {
    writeFeedback("#auth-feedback", error.message);
  } finally {
    submit.disabled = false;
    el("#auth-switch").disabled = false;
  }
});

composeForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const submit = el("button[type=submit]", composeForm);
  submit.disabled = true;
  const data = Object.fromEntries(new FormData(composeForm));
  data.community_id = Number(data.community_id);
  try {
    const id = await api("/post", { method: "POST", data });
    composeDialog.close();
    composeForm.reset();
    selectCommunity(data.community_id);
    await openPost(id);
  } catch (error) {
    writeFeedback("#compose-feedback", error.message);
  } finally {
    submit.disabled = false;
  }
});

const voteButtons = document.querySelectorAll("[data-vote]");
voteButtons.forEach((button) => button.addEventListener("click", async () => {
  if (!state.token) {
    openAuth(() => writeFeedback("#detail-feedback", "已登录，请选择投票方向。", "ok"));
    return;
  }
  const postID = state.postID;
  voteButtons.forEach((control) => { control.disabled = true; });
  try {
    await api("/vote", { method: "POST", data: { post_id: postID, direction: button.dataset.vote } });
    loadFeed();
    if (detailDialog.open && state.postID === postID) {
      const post = await api("/post/" + encodeURIComponent(postID));
      if (detailDialog.open && state.postID === postID) {
        renderDetail(post);
        writeFeedback("#detail-feedback", "投票已更新", "ok");
      }
    }
  } catch (error) {
    if (state.postID === postID) writeFeedback("#detail-feedback", error.message);
  } finally {
    voteButtons.forEach((control) => { control.disabled = false; });
  }
}));

updateAccount();
renderCommunities();
loadCommunities();
loadFeed();
