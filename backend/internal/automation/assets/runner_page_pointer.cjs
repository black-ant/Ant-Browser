// 点击前先看目标有没有被别的元素挡住。
//
// Playwright 遇到遮挡会一直重试到超时（默认 30 秒），而遮挡多半不会自己消失。
// 这里先用 hover 的试运行检查：检查项和点击相同，但不会按下鼠标，所以不会重复点击。
// 一直被挡就提前报错，并说明被谁挡住。
//
// 自定义复选框常把 input 藏在装饰元素下面，点 input 必然被挡；这时改点它的 label。

const COVERED_MS = 3000;
const PROBE_MS = 500;
const BLOCKER_MAX = 160;

// 从 Playwright 的报错里取出遮挡元素；最后一次不是因为遮挡才失败的，返回空串。
function blockerIn(message) {
  const text = String(message || '').replace(/\x1b\[[0-9;]*m/g, '');
  const hits = [...text.matchAll(/(<[^\n]*) intercepts pointer events/g)];
  const last = hits[hits.length - 1];
  if (!last || /element is (?:not |outside)/.test(text.slice(last.index))) {
    return '';
  }
  return last[1].length > BLOCKER_MAX ? `${last[1].slice(0, BLOCKER_MAX - 1)}…` : last[1];
}

// 页面内执行，必须自包含。在 label 上找一个点下去只会切换这个 input 的位置：
// 没被别的元素挡住，也不落在 label 里的链接、按钮上。
function findLabelPoint(input) {
  const toggle = input.localName === 'input' && (input.type === 'checkbox' || input.type === 'radio');
  if (!toggle || input.disabled) return null;

  const hitAt = (x, y) => {
    let hit = document.elementFromPoint(x, y);
    while (hit && hit.shadowRoot) {
      const inner = hit.shadowRoot.elementFromPoint(x, y);
      if (!inner || inner === hit) break;
      hit = inner;
    }
    return hit;
  };
  const center = input.getBoundingClientRect();
  for (const label of Array.from(input.labels || [])) {
    const points = [[center.left + center.width / 2, center.top + center.height / 2]];
    for (const rect of Array.from(label.getClientRects())) {
      for (const part of [0.5, 0.1, 0.9]) points.push([rect.left + rect.width * part, rect.top + rect.height / 2]);
    }
    for (const [x, y] of points) {
      const hit = hitAt(x, y);
      if (!hit || !label.contains(hit)) continue;
      const inner = hit.closest('a,button,select,textarea,summary,input,[role=button],[role=link]');
      if (inner && inner !== input && label.contains(inner)) continue;
      const box = label.getBoundingClientRect();
      const style = getComputedStyle(label);
      return {
        label,
        position: {
          x: x - box.left - (parseFloat(style.borderLeftWidth) || 0),
          y: y - box.top - (parseFloat(style.borderTopWidth) || 0),
        },
      };
    }
  }
  return null;
}

async function labelFor(target) {
  let found;
  try {
    found = await target.evaluateHandle(findLabelPoint);
    const position = await found.evaluate((point) => point && point.position);
    return position ? { element: (await found.getProperty('label')).asElement(), position } : null;
  } catch {
    return null;
  } finally {
    if (found) found.dispose().catch(() => {});
  }
}

// 目标没被挡住（或者是别的原因点不了，留给真正的动作去等、去报错）时返回 null；
// 被挡住但可以改点 label 时返回 { element, position }；一直被挡就抛错。
//   coveredMs  最多容忍被挡多久，默认 3 秒
//   timeLeft   这条指令还剩多少时间
//   viaLabel   是否允许改点 label
async function waitUncovered(target, { coveredMs, timeLeft, viaLabel }) {
  const limit = Number(coveredMs) > 0 ? Number(coveredMs) : COVERED_MS;
  const startedAt = Date.now();
  // 时间不够试一次的，直接交给真正的动作。
  if (timeLeft() <= PROBE_MS) return null;
  for (;;) {
    let blocker = '';
    try {
      await target.hover({ trial: true, timeout: PROBE_MS });
    } catch (error) {
      blocker = blockerIn(error && error.message);
    }
    if (!blocker) return null;
    const label = viaLabel ? await labelFor(target) : null;
    if (label) return label;
    const waited = Date.now() - startedAt;
    if (waited >= limit || timeLeft() <= PROBE_MS) {
      throw new Error(`${blocker} intercepts pointer events (still covered after ${waited}ms)`);
    }
  }
}

module.exports = {
  waitUncovered,
  blockerIn,
  findLabelPoint,
};
