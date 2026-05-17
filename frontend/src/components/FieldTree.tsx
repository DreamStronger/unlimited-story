import { useState } from 'react'
import type { FieldResult } from '@/services/wails'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { ChevronRight, ChevronDown, Copy, CheckCircle2 } from 'lucide-react'
import { clipboardApi } from '@/services/wails'
import { cn } from '@/lib/utils'

interface FieldTreeProps {
  fields: FieldResult[]
}

interface FieldItemProps {
  field: FieldResult
  depth: number
}

function FieldItem({ field, depth }: FieldItemProps) {
  const [expanded, setExpanded] = useState(depth < 2)
  const [copySuccess, setCopySuccess] = useState(false)

  const hasChildren = field.children && field.children.length > 0
  const indent = depth * 24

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

  const formatValue = (value: any): string => {
    if (value === null || value === undefined) return 'null'
    if (typeof value === 'object') return JSON.stringify(value)
    return String(value)
  }

  const getBadgeVariant = () => {
    if (field.isPointer) return 'secondary'
    if (field.bitWidth > 0) return 'outline'
    return 'default'
  }

  return (
    <div className="select-none">
      <div
        className={cn(
          'flex items-center gap-2 py-1.5 px-2 hover:bg-muted/50 rounded cursor-pointer group',
          field.warning && 'text-destructive'
        )}
        style={{ paddingLeft: indent + 8 }}
        onClick={() => hasChildren && setExpanded(!expanded)}
      >
        {/* 展开/收起按钮 */}
        {hasChildren ? (
          <button className="p-0.5 hover:bg-muted rounded">
            {expanded ? (
              <ChevronDown className="h-3 w-3" />
            ) : (
              <ChevronRight className="h-3 w-3" />
            )}
          </button>
        ) : (
          <div className="w-4" />
        )}

        {/* 字段名 */}
        <span className="font-medium text-sm">{field.name}</span>

        {/* 类型标签 */}
        <Badge variant={getBadgeVariant()} className="text-xs">
          {field.type}
          {field.isPointer && '*'}
          {field.bitWidth > 0 && `:${field.bitWidth}`}
        </Badge>

        {/* 偏移信息 */}
        <span className="text-xs text-muted-foreground">
          @0x{field.offset.toString(16).toUpperCase()}
          {field.byteSize > 0 && ` (${field.byteSize}B)`}
        </span>

        {/* 值 */}
        <span className="flex-1 text-sm font-mono truncate">
          {formatValue(field.value)}
        </span>

        {/* 原始十六进制 */}
        {field.rawHex && (
          <Badge variant="outline" className="font-mono text-xs">
            {field.rawHex}
          </Badge>
        )}

        {/* 警告 */}
        {field.warning && (
          <Badge variant="destructive" className="text-xs">
            {field.warning}
          </Badge>
        )}

        {/* 来源（匿名字段提升） */}
        {field.promotedFrom && (
          <Badge variant="secondary" className="text-xs">
            from {field.promotedFrom}
          </Badge>
        )}

        {/* 复制按钮 */}
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 opacity-0 group-hover:opacity-100"
          onClick={handleCopy}
        >
          {copySuccess ? (
            <CheckCircle2 className="h-3 w-3 text-green-500" />
          ) : (
            <Copy className="h-3 w-3" />
          )}
        </Button>
      </div>

      {/* 子字段 */}
      {hasChildren && expanded && (
        <div>
          {field.children!.map((child, i) => (
            <FieldItem key={`${child.name}-${i}`} field={child} depth={depth + 1} />
          ))}
        </div>
      )}
    </div>
  )
}

export function FieldTree({ fields }: FieldTreeProps) {
  if (!fields || fields.length === 0) {
    return (
      <div className="text-center py-8 text-muted-foreground">
        无解析结果
      </div>
    )
  }

  return (
    <ScrollArea className="h-[500px] w-full rounded-md border">
      <div className="p-2">
        {fields.map((field, i) => (
          <FieldItem key={`${field.name}-${i}`} field={field} depth={0} />
        ))}
      </div>
    </ScrollArea>
  )
}
