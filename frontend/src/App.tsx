import { useEffect } from 'react'
import { useAppStore } from '@/store/appStore'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { StreamParser } from '@/components/StreamParser'
import { StructManager } from '@/components/StructManager'
import { CustomTypeManager } from '@/components/CustomTypeManager'
import { ParseRecords } from '@/components/ParseRecords'
import { TooltipProvider } from '@/components/ui/tooltip'
import { Binary, FileCode, Layers, History } from 'lucide-react'
import './App.css'

function App() {
  const { loadStructDefs, loadCustomTypes } = useAppStore()

  useEffect(() => {
    loadStructDefs()
    loadCustomTypes()
  }, [loadStructDefs, loadCustomTypes])

  return (
    <TooltipProvider>
      <div className="min-h-screen bg-background">
        {/* 顶部标题栏 */}
        <header className="border-b bg-white">
          <div className="container mx-auto px-6 py-4 flex items-center gap-3">
            <Binary className="h-6 w-6 text-primary" />
            <h1 className="text-xl font-bold">ToolBox - 码流解析工具</h1>
          </div>
        </header>

        {/* 主内容区 */}
        <main className="container mx-auto">
          <Tabs defaultValue="parser" className="w-full">
            <div className="border-b bg-white sticky top-0 z-10">
              <div className="px-6">
                <TabsList className="bg-transparent h-12 w-full justify-start gap-0 p-0">
                  <TabsTrigger
                    value="parser"
                    className="flex items-center gap-2 px-6 h-12 rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
                  >
                    <Binary className="h-4 w-4" />
                    码流解析
                  </TabsTrigger>
                  <TabsTrigger
                    value="structs"
                    className="flex items-center gap-2 px-6 h-12 rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
                  >
                    <FileCode className="h-4 w-4" />
                    结构体管理
                  </TabsTrigger>
                  <TabsTrigger
                    value="types"
                    className="flex items-center gap-2 px-6 h-12 rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
                  >
                    <Layers className="h-4 w-4" />
                    自定义类型
                  </TabsTrigger>
                  <TabsTrigger
                    value="records"
                    className="flex items-center gap-2 px-6 h-12 rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
                  >
                    <History className="h-4 w-4" />
                    解析记录
                  </TabsTrigger>
                </TabsList>
              </div>
            </div>

            <TabsContent value="parser" className="mt-0">
              <StreamParser />
            </TabsContent>
            <TabsContent value="structs" className="mt-0">
              <StructManager />
            </TabsContent>
            <TabsContent value="types" className="mt-0">
              <CustomTypeManager />
            </TabsContent>
            <TabsContent value="records" className="mt-0">
              <ParseRecords />
            </TabsContent>
          </Tabs>
        </main>
      </div>
    </TooltipProvider>
  )
}

export default App
