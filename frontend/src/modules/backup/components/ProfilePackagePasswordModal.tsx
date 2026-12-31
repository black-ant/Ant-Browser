import { useEffect, useState } from 'react'

import { Button, FormItem, Input, Modal } from '../../../shared/components'

type ProfilePackagePasswordMode = 'export' | 'import'

interface ProfilePackagePasswordModalProps {
  open: boolean
  mode: ProfilePackagePasswordMode
  busy?: boolean
  error?: string
  /** 导出包是否包含未加密的明文登录态（导入时用于免密直入） */
  plainSession?: boolean
  onClose: () => void
  onConfirm: (password: string) => void
  onSkip?: () => void
  /** 不加密导出：仍迁移登录态，但明文写入实例包 */
  onExportPlain?: () => void
}

const minimumPasswordLength = 8

export function ProfilePackagePasswordModal({
  open,
  mode,
  busy = false,
  error = '',
  plainSession = false,
  onClose,
  onConfirm,
  onSkip,
  onExportPlain,
}: ProfilePackagePasswordModalProps) {
  const [password, setPassword] = useState('')
  const [confirmation, setConfirmation] = useState('')
  const [validationError, setValidationError] = useState('')

  useEffect(() => {
    if (!open) {
      setPassword('')
      setConfirmation('')
      setValidationError('')
    }
  }, [open])

  const handleConfirm = () => {
    if (busy) return
    if (password.length < minimumPasswordLength) {
      setValidationError(`密码至少需要 ${minimumPasswordLength} 个字符`)
      return
    }
    if (mode === 'export' && password !== confirmation) {
      setValidationError('两次输入的密码不一致')
      return
    }
    setValidationError('')
    onConfirm(password)
  }

  const activeError = validationError || error
  const isExport = mode === 'export'

  return (
    <Modal
      open={open}
      onClose={busy ? () => undefined : onClose}
      title={isExport ? '保护跨电脑登录态' : '恢复跨电脑登录态'}
      width="440px"
      footer={(
        <div className="flex w-full flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="secondary" onClick={onClose} disabled={busy}>取消</Button>
            {isExport && onExportPlain && (
              <Button variant="secondary" onClick={onExportPlain} disabled={busy}>不加密导出</Button>
            )}
            {!isExport && plainSession && onSkip && (
              <Button variant="secondary" onClick={onSkip} disabled={busy}>免密导入明文登录态</Button>
            )}
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {isExport && onSkip && (
              <Button variant="ghost" onClick={onSkip} disabled={busy}>跳过，不迁移登录态</Button>
            )}
            <Button onClick={handleConfirm} loading={busy}>{isExport ? '加密导出' : '继续导入'}</Button>
          </div>
        </div>
      )}
    >
      <div className="space-y-4">
        <p className="text-sm leading-6 text-[var(--color-text-secondary)]">
          {isExport
            ? '本备份可迁移当前实例的登录 Cookie，跨电脑后免于重新登录。选择一种方式：设置密码加密导出、不加密导出，或跳过不迁移登录态。'
            : plainSession
              ? '该实例包的登录态为明文（未加密），可直接免密导入；若导出时设置了密码，也可在下方输入密码导入。'
              : '请输入导出时设置的密码，恢复实例 Cookie。密码错误或实例包损坏时不会继续导入。'}
        </p>
        <FormItem label="迁移密码" required hint="至少 8 个字符，导入时必须使用同一密码。">
          <Input
            type="password"
            value={password}
            onChange={event => {
              setPassword(event.target.value)
              setValidationError('')
            }}
            autoComplete={isExport ? 'new-password' : 'current-password'}
            placeholder="输入迁移密码"
            disabled={busy}
            autoFocus
          />
        </FormItem>
        {isExport && (
          <FormItem label="确认密码" required>
            <Input
              type="password"
              value={confirmation}
              onChange={event => {
                setConfirmation(event.target.value)
                setValidationError('')
              }}
              autoComplete="new-password"
              placeholder="再次输入迁移密码"
              disabled={busy}
            />
          </FormItem>
        )}
        <p className="text-xs leading-5 text-[var(--color-text-muted)]">
          {isExport
            ? '密码加密后写入实例包，密码不会写入备份；选择「不加密导出」则明文保存 Cookie，导入时无需密码，请勿把该备份上传到公开位置。Local Storage、IndexedDB、WebAuthn/Passkey 等数据仍可能需要重新登录。'
            : 'Cookie 可跨电脑迁移；Local Storage、IndexedDB、WebAuthn/Passkey 等数据仍可能需要重新登录。'}
        </p>
        {activeError && <p className="text-sm text-[var(--color-error)]" role="alert">{activeError}</p>}
      </div>
    </Modal>
  )
}
