package stream

import (
	"testing"
)

func TestHexValidator_ValidateAndClean(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []byte
		wantErr bool
	}{
		{
			name:    "simple hex",
			input:   "01020304",
			want:    []byte{0x01, 0x02, 0x03, 0x04},
			wantErr: false,
		},
		{
			name:    "hex with spaces",
			input:   "01 02 03 04",
			want:    []byte{0x01, 0x02, 0x03, 0x04},
			wantErr: false,
		},
		{
			name:    "hex with 0x prefix",
			input:   "0x01020304",
			want:    []byte{0x01, 0x02, 0x03, 0x04},
			wantErr: false,
		},
		{
			name:    "mixed case",
			input:   "AaBbCcDd",
			want:    []byte{0xAA, 0xBB, 0xCC, 0xDD},
			wantErr: false,
		},
		{
			name:    "newlines and tabs",
			input:   "01\n02\t03 04",
			want:    []byte{0x01, 0x02, 0x03, 0x04},
			wantErr: false,
		},
		{
			name:    "invalid character",
			input:   "01GG02",
			wantErr: true,
		},
		{
			name:    "empty input",
			input:   "",
			wantErr: false, // Empty input returns empty bytes
			want:    []byte{},
		},
		{
			name:    "only spaces",
			input:   "   ",
			wantErr: false, // Only spaces returns empty bytes
			want:    []byte{},
		},
		{
			name:    "odd length",
			input:   "123",
			wantErr: false, // Odd length is auto-padded with trailing 0
			want:    []byte{0x12, 0x30},
		},
		{
			name:    "hex with comment lines",
			input:   "# This is a comment\n01 02 03 04\n# Another comment\n05 06",
			wantErr: false,
			want:    []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06},
		},
		{
			name:    "only comment lines",
			input:   "# Comment 1\n# Comment 2\n# Comment 3",
			wantErr: false, // Only comments returns empty bytes
			want:    []byte{},
		},
		{
			name:    "comment with garbled text",
			input:   "# 乱码注释 - 测试\n01 02 03 04\n# 更多乱码",
			wantErr: false,
			want:    []byte{0x01, 0x02, 0x03, 0x04},
		},
		{
			name:    "garbled text not in comment",
			input:   "01 02 乱码 03",
			wantErr: true, // Non-ASCII characters outside comments should error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewHexValidator()
			got, err := validator.ValidateAndClean(tt.input)
			
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAndClean() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if !tt.wantErr {
				if len(got) != len(tt.want) {
					t.Errorf("ValidateAndClean() length = %d, want %d", len(got), len(tt.want))
					return
				}
				for i := range got {
					if got[i] != tt.want[i] {
						t.Errorf("ValidateAndClean()[%d] = %02x, want %02x", i, got[i], tt.want[i])
					}
				}
			}
		})
	}
}

func TestFormatHex(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{
			name: "simple",
			data: []byte{0x01, 0x02, 0x03, 0x04},
			want: "01 02 03 04",
		},
		{
			name: "single byte",
			data: []byte{0xFF},
			want: "ff", // hex.EncodeToString returns lowercase
		},
		{
			name: "empty",
			data: []byte{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatHex(tt.data)
			if got != tt.want {
				t.Errorf("FormatHex() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseHexBytes(t *testing.T) {
	data := []byte{0x01, 0x02, 0xAA, 0xBB}
	expected := "0102aabb"
	
	got := ParseHexBytes(data)
	if got != expected {
		t.Errorf("ParseHexBytes() = %q, want %q", got, expected)
	}
}