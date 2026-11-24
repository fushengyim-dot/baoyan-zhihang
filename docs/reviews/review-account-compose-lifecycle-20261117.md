# Account Compose lifecycle review

- 记录编号：account-compose-lifecycle-20261117
- 对应 PR / 变更：PR #27; `local-account-auth` 4.4/4.8 isolated Compose lifecycle acceptance
- 被审提交（40位 SHA）：`d6f4133dcd042b16e3e36dfd39b738312acd94bb`
- 审核人及角色：维护者自审 / 自动化发现；没有独立同伴复核
- 检查方式与命令：逐项对照 account-auth OpenSpec；`node --check scripts/account_compose_acceptance.mjs`；Compose config validation; `python scripts/check_architecture.py`; `python scripts/check_secrets.py --history`; `openspec validate --all --strict --no-interactive`; `git diff --check`
- 检查范围（文件/函数/场景）：Verify Compose lifecycle job; isolated MySQL host-port override; real HTTP registration/login/profile/report/read/restart/delete; direct cascade-count query; cleanup behavior.
- 检查日期：2026-11-17
- 未验证/不适用及理由：No local Go toolchain; local Docker runtime was not started. Isolated CI Compose/HTTP/MySQL acceptance passed on PR head `cd7bb097f652679cdc899df7bea9e2020ce7edb9` in Verify run `44093738355`. The full course 1–10 acceptance, original course rubric and other N8/N9/N10 gates remain incomplete.

## 第一层：七类代码核查

|类别|意图与实际保证机制|失效条件/证据|结论与改法|
|---|---|---|---|
|接口入口|Script uses exact account/N3 routes, checks HTTP status and envelope code, and validates generated account/profile IDs.|Node syntax check passed; requests require live isolated API and have not run locally.|Static route contract covered; live outcomes pending CI.|
|业务逻辑|Runs student registration/login, own profile/report writes and reads, teacher profile read/write denial, API-only restart, and explicit self-delete.|Sequence maps to local-account-auth lifecycle scenarios; no live service result yet.|Do not mark the lifecycle requirement complete until the CI job succeeds.|
|数据库操作|Test-only MySQL port override and unique Compose project isolate the DB; script checks denied teacher writes leave profile row count unchanged and deletion clears account, credentials, both session tables, profiles and reports.|Compose model parsed successfully; DB statements have not run against a live MySQL instance.|Live schema/table compatibility and cascade proof pending CI.|
|公共函数|Reuses existing `testdata/ci/seed_teacher.go`; one `queryDatabase` helper is limited to this acceptance script.|No new production abstraction or code path.|No separate shared helper is warranted for this single test consumer.|
|错误处理|Every expected response asserts status and machine code; readiness polling is bounded; the always-run cleanup calls `compose down` without `-v` and removes the temporary credential file.|CI failure/teardown behavior has not yet been observed.|Retain failure logs without printing passwords; fix any actual CI failure.|
|安全与隐私|Only synthetic users/profile data; per-run passwords are random and masked; Compose DB binds to loopback; app settings use account mode; the test never targets preview/production DB.|Secret/history check passed; Verify log masks generated student and teacher credentials.|No credentials or user data added to repository.|
|性能|This is a bounded lifecycle check with readiness and HTTP timeouts; no throughput or latency claim.|No workload measurement is part of this change.|Performance acceptance remains a separate course-level item.|

## 第二层：七个评审维度

|维度|覆盖情况|依据（规约/标准/文件/测试/命令）|发现与后续|
|---|---|---|---|
|需求覆盖|部分覆盖|`openspec/changes/2026-11-09-local-account-auth/specs/local-account-auth/spec.md`; lifecycle script|Implements the missing real Compose check; live CI evidence pending.|
|一致性|已覆盖静态范围|Compose override, Verify workflow, existing teacher provisioning helper|Uses the existing account routes/config; verify runtime behavior in CI.|
|失败路径|部分覆盖|Exact status/code assertions; bounded fetch/readiness; always-run teardown|Live failure and cleanup behavior pending CI.|
|查询性能风险|不适用本批|No production query changed; one synthetic cascade query runs once.|No production performance conclusion.|
|重复代码|已覆盖|Existing `seed_teacher.go` reused; script has one local SQL helper.|No duplicate app logic added.|
|安全漏洞|部分覆盖|Synthetic-only values; generated masked credentials; localhost-only DB port; `check_secrets.py --history` PASS.|Workflow execution still needs to confirm masking and isolated project behavior.|
|高风险场景|已覆盖本批范围|Unique project name/volume, API restart while DB stays up, old-cookie denial, cascade counts, no-volume-delete teardown.|PR Verify run `44093738355` succeeded on head `cd7bb097f652679cdc899df7bea9e2020ce7edb9`.|

## 发现与处理

No source behavior changes. The first live PR run (`44092552002`, head `b1ba02860c3f9492c3417c062f835990ce565de1`) reached the new account flow and failed because the script assumed a UUID format while the existing account service returns a 32-character hexadecimal ID. The assertion was corrected to the observed API format in `d6f4133dcd042b16e3e36dfd39b738312acd94bb`. Corrected PR head `cd7bb097f652679cdc899df7bea9e2020ce7edb9` then passed all Verify steps in run `44093738355`, including the live Compose lifecycle summary; the PR head after this evidence-only update must also pass before merge.

## 总结

- 总评：可用（仅限本批隔离 Compose 账号生命周期验收改动）
- 阻断项：No blocker found in this scoped change after successful Verify run `44093738355`; rerun required on the PR head after this review update.
- 非阻断后续项（负责人和关闭条件）：Course-wide 1–10 acceptance remains tracked in `internal/TASKS.md` and is not part of this repository record.
- 未验证/不适用及理由：No local Go/Compose runtime execution; independent peer review not performed; no production performance claim. Course-wide acceptance remains incomplete.
- 是否完成独立同伴复核：否。
