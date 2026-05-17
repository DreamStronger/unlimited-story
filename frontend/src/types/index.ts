// 结构体定义
export interface StructDef {
  id: string
  name: string
  kind: string // 'struct' | 'union' | 'anonymous_struct' | 'anonymous_union'
  fields: FieldDef[]
  size: number
  alignment: number
  source: string
  isForwardDeclaration: boolean
  createdAt: string
  updatedAt: string
}

// 字段定义
export interface FieldDef {
  name: string
  type: FieldType
  offset: number
  bitOffset: number
  bitWidth: number
  arraySize: number
  isPointer: boolean
  nestedRef: string
  isAnonymous: boolean
  promotedFrom: string
}

// 字段类型
export interface FieldType {
  category: string // 'primitive' | 'custom' | 'struct' | 'union'
  name: string
  byteSize: number
  isForward: boolean
}

// 自定义类型
export interface CustomType {
  id: string
  name: string
  byteSize: number
  category: string // 'integer' | 'float' | 'binary'
  signed: boolean
  createdAt: string
}

// typedef 定义
export interface Typedef {
  id: string
  name: string
  targetName: string
  createdAt: string
}

// 解析记录
export interface ParseRecord {
  id: string
  structId: string
  structName: string
  hexInput: string
  streamOffset: number
  byteOrder: string // 'big' | 'little'
  alignment: number
  result: string
  createdAt: string
}

// 解析结果
export interface ParseResult {
  structName: string
  totalBytes: number
  warnings: string[]
  fields: FieldResult[]
}

// 字段解析结果
export interface FieldResult {
  name: string
  type: string
  offset: number
  byteSize: number
  rawHex: string
  value: any
  bitOffset: number
  bitWidth: number
  isPointer: boolean
  children: FieldResult[]
  warning: string
  promotedFrom: string
}

// 解析声明结果
export interface ParseDeclarationsResult {
  Structs: StructDef[]
  Typedefs: Typedef[]
}
