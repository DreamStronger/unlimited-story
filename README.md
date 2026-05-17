# ToolBox - 码流解析工具

基于 Go + Wails + React + TypeScript 的桌面客户端工具箱，核心功能为码流解析工具。

## 项目概述

ToolBox 是一个用于解析 C 语言结构体并将 16 进制码流按照结构体格式解析的工具。支持：

- 解析 C 语言结构体定义（支持结构体、联合体、匿名结构体、匿名联合）
- 将 16 进制码流按结构体格式解析
- 支持嵌套结构体、数组、位域、指针、typedef
- 支持自定义类型映射
- 提供可视化的树形结果展示
- 支持结构体管理和解析记录保存

## 技术栈

### 后端
- **Go 1.25+** - 后端语言
- **Wails v2** - 桌面应用框架
- **modernc.org/sqlite** - 纯 Go SQLite 驱动（无需 CGO）

### 前端
- **React 18** - 前端框架
- **TypeScript 5** - 编程语言
- **shadcn/ui** - UI 组件库
- **Tailwind CSS 3** - 样式方案
- **Zustand 4** - 状态管理
- **Monaco Editor** - 代码编辑器

## 项目结构

```
ToolBox/
├── internal/              # Go 内部包
│   ├── parser/           # C 结构体解析器
│   │   ├── lexer.go      # 词法分析器
│   │   ├── parser.go     # 语法分析器
│   │   ├── ast.go        # AST 定义
│   │   └── semantic.go   # 语义分析器
│   ├── stream/           # 码流解析引擎
│   │   ├── validator.go  # Hex 验证器
│   │   ├── field_parser.go # 字段解析器
│   │   └── result_builder.go # 结果构建器
│   ├── database/         # 数据库访问层
│   │   ├── db.go         # 数据库初始化
│   │   ├── struct_repo.go # 结构体仓库
│   │   ├── custom_type_repo.go # 自定义类型仓库
│   │   ├── typedef_repo.go # typedef 仓库
│   │   ├── record_repo.go # 解析记录仓库
│   │   └── config_repo.go # 配置仓库
│   ├── service/          # 业务服务层
│   │   ├── struct_service.go # 结构体服务
│   │   ├── parse_service.go # 解析服务
│   │   ├── custom_type_service.go # 自定义类型服务
│   │   ├── typedef_service.go # typedef 服务
│   │   └── record_service.go # 解析记录服务
│   └── model/            # 数据模型
│       ├── struct_def.go # 结构体定义
│       ├── field_def.go  # 字段定义
│       ├── custom_type.go # 自定义类型
│       ├── typedef.go    # typedef 定义
│       └── parse_result.go # 解析结果
├── frontend/             # React 前端
│   ├── src/
│   │   ├── components/  # React 组件
│   │   ├── hooks/       # 自定义 Hooks
│   │   ├── store/       # Zustand 状态管理
│   │   ├── services/    # Wails API 服务
│   │   ├── types/       # TypeScript 类型定义
│   │   ├── lib/         # 工具函数
│   │   ├── App.tsx      # 主应用组件
│   │   ├── main.tsx     # 入口文件
│   │   └── index.css    # 样式文件
│   ├── package.json     # 依赖配置
│   ├── vite.config.ts   # Vite 配置
│   ├── tailwind.config.js # Tailwind 配置
│   └── tsconfig.json    # TypeScript 配置
├── docs/
│   └── plans/
│       └── 2026-05-16-stream-parser-design.md # 架构设计文档
├── app.go                # Wails 应用主入口
├── main.go               # Go 主入口
├── wails.json            # Wails 配置
├── go.mod                # Go 模块定义
└── README.md             # 项目说明
```

## 开发进度

### ✅ 已完成
1. ✅ 初始化 Wails 项目
2. ✅ 创建 Go 后端基础结构（model、database、service）
3. ✅ 实现 C 结构体解析器（lexer、parser、semantic）
4. ✅ 实现码流解析引擎（validator、parser、field_parser）
5. ✅ 创建前端基础结构（React + shadcn/ui + Tailwind）
6. ✅ Go 代码编译通过
7. ✅ 实现前端核心组件（StreamParser、StructManager、CustomTypeManager、ParseRecords）
8. ✅ 集成前后端并测试
9. ✅ 实现完整的用户界面
10. ✅ 结构体管理、自定义类型管理、解析记录分页功能
11. ✅ 码流解析支持注释行过滤（以 `#` 开头的行）
12. ✅ 解析记录可视化展示（树形结构）

## 快速开始

### 前端开发

```bash
cd frontend
npm install
npm run dev
```

### 后端开发

```bash
go mod tidy
go build ./...
```

### Wails 开发模式

```bash
wails dev
```

## 核心功能

### 1. C 结构体解析

支持完整的 C 语言结构体语法：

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

// 位域
struct Flags {
    unsigned int ready : 1;
    unsigned int error : 1;
    unsigned int code  : 6;
};

// typedef
typedef unsigned int UINT32;
```

### 2. 码流解析

- 支持 16 进制字符串输入
- 支持文件加载二进制数据
- 支持码流偏移设置
- 支持字节序选择（大端/小端）
- 支持字节对齐配置
- 支持注释行过滤（以 `#` 开头的行会被忽略）
- 自动检测非 ASCII 字符并提示编码问题

### 3. 结果展示

- 树形结构展示解析结果
- 显示字段偏移量和字节大小
- 支持复制字段值到剪贴板
- 支持导出为 JSON 格式

### 4. 数据管理

- 结构体定义 CRUD（支持分页）
- 自定义类型管理（支持分页）
- 解析记录保存与可视化查看（支持分页）
- 数据导入导出
- 一键复制结构体源码

## 架构设计

详细的架构设计文档请参考：[docs/plans/2026-05-16-stream-parser-design.md](docs/plans/2026-05-16-stream-parser-design.md)

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

---

**当前版本**: v1.0.0  
**开发状态**: 核心功能已完成  
**最后更新**: 2026-05-17