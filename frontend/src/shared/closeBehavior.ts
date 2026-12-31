export type CloseBehavior = 'ask' | 'minimize' | 'quit-app-only' | 'quit-all'

export const CLOSE_BEHAVIOR_STORAGE_KEY = 'ant-browser:close-behavior'

export const closeBehaviorOptions: Array<{ value: CloseBehavior; label: string }> = [
  { value: 'ask', label: '每次询问' },
  { value: 'minimize', label: '最小化到托盘' },
  { value: 'quit-app-only', label: '仅退出应用（保留浏览器）' },
  { value: 'quit-all', label: '退出应用并关闭浏览器' },
]

function isCloseBehavior(value: string | null): value is CloseBehavior {
  return value === 'ask' || value === 'minimize' || value === 'quit-app-only' || value === 'quit-all'
}

export function loadCloseBehavior(): CloseBehavior {
  try {
    const saved = localStorage.getItem(CLOSE_BEHAVIOR_STORAGE_KEY)
    if (isCloseBehavior(saved)) return saved
  } catch {
    // localStorage 不可用时回退为每次询问
  }
  return 'ask'
}

export function saveCloseBehavior(behavior: CloseBehavior): void {
  try {
    localStorage.setItem(CLOSE_BEHAVIOR_STORAGE_KEY, behavior)
  } catch {
    // 忽略存储失败，当前会话仍按所选行为执行
  }
}
