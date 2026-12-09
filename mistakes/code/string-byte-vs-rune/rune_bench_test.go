package main

import "testing"

// 构造一个长中文串：10 万个"你好世界" = 10 万字符 ≈ 30 万字节
var longStr = repeatStr("你好世界", 25000)

func repeatStr(s string, n int) string {
	b := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		b = append(b, s...)
	}
	return string(b)
}

// BenchmarkRuneConvert 每次都 []rune(s) 再遍历
func BenchmarkRuneConvert(b *testing.B) {
	for i := 0; i < b.N; i++ {
		runes := []rune(longStr) // 每次都重新分配 + 解码
		for _, r := range runes {
			_ = r
		}
	}
}

// BenchmarkRangeDirect 直接 range s（边遍历边解码，无额外分配）
func BenchmarkRangeDirect(b *testing.B) {
	for i := 0; i < b.N; i++ {
		for _, r := range longStr { // 无额外分配
			_ = r
		}
	}
}

// BenchmarkRuneConvertN 不同长度下 []rune 的性能开销
func BenchmarkRuneConvertN_ASCII(b *testing.B) {
	s := repeatStr("abcd", 25000) // 全 ASCII，10 万字节 = 10 万字符
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = []rune(s)
	}
}

func BenchmarkRuneConvertN_Chinese(b *testing.B) {
	s := repeatStr("你好世界", 25000) // 全中文，30 万字节 = 10 万字符
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = []rune(s)
	}
}
