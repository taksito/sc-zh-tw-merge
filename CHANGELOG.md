# 更新紀錄

## 2026-12-20
- **版本號顯示 4.10.3 的問題**：5.0 把版本鍵改名為 `Frontend_PU_Version,P`，但 `extra_zh.txt` 還留著舊的 `Frontend_PU_Version=Alpha 4.10.3…`，加上安裝器（`core.go`）、`build_packs.js`（version.json 的 `game`）、合併台只認舊鍵名，所以繁星計畫和 version.json 都顯示 4.10.3。刪掉舊條目、三處改成兩種鍵名都認；合併時新版改成「…,P」（或反過來）的舊鍵不再保留為「只有漢化包有」（少了約 70 條用不到的舊鍵）。
- **Alpha 5.0 人工補譯**：`src/extra_zh.txt` 新增 89 條（5.0 LIVE 新增、Cosmo 還沒有的：NYX 任務板獎勵清單、Hockrow_RecoverItem_Teachs 任務、MPUV 1C/1P/1T 模組與飛行刀片、M60 塗裝、MT8-GL／MTX-AA 砲塔、新服裝護甲、`ui_MFD_Weapon_Group`、`ui_interactor_*_brushes`、RAPTOR／PELICAN／M60／MPUV 載具名稱與介紹、`vehicle_class_cleaning`）。
- **人工補譯的載具名稱走雙語**：`EXTRA_ZH` 裡有中文的 `vehicle_name*` 改放進 `shipsT`（輸出「英文⏎中文」），不再直接蓋掉英文；船名階段遇到中文已含英文的現成寫法（如 `Marauder 劫掠者`）直接採用。
- **相同英文自動套用**（`engine.js` `merge()`，`opts.sameEn`，預設開）：沒有中文的條目，若另一個鍵的英文完全相同且有中文（英文沒改過），就借用最常見的那句；載具名稱、任務地點、佔位文字、只有變數的不套。審核表來源標「相同英文自動套用」。5.0 LIVE 多補約 100 條。

## 2026-12-07
- **繁星計畫圖示**：`installer/icon/star.ico`（16～256）以 go:embed 包進程式，`icon_windows.go` 用 CreateIconFromResourceEx 建立 HICON，新介面以 WM_SETICON、傳統介面以視窗類別設定；新介面側欄標誌換成同一張圖。exe 檔本身在檔案總管的圖示仍是預設（需要資源檔）。

## 2026-12-05
- **繁星計畫：遊戲截圖**（`installer/shot_windows.go`）：同一個低階鍵盤鉤子多處理截圖鍵（預設 F7，可錄製自訂，不能和快速輸入同鍵），Star Citizen 在前景時用 GDI BitBlt（CAPTUREBLT）擷取遊戲視窗客戶區，存 PNG（BestSpeed）或 JPG（95），預設 `%USERPROFILE%\Pictures\Star Citizen 截圖`；全黑時提示改無邊框；介面顯示最近 12 張縮圖。快速輸入和截圖任一開啟就掛鉤子（`refreshHook`）。

## 2026-12-04
- **地點統一寫法**（`placeFix`，兩版輸出最後一步）：`RR_(ARC|CRU|HUR|MIC)_Ln(_clinic)` 雙語版去掉英文；英文為「… at Hurston's L1 Lagrange point」的任務地點改用對應休息站名稱；「People's Service Station X (in the Keeger Belt)」雙語版→「(位於基格帶的)人民服務站 PSS [X]」，全繁中版→「人民服務站 希臘字母中文」。
- **地點換行規則**：`locFmt` 的 `wrapbracket` 改成先用「中文 [English]」一行，整行超過 30 個字（`LOC_WRAP_AT`，以字元計，中英文都算）才換成「中文⏎[English]」。修正商店「選擇目的地」下拉選單疊字。

## 2026-12-03
- **小隊頻道名稱亂碼**：`chat_command_party` 是小隊頻道的名稱，顯示在通訊頻道清單、語音通訊面板（字型沒有中文），加入 `DEFAULT_FORCE_EXO` 與 `KEEP_EN_PURE`，維持英文 `party`。
- **繁星計畫：啟動遊戲**（`installer/launcher_windows.go`）：從遊戲資料夾旁、Program Files、各磁碟常見位置找 `RSI Launcher.exe`，用 ShellExecute 開啟（已執行時再開一次會把原視窗叫出來）；側欄每 5 秒更新 Launcher／遊戲狀態。
- **繁星計畫：遊戲內快速輸入**（`installer/quick_windows.go`）：低階鍵盤鉤子只在前景是 `StarCitizen.exe` 時攔下快速鍵（預設 `\`，可在介面錄製自訂，打字會用到的鍵不能單獨設定；按下與放開都吃掉），叫出自己執行緒上的原生輸入框（W 版訊息迴圈，中文輸入法正常）；Enter 後轉碼（不加翻譯）→ 剪貼簿 → 回遊戲 → SendInput 送 Enter、Ctrl+V、Enter。每 2 秒偵測遊戲是否執行與顯示模式（有 WS_CAPTION＝視窗、沒有＝無邊框；前景時 `SHQueryUserNotificationState`＝3 視為獨佔全螢幕，此時快速鍵照常交給遊戲、不叫出輸入框）。測試用參數 `--quick-target=`、`--quick-on`（CI 用記事本驗證）。
- **繁星計畫 v3.0**（安裝器改名）：新介面用 WebView2（`installer/star_windows.go`＋`installer/ui/index.html`，Go 套件 `github.com/jchv/go-webview2`，不需 cgo）。語言包頁：一鍵自動更新、手動安裝（可拖放 zip）、切回英文、開備份／遊戲資料夾；中文輸入頁：與 sc-tw 的「中文字元轉換器」相同的轉碼（`installer/ui/decode.txt` = `src/chinesedecode.txt`）＋英文翻譯＋複製、視窗置頂、最近紀錄。沒有 WebView2、上次新介面沒能啟動、或加 `--classic` 時改用傳統介面（`classicMain`）。設定與紀錄放在 `%LOCALAPPDATA%\StarProject`。

## 2026-12-02
- **除錯名稱開關**：下載區新增「任務說明保留『除錯名稱』」勾選（`keepDbg`，預設保留）；取消時輸出前用 `dbg()` 拿掉 StarStrings 加的 `除錯名稱：…`／`Debug Name(s):` 那一行，雙語版、全繁中版都適用。
- **自動更新版**：新增 `tools/build_packs.js`（用合併台網頁本身、預設設定產生 LIVE／PTU × 雙語／全繁中）與 `.github/workflows/build-packs.yml`（來源更新後、每天一次），上傳到 Releases `auto-latest`（4 個 zip＋`version.json`，含 global.ini 去掉 BOM 的 SHA-256）。網頁新增「自動更新版」下載區。安裝器 v2.1：新增「自動更新」按鈕與啟動時檢查（`installer/autoupdate.go`）。
- **來源標示**：只保留網頁頁尾一處。
- **通訊頻道亂碼**：`comms_suffix_*` 加進一律用英文（頻道清單字型沒有中文，「小隊」變成 `å°é`）；`hud_ActiveGroup`、`engineering_ui_rackType_Group` 改回「武器組／組」（原本譯成「小隊」）。
- **任務地點換行**：HUD 任務目標一行太長，任務地點改成「中文⏎[English]」（`mlocLayout` 預設 `wrapbracket`）；一般地點也改成「中文⏎[English]」（`locLayout` 預設 `wrapbracket`，商店遞送位置下拉選單會疊字）。
- **譯文改用台灣用語**：參考網路上各版本的繁中漢化，新增 `tools/make_cosmo_main.py` 產生 `data/cosmo_zh.ini`（去掉雙語格式與任務標籤；變數或標記對不上的不收），合併台在合併前蓋過汉化组譯文（PTU 只用英文沒改的條目；人工補譯仍優先）。船名、任務地點、地點名稱也一樣。每日排程一併更新。
- **格式調整**：裝備／物品預設「英文⏎中文」（`itemLayout` 預設 `wrap`）；地點、任務地點改成「中文 [English]」（`locLayout` 預設 `bracket`）。RSI 統一譯為「羅伯特太空工業」（`nameFix`）。
- **人工翻譯**：還沒有台灣繁中譯文的 87 條 4.10 內容（荒原護甲、ORC-mkX 異種威脅 v2、MWCH01 任務、P2M 遞送、泰拉公報…），照同樣的用語翻譯，放在 `src/extra_zh.txt`。
- **台灣用語檢查**：`TW_FIX` 擴充，簡轉繁後修正大陸用語（導彈→飛彈、炮→砲、航天→航太、集裝箱→貨櫃、黑匣子→黑盒子、手雷→手榴彈、宇航服→太空衣、航母→航艦、等離子→電漿、攝像頭→攝影機、反饋→回饋、發動機→引擎、數碼→數位、立馬→立刻）、兒化音（這兒→這裡…），以及斷詞錯誤「召整合員」→「召集成員」；OpenCC 程式術語「型別」→「類型」、「授權程式碼」→「授權碼」。
- **對接口**：OpenCC 台灣用詞把「对接口」轉成「對介面」，轉換後改回「對接口」（`twFix`，也修「連介面」→「連接口」）。雙語版對接口標籤（dockingport_*、ui_interactor_dockingport_*、ui_category_docking_ports）改成「Docking Port 對接口 01」（英文不帶編號）；後部對接口維持中文。

## 2026-12-01
- **雙語版：地點改成同一行**：商店「選擇遞送位置」下拉選單只有一行高，兩行的地點會疊在一起。地點、任務地點改成「英文 中文」同一行（`opts.locLayout` 預設 `line`）。
- **雙語版：商店看得到中文**：商店終端只顯示物品名稱第一行，裝備／物品改成英文、中文同一行（`opts.itemLayout` 預設 `line`，設 `wrap` 才分兩行）。地點、任務地點、船名維持兩行。

## 2026-11-30
- **5.0 PTU 翻成台灣繁中**：新增 `src/auto_zh_tw.txt`（`tools/make_auto_fill.py` 產生）：PTU／正式版新增或英文改版、漢化包沒有中文的條目，自動參考網路上各版本的台灣繁中補上；人工補譯（`src/extra_zh.txt`）優先，`~mission()` 變數不一致的不採用，已翻的標題標籤與說明尾端會先拿掉、再照本工具格式加回。「英文改版」只套用在對應頻道（`live:`／`ptu:` 前綴）。仍是 PH 的 144 條 5.0 新裝備名稱與說明人工補譯。只有代號或官方佔位文字（PH - …）的新條目直接用英文、不列入「需要你看」。PTU 頁「需要你看」從 3,600+ 條降到 0。每日自動更新會一起重新產生。
- **地點沿用原本譯名**：地點中文依序用漢化包 → 汉化组；拉格朗日點縮寫照舊保留英文（CRU-L1）。
- **雙語版：裝備、物品、地點都有英文和中文**：參考網路上各版本的繁中漢化（`src/cosmo_names_zh.txt`，由 `tools/make_cosmo_names.py` 產生）。裝備／武器／零件／物品（`item_Name*`、`items_*`）、星圖地點、任務地點一律「英文一行、中文一行」。中文：物品以台灣繁中為主、缺的用汉化组全汉化；地點以漢化包原譯為主、缺的用台灣繁中／汉化组。零件保留等級尺寸：`MIL-1B "Delphi RS-10"⏎軍規1B-德爾菲 RS-10`。任務地點不再依字數只顯示中文。自訂介面新增「裝備／物品（英⏎中）」分類並標示中文來源。礦石維持原本的「中文 縮寫」格式。
- **授權**：語言包依 CC BY-NC-SA 4.0 提供（非商業性、相同方式分享），來源標示寫在頁尾、安裝說明、README、CREDITS。
- 修正 4.10.3 的「Ace Pilot (5% chance):」等機率標籤沒翻到（→「王牌飛行員（5% 機率）：」），問題項目從 67 條回到 6 條。

## 2026-11-28
- **頭盔 HUD 輻射數值被擠掉**：左下角「服裝內部：」太長，後面的 % 顯示不出來，改成「服內」（雙語、全繁中都改）。
- **雙語版：Stanton 四個空間站加上中文**：`Seraphim Station 熾天使空間站`、`Everus Harbor 埃弗勒斯空間站`、`Baijini Point 拜基尼空間站`、`Port Tressler 特雷斯勒空間站`（中文用漢化組譯名），跟 `Crusader 十字軍` 一樣英文在前。
- **雙語版：4.10.3 新物品名稱改回英文**：補漏清單裡 31 個 4.10.3 新物品（Arlington "Everglade" Rifle、Galaxy 模組、Marauder／Liberator／Galaxy 塗裝、Idris Radar…）在雙語版顯示成中文，跟其他物品保留英文的慣例不一致，現在改回英文。全繁中版不變。

## 2026-11-23
- **補上 Verdict 輕機槍塗裝版與彈匣名稱**：遊戲會顯示 `@item_Nameksar_lmg_energy_01_tint02` 這類鍵名，因為官方英文檔（StarStrings）、ExoAE、漢化組都沒有這些字串。現在補上 tint01～tint05（含簡稱）和彈匣 `_mag`：雙語版顯示 `Verdict LMG`／`Verdict LMG Battery`，全繁中版顯示「裁決 輕機槍」／「裁決 輕機槍電池」。官方沒有塗裝名稱，先用基本款名稱。其他 KSAR 武器的鍵都完整。

## 2026-11-22
- **拉格朗日點縮寫保留英文**：漢化組寫的「十-L1」「十 CRU L1」「派1 L1-A」改回 `CRU-L1`、`CRU L1`、`PYR1 L1-A`（赫→HUR、弧→ARC、微→MIC），後面的站名維持中文，例：`CRU-L1 雄心偉夢站`、`PYR1 L1-A 入口`。雙語版與全繁中版都套用（雙語版 30 條說明文字、全繁中版 338 條）。
- **全繁中版：星圖地名全部中文化**：合併台用的漢化組「半漢化」包會故意把地面名稱留英文，所以 F2 星圖上像 Seraphim Station、Cellin、Daymar、CRU L1 這些都還是英文。現在從漢化組「全漢化」4.10.3(PU)_CN_V0.1（2026-11-15）補上 1,922 條：熾天使空間站、熾天使診所、賽琳、戴瑪爾、奧里森、十 CRU L1、殁氧星、端點星、各前哨站與地下設施、拉格朗日休息站，以及勢力名稱、人名、任務物品等。只在全繁中版的輸出仍是英文時才套用，原本是中文的條目和雙語版都不受影響。
  - 新增 `src/full_names_zh.txt`（由 `tools/make_full_names.py` 產生），變數記號不一致的條目自動跳過。
  - 修正：檔案裡帶 `,P` 後綴的鍵（約 1.3 萬條）之前查不到全繁中版的對照表。
  - 仍是英文的只剩漢化組本身也沒翻的代號（NT-999-XV、小行星帶編號 2904-UEE649 等）。

## 2026-11-21
- **補上 Idris 雷達名稱**：遊戲裡會顯示 `@item_Name_Radr_GNRP_S03_idris`，因為官方英文檔本身就漏了這條（鍵名還把 GRNP 拼成 GNRP），ExoAE、StarStrings、汉化组也都沒有。現在補成「伊德里斯 雷達」（英文 Idris Radar，比照 Mauler Radar）。
- `live_missing_*.txt` 新增「手動補充」區，`tools/make_live_missing.py` 重新產生時會保留。

## 2026-11-19
- **全繁中版跟上雙語版**：逐條比對兩版（98,396 條，鍵完全一致），補上全繁中版落後的地方：
  - 漢化包本身留英文的 19 個地名（Hurston、ArcCorp、Area18、Grim HEX、Levski、星門、出生地點選單等），雙語版有「英文 中文」、全繁中版卻只有英文，改用地點對照表的中文（赫斯頓、18區、六角灣…）。
  - 藍圖清單的燃料噴嘴（Marlin 槍魚、Lindstrom 林斯特龍、Bendix 奔德士、Torrez 托雷斯、Ezra 以斯拉）鍵名是 `Nozzle_…_Name`，之前沒查到，改為一起查。
  - 預計出現的艦船清單裡的系列名稱（Anvil Hornet（任意型號）→ 鐵砧 大黃蜂、RSI Aurora Mk I → 極光、C.O. Mustang、Constellation Mk IV、C8 Pisces）改用各型號共同的中文。
  - 通用艦種補上 Heavy Fighter、Medium Fighter、Heavy Interceptor、Distortion Ship、Vanduul Combat Ship（雙語版也一起翻）。
  - 仍是英文的只剩 Anvil Paladin（漢化組沒有中文名）。
- **飛船改成英文在前**：船名改為「英文 ⏎ 中文」（例：`Drake Cutlass Black` ⏎ `德雷克 黑彎刀`），遊戲裡的飛船清單照廠商英文名排序（Aegis → Anvil → Argo → … → Vanduul）。完整船名缺廠商的自動補上（`Cutlass Black PYAM Exec` → `Drake Cutlass Black PYAM Exec`、`Aurora Mk II TS Module` → `RSI Aurora Mk II TS Module`、`ARGO MOLE Alliance` → `Argo MOLE Alliance`）；簡稱（`_short`）不加廠商。設定新增「飛船順序」，可改回中文在前。全繁中版不受影響。

## 2026-11-18
- **補漏條目加上中文**：146 條補漏中仍只有英文的 6 條（`event_ShipName_ATLS_GEO`、`event_ShipName_Hyun`、`event_ShipName_UTV`、`event_ShipTitle_S65`、`vehicle_NameDRAK_Marauder_short,P`、`vehicle_NameGAMA_Hyun_Short`）在 `src/extra_zh.txt` 加上中文。
- **補上 ExoAE 漏掉的 146 條**：ExoAE 4.10.3（pre release）缺少新飛船 Drake Marauder（`vehicle_NameDRAK_Marauder` 等）與 IAE 2956 活動條目，遊戲會顯示鍵名。正式版改用 MrKraken StarStrings 正式版的英文補上（`src/live_missing_en.txt`），中文取自星際公民汉化组 4.10.3 LIVE 汉化临时版 V0.1（`src/live_missing_zh_s.txt`），由 `tools/make_live_missing.py` 產生。ExoAE 補上後會自動改用 ExoAE。船名加入 `src/ship_names_zh.txt`。

## 2026-11-16
- **全繁中版加回聲望與獎勵**：任務標題的聲望／藍圖標籤與說明尾端的獲得聲望、可能獲得的藍圖、預計出現的艦船都保留；藍圖清單的物品／零件名稱與艦船清單的船名換成中文（對照汉化组全汉化名稱），括號內的零件類型（Shield、Cooler、Quantum Drive…）與彈匣容量（N cap）也翻成中文。

## 2026-11-14
- **修正 `@item_Nameksar_lmg_energy_01`**：4.10.3 新武器 Verdict LMG（裁決輕機槍）基本款的名稱、簡稱、說明在 ExoAE、StarStrings、漢化包都缺，遊戲會顯示鍵名。`src/extra_zh.txt` 新增「+鍵名」寫法，可強制補上所有語言包都缺的鍵；全繁中版名稱為「裁決 輕機槍」。

## 2026-11-13
- **全繁中版：物品也翻中文**：物品、武器、裝備、零件與塗裝名稱改用星際公民汉化组「简中全汉化」的中文名稱（`src/item_names_full_zh.txt`，約 1 萬 600 條，由 `tools/make_item_names.py` 產生）。4.10.2 全汉化為主，4.10.3 英文有改的鍵用 5.0 PTU 全汉化。零件保留「軍規1B-」等級標示。只影響全繁中版。
- **全繁中版**：網頁三個步驟下方新增「全繁中版」下載（`global_zh-TW_pure.zip`／直接下載 global.ini）。只用中文，不加英文船名、英文地名、礦石縮寫、任務標題標籤與 ExoAE 附加資訊；新條目用補充翻譯。HUD 萬向節字串為避免亂碼維持英文。
- **4.10.3 正式版**：ExoAE、MrKraken StarStrings 更新到 4.10.3。正式版新增 281 條、英文有更新 41 條全部補上繁中，「需要你看」回到 0。補充翻譯檔改名為 `src/extra_zh.txt`，正式版與 PTU 共用（只套用在來源裡有的鍵）。物品名稱照慣例保留英文。
- **預計出現的艦船**：任務說明的艦船清單標籤（Targets、Hostiles、Reinforcements、Support Ships、Scouts、Defenders、Bombers 等）與通用艦種（例如 Hard Criminal Large Combat Ship → 不法分子大型戰鬥艦（困難））自動翻譯；StarStrings 的 Cooldown、Debug Name 視為附加資訊並翻譯。
- 「英文有更新」改為忽略 `<EM>` 強調標記與空白差異。

## 2026-11-01
- **聲望等級加上 LV**：`RepScope_*_Rank*`、`RepStanding_*_Rank*`、`RacingRep_Ship_Rank*` 的等級名稱前加上 LV.1～LV.N（例：LV.1 初級承包商），第 0 級（申請者／中立）不加。「自訂介面」新增「聲望等級」分類，設定裡可取消勾選。
- **PTU 頁面調整**：PTU 版的說明、分類與卡片不再寫 ExoAE，改標示英文來源為 MrKraken StarStrings。「自訂介面」新增「PTU 新增（已翻譯）」「PTU 更新（已翻譯）」兩個分類，可逐條查看英文原文與翻譯；更新的條目會同時顯示正式版英文。
- **PTU 條目翻譯**：PTU 新增 95 條、英文有更新 24 條全部翻成繁中（`src/ptu_zh.txt`，只用於 PTU 版）。包含尼克斯星系互安防務任務、登船救援、斯卡諾夫步槍、奧馬洛夫瞄準鏡、劫掠者迷彩裝備等；ShipSelector 的「飛船」改為「載具」。物品名稱照正式版慣例保留英文。PTU 移除的 12 條仍保留在輸出裡。
- 任務說明的「Ships to Expect」波次清單視為附加資訊，自動翻成「預計出現的艦船／第 N 波」，通用艦種（例如 Medium Criminal Fighter）也會翻譯。
- **新增 PTU 搶先體驗版**：頁面上方可切換「LIVE 正式版／PTU 搶先體驗版」。PTU 的英文來自 MrKraken StarStrings `sc-ptu`（4.10.3 PTU），對照正式版找出新增 95 條、英文有更新 24 條，先顯示英文待翻譯。
- 「英文有更新」只看原文本體，藍圖清單或聲望標籤的變動不再列入。

## 2026-10-31
- **萬向節顯示修正**：HUD 武器瞄準區 `hud_aimable_*` 在遊戲裡會變成亂碼，全部改用英文：萬向節狀態 FXD、MAN（Fixed、Unlocked），瞄準方式 AUTO、PIP、PRE（Auto、Default、Precision）。
- 萬向節模式縮寫 `hud_gimbal_mode_short_*` 也維持英文（AUTO、FXD、MAN、FXD-PRE、MAN-PRE）。
- 「固定用 ExoAE 原文」清單支援結尾 `*`，代表該開頭的所有條目。
- 修正：之前開過網頁的人，瀏覽器存的舊詞彙表會擋住新版預設（例如這次的萬向節、AAT-34 砲台）。現在會自動補上新的預設條目，你自己的修改保留。

## 2026-10-29
- 任務地點（`mission_location*`）加上中文：英文 3 個詞以上只用中文，1～2 個詞顯示「英文 中文」，PYAM 等縮寫保留。
- 飛船名稱改為中文一行、英文下一行。

## 2026-10-28
- 飛船名稱加上中文（中文在前）。
- AAT-34、AAT-21 Turret 改為砲台；補上漏翻的任務標記（量子信標等）。
- 地點名稱改為「英文 中文」。
- 新增手動安裝說明與「直接下載 global.ini」。
- 安裝器改為視窗版（v2.0.0），可更新或移除中文化。
- 輸出的 global.ini 附加中文輸入解碼表。
- 首頁改為三步驟懶人包。
