import { useState, useEffect } from 'react'
import type { ParseRecord, ParseResult } from '@/services/wails'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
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
import { Trash2, Download, AlertCircle, History, Eye, Copy } from 'lucide-react'
import { recordApi, dataApi, clipboardApi } from '@/services/wails'
import { FieldTree } from './FieldTree'

export function ParseRecords() {
  const [records, setRecords] = useState<ParseRecord[]>([])
  const [error, setError] = useState<string | null>(null)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [recordToDelete, setRecordToDelete] = useState<ParseRecord | null>(null)
  const [detailDialogOpen, setDetailDialogOpen] = useState(false)
  const [selectedRecord, setSelectedRecord] = useState<ParseRecord | null>(null)
  const [currentPage, setCurrentPage] = useState(0)
  const pageSize = 10

  useEffect(() => {
    loadRecords()
  }, [currentPage])

  const loadRecords = async () => {
    try {
      setError(null)
      const data = await recordApi.list(pageSize, currentPage * pageSize)
      setRecords(data)
      // 假设总数为当前页数据量（实际应从后端获取总数）
      // 这里简单处理：如果返回的数据少于pageSize，说明是最后一页
    } catch (err) {
      setError((err as Error).message)
    }
  }

  const handleDelete = async () => {
    if (!recordToDelete) return
    try {
      await recordApi.delete(recordToDelete.id)
      await loadRecords()
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setDeleteDialogOpen(false)
      setRecordToDelete(null)
    }
  }

  const handleExport = async () => {
    try {
      const json = await dataApi.exportParseRecords(1000)
      const blob = new Blob([json], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = 'parse-records.json'
      a.click()
      URL.revokeObjectURL(url)
    } catch (err) {
      setError((err as Error).message)
    }
  }

  const handleViewDetail = (record: ParseRecord) => {
    setSelectedRecord(record)
    setDetailDialogOpen(true)
  }

  const handleCopyResult = async (result: string) => {
    try {
      await clipboardApi.copy(result)
    } catch (err) {
      setError((err as Error).message)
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
          <CardTitle>解析记录</CardTitle>
          <CardDescription>
            查看历史解析记录，支持导出和删除
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex gap-4">
            <Button variant="outline" onClick={loadRecords}>
              刷新
            </Button>
            <Button variant="outline" onClick={handleExport}>
              <Download className="mr-2 h-4 w-4" />
              导出记录
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 记录列表 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            历史记录
            <Badge variant="secondary">{(records || []).length} 条</Badge>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <ScrollArea className="h-[500px]">
            <div className="space-y-4">
              {(records || []).length === 0 ? (
                <div className="text-center py-12 text-muted-foreground">
                  <History className="h-12 w-12 mx-auto mb-4 opacity-50" />
                  <p>暂无解析记录</p>
                  <p className="text-sm mt-2">在"码流解析"页面解析码流后会自动保存记录</p>
                </div>
              ) : (
                (records || []).map((record) => (
                  <Card key={record.id} className="p-4">
                    <div className="flex items-start justify-between">
                      <div className="flex-1">
                        <div className="flex items-center gap-2 mb-2">
                          <h3 className="font-semibold">{record.structName}</h3>
                          <Badge variant="outline">{record.byteOrder}</Badge>
                          <Badge variant="secondary">{record.alignment}B 对齐</Badge>
                          {record.streamOffset > 0 && (
                            <Badge variant="outline">偏移 {record.streamOffset}</Badge>
                          )}
                        </div>
                        <div className="flex gap-4 text-sm text-muted-foreground mb-2">
                          <span>
                            时间: {new Date(record.createdAt).toLocaleString()}
                          </span>
                        </div>
                        <div className="text-xs font-mono bg-muted p-2 rounded overflow-x-auto max-h-20">
                          {record.hexInput.length > 200
                            ? record.hexInput.substring(0, 200) + '...'
                            : record.hexInput}
                        </div>
                      </div>
                      <div className="flex gap-2 ml-4">
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => handleViewDetail(record)}
                        >
                          <Eye className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => handleCopyResult(record.result)}
                        >
                          <Copy className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => {
                            setRecordToDelete(record)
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
          {(records || []).length > 0 && (
            <div className="flex items-center justify-center gap-2 mt-4">
              <Button
                variant="outline"
                size="sm"
                disabled={currentPage <= 0}
                onClick={() => setCurrentPage(currentPage - 1)}
              >
                上一页
              </Button>
              <span className="text-sm text-muted-foreground">
                第 {currentPage + 1} 页
              </span>
              <Button
                variant="outline"
                size="sm"
                disabled={(records || []).length < pageSize}
                onClick={() => setCurrentPage(currentPage + 1)}
              >
                下一页
              </Button>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 详情对话框 */}
      <Dialog open={detailDialogOpen} onOpenChange={setDetailDialogOpen}>
        <DialogContent className="max-w-4xl max-h-[80vh]">
          <DialogHeader>
            <DialogTitle>解析结果详情</DialogTitle>
            <DialogDescription>
              {selectedRecord?.structName} - {new Date(selectedRecord?.createdAt || 0).toLocaleString()}
            </DialogDescription>
          </DialogHeader>
          <ScrollArea className="h-[60vh]">
            {selectedRecord && (() => {
              try {
                const parseResult: ParseResult = JSON.parse(selectedRecord.result)
                return (
                  <div className="space-y-4">
                    {/* 基本信息 */}
                    <div className="flex flex-wrap gap-2 text-sm">
                      <Badge variant="outline">总字节数: {parseResult.totalBytes}</Badge>
                      <Badge variant="outline">字节序: {selectedRecord.byteOrder}</Badge>
                      <Badge variant="outline">对齐: {selectedRecord.alignment}B</Badge>
                      {selectedRecord.streamOffset > 0 && (
                        <Badge variant="outline">偏移: {selectedRecord.streamOffset}</Badge>
                      )}
                    </div>
                    {/* 警告信息 */}
                    {(parseResult.warnings || []).length > 0 && (
                      <div className="space-y-2">
                        {(parseResult.warnings || []).map((w, i) => (
                          <Alert key={i} variant="destructive">
                            <AlertCircle className="h-4 w-4" />
                            <AlertDescription>{w}</AlertDescription>
                          </Alert>
                        ))}
                      </div>
                    )}
                    {/* 字段树 */}
                    <FieldTree fields={parseResult.fields} />
                  </div>
                )
              } catch {
                return (
                  <pre className="text-xs font-mono bg-muted p-4 rounded overflow-auto">
                    {selectedRecord.result}
                  </pre>
                )
              }
            })()}
          </ScrollArea>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => selectedRecord && handleCopyResult(selectedRecord.result)}
            >
              <Copy className="mr-2 h-4 w-4" />
              复制JSON
            </Button>
            <Button onClick={() => setDetailDialogOpen(false)}>关闭</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除</DialogTitle>
            <DialogDescription>
              确定要删除此解析记录吗？此操作无法撤销。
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
