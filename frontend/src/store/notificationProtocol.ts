export type NotificationType = 'info' | 'success' | 'warning' | 'error'
export type NotificationSource = 'operation' | 'runtime' | 'frontend' | 'system'

export type NotificationAction =
  | { type: 'navigate'; label: string; path: string }
  | { type: 'event'; label: string; eventName: string }

export interface NotificationInput {
  type: NotificationType
  title?: string
  message: string
  source?: NotificationSource
  dedupeKey?: string
  persistent?: boolean
  action?: NotificationAction
}

export interface NotificationPayload {
  type: NotificationType
  title: string
  message: string
  source: NotificationSource
  dedupeKey?: string
  persistent: boolean
  action?: NotificationAction
}

export interface Notification extends NotificationPayload {
  id: string
  time: string
  createdAt: string
  read: boolean
}

export const notificationTitles: Record<NotificationType, string> = {
  success: '操作成功',
  error: '操作失败',
  warning: '注意',
  info: '提示',
}

export const notificationDurations: Record<NotificationType, number> = {
  success: 5_000,
  error: 7_000,
  warning: 6_400,
  info: 4_000,
}

function normalizeInputAction(action?: NotificationAction): NotificationAction | undefined {
  if (!action) return undefined
  const label = action.label.trim()
  if (!label) return undefined
  if (action.type === 'navigate') {
    const path = action.path.trim()
    return path ? { type: 'navigate', label, path } : undefined
  }
  const eventName = action.eventName.trim()
  return eventName ? { type: 'event', label, eventName } : undefined
}

export function createNotificationPayload(input: NotificationInput): NotificationPayload {
  const source = input.source ?? 'operation'
  const message = input.message.trim() || '未提供详细信息'
  const action = normalizeInputAction(input.action)

  return {
    type: input.type,
    title: input.title?.trim() || notificationTitles[input.type],
    message,
    source,
    dedupeKey: input.dedupeKey?.trim() || undefined,
    persistent: input.persistent ?? (input.type === 'error' || source === 'runtime' || source === 'system'),
    action,
  }
}
