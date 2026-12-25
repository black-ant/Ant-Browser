import { Button, Card } from '../../../../shared/components'
interface ProxyPoolHeaderProps {
  checkingAllIPHealth: boolean
  cleaningMissing: boolean
  currentConnectorStatus: string
  hasURLImportSources: boolean
  missingCount: number
  onCheckAllIPHealth: () => void
  onCleanupMissing: () => void
  onOpenImport: () => void
  onOpenVirtualGroups: () => void
  onOpenChangeLog: () => void
  onOpenCoreDownload: () => void
  onOpenSettings: () => void
  onOpenSourceManager: () => void
  onOpenUsageGuide: () => void
  onRefreshAllSources: () => void
  onTestAll: () => void
  refreshingAllSources: boolean
  testingAll: boolean
  testableCount: number
}
export function ProxyPoolHeader({
  checkingAllIPHealth,
  cleaningMissing,
  currentConnectorStatus,
  hasURLImportSources,
  missingCount,
  onCheckAllIPHealth,
  onCleanupMissing,
  onOpenImport,
  onOpenVirtualGroups,
  onOpenChangeLog,
  onOpenCoreDownload,
  onOpenSettings,
  onOpenSourceManager,
  onOpenUsageGuide,
  onRefreshAllSources,
  onTestAll,
  refreshingAllSources,
  testingAll,
  testableCount,
}: ProxyPoolHeaderProps) {
  return (
    <Card padding="none" className="shadow-[var(--shadow-sm)]">
      <div className="flex flex-row flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2.5">
        <h1 className="text-lg font-semibold text-[var(--color-text-primary)]">代理池配置</h1>
        <div className="flex items-center gap-2 rounded-[6px] bg-[var(--color-bg-muted)] px-2 py-0.5">
          <span className="inline-flex items-center gap-1 whitespace-nowrap px-2 text-xs text-[var(--color-text-muted)]">
            内核状态：{currentConnectorStatus || '未知'}
          </span>
          <Button size="sm" variant="secondary" onClick={onOpenCoreDownload}>下载内核</Button>
        </div>
        <div className="flex-1" />
        <div className="flex flex-wrap items-center gap-2">
          <Button
            size="sm"
            variant="secondary"
            onClick={onOpenSettings}
          >
            检测设置
          </Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={onOpenSourceManager}
          >
            更新管理
          </Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={onRefreshAllSources}
            loading={refreshingAllSources}
            disabled={!hasURLImportSources}
          >
            刷新订阅
          </Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={onCheckAllIPHealth}
            loading={checkingAllIPHealth}
            disabled={testableCount === 0}
          >
            检测IP健康
          </Button>
          <Button
            size="sm"
            onClick={onTestAll}
            loading={testingAll}
            disabled={testableCount === 0}
          >
            测试全部
          </Button>
          <span className="h-5 w-px bg-[var(--color-border-muted)]" aria-hidden="true" />
          <Button size='sm' variant='secondary' onClick={onOpenVirtualGroups}>虚拟节点</Button>
          <Button size='sm' variant='secondary' onClick={onOpenChangeLog}>变更记录</Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={onCleanupMissing}
            loading={cleaningMissing}
            disabled={missingCount === 0}
          >
            清理失效{missingCount > 0 ? ` (${missingCount})` : ''}
          </Button>
          <Button size="sm" onClick={onOpenImport}>导入代理</Button>
          <span className="h-5 w-px bg-[var(--color-border-muted)]" aria-hidden="true" />
          <Button size="sm" variant="secondary" onClick={onOpenUsageGuide}>
            使用说明
          </Button>
        </div>
      </div>
    </Card>
  )
}
