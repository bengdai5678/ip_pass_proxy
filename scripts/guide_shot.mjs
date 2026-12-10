// 给指定面板截一张图，用于人工核对说明条和新品牌的视觉效果。
//
// 用法: node scripts/guide_shot.mjs <baseUrl> <sharecode> <email> <password> <panel> <outfile>
//
// 注意：SPA 每次渲染都会替换整个 app.innerHTML，所以这里不能靠固定 sleep。
// 正确顺序是「等表格/内容渲染完 → 再定位 details.guide → 展开 → 等一帧 → 截图」。

import { chromium } from '/Users/zsir/Desktop/test/deepseek-harness/node_modules/.pnpm/playwright@1.61.1/node_modules/playwright/index.mjs';

const [base, sharecode, email, password, panel = 'proxies', out = '/tmp/guide.png'] = process.argv.slice(2);

const browser = await chromium.launch();
const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1440, height: 1000 }, deviceScaleFactor: 1 });
const page = await ctx.newPage();
const t = (ms) => new Promise((r) => setTimeout(r, ms));

await page.goto(`${base}/?sharecode=${sharecode}`, { waitUntil: 'domcontentloaded', timeout: 90000 }).catch(() => {});
await t(1500);
const login = await ctx.request.post(`${base}/api/auth/login`, {
  data: { email, password }, headers: { 'Content-Type': 'application/json' }, timeout: 60000,
});
if (!login.ok()) {
  await ctx.request.post(`${base}/api/auth/login`, {
    data: { username: email, password }, headers: { 'Content-Type': 'application/json' }, timeout: 60000,
  });
}
await page.goto(`${base}/?sharecode=${sharecode}`, { waitUntil: 'domcontentloaded', timeout: 90000 });
await t(3000);

await page.locator(`a.nav-item[href="#${panel}"]`).first().click({ timeout: 8000 }).catch(() => {});

// 等这一页真正渲染完：有表格就等表格出 tbody 行，没表格就等说明条出现。
await page.waitForFunction(() => {
  const rows = document.querySelectorAll('table tbody tr');
  if (rows.length > 0) return true;
  const guide = document.querySelector('details.guide');
  return !!(guide && guide.querySelector('.guide-title')?.textContent?.trim());
}, { timeout: 60000 }).catch(() => {});
await t(1200);

// 渲染完成后重新定位说明条（之前的句柄可能已被替换掉），再展开
const guide = page.locator('details.guide').first();
if (await guide.count()) {
  await guide.evaluate((el) => { el.open = true; });
  await page.waitForFunction(() => {
    const g = document.querySelector('details.guide');
    return !!(g && g.open && g.getBoundingClientRect().height > 50);
  }, { timeout: 15000 }).catch(() => {});
  await t(600);
}

await page.screenshot({ path: out, fullPage: false });
console.log('saved', out);
await browser.close();
