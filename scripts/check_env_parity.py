#!/usr/bin/env python3
"""核对配置三处一致：config.go 读取的变量、compose.yaml 注入的变量、.env.example 的键。

判据（第7课工程规范 / 第10课一键验收）：
1. config.go 出现的配置键，compose 的 backend 环境里必须注入；
2. compose 注入的每个键必须在 .env.example 有键名；
3. .env.example 的密钥类键（*_KEY / *_TOKEN / PASSWORD 等）不允许写值。
退出码 1 表示不一致，供 make check 调用。
"""
import re, sys, pathlib

root = pathlib.Path(__file__).resolve().parents[1]
config = (root / "backend/internal/config/config.go").read_text()
compose = (root / "compose.yaml").read_text()
example = (root / ".env.example").read_text()

code_keys = set(re.findall(r'get\("([A-Z0-9_]{3,})"\)', config))
code_keys |= set(re.findall(r'"([A-Z][A-Z0-9_]{2,})"', config))
code_keys.discard("GET")

# 只取 backend 服务块，避免把 mysql/qdrant/mcp-tools 的容器变量算成应用配置。
services = compose.split("services:", 1)[1]
backend_block = re.search(r'^  api:\n(.*?)(?=^  [a-z][a-z0-9-]*:\n|^volumes:)', services, re.S | re.M).group(1)
compose_keys = set(re.findall(r'^\s{6}([A-Z0-9_]+):', backend_block, re.M))
example_keys = set(re.findall(r'^([A-Z0-9_]+)=', example, re.M))

problems = []
for key in sorted(code_keys - compose_keys):
    problems.append("compose.yaml 未注入配置项 %s（config.go 会读到空值）" % key)
for key in sorted(compose_keys - example_keys):
    if key.startswith("MYSQL_"):
        continue
    problems.append(".env.example 缺键 %s（compose 需要它才起得来）" % key)
secretish = re.compile(r'(SECRET|_KEY|API_KEY|PASSWORD|PASSWD|CREDENTIAL|_TOKEN$)')
for line in example.splitlines():
    match = re.match(r'^([A-Z0-9_]+)=(.*)$', line)
    if not match:
        continue
    key, value = match.groups()
    value = value.strip().strip('"').strip("'")
    if secretish.search(key) and value and not value.startswith("${"):
        problems.append(".env.example 的 %s 写了值（密钥类只留键名）" % key)

print("config.go=%d 项，compose=%d 项，.env.example=%d 项" % (len(code_keys), len(compose_keys), len(example_keys)))
if problems:
    print("FAILED:")
    for item in problems:
        print(" -", item)
    sys.exit(1)
print("PASSED: 三处配置一致，且 .env.example 无密钥值")
