import type { BrowserProxy } from '../../types'
import { nextProxyID } from './helpers.clash'
import { BUILTIN_PROXY_IDS, type URLImportSourceMeta } from './helpers.types'

export function parseTimestampMs(value: string): number {
  const trimmed = value.trim()
  if (!trimmed) return 0
  const timestamp = Date.parse(trimmed)
  return Number.isFinite(timestamp) ? timestamp : 0
}

export function normalizeRefreshIntervalM(value: number): number {
  if (!Number.isFinite(value)) return 0
  if (value <= 0) return 0
  if (value < 5) return 5
  if (value > 24 * 60) return 24 * 60
  return Math.round(value)
}

export function sourceHostLabel(sourceURL: string): string {
  const raw = sourceURL.trim()
  if (!raw) return ''
  try {
    const parsed = new URL(raw)
    return parsed.host || raw
  } catch {
    return raw
  }
}

function normalizeSourceURL(sourceURL: string): string {
  const raw = sourceURL.trim()
  if (!raw) return ''
  try {
    const parsed = new URL(raw)
    parsed.hash = ''
    return parsed.toString()
  } catch {
    return raw
  }
}

function buildStableSourceID(sourceURL: string, sourceNamePrefix: string): string {
  const key = `${normalizeSourceURL(sourceURL)}|||${sourceNamePrefix.trim()}`
  let hash = 5381
  for (let index = 0; index < key.length; index += 1) {
    hash = ((hash << 5) + hash) ^ key.charCodeAt(index)
  }
  return `src-${(hash >>> 0).toString(36)}`
}

export function resolveImportSourceID(list: BrowserProxy[], sourceURL: string, sourceNamePrefix: string): string {
  const normalizedURL = normalizeSourceURL(sourceURL)
  const normalizedPrefix = sourceNamePrefix.trim()
  const existing = list.find((item) =>
    normalizeSourceURL(item.sourceUrl || '') === normalizedURL &&
    (item.sourceNamePrefix || '').trim() === normalizedPrefix &&
    (item.sourceId || '').trim() !== '',
  )
  if (existing?.sourceId?.trim()) {
    return existing.sourceId.trim()
  }
  return buildStableSourceID(sourceURL, sourceNamePrefix)
}

export function collectURLImportSources(list: BrowserProxy[]): URLImportSourceMeta[] {
  const sourceMap = new Map<string, URLImportSourceMeta>()
  for (const item of list) {
    const sourceId = (item.sourceId || '').trim()
    const sourceUrl = (item.sourceUrl || '').trim()
    if (!sourceId || !sourceUrl) continue

    const existing = sourceMap.get(sourceId)
    const currentLastRefreshAt = item.sourceLastRefreshAt || ''
    if (!existing) {
      sourceMap.set(sourceId, {
        sourceId,
        sourceUrl,
        sourceNamePrefix: (item.sourceNamePrefix || '').trim(),
        sourceGroupName: (item.groupName || '').trim(),
        sourceDnsServers: (item.dnsServers || '').trim(),
        sourceAutoRefresh: !!item.sourceAutoRefresh,
        sourceRefreshIntervalM: normalizeRefreshIntervalM(Number(item.sourceRefreshIntervalM || 0)),
        sourceLastRefreshAt: currentLastRefreshAt,
        sourceFetchProxyId: (item.sourceFetchProxyId || '').trim(),
        sourceLastRefreshError: (item.sourceLastRefreshError || '').trim(),
      })
      continue
    }

    if (
      parseTimestampMs(currentLastRefreshAt) > parseTimestampMs(existing.sourceLastRefreshAt) &&
      currentLastRefreshAt.trim()
    ) {
      existing.sourceLastRefreshAt = currentLastRefreshAt
    }
    if (!existing.sourceFetchProxyId) {
      existing.sourceFetchProxyId = (item.sourceFetchProxyId || '').trim()
    }
    if (!existing.sourceLastRefreshError) {
      existing.sourceLastRefreshError = (item.sourceLastRefreshError || '').trim()
    }
  }
  return Array.from(sourceMap.values())
}
// 代理名称归一化：与后端 normalizeProxyBindValue 保持一致（去首尾空格 + 小写），
// 保证"同名"判定在前端与后端（绑定快照重绑）口径相同。
export function normalizeProxyNameKey(name: string): string {
  return (name || '').trim().toLowerCase()
}

// ===== 导入合并：代理池导入与实例侧导入共用同一套规则 =====
// 不变量：
//  1. 一条旧行最多被消费一次。旧实现把"同源复用"和"按名覆盖"拆成两份索引，
//     同一条旧行会被两份索引各命中一次，池子里出现重复 proxyId；
//     后端 ON CONFLICT(proxy_id) DO UPDATE 会静默吞掉一行（预览里有、池里没有）。
//  2. 命中旧行时沿用其 proxyId。实例绑定的是 proxyId，覆盖配置后实例无需重选。
//  3. 订阅里消失的旧节点不物理删除（删除会让绑定它们的实例悬空），只标记已失效。

/** 待导入的候选节点：两条导入入口的预览行取最小公共字段 */
export interface ProxyImportCandidate {
  proxyName: string
  proxyConfig: string
  groupName?: string
}

export interface ProxyImportMergeParams {
  /** 当前代理池 */
  pool: BrowserProxy[]
  /** 待导入的预览行 */
  candidates: ProxyImportCandidate[]
  /** 是否订阅导入：订阅导入才写 source_* 字段并保留消失节点 */
  isURLImport: boolean
  /** 订阅源 ID（订阅导入时非空） */
  sourceId: string
  sourceUrl: string
  sourceNamePrefix: string
  sourceAutoRefresh: boolean
  sourceRefreshIntervalM: number
  sourceLastRefreshAt: string
  /** 拉取订阅内容使用的代理 */
  sourceFetchProxyId?: string
  /** 覆盖同名代理：按名称接管同名旧行（默认关闭） */
  overwriteByName: boolean
  /** 本次导入的批量 DNS（非 Clash 模式传空串） */
  importDnsServers: string
  /** 本次导入的分组名 */
  importGroupName: string
}

export interface ProxyImportMergeResult {
  /** 合并后的完整代理池 */
  proxies: BrowserProxy[]
  /** 本次导入涉及的节点（新增 + 复用/覆盖） */
  imported: BrowserProxy[]
  /** 被接管的手工节点旧 proxyId */
  overwrittenIds: string[]
  /** 配置被更新的旧节点数量 */
  updatedCount: number
  /** 新增节点数量 */
  addedCount: number
}

function pushProxyBucket(map: Map<string, BrowserProxy[]>, key: string, item: BrowserProxy): void {
  if (!key) return
  const bucket = map.get(key)
  if (bucket) {
    bucket.push(item)
    return
  }
  map.set(key, [item])
}

export function mergeImportedProxies(params: ProxyImportMergeParams): ProxyImportMergeResult {
  const {
    pool,
    candidates,
    isURLImport,
    sourceId,
    sourceUrl,
    sourceNamePrefix,
    sourceAutoRefresh,
    sourceRefreshIntervalM,
    sourceLastRefreshAt,
    sourceFetchProxyId,
    overwriteByName,
    importDnsServers,
    importGroupName,
  } = params

  const scope = (sourceId || '').trim()
  const oldSourceProxies = isURLImport
    ? pool.filter(item => (item.sourceId || '').trim() === scope)
    : []

  // 可接管范围：
  //  - 本次订阅自身的节点：始终可沿用旧 proxyId（订阅刷新语义，名称命中即更新配置）；
  //  - 无订阅归属的手工节点：仅在开启"覆盖同名代理"时按名称接管；
  //  - 其它订阅的节点：永不改写，避免实例被静默改指向别的机场。
  // 同源节点排在手工节点之前：同名时优先沿用本订阅自己的旧行，
  // 避免把订阅节点"降级"成接管手工节点。
  const isOverwritable = (item: BrowserProxy): boolean => {
    if (!item?.proxyId) return false
    if (BUILTIN_PROXY_IDS.has(item.proxyId)) return false
    if ((item.proxyConfig || '').trim() === 'direct://') return false
    return true
  }
  const sameSourceRows = pool.filter(item =>
    isURLImport && scope !== '' && isOverwritable(item) && (item.sourceId || '').trim() === scope)
  const manualRows = pool.filter(item =>
    overwriteByName && isOverwritable(item) && (item.sourceId || '').trim() === '')
  const reusable = [...sameSourceRows, ...manualRows]

  const exactMap = new Map<string, BrowserProxy[]>()
  const nameMap = new Map<string, BrowserProxy[]>()
  reusable.forEach(item => {
    pushProxyBucket(exactMap, `${normalizeProxyNameKey(item.proxyName)}|||${item.proxyConfig}`, item)
    pushProxyBucket(nameMap, normalizeProxyNameKey(item.proxyName), item)
  })

  // 已消费的旧行：同一行只能被接管一次，否则池子里会出现重复 proxyId。
  const consumed = new Set<string>()
  const take = (bucket: BrowserProxy[] | undefined): BrowserProxy | null => {
    while (bucket && bucket.length > 0) {
      const item = bucket.shift()
      if (!item || consumed.has(item.proxyId)) continue
      consumed.add(item.proxyId)
      return item
    }
    return null
  }
  const matchExisting = (name: string, config: string): BrowserProxy | null =>
    take(exactMap.get(`${normalizeProxyNameKey(name)}|||${config}`)) ||
    take(nameMap.get(normalizeProxyNameKey(name)))

  const imported: BrowserProxy[] = []
  const overwrittenIds: string[] = []
  const refreshedNames = new Set<string>()
  let reusedCount = 0
  let updatedCount = 0

  candidates.forEach(item => {
    const hit = matchExisting(item.proxyName, item.proxyConfig)
    const nameKey = normalizeProxyNameKey(item.proxyName)
    if (nameKey) refreshedNames.add(nameKey)
    const configChanged = !!hit && (hit.proxyConfig || '') !== (item.proxyConfig || '')
    if (hit) {
      reusedCount += 1
      // 同源复用：订阅刷新语义，沿用旧行并更新配置。
      // 跨归属命中：手工节点被本次导入接管，绑定它的实例会自动切到新配置。
      const reusedSameSource = isURLImport && (hit.sourceId || '').trim() === scope
      if (!reusedSameSource) {
        overwrittenIds.push(hit.proxyId)
        updatedCount += 1
      } else if (configChanged) {
        updatedCount += 1
      }
    }
    imported.push({
      proxyId: hit?.proxyId || nextProxyID(),
      proxyName: item.proxyName,
      proxyConfig: item.proxyConfig,
      // 配置已变时旧的内核指定可能与新协议不兼容（如 socks5 指定的 xray 被 hysteria2 覆盖），
      // 丢弃旧值回退 auto，由当前连接栈按新协议重新选择。
      preferredKernel: configChanged ? undefined : hit?.preferredKernel || undefined,
      dnsServers: (importDnsServers || '').trim() || hit?.dnsServers || undefined,
      groupName: (item.groupName || '').trim() || (importGroupName || '').trim() || hit?.groupName || undefined,
      sourceId: isURLImport ? scope || undefined : hit?.sourceId,
      sourceUrl: isURLImport ? sourceUrl || undefined : hit?.sourceUrl,
      sourceNamePrefix: isURLImport ? sourceNamePrefix || undefined : hit?.sourceNamePrefix,
      sourceAutoRefresh: isURLImport ? sourceAutoRefresh : hit?.sourceAutoRefresh,
      sourceRefreshIntervalM: isURLImport ? sourceRefreshIntervalM : hit?.sourceRefreshIntervalM,
      sourceLastRefreshAt: isURLImport ? sourceLastRefreshAt || undefined : hit?.sourceLastRefreshAt,
      sourceFetchProxyId: isURLImport ? sourceFetchProxyId : hit?.sourceFetchProxyId,
      // 旧行的失效标记必须清掉：节点已由本次导入重新提供。
      sourceLastRefreshError: '',
      sourceMissing: false,
      sourceMissingSince: '',
    })
  })

  // 与后端订阅刷新语义一致：名称匹配不上的旧节点不删除，
  // 保留在池内并标记已失效（实例绑定不动），订阅里重新出现时自动恢复。
  // 保留行同步该源的新配置，避免同一源出现两套开关/间隔/拉取代理。
  const keptMissing = isURLImport
    ? buildKeptMissingSourceProxies(
      oldSourceProxies.filter(item => !consumed.has(item.proxyId)),
      refreshedNames,
      {
        sourceAutoRefresh,
        sourceRefreshIntervalM,
        sourceFetchProxyId,
      },
    )
    : []

  const overwrittenIdSet = new Set(overwrittenIds)
  let nextPool: BrowserProxy[]
  if (isURLImport) {
    nextPool = pool
      .filter(item => (item.sourceId || '').trim() !== scope && !overwrittenIdSet.has(item.proxyId))
      .concat(imported, keptMissing)
  } else if (overwrittenIdSet.size > 0) {
    // 手工导入覆盖：原地替换同名行（保持排序），其余新节点追加在末尾。
    const replacedById = new Map<string, BrowserProxy>()
    imported.forEach(item => {
      if (overwrittenIdSet.has(item.proxyId)) replacedById.set(item.proxyId, item)
    })
    const replaced = pool.map(item => replacedById.get(item.proxyId) || item)
    const appended = imported.filter(item => !overwrittenIdSet.has(item.proxyId))
    nextPool = [...replaced, ...appended]
  } else {
    nextPool = [...pool, ...imported]
  }

  return {
    proxies: nextPool,
    imported,
    overwrittenIds,
    updatedCount,
    addedCount: imported.length - reusedCount,
  }
}

// 与后端订阅刷新语义一致（buildRefreshedProxyPool 第三级规则）：
// 名称匹配不上的旧节点不删除，保留在池内并标记已失效（实例绑定不动），
// 订阅里重新出现时自动恢复。代理池导入与 ProxyPicker 导入两条路径共用，
// overrides 用于把该源新配置（开关/间隔/拉取代理）同步到保留行，
// 避免"同一源两套配置"让后端聚合出不确定的值。
// refreshedNames 走归一化名称（去空格 + 小写），与后端 nameBuckets 口径一致，
// 避免"HK-01 / hk-01"大小写不同导致旧行既被覆盖又被当成缺失行重复写回。
export function buildKeptMissingSourceProxies(
  oldSourceProxies: BrowserProxy[],
  refreshedNames: Set<string>,
  overrides: Partial<BrowserProxy> = {},
): BrowserProxy[] {
  return oldSourceProxies
    .filter(item => !refreshedNames.has(normalizeProxyNameKey(item.proxyName)))
    .map(item => ({
      ...item,
      sourceMissing: true,
      sourceMissingSince: item.sourceMissingSince || new Date().toISOString(),
      ...overrides,
    }))
}


// ===== 对齐工作台：订阅改名后的人工核对与合并 =====
// 背景：订阅方改节点名时，自动刷新按名字匹配会失败——旧节点标已失效、新节点新增，
// 出现"新旧两代并存"。此工作台把上一轮人工清洗动作产品化：
// 展示 之前/最新/已对齐，允许人工把旧节点与新节点配对合并（旧 ID 保留，实例绑定不动）。

export interface AlignSubNode {
  poolName: string   // 按源前缀规则命名后的池内名字
  config: string     // 订阅节点的完整 YAML 配置
  endpoint: string   // server:port:type，用于自动建议配对
}

export interface SourceAlignment {
  aligned: Array<{ row: BrowserProxy; sub: AlignSubNode }>
  remainingOld: BrowserProxy[]
  remainingNew: AlignSubNode[]
  suggestions: Record<string, string>   // 旧 proxyId -> 建议配对的新 poolName（端点相同）
}

export function configEndpoint(config: string): string {
  const host = /server:\s*([^\s]+)/.exec(config || '')?.[1] || ''
  const port = /port:\s*(\d+)/.exec(config || '')?.[1] || ''
  const type = /type:\s*([^\s]+)/.exec(config || '')?.[1] || ''
  return host && port ? `${host}:${port}:${type}` : ''
}

export function buildSourceAlignment(sourceRows: BrowserProxy[], subNodes: AlignSubNode[]): SourceAlignment {
  const subByName = new Map(subNodes.map(node => [node.poolName, node]))
  const used = new Set<string>()
  const aligned: SourceAlignment['aligned'] = []
  const remainingOld: BrowserProxy[] = []
  sourceRows.forEach(row => {
    const hit = subByName.get((row.proxyName || '').trim())
    if (hit && !used.has(hit.poolName)) {
      used.add(hit.poolName)
      aligned.push({ row, sub: hit })
    } else {
      remainingOld.push(row)
    }
  })
  const remainingNew = subNodes.filter(node => !used.has(node.poolName))
  const newByEndpoint = new Map<string, AlignSubNode>()
  remainingNew.forEach(node => {
    if (node.endpoint && !newByEndpoint.has(node.endpoint)) newByEndpoint.set(node.endpoint, node)
  })
  const suggestions: Record<string, string> = {}
  const taken = new Set<string>()
  remainingOld.forEach(row => {
    const endpoint = configEndpoint(row.proxyConfig)
    const hit = endpoint ? newByEndpoint.get(endpoint) : undefined
    if (hit && !taken.has(hit.poolName)) {
      suggestions[row.proxyId] = hit.poolName
      taken.add(hit.poolName)
    }
  })
  return { aligned, remainingOld, remainingNew, suggestions }
}

// 应用对齐结果：配对的旧行吸收新节点（名字/配置更新为新版，旧 ID 保留 → 实例绑定不动），
// 未配对旧行保持已失效，订阅中未配对的新节点按正常刷新语义新增。
export function applySourceAlignment(
  proxies: BrowserProxy[],
  source: URLImportSourceMeta,
  alignment: SourceAlignment,
  manualPairs: Record<string, AlignSubNode>,
  nowISO: string,
  generateID: () => string,
): BrowserProxy[] {
  const mergeByName = new Map<string, AlignSubNode>()
  alignment.aligned.forEach(item => mergeByName.set(item.row.proxyId, item.sub))
  Object.entries(manualPairs).forEach(([oldId, sub]) => {
    if (sub) mergeByName.set(oldId, sub)
  })
  const usedNew = new Set(Array.from(mergeByName.values()).map(node => node.poolName))

  const others: BrowserProxy[] = []
  const sourceUpdated: BrowserProxy[] = []
  let firstDns = ''
  proxies.forEach(row => {
    if ((row.sourceId || '').trim() !== source.sourceId) {
      others.push(row)
      return
    }
    if (!firstDns) firstDns = row.dnsServers || ''
    const sub = mergeByName.get(row.proxyId)
    if (sub) {
      sourceUpdated.push({
        ...row,
        proxyName: sub.poolName,
        proxyConfig: sub.config,
        sourceMissing: false,
        sourceMissingSince: '',
        sourceLastRefreshError: '',
        sourceLastRefreshAt: nowISO,
      })
    } else {
      sourceUpdated.push({
        ...row,
        sourceMissing: true,
        sourceMissingSince: row.sourceMissingSince || nowISO,
        sourceLastRefreshAt: nowISO,
      })
    }
  })
  const added: BrowserProxy[] = alignment.remainingNew
    .filter(node => !usedNew.has(node.poolName))
    .map(node => ({
      proxyId: generateID(),
      proxyName: node.poolName,
      proxyConfig: node.config,
      groupName: source.sourceGroupName || '',
      dnsServers: firstDns,
      sourceId: source.sourceId,
      sourceUrl: source.sourceUrl,
      sourceNamePrefix: source.sourceNamePrefix,
      sourceAutoRefresh: source.sourceAutoRefresh,
      sourceRefreshIntervalM: source.sourceRefreshIntervalM,
      sourceFetchProxyId: source.sourceFetchProxyId || undefined,
      sourceLastRefreshAt: nowISO,
    }))
  return [...others, ...sourceUpdated, ...added]
}
