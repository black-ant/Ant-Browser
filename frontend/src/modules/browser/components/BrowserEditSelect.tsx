import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState, type CSSProperties, type KeyboardEvent } from 'react'
import { createPortal } from 'react-dom'
import { Check, ChevronDown, ChevronRight } from 'lucide-react'

const listMaxHeight = 256
const listGap = 4

export interface BrowserEditSelectOption {
  value: string
  label: string
  disabled?: boolean
  /** 只读子项：默认折叠，展开后仅作展示，不可选中（如虚拟分组成员） */
  children?: BrowserEditSelectOption[]
}

interface BrowserEditSelectProps {
  label: string
  value: string
  options: BrowserEditSelectOption[]
  onChange: (value: string) => void
  className?: string
  disabled?: boolean
}

interface FlatOption {
  option: BrowserEditSelectOption
  depth: number
  parentValue?: string
}

function flattenOptions(options: BrowserEditSelectOption[], expanded: Set<string>): FlatOption[] {
  const flat: FlatOption[] = []
  options.forEach(option => {
    flat.push({ option, depth: 0 })
    if (option.children?.length && expanded.has(option.value)) {
      option.children.forEach(child => {
        flat.push({ option: child, depth: 1, parentValue: option.value })
      })
    }
  })
  return flat
}

function findEnabledIndex(entries: FlatOption[], start: number, direction: 1 | -1) {
  if (entries.length === 0) return -1
  const normalizedStart = ((start % entries.length) + entries.length) % entries.length
  for (let offset = 0; offset < entries.length; offset += 1) {
    const index = (normalizedStart + offset * direction + entries.length * 2) % entries.length
    if (!entries[index]?.option.disabled) return index
  }
  return -1
}

export function BrowserEditSelect({ label, value, options, onChange, className = '', disabled = false }: BrowserEditSelectProps) {
  const id = `browser-edit-select-${useId()}`
  const [open, setOpen] = useState(false)
  const [listStyle, setListStyle] = useState<CSSProperties | null>(null)
  const [expanded, setExpanded] = useState<Set<string>>(() => new Set())
  const entries = useMemo(() => flattenOptions(options, expanded), [options, expanded])
  const selectedIndex = Math.max(0, entries.findIndex(entry => entry.option.value === value))
  const [active, setActive] = useState(() => findEnabledIndex(entries, selectedIndex, 1))
  const root = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const listRef = useRef<HTMLDivElement>(null)
  const selectedLabel = options.find(option => option.value === value)?.label || ''
  const listVisible = open && listStyle !== null

  useEffect(() => {
    if (!open) setActive(findEnabledIndex(entries, selectedIndex, 1))
  }, [open, entries, selectedIndex])

  useLayoutEffect(() => {
    if (!open) {
      setListStyle(null)
      return
    }

    const positionList = (event?: Event) => {
      if (event?.target === listRef.current) return
      const rect = trigger.current?.getBoundingClientRect()
      if (!rect) return
      const viewportHeight = window.innerHeight
      if (rect.bottom <= 0 || rect.top >= viewportHeight) {
        setOpen(false)
        return
      }

      const spaceBelow = viewportHeight - rect.bottom - listGap * 2
      const spaceAbove = rect.top - listGap * 2
      const openAbove = spaceBelow < listMaxHeight && spaceAbove > spaceBelow
      setListStyle({
        left: rect.left,
        width: rect.width,
        top: openAbove ? undefined : rect.bottom + listGap,
        bottom: openAbove ? viewportHeight - rect.top + listGap : undefined,
        maxHeight: Math.min(listMaxHeight, openAbove ? spaceAbove : spaceBelow),
      })
    }

    positionList()
    window.addEventListener('resize', positionList)
    window.addEventListener('scroll', positionList, true)
    return () => {
      window.removeEventListener('resize', positionList)
      window.removeEventListener('scroll', positionList, true)
    }
  }, [open])

  useLayoutEffect(() => {
    if (!listVisible || active < 0) return
    const list = listRef.current
    const item = list?.children[active]
    if (!list || !(item instanceof HTMLElement)) return
    const itemTop = item.offsetTop
    const itemBottom = itemTop + item.offsetHeight
    if (itemTop < list.scrollTop) list.scrollTop = itemTop
    else if (itemBottom > list.scrollTop + list.clientHeight) list.scrollTop = itemBottom - list.clientHeight
  }, [listVisible, active])

  useEffect(() => {
    if (!open) return
    const closeOutside = (event: PointerEvent) => {
      const target = event.target
      if (target instanceof Node && !root.current?.contains(target) && !listRef.current?.contains(target)) setOpen(false)
    }
    document.addEventListener('pointerdown', closeOutside)
    return () => document.removeEventListener('pointerdown', closeOutside)
  }, [open])

  const toggleExpand = (optionValue: string) => {
    setExpanded(current => {
      const next = new Set(current)
      if (next.has(optionValue)) next.delete(optionValue)
      else next.add(optionValue)
      return next
    })
  }

  const choose = (index: number) => {
    const entry = entries[index]
    if (!entry || entry.option.disabled || disabled) return
    setActive(index)
    onChange(entry.option.value)
    setOpen(false)
    trigger.current?.focus()
  }

  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (disabled || entries.length === 0) return
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault()
      const delta = event.key === 'ArrowDown' ? 1 : -1
      setActive(open
        ? findEnabledIndex(entries, active + delta, delta)
        : findEnabledIndex(entries, selectedIndex, 1))
      setOpen(true)
    } else if (event.key === 'Home' || event.key === 'End') {
      event.preventDefault()
      setActive(event.key === 'Home'
        ? findEnabledIndex(entries, 0, 1)
        : findEnabledIndex(entries, entries.length - 1, -1))
      setOpen(true)
    } else if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      if (open) choose(active)
      else {
        setActive(selectedIndex)
        setOpen(true)
      }
    } else if (event.key === 'Escape' && open) {
      event.preventDefault()
      setOpen(false)
      trigger.current?.focus()
    } else if (event.key === 'Tab' && open) {
      setOpen(false)
    }
  }

  return (
    <div
      ref={root}
      className={`relative w-full ${className}`}
      onBlur={event => {
        const target = event.relatedTarget
        if (!(target instanceof Node) || (!event.currentTarget.contains(target) && !listRef.current?.contains(target))) setOpen(false)
      }}
    >
      <button
        ref={trigger}
        type="button"
        role="combobox"
        aria-label={label}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listVisible ? id : undefined}
        aria-activedescendant={open && active >= 0 ? `${id}-${active}` : undefined}
        disabled={disabled}
        onClick={() => { setActive(findEnabledIndex(entries, selectedIndex, 1)); setOpen(current => !current) }}
        onKeyDown={onKeyDown}
        className="flex h-9 w-full items-center justify-between rounded-lg border border-[var(--color-border-default)] bg-[var(--color-bg-surface)] px-3 text-left text-sm text-[var(--color-text-primary)] hover:border-[var(--color-border-strong)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-border-strong)] disabled:cursor-not-allowed disabled:opacity-60"
      >
        <span className="truncate">{selectedLabel}</span>
        <ChevronDown aria-hidden="true" className={`ml-2 h-4 w-4 shrink-0 text-[var(--color-text-secondary)] transition-transform ${open ? 'rotate-180' : ''}`} />
      </button>
      {listVisible && createPortal(<div
        id={id}
        ref={listRef}
        role="listbox"
        aria-label={label}
        style={listStyle}
        className="fixed z-[9999] overflow-y-auto overscroll-contain rounded-lg border border-[var(--color-border-strong)] bg-[var(--color-bg-elevated)] py-1 shadow-lg ring-1 ring-black/5"
      >
        {entries.map((entry, index) => {
          const { option, depth } = entry
          const hasChildren = Boolean(option.children?.length)
          const isExpanded = hasChildren && expanded.has(option.value)
          const isSelected = option.value === value
          return (
            <div key={`${entry.parentValue || 'root'}-${option.value}-${index}`} className="flex w-full items-center">
              <button
                id={`${id}-${index}`}
                type="button"
                role="option"
                aria-selected={isSelected}
                aria-disabled={option.disabled || undefined}
                disabled={option.disabled}
                tabIndex={-1}
                onMouseEnter={() => { if (!option.disabled) setActive(index) }}
                onMouseDown={event => event.preventDefault()}
                onClick={() => choose(index)}
                className={`flex min-w-0 flex-1 items-center justify-between px-3 py-2 text-left text-sm ${option.disabled ? 'cursor-not-allowed opacity-60' : active === index ? 'bg-[var(--color-bg-muted)]' : 'bg-transparent hover:bg-[var(--color-bg-muted)]'} ${isSelected ? 'font-medium' : ''} ${depth > 0 ? 'pl-8 text-xs' : ''}`}
              >
                <span className={`min-w-0 break-words ${depth > 0 ? 'text-[var(--color-text-muted)]' : 'text-[var(--color-text-primary)]'}`}>{option.label}</span>
                {isSelected && <Check aria-hidden="true" className="ml-2 h-4 w-4 shrink-0 text-[var(--color-accent)]" />}
              </button>
              {hasChildren && (
                <button
                  type="button"
                  aria-label={isExpanded ? '收起成员' : '展开成员'}
                  title={isExpanded ? '收起成员' : '展开成员'}
                  onMouseDown={event => event.preventDefault()}
                  onClick={event => { event.stopPropagation(); event.preventDefault(); toggleExpand(option.value) }}
                  className="mr-2 shrink-0 rounded p-1 text-[var(--color-text-secondary)] hover:bg-[var(--color-bg-muted)]"
                >
                  <ChevronRight aria-hidden="true" className={`h-3.5 w-3.5 transition-transform ${isExpanded ? 'rotate-90' : ''}`} />
                </button>
              )}
            </div>
          )
        })}
      </div>, document.body)}
    </div>
  )
}
