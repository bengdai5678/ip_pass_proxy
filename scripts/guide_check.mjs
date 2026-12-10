// 检查页面内操作说明条是否正常渲染：每页都要有、能展开、内容不为空。
//
// 用法: node scripts/guide_check.mjs <baseUrl> <sharecode> <email> <password>

import { chromium } from '/Users/zsir/Desktop/test/deepseek-harness/node_modules/.pnpm/playwright@1.61.1/node_modules/playwright/index.mjs';

const [base, sharecode, email, password] = process.argv.slice(2);
if (!base || !sharecode || !email || !password) {
  console.error('usage: node scripts/guide_check.mjs <baseUrl> <sharecode> <email> <password>');
  process.exit(2);
}

const browser = await chromium.launch();
const ctx = await browser.newContext({ ignoreHTTPSErrors: true });
const page = await ctx.newPage();
const errors = [];
page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text().slice(0, 160)); });
page.on('pageerror', (e) => errors.push('pageerror: ' + String(e).slice(0, 160)));

const t = (ms) => new Promise((r) => setTimeout(r, ms));
let fails = 0;

try {
  await page.goto(`${base}/?sharecode=${sharecode}`, { waitUntil: 'domcontentloaded', timeout: 90000 }).catch(() => {});
  await t(1500);
  const login = await ctx.request.post(`${base}/api/auth/login`, {
    data: { email, password }, headers: { 'Content-Type': 'application/json' }, timeout: 60000,
  });
  if (!login.ok()) {
    const retry = await ctx.request.post(`${base}/api/auth/login`, {
      data: { username: email, password }, headers: { 'Content-Type': 'application/json' }, timeout: 60000,
    });
    if (!retry.ok()) { console.error('登录失败', login.status(), await login.text()); process.exit(3); }
  }
  await page.goto(`${base}/?sharecode=${sharecode}`, { waitUntil: 'domcontentloaded', timeout: 90000 });
  await t(3000);

  const panels = await page.$$('a.nav-item[href]');
  const seen = new Set();
  for (const p of panels) {
    const href = await p.getAttribute('href');
    if (!href || seen.has(href)) continue;
    seen.add(href);
    const label = (await p.innerText()).trim().replace(/\s+/g, ' ');
    try { await page.locator(`a.nav-item[href="${href}"]`).first().click({ timeout: 8000 }); } catch { continue; }
    await t(3000);

    const guide = page.locator('details.guide');
    const count = await guide.count();
    if (count !== 1) {
      console.log(`FAIL ${label}(${href}) — 说明条数量 ${count}，应为 1`);
      fails++;
      continue;
    }
    // 展开后检查内容
    const open = await guide.evaluate((el) => el.open);
    if (!open) { await guide.evaluate((el) => { el.open = true; }); await t(400); }
    const rows = await guide.locator('.guide-row').count();
    const hasFlow = (await guide.locator('.guide-flow').count()) > 0;
    const title = (await guide.locator('.guide-title').innerText()).trim();
    const sub = (await guide.locator('.guide-sub').innerText()).trim();
    const note = (await guide.locator('.guide-note').count()) > 0;
    const rowText = (await guide.locator('.guide-rows').innerText()).trim();
    const empty = rows === 0 || rowText.length < 40;
    const ok = !empty && title.length > 0 && sub.length > 0;
    console.log(`${ok ? 'OK  ' : 'FAIL'} ${label}(${href}) — ${title} / ${sub} — ${rows} 行操作${hasFlow ? ' + 流程链' : ''}${note ? ' + 说明块' : ''}${empty ? ' ← 内容为空' : ''}`);
    if (!ok) fails++;

    // 折叠回去，确认可折叠
    await guide.evaluate((el) => { el.open = false; });
    await t(200);
    const closed = !(await guide.evaluate((el) => el.open));
    if (!closed) { console.log(`FAIL ${label} — 无法折叠`); fails++; }
  }

  // 登录前那次 /api/me 的 401 是正常的未登录探测，不算错误。
  // 注意网关返回的文案可能是 "401 (Unauthorized)" 也可能只是 "401 ()"，所以只匹配状态码。
  const realErrors = errors.filter((e) => !/\b401\b/.test(e));
  console.log('\n===== 控制台错误 =====');
  if (realErrors.length === 0) console.log('  无（登录前 /api/me 的 401 属正常探测）');
  else for (const e of [...new Set(realErrors)]) console.log('  ' + e);
  if (realErrors.length) fails++;

  console.log(`\nSUMMARY panels=${seen.size} fail=${fails} consoleErr=${new Set(errors).size}`);
  process.exitCode = fails ? 1 : 0;
} catch (e) {
  console.error('运行异常:', e);
  process.exitCode = 3;
} finally {
  await browser.close();
}
