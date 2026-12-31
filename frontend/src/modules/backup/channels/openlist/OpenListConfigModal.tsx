import { useEffect, useMemo, useState } from 'react'
import { CheckCircle2, Eye, EyeOff, Settings2, XCircle } from 'lucide-react'

import { Button, FormItem, Input, Modal, toast } from '../../../../shared/components'
import { NotificationMessage } from '../../../../shared/notifications/NotificationMessage'
import { OpenListAuthModeDropdown } from './OpenListAuthModeDropdown'
import {
  defaultOpenListSettings,
  fetchOpenListSettings,
  revealOpenListToken,
  saveOpenListSettings,
  testOpenListConnection,
} from './api'
import type { OpenListAuthMode, OpenListConnection, OpenListDraft, OpenListSettings } from './api'

interface OpenListConfigModalProps {
  open: boolean
  onClose: () => void
  onConfigured?: (connection: OpenListConnection) => void
  onBusyChange?: (busy: boolean) => void
}

type OpenListField = keyof OpenListDraft
type OpenListFieldErrors = Partial<Record<OpenListField, string>>
type OpenListTestResult = { status: 'success' | 'error'; message: string }
type OpenListBusy = 'none' | 'load' | 'test' | 'save'

const emptyDraft: OpenListDraft = {
  baseURL: '',
  remotePath: defaultOpenListSettings.remotePath,
  authMode: defaultOpenListSettings.authMode,
  username: '',
  password: '',
  token: '',
  uploadRateLimitMBps: String(defaultOpenListSettings.uploadRateLimitMBps),
}

interface OpenListExample {
  id: string
  label: string
  baseURL: string
  authMode: OpenListAuthMode
  username: string
  remotePath: string
  fields: { label: string; value: string }[]
  note?: string
}

const openListExamples: OpenListExample[] = [
  {
    id: 'openlist',
    label: '标准 OpenList',
    baseURL: 'http://127.0.0.1:5244/dav',
    authMode: 'basic',
    username: '',
    remotePath: 'ant-chrome/backups',
    fields: [
      { label: 'WebDAV 地址', value: 'http://<服务器>:5244/dav，必须带 /dav 路径，不能只填首页' },
      { label: '认证方式', value: '用户名/密码；若服务端设置了全局 Token，可改用 Token' },
      { label: '用户名 / 密码', value: 'OpenList 的 WebDAV 账号与密码' },
      { label: '远程目录', value: 'ant-chrome/backups（留空表示根目录）' },
    ],
  },
  {
    id: 'antcopy',
    label: 'AntCopy 虚拟盘',
    baseURL: 'https://copy.antblack.de/dav/<映射ID>/',
    authMode: 'basic',
    username: 'ant.copy',
    remotePath: '/',
    fields: [
      { label: 'WebDAV 地址', value: '取「WebDAV」标签页的 https://copy.antblack.de/dav/<映射ID>/，不要用「OpenList」标签页的 https://copy.antblack.de/' },
      { label: '认证方式', value: '用户名/密码' },
      { label: '用户名', value: 'ant.copy' },
      { label: '密码', value: 'AntCopy 弹窗里的「挂载 Token」整段复制粘贴' },
      { label: '远程目录', value: '/' },
    ],
    note: 'Ant Browser 备份走 WebDAV，对应 AntCopy 的「WebDAV」标签页；「OpenList」标签页地址是给 rclone 用的。',
  },
  {
    id: 'webdav',
    label: '其它 WebDAV',
    baseURL: 'https://<服务地址>/dav/',
    authMode: 'basic',
    username: '',
    remotePath: 'ant-chrome/backups',
    fields: [
      { label: 'WebDAV 地址', value: '服务商提供的完整 WebDAV 地址（含路径，不能只填域名）' },
      { label: '认证方式', value: '用户名/密码，部分网盘需使用「应用密码」' },
      { label: '用户名 / 密码', value: '网盘账号与密码 / 应用密码' },
      { label: '远程目录', value: 'ant-chrome/backups' },
    ],
  },
]

function validateConnection(draft: OpenListDraft, settings: OpenListSettings): OpenListFieldErrors {
	const errors: OpenListFieldErrors = {}
	const baseURL = draft.baseURL.trim()

  if (!baseURL) {
    errors.baseURL = '请输入 WebDAV 地址'
  } else {
    try {
      const parsed = new URL(baseURL)
      if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
        errors.baseURL = '地址必须使用 http 或 https'
      } else if (!parsed.hostname) {
        errors.baseURL = '地址缺少主机名'
      } else if (parsed.search || parsed.hash) {
        errors.baseURL = '地址不能包含查询参数或片段'
      } else if (!parsed.pathname || parsed.pathname.replace(/\/+$/, '') === '') {
        errors.baseURL = '不能填写 OpenList 站点首页，请填写完整 WebDAV 地址（通常以 /dav 结尾）'
      }
    } catch {
      errors.baseURL = '请输入有效的 WebDAV 地址'
    }
  }

	const remotePath = draft.remotePath.trim().replace(/\\/g, '/')
  if (remotePath.split('/').some(segment => segment.trim() === '..')) {
    errors.remotePath = '远程目录不能包含 ..'
  }

	if (draft.authMode === 'basic') {
		if (!draft.username.trim()) {
			errors.username = '请输入 WebDAV 用户名'
		}
		if (!draft.password && !settings.passwordConfigured) {
			errors.password = '请输入 WebDAV 密码'
		}
	} else if (!draft.token.trim() && !settings.tokenConfigured) {
		errors.token = '请输入 OpenList 服务端全局 Token'
	}

  const uploadRateLimit = draft.uploadRateLimitMBps.trim()
  if (!/^\d+$/.test(uploadRateLimit)) {
    errors.uploadRateLimitMBps = '请输入非负整数，0 表示不限速'
  } else if (Number(uploadRateLimit) > 1048576) {
    errors.uploadRateLimitMBps = '上传限速不能超过 1048576 MB/s'
  }

  return errors
}

function errorMessage(error: unknown, fallback: string) {
  if (error && typeof error === 'object' && 'message' in error && typeof error.message === 'string') {
    return error.message
  }
  return fallback
}

export function OpenListConfigModal({ open, onClose, onConfigured, onBusyChange }: OpenListConfigModalProps) {
	const [draft, setDraft] = useState<OpenListDraft>(emptyDraft)
	const [settings, setSettings] = useState<OpenListSettings>(defaultOpenListSettings)
	const [busy, setBusy] = useState<OpenListBusy>('none')
	const [error, setError] = useState('')
  const [fieldErrors, setFieldErrors] = useState<OpenListFieldErrors>({})
	const [testResult, setTestResult] = useState<OpenListTestResult | null>(null)
  const [tokenVisible, setTokenVisible] = useState(false)
  const [passwordVisible, setPasswordVisible] = useState(false)
  const [revealingToken, setRevealingToken] = useState(false)
  const [activeExampleId, setActiveExampleId] = useState(openListExamples[0].id)
  const activeExample = openListExamples.find(item => item.id === activeExampleId) ?? openListExamples[0]

  const applyExample = (example: OpenListExample) => {
    setDraft(current => ({
      ...current,
      baseURL: example.baseURL,
      authMode: example.authMode,
      username: example.username,
      remotePath: example.remotePath,
      password: '',
      token: '',
    }))
    setError('')
    setFieldErrors({})
    setTestResult(null)
  }

	useEffect(() => {
		if (!open) return
		let active = true
		setBusy('load')
		setError('')
		setFieldErrors({})
    setTestResult(null)
    setTokenVisible(false)
    setPasswordVisible(false)
    setRevealingToken(false)
		void fetchOpenListSettings()
			.then(next => {
				if (!active) return
				setSettings(next)
				setDraft({
					baseURL: next.baseURL,
					remotePath: next.remotePath,
					authMode: next.authMode,
					username: next.username,
					password: '',
					token: '',
					uploadRateLimitMBps: String(next.uploadRateLimitMBps),
				})
			})
			.catch(loadError => {
				if (active) setError(errorMessage(loadError, '读取 OpenList 配置失败'))
			})
			.finally(() => {
				if (active) setBusy('none')
			})
		return () => {
			active = false
		}
	}, [open])

  useEffect(() => {
    onBusyChange?.(busy !== 'none')
    return () => onBusyChange?.(false)
  }, [busy, onBusyChange])

	const normalizedDraft = useMemo(() => ({
		...draft,
		baseURL: draft.baseURL.trim(),
		remotePath: draft.remotePath.trim(),
		username: draft.username.trim(),
		token: draft.token.trim(),
		uploadRateLimitMBps: draft.uploadRateLimitMBps.trim(),
	}), [draft])

	const updateDraft = <K extends OpenListField>(key: K, value: OpenListDraft[K]) => {
		setDraft(current => ({ ...current, [key]: value }))
    setError('')
    setFieldErrors({})
    setTestResult(null)
  }

	const validate = () => {
		const nextErrors = validateConnection(normalizedDraft, settings)
    if (Object.keys(nextErrors).length === 0) return true
    setFieldErrors(nextErrors)
    setError('')
    setTestResult(null)
    return false
	}

  const toggleTokenVisibility = async () => {
    if (tokenVisible) {
      setTokenVisible(false)
      return
    }

    if (draft.token || !settings.tokenConfigured) {
      setTokenVisible(true)
      return
    }

    setRevealingToken(true)
    setError('')
    try {
      const token = await revealOpenListToken()
      setDraft(current => ({ ...current, token }))
      setTokenVisible(true)
    } catch (revealError) {
      const message = errorMessage(revealError, '显示 OpenList Token 失败')
      setError(message)
      toast.error(message)
    } finally {
      setRevealingToken(false)
    }
  }

  const handleTestConnection = async () => {
    if (!validate()) return

    setBusy('test')
    setError('')
    setTestResult(null)
	try {
		await testOpenListConnection(normalizedDraft)
		setTestResult({ status: 'success', message: '连接测试成功，远程目录可访问' })
      toast.success('OpenList 连接测试成功')
    } catch (testError) {
      const message = errorMessage(testError, 'OpenList 连接测试失败')
      setTestResult({ status: 'error', message })
      toast.error(message)
    } finally {
      setBusy('none')
    }
  }

  const handleSave = async () => {
    if (!validate()) return

    setBusy('save')
    setError('')
    try {
      const next = await saveOpenListSettings(normalizedDraft)
      setSettings(next)
      onConfigured?.({ baseURL: next.baseURL, remotePath: next.remotePath, authMode: next.authMode, username: next.username })
      toast.success('OpenList 配置已保存')
      onClose()
    } catch (saveError) {
      const message = errorMessage(saveError, 'OpenList 配置保存失败')
      setError(message)
      toast.error(message)
    } finally {
      setBusy('none')
    }
  }

  const canClose = busy === 'none' && !revealingToken

  return (
    <Modal
      open={open}
      onClose={() => {
        if (canClose) onClose()
      }}
      title="OpenList 配置"
      width="520px"
      closable={canClose}
      footer={(
        <div className="flex w-full flex-wrap justify-end gap-2">
          <Button variant="secondary" onClick={onClose} disabled={!canClose}>取消</Button>
          <Button variant="secondary" onClick={() => { void handleTestConnection() }} loading={busy === 'test'} disabled={busy !== 'none'}>
            <Settings2 className="h-4 w-4" />
            测试连接
          </Button>
		<Button onClick={() => { void handleSave() }} loading={busy === 'save'} disabled={busy !== 'none'}>
            <Settings2 className="h-4 w-4" />
            保存配置
          </Button>
        </div>
      )}
    >
	  {busy === 'load' ? (
	    <div className="flex h-32 items-center justify-center text-sm text-[var(--color-text-muted)]">读取 OpenList 配置中...</div>
	  ) : (
	    <div
	      className="space-y-4"
	      onKeyDown={event => {
	        if (event.key !== 'Enter' || !canClose) return
	        event.preventDefault()
	        void handleSave()
	      }}
	    >
        <div
          className="rounded-lg border border-[var(--color-border-default)] bg-[var(--color-bg-muted)]/40"
          onKeyDown={event => {
            if (event.key === 'Enter') event.stopPropagation()
          }}
        >
          <div className="admin-tabs px-2" role="tablist" aria-label="接入示例来源">
            {openListExamples.map(example => {
              const isActive = example.id === activeExample.id
              return (
                <button
                  key={example.id}
                  type="button"
                  role="tab"
                  aria-selected={isActive}
                  onClick={() => setActiveExampleId(example.id)}
                  className={`admin-tab ${isActive ? 'is-active' : ''}`}
                >
                  {example.label}
                </button>
              )
            })}
          </div>
          <div className="space-y-2 px-3 py-3 text-xs">
            <div className="space-y-1.5">
              {activeExample.fields.map(field => (
                <div key={field.label} className="flex gap-2 leading-5">
                  <span className="w-24 shrink-0 font-medium text-[var(--color-text-secondary)]">{field.label}</span>
                  <span className="min-w-0 flex-1 break-all text-[var(--color-text-primary)]">{field.value}</span>
                </div>
              ))}
            </div>
            {activeExample.note && (
              <p className="text-[var(--color-text-muted)] leading-5">{activeExample.note}</p>
            )}
            <div className="flex justify-end pt-1">
              <button
                type="button"
                disabled={!canClose}
                onClick={() => applyExample(activeExample)}
                className="text-xs font-medium text-[var(--color-accent)] hover:underline disabled:cursor-not-allowed disabled:opacity-50"
              >
                套用此示例到表单
              </button>
            </div>
          </div>
        </div>
        <FormItem label="WebDAV 地址" required hint="填写完整 WebDAV 地址，不是 OpenList 站点首页，例如 http://127.0.0.1:5244/dav" error={fieldErrors.baseURL}>
          <Input
            value={draft.baseURL}
            onChange={event => updateDraft('baseURL', event.target.value)}
            placeholder="http://127.0.0.1:5244/dav"
            type="url"
            inputMode="url"
            autoComplete="url"
            error={Boolean(fieldErrors.baseURL)}
            autoFocus
          />
        </FormItem>
        <FormItem label="远程目录" hint="留空表示使用 WebDAV 根目录" error={fieldErrors.remotePath}>
          <Input
            value={draft.remotePath}
            onChange={event => updateDraft('remotePath', event.target.value)}
            placeholder="ant-chrome/backups"
            autoComplete="off"
            error={Boolean(fieldErrors.remotePath)}
          />
        </FormItem>
        <FormItem label="认证方式">
          <OpenListAuthModeDropdown
            value={draft.authMode}
            onChange={value => updateDraft('authMode', value)}
            disabled={!canClose}
          />
        </FormItem>
        {draft.authMode === 'basic' ? (
          <>
            <FormItem label="WebDAV 用户名" required error={fieldErrors.username}>
              <Input
                value={draft.username}
                onChange={event => updateDraft('username', event.target.value)}
                placeholder={settings.usernameConfigured ? settings.username : 'OpenList 用户名'}
                autoComplete="username"
                error={Boolean(fieldErrors.username)}
                disabled={!canClose}
              />
            </FormItem>
            <FormItem
              label="WebDAV 密码"
              required={!settings.passwordConfigured}
              hint={settings.passwordConfigured ? '留空沿用已保存密码' : 'OpenList WebDAV 用户密码'}
              error={fieldErrors.password}
            >
              <div className="relative">
                <Input
                  type={passwordVisible ? 'text' : 'password'}
                  value={draft.password}
                  placeholder={settings.passwordConfigured ? '****' : undefined}
                  onChange={event => updateDraft('password', event.target.value)}
                  autoComplete="new-password"
                  error={Boolean(fieldErrors.password)}
                  className="pr-10"
                  disabled={!canClose}
                />
                <button
                  type="button"
                  className="absolute inset-y-0 right-0 inline-flex w-10 items-center justify-center text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-primary)] disabled:cursor-not-allowed disabled:opacity-50"
                  onClick={() => setPasswordVisible(value => !value)}
                  disabled={!canClose}
                  aria-label={passwordVisible ? '隐藏 WebDAV 密码' : '显示 WebDAV 密码'}
                  title={passwordVisible ? '隐藏 WebDAV 密码' : '显示 WebDAV 密码'}
                >
                  {passwordVisible ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                </button>
              </div>
            </FormItem>
          </>
        ) : (
          <FormItem
            label="OpenList 全局 Token"
            required={!settings.tokenConfigured}
            hint={settings.tokenConfigured
              ? '留空沿用已保存 Token；必须是 OpenList 服务端全局 Token，不是 /api/auth/login 返回的登录 Token'
              : '必须是 OpenList 服务端全局 Token，不是 /api/auth/login 返回的登录 Token'}
            error={fieldErrors.token}
          >
            <div className="relative">
              <Input
                type={tokenVisible ? 'text' : 'password'}
                value={draft.token}
                placeholder={settings.tokenConfigured ? '****' : undefined}
                onChange={event => updateDraft('token', event.target.value)}
                autoComplete="new-password"
                error={Boolean(fieldErrors.token)}
                className="pr-10"
                disabled={!canClose}
              />
              <button
                type="button"
                className="absolute inset-y-0 right-0 inline-flex w-10 items-center justify-center text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-primary)] disabled:cursor-not-allowed disabled:opacity-50"
                onClick={() => { void toggleTokenVisibility() }}
                disabled={!canClose}
                aria-label={tokenVisible ? '隐藏 OpenList Token' : '显示 OpenList Token'}
                title={tokenVisible ? '隐藏 OpenList Token' : '显示 OpenList Token'}
              >
                {tokenVisible ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            </div>
          </FormItem>
        )}
        <FormItem label="上传限速（MB/s）" hint="0 表示不限速" error={fieldErrors.uploadRateLimitMBps}>
          <Input
            type="number"
            min="0"
            max="1048576"
            step="1"
            value={draft.uploadRateLimitMBps}
            onChange={event => updateDraft('uploadRateLimitMBps', event.target.value)}
            inputMode="numeric"
            autoComplete="off"
            error={Boolean(fieldErrors.uploadRateLimitMBps)}
          />
        </FormItem>
        {testResult && (
          <div
            role={testResult.status === 'error' ? 'alert' : 'status'}
            className={testResult.status === 'error'
              ? 'flex items-start gap-2 text-sm text-[var(--color-error)]'
              : 'flex items-start gap-2 text-sm text-[var(--color-success)]'}
          >
            {testResult.status === 'error'
              ? <XCircle className="mt-0.5 h-4 w-4 shrink-0" />
              : <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0" />}
            <NotificationMessage message={testResult.message} context='backup' className="min-w-0 flex-1" compact />
          </div>
        )}
        {error && <p role="alert" className="text-sm text-[var(--color-error)]">{error}</p>}
	    </div>
	  )}
    </Modal>
  )
}
