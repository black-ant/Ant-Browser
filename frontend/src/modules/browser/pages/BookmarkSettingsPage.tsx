import { useEffect, useRef, useState } from 'react'
import { Plus, Trash2, RotateCcw, GripVertical, RefreshCw } from 'lucide-react'
import { Button, Card, ConfirmModal, Input, toast } from '../../../shared/components'
import type { BrowserBookmark } from '../types'
import { fetchBookmarks, resetBookmarks, saveBookmarks, syncBookmarksToProfiles } from '../api'

const fingerprintCheckBookmarkUrl = 'ant://fingerprint-check'

type BookmarkRow = {
  rowId: number
  bookmark: BrowserBookmark
  protected: boolean
}

const isProtectedBookmark = (item: BrowserBookmark) =>
  item.url.trim().toLowerCase() === fingerprintCheckBookmarkUrl

export function BookmarkSettingsPage() {
  const [rows, setRows] = useState<BookmarkRow[]>([])
  const [loadFailed, setLoadFailed] = useState(false)
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [syncing, setSyncing] = useState(false)
  const [resetOpen, setResetOpen] = useState(false)
  const [syncOpen, setSyncOpen] = useState(false)
  const [draggedId, setDraggedId] = useState<number | null>(null)
  const nextRowId = useRef(0)

  const makeRow = (bookmark: BrowserBookmark): BookmarkRow => ({
    rowId: nextRowId.current++,
    bookmark,
    protected: isProtectedBookmark(bookmark),
  })

  useEffect(() => {
    fetchBookmarks()
      .then(bookmarks => {
        setRows(bookmarks.map(makeRow))
        setLoadFailed(false)
      })
      .catch(() => {
        setRows([])
        setLoadFailed(true)
        toast.error('读取书签失败，请刷新页面重试')
      })
  }, [])

  const protectedRows = rows.filter(row => row.protected)
  const regularRows = rows.filter(row => !row.protected)

  const handleChange = (rowId: number, field: keyof BrowserBookmark, value: string) => {
    setRows(prev => prev.map(row => {
      if (row.rowId !== rowId || (row.protected && field !== 'openOnStart')) return row
      return { ...row, bookmark: { ...row.bookmark, [field]: value } }
    }))
    setDirty(true)
  }

  const handleOpenOnStartChange = (rowId: number, checked: boolean) => {
    setRows(prev => prev.map(row =>
      row.rowId === rowId ? { ...row, bookmark: { ...row.bookmark, openOnStart: checked } } : row
    ))
    setDirty(true)
  }

  const handleAdd = () => {
    setRows(prev => [...prev, makeRow({ name: '', url: '', openOnStart: false })])
    setDirty(true)
  }

  const handleDelete = (rowId: number) => {
    setRows(prev => prev.filter(row => row.rowId !== rowId || row.protected))
    setDirty(true)
  }

  const handleSave = async () => {
    const bookmarks = rows.map(row => row.bookmark)
    const invalid = bookmarks.find(item => !item.name.trim() || !item.url.trim())
    if (invalid) {
      toast.error('存在空的名称或 URL，请填写完整后保存')
      return
    }
    setSaving(true)
    try {
      await saveBookmarks(bookmarks)
      const result = await syncBookmarksToProfiles()
      const parts = ['书签已保存']
      if (result.synced > 0) parts.push(`已同步 ${result.synced} 个已有实例`)
      if (result.skipped > 0) parts.push(`跳过运行中 ${result.skipped} 个，停止后再同步`)
      if (result.failed > 0) parts.push(`失败 ${result.failed} 个`)
      const message = parts.join('，')
      if (result.failed > 0 || result.skipped > 0) {
        toast.warning(message)
      } else {
        toast.success(message)
      }
      setDirty(false)
    } catch (error: any) {
      toast.error(error?.message || '保存书签失败，请重试')
    } finally {
      setSaving(false)
    }
  }

  const handleReset = async () => {
    try {
      await resetBookmarks()
      const fresh = await fetchBookmarks()
      setRows(fresh.map(makeRow))
      setLoadFailed(false)
      setDirty(false)
      toast.success('已恢复默认书签')
    } catch (error: any) {
      toast.error(error?.message || '恢复默认书签失败')
    }
  }

  const handleSync = async () => {
    setSyncing(true)
    try {
      const result = await syncBookmarksToProfiles()
      const parts = [`已同步 ${result.synced} 个实例`]
      if (result.skipped > 0) parts.push(`跳过运行中 ${result.skipped} 个，停止后再同步`)
      if (result.failed > 0) parts.push(`失败 ${result.failed} 个`)
      const message = parts.join('，')
      if (result.failed > 0 || result.skipped > 0) {
        toast.warning(message)
      } else {
        toast.success(message)
      }
      setSyncOpen(false)
    } catch (error: any) {
      toast.error(error?.message || '同步失败')
    } finally {
      setSyncing(false)
    }
  }

  // 拖拽排序：仅从手柄发起，避免输入框内拖动文字被整行拖拽抢走
  const handleDragStart = (rowId: number) => {
    const row = rows.find(item => item.rowId === rowId)
    if (!row || row.protected) return
    setDraggedId(rowId)
  }
  const handleDragOver = (e: React.DragEvent, targetId: number) => {
    if (draggedId === null) return
    e.preventDefault()
    if (draggedId === targetId) return
    setRows(prev => {
      const sourceIndex = prev.findIndex(row => row.rowId === draggedId)
      const targetIndex = prev.findIndex(row => row.rowId === targetId)
      if (sourceIndex < 0 || targetIndex < 0) return prev
      const target = prev[targetIndex]
      if (target.protected) return prev
      const next = [...prev]
      const [moved] = next.splice(sourceIndex, 1)
      next.splice(targetIndex, 0, moved)
      return next
    })
    setDirty(true)
  }
  const handleDragEnd = () => setDraggedId(null)

  return (
    <div className="space-y-4 animate-fade-in">
      <Card padding="none" className="shadow-[var(--shadow-sm)]">
        <div className="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2">
            <h1 className="text-xl font-semibold text-[var(--color-text-primary)]">默认书签</h1>
            {dirty && (
              <span className="px-2 py-0.5 rounded-lg text-xs bg-[var(--color-accent-muted)] text-[var(--color-accent)]">
                有未保存修改
              </span>
            )}
          </div>
          <div className="flex flex-wrap gap-2 sm:justify-end">
            <Button variant="secondary" size="sm" onClick={() => setSyncOpen(true)} loading={syncing}>
              <RefreshCw className="w-4 h-4 mr-1.5" />
              手动同步
            </Button>
            <Button variant="secondary" size="sm" onClick={() => setResetOpen(true)}>
              <RotateCcw className="w-4 h-4 mr-1.5" />
              恢复默认
            </Button>
            <Button size="sm" onClick={handleSave} loading={saving}>保存</Button>
          </div>
        </div>
      </Card>

      {loadFailed && (
        <div className="px-4 py-3 rounded-xl text-sm bg-red-50 text-red-600">
          书签读取失败，当前显示为空。请检查后端服务后刷新页面，切勿在此基础上保存，以免覆盖已有书签。
        </div>
      )}

      <Card title={`内置检测（${protectedRows.length} 项）`}>
        <div className="space-y-2">
          {protectedRows.map(row => (
            <div
              key={row.rowId}
              className="flex items-center gap-2 p-2.5 rounded-xl bg-[var(--color-bg-muted)] shadow-[var(--shadow-sm)]"
            >
              <GripVertical className="w-4 h-4 text-[var(--color-text-muted)] opacity-40 shrink-0" />
              <Input
                value={row.bookmark.name}
                readOnly
                className="w-36 shrink-0 bg-[var(--color-bg-subtle)]"
              />
              <Input
                value={row.bookmark.url}
                readOnly
                className="flex-1 bg-[var(--color-bg-subtle)]"
              />
              <label className="flex items-center gap-1.5 px-2 text-xs text-[var(--color-text-secondary)] whitespace-nowrap select-none">
                <input
                  type="checkbox"
                  checked={Boolean(row.bookmark.openOnStart)}
                  onChange={e => handleOpenOnStartChange(row.rowId, e.target.checked)}
                  className="h-4 w-4 rounded border-[var(--color-border-default)] accent-[var(--color-accent)]"
                />
                启动打开
              </label>
              <span className="px-2 py-1 rounded-lg bg-[var(--color-bg-subtle)] text-xs text-[var(--color-text-muted)] shrink-0">
                内置
              </span>
            </div>
          ))}
        </div>
      </Card>

      <Card title={`书签列表（${regularRows.length} 项）`}>
        <div className="space-y-2">
          {regularRows.map(row => (
            <div
              key={row.rowId}
              onDragOver={e => handleDragOver(e, row.rowId)}
              className={`flex items-center gap-2 p-2.5 rounded-xl shadow-[var(--shadow-sm)] transition-all duration-150 ${
                draggedId === row.rowId
                  ? 'bg-[var(--color-accent-muted)] ring-1 ring-[var(--color-border-strong)]'
                  : 'bg-[var(--color-bg-muted)] hover:bg-[var(--color-bg-subtle)]'
              }`}
            >
              <span
                draggable
                onDragStart={() => handleDragStart(row.rowId)}
                onDragEnd={handleDragEnd}
                className="shrink-0 cursor-grab select-none"
              >
                <GripVertical className="w-4 h-4 text-[var(--color-text-muted)]" />
              </span>
              <Input
                value={row.bookmark.name}
                onChange={e => handleChange(row.rowId, 'name', e.target.value)}
                placeholder="名称，如 Google"
                className="w-36 shrink-0"
              />
              <Input
                value={row.bookmark.url}
                onChange={e => handleChange(row.rowId, 'url', e.target.value)}
                placeholder="https://..."
                className="flex-1"
              />
              <label className="flex items-center gap-1.5 px-2 text-xs text-[var(--color-text-secondary)] whitespace-nowrap select-none">
                <input
                  type="checkbox"
                  checked={Boolean(row.bookmark.openOnStart)}
                  onChange={e => handleOpenOnStartChange(row.rowId, e.target.checked)}
                  className="h-4 w-4 rounded border-[var(--color-border-default)] accent-[var(--color-accent)]"
                />
                启动打开
              </label>
              <button
                type="button"
                onClick={() => handleDelete(row.rowId)}
                className="p-1.5 rounded text-[var(--color-text-muted)] hover:text-red-500 hover:bg-red-50 transition-colors shrink-0"
              >
                <Trash2 className="w-4 h-4" />
              </button>
            </div>
          ))}

          {regularRows.length === 0 && (
            <p className="text-sm text-[var(--color-text-muted)] text-center py-6">
              暂无书签，点击下方按钮添加
            </p>
          )}
        </div>

        <button
          type="button"
          onClick={handleAdd}
          className="mt-3 w-full flex items-center justify-center gap-2 py-2.5 rounded-xl bg-[var(--color-bg-muted)] text-sm text-[var(--color-text-primary)] shadow-[var(--shadow-sm)] hover:bg-[var(--color-bg-subtle)] transition-colors"
        >
          <Plus className="w-4 h-4" />
          添加书签
        </button>
      </Card>

      <ConfirmModal
        open={resetOpen}
        onClose={() => setResetOpen(false)}
        onConfirm={handleReset}
        title="恢复默认书签"
        content="将清除当前所有自定义书签，恢复为内置默认列表。确定继续？"
        confirmText="确定恢复"
        danger
      />

      <ConfirmModal
        open={syncOpen}
        onClose={() => setSyncOpen(false)}
        onConfirm={handleSync}
        title="手动同步已有实例"
        content="只会增量追加缺失的默认书签，不会删除、改名或移动用户已有书签。运行中的实例会跳过。"
        confirmText="开始同步"
      />
    </div>
  )
}
