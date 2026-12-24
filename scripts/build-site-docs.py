#!/usr/bin/env python3
"""Build website/public/docs/index.html and website/public/zh/docs/index.html from the
Markdown user guides (docs/guide.en.md and docs/guide.md).

Usage: python3 scripts/build-site-docs.py
"""

import html
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
VERSION = json.loads((ROOT / "mygo.json").read_text(encoding="utf-8"))["version"]
UPDATED = "2026-12-25"
SITE = "https://esduo.pages.dev"
GITHUB = "https://github.com/ahxwd/esduo"

INLINE_RE = re.compile(r"`([^`]+)`|\*\*([^*]+)\*\*|\[([^\]]+)\]\(([^)]+)\)")


def esc(text):
    return html.escape(text, quote=True)


def rewrite_url(url):
    url = url.strip()
    if url.startswith(("http://", "https://", "mailto:", "#")):
        return url
    if url.startswith("/"):
        return url
    if url.startswith("../"):
        url = url[3:]
    if url.startswith("screenshots/"):
        return "/assets/img/" + url
    if url.endswith(".md"):
        return GITHUB + "/blob/main/" + url.lstrip("./")
    return url


def render_inline(text):
    out = []
    pos = 0
    for m in INLINE_RE.finditer(text):
        out.append(esc(text[pos:m.start()]))
        if m.group(1) is not None:
            out.append("<code>" + esc(m.group(1)) + "</code>")
        elif m.group(2) is not None:
            out.append("<strong>" + render_inline(m.group(2)) + "</strong>")
        elif m.group(3) is not None:
            out.append('<a href="%s">%s</a>' % (esc(rewrite_url(m.group(4))), render_inline(m.group(3))))
        pos = m.end()
    out.append(esc(text[pos:]))
    return "".join(out)


def plain(text):
    return re.sub(r"[*`]", "", text).strip()


def is_block_start(line):
    t = line.strip()
    return (
        not t
        or t.startswith(("#", ">", "|", "```"))
        or t == "---"
        or re.match(r"^[-*] ", t) is not None
        or re.match(r"^\d+\. ", t) is not None
        or re.match(r"^!\[[^\]]*\]\([^)]+\)$", t) is not None
    )


def convert(lines):
    out = []
    toc = []
    no = 1
    i = 0
    while i < len(lines):
        raw = lines[i].rstrip("\r\n")
        s = raw.strip()
        if not s:
            i += 1
            continue
        if s.startswith("```"):
            i += 1
            buf = []
            while i < len(lines) and not lines[i].strip().startswith("```"):
                buf.append(lines[i].rstrip("\r\n"))
                i += 1
            i += 1
            out.append("<pre><code>" + esc("\n".join(buf)) + "</code></pre>")
            continue
        if s.startswith("### "):
            out.append("<h3>" + render_inline(s[4:].strip()) + "</h3>")
            i += 1
            continue
        if s.startswith("## "):
            hid = "chapter-%d" % no
            no += 1
            label = plain(s[3:].strip())
            toc.append((hid, label))
            out.append('<h2 id="%s">%s</h2>' % (hid, render_inline(s[3:].strip())))
            i += 1
            continue
        if s.startswith("# "):
            i += 1
            continue
        if s == "---":
            out.append("<hr>")
            i += 1
            continue
        if s.startswith("> "):
            buf = []
            while i < len(lines) and lines[i].strip().startswith(">"):
                buf.append(lines[i].strip()[1:].strip())
                i += 1
            out.append('<blockquote class="doc-callout">')
            for p in buf:
                if p:
                    out.append("<p>" + render_inline(p) + "</p>")
            out.append("</blockquote>")
            continue
        if s.startswith("|"):
            rows = []
            while i < len(lines) and lines[i].strip().startswith("|"):
                rows.append(lines[i].strip())
                i += 1
            out.append('<div class="doc-table"><table>')
            if len(rows) >= 2:
                head = [c.strip() for c in rows[0].strip("|").split("|")]
                out.append("<thead><tr>" + "".join("<th>" + render_inline(c) + "</th>" for c in head) + "</tr></thead>")
                rows = rows[2:]
            out.append("<tbody>")
            for r in rows:
                cells = [c.strip() for c in r.strip("|").split("|")]
                out.append("<tr>" + "".join("<td>" + render_inline(c) + "</td>" for c in cells) + "</tr>")
            out.append("</tbody></table></div>")
            continue
        if re.match(r"^[-*] ", s):
            out.append("<ul>")
            while i < len(lines) and re.match(r"^[-*] ", lines[i].strip()):
                out.append("<li>" + render_inline(lines[i].strip()[2:].strip()) + "</li>")
                i += 1
            out.append("</ul>")
            continue
        if re.match(r"^\d+\. ", s):
            out.append("<ol>")
            while i < len(lines) and re.match(r"^\d+\. ", lines[i].strip()):
                item = re.sub(r"^\d+\. ", "", lines[i].strip(), count=1)
                out.append("<li>" + render_inline(item) + "</li>")
                i += 1
            out.append("</ol>")
            continue
        m = re.match(r"^!\[([^\]]*)\]\(([^)]+)\)$", s)
        if m:
            src = rewrite_url(m.group(2))
            alt = m.group(1)
            out.append(
                '<figure class="doc-figure"><a href="%s" target="_blank" rel="noopener noreferrer">'
                '<img src="%s" alt="%s" width="1440" height="900" loading="lazy"></a>'
                "<figcaption>%s</figcaption></figure>" % (esc(src), esc(src), esc(alt), esc(alt))
            )
            i += 1
            continue
        buf = []
        while i < len(lines):
            t = lines[i].strip()
            if buf and is_block_start(t):
                break
            if not t:
                break
            buf.append(t)
            i += 1
        if buf:
            out.append("<p>" + render_inline(" ".join(buf)) + "</p>")
    return "\n".join(out), toc


SPRITE = """<svg class="sprite" xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false">
    <symbol id="i-github" viewBox="0 0 24 24"><path d="M12 .5C5.65.5.5 5.65.5 12a11.5 11.5 0 0 0 7.86 10.92c.58.1.79-.25.79-.56v-2c-3.2.7-3.88-1.37-3.88-1.37-.53-1.34-1.29-1.7-1.29-1.7-1.05-.72.08-.7.08-.7 1.16.08 1.77 1.2 1.77 1.2 1.03 1.77 2.7 1.26 3.36.96.1-.75.4-1.26.73-1.55-2.55-.29-5.24-1.28-5.24-5.7 0-1.26.45-2.29 1.2-3.1-.12-.3-.52-1.48.11-3.08 0 0 .97-.31 3.18 1.18a11 11 0 0 1 5.8 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.6.23 2.78.11 3.08.75.81 1.2 1.84 1.2 3.1 0 4.43-2.7 5.4-5.27 5.69.42.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5z"/></symbol>
    <symbol id="i-sun" viewBox="0 0 24 24"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></symbol>
    <symbol id="i-moon" viewBox="0 0 24 24"><path d="M20.5 14.5A8.5 8.5 0 0 1 9.5 3.5a8.5 8.5 0 1 0 11 11z"/></symbol>
    <symbol id="i-menu" viewBox="0 0 24 24"><path d="M4 7h16M4 12h16M4 17h16"/></symbol>
    <symbol id="i-close" viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></symbol>
    <symbol id="i-download" viewBox="0 0 24 24"><path d="M12 3v12m0 0l-4.5-4.5M12 15l4.5-4.5M5 20h14"/></symbol>
    <symbol id="i-arrow-right" viewBox="0 0 24 24"><path d="M5 12h14M13 6l6 6-6 6"/></symbol>
  </svg>"""

LANGS = {
    "en": {
        "lang": "en",
        "title": "EsDuo User Guide — Connections, Overview Diagnostics, Indices and Settings",
        "desc": "Step-by-step EsDuo user guide: Elasticsearch connections and safe defaults, cluster overview and health diagnostics, index management, document browser, structured query, Any Request console, settings page, app lock, portable packages and credential safety.",
        "home": "/",
        "canonical": SITE + "/docs",
        "alt_href": "/zh/docs",
        "alt_hreflang": "zh-CN",
        "alt_label": "中文",
        "alt_lang": "zh-CN",
        "eyebrow": "Documentation · v" + VERSION,
        "heading": "EsDuo User Guide",
        "hero": "From the first connection and cluster health diagnostics to index management, document browsing, structured query, the Any Request console, the settings workspace page, app lock and portable packages.",
        "toc_title": "On this page",
        "toc_extra": [
            ("中文文档", "/zh/docs"),
            ("Markdown source", GITHUB + "/blob/main/docs/guide.en.md"),
            ("README", GITHUB + "/blob/main/README.md"),
            ("Changelog", GITHUB + "/blob/main/CHANGELOG.md"),
        ],
        "nav": [
            ("Features", "/#features"),
            ("Interface", "/#gallery"),
            ("Security", "/#security"),
            ("Download", "/#download"),
            ("Changelog", "/#changelog"),
            ("Guide", "/docs"),
        ],
        "download": "Download",
        "download_href": "/#download",
        "cta_download": "Download latest",
        "cta_repo": "GitHub repository",
        "end_label": "User guide Markdown",
        "footer_blurb": "A cross-platform Elasticsearch desktop client built with Go and MyGo Native UI. Native GPU rendering, zero WebView, pure Go without cgo.",
        "footer_cols": [
            ("Product", [("Core features", "/#features"), ("Interface preview", "/#gallery"), ("Download", "/#download")]),
            ("Resources", [("User guide", "/docs"), ("中文文档", "/zh/docs"), ("Changelog", GITHUB + "/blob/main/CHANGELOG.md"), ("GitHub Releases", GITHUB + "/releases")]),
            ("Project", [("Source repository", GITHUB), ("README", GITHUB + "/blob/main/README.md"), ("Apache-2.0 License", GITHUB + "/blob/main/LICENSE")]),
        ],
        "footer_left": "© 2026 EsDuo · Built with Go and MyGo Native UI",
        "footer_right": "Static site · no tracking scripts · hosted on Cloudflare Pages",
        "skip": "Skip to main content",
        "source": "docs/guide.en.md",
    },
    "zh": {
        "lang": "zh-CN",
        "title": "EsDuo 使用手册 — 连接、集群诊断、索引管理与设置",
        "desc": "EsDuo 使用手册：Elasticsearch 连接与安全默认值、集群概览与健康诊断、索引管理、文档浏览、结构化查询、任意请求控制台、设置独立页面、应用锁、便携安装包与凭据安全。",
        "home": "/zh/",
        "canonical": SITE + "/zh/docs",
        "alt_href": "/docs",
        "alt_hreflang": "en",
        "alt_label": "EN",
        "alt_lang": "en",
        "eyebrow": "使用文档 · v" + VERSION,
        "heading": "EsDuo 使用手册",
        "hero": "从第一个连接、集群健康诊断，到索引管理、文档浏览、结构化查询、任意请求控制台、设置独立页面、应用锁与便携安装包的完整使用说明。",
        "toc_title": "本页目录",
        "toc_extra": [
            ("English docs", "/docs"),
            ("Markdown 原文", GITHUB + "/blob/main/docs/guide.md"),
            ("README", GITHUB + "/blob/main/README.zh-CN.md"),
            ("更新日志", GITHUB + "/blob/main/CHANGELOG.md"),
        ],
        "nav": [
            ("特性", "/zh/#features"),
            ("界面", "/zh/#gallery"),
            ("安全", "/zh/#security"),
            ("下载", "/zh/#download"),
            ("更新", "/zh/#changelog"),
            ("手册", "/zh/docs"),
        ],
        "download": "下载",
        "download_href": "/zh/#download",
        "cta_download": "下载最新版",
        "cta_repo": "GitHub 仓库",
        "end_label": "手册 Markdown 原文",
        "footer_blurb": "基于 Go 与 MyGo Native UI 构建的跨平台 Elasticsearch 桌面客户端。原生 GPU 渲染、零 WebView、纯 Go 无 cgo。",
        "footer_cols": [
            ("产品", [("核心特性", "/zh/#features"), ("界面预览", "/zh/#gallery"), ("下载安装", "/zh/#download")]),
            ("资源", [("使用手册", "/zh/docs"), ("English docs", "/docs"), ("更新日志", GITHUB + "/blob/main/CHANGELOG.md"), ("GitHub Releases", GITHUB + "/releases")]),
            ("项目", [("源码仓库", GITHUB), ("README", GITHUB + "/blob/main/README.zh-CN.md"), ("Apache-2.0 许可证", GITHUB + "/blob/main/LICENSE")]),
        ],
        "footer_left": "© 2026 EsDuo · 基于 Go 与 MyGo Native UI 构建",
        "footer_right": "纯静态站点 · 无追踪脚本 · 托管于 Cloudflare Pages",
        "skip": "跳到主要内容",
        "source": "docs/guide.md",
    },
}


def render_page(cfg, body, toc):
    nav = []
    for label, href in cfg["nav"]:
        active = ' class="active" aria-current="page"' if href == cfg["canonical"].replace(SITE, "") else ""
        nav.append('<a href="%s"%s>%s</a>' % (esc(href), active, esc(label)))
    toc_html = "\n          ".join('<a href="#%s">%s</a>' % (esc(hid), esc(label)) for hid, label in toc)
    toc_extra = "\n          ".join(
        '<a href="%s"%s>%s</a>' % (esc(href), ' target="_blank" rel="noopener noreferrer"' if href.startswith("http") else "", esc(label))
        for label, href in cfg["toc_extra"]
    )
    footer_cols = []
    for title, links in cfg["footer_cols"]:
        anchors = []
        for label, href in links:
            ext = ' target="_blank" rel="noopener noreferrer"' if href.startswith("http") else ""
            anchors.append('<a href="%s"%s>%s</a>' % (esc(href), ext, esc(label)))
        footer_cols.append('<div class="footer-col"><h4>%s</h4>%s</div>' % (esc(title), "".join(anchors)))
    footer_cols_html = "\n        ".join(footer_cols)
    ext_attr = ' target="_blank" rel="noopener noreferrer"'
    return f"""<!DOCTYPE html>
<html lang="{cfg['lang']}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{esc(cfg['title'])}</title>
  <meta name="description" content="{esc(cfg['desc'])}">
  <meta name="author" content="EsDuo">
  <meta name="robots" content="index, follow, max-image-preview:large">
  <meta name="theme-color" content="#ffffff" media="(prefers-color-scheme: light)">
  <meta name="theme-color" content="#0b1017" media="(prefers-color-scheme: dark)">
  <link rel="canonical" href="{cfg['canonical']}">
  <link rel="alternate" hreflang="en" href="{SITE}/docs">
  <link rel="alternate" hreflang="zh-CN" href="{SITE}/zh/docs">
  <link rel="alternate" hreflang="x-default" href="{SITE}/docs">
  <meta property="og:type" content="article">
  <meta property="og:site_name" content="EsDuo">
  <meta property="og:locale" content="{'en_US' if cfg['lang'] == 'en' else 'zh_CN'}">
  <meta property="og:title" content="{esc(cfg['title'])}">
  <meta property="og:description" content="{esc(cfg['desc'])}">
  <meta property="og:url" content="{cfg['canonical']}">
  <meta property="og:image" content="{SITE}/assets/img/screenshots/{'en' if cfg['lang'] == 'en' else 'zh-CN'}/01-overview.png">
  <meta name="twitter:card" content="summary_large_image">
  <link rel="icon" type="image/png" sizes="32x32" href="/assets/img/favicon-32.png">
  <link rel="apple-touch-icon" href="/assets/img/apple-touch-icon.png">
  <link rel="manifest" href="/site.webmanifest">
  <link rel="stylesheet" href="/assets/css/style.css?v={VERSION}">
  <script src="/assets/js/theme.js?v={VERSION}"></script>
  <script src="/assets/js/main.js?v={VERSION}" defer></script>
</head>
<body>
  <a class="skip-link" href="#main">{esc(cfg['skip'])}</a>
  {SPRITE}
  <header class="site-header" id="top">
    <div class="container header-inner">
      <a class="brand" href="{cfg['home']}" aria-label="EsDuo">
        <img class="brand-mark" src="/assets/img/mark-64.png" width="28" height="28" alt="">
        <span class="brand-name">Es<span>Duo</span></span>
      </a>
      <nav class="nav" id="primary-nav" aria-label="Primary">
        {chr(10).join('        ' + n for n in nav)}
      </nav>
      <div class="header-actions">
        <a class="lang-switch" href="{cfg['alt_href']}" hreflang="{cfg['alt_hreflang']}" lang="{cfg['alt_lang']}" aria-label="{esc(cfg['alt_label'])}">{esc(cfg['alt_label'])}</a>
        <button class="icon-btn theme-toggle" id="theme-toggle" type="button" aria-label="Toggle light / dark theme" title="Toggle light / dark theme">
          <svg class="icon icon-sun" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><use href="#i-sun"/></svg>
          <svg class="icon icon-moon" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><use href="#i-moon"/></svg>
        </button>
        <a class="icon-btn gh-link" href="{GITHUB}" target="_blank" rel="noopener noreferrer" aria-label="View source on GitHub" title="GitHub repository">
          <svg class="icon" fill="currentColor" aria-hidden="true"><use href="#i-github"/></svg>
        </a>
        <a class="btn btn-primary btn-sm" href="{cfg['download_href']}">{esc(cfg['download'])}</a>
        <button class="icon-btn nav-toggle" id="nav-toggle" type="button" aria-label="Open navigation menu" aria-expanded="false" aria-controls="primary-nav">
          <svg class="icon icon-menu" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><use href="#i-menu"/></svg>
          <svg class="icon icon-close" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><use href="#i-close"/></svg>
        </button>
      </div>
    </div>
  </header>

  <main id="main">
    <section class="doc-hero">
      <div class="container">
        <span class="eyebrow">{esc(cfg['eyebrow'])}</span>
        <h1>{esc(cfg['heading'])}</h1>
        <p>{esc(cfg['hero'])}</p>
        <div class="doc-hero-actions">
          <a class="btn btn-primary" href="{GITHUB}/releases/latest"{ext_attr}>
            <svg class="icon" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><use href="#i-download"/></svg>
            {esc(cfg['cta_download'])}
          </a>
          <a class="btn btn-ghost" href="{GITHUB}"{ext_attr}>{esc(cfg['cta_repo'])}</a>
        </div>
      </div>
    </section>

    <div class="container doc-layout">
      <aside class="doc-toc" aria-label="{esc(cfg['toc_title'])}">
        <h2>{esc(cfg['toc_title'])}</h2>
        {toc_html}
        <div class="doc-toc-links">
          {toc_extra}
        </div>
      </aside>
      <article class="doc-content">
        {body}
        <div class="doc-end">
          <a href="{GITHUB}/blob/main/{cfg['source']}"{ext_attr}>{esc(cfg['end_label'])}</a>
          <a href="{GITHUB}/blob/main/CHANGELOG.md"{ext_attr}>Changelog</a>
          <a href="{GITHUB}"{ext_attr}>GitHub</a>
        </div>
      </article>
    </div>
  </main>

  <footer class="site-footer">
    <div class="container">
      <div class="footer-grid">
        <div class="footer-brand">
          <a class="brand" href="{cfg['home']}" aria-label="EsDuo home">
            <img class="brand-mark" src="/assets/img/mark-64.png" width="28" height="28" alt="">
            <span class="brand-name">Es<span>Duo</span></span>
          </a>
          <p>{esc(cfg['footer_blurb'])}</p>
          <div class="footer-badges">
            <span>v{VERSION}</span>
            <span>Go 1.27.3</span>
            <span>Apache-2.0</span>
            <span>macOS · Windows · Linux</span>
          </div>
        </div>
        {footer_cols_html}
      </div>
      <div class="footer-bottom">
        <span>{esc(cfg['footer_left'])}</span>
        <span>{esc(cfg['footer_right'])}</span>
      </div>
    </div>
  </footer>
</body>
</html>
"""


def build():
    for key, filename, outfile in [
        ("en", ROOT / "docs" / "guide.en.md", ROOT / "website" / "public" / "docs" / "index.html"),
        ("zh", ROOT / "docs" / "guide.md", ROOT / "website" / "public" / "zh" / "docs" / "index.html"),
    ]:
        lines = filename.read_text(encoding="utf-8").splitlines()
        body, toc = convert(lines)
        outfile.parent.mkdir(parents=True, exist_ok=True)
        outfile.write_text(render_page(LANGS[key], body, toc), encoding="utf-8")
        print("wrote", outfile.relative_to(ROOT), "chapters:", len(toc))


if __name__ == "__main__":
    build()
