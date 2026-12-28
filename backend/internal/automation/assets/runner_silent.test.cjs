// 静默补丁的单测：node --test backend/internal/automation/assets/runner_silent.test.cjs
const test = require('node:test');
const assert = require('node:assert');
const { installSilentPatches, isSilentConnection } = require('./runner_silent.cjs');
const { buildLaunchRequestBody } = require('./runner_browser.cjs');

class FakePage {
  constructor(log) {
    this.log = log;
  }
  async bringToFront() {
    this.log.push('front');
  }
}

function fakeBrowser(log, { createTargetFails = false } = {}) {
  const pages = [new FakePage(log)];
  const context = {
    pages: () => pages.slice(),
    newPage: async () => {
      log.push('newPage');
      pages.push(new FakePage(log));
      return pages[pages.length - 1];
    },
  };
  const browser = {
    newBrowserCDPSession: async () => ({
      send: async (method, params) => {
        if (createTargetFails) throw new Error('unsupported');
        log.push(`${method}:${params.background}`);
        pages.push(new FakePage(log));
      },
      detach: async () => log.push('detach'),
    }),
  };
  return { browser, context };
}

test('静默实例：置前变成空操作，新页面走后台创建', async () => {
  const log = [];
  const { browser, context } = fakeBrowser(log);
  installSilentPatches(browser, context);
  installSilentPatches(browser, context); // 重复安装不应叠加
  await context.pages()[0].bringToFront();
  const page = await context.newPage();
  await page.bringToFront();
  assert.deepEqual(log, ['Target.createTarget:true', 'detach']);
  assert.equal(page, context.pages()[1]);
});

test('静默实例：后台创建不可用时回退到普通新建', async () => {
  const log = [];
  const { browser, context } = fakeBrowser(log, { createTargetFails: true });
  installSilentPatches(browser, context);
  await (await context.newPage()).bringToFront();
  assert.deepEqual(log, ['newPage', 'detach']);
});

test('只有显式 background:true 才算静默，且会透传给 Launch API', () => {
  assert.equal(isSilentConnection({}, {}), false);
  assert.equal(isSilentConnection({ background: 'true' }, null), false);
  assert.equal(isSilentConnection({ background: true }, null), true);
  assert.equal(isSilentConnection(null, { background: true }), true);
  assert.equal(buildLaunchRequestBody({}, { background: true }).background, true);
  assert.equal('background' in buildLaunchRequestBody({}, {}), false);
});
