// ===== SC 語言包合併引擎（瀏覽器與 Node 共用）=====
(function (root) {
  const CJK = /[\u3400-\u9fff\uf900-\ufaff]/;
  const KEY_LINE = /^[^\s=\\][^=]*?=/; // 鍵不以反斜線開頭；值內的斷行殘段（如 "\nCarrying..."）會接回上一行

  function parseIni(text) {
    if (text.charCodeAt(0) === 0xfeff) text = text.slice(1);
    const crlf = text.indexOf('\r\n') !== -1;
    text = text.replace(/\r\n?/g, '\n');
    const keys = [], map = new Map(), repaired = new Set(), dups = [];
    let last = null;
    for (const line of text.split('\n')) {
      if (line === '') continue;
      const m = KEY_LINE.exec(line);
      if (m && !/\s/.test(m[0].slice(0, -1))) {
        const k = m[0].slice(0, -1), v = line.slice(m[0].length);
        if (map.has(k)) dups.push(k); else keys.push(k);
        map.set(k, v); last = k;
      } else if (last !== null) {
        map.set(last, map.get(last) + line); repaired.add(last);
      }
    }
    return { keys, map, crlf, repaired: [...repaired], dups };
  }

  // ---------- 字典 ----------
  // 每行： 英文 => 中文 ；以 / 開頭結尾的是正規式（可用 $1）；# 開頭為註解
  const DEFAULT_TAIL_DICT = `# ExoAE 附加資訊的翻譯（只套用在從 ExoAE 接過來的片段）
Reputation Awarded (by difficulty): => 獲得聲望（依難度）：
Reputation Awarded: => 獲得聲望：
Multiple Blueprint Pools => 多個藍圖池
/Potential Blueprints \\((.+?) [Oo]nly\\)/ => 可能獲得的藍圖（僅限 {$1}）
Potential Blueprints => 可能獲得的藍圖
/Awarded from (.+?) level variants/ => {$1} 等級的任務變體可獲得
/\\bPool (\\d+)/ => 藍圖池 $1
Scenario Progress Points => 劇情進度點數
Ships to Expect => 預計出現的艦船
Cooldown: => 冷卻時間：
/(\\d+) ?mins?\\b/ => $1 分鐘
Debug Name(s): => 除錯名稱：
/ - (\\d+)d Rental/ => （$1 天租借）
/Final Wave: ?/ => 最終波：
/Targets( \\d+)?: ?/ => 目標$1：
/Hostiles( \\d+)?: ?/ => 敵方$1：
/Reinforcements( \\d+)?: ?/ => 增援$1：
/Support Ships( \\d+)?: ?/ => 支援艦$1：
/Scouts( \\d+)?: ?/ => 偵察艦$1：
/Defenders( \\d+)?: ?/ => 防守艦$1：
/Bombers( \\d+)?: ?/ => 轟炸機$1：
/Ambush( \\d+)?: ?/ => 伏擊$1：
/(\\w[\\w ]*?) \\((\\d+)% chance\\):/ => $1（$2% 機率）：
/Ace Pilot( \\d+)?（/ => 王牌飛行員$1（
/Ace Pilot( \\d+)?: ?/ => 王牌飛行員$1：
/Interdiction( \\d+)?: ?/ => 攔截$1：
/Heist Ships( \\d+)?: ?/ => 劫掠艦$1：
/Bosses( \\d+)?: ?/ => 首領$1：
/Escorts( \\d+)?: ?/ => 護航艦$1：
/Wave (\\d+): ?/ => 第 $1 波：
Medium Criminal Fighter Bomber => 中型不法分子戰鬥轟炸機
Medium Criminal Distortion Ship => 中型不法分子干擾型飛船
Criminal Distortion Ship => 不法分子干擾型飛船
Distortion Ship => 干擾型飛船
Heavy Fighter => 重型戰鬥機
Heavy Interceptor => 重型攔截機
Medium Fighter => 中型戰鬥機
Vanduul Combat Ship => 剜度戰鬥艦
Heavy Criminal Interceptor => 重型不法分子攔截機
Medium Criminal Interceptor => 中型不法分子攔截機
Light Criminal Interceptor => 輕型不法分子攔截機
Heavy Criminal Fighter => 重型不法分子戰鬥機
Medium Criminal Fighter => 中型不法分子戰鬥機
Light Criminal Fighter => 輕型不法分子戰鬥機
Criminal Gun Boat => 不法分子砲艇
Criminal Snub Fighter => 不法分子短程戰機
(any variant) => （任意型號）
Any Vanduul Ship => 任意剜度飛船
Any Criminal Ship => 任意不法分子飛船
/ ?\\(Target\\)/ => （目標）
Total => 總計
Transport => 運輸
Defense => 防禦
Collection => 收集
(Split) => （分攤）
/\\[Regional Variants\\] example locations: ([^<]+)/ => [區域變體] 範例地點：{,$1}
/ Rep\\]/ =>  聲望]
[BP] => [藍圖]
Warning: Some blueprint strings in this pool may have been assigned to the wrong item by CIG. Check scmdb.net for manually corrected pools => 警告：此藍圖池中部分藍圖可能被 CIG 對應到錯誤物品，修正後的清單請至 scmdb.net 查詢`;

  const DEFAULT_TERM_DICT = `# 簡轉繁之後，再套用到所有中文內容的自訂替換（左邊寫繁體轉換後的結果）
# 例：
# 視頻 => 影片
`;

  function parseDict(txt) {
    const out = [];
    for (const raw of (txt || '').split('\n')) {
      const line = raw.replace(/\s+$/, '');
      if (!line.trim() || line.trim().startsWith('#')) continue;
      const i = line.indexOf(' => ');
      if (i < 0) continue;
      const a = line.slice(0, i), b = line.slice(i + 4);
      if (a.length > 2 && a.startsWith('/') && a.endsWith('/')) {
        try { out.push({ re: new RegExp(a.slice(1, -1), 'g'), to: b }); } catch (e) { /* 忽略錯誤正規式 */ }
      } else out.push({ s: a, to: b });
    }
    // 純文字依長度由長到短，避免短詞先吃掉長詞；正規式保持書寫順序並排在前面
    const res = out.filter(x => x.re), str = out.filter(x => !x.re).sort((x, y) => y.s.length - x.s.length);
    return res.concat(str);
  }

  // 「預計出現的艦船」裡的通用艦種：Hard Criminal Large Combat Ship → 不法分子大型戰鬥艦（困難）
  const SHIP_DIFF = {'Very Easy': '極簡單', 'Easy': '簡單', 'Medium': '中等', 'Hard': '困難', 'Very Hard': '極困難'};
  const SHIP_FACTION = {Criminal: '不法分子', Ninetails: '九尾', Civilians: '平民', PrivateSecurity: '私人保全', Advocacy: '督導局', XenoThreat: '異種威脅', Vanduul: '剜度'};
  const SHIP_TYPE_RE = /\b(?:(Very Easy|Easy|Medium|Hard|Very Hard) )?(Criminal|Ninetails|Civilians|PrivateSecurity|Advocacy|XenoThreat) (?:(Super|VeryHard) )?(?:(Large) )?Combat Ship\b/g;
  function shipTypes(s) {
    if (!/Combat Ship|Ship[s]? to Expect|預計出現|Any \w+ Ship/.test(s)) return s;
    return s.replace(SHIP_TYPE_RE, (_, d, f, sup, lg) => SHIP_FACTION[f] + (sup === 'Super' ? '超級' : '') + (lg ? '大型' : '') + '戰鬥艦' +
        (sup === 'VeryHard' ? '（極困難）' : d ? '（' + SHIP_DIFF[d] + '）' : ''))
      .replace(/\bAny (Criminal|Ninetails|Civilians|PrivateSecurity|Advocacy|XenoThreat|Vanduul) Ship\b/g, (_, f) => '任意' + SHIP_FACTION[f] + '飛船')
      .replace(/ or (?=\d+x )/g, ' 或 ');
  }

  function applyDict(s, dict, gloss) {
    for (const d of dict) {
      if (d.re) {
        s = s.replace(d.re, (...m) => {
          let t = d.to;
          t = t.replace(/\{,\$(\d)\}/g, (_, n) => (m[+n] || '').split(/,\s*/).map(x => glossLookup(x.trim(), gloss)).join('、'));
          t = t.replace(/\{\$(\d)\}/g, (_, n) => glossLookup(m[+n] || '', gloss));
          t = t.replace(/\$(\d)/g, (_, n) => m[+n] || '');
          return t;
        });
      } else if (s.includes(d.s)) s = s.split(d.s).join(d.to);
    }
    return s;
  }
  function glossLookup(en, gloss) { return (gloss && gloss.get(en)) || en; }

  // 從兩個檔案自動建立「短英文 → 中文」詞彙表（例如 Jr. Contractor → 初級承包商）
  function buildGlossary(zhT, exo) {
    const votes = new Map();
    for (const [k, ev] of exo.map) {
      if (ev.length > 40 || CJK.test(ev) || /[<~\\]/.test(ev)) continue;
      const zv = zhT.get(k);
      if (!zv || !CJK.test(zv) || zv.length > 30) continue;
      let m = votes.get(ev); if (!m) votes.set(ev, m = new Map());
      m.set(zv, (m.get(zv) || 0) + 1);
    }
    const g = new Map();
    for (const [en, m] of votes) g.set(en, [...m].sort((a, b) => b[1] - a[1])[0][0]);
    return g;
  }

  // ---------- 規則 ----------
  const P = '\\n\\n'; // ini 內的段落分隔（字面上的 \n\n）
  const normPunct = s => s.replace(/：/g, ':').replace(/，/g, ',').replace(/（/g, '(').replace(/）/g, ')').replace(/\s+/g, '');
  const trimTail = s => s.replace(/(?:\\n|\s)+$/, '');
  const TITLE_SUFFIX = /\s*(<EM4>(?:\s*\[[^\]<]*\]\*?)+\s*<\/EM4>)\s*$/;

  const EXO_MARK = /(?:\\n)+(?=<EM4>(?:Reputation Awarded|Ships to Expect|Cooldown:|Debug Name|Potential Blueprints|Multiple Blueprint Pools|Scenario Progress Points|Pool \d|Awarded from))/;
  function emTailCount(v) {
    const ps = trimTail(v).split(P); let n = 0;
    for (let i = ps.length - 1; i >= 0; i--) { if (/^(?:\s|\\n)*<EM4>/.test(ps[i])) n++; else break; }
    return { n, ps };
  }
  const BR = /\[[^\]\n]{1,40}\]/g;
  function tagDiff(ev, zv) {
    // 只比「數量」：原版就有的 [Recon] 被翻成 [侦察] 不算差異；[ Groaning ] 這類語音標記忽略
    const cnt = (v, re) => (v.match(re) || []).filter(t => !/^\[ /.test(t)).length;
    const d = [];
    const be = cnt(ev, BR), bz = cnt(zv, BR) + cnt(zv, /【[^】]{1,40}】/g);
    if (be > bz) d.push('[標籤] ×' + (be - bz));
    const ce = cnt(ev, /<EM\d>/g), cz = cnt(zv, /<EM\d>/g);
    if (ce > cz) d.push('<EM> ×' + (ce - cz));
    return d;
  }

  const ROUTE = /\s*\|\s*((?:from |to )?~mission\([^)]*\)(?:\s*>\s*~mission\([^)]*\))?)\s*$/;
  // 去掉 ExoAE／MrKraken 加的標題標籤與獎勵區塊，只留原文本體
  function coreText(v) {
    v = v || '';
    const m = EXO_MARK.exec(v); if (m) v = v.slice(0, m.index);
    return v.replace(TITLE_SUFFIX, '').replace(/(?:\\n|\s)+$/, '');
  }
  const plainCore = v => coreText(v).replace(/<\/?EM\d*>/g, '').replace(/\s+/g, ' ').trim();
  const AUTO_CATS = new Set(['title', 'tail', 'wrap']);
  const toks = v => (v || '').match(/~\w+\([^)]*\)|%l?[sdif]/g) || [];
  function validate(e) {
    const iss = [], out = e.out || '';
    const open = (out.match(/<EM\d>/g) || []).length, close = (out.match(/<\/EM\d>/g) || []).length;
    const bal = v => (v.match(/<EM\d>/g) || []).length - (v.match(/<\/EM\d>/g) || []).length;
    if (open !== close && bal(out) !== bal(e.zh || '')) iss.push('<EM4> 標籤沒有成對');
    const have = new Set(toks(out));
    const miss = [...new Set(toks(e.exo))].filter(t => !have.has(t));
    if (miss.length) iss.push('少了變數 ' + miss.slice(0, 3).join(' '));
    // 從 ExoAE 接進來、翻譯後仍殘留的英文（物品清單「- xxx」和地名除外）
    let from = Math.max(0, out.length - (e.added || '').length - 20);
    if (from > 0) { const nl = out.indexOf('\\n', from); from = nl >= 0 ? nl + 2 : from; } // 跳過切到一半的那行（那是漢化原文）
    const tail = out.slice(from);
    const left = tail.split('\\n').filter(l => !/^\s*- /.test(l))
      .map(l => l.replace(/<\/?EM\d>/g, '').replace(/~\w+\([^)]*\)/g, '').replace(/\[[^\]]*\]/g, ''))
      .filter(l => /[A-Za-z]{4,}(?:\s+[A-Za-z]{2,}){1,}/.test(l) && !/[\u4e00-\u9fff]/.test(l.replace(/[A-Za-z].*$/, '')) );
    if (left.length) iss.push('附加資訊有英文沒翻到：' + left[0].trim().slice(0, 40));
    if (!e.zh || !e.zh.trim()) iss.push('繁中原譯是空的');
    return iss;
  }

  /**
   * 回傳 { entries: [...], stats }
   * entry: { k, cat, out, zh, zhRaw, exo, van, added }
   * cat：
   *   same      兩邊一樣或只需繁化（不審核）
   *   zh        採用繁中（不審核）
   *   en_exo    繁中檔仍是英文 → 採用 ExoAE（含標籤）
   *   title     任務標題補上 ExoAE 的 [聲望/藍圖] 標籤
   *   tail      任務說明補上 ExoAE 的獎勵/藍圖清單
   *   wrap      （有原版時）ExoAE 在原文前後加的內容，接到繁中
   *   check     ExoAE 有改動但無法自動接 → 需人工
   *   zh_only / exo_only  只存在於一邊
   *   updated   （有 opts.exoBase 時）ExoAE 英文跟漢化當時對照的版本不同 → 中文可能過時
   */
  function merge(zhRaw, zhT, exo, van, opts) {
    opts = opts || {};
    // 額外的繁中翻譯（例如 PTU 新增／更新條目）：直接放進漢化資料，之後照一般規則處理
    // ExoAE 漏掉的鍵：用其他英文來源（MrKraken StarStrings）補進英文資料
    if (opts.exoFill && opts.exoFill.size) {
      const map = new Map(exo.map), keys = exo.keys.slice();
      for (const [k, v] of opts.exoFill) if (!map.has(k)) { keys.push(k); map.set(k, v); }
      exo = Object.assign({}, exo, { map, keys });
    }
    const extra = opts.zhExtra && opts.zhExtra.size ? opts.zhExtra : null;
    if (extra) {
      var zhHad = new Set(zhRaw.map.keys()); // 漢化包原本就有的鍵：分辨「新增」或「更新」
      const map = new Map(zhRaw.map), keys = zhRaw.keys.slice(), t = new Map(zhT);
      for (const [k0, v] of extra) {
        // 鍵名前加「+」：遊戲會用到、但所有語言包都缺的鍵，強制補上
        const add = k0.startsWith('+'), k = add ? k0.slice(1) : k0;
        if (!add && !exo.map.has(k) && !map.has(k)) continue;
        if (!map.has(k)) keys.push(k); map.set(k, v); t.set(k, v);
      }
      zhRaw = Object.assign({}, zhRaw, { map, keys }); zhT = t;
    }
    // 相同英文自動套用：沒有中文的條目，如果別的鍵有一模一樣的英文、而且已經有中文，就借用那句中文
    //（5.0 新增的條目很多只是換了鍵名；名稱類載具／任務地點另外處理，佔位文字與只有變數的不套）
    const sameEn = new Set();
    if (opts.sameEn !== false) {
      const SKIP = /^(vehicle_name|mission_location)/i, cnt = new Map();
      for (const k of exo.keys) {
        const ev = exo.map.get(k), zr = zhRaw.map.get(k);
        if (SKIP.test(k) || zr === undefined || !CJK.test(zr) || !ev || ev.length < 3) continue;
        const vv = van ? van.map.get(k) : undefined;
        if (vv !== undefined && vv !== ev && !(extra && extra.has(k))) continue;   // 英文改過、中文可能過時的不拿來借
        const tv = zhT.get(k); if (!tv || !CJK.test(tv)) continue;
        let c = cnt.get(ev); if (!c) cnt.set(ev, c = new Map());
        c.set(tv, (c.get(tv) || 0) + 1);
      }
      let map = null, t = null, keys = null;
      for (const k of exo.keys) {
        const ev = exo.map.get(k);
        if (SKIP.test(k) || zhRaw.map.has(k) || !cnt.has(ev)) continue;
        const words = String(ev).replace(/~\w+\s?\([^)]*\)/g, '').replace(/<\/?EM\d*>/g, '');
        if (/^\s*(PH\b|PLACEHOLDER|<-=MISSING=->)/.test(ev) || (!/[a-z]{3,}/.test(words) && !/\b[A-Z][a-z]{2,}\b/.test(words))) continue;
        const best = [...cnt.get(ev)].sort((a, b) => b[1] - a[1])[0][0];
        if (!map) { map = new Map(zhRaw.map); t = new Map(zhT); keys = zhRaw.keys.slice(); }
        keys.push(k); map.set(k, best); t.set(k, best); sameEn.add(k);
      }
      if (map) { zhRaw = Object.assign({}, zhRaw, { map, keys }); zhT = t; }
    }
    const tailDict = parseDict(opts.tailDict != null ? opts.tailDict : DEFAULT_TAIL_DICT);
    const gloss = buildGlossary(zhT, exo);
    const tr = s => shipTypes(applyDict(s, tailDict, gloss));
    const classMap = Object.assign({}, DEFAULT_CLASS_MAP, opts.classMap || {});
    const fill = new Map();
    for (const d of parseDict(opts.fill != null ? opts.fill : DEFAULT_FILL)) if (d.s) fill.set(d.s.trim(), d.to);
    const forceExo = new Set((opts.forceExo != null ? opts.forceExo : DEFAULT_FORCE_EXO).split(/\r?\n/).map(x => x.replace(/#.*/, '').trim()).filter(Boolean));
    // 結尾加 * 代表「這個開頭的所有條目」
    const forcePrefix = [...forceExo].filter(x => x.endsWith('*')).map(x => x.slice(0, -1));
    const entries = [], stats = {};
    const add = (e) => { if (sameEn.has(e.k)) e.sameEn = true; entries.push(e); stats[e.cat] = (stats[e.cat] || 0) + 1; };

    for (const k of exo.keys) {
      const ev = exo.map.get(k), zr = zhRaw.map.get(k), zv = zhT.get(k);
      const vv = van ? van.map.get(k) : undefined;
      const base = { k, zh: zv, zhRaw: zr, exo: ev, van: vv };
      if (forceExo.has(k) || forcePrefix.some(p => k.startsWith(p))) { add({ ...base, cat: 'force', out: ev }); continue; }
      if (fill.has(k)) { add({ ...base, cat: 'fill', out: fill.get(k) }); continue; }
      if (zr === undefined) {
        // 只有代號、型號、變數（如 D1PF11、REC-A、~mission(Title)）沒有要翻的字：直接用英文，不列入「需要你看」
        const words = String(ev).replace(/~\w+\s?\([^)]*\)/g, '').replace(/<\/?EM\d*>/g, '');
        if (/^\s*(PH\b|PLACEHOLDER|<-=MISSING=->)/.test(ev) || (!/[a-z]{3,}/.test(words) && !/\b[A-Z][a-z]{2,}\b/.test(words))) {
          add({ ...base, cat: 'en_exo', out: ev, from: 'code' }); continue;   // 官方佔位文字（PH - …）也一樣
        }
        add({ ...base, cat: 'exo_only', out: ev }); continue;
      }
      if (zv === ev) { add({ ...base, cat: 'same', out: zv }); continue; }

      const zhIsCJK = CJK.test(zr);
      const exoChanged = vv === undefined ? null : ev !== vv;

      if (!zhIsCJK && (normPunct(zr) === normPunct(ev) || exoChanged === false)) { add({ ...base, cat: 'same', out: zv }); continue; }
      if (zhIsCJK && exoChanged === false) { add({ ...base, cat: 'zh', out: zv }); continue; }

      // 有原版英文：精確找出 ExoAE 在原文前/後加了什麼
      if (vv !== undefined && vv.length > 0) {
        const at = ev.indexOf(vv);
        if (at >= 0) {
          const pre = ev.slice(0, at), post = ev.slice(at + vv.length);
          const out = (pre ? tr(pre) : '') + (post ? trimTail(zv) + tr(post) : zv);
          add({ ...base, cat: 'wrap', out, added: pre + (pre && post ? ' … ' : '') + post });
          continue;
        }
      }

      // 規則 1：任務標題結尾的 <EM4>[100 Rep] [BP]*</EM4>
      const mt = TITLE_SUFFIX.exec(ev);
      if (mt && !/<\/EM4>\s*$/.test(zv)) {
        // 貨運標題中間還有「| 起點 > 終點」路線，漢化沒有的話一起接上
        const body = ev.slice(0, mt.index);
        const mr = ROUTE.exec(body);
        let route = '';
        if (mr && !toks(mr[1]).every(t => zv.includes(t))) route = ' | ' + mr[1].replace(/^from\s+/, '自 ').replace(/^to\s+/, '至 ');
        add({ ...base, cat: 'title', out: zv.replace(/\s+$/, '') + route + ' ' + tr(mt[1]), added: (mr && route ? mr[0].trim() + ' ' : '') + mt[1] });
        continue;
      }
      // 規則 2a：ExoAE 的獎勵區塊（從第一個「Reputation Awarded / Potential Blueprints…」段落到結尾）
      const mk = EXO_MARK.exec(ev);
      if (mk && !EXO_MARK.test(zr)) {
        const extra = ev.slice(mk.index).replace(/^(?:\s|\\n)+/, '').replace(/(?:\\n|\s)+$/, '');
        add({ ...base, cat: 'tail', out: trimTail(zv) + P + tr(extra), added: extra });
        continue;
      }
      // 規則 2b：說明結尾多出的其他 <EM4> 段落
      const te = emTailCount(ev), tz = emTailCount(zv);
      if (te.n > tz.n && te.n - tz.n < te.ps.length) {
        const extra = te.ps.slice(te.ps.length - (te.n - tz.n)).join(P).replace(/^(?:\s|\\n)+/, '');
        add({ ...base, cat: 'tail', out: trimTail(zv) + P + tr(extra), added: extra });
        continue;
      }
      // 漢化本來就是英文的條目：零件等級翻成中文，其餘直接用 ExoAE
      if (!zhIsCJK) {
        const mc = COMP_RE.exec(ev);
        if (mc && classMap[mc[1].toUpperCase()]) {
          add({ ...base, cat: 'comp', out: classMap[mc[1].toUpperCase()] + mc[2] + mc[3].toUpperCase() + '-' + mc[4], added: mc[1] + '-' + mc[2] + mc[3] });
        } else add({ ...base, cat: 'en_exo', out: ev });
        continue;
      }
      // 其他：標籤數量不同，或（有原版時）ExoAE 確定有改
      const d = tagDiff(ev, zv);
      if (exoChanged === true || d.length) {
        add({ ...base, cat: 'check', out: zv, added: d.join(' ') });
        continue;
      }
      add({ ...base, cat: 'zh', out: zv });
    }
    // 自動合併的項目做檢查：有問題的改列「問題項目」，其餘直接採用、不必審核
    for (const e of entries) {
      if (!AUTO_CATS.has(e.cat)) continue;
      const iss = validate(e);
      if (iss.length) { stats[e.cat]--; stats.issue = (stats.issue || 0) + 1; e.from = e.cat; e.cat = 'issue'; e.issues = iss; }
    }
    // 礦石：壓成「中文＋英文縮寫」，每行不超過指定字數
    if (opts.ore !== false) {
      const ores = oreProposals(entries, zhT, exo, gloss, opts.ore || {});
      for (const e of entries) {
        const o = ores.get(e.k); if (!o) continue;
        stats[e.cat]--; stats.ore = (stats.ore || 0) + 1;
        e.from = e.cat; e.cat = 'ore'; e.out = o.out; e.note = o.note; e.len = o.len;
      }
    }
    // 地點：英文在前、中文在後
    if (opts.loc !== false) {
      const L = locProposals(entries, exo, Object.assign({ biNames: opts.locNames || opts.biNames, layout: opts.locLayout || 'wrapbracket' }, opts.loc || {})  /* 地點：中文⏎[English]（地圖、HUD 一行太長；商店「選擇遞送位置」下拉選單會疊字，使用者選擇換行） */);
      for (const e of entries) {
        const v = L.get(e.k); if (v === undefined || v === e.out) continue;
        stats[e.cat]--; stats.loc = (stats.loc || 0) + 1;
        e.from = e.cat; e.cat = 'loc'; e.out = v;
      }
    }
    // 飛船：預設英文在前、中文在後（中文名來自星際公民汉化组），讓遊戲裡的飛船清單照廠商英文名排序
    // shipOrder：en＝英文在前（預設）；zh＝中文在前
    // 完整船名（不是 _short）缺廠商時依鍵名補上，例如 Cutlass Black PYAM Exec → Drake Cutlass Black PYAM Exec
    const SHIP_MFR = { AEGS: 'Aegis', ANVL: 'Anvil', ARGO: 'Argo', DRAK: 'Drake', RSI: 'RSI' };
    const MFR_WORDS = /^(Aegis|Anvil|Aopoa|Argo|Banu|C\.O\.|Consolidated|Crusader|Drake|Esperia|Gatac|Grey's|Greycat|Kruger|MISC|Mirai|Origin|RSI|Syulen|Tumbril|Vanduul)\b/;
    const shipEn = (k, en) => {
      if (/_short/i.test(k)) return en;
      en = en.replace(/^ARGO\b/, 'Argo');
      const m = /^vehicle_Name([A-Z]+)_/.exec(k), mfr = m && SHIP_MFR[m[1]];
      if (!mfr || MFR_WORDS.test(en) || /^(Advocacy|KRF)\b/.test(en)) return en;
      return mfr + ' ' + en;
    };
    if (opts.ships && opts.ships.size) {
      for (const e of entries) {
        if (!/^vehicle_Name/.test(e.k)) continue;
        const z = (opts.ships.get(e.k) || (opts.biNames && opts.biNames.get(e.k)) || '').replace(/(?:\\n|\s)+$/, '').trim(), en = (e.out || '').replace(/(?:\\n|\s)+$/, '').trim();
        if (!z || !en || CJK.test(en)) continue;
        if (z.includes(en)) { if (CJK.test(z) && e.out !== z) { stats[e.cat]--; stats.ship = (stats.ship || 0) + 1; e.from = e.cat; e.cat = 'ship'; e.shipZh = z; e.out = z; } continue; }   // 已是「英文 中文」的現成寫法（例如 Marauder 劫掠者）
        stats[e.cat]--; stats.ship = (stats.ship || 0) + 1;
        // 太長就把後面那個語言換到下一行（中文算 1 字、英文數字算半字）
        // 版面：wrap＝一律分兩行（預設）；auto＝超過 shipWrap 字才換行；line＝同一行
        const layout = opts.shipLayout || 'wrap', wrap = opts.shipWrap == null ? 15 : +opts.shipWrap;
        const enFirst = opts.shipOrder !== 'zh', en2 = enFirst ? shipEn(e.k, en) : en;
        const one = enFirst ? en2 + ' ' + z : z + ' ' + en2, two = enFirst ? en2 + '\\n' + z : z + '\\n' + en2;
        e.from = e.cat; e.cat = 'ship'; e.shipZh = z;
        e.out = layout === 'line' ? one : layout === 'auto' ? (wrap > 0 && textLen(one, true) > wrap ? two : one) : two;
      }
    }
    // 任務地點：中文⏎[English]（任務目標的 HUD 一行太長，所以換行；中文以 cosmo 為主，缺的用汉化组）
    if (opts.mlocs && opts.mlocs.size) {
      for (const e of entries) {
        if (!/^mission_location/i.test(e.k) || e.cat === 'fill' || e.cat === 'force') continue;
        const z = (opts.mlocs.get(e.k) || ((opts.locNames || opts.biNames) && (opts.locNames || opts.biNames).get(e.k)) || '').trim(), en = (e.out || '').trim();
        if (!z || !en || CJK.test(en)) continue;
        const words = en.split(/\s+/).filter(Boolean).length;
        const out = z.includes(en) ? z : locFmt(en, z, opts.mlocLayout || 'wrapbracket'); void words;
        stats[e.cat]--; stats.mloc = (stats.mloc || 0) + 1;
        e.from = e.cat; e.cat = 'mloc'; e.out = out;
      }
    }
    // 裝備／物品名稱：英文一行、中文一行（照 cosmo 的格式；中文 cosmo 優先，缺的用汉化组全汉化）
    // 注意：遊戲的商店終端只顯示名稱的第一行（英文）；opts.itemLayout = 'line' 改成同一行
    // 零件保留等級與尺寸：MIL-1B "Delphi RS-10" 軍規1B-德爾菲 RS-10
    if (opts.biNames && opts.biNames.size && opts.biItems !== false) {
      const SEP = (opts.itemLayout || 'wrap') === 'wrap' ? '\\n' : ' ';
      const cmap = Object.assign({}, DEFAULT_CLASS_MAP, (opts.ore && opts.ore.classMap) || {});
      for (const e of entries) {
        if (!/^(item_?name|items_)/i.test(e.k) || ['ore', 'force', 'fill', 'ship', 'loc', 'mloc', 'rank'].includes(e.cat)) continue;
        const en = String(e.exo != null ? e.exo : e.out || '').replace(/(?:\\n|\s)+$/, '').trim();
        if (!en || CJK.test(en) || /[~%<]/.test(en)) continue;
        let zh = opts.biNames.get(e.k) || (CJK.test(e.zh || '') ? e.zh : '');
        zh = String(zh).replace(/\\n/g, ' ').trim();
        if (!zh || !CJK.test(zh)) continue;
        const mc = COMP_RE.exec(en);
        if (mc) {   // 零件：中文行改成「軍規1B-德爾菲 RS-10」（去掉「（軍用 B 級 尺寸 1）」這類說明，等級尺寸已在前面）
          const name = zh.replace(/\s*[（(][^（）()]*(級|尺寸)[^（）()]*[)）]\s*$/, '').replace(/^(民用|軍規|軍用|工業|隱形|競速)\s*\d[A-D]\s*-?\s*/, '').trim();
          zh = (cmap[mc[1].toUpperCase()] || mc[1].toUpperCase()) + mc[2] + mc[3].toUpperCase() + '-' + name;
        }
        stats[e.cat]--; stats.bi = (stats.bi || 0) + 1;
        e.from = e.cat; e.cat = 'bi'; e.biZh = zh; e.biEn = en; e.zhSrc = opts.biSrc ? opts.biSrc.get(e.k) || '' : '';
        e.out = en + SEP + zh;
      }
    }
    // 聲望等級：前面加上 LV.1～LV.N（第 0 級「申請者／中立」不加）
    if (opts.rankLv !== false) {
      const RANK_RE = /^(?:RepScope_[A-Za-z]+_Rank|RepStanding_[A-Za-z]+_Rank|RacingRep_Ship_Rank)(\d+)(?:_Name)?(?:,P)?$/;
      for (const e of entries) {
        const m = RANK_RE.exec(e.k); if (!m || +m[1] === 0 || !e.out || /^LV\.\d/i.test(e.out)) continue;
        if (e.cat === 'force' || e.cat === 'fill') continue;
        stats[e.cat]--; stats.rank = (stats.rank || 0) + 1;
        e.from = e.cat; e.cat = 'rank'; e.out = 'LV.' + m[1] + ' ' + e.out.trim();
      }
    }
    // 漢化固定不動、ExoAE 改版時：英文變了的條目，中文可能已過時
    if (opts.exoBase) {
      for (const e of entries) {
        // 輸出完全由 ExoAE 產生的分類（礦石、零件等級、未中文化）會自動跟著新版，不用列出
        if (['exo_only', 'issue', 'ore', 'comp', 'en_exo', 'same', 'force', 'fill', 'ship', 'mloc', 'bi'].includes(e.cat) || (e.cat === 'loc' && e.from !== 'zh')) continue;
        if (extra && extra.has(e.k)) { e.extra = true; continue; } // 已另外翻譯
        const bv = opts.exoBase.map.get(e.k);
        if (bv === undefined || bv === e.exo || plainCore(bv) === plainCore(e.exo)) continue; // 只差在藍圖清單、聲望標籤、<EM> 強調標記或空白的不算
        stats[e.cat]--; stats.updated = (stats.updated || 0) + 1;
        e.from = e.from || e.cat; e.cat = 'updated'; e.oldExo = bv;
      }
    }
    // 另外翻譯的條目（PTU）：單獨列成「新增（已翻譯）」「更新（已翻譯）」，方便查看
    if (extra) {
      for (const e of entries) {
        if (!(extra.has(e.k) || extra.has('+' + e.k)) || ['issue', 'bi', 'loc', 'mloc', 'ship'].includes(e.cat)) continue;
        const c = zhHad.has(e.k) ? 'tr_upd' : 'tr_new';
        stats[e.cat]--; stats[c] = (stats[c] || 0) + 1;
        e.from = e.from || e.cat; e.cat = c;
        if (c === 'tr_upd' && opts.exoBase && opts.exoBase.map.has(e.k)) e.oldExo = opts.exoBase.map.get(e.k);
      }
    }
    const seen = new Set(exo.keys);
    // 新版把鍵名改成「…,P」（或反過來）的，舊鍵不再保留：例如 Frontend_PU_Version 會留下舊版本號，讓安裝器以為還是舊版
    const renamed = k => seen.has(k.endsWith(',P') ? k.slice(0, -2) : k + ',P');
    for (const k of zhRaw.keys) if (!seen.has(k) && !renamed(k)) add({ k, cat: 'zh_only', out: zhT.get(k), zh: zhT.get(k), zhRaw: zhRaw.map.get(k), exo: undefined, van: van ? van.map.get(k) : undefined });
    return { entries, stats, gloss };
  }

  // 漢化包漏翻、由你補上的翻譯（鍵名 => 中文）
  const DEFAULT_FILL = `# 鍵名 => 中文。漢化包漏翻的條目在這裡補上，會直接取代輸出
mission_items_QTQuantumBeacon => 量子信標
mission_items_QTDistressBeacon => 遇險信標
mission_items_QTPatrolBeacon => 巡邏信標
mission_items_QTRendezvousBeacon => 會合信標
mission_items_BlackBox => 飛行記錄器
mission_items_Confidential => 機密
mission_items_Derelict => 殘骸
item_NameBRAA_groundturret_AA => AAT-34 砲台
item_NameBRAA_groundturret_AA_short => AAT-34 砲台
item_NameBEHR_groundturret_AA_S4 => AAT-21 砲台
item_NameBEHR_groundturret_AA_S4_short => AAT-21 砲台
`;

  // 一律用 ExoAE 原文、不翻譯的條目（一行一個鍵名）
  const DEFAULT_FORCE_EXO = `# 一行一個條目鍵名，這些一律用 ExoAE 原文
comm_HackedConnection
# 通訊頻道清單（無線電圖示那一列）的字型沒有中文字：「小隊」會變成「å°é」亂碼
comms_suffix_*
# 小隊頻道的名稱（頻道清單、語音通訊面板）也是同一種字型，同樣會變成「å°é」
chat_command_party
# HUD 萬向節模式縮寫：這個位置的字型沒有中文字，中文會變成亂碼
hud_gimbal_mode_short_auto
hud_gimbal_mode_short_fixed
hud_gimbal_mode_short_manual
hud_gimbal_mode_short_ads_fixed
hud_gimbal_mode_short_ads_manual
# HUD 武器瞄準區（萬向節狀態、瞄準方式）：這個位置的字型沒有中文字，一律用英文
hud_aimable_gimbal*
hud_aimable_*
`;

  // ---------- 地點 ----------
  // 漢化包沒翻的地點（多半是 Stanton、Pyro）可以在這裡補中文
  const DEFAULT_LOC_ZH = `# 英文 => 中文。只用在漢化包沒翻、仍是英文的地點名稱
Stanton => 斯坦頓
Hurston => 赫斯頓
Crusader => 十字軍
ArcCorp => 弧光星
microTech => 微科星
Yela => 耶拉
Calliope => 卡利俄佩
Clio => 克利俄
Euterpe => 歐忒耳佩
Area18 => 18區
Levski => 列夫斯基
Grim HEX => 六角灣
Pyro => 派羅
Ruin Station => 廢墟空間站
Stanton Gateway => 斯坦頓星門
Pyro Gateway => 派羅星門
Port Olisar => 奧麗莎空間站
Seraphim Station => 熾天使空間站
Everus Harbor => 埃弗勒斯空間站
Baijini Point => 拜基尼空間站
Port Tressler => 特雷斯勒空間站
`;
  // 地點格式：wrapbracket＝中文 [English]，整行超過 30 個字（中英文都算）才換行成 中文⏎[English]（預設）；
  // bracket＝中文 [English]；line＝English 中文；wrap＝English⏎中文
  const LOC_WRAP_AT = 30;
  function locFmt(en, zh, layout) {
    if (layout === 'line') return en + ' ' + zh;
    if (layout === 'wrap') return en + '\\n' + zh;
    const one = zh + ' [' + en + ']';
    if (layout === 'wrapbracket' && [...one].length > LOC_WRAP_AT) return zh + '\\n[' + en + ']';
    return one;
  }
  function locProposals(entries, exo, o) {
    // 星系名稱：有 XxxSystem / Xxx_Star 鍵，或值是「Xxx System」
    const sys = new Set();
    for (const k of exo.keys) {
      let m = /^([A-Z][a-z]+)(?:System|_Star)$/.exec(k); if (m) sys.add(m[1]);
      if (/^[A-Z][a-z]+$/.test(k) && / System$/.test(exo.map.get(k) || '')) sys.add(k);
    }
    const re = new RegExp('^(?:(?:' + [...sys].join('|') + ')(?:\\d+[a-z]?)?(?:_[A-Za-z0-9_\\-]+)?|(?:' + [...sys].join('|') + ')(?:Star|System)|RR_[A-Za-z0-9_]+|ui_pregame_port_\\w+_name)(?:,P)?$', 'i');   // 不分大小寫（stanton2_…、pyro_…）
    const bad = /desc|Desc|DESC|_Org|Courier|_from|[Hh]int|[Mm]ission|[Tt]itle|_obj|[Ss]hop|RepUI|Allies|Enemies|Regen|decal|_NYX_|^NYX_|^nyx_[a-z]/;
    const dict = new Map();
    for (const d of parseDict(o.zhNames != null ? o.zhNames : DEFAULT_LOC_ZH)) if (d.s) dict.set(d.s, d.to);
    const out = new Map();
    const esc = x => x.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    for (const e of entries) {
      if (!re.test(e.k) || bad.test(e.k) || e.exo == null || e.zh == null) continue;
      if (!['zh', 'same', 'en_exo', 'exo_only', 'tr_new'].includes(e.cat)) continue;
      const en = e.exo.trim();
      if (!en || en.length > 60 || /[~%<:\\]/.test(en) || CJK.test(en)) continue;
      let zh = e.zh.trim();
      if (CJK.test(zh)) {
        zh = zh.replace(new RegExp('\\s*[（(]\\s*' + esc(en) + '\\s*[)）]\\s*', 'g'), '').trim();   // 艾若(Aero) → 艾若
        if (!zh || zh.includes(en)) continue;
        out.set(e.k, locFmt(en, zh, o.layout));
      } else {
        const z = dict.get(en) || (o.biNames && o.biNames.get(e.k));
        if (z && CJK.test(z)) out.set(e.k, locFmt(en, z, o.layout));
      }
    }
    return out;
  }

  // ---------- 零件等級 ----------
  const DEFAULT_CLASS_MAP = { CIV: '民用', MIL: '軍規', IND: '工業', STL: '隱形', STH: '隱形', CMP: '競速' };
  // MIL-1C "Bracer"  /  Mil/1/B Delphi RS-10
  const COMP_RE = /^(CIV|MIL|IND|STL|STH|CMP)[-\/]S?(\d+)\/?([A-Da-d])\s+"?(.+?)"?\s*$/i;

  // ---------- 礦石 ----------
  // 預設中文名（遊戲漢化沒有的才用；標 * 的是建議譯名，請自行確認）
  const DEFAULT_ORE_ZH = `# 英文 => 中文（漢化包裡已有的礦石會自動抓，不用寫在這裡；寫了會優先用這裡的）
Aluminum => 鋁
Diamond => 鑽石
Sadaryx => 薩達瑞晶
Savrilium => 薩維里
Carinite => 科力晶
Saldynium => 薩迪尼金
Beradom => 貝拉頓石*
Feynmaline => 費曼電氣石*
Glacosite => 格拉科石*
Jaclium => 賈克金屬*
Janalite => 賈納石*`;
  const DEFAULT_ORE_ABBR = `# 英文 => 縮寫。寫在這裡的一定照用（就算超過字數）；沒寫的自動取能互相分辨的開頭 3–6 個字母
Quantainium => Quan
Tungsten => Tung
Savrilium => Sav
Saldynium => Saldy
Sadaryx => Sadaryx
Carinite => Carinite
`;
  const ORE_SUFFIX = { ore: '礦', raw: '原', pure: '純' };
  const ALIAS = { aluminium: 'aluminum', savrillium: 'savrilium' };

  function textLen(s, half) {
    let n = 0;
    for (const ch of s) n += half && ch.charCodeAt(0) < 0x2e80 ? 0.5 : 1;
    return n;
  }
  function oreProposals(entries, zhT, exo, gloss, o) {
    const limit = o.limit || 14, half = !!o.halfWidth;
    const zhOver = new Map(), abbrOver = new Map();
    for (const d of parseDict(o.zhNames != null ? o.zhNames : DEFAULT_ORE_ZH)) if (d.s) zhOver.set(d.s.toLowerCase(), d.to);
    for (const d of parseDict(o.abbr != null ? o.abbr : DEFAULT_ORE_ABBR)) if (d.s) abbrOver.set(d.s.toLowerCase(), d.to);

    // 1. 找出所有礦石條目
    const scan = [], comm = [];
    for (const k of exo.keys) {
      let m = /^mineabletype_primary_([a-z]+)$/i.exec(k);
      if (m) { scan.push({ k, base: ALIAS[m[1].toLowerCase()] || m[1].toLowerCase() }); continue; }
      m = /^items_commodities_(raw_)?([a-z]+?)(_ore|_raw|_pure)?(,P)?$/i.exec(k);
      if (m) comm.push({ k, base: m[2].toLowerCase(), suf: (m[3] || (m[1] ? '_raw' : '')).slice(1).toLowerCase() });
    }
    const scanBases = new Set(scan.map(x => x.base));
    const oreBases = new Set(scanBases);
    for (const c of comm) if (c.suf) oreBases.add(ALIAS[c.base] || c.base);
    for (const c of comm) c.base = ALIAS[c.base] || c.base;
    const commOres = comm.filter(c => oreBases.has(c.base));

    // 2. 英文全名、中文名
    const en = new Map(), zh = new Map(), sug = new Set();
    const cap = b => b[0].toUpperCase() + b.slice(1);
    for (const c of commOres) if (!c.suf) { const v = exo.map.get(c.k); if (v && !/[()]/.test(v)) en.set(c.base, v.trim()); }
    for (const s of scan) {
      const v = (exo.map.get(s.k) || '').replace(/\s*\(.*$/, '').trim(); if (v && !en.has(s.base)) en.set(s.base, v);
      const z = zhT.get(s.k); if (z && CJK.test(z)) zh.set(s.base, z.trim());
    }
    for (const b of oreBases) {
      if (!en.has(b)) en.set(b, cap(b));
      const over = zhOver.get(en.get(b).toLowerCase()) || zhOver.get(b);
      if (over) { zh.set(b, over.replace(/\*$/, '')); if (/\*$/.test(over)) sug.add(b); }
      else if (!zh.has(b)) { const g = gloss.get(en.get(b)); if (g) zh.set(b, g); }
    }
    // 3. 縮寫：取能互相分辨的最短開頭（至少 3 個字母）
    const names = [...oreBases].map(b => en.get(b).replace(/[^A-Za-z]/g, ''));
    const minLen = new Map();
    for (const b of oreBases) {
      const w = en.get(b).replace(/[^A-Za-z]/g, '');
      let L = 3;
      while (L < w.length && names.some(x => x !== w && x.slice(0, L).toLowerCase() === w.slice(0, L).toLowerCase())) L++;
      minLen.set(b, Math.min(L, 6));
    }
    const abbrs = b => {
      const full = en.get(b), w = full.replace(/[^A-Za-z]/g, '');
      const o2 = abbrOver.get(full.toLowerCase()) || abbrOver.get(b);
      if (o2) return [o2];               // 你指定的寫法：一定照用
      const list = [full];
      for (let n = 6; n >= minLen.get(b); n--) if (n < w.length) list.push(w.slice(0, n));
      return [...new Set(list)];
    };
    const fit = s => s.split('\\n').every(l => textLen(l, half) <= limit);
    const out = new Map();
    const put = (k, s, b, extra) => out.set(k, { out: s, len: s.split('\\n').map(l => textLen(l, half)), note: (sug.has(b) ? '中文是建議譯名，請確認' : '') + (extra || '') });

    // 每種礦石的所有條目（掃描、原礦、精煉…）用同一個縮寫：取能讓「全部條目」都放得下的最長寫法
    const jobs = new Map(); // base -> [{k, one: a=>str, two: a=>str, plain}]
    const job = (b, j) => { if (!jobs.has(b)) jobs.set(b, []); jobs.get(b).push(j); };
    for (const s of scan) {
      const b = s.base, c = zh.get(b) || en.get(b), rs = ((exo.map.get(s.k) || '').match(/RS\s*([\d,]+)/) || [])[1];
      job(b, { k: s.k, one: a => `${c} ${a}${rs ? ' ' + rs : ''}`, two: a => rs ? `${c} ${a}\\nRS ${rs}` : `${c}\\n${a}`, plain: rs ? `${c}\\nRS ${rs}` : c });
    }
    for (const x of commOres) {
      const b = x.base, c0 = zh.get(b) || en.get(b), c = x.suf ? `${c0}(${ORE_SUFFIX[x.suf] || x.suf})` : c0;
      job(b, { k: x.k, one: a => `${c} ${a}`, two: a => `${c}\\n${a}`, plain: c });
    }
    for (const [b, js] of jobs) {
      const cands = abbrs(b);
      if (cands.length === 1 && (abbrOver.get(en.get(b).toLowerCase()) || abbrOver.get(b))) {
        for (const j of js) put(j.k, j.one(cands[0]), b, fit(j.one(cands[0])) ? '' : '超過字數（照你指定的縮寫）');
        continue;
      }
      let pick = cands.find(a => js.every(j => fit(j.one(a))));
      if (pick) { for (const j of js) put(j.k, j.one(pick), b, !zh.has(b) ? '找不到中文名' : ''); continue; }
      // 一行放不下：英文縮到最短仍超過 → 改兩行（中文優先）
      pick = cands[cands.length - 1];
      for (const j of js) {
        const t = fit(j.one(pick)) ? j.one(pick) : fit(j.two(pick)) ? j.two(pick) : j.plain;
        put(j.k, t, b, (!zh.has(b) ? '找不到中文名 ' : '') + (t === j.one(pick) ? '' : '已改成兩行'));
      }
    }
    return out;
  }

  function buildIni(entries, pick, eol) {
    const lines = new Array(entries.length);
    for (let i = 0; i < entries.length; i++) {
      const e = entries[i];
      lines[i] = e.k + '=' + String(pick(e)).replace(/\r?\n/g, '\\n');
    }
    return '\ufeff' + lines.join(eol || '\n') + (eol || '\n');
  }

  const api = { COMP_RE, parseIni, merge, buildIni, parseDict, applyDict, textLen, CJK, DEFAULT_TAIL_DICT, DEFAULT_TERM_DICT, DEFAULT_ORE_ZH, DEFAULT_ORE_ABBR, DEFAULT_CLASS_MAP, DEFAULT_FORCE_EXO, DEFAULT_LOC_ZH, DEFAULT_FILL };
  if (typeof module !== 'undefined' && module.exports) module.exports = api; else root.SCMerge = api;
})(this);
