import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { spawn } from "node:child_process";
import { tmpdir } from "node:os";
import path from "node:path";

const baseURL = process.env.ACCOUNT_COMPOSE_BASE_URL;
const project = process.env.ACCOUNT_COMPOSE_PROJECT;
const envFile = process.env.ACCOUNT_COMPOSE_ENV_FILE;
const username = process.env.ACCOUNT_BROWSER_USERNAME;
const password = process.env.ACCOUNT_BROWSER_PASSWORD;
const newPassword = process.env.ACCOUNT_BROWSER_NEW_PASSWORD;
for (const [name, value] of Object.entries({ baseURL, project, envFile, username, password, newPassword })) {
  if (!value) throw new Error("missing account browser acceptance setting: " + name);
}
assert.match(username, /^ci-browser-[0-9]+$/);
assert.match(project, /^platform-account-[0-9]+-[0-9]+$/);
assert.equal(new URL(baseURL).origin, "http://127.0.0.1:18773", "account browser acceptance must target its isolated Compose web port");
assert.notEqual(password, newPassword);

const profile = await mkdtemp(path.join(tmpdir(), "account-browser-cdp-"));
const chrome = spawn(process.env.CHROME_BIN || "google-chrome", [
  "--headless=new", "--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu",
  "--no-first-run", "--no-default-browser-check", "--remote-allow-origins=*",
  "--remote-debugging-port=0", "--user-data-dir=" + profile, "about:blank",
], { stdio: "ignore" });

let socket;
let nextID = 0;
const pending = new Map();
const requests = [];
const responses = [];
let closed = false;
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));

async function connect() {
  const activePort = path.join(profile, "DevToolsActivePort");
  let port;
  for (let i = 0; i < 200; i++) {
    if (chrome.exitCode !== null) throw new Error("Chrome exited before opening its debugging port");
    try {
      const content = await readFile(activePort, "utf8");
      port = Number(content.split(/\r?\n/, 1)[0]);
      if (Number.isInteger(port) && port > 0) break;
    } catch {}
    await sleep(100);
  }
  if (!port) throw new Error("Chrome did not open its debugging port");
  const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const page = targets.find(target => target.type === "page");
  if (!page?.webSocketDebuggerUrl) throw new Error("Chrome page debugging endpoint is unavailable");
  socket = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error("Chrome debugging connection timed out")), 10000);
    socket.addEventListener("open", () => { clearTimeout(timer); resolve(); }, { once: true });
    socket.addEventListener("error", () => { clearTimeout(timer); reject(new Error("Chrome debugging connection failed")); }, { once: true });
  });
  socket.addEventListener("message", event => {
    let message;
    try { message = JSON.parse(String(event.data)); } catch { return; }
    if (message.method === "Network.requestWillBeSent") {
      const url = message.params?.request?.url || "";
      const route = url.includes("/api/v1/") ? url.split("/api/v1/")[1].split("?")[0] : "";
      if (route) requests.push({ route, method: message.params.request.method });
    }
    if (message.method === "Network.responseReceived") {
      const url = message.params?.response?.url || "";
      const route = url.includes("/api/v1/") ? url.split("/api/v1/")[1].split("?")[0] : "";
      if (route) responses.push({ route, status: message.params.response.status });
    }
    if (message.method === "Page.javascriptDialogOpening") {
      void command("Page.handleJavaScriptDialog", { accept: true });
    }
    if (message.id) {
      const waiter = pending.get(message.id);
      if (!waiter) return;
      pending.delete(message.id);
      clearTimeout(waiter.timer);
      if (message.error) waiter.reject(new Error("Chrome command failed: " + waiter.method));
      else waiter.resolve(message.result);
    }
  });
  socket.addEventListener("close", () => {
    closed = true;
    for (const waiter of pending.values()) {
      clearTimeout(waiter.timer);
      waiter.reject(new Error("Chrome debugging connection closed"));
    }
    pending.clear();
  });
}

function command(method, params = {}) {
  if (!socket || socket.readyState !== WebSocket.OPEN || closed) throw new Error("Chrome debugging connection is unavailable");
  const id = ++nextID;
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => {
      pending.delete(id);
      reject(new Error("Chrome command timed out: " + method));
    }, 15000);
    pending.set(id, { resolve, reject, timer, method });
    socket.send(JSON.stringify({ id, method, params }));
  });
}

async function evaluate(expression) {
  const result = await command("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true, userGesture: true });
  if (result.exceptionDetails) throw new Error("Browser page evaluation failed");
  return result.result.value;
}

async function waitForText(value, timeout = 20000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if ((await evaluate("document.body?.innerText || ''")).includes(value)) return;
    await sleep(200);
  }
  const visible = (await evaluate("document.body?.innerText || ''")).replace(/\s+/g, " ").slice(0, 400);
  const network = "requests=" + requests.map(item => `${item.method} ${item.route}`).join(",") +
    "; responses=" + responses.map(item => `${item.status} ${item.route}`).join(",");
  throw new Error("Browser did not show expected account state: " + value + "; visible=" + visible + "; " + network);
}

async function waitForNetwork(predicate, description, timeout = 20000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if (predicate()) return;
    await sleep(100);
  }
  throw new Error("Browser did not complete expected network action: " + description);
}

async function typeInto(selector, value) {
  const found = await evaluate(`(() => { const el=document.querySelector(${JSON.stringify(selector)}); if(!el) return false; el.focus(); return document.activeElement===el; })()`);
  assert.equal(found, true, "expected account form input is available");
  await pressKey("a", "KeyA", 65, 2);
  await pressKey("Backspace", "Backspace", 8);
  await command("Input.insertText", { text: value });
}

async function typeByLabel(label, value) {
  let found = false;
  const deadline = Date.now() + 15000;
  while (Date.now() < deadline) {
    found = await evaluate(`(() => { const el=Array.from(document.querySelectorAll('label')).find(x=>x.textContent.trim().startsWith(${JSON.stringify(label)}))?.querySelector('input'); if(!el) return false; el.focus(); return document.activeElement===el; })()`);
    if (found) break;
    await sleep(200);
  }
  assert.equal(found, true, "expected labeled account input is available: " + label);
  await pressKey("a", "KeyA", 65, 2);
  await pressKey("Backspace", "Backspace", 8);
  await command("Input.insertText", { text: value });
}

async function saveActiveSegment() {
  const clicked = await evaluate(`(() => { const btn=Array.from(document.querySelectorAll('fieldset.segment-active button')).find(x=>x.innerText.trim()==='保存本段'); if(!btn) return false; btn.click(); return true; })()`);
  assert.equal(clicked, true, "active segment save button should be clickable");
  await sleep(150);
}

async function pressKey(key, code, windowsVirtualKeyCode, modifiers = 0) {
  const nativeVirtualKeyCode = windowsVirtualKeyCode;
  const text = key === "Enter" ? "\r" : undefined;
  await command("Input.dispatchKeyEvent", { type: "keyDown", key, code, text, unmodifiedText: text, windowsVirtualKeyCode, nativeVirtualKeyCode, modifiers });
  await command("Input.dispatchKeyEvent", { type: "keyUp", key, code, windowsVirtualKeyCode, nativeVirtualKeyCode, modifiers });
}

async function waitForPath(pathname, timeout = 20000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if ((await evaluate("location.pathname")) === pathname) return;
    await sleep(200);
  }
  throw new Error("Browser did not reach " + pathname + "; visible=" + (await evaluate("document.body?.innerText || ''")).replace(/\s+/g, " ").slice(0, 200));
}

async function waitForAnyPath(paths, timeout = 20000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    const here = await evaluate("location.pathname");
    if (paths.includes(here)) return here;
    await sleep(200);
  }
  throw new Error("Browser did not reach any of " + paths.join("/") + "; visible=" + (await evaluate("document.body?.innerText || ''")).replace(/\s+/g, " ").slice(0, 200));
}

async function clickButtonLabel(label) {
  const clicked = await evaluate(`(() => { const el=Array.from(document.querySelectorAll('button')).find(x=>x.innerText.trim()===${JSON.stringify(label)}); if(!el) return false; el.click(); return true; })()`);
  assert.equal(clicked, true, "expected login action is clickable: " + label);
  await sleep(150);
}

async function pressEnterOnButton(label) {
  const focused = await evaluate(`(() => { const el=Array.from(document.querySelectorAll('button')).find(x=>x.innerText.trim()===${JSON.stringify(label)}); if(!el) return false; el.focus(); return document.activeElement===el; })()`);
  assert.equal(focused, true, "expected account action is keyboard focusable: " + label);
  await pressKey("Enter", "Enter", 13);
}

function hasRequest(method, route) { return requests.some(item => item.method === method && item.route === route); }
function hasResponse(status, route) { return responses.some(item => item.status === status && item.route === route); }
function compose(...args) {
  return execFileSync("docker", ["compose", "--env-file", envFile, "-p", project, "-f", "compose.yaml", "-f", "compose.account-acceptance.yaml", ...args], { encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] }).trim();
}
async function waitForAPI() {
  const deadline = Date.now() + 60000;
  while (Date.now() < deadline) {
    if (await evaluate("fetch('/api/v1/account-auth-mode',{cache:'no-store'}).then(r=>r.ok).catch(()=>false)")) return;
    await sleep(500);
  }
  throw new Error("account API did not recover after the isolated outage check");
}

try {
  await connect();
  await command("Page.enable");
  await command("Runtime.enable");
  await command("Network.enable");
  await command("Emulation.setDeviceMetricsOverride", { width: 375, height: 812, deviceScaleFactor: 1, mobile: false });
  await command("Page.navigate", { url: new URL("/login", baseURL).toString() });
  await waitForText("学生和教师用同一个入口");
  let width = await evaluate("({view:innerWidth,doc:document.documentElement.scrollWidth,body:document.body.scrollWidth})");
  assert.equal(width.view, 375);
  assert.ok(width.doc <= width.view && width.body <= width.view, "account page overflows at 375px");

  await clickButtonLabel("去注册");
  await waitForText("本页只开放学生注册");
  await typeInto('input[autocomplete="username"]', username);
  await typeInto('input[autocomplete="new-password"]', password);
  await pressKey("Enter", "Enter", 13);
  await waitForText("注册请求已提交");
  assert.ok(hasRequest("POST", "accounts"), "registration API request was not sent");
  assert.equal(requests.filter(item => item.method === "POST" && item.route === "sessions").length, 0, "registration auto-logged in");
  assert.ok((await evaluate("document.body.innerText")).includes("学生和教师用同一个入口"), "registration should leave the user signed out");

  await clickButtonLabel("去注册");
  await typeInto('input[autocomplete="new-password"]', password);
  await pressEnterOnButton("注册");
  await waitForNetwork(() => responses.filter(item => item.status === 200 && item.route === "accounts").length === 2, "duplicate registration response");
  assert.equal(requests.filter(item => item.method === "POST" && item.route === "accounts").length, 2, "repeat registration did not reach the generic registration path");
  assert.equal(requests.filter(item => item.method === "POST" && item.route === "sessions").length, 0, "repeat registration auto-logged in");

  await typeInto('input[autocomplete="username"]', username);
  await typeInto('input[autocomplete="current-password"]', "wrong-synthetic-password-123");
  await pressKey("Enter", "Enter", 13);
  await waitForText("账号或密码不正确");
  assert.ok(hasResponse(401, "sessions"), "wrong password did not receive the expected unauthorized response");

  await typeInto('input[autocomplete="username"]', username);
  await typeInto('input[autocomplete="current-password"]', password);
  compose("stop", "api");
  let apiStopped = true;
  try {
    await pressKey("Enter", "Enter", 13);
    await waitForText("登录服务暂不可用，请稍后重试");
  } finally {
    if (apiStopped) {
      compose("start", "api");
      apiStopped = false;
    }
  }
  await waitForAPI();

  await typeInto('input[autocomplete="username"]', username);
  await typeInto('input[autocomplete="current-password"]', password);
  await pressKey("Enter", "Enter", 13);
  await waitForAnyPath(["/information", "/positioning"]);
  assert.ok(hasResponse(200, "sessions"), "valid credentials did not sign in");
  await command("Page.navigate", { url: new URL("/positioning", baseURL).toString() });
  await waitForText("当前账号：" + username);

  // 新注册账号的档案表单是空的；真实用户必须先填必填项，脚本按同样路径填写。
  // 六段向导一次只显示一段：按真实用户路径填完本段、点「保存本段」再进下一段。
  await typeByLabel("本科院校", "示例验收院校");
  await typeByLabel("专业", "计算机");
  await saveActiveSegment();
  await typeByLabel("年级", "3");
  await typeByLabel("成绩 / 排名概况", "验收成绩区间B");
  await saveActiveSegment();
  await pressEnterOnButton("提交档案并生成定位报告");
  const resultDeadline = Date.now() + 20000;
  while (Date.now() < resultDeadline && !(await evaluate("Boolean(document.querySelector('pre')?.innerText.trim())"))) await sleep(200);
  assert.ok(await evaluate("Boolean(document.querySelector('pre')?.innerText.trim())"), "profile/report result was not shown");
  assert.ok(hasRequest("POST", "student-profiles") && hasRequest("POST", "location-reports"), "student profile/report APIs were not called");
  assert.ok(requests.some(item => item.method === "GET" && item.route.startsWith("location-reports/")), "student report readback request was not sent");
  assert.ok(!(await evaluate("document.body.innerText")).includes("提交失败"), "synthetic student profile/report submission failed");

  await typeByLabel("当前密码", password);
  await typeByLabel("新密码", newPassword);
  await pressEnterOnButton("修改密码");
  await waitForPath("/login");
  await waitForText("密码已修改，请重新登录");
  assert.ok(hasRequest("PUT", "accounts/me/password"), "password change API request was not sent");
  assert.ok(hasResponse(200, "accounts/me/password"), "password change was not accepted");

  await waitForPath("/login");
  await typeInto('input[autocomplete="username"]', username);
  await typeInto('input[autocomplete="current-password"]', password);
  await pressKey("Enter", "Enter", 13);
  await waitForText("账号或密码不正确");
  assert.ok(hasResponse(401, "sessions"), "old password remained usable after password change");

  await typeInto('input[autocomplete="username"]', username);
  await typeInto('input[autocomplete="current-password"]', newPassword);
  await pressKey("Enter", "Enter", 13);
  await waitForAnyPath(["/information", "/positioning"]);
  await command("Page.navigate", { url: new URL("/positioning", baseURL).toString() });
  await waitForText("当前账号：" + username);
  await pressEnterOnButton("退出登录");
  await waitForPath("/login");
  await waitForText("学生和教师用同一个入口");
  assert.ok(hasRequest("DELETE", "sessions/current"), "logout API request was not sent");
  assert.ok(!(await evaluate("document.body.innerText")).includes("当前账号：" + username), "logout left the account visible");

  width = await evaluate("({view:innerWidth,doc:document.documentElement.scrollWidth,body:document.body.scrollWidth})");
  assert.ok(width.doc <= width.view && width.body <= width.view, "account page overflows after the lifecycle at 375px");
  console.log("account browser acceptance: registration, invalid credentials, API outage recovery, keyboard login, password rotation, profile/report, logout, and 375px layout PASS");
} finally {
  try { await command("Browser.close"); } catch {}
  try { socket?.close(); } catch {}
  if (chrome.exitCode === null && chrome.signalCode === null) {
    const closedChrome = new Promise(resolve => chrome.once("close", resolve));
    await Promise.race([closedChrome, sleep(5000)]);
    if (chrome.exitCode === null && chrome.signalCode === null) {
      chrome.kill();
      await Promise.race([closedChrome, sleep(5000)]);
    }
  }
  await rm(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 250 });
}
