import { create } from 'zustand'
import type { StructDef, ParseResult, CustomType } from '../services/wails'
import { structApi, parseApi, customTypeApi } from '../services/wails'

interface AppState {
  // 结构体相关
  structDefs: StructDef[]
  currentStructCode: string
  selectedStructId: string | null
  parsedStructs: StructDef[] // 解析出的结构体列表

  // 解析相关
  hexInput: string
  streamOffset: number
  byteOrder: 'big' | 'little'
  alignment: 'auto' | '1' | '2' | '4' | '8'
  parseResult: ParseResult | null

  // 自定义类型
  customTypes: CustomType[]

  // UI 状态
  isLoading: boolean
  error: string | null

  // Actions
  loadStructDefs: () => Promise<void>
  parseStructCode: (code: string) => Promise<void>
  selectStruct: (id: string) => void
  saveCurrentStruct: () => Promise<void>
  deleteStruct: (id: string) => Promise<void>

  setHexInput: (hex: string) => void
  setStreamOffset: (offset: number) => void
  setByteOrder: (order: 'big' | 'little') => void
  setAlignment: (align: 'auto' | '1' | '2' | '4' | '8') => void

  parseStream: () => Promise<void>

  loadCustomTypes: () => Promise<void>
  addCustomType: (name: string, byteSize: number, category: string, signed: boolean) => Promise<void>
  deleteCustomType: (id: string) => Promise<void>

  setError: (error: string | null) => void
  clearError: () => void
}

export const useAppStore = create<AppState>((set, get) => ({
  // 初始状态
  structDefs: [],
  currentStructCode: '',
  selectedStructId: null,
  parsedStructs: [],

  hexInput: '',
  streamOffset: 0,
  byteOrder: 'big',
  alignment: '1',
  parseResult: null,

  customTypes: [],

  isLoading: false,
  error: null,

  // Actions
  loadStructDefs: async () => {
    try {
      set({ isLoading: true, error: null })
      const structs = await structApi.list()
      set({ structDefs: structs, isLoading: false })
    } catch (error) {
      set({ error: (error as Error).message, isLoading: false })
    }
  },

  parseStructCode: async (code: string) => {
    const { alignment } = get()
    try {
      set({ isLoading: true, error: null, currentStructCode: code })
      const result = await structApi.parseDeclarations(code, alignment)
      const structs = result.Structs || []
      set({ 
        parsedStructs: structs,
        isLoading: false,
        // 如果只有一个结构体，自动选中
        selectedStructId: structs.length === 1 ? structs[0].id : null,
      })
    } catch (error) {
      console.error('Parse struct error:', error)
      // Wails 返回的错误可能不是标准 Error 对象
      const errorMsg = error instanceof Error ? error.message : String(error)
      set({ error: errorMsg, isLoading: false })
    }
  },

  selectStruct: (id: string) => {
    set({ selectedStructId: id })
  },

  saveCurrentStruct: async () => {
    const { parsedStructs, selectedStructId } = get()
    if (!selectedStructId) return

    const struct = (parsedStructs || []).find(s => s.id === selectedStructId)
    if (!struct) return

    try {
      set({ isLoading: true, error: null })
      await structApi.save(struct)
      // 重新加载列表
      const structs = await structApi.list()
      set({ structDefs: structs, isLoading: false })
    } catch (error) {
      set({ error: (error as Error).message, isLoading: false })
    }
  },

  deleteStruct: async (id: string) => {
    try {
      set({ isLoading: true, error: null })
      await structApi.delete(id)
      const structs = await structApi.list()
      set({ structDefs: structs, isLoading: false })
    } catch (error) {
      set({ error: (error as Error).message, isLoading: false })
    }
  },

  setHexInput: (hex: string) => {
    set({ hexInput: hex })
  },

  setStreamOffset: (offset: number) => {
    set({ streamOffset: Math.max(0, offset) })
  },

  setByteOrder: (order: 'big' | 'little') => {
    set({ byteOrder: order })
  },

  setAlignment: (align: 'auto' | '1' | '2' | '4' | '8') => {
    const { currentStructCode, alignment: oldAlign } = get()
    set({ alignment: align })
    // 如果对齐值改变且有结构体代码，重新解析
    if (align !== oldAlign && currentStructCode.trim()) {
      get().parseStructCode(currentStructCode)
    }
  },

  parseStream: async () => {
    const { hexInput, parsedStructs, selectedStructId, byteOrder, alignment, streamOffset } = get()
    
    if (!selectedStructId) {
      set({ error: '请先选择一个结构体' })
      return
    }

    if (!hexInput.trim()) {
      set({ error: '请输入16进制码流' })
      return
    }

    // 找到选中的结构体定义
    const selectedStruct = (parsedStructs || []).find(s => s.id === selectedStructId)
    if (!selectedStruct) {
      set({ error: '找不到选中的结构体' })
      return
    }

    try {
      set({ isLoading: true, error: null })
      
      // 验证并清理输入
      const cleanedHex = await parseApi.validateHex(hexInput)
      
      // 传入所有结构体定义和目标结构体ID
      const structDefsJson = JSON.stringify(parsedStructs || [])
      const result = await parseApi.parse(
        cleanedHex,
        structDefsJson,
        selectedStructId,
        byteOrder,
        alignment,
        streamOffset,
      )
      
      set({ parseResult: result, isLoading: false })
    } catch (error) {
      set({ error: (error as Error).message, isLoading: false })
    }
  },

  loadCustomTypes: async () => {
    try {
      set({ isLoading: true, error: null })
      const types = await customTypeApi.list()
      set({ customTypes: types, isLoading: false })
    } catch (error) {
      set({ error: (error as Error).message, isLoading: false })
    }
  },

  addCustomType: async (name: string, byteSize: number, category: string, signed: boolean) => {
    try {
      set({ isLoading: true, error: null })
      await customTypeApi.add(name, byteSize, category, signed)
      const types = await customTypeApi.list()
      set({ customTypes: types, isLoading: false })
    } catch (error) {
      set({ error: (error as Error).message, isLoading: false })
    }
  },

  deleteCustomType: async (id: string) => {
    try {
      set({ isLoading: true, error: null })
      await customTypeApi.delete(id)
      const types = await customTypeApi.list()
      set({ customTypes: types, isLoading: false })
    } catch (error) {
      set({ error: (error as Error).message, isLoading: false })
    }
  },

  setError: (error: string | null) => {
    set({ error })
  },

  clearError: () => {
    set({ error: null })
  },
}))