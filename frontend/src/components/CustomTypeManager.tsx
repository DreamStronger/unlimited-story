import { useState, useEffect, useMemo } from 'react'
import { useAppStore } from '@/store/appStore'
import type { CustomType } from '@/services/wails'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Plus, Trash2, Download, Upload, AlertCircle, Layers } from 'lucide-react'
import { customTypeApi } from '@/services/wails'
import { Pagination } from './Pagination'

export function CustomTypeManager() {
  const { customTypes, loadCustomTypes, addCustomType, deleteCustomType, error, setError } = useAppStore()
  const [addDialogOpen, setAddDialogOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [typeToDelete, setTypeToDelete] = useState<CustomType | null>(null)
  const [newType, setNewType] = useState({
    name: '',
    byteSize: 1,
    category: 'integer' as 'integer' | 'float' | 'binary',
    signed: true,
  })
  const [currentPage, setCurrentPage] = useState(0)
  const pageSize = 10

  useEffect(() => {
    loadCustomTypes()
  }, [loadCustomTypes])

  const paginatedTypes = useMemo(() => {
    return (customTypes || []).slice(
      currentPage * pageSize,
      (currentPage + 1) * pageSize
    )
  }, [customTypes, currentPage])

  const totalPages = Math.ceil((customTypes || []).length / pageSize)

  const handleAddType = async () => {
    if (!newType.name.trim()) {
      setError('类型名称不能为空')
      return
    }
    if (newType.byteSize < 1 || newType.byteSize > 128) {
      setError('字节大小必须在 1-128 之间')
      return
    }
    await addCustomType(newType.name, newType.byteSize, newType.category, newType.signed)
    setAddDialogOpen(false)
    setNewType({ name: '', byteSize: 1, category: 'integer', signed: true })
  }

  const handleDelete = async () => {
    if (!typeToDelete) return
    await deleteCustomType(typeToDelete.id)
    setDeleteDialogOpen(false)
    setTypeToDelete(null)
  }

  const handleExport = async () => {
    try {
      const json = await customTypeApi.export()
      const blob = new Blob([json], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = 'custom-types.json'
      a.click()
      URL.revokeObjectURL(url)
    } catch (err) {
      setError((err as Error).message)
    }
  }

  const handleImport = async () => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = '.json'
    input.onchange = async (e) => {
      const file = (e.target as HTMLInputElement).files?.[0]
      if (!file) return
      const reader = new FileReader()
      reader.onload = async (e) => {
        try {
          const json = e.target?.result as string
          await customTypeApi.import(json)
          await loadCustomTypes()
        } catch (err) {
          setError((err as Error).message)
        }
      }
      reader.readAsText(file)
    }
    input.click()
  }

  const getCategoryBadge = (category: string) => {
    switch (category) {
      case 'integer':
        return <Badge>整型</Badge>
      case 'float':
        return <Badge variant="secondary">浮点</Badge>
      case 'binary':
        return <Badge variant="outline">二进制</Badge>
      default:
        return <Badge>{category}</Badge>
    }
  }

  return (
    <div className="container mx-auto p-6 space-y-6">
      {/* 错误提示 */}
      {error && (
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      {/* 工具栏 */}
      <Card>
        <CardHeader>
          <CardTitle>自定义类型管理</CardTitle>
          <CardDescription>
            管理自定义字段类型及其字节大小，用于解析特殊的自定义数据类型
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex gap-4">
            <Button onClick={() => setAddDialogOpen(true)}>
              <Plus className="mr-2 h-4 w-4" />
              添加类型
            </Button>
            <Button variant="outline" onClick={handleImport}>
              <Upload className="mr-2 h-4 w-4" />
              导入
            </Button>
            <Button variant="outline" onClick={handleExport}>
              <Download className="mr-2 h-4 w-4" />
              导出
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 类型列表 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            已定义的类型
            <Badge variant="secondary">{(customTypes || []).length} 个</Badge>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <ScrollArea className="h-[500px]">
            <div className="space-y-2">
              {paginatedTypes.length === 0 ? (
                <div className="text-center py-12 text-muted-foreground">
                  <Layers className="h-12 w-12 mx-auto mb-4 opacity-50" />
                  <p>暂无自定义类型</p>
                  <p className="text-sm mt-2">点击"添加类型"创建新的自定义类型</p>
                </div>
              ) : (
                paginatedTypes.map((type) => (
                  <div
                    key={type.id}
                    className="flex items-center justify-between p-4 border rounded-lg hover:bg-muted/50"
                  >
                    <div className="flex items-center gap-4">
                      <div className="font-mono font-semibold">{type.name}</div>
                      {getCategoryBadge(type.category)}
                      {type.category === 'integer' && (
                        <Badge variant="outline">{type.signed ? '有符号' : '无符号'}</Badge>
                      )}
                      <div className="text-sm text-muted-foreground">
                        {type.byteSize} 字节
                      </div>
                    </div>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => {
                        setTypeToDelete(type)
                        setDeleteDialogOpen(true)
                      }}
                    >
                      <Trash2 className="h-4 w-4 text-destructive" />
                    </Button>
                  </div>
                ))
              )}
            </div>
          </ScrollArea>
          {totalPages > 1 && (
            <Pagination
              currentPage={currentPage}
              totalPages={totalPages}
              onPageChange={setCurrentPage}
            />
          )}
        </CardContent>
      </Card>

      {/* 添加类型对话框 */}
      <Dialog open={addDialogOpen} onOpenChange={setAddDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>添加自定义类型</DialogTitle>
            <DialogDescription>
              定义一个新的自定义类型，指定其名称、字节大小和类型类别
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label>类型名称</Label>
              <Input
                placeholder="例如: my_uint128"
                value={newType.name}
                onChange={(e) => setNewType({ ...newType, name: e.target.value })}
              />
            </div>
            <div className="space-y-2">
              <Label>字节大小</Label>
              <Input
                type="number"
                min="1"
                max="128"
                value={newType.byteSize}
                onChange={(e) => setNewType({ ...newType, byteSize: parseInt(e.target.value) || 1 })}
              />
            </div>
            <div className="space-y-2">
              <Label>类型类别</Label>
              <Select
                value={newType.category}
                onValueChange={(v) => setNewType({ ...newType, category: v as any })}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="integer">整型</SelectItem>
                  <SelectItem value="float">浮点</SelectItem>
                  <SelectItem value="binary">二进制</SelectItem>
                </SelectContent>
              </Select>
            </div>
            {newType.category === 'integer' && (
              <div className="flex items-center gap-2">
                <input
                  type="checkbox"
                  id="signed"
                  checked={newType.signed}
                  onChange={(e) => setNewType({ ...newType, signed: e.target.checked })}
                />
                <Label htmlFor="signed">有符号</Label>
              </div>
            )}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setAddDialogOpen(false)}>
              取消
            </Button>
            <Button onClick={handleAddType}>添加</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除</DialogTitle>
            <DialogDescription>
              确定要删除自定义类型 "{typeToDelete?.name}" 吗？此操作无法撤销。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteDialogOpen(false)}>
              取消
            </Button>
            <Button variant="destructive" onClick={handleDelete}>
              删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
