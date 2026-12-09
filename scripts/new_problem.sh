#!/usr/bin/env bash
# 用法: scripts/new_problem.sh <题号> <英文slug>
# 示例: scripts/new_problem.sh 0001 two-sum
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "用法: $0 <题号> <英文slug>"
  echo "示例: $0 0001 two-sum"
  exit 1
fi

ID="$1"
SLUG="$2"
# 包名: 用下划线连接，去掉连字符，便于作为 Go package 名
PKG=$(echo "$SLUG" | tr '-' '_')
DIR="problems/${ID}-${SLUG}"

if [ -d "$DIR" ]; then
  echo "目录已存在: $DIR"
  exit 1
fi

mkdir -p "$DIR"

cat > "$DIR/solution.go" <<EOF
package ${PKG}

// TODO: 在这里实现题目解答
func Solve() {
}
EOF

cat > "$DIR/solution_test.go" <<EOF
package ${PKG}

import "testing"

func TestSolve(t *testing.T) {
	// TODO: 编写测试用例
}
EOF

echo "已创建题目脚手架: $DIR"
echo "  - $DIR/solution.go"
echo "  - $DIR/solution_test.go"
