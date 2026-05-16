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
	// 1. 去掉所有空白字符
	input = strings.ReplaceAll(input, " ", "")
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")
	input = strings.ReplaceAll(input, "\t", "")

	// 2. 去掉 0x 前缀（如果有）
	input = strings.TrimPrefix(input, "0x")
	input = strings.TrimPrefix(input, "0X")

	// 3. 验证是否为有效的16进制字符
	for i, ch := range input {
		if !isHexChar(ch) {
			return nil, fmt.Errorf("invalid hex character '%c' at position %d", ch, i)
		}
	}

	// 4. 长度必须是偶数
	if len(input)%2 != 0 {
		return nil, fmt.Errorf("hex string length must be even, got %d", len(input))
	}

	// 5. 转换为字节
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