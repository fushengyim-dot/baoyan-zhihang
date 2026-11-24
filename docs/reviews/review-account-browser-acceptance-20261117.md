# Account-mode real browser acceptance review

- 记录编号：account-browser-acceptance-20261117
- 对应 PR / 变更：本次 PR；`local-account-auth` browser acceptance, tasks 3.1–3.2 and 4.9
- 被审提交（40位 SHA）：`17c0e306cfca4d67d9b797ecf67e7e54b60739fc`
- 审核人及角色：维护者自审 / 自动化发现；没有独立同伴复核
- 检查方式与命令：逐项对照 `local-account-auth`；`node --check scripts/account_browser_acceptance.mjs`；`docker compose ... config --quiet` with synthetic-only settings; `python scripts/check_architecture.py`; `python scripts/check_secrets.py --history`; `openspec validate --all --strict --no-interactive`; `git diff --check`
- 检查范围（文件/函数/场景）：real Chrome CDP browser script; Verify workflow credentials, isolated Compose project scoping and teardown; account registration/login/profile/report/password/logout UI contract.
- 检查日期：2026-11-17

## 第一层：七类代码核查

|类别|意图与实际保证机制|失效条件/证据|结论与改法|
|---|---|---|---|
|接口入口|Script observes requests to the existing account and N3 routes and checks status codes for registration, session creation, profile/report submission, password update and logout.|Node syntax check passed; live routes have not yet run on this candidate.|Static route coverage is present; require the isolated Verify run before acceptance.|
|业务逻辑|Uses the built frontend and keyboard interaction to cover generic duplicate-registration response, signed-out registration, invalid credentials, recovery after API outage, profile/report response, password rotation and logout.|Mapped to `local-account-auth` UI and API behavior; live browser evidence pending.|The browser contract is implemented; keep tasks 3.1/3.2/4.9 open until real Chrome passes.|
|数据库操作|No SQL or database mutation was added to the browser script; it uses the isolated Compose API and database already configured by Verify.|Compose config parsed with synthetic settings. The real DB is exercised by the existing lifecycle job.|Not applicable to new script code; live persistence is covered by the adjacent Compose lifecycle check.|
|公共函数|Small local helpers cover CDP commands, bounded waits, keyboard input and Compose control; no production/shared helper changed.|`node --check` passes; helper use is limited to this script.|No shared abstraction warranted for one acceptance script.|
|错误处理|Text and network waits have deadlines; the isolated API is restarted in `finally`; Chrome socket/process/profile are cleaned in outer `finally`.|Static inspection only; remote failure/teardown behavior pending CI.|Require Verify to pass and inspect logs before merge.|
|安全与隐私|Generated CI credentials are masked; script rejects non-CI project names and any web origin except the isolated loopback port; Compose stop/start is scoped by that project.|History secret scan passed; no credentials or personal data entered in source. Live scope behavior pending CI.|No privacy issue found in static review; confirm remote test output uses only generated synthetic account.|
|性能|No application query or production code changed; browser run is a bounded functional check, not a load benchmark.|No throughput or latency claim is made.|Performance measurement is outside this acceptance change.|

## 第二层：七个评审维度

|维度|覆盖情况|依据（规约/标准/文件/测试/命令）|发现与后续|
|---|---|---|---|
|需求覆盖|部分覆盖|`openspec/changes/2026-11-09-local-account-auth/tasks.md` 4.9; browser script|Live Chrome run still required.|
|一致性|静态有证据|Existing `N3Demo.mjs` labels/routes; Verify Compose environment; real browser script|Confirm behavior against the actual built page in CI.|
|失败路径|部分覆盖|Wrong-password 401 and isolated API stop/restart path; bounded waits|Runtime error distinction/recovery still awaits CI.|
|查询性能风险|不适用本批|No production query changes; report API is exercised once as a functional flow.|No performance conclusion.|
|重复代码|已覆盖|Helpers are local to a standalone test; no production logic copied.|No duplicate production logic introduced.|
|安全漏洞|部分覆盖|Synthetic one-time credentials, log masking, CI-project/origin assertions, `check_secrets.py --history` PASS|Runtime credential masking and Compose targeting await CI.|
|高风险场景|部分覆盖|Password rotation/old password denial, API outage/recovery, cleanup in `finally`|Require full Verify on the exact final PR head.|

## 发现与处理

The first Verify run `44100880001` reached the account browser step and failed while removing its temporary profile because Chrome had not finished exiting (`ENOTEMPTY`). The next run `44102950787` got past cleanup but did not observe the registration result; the page remained on the login form. That script version did not include network diagnostics, so it did not establish whether the keyboard activation sent a request. Commit `17c0e306cfca4d67d9b797ecf67e7e54b60739fc` supplies native key codes and Enter text to CDP and includes request paths/statuses in bounded failure output. Final PR head `00eee6cb1bee2287a200bf21441d0a10495d7b4e` passed all Verify steps in run `44105017233`; the Chrome log reports registration, invalid credentials, API outage recovery, keyboard login, password rotation, profile/report, logout and 375px layout PASS. The full workflow also ran account UI tests/build, real isolated MySQL/Compose checks, and clean revision reproduction successfully. The local account UI unit test could not start because this clean checkout has no installed frontend `react` package; the equivalent full test/build workflow passed remotely and no local dependency was installed.

## 总结

- 总评：可用（仅限本次隔离账号页面浏览器验收）
- 阻断项：None within this scoped change after exact-head Verify run `44105017233` passed.
- 非阻断后续项（负责人和关闭条件）：Course 1–10 acceptance remains open in the private task tracker; this PR only addresses account UI browser acceptance.
- 未验证/不适用及理由：No local Docker/browser run; frontend React dependency absent in the clean checkout; no independent peer review; no performance claim. Course 1–10 overall acceptance remains incomplete.
- 是否完成独立同伴复核：否。
