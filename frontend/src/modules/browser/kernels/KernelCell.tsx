import { useEffect, useState } from 'react'
import { Badge, toast } from '../../../shared/components'
import { checkCore } from './api'
import { refreshCoreCapabilities, useCoreCapabilities, useKernelOptions } from './useKernels'

// 刚添加的内核会在后台自动检测，几秒后就有结果。
const AUTO_REFRESH_MS = 4000
const AUTO_REFRESH_TIMES = 3

interface KernelCellProps {
  name: string
  coreId: string
  kernel?: string
}

export function KernelCell({ name, coreId, kernel }: KernelCellProps) {
  const kernels = useKernelOptions()
  const report = useCoreCapabilities().find(item => item.coreId === coreId)
  const [checking, setChecking] = useState(false)
  const checked = Boolean(report?.checked)

  useEffect(() => {
    if (checked) return
    let times = 0
    const timer = setInterval(() => {
      times += 1
      if (times >= AUTO_REFRESH_TIMES) clearInterval(timer)
      void refreshCoreCapabilities()
    }, AUTO_REFRESH_MS)
    return () => clearInterval(timer)
  }, [checked])

  const handleCheck = async () => {
    setChecking(true)
    try {
      await checkCore(coreId)
      await refreshCoreCapabilities()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : String(error))
    } finally {
      setChecking(false)
    }
  }

  const label = kernels.find(item => item.value === kernel)?.label || kernel || '-'
  const results = report?.results || []
  const namesOf = (status: string) => results.filter(item => item.status === status).map(item => item.label).join('、')
  const unsupported = namesOf('unsupported')
  const failed = namesOf('failed')
  const summary = !checked
    ? '还没有检测'
    : [unsupported && `不支持：${unsupported}`, failed && `没测出来：${failed}`].filter(Boolean).join('；') || '功能都支持'

  return (
    <div className="space-y-1">
      <div className="flex flex-wrap items-center gap-2">
        <span>{name}</span>
        <Badge variant="default">{label}</Badge>
      </div>
      <div
        className="text-xs text-[var(--color-text-muted)] leading-5"
        title={results.filter(item => item.detail).map(item => `${item.label}：${item.detail}`).join('\n')}
      >
        {checking ? '检测中…' : summary}
        <button
          type="button"
          className="ml-1 text-[var(--color-primary)] hover:underline disabled:opacity-50"
          disabled={checking}
          onClick={e => { e.stopPropagation(); void handleCheck() }}
        >
          {checked ? '重新检测' : '检测'}
        </button>
      </div>
    </div>
  )
}
