"""產生 src/cosmo_names_zh.txt：雙語版名稱（裝備、物品、地點）用的中文，取自 Cosmo Chang 的台灣繁體中文化語言包。

來源：https://github.com/cosmo-chang-1701/sc-translation-pack （CC BY-NC-SA 4.0，作者 Cosmo Chang）
只收「名稱」類的短字串（英文 60 字以內、不含任務變數），取出其中的中文部分：
  - 「English\\n中文」→ 中文
  - 「中文（English）」→ 中文
用法：python3 tools/make_cosmo_names.py "chinese_(traditional)/global.ini" [版本說明]
"""
import re, sys
from pathlib import Path

root = Path(__file__).resolve().parent.parent
def parse(p):
    d = {}
    for l in open(p, encoding='utf-8-sig'):
        l = l.rstrip('\r\n')
        if '=' in l and not l.startswith(';'):
            k, v = l.split('=', 1); d.setdefault(k, v)
    return d

CJK = re.compile(r'[㐀-鿿]')
BAD_KEY = re.compile(r'desc|_title|_obj|hint|_Org|tooltip|_long$|_text', re.I)
# 名稱類的鍵：物品／零件／商品／載具／任務地點／星系地點
NAME_KEY = re.compile(r'^(item_?name\w*|items_\w*|vehicle_name\w*|mission_location\w*|(Stanton|Pyro|Nyx|Castra|Terra|Magnus|Odin|Ellis)[0-9A-Za-z_]*|RR_[A-Za-z0-9_]+|ui_pregame_port_\w+_name|[A-Z][a-z]+(System|_Star)?)(,P)?$', re.I)
cosmo = parse(sys.argv[1])
exo = parse(root / 'data/exocomp.ini')
ptu = root / 'data/ptu/starstrings-ptu.ini'
eng = dict(parse(ptu)) if ptu.exists() else {}
eng.update(exo)
norm = lambda s: re.sub(r'\s+', ' ', s.replace('"', '').replace('“', '').replace('”', '')).strip().lower()
out = []
for k, v in cosmo.items():
    en = eng.get(k)
    if en is None or BAD_KEY.search(k) or not NAME_KEY.match(k): continue
    en = en.strip()
    if not en or len(en) > 60 or re.search(r'[~%<:\\]', en) or CJK.search(en): continue
    v = v.strip()
    if not CJK.search(v) or len(v) > 140 or '~' in v: continue
    m = re.match(r'^([^㐀-鿿]*?)\\n(.+)$', v)
    if m: zh = m.group(2)
    else:
        # 中文（English）：去掉括號裡的英文（含重複出現的）
        zh = v
        for _ in range(4):  # 括號裡有英文單字（2 個字母以上）的就拿掉，可能巢狀或重複；「（軍用 B 級 尺寸 1）」保留
            zh = re.sub(r'\s*[（(][^（）()]*[A-Za-z]{2,}[^（）()]*[)）]', '', zh)
        zh = zh.strip()
    zh = zh.replace('\\n', ' ').strip()
    if not CJK.search(zh) or norm(zh) == norm(en): continue
    out.append(f'{k}={zh}')
ver = sys.argv[2] if len(sys.argv) > 2 else ''
head = ['# 雙語版名稱用的中文（繁體，直接使用）',
        '# 來源：Cosmo Chang《星際公民》台灣繁體中文化語言包 https://github.com/cosmo-chang-1701/sc-translation-pack' + (f'（{ver}）' if ver else ''),
        '# 授權：CC BY-NC-SA 4.0（姓名標示—非商業性—相同方式分享）；這份檔案與使用它產生的語言包文字依同一授權提供',
        '# 由 tools/make_cosmo_names.py 產生，請勿手動修改']
(root / 'src/cosmo_names_zh.txt').write_text('\n'.join(head + out) + '\n', encoding='utf-8')
print(len(out), 'names')
