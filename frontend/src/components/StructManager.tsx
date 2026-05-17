import { useState, useEffect } from 'react'
import { useAppStore } from '@/store/appStore'
import type { StructDef } from '@/services/wails'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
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
import { ScrollArea } from '@/components/ui/scroll-area'
import { Trash2, Copy, Download, Upload, AlertCircle, FileCode } from 'lucide-react'
import { dataApi, clipboardApi } from '@/services/wails'
import Editor from '@monaco-editor/react'

export function StructManager() {
  const { structDefs, loadStructDefs, deleteStruct, setError, error } = useAppStore()
  const [searchTerm, setSearchTerm] = useState('')
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [structToDelete, setStructToDelete] = useState<StructDef | null>(null)

  useEffect(() => {
    loadStructDefs()
  }, [loadStructDefs])

  const filteredStructs = (structDefs || []).filter((s) =>
    s.name.toLowerCase().includes(searchTerm.toLowerCase()) &&
    !s.kind.startsWith('anonymous') // 过滤匿名结构体和联合体
  )

  const handleDelete = async () => {
    if (!structToDelete) return
    await deleteStruct(structToDelete.id)
    setDeleteDialogOpen(false)
    setStructToDelete(null)
  }

  const handleCopySource = async (struct: StructDef) => {
    try {
      await clipboardApi.copy(struct.source)
    } catch (err) {
      setError((err as Error).message)
    }
  }

  const handleExportAll = async () => {
    try {
      const json = await dataApi.exportStructDefs()
      const blob = new Blob([json], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = 'struct-defs.json'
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
          await dataApi.importStructDefs(json)
          await loadStructDefs()
        } catch (err) {
          setError((err as Error).message)
        }
      }
      reader.readAsText(file)
    }
    input.click()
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
          <CardTitle>结构体管理</CardTitle>
          <CardDescription>
            管理已保存的结构体定义，支持导入导出
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex gap-4">
            <Input
              placeholder="搜索结构体..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="flex-1"
            />
            <Button variant="outline" onClick={handleImport}>
              <Upload className="mr-2 h-4 w-4" />
              导入
            </Button>
            <Button variant="outline" onClick={handleExportAll}>
              <Download className="mr-2 h-4 w-4" />
              导出全部
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 结构体列表 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            已保存的结构体
            <Badge variant="secondary">{filteredStructs.length} 个</Badge>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <ScrollArea className="h-[600px]">
            <div className="space-y-4">
              {filteredStructs.length === 0 ? (
                <div className="text-center py-12 text-muted-foreground">
                  <FileCode className="h-12 w-12 mx-auto mb-4 opacity-50" />
                  <p>暂无结构体定义</p>
                  <p className="text-sm mt-2">在"码流解析"页面解析并保存结构体</p>
                </div>
              ) : (
                filteredStructs.map((struct) => (
                  <Card key={struct.id} className="p-4">
                    <div className="flex items-start justify-between">
                      <div className="flex-1">
                        <div className="flex items-center gap-2 mb-2">
                          <h3 className="font-semibold text-lg">{struct.name}</h3>
                          <Badge>{struct.kind}</Badge>
                          {struct.isForwardDeclaration && (
                            <Badge variant="outline">前向引用</Badge>
                          )}
                        </div>
                        <div className="flex gap-4 text-sm text-muted-foreground mb-2">
                          <span>大小: {struct.size} 字节</span>
                          <span>对齐: {struct.alignment} 字节</span>
                          <span>字段数: {struct.fields.length}</span>
                          <span>
                            创建时间: {new Date(struct.createdAt).toLocaleString()}
                          </span>
                        </div>
                        <div className="border rounded-md overflow-hidden">
                          <Editor
                            height="120px"
                            defaultLanguage="c"
                            theme="vs"
                            value={struct.source}
                            options={{
                              minimap: { enabled: false },
                              fontSize: 12,
                              lineNumbers: 'off',
                              scrollBeyondLastLine: false,
                              automaticLayout: true,
                              readOnly: true,
                              folding: false,
                              glyphMargin: false,
                              lineDecorationsWidth: 0,
                              lineNumbersMinChars: 0,
                              renderLineHighlight: 'none',
                              scrollbar: {
                                vertical: 'hidden',
                                horizontal: 'auto',
                              },
                            }}
                          />
                        </div>
                      </div>
                      <div className="flex gap-2 ml-4">
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => handleCopySource(struct)}
                        >
                          <Copy className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => {
                            setStructToDelete(struct)
                            setDeleteDialogOpen(true)
                          }}
                        >
                          <Trash2 className="h-4 w-4 text-destructive" />
                        </Button>
                      </div>
                    </div>
                  </Card>
                ))
              )}
            </div>
          </ScrollArea>
        </CardContent>
      </Card>

      {/* 删除确认对话框 */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除</DialogTitle>
            <DialogDescription>
              确定要删除结构体 "{structToDelete?.name}" 吗？此操作无法撤销。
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
