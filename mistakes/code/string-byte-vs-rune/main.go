package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ========================================================================
// 错误 1：以为 s[i] 能取到"字符"
// 高频坑点：s[i] 拿到的是 byte（字节），不是 rune（Unicode 码点）
// 纯 ASCII 看起来没问题，一碰到中文/emoji 等多字节字符就乱了
// ========================================================================

func main() {
	s := "你好go"

	demoRangeIndexIsByteOffset(s)
}

// demoRangeIndexIsByteOffset 演示 for i, r := range s 中 i 是字节偏移，不是字符下标
func demoRangeIndexIsByteOffset(s string) {
	fmt.Printf("字符串: %q, len(s)=%d 字节, %d 个 rune\n\n", s, len(s), len([]rune(s)))

	fmt.Println("===== 1. for i, r := range s =====")
	fmt.Println("i 是【字节偏移】，不是字符下标！每个 rune 跨多少字节，i 就跳多少")
	for i, r := range s {
		fmt.Printf("  byte偏移=%d  rune=%c  (从 byte 切片看 s[%d]=%q)\n", i, r, i, s[i:i+1])
	}

	fmt.Println()
	fmt.Println("===== 2. s[i:i+1] 切片的坑 =====")
	fmt.Println("用 i (byte偏移) 切片不会切到半个字符:")
	for i, r := range s {
		fmt.Printf("  s[%d:%d] = %q  → 完整字符 ✅\n", i, i+len(string(r)), s[i:i+len(string(r))])
	}

	fmt.Println()
	fmt.Println("但用字符下标切片会切出半个字符（乱码）:")
	runes := []rune(s)
	fmt.Printf("  rune切片后的第1个字符是 %c, 它的byte范围是 [%d:%d]\n", runes[1], sToByteOffset(s, 1), sToByteOffset(s, 2))
	fmt.Printf("  如果错误地 s[1:2] = %q ← 乱码！（切掉了'你'的中间字节）\n", s[1:2])

	fmt.Println()
	fmt.Println("===== 3. strings.Index 返回的也是 byte 偏移 =====")
	idx := strings.Index(s, "好")
	fmt.Printf("  strings.Index(%q, %q) = %d  ← byte偏移, 不是字符下标\n", s, "好", idx)
	fmt.Printf("  用这个偏移切片: s[%d:%d] = %q ✅\n", idx, idx+len("好"), s[idx:idx+len("好")])
}

// sToByteOffset 返回字符下标 n 对应的 byte 起始偏移
func sToByteOffset(s string, n int) int {
	count := 0
	for i := 0; i < len(s); {
		if count == n {
			return i
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		_ = r
		count++
		i += size
	}
	return len(s)
}

// demoByteAccess 演示 s[i] 拿到的是 byte 而非 rune
func demoByteAccess(s string) {
	fmt.Printf("字符串: %q, 长度=%d（字节数, 不是字符数!）\n", s, len(s))
	fmt.Printf("s[0] = %d (%c) ← 只是'你'的第一个字节, 不是'你'\n", s[0], s[0])
	fmt.Printf("s[1] = %d (%c) ← '你'的第二个字节\n", s[1], s[1])
	fmt.Printf("s[2] = %d (%c) ← '你'的第三个字节\n", s[2], s[2])
	fmt.Printf("s[3] = %d (%c) ← '好'的第一个字节\n", s[3], s[3])
	// 你好go: 你(3字节)+好(3字节)+g(1)+o(1) = 8 字节, 但只有 4 个字符!
}

// ---------- 错误实现 ----------

// wrongPrintChars 按 byte 遍历 → 中文会被拆成乱码
func wrongPrintChars(s string) {
	fmt.Printf("len(s)=%d, 循环了 %d 次（每次打印的不是完整字符）:\n", len(s), len(s))
	for i := 0; i < len(s); i++ {
		fmt.Printf("  s[%d] = %c\n", i, s[i]) // 中文被拆成多个 byte
	}
}

// reverseByByte 按 byte 反转 → 多字节字符被拆碎 → 乱码
func reverseByByte(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

// ---------- 正确实现 ----------

// rightPrintChars 按 rune 遍历 → 中文/emoji 都能正确处理
func rightPrintChars(s string) {
	runes := []rune(s)
	fmt.Printf("rune 数=%d, 循环 %d 次（每次一个完整字符）:\n", len(runes), len(runes))
	for i, r := range runes {
		fmt.Printf("  rune[%d] = %c\n", i, r)
	}
	// 或者直接 for range s:
	fmt.Println("  用 for range 直接遍历:")
	for i, r := range s {
		fmt.Printf("    %d: %c\n", i, r) // i 是 byte 偏移, r 是 rune
	}
}

// reverseByRune 按 rune 反转 → 正确
func reverseByRune(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// ========================================================================
// 面试题里还常见相关变体：
// 1. 统计"字符数": len([]rune(s))     ← 不是 len(s)
// 2. 取第 n 个字符: []rune(s)[n]      ← 不是 s[n]
// 3. 字符串包含: strings.Contains(s, "ab")
//    但注意 strings.Index 返回的是 byte 偏移！
// ========================================================================

func _unused() {
	// 示例：strings.Index 返回的是 byte 偏移
	s := "你好"
	idx := strings.Index(s, "好")
	fmt.Println(idx) // 输出 3（byte 偏移）, 不是 1（字符下标）
}
