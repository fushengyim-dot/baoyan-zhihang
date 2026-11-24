## 本 PR 对应课程

第 X 课（链接到课程任务清单）

## 改了什么

- 

## 怎么验的（命令 + 结果）

```
make check
bash scripts/check_all.sh
```

## 证据

- [ ] 判据逐条有对应的测试或接口用例
- [ ] `make check` 通过（MODE= 标注 docker 或 offline）
- [ ] 涉及配置时 `python3 scripts/check_env_parity.py` 通过
- [ ] 新增密钥只进 `.env`，`.env.example` 只留键名

## 风险与回滚

- 
