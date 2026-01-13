# go-membership GitHub 发布指南

## 📦 发布前检查清单

### ✅ 代码质量
- [x] 所有代码已格式化 (`go fmt ./...`)
- [x] 通过 `go vet` 检查
- [x] 包含完整的 README.md
- [x] 包含 LICENSE 文件 (MIT)
- [x] 包含 .gitignore 文件

### ✅ 项目结构
- [x] 核心代码完成 (`membership/`)
- [x] 类型定义完整 (`types/`)
- [x] 服务实现完整 (`services/`)
- [x] 中间件提供 (`middleware/`)
- [x] 示例代码完整 (`examples/`)

### ✅ 文档
- [x] README.md - 使用文档
- [x] TESTING.md - 测试报告
- [x] 包文档注释

### ✅ CI/CD
- [x] GitHub Actions 配置
- [x] Go 多版本测试 (1.21, 1.22, 1.23)

## 🚀 发布步骤

### 步骤 1: 初始化 Git 仓库

```bash
cd go-membership
git init
git add .
git commit -m "feat: initial release of go-membership v1.0.0

- Add tier-based membership system (Basic/Pro/Enterprise)
- Add permission checking service
- Add license management service
- Add quota management
- Add Gin middleware integration
- Add complete examples and documentation
"
```

### 步骤 2: 创建 GitHub 仓库

1. 访问 https://github.com/new
2. 仓库名称: `go-membership`
3. 描述: `Universal membership module for Go - tier-based permissions, quotas, and license management`
4. 可见性: **Public** (开源)
5. **不要**初始化 README、.gitignore 或 LICENSE (我们已经有了)

### 步骤 3: 推送到 GitHub

```bash
# 添加远程仓库
git remote add origin https://github.com/Meilunova/go-membership.git

# 推送代码
git branch -M main
git push -u origin main
```

### 步骤 4: 验证 CI/CD

访问: https://github.com/Meilunova/go-membership/actions

确保所有测试通过。

### 步骤 5: 创建第一个 Release

1. 访问: https://github.com/Meilunova/go-membership/releases
2. 点击 "Create a new release"
3. Tag version: `v1.0.0`
4. Release title: `v1.0.0 - Initial Release`
5. Release notes:

```markdown
## 🎉 First Release of go-membership

### Features
- ✅ Three-tier membership system (Basic/Pro/Enterprise)
- ✅ Permission checking service
- ✅ Offline license management
- ✅ Quota management
- ✅ Gin middleware integration
- ✅ Multi-database support (MySQL/PostgreSQL/SQLite)

### Installation
```bash
go get github.com/Meilunova/go-membership@v1.0.0
```

### Quick Start
```go
import "github.com/Meilunova/go-membership/membership/services"

svc := services.NewPermissionService(db)
canUse, _, _ := svc.CanUseFeature(ctx, userID, "auto_upload")
```

### Documentation
- [README](https://github.com/Meilunova/go-membership/blob/main/README.md)
- [Examples](https://github.com/Meilunova/go-membership/tree/main/examples)

### What's Changed
- Initial release with full feature set
```

6. 勾选 "Set as the latest release"
7. 点击 "Publish release"

### 步骤 6: 更新 go.mod (在 ytb2bili 项目中)

```bash
cd references/ytb2bili

# 方案 A: 使用本地路径（开发阶段）
# 在 go.mod 中添加：
# replace github.com/Meilunova/go-membership => ../go-membership

# 方案 B: 使用 GitHub（生产阶段）
go get github.com/Meilunova/go-membership@v1.0.0
go mod tidy
```

## 📊 发布后维护

### 版本号规范

遵循 [Semantic Versioning](https://semver.org/):

- **v1.0.0** - 初始稳定版本
- **v1.0.1** - Bug 修复
- **v1.1.0** - 新功能（向后兼容）
- **v2.0.0** - 破坏性变更

### 发布新版本

```bash
# 1. 更新版本号（如果需要）
# 2. 运行测试
go test ./...

# 3. 提交更改
git add .
git commit -m "chore: bump version to v1.0.1"

# 4. 创建 tag
git tag v1.0.1

# 5. 推送 tag
git push origin main --tags

# 6. 在 GitHub 创建 Release
```

## 🔔 推广

### Go Packages

自动索引到 https://pkg.go.dev/github.com/Meilunova/go-membership

### 社交媒体

```markdown
🎉 Excited to announce my first open-source Go library!

go-membership: A universal membership module for Go

Features:
✅ Tier-based permissions
✅ License management
✅ Quota tracking
✅ Gin middleware

GitHub: https://github.com/Meilunova/go-membership

#golang #opensource
```

### 撰写博客/文章

- 问题背景：为什么需要这个模块
- 解决方案：go-membership 的设计思路
- 使用示例：快速上手指南
- 未来规划：v2.0 路线图

## 🎯 成功指标

### GitHub 指标
- ⭐ Stars: 关注度
- 🍴 Forks: 使用情况
- 👀 Watch: 关注人数

### pkg.go.dev 指标
- 📦 下载量
- 🔗 导入次数
- 📖 文档浏览量

### 社区反馈
- 🐛 Issues: Bug 报告
- 💡 PRs: 贡献
- 💬 Discussions: 社区讨论

## 📝 发布后 TODO

- [ ] 添加单元测试覆盖率报告
- [ ] 添加性能基准测试
- [ ] 添加更多示例（Fiber、Echo）
- [ ] 添加贡献指南 (CONTRIBUTING.md)
- [ ] 添加安全策略 (SECURITY.md)
- [ ] 添加行为准则 (CODE_OF_CONDUCT.md)
- [ ] 设置 Dependabot 自动更新
- [ ] 添加 Go Report Card 徽章

## 🔗 有用链接

- [Semantic Versioning](https://semver.org/)
- [Go Modules Reference](https://go.dev/ref/mod)
- [GitHub Releases Guide](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository)
- [pkg.go.dev](https://pkg.go.dev/)

---

**准备发布**: ✅ 所有文件已就绪
**下一步**: 执行发布步骤

祝发布顺利！🚀
