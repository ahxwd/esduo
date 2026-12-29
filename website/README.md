# EsDuo 官方网站

EsDuo 的静态官网：纯 HTML / CSS / JavaScript，零构建步骤、零外部依赖（无 CDN、无 Web 字体、无统计脚本），可直接部署到 **Cloudflare Pages**。

## 语言与 SEO

- **英文为默认语言**：`/`（`public/index.html`，`<html lang="en">`）。
- **中文版**：`/zh/`（`public/zh/index.html`，`<html lang="zh-CN">`）。
- 两页右上角提供语言切换，并通过 `hreflang`（`en` / `zh-CN` / `x-default`）互链；截图分别引用 `assets/img/screenshots/en/` 与 `assets/img/screenshots/zh-CN/`。
- 每页均包含独立的 `title`、`description`、`keywords`、`canonical`、Open Graph（`og:locale` / `og:locale:alternate` / `og:image`）、Twitter Card、JSON-LD（`SoftwareApplication`）与语义化结构。
- `robots.txt` 指向 `sitemap.xml`，站点地图列出英文与中文两个 URL 及语言替代关系；`site.webmanifest`、`404.html` 与 `assets/js/main.js` 的无障碍标签均为英文默认、中文页自动切换。
- **CSP 哈希**：`_headers` 的 `script-src` 除了 `'self'` 还包含英文页与中文页两段内联 JSON-LD 的 sha256 哈希。修改任一页的 JSON-LD 后必须重新计算并同步更新这两个哈希：

```bash
python3 - <<'EOF'
import re, base64, hashlib, pathlib
for page in ['public/index.html', 'public/zh/index.html']:
    body = re.search(r'<script type="application/ld\+json">(.*?)</script>',
                     pathlib.Path(page).read_text(encoding='utf-8'), re.S).group(1)
    print(page, "'sha256-" + base64.b64encode(hashlib.sha256(body.encode()).digest()).decode() + "'")
EOF
```

## 目录结构

```text
website/
├── public/                        # 部署目录（Cloudflare Pages 输出目录）
│   ├── index.html                 # 英文首页（默认语言）
│   ├── docs/                      # 英文分章节使用手册（/docs/ 与 /docs/<chapter>.html）
│   ├── zh/index.html              # 中文首页
│   ├── zh/docs/                   # 中文分章节使用手册（/zh/docs/ 与 /zh/docs/<chapter>.html）
│   ├── 404.html                   # 自定义 404 页面（英文默认，附中文提示）
│   ├── sitemap.xml                # 站点地图（en / zh-CN + hreflang）
│   ├── robots.txt                 # 抓取规则与 Sitemap 声明
│   ├── site.webmanifest           # PWA 清单（英文）
│   ├── _headers                   # Cloudflare Pages 响应头（安全头 + CSP 哈希 + 缓存）
│   ├── _redirects                 # 便捷短链（/download、/releases、/github、/guide、/zh/*）
│   └── assets/
│       ├── css/style.css          # 设计令牌、浅色 / 深色主题、响应式样式与文档页样式
│       ├── js/theme.js            # 首屏前应用已保存主题，避免闪烁（localStorage: esduo-site-theme）
│       ├── js/main.js             # 导航、主题切换、截图灯箱与滚动状态（中英文标签自适应）
│       └── img/                   # 图标、品牌标记与截图（screenshots/en、screenshots/zh-CN 各 10 张）
├── wrangler.toml                  # Wrangler 配置（pages_build_output_dir = "public"）
└── README.md
```

## 本地预览

无需安装依赖，直接起一个静态服务器即可：

```bash
cd website
python3 -m http.server 8788 --directory public
# 打开 http://localhost:8788/      英文（默认）
# 打开 http://localhost:8788/zh/   中文
```

> `_headers`、`_redirects` 只在 Cloudflare Pages 上生效，本地预览时访问 `/download` 等短链会得到 404，属正常现象。

## 部署到 Cloudflare Pages

### 方式一：Git 集成（推荐，推送自动部署）

1. 将本目录提交并推送到 GitHub 仓库 `ahxwd/esduo`（本目录位于仓库的 `website/`）。
2. 登录 Cloudflare Dashboard → **Workers & Pages** → **Create** → **Pages** → **Connect to Git**，选择仓库。
3. 构建设置：
   - **Framework preset**：`None`
   - **Root directory**：`website`
   - **Build command**：留空（纯静态站点，无需构建）
   - **Deploy command**（新版面板的 Advanced 项）：**清空**；若面板强制要求填写，则填 `npx wrangler pages deploy public --project-name esduo`
   - **Build output directory**：`public`
4. 点击 **Save and Deploy**。之后每次推送到 `main` 都会自动重新部署，PR 会生成预览地址。
5. 在 **Custom domains** 中绑定自有域名，并按提示配置 DNS。

> 注意：**Deploy command 不要填 `npx wrangler deploy`**。那是 Cloudflare Workers 的部署命令，会在仓库根目录寻找 Worker 入口或 `[assets]` 目录，而本项目是 Pages 项目、`wrangler.toml` 位于 `website/` 且使用 `pages_build_output_dir = "public"`，因此会报 `Missing entry-point to Worker script or to assets directory`。

### 方式二：Wrangler 直接上传（无需 Git 集成）

```bash
cd website
npx wrangler login                 # 首次需要授权
npx wrangler pages deploy          # 读取 wrangler.toml，上传 public/
```

首次部署时如项目不存在，Wrangler 会提示创建项目（名称 `esduo`，默认域名 `esduo.pages.dev`）。也可以在命令中显式指定：

```bash
npx wrangler pages deploy public --project-name esduo
```

## 维护说明

- **站点域名**：`index.html` 与 `zh/index.html` 中的 `<link rel="canonical">`、`hreflang`、`og:url`、`og:image`、`twitter:image`、JSON-LD 里的 URL，以及 `sitemap.xml`、`robots.txt` 目前统一使用 `https://esduo.pages.dev/`；绑定自定义域名后请全局替换为正式域名。
- **每次发版同步官网**：更新 `index.html` 与 `zh/index.html` 的版本号、下载面板（macOS arm64 / amd64 DMG 与便携 zip、Windows setup exe 与便携 zip、Linux deb / rpm 与便携 tar.gz）、FAQ 与「仅本次」更新日志；中文页保持对应翻译。页面更新日志只展示本次发布，历史版本以 GitHub Releases 为准。
- **使用手册**：手册 Markdown 位于仓库 `docs/guide.en.md`（英文）与 `docs/guide.md`（中文）；修改后运行 `python3 scripts/build-site-docs.py`，脚本会按 `## ` 章节拆分生成 `public/docs/index.html`（快速开始）及 `public/docs/<chapter>.html`，中文对应生成到 `public/zh/docs/`，并带章节侧栏、上下篇导航和语言切换。手册页不包含内联脚本或 JSON-LD，因此不会影响 CSP 哈希；`/guide`、`/zh/guide` 通过 `_redirects` 跳到手册首页。
- **界面截图**：`public/assets/img/screenshots/en/` 与 `zh-CN/` 各 10 张，取自当前版本；在仓库根目录运行 `ESDUO_SCREENSHOTS=1 go test ./ui/ -run TestGenerateScreenshots` 会重新生成 `docs/screenshots/en/*.png` 与 `docs/screenshots/zh-CN/*.png`，再分别复制到 `public/assets/img/screenshots/en/` 与 `zh-CN/`。页面按 1440×900 比例展示；修改截图后如已部署需 Purge Cache。
- **图标**：`resources/icon.svg` 是 EsDuo 的矢量图标源文件，`resources/icon.png`（1024×1024，同时复制到 `ui/assets/icon.png`）是应用图标主图；`public/assets/img/` 下各尺寸 PNG 及同尺寸的 `mark-*.png` 均由该矢量源生成。
- **缓存策略**：静态资源未做文件名哈希，`_headers` 采用按天 / 按周的缓存并配合 `stale-while-revalidate`；替换图片后如需立即生效，可在 Cloudflare 控制台 Purge Cache。

## 页面特性

- **内容来源**：功能描述、版本号与更新日志整理自仓库的 `README.md`、`README.zh-CN.md`、仅含本次发布的 `CHANGELOG.md` 与双语使用手册 `docs/guide*.md`。
- **设计**：简洁的单栏与卡片布局，充足留白，克制的蓝 / 青色强调；浅色 / 深色双主题默认跟随系统，右上角可手动切换并记忆到 `localStorage`。
- **响应式**：桌面、平板与移动端布局；移动端提供折叠导航。
- **可访问性**：语义化地标、跳转链接、键盘可操作的灯箱（`Esc` 关闭、`←/→` 切换、焦点循环）与 `prefers-reduced-motion` 支持；界面标签随页面语言（`<html lang>`）切换。
- **安全头**：`_headers` 内置 CSP（脚本仅允许同源及两段 JSON-LD 哈希）、`X-Content-Type-Options`、`X-Frame-Options`、`Referrer-Policy`、`Permissions-Policy` 等；页面本身不发起任何第三方请求。
