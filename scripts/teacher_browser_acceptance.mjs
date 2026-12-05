import assert from "node:assert/strict";
import { createHash, randomUUID } from "node:crypto";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { spawn } from "node:child_process";
import { tmpdir } from "node:os";
import path from "node:path";

const baseURL = process.env.TEACHER_BROWSER_BASE_URL || "http://127.0.0.1:18770";
const hostFixture = process.env.TEACHER_HOST_FIXTURE;
const originalDir = process.env.TEACHER_ORIGINAL_DIR;
const browserFixture = process.env.TEACHER_BROWSER_FIXTURE || "/fixtures/synthetic-teacher.png";
const username = process.env.TEACHER_BROWSER_USERNAME;
const password = process.env.TEACHER_BROWSER_PASSWORD;
const marker = process.env.TEACHER_BROWSER_MARKER;
for (const [key, value] of Object.entries({ hostFixture, originalDir, username, password, marker })) {
  if (!value) throw new Error("missing required browser test configuration: " + key);
}
const original = await readFile(hostFixture);
const originalSHA256 = createHash("sha256").update(original).digest("hex");
assert.match(originalSHA256, /^[0-9a-f]{64}$/);
const profile = await mkdtemp(path.join(tmpdir(), "teacher-browser-cdp-"));
const chrome = spawn(process.env.CHROME_BIN || "google-chrome", [
  "--headless=new", "--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu",
  "--no-first-run", "--no-default-browser-check", "--remote-allow-origins=*",
  "--remote-debugging-port=0", "--user-data-dir=" + profile, "about:blank",
], { stdio: "ignore" });

let socket;
const pending = new Map();
let nextID = 0;
let browserClosed = false;
const networkStatuses = [];
function sleep(ms) { return new Promise(resolve => setTimeout(resolve, ms)); }

async function waitForDevToolsPort() {
  const activePort = path.join(profile, "DevToolsActivePort");
  for (let i = 0; i < 200; i++) {
    if (chrome.exitCode !== null) throw new Error("Chrome exited before opening its debugging port");
    try {
      const content = await readFile(activePort, "utf8");
      const port = Number(content.split(/\r?\n/, 1)[0]);
      if (Number.isInteger(port) && port > 0) return port;
    } catch {}
    await sleep(100);
  }
  throw new Error("Chrome did not open its debugging port");
}

function connectCDP(url) {
  return new Promise((resolve, reject) => {
    socket = new WebSocket(url);
    const timeout = setTimeout(() => reject(new Error("Chrome debugging connection timed out")), 10000);
    socket.addEventListener("open", () => { clearTimeout(timeout); resolve(); }, { once: true });
    socket.addEventListener("error", () => { clearTimeout(timeout); reject(new Error("Chrome debugging connection failed")); }, { once: true });
    socket.addEventListener("message", event => {
      let message;
      try { message = JSON.parse(String(event.data)); } catch { return; }
      if (message.method === "Network.responseReceived") {
        const url = message.params?.response?.url || "";
        if (url.includes("/api/v1/")) {
          const route = url.split("/api/v1/")[1].split("?")[0];
          if (route === "account-auth-mode" || route === "accounts/me" || route.startsWith("sessions") || route.includes("extraction-tasks") || route.startsWith("published-documents")) {
            networkStatuses.push(route + ":" + message.params.response.status);
          }
        }
      }
      if (!message.id) return;
      const waiter = pending.get(message.id);
      if (!waiter) return;
      pending.delete(message.id);
      clearTimeout(waiter.timer);
      if (message.error) waiter.reject(new Error("Chrome command failed: " + waiter.method));
      else waiter.resolve(message.result);
    });
    socket.addEventListener("close", () => {
      browserClosed = true;
      for (const waiter of pending.values()) {
        clearTimeout(waiter.timer);
        waiter.reject(new Error("Chrome debugging connection closed"));
      }
      pending.clear();
    });
  });
}

function cdp(method, params = {}) {
  if (!socket || socket.readyState !== WebSocket.OPEN || browserClosed) {
    return Promise.reject(new Error("Chrome debugging connection is unavailable"));
  }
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
  const response = await cdp("Runtime.evaluate", {
    expression, awaitPromise: true, returnByValue: true, userGesture: true,
  });
  if (response.exceptionDetails) throw new Error("Browser page evaluation failed");
  return response.result.value;
}

async function waitUntil(check, label, timeout = 20000) {
  const until = Date.now() + timeout;
  while (Date.now() < until) {
    if (await check()) return;
    await sleep(250);
  }
  throw new Error("Timed out waiting for " + label);
}

async function waitForBody(text, timeout = 20000) {
  try {
    await waitUntil(async () => (await evaluate("document.body?.innerText || ''")).includes(text), text, timeout);
  } catch {
    const body = (await evaluate("document.body?.innerText || ''")).replace(/\\s+/g, " ").slice(0, 500);
    throw new Error("Expected page text was not shown: " + text + "; visible text=" + body + "; API statuses=" + networkStatuses.join(","));
  }
}

async function assertNarrowViewport() {
  const sizes = await evaluate("({width: window.innerWidth, document: document.documentElement.scrollWidth, body: document.body.scrollWidth})");
  assert.equal(sizes.width, 375, "browser should use the 375px narrow viewport");
  assert.ok(sizes.document <= sizes.width && sizes.body <= sizes.width, "page must not overflow horizontally on a narrow screen");
}

async function focus(selector) {
  const { root } = await cdp("DOM.getDocument", { depth: 0, pierce: true });
  const { nodeId } = await cdp("DOM.querySelector", { nodeId: root.nodeId, selector });
  assert.ok(nodeId, "keyboard target should exist: " + selector);
  await cdp("DOM.focus", { nodeId });
}

async function fillByKeyboard(selector, text) {
  await focus(selector);
  await cdp("Input.insertText", { text });
}

async function pressTab() {
  await cdp("Input.dispatchKeyEvent", { type: "keyDown", key: "Tab", code: "Tab", windowsVirtualKeyCode: 9, nativeVirtualKeyCode: 9 });
  await cdp("Input.dispatchKeyEvent", { type: "keyUp", key: "Tab", code: "Tab", windowsVirtualKeyCode: 9, nativeVirtualKeyCode: 9 });
}

async function pressSpace() {
  await cdp("Input.dispatchKeyEvent", { type: "keyDown", key: " ", code: "Space", text: " ", unmodifiedText: " ", windowsVirtualKeyCode: 32, nativeVirtualKeyCode: 32 });
  await cdp("Input.dispatchKeyEvent", { type: "keyUp", key: " ", code: "Space", windowsVirtualKeyCode: 32, nativeVirtualKeyCode: 32 });
}

async function activateByTab(inputSelector, buttonSelector, tabs = 1) {
  await focus(inputSelector);
  for (let i = 0; i < tabs; i++) await pressTab();
  const active = await evaluate("document.activeElement === document.querySelector(" + JSON.stringify(buttonSelector) + ")");
  assert.equal(active, true, "keyboard navigation should focus " + buttonSelector);
  const enabled = await evaluate("!document.querySelector(" + JSON.stringify(buttonSelector) + ")?.disabled");
  assert.equal(enabled, true, "keyboard target should be enabled: " + buttonSelector);
  await pressSpace();
}

async function focusButtonNamed(name) {
  const { root } = await cdp("DOM.getDocument", { depth: 0, pierce: true });
  const expression = "Array.from(document.querySelectorAll('button')).find(x => x.textContent.trim() === " +
    JSON.stringify(name) + ")";
  const found = await cdp("Runtime.evaluate", { expression, returnByValue: false });
  if (found.exceptionDetails || !found.result.objectId) throw new Error("button not found: " + name);
  const { nodeId } = await cdp("DOM.requestNode", { objectId: found.result.objectId });
  await cdp("Runtime.releaseObject", { objectId: found.result.objectId });
  assert.ok(nodeId, "button should exist: " + name);
  await cdp("DOM.focus", { nodeId });
}

async function activateFocusedButton() {
  const active = await evaluate("document.activeElement instanceof HTMLButtonElement && !document.activeElement.disabled");
  assert.equal(active, true, "an enabled button should have keyboard focus");
  await pressSpace();
}

async function setByLabel(label, value) {
  const expression = "(() => { const label = Array.from(document.querySelectorAll('label')).find(x => x.textContent.trim().startsWith(" +
    JSON.stringify(label) + ")); const element = label?.querySelector('input,textarea'); if (!element) return false; " +
    "const proto = element.tagName === 'TEXTAREA' ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype; " +
    "Object.getOwnPropertyDescriptor(proto, 'value').set.call(element, " + JSON.stringify(value) + "); " +
    "element.dispatchEvent(new Event('input', {bubbles:true})); element.dispatchEvent(new Event('change', {bubbles:true})); return true; })()";
  assert.equal(await evaluate(expression), true, "labeled field should exist: " + label);
}

async function valueByLabel(label) {
  const expression = "(() => { const label = Array.from(document.querySelectorAll('label')).find(x => x.textContent.trim().startsWith(" +
    JSON.stringify(label) + ")); return label?.querySelector('input,textarea')?.value || ''; })()";
  return evaluate(expression);
}

async function setFile(pathInBrowser) {
  const { root } = await cdp("DOM.getDocument", { depth: 0, pierce: true });
  const { nodeId } = await cdp("DOM.querySelector", { nodeId: root.nodeId, selector: 'input[type="file"]' });
  assert.ok(nodeId, "synthetic file input should exist");
  await cdp("DOM.setFileInputFiles", { files: [pathInBrowser], nodeId });
}

async function integrityIsIntact(documentID) {
  const expression = "(async () => { const response = await fetch('/api/v1/teacher-information/documents/' + encodeURIComponent(" +
    JSON.stringify(documentID) + ") + '/integrity', {credentials:'same-origin'}); const body = await response.json(); " +
    "return {status: response.status, intact: body?.data?.intact === true}; })()";
  assert.deepEqual(await evaluate(expression), { status: 200, intact: true }, "teacher original must remain intact");
}

async function originalIsIdentical(documentID) {
  assert.match(documentID, /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/);
  const saved = await readFile(path.join(originalDir, documentID));
  assert.equal(saved.length, original.length, "stored original size must match the uploaded bytes");
  assert.equal(createHash("sha256").update(saved).digest("hex"), originalSHA256, "stored original SHA-256 must match the uploaded bytes");
  await integrityIsIntact(documentID);
}

async function navigate(pathname) {
  await cdp("Page.navigate", { url: new URL(pathname, baseURL).toString() });
  await waitUntil(async () => await evaluate("document.location.pathname === " + JSON.stringify(pathname) + " && document.readyState === 'complete'"), "page load");
}

try {
  const port = await waitForDevToolsPort();
  const targetsResponse = await fetch("http://127.0.0.1:" + port + "/json/list");
  assert.equal(targetsResponse.status, 200, "Chrome debugging endpoint should be available");
  const targets = await targetsResponse.json();
  const page = targets.find(target => target.type === "page" && target.webSocketDebuggerUrl);
  assert.ok(page, "Chrome should expose a page target");
  await connectCDP(page.webSocketDebuggerUrl);
  await cdp("Page.enable");
  await cdp("Page.bringToFront");
  await cdp("Runtime.enable");
  await cdp("DOM.enable");
  await cdp("Network.enable");
  await cdp("Emulation.setDeviceMetricsOverride", { width: 375, height: 812, deviceScaleFactor: 1, mobile: true });
  const versionResponse = await fetch("http://127.0.0.1:" + port + "/json/version");
  assert.equal(versionResponse.status, 200, "Chrome version endpoint should be available");
  const version = await versionResponse.json();
  console.log("Browser: " + version.Browser);

  await navigate("/positioning");
  await waitUntil(async () => {
    const text = await evaluate("document.body?.innerText || ''");
    return text.includes("账号登录") || text.includes("登录服务暂不可用");
  }, "account login form or explicit auth error");
  const loginPage = await evaluate("document.body?.innerText || ''");
  assert.ok(loginPage.includes("账号登录"), "account login page must be available: " + loginPage.replace(/\s+/g, " ").slice(0, 300));
  await fillByKeyboard('input[autocomplete="username"]', username);
  await fillByKeyboard('input[autocomplete="current-password"]', password);
  const inputLengths = await evaluate("({username:document.querySelector('input[autocomplete=\\\"username\\\"]')?.value.length || 0,password:document.querySelector('input[autocomplete=\\\"current-password\\\"]')?.value.length || 0})");
  assert.equal(inputLengths.username, username.length, "keyboard entry should reach the username field");
  assert.ok(inputLengths.password >= 15, "keyboard entry should reach the password field");
  await activateByTab('input[autocomplete="current-password"]', 'form button[type="submit"]');
  try {
    await waitUntil(async () => {
      const text = await evaluate("document.body?.innerText || ''");
      return text.includes("当前账号：" + username + "（教师）") || text.includes("登录失败") || text.includes("服务暂不可用");
    }, "teacher login result", 30000);
  } catch {}
  const loginResult = await evaluate("document.body?.innerText || ''");
  assert.ok(loginResult.includes("当前账号：" + username + "（教师）"), "teacher login failed: " + loginResult.replace(/\s+/g, " ").slice(0, 400) + "; API statuses=" + networkStatuses.join(","));
  await assertNarrowViewport();
  console.log("PASS: teacher login by keyboard and 375px layout");

  await navigate("/teacher-documents");
  await waitForBody("当前账号：" + username, 30000);
  await waitForBody("上传资料");
  await assertNarrowViewport();

  const missingDocumentID = randomUUID();
  await setByLabel("资料编号", missingDocumentID);
  const lookupInputState = await evaluate("(() => ({value:document.querySelector('section[aria-label=\\\"读取已有资料\\\"] input')?.value || '',active:document.activeElement?.getAttribute('aria-label') || document.activeElement?.tagName || '',disabled:document.querySelector('section[aria-label=\\\"读取已有资料\\\"] button[type=\\\"submit\\\"]')?.disabled ?? true}))()");
  assert.equal(lookupInputState.value, missingDocumentID, "document id should be held by the live page state");
  assert.equal(lookupInputState.disabled, false, "lookup button should be enabled before submission");
  await activateByTab('section[aria-label="读取已有资料"] input', 'section[aria-label="读取已有资料"] button[type="submit"]');
  console.log("PASS: keyboard Tab and Space submit document lookup");
  await waitForBody("资料不存在或不属于当前账号。", 15000);
  console.log("PASS: real missing-document failure shown safely");

  const title = "自动化虚构资料 " + marker;
  await setByLabel("资料标题", title);
  await setFile(browserFixture);
  await activateByTab('section[aria-label="教师资料"] > form input:not([type="file"])', 'section[aria-label="教师资料"] > form button[type="submit"]', 2);
  await waitForBody("已上传并提取文字，请核对后审核、发布。", 180000);
  const extractedText = await valueByLabel("核对后的正文");
  assert.ok(extractedText.includes("合成资料"), "real OCR output should include the synthetic fixture text");
  await waitForBody("状态：待审核");
  await assertNarrowViewport();
  console.log("PASS: direct upload and real OCR");

  const documentID = await valueByLabel("资料编号");
  assert.ok(documentID, "completed extraction should open its review document");
  await originalIsIdentical(documentID);

  await setByLabel("关键词", marker);
  await activateByTab('section[aria-label="已发布资料"] input', 'section[aria-label="已发布资料"] button[type="submit"]');
  await waitForBody("没有找到已发布资料。");
  console.log("PASS: pending review is not searchable");

  const reviewedText = "合成资料\n" + marker + "：仅用于自动化验收的虚构内容。";
  await setByLabel("核对后的正文", reviewedText);
  await setByLabel("来源院校或机构", "虚构机构 " + marker);
  await setByLabel("官方来源地址（https）", "https://example.invalid/teacher-e2e");
  await focusButtonNamed("保存审核");
  await activateFocusedButton();
  await waitForBody("审核内容已保存。");
  await focusButtonNamed("发布");
  await activateFocusedButton();
  await waitForBody("资料已发布，学生可在资料检索中使用。");
  await activateByTab('section[aria-label="已发布资料"] input', 'section[aria-label="已发布资料"] button[type="submit"]');
  await waitForBody(title);
  const resultText = await evaluate("document.querySelector('section[aria-label=\"已发布资料\"]')?.innerText || ''");
  assert.ok(resultText.includes(marker), "published search result should include the unique synthetic marker");
  await originalIsIdentical(documentID);
  console.log("PASS: review, publication, published search, original integrity");

  await focusButtonNamed("撤回");
  await activateFocusedButton();
  await waitForBody("资料已撤回，不再出现在检索结果中。");
  await activateByTab('section[aria-label="已发布资料"] input', 'section[aria-label="已发布资料"] button[type="submit"]');
  await waitForBody("没有找到已发布资料。");
  await originalIsIdentical(documentID);
  await assertNarrowViewport();
  console.log("PASS: withdrawal removes search result and retains the original");
  console.log("PASS: all teacher browser lifecycle checks");
} finally {
  if (socket && socket.readyState === WebSocket.OPEN) {
    try { socket.close(); } catch {}
  }
  if (!chrome.killed) chrome.kill("SIGTERM");
  await sleep(300);
  await rm(profile, { recursive: true, force: true });
}
