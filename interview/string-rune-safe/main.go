package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ============================================================
// 面试题：UTF-8 安全的字符串操作工具集
//
// 五个小问，每一问都对应一个 string / rune 的高频考点：
//   1. RuneLen     —— 字符数 ≠ 字节数
//   2. Truncate    —— 按字符截断，绝不切坏多字节字符
//   3. Reverse     —— 按字符反转，而不是按字节反转
//   4. SubStr      —— 按字符下标取子串，注意 byte 偏移陷阱
//   5. CountInvalid —— 判断合法 UTF-8，识别脏数据
// ============================================================

// ---------- 1. 字符数（不是字节数） ----------

// RuneLen 返回字符串的字符数
// 注意：len(s) 返回的是字节数，中文一个字 3 字节，emoji 一个字 4 字节
func RuneLen(s string) int {
	return utf8.RuneCountInString(s)
}

// ---------- 2. 按字符截断（不切坏 UTF-8） ----------

// Truncate 把字符串截断到最多 n 个字符，超出部分用 "…" 代替
//
//	n <= 0        → 返回空串
//	字符数 <= n    → 原样返回
//	字符数 > n     → 前 n 个字符 + "…"
//
// 实现要点：用 for i := range s，这里的 i 是每个字符的「起始字节偏移」，
// 所以 s[:i] 天然停在字符边界上，不会切出半个中文字。
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i] + "…" // i 是第 n 个字符的起点，s[:i] 正好是前 n 个字符
		}
		count++
	}
	return s // 字符数没超过 n，原样返回
}

// ---------- 3. 按字符反转 ----------

// Reverse 按字符反转字符串
// 必须先用 []rune 转换，否则按字节反转会把中文拆成乱码
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ReverseByByte 是反例：按字节反转，会把多字节字符拆碎
func ReverseByByte(s string) string {
	bs := []byte(s)
	for i, j := 0, len(bs)-1; i < j; i, j = i+1, j-1 {
		bs[i], bs[j] = bs[j], bs[i]
	}
	return string(bs)
}

// ---------- 4. 按字符下标取子串 ----------

// SubStr 按「字符下标」取子串 [start, end)，越界自动修正
// 注意：不能直接用 s[start:end]，那是「字节偏移」语义
func SubStr(s string, start, end int) string {
	runes := []rune(s)

	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return ""
	}
	return string(runes[start:end])
}

// ---------- 5. 脏数据检测 ----------

// CountInvalid 统计字符串里有多少个非法 UTF-8 字节
// 用途：从网络/文件读到的数据可能是脏的，直接 []rune 转换会把非法字节变成 U+FFFD
func CountInvalid(s string) int {
	cnt := 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			cnt++ // 非法字节，一个字节算一个
		}
		i += size
	}
	return cnt
}

// ============================================================
// 演示
// ============================================================

func main() {
	demoRuneLen()
	demoTruncate()
	demoReverse()
	demoSubStr()
	demoGraphemeCluster()
}

func demoRuneLen() {
	fmt.Println("===== 1. 字符数 vs 字节数 =====")

	samples := []string{
		"hello", // 纯 ASCII
		"你好",    // 中文
		"你好go",  // 中文 + ASCII
		"👨‍👩‍👧", // emoji（家庭组合）
		"🇨🇳",    // emoji 国旗
	}

	for _, s := range samples {
		fmt.Printf("%-10q  len(s)=%2d 字节   RuneLen(s)=%2d 字符\n",
			s, len(s), RuneLen(s))
	}
	fmt.Println()
}

func demoTruncate() {
	fmt.Println("===== 2. 按字符截断（不切坏 UTF-8）=====")

	s := "你好，世界！这是一段很长的中文文本"

	fmt.Printf("原文: %q  （%d 字符 / %d 字节）\n", s, RuneLen(s), len(s))
	fmt.Println()

	// 错误示范：直接按字节切片
	fmt.Printf("❌ 按字节切 s[:4]      = %q   ← 切在「好」的中间，出乱码\n", s[:4])

	// 正确示范：按字符截断
	for _, n := range []int{0, 1, 3, 5, 100} {
		fmt.Printf("✅ Truncate(s, %-3d)  = %q\n", n, Truncate(s, n))
	}
	fmt.Println()
}

func demoReverse() {
	fmt.Println("===== 3. 按字符反转 =====")

	s := "你好go"

	fmt.Printf("原文          = %q\n", s)
	fmt.Printf("❌ 按字节反转  = %q   ← 中文被拆碎，变成乱码\n", ReverseByByte(s))
	fmt.Printf("✅ 按字符反转  = %q\n", Reverse(s))
	fmt.Println()
}

func demoSubStr() {
	fmt.Println("===== 4. 按字符下标取子串 =====")

	s := "你好世界"

	fmt.Printf("原文 = %q  （%d 字符）\n", s, RuneLen(s))
	fmt.Printf("❌ s[1:3] 按字节 = %q   ← 字节偏移 1~3 落在「你」和「好」中间\n", s[1:3])
	fmt.Printf("✅ SubStr(s, 1, 3) 按字符 = %q\n", SubStr(s, 1, 3))
	fmt.Printf("✅ SubStr(s, 0, 2) 按字符 = %q\n", SubStr(s, 0, 2))
	fmt.Printf("✅ SubStr(s, 2, 100) 越界修正 = %q\n", SubStr(s, 2, 100))
	fmt.Printf("✅ SubStr(s, 5, 6) 越界修正 = %q\n", SubStr(s, 5, 6))
	fmt.Println()
}

func demoGraphemeCluster() {
	fmt.Println("===== 5. 进阶坑：一个「视觉字符」可能是多个 rune =====")

	samples := []struct {
		s    string
		note string
	}{
		{"👨‍👩‍👧", "家庭 emoji：由 5 个 rune 用零宽连接符 ZWJ 组合"},
		{"🇨🇳", "国旗 emoji：由 2 个 regional indicator rune 组合"},
		{"👍🏽", "点赞 + 肤色：由 2 个 rune 组合"},
		{"é", "带音标的 e：可能是 1 个 rune，也可能是 e + 组合音标 2 个 rune"},
	}

	for _, sample := range samples {
		fmt.Printf("%-8q  len=%2d 字节  rune=%2d 个   %s\n",
			sample.s, len(sample.s), RuneLen(sample.s), sample.note)
	}

	fmt.Println()
	fmt.Println("结论：rune 数 ≠ 人眼看到的字符数。")
	fmt.Println("      RuneLen 统计的是「码点」，不是「字素簇(grapheme cluster)」。")
	fmt.Println("      要按视觉字符处理，需要第三方库（如 rivo/uniseg），标准库做不到。")

	// 顺带演示：strings 包里哪些函数是「字节偏移」语义
	s := "你好go"
	fmt.Println()
	fmt.Printf("strings.Index(%q, \"go\") = %d  ← 是字节偏移，不是字符下标\n", s, strings.Index(s, "go"))
}
