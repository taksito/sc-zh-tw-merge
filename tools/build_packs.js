// 用合併台網頁本身（預設設定）產生「自動更新版」語言包：LIVE／PTU × 雙語版／全繁中版
// GitHub Actions：npm i playwright-core、用系統的 Google Chrome 執行
//   node tools/build_packs.js <輸出資料夾>
const { chromium } = require('playwright-core');
const http = require('http'), fs = require('fs'), path = require('path'), crypto = require('crypto');
const ROOT = path.resolve(__dirname, '..'), OUT = path.resolve(process.argv[2] || 'dist');
const CHROME = process.env.CHROME || '/usr/bin/google-chrome';
fs.mkdirSync(OUT, { recursive: true });
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'application/javascript', '.json': 'application/json', '.ini': 'text/plain; charset=utf-8', '.txt': 'text/plain; charset=utf-8', '.css': 'text/css' };
const srv = http.createServer((q, r) => {
  const u = decodeURIComponent(q.url.split('?')[0]); const p = path.join(ROOT, u === '/' ? '/index.html' : u);
  if (!p.startsWith(ROOT)) { r.writeHead(403); r.end(); return; }
  fs.readFile(p, (e, d) => { if (e) { r.writeHead(404); r.end(); return; } r.writeHead(200, { 'Content-Type': TYPES[path.extname(p)] || 'application/octet-stream' }); r.end(d); });
}).listen(0);
const sha = b => crypto.createHash('sha256').update(b).digest('hex');
const noBom = t => t.replace(/^﻿/, '');

(async () => {
  const port = srv.address().port;
  const browser = await chromium.launch({ executablePath: CHROME, args: ['--no-sandbox'] });
  const files = {};
  for (const mode of ['live', 'ptu']) {
    const pg = await browser.newPage();
    if (process.env.STUB_CDN) await pg.route(/cdn\.jsdelivr|cdnjs\.cloudflare|fonts\.g|unpkg/, rt => rt.fulfill({ status: 200, contentType: 'application/javascript',
      body: rt.request().url().includes('opencc') ? 'window.OpenCC={Converter:()=>s=>s};' : '' }));   // 本機測試（沒有網路）用
    pg.on('pageerror', e => console.log('頁面錯誤', e.message));
    await pg.goto(`http://localhost:${port}/index.html${mode === 'ptu' ? '#ptu' : ''}`);
    await pg.waitForFunction(() => window.SCZH && document.getElementById('btnOnline'), null, { timeout: 120000 });
    await pg.evaluate(() => document.getElementById('btnOnline').click());
    await pg.waitForFunction(() => window.SCZH.ready(), null, { timeout: 600000 });
    await pg.waitForTimeout(2000);
    const [bi, pure, txt] = await pg.evaluate(() => [window.SCZH.buildOutput(), window.SCZH.buildPureOutput(), window.SCZH.installTxt()]);
    fs.writeFileSync(path.join(OUT, '安裝說明.txt'), txt);
    const suf = mode === 'ptu' ? '_PTU' : '';
    for (const [kind, text] of [['bi', bi], ['pure', pure]]) {
      if (text.length < 1000000) throw new Error(`${mode} ${kind} 太小（${text.length}）`);
      const name = `global_zh-TW${kind === 'pure' ? '_pure' : ''}${suf}`;
      fs.writeFileSync(path.join(OUT, name + '.ini'), text);
      const m = text.match(/^﻿?Frontend_PU_Version(?:,P)?=(.*)$/m);
      files[`${mode}_${kind}`] = { zip: name + '.zip', sha256: sha(Buffer.from(noBom(text), 'utf8')), lines: text.split('\n').length, game: m ? m[1].trim() : '' };
      console.log(mode, kind, files[`${mode}_${kind}`].lines, '行');
    }
    await pg.close();
  }
  await browser.close(); srv.close();
  const man = JSON.parse(fs.readFileSync(path.join(ROOT, 'data/sources.json'), 'utf8'));
  fs.writeFileSync(path.join(OUT, 'version.json'), JSON.stringify({ built: new Date().toISOString(), sources: man, files }, null, 2) + '\n');
})().catch(e => { console.error(e); process.exit(1); });
