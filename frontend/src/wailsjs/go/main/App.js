// Wails 绑定的模拟实现
// 在开发模式下使用，实际运行时由 Wails 生成

// @ts-ignore
export function ParseDeclarations(code) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function SaveStructDef(structDef) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function GetStructDefList() {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function DeleteStructDef(id) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ParseHexStream(hexInput, structId, byteOrder, alignment, streamOffset) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ValidateHexInput(input) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function OpenFileDialog() {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function AddCustomType(name, byteSize, category, signed) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function GetCustomTypes() {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function UpdateCustomType(id, name, byteSize, category, signed) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function DeleteCustomType(id) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ImportCustomTypes(jsonData) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ExportCustomTypes() {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function SaveTypedef(typedef) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function GetTypedefs() {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function DeleteTypedef(id) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function SaveParseRecord(result, structId, structName, hexInput, streamOffset, byteOrder, alignment) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function GetParseRecords(limit, offset) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function DeleteParseRecord(id) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ExportStructDefs() {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ImportStructDefs(jsonData) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ExportParseRecords(limit) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function ExportResultJSON(result) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function SaveFileDialog(defaultName) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function SaveExportedResult(content, filePath) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function CopyToClipboard(text) {
  return Promise.reject(new Error('Wails bindings not available'))
}

// @ts-ignore
export function GetFromClipboard() {
  return Promise.reject(new Error('Wails bindings not available'))
}
