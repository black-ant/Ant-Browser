import { useState } from 'react'
import { ExternalLink, Copy, Check, HeartHandshake } from 'lucide-react'
import { Button, Card, Modal, toast } from '../../../../shared/components'

interface SponsorItem {
  id: string
  tagLabel: string
  title: string
  description: string
  ctaLabel: string
  coupon?: string
  link: string
}

// 合作赞助条目：后续新增赞助直接在数组中追加，页面与弹窗会自动渲染。
const SPONSORS: SponsorItem[] = [
  {
    id: 'proxylane',
    tagLabel: 'ProxyLane 住宅代理',
    title: 'ProxyLane 住宅代理',
    description: '一个浏览器实例，一个干净的家庭 IP。98.7% 的 IP 经 Scamalytics 评为低风险，覆盖 195 个国家，同一 IP 最长可保持 72 小时，支持 HTTP / SOCKS5',
    ctaLabel: '7 折获取',
    coupon: 'ANTBROWSER30',
    link: 'https://proxylane.dev/go/ant-app',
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
    <>
      <Card padding="sm" className="shadow-[var(--shadow-sm)]">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
          <span className="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--color-text-muted)]">
            <HeartHandshake className="h-3.5 w-3.5" />
            合作赞助
          </span>
          <div className="flex flex-wrap items-center gap-2">
            {SPONSORS.map(item => (
              <button
                key={item.id}
                type="button"
                onClick={() => { setCopied(false); setActive(item) }}
                className="cursor-pointer rounded-full border border-[var(--color-border-default)] bg-[var(--color-bg-muted)] px-3 py-1 text-xs text-[var(--color-text-secondary)] transition-colors hover:border-[var(--color-border-strong)] hover:bg-[var(--color-bg-elevated)] hover:text-[var(--color-text-primary)] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-accent)]"
              >
                {item.tagLabel}
              </button>
            ))}
          </div>
        </div>
      </Card>

      <Modal
        open={!!active}
        onClose={() => setActive(null)}
        title={active?.title || ''}
        width="460px"
        footer={
          <>
            <Button variant="secondary" onClick={() => setActive(null)}>关闭</Button>
            {active && (
              <Button onClick={() => openLink(active.link)}>
                {active.ctaLabel}
                <ExternalLink className="ml-1 h-3.5 w-3.5" />
              </Button>
            )}
          </>
        }
      >
        {active && (
          <div className="space-y-4 py-1">
            <p className="text-sm leading-6 text-[var(--color-text-secondary)]">{active.description}</p>
            {active.coupon && (
              <div className="flex items-center justify-between gap-3 rounded-lg border border-[var(--color-border-default)] bg-[var(--color-bg-muted)] px-3 py-2">
                <div className="min-w-0">
                  <p className="text-xs text-[var(--color-text-muted)]">优惠码</p>
                  <p className="font-mono text-sm font-semibold text-[var(--color-text-primary)]">{active.coupon}</p>
                </div>
                <Button size="sm" variant="secondary" onClick={() => void copyCoupon(active.coupon!)}>
                  {copied ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                  {copied ? '已复制' : '复制'}
                </Button>
              </div>
            )}
            <button
              type="button"
              onClick={() => openLink(active.link)}
              className="inline-flex max-w-full items-center gap-1 truncate text-xs text-[var(--color-accent)] hover:underline cursor-pointer"
              title={active.link}
            >
              <span className="truncate">{active.link}</span>
              <ExternalLink className="h-3 w-3 shrink-0" />
            </button>
          </div>
        )}
      </Modal>
    </>
  )
}
