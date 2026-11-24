import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";

const baseURL = process.env.ACCOUNT_COMPOSE_BASE_URL;
const project = process.env.ACCOUNT_COMPOSE_PROJECT;
const envFile = process.env.ACCOUNT_COMPOSE_ENV_FILE;
const studentUsername = process.env.ACCOUNT_COMPOSE_STUDENT_USERNAME;
const studentPassword = process.env.ACCOUNT_COMPOSE_STUDENT_PASSWORD;
const teacherUsername = process.env.ACCOUNT_COMPOSE_TEACHER_USERNAME;
const teacherPassword = process.env.ACCOUNT_COMPOSE_TEACHER_PASSWORD;
const rootPassword = process.env.MYSQL_ROOT_PASSWORD;
const database = process.env.MYSQL_DATABASE;

for (const [name, value] of Object.entries({ baseURL, project, envFile, studentUsername, studentPassword, teacherUsername, teacherPassword, rootPassword, database })) {
  if (!value) throw new Error("missing account Compose acceptance setting: " + name);
}
assert.match(project, /^platform-account-[a-z0-9-]+$/);
assert.match(studentUsername, /^ci-student-[0-9]+$/);
assert.match(teacherUsername, /^ci-teacher-[0-9]+$/);

const compose = (...args) => execFileSync("docker", ["compose", "--env-file", envFile, "-p", project, "-f", "compose.yaml", "-f", "compose.account-acceptance.yaml", ...args], { encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] }).trim();
const queryDatabase = statement => execFileSync("docker", [
  "compose", "--env-file", envFile, "-p", project, "-f", "compose.yaml", "-f", "compose.account-acceptance.yaml",
  "exec", "-T", "-e", "MYSQL_PWD", "mysql", "mysql", "--protocol=TCP", "-uroot", "-N", "-B", database, "-e", statement,
], { encoding: "utf8", env: { ...process.env, MYSQL_PWD: rootPassword }, stdio: ["ignore", "pipe", "pipe"] }).trim();
async function request(path, { method = "GET", body, cookie, headers = {} } = {}) {
  const response = await fetch(new URL(path, baseURL), {
    method,
    headers: {
      ...(body === undefined ? {} : { "Content-Type": "application/json" }),
      ...(cookie ? { Cookie: cookie } : {}),
      ...headers,
    },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(10000),
  });
  const text = await response.text();
  let envelope;
  try { envelope = JSON.parse(text); } catch { throw new Error("account acceptance returned non-JSON for " + path); }
  return { response, envelope, text };
}
function assertResponse(result, status, code, label) {
  assert.equal(result.response.status, status, label + " status: " + result.text);
  assert.equal(result.envelope.code, code, label + " code: " + result.text);
}
function sessionCookie(result) {
  const value = result.response.headers.get("set-cookie") || "";
  const match = value.match(/(?:^|,\s*)n3_session=([^;,]*)/);
  assert.ok(match && match[1], "login did not issue the account session cookie");
  return "n3_session=" + match[1];
}

let result = await request("/api/v1/account-auth-mode");
assertResponse(result, 200, "OK", "account mode");
assert.equal(result.envelope.data?.mode, "account");

result = await request("/api/v1/accounts", { method: "POST", body: { username: studentUsername, password: studentPassword } });
assertResponse(result, 200, "OK", "student registration");

result = await request("/api/v1/sessions", { method: "POST", body: { username: studentUsername, password: studentPassword } });
assertResponse(result, 200, "OK", "student login");
const studentCookie = sessionCookie(result);
assert.equal(result.envelope.data?.role, "student");
const studentID = result.envelope.data?.id;
assert.match(studentID, /^[0-9a-f]{32}$/i);

result = await request("/api/v1/accounts/me", { cookie: studentCookie });
assertResponse(result, 200, "OK", "current student");
assert.equal(result.envelope.data?.id, studentID);

const profile = {
  institution: "示例本科院校甲",
  grade: 3,
  major: "计算机",
  summary: "合成成绩区间A",
  experiences: ["合成课程项目"],
  preferences: ["计算与智能方向"],
};
result = await request("/api/v1/student-profiles", {
  method: "POST",
  cookie: studentCookie,
  headers: { "Idempotency-Key": "compose-profile-" + process.env.GITHUB_RUN_ID },
  body: profile,
});
assertResponse(result, 201, "CREATED", "student profile write");
const profileID = result.envelope.data?.id;
assert.ok(profileID);

result = await request("/api/v1/location-reports", {
  method: "POST",
  cookie: studentCookie,
  headers: { "Idempotency-Key": "compose-report-" + process.env.GITHUB_RUN_ID },
  body: {},
});
assertResponse(result, 201, "CREATED", "student report write");
const reportID = result.envelope.data?.id;
assert.ok(reportID);

result = await request("/api/v1/accounts/me", { cookie: studentCookie });
assertResponse(result, 200, "OK", "student login before API restart");

compose("restart", "api");
let ready = false;
for (let attempt = 0; attempt < 60; attempt++) {
  try {
    const health = await request("/api/v1/account-auth-mode");
    if (health.response.status === 200 && health.envelope.data?.mode === "account") { ready = true; break; }
  } catch {}
  await new Promise(resolve => setTimeout(resolve, 1000));
}
assert.ok(ready, "Compose API did not return after restart");

result = await request("/api/v1/accounts/me", { cookie: studentCookie });
assertResponse(result, 200, "OK", "student session survives API restart");
assert.equal(result.envelope.data?.id, studentID);
result = await request("/api/v1/student-profiles/me", { cookie: studentCookie });
assertResponse(result, 200, "OK", "profile survives API restart");
assert.equal(result.envelope.data?.major, profile.major);
result = await request("/api/v1/location-reports/" + reportID, { cookie: studentCookie });
assertResponse(result, 200, "OK", "report owner read after API restart");

result = await request("/api/v1/sessions", { method: "POST", body: { username: teacherUsername, password: teacherPassword } });
assertResponse(result, 200, "OK", "teacher login");
const teacherCookie = sessionCookie(result);
assert.equal(result.envelope.data?.role, "teacher");
result = await request("/api/v1/teacher/student-profiles", { cookie: teacherCookie });
assertResponse(result, 200, "OK", "teacher submitted-profile read");
assert.ok(Array.isArray(result.envelope.data));
assert.ok(result.envelope.data.some(item => item.student_id === studentID && item.id === profileID), "teacher cannot read the submitted student profile");
const profileRowsBeforeDeniedWrite = queryDatabase(`SELECT COUNT(*) FROM student_profiles WHERE account_id='${studentID}'`);
result = await request("/api/v1/student-profiles", { method: "POST", cookie: teacherCookie, headers: { "Idempotency-Key": "compose-teacher-denied-" + process.env.GITHUB_RUN_ID }, body: profile });
assertResponse(result, 403, "FORBIDDEN", "teacher profile write denial");
assert.equal(queryDatabase(`SELECT COUNT(*) FROM student_profiles WHERE account_id='${studentID}'`), profileRowsBeforeDeniedWrite, "teacher-denied write changed student profile rows");

result = await request("/api/v1/accounts/me", { method: "DELETE", cookie: studentCookie, body: { password: studentPassword } });
assertResponse(result, 200, "OK", "explicit student self-delete");
result = await request("/api/v1/accounts/me", { cookie: studentCookie });
assertResponse(result, 401, "UNAUTHORIZED", "deleted account session denial");
result = await request("/api/v1/teacher/student-profiles", { cookie: teacherCookie });
assertResponse(result, 200, "OK", "teacher list after student deletion");
assert.ok(!result.text.includes(profileID), "deleted student profile remained visible to teacher");

const sql = `SELECT CONCAT((SELECT COUNT(*) FROM synthetic_accounts WHERE id='${studentID}'),' ',(SELECT COUNT(*) FROM account_credentials WHERE account_id='${studentID}'),' ',(SELECT COUNT(*) FROM account_sessions WHERE account_id='${studentID}'),' ',(SELECT COUNT(*) FROM synthetic_sessions WHERE account_id='${studentID}'),' ',(SELECT COUNT(*) FROM student_profiles WHERE account_id='${studentID}'),' ',(SELECT COUNT(*) FROM location_reports WHERE account_id='${studentID}'))`;
const counts = queryDatabase(sql);
assert.equal(counts, "0 0 0 0 0 0", "account deletion did not cascade to credentials, both session stores, profiles and reports");

console.log("account Compose acceptance: registration, ownership, teacher read-only, API restart, self-delete cascade PASS");
