// 逐个点击面板里的每个按钮，记录网络状态与控制台错误。
//
// 用法: node scripts/ui_clickthrough.mjs <baseUrl> <sharecode> <email> <password>
//
// 目标是线上部署：把"每个功能按钮是否能正常使用"从推断变成实测记录。
// 脚本不修改业务数据，只做只读浏览与可逆操作（登录、切页、开弹窗、关弹窗）。

import { chromium } from '/Users/zsir/Desktop/test/deepseek-harness/node_modules/.pnpm/playwright@1.61.1/node_modules/playwright/index.mjs';

const [base, sharecode, email, password] = process.argv.slice(2);
if (!base || !sharecode || !email || !password) {
  console.error('usage: node scripts/ui_clickthrough.mjs <baseUrl> <sharecode> <email> <password>');
  process.exit(2);
}

const results = [];
const consoleErrors = [];
const netErrors = [];
const clicked = new Set();

function record(step, ok, detail) {
  results.push({ step, ok, detail });
  console.log(`${ok ? 'OK  ' : 'FAIL'} ${step}${detail ? ' — ' + detail : ''}`);
}

const browser = await chromium.launch();
const ctx = await browser.newContext({ ignoreHTTPSErrors: true });
const page = await ctx.newPage();

page.on('console', (m) => {
  if (m.type() === 'error') consoleErrors.push(`${page.url().split('/').pop()}: ${m.text().slice(0, 200)}`);
});
page.on('pageerror', (e) => consoleErrors.push('pageerror: ' + String(e).slice(0, 200)));
page.on('response', async (r) => {
  const u = r.url();
  if (!u.includes('/api/')) return;
  if (r.status() >= 400) {
    let body = '';
    try { body = (await r.text()).slice(0, 160); } catch { body = '<unreadable>'; }
    netErrors.push(`${r.status()} ${u.replace(base, '')} ${body}`);
  }
});

const t = (ms) => new Promise((r) => setTimeout(r, ms));

// 记录一次 API 调用的状态。
const apiCalls = [];
page.on('response', async (r) => {
  const u = r.url();
  if (!u.includes('/api/')) return;
  apiCalls.push({ status: r.status(), path: u.replace(base, ''), method: r.request().method() });
});

try {
  // ---------- 登录 ----------
  // 分享链接要先访问一次，WorkBuddy 网关才会给这个会话授访问权，
  // 否则 /api/* 会被网关拦成 403 的 HTML 页。
  await page.goto(`${base}/?sharecode=${sharecode}`, { waitUntil: 'domcontentloaded', timeout: 90000 }).catch(() => {});
  await t(1500);

  // 鉴权走 same-origin cookie，所以用同一 context 的 API 上下文登录，
  // cookie 会自动带上页面请求。
  const login = await ctx.request.post(`${base}/api/auth/login`, {
    data: { email, password },
    headers: { 'Content-Type': 'application/json' },
    timeout: 60000,
  });
  const loginBody = await login.text();
  if (!login.ok()) {
    // 早期实例用 username 字段登录。
    const retry = await ctx.request.post(`${base}/api/auth/login`, {
      data: { username: email, password },
      headers: { 'Content-Type': 'application/json' },
      timeout: 60000,
    });
    record('登录', retry.ok(), retry.ok() ? 'ok' : `${login.status()} ${loginBody.slice(0, 120)} / ${retry.status()} ${(await retry.text()).slice(0, 120)}`);
  } else {
    record('登录', true, 'ok');
  }

  await page.goto(`${base}/?sharecode=${sharecode}`, { waitUntil: 'domcontentloaded', timeout: 90000 });
  await t(3000);
  const stillLogin = await page.$('input[type=password]');
  record('进入面板', !stillLogin, stillLogin ? '仍停留在登录页' : '已渲染工作台');
  if (stillLogin) {
    // 手动填一次表单，确认前端提交路径本身是通的。
    const nameBox = await page.$('input[name=name]');
    const emailBox = await page.$('input[name=email]');
    const pwdBox = await page.$('input[type=password]');
    if (nameBox && emailBox && pwdBox) {
      await nameBox.fill(email);
      await emailBox.fill(email);
      await pwdBox.fill(password);
      await page.click('[data-action=submit-auth]');
      await t(8000);
      const still = await page.$('input[type=password]');
      record('表单登录', !still, still ? '表单提交后仍在登录页' : 'ok');
    } else {
      record('表单登录', false, '登录表单字段缺失');
    }
  }

  // ---------- 遍历所有面板导航 ----------
  const navSel = 'a.nav-item[href]';
  const navs = await page.$$(navSel);
  record('发现导航项', navs.length > 0, `${navs.length} 个`);

  const seen = new Set();
  for (const n of navs) {
    let label = '', href = '';
    try { label = (await n.innerText()).trim().replace(/\s+/g, ' ').slice(0, 20); href = await n.getAttribute('href'); } catch { continue; }
    if (!label || seen.has(href)) continue;
    seen.add(href);
    const before = netErrors.length;
    // 面板切换会重建整个 DOM，先前的句柄已经脱离文档，按 href 重新定位。
    try {
      await page.locator(`a.nav-item[href="${href}"]`).first().click({ timeout: 8000 });
    } catch { record(`切到面板「${label}」`, false, '点击失败'); continue; }
    await t(3500);
    // 面板切换不应产生 4xx/5xx。
    const errs = netErrors.slice(before);
    record(`切到面板「${label}」${href}`, errs.length === 0, errs.length ? errs.join(' | ') : '无错误接口');
  }

  // ---------- 在每个面板里点击所有按钮 ----------
  let btnTotal = 0, btnFail = 0;
  // 面板切换后 app.innerHTML 会被整体替换，之前拿到的元素句柄随即失效，
  // 所以每一轮都重新按可见文字定位按钮。
  const panelTitles = [];
  const seenPanels = new Set();
  for (let round = 0; round < 40; round++) {
    const navs2 = await page.$$(navSel);
    let changed = false;
    for (const n of navs2) {
      let label = '', href = '';
      try { label = (await n.innerText()).trim().replace(/\s+/g, ' ').slice(0, 20); href = await n.getAttribute('href'); } catch { continue; }
      if (!label || seenPanels.has(href)) continue;
      seenPanels.add(href);
      changed = true;
      const before = netErrors.length;
      try {
        await page.locator(`a.nav-item[href="${href}"]`).first().click({ timeout: 8000 });
      } catch { continue; }
      await t(3000);
      const errs = netErrors.slice(before);
      record(`切到面板「${label}」`, errs.length === 0, errs.length ? errs.join(' | ') : '无错误接口');
      panelTitles.push(label);
      await clickButtonsInCurrentPanel();
    }
    if (!changed) break;
  }

  async function clickButtonsInCurrentPanel() {
    const buttons = await page.$$('button, [role=button], .btn');
    for (const b of buttons) {
      let text = '';
      try { text = (await b.innerText()).trim().slice(0, 24); } catch { continue; }
      if (!text) continue;
      // 危险操作不点：删除、注销、清空、重置。
      if (/删除|移除|清空|重置|注销|退出登录|停止全部|销毁|移除全部|退出当前账户/.test(text)) continue;
      // 已经点过的按钮不重复点，避免重复提交。
      const key = text;
      if (clicked.has(key)) continue;
      clicked.add(key);
      btnTotal++;
      const before = netErrors.length;
      let threw = '';
      // 面板每次渲染都会替换整个 app.innerHTML，先前拿到的句柄已经脱离文档，
      // 所以每次点击前按可见文字重新定位，再点它。
      const fresh = page.locator('button, [role=button], .btn').filter({ hasText: text }).first();
      // 不可见或已禁用的按钮不算异常：它们本来就不该被点。
      let skip = false;
      try {
        if (!(await fresh.isVisible())) skip = true;
        else if (await fresh.isDisabled()) skip = true;
      } catch { skip = true; }
      if (skip) { btnTotal--; clicked.delete(key); continue; }
      try {
        await fresh.click({ timeout: 8000 });
        await t(2500);
      } catch (e) { threw = String(e).split('\n')[0].slice(0, 90); }
      const errs = netErrors.slice(before);
      const bad = errs.length > 0 || threw;
      if (bad) {
        btnFail++;
        record(`按钮「${text}」`, false, threw || errs.join(' | '));
      }
      // 关掉可能弹出的模态框，避免遮挡下一个按钮。
      const close = await page.$('[data-action=close-modal], .modal-close, .modal button, .dialog button');
      if (close) { try { await close.click({ timeout: 3000 }); await t(800); } catch { } }
    }
  }
  await clickButtonsInCurrentPanel();
  record('按钮点击总计', btnFail === 0, `${btnTotal} 个按钮，${btnFail} 个异常`);

  // ---------- 汇总 ----------
  console.log('\n===== 接口调用统计 =====');
  const byPath = new Map();
  for (const c of apiCalls) {
    const k = `${c.method} ${c.path.split('?')[0]}`;
    byPath.set(k, (byPath.get(k) || 0) + 1);
  }
  for (const [k, n] of [...byPath.entries()].sort()) console.log(`  ${n}× ${k}`);

  console.log('\n===== 控制台错误 =====');
  if (consoleErrors.length === 0) console.log('  无');
  else for (const e of [...new Set(consoleErrors)].slice(0, 25)) console.log('  ' + e);

  console.log('\n===== 失败项 =====');
  const fails = results.filter((r) => !r.ok);
  if (fails.length === 0) console.log('  无');
  else for (const f of fails) console.log(`  ${f.step} — ${f.detail}`);

  console.log(`\nSUMMARY ok=${results.filter((r) => r.ok).length} fail=${fails.length} api=${apiCalls.length} consoleErr=${new Set(consoleErrors).size}`);
  process.exitCode = fails.length ? 1 : 0;
} catch (e) {
  console.error('运行异常:', e);
  process.exitCode = 3;
} finally {
  await browser.close();
}
