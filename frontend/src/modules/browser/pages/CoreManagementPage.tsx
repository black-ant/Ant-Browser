import { useEffect, useState, useCallback } from 'react'
import { FolderOpen } from 'lucide-react'
import { Badge, Button, Card, ConfirmModal, Table, toast } from '../../../shared/components'
import type { TableColumn } from '../../../shared/components/Table'
import type { BrowserCore, BrowserCoreInput, BrowserCoreValidateResult, BrowserSettings, BrowserCoreExtended, BrowserProxy } from '../types'
import { fetchBrowserCores, saveBrowserCore, deleteBrowserCore, setDefaultBrowserCore, validateBrowserCorePath, openCorePath, fetchBrowserSettings, saveBrowserSettings, fetchCoreExtendedInfo, scanBrowserCores, importLocalBrowserCore, BrowserCoreDownload, fetchBrowserProxies, redownloadBrowserCore, fetchCoreDownloadChannels, fetchCoreReleaseTags } from '../api'
import type { CoreDownloadChannelInfo, CoreReleaseTagInfo } from '../api'
import { EventsOn, EventsOff } from '../../../wailsjs/runtime/runtime'
import { CoreDownloadModal } from './coreManagement/CoreDownloadModal'
import { CoreEditModal } from './coreManagement/CoreEditModal'
import { CoreSettingsCard } from './coreManagement/CoreSettingsCard'
import { CoreSettingsModal } from './coreManagement/CoreSettingsModal'
import { FINGERPRINT_CHROMIUM_RELEASES_URL } from './coreManagement/coreDownloadRecommendation'
import type { CoreDisplayInfo, CoreDownloadForm, CoreDownloadProgress, CoreEditForm, CoreSettingsForm } from './coreManagement.types'

const CUSTOM_CHANNELS_STORAGE_KEY = 'ant.coreDownloadCustomChannels'

function loadCustomChannels(): CoreDownloadChannelInfo[] {
  try {
    const raw = localStorage.getItem(CUSTOM_CHANNELS_STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function CoreManagementPage() {
  const [cores, setCores] = useState<BrowserCore[]>([])
  const [displayList, setDisplayList] = useState<CoreDisplayInfo[]>([])
  const [loading, setLoading] = useState(true)
  const [scanning, setScanning] = useState(false)
  const [importing, setImporting] = useState(false)

  // 全局设置状态
  const [settings, setSettings] = useState<BrowserSettings>({
    maxConcurrentInstances: 0,
    userDataRoot: '',
    defaultFingerprintArgs: [],
    defaultLaunchArgs: [],
    defaultStartUrls: [],
    lightStartEnabled: true,
    restoreLastSession: false,
    startReadyTimeoutMs: 3000,
    startStableWindowMs: 1200,
    defaultConnectorType: 'xray',
    bridgeCustomDns: '',
  })
  const [settingsModalOpen, setSettingsModalOpen] = useState(false)
  const [settingsForm, setSettingsForm] = useState<CoreSettingsForm>({
    userDataRoot: '',
    defaultFingerprintArgs: '',
    defaultLaunchArgs: '',
    defaultStartUrls: '',
    lightStartEnabled: true,
    restoreLastSession: false,
    startReadyTimeoutMs: 3000,
    startStableWindowMs: 1200,
    bridgeCustomDns: '',
  })
  const [savingSettings, setSavingSettings] = useState(false)

  // 编辑弹窗状态
  const [editModalOpen, setEditModalOpen] = useState(false)
  const [editingCore, setEditingCore] = useState<BrowserCore | null>(null)
  const [editForm, setEditForm] = useState<CoreEditForm>({ coreName: '', corePath: '' })
  const [saving, setSaving] = useState(false)
  const [pathValidating, setPathValidating] = useState(false)
  const [pathValidResult, setPathValidResult] = useState<BrowserCoreValidateResult | null>(null)

  // 删除确认状态
  const [deleteConfirmOpen, setDeleteConfirmOpen] = useState(false)
  const [deletingCore, setDeletingCore] = useState<CoreDisplayInfo | null>(null)

  // 内核下载
  const [downloadModalOpen, setDownloadModalOpen] = useState(false)
  const [downloadForm, setDownloadForm] = useState<CoreDownloadForm>({ name: '', url: '', proxyMode: 'system', proxyId: '', channelUrl: FINGERPRINT_CHROMIUM_RELEASES_URL, releaseTag: '', mode: 'download' })
  const [downloadProgress, setDownloadProgress] = useState<CoreDownloadProgress | null>(null)
  const [downloadChannels, setDownloadChannels] = useState<CoreDownloadChannelInfo[]>([])
  const [releaseTags, setReleaseTags] = useState<CoreReleaseTagInfo[]>([])
  const [targetLabel, setTargetLabel] = useState('')
  const [tagsLoading, setTagsLoading] = useState(false)
  const [tagsError, setTagsError] = useState('')
  const [importProgress, setImportProgress] = useState<CoreDownloadProgress | null>(null)
  const [proxies, setProxies] = useState<BrowserProxy[]>([])

  useEffect(() => {
    loadData()

    // 监听下载进度
    const onDownloadProgress = (data: { phase: string; progress: number; message: string }) => {
      setDownloadProgress(data)
      if (data.phase === 'done') {
        toast.success(data.message)
        setTimeout(() => {
          setDownloadModalOpen(false)
          setDownloadProgress(null)
          loadData() // 更新内核列表
        }, 1500)
      } else if (data.phase === 'error') {
        toast.error(data.message)
        setDownloadProgress(null) // 清理进度使其可以重新开始
      }
    }
    EventsOn('download:progress', onDownloadProgress)

    const onImportProgress = (data: { phase: string; progress: number; message: string }) => {
      setImportProgress(data)
      if (data.phase === 'done' || data.phase === 'error') {
        setTimeout(() => setImportProgress(null), 1200)
      }
    }
    EventsOn('core-import:progress', onImportProgress)

    return () => {
      EventsOff('download:progress')
      EventsOff('core-import:progress')
    }
  }, [])

  const loadData = async () => {
    setLoading(true)
    try {
      // 并行加载设置、内核列表和扩展信息
      const [settingsData, coreList, extendedInfo] = await Promise.all([
        fetchBrowserSettings(),
        fetchBrowserCores(),
        fetchCoreExtendedInfo(),
      ])

      setSettings(settingsData)
      setCores(coreList)

      // 创建扩展信息映射
      const extendedMap = new Map<string, BrowserCoreExtended>()
      extendedInfo.forEach(info => extendedMap.set(info.coreId, info))

      // 验证所有路径并合并扩展信息
      const displayInfoList: CoreDisplayInfo[] = await Promise.all(
        coreList.map(async (core) => {
          const result = await validateBrowserCorePath(core.corePath)
          const extended = extendedMap.get(core.coreId)
          return {
            coreId: core.coreId,
            coreName: core.coreName,
            corePath: core.corePath,
            isDefault: core.isDefault,
            pathValid: result.valid,
            pathMessage: result.message,
            chromeVersion: extended?.chromeVersion || '',
            instanceCount: extended?.instanceCount || 0,
          }
        })
      )
      setDisplayList(displayInfoList)
    } finally {
      setLoading(false)
    }
  }

  // 防抖验证路径
  const validatePath = useCallback(async (path: string) => {
    if (!path.trim()) {
      setPathValidResult(null)
      return
    }
    setPathValidating(true)
    try {
      const result = await validateBrowserCorePath(path)
      setPathValidResult(result)
    } finally {
      setPathValidating(false)
    }
  }, [])

  // 路径输入变化时触发验证（防抖）
  useEffect(() => {
    fetchBrowserProxies().then(setProxies)
    const timer = setTimeout(() => {
      if (editModalOpen && editForm.corePath) {
        validatePath(editForm.corePath)
      }
    }, 500)
    return () => clearTimeout(timer)
  }, [editForm.corePath, editModalOpen, validatePath])

  // 表格列定义
  const columns: TableColumn<CoreDisplayInfo>[] = [
    { key: 'coreName', title: '内核名称', width: '150px' },
    { key: 'corePath', title: '内核路径', width: '180px' },
    {
      key: 'chromeVersion',
      title: 'Chrome 版本',
      width: '130px',
      render: (val) => val || '-',
    },
    {
      key: 'instanceCount',
      title: '使用实例',
      width: '90px',
      render: (val) => <Badge variant="default">{val}</Badge>,
    },
    {
      key: 'isDefault',
      title: '默认',
      width: '70px',
      render: (val) => val ? <Badge variant="info">默认</Badge> : null,
    },
    {
      key: 'pathValid',
      title: '状态',
      width: '80px',
      render: (val) => (
        <Badge variant={val ? 'success' : 'error'}>
          {val ? '有效' : '无效'}
        </Badge>
      ),
    },
    {
      key: 'actions',
      title: '操作',
      width: '220px',
      render: (_, record) => {
        const deleteReason = record.instanceCount > 0
          ? `已有 ${record.instanceCount} 个实例使用此内核，不能删除`
          : record.isDefault
            ? '默认内核不能删除'
            : ''
        return (
          <div className="flex gap-2">
            <Button size="sm" variant="ghost" onClick={(e) => { e.stopPropagation(); handleOpenPath(record.corePath) }} title="打开目录">
              <FolderOpen className="w-4 h-4" />
            </Button>
            <Button size="sm" variant="ghost" onClick={(e) => { e.stopPropagation(); handleEdit(record) }}>
              编辑
            </Button>
            <Button size="sm" variant="ghost" onClick={(e) => { e.stopPropagation(); handleRedownload(record) }}>
              重新下载
            </Button>
            {!record.isDefault && (
              <Button size="sm" variant="ghost" onClick={(e) => { e.stopPropagation(); handleSetDefault(record.coreId) }}>
                设为默认
              </Button>
            )}
            <Button
              size="sm"
              variant="danger"
              disabled={Boolean(deleteReason)}
              onClick={(e) => { e.stopPropagation(); handleDeleteClick(record) }}
            >
              删除
            </Button>
          </div>
        )
      },
    },
  ]

  // 打开内核路径
  const handleOpenPath = async (corePath: string) => {
    try {
      await openCorePath(corePath)
    } catch (error: any) {
      toast.error(error?.message || '打开目录失败')
    }
  }

  // 扫描 chrome 目录，自动注册新内核
  const handleScan = async () => {
    setScanning(true)
    try {
      await scanBrowserCores()
      await loadData()
      toast.success('扫描完成')
    } catch (error: any) {
      toast.error(error?.message || '扫描失败')
    } finally {
      setScanning(false)
    }
  }

  const handleImportLocal = async () => {
    setImporting(true)
    setImportProgress({ phase: 'selecting', progress: 0, message: '请选择本地内核包...' })
    try {
      const imported = await importLocalBrowserCore()
      if (!imported) {
        setImportProgress(null)
        return
      }
      await loadData()
      toast.success(`已导入：${imported.coreName}`)
    } catch (error: any) {
      toast.error(error?.message || '导入失败')
    } finally {
      setImporting(false)
    }
  }

  // 新增内核
  const handleAdd = () => {
    setEditingCore(null)
    setEditForm({ coreName: '', corePath: '' })
    setPathValidResult(null)
    setEditModalOpen(true)
  }

  // 编辑内核
  const handleEdit = (record: CoreDisplayInfo) => {
    const core = cores.find(c => c.coreId === record.coreId)
    if (core) {
      setEditingCore(core)
      setEditForm({ coreName: core.coreName, corePath: core.corePath })
      setPathValidResult({ valid: record.pathValid, message: record.pathMessage })
      setEditModalOpen(true)
    }
  }

  const resolveDownloadProxy = (form: CoreDownloadForm): string => {
    if (form.proxyMode === 'system') return '__system__'
    if (form.proxyMode === 'direct') return '__direct__'
    const proxyProfile = proxies.find(p => p.proxyId === form.proxyId)
    return proxyProfile?.proxyConfig || form.proxyId
  }

  const scanReleaseTags = async (channelUrl: string, proxyConfig: string) => {
    setTagsLoading(true)
    setTagsError('')
    setReleaseTags([])
    try {
      const result = await fetchCoreReleaseTags(channelUrl, proxyConfig)
      setTargetLabel(result.targetLabel || '')
      setReleaseTags(result.tags || [])
      if ((result.tags || []).length === 0) {
        setTagsError('当前渠道没有匹配当前系统的可用版本')
      }
    } catch (error: any) {
      setTagsError(error?.message || '扫描渠道版本失败')
      setTargetLabel('')
    } finally {
      setTagsLoading(false)
    }
  }

  const handleSelectChannel = (channelUrl: string) => {
    setDownloadForm(prev => ({ ...prev, channelUrl, releaseTag: '', url: '' }))
    void scanReleaseTags(channelUrl, resolveDownloadProxy(downloadForm))
  }

  const handleSelectTag = (tag: CoreReleaseTagInfo) => {
    setDownloadForm(prev => ({
      ...prev,
      releaseTag: tag.tag,
      url: tag.downloadUrl,
      name: prev.mode === 'redownload' ? prev.name : (prev.name.trim() ? prev.name : (tag.namePlaceholder.replace(/^例如:\s*/, '') || '')),
    }))
  }

  const handleAddChannel = (channel: CoreDownloadChannelInfo) => {
    setDownloadChannels(prev => {
      const next = prev.some(c => c.releasesUrl === channel.releasesUrl) ? prev : [...prev, channel]
      try {
        const customs = next.filter(c => !c.isDefault)
        localStorage.setItem(CUSTOM_CHANNELS_STORAGE_KEY, JSON.stringify(customs))
      } catch { /* ignore storage error */ }
      return next
    })
  }

  const handleRefreshTags = () => {
    void scanReleaseTags(downloadForm.channelUrl, resolveDownloadProxy(downloadForm))
  }

  const handleProxyChange = (proxyMode: string, proxyId: string) => {
    const nextForm: CoreDownloadForm = { ...downloadForm, proxyMode, proxyId }
    void scanReleaseTags(nextForm.channelUrl, resolveDownloadProxy(nextForm))
  }

  const prepareDownloadChannels = async () => {
    try {
      const builtIn = await fetchCoreDownloadChannels()
      const customs = loadCustomChannels()
      const merged = [...builtIn]
      for (const item of customs) {
        if (!merged.some(c => c.releasesUrl === item.releasesUrl)) merged.push(item)
      }
      setDownloadChannels(merged)
      return merged
    } catch {
      const customs = loadCustomChannels()
      const fallback: CoreDownloadChannelInfo[] = [{
        id: 'fingerprint-chromium',
        name: 'Fingerprint Chromium (adryfish)',
        releasesUrl: FINGERPRINT_CHROMIUM_RELEASES_URL,
        repo: 'adryfish/fingerprint-chromium',
        isDefault: true,
      }, ...customs]
      setDownloadChannels(fallback)
      return fallback
    }
  }

  const handleOpenDownload = () => {
    const initialChannel = downloadChannels.find(c => c.isDefault)?.releasesUrl || FINGERPRINT_CHROMIUM_RELEASES_URL
    setDownloadForm({ name: '', url: '', proxyMode: 'system', proxyId: '', channelUrl: initialChannel, releaseTag: '', mode: 'download' })
    setDownloadProgress(null)
    setReleaseTags([])
    setTargetLabel('')
    setTagsError('')
    setDownloadModalOpen(true)
    void (async () => {
      const channels = await prepareDownloadChannels()
      const channel = channels.find(c => c.isDefault)?.releasesUrl || FINGERPRINT_CHROMIUM_RELEASES_URL
      setDownloadForm(prev => ({ ...prev, channelUrl: channel }))
      void scanReleaseTags(channel, '__system__')
    })()
  }

  const handleRedownload = (record: CoreDisplayInfo) => {
    const initialChannel = downloadChannels.find(c => c.isDefault)?.releasesUrl || FINGERPRINT_CHROMIUM_RELEASES_URL
    setDownloadForm({ coreId: record.coreId, name: record.coreName, url: '', proxyMode: 'system', proxyId: '', channelUrl: initialChannel, releaseTag: '', mode: 'redownload' })
    setDownloadProgress(null)
    setReleaseTags([])
    setTargetLabel('')
    setTagsError('')
    setDownloadModalOpen(true)
    void (async () => {
      const channels = await prepareDownloadChannels()
      const channel = channels.find(c => c.isDefault)?.releasesUrl || FINGERPRINT_CHROMIUM_RELEASES_URL
      setDownloadForm(prev => ({ ...prev, channelUrl: channel }))
      void scanReleaseTags(channel, '__system__')
    })()
  }

  // 保存内核
  const handleSaveCore = async () => {
    if (!editForm.coreName.trim()) {
      toast.error('请输入内核名称')
      return
    }
    if (!editForm.corePath.trim()) {
      toast.error('请输入内核路径')
      return
    }
    setSaving(true)
    try {
      const input: BrowserCoreInput = {
        coreId: editingCore?.coreId || `core-${Date.now()}`,
        coreName: editForm.coreName.trim(),
        corePath: editForm.corePath.trim(),
        isDefault: editingCore?.isDefault || false,
      }
      await saveBrowserCore(input)
      await loadData()
      setEditModalOpen(false)
      toast.success(editingCore ? '内核已更新' : '内核已添加')
    } catch (error: any) {
      toast.error(error?.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  // 删除点击
  const handleDeleteClick = (record: CoreDisplayInfo) => {
	if (record.instanceCount > 0) {
		toast.warning(`已有 ${record.instanceCount} 个实例使用此内核，不能删除`)
		return
	}
    if (record.isDefault) {
      toast.warning('默认内核不能删除')
      return
    }
    setDeletingCore(record)
    setDeleteConfirmOpen(true)
  }

  // 确认删除
  const handleDeleteConfirm = async () => {
    if (!deletingCore) return
    try {
      await deleteBrowserCore(deletingCore.coreId)
      await loadData()
      toast.success('内核已删除')
    } catch (error: any) {
      toast.error(error?.message || '删除失败')
    }
    setDeletingCore(null)
  }

  // 设为默认
  const handleSetDefault = async (coreId: string) => {
    try {
      await setDefaultBrowserCore(coreId)
      await loadData()
      toast.success('已设为默认内核')
    } catch (error: any) {
      toast.error(error?.message || '设置失败')
    }
  }

  // 开始下载
  const handleStartDownloadCore = async () => {
    if (!downloadForm.name.trim() || !downloadForm.url.trim()) {
      toast.error('请输入名称和下载地址')
      return
    }
    if (downloadForm.mode === 'redownload' && !downloadForm.coreId) {
      toast.error('缺少内核ID')
      return
    }
    setDownloadProgress({ phase: 'starting', progress: 0, message: '准备下载...' })
    try {
      const targetProxy = resolveDownloadProxy(downloadForm)

      if (downloadForm.mode === 'redownload') {
        await redownloadBrowserCore(downloadForm.coreId || '', downloadForm.url.trim(), targetProxy)
      } else {
        await BrowserCoreDownload(downloadForm.name.trim(), downloadForm.url.trim(), targetProxy)
      }
    } catch (err: any) {
      toast.error(err.message || '内部启动下载失败')
      setDownloadProgress(null)
    }
  }

  // 打开设置编辑弹窗
  const handleEditSettings = () => {
    setSettingsForm({
      userDataRoot: settings.userDataRoot,
      defaultFingerprintArgs: settings.defaultFingerprintArgs.join('\n'),
      defaultLaunchArgs: settings.defaultLaunchArgs.join('\n'),
      defaultStartUrls: settings.defaultStartUrls.join('\n'),
      lightStartEnabled: settings.lightStartEnabled,
      restoreLastSession: settings.restoreLastSession,
      startReadyTimeoutMs: settings.startReadyTimeoutMs,
      startStableWindowMs: settings.startStableWindowMs,
      bridgeCustomDns: settings.bridgeCustomDns,
    })
    setSettingsModalOpen(true)
  }

  // 保存设置
  const handleSaveSettings = async () => {
    setSavingSettings(true)
    try {
      const newSettings: BrowserSettings = {
        maxConcurrentInstances: 0,
        userDataRoot: settingsForm.userDataRoot.trim(),
        defaultFingerprintArgs: settingsForm.defaultFingerprintArgs.split('\n').map(s => s.trim()).filter(Boolean),
        defaultLaunchArgs: settingsForm.defaultLaunchArgs.split('\n').map(s => s.trim()).filter(Boolean),
        defaultStartUrls: settingsForm.defaultStartUrls.split('\n').map(s => s.trim()).filter(Boolean),
        lightStartEnabled: settingsForm.lightStartEnabled,
        restoreLastSession: settingsForm.restoreLastSession,
        startReadyTimeoutMs: Math.max(1000, Number(settingsForm.startReadyTimeoutMs) || 3000),
        startStableWindowMs: Math.max(0, Number(settingsForm.startStableWindowMs) || 1200),
        defaultConnectorType: settings.defaultConnectorType || 'xray',
        bridgeCustomDns: settingsForm.bridgeCustomDns,
      }
      await saveBrowserSettings(newSettings)
      setSettings(newSettings)
      setSettingsModalOpen(false)
      toast.success('设置已保存')
    } catch (error: any) {
      toast.error(error?.message || '保存失败')
    } finally {
      setSavingSettings(false)
    }
  }


  return (
    <div className="space-y-4 animate-fade-in">
      <Card padding="none" className="shadow-[var(--shadow-sm)]">
        <div className="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <h1 className="text-xl font-semibold text-[var(--color-text-primary)]">内核管理</h1>
          <div className="flex flex-wrap items-center gap-2 sm:justify-end">
            <Button size="sm" variant="secondary" onClick={handleOpenDownload}>下载内核</Button>
            <span className="h-5 w-px bg-[var(--color-border-muted)]" aria-hidden="true" />
            <Button size="sm" variant="secondary" onClick={handleImportLocal} loading={importing}>导入本地</Button>
            <Button size="sm" variant="secondary" onClick={handleScan} loading={scanning}>扫描内核</Button>
            <span className="h-5 w-px bg-[var(--color-border-muted)]" aria-hidden="true" />
            <Button size="sm" onClick={handleAdd}>新增内核</Button>
          </div>
        </div>
      </Card>

      {importProgress && (
        <div className="flex items-center justify-between rounded-lg border border-[var(--color-border-default)] bg-[var(--color-bg-secondary)] px-3 py-2 text-sm">
          <span className="text-[var(--color-text-secondary)]">{importProgress.message}</span>
          <span className="text-[var(--color-text-muted)]">{Math.max(0, Math.min(100, importProgress.progress))}%</span>
        </div>
      )}

      <CoreSettingsCard settings={settings} onEdit={handleEditSettings} />

      {/* 内核列表卡片 */}
      <Card title="内核列表">
        <Table
          columns={columns}
          data={displayList}
          rowKey="coreId"
          loading={loading}
          emptyText="暂无内核，请添加内核"
        />
      </Card>

      <CoreSettingsModal
        open={settingsModalOpen}
        form={settingsForm}
        saving={savingSettings}
        setForm={setSettingsForm}
        onClose={() => setSettingsModalOpen(false)}
        onSave={handleSaveSettings}
      />

      <CoreEditModal
        open={editModalOpen}
        isEditing={Boolean(editingCore)}
        form={editForm}
        saving={saving}
        pathValidating={pathValidating}
        pathValidResult={pathValidResult}
        setForm={setEditForm}
        onClose={() => setEditModalOpen(false)}
        onSave={handleSaveCore}
      />

      {/* 删除确认弹窗 */}
      <ConfirmModal
        open={deleteConfirmOpen}
        onClose={() => setDeleteConfirmOpen(false)}
        onConfirm={handleDeleteConfirm}
        title="确认删除"
        content={`确定要删除内核"${deletingCore?.coreName}"吗？此操作不可恢复。`}
        confirmText="删除"
        danger
      />

      <CoreDownloadModal
        open={downloadModalOpen}
        form={downloadForm}
        progress={downloadProgress}
        channels={downloadChannels}
        releaseTags={releaseTags}
        targetLabel={targetLabel}
        tagsLoading={tagsLoading}
        tagsError={tagsError}
        proxies={proxies}
        setForm={setDownloadForm}
        setProgress={setDownloadProgress}
        onSelectChannel={handleSelectChannel}
        onSelectTag={handleSelectTag}
        onProxyChange={handleProxyChange}
        onRefreshTags={handleRefreshTags}
        onAddChannel={handleAddChannel}
        onClose={() => setDownloadModalOpen(false)}
        onStart={handleStartDownloadCore}
      />
    </div>
  )
}
