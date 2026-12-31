import { useState } from 'react'
import { ArrowUpRight, Check, ChevronRight, Copy, ExternalLink, HeartHandshake, Plus, ShieldCheck, X } from 'lucide-react'
import { Button, Card, Modal, toast } from '../../../../shared/components'
import proxylaneLogo from '../../../../resources/images/proxylane-logo.png'
import proxylaneMark from '../../../../resources/images/proxylane-mark.png'

interface SponsorStat {
  value: string
  label: string
}

interface SponsorNote {
  label: string
  tone: 'brand' | 'neutral' | 'warn'
  text: string
}

interface SponsorItem {
  id: string
  tagLabel: string
  /** 优势短标签，展示在小卡片上 */
  highlights: string[]
  /** 弹窗头部的核心指标，未提供时回退展示 highlights */
  stats?: SponsorStat[]
  /** 弹窗内的结构化说明，未提供时不展示说明区块 */
  notes?: SponsorNote[]
  /** 右上角角标，如「7 折」 */
  badge?: string
  title: string
  /** 头部标题下方的副标题 */
  subtitle?: string
  /** 合作方完整 logo（用于详情弹窗头部，白色底托展示） */
  logo?: string
  /** 合作方图标 mark（用于小卡片，方形底托内展示） */
  logoMark?: string
  description: string
  ctaLabel: string
  coupon?: string
  link: string
  /** 广告位招租占位：不弹详情，样式以虚线弱化展示 */
  placeholder?: boolean
}

const NOTE_TONES: Record<SponsorNote['tone'], string> = {
  brand: 'bg-indigo-500/10 text-indigo-600 dark:text-indigo-300',
  neutral: 'border border-[var(--color-border-default)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)]',
  warn: 'bg-amber-500/10 text-amber-600 dark:text-amber-300',
}

// 合作赞助条目：后续新增赞助直接在数组中追加，页面与弹窗会自动渲染。
const SPONSORS: SponsorItem[] = [
  {
    id: 'proxylane',
    logo: proxylaneLogo,
    logoMark: proxylaneMark,
    tagLabel: 'ProxyLane 住宅代理',
    highlights: ['98.7% 低风险 IP', '195 国覆盖', '72h 稳定', 'HTTP / SOCKS5'],
    stats: [
      { value: '98.7%', label: '低风险 IP' },
      { value: '195', label: '覆盖国家' },
      { value: '72h', label: '最长稳定' },
      { value: '双协议', label: 'HTTP / SOCKS5' },
    ],
    notes: [
      {
        label: '作用',
        tone: 'brand',
        text: '住宅代理提供来自真实家庭宽带的出口 IP，被目标站点识别为普通用户而非机房 IP，具备更高的可信度与更低的风控风险，适合需要真实住宅身份的业务场景。',
      },
      {
        label: '用法',
        tone: 'neutral',
        text: '住宅代理主要作为落地出口使用，不宜直接当作常规代理承担大流量或长连接；推荐以二级跳方式接入（本地 → 前置中转节点 → 住宅代理落地 → 目标站），由前置节点负责稳定接入与连接复用，住宅代理负责最后一跳的真实身份出口，从而兼顾稳定性与匿名性。',
      },
      {
        label: '注意',
        tone: 'warn',
        text: '住宅出口带宽与延迟受真实网络波动影响，不适合高并发或大文件下载；请按业务需求选择会话保持时长，并遵守目标平台的使用条款。',
      },
    ],
    badge: '7 折',
    title: 'ProxyLane 住宅代理',
    subtitle: '一个浏览器实例，一个干净的家庭 IP',
    description: '98.7% 的 IP 经 Scamalytics 评为低风险，覆盖 195 个国家，同一 IP 最长可保持 72 小时，支持 HTTP / SOCKS5',
    ctaLabel: '7 折获取',
    coupon: 'ANTBROWSER30',
    link: 'https://proxylane.dev/go/ant-app',
  },
  {
    id: 'ad-slot-1',
    tagLabel: '广告位招租',
    highlights: ['虚位以待'],
    title: '广告位招租',
    description: '',
    ctaLabel: '',
    link: '',
    placeholder: true,
  },
  {
    id: 'ad-slot-2',
    tagLabel: '广告位招租',
    highlights: ['虚位以待'],
    title: '广告位招租',
    description: '',
    ctaLabel: '',
    link: '',
    placeholder: true,
  },
  {
    id: 'ad-slot-3',
    tagLabel: '广告位招租',
    highlights: ['虚位以待'],
    title: '广告位招租',
    description: '',
    ctaLabel: '',
    link: '',
    placeholder: true,
  },
]

export function ProxySponsorBar() {
  const [active, setActive] = useState<SponsorItem | null>(null)
  const [copied, setCopied] = useState(false)

  if (SPONSORS.length === 0) return null

  const openLink = (link: string) => {
    window.open(link, '_blank', 'noopener,noreferrer')
  }

  const copyCoupon = async (coupon: string) => {
    try {
      await navigator.clipboard.writeText(coupon)
      setCopied(true)
      toast.success('优惠码已复制')
      window.setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error('复制失败，请手动选择优惠码')
    }
  }

  return (
    <div className="!mt-1 !-mb-3">
      <Card padding="none" className="bg-transparent border-0 shadow-none overflow-visible">
        <div className="flex items-center gap-x-3 px-1 py-0">
          <span className="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--color-text-muted)] shrink-0">
            <HeartHandshake className="h-3.5 w-3.5" />
            合作赞助
          </span>
          <div className="flex items-stretch gap-2 flex-1 min-w-0">
            {SPONSORS.map(item => (
              <button
                key={item.id}
                type="button"
                onClick={() => {
                  if (item.placeholder) {
                    toast.info('广告位招租，欢迎合作洽谈')
                    return
                  }
                  setCopied(false)
                  setActive(item)
                }}
                className={
                  item.placeholder
                    ? 'group relative flex flex-1 items-center gap-2 overflow-hidden rounded-lg border border-dashed border-[var(--color-border-default)] px-2.5 py-1.5 text-left transition-colors duration-200 hover:border-[var(--color-text-muted)]/60 focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400 cursor-pointer'
                    : 'group relative flex flex-1 items-center gap-2 overflow-hidden rounded-lg border border-indigo-400/30 bg-gradient-to-r from-indigo-500/[0.08] via-violet-500/[0.08] to-fuchsia-500/[0.08] px-2.5 py-1.5 text-left transition-all duration-200 hover:-translate-y-0.5 hover:border-indigo-400/60 hover:shadow-[0_8px_24px_-8px_rgba(99,102,241,0.45)] focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400 cursor-pointer'
                }
              >
                <span className={
                  item.placeholder
                    ? 'flex h-5 w-5 shrink-0 items-center justify-center rounded-md border border-dashed border-[var(--color-border-default)] text-[var(--color-text-muted)]'
                    : item.logoMark
                      ? 'flex h-5 w-5 shrink-0 items-center justify-center overflow-hidden rounded-md bg-white p-0.5 shadow-sm ring-1 ring-black/10 transition-transform duration-200 group-hover:scale-105'
                      : 'flex h-5 w-5 shrink-0 items-center justify-center rounded-md bg-gradient-to-br from-indigo-500 to-violet-600 text-white shadow-sm transition-transform duration-200 group-hover:scale-105'
                }>
                  {item.placeholder ? <Plus className="h-3 w-3" /> : item.logoMark ? <img src={item.logoMark} alt="" className="h-full w-full object-contain" /> : <ShieldCheck className="h-3 w-3" />}
                </span>
                <span className="min-w-0">
                  <span className="flex items-center gap-1.5">
                    <span className={`text-sm font-semibold whitespace-nowrap ${item.placeholder ? 'text-[var(--color-text-muted)]' : 'text-[var(--color-text-primary)]'}`}>{item.tagLabel}</span>
                    {item.badge && (
                      <span className="rounded bg-gradient-to-r from-indigo-500 to-violet-600 px-1.5 py-0.5 text-[10px] font-semibold text-white leading-none">
                        {item.badge}
                      </span>
                    )}
                  </span>
                  <span className="flex flex-wrap items-center gap-x-2 gap-y-0 text-[11px] leading-tight text-[var(--color-text-muted)]">
                    {item.highlights.map((highlight, index) => (
                      <span key={highlight} className="inline-flex items-center gap-1 whitespace-nowrap">
                        {index > 0 && <span className="opacity-40">·</span>}
                        {highlight}
                      </span>
                    ))}
                  </span>
                </span>
                {!item.placeholder && (
                  <ChevronRight className="ml-1 h-4 w-4 shrink-0 text-[var(--color-text-muted)] transition-transform duration-200 group-hover:translate-x-0.5 group-hover:text-indigo-500" />
                )}
              </button>
            ))}
          </div>
        </div>
      </Card>

      <Modal
        open={!!active}
        onClose={() => setActive(null)}
        width="480px"
        closable={false}
        contentClassName="overflow-y-auto flex-1 min-h-0"
      >
        {active && (
          <div>
            <div className="relative overflow-hidden bg-gradient-to-br from-indigo-600 via-violet-600 to-fuchsia-600 px-6 pb-5 pt-5 text-white">
              <div className="pointer-events-none absolute -right-10 -top-14 h-40 w-40 rounded-full bg-white/15 blur-2xl" />
              <div className="pointer-events-none absolute -bottom-16 left-1/4 h-36 w-36 rounded-full bg-fuchsia-300/20 blur-2xl" />
              <div className="relative">
                <div className="flex items-center justify-between gap-3">
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-white/10 px-2.5 py-1 text-[11px] font-medium text-white ring-1 ring-white/20">
                    <HeartHandshake className="h-3.5 w-3.5" />
                    合作赞助
                    {active.badge && (
                      <span className="ml-0.5 rounded-full bg-white px-1.5 py-0.5 text-[10px] font-bold text-violet-700">
                        {active.badge}专属
                      </span>
                    )}
                  </span>
                  <button
                    type="button"
                    onClick={() => setActive(null)}
                    aria-label="关闭"
                    className="flex h-7 w-7 items-center justify-center rounded-lg text-white/80 transition-colors hover:bg-white/15 hover:text-white focus:outline-none focus-visible:ring-2 focus-visible:ring-white/60 cursor-pointer"
                  >
                    <X className="h-4 w-4" />
                  </button>
                </div>

                <div className="mt-4 flex items-center gap-3">
                  {active.logo ? (
                    <div className="flex h-8 shrink-0 items-center justify-center rounded-lg bg-white px-2 shadow-sm ring-1 ring-white/50">
                      <img src={active.logo} alt={active.title} className="h-4 w-auto object-contain" />
                    </div>
                  ) : (
                    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-white/10 ring-1 ring-white/25">
                      <ShieldCheck className="h-5 w-5 text-white" />
                    </div>
                  )}
                  <div className="min-w-0">
                    <h3
                      className="text-lg font-semibold tracking-tight text-white"
                      style={{ color: '#ffffff !important', WebkitTextFillColor: '#ffffff' }}
                    >
                      {active.title}
                    </h3>
                    {active.subtitle && <p className="mt-0.5 text-xs text-white/80">{active.subtitle}</p>}
                  </div>
                </div>

                {active.stats && active.stats.length > 0 ? (
                  <div className="mt-4 grid grid-cols-4 gap-2">
                    {active.stats.map(stat => (
                      <div
                        key={stat.label}
                        className="rounded-lg bg-white/10 px-2 py-2 text-center ring-1 ring-white/20"
                      >
                        <div
                          className="text-[15px] font-semibold leading-tight text-white"
                          style={{ color: '#ffffff !important', WebkitTextFillColor: '#ffffff' }}
                        >
                          {stat.value}
                        </div>
                        <div className="mt-0.5 truncate text-[10px] leading-tight text-white/75">{stat.label}</div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="mt-4 flex flex-wrap gap-1.5">
                    {active.highlights.map(highlight => (
                      <span
                        key={highlight}
                        className="rounded-full bg-white/10 px-2.5 py-0.5 text-[11px] font-medium text-white ring-1 ring-white/20"
                        style={{ color: '#ffffff !important', WebkitTextFillColor: '#ffffff' }}
                      >
                        {highlight}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </div>

            <div className="space-y-4 px-6 py-5">
              <p className="text-[13px] leading-6 text-[var(--color-text-secondary)]">{active.description}</p>

              {active.notes && active.notes.length > 0 && (
                <div className="rounded-xl border border-[var(--color-border-default)] bg-[var(--color-bg-muted)] p-4">
                  <div className="flex items-center gap-2">
                    <span className="flex h-6 w-6 items-center justify-center rounded-md bg-indigo-500/10 text-indigo-500">
                      <ShieldCheck className="h-3.5 w-3.5" />
                    </span>
                    <span className="text-[13px] font-semibold text-[var(--color-text-primary)]">作用与使用说明</span>
                  </div>
                  <div className="mt-3 space-y-2.5">
                    {active.notes.map(note => (
                      <div
                        key={note.label}
                        className="flex items-start gap-2.5 text-xs leading-5 text-[var(--color-text-secondary)]"
                      >
                        <span className={`mt-0.5 shrink-0 rounded px-1.5 py-0.5 text-[10px] font-semibold ${NOTE_TONES[note.tone]}`}>
                          {note.label}
                        </span>
                        <p className="min-w-0 flex-1">{note.text}</p>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {active.coupon && (
                <div className="flex items-center justify-between gap-3 rounded-xl border border-indigo-400/30 bg-gradient-to-r from-indigo-500/[0.07] to-violet-500/[0.07] px-3.5 py-2.5">
                  <div className="min-w-0">
                    <p className="text-[11px] text-[var(--color-text-muted)]">专属优惠码 · 结账时输入</p>
                    <p className="mt-0.5 font-mono text-sm font-semibold tracking-wider text-indigo-600 dark:text-indigo-300">
                      {active.coupon}
                    </p>
                  </div>
                  <Button
                    size="sm"
                    variant="secondary"
                    className="shrink-0 border-indigo-400/40 bg-[var(--color-bg-surface)] text-indigo-600 hover:border-indigo-400 dark:text-indigo-300"
                    onClick={() => void copyCoupon(active.coupon!)}
                  >
                    {copied ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                    {copied ? '已复制' : '复制'}
                  </Button>
                </div>
              )}

              {active.link && (
                <button
                  type="button"
                  onClick={() => openLink(active.link)}
                  className="inline-flex max-w-full items-center gap-1.5 text-xs text-[var(--color-text-muted)] transition-colors hover:text-indigo-500 cursor-pointer"
                  title={active.link}
                >
                  <ExternalLink className="h-3 w-3 shrink-0" />
                  <span className="truncate">{active.link}</span>
                </button>
              )}
            </div>

            <div className="flex items-center justify-end gap-2.5 border-t border-[var(--color-border)] bg-[var(--color-bg-subtle)] px-6 py-3.5">
              <Button variant="secondary" onClick={() => setActive(null)}>关闭</Button>
              <Button
                onClick={() => openLink(active.link)}
                className="border-0 bg-gradient-to-r from-indigo-500 to-violet-600 px-4 shadow-[0_6px_16px_-6px_rgba(99,102,241,0.65)] transition-all hover:from-indigo-600 hover:to-violet-700 hover:shadow-[0_8px_20px_-6px_rgba(99,102,241,0.75)]"
                style={{ color: '#ffffff !important', WebkitTextFillColor: '#ffffff' }}
              >
                {active.ctaLabel}
                <ArrowUpRight className="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  )
}
