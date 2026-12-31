import type { BrowserProxy } from '../../types'

export const BUILTIN_PROXY_IDS = new Set(['__direct__'])
export const VIRTUAL_PROXY_GROUP_FILTER_PREFIX = '__virtual_proxy_group__:'

export function buildVirtualProxyGroupFilterValue(groupId: string, groupName: string): string {
  const identity = groupId.trim() || groupName.trim().toLowerCase()
  return `${VIRTUAL_PROXY_GROUP_FILTER_PREFIX}${identity}`
}

export const BUILTIN_PROXIES: BrowserProxy[] = [
  { proxyId: '__direct__', proxyName: '直连（不走代理）', proxyConfig: 'direct://' },
]

export interface ClashProxy {
  name: string
  type: string
  server: string
  port: number
  [key: string]: unknown
}

export type ProxyImportMode = 'clash' | 'direct' | 'chain'

export interface DirectImportForm {
  proxyName: string
  protocol: 'http' | 'https' | 'socks5'
  server: string
  port: string
  username: string
  password: string
}

export interface ChainHopForm {
  protocol: 'http' | 'socks5'
  server: string
  port: string
  username: string
  password: string
}

export interface ChainImportForm {
  proxyName: string
  localPort: string
  first: ChainHopForm
  second: ChainHopForm
}

export interface ChainSocks5HopConfig {
  protocol: 'http' | 'socks5'
  server: string
  port: number
  username?: string
  password?: string
}

export interface ChainSocks5Config {
  localPort?: number
  first: ChainSocks5HopConfig
  second: ChainSocks5HopConfig
}

export const CHAIN_SOCKS5_PREFIX = 'chain+socks5://'

export const CHAIN_QUICK_IMPORT_TEMPLATE = `{
  "name": "",
  "group": "",
  "localPort": "",
  "first": {
    "protocol": "http",
    "server": "",
    "port": "",
    "username": "",
    "password": ""
  },
  "second": {
    "protocol": "http",
    "server": "",
    "port": "",
    "username": "",
    "password": ""
  }
}`

export const DIRECT_QUICK_IMPORT_TEMPLATE = `{
  "name": "",
  "group": "",
  "protocol": "http",
  "server": "",
  "port": "",
  "username": "",
  "password": ""
}`

export const DIRECT_PROXY_PROTOCOL_OPTIONS = [
  { value: 'http', label: 'HTTP' },
  { value: 'https', label: 'HTTPS' },
  { value: 'socks5', label: 'SOCKS5' },
] as const

export const INITIAL_DIRECT_IMPORT_FORM: DirectImportForm = {
  proxyName: '',
  protocol: 'http',
  server: '',
  port: '',
  username: '',
  password: '',
}

export const INITIAL_CHAIN_IMPORT_FORM: ChainImportForm = {
  proxyName: '',
  localPort: '',
  first: {
    protocol: 'http',
    server: '',
    port: '',
    username: '',
    password: '',
  },
  second: {
    protocol: 'http',
    server: '',
    port: '',
    username: '',
    password: '',
  },
}

export function createInitialChainImportForm(): ChainImportForm {
  return {
    ...INITIAL_CHAIN_IMPORT_FORM,
    first: { ...INITIAL_CHAIN_IMPORT_FORM.first },
    second: { ...INITIAL_CHAIN_IMPORT_FORM.second },
  }
}

export interface ImportCandidate {
  proxyName: string
  proxyConfig: string
  groupName?: string
}

export interface ProxyDisplayInfo {
  proxyId: string
  proxyName: string
  proxyConfig: string
  speedTestFingerprint?: string
  preferredKernel: string
  groupName: string
  dnsServers?: string
  sourceId: string
  sourceUrl: string
  sourceAutoRefresh: boolean
  sourceRefreshIntervalM: number
  sourceLastRefreshAt: string
  sourceMissing?: boolean
  sourceMissingSince?: string
  type: string
  server: string
  port: number | string
  latencyMs?: number
  isVirtual?: boolean
  virtualGroupId?: string
  virtualGroupFilterValue?: string
  virtualStrategy?: 'round_robin' | 'sticky' | string
  virtualMemberProxyIds?: string[]
  virtualMemberCount?: number
}

export function isSelectableProxyDisplay(record: Pick<ProxyDisplayInfo, 'proxyId' | 'isVirtual'>): boolean {
  return !record.isVirtual && !BUILTIN_PROXY_IDS.has(record.proxyId)
}

export interface URLImportSourceMeta {
  sourceId: string
  sourceUrl: string
  sourceNamePrefix: string
  sourceGroupName: string
  sourceDnsServers: string
  sourceAutoRefresh: boolean
  sourceRefreshIntervalM: number
  sourceLastRefreshAt: string
  /** 拉取订阅内容时使用的代理（空为直连） */
  sourceFetchProxyId: string
  /** 最近一次刷新失败的错误信息（空表示最近一次成功或未刷新过） */
  sourceLastRefreshError: string
}
