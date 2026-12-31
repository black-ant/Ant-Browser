export namespace automation {
	
	export class ScriptPublicAPIVariable {
	    name: string;
	    defaultValue: string;
	    description: string;
	    required: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScriptPublicAPIVariable(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.defaultValue = source["defaultValue"];
	        this.description = source["description"];
	        this.required = source["required"];
	    }
	}
	export class ScriptPublicAPIConfig {
	    enabled: boolean;
	    method: string;
	    path: string;
	    requestMode: string;
	    responseMode: string;
	    timeoutMs: number;
	    requestBodyText: string;
	    responseBodyText: string;
	    variables: ScriptPublicAPIVariable[];
	
	    static createFrom(source: any = {}) {
	        return new ScriptPublicAPIConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.method = source["method"];
	        this.path = source["path"];
	        this.requestMode = source["requestMode"];
	        this.responseMode = source["responseMode"];
	        this.timeoutMs = source["timeoutMs"];
	        this.requestBodyText = source["requestBodyText"];
	        this.responseBodyText = source["responseBodyText"];
	        this.variables = this.convertValues(source["variables"], ScriptPublicAPIVariable);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ScriptSource {
	    type: string;
	    uri: string;
	    ref: string;
	    path: string;
	    importedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.uri = source["uri"];
	        this.ref = source["ref"];
	        this.path = source["path"];
	        this.importedAt = source["importedAt"];
	    }
	}
	export class ScriptTargetSelector {
	    code: string;
	    profileId: string;
	    profileName: string;
	    groupId: string;
	    keywords: string[];
	    tags: string[];
	
	    static createFrom(source: any = {}) {
	        return new ScriptTargetSelector(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.profileId = source["profileId"];
	        this.profileName = source["profileName"];
	        this.groupId = source["groupId"];
	        this.keywords = source["keywords"];
	        this.tags = source["tags"];
	    }
	}
	export class ScriptTargetConfig {
	    mode: string;
	    selector: ScriptTargetSelector;
	    templateSelector: ScriptTargetSelector;
	    createNameTemplate: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptTargetConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.selector = this.convertValues(source["selector"], ScriptTargetSelector);
	        this.templateSelector = this.convertValues(source["templateSelector"], ScriptTargetSelector);
	        this.createNameTemplate = source["createNameTemplate"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ScriptRecord {
	    packageFormat: string;
	    manifestVersion: number;
	    id: string;
	    name: string;
	    description: string;
	    type: string;
	    status: string;
	    entryFile: string;
	    tags: string[];
	    selectorText: string;
	    paramsText: string;
	    scriptText: string;
	    notes: string;
	    targetConfig: ScriptTargetConfig;
	    publicAPI: ScriptPublicAPIConfig;
	    source: ScriptSource;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.packageFormat = source["packageFormat"];
	        this.manifestVersion = source["manifestVersion"];
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.type = source["type"];
	        this.status = source["status"];
	        this.entryFile = source["entryFile"];
	        this.tags = source["tags"];
	        this.selectorText = source["selectorText"];
	        this.paramsText = source["paramsText"];
	        this.scriptText = source["scriptText"];
	        this.notes = source["notes"];
	        this.targetConfig = this.convertValues(source["targetConfig"], ScriptTargetConfig);
	        this.publicAPI = this.convertValues(source["publicAPI"], ScriptPublicAPIConfig);
	        this.source = this.convertValues(source["source"], ScriptSource);
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ScriptRunRecord {
	    id: string;
	    scriptId: string;
	    scriptName: string;
	    scriptType: string;
	    status: string;
	    summary: string;
	    error: string;
	    resultText: string;
	    logText: string;
	    startedAt: string;
	    finishedAt: string;
	    durationMs: number;
	
	    static createFrom(source: any = {}) {
	        return new ScriptRunRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.scriptId = source["scriptId"];
	        this.scriptName = source["scriptName"];
	        this.scriptType = source["scriptType"];
	        this.status = source["status"];
	        this.summary = source["summary"];
	        this.error = source["error"];
	        this.resultText = source["resultText"];
	        this.logText = source["logText"];
	        this.startedAt = source["startedAt"];
	        this.finishedAt = source["finishedAt"];
	        this.durationMs = source["durationMs"];
	    }
	}
	export class ScriptRunRequest {
	    scriptId: string;
	    selectorText: string;
	    targetMode?: string;
	    targetInput?: any;
	    paramsText: string;
	    useScriptSelector: boolean;
	    useScriptParams: boolean;
	    timeoutMs?: number;
	
	    static createFrom(source: any = {}) {
	        return new ScriptRunRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scriptId = source["scriptId"];
	        this.selectorText = source["selectorText"];
	        this.targetMode = source["targetMode"];
	        this.targetInput = source["targetInput"];
	        this.paramsText = source["paramsText"];
	        this.useScriptSelector = source["useScriptSelector"];
	        this.useScriptParams = source["useScriptParams"];
	        this.timeoutMs = source["timeoutMs"];
	    }
	}
	
	

}

export namespace backend {
	
	export class AppDownloadedUpdate {
	    version: string;
	    assetName: string;
	    installerPath: string;
	
	    static createFrom(source: any = {}) {
	        return new AppDownloadedUpdate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.assetName = source["assetName"];
	        this.installerPath = source["installerPath"];
	    }
	}
	export class AppUpdateAsset {
	    name: string;
	    url: string;
	    sha256: string;
	
	    static createFrom(source: any = {}) {
	        return new AppUpdateAsset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.sha256 = source["sha256"];
	    }
	}
	export class AppUpdateInfo {
	    ok: boolean;
	    currentVersion: string;
	    latestVersion: string;
	    updateAvailable: boolean;
	    releaseUrl: string;
	    notesUrl: string;
	    force: boolean;
	    assets: Record<string, AppUpdateAsset>;
	    versions: string[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new AppUpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.updateAvailable = source["updateAvailable"];
	        this.releaseUrl = source["releaseUrl"];
	        this.notesUrl = source["notesUrl"];
	        this.force = source["force"];
	        this.assets = this.convertValues(source["assets"], AppUpdateAsset, true);
	        this.versions = source["versions"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AutomationScriptImportIssue {
	    path: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new AutomationScriptImportIssue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.message = source["message"];
	    }
	}
	export class AutomationScriptBatchImportResult {
	    imported: automation.ScriptRecord[];
	    failed: AutomationScriptImportIssue[];
	    scanned: number;
	
	    static createFrom(source: any = {}) {
	        return new AutomationScriptBatchImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imported = this.convertValues(source["imported"], automation.ScriptRecord);
	        this.failed = this.convertValues(source["failed"], AutomationScriptImportIssue);
	        this.scanned = source["scanned"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class AutomationScriptPublicAPIInvokeInput {
	    url: string;
	    method: string;
	    bodyText: string;
	    apiKey: string;
	    authHeader: string;
	    timeoutMs: number;
	
	    static createFrom(source: any = {}) {
	        return new AutomationScriptPublicAPIInvokeInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.method = source["method"];
	        this.bodyText = source["bodyText"];
	        this.apiKey = source["apiKey"];
	        this.authHeader = source["authHeader"];
	        this.timeoutMs = source["timeoutMs"];
	    }
	}
	export class AutomationScriptPublicAPIInvokeResult {
	    ok: boolean;
	    status: number;
	    statusText: string;
	    bodyText: string;
	    bodyJson: any;
	
	    static createFrom(source: any = {}) {
	        return new AutomationScriptPublicAPIInvokeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.status = source["status"];
	        this.statusText = source["statusText"];
	        this.bodyText = source["bodyText"];
	        this.bodyJson = source["bodyJson"];
	    }
	}
	export class BackupLocalHistoryItem {
	    name: string;
	    path: string;
	    size: number;
	    modifiedAt: string;
	    createdAt?: string;
	    metadataAvailable: boolean;
	    metadataError?: string;
	    metadataOrphan?: boolean;
	    appName?: string;
	    appVersion?: string;
	    packageType?: string;
	    profileCount?: number;
	    profileNames?: string[];
	
	    static createFrom(source: any = {}) {
	        return new BackupLocalHistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.modifiedAt = source["modifiedAt"];
	        this.createdAt = source["createdAt"];
	        this.metadataAvailable = source["metadataAvailable"];
	        this.metadataError = source["metadataError"];
	        this.metadataOrphan = source["metadataOrphan"];
	        this.appName = source["appName"];
	        this.appVersion = source["appVersion"];
	        this.packageType = source["packageType"];
	        this.profileCount = source["profileCount"];
	        this.profileNames = source["profileNames"];
	    }
	}
	export class BackupLocalSettings {
	    localDirectory: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupLocalSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.localDirectory = source["localDirectory"];
	    }
	}
	export class BackupSelectLocalDirectoryResult {
	    cancelled: boolean;
	    localDirectory: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupSelectLocalDirectoryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cancelled = source["cancelled"];
	        this.localDirectory = source["localDirectory"];
	    }
	}
	export class BookmarkSyncResult {
	    total: number;
	    synced: number;
	    skipped: number;
	    failed: number;
	    skippedList: string[];
	    failedList: string[];
	
	    static createFrom(source: any = {}) {
	        return new BookmarkSyncResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.synced = source["synced"];
	        this.skipped = source["skipped"];
	        this.failed = source["failed"];
	        this.skippedList = source["skippedList"];
	        this.failedList = source["failedList"];
	    }
	}
	export class BrowserExtensionManualDownloadFile {
	    fileName: string;
	    filePath: string;
	    sizeBytes: number;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserExtensionManualDownloadFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.filePath = source["filePath"];
	        this.sizeBytes = source["sizeBytes"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class BrowserExtensionManualInstallGuide {
	    extensionId: string;
	    storeUrl: string;
	    downloadUrl: string;
	    downloadDir: string;
	    fileName: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserExtensionManualInstallGuide(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.extensionId = source["extensionId"];
	        this.storeUrl = source["storeUrl"];
	        this.downloadUrl = source["downloadUrl"];
	        this.downloadDir = source["downloadDir"];
	        this.fileName = source["fileName"];
	    }
	}
	export class BrowserExtensionWebStoreRequest {
	    query: string;
	    useProxy: boolean;
	    proxyConfig: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserExtensionWebStoreRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.useProxy = source["useProxy"];
	        this.proxyConfig = source["proxyConfig"];
	    }
	}
	export class BrowserFingerprintCapabilityItem {
	    arg: string;
	    label: string;
	    sample: string;
	    runtimeArg: string;
	    support: Record<string, string>;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintCapabilityItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.arg = source["arg"];
	        this.label = source["label"];
	        this.sample = source["sample"];
	        this.runtimeArg = source["runtimeArg"];
	        this.support = source["support"];
	        this.note = source["note"];
	    }
	}
	export class BrowserFingerprintCapabilityGroup {
	    key: string;
	    label: string;
	    items: BrowserFingerprintCapabilityItem[];
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintCapabilityGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.items = this.convertValues(source["items"], BrowserFingerprintCapabilityItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class BrowserFingerprintCapabilityRow {
	    capability: string;
	    status: string;
	    inputArg: string;
	    runtimeArg: string;
	    action: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintCapabilityRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.capability = source["capability"];
	        this.status = source["status"];
	        this.inputArg = source["inputArg"];
	        this.runtimeArg = source["runtimeArg"];
	        this.action = source["action"];
	        this.note = source["note"];
	    }
	}
	export class BrowserFingerprintCapabilityReport {
	    profileId: string;
	    coreId: string;
	    coreName: string;
	    chromeVersion: string;
	    chromeMajor: number;
	    versionStatus: string;
	    rawArgs: string[];
	    launchArgs: string[];
	    rows: BrowserFingerprintCapabilityRow[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintCapabilityReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.coreId = source["coreId"];
	        this.coreName = source["coreName"];
	        this.chromeVersion = source["chromeVersion"];
	        this.chromeMajor = source["chromeMajor"];
	        this.versionStatus = source["versionStatus"];
	        this.rawArgs = source["rawArgs"];
	        this.launchArgs = source["launchArgs"];
	        this.rows = this.convertValues(source["rows"], BrowserFingerprintCapabilityRow);
	        this.warnings = source["warnings"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class BrowserFingerprintCapabilityVersion {
	    key: string;
	    label: string;
	    minMajor: number;
	    maxMajor: number;
	    source: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintCapabilityVersion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.minMajor = source["minMajor"];
	        this.maxMajor = source["maxMajor"];
	        this.source = source["source"];
	        this.note = source["note"];
	    }
	}
	export class BrowserFingerprintCapabilityTable {
	    schemaVersion: number;
	    updatedAt: string;
	    notes: string[];
	    currentVersionKey: string;
	    currentMajor: number;
	    versions: BrowserFingerprintCapabilityVersion[];
	    groups: BrowserFingerprintCapabilityGroup[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintCapabilityTable(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.updatedAt = source["updatedAt"];
	        this.notes = source["notes"];
	        this.currentVersionKey = source["currentVersionKey"];
	        this.currentMajor = source["currentMajor"];
	        this.versions = this.convertValues(source["versions"], BrowserFingerprintCapabilityVersion);
	        this.groups = this.convertValues(source["groups"], BrowserFingerprintCapabilityGroup);
	        this.warnings = source["warnings"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class BrowserFingerprintExpectedInfo {
	    language: string;
	    acceptLanguage: string;
	    timezone: string;
	    hardwareConcurrency: string;
	    deviceMemory: string;
	    colorDepth: string;
	    touchPoints: string;
	    windowSize: string;
	    brand: string;
	    brandVersion: string;
	    platform: string;
	    platformVersion: string;
	    seed: string;
	    disableSpoofing: string;
	    webrtcPolicy: string;
	    doNotTrack: string;
	    mediaDevices: string;
	    canvasNoise: string;
	    audioNoise: string;
	    clientRectsNoise: string;
	    fontList: string;
	    webglVendor: string;
	    webglRenderer: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintExpectedInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.acceptLanguage = source["acceptLanguage"];
	        this.timezone = source["timezone"];
	        this.hardwareConcurrency = source["hardwareConcurrency"];
	        this.deviceMemory = source["deviceMemory"];
	        this.colorDepth = source["colorDepth"];
	        this.touchPoints = source["touchPoints"];
	        this.windowSize = source["windowSize"];
	        this.brand = source["brand"];
	        this.brandVersion = source["brandVersion"];
	        this.platform = source["platform"];
	        this.platformVersion = source["platformVersion"];
	        this.seed = source["seed"];
	        this.disableSpoofing = source["disableSpoofing"];
	        this.webrtcPolicy = source["webrtcPolicy"];
	        this.doNotTrack = source["doNotTrack"];
	        this.mediaDevices = source["mediaDevices"];
	        this.canvasNoise = source["canvasNoise"];
	        this.audioNoise = source["audioNoise"];
	        this.clientRectsNoise = source["clientRectsNoise"];
	        this.fontList = source["fontList"];
	        this.webglVendor = source["webglVendor"];
	        this.webglRenderer = source["webglRenderer"];
	    }
	}
	export class BrowserFingerprintRuntimeInfo {
	    language: string;
	    languages: string[];
	    timezone: string;
	    hardwareConcurrency: number;
	    deviceMemory: number;
	    maxTouchPoints: number;
	    doNotTrack: string;
	    mediaDeviceCount: number;
	    platform: string;
	    userAgent: string;
	    userAgentData: string;
	    webdriver: boolean;
	    screenWidth: number;
	    screenHeight: number;
	    colorDepth: number;
	    innerWidth: number;
	    innerHeight: number;
	    outerWidth: number;
	    outerHeight: number;
	    devicePixelRatio: number;
	    webglVendor: string;
	    webglRenderer: string;
	    canvasHash: string;
	    audioHash: string;
	    clientRectsHash: string;
	    plugins: string[];
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintRuntimeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.languages = source["languages"];
	        this.timezone = source["timezone"];
	        this.hardwareConcurrency = source["hardwareConcurrency"];
	        this.deviceMemory = source["deviceMemory"];
	        this.maxTouchPoints = source["maxTouchPoints"];
	        this.doNotTrack = source["doNotTrack"];
	        this.mediaDeviceCount = source["mediaDeviceCount"];
	        this.platform = source["platform"];
	        this.userAgent = source["userAgent"];
	        this.userAgentData = source["userAgentData"];
	        this.webdriver = source["webdriver"];
	        this.screenWidth = source["screenWidth"];
	        this.screenHeight = source["screenHeight"];
	        this.colorDepth = source["colorDepth"];
	        this.innerWidth = source["innerWidth"];
	        this.innerHeight = source["innerHeight"];
	        this.outerWidth = source["outerWidth"];
	        this.outerHeight = source["outerHeight"];
	        this.devicePixelRatio = source["devicePixelRatio"];
	        this.webglVendor = source["webglVendor"];
	        this.webglRenderer = source["webglRenderer"];
	        this.canvasHash = source["canvasHash"];
	        this.audioHash = source["audioHash"];
	        this.clientRectsHash = source["clientRectsHash"];
	        this.plugins = source["plugins"];
	    }
	}
	export class BrowserFingerprintCheckResult {
	    profileId: string;
	    runtime: BrowserFingerprintRuntimeInfo;
	    expected: BrowserFingerprintExpectedInfo;
	
	    static createFrom(source: any = {}) {
	        return new BrowserFingerprintCheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.runtime = this.convertValues(source["runtime"], BrowserFingerprintRuntimeInfo);
	        this.expected = this.convertValues(source["expected"], BrowserFingerprintExpectedInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class CookieInfo {
	    name: string;
	    value: string;
	    domain: string;
	    path: string;
	    url?: string;
	    expires: number;
	    httpOnly: boolean;
	    secure: boolean;
	    sameSite: string;
	    priority?: string;
	    sameParty?: boolean;
	    sourceScheme?: string;
	    sourcePort?: number;
	    hostOnly?: boolean;
	    session?: boolean;
	    partitionKey?: number[];
	
	    static createFrom(source: any = {}) {
	        return new CookieInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.domain = source["domain"];
	        this.path = source["path"];
	        this.url = source["url"];
	        this.expires = source["expires"];
	        this.httpOnly = source["httpOnly"];
	        this.secure = source["secure"];
	        this.sameSite = source["sameSite"];
	        this.priority = source["priority"];
	        this.sameParty = source["sameParty"];
	        this.sourceScheme = source["sourceScheme"];
	        this.sourcePort = source["sourcePort"];
	        this.hostOnly = source["hostOnly"];
	        this.session = source["session"];
	        this.partitionKey = source["partitionKey"];
	    }
	}
	export class CoreDownloadChannel {
	    id: string;
	    name: string;
	    releasesUrl: string;
	    repo: string;
	    isDefault: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CoreDownloadChannel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.releasesUrl = source["releasesUrl"];
	        this.repo = source["repo"];
	        this.isDefault = source["isDefault"];
	    }
	}
	export class CoreReleaseTag {
	    tag: string;
	    name: string;
	    assetName: string;
	    downloadUrl: string;
	    releasesUrl: string;
	    publishedAt: string;
	    prerelease: boolean;
	    namePlaceholder: string;
	
	    static createFrom(source: any = {}) {
	        return new CoreReleaseTag(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tag = source["tag"];
	        this.name = source["name"];
	        this.assetName = source["assetName"];
	        this.downloadUrl = source["downloadUrl"];
	        this.releasesUrl = source["releasesUrl"];
	        this.publishedAt = source["publishedAt"];
	        this.prerelease = source["prerelease"];
	        this.namePlaceholder = source["namePlaceholder"];
	    }
	}
	export class CoreReleaseTagsResult {
	    channel: string;
	    repo: string;
	    targetLabel: string;
	    tags: CoreReleaseTag[];
	
	    static createFrom(source: any = {}) {
	        return new CoreReleaseTagsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.channel = source["channel"];
	        this.repo = source["repo"];
	        this.targetLabel = source["targetLabel"];
	        this.tags = this.convertValues(source["tags"], CoreReleaseTag);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GroupPrewarmConfig {
	    groupName: string;
	    prewarmTunnelOnLaunch: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GroupPrewarmConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupName = source["groupName"];
	        this.prewarmTunnelOnLaunch = source["prewarmTunnelOnLaunch"];
	    }
	}
	export class ProfilePackageExportOptions {
	    portableSessionPassword?: string;
	    portableSessionPlain?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageExportOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.portableSessionPassword = source["portableSessionPassword"];
	        this.portableSessionPlain = source["portableSessionPlain"];
	    }
	}
	export class ProfilePackageExportResult {
	    cancelled: boolean;
	    zipPath: string;
	    profileCount: number;
	    fileCount: number;
	    portableSessionProfileCount?: number;
	    portableSessionWarning?: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cancelled = source["cancelled"];
	        this.zipPath = source["zipPath"];
	        this.profileCount = source["profileCount"];
	        this.fileCount = source["fileCount"];
	        this.portableSessionProfileCount = source["portableSessionProfileCount"];
	        this.portableSessionWarning = source["portableSessionWarning"];
	        this.message = source["message"];
	    }
	}
	export class ProfilePackageImportAction {
	    sourceProfileId: string;
	    sourceIndex: number;
	    mode: string;
	    profileName: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageImportAction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceProfileId = source["sourceProfileId"];
	        this.sourceIndex = source["sourceIndex"];
	        this.mode = source["mode"];
	        this.profileName = source["profileName"];
	    }
	}
	export class ProfilePackageImportConflict {
	    sourceProfileId: string;
	    sourceProfileName: string;
	    targetProfileId: string;
	    targetProfileName: string;
	    matchType: string;
	    targetRunning: boolean;
	    targetDeleted: boolean;
	    ambiguous: boolean;
	    targetMatches: number;
	    sourceTargetCollision: boolean;
	    sourceNameCollision: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageImportConflict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceProfileId = source["sourceProfileId"];
	        this.sourceProfileName = source["sourceProfileName"];
	        this.targetProfileId = source["targetProfileId"];
	        this.targetProfileName = source["targetProfileName"];
	        this.matchType = source["matchType"];
	        this.targetRunning = source["targetRunning"];
	        this.targetDeleted = source["targetDeleted"];
	        this.ambiguous = source["ambiguous"];
	        this.targetMatches = source["targetMatches"];
	        this.sourceTargetCollision = source["sourceTargetCollision"];
	        this.sourceNameCollision = source["sourceNameCollision"];
	    }
	}
	export class ProfilePackageImportOptions {
	    actions?: ProfilePackageImportAction[];
	    conflictMode: string;
	    confirmConflict: boolean;
	    portableSessionPassword?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageImportOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actions = this.convertValues(source["actions"], ProfilePackageImportAction);
	        this.conflictMode = source["conflictMode"];
	        this.confirmConflict = source["confirmConflict"];
	        this.portableSessionPassword = source["portableSessionPassword"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProfilePackageImportPreviewProfile {
	    sourceIndex: number;
	    sourceProfileId: string;
	    sourceProfileName: string;
	    targetProfileId: string;
	    targetProfileName: string;
	    matchType: string;
	    targetRunning: boolean;
	    targetDeleted: boolean;
	    ambiguous: boolean;
	    targetMatches: number;
	    sourceTargetCollision: boolean;
	    sourceNameCollision: boolean;
	    suggestedAction: string;
	    suggestedProfileName: string;
	    canOverwrite: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageImportPreviewProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceIndex = source["sourceIndex"];
	        this.sourceProfileId = source["sourceProfileId"];
	        this.sourceProfileName = source["sourceProfileName"];
	        this.targetProfileId = source["targetProfileId"];
	        this.targetProfileName = source["targetProfileName"];
	        this.matchType = source["matchType"];
	        this.targetRunning = source["targetRunning"];
	        this.targetDeleted = source["targetDeleted"];
	        this.ambiguous = source["ambiguous"];
	        this.targetMatches = source["targetMatches"];
	        this.sourceTargetCollision = source["sourceTargetCollision"];
	        this.sourceNameCollision = source["sourceNameCollision"];
	        this.suggestedAction = source["suggestedAction"];
	        this.suggestedProfileName = source["suggestedProfileName"];
	        this.canOverwrite = source["canOverwrite"];
	    }
	}
	export class ProfilePackageImportPreview {
	    profiles: ProfilePackageImportPreviewProfile[];
	    cancelled: boolean;
	    zipPath: string;
	    profileCount: number;
	    conflictCount: number;
	    canOverwrite: boolean;
	    conflicts: ProfilePackageImportConflict[];
	    portableSessionAvailable: boolean;
	    portableSessionProfileCount: number;
	    portableSessionEncrypted: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profiles = this.convertValues(source["profiles"], ProfilePackageImportPreviewProfile);
	        this.cancelled = source["cancelled"];
	        this.zipPath = source["zipPath"];
	        this.profileCount = source["profileCount"];
	        this.conflictCount = source["conflictCount"];
	        this.canOverwrite = source["canOverwrite"];
	        this.conflicts = this.convertValues(source["conflicts"], ProfilePackageImportConflict);
	        this.portableSessionAvailable = source["portableSessionAvailable"];
	        this.portableSessionProfileCount = source["portableSessionProfileCount"];
	        this.portableSessionEncrypted = source["portableSessionEncrypted"];
	        this.message = source["message"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ProfilePackageImportResult {
	    renamedCount: number;
	    cancelled: boolean;
	    importedCount: number;
	    createdCount: number;
	    overwrittenCount: number;
	    profileMappings: Record<string, string>;
	    warnings: string[];
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePackageImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.renamedCount = source["renamedCount"];
	        this.cancelled = source["cancelled"];
	        this.importedCount = source["importedCount"];
	        this.createdCount = source["createdCount"];
	        this.overwrittenCount = source["overwrittenCount"];
	        this.profileMappings = source["profileMappings"];
	        this.warnings = source["warnings"];
	        this.message = source["message"];
	    }
	}
	export class ProxyBridgeWarmupResult {
	    proxyId: string;
	    ok: boolean;
	    engine: string;
	    socksUrl: string;
	    latencyMs: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyBridgeWarmupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.ok = source["ok"];
	        this.engine = source["engine"];
	        this.socksUrl = source["socksUrl"];
	        this.latencyMs = source["latencyMs"];
	        this.error = source["error"];
	    }
	}
	export class ProxyBrowserProbeRequest {
	    proxyId: string;
	    urls: string[];
	    concurrency: number;
	    timeoutMs: number;
	
	    static createFrom(source: any = {}) {
	        return new ProxyBrowserProbeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.urls = source["urls"];
	        this.concurrency = source["concurrency"];
	        this.timeoutMs = source["timeoutMs"];
	    }
	}
	export class ProxyBrowserProbeResult {
	    proxyId: string;
	    ok: boolean;
	    totalMs: number;
	    averageMs: number;
	    p95Ms: number;
	    bytes: number;
	    completed: number;
	    failed: number;
	    concurrency: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyBrowserProbeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.ok = source["ok"];
	        this.totalMs = source["totalMs"];
	        this.averageMs = source["averageMs"];
	        this.p95Ms = source["p95Ms"];
	        this.bytes = source["bytes"];
	        this.completed = source["completed"];
	        this.failed = source["failed"];
	        this.concurrency = source["concurrency"];
	        this.error = source["error"];
	    }
	}
	export class ProxyCoreDownloadInfoResult {
	    core: string;
	    goos: string;
	    goarch: string;
	    version: string;
	    repo: string;
	    releaseUrl: string;
	    downloadUrl: string;
	    assetName: string;
	    installDir: string;
	    binaryName: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyCoreDownloadInfoResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.core = source["core"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.version = source["version"];
	        this.repo = source["repo"];
	        this.releaseUrl = source["releaseUrl"];
	        this.downloadUrl = source["downloadUrl"];
	        this.assetName = source["assetName"];
	        this.installDir = source["installDir"];
	        this.binaryName = source["binaryName"];
	        this.message = source["message"];
	    }
	}
	export class ProxyCoreDownloadRequest {
	    core: string;
	    goos: string;
	    goarch: string;
	    proxyConfig: string;
	    version: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyCoreDownloadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.core = source["core"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.proxyConfig = source["proxyConfig"];
	        this.version = source["version"];
	    }
	}
	export class ProxyCoreStatusResult {
	    core: string;
	    goos: string;
	    goarch: string;
	    installed: boolean;
	    configured: boolean;
	    active: boolean;
	    binaryPath: string;
	    source: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyCoreStatusResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.core = source["core"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.installed = source["installed"];
	        this.configured = source["configured"];
	        this.active = source["active"];
	        this.binaryPath = source["binaryPath"];
	        this.source = source["source"];
	        this.message = source["message"];
	    }
	}
	export class ProxyIPHealthResult {
	    proxyId: string;
	    ok: boolean;
	    source: string;
	    error: string;
	    ip: string;
	    fraudScore: number;
	    isResidential: boolean;
	    isBroadcast: boolean;
	    country: string;
	    region: string;
	    city: string;
	    asOrganization: string;
	    rawData: Record<string, any>;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyIPHealthResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.ok = source["ok"];
	        this.source = source["source"];
	        this.error = source["error"];
	        this.ip = source["ip"];
	        this.fraudScore = source["fraudScore"];
	        this.isResidential = source["isResidential"];
	        this.isBroadcast = source["isBroadcast"];
	        this.country = source["country"];
	        this.region = source["region"];
	        this.city = source["city"];
	        this.asOrganization = source["asOrganization"];
	        this.rawData = source["rawData"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ProxyLocationOption {
	    label: string;
	    timezone: string;
	    lang: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyLocationOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.timezone = source["timezone"];
	        this.lang = source["lang"];
	    }
	}
	export class ProxyLocationResolveResult {
	    proxyId: string;
	    ok: boolean;
	    auto: boolean;
	    source: string;
	    error: string;
	    ip: string;
	    country: string;
	    region: string;
	    city: string;
	    timezone: string;
	    lang: string;
	    health?: ProxyIPHealthResult;
	    alternates?: ProxyLocationOption[];
	    resolvedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyLocationResolveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.ok = source["ok"];
	        this.auto = source["auto"];
	        this.source = source["source"];
	        this.error = source["error"];
	        this.ip = source["ip"];
	        this.country = source["country"];
	        this.region = source["region"];
	        this.city = source["city"];
	        this.timezone = source["timezone"];
	        this.lang = source["lang"];
	        this.health = this.convertValues(source["health"], ProxyIPHealthResult);
	        this.alternates = this.convertValues(source["alternates"], ProxyLocationOption);
	        this.resolvedAt = source["resolvedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProxyMissingCleanupSkip {
	    proxyId: string;
	    proxyName: string;
	    sourceId: string;
	    reason: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyMissingCleanupSkip(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.proxyName = source["proxyName"];
	        this.sourceId = source["sourceId"];
	        this.reason = source["reason"];
	        this.detail = source["detail"];
	    }
	}
	export class ProxyMissingCleanupResult {
	    sourceId: string;
	    scanned: number;
	    deletable: number;
	    deleted: number;
	    skipped: ProxyMissingCleanupSkip[];
	    dryRun: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProxyMissingCleanupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceId = source["sourceId"];
	        this.scanned = source["scanned"];
	        this.deletable = source["deletable"];
	        this.deleted = source["deleted"];
	        this.skipped = this.convertValues(source["skipped"], ProxyMissingCleanupSkip);
	        this.dryRun = source["dryRun"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ProxyReferenceHealReport {
	    profileBindingsCleared: number;
	    fetchProxiesCleared: number;
	    profileGroupsCleared: number;
	
	    static createFrom(source: any = {}) {
	        return new ProxyReferenceHealReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileBindingsCleared = source["profileBindingsCleared"];
	        this.fetchProxiesCleared = source["fetchProxiesCleared"];
	        this.profileGroupsCleared = source["profileGroupsCleared"];
	    }
	}
	export class ProxyRefreshPair {
	    oldName: string;
	    newName: string;
	    match: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyRefreshPair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.oldName = source["oldName"];
	        this.newName = source["newName"];
	        this.match = source["match"];
	    }
	}
	export class ProxySourceRefreshResult {
	    sourceId: string;
	    sourceUrl: string;
	    fetched: number;
	    nameMatched: number;
	    countryMatched: number;
	    endpointMatched: number;
	    added: number;
	    pairs?: ProxyRefreshPair[];
	    markedMissing: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new ProxySourceRefreshResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceId = source["sourceId"];
	        this.sourceUrl = source["sourceUrl"];
	        this.fetched = source["fetched"];
	        this.nameMatched = source["nameMatched"];
	        this.countryMatched = source["countryMatched"];
	        this.endpointMatched = source["endpointMatched"];
	        this.added = source["added"];
	        this.pairs = this.convertValues(source["pairs"], ProxyRefreshPair);
	        this.markedMissing = source["markedMissing"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProxyTestResult {
	    proxyId: string;
	    ok: boolean;
	    latencyMs: number;
	    engine: string;
	    error: string;
	    fingerprint: string;
	    testedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.ok = source["ok"];
	        this.latencyMs = source["latencyMs"];
	        this.engine = source["engine"];
	        this.error = source["error"];
	        this.fingerprint = source["fingerprint"];
	        this.testedAt = source["testedAt"];
	    }
	}
	export class ProxyValidationResult {
	    supported: boolean;
	    errorMsg: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyValidationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.supported = source["supported"];
	        this.errorMsg = source["errorMsg"];
	    }
	}
	export class ProxyVirtualGroupMemberHealth {
	    proxyId: string;
	    proxyName: string;
	    groupName: string;
	    state: string;
	    latencyMs: number;
	    lastProbeAt: string;
	    lastError: string;
	    active: boolean;
	    preferred: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProxyVirtualGroupMemberHealth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.proxyName = source["proxyName"];
	        this.groupName = source["groupName"];
	        this.state = source["state"];
	        this.latencyMs = source["latencyMs"];
	        this.lastProbeAt = source["lastProbeAt"];
	        this.lastError = source["lastError"];
	        this.active = source["active"];
	        this.preferred = source["preferred"];
	    }
	}
	export class ProxyVirtualGroupHealth {
	    groupId: string;
	    groupName: string;
	    strategy: string;
	    activeProxyId: string;
	    preferredProxyId: string;
	    total: number;
	    healthy: number;
	    suspect: number;
	    degraded: number;
	    allDegraded: boolean;
	    members: ProxyVirtualGroupMemberHealth[];
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyVirtualGroupHealth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupId = source["groupId"];
	        this.groupName = source["groupName"];
	        this.strategy = source["strategy"];
	        this.activeProxyId = source["activeProxyId"];
	        this.preferredProxyId = source["preferredProxyId"];
	        this.total = source["total"];
	        this.healthy = source["healthy"];
	        this.suspect = source["suspect"];
	        this.degraded = source["degraded"];
	        this.allDegraded = source["allDegraded"];
	        this.members = this.convertValues(source["members"], ProxyVirtualGroupMemberHealth);
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ProxyVirtualGroupProbeResult {
	    groupId: string;
	    tested: number;
	    healthy: number;
	    degraded: number;
	
	    static createFrom(source: any = {}) {
	        return new ProxyVirtualGroupProbeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupId = source["groupId"];
	        this.tested = source["tested"];
	        this.healthy = source["healthy"];
	        this.degraded = source["degraded"];
	    }
	}
	export class SnapshotInfo {
	    snapshotId: string;
	    profileId: string;
	    name: string;
	    sizeMB: number;
	    createdAt: string;
	    filePath?: string;
	
	    static createFrom(source: any = {}) {
	        return new SnapshotInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.snapshotId = source["snapshotId"];
	        this.profileId = source["profileId"];
	        this.name = source["name"];
	        this.sizeMB = source["sizeMB"];
	        this.createdAt = source["createdAt"];
	        this.filePath = source["filePath"];
	    }
	}
	export class UpdatePendingInfo {
	    version: string;
	    installerPath: string;
	    pid: number;
	    createdAt: string;
	    missing: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdatePendingInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.installerPath = source["installerPath"];
	        this.pid = source["pid"];
	        this.createdAt = source["createdAt"];
	        this.missing = source["missing"];
	    }
	}

}

export namespace backup {
	
	export class ManifestEntry {
	    id: string;
	    category: string;
	    entryType: string;
	    required: boolean;
	    coreId?: string;
	    archivePath: string;
	    fileCount?: number;
	    byteSize?: number;
	    sha256?: string;
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new ManifestEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.category = source["category"];
	        this.entryType = source["entryType"];
	        this.required = source["required"];
	        this.coreId = source["coreId"];
	        this.archivePath = source["archivePath"];
	        this.fileCount = source["fileCount"];
	        this.byteSize = source["byteSize"];
	        this.sha256 = source["sha256"];
	        this.description = source["description"];
	    }
	}
	export class ManifestAppInfo {
	    name: string;
	    version: string;
	
	    static createFrom(source: any = {}) {
	        return new ManifestAppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	    }
	}
	export class Manifest {
	    format: string;
	    manifestVersion: number;
	    createdAt: string;
	    app: ManifestAppInfo;
	    entries: ManifestEntry[];
	
	    static createFrom(source: any = {}) {
	        return new Manifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.manifestVersion = source["manifestVersion"];
	        this.createdAt = source["createdAt"];
	        this.app = this.convertValues(source["app"], ManifestAppInfo);
	        this.entries = this.convertValues(source["entries"], ManifestEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class ScopeEntry {
	    id: string;
	    category: string;
	    entryType: string;
	    required: boolean;
	    coreId?: string;
	    sourcePath: string;
	    archivePath: string;
	    exists: boolean;
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new ScopeEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.category = source["category"];
	        this.entryType = source["entryType"];
	        this.required = source["required"];
	        this.coreId = source["coreId"];
	        this.sourcePath = source["sourcePath"];
	        this.archivePath = source["archivePath"];
	        this.exists = source["exists"];
	        this.description = source["description"];
	    }
	}
	export class Scope {
	    format: string;
	    manifestVersion: number;
	    appRoot: string;
	    entries: ScopeEntry[];
	
	    static createFrom(source: any = {}) {
	        return new Scope(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.manifestVersion = source["manifestVersion"];
	        this.appRoot = source["appRoot"];
	        this.entries = this.convertValues(source["entries"], ScopeEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace browser {
	
	export class CoreExtendedInfo {
	    coreId: string;
	    chromeVersion: string;
	    instanceCount: number;
	
	    static createFrom(source: any = {}) {
	        return new CoreExtendedInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.coreId = source["coreId"];
	        this.chromeVersion = source["chromeVersion"];
	        this.instanceCount = source["instanceCount"];
	    }
	}
	export class CoreInput {
	    coreId: string;
	    coreName: string;
	    corePath: string;
	    isDefault: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CoreInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.coreId = source["coreId"];
	        this.coreName = source["coreName"];
	        this.corePath = source["corePath"];
	        this.isDefault = source["isDefault"];
	    }
	}
	export class CoreValidateResult {
	    valid: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new CoreValidateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.valid = source["valid"];
	        this.message = source["message"];
	    }
	}
	export class Extension {
	    extensionId: string;
	    name: string;
	    version: string;
	    description: string;
	    iconDataUrl: string;
	    manifestJson: string;
	    sourceUrl: string;
	    installDir: string;
	    installMode: string;
	    packagePath: string;
	    packageHash: string;
	    enabled: boolean;
	    defaultInstall: boolean;
	    installedAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Extension(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.extensionId = source["extensionId"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.iconDataUrl = source["iconDataUrl"];
	        this.manifestJson = source["manifestJson"];
	        this.sourceUrl = source["sourceUrl"];
	        this.installDir = source["installDir"];
	        this.installMode = source["installMode"];
	        this.packagePath = source["packagePath"];
	        this.packageHash = source["packageHash"];
	        this.enabled = source["enabled"];
	        this.defaultInstall = source["defaultInstall"];
	        this.installedAt = source["installedAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ExtensionLookupResult {
	    extensionId: string;
	    name: string;
	    version: string;
	    description: string;
	    storeUrl: string;
	    installable: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ExtensionLookupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.extensionId = source["extensionId"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.storeUrl = source["storeUrl"];
	        this.installable = source["installable"];
	        this.message = source["message"];
	    }
	}
	export class Group {
	    groupId: string;
	    groupName: string;
	    parentId: string;
	    sortOrder: number;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Group(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupId = source["groupId"];
	        this.groupName = source["groupName"];
	        this.parentId = source["parentId"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class GroupInput {
	    groupName: string;
	    parentId: string;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new GroupInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupName = source["groupName"];
	        this.parentId = source["parentId"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class GroupWithCount {
	    groupId: string;
	    groupName: string;
	    parentId: string;
	    sortOrder: number;
	    createdAt: string;
	    updatedAt: string;
	    instanceCount: number;
	
	    static createFrom(source: any = {}) {
	        return new GroupWithCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupId = source["groupId"];
	        this.groupName = source["groupName"];
	        this.parentId = source["parentId"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.instanceCount = source["instanceCount"];
	    }
	}
	export class InstanceProxyChangeLog {
	    id: number;
	    at: string;
	    profileId: string;
	    profileName: string;
	    groupId: string;
	    groupName: string;
	    fromProxyId: string;
	    toProxyId: string;
	    kind: string;
	    trigger: string;
	    status: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new InstanceProxyChangeLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.at = source["at"];
	        this.profileId = source["profileId"];
	        this.profileName = source["profileName"];
	        this.groupId = source["groupId"];
	        this.groupName = source["groupName"];
	        this.fromProxyId = source["fromProxyId"];
	        this.toProxyId = source["toProxyId"];
	        this.kind = source["kind"];
	        this.trigger = source["trigger"];
	        this.status = source["status"];
	        this.detail = source["detail"];
	    }
	}
	export class Profile {
	    profileId: string;
	    profileName: string;
	    userDataDir: string;
	    coreId: string;
	    restoreLastSession: string;
	    fingerprintArgs: string[];
	    proxyMode: string;
	    proxyId: string;
	    proxyConfig: string;
	    proxyGroupName: string;
	    proxyBindSourceId: string;
	    proxyBindSourceUrl: string;
	    proxyBindName: string;
	    proxyBindUpdatedAt: string;
	    proxyBindError: string;
	    memoryLimitMb: number;
	    launchArgs: string[];
	    lastLaunchArgs: string[];
	    tags: string[];
	    keywords: string[];
	    groupId: string;
	    launchCode: string;
	    windowMarkerCode?: string;
	    background?: boolean;
	    running: boolean;
	    debugPort: number;
	    debugReady: boolean;
	    pid: number;
	    runtimeWarning: string;
	    lastError: string;
	    createdAt: string;
	    updatedAt: string;
	    deletedAt: string;
	    lastStartAt: string;
	    lastStopAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.profileName = source["profileName"];
	        this.userDataDir = source["userDataDir"];
	        this.coreId = source["coreId"];
	        this.restoreLastSession = source["restoreLastSession"];
	        this.fingerprintArgs = source["fingerprintArgs"];
	        this.proxyMode = source["proxyMode"];
	        this.proxyId = source["proxyId"];
	        this.proxyConfig = source["proxyConfig"];
	        this.proxyGroupName = source["proxyGroupName"];
	        this.proxyBindSourceId = source["proxyBindSourceId"];
	        this.proxyBindSourceUrl = source["proxyBindSourceUrl"];
	        this.proxyBindName = source["proxyBindName"];
	        this.proxyBindUpdatedAt = source["proxyBindUpdatedAt"];
	        this.proxyBindError = source["proxyBindError"];
	        this.memoryLimitMb = source["memoryLimitMb"];
	        this.launchArgs = source["launchArgs"];
	        this.lastLaunchArgs = source["lastLaunchArgs"];
	        this.tags = source["tags"];
	        this.keywords = source["keywords"];
	        this.groupId = source["groupId"];
	        this.launchCode = source["launchCode"];
	        this.windowMarkerCode = source["windowMarkerCode"];
	        this.background = source["background"];
	        this.running = source["running"];
	        this.debugPort = source["debugPort"];
	        this.debugReady = source["debugReady"];
	        this.pid = source["pid"];
	        this.runtimeWarning = source["runtimeWarning"];
	        this.lastError = source["lastError"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.deletedAt = source["deletedAt"];
	        this.lastStartAt = source["lastStartAt"];
	        this.lastStopAt = source["lastStopAt"];
	    }
	}
	export class ProfileCopyOptions {
	    mode: string;
	    automationTargets: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProfileCopyOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.automationTargets = source["automationTargets"];
	    }
	}
	export class ProfileExtensionSettings {
	    profileId: string;
	    configured: boolean;
	    extensionIds: string[];
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileExtensionSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.configured = source["configured"];
	        this.extensionIds = source["extensionIds"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ProfileInput {
	    profileName: string;
	    userDataDir: string;
	    coreId: string;
	    restoreLastSession: string;
	    fingerprintArgs: string[];
	    proxyMode: string;
	    proxyId: string;
	    proxyConfig: string;
	    proxyGroupName: string;
	    memoryLimitMb: number;
	    launchArgs: string[];
	    tags: string[];
	    keywords: string[];
	    groupId: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileName = source["profileName"];
	        this.userDataDir = source["userDataDir"];
	        this.coreId = source["coreId"];
	        this.restoreLastSession = source["restoreLastSession"];
	        this.fingerprintArgs = source["fingerprintArgs"];
	        this.proxyMode = source["proxyMode"];
	        this.proxyId = source["proxyId"];
	        this.proxyConfig = source["proxyConfig"];
	        this.proxyGroupName = source["proxyGroupName"];
	        this.memoryLimitMb = source["memoryLimitMb"];
	        this.launchArgs = source["launchArgs"];
	        this.tags = source["tags"];
	        this.keywords = source["keywords"];
	        this.groupId = source["groupId"];
	    }
	}
	export class Settings {
	    userDataRoot: string;
	    defaultFingerprintArgs: string[];
	    defaultLaunchArgs: string[];
	    defaultStartUrls: string[];
	    lightStartEnabled: boolean;
	    restoreLastSession: boolean;
	    startReadyTimeoutMs: number;
	    startStableWindowMs: number;
	    maxConcurrentInstances: number;
	    defaultConnectorType: string;
	    bridgeCustomDns: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userDataRoot = source["userDataRoot"];
	        this.defaultFingerprintArgs = source["defaultFingerprintArgs"];
	        this.defaultLaunchArgs = source["defaultLaunchArgs"];
	        this.defaultStartUrls = source["defaultStartUrls"];
	        this.lightStartEnabled = source["lightStartEnabled"];
	        this.restoreLastSession = source["restoreLastSession"];
	        this.startReadyTimeoutMs = source["startReadyTimeoutMs"];
	        this.startStableWindowMs = source["startStableWindowMs"];
	        this.maxConcurrentInstances = source["maxConcurrentInstances"];
	        this.defaultConnectorType = source["defaultConnectorType"];
	        this.bridgeCustomDns = source["bridgeCustomDns"];
	    }
	}
	export class Tab {
	    tabId: string;
	    title: string;
	    url: string;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Tab(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tabId = source["tabId"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.active = source["active"];
	    }
	}

}

export namespace config {
	
	export class BrowserBookmark {
	    name: string;
	    url: string;
	    openOnStart: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BrowserBookmark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.openOnStart = source["openOnStart"];
	    }
	}
	export class BrowserCore {
	    coreId: string;
	    coreName: string;
	    corePath: string;
	    isDefault: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BrowserCore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.coreId = source["coreId"];
	        this.coreName = source["coreName"];
	        this.corePath = source["corePath"];
	        this.isDefault = source["isDefault"];
	    }
	}
	export class BrowserProxy {
	    proxyId: string;
	    proxyName: string;
	    proxyConfig: string;
	    preferredKernel?: string;
	    dnsServers?: string;
	    groupName?: string;
	    sortOrder?: number;
	    sourceId?: string;
	    sourceUrl?: string;
	    sourceNamePrefix?: string;
	    sourceAutoRefresh?: boolean;
	    sourceRefreshIntervalM?: number;
	    sourceLastRefreshAt?: string;
	    sourceFetchProxyId?: string;
	    sourceLastRefreshError?: string;
	    sourceMissing?: boolean;
	    sourceMissingSince?: string;
	    lastLatencyMs: number;
	    lastTestOk: boolean;
	    lastTestedAt: string;
	    lastTestEngine?: string;
	    lastTestConnectorType?: string;
	    speedTestFingerprint: string;
	    lastIPHealthJson?: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserProxy(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.proxyName = source["proxyName"];
	        this.proxyConfig = source["proxyConfig"];
	        this.preferredKernel = source["preferredKernel"];
	        this.dnsServers = source["dnsServers"];
	        this.groupName = source["groupName"];
	        this.sortOrder = source["sortOrder"];
	        this.sourceId = source["sourceId"];
	        this.sourceUrl = source["sourceUrl"];
	        this.sourceNamePrefix = source["sourceNamePrefix"];
	        this.sourceAutoRefresh = source["sourceAutoRefresh"];
	        this.sourceRefreshIntervalM = source["sourceRefreshIntervalM"];
	        this.sourceLastRefreshAt = source["sourceLastRefreshAt"];
	        this.sourceFetchProxyId = source["sourceFetchProxyId"];
	        this.sourceLastRefreshError = source["sourceLastRefreshError"];
	        this.sourceMissing = source["sourceMissing"];
	        this.sourceMissingSince = source["sourceMissingSince"];
	        this.lastLatencyMs = source["lastLatencyMs"];
	        this.lastTestOk = source["lastTestOk"];
	        this.lastTestedAt = source["lastTestedAt"];
	        this.lastTestEngine = source["lastTestEngine"];
	        this.lastTestConnectorType = source["lastTestConnectorType"];
	        this.speedTestFingerprint = source["speedTestFingerprint"];
	        this.lastIPHealthJson = source["lastIPHealthJson"];
	    }
	}
	export class BrowserProxyVirtualGroup {
	    groupId: string;
	    groupName: string;
	    strategy?: string;
	    selectedProxyId?: string;
	    preferredProxyId?: string;
	    memberProxyIds?: string[];
	    memberGroupNames?: string[];
	    prewarmTunnelOnLaunch?: boolean;
	    sortOrder?: number;
	    createdAt?: string;
	    updatedAt?: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserProxyVirtualGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupId = source["groupId"];
	        this.groupName = source["groupName"];
	        this.strategy = source["strategy"];
	        this.selectedProxyId = source["selectedProxyId"];
	        this.preferredProxyId = source["preferredProxyId"];
	        this.memberProxyIds = source["memberProxyIds"];
	        this.memberGroupNames = source["memberGroupNames"];
	        this.prewarmTunnelOnLaunch = source["prewarmTunnelOnLaunch"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ProxyCheckTarget {
	    id: string;
	    name: string;
	    type: string;
	    url: string;
	    parser?: string;
	    timeoutMs?: number;
	    expectedStatus?: number[];
	
	    static createFrom(source: any = {}) {
	        return new ProxyCheckTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.url = source["url"];
	        this.parser = source["parser"];
	        this.timeoutMs = source["timeoutMs"];
	        this.expectedStatus = source["expectedStatus"];
	    }
	}
	export class ProxyCheckConfig {
	    speedIntervalMinutes: number;
	    bridgeStartTimeoutMs: number;
	    failureRetryMinutes: number;
	    speedConcurrency: number;
	    speedTargetId: string;
	    ipHealthTargetId: string;
	    targets: ProxyCheckTarget[];
	    virtualGroupHealthEnabled?: boolean;
	    virtualGroupProbeIntervalMinutes: number;
	    degradeFailureThreshold: number;
	    restoreSuccessThreshold: number;
	    runtimeFailoverEnabled?: boolean;
	    runtimeFailoverCooldownMinutes: number;
	    runtimeFailoverMaxAttempts: number;
	    backgroundAutoProbeEnabled?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProxyCheckConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.speedIntervalMinutes = source["speedIntervalMinutes"];
	        this.bridgeStartTimeoutMs = source["bridgeStartTimeoutMs"];
	        this.failureRetryMinutes = source["failureRetryMinutes"];
	        this.speedConcurrency = source["speedConcurrency"];
	        this.speedTargetId = source["speedTargetId"];
	        this.ipHealthTargetId = source["ipHealthTargetId"];
	        this.targets = this.convertValues(source["targets"], ProxyCheckTarget);
	        this.virtualGroupHealthEnabled = source["virtualGroupHealthEnabled"];
	        this.virtualGroupProbeIntervalMinutes = source["virtualGroupProbeIntervalMinutes"];
	        this.degradeFailureThreshold = source["degradeFailureThreshold"];
	        this.restoreSuccessThreshold = source["restoreSuccessThreshold"];
	        this.runtimeFailoverEnabled = source["runtimeFailoverEnabled"];
	        this.runtimeFailoverCooldownMinutes = source["runtimeFailoverCooldownMinutes"];
	        this.runtimeFailoverMaxAttempts = source["runtimeFailoverMaxAttempts"];
	        this.backgroundAutoProbeEnabled = source["backgroundAutoProbeEnabled"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SourceAlignPair {
	    oldName: string;
	    newName: string;
	    match: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceAlignPair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.oldName = source["oldName"];
	        this.newName = source["newName"];
	        this.match = source["match"];
	    }
	}
	export class SourceAlignRecord {
	    at: string;
	    mode: string;
	    pairs?: SourceAlignPair[];
	    added: number;
	    keptMissing: number;
	
	    static createFrom(source: any = {}) {
	        return new SourceAlignRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.mode = source["mode"];
	        this.pairs = this.convertValues(source["pairs"], SourceAlignPair);
	        this.added = source["added"];
	        this.keptMissing = source["keptMissing"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace launchcode {
	
	export class LaunchRequestParams {
	    launchArgs: string[];
	    startUrls: string[];
	    skipDefaultStartUrls: boolean;
	    proxyId: string;
	    proxyConfig: string;
	    background: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LaunchRequestParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.launchArgs = source["launchArgs"];
	        this.startUrls = source["startUrls"];
	        this.skipDefaultStartUrls = source["skipDefaultStartUrls"];
	        this.proxyId = source["proxyId"];
	        this.proxyConfig = source["proxyConfig"];
	        this.background = source["background"];
	    }
	}

}

export namespace logger {
	
	export class MemoryLogEntry {
	    time: string;
	    level: string;
	    component: string;
	    message: string;
	    fields?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new MemoryLogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.level = source["level"];
	        this.component = source["component"];
	        this.message = source["message"];
	        this.fields = source["fields"];
	    }
	}
	export class MethodInterceptor {
	
	
	    static createFrom(source: any = {}) {
	        return new MethodInterceptor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}

}

export namespace proxy {
	
	export class DnsDiagnosticSummary {
	    hasConfig: boolean;
	    sourceFormat: string;
	    enhancedMode: string;
	    nameserverCount: number;
	    fallbackCount: number;
	    proxyServerNameserverCount: number;
	    xrayServerCount: number;
	    unsupported: string[];
	
	    static createFrom(source: any = {}) {
	        return new DnsDiagnosticSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasConfig = source["hasConfig"];
	        this.sourceFormat = source["sourceFormat"];
	        this.enhancedMode = source["enhancedMode"];
	        this.nameserverCount = source["nameserverCount"];
	        this.fallbackCount = source["fallbackCount"];
	        this.proxyServerNameserverCount = source["proxyServerNameserverCount"];
	        this.xrayServerCount = source["xrayServerCount"];
	        this.unsupported = source["unsupported"];
	    }
	}
	export class ProxyRuntimeDiagnostic {
	    workDir: string;
	    configPath: string;
	    stderrPath: string;
	    logPath: string;
	    errorPath: string;
	    recentLogs: Record<string, string>;
	    bridgeAlive: boolean;
	    bridgePort: number;
	    lastError: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyRuntimeDiagnostic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workDir = source["workDir"];
	        this.configPath = source["configPath"];
	        this.stderrPath = source["stderrPath"];
	        this.logPath = source["logPath"];
	        this.errorPath = source["errorPath"];
	        this.recentLogs = source["recentLogs"];
	        this.bridgeAlive = source["bridgeAlive"];
	        this.bridgePort = source["bridgePort"];
	        this.lastError = source["lastError"];
	    }
	}
	export class ProxyBuildDiagnostic {
	    proxyId: string;
	    proxyName: string;
	    found: boolean;
	    ok: boolean;
	    engine: string;
	    nodeKey: string;
	    rawConfigMasked: string;
	    dnsServers: string;
	    dnsSummary: DnsDiagnosticSummary;
	    standardProxy: string;
	    outbounds: any[];
	    routes: any[];
	    inbound: Record<string, any>;
	    outbound: Record<string, any>;
	    runtime: ProxyRuntimeDiagnostic;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProxyBuildDiagnostic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxyId = source["proxyId"];
	        this.proxyName = source["proxyName"];
	        this.found = source["found"];
	        this.ok = source["ok"];
	        this.engine = source["engine"];
	        this.nodeKey = source["nodeKey"];
	        this.rawConfigMasked = source["rawConfigMasked"];
	        this.dnsServers = source["dnsServers"];
	        this.dnsSummary = this.convertValues(source["dnsSummary"], DnsDiagnosticSummary);
	        this.standardProxy = source["standardProxy"];
	        this.outbounds = source["outbounds"];
	        this.routes = source["routes"];
	        this.inbound = source["inbound"];
	        this.outbound = source["outbound"];
	        this.runtime = this.convertValues(source["runtime"], ProxyRuntimeDiagnostic);
	        this.errors = source["errors"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

