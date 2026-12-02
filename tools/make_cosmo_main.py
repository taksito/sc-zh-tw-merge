"""產生 data/cosmo_zh.ini：整包以 Cosmo Chang 台灣繁中為主時用的中文（繁體，直接使用）。

來源：https://github.com/cosmo-chang-1701/sc-translation-pack （CC BY-NC-SA 4.0，作者 Cosmo Chang）
合併台把這份放進漢化資料、蓋過汉化组（簡體轉繁）的譯文；人工補譯（src/extra_zh.txt）仍然優先。
處理：
  - 去掉 cosmo 自己加的雙語格式，只留中文（雙語版的格式由合併台另外加）：
      「English\\n中文」→ 中文；「中文（English）」→ 中文（括號裡的英文跟原文一樣才拿掉）
  - 去掉 cosmo 已翻好的任務標題標籤（[200 聲望]）與說明尾端（聲望獎勵、藍圖清單…），合併台照 ExoAE 重新加
  - ~mission(...) 等變數必須跟英文一致、<EM>／[標記] 不能比英文少，否則不收（留給汉化组／人工補譯）
  - src/extra_zh.txt 有的鍵不收
用法：python3 tools/make_cosmo_main.py cosmo_global.ini [版本說明]
"""
import re, sys
from pathlib import Path
root = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(root / 'tools'))


def parse(p):
    d = {}
    p = Path(p)
    if not p.exists():
        return d
    for l in open(p, encoding='utf-8-sig'):
        l = l.rstrip('\r\n')
        if '=' in l and not l.startswith(';'):
            k, v = l.split('=', 1)
            d.setdefault(k, v)
    return d


CJK = re.compile(r'[㐀-鿿]')
VAR = re.compile(r'~\w+\([^)]*\)|%l?[sdif]')
EXO_MARK = re.compile(r'(?:\\n)+(?=<EM4>(?:Reputation Awarded|Ships to Expect|Cooldown:|Debug Name|Potential Blueprints|Multiple Blueprint Pools|Scenario Progress Points|Pool \d|Awarded from))')
ZH_TAIL = re.compile(r'(?:\\n)+<EM4>(?:聲望獎勵|獲得聲望|可能獲得的藍圖|潛在藍圖|可能的藍圖|藍圖|預計出現|預期艦船|情境進度|劇情進度|冷卻|除錯名稱)')


def core_en(v):
    m = EXO_MARK.search(v or '')
    if m:
        v = v[:m.start()]
    return re.sub(r'\s*<EM\d>\[[^\]]*\]</EM\d>\s*$', '', v or '')


def strip_zh(v):
    m = ZH_TAIL.search(v)
    if m:
        v = v[:m.start()]
    for _ in range(3):
        v = re.sub(r'\s*<EM\d>\[[^\]]*\]</EM\d>\s*$', '', v)
    return v.rstrip()


norm = lambda s: re.sub(r'[\s"“”\'’‘.,:\-]+', '', s or '').lower()


def strip_names(k, v, en):
    # 「English\n中文」（物品、載具名稱）→ 中文
    m = re.match(r'^([^㐀-鿿]*?)\\n(.+)$', v)
    if m and CJK.search(m.group(2)) and not CJK.search(m.group(1)) and len(m.group(1)) <= 80:
        return m.group(2).strip()
    # 「中文（English）」→ 中文：括號裡跟原文一樣（或是原文的一部分）才拿掉
    def drop(mm):
        inner = mm.group(1)
        if CJK.search(inner):
            return mm.group(0)
        n = norm(inner)
        return '' if n and (n == norm(en) or (len(n) >= 4 and n in norm(en))) else mm.group(0)
    # ~mission(Location) 這類變數的括號不算（括號前面緊接英文字母、數字）
    v = re.sub(r'\s*（([^（）]*)）', drop, v)
    return re.sub(r'(?<![A-Za-z0-9_])\(([^()]*)\)', drop, v).strip()


cosmo = parse(sys.argv[1])
eng = parse(root / 'data/exocomp.ini')
extra = {l.split('=', 1)[0].lstrip('+') for l in open(root / 'src/extra_zh.txt', encoding='utf-8')
         if '=' in l and not l.startswith('#')}
out, skipped, tagged = [], 0, 0
for k, v in cosmo.items():
    if k in extra or not CJK.search(v) or v.startswith('PH '):
        continue
    en = eng.get(k)
    if en is None:
        en = eng.get(k + ',P') or eng.get(k.replace(',P', ''))
    if en is None:
        continue                      # 遊戲（ExoAE）沒有這個鍵
    zh = strip_names(k, strip_zh(v), core_en(en).strip())
    if not CJK.search(zh):
        continue
    if sorted(set(VAR.findall(core_en(en)))) != sorted(set(VAR.findall(zh))):
        skipped += 1
        continue
    # cosmo 拿掉了英文裡的標記（<EM3>[!]</EM3> 違禁品、[CLOSED]、[NOT CURRENTLY ACCESSIBLE]、[BP]…）就不收，留給汉化组
    ce = core_en(en)
    if ce.count('<EM') > zh.count('<EM') or ce.count('[') > zh.count('[') + zh.count('【'):
        tagged += 1
        continue
    out.append(f'{k}={zh}')
ver = sys.argv[2] if len(sys.argv) > 2 else ''
head = ['; 整包以 Cosmo 為主時用的中文（繁體，直接使用；已去掉 cosmo 的雙語格式與任務標籤）',
        '; 來源：Cosmo Chang《星際公民》台灣繁體中文化語言包 https://github.com/cosmo-chang-1701/sc-translation-pack' + (f'（{ver}）' if ver else ''),
        '; 授權：CC BY-NC-SA 4.0；由 tools/make_cosmo_main.py 產生，請勿手動修改']
(root / 'data/cosmo_zh.ini').write_text('\n'.join(head + out) + '\n', encoding='utf-8')
print(len(out), 'entries;', skipped, 'skipped (變數不一致);', tagged, 'skipped (少了標記)')
