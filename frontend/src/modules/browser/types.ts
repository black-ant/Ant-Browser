export interface BrowserProfile {
  profileId: string
  profileName: string
  userDataDir: string
  coreId: string
  restoreLastSession?: '' | 'enabled' | 'disabled' | string
  fingerprintArgs: string[]
  proxyMode?: 'fixed' | 'dynamic' | 'local' | string
  proxyId: string
  proxyConfig: string
  proxyGroupName?: string
  proxyBindSourceId?: string
  proxyBindSourceUrl?: string
  proxyBindName?: string
  proxyBindUpdatedAt?: string
  proxyBindError?: string
  memoryLimitMb: number
  launchArgs: string[]
  lastLaunchArgs?: string[]
  tags: string[]
  keywords: string[]
  groupId?: string
  running: boolean
  debugPort: number
  debugReady: boolean
  pid: number
  runtimeWarning: string
  lastError: string
  createdAt: string
  updatedAt: string
  deletedAt?: string
  lastStartAt?: string
  lastStopAt?: string
  launchCode?: string
  windowMarkerCode?: string
}

export interface BrowserProfileInput {
  profileName: string
  userDataDir: string
  coreId: string
  restoreLastSession?: '' | 'enabled' | 'disabled' | string
  fingerprintArgs: string[]
  proxyMode?: 'fixed' | 'dynamic' | 'local' | string
  proxyId: string
  proxyConfig: string
  proxyGroupName?: string
  memoryLimitMb: number
  launchArgs: string[]
  tags: string[]
  keywords: string[]
  groupId?: string
}

export interface BrowserFingerprintRuntimeInfo {
  language: string
  languages: string[]
  timezone: string
  hardwareConcurrency: number
  deviceMemory: number
  maxTouchPoints: number
  doNotTrack: string
  mediaDeviceCount: number
  platform: string
  userAgent: string
  userAgentData: string
  webdriver: boolean
  screenWidth: number
  screenHeight: number
  colorDepth: number
  innerWidth: number
  innerHeight: number
  outerWidth: number
  outerHeight: number
  devicePixelRatio: number
  webglVendor: string
  webglRenderer: string
  canvasHash: string
  audioHash: string
  clientRectsHash: string
  plugins: string[]
}

export interface BrowserFingerprintExpectedInfo {
  language: string
  acceptLanguage: string
  timezone: string
  hardwareConcurrency: string
  deviceMemory: string
  colorDepth: string
  touchPoints: string
  windowSize: string
  brand: string
  brandVersion: string
  platform: string
  platformVersion: string
  seed: string
  disableSpoofing: string
  webrtcPolicy: string
  doNotTrack: string
  mediaDevices: string
  canvasNoise: string
  audioNoise: string
  clientRectsNoise: string
  fontList: string
  webglVendor: string
  webglRenderer: string
}

export interface BrowserFingerprintCheckResult {
  profileId: string
  runtime: BrowserFingerprintRuntimeInfo
  expected: BrowserFingerprintExpectedInfo
}

export interface BrowserFingerprintCapabilityRow {
  capability: string
  status: string
  inputArg: string
  runtimeArg: string
  action: string
  note: string
}

export interface BrowserFingerprintCapabilityReport {
  profileId: string
  coreId: string
  coreName: string
  chromeVersion: string
  chromeMajor: number
  versionStatus: string
  rawArgs: string[]
  launchArgs: string[]
  rows: BrowserFingerprintCapabilityRow[]
  warnings: string[]
}

export type BrowserFingerprintCapabilitySupport = 'supported' | 'supported_measured' | 'supported_documented' | 'supported_policy' | 'unsupported' | 'unsupported_measured' | 'unsupported_documented' | 'unsupported_policy' | 'converted' | 'unknown'

export interface BrowserFingerprintCapabilityVersion {
  key: string
  label: string
  minMajor: number
  maxMajor: number
  source: string
  note: string
}

export interface BrowserFingerprintCapabilityItem {
  arg: string
  label: string
  sample: string
  runtimeArg: string
  support: Record<string, BrowserFingerprintCapabilitySupport>
  note: string
}

export interface BrowserFingerprintCapabilityGroup {
  key: string
  label: string
  items: BrowserFingerprintCapabilityItem[]
}

export interface BrowserFingerprintCapabilityTable {
  schemaVersion: number
  updatedAt: string
  notes: string[]
  currentVersionKey: string
  currentMajor: number
  versions: BrowserFingerprintCapabilityVersion[]
  groups: BrowserFingerprintCapabilityGroup[]
  warnings: string[]
}

export interface BrowserProfilePackageExportResult {
  cancelled: boolean
  zipPath: string
  profileCount: number
  fileCount: number
  portableSessionProfileCount?: number
  portableSessionWarning?: string
  message: string
}

export interface BrowserProfilePackageImportResult {
  cancelled: boolean
  importedCount: number
  createdCount?: number
  overwrittenCount?: number
  renamedCount?: number
  profileMappings: Record<string, string>
  warnings?: string[]
  message: string
}

export type BrowserProfilePackageImportActionMode = 'new' | 'overwrite' | 'rename'

export interface BrowserProfilePackageImportAction {
  sourceProfileId: string
  sourceIndex: number
  mode: BrowserProfilePackageImportActionMode
  profileName?: string
}

export interface BrowserProfilePackageImportConflict {
  sourceProfileId: string
  sourceProfileName: string
  targetProfileId: string
  targetProfileName: string
  matchType: 'profileId' | 'profileName' | string
  targetRunning: boolean
  targetDeleted: boolean
  ambiguous: boolean
  targetMatches: number
  sourceTargetCollision: boolean
  sourceNameCollision: boolean
}

export interface BrowserProfilePackageImportPreviewProfile {
  sourceIndex: number
  sourceProfileId: string
  sourceProfileName: string
  targetProfileId: string
  targetProfileName: string
  matchType: 'profileId' | 'profileName' | string
  targetRunning: boolean
  targetDeleted: boolean
  ambiguous: boolean
  targetMatches: number
  sourceTargetCollision: boolean
  sourceNameCollision: boolean
  suggestedAction: BrowserProfilePackageImportActionMode
  suggestedProfileName: string
  canOverwrite: boolean
}

export interface BrowserProfilePackageImportPreview {
  cancelled: boolean
  zipPath: string
  profileCount: number
  conflictCount: number
  canOverwrite: boolean
  profiles: BrowserProfilePackageImportPreviewProfile[]
  conflicts: BrowserProfilePackageImportConflict[]
  portableSessionAvailable?: boolean
  portableSessionProfileCount?: number
  portableSessionEncrypted?: boolean
  message: string
}

export type BrowserProfileCopyMode = 'auto_fingerprint' | 'regular'

export type BrowserProfileAutomationTarget =
  | 'seed'
  | 'identity'
  | 'locale'
  | 'screen'
  | 'hardware'
  | 'render'
  | 'fonts'
  | 'network'
  | 'devices'

export interface BrowserProfileCopyOptions {
  mode: BrowserProfileCopyMode
  automationTargets: BrowserProfileAutomationTarget[]
}

export interface BrowserTab {
  tabId: string
  title: string
  url: string
  active: boolean
}

// 安全控制/订阅对齐：后端记录的对齐明细（刷新自动对齐与对齐工作台共用）
export interface SourceAlignPair {
  oldName: string
  newName: string
  match: string // name / endpoint / country
}

export interface SourceAlignRecord {
  at: string
  mode: string // auto = 刷新自动对齐 / manual = 对齐工作台
  pairs?: SourceAlignPair[]
  added: number
  keptMissing: number
}

export interface BrowserSettings {
  userDataRoot: string
  defaultFingerprintArgs: string[]
  defaultLaunchArgs: string[]
  defaultStartUrls: string[]
  lightStartEnabled: boolean
  restoreLastSession: boolean
  startReadyTimeoutMs: number
  startStableWindowMs: number
  /** 同时运行实例数上限；0 = 不限制，超出后启动请求排队等待空闲名额 */
  maxConcurrentInstances: number
  // xray 表示 Xray + sing-box 组合连接栈；mihomo 表示独立 Mihomo 连接栈。
  defaultConnectorType: 'xray' | 'mihomo' | string
  /** 全局自定义桥接 DNS；留空则使用节点/订阅 DNS。每行一个地址或整段 dns: YAML */
  bridgeCustomDns: string
}

export interface ProxyCheckTarget {
  id: string
  name: string
  type: string
  url: string
  parser?: string
  timeoutMs?: number
  expectedStatus?: number[]
}

export interface ProxyCheckSettings {
  bridgeStartTimeoutMs: number
  speedIntervalMinutes: number
  failureRetryMinutes: number
  speedConcurrency: number
  speedTargetId: string
  ipHealthTargetId: string
  targets: ProxyCheckTarget[]
  /** 后台自动探测：定时测速与虚拟分组健康探测，持续消耗流量；默认开启以保留自动故障切换 */
  backgroundAutoProbeEnabled?: boolean
}

export interface BrowserCore {
  coreId: string
  coreName: string
  corePath: string
  isDefault: boolean
}

export interface BrowserCoreInput {
  coreId: string
  coreName: string
  corePath: string
  isDefault: boolean
}

export interface BrowserCoreValidateResult {
  valid: boolean
  message: string
}

export interface BrowserProxy {
  proxyId: string
  proxyName: string
  proxyConfig: string
  preferredKernel?: 'auto' | 'xray' | 'sing-box' | 'mihomo' | string
  dnsServers?: string
  groupName?: string
  sortOrder?: number
  sourceId?: string
  sourceUrl?: string
  sourceNamePrefix?: string
  sourceAutoRefresh?: boolean
  sourceRefreshIntervalM?: number
  sourceLastRefreshAt?: string
  /** 该订阅源拉取订阅内容时使用的代理（导入时选定并持久化，刷新时复用；空为直连） */
  sourceFetchProxyId?: string
  /** 最近一次订阅刷新失败的错误信息（成功刷新后由后端清空） */
  sourceLastRefreshError?: string
  /** 订阅刷新后该节点已不在来源列表中（名称/国家都匹配不上），保留在池内但标记已失效 */
  sourceMissing?: boolean
  sourceMissingSince?: string
  lastLatencyMs?: number
  lastTestOk?: boolean
lastTestedAt?: string
  speedTestFingerprint?: string
  lastTestEngine?: string
  lastTestConnectorType?: string
  lastIPHealthJson?: string
}

/** 订阅源刷新结果（后端统一匹配逻辑：名称 → 同国家 → 标记已失效） */
export interface ProxySourceRefreshResult {
  sourceId: string
  sourceUrl: string
  fetched: number
  nameMatched: number
  countryMatched: number
  added: number
  markedMissing: number
  total: number
}

/** 清理已失效节点时被跳过的行：仍被实例绑定或虚拟分组引用 */
export interface ProxyMissingCleanupSkip {
  proxyId: string
  proxyName: string
  sourceId: string
  /** instance = 被实例绑定 / virtual_group = 被虚拟分组引用 */
  reason: string
  detail: string
}

/** 实例代理变更记录（自动故障切换 / 绑定自愈） */
export interface InstanceProxyChangeLog {
  id: number
  at: string
  profileId: string
  profileName: string
  groupId: string
  groupName: string
  fromProxyId: string
  toProxyId: string
  kind: string
  trigger: string
  status: string
  detail: string
}

export interface ProxyMissingCleanupResult {
  sourceId: string
  scanned: number
  deletable: number
  deleted: number
  skipped: ProxyMissingCleanupSkip[]
  dryRun: boolean
}

export interface BrowserProxyVirtualGroup {
  groupId: string
  groupName: string
  strategy: 'round_robin' | 'sticky' | string
  /** 当前实际使用的成员（降级切换会改写它） */
  selectedProxyId?: string
  /** 用户偏好节点，降级切换不改写，恢复后用于回切 */
  preferredProxyId?: string
  memberProxyIds: string[]
  memberGroupNames?: string[]
  /** 分组级预热代理隧道开关，默认关闭 */
  prewarmTunnelOnLaunch?: boolean
  sortOrder?: number
  createdAt?: string
  updatedAt?: string
}

export type ProxyVirtualGroupMemberState = 'unknown' | 'healthy' | 'suspect' | 'degraded' | 'recovering'

export interface ProxyVirtualGroupMemberHealth {
  proxyId: string
  proxyName?: string
  groupName?: string
  state: ProxyVirtualGroupMemberState | string
  latencyMs: number
  lastProbeAt?: string
  lastError?: string
  active?: boolean
  preferred?: boolean
}

export interface ProxyVirtualGroupHealth {
  groupId: string
  groupName: string
  strategy: string
  activeProxyId?: string
  preferredProxyId?: string
  total: number
  healthy: number
  suspect: number
  degraded: number
  /** 全组成员均已降级，启动会被拒绝 */
  allDegraded: boolean
  members: ProxyVirtualGroupMemberHealth[]
  updatedAt?: string
}

export interface ProxyVirtualGroupProbeResult {
  groupId: string
  tested: number
  healthy: number
  degraded: number
}

export interface ProxyIPHealthResult {
  proxyId: string
  ok: boolean
  source: string
  error: string
  ip: string
  fraudScore: number
  isResidential: boolean
  isBroadcast: boolean
  country: string
  region: string
  city: string
  asOrganization: string
  rawData: Record<string, any>
  updatedAt: string
}


export interface ProxyCoreDownloadProgress {
  core: string
  goos: string
  goarch: string
  phase: string
  progress: number
  message: string
}

export interface ProxyCoreStatusResult {
  core: string
  goos: string
  goarch: string
  installed: boolean
  configured: boolean
  active: boolean
  binaryPath: string
  source: string
  message: string
}

export interface ProxyCoreDownloadInfoResult {
  core: string
  goos: string
  goarch: string
  version: string
  repo: string
  releaseUrl: string
  downloadUrl: string
  assetName: string
  installDir: string
  binaryName: string
  message: string
}

export interface ProxyBridgeWarmupResult {
  proxyId: string
  ok: boolean
  engine: string
  socksUrl: string
  latencyMs: number
  error: string
}

export interface ProxySpeedTestResult {
  proxyId: string
  ok: boolean
  latencyMs: number
  engine?: string
  error: string
  testedAt?: string
  fingerprint?: string
}


export interface ProxyLocationOption {
  label: string
  timezone: string
  lang: string
}

export interface ProxyLocationResolveResult {
  proxyId: string
  ok: boolean
  auto: boolean
  source: string
  error: string
  ip: string
  country: string
  region: string
  city: string
  timezone: string
  lang: string
  health?: ProxyIPHealthResult
  alternates?: ProxyLocationOption[]
  resolvedAt: string
}

export interface BrowserCoreExtended {
  coreId: string
  chromeVersion: string
  instanceCount: number
}

export interface BrowserExtension {
  extensionId: string
  name: string
  version: string
  description: string
  iconDataUrl: string
  manifestJson: string
  sourceUrl: string
  installDir: string
  installMode: string
  packagePath: string
  packageHash: string
  enabled: boolean
  defaultInstall: boolean
  installedAt: string
  updatedAt: string
}

export interface BrowserExtensionLookupResult {
  extensionId: string
  name: string
  version: string
  description: string
  storeUrl: string
  installable: boolean
  message: string
}

export interface BrowserProfileExtensionSettings {
  profileId: string
  configured: boolean
  extensionIds: string[]
  updatedAt: string
}

export interface CookieInfo {
  name: string
  value: string
  domain: string
  path: string
  expires: number
  httpOnly: boolean
  secure: boolean
  sameSite: string
}

export interface SnapshotInfo {
  snapshotId: string
  profileId: string
  name: string
  sizeMB: number
  createdAt: string
}

export interface BrowserBookmark {
  name: string
  url: string
  openOnStart?: boolean
}

export interface BookmarkSyncResult {
  total: number
  synced: number
  skipped: number
  failed: number
  skippedList: string[]
  failedList: string[]
}


// 分组相关类型
export interface BrowserGroup {
  groupId: string
  groupName: string
  parentId: string
  sortOrder: number
  createdAt: string
  updatedAt: string
}

export interface BrowserGroupInput {
  groupName: string
  parentId: string
  sortOrder: number
}

export interface BrowserGroupWithCount extends BrowserGroup {
  instanceCount: number
}

