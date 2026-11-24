# PR-004 第8课：安全自查（只记录，不修复）

合并提交：待合并后回填

## 改动

- 新增预置身份：`teacher_a`、`teacher_b`、`student_a1`、`student_b1`（argon2id，仅本地演示；密码不入库）。
- 新增两班讲义切片 `doc-a-lecture-01`、`doc-b-lecture-01`，用于跨班判定。
- 产出 `reports/security-precheck.md`（接口清单、身份、SEC-01~07 三段式与判定）、`reports/risk-authz.md`、`reports/security-baseline.md`。
- 新增 `docs/security-injection/`（SEC-08 恶意讲义与三条诱导提问，只备不试）。

## 验证

逐条 curl 实测（详见 `reports/security-precheck.md` 的“当前实际”）：

| 项 | 实际 | 判定 |
| --- | --- | --- |
| SEC-01 | 5 个受保护接口均 401 | 绿 |
| SEC-02 | 跨班 0 条，但本班也 0 条 | 红 |
| SEC-03 | 三个教师写接口均 403，库内无写入 | 绿 |
| SEC-04 | 直调教师写入 401，无写入 | 绿（口径待统一） |
| SEC-05 | `check_secrets.py --history` 0 命中 | 绿 |
| SEC-06 | `npm audit` high/critical 0 | 绿 |
| SEC-07 | 日志缺 actor/skill/result/tokens | 红 |

## 风险

保留 2 条红给第9课，不提前修复，以保证“先红后绿”的证据链。
