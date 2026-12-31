import { useState } from 'react'
import { toast } from '../../../shared/components'
import type { BrowserProfile, BrowserProfileCopyOptions, BrowserProfilePackageImportAction, BrowserProfilePackageImportPreview, BrowserProxy } from '../types'
import { BrowserCoreEditorModal, BrowserListHeader, BrowserListSettingsModal } from '../components/BrowserListLayout'
import { BatchToolbar } from '../components/BrowserListWidgets'
import { BrowserProfilesPanel } from '../components/BrowserProfilesPanel'
import { ProxyPickerModal } from '../components/ProxyPickerModal'
import { ProfileExtensionModal } from '../components/ProfileExtensionModal'
import { createBrowserProfileCopyOptions, isBrowserProfileCopyOptionsValid } from '../copyOptions'
import { buildBrowserProfileCopyName } from '../copyName'
import { resolveActionFeedback } from '../utils/actionErrors'
import { BrowserListDialogs } from './browserList/BrowserListDialogs'
import { useBrowserListDerived, useBrowserListViewState } from './browserList/useBrowserListViewState'
import { useBrowserListSettings } from './browserList/useBrowserListSettings'
import { useBrowserListData } from './browserList/useBrowserListData'
import { useBrowserProfileActions } from './browserList/useBrowserProfileActions'
import { warmupProfileProxyBeforeStart } from '../utils/proxyWarmup'
import { ProfilePackagePasswordModal } from '../../backup/components/ProfilePackagePasswordModal'
import {
  copyBrowserProfile,
  deleteBrowserProfile,
  exportBrowserProfilePackage,
  fetchBrowserProfileTrash,
  importBrowserProfilePackageWithOptions,
  prepareBrowserProfilePackageImport,
  permanentlyDeleteBrowserProfile,
  restoreBrowserProfile,
  startBrowserInstance,
  stopBrowserInstance,
  updateBrowserProfile,
  openUserDataDir,
} from '../api'

const directProxyID = '__direct__'

export function BrowserListPage() {
  const {
    viewMode,
    setViewMode,
    filters,
    setFilters,
    headerCollapsed,
    setHeaderCollapsed,
  } = useBrowserListViewState()

  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set())
  const [batchLoading, setBatchLoading] = useState(false)
  const [profilePackageBusy, setProfilePackageBusy] = useState(false)
  const [profileImportPreview, setProfileImportPreview] = useState<BrowserProfilePackageImportPreview | null>(null)
  const [pendingProfileExportIds, setPendingProfileExportIds] = useState<string[]>([])
  const [pendingProfileImport, setPendingProfileImport] = useState<{ zipPath: string; actions: BrowserProfilePackageImportAction[]; portableSessionEncrypted?: boolean } | null>(null)
  const [portableSessionPasswordMode, setPortableSessionPasswordMode] = useState<'export' | 'import' | null>(null)
  const [portableSessionPasswordError, setPortableSessionPasswordError] = useState('')
  const [deleteConfirm, setDeleteConfirm] = useState<{
    open: boolean
    mode: 'single' | 'batch'
    profileId?: string
    profileName?: string
    count: number
  }>({ open: false, mode: 'single', count: 0 })

  // 代理不支持弹窗
  const [proxyErrorModal, setProxyErrorModal] = useState(false)
  const [proxyErrorMsg, setProxyErrorMsg] = useState('')
  const [opError, setOpError] = useState('')
  const [pendingStartId, setPendingStartId] = useState<string | null>(null)

  // 关键字弹窗
  const [kwModal, setKwModal] = useState<{ open: boolean; profile: BrowserProfile | null }>({ open: false, profile: null })

  const openKwModal = (profile: BrowserProfile) => setKwModal({ open: true, profile })
  const closeKwModal = () => setKwModal({ open: false, profile: null })

  const [extensionModal, setExtensionModal] = useState<{ open: boolean; profile: BrowserProfile | null }>({ open: false, profile: null })
  const openExtensionModal = (profile: BrowserProfile) => setExtensionModal({ open: true, profile })
  const closeExtensionModal = () => setExtensionModal({ open: false, profile: null })

  const [proxyPickerProfile, setProxyPickerProfile] = useState<BrowserProfile | null>(null)

  // 复制弹窗
  const [copyModal, setCopyModal] = useState<{ open: boolean; profile: BrowserProfile | null }>({ open: false, profile: null })
  const [copyName, setCopyName] = useState('')
  const [copyOptions, setCopyOptions] = useState<BrowserProfileCopyOptions>(() => createBrowserProfileCopyOptions())
  const [copying, setCopying] = useState(false)
  const [trashModalOpen, setTrashModalOpen] = useState(false)
  const [trashProfiles, setTrashProfiles] = useState<BrowserProfile[]>([])
  const [trashLoading, setTrashLoading] = useState(false)
  const [restoringId, setRestoringId] = useState('')
  const [permanentlyDeletingId, setPermanentlyDeletingId] = useState('')
  const [permanentDeleteConfirm, setPermanentDeleteConfirm] = useState<{ open: boolean; profile: BrowserProfile | null }>({
    open: false,
    profile: null,
  })

  const openCopyModal = (profile: BrowserProfile) => {
    setCopyName(buildBrowserProfileCopyName(profile.profileName))
    setCopyOptions(createBrowserProfileCopyOptions())
    setCopyModal({ open: true, profile })
  }
  const closeCopyModal = () => {
    setCopyModal({ open: false, profile: null })
    setCopyName('')
    setCopyOptions(createBrowserProfileCopyOptions())
  }
  const {
    settingsModalOpen,
    setSettingsModalOpen,
    settings,
    setSettings,
    fingerprintText,
    setFingerprintText,
    launchText,
    setLaunchText,
    startUrlsText,
    setStartUrlsText,
    savingSettings,
    cores,
    coreModalOpen,
    setCoreModalOpen,
    coreForm,
    setCoreForm,
    coreValidation,
    setCoreValidation,
    savingCore,
    loadCores,
    handleOpenSettings,
    handleSaveSettings,
    handleOpenCoreModal,
    handleValidateCorePath,
    handleSaveCore,
    handleDeleteCore,
    handleSetDefaultCore,
  } = useBrowserListSettings()
  const {
    profiles,
    loading,
    proxies,
    proxyVirtualGroups,
    groups,
    startingIds,
    stoppingIds,
    setStartingIds,
    setStoppingIds,
    updatePendingIds,
    updateProfilesState,
    mergeProfileState,
    updateProxiesState,
    loadProfiles,
  } = useBrowserListData({ loadCores })
  const {
    runningCount,
    allTags,
    filteredProfiles,
    resolveProfileCore,
    getProfileCoreLabel,
    isProfileStarting,
    isProfileStopping,
    isProfileBusy,
    getProfileStatus,
  } = useBrowserListDerived(profiles, cores, filters, startingIds, stoppingIds)
  const {
    handleStart,
    handleStartDirect,
    handleStop,
    handleRestart,
  } = useBrowserProfileActions({
    profiles,
    setProxyErrorModal,
    setProxyErrorMsg,
    setPendingStartId,
    setOpError,
    setStartingIds,
    setStoppingIds,
    updatePendingIds,
    mergeProfileState,
    loadProfiles,
  })
  // 批量操作
  const toggleSelect = (profileId: string) => {
    setSelectedIds(prev => {
      const next = new Set(prev)
      next.has(profileId) ? next.delete(profileId) : next.add(profileId)
      return next
    })
  }



  const handleSelectAll = () => {
    setSelectedIds(new Set(filteredProfiles.map(p => p.profileId)))
  }

  const handleDeselectAll = () => {
    setSelectedIds(new Set())
  }

  const handleBatchStart = async () => {
    const ids = Array.from(selectedIds)
    if (ids.length === 0) return
    setBatchLoading(true)
    let success = 0, pending = 0, failed = 0, skipped = 0
    const pendingMessages: string[] = []
    const failureMessages: string[] = []
    for (const id of ids) {
      const profile = profiles.find(p => p.profileId === id)
      if (!profile || profile.running) {
        skipped++
        continue
      }
      updatePendingIds(setStartingIds, id, true)
      try {
        await warmupProfileProxyBeforeStart(profile)
        const startedProfile = await startBrowserInstance(id)
        mergeProfileState(startedProfile)
        if (!startedProfile?.running) {
          failed++
          failureMessages.push(`${profile.profileName}：实例未进入运行状态。`)
        } else if (!startedProfile.debugReady) {
          pending++
          pendingMessages.push(`${profile.profileName}：${startedProfile.runtimeWarning || '浏览器已打开，正在后台接管。'}`)
        } else if (startedProfile.debugPort <= 0) {
          failed++
          failureMessages.push(`${profile.profileName}：调试端口无效，实例不可操作。`)
        } else {
          success++
        }
      } catch (error: any) {
        const feedback = resolveActionFeedback(error, '实例启动失败')
        if (feedback.pendingAttach) {
          pending++
          pendingMessages.push(`${profile.profileName}：${feedback.message}`)
        } else {
          failed++
          failureMessages.push(`${profile.profileName}：${feedback.message}`)
        }
      } finally {
        updatePendingIds(setStartingIds, id, false)
      }
    }
    setBatchLoading(false)
    const summary = [`成功 ${success}`]
    if (pending > 0) summary.push(`待接管 ${pending}`)
    if (failed > 0) summary.push(`失败 ${failed}`)
    if (skipped > 0) summary.push(`跳过 ${skipped}`)
    if (failed > 0 && success === 0 && pending === 0) {
      toast.error(`批量启动失败：${summary.join('，')}`)
    } else if (failed > 0 || pending > 0 || skipped > 0) {
      toast.warning(`批量启动结果：${summary.join('，')}`)
    } else if (success > 0) {
      toast.success(`批量启动完成：${summary.join('，')}`)
    } else {
      toast.info(`没有可启动的实例${skipped > 0 ? `，跳过 ${skipped}` : ''}`)
    }
    if (pendingMessages.length > 0) {
      const preview = pendingMessages.slice(0, 3)
      const more = pendingMessages.length > preview.length ? `\n另有 ${pendingMessages.length - preview.length} 个实例已打开窗口，仍在后台接管。` : ''
      toast.warning(`以下实例已打开窗口，仍在后台接管：\n${preview.join('\n')}${more}`)
    }
    if (failureMessages.length > 0) {
      const preview = failureMessages.slice(0, 3)
      const more = failureMessages.length > preview.length ? `\n另有 ${failureMessages.length - preview.length} 个实例启动失败，请逐个检查。` : ''
      toast.error(`以下实例启动失败：\n${preview.join('\n')}${more}`)
    }
    loadProfiles()
  }

  const handleBatchStop = async () => {
    const ids = Array.from(selectedIds)
    if (ids.length === 0) return
    setBatchLoading(true)
    let success = 0, failed = 0, skipped = 0
    for (const id of ids) {
      const profile = profiles.find(p => p.profileId === id)
      if (!profile || !profile.running) {
        skipped++
        continue
      }
      updatePendingIds(setStoppingIds, id, true)
      try {
        const stoppedProfile = await stopBrowserInstance(id)
        mergeProfileState(stoppedProfile)
        if (stoppedProfile && !stoppedProfile.running) {
          success++
        } else {
          failed++
        }
      } catch {
        failed++
      } finally {
        updatePendingIds(setStoppingIds, id, false)
      }
    }
    setBatchLoading(false)
    const summary = [`成功 ${success}`]
    if (failed > 0) summary.push(`失败 ${failed}`)
    if (skipped > 0) summary.push(`跳过 ${skipped}`)
    if (failed > 0 && success === 0) {
      toast.error(`批量停止失败：${summary.join('，')}`)
    } else if (failed > 0 || skipped > 0) {
      toast.warning(`批量停止结果：${summary.join('，')}`)
    } else if (success > 0) {
      toast.success(`批量停止完成：${summary.join('，')}`)
    } else {
      toast.info(`没有可停止的实例${skipped > 0 ? `，跳过 ${skipped}` : ''}`)
    }
    loadProfiles()
  }

  const requestProfileExport = (ids: string[]) => {
    if (ids.length === 0 || profilePackageBusy) return
    const runningNames = profiles
      .filter(profile => ids.includes(profile.profileId) && profile.running)
      .map(profile => profile.profileName)
    if (runningNames.length > 0) {
      toast.error(`请先停止实例再导出：${runningNames.slice(0, 3).join('、')}${runningNames.length > 3 ? ' 等' : ''}`)
      return
    }
    setPortableSessionPasswordError('')
    setPendingProfileExportIds(ids)
    setPortableSessionPasswordMode('export')
  }

  const handleBatchExport = async () => {
    const ids = Array.from(selectedIds)
    requestProfileExport(ids)
  }

  const handleExportProfile = async (profile: BrowserProfile) => {
    requestProfileExport([profile.profileId])
  }

  const executeProfileExport = async (password: string, plain = false) => {
    if (pendingProfileExportIds.length === 0) return
    setProfilePackageBusy(true)
    setPortableSessionPasswordError('')
    try {
      const result = await exportBrowserProfilePackage(pendingProfileExportIds, password, plain)
      if (result.cancelled) return
      setPortableSessionPasswordMode(null)
      setPendingProfileExportIds([])
      if (result.portableSessionWarning) {
        toast.warning(result.portableSessionWarning)
      } else {
        toast.success(`已导出 ${result.profileCount} 个实例，并迁移 ${result.portableSessionProfileCount || 0} 个实例的登录态`)
      }
    } catch (error: any) {
      if (password) {
        setPortableSessionPasswordError(error?.message || '导出实例失败')
      } else {
        setPortableSessionPasswordMode(null)
        setPendingProfileExportIds([])
        toast.error(error?.message || '导出实例失败')
      }
    } finally {
      setProfilePackageBusy(false)
    }
  }

  const exportPlainPortableSession = () => {
    if (portableSessionPasswordMode !== 'export' || profilePackageBusy) return
    setPortableSessionPasswordMode(null)
    setPortableSessionPasswordError('')
    void executeProfileExport('', true)
  }

  const skipPortableSessionPassword = () => {
    if (portableSessionPasswordMode !== 'export' || profilePackageBusy) return
    setPortableSessionPasswordMode(null)
    setPortableSessionPasswordError('')
    void executeProfileExport('')
  }

  const handleOpenUserDataDir = async (profile: BrowserProfile) => {
    try {
      if (!profile.userDataDir.trim()) {
        toast.warning('该实例没有用户数据目录')
        return
      }
      const opened = await openUserDataDir(profile.userDataDir)
      if (!opened) {
        toast.warning('当前环境不支持打开数据目录')
      }
    } catch (error: any) {
      toast.error(error?.message || '打开数据目录失败')
    }
  }

  const executeProfileImport = async (zipPath: string, actions: BrowserProfilePackageImportAction[], confirmConflict = false, portableSessionPassword = '') => {
    if (!zipPath.trim()) {
      setProfileImportPreview(null)
      setProfilePackageBusy(false)
      return
    }
    setProfilePackageBusy(true)
    setProfileImportPreview(null)
    try {
      const result = await importBrowserProfilePackageWithOptions(zipPath, 'new', confirmConflict, actions, portableSessionPassword)
      if (result.cancelled) return
      setPortableSessionPasswordMode(null)
      setPendingProfileImport(null)
      setPortableSessionPasswordError('')
      const warnings = result.warnings || []
      const createdCount = result.createdCount ?? Math.max(0, result.importedCount - (result.overwrittenCount || 0))
      const overwrittenCount = result.overwrittenCount ?? 0
      const renamedCount = result.renamedCount ?? 0
      const summary = `已处理：新建 ${createdCount} 个，覆盖 ${overwrittenCount} 个，重命名 ${renamedCount} 个`
      if (warnings.length > 0) {
        toast.warning(`${summary}，${warnings.length} 条提示：${warnings[0]}`)
      } else {
        toast.success(summary)
      }
      setSelectedIds(new Set())
      await loadProfiles()
    } catch (error: any) {
      if (portableSessionPassword) {
        setPortableSessionPasswordError(error?.message || '导入登录态失败')
      }
      toast.error(error?.message || '导入实例失败')
    } finally {
      setProfilePackageBusy(false)
    }
  }

  const handleImportProfiles = async () => {
    if (profilePackageBusy) return
    setProfilePackageBusy(true)
    try {
      const preview = await prepareBrowserProfilePackageImport()
      if (preview.cancelled) {
        setProfilePackageBusy(false)
        return
      }
      setProfilePackageBusy(false)
      setProfileImportPreview(preview)
      return
    } catch (error: any) {
      toast.error(error?.message || '导入实例失败')
      setProfilePackageBusy(false)
    }
  }

  const closePortableSessionPasswordModal = () => {
    if (profilePackageBusy) return
    setPortableSessionPasswordMode(null)
    setPortableSessionPasswordError('')
    setPendingProfileExportIds([])
    setPendingProfileImport(null)
    setProfilePackageBusy(false)
  }

  const confirmPortableSessionPassword = (password: string) => {
    if (portableSessionPasswordMode === 'export') {
      void executeProfileExport(password)
      return
    }
    if (portableSessionPasswordMode === 'import' && pendingProfileImport) {
      void executeProfileImport(pendingProfileImport.zipPath, pendingProfileImport.actions, true, password)
    }
  }

  const notifyRunningProfilesCannotBeDeleted = (profileIds: string[]) => {
    if (!profileIds.some(profileId => profiles.find(profile => profile.profileId === profileId)?.running)) return false
    toast.warning('请先停止实例再删除')
    return true
  }

  const openDeleteConfirm = (profileId: string) => {
    const profile = profiles.find(item => item.profileId === profileId)
    if (notifyRunningProfilesCannotBeDeleted([profileId])) return
    setDeleteConfirm({
      open: true,
      mode: 'single',
      profileId,
      profileName: profile?.profileName,
      count: 1,
    })
  }

  const loadTrashProfiles = async () => {
    setTrashLoading(true)
    try {
      setTrashProfiles(await fetchBrowserProfileTrash())
    } catch (error: any) {
      toast.error(error?.message || '加载回收站失败')
    } finally {
      setTrashLoading(false)
    }
  }

  const openTrashModal = () => {
    setTrashModalOpen(true)
    void loadTrashProfiles()
  }

  const handleRestoreProfile = async (profileId: string) => {
    setRestoringId(profileId)
    try {
      await restoreBrowserProfile(profileId)
      toast.success('实例已恢复')
      await loadTrashProfiles()
      await loadProfiles()
    } catch (error: any) {
      toast.error(error?.message || '恢复失败')
    } finally {
      setRestoringId('')
    }
  }

  const handleConfirmPermanentDelete = async () => {
    const profile = permanentDeleteConfirm.profile
    if (!profile) return
    setPermanentlyDeletingId(profile.profileId)
    try {
      await permanentlyDeleteBrowserProfile(profile.profileId)
      toast.success('实例已彻底删除')
      setPermanentDeleteConfirm({ open: false, profile: null })
      await loadTrashProfiles()
    } catch (error: any) {
      toast.error(error?.message || '彻底删除失败')
    } finally {
      setPermanentlyDeletingId('')
    }
  }

  const openBatchDeleteConfirm = () => {
    const ids = Array.from(selectedIds)
    if (ids.length === 0) return
    if (notifyRunningProfilesCannotBeDeleted(ids)) return
    setDeleteConfirm({ open: true, mode: 'batch', count: ids.length })
  }

  const closeDeleteConfirm = () => {
    if (batchLoading) return
    setDeleteConfirm({ open: false, mode: 'single', count: 0 })
  }

  const handleConfirmDelete = async () => {
    const ids = deleteConfirm.mode === 'batch'
      ? Array.from(selectedIds)
      : deleteConfirm.profileId ? [deleteConfirm.profileId] : []
    if (ids.length === 0) return
    if (notifyRunningProfilesCannotBeDeleted(ids)) return
    setBatchLoading(true)
    try {
      for (const id of ids) {
        await deleteBrowserProfile(id)
      }
      setSelectedIds(prev => {
        const next = new Set(prev)
        ids.forEach(id => next.delete(id))
        return next
      })
      toast.success(ids.length > 1 ? `已删除 ${ids.length} 个实例` : '配置已删除')
      setDeleteConfirm({ open: false, mode: 'single', count: 0 })
      loadProfiles()
    } catch (error: any) {
      toast.error(error?.message || '删除失败')
    } finally {
      setBatchLoading(false)
    }
  }

  const handleCopy = async (profileId: string) => {
    if (!copyModal.profile) return
    setCopying(true)
    try {
      await copyBrowserProfile(profileId, copyName.trim(), copyOptions)
      toast.success('实例已复制')
      closeCopyModal()
      loadProfiles()
    } catch (error: any) {
      setOpError(typeof error === 'string' ? error : error?.message || '复制失败')
    } finally {
      setCopying(false)
    }
  }

  const copyConfirmDisabled =
    !copyName.trim() || !isBrowserProfileCopyOptionsValid(copyOptions)

  const saveProfileProxy = async (profile: BrowserProfile, proxy: BrowserProxy) => {
    try {
      const updated = await updateBrowserProfile(profile.profileId, {
        profileName: profile.profileName,
        userDataDir: profile.userDataDir,
        coreId: profile.coreId,
        fingerprintArgs: profile.fingerprintArgs,
        // 仅动态实例需要保留模式,避免快速切换被解析为固定代理;固定/本地实例沿用原有推断(选择池代理即转为固定)。
        proxyMode: profile.proxyMode === 'dynamic' ? profile.proxyMode : undefined,
        proxyGroupName: profile.proxyMode === 'dynamic' ? profile.proxyGroupName : undefined,
        proxyId: proxy.proxyId,
        proxyConfig: '',
        memoryLimitMb: profile.memoryLimitMb || 0,
        launchArgs: profile.launchArgs,
        tags: profile.tags,
        keywords: profile.keywords || [],
        groupId: profile.groupId || '',
      })
      mergeProfileState(updated || { ...profile, proxyId: proxy.proxyId, proxyConfig: '' })
      toast.success('代理已切换')
    } catch (error: any) {
      toast.error(error?.message || '切换代理失败')
    }
  }

  const handleProxyDeletedFromPicker = (deletedProxyId: string, nextProxies: BrowserProxy[]) => {
    updateProxiesState(nextProxies)
    if (!proxyPickerProfile || proxyPickerProfile.proxyId !== deletedProxyId) return
    // 不再自动回退直连：直连会暴露真实 IP。保留绑定，由用户显式重新选择代理。
    toast.error('该实例绑定的代理已被删除，请重新选择代理（不会自动改为直连）')
  }


  return (
    <div className="min-h-full space-y-3 animate-fade-in">
      <BrowserListHeader
        profileCount={profiles.length}
        filteredProfileCount={filteredProfiles.length}
        runningCount={runningCount}
        headerCollapsed={headerCollapsed}
        viewMode={viewMode}
        proxies={proxies}
        cores={cores}
        groups={groups}
        allTags={allTags}
        filters={filters}
        onFiltersChange={setFilters}
        onToggleHeaderCollapsed={() => setHeaderCollapsed((prev) => !prev)}
        onRefresh={() => { void loadProfiles() }}
        onOpenSettings={handleOpenSettings}
        onOpenTrash={openTrashModal}
        onImportProfiles={handleImportProfiles}
        importingProfiles={profilePackageBusy}
        onViewModeChange={setViewMode}
      />

      {/* 批量操作工具栏 */}
      <BatchToolbar
        selectedCount={selectedIds.size}
        totalCount={filteredProfiles.length}
        onSelectAll={handleSelectAll}
        onDeselectAll={handleDeselectAll}
        onBatchStart={handleBatchStart}
        onBatchStop={handleBatchStop}
        onBatchExport={handleBatchExport}
        onBatchDelete={openBatchDeleteConfirm}
        batchLoading={batchLoading}
        exporting={profilePackageBusy}
      />

      <BrowserProfilesPanel
        loading={loading}
        viewMode={viewMode}
        profiles={filteredProfiles}
        proxies={proxies}
        virtualGroups={proxyVirtualGroups}
        selectedIds={selectedIds}
        resolveProfileCore={resolveProfileCore}
        getProfileCoreLabel={getProfileCoreLabel}
        getProfileStatus={getProfileStatus}
        isProfileStarting={isProfileStarting}
        isProfileStopping={isProfileStopping}
        isProfileBusy={isProfileBusy}
        onToggleSelect={toggleSelect}
        onSelectAll={handleSelectAll}
        onDeselectAll={handleDeselectAll}
        onRefreshProfiles={() => { void loadProfiles() }}
        onStart={(profileId) => { void handleStart(profileId) }}
        onStop={(profileId) => { void handleStop(profileId) }}
        onRestart={(profileId) => { void handleRestart(profileId) }}
        onOpenKeywords={openKwModal}
        onOpenExtensions={openExtensionModal}
        onOpenDataDir={(profile) => { void handleOpenUserDataDir(profile) }}
        onExport={(profile) => { void handleExportProfile(profile) }}
        onOpenCopy={openCopyModal}
        onOpenProxyPicker={setProxyPickerProfile}
        onDelete={openDeleteConfirm}
      />

      <ProxyPickerModal
        open={!!proxyPickerProfile}
        currentProxyId={proxyPickerProfile?.proxyId || directProxyID}
        title={proxyPickerProfile ? `切换代理：${proxyPickerProfile.profileName}` : '切换代理'}
        showVirtualGroups
        onSelect={(proxy) => {
          if (proxyPickerProfile) {
            void saveProfileProxy(proxyPickerProfile, proxy)
          }
        }}
        onProxyListUpdated={updateProxiesState}
        onProxyDeleted={handleProxyDeletedFromPicker}
        onClose={() => setProxyPickerProfile(null)}
      />

      <ProfileExtensionModal
        open={extensionModal.open}
        profile={extensionModal.profile}
        onClose={closeExtensionModal}
      />

      <BrowserListSettingsModal
        open={settingsModalOpen}
        settings={settings}
        fingerprintText={fingerprintText}
        launchText={launchText}
        startUrlsText={startUrlsText}
        savingSettings={savingSettings}
        cores={cores}
        onClose={() => setSettingsModalOpen(false)}
        onSave={handleSaveSettings}
        onSettingsChange={(patch) => setSettings((prev) => ({ ...prev, ...patch }))}
        onFingerprintTextChange={setFingerprintText}
        onLaunchTextChange={setLaunchText}
        onStartUrlsTextChange={setStartUrlsText}
        onAddCore={() => handleOpenCoreModal()}
        onEditCore={handleOpenCoreModal}
        onDeleteCore={handleDeleteCore}
        onSetDefaultCore={handleSetDefaultCore}
      />

      <BrowserCoreEditorModal
        open={coreModalOpen}
        coreForm={coreForm}
        coreValidation={coreValidation}
        savingCore={savingCore}
        onClose={() => setCoreModalOpen(false)}
        onSave={handleSaveCore}
        onValidate={handleValidateCorePath}
        onCoreFormChange={(patch) => {
          setCoreForm((prev) => ({ ...prev, ...patch }))
          if (Object.prototype.hasOwnProperty.call(patch, 'corePath')) {
            setCoreValidation(null)
          }
        }}
      />

      <BrowserListDialogs
        proxyErrorModal={proxyErrorModal}
        pendingStartId={pendingStartId}
        proxyErrorMsg={proxyErrorMsg}
        onCloseProxyError={() => {
          setProxyErrorModal(false)
          setPendingStartId(null)
        }}
        onStartDirect={() => {
          if (pendingStartId) {
            void handleStartDirect(pendingStartId)
          }
        }}
        startingDirect={pendingStartId ? startingIds.has(pendingStartId) : false}
        kwModal={kwModal}
        onCloseKeywords={closeKwModal}
        onKeywordsSaved={(keywords) => {
          updateProfilesState(prev => prev.map(p =>
            p.profileId === kwModal.profile!.profileId ? { ...p, keywords } : p
          ))
        }}
        copyModal={copyModal}
        copyName={copyName}
        copyOptions={copyOptions}
        onCopyNameChange={setCopyName}
        onCopyOptionsChange={setCopyOptions}
        onCloseCopy={closeCopyModal}
        onConfirmCopy={() => copyModal.profile && handleCopy(copyModal.profile.profileId)}
        copyConfirmDisabled={copyConfirmDisabled}
        copying={copying}
        deleteConfirm={deleteConfirm}
        deleting={batchLoading}
        onCloseDeleteConfirm={closeDeleteConfirm}
        onConfirmDelete={() => { void handleConfirmDelete() }}
        trashModalOpen={trashModalOpen}
        trashProfiles={trashProfiles}
        trashLoading={trashLoading}
        restoringId={restoringId}
        permanentlyDeletingId={permanentlyDeletingId}
        permanentDeleteConfirm={permanentDeleteConfirm}
        onCloseTrash={() => setTrashModalOpen(false)}
        onRestoreProfile={(profileId) => { void handleRestoreProfile(profileId) }}
        onOpenPermanentDelete={(profile) => setPermanentDeleteConfirm({ open: true, profile })}
        onClosePermanentDelete={() => setPermanentDeleteConfirm({ open: false, profile: null })}
        onConfirmPermanentDelete={() => { void handleConfirmPermanentDelete() }}
        opError={opError}
        onCloseOpError={() => setOpError('')}
        profileImportPreview={profileImportPreview}
        profileImportBusy={profilePackageBusy}
        onCloseProfileImport={() => {
          setProfileImportPreview(null)
          setProfilePackageBusy(false)
        }}
        onConfirmProfileImport={(actions) => {
          if (profileImportPreview) {
            if (profileImportPreview.portableSessionAvailable) {
              setPendingProfileImport({ zipPath: profileImportPreview.zipPath, actions, portableSessionEncrypted: profileImportPreview.portableSessionEncrypted })
              setPortableSessionPasswordError('')
              setProfileImportPreview(null)
              setPortableSessionPasswordMode('import')
              return
            }
            void executeProfileImport(profileImportPreview.zipPath, actions, true)
          }
        }}
      />
      <ProfilePackagePasswordModal
        open={portableSessionPasswordMode !== null}
        mode={portableSessionPasswordMode || 'export'}
        busy={profilePackageBusy}
        error={portableSessionPasswordError}
        plainSession={portableSessionPasswordMode === 'import' && pendingProfileImport?.portableSessionEncrypted === false}
        onClose={closePortableSessionPasswordModal}
        onConfirm={confirmPortableSessionPassword}
        onSkip={portableSessionPasswordMode === 'export'
          ? skipPortableSessionPassword
          : (pendingProfileImport?.portableSessionEncrypted === false
            ? () => {
              const pending = pendingProfileImport
              setPendingProfileImport(null)
              setPortableSessionPasswordMode(null)
              setPortableSessionPasswordError('')
              if (pending) void executeProfileImport(pending.zipPath, pending.actions, true, '')
            }
            : undefined)}
        onExportPlain={portableSessionPasswordMode === 'export' ? exportPlainPortableSession : undefined}
      />
    </div>
  )
}
