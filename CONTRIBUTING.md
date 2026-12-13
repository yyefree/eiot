# 贡献指南

感谢关注 EIOT 物联网综合管理平台。本文说明如何提 issue、如何提 PR，以及本地开发与验证的方式。

## 提交 Issue

- **缺陷**：请说明复现步骤、期望结果与实际结果，附上后端日志、浏览器控制台报错和复现环境（操作系统、Go/Node/Flutter 版本、部署方式）。
- **功能建议**：请描述使用场景与目标，说明现有功能为何无法满足，避免只给结论。
- 提 issue 前先搜索已有 issue，避免重复。

## 提交 Pull Request

1. Fork 本仓库并从 `main` 切出特性分支：`git checkout -b feat/your-feature`。
2. 保持改动聚焦：一个 PR 只解决一个问题；不要混入格式化全网代码、批量升级依赖等无关变更。
3. 提交信息遵循 Conventional Commits 前缀：`feat:` / `fix:` / `docs:` / `refactor:` / `test:` / `chore:`。
4. 提交前必须在本地跑通下面的「本地验证」全部三项。
5. PR 描述中写清变更动机、影响范围（是否涉及数据库表结构、MQTT Topic 兼容性）、以及自测方式。

## 本地验证

```bash
# 后端：构建 + 静态检查 + 单元测试（单元测试使用内存 SQLite，无需外部依赖）
cd backend
go build ./...
go vet ./...
go test ./... -count=1

# 前端：依赖安装 + 生产构建
cd frontend
npm ci
npm run build
```

数据库结构由 GORM AutoMigrate 维护；涉及模型变更时，请在 PR 中注明是否为破坏性迁移。

## 代码约定

- 后端：`handler` 只做参数解析与响应封装，业务逻辑放 `internal/logic`，数据访问放 `internal/dao`；错误统一返回，不吞异常。
- 前端：Vue 3 组合式 API + Pinia；新增页面须同时验证桌面、平板、手机三档响应式布局。
- 移动端：Flutter 代码放在 `mobile/`，UI 模板与产品物模型保持解耦。
- 不要提交构建产物（二进制、`frontend/dist/`、`mobile/build/`），`.gitignore` 已覆盖，新增产物类型请同步补充规则。

## 许可证

向本仓库提交代码即表示您同意以 [MIT License](LICENSE) 授权这些代码。