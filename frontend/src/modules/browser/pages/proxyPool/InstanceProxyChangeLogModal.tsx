import { useCallback, useEffect, useState } from 'react'
import { RefreshCw, Trash2 } from 'lucide-react'
import { Button, Modal, Table, toast } from '../../../../shared/components'
import type { TableColumn } from '../../../../shared/components/Table'
import type { InstanceProxyChangeLog } from '../../types'
import { clearInstanceProxyChangeLogs, fetchInstanceProxyChangeLogs } from '../../api'

interface InstanceProxyChangeLogModalProps {
  open: boolean
  onClose: () => void
  /** 代理 ID → 代理名称，用于把记录里的 ID 显示成可读名称 */
  proxyNames: Record<string, string>
}

const triggerLabels: Record<string, string> = {
  probe_degraded: '探测降级',
  manual_degraded: '手动测速降级',
  bridge_died: '桥接中断',
  binding_heal: '绑定自愈',
}

const statusMeta: Record<string, { label: string; className: string }> = {
  success: { label: '已切换', className: 'bg-emerald-500/10 text-emerald-500' },
  failed: { label: '切换失败', className: 'bg-red-500/10 text-red-500' },
  blocked: { label: '已拦截', className: 'bg-amber-500/10 text-amber-500' },
}

function formatTime(value: string): string {
  const ts = Date.parse(value)
  return Number.isFinite(ts) ? new Date(ts).toLocaleString() : value || '—'
}

export function InstanceProxyChangeLogModal({ open, onClose, proxyNames }: InstanceProxyChangeLogModalProps) {
  const [entries, setEntries] = useState<InstanceProxyChangeLog[]>([])
  const [loading, setLoading] = useState(false)
  const [clearing, setClearing] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      setEntries(await fetchInstanceProxyChangeLogs(100))
    } catch {
      toast.error('读取实例变更记录失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (open) void load()
  }, [open, load])

  const handleClear = async () => {
    setClearing(true)
    try {
      await clearInstanceProxyChangeLogs()
      setEntries([])
      toast.success('已清空实例变更记录')
    } catch {
      toast.error('清空实例变更记录失败')
    } finally {
      setClearing(false)
    }
  }

  const displayProxy = (id: string) => {
    const trimmed = (id || '').trim()
    if (!trimmed) return '—'
    return proxyNames[trimmed] || trimmed
  }

  const columns: TableColumn<InstanceProxyChangeLog>[] = [
    {
      key: 'at',
      title: '时间',
      width: '150px',
      render: (_, row) => <span className='text-xs text-[var(--color-text-muted)]'>{formatTime(row.at)}</span>,
    },
    {
      key: 'profileName',
      title: '实例',
      width: '130px',
      render: (_, row) => (
        <span className='block truncate text-xs text-[var(--color-text-primary)]' title={row.profileName || row.profileId}>
          {row.profileName || row.profileId || '—'}
        </span>
      ),
    },
    {
      key: 'change',
      title: '代理变更',
      render: (_, row) => (
        <span className='text-xs text-[var(--color-text-primary)]'>
          {displayProxy(row.fromProxyId)} → {displayProxy(row.toProxyId)}
        </span>
      ),
    },
    {
      key: 'groupName',
      title: '虚拟分组',
      width: '120px',
      render: (_, row) => (
        <span className='block truncate text-xs text-[var(--color-text-muted)]' title={row.groupName}>
          {row.groupName || '—'}
        </span>
      ),
    },
    {
      key: 'trigger',
      title: '触发',
      width: '100px',
      render: (_, row) => (
        <span className='text-xs text-[var(--color-text-muted)]'>
          {triggerLabels[row.trigger] || row.trigger || '—'}
        </span>
      ),
    },
    {
      key: 'status',
      title: '结果',
      width: '90px',
      render: (_, row) => {
        const meta = statusMeta[row.status] || statusMeta.failed
        return <span className={`inline-block rounded px-1.5 py-0.5 text-[11px] whitespace-nowrap ${meta.className}`}>{meta.label}</span>
      },
    },
    {
      key: 'detail',
      title: '说明',
      render: (_, row) => (
        <span className='text-xs text-[var(--color-text-muted)]' title={row.detail}>
          {row.detail || '—'}
        </span>
      ),
    },
  ]

  return (
    <Modal
      open={open}
      onClose={onClose}
      title='实例变更记录'
      width='920px'
      footer={
        <>
          <Button variant='ghost' onClick={() => void handleClear()} loading={clearing} disabled={entries.length === 0 || loading}>
            <Trash2 className='h-3.5 w-3.5' />清空记录
          </Button>
          <Button variant='secondary' onClick={() => void load()} loading={loading}>
            <RefreshCw className='h-3.5 w-3.5' />刷新
          </Button>
          <Button onClick={onClose}>关闭</Button>
        </>
      }
    >
      <div className='space-y-2'>
        <p className='text-xs text-[var(--color-text-muted)]'>
          记录实例代理的自动故障切换与绑定自愈结果（含失败/被拦截），最新在前，最多保留最近 100 条。
        </p>
        {entries.length > 0 ? (
          <Table
            columns={columns}
            data={entries}
            rowKey='id'
            maxHeight='420px'
            tableMinWidth='820px'
          />
        ) : (
          <p className='py-6 text-center text-sm text-[var(--color-text-muted)]'>
            {loading ? '正在读取记录…' : '暂无实例变更记录'}
          </p>
        )}
      </div>
    </Modal>
  )
}
