# Verify

## 手段与结果

- 后端种子用例 `TestPublicSeedHasNoDemoInstitutions`：断言公开院校列表不含「示例大学 / 东岭示范大学 / 北川演示学院」。改前红灯（三条均出现），改后通过。
- 后端种子用例 `TestPublicSeedItemsMatchVerifiableDirectory`：断言 `Items` 数量等于三级目录中通过 https ＋ `verified_at` 校验的条目数，且每条检索条目的院校名在公开列表内、来源为 https、带参考日期。改前 `items=3, compliant=6` 红灯，改后通过。
- `go test ./...`：后端全包通过。
- `npm test`：前端 59 pass / 0 fail；`npm run build` 通过。
- 前端入口：信息检索页「登录 / 注册」由弹窗按钮改为跳转 `/positioning`；六段导航 `.segment-nav` 改为 flex 换行栅格；补上 `.segment-hidden{display:none}` / `.segment-active{display:block}`，向导一次只显示当前段。
- 前端文案：公开列表与详情去掉「虚构演示数据 / 演示版本 · 虚构样例」等残留措辞，改为「经核验的公开官方栏目；参考日期为核验日期」。

## 留底限制

- 种子中的两条不合规条目（缺核验日期、非 http）仍保留在三级目录夹具里，由服务层 `verifiableEntries` 过滤，用于回归「无来源不入学生端」。
- 检索/日历条目派生自栏目核验数据，`expected_publication_on` 取核验日期作为参考日期；真实通知发布日期待后续数据接入。
