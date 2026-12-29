<p align="center">
  <img src="docs/icon.png" width="128" alt="墨册">
</p>

<h1 align="center">墨册 · Moce</h1>

<p align="center">在自己的电脑上，把 TXT、EPUB、MOBI、AZW3 重新排成适合 KOReader 与 Kindle 的 EPUB / AZW3。</p>

<p align="center">
  <img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License GPLv3">
  <img src="https://img.shields.io/github/v/release/vvkis/moce" alt="Release">
  <img src="https://img.shields.io/badge/platform-Windows-blue" alt="平台 Windows">
</p>

<p align="center">
  <a href="#它能做什么">它能做什么</a> ·
  <a href="#安装">安装</a> ·
  <a href="#截图">截图</a> ·
  <a href="#给开发者">给开发者</a> ·
  <a href="#致谢">致谢</a> ·
  <a href="#许可证">许可证</a>
</p>

墨册是一个 Windows 桌面程序。书留在本机，不上传，也不调用 Calibre。当前本地版本 **v1.4.0**。

### 本地工作区

- 电子书可选智能识别、保留原书目录、完全重新分章。原目录模式保留常见行内格式和本地插图。文字重分会舍弃原书样式和图片。TXT 始终按文本分章。
- 点目录行的书本图标试读当前章节。选择手机或 Kindle 宽度，切换白纸、护眼或夜间底色，可对照清理前后的段落。实际阅读器可能覆盖书内样式。
- 最小行高默认 120%，行距与下限取较大值。两项设为 0 则由阅读器决定。段间距默认为跟随阅读器，微信读书若显示过宽，可选紧凑或中文网文。
- 额外清理默认关闭。保存整套设置可复用正则、清理和排版选项。工作区记录在程序旁的 `data/workspace.json`，移除书目会清除该条草稿。移动源文件后需重新添加。
- 异常提示用于人工核对。导出前回读并对照目录层级、标题和正文，忽略排版空白。

## 它能做什么

| | |
|---|---|
| 重新排版 | TXT、EPUB、MOBI、AZW3 抽出正文，纯 Go 重新生成 **EPUB**、**AZW3（Kindle 原生 KF8）**，或同时输出双格式。原文件不动，同名输出自动编号 |
| 目录识别 | 移植并扩展自 moon 的目录识别：部/卷/章/节多级嵌套、短分卷（「卷一」「上卷/下卷」等，自动校验后续章节防误判）、重复卷号、日期前缀、番外与完本感言；内置常用正则预设 |
| 目录微调 | 支持搜索目录、章节字数统计与异常章节标红筛选；悬停单条目录可改名、升降级或并入上一章，随时一键还原 |
| 排版细节 | 可选空分卷页样式（常规标题页 / 中式分卷扉页 / 不单独成页直跳首章）、书内目录页（默认开启）、目录中是否显示「封面」项（默认不显示）；正文默认最小行高 120%、首行缩进 2em，段距与页边距由阅读器调节。行距和最小行高取较大值，均设为 0 时跟随阅读器。段距可选紧凑、Calibre TXT 或自定义 |
| 刮搜 | 起点中文网（默认首选）、豆瓣、微信读书、七猫、晋江、番茄、长佩、潇湘。只在你点「刮搜」时联网 |
| 进度 | 后台队列，排队、耗时、取消和重试。排版完成的提示留在窗口里，直到你关掉 |
| 账号 | 登录信息写在程序旁边的 `data\accounts`，默认明文，便于整夹搬走。可选仅本机 Windows 用户可解密 |
| 便携 | 数据、缓存、界面运行库都在 exe 旁边。不写 C 盘，不写注册表，没有安装包 |

## 安装

需要系统里已有的 [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/)。Windows 11 一般已经带了。程序不附带 WebView2 安装包。

1. 从 [Releases](https://github.com/vvkis/moce/releases/latest) 下载 `墨册-portable.zip`。
2. 解压整个「墨册」文件夹。不要只拿出里面的 exe。
3. 双击 `墨册.exe`。

没有代码签名。Windows 如果提示未知发布者，选择仍要运行。

文件夹里有这些：

| 路径 | 做什么 |
|---|---|
| `墨册.exe` | 程序 |
| `data\settings.json` | 第一次打开时生成，记住输出目录、格式选项和账号存储方式 |
| `data\accounts\` | 刮搜登录 |
| `data\jobs.json` | 进度历史 |
| `cache\webview2` | 界面运行数据 |
| `cache\刮搜` | 刮搜封面和短时网页缓存。没选中的封面会清掉，目录超过 64MB 从最旧的开始删 |
| `fonts` | 可选。放进 `.ttf` / `.otf` / `.ttc` 后，生成封面时优先用这里的字体 |

把整个文件夹挪到别的盘，这些数据会跟着走。

## 截图

<p>
  <img src="docs/screenshots/main.png" width="720" alt="主界面">
</p>
<p>
  <img src="docs/screenshots/scrape.png" width="720" alt="刮搜">
</p>
<p>
  <img src="docs/screenshots/progress.png" width="720" alt="进度">
</p>
<p>
  <img src="docs/screenshots/accounts.png" width="720" alt="账号">
</p>
<p>
  <img src="docs/screenshots/done.png" width="720" alt="排版完成">
</p>
<p>
  <img src="docs/screenshots/toc-expanded.png" width="720" alt="目录全部展开">
</p>
<p>
  <img src="docs/screenshots/toc-partial.png" width="720" alt="目录部分收起">
</p>
<p>
  <img src="docs/screenshots/toc-collapsed.png" width="720" alt="目录全部收起">
</p>

《河灯》里「第一部」下面是「第一卷」，卷下面才是章。有下级的目录项前面有箭头，点一下展开或收起，子项逐层缩进。顶部支持全部展开/收起、关键词搜索、异常章节筛选，以及悬停行内微调目录。没有下级的书仍是平铺列表。界面里的《河灯》是程序自带的示例，不是已出版的书。刮搜截图用的是虚构结果，没有真实封面。

## 给开发者

Go + Wails v2，界面是 TypeScript。测试不依赖 Wails：

```bash
go test ./...
go vet ./...
```

交叉编译 Windows 程序：

```bash
bash scripts/build-windows.sh
```

Windows 上：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\release.ps1
```

产物是 `dist/墨册.exe` 和 `dist/墨册-portable.zip`。WebView2 用系统里已经安装的运行库。

只看界面：

```bash
cd frontend && pnpm install && pnpm run build && cd ..
go run ./cmd/devserver -addr 127.0.0.1:47321
```

浏览器打开 <http://127.0.0.1:47321>。这个预览只监听本机，发布包里没有它。

示例文本在 `samples/示例小说.txt`。

## 致谢

章节识别、刮搜书源、排版 CSS 和 Cookie 登录校验来自 [moon（月读）](https://github.com/AnkioTomas/moon)。谢谢作者 [AnkioTomas](https://github.com/AnkioTomas) 把这些逻辑以 GNU GPLv3 公开。墨册是独立的 Windows 程序，不是 KOReader 插件。

也感谢 [KOReader](https://koreader.rocks/) 和它使用的 crengine、[Wails](https://wails.io/)、[epubcheck](https://github.com/w3c/epubcheck)。界面标题用了 Noto Serif SC 的子集，字体许可见 `frontend/src/assets/FONT-NOTICE.txt`。

## 许可证

[GNU GPLv3](LICENSE)。使用、修改和再分发都要保留这份许可，并提供对应的源代码。
