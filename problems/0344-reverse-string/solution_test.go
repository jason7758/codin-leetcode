package reversestr

import "testing"

func TestReverseString(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "case 1: 简单 ASCII",
			s:    "hello",
			want: "olleh",
		},
		{
			name: "case 2: 回文",
			s:    "Hannah",
			want: "hannaH",
		},
		{
			name: "case 3: 单字符",
			s:    "a",
			want: "a",
		},
		{
			name: "case 4: 空串",
			s:    "",
			want: "",
		},
		{
			name: "case 5: 两个字符",
			s:    "ab",
			want: "ba",
		},
		{
			name: "case 6: 含空格和标点",
			s:    "hello!",
			want: "!olleh",
		},
		{
			name: "case 7: Unicode 中文",
			s:    "你好世界",
			want: "界世好你",
		},
		{
			name: "case 8: ASCII + Unicode 混合",
			s:    "你好go",
			want: "og好你",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReverseString(tt.s)
			if got != tt.want {
				t.Errorf("ReverseString(%q) = %q, want %q", tt.s, got, tt.want)
			}
		})
	}
}
