package validparentheses

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "case 1: 一对圆括号", s: "()", want: true},
		{name: "case 2: 三种括号顺序闭合", s: "()[]{}", want: true},
		{name: "case 3: 类型不匹配", s: "(]", want: false},
		{name: "case 4: 交叉嵌套", s: "([)]", want: false},
		{name: "case 5: 正确嵌套", s: "{[]}", want: true},
		{name: "case 6: 只有左括号", s: "(", want: false},
		{name: "case 7: 只有右括号", s: ")", want: false},
		{name: "case 8: 多组嵌套", s: "{[()()]}", want: true},
		{name: "case 9: 左括号多于右括号", s: "(((((((((()))))))))", want: false},
		{name: "case 10: 完全平衡的深嵌套", s: "(((((((((())))))))))", want: true},
		{name: "case 11: 先闭合后多余", s: "(){}}{", want: false},
		{name: "case 12: 空字符串", s: "", want: true},
		{name: "case 13: 长字符串全部有效", s: buildRepeated("()[]{}", 1666), want: true},
		{name: "case 14: 长字符串末尾缺一个闭合", s: buildRepeated("()[]{}", 1666) + "(", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValid(tt.s); got != tt.want {
				t.Errorf("IsValid(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

// buildRepeated 重复拼接字符串，避免在测试里写超长字面量
func buildRepeated(s string, times int) string {
	out := make([]byte, 0, len(s)*times)
	for i := 0; i < times; i++ {
		out = append(out, s...)
	}
	return string(out)
}
