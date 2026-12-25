import { useEffect, useState } from 'react'
import { fetchCoreCapabilities, fetchKernelOptions, type CoreCapabilities, type KernelOption } from './api'

// 表格每一行都要用同样的数据，这里只请求一次，再通知所有使用者。
function createStore<T>(load: () => Promise<T>, initial: T) {
  let value = initial
  let pending: Promise<void> | null = null
  const listeners = new Set<(value: T) => void>()
  const refresh = () => {
    pending ??= load()
      .then(next => {
        value = next
        listeners.forEach(listener => listener(next))
      })
      .catch(() => undefined)
      .finally(() => { pending = null })
    return pending
  }
  const useStore = () => {
    const [state, setState] = useState(value)
    useEffect(() => {
      listeners.add(setState)
      setState(value)
      void refresh()
      return () => { listeners.delete(setState) }
    }, [])
    return state
  }
  return { useStore, refresh }
}

const options = createStore<KernelOption[]>(fetchKernelOptions, [])
const capabilities = createStore<CoreCapabilities[]>(fetchCoreCapabilities, [])

export const useKernelOptions = options.useStore
export const useCoreCapabilities = capabilities.useStore
export const refreshCoreCapabilities = capabilities.refresh
