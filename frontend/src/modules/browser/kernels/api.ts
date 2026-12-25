import { getBindings } from '../api/runtime'
import { validateBrowserCorePath } from '../api/cores'
import type { BrowserCoreValidateResult } from '../types'

// 内核类型和能力都由后端的描述文件决定，界面里不写任何具体内核的判断。

export interface KernelOption {
  value: string
  label: string
  description: string
  env: string[]
  envExample: string[]
}

export type KernelCapabilityStatus = 'supported' | 'unsupported' | 'failed' | 'untested'

export interface KernelCapability {
  id: string
  label: string
  status: KernelCapabilityStatus
  detail: string
}

export interface CoreCapabilities {
  coreId: string
  kernel: string
  version: string
  checked: boolean
  checkedAt: string
  results: KernelCapability[]
}

export async function fetchKernelOptions(): Promise<KernelOption[]> {
  const bindings: any = await getBindings()
  return (await bindings?.BrowserCoreBackendOptions?.()) || []
}

export async function fetchCoreCapabilities(): Promise<CoreCapabilities[]> {
  const bindings: any = await getBindings()
  return (await bindings?.BrowserCoreCapabilityList?.()) || []
}

export async function checkCore(coreId: string): Promise<CoreCapabilities> {
  const bindings: any = await getBindings()
  if (!bindings?.BrowserCoreCheck) throw new Error('当前环境不支持检测内核')
  return bindings.BrowserCoreCheck(coreId)
}

// 编辑内核时按尚未保存的类型校验目录；没有选类型时由后端按目录识别。
export async function validateCorePath(corePath: string, kernel?: string): Promise<BrowserCoreValidateResult> {
  const bindings: any = await getBindings()
  if (kernel && bindings?.BrowserCoreValidateForBackend) {
    return (await bindings.BrowserCoreValidateForBackend(corePath, kernel)) || { valid: false, message: '验证失败' }
  }
  return validateBrowserCorePath(corePath)
}
