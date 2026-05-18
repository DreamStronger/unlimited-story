# 复杂结构体测试用例

## 结构体定义

```c
// 自定义类型定义
typedef unsigned char BYTE;
typedef unsigned short WORD;
typedef unsigned int DWORD;
typedef unsigned long long QWORD;
typedef int INT;

// 嵌套结构体
typedef struct InnerStruct {
    WORD inner1;    // 2 bytes
    DWORD inner2;   // 4 bytes
} InnerStruct;

// 联合体
typedef union DataUnion {
    DWORD u32;
    WORD u16[2];
    BYTE u8[4];
} DataUnion;

// 主结构体 (64 bytes)
typedef struct ComplexStruct {
    // === 基本类型 (15 bytes + 1 padding) ===
    BYTE byte1;         // offset 0, size 1
    BYTE reserved;      // offset 1, size 1 (padding)
    WORD word1;         // offset 2, size 2
    DWORD dword1;       // offset 4, size 4
    QWORD qword1;       // offset 8, size 8
    
    // === 位域 (4 bytes) ===
    // offset 16, 使用 DWORD (4 bytes) 存储
    DWORD bit1 : 4;     // bits [31:28], 4 bits, hex: 0xA
    DWORD bit2 : 12;    // bits [27:16], 12 bits, hex: 0xBCD
    DWORD bit3 : 16;    // bits [15:0], 16 bits, hex: 0xEF01
    
    // === 数组 (8 bytes) ===
    BYTE arr1[4];       // offset 20, size 4
    WORD arr2[2];       // offset 24, size 4
    
    // === 嵌套结构体 (6 bytes + 2 padding) ===
    InnerStruct nested; // offset 28, size 6
    // padding 2 bytes at offset 34
    
    // === 联合体 (4 bytes) ===
    DataUnion uni;      // offset 36, size 4
    
    // === 填充到64字节 ===
    BYTE padding[24];   // offset 40, size 24
} ComplexStruct;
```

## 内存布局 (大端序)

| Offset | Size | Field          | Hex Value      | Description |
|--------|------|----------------|----------------|-------------|
| 0      | 1    | byte1          | `11`           | 基本字节 |
| 1      | 1    | reserved       | `00`           | 保留/填充 |
| 2      | 2    | word1          | `22 33`        | 16位字 = 0x2233 |
| 4      | 4    | dword1         | `44 55 66 77`  | 32位双字 = 0x44556677 |
| 8      | 8    | qword1         | `88 99 AA BB CC DD EE FF` | 64位四字 |
| 16     | 4    | 位域           | `AB CD EF 01`  | bit1=0xA, bit2=0xBCD, bit3=0xEF01 |
| 20     | 4    | arr1[4]        | `12 34 56 78`  | 字节数组 |
| 24     | 4    | arr2[2]        | `9A BC DE F0`  | 字数组 [0x9ABC, 0xDEF0] |
| 28     | 2    | nested.inner1  | `11 22`        | 嵌套结构体字段1 |
| 30     | 4    | nested.inner2  | `33 44 55 66`  | 嵌套结构体字段2 |
| 34     | 2    | (padding)      | `00 00`        | 对齐填充 |
| 36     | 4    | uni            | `77 88 99 AA`  | 联合体 |
| 40     | 24   | padding[24]    | `FF...FF`      | 填充字节 |

## 测试数据

### 大端序码流 (128个十六进制字符 = 64字节)

```
11002233445566778899AABBCCDDEEFFABCDEF01123456789ABCDEF01122334455660000778899AAFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF
```

### 格式化展示

```
11 00                                       - byte1=0x11, reserved=0x00
22 33                                       - word1 = 0x2233
44 55 66 77                                 - dword1 = 0x44556677
88 99 AA BB CC DD EE FF                     - qword1 = 0x8899AABBCCDDEEFF
AB CD EF 01                                 - 位域: bit1=0xA, bit2=0xBCD, bit3=0xEF01
12 34 56 78                                 - arr1 = [0x12, 0x34, 0x56, 0x78]
9A BC DE F0                                 - arr2 = [0x9ABC, 0xDEF0]
11 22                                       - nested.inner1 = 0x1122
33 44 55 66                                 - nested.inner2 = 0x33445566
00 00                                       - padding (2 bytes)
77 88 99 AA                                 - uni.u32 = 0x778899AA
FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF FF  - padding[24]
```

## 预期解析结果

### 基本字段
- `byte1`: 17 (0x11)
- `word1`: 8755 (0x2233)
- `dword1`: 1146437367 (0x44556677)
- `qword1`: 9833741161324121599 (0x8899AABBCCDDEEFF)

### 位域字段
- `bit1`: 10 (0xA) - 高4位
- `bit2`: 3021 (0xBCD) - 中间12位
- `bit3`: 61121 (0xEF01) - 低16位

### 数组字段
- `arr1`: [18, 52, 86, 120] = [0x12, 0x34, 0x56, 0x78]
- `arr2`: [39612, 57008] = [0x9ABC, 0xDEF0]

### 嵌套结构体
- `nested.inner1`: 4386 (0x1122)
- `nested.inner2`: 859885926 (0x33445566)

### 联合体
- `uni.u32`: 2004311978 (0x778899AA)
- `uni.u16`: [30600, 39338] = [0x7788, 0x99AA]
- `uni.u8`: [119, 136, 153, 170] = [0x77, 0x88, 0x99, 0xAA]

### 填充
- `padding`: 24个 0xFF 字节

## 使用说明

1. 在应用中添加自定义类型：BYTE, WORD, DWORD, QWORD, INT
2. 解析结构体定义
3. 选择 `ComplexStruct` 结构体
4. 输入码流（大端序）
5. 验证解析结果是否符合预期
