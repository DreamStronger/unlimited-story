import {
  ParseDeclarations,
  SaveStructDef,
  GetStructDefList,
  DeleteStructDef,
  ParseHexStream,
  ValidateHexInput,
  OpenFileDialog,
  AddCustomType,
  GetCustomTypes,
  UpdateCustomType,
  DeleteCustomType,
  ImportCustomTypes,
  ExportCustomTypes,
  SaveTypedef,
  GetTypedefs,
  DeleteTypedef,
  SaveParseRecord,
  GetParseRecords,
  DeleteParseRecord,
  ExportStructDefs,
  ImportStructDefs,
  ExportParseRecords,
  ExportResultJSON,
  SaveFileDialog,
  SaveExportedResult,
  CopyToClipboard,
  GetFromClipboard,
} from '../../wailsjs/go/main/App'

import { model, service } from '../../wailsjs/go/models'

// 重新导出类型，方便使用
export type StructDef = model.StructDef
export type CustomType = model.CustomType
export type Typedef = model.Typedef
export type ParseRecord = model.ParseRecord
export type ParseResult = model.ParseResult
export type FieldResult = model.FieldResult
export type FieldDef = model.FieldDef
export type FieldType = model.FieldType
export type ParseDeclarationsResult = service.ParseDeclarationsResult

// ========== 结构体管理 API ==========

export const structApi = {
  parseDeclarations: async (code: string, alignment: string): Promise<ParseDeclarationsResult> => {
    return await ParseDeclarations(code, alignment)
  },

  save: async (structDef: model.StructDef): Promise<void> => {
    return await SaveStructDef(structDef)
  },

  list: async (): Promise<model.StructDef[]> => {
    return await GetStructDefList()
  },

  delete: async (id: string): Promise<void> => {
    return await DeleteStructDef(id)
  },
}

// ========== 码流解析 API ==========

export const parseApi = {
  parse: async (
    hexInput: string,
    structDefsJson: string,
    targetStructId: string,
    byteOrder: string,
    alignment: string,
    streamOffset: number,
  ): Promise<model.ParseResult> => {
    return await ParseHexStream(hexInput, structDefsJson, targetStructId, byteOrder, alignment, streamOffset)
  },

  validateHex: async (input: string): Promise<string> => {
    return await ValidateHexInput(input)
  },

  loadFile: async (): Promise<string> => {
    return await OpenFileDialog()
  },
}

// ========== 自定义类型 API ==========

export const customTypeApi = {
  add: async (name: string, byteSize: number, category: string, signed: boolean): Promise<void> => {
    return await AddCustomType(name, byteSize, category, signed)
  },

  list: async (): Promise<model.CustomType[]> => {
    return await GetCustomTypes()
  },

  update: async (id: string, name: string, byteSize: number, category: string, signed: boolean): Promise<void> => {
    return await UpdateCustomType(id, name, byteSize, category, signed)
  },

  delete: async (id: string): Promise<void> => {
    return await DeleteCustomType(id)
  },

  import: async (jsonData: string): Promise<void> => {
    return await ImportCustomTypes(jsonData)
  },

  export: async (): Promise<string> => {
    return await ExportCustomTypes()
  },
}

// ========== typedef API ==========

export const typedefApi = {
  save: async (typedef: model.Typedef): Promise<void> => {
    return await SaveTypedef(typedef)
  },

  list: async (): Promise<model.Typedef[]> => {
    return await GetTypedefs()
  },

  delete: async (id: string): Promise<void> => {
    return await DeleteTypedef(id)
  },
}

// ========== 解析记录 API ==========

export const recordApi = {
  save: async (
    result: model.ParseResult,
    structId: string,
    structName: string,
    hexInput: string,
    streamOffset: number,
    byteOrder: string,
    alignment: string,
  ): Promise<void> => {
    return await SaveParseRecord(result, structId, structName, hexInput, streamOffset, byteOrder, alignment)
  },

  list: async (limit: number, offset: number): Promise<model.ParseRecord[]> => {
    return await GetParseRecords(limit, offset)
  },

  delete: async (id: string): Promise<void> => {
    return await DeleteParseRecord(id)
  },
}

// ========== 数据导入导出 API ==========

export const dataApi = {
  exportStructDefs: async (): Promise<string> => {
    return await ExportStructDefs()
  },

  importStructDefs: async (jsonData: string): Promise<void> => {
    return await ImportStructDefs(jsonData)
  },

  exportParseRecords: async (limit: number): Promise<string> => {
    return await ExportParseRecords(limit)
  },
}

// ========== 结果导出 API ==========

export const exportApi = {
  exportResultJSON: async (result: model.ParseResult): Promise<string> => {
    return await ExportResultJSON(result)
  },

  saveFileDialog: async (defaultName: string): Promise<string> => {
    return await SaveFileDialog(defaultName)
  },

  saveExportedResult: async (content: string, filePath: string): Promise<void> => {
    return await SaveExportedResult(content, filePath)
  },
}

// ========== 剪贴板 API ==========

export const clipboardApi = {
  copy: async (text: string): Promise<void> => {
    return await CopyToClipboard(text)
  },

  paste: async (): Promise<string> => {
    return await GetFromClipboard()
  },
}
