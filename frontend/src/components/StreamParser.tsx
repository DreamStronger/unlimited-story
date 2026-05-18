import { useState, useEffect } from 'react'
import { useAppStore } from '@/store/appStore'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { AlertCircle, Play, Upload, Copy, CheckCircle2, Save, Bookmark, Loader2 } from 'lucide-react'
import Editor from '@monaco-editor/react'
import { FieldTree } from './FieldTree'
import { parseApi, clipboardApi, recordApi } from '@/services/wails'

export function StreamParser() {
  const {
    currentStructCode,
    parsedStructs,
    selectedStructId,
    hexInput,
    streamOffset,
    byteOrder,
    alignment,
    parseResult,
    isLoading,
    error,
    parseStructCode,
    selectStruct,
    setHexInput,
    setStreamOffset,
    setByteOrder,
    setAlignment,
    parseStream,
    saveCurrentStruct,
    setError,
  } = useAppStore()

  const [editorCode, setEditorCode] = useState(currentStructCode)
  const [copySuccess, setCopySuccess] = useState(false)

  useEffect(() => {
    setEditorCode(currentStructCode)
  }, [currentStructCode])

  const handleParseCode = async () => {
    if (!editorCode.trim()) {
      setError('请输入 C 语言结构体代码')
      return
    }
    await parseStructCode(editorCode)
  }

  const handleLoadFile = async () => {
    try {
      const hex = await parseApi.loadFile()
      setHexInput(hex)
    } catch (err) {
      console.error('Load file error:', err)
      const errorMsg = err instanceof Error ? err.message : String(err)
      setError(errorMsg)
    }
  }

  const handlePasteFromClipboard = async () => {
    try {
      const text = await clipboardApi.paste()
      setHexInput(text)
    } catch (err) {
      console.error('Paste error:', err)
      const errorMsg = err instanceof Error ? err.message : String(err)
      setError(errorMsg)
    }
  }

  const handleParseStream = async () => {
    await parseStream()
  }

  const handleCopyResult = async () => {
    if (parseResult) {
      try {
        await clipboardApi.copy(JSON.stringify(parseResult, null, 2))
        setCopySuccess(true)
        setTimeout(() => setCopySuccess(false), 2000)
      } catch (err) {
        setError((err as Error).message)
      }
    }
  }

  const handleSaveRecord = async () => {
    if (!parseResult || !selectedStructId) return
    
    const selectedStruct = (parsedStructs || []).find(s => s.id === selectedStructId)
    if (!selectedStruct) return

    try {
      await recordApi.save(
        parseResult,
        selectedStructId,
        selectedStruct.name,
        hexInput,
        streamOffset,
        byteOrder,
        alignment,
      )
      setCopySuccess(true)
      setTimeout(() => setCopySuccess(false), 2000)
    } catch (err) {
      setError((err as Error).message)
    }
  }

  return (
    <div className="w-full max-w-[100vw] mx-0 p-0">
      {/* 错误提示 */}
      {error && (
        <Alert variant="destructive" className="mb-4">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      {/* Loading 提示 */}
      {isLoading && (
        <Alert className="mb-4 bg-blue-50 border-blue-200">
          <Loader2 className="h-4 w-4 animate-spin text-blue-600" />
          <AlertDescription className="text-blue-800 font-medium">
            正在解析中，请稍候...（大型结构体可能需要几秒钟）
          </AlertDescription>
        </Alert>
      )}

      <div className="flex gap-6 p-6">
        {/* 左侧：输入区域 */}
        <div className="w-[650px] flex-shrink-0 space-y-6">
          {/* 结构体定义区域 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                结构体定义
                {(parsedStructs || []).length > 0 && (
                  <Badge variant="secondary">已解析 {(parsedStructs || []).length} 个结构体</Badge>
                )}
              </CardTitle>
              <CardDescription>
                输入 C 语言结构体代码，支持嵌套结构体、联合、位域、指针、typedef 和前向引用
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="border rounded-md overflow-hidden">
                <Editor
                  height="300px"
                  defaultLanguage="c"
                  theme="vs"
                  value={editorCode}
                  onChange={(value) => setEditorCode(value || '')}
                  options={{
                    minimap: { enabled: false },
                    fontSize: 14,
                    lineNumbers: 'on',
                    scrollBeyondLastLine: false,
                    automaticLayout: true,
                  }}
                />
              </div>
              <div className="flex gap-2">
                <Button onClick={handleParseCode} disabled={isLoading}>
                  {isLoading ? (
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  ) : (
                    <Play className="mr-2 h-4 w-4" />
                  )}
                  {isLoading ? '解析中...' : '解析结构体'}
                </Button>
                <Button 
                  variant="outline" 
                  onClick={saveCurrentStruct} 
                  disabled={isLoading || !selectedStructId}
                >
                  <Save className="mr-2 h-4 w-4" />
                  保存结构体
                </Button>
              </div>
            </CardContent>
          </Card>

          {/* 结构体选择 */}
          <Card>
            <CardHeader>
              <CardTitle>选择目标结构体</CardTitle>
              <CardDescription>
                选择用于解析码流的结构体，并设置字节对齐方式
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label>结构体</Label>
                  <Select value={selectedStructId || ''} onValueChange={selectStruct}>
                    <SelectTrigger>
                      <SelectValue placeholder="请选择结构体" />
                    </SelectTrigger>
                    <SelectContent>
                      {(parsedStructs || []).filter(s => !s.kind.startsWith('anonymous')).map((s) => (
                        <SelectItem key={s.id} value={s.id}>
                          {s.name} ({s.size} 字节, {s.kind})
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-2">
                  <Label>字节对齐</Label>
                  <Select value={alignment} onValueChange={(v) => setAlignment(v as any)}>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="auto">自动对齐</SelectItem>
                      <SelectItem value="1">1 字节对齐（紧凑）</SelectItem>
                      <SelectItem value="2">2 字节对齐</SelectItem>
                      <SelectItem value="4">4 字节对齐</SelectItem>
                      <SelectItem value="8">8 字节对齐</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 码流输入区域 */}
          <Card>
            <CardHeader>
              <CardTitle>码流输入</CardTitle>
              <CardDescription>
                输入 16 进制码流（支持空格、0x 前缀，支持 # 注释行，会自动清理）
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <Textarea
                placeholder="例如: 01 02 03 04 05 06 07 08 或 0x0102030405060708"
                value={hexInput}
                onChange={(e) => setHexInput(e.target.value)}
                className="font-mono min-h-[100px]"
              />
              <div className="flex gap-2">
                <Button variant="outline" onClick={handleLoadFile}>
                  <Upload className="mr-2 h-4 w-4" />
                  从文件加载
                </Button>
                <Button variant="outline" onClick={handlePasteFromClipboard}>
                  <Copy className="mr-2 h-4 w-4" />
                  从剪贴板粘贴
                </Button>
              </div>
            </CardContent>
          </Card>

          {/* 解析参数 */}
          <Card>
            <CardHeader>
              <CardTitle>解析参数</CardTitle>
              <CardDescription>
                设置字节序和码流偏移
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label>字节序</Label>
                  <Select value={byteOrder} onValueChange={(v) => setByteOrder(v as 'big' | 'little')}>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="big">大端序 (Big Endian)</SelectItem>
                      <SelectItem value="little">小端序 (Little Endian)</SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                <div className="space-y-2">
                  <Label>码流偏移</Label>
                  <Input
                    type="number"
                    min="0"
                    value={streamOffset}
                    onChange={(e) => setStreamOffset(parseInt(e.target.value) || 0)}
                    placeholder="默认为 0"
                  />
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 解析按钮 */}
          <div className="flex justify-center flex-col items-center gap-2">
            {(!selectedStructId || !hexInput.trim()) && (
              <p className="text-sm text-muted-foreground">
                {!selectedStructId ? '请先选择一个结构体' : '请输入16进制码流'}
              </p>
            )}
            <Button
              size="lg"
              onClick={handleParseStream}
              disabled={isLoading || !selectedStructId || !hexInput.trim()}
            >
              {isLoading ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <Play className="mr-2 h-4 w-4" />
              )}
              {isLoading ? '解析中...' : '开始解析'}
            </Button>
          </div>
        </div>

        {/* 右侧：解析结果 */}
        <div className="flex-1 min-w-0 sticky top-6" style={{ height: '1200px' }}>
          {parseResult ? (
            <Card className="h-full flex flex-col">
              <CardHeader className="flex-shrink-0">
                <div className="flex items-center justify-between">
                  <div>
                    <CardTitle className="flex items-center gap-2">
                      解析结果
                      {(parseResult.warnings || []).length > 0 && (
                        <Badge variant="destructive">{(parseResult.warnings || []).length} 个警告</Badge>
                      )}
                    </CardTitle>
                    <CardDescription>
                      结构体: {parseResult.structName} | 总字节数: {parseResult.totalBytes}
                    </CardDescription>
                  </div>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm" onClick={handleSaveRecord}>
                      <Bookmark className="mr-2 h-4 w-4" />
                      保存记录
                    </Button>
                    <Button variant="outline" size="sm" onClick={handleCopyResult}>
                      {copySuccess ? (
                        <>
                          <CheckCircle2 className="mr-2 h-4 w-4" />
                          已复制
                        </>
                      ) : (
                        <>
                          <Copy className="mr-2 h-4 w-4" />
                          复制结果
                        </>
                      )}
                    </Button>
                  </div>
                </div>
              </CardHeader>
              <CardContent className="flex-1 overflow-hidden flex flex-col">
                {(parseResult.warnings || []).length > 0 && (
                  <div className="mb-4 space-y-2 flex-shrink-0">
                    {(parseResult.warnings || []).map((w, i) => (
                      <Alert key={i} variant="destructive">
                        <AlertCircle className="h-4 w-4" />
                        <AlertDescription>{w}</AlertDescription>
                      </Alert>
                    ))}
                  </div>
                )}
                <div className="flex-1 min-h-0">
                  <FieldTree fields={parseResult.fields} />
                </div>
              </CardContent>
            </Card>
          ) : (
            <Card className="h-full flex items-center justify-center text-muted-foreground">
              <CardContent>
                <p>解析结果将在此显示</p>
              </CardContent>
            </Card>
          )}
        </div>
      </div>
    </div>
  )
}