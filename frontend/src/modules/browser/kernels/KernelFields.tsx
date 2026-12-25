import type { Dispatch, SetStateAction } from 'react'
import { FormItem, Select, Textarea } from '../../../shared/components'
import type { KernelForm } from './form'
import { useKernelOptions } from './useKernels'

interface KernelFieldsProps<T extends KernelForm> {
  isEditing: boolean
  form: T
  setForm: Dispatch<SetStateAction<T>>
}

export function KernelFields<T extends KernelForm>({ isEditing, form, setForm }: KernelFieldsProps<T>) {
  const kernels = useKernelOptions()
  const current = form.coreBackend || ''
  const selected = kernels.find(kernel => kernel.value === current)
  const choices = kernels.map(({ value, label }) => ({ value, label }))
  if (!isEditing) choices.unshift({ value: '', label: '自动识别' })
  if (current && !selected) choices.push({ value: current, label: `${current}（缺少描述文件）` })

  return (
    <>
      <FormItem label="内核类型">
        <Select
          value={current}
          onChange={e => setForm(prev => ({ ...prev, coreBackend: e.target.value }))}
          options={choices}
        />
        <p className="text-xs text-[var(--color-text-muted)] mt-1 leading-5">
          {selected?.description || '保存时根据目录名识别，识别不准可以再来修改'}
        </p>
      </FormItem>
      {selected && selected.env?.length > 0 && (
        <FormItem label="环境变量">
          <Textarea
            value={form.coreEnv || ''}
            onChange={e => setForm(prev => ({ ...prev, coreEnv: e.target.value }))}
            placeholder={['每行一条，例如：', ...(selected.envExample || [])].join('\n')}
            rows={4}
          />
          <p className="text-xs text-[var(--color-text-muted)] mt-1 leading-5">
            只接受以 <code>{selected.env.join('、')}</code> 开头的变量，只对使用这个内核的实例生效。
          </p>
        </FormItem>
      )}
    </>
  )
}
