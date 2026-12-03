package main

import (
	"strings"
	"unicode/utf8"
)

// TextStats 是一次统计的结果。
// 字段上的 json tag 就是前端拿到的属性名（Wails 用 JSON 在两端传数据）。
type TextStats struct {
	Characters int `json:"characters"` // 字符数，按 Unicode 字符算，一个汉字算一个
	Lines      int `json:"lines"`      // 行数，空文本算 0 行
	Words      int `json:"words"`      // 单词数，按空白切分
	Bytes      int `json:"bytes"`      // 字节数，UTF-8 编码后的大小
}

// TextService 是暴露给前端的服务。
// 方法名、参数、返回值都会被 Wails 序列化，所以不用写任何胶水代码。
type TextService struct{}

// Analyze 统计一段文本。
// 前端每次输入都会调用它，因此这里只做纯计算，不碰磁盘和网络。
func (s *TextService) Analyze(text string) TextStats {
	stats := TextStats{
		Characters: utf8.RuneCountInString(text),
		Bytes:      len(text),
		Words:      len(strings.Fields(text)),
	}

	// 空文本直接返回全 0，避免 strings.Split 把空串算成 1 行。
	if text == "" {
		return stats
	}

	// 行数 = 换行符个数 + 1，末行没有换行符也算一行。
	stats.Lines = strings.Count(text, "\n") + 1

	return stats
}