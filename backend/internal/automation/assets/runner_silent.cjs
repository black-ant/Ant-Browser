const { sleep } = require('./runner_shared.cjs');

// 后台静默补丁：仅当实例以 background:true 启动时安装，保证默认行为完全不变。
// 从 runner.cjs 移到这里，逻辑不变，供 script 任务和 page session 共用。

const SILENT_PATCH_FLAG = '__antSilentPatched';
const SILENT_CONTEXT_FLAG = '__antSilentContextPatched';
const BACKGROUND_PAGE_TIMEOUT_MS = 8000;

const silentNoopBringToFront = async () => {};

function silenceBringToFront(target) {
  if (!target || Object.prototype.hasOwnProperty.call(target, SILENT_PATCH_FLAG)) return;
  Object.defineProperty(target, SILENT_PATCH_FLAG, { value: true, configurable: true });
  if (typeof target.bringToFront === 'function') {
    Object.defineProperty(target, 'bringToFront', {
      value: silentNoopBringToFront,
      configurable: true,
      writable: true,
    });
  }
}

function patchSilentPageBringToFront(context) {
  if (!context || typeof context.pages !== 'function') return;
  let pages = [];
  try {
    pages = context.pages() || [];
  } catch {
    return;
  }
  for (const page of pages) {
    if (!page || typeof page !== 'object') continue;
    try {
      silenceBringToFront(page);
    } catch {}
    // 原型也打上补丁，覆盖之后由站点自己弹出的页面。
    try {
      silenceBringToFront(Object.getPrototypeOf(page));
    } catch {}
  }
}

function installSilentPatches(browser, context) {
  if (!context) return;
  if (context[SILENT_CONTEXT_FLAG]) {
    patchSilentPageBringToFront(context);
    return;
  }
  try {
    context[SILENT_CONTEXT_FLAG] = true;
  } catch {}
  patchSilentPageBringToFront(context);

  const originalNewPage = typeof context.newPage === 'function' ? context.newPage.bind(context) : null;
  if (typeof originalNewPage !== 'function') return;

  const fallbackNewPage = async () => {
    const page = await originalNewPage();
    patchSilentPageBringToFront(context);
    return page;
  };

  context.newPage = async () => {
    let cdp = null;
    try {
      if (browser && typeof browser.newBrowserCDPSession === 'function') {
        cdp = await browser.newBrowserCDPSession();
      }
    } catch {}
    if (!cdp) return fallbackNewPage();
    try {
      const before = new Set(context.pages());
      try {
        await cdp.send('Target.createTarget', { url: 'about:blank', background: true });
      } catch {
        return fallbackNewPage();
      }
      const deadline = Date.now() + BACKGROUND_PAGE_TIMEOUT_MS;
      while (Date.now() <= deadline) {
        const created = (context.pages() || []).find((p) => !before.has(p));
        if (created) {
          patchSilentPageBringToFront(context);
          return created;
        }
        await sleep(100);
      }
      throw new Error('后台创建页面超时：已通过 Target.createTarget 后台开页，但 Playwright 未在 8s 内附着新页面');
    } finally {
      try {
        await cdp.detach();
      } catch {}
    }
  };
}

function isSilentConnection(session, options) {
  return Boolean((session && session.background === true) || (options && options.background === true));
}

module.exports = {
  installSilentPatches,
  isSilentConnection,
};
