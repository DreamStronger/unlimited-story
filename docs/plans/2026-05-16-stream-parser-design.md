# 码流解析工具架构设计文档

**项目名称**: ToolBox - 码流解析工具  
**设计日期**: 2026-05-16  
**技术栈**: Go + Wails + React + TypeScript

---

## 1. 项目概述

### 1.1 项目背景

开发一个桌面客户端工具箱，其中核心功能为**码流解析工具**，用于解析 C 语言结构体定义，并将 16 进制码流按照结构体格式进行解析和可视化展示。

### 1.2 核心功能

- 解析 C 语言结构体定义（支持结构体、联合体、匿名结构体、匿名联合）
- 将 16 进制码流按结构体格式解析
- 支持嵌套结构体、数组、位域、指针、typedef
- 支持自定义类型映射
- 提供可视化的树形结果展示
- 支持结构体管理和解析记录保存

---

## 2. 需求汇总

### 2.1 功能需求

| # | 需求 | 说明 |
|---|------|------|
| 1 | 解析 C 结构体定义 | 支持直接粘贴 C 语言结构体代码 |
| 2 | 16 进制码流解析 | 将码流按结构体格式解析 |
| 3 | 码流输入检查 | 清理非法字符，验证格式 |
| 4 | 支持联合体 | 解析 union 类型 |
| 5 | 支持匿名结构体/联合 | 匿名结构体字段提升 |
| 6 | 自定义类型管理 | 用户可添加自定义类型及位宽 |
| 7 | 字节序选择 | 默认大端序，用户可选择 |
| 8 | 字节对齐 | 默认 1 字节对齐，支持自动计算 |
| 9 | 结构体管理 | CRUD 操作 |
| 10 | 解析记录保存 | 使用 modern-sqlite 持久化 |
| 11 | 多结构体输入 | 用户输入多个结构体，选择用于解析的结构体 |
| 12 | 树形结构展示 | 可展开/折叠的树形视图 |
| 13 | 复制字段值 | 点击字段值复制到剪贴板 |
| 14 | 码流偏移 | 支持从指定偏移位置开始解析，默认 0 |
| 15 | typedef 支持 | 支持 typedef 定义的类型 |
| 16 | 前向引用 | 支持结构体前向声明 |
| 17 | 错误定位 | 语法错误高亮显示具体位置 |

### 2.2 非功能需求

- **性能**: 支持大文件解析（分块处理）
- **可用性**: 白色主题，现代化 UI
- **可维护性**: 清晰的模块划分，高测试覆盖率
- **可扩展性**: 易于添加新的数据类型和解析规则

---

## 3. 技术栈

| 层级 | 技术选型 | 版本 |
|------|----------|------|
| 前端框架 | React | 18+ |
| 编程语言 | TypeScript | 5+ |
| UI 组件库 | shadcn/ui | latest |
| 样式方案 | Tailwind CSS | 3+ |
| 状态管理 | Zustand | 4+ |
| 代码编辑器 | Monaco Editor | latest |
| 后端语言 | Go | 1.21+ |
| 桌面框架 | Wails | v2 |
| 数据库 | SQLite (modernc.org/sqlite) | 1.28+ |
| 构建工具 | Vite | 5+ |

---

## 4. 整体架构

### 4.1 架构层次图

```
┌─────────────────────────────────────────────────┐
│                  React Frontend                  │
│  ┌───────────┐ ┌───────────┐ ┌────────────────┐ │
│  │ Struct    │ │ Hex Input │ │ Result Tree    │ │
│  │ Editor    │ │ Panel     │ │ View           │ │
│  └─────┬─────┘ └─────┬─────┘ └───────┬────────┘ │
│        │             │               │          │
│  ┌─────┴─────────────┴───────────────┴────────┐ │
│  │           Wails Bindings (Bridge)           │ │
│  └─────────────────┬──────────────────────────┘ │
└────────────────────┼────────────────────────────┘
                     │
┌────────────────────┼────────────────────────────┐
│                Go Backend                        │
│  ┌─────────────────┴──────────────────────────┐ │
│  │              Service Layer                  │ │
│  │  ┌──────────────┐  ┌─────────────────────┐ │ │
│  │  │ C Struct     │  │ Stream Parser       │ │ │
│  │  │ Parser       │  │ Engine              │ │ │
│  │  └──────┬───────┘  └──────────┬──────────┘ │ │
│  │         │                     │            │ │
│  │  ┌──────┴───────┐  ┌─────────┴──────────┐ │ │
│  │  │ Struct Meta  │  │ Parse Result       │ │ │
│  │  │ Model        │  │ Model              │ │ │
│  │  └──────────────┘  └────────────────────┘ │ │
│  │                                             │ │
│  │  ┌──────────────────────────────────────┐  │ │
│  │  │ Template Manager (CRUD)              │  │ │
│  │  └──────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────┘
```

### 4.2 核心模块

1. **C Struct Parser** - 将 C 结构体文本解析为结构化元数据
2. **Stream Parser Engine** - 根据元数据解析 16 进制码流
3. **Template Manager** - 保存/加载常用结构体定义
4. **Custom Type Manager** - 管理自定义类型映射
5. **Database Layer** - 数据持久化（SQLite）

---

## 5. 核心模块设计

### 5.1 C 结构体解析器

#### 5.1.1 解析流程

```
C 代码文本
    │
    ▼
┌─────────────────┐
│  Lexer (词法分析)│  → Token流
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Parser (语法分析)│ → AST
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Semantic       │
│  Analyzer       │ → StructDef + 字段偏移计算
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Validator      │ → 错误定位 + 警告
└─────────────────┘
```

#### 5.1.2 支持的语法规则

```c
// 基本结构体
struct MyStruct {
    uint32_t id;
    char name[32];
};

// 嵌套结构体
struct Outer {
    struct Inner {
        int x;
        int y;
    } inner;
};

// 联合体
union Data {
    int i;
    float f;
    char str[4];
};

// 匿名结构体/联合
struct Packet {
    uint8_t type;
    union {
        struct {
            uint16_t x;
            uint16_t y;
        } coords;
        uint8_t bytes[5];
    };
};

// 位域
struct Flags {
    unsigned int ready : 1;
    unsigned int error : 1;
    unsigned int code  : 6;
};

// 指针
struct Node {
    int value;
    struct Node* next;
};

// typedef
typedef unsigned int UINT32;
typedef struct { int x; int y; } Point;

// 前向声明
struct Forward;
```

#### 5.1.3 对齐处理逻辑

```go
// AlignmentConfig 对齐配置
type AlignmentConfig struct {
    Mode       string  // "1" | "2" | "4" | "8" | "auto"
    ByteOrder  string  // "big" | "little"
}

// CalculateOffsets 计算字段偏移量
func CalculateOffsets(fields []FieldDecl, config AlignmentConfig) []FieldDef {
    var offset int
    var alignment int
    
    if config.Mode == "auto" {
        alignment = calculateAutoAlignment(fields)
    } else {
        alignment = parseInt(config.Mode)
    }
    
    for _, field := range fields {
        // 计算字段对齐后的偏移量
        fieldSize := getFieldSize(field)
        fieldAlign := getFieldAlignment(field, alignment)
        
        // 对齐到 fieldAlign 的倍数
        if offset % fieldAlign != 0 {
            offset += fieldAlign - (offset % fieldAlign)
        }
        
        // 设置字段偏移量
        fieldDef.Offset = offset
        offset += fieldSize
    }
    
    return fieldDefs
}

// 联合体的特殊处理：所有字段偏移量都是0，大小取最大字段
func calculateUnionOffsets(fields []FieldDecl) []FieldDef {
    maxSize := 0
    for _, field := range fields {
        size := getFieldSize(field)
        if size > maxSize {
            maxSize = size
        }
        field.Offset = 0  // 联合体所有字段偏移为0
    }
}
```

### 5.2 码流解析引擎

#### 5.2.1 解析流程

```
16进制字符串
    │
    ▼
┌─────────────────┐
│  Hex Validator  │ → 清理非法字符 + 验证格式
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Byte Converter │ → []byte 字节流
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Field Parser   │ → 根据字段定义逐个解析
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Result Builder │ → 构建树形结果
└─────────────────┘
```

#### 5.2.2 Hex Validator

```go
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
```

#### 5.2.3 Field Parser

```go
// ParseField 解析单个字段
func (p *FieldParser) ParseField(
    data []byte, 
    field FieldDef, 
    offset int,
) (FieldResult, error) {
    result := FieldResult{
        Name:      field.Name,
        Type:      field.Type.Name,
        Offset:    offset,
        ByteSize:  field.Type.ByteSize,
    }
    
    // 1. 检查数据是否足够
    if offset + field.Type.ByteSize > len(data) {
        result.Warning = fmt.Sprintf("insufficient data: need %d bytes, got %d", 
            field.Type.ByteSize, len(data) - offset)
        return result, nil
    }
    
    // 2. 提取原始字节
    result.RawHex = hex.EncodeToString(data[offset : offset+field.Type.ByteSize])
    
    // 3. 根据类型解析
    switch field.Type.Category {
    case "primitive":
        result.Value = p.parsePrimitive(data[offset:], field.Type)
    case "custom":
        result.Value = p.parseCustomType(data[offset:], field.Type)
    case "struct", "union":
        result.Children = p.parseNestedStruct(data[offset:], field)
    }
    
    // 4. 处理数组
    if field.ArraySize > 0 {
        result.Value = p.parseArray(data[offset:], field)
    }
    
    // 5. 处理位域
    if field.BitWidth > 0 {
        result.Value = p.parseBitField(data[offset:], field)
        result.BitOffset = field.BitOffset
        result.BitWidth = field.BitWidth
    }
    
    // 6. 处理指针
    if field.IsPointer {
        result.IsPointer = true
        result.Value = p.parsePointer(data[offset:], field.Type)
    }
    
    return result, nil
}
```

---

## 6. 数据模型设计

### 6.1 Go 后端核心模型

```go
// ========== 结构体元数据模型 ==========

// StructDef 结构体/联合定义
type StructDef struct {
    ID                   string       // 唯一标识
    Name                 string       // 结构体名（匿名则为空）
    Kind                 string       // "struct" | "union" | "anonymous_struct" | "anonymous_union"
    Fields               []FieldDef   // 字段列表
    Size                 int          // 字节大小
    Alignment            int          // 对齐字节数
    Source               string       // 原始 C 代码文本
    IsForwardDeclaration bool         // 是否为前向声明
    CreatedAt            time.Time
    UpdatedAt            time.Time
}

// FieldDef 字段定义
type FieldDef struct {
    Name         string      // 字段名
    Type         FieldType   // 字段类型
    Offset       int         // 偏移量（字节）
    BitOffset    int         // 位偏移（位域用）
    BitWidth     int         // 位宽（位域用，0表示非位域）
    ArraySize    int         // 数组长度，0表示非数组
    IsPointer    bool        // 是否指针
    NestedRef    string      // 引用的嵌套结构体ID（嵌套时使用）
    IsAnonymous  bool        // 是否匿名结构体/联合
    PromotedFrom string      // 提升来源（父结构体路径）
}

// FieldType 字段类型
type FieldType struct {
    Category    string      // "primitive" | "custom" | "struct" | "union"
    Name        string      // 类型名，如 "uint32", "MyStruct"
    ByteSize    int         // 字节大小
    IsForward   bool        // 是否为前向引用
}

// ========== 自定义类型模型 ==========

type CustomType struct {
    ID        string
    Name      string       // 类型名
    ByteSize  int          // 字节大小
    Category  string       // "integer" | "float" | "binary"
    Signed    bool         // 是否为有符号类型（仅 integer 类别）
    CreatedAt time.Time
}

// ========== typedef 模型 ==========

type Typedef struct {
    ID         string
    Name       string       // typedef 名称
    TargetName string       // 目标类型名称
    CreatedAt  time.Time
}

// ========== 解析结果模型 ==========

type ParseRecord struct {
    ID           string
    StructID     string       // 使用的结构体ID
    StructName   string
    HexInput     string       // 原始16进制输入
    StreamOffset int          // 码流偏移量
    ByteOrder    string       // "big" | "little"
    Alignment    int          // 使用的对齐字节数
    Result       string       // JSON序列化的解析结果
    CreatedAt    time.Time
}

// ParseResult 解析结果
type ParseResult struct {
    StructName  string        // 使用的结构体名
    TotalBytes  int           // 总字节数
    Warnings    []string      // 警告信息（如码流不足）
    Fields      []FieldResult // 字段解析结果
}

// FieldResult 字段解析结果
type FieldResult struct {
    Name        string         // 字段名
    Type        string         // 类型描述
    Offset      int            // 偏移量
    ByteSize    int            // 字节大小
    RawHex      string         // 原始16进制值
    Value       interface{}    // 解析后的值
    BitOffset   int            // 位偏移（位域）
    BitWidth    int            // 位宽（位域）
    IsPointer   bool           // 是否指针
    Children    []FieldResult  // 嵌套结构体/联合的子字段
    Warning     string         // 警告信息
    PromotedFrom string        // 提升来源
}
```

---

## 7. 数据库设计

### 7.1 数据库表结构

```sql
-- 结构体定义表
CREATE TABLE struct_defs (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK(kind IN ('struct', 'union', 'anonymous_struct', 'anonymous_union')),
    size        INTEGER NOT NULL,
    alignment   INTEGER NOT NULL,
    source      TEXT NOT NULL,
    fields      TEXT NOT NULL,
    created_at  INTEGER NOT NULL,
    updated_at  INTEGER NOT NULL
);

CREATE INDEX idx_struct_name ON struct_defs(name);
CREATE INDEX idx_struct_created ON struct_defs(created_at);

-- 自定义类型表
CREATE TABLE custom_types (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    byte_size   INTEGER NOT NULL,
    category    TEXT NOT NULL DEFAULT 'binary' CHECK(category IN ('integer', 'float', 'binary')),
    signed      INTEGER NOT NULL DEFAULT 0,
    created_at  INTEGER NOT NULL
);

CREATE INDEX idx_custom_type_name ON custom_types(name);

-- typedef 定义表
CREATE TABLE typedefs (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    target_type TEXT NOT NULL,
    created_at  INTEGER NOT NULL
);

CREATE INDEX idx_typedef_name ON typedefs(name);

-- 解析记录表（无外键约束）
CREATE TABLE parse_records (
    id             TEXT PRIMARY KEY,
    struct_id      TEXT NOT NULL,
    struct_name    TEXT NOT NULL,
    hex_input      TEXT NOT NULL,
    stream_offset  INTEGER NOT NULL DEFAULT 0,
    byte_order     TEXT NOT NULL CHECK(byte_order IN ('big', 'little')),
    alignment      INTEGER NOT NULL,
    result         TEXT NOT NULL,
    created_at     INTEGER NOT NULL
);

CREATE INDEX idx_record_struct ON parse_records(struct_id);
CREATE INDEX idx_record_created ON parse_records(created_at);

-- 配置表
CREATE TABLE config (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- 初始化默认配置
INSERT INTO config (key, value) VALUES 
    ('default_byte_order', 'big'),
    ('default_alignment', 'auto'),
    ('theme', 'light');
```

### 7.2 数据库访问层

```go
// 使用 modernc.org/sqlite（纯 Go 实现，无需 CGO）
import (
    "database/sql"
    _ "modernc.org/sqlite"
)

func NewDatabase(dbPath string) (*Database, error) {
    // 使用 modernc.org/sqlite 驱动
    conn, err := sql.Open("sqlite", dbPath)
    if err != nil {
        return nil, err
    }
    
    // 启用 WAL 模式（提高并发性能）
    conn.Exec("PRAGMA journal_mode=WAL")
    conn.Exec("PRAGMA synchronous=NORMAL")
    conn.Exec("PRAGMA cache_size=10000")
    conn.Exec("PRAGMA temp_store=MEMORY")
    
    db := &Database{conn: conn}
    
    if err := db.initSchema(); err != nil {
        return nil, err
    }
    
    return db, nil
}
```

---

## 8. 前端设计

### 8.1 界面布局

```
┌─────────────────────────────────────────────────────────────┐
│  ToolBar: [保存结构体] [加载结构体] [设置] [字节序选择]       │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────────┬──────────────────────────────────┐ │
│  │                     │                                   │ │
│  │  Struct Editor      │  Hex Input Panel                 │ │
│  │  (Monaco Editor)    │  ┌─────────────────────────────┐ │ │
│  │                     │  │ 输入框 + 清理按钮           │ │ │
│  │  支持语法高亮        │  │ 从文件加载                  │ │ │
│  │  错误提示            │  │ 码流偏移: [0]               │ │ │
│  │                     │  └─────────────────────────────┘ │ │
│  │                     │  ┌─────────────────────────────┐ │ │
│  │                     │  │ 字节序: [Big ▼]             │ │ │
│  │                     │  │ 对齐: [Auto ▼]              │ │ │
│  │                     │  │ [解析] 按钮                 │ │ │
│  │                     │  └─────────────────────────────┘ │ │
│  ├─────────────────────┴──────────────────────────────────┤ │
│  │                                                           │ │
│  │  Parse Result Tree View                                  │ │
│  │  ┌─────────────────────────────────────────────────────┐│ │
│  │  │ ▼ MyStruct (12 bytes)                               ││ │
│  │  │   ├─ id: uint32 = 0x12345678 (offset: 0)           ││ │
│  │  │   ├─ name: char[32] = "Hello" (offset: 4)          ││ │
│  │  │   └─ value: float = 3.14 (offset: 36)              ││ │
│  │  │                                                     ││ │
│  │  │ [复制JSON] [保存结果]                               ││ │
│  │  └─────────────────────────────────────────────────────┘│ │
│  └─────────────────────────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────┤
│  Status Bar: 结构体数量: 5 | 解析记录: 23 | 对齐: Auto       │
└─────────────────────────────────────────────────────────────┘
```

### 8.2 React 组件结构

```typescript
App.tsx
├── Layout
│   ├── Header
│   │   ├── StructManager      // 结构体管理按钮
│   │   ├── Settings           // 设置按钮
│   │   └── ByteOrderSelector  // 字节序选择器
│   ├── MainContent
│   │   ├── LeftPanel
│   │   │   └── StructEditor   // C结构体编辑器
│   │   └── RightPanel
│   │       ├── HexInput       // 16进制输入面板
│   │       └── ParseControls  // 解析控制面板
│   └── BottomPanel
│       └── ResultTree         // 解析结果树形视图
│   └── StatusBar              // 状态栏
```

### 8.3 状态管理（Zustand）

```typescript
interface AppState {
  // 结构体相关
  structDefs: StructDef[];
  currentStructCode: string;
  selectedStructId: string | null;
  
  // 解析相关
  hexInput: string;
  streamOffset: number;
  byteOrder: 'big' | 'little';
  alignment: 'auto' | '1' | '2' | '4' | '8';
  parseResult: ParseResult | null;
  
  // 自定义类型
  customTypes: CustomType[];
  
  // Actions
  setStructDefs: (structs: StructDef[]) => void;
  addStructDef: (struct: StructDef) => void;
  updateStructDef: (struct: StructDef) => void;
  deleteStructDef: (id: string) => void;
  
  setHexInput: (hex: string) => void;
  setStreamOffset: (offset: number) => void;
  setByteOrder: (order: 'big' | 'little') => void;
  setAlignment: (align: 'auto' | '1' | '2' | '4' | '8') => void;
  
  parseStream: () => Promise<void>;
  saveParseRecord: () => Promise<void>;
  
  addCustomType: (type: CustomType) => void;
  deleteCustomType: (id: string) => void;
}
```

---

## 9. Wails 绑定层

### 9.1 核心接口

```go
// app.go
type App struct {
    structService    *StructService
    parseService     *ParseService
    templateService  *TemplateService
    customTypeService *CustomTypeService
    typedefService   *TypedefService
    recordService    *RecordService
}

// ========== 结构体管理接口 ==========

func (a *App) ParseDeclarations(code string) (*ParseDeclarationsResult, error)
func (a *App) SaveStructDef(structDef StructDef) error
func (a *App) GetStructDefList() ([]StructDef, error)
func (a *App) DeleteStructDef(id string) error

// ========== 码流解析接口 ==========

func (a *App) ParseHexStream(
    hexInput string,
    structId string,
    byteOrder string,
    alignment string,
    streamOffset int,
) (ParseResult, error)

func (a *App) ValidateHexInput(input string) (string, error)
func (a *App) OpenFileDialog() (string, error)

// ========== 自定义类型接口 ==========

func (a *App) AddCustomType(name string, byteSize int, category string, signed bool) error
func (a *App) GetCustomTypes() ([]CustomType, error)
func (a *App) UpdateCustomType(id, name string, byteSize int, category string, signed bool) error
func (a *App) DeleteCustomType(id string) error
func (a *App) ImportCustomTypes(types []CustomType) error
func (a *App) ExportCustomTypes() (string, error)

// ========== typedef 接口 ==========

func (a *App) SaveTypedef(typedef Typedef) error
func (a *App) GetTypedefs() ([]Typedef, error)
func (a *App) DeleteTypedef(id string) error

// ========== 解析记录接口 ==========

func (a *App) SaveParseRecord(record ParseRecord) error
func (a *App) GetParseRecords(limit int, offset int) ([]ParseRecord, error)
func (a *App) DeleteParseRecord(id string) error

// ========== 数据导入导出 ==========

func (a *App) ExportStructDefs() (string, error)
func (a *App) ImportStructDefs(jsonData string) error
func (a *App) ExportParseRecords(limit int) (string, error)

// ========== 结果导出 ==========

func (a *App) ExportResultJSON(result ParseResult) (string, error)
func (a *App) ExportResultXML(result ParseResult) (string, error)
func (a *App) SaveExportedResult(content string, format string) error

// ========== 剪贴板 ==========

func (a *App) CopyToClipboard(text string) error
func (a *App) GetFromClipboard() (string, error)
```

---

## 10. 测试框架

### 10.1 测试覆盖率目标

| 模块 | 目标覆盖率 | 关键测试点 |
|------|-----------|-----------|
| Lexer | 95% | 所有 Token 类型、边界情况、错误处理 |
| Parser | 90% | 各种结构体语法、嵌套、联合体、位域 |
| Semantic Analyzer | 90% | 对齐计算、偏移量计算、大小计算、字段提升 |
| Hex Validator | 95% | 各种非法输入、边界情况 |
| Field Parser | 90% | 所有基本类型、字节序、位域、数组、自定义类型 |
| Database | 80% | CRUD 操作、并发访问 |

### 10.2 测试示例

```go
func TestLexer(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected []Token
    }{
        {
            name:  "basic struct",
            input: "struct Test { int x; };",
            expected: []Token{
                {Type: TokenKeyword, Value: "struct"},
                {Type: TokenIdentifier, Value: "Test"},
                // ...
            },
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            lexer := NewLexer(tt.input)
            tokens := lexer.Tokenize()
            assert.Equal(t, tt.expected, tokens)
        })
    }
}
```

---

## 11. 项目目录结构

```
ToolBox/
├── build/                      # Wails 构建输出
├── frontend/                   # React 前端
│   ├── src/
│   │   ├── components/         # React 组件
│   │   │   ├── ui/            # shadcn/ui 组件
│   │   │   ├── StructEditor.tsx
│   │   │   ├── HexInput.tsx
│   │   │   ├── ResultTree.tsx
│   │   │   ├── StructManager.tsx
│   │   │   ├── StructSelector.tsx
│   │   │   ├── CustomTypeManager.tsx
│   │   │   └── Settings.tsx
│   │   ├── hooks/             # 自定义 Hooks
│   │   │   ├── useStruct.ts
│   │   │   ├── useParse.ts
│   │   │   └── useConfig.ts
│   │   ├── store/             # Zustand 状态管理
│   │   │   └── appStore.ts
│   │   ├── services/          # API 服务
│   │   │   └── wails.ts
│   │   ├── types/             # TypeScript 类型定义
│   │   │   └── index.ts
│   │   ├── lib/               # 工具函数
│   │   │   └── utils.ts
│   │   ├── App.tsx
│   │   ├── main.tsx
│   │   └── index.css
│   ├── public/
│   ├── package.json
│   ├── tsconfig.json
│   ├── tailwind.config.js
│   ├── vite.config.ts
│   └── components.json        # shadcn/ui 配置
├── internal/                   # Go 内部包
│   ├── parser/                # C 结构体解析器
│   │   ├── lexer.go
│   │   ├── lexer_test.go
│   │   ├── parser.go
│   │   ├── parser_test.go
│   │   ├── ast.go
│   │   ├── semantic.go
│   │   ├── semantic_test.go
│   │   └── validator.go
│   ├── stream/                # 码流解析引擎
│   │   ├── validator.go
│   │   ├── validator_test.go
│   │   ├── parser.go
│   │   ├── parser_test.go
│   │   ├── chunk_parser.go
│   │   ├── field_parser.go
│   │   └── result_builder.go
│   ├── database/              # 数据库访问层
│   │   ├── db.go
│   │   ├── struct_repo.go
│   │   ├── typedef_repo.go
│   │   ├── custom_type_repo.go
│   │   ├── record_repo.go
│   │   └── config_repo.go
│   ├── service/               # 业务服务层
│   │   ├── struct_service.go
│   │   ├── parse_service.go
│   │   ├── template_service.go
│   │   ├── custom_type_service.go
│   │   └── typedef_service.go
│   └── model/                 # 数据模型
│       ├── struct_def.go
│       ├── field_def.go
│       ├── parse_result.go
│       ├── custom_type.go
│       └── typedef.go
├── docs/
│   └── plans/
│       └── 2026-05-16-stream-parser-design.md  # 本文档
├── app.go                     # Wails 应用入口
├── main.go                    # Go 主入口
├── wails.json                 # Wails 配置
├── go.mod
├── go.sum
└── README.md
```

---

## 12. 关键设计决策

### 12.1 为什么选择 modernc.org/sqlite？

- **纯 Go 实现**：无需 CGO，跨平台编译更简单
- **性能优秀**：WAL 模式下性能接近原生 SQLite
- **维护活跃**：社区活跃，更新频繁
- **无依赖**：不依赖系统 SQLite 库，部署更简单

### 12.2 为什么选择手写 Lexer + Parser？

- **完全控制**：可以精确控制解析逻辑和错误处理
- **性能优化**：可以针对特定场景优化
- **学习价值**：深入理解编译原理
- **灵活性**：易于扩展和修改

### 12.3 为什么选择 Zustand 而不是 Redux？

- **简洁**：代码量少，易于理解
- **性能**：基于 Hooks，性能优秀
- **TypeScript 支持**：类型推断完善
- **无需 Provider**：使用更简单

### 12.4 为什么不使用数据库外键约束？

- **项目规则要求**：所有表关联通过应用层逻辑维护数据一致性
- **灵活性**：应用层可以更灵活地处理关联关系
- **性能**：避免外键检查的性能开销
- **可维护性**：应用层逻辑更易于调试和维护

### 12.5 为什么支持字段提升？

- **C 语言语义**：匿名结构体/联合的成员会被提升到父级作用域
- **使用便利**：用户可以直接访问提升后的字段
- **符合预期**：与 C 语言的实际行为一致

---

## 13. 未来扩展方向

### 13.1 短期扩展（1-2 个月）

- 支持更多 C 语言特性（如枚举、宏定义）
- 支持更多数据类型（如 long double）
- 优化大文件解析性能
- 添加更多导出格式（如 CSV、Excel）

### 13.2 中期扩展（3-6 个月）

- 支持实时码流解析（串口、网络）
- 支持码流对比功能
- 支持结构体模板库
- 支持团队协作（云端同步）

### 13.3 长期扩展（6+ 个月）

- 支持其他语言结构体（如 Rust、C++）
- 支持 AI 辅助解析
- 支持插件系统
- 支持移动端

---

## 14. 总结

本架构设计文档详细描述了码流解析工具的完整架构，包括：

- **技术选型**：Go + Wails + React + TypeScript + SQLite
- **核心模块**：C 结构体解析器、码流解析引擎、数据持久化层
- **数据模型**：结构体定义、字段定义、解析结果、自定义类型
- **数据库设计**：无外键约束，应用层维护关联
- **前端设计**：shadcn/ui + Tailwind CSS，白色主题
- **测试框架**：高覆盖率，关键路径全覆盖

该架构设计满足所有功能需求和非功能需求，具有良好的可扩展性和可维护性。

---

**文档版本**: v1.0  
**最后更新**: 2026-05-16
