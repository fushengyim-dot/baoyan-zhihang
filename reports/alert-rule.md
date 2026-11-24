# 告警规则与真触发记录（第10课）

## 判定
观察量：1 分钟窗口内写请求 403 次数；条件：连续 ≥5 次；动作：写 `reports/alerts.log` 并通知负责人，附面板 `reports/dashboard.html`。

## 真触发
用跨站 `Origin` 对学生/教师写接口发 40 次请求（触发 `WithSameOrigin` 403），随后脚本统计日志：

```
window_1m_forbidden=40
2026-11-24T14:46:03+08:00 ALERT skill_error_rate>1% window=1m action=notify_owner dashboard=/reports/dashboard.html
```

证据文件：`reports/alerts.log`；复跑：`LOG=/tmp/app7.log ./scripts/alert_once.sh 40`。

## 局限
通知动作是写本地日志（无邮件/IM webhook），因为课程环境没有可用通知通道；规则本身与触发链路已实测。
