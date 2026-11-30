#!/usr/bin/env python3
"""把 src/app.html 與 src/engine.js 組成單一檔案的 index.html（GitHub Pages 直接用）。"""
import pathlib
root = pathlib.Path(__file__).parent
app = (root / 'src/app.html').read_text(encoding='utf-8')
eng = (root / 'src/engine.js').read_text(encoding='utf-8')
dec = (root / 'src/chinesedecode.txt').read_text(encoding='utf-8-sig')
ships = (root / 'src/ship_names_zh.txt').read_text(encoding='utf-8-sig')
mlocs = (root / 'src/mission_locations_zh.txt').read_text(encoding='utf-8-sig')
items = (root / 'src/item_names_full_zh.txt').read_text(encoding='utf-8-sig')
autozh = (root / 'src/auto_zh_tw.txt').read_text(encoding='utf-8-sig')
cosmo = (root / 'src/cosmo_names_zh.txt').read_text(encoding='utf-8-sig')
fullnames = (root / 'src/full_names_zh.txt').read_text(encoding='utf-8-sig')
missen = (root / 'src/live_missing_en.txt').read_text(encoding='utf-8-sig')
misszh = (root / 'src/live_missing_zh_s.txt').read_text(encoding='utf-8-sig')
ptuzh = (root / 'src/extra_zh.txt').read_text(encoding='utf-8-sig')
head = ('<!doctype html>\n<html lang="zh-Hant">\n<head>\n<meta charset="utf-8">\n'
        '<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">\n'
        '<style>:root{color-scheme:light dark}body{margin:0}[hidden]{display:none!important}img{max-width:100%}</style>\n'
        '</head>\n<body>\n')
(root / 'index.html').write_text(head + app.replace('/*ENGINE*/', eng).replace('/*DECODE*/', dec).replace('/*SHIPS*/', ships).replace('/*MLOCS*/', mlocs).replace('/*PTUZH*/', ptuzh).replace('/*ITEMSFULL*/', items).replace('/*FULLNAMES*/', fullnames).replace('/*COSMONAMES*/', cosmo).replace('/*AUTOZH*/', autozh).replace('/*MISSEN*/', missen).replace('/*MISSZH*/', misszh) + '\n</body>\n</html>\n', encoding='utf-8')
print('index.html built')
