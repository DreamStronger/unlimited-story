package stream

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// HexValidator 16进制验证器
type HexValidator struct{}

// NewHexValidator 创建16进制验证器
func NewHexValidator() *HexValidator {
	return &HexValidator{}
}

// ValidateAndClean 验证并清理16进制输入
func (v *HexValidator) ValidateAndClean(input string) ([]byte, error) {
	// 1. 去掉注释行（以 # 开头的行）
	lines := strings.Split(input, "\n")
	var cleanedLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue // 跳过空行和注释行
		}
		cleanedLines = append(cleanedLines, line)
	}
	input = strings.Join(cleanedLines, "")

	// 2. 去掉所有空白字符
	input = strings.ReplaceAll(input, " ", "")
	input = strings.ReplaceAll(input, "\t", "")

	// 3. 去掉 0x 前缀（如果有）
	input = strings.TrimPrefix(input, "0x")
	input = strings.TrimPrefix(input, "0X")

	// 4. 验证是否为有效的16进制字符
	// 检测是否有非ASCII字符（可能是编码问题导致的乱码）
	hasNonASCII := false
	firstInvalidPos := -1
	firstInvalidChar := rune(0)
	
	for i, ch := range input {
		if !isHexChar(ch) {
			if firstInvalidPos == -1 {
				firstInvalidPos = i
				firstInvalidChar = ch
			}
			// 检测是否为非ASCII字符（Unicode码点 > 127）
			if ch > 127 {
				hasNonASCII = true
			}
		}
	}
	
	// 如果有非ASCII字符，给出更友好的错误提示
	if hasNonASCII {
		return nil, fmt.Errorf("码流中包含非16进制字符（可能是编码问题导致的乱码），请检查输入是否为纯16进制格式。\n"+
			"有效字符: 0-9, a-f, A-F\n"+
			"第一个无效字符位置: %d", firstInvalidPos)
	}
	
	// 如果有无效的ASCII字符，给出具体错误
	if firstInvalidPos != -1 {
		return nil, fmt.Errorf("无效的16进制字符 '%c' (位置: %d)\n"+
			"有效字符: 0-9, a-f, A-F", firstInvalidChar, firstInvalidPos)
	}

	// 5. 长度必须是偶数，奇数则在前面补0
	if len(input)%2 != 0 {
		input = "0" + input
	}

	// 6. 转换为字节
	bytes := make([]byte, len(input)/2)
	for i := 0; i < len(input); i += 2 {
		b, _ := strconv.ParseUint(input[i:i+2], 16, 8)
		bytes[i/2] = byte(b)
	}

	return bytes, nil
}

// isHexChar 判断是否为16进制字符
func isHexChar(ch rune) bool {
	return (ch >= '0' && ch <= '9') ||
		(ch >= 'a' && ch <= 'f') ||
		(ch >= 'A' && ch <= 'F')
}

// FormatHex 格式化16进制字符串（添加空格）
func FormatHex(data []byte) string {
	hexStr := hex.EncodeToString(data)
	var result []rune
	for i, ch := range hexStr {
		if i > 0 && i%2 == 0 {
			result = append(result, ' ')
		}
		result = append(result, ch)
	}
	return string(result)
}

// ParseHexBytes 将字节切片转为16进制字符串
func ParseHexBytes(data []byte) string {
	return hex.EncodeToString(data)
}