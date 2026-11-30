"""產生 src/auto_zh_tw.txt：新版本（例如 5.0）新增或英文有改、我們的漢化包沒有中文的條目，自動用台灣繁中補上。

中文來源：Cosmo Chang《星際公民》台灣繁體中文化語言包（CC BY-NC-SA 4.0）
  https://github.com/cosmo-chang-1701/sc-translation-pack
規則：
  - 只補「漢化包沒有」或「英文已改版（對照正式版／上一版英文）」的鍵；漢化包原有且英文沒改的一律不動
  - src/extra_zh.txt（人工補譯）有的鍵不收，人工翻譯優先
  - ~mission(...) 變數必須跟英文一致，不一致就不收
  - 去掉 cosmo 已翻好的任務標題標籤（[200 聲望]）與說明尾端（聲望獎勵、藍圖清單…），由本工具照自己的格式重新加上
  - 名稱類鍵（物品、載具、任務地點）在工具裡另外處理成「英文⏎中文」，這裡照樣收（給全繁中版與沒有名稱表時用）
用法：python3 tools/make_auto_fill.py cosmo_global.ini [版本說明]
"""
import re, sys
from pathlib import Path
root = Path(__file__).resolve().parent.parent
def parse(p):
    d = {}
    p = Path(p)
    if not p.exists(): return d
    for l in open(p, encoding='utf-8-sig'):
        l = l.rstrip('\r\n')
        if '=' in l and not l.startswith(';'):
            k, v = l.split('=', 1); d.setdefault(k, v)
    return d

CJK = re.compile(r'[㐀-鿿]')
NAME_KEY = re.compile(r'^(item_?name|items_|vehicle_name|mission_location)', re.I)
VAR = re.compile(r'~\w+\([^)]*\)')
# 與 src/engine.js 的 EXO_MARK 相同：英文說明尾端的附加資訊
EXO_MARK = re.compile(r'(?:\\n)+(?=<EM4>(?:Reputation Awarded|Ships to Expect|Cooldown:|Debug Name|Potential Blueprints|Multiple Blueprint Pools|Scenario Progress Points|Pool \d|Awarded from))')
def core(v):
    v = v or ''
    m = EXO_MARK.search(v)
    if m: v = v[:m.start()]
    v = re.sub(r'\s*<EM\d>\[[^\]]*\]</EM\d>\s*$', '', v)
    v = re.sub(r'(?:\\n|\s)+$', '', v)
    v = re.sub(r'</?EM\d*>', '', v)
    return re.sub(r'\s+', ' ', v).strip()
# cosmo 中文尾端（聲望、藍圖、艦船清單、除錯名稱…）與標題標籤
ZH_TAIL = re.compile(r'(?:\\n)+<EM4>(?:聲望獎勵|獲得聲望|可能獲得的藍圖|潛在藍圖|可能的藍圖|藍圖|預計出現|預期艦船|情境進度|劇情進度|冷卻|除錯名稱)')
def strip_zh(v):
    m = ZH_TAIL.search(v)
    if m: v = v[:m.start()]
    for _ in range(3): v = re.sub(r'\s*<EM\d>\[[^\]]*\]</EM\d>\s*$', '', v)
    return v.rstrip()

cosmo = parse(sys.argv[1])
zh = parse(root / 'data/chinese.ini')
extra = {l.split('=', 1)[0].lstrip('+') for l in open(root / 'src/extra_zh.txt', encoding='utf-8') if '=' in l and not l.startswith('#')}
# 「英文改版」只對那個頻道有效：鍵名前加 live: 或 ptu:（新增的鍵兩邊共用，不加前綴）
pairs = [('live:', parse(root / 'data/exocomp.ini'), parse(root / 'data/exocomp.base.ini')),
         ('ptu:', parse(root / 'data/ptu/starstrings-ptu.ini'), parse(root / 'data/ptu/starstrings-live.ini'))]
out, seen, skipped = [], set(), 0
for ch, eng, base in pairs:
    for k, en in eng.items():
        if k in extra: continue
        # 名稱類（物品、載具、地點）英文改了不算：雙語名稱另外處理
        changed = k in zh and k in base and core(base[k]) != core(en) and not NAME_KEY.match(k)
        if k in zh and not changed: continue
        if en.startswith('PH ') or en.startswith('PH-') or '<-=MISSING=->' in en: continue
        v = cosmo.get(k, '')
        if not CJK.search(v) or v.startswith('PH '): continue
        v = strip_zh(v)
        if sorted(set(VAR.findall(core(en)))) != sorted(set(VAR.findall(v))): skipped += 1; continue
        key = (ch + k) if changed else k
        if key in seen: continue
        seen.add(key); out.append(f'{key}={v}')
ver = sys.argv[2] if len(sys.argv) > 2 else ''
head = ['# 新版本新增／英文改版、漢化包沒有中文的條目：自動用台灣繁中補上（繁體，直接使用）',
        '# 來源：Cosmo Chang《星際公民》台灣繁體中文化語言包 https://github.com/cosmo-chang-1701/sc-translation-pack' + (f'（{ver}）' if ver else ''),
        '# 授權：CC BY-NC-SA 4.0；人工補譯（src/extra_zh.txt）優先；由 tools/make_auto_fill.py 產生，請勿手動修改']
(root / 'src/auto_zh_tw.txt').write_text('\n'.join(head + out) + '\n', encoding='utf-8')
print(len(out), 'entries;', skipped, 'skipped (變數不一致)')
