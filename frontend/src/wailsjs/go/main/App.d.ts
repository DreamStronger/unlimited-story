// Wails 生成的类型声明文件
// 此文件在运行 wails generate bindings 后会被自动生成

export function ParseDeclarations(code: string): Promise<any>
export function SaveStructDef(structDef: any): Promise<void>
export function GetStructDefList(): Promise<any[]>
export function DeleteStructDef(id: string): Promise<void>
export function ParseHexStream(hexInput: string, structId: string, byteOrder: string, alignment: string, streamOffset: number): Promise<any>
export function ValidateHexInput(input: string): Promise<string>
export function OpenFileDialog(): Promise<string>
export function AddCustomType(name: string, byteSize: number, category: string, signed: boolean): Promise<void>
export function GetCustomTypes(): Promise<any[]>
export function UpdateCustomType(id: string, name: string, byteSize: number, category: string, signed: boolean): Promise<void>
export function DeleteCustomType(id: string): Promise<void>
export function ImportCustomTypes(jsonData: string): Promise<void>
export function ExportCustomTypes(): Promise<string>
export function SaveTypedef(typedef: any): Promise<void>
export function GetTypedefs(): Promise<any[]>
export function DeleteTypedef(id: string): Promise<void>
export function SaveParseRecord(result: any, structId: string, structName: string, hexInput: string, streamOffset: number, byteOrder: string, alignment: string): Promise<void>
export function GetParseRecords(limit: number, offset: number): Promise<any[]>
export function DeleteParseRecord(id: string): Promise<void>
export function ExportStructDefs(): Promise<string>
export function ImportStructDefs(jsonData: string): Promise<void>
export function ExportParseRecords(limit: number): Promise<string>
export function ExportResultJSON(result: any): Promise<string>
export function SaveFileDialog(defaultName: string): Promise<string>
export function SaveExportedResult(content: string, filePath: string): Promise<void>
export function CopyToClipboard(text: string): Promise<void>
export function GetFromClipboard(): Promise<string>
