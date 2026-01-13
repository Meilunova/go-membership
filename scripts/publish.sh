#!/bin/bash

# go-membership 快速发布脚本
# 使用方法: ./scripts/publish.sh [version]
# 示例: ./scripts/publish.sh v1.0.0

set -e

VERSION=${1:-"v1.0.0"}

echo "🚀 开始发布 go-membership $VERSION"

# 检查是否有未提交的更改
if [[ -n $(git status --porcelain) ]]; then
  echo "❌ 有未提交的更改，请先提交"
  git status
  exit 1
fi

# 运行测试
echo "🧪 运行测试..."
go test ./... -v -race

# 检查格式
echo "🎨 检查代码格式..."
if [ "$(gofmt -s -l . | wc -l)" -gt 0 ]; then
  echo "❌ 以下文件需要格式化:"
  gofmt -s -l .
  exit 1
fi

# 创建 git tag
echo "🏷️  创建 tag: $VERSION"
git tag -a "$VERSION" -m "Release $VERSION"

# 推送代码和 tag
echo "📤 推送到 GitHub..."
git push origin main
git push origin "$VERSION"

echo "✅ 发布完成！"
echo ""
echo "📝 下一步:"
echo "1. 访问 https://github.com/Meilunova/go-membership/releases 创建 Release"
echo "2. 复制以下内容到 Release Notes:"
echo ""
cat <<EOF
## 🎉 Release $VERSION

### Changes
- 见 CHANGELOG.md

### Installation
\`\`\`bash
go get github.com/Meilunova/go-membership@$VERSION
\`\`\`
EOF
