import type { Dispatch, SetStateAction } from 'react'
import { useState } from 'react'
import { Button, FormItem, Input, Modal, toast } from '../../../../shared/components'
import { BrowserOpenURL } from '../../../../wailsjs/runtime/runtime'
import type { BrowserProxy } from '../../types'
import type { CoreDownloadChannelInfo, CoreReleaseTagInfo } from '../../api/cores'
import type { CoreDownloadForm, CoreDownloadProgress } from '../coreManagement.types'
import { FINGERPRINT_CHROMIUM_RELEASES_URL } from './coreDownloadRecommendation'

interface CoreDownloadModalProps {
  open: boolean
  form: CoreDownloadForm
  progress: CoreDownloadProgress | null
  channels: CoreDownloadChannelInfo[]
  releaseTags: CoreReleaseTagInfo[]
  targetLabel: string
  tagsLoading: boolean
  tagsError: string
  proxies: BrowserProxy[]
  setForm: Dispatch<SetStateAction<CoreDownloadForm>>
  setProgress: Dispatch<SetStateAction<CoreDownloadProgress | null>>
  onSelectChannel: (channelUrl: string) => void
  onSelectTag: (tag: CoreReleaseTagInfo) => void
  onProxyChange: (proxyMode: string, proxyId: string) => void
  onRefreshTags: () => void
  onAddChannel: (channel: CoreDownloadChannelInfo) => void
  onClose: () => void
  onStart: () => void
}

const CUSTOM_CHANNEL_VALUE = '__custom__'

export function CoreDownloadModal({
  open,
  form,
  progress,
  channels,
  releaseTags,
  targetLabel,
  tagsLoading,
  tagsError,
  proxies,
  setForm,
  setProgress,
  onSelectChannel,
  onSelectTag,
  onProxyChange,
  onRefreshTags,
  onAddChannel,
  onClose,
  onStart,
}: CoreDownloadModalProps) {
  const downloading = progress !== null && progress.phase !== 'error'
  const isRedownload = form.mode === 'redownload'
  const [addingChannel, setAddingChannel] = useState(false)
  const [customChannelUrl, setCustomChannelUrl] = useState('')

  const matchedChannel = channels.find(c => c.releasesUrl === form.channelUrl)
  const isCustomChannel = !matchedChannel && form.channelUrl !== ''
  const channelSelectValue = matchedChannel ? form.channelUrl : isCustomChannel ? form.channelUrl : CUSTOM_CHANNEL_VALUE
  const releasesUrl = matchedChannel?.releasesUrl || form.channelUrl || FINGERPRINT_CHROMIUM_RELEASES_URL

  const handleClose = () => {
    if (progress && progress.phase !== 'done' && progress.phase !== 'error') {
      toast.warning('正在下载中，请稍候...')
      return
    }
    onClose()
    setProgress(null)
  }

  const submitCustomChannel = () => {
    const raw = customChannelUrl.trim()
    if (!raw) {
      toast.error('请输入渠道 Release 地址')
      return
    }
    const normalized = raw.includes('://') ? raw : `https://github.com/${raw.replace(/\/releases\/?$/, '')}/releases`
    const repoPart = normalized.replace(/^https?:\/\/github\.com\//i, '').replace(/\/releases\/?$/, '')
    const channel: CoreDownloadChannelInfo = {
      id: `custom-${repoPart.replace(/\//g, '-')}`,
      name: repoPart,
      releasesUrl: normalized,
      repo: repoPart,
      isDefault: false,
    }
    onAddChannel(channel)
    setCustomChannelUrl('')
    setAddingChannel(false)
    onSelectChannel(normalized)
  }

  return (
    <Modal
      open={open}
      onClose={handleClose}
      title={isRedownload ? '重新下载内核' : '下载内核'}
      width="520px"
      footer={
        <>
          <Button variant="secondary" onClick={handleClose} disabled={downloading}>取消</Button>
          <Button onClick={onStart} loading={downloading} disabled={!form.url.trim()}>{isRedownload ? '开始重新下载' : '开始下载'}</Button>
        </>
      }
    >
      <div className="space-y-4">
        <FormItem label="内核名称" required>
          <Input
            value={form.name}
            onChange={e => setForm(prev => ({ ...prev, name: e.target.value }))}
            placeholder={releaseTags[0]?.namePlaceholder || '例如: chrome-148'}
            disabled={progress !== null || isRedownload}
          />
          {!isRedownload && (
            <p className="text-xs text-[var(--color-text-muted)] mt-1">该名称将同时作为数据存放的子文件夹名。</p>
          )}
        </FormItem>

        {isRedownload && (
          <div className="rounded-lg border border-[var(--color-warning)]/40 bg-[var(--color-warning)]/10 p-3 text-xs leading-5 text-[var(--color-warning)]">
            重新下载会在校验新压缩包可用后替换当前内核目录；替换失败会自动恢复旧目录。正在使用该内核的实例请先停止。
          </div>
        )}

        <FormItem label="下载渠道" required>
          <select
            value={channelSelectValue}
            onChange={e => {
              const value = e.target.value
              if (value === CUSTOM_CHANNEL_VALUE) {
                setAddingChannel(true)
                return
              }
              setAddingChannel(false)
              onSelectChannel(value)
            }}
            className="w-full h-9 px-3 rounded-md border border-[var(--color-border-default)] bg-[var(--color-bg-primary)] text-[var(--color-text-primary)] text-sm focus:outline-none focus:ring-1 focus:ring-[var(--color-accent)] focus:border-[var(--color-accent)]"
            disabled={progress !== null}
          >
            {channels.map(channel => (
              <option key={channel.id} value={channel.releasesUrl}>
                {channel.name}{channel.isDefault ? '（默认）' : ''}
              </option>
            ))}
            {isCustomChannel && <option value={form.channelUrl}>{form.channelUrl}</option>}
            <option value={CUSTOM_CHANNEL_VALUE}>+ 自定义渠道...</option>
          </select>
          <div className="text-xs text-[var(--color-text-muted)] mt-2 flex items-center justify-between gap-3 bg-[var(--color-bg-muted)] p-2 rounded">
            <span className="min-w-0 truncate">{targetLabel ? `已按 ${targetLabel} 匹配资产` : '选择渠道后自动扫描版本'}</span>
            <button
              type="button"
              onClick={() => BrowserOpenURL(releasesUrl)}
              className="shrink-0 text-[var(--color-accent)] hover:underline cursor-pointer font-medium"
            >
              打开 Releases
            </button>
          </div>
          {(addingChannel || isCustomChannel) && (
            <div className="mt-2 flex gap-2">
              <Input
                value={customChannelUrl}
                onChange={e => setCustomChannelUrl(e.target.value)}
                placeholder="https://github.com/owner/repo/releases"
                disabled={progress !== null}
                onKeyDown={e => { if (e.key === 'Enter') submitCustomChannel() }}
              />
              <Button variant="secondary" size="sm" onClick={submitCustomChannel} disabled={progress !== null}>添加并扫描</Button>
            </div>
          )}
        </FormItem>

        <FormItem label="版本（Tag）" required>
          <select
            value={form.releaseTag}
            onChange={e => {
              const tag = releaseTags.find(item => item.tag === e.target.value)
              if (tag) onSelectTag(tag)
            }}
            className="w-full h-9 px-3 rounded-md border border-[var(--color-border-default)] bg-[var(--color-bg-primary)] text-[var(--color-text-primary)] text-sm focus:outline-none focus:ring-1 focus:ring-[var(--color-accent)] focus:border-[var(--color-accent)]"
            disabled={progress !== null || tagsLoading || releaseTags.length === 0}
          >
            {tagsLoading && <option value="">正在扫描渠道版本...</option>}
            {!tagsLoading && releaseTags.length === 0 && <option value="">{tagsError || '当前渠道未找到可用版本'}</option>}
            {!tagsLoading && releaseTags.map(tag => (
              <option key={tag.tag} value={tag.tag}>
                {tag.tag}{tag.prerelease ? ' (预发布)' : ''} — {tag.assetName}
              </option>
            ))}
          </select>
          <div className="text-xs text-[var(--color-text-muted)] mt-2 flex items-center justify-between gap-3 bg-[var(--color-bg-muted)] p-2 rounded">
            <span className="min-w-0 truncate">
              {tagsError
                ? tagsError
                : tagsLoading
                  ? '正在扫描渠道 tag...'
                  : releaseTags.length > 0
                    ? `共扫描到 ${releaseTags.length} 个可用版本`
                    : '未获取到版本'}
            </span>
            <button
              type="button"
              onClick={onRefreshTags}
              className="shrink-0 text-[var(--color-accent)] hover:underline cursor-pointer font-medium"
              disabled={progress !== null || tagsLoading}
            >
              重新扫描
            </button>
          </div>
        </FormItem>

        <FormItem label="下载地址" required>
          <Input
            value={form.url}
            onChange={e => setForm(prev => ({ ...prev, url: e.target.value }))}
            placeholder={tagsLoading ? '正在匹配当前版本下载地址...' : 'https://github.com/.../chromium.zip'}
            disabled={progress !== null}
          />
        </FormItem>

        <FormItem label="下载代理设置">
          <select
            value={form.proxyMode}
            onChange={e => {
              const mode = e.target.value
              const proxyId = mode === 'custom' && proxies.length > 0 ? proxies[0].proxyId : ''
              setForm(prev => ({ ...prev, proxyMode: mode, proxyId }))
              onProxyChange(mode, proxyId)
            }}
            className="w-full h-9 px-3 rounded-md border border-[var(--color-border-default)] bg-[var(--color-bg-primary)] text-[var(--color-text-primary)] text-sm focus:outline-none focus:ring-1 focus:ring-[var(--color-accent)] focus:border-[var(--color-accent)]"
            disabled={progress !== null}
          >
            <option value="system">跟随系统全局代理</option>
            <option value="direct">直连模式 (不使用代理)</option>
            {proxies.length > 0 && <option value="custom">指定应用代理配置...</option>}
          </select>
        </FormItem>

        {form.proxyMode === 'custom' && (
          <FormItem label="选择代理池节点" required>
            <select
              value={form.proxyId}
              onChange={e => {
                const proxyId = e.target.value
                setForm(prev => ({ ...prev, proxyId }))
                onProxyChange(form.proxyMode, proxyId)
              }}
              className="w-full h-9 px-3 rounded-md border border-[var(--color-border-default)] bg-[var(--color-bg-primary)] text-[var(--color-text-primary)] text-sm focus:outline-none focus:ring-1 focus:ring-[var(--color-accent)] focus:border-[var(--color-accent)]"
              disabled={progress !== null}
            >
              {proxies.map(proxy => (
                <option key={proxy.proxyId} value={proxy.proxyId}>
                  {proxy.proxyName} ({proxy.proxyConfig})
                </option>
              ))}
            </select>
          </FormItem>
        )}

        {progress && (
          <div className="mt-4 p-4 border border-[var(--color-border-default)] rounded-lg bg-[var(--color-bg-secondary)]">
            <div className="flex justify-between text-sm mb-2">
              <span className="font-medium text-[var(--color-text-primary)]">{progress.message}</span>
              <span className="text-[var(--color-text-muted)]">{progress.progress}%</span>
            </div>
            <div className="w-full bg-[var(--color-bg-surface)] rounded-full h-2 overflow-hidden border border-[var(--color-border-muted)]">
              <div
                className="bg-[var(--color-accent)] h-2 rounded-full transition-all duration-300"
                style={{ width: `${Math.max(0, Math.min(100, progress.progress))}%` }}
              />
            </div>
          </div>
        )}
      </div>
    </Modal>
  )
}
