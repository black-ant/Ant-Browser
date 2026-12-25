import type { BrowserCore } from '../types'

// 编辑内核表单里与内核类型有关的字段。
export interface KernelForm {
  coreBackend?: string
  coreEnv?: string
}

export function kernelFormOf(core: BrowserCore): KernelForm {
  return { coreBackend: core.coreBackend || '', coreEnv: (core.coreEnv || []).join('\n') }
}

export function kernelInputOf(form: KernelForm): Pick<BrowserCore, 'coreBackend' | 'coreEnv'> {
  return {
    coreBackend: form.coreBackend || '',
    coreEnv: (form.coreEnv || '').split('\n').map(line => line.trim()).filter(line => line && !line.startsWith('#')),
  }
}
