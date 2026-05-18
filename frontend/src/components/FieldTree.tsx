import { useState, useMemo } from 'react'
import type { FieldResult } from '@/services/wails'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { ScrollArea, ScrollBar } from '@/components/ui/scroll-area'
import { ChevronRight, ChevronDown, Copy, CheckCircle2, Braces, CircleDot, Hash, Pointer, Binary, AlertTriangle } from 'lucide-react'
import { clipboardApi } from '@/services/wails'
import { cn } from '@/lib/utils'

interface FieldTreeProps {
  fields: FieldResult[]
  maxFields?: number
  maxDepth?: number
}

// 统计字段总数（包括嵌套字段）
function countTotalFields(fields: FieldResult[], maxDepth: number = 20, currentDepth: number = 0): number {
  if (currentDepth >= maxDepth) return 0
  let count = fields.length
  for (const field of fields) {
    if (field.children && field.children.length > 0) {
      count += countTotalFields(field.children, maxDepth, currentDepth + 1)
    }
  }
  return count
}

interface FieldItemProps {
  field: FieldResult
  depth: number
  parentType?: 'struct' | 'union'
  maxDepth?: number
}

function FieldItem({ field, depth, parentType, maxDepth = 20 }: FieldItemProps) {
  // 判断是否是大数组（支持三种类型：基本类型数组、自定义类型数组、结构体数组）
  // 数组类型判断：优先检查 children（自定义类型数组、结构体数组），再检查 value（基本类型数组）
  const isChildArray = (field.children || []).length > 0 &&
    field.children[0]?.name?.startsWith('[')
  const isArrayValue = !isChildArray && Array.isArray(field.value)
  const arrayLength = isChildArray ? field.children.length :
    (isArrayValue ? field.value.length : 0)
  const isLargeArray = arrayLength > 10 // 大于10个元素认为是大数组

  // 大数组默认折叠，非大数组根据深度决定
  const [expanded, setExpanded] = useState(isLargeArray ? false : depth < 2)
  const [copySuccess, setCopySuccess] = useState(false)
  const [arrayExpanded, setArrayExpanded] = useState(false) // 数组展开状态

  // 大数组不展开子字段，避免渲染过多内容
  const hasChildren = !isLargeArray && (field.children || []).length > 0 && depth < maxDepth
  const indent = Math.min(depth * 20, 400) // 限制最大缩进

  const handleCopy = async (e: React.MouseEvent) => {
    e.stopPropagation()
    try {
      await clipboardApi.copy(String(field.value))
      setCopySuccess(true)
      setTimeout(() => setCopySuccess(false), 2000)
    } catch (err) {
      console.error('Copy failed:', err)
    }
  }

  // 格式化值显示
  const formatValue = (value: any, type: string, showFullArray: boolean = false, rawHex?: string): string => {
    if (value === null || value === undefined) return '-'
    if (Array.isArray(value)) {
      // 大数组默认只显示摘要
      if (!showFullArray && value.length > 10) {
        return `[${value.length} items]`
      }
      // 显示完整数组（限制长度）
      const maxDisplayItems = 50
      if (value.length > maxDisplayItems) {
        const displayed = value.slice(0, maxDisplayItems).map(v => formatValue(v, type, false)).join(', ')
        return `[${displayed}, ... (${value.length - maxDisplayItems} more items)]`
      }
      return `[${value.map(v => formatValue(v, type, false)).join(', ')}]`
    }
    if (typeof value === 'number') {
      // 对于整数类型，同时显示十进制和十六进制
      if (type.includes('int') || type.includes('char') || type.includes('short') || type.includes('long') ||
          type.includes('INT') || type.includes('UINT') || type.includes('WORD') || type.includes('DWORD') ||
          type.includes('BYTE') || type.includes('QWORD')) {
        // 使用 rawHex 来显示16进制值（更准确）
        if (rawHex) {
          return `${value} (0x${rawHex.toUpperCase()})`
        }
        const byteSize = type.includes('64') || type.includes('QWORD') ? 8 :
          type.includes('long') && !type.includes('long long') ? 4 :
          type.includes('32') || type.includes('DWORD') || (type.includes('int') && !type.includes('8') && !type.includes('16') && !type.includes('64')) ? 4 :
          type.includes('16') || type.includes('short') || type.includes('WORD') ? 2 : 1
        const hex = value.toString(16).toUpperCase().padStart(byteSize * 2, '0')
        return `${value} (0x${hex})`
      }
      return String(value)
    }
    if (typeof value === 'string' && value.startsWith('0x')) {
      return value
    }
    return String(value)
  }

  // 获取类型图标
  const getTypeIcon = () => {
    if (field.isPointer) return <Pointer className="h-3 w-3" />
    if (field.bitWidth > 0) return <Binary className="h-3 w-3" />
    if (hasChildren || isLargeArray) {
      return parentType === 'union' ? <CircleDot className="h-3 w-3" /> : <Braces className="h-3 w-3" />
    }
    return <Hash className="h-3 w-3" />
  }

  // 获取类型颜色
  const getTypeColor = () => {
    if (field.warning) return 'text-red-500'
    if (field.isPointer) return 'text-purple-500'
    if (field.bitWidth > 0) return 'text-orange-500'
    if (hasChildren || isLargeArray) return 'text-blue-500'
    return 'text-green-500'
  }

  // 判断是否是 union 成员
  const isUnionMember = parentType === 'union'

  return (
    <div className="select-none">
      <div
        className={cn(
          'flex items-center gap-2 py-2 px-2 hover:bg-muted/50 rounded cursor-pointer group transition-colors',
          field.warning && 'bg-red-50 dark:bg-red-950/20',
          isUnionMember && 'border-l-2 border-amber-400 ml-2'
        )}
        style={{ paddingLeft: indent + 8 }}
        onClick={() => {
          // 大数组切换数组展开状态，普通字段切换子字段展开状态
          if (isLargeArray) {
            setArrayExpanded(!arrayExpanded)
          } else if (hasChildren) {
            setExpanded(!expanded)
          }
        }}
      >
        {/* 展开/收起按钮 */}
        {(hasChildren || isLargeArray) ? (
          <button className="p-0.5 hover:bg-muted rounded transition-transform">
            {(hasChildren && expanded) || (isLargeArray && arrayExpanded) ? (
              <ChevronDown className="h-4 w-4 text-muted-foreground" />
            ) : (
              <ChevronRight className="h-4 w-4 text-muted-foreground" />
            )}
          </button>
        ) : (
          <div className="w-5" />
        )}

        {/* 类型图标 */}
        <span className={getTypeColor()}>
          {getTypeIcon()}
        </span>

        {/* 字段名 */}
        <span className="font-semibold text-sm min-w-[80px]">{field.name || '<anonymous>'}</span>

        {/* 类型标签 */}
        <Badge variant="outline" className="text-xs font-mono">
          {field.type}
          {field.isPointer && '*'}
          {field.bitWidth > 0 && <span className="text-orange-500">:{field.bitWidth}</span>}
        </Badge>

        {/* 偏移和大小 */}
        <div className="flex items-center gap-1 text-xs text-muted-foreground min-w-[100px]">
          <span className="font-mono bg-muted px-1 rounded">
            +{field.offset}
          </span>
          <span className="opacity-60">
            ({field.byteSize}B)
          </span>
        </div>

        {/* 值 */}
        <div className="flex-1 flex items-center gap-1">
          <span className={cn(
            "text-sm font-mono truncate",
            field.warning ? "text-red-600" : "text-foreground"
          )}>
            {/* 大数组只显示摘要，不显示完整值 */}
            {isLargeArray
              ? `[${arrayLength} items]`
              : formatValue(field.value, field.type, false, field.rawHex)}
          </span>

          {/* 大数组展开/折叠按钮 */}
          {isLargeArray && (
            <Button
              variant="ghost"
              size="sm"
              className="h-5 px-2 text-xs"
              onClick={(e) => {
                e.stopPropagation()
                setArrayExpanded(!arrayExpanded)
              }}
            >
              {arrayExpanded ? '折叠' : '展开'}
            </Button>
          )}
        </div>

        {/* 来源（匿名字段提升） */}
        {field.promotedFrom && (
          <Badge variant="outline" className="text-xs text-blue-500 border-blue-300">
            from {field.promotedFrom}
          </Badge>
        )}

        {/* 复制按钮 */}
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 opacity-0 group-hover:opacity-100 transition-opacity"
          onClick={handleCopy}
        >
          {copySuccess ? (
            <CheckCircle2 className="h-3 w-3 text-green-500" />
          ) : (
            <Copy className="h-3 w-3" />
          )}
        </Button>
      </div>

      {/* 大数组详细展示 */}
      {isLargeArray && arrayExpanded && (
        <div
          className="bg-muted/30 rounded text-xs font-mono max-h-[400px] overflow-y-auto"
          style={{ marginLeft: indent + 24 }}
        >
          <div className="py-1">
            {/* 基本类型数组 */}
            {isArrayValue && field.value.map((item: any, i: number) => {
              const formattedValue = formatValue(item, field.type, false)
              const isTruncated = formattedValue.length > 50
              return (
                <div
                  key={i}
                  className="flex items-baseline gap-1 px-2 py-0.5 hover:bg-muted/50"
                  title={isTruncated ? formattedValue : undefined}
                >
                  <span className="text-muted-foreground shrink-0 w-12">[{i}]:</span>
                  <span className="text-foreground truncate">
                    {formattedValue}
                  </span>
                </div>
              )
            })}
            {/* 自定义类型数组、结构体数组 */}
            {isChildArray && (field.children || []).map((child: FieldResult, i: number) => {
              const displayValue = child.children && child.children.length > 0
                ? `{${child.children.length} fields}`
                : formatValue(child.value, child.type, false, child.rawHex)
              const isTruncated = displayValue.length > 50
              return (
                <div
                  key={i}
                  className="flex items-baseline gap-1 px-2 py-0.5 hover:bg-muted/50"
                  title={isTruncated ? displayValue : undefined}
                >
                  <span className="text-muted-foreground shrink-0 w-12">{child.name}:</span>
                  <span className="text-foreground truncate">
                    {displayValue}
                  </span>
                </div>
              )
            })}
          </div>
        </div>
      )}

      {/* 子字段 */}
      {hasChildren && expanded && (
        <div className={cn(
          "border-l ml-4 pl-1",
          field.type.toLowerCase().includes('union') ? "border-amber-300" : "border-border"
        )}>
          {(field.children || []).map((child, i) => (
            <FieldItem 
              key={`${child.name}-${i}`} 
              field={child} 
              depth={depth + 1}
              parentType={field.type.toLowerCase().includes('union') ? 'union' : 'struct'}
              maxDepth={maxDepth}
            />
          ))}
        </div>
      )}

      {/* 深度超限提示 */}
      {(field.children || []).length > 0 && depth >= maxDepth && (
        <div 
          className="text-xs text-amber-600 px-2 py-1 bg-amber-50 dark:bg-amber-950/20 rounded ml-6"
          style={{ marginLeft: indent + 24 }}
        >
          ⚠ 已达到最大渲染深度 ({maxDepth})，停止递归渲染
        </div>
      )}

      {/* 警告信息 */}
      {field.warning && (
        <div 
          className="text-xs text-red-500 px-2 py-1 bg-red-50 dark:bg-red-950/20 rounded ml-6"
          style={{ marginLeft: indent + 24 }}
        >
          ⚠ {field.warning}
        </div>
      )}
    </div>
  )
}

export function FieldTree({ fields, maxFields = 2000, maxDepth = 20 }: FieldTreeProps) {
  // 统计总字段数量（使用 useMemo 优化）
  const totalFieldCount = useMemo(() => {
    return countTotalFields(fields, maxDepth)
  }, [fields, maxDepth])

  // 检查是否超过字段数量限制
  const isOverLimit = totalFieldCount > maxFields

  if (!fields || fields.length === 0) {
    return (
      <div className="text-center py-8 text-muted-foreground">
        无解析结果
      </div>
    )
  }

  return (
    <ScrollArea className="h-full w-full rounded-md border">
      <div className="p-2 min-w-max">
        {/* 字段数量警告 */}
        {isOverLimit && (
          <div className="mb-2 p-2 bg-amber-50 dark:bg-amber-950/20 border border-amber-200 rounded text-xs text-amber-700">
            <AlertTriangle className="inline h-3 w-3 mr-1" />
            字段总数 ({totalFieldCount}) 超过限制 ({maxFields})，为避免渲染卡顿，已限制渲染深度
          </div>
        )}

        {/* 图例 */}
        <div className="flex items-center gap-4 px-2 py-1 mb-2 text-xs text-muted-foreground border-b pb-2">
          <span className="flex items-center gap-1">
            <Hash className="h-3 w-3 text-green-500" /> 基本类型
          </span>
          <span className="flex items-center gap-1">
            <Braces className="h-3 w-3 text-blue-500" /> 结构体
          </span>
          <span className="flex items-center gap-1">
            <CircleDot className="h-3 w-3 text-blue-500" /> 联合体
          </span>
          <span className="flex items-center gap-1">
            <Pointer className="h-3 w-3 text-purple-500" /> 指针
          </span>
          <span className="flex items-center gap-1">
            <Binary className="h-3 w-3 text-orange-500" /> 位域
          </span>
          <span className="flex items-center gap-1 border-l-2 border-amber-400 pl-2 ml-2">
            Union 成员
          </span>
        </div>
        
        {/* 字段列表 */}
        {fields.map((field, i) => (
          <FieldItem 
            key={`${field.name}-${i}`} 
            field={field} 
            depth={0}
            maxDepth={isOverLimit ? Math.min(maxDepth, 10) : maxDepth}
          />
        ))}
      </div>
      <ScrollBar orientation="horizontal" />
    </ScrollArea>
  )
}