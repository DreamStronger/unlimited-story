package parser

// ASTNode AST 节点接口
type ASTNode interface {
	nodeType()
}

// Decl 声明接口
type Decl interface {
	ASTNode
	GetLine() int
}

// StructDecl 结构体/联合声明
type StructDecl struct {
	Name                string      // 可为空（匿名）
	Kind                string      // "struct" | "union"
	Fields              []FieldDecl
	IsForwardDeclaration bool       // 是否为前向声明
	Line                int
}

func (d *StructDecl) nodeType() {}
func (d *StructDecl) GetLine() int { return d.Line }

// FieldDecl 字段声明
type FieldDecl struct {
	Name       string      // 可为空（匿名结构体/联合）
	Type       TypeSpec
	ArraySize  int         // 数组大小，0表示非数组
	BitWidth   int         // 位宽，0表示非位域
	IsPointer  bool
	Line       int
}

func (d *FieldDecl) nodeType() {}
func (d *FieldDecl) GetLine() int { return d.Line }

// TypedefDecl typedef 声明
type TypedefDecl struct {
	Name       string    // typedef 名称
	TargetName string    // 目标类型名称
	TypeSpec   *TypeSpec // 完整的类型信息（包括匿名结构体）
	Line       int
}

func (d *TypedefDecl) nodeType() {}
func (d *TypedefDecl) GetLine() int { return d.Line }

// TypeSpec 类型说明
type TypeSpec struct {
	Category   string     // "primitive" | "custom" | "struct" | "union"
	Name       string     // 类型名
	NestedDecl *StructDecl // 匿名结构体/联合定义
}

func (t *TypeSpec) nodeType() {}

// ParseError 解析错误
type ParseError struct {
	Message string
	Line    int
	Column  int
}

func (e *ParseError) Error() string {
	return e.Message
}