package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yourusername/toolbox/internal/database"
	"github.com/yourusername/toolbox/internal/model"
	"github.com/yourusername/toolbox/internal/service"
)

// App Wails 应用主入口
type App struct {
	ctx            context.Context
	db             *database.Database
	structService  *service.StructService
	parseService   *service.ParseService
	customTypeSvc  *service.CustomTypeService
	typedefService *service.TypedefService
	recordService  *service.RecordService
	customTypeRepo *database.CustomTypeRepo
}

// NewApp 创建应用实例
func NewApp() *App {
	return &App{}
}

// startup 应用启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 初始化数据库
	dbPath := filepath.Join(".", "toolbox.db")
	db, err := database.NewDatabase(dbPath)
	if err != nil {
		return
	}
	a.db = db

	// 初始化服务
	structRepo := database.NewStructRepo(db)
	customTypeRepo := database.NewCustomTypeRepo(db)
	typedefRepo := database.NewTypedefRepo(db)
	recordRepo := database.NewRecordRepo(db)

	a.customTypeRepo = customTypeRepo
	a.structService = service.NewStructService(structRepo, customTypeRepo, typedefRepo)
	a.parseService = service.NewParseService()
	a.customTypeSvc = service.NewCustomTypeService(customTypeRepo)
	a.typedefService = service.NewTypedefService(typedefRepo)
	a.recordService = service.NewRecordService(recordRepo)
}

// shutdown 应用关闭时调用
func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		a.db.Close()
	}
}

// ========== 结构体管理接口 ==========

// ParseDeclarations 解析所有声明（结构体、联合体、typedef）
func (a *App) ParseDeclarations(code string, alignment string) (*service.ParseDeclarationsResult, error) {
	alignInt := parseAlignment(alignment)
	return a.structService.ParseDeclarations(code, alignInt)
}

// SaveStructDef 保存结构体定义
func (a *App) SaveStructDef(structDef model.StructDef) error {
	return a.structService.Save(&structDef)
}

// GetStructDefList 获取结构体列表
func (a *App) GetStructDefList() ([]model.StructDef, error) {
	return a.structService.List()
}

// DeleteStructDef 删除结构体
func (a *App) DeleteStructDef(id string) error {
	return a.structService.Delete(id)
}

// ========== 码流解析接口 ==========

// ParseHexStream 解析16进制码流（支持传入结构体定义或ID，带超时控制）
func (a *App) ParseHexStream(
	hexInput string,
	structDefsJson string,
	targetStructId string,
	byteOrder string,
	alignment string,
	streamOffset int,
) (model.ParseResult, error) {
	// 创建带超时的 context（默认30秒超时）
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 解析结构体定义数组
	var parsedStructs []model.StructDef
	if err := json.Unmarshal([]byte(structDefsJson), &parsedStructs); err != nil {
		return model.ParseResult{}, fmt.Errorf("invalid struct definitions JSON: %w", err)
	}

	// 找到目标结构体
	var structDef *model.StructDef
	for i := range parsedStructs {
		if parsedStructs[i].ID == targetStructId {
			structDef = &parsedStructs[i]
			break
		}
	}
	if structDef == nil {
		return model.ParseResult{}, fmt.Errorf("target struct not found: %s", targetStructId)
	}

	// 获取自定义类型和数据库中的结构体定义
	customTypes, _ := a.customTypeSvc.List()
	dbStructDefs, _ := a.structService.List()

	// 合并：数据库结构体 + 前端解析的结构体
	allStructDefs := make([]model.StructDef, 0, len(dbStructDefs)+len(parsedStructs))
	allStructDefs = append(allStructDefs, dbStructDefs...)
	allStructDefs = append(allStructDefs, parsedStructs...)

	// 解析对齐参数
	alignInt := parseAlignment(alignment)

	// 解析码流（带超时）
	result, err := a.parseService.Parse(
		ctx,
		hexInput,
		*structDef,
		customTypes,
		allStructDefs,
		byteOrder,
		alignInt,
		streamOffset,
	)
	if err != nil {
		return model.ParseResult{}, err
	}

	return result, nil
}

// ValidateHexInput 验证并清理16进制输入
func (a *App) ValidateHexInput(input string) (string, error) {
	return a.parseService.ValidateAndClean(input)
}

// OpenFileDialog 打开文件选择对话框
func (a *App) OpenFileDialog() (string, error) {
	result, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择二进制文件",
		Filters: []runtime.FileFilter{
			{DisplayName: "二进制文件 (*.bin, *.dat, *.raw)", Pattern: "*.bin;*.dat;*.raw"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", err
	}
	if result == "" {
		return "", nil // 用户取消
	}

	// 读取文件并转为 16 进制字符串
	data, err := os.ReadFile(result)
	if err != nil {
		return "", err
	}

	hexStr := fmt.Sprintf("%x", data)
	return hexStr, nil
}

// ========== 自定义类型接口 ==========

// AddCustomType 添加自定义类型
func (a *App) AddCustomType(name string, byteSize int, category string, signed bool) error {
	_, err := a.customTypeSvc.Add(name, byteSize, category, signed)
	if err != nil {
		return err
	}
	// 刷新 StructService 中的自定义类型缓存
	return a.structService.RefreshCustomTypes(a.customTypeRepo)
}

// GetCustomTypes 获取自定义类型列表
func (a *App) GetCustomTypes() ([]model.CustomType, error) {
	return a.customTypeSvc.List()
}

// UpdateCustomType 更新自定义类型
func (a *App) UpdateCustomType(id string, name string, byteSize int, category string, signed bool) error {
	err := a.customTypeSvc.Update(id, name, byteSize, category, signed)
	if err != nil {
		return err
	}
	// 刷新 StructService 中的自定义类型缓存
	return a.structService.RefreshCustomTypes(a.customTypeRepo)
}

// DeleteCustomType 删除自定义类型
func (a *App) DeleteCustomType(id string) error {
	err := a.customTypeSvc.Delete(id)
	if err != nil {
		return err
	}
	// 刷新 StructService 中的自定义类型缓存
	return a.structService.RefreshCustomTypes(a.customTypeRepo)
}

// ImportCustomTypes 导入自定义类型（批量）
func (a *App) ImportCustomTypes(jsonData string) error {
	var types []model.CustomType
	if err := json.Unmarshal([]byte(jsonData), &types); err != nil {
		return err
	}
	return a.customTypeSvc.Import(types)
}

// ExportCustomTypes 导出自定义类型
func (a *App) ExportCustomTypes() (string, error) {
	types, err := a.customTypeSvc.Export()
	if err != nil {
		return "", err
	}

	data, err := json.MarshalIndent(types, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ========== typedef 接口 ==========

// SaveTypedef 保存 typedef 定义
func (a *App) SaveTypedef(typedef model.Typedef) error {
	return a.typedefService.Save(&typedef)
}

// GetTypedefs 获取所有 typedef
func (a *App) GetTypedefs() ([]model.Typedef, error) {
	return a.typedefService.List()
}

// DeleteTypedef 删除 typedef
func (a *App) DeleteTypedef(id string) error {
	return a.typedefService.Delete(id)
}

// ========== 解析记录接口 ==========

// SaveParseRecord 保存解析记录
func (a *App) SaveParseRecord(
	result model.ParseResult,
	structId string,
	structName string,
	hexInput string,
	streamOffset int,
	byteOrder string,
	alignment string,
) error {
	alignInt := parseAlignment(alignment)
	return a.recordService.Save(result, structId, structName, hexInput, streamOffset, byteOrder, alignInt)
}

// GetParseRecords 获取解析记录列表
func (a *App) GetParseRecords(limit int, offset int) ([]model.ParseRecord, error) {
	return a.recordService.List(limit, offset)
}

// DeleteParseRecord 删除解析记录
func (a *App) DeleteParseRecord(id string) error {
	return a.recordService.Delete(id)
}

// ========== 数据导入导出 ==========

// ExportStructDefs 导出所有结构体定义为 JSON
func (a *App) ExportStructDefs() (string, error) {
	structs, err := a.structService.List()
	if err != nil {
		return "", err
	}

	data, err := json.MarshalIndent(structs, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ImportStructDefs 从 JSON 导入结构体定义
func (a *App) ImportStructDefs(jsonData string) error {
	var structs []model.StructDef
	if err := json.Unmarshal([]byte(jsonData), &structs); err != nil {
		return err
	}

	for _, s := range structs {
		if err := a.structService.Save(&s); err != nil {
			return err
		}
	}

	return nil
}

// ExportParseRecords 导出解析记录
func (a *App) ExportParseRecords(limit int) (string, error) {
	records, err := a.recordService.List(limit, 0)
	if err != nil {
		return "", err
	}

	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ========== 结果导出 ==========

// ExportResultJSON 导出为 JSON
func (a *App) ExportResultJSON(result model.ParseResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// SaveFileDialog 保存文件对话框
func (a *App) SaveFileDialog(defaultName string) (string, error) {
	result, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存解析结果",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON 文件 (*.json)", Pattern: "*.json"},
		},
	})
	return result, err
}

// SaveExportedResult 保存导出的结果到文件
func (a *App) SaveExportedResult(content string, filePath string) error {
	return os.WriteFile(filePath, []byte(content), 0644)
}

// ========== 剪贴板 ==========

// CopyToClipboard 复制文本到剪贴板
func (a *App) CopyToClipboard(text string) error {
	return runtime.ClipboardSetText(a.ctx, text)
}

// GetFromClipboard 从剪贴板获取文本
func (a *App) GetFromClipboard() (string, error) {
	return runtime.ClipboardGetText(a.ctx)
}

// ========== 辅助函数 ==========

func parseAlignment(alignment string) int {
	switch alignment {
	case "1":
		return 1
	case "2":
		return 2
	case "4":
		return 4
	case "8":
		return 8
	default: // "auto"
		return 0
	}
}