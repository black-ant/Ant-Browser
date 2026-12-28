// 遮挡检查的单测：node --test backend/internal/automation/assets/runner_page_pointer.test.cjs
const test = require('node:test');
const assert = require('node:assert');
const { waitUncovered, blockerIn } = require('./runner_page_pointer.cjs');

const COVERED = 'Timeout\nCall log:\n\x1b[2m    - <div class="mask"></div> intercepts pointer events\x1b[22m\n    - retrying hover action';
const timeLeft = () => 30000;

// 每次试运行依次用掉一个结果：报错文字，或 null 表示没被挡。
const targetOf = (results, label = null) => {
  const target = {
    probes: 0,
    hover: async ({ trial }) => {
      assert.equal(trial, true);
      const message = results[Math.min(target.probes, results.length - 1)];
      target.probes += 1;
      await new Promise((resolve) => setTimeout(resolve, 10));
      if (message) throw new Error(message);
    },
    evaluateHandle: async () => ({
      evaluate: async () => label && label.position,
      getProperty: async () => ({ asElement: () => label.element }),
      dispose: async () => {},
    }),
  };
  return target;
};

test('只认最后一次是因为遮挡的报错', () => {
  assert.equal(blockerIn(COVERED), '<div class="mask"></div>');
  assert.equal(blockerIn(`${COVERED}\n    - element is not enabled`), '');
  assert.equal(blockerIn(`${COVERED}\n    - element is outside of the viewport`), '');
  assert.equal(blockerIn('Timeout 500ms exceeded.\n - waiting for locator'), '');
  assert.equal(blockerIn(`- <div title="${'x'.repeat(400)}"> intercepts pointer events`).length, 160);
});

test('没被挡，或者是别的原因点不了，马上交给真正的动作', async () => {
  for (const result of [null, 'Element is not attached to the DOM', 'Timeout\n - element is not visible']) {
    const target = targetOf([result]);
    assert.equal(await waitUncovered(target, { timeLeft }), null);
    assert.equal(target.probes, 1);
  }
});

test('遮罩在时限内消失就继续', async () => {
  const target = targetOf([COVERED, COVERED, null]);
  assert.equal(await waitUncovered(target, { timeLeft }), null);
  assert.equal(target.probes, 3);
});

test('一直被挡就报错，不超过这条指令剩下的时间', async () => {
  await assert.rejects(waitUncovered(targetOf([COVERED]), { coveredMs: 60, timeLeft }), /<div class="mask"><\/div> intercepts.*still covered/);
  const deadline = Date.now() + 700;
  const left = () => Math.max(1, deadline - Date.now());
  await assert.rejects(waitUncovered(targetOf([COVERED]), { coveredMs: 60000, timeLeft: left }), /still covered/);
  assert.ok(Date.now() < deadline);
});

test('剩下的时间不够试一次，就不试', async () => {
  const target = targetOf([COVERED]);
  assert.equal(await waitUncovered(target, { timeLeft: () => 300 }), null);
  assert.equal(target.probes, 0);
});

test('允许时改点 label，不允许时照样报错', async () => {
  const label = { element: 'LABEL', position: { x: 1, y: 2 } };
  assert.deepEqual(await waitUncovered(targetOf([COVERED], label), { timeLeft, viaLabel: true }), label);
  await assert.rejects(waitUncovered(targetOf([COVERED], label), { coveredMs: 30, timeLeft }), /still covered/);
});
