#!/usr/bin/env python3
"""Build the split English / Chinese user guide under website/public/docs/ and
website/public/zh/docs/ from docs/guide.en.md and docs/guide.md.

Each "## " chapter becomes its own short page (quick start is index.html); every
page carries a chapter sidebar, previous / next pager and language switch.

Usage: python3 scripts/build-site-docs.py
"""

import html
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
VERSION = json.loads((ROOT / "mygo.json").read_text(encoding="utf-8"))["version"]
UPDATED = "2026-12-30"
SITE = "https://esduo.pages.dev"
GITHUB = "https://github.com/ahxwd/esduo"
SLUGS = [
    "quick-start",
    "interface",
    "connect",
    "overview",
    "indices",
    "browse",
    "query",
    "console",
    "settings",
    "tools",
    "install",
    "troubleshooting",
    "security",
]

INLINE_RE = re.compile(r"`([^`]+)`|\*\*([^*]+)\*\*|!\[([^\]]*)\]\(([^)]+)\)|\[([^\]]+)\]\(([^)]+)\)")


def esc(text):
    return html.escape(text, quote=True)


def rewrite_url(url):
    url = url.strip()
    if url.startswith(("http://", "https://", "mailto:", "#", "/")):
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
        out.append(esc(text[pos : m.start()]))
        if m.group(1) is not None:
            out.append("<code>" + esc(m.group(1)) + "</code>")
        elif m.group(2) is not None:
            out.append("<strong>" + render_inline(m.group(2)) + "</strong>")
        elif m.group(3) is not None:
            out.append(
                '<img src="%s" alt="%s" loading="lazy">'
                % (esc(rewrite_url(m.group(4))), esc(m.group(3)))
            )
        elif m.group(5) is not None:
            out.append(
                '<a href="%s">%s</a>'
                % (esc(rewrite_url(m.group(6))), render_inline(m.group(5)))
            )
        pos = m.end()
    out.append(esc(text[pos:]))
    return "".join(out)


def plain(text):
    return re.sub(r"[*`]", "", text).strip()


def is_block_line(t):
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
    i = 0
    n = len(lines)
    while i < n:
        s = lines[i].rstrip("\r\n").strip()
        if not s:
            i += 1
            continue
        if s.startswith("```"):
            i += 1
            buf = []
            while i < n and not lines[i].strip().startswith("```"):
                buf.append(lines[i].rstrip("\r\n"))
                i += 1
            i += 1
            out.append("<pre><code>" + esc("\n".join(buf)) + "</code></pre>")
            continue
        if s.startswith("#### "):
            out.append("<h3>" + render_inline(s[5:].strip()) + "</h3>")
            i += 1
            continue
        if s.startswith("### "):
            out.append("<h2>" + render_inline(s[4:].strip()) + "</h2>")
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
            while i < n and lines[i].strip().startswith(">"):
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
            while i < n and lines[i].strip().startswith("|"):
                rows.append(lines[i].strip())
                i += 1
            out.append('<div class="doc-table"><table>')
            if len(rows) >= 2:
                head = [c.strip() for c in rows[0].strip("|").split("|")]
                out.append(
                    "<thead><tr>"
                    + "".join("<th>" + render_inline(c) + "</th>" for c in head)
                    + "</tr></thead>"
                )
                rows = rows[2:]
            out.append("<tbody>")
            for r in rows:
                cells = [c.strip() for c in r.strip("|").split("|")]
                out.append(
                    "<tr>" + "".join("<td>" + render_inline(c) + "</td>" for c in cells) + "</tr>"
                )
            out.append("</tbody></table></div>")
            continue
        if re.match(r"^[-*] ", s):
            out.append("<ul>")
            while i < n and re.match(r"^[-*] ", lines[i].strip()):
                out.append("<li>" + render_inline(lines[i].strip()[2:].strip()) + "</li>")
                i += 1
            out.append("</ul>")
            continue
        if re.match(r"^\d+\. ", s):
            out.append("<ol>")
            while i < n and re.match(r"^\d+\. ", lines[i].strip()):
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
        while i < n:
            t = lines[i].strip()
            if buf and is_block_line(t):
                break
            if not t:
                break
            buf.append(t)
            i += 1
        if buf:
            out.append("<p>" + render_inline(" ".join(buf)) + "</p>")
    return "\n".join(out)


def split_chapters(lines):
    intro = []
    chapters = []
    current = None
    in_code = False
    for line in lines:
        if line.strip().startswith("```"):
            in_code = not in_code
        if not in_code and line.startswith("## "):
            if current is not None:
                chapters.append(current)
            current = {"heading": line[3:].strip(), "lines": []}
            continue
        if current is None:
            intro.append(line)
        else:
            current["lines"].append(line)
    if current is not None:
        chapters.append(current)
    return intro, chapters


SPRITE = """<svg class="sprite" xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false">
    <symbol id="i-github" viewBox="0 0 24 24"><path d="M12 .5C5.65.5.5 5.65.5 12a11.5 11.5 0 0 0 7.86 10.92c.58.1.79-.25.79-.56v-2c-3.2.7-3.88-1.37-3.88-1.37-.53-1.34-1.29-1.7-1.29-1.7-1.05-.72.08-.7.08-.7 1.16.08 1.77 1.2 1.77 1.2 1.03 1.77 2.7 1.26 3.36.96.1-.75.4-1.26.73-1.55-2.55-.29-5.24-1.28-5.24-5.7 0-1.26.45-2.29 1.2-3.1-.12-.3-.52-1.48.11-3.08 0 0 .97-.31 3.18 1.18a11 11 0 0 1 5.8 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.6.23 2.78.11 3.08.75.81 1.2 1.84 1.2 3.1 0 4.43-2.7 5.4-5.27 5.69.42.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5z"/></symbol>
    <symbol id="i-sun" viewBox="0 0 24 24"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></symbol>
    <symbol id="i-moon" viewBox="0 0 24 24"><path d="M20.5 14.5A8.5 8.5 0 0 1 9.5 3.5a8.5 8.5 0 1 0 11 11z"/></symbol>
    <symbol id="i-menu" viewBox="0 0 24 24"><path d="M4 7h16M4 12h16M4 17h16"/></symbol>
    <symbol id="i-close" viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></symbol>
    <symbol id="i-download" viewBox="0 0 24 24"><path d="M12 3v12m0 0l-4.5-4.5M12 15l4.5-4.5M5 20h14"/></symbol>
  </svg>"""

LANGS = {
    "en": {
        "lang": "en",
        "dir": "docs",
        "base": "/docs/",
        "home": "/",
        "alt_base": "/zh/docs/",
        "alt_lang": "zh-CN",
        "alt_label": "中文",
        "guide_title": "EsDuo User Guide",
        "guide_desc": "Short, screenshot-led EsDuo user guide with a quick start and chapter-by-chapter navigation.",
        "eyebrow": "User Guide · v" + VERSION,
        "toc_title": "Guide chapters",
        "prev_label": "Previous",
        "next_label": "Next",
        "back_label": "Back to Quick start",
        "nav": [
            ("Features", "/#features"),
            ("Interface", "/#gallery"),
            ("Download", "/#download"),
            ("Changelog", "/#changelog"),
            ("Guide", "/docs/"),
        ],
        "download": "Download",
        "download_href": "/#download",
        "cta_download": "Download latest",
        "cta_repo": "GitHub repository",
        "footer_blurb": "A cross-platform Elasticsearch desktop client built with Go and MyGo Native UI. Native GPU rendering, zero WebView, pure Go without cgo.",
        "footer_cols": [
            ("Product", [("Core features", "/#features"), ("Interface preview", "/#gallery"), ("Download", "/#download")]),
            ("Resources", [("User guide", "/docs/"), ("中文文档", "/zh/docs/"), ("Changelog", GITHUB + "/blob/main/CHANGELOG.md"), ("GitHub Releases", GITHUB + "/releases")]),
            ("Project", [("Source repository", GITHUB), ("README", GITHUB + "/blob/main/README.md"), ("AGPL-3.0 license", GITHUB + "/blob/main/LICENSE")]),
        ],
        "footer_left": "© 2026 EsDuo · Built with Go and MyGo Native UI",
        "footer_right": "Static site · no tracking scripts · hosted on Cloudflare Pages",
        "skip": "Skip to main content",
        "source": "docs/guide.en.md",
        "home_link": "EsDuo",
        "card_kicker": "Start here",
    },
    "zh": {
        "lang": "zh-CN",
        "dir": "zh/docs",
        "base": "/zh/docs/",
        "home": "/zh/",
        "alt_base": "/docs/",
        "alt_lang": "en",
        "alt_label": "EN",
        "guide_title": "EsDuo 使用手册",
        "guide_desc": "分章节、图文并茂的 EsDuo 使用手册，提供快速开始与小节上下篇跳转。",
        "eyebrow": "使用文档 · v" + VERSION,
        "toc_title": "手册目录",
        "prev_label": "上一篇",
        "next_label": "下一篇",
        "back_label": "返回快速开始",
        "nav": [
            ("特性", "/zh/#features"),
            ("界面", "/zh/#gallery"),
            ("下载", "/zh/#download"),
            ("更新", "/zh/#changelog"),
            ("手册", "/zh/docs/"),
        ],
        "download": "下载",
        "download_href": "/zh/#download",
        "cta_download": "下载最新版",
        "cta_repo": "GitHub 仓库",
        "footer_blurb": "基于 Go 与 MyGo Native UI 构建的跨平台 Elasticsearch 桌面客户端。原生 GPU 渲染、零 WebView、纯 Go 无 cgo。",
        "footer_cols": [
            ("产品", [("核心特性", "/zh/#features"), ("界面预览", "/zh/#gallery"), ("下载安装", "/zh/#download")]),
            ("资源", [("使用手册", "/zh/docs/"), ("English docs", "/docs/"), ("更新日志", GITHUB + "/blob/main/CHANGELOG.md"), ("GitHub Releases", GITHUB + "/releases")]),
            ("项目", [("源码仓库", GITHUB), ("README", GITHUB + "/blob/main/README.zh-CN.md"), ("AGPL-3.0 许可证", GITHUB + "/blob/main/LICENSE")]),
        ],
        "footer_left": "© 2026 EsDuo · 基于 Go 与 MyGo Native UI 构建",
        "footer_right": "纯静态站点 · 无追踪脚本 · 托管于 Cloudflare Pages",
        "skip": "跳到主要内容",
        "source": "docs/guide.md",
        "home_link": "EsDuo",
        "card_kicker": "从这里开始",
    },
}


def page_href(cfg, idx):
    return cfg["base"] + ("" if idx == 0 else SLUGS[idx] + ".html")


def other_href(cfg, idx):
    return cfg["alt_base"] + ("" if idx == 0 else SLUGS[idx] + ".html")


def render_page(cfg, chapters, idx, body, intro_html="", is_index=False):
    title_label = chapters[idx]["label"]
    page_title = (
        f"{cfg['guide_title']} — {title_label}"
        if is_index
        else f"{title_label} — {cfg['guide_title']}"
    )
    canonical = SITE + page_href(cfg, idx)
    alt_canonical = SITE + other_href(cfg, idx)
    meta_desc = (
        cfg["guide_desc"]
        if is_index
        else (title_label + " · " + cfg["guide_desc"])
    )

    nav_html = []
    for label, href in cfg["nav"]:
        active = ' class="active" aria-current="page"' if href.rstrip("/") == cfg["base"].rstrip("/") else ""
        nav_html.append('<a href="%s"%s>%s</a>' % (esc(href), active, esc(label)))

    chapter_links = []
    for i, ch in enumerate(chapters):
        active = ' class="active" aria-current="page"' if i == idx else ""
        num = f"{i + 1:02d}"
        chapter_links.append(
            '<a href="%s"%s><span class="doc-nav-num">%s</span>%s</a>'
            % (esc(page_href(cfg, i)), active, num, esc(ch["label"]))
        )
    chapter_links_html = "\n          ".join(chapter_links)

    cards = []
    if is_index:
        for i in range(1, len(chapters)):
            ch = chapters[i]
            cards.append(
                '<a class="doc-chapter-card" href="%s"><span class="doc-card-num">%02d</span><strong>%s</strong><span class="doc-card-arrow" aria-hidden="true">→</span></a>'
                % (esc(page_href(cfg, i)), i + 1, esc(ch["label"]))
            )
    cards_html = ""
    if cards:
        cards_html = (
            '<section class="doc-chapters" aria-label="Chapters"><h2>%s</h2><div class="doc-chapter-grid">%s</div></section>'
            % (esc("All chapters" if cfg["lang"] == "en" else "全部章节"), "\n".join(cards))
        )

    pager = []
    if idx > 0:
        prev = chapters[idx - 1]
        pager.append(
            '<a class="doc-pager-link prev" href="%s"><span>← %s</span><strong>%s</strong></a>'
            % (esc(page_href(cfg, idx - 1)), esc(cfg["prev_label"]), esc(prev["label"]))
        )
    else:
        pager.append('<span class="doc-pager-spacer"></span>')
    if idx + 1 < len(chapters):
        nxt = chapters[idx + 1]
        pager.append(
            '<a class="doc-pager-link next" href="%s"><span>%s →</span><strong>%s</strong></a>'
            % (esc(page_href(cfg, idx + 1)), esc(cfg["next_label"]), esc(nxt["label"]))
        )
    elif idx > 0:
        pager.append(
            '<a class="doc-pager-link next" href="%s"><span>↩</span><strong>%s</strong></a>'
            % (esc(page_href(cfg, 0)), esc(cfg["back_label"]))
        )
    pager_html = "\n          ".join(pager)

    footer_cols = []
    for ftitle, links in cfg["footer_cols"]:
        anchors = []
        for label, href in links:
            ext = ' target="_blank" rel="noopener noreferrer"' if href.startswith("http") else ""
            anchors.append('<a href="%s"%s>%s</a>' % (esc(href), ext, esc(label)))
        footer_cols.append('<div class="footer-col"><h4>%s</h4>%s</div>' % (esc(ftitle), "".join(anchors)))
    footer_cols_html = "\n        ".join(footer_cols)
    ext_attr = ' target="_blank" rel="noopener noreferrer"'
    hero_p = ""
    if is_index:
        hero_p = (
            '<p>%s</p>'
            % esc(
                "Short chapters with screenshots and a quick start. Use the chapter list or Previous / Next to jump around."
                if cfg["lang"] == "en"
                else "短章节 + 大量截图，包含快速开始；可通过章节列表或上一篇 / 下一篇自由跳转。"
            )
        )
    hero_extra = '<a class="doc-hero-guide" href="%s">%s</a>' % (
        esc(page_href(cfg, 0)),
        esc(cfg["guide_title"]),
    )
    source_label = "Markdown source" if cfg["lang"] == "en" else "Markdown 原文"
    toc_links = [
        ('%s' % source_label, GITHUB + "/blob/main/" + cfg["source"]),
        ("README", GITHUB + "/blob/main/" + ("README.md" if cfg["lang"] == "en" else "README.zh-CN.md")),
        ("Changelog" if cfg["lang"] == "en" else "更新日志", GITHUB + "/blob/main/CHANGELOG.md"),
    ]
    toc_links_html = "\n          ".join(
        '<a href="%s"%s>%s</a>'
        % (esc(href), ext_attr, esc(label))
        for label, href in toc_links
    )
    return f"""<!DOCTYPE html>
<html lang="{cfg['lang']}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{esc(page_title)}</title>
  <meta name="description" content="{esc(meta_desc)}">
  <meta name="author" content="EsDuo">
  <meta name="robots" content="index, follow, max-image-preview:large">
  <meta name="theme-color" content="#ffffff" media="(prefers-color-scheme: light)">
  <meta name="theme-color" content="#0b1017" media="(prefers-color-scheme: dark)">
  <link rel="canonical" href="{canonical}">
  <link rel="alternate" hreflang="en" href="{SITE + other_href(LANGS['zh'], idx) if cfg['lang'] == 'zh' else canonical}">
  <link rel="alternate" hreflang="zh-CN" href="{SITE + other_href(LANGS['en'], idx) if cfg['lang'] == 'en' else canonical}">
  <link rel="alternate" hreflang="x-default" href="{SITE + page_href(LANGS['en'], idx)}">
  <meta property="og:type" content="article">
  <meta property="og:site_name" content="EsDuo">
  <meta property="og:locale" content="{'en_US' if cfg['lang'] == 'en' else 'zh_CN'}">
  <meta property="og:title" content="{esc(page_title)}">
  <meta property="og:description" content="{esc(meta_desc)}">
  <meta property="og:url" content="{canonical}">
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
        {chr(10).join('        ' + n for n in nav_html)}
      </nav>
      <div class="header-actions">
        <a class="lang-switch" href="{other_href(cfg, idx)}" hreflang="{cfg['alt_lang']}" lang="{cfg['alt_lang']}" aria-label="{esc(cfg['alt_label'])}">{esc(cfg['alt_label'])}</a>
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
    <section class="doc-hero doc-hero-compact">
      <div class="container">
        <span class="eyebrow">{esc(cfg['eyebrow'])} · {idx + 1:02d} / {len(chapters):02d}</span>
        <h1>{esc(cfg['guide_title'] if is_index else title_label)}</h1>
        {hero_p}
      </div>
    </section>

    <div class="container doc-layout">
      <aside class="doc-toc" aria-label="{esc(cfg['toc_title'])}">
        <h2>{esc(cfg['toc_title'])}</h2>
        {chapter_links_html}
        <div class="doc-toc-links">
          {toc_links_html}
        </div>
      </aside>
      <article class="doc-content">
        {intro_html}
        {body}
        {cards_html}
        <nav class="doc-pager" aria-label="{esc('Chapter navigation' if cfg['lang'] == 'en' else '章节导航')}">
          {pager_html}
        </nav>
        <div class="doc-end">
          <a href="https://github.com/ahxwd/esduo/blob/main/{cfg['source']}"{ext_attr}>{'Markdown source' if cfg['lang'] == 'en' else 'Markdown 原文'}</a>
          <a href="https://github.com/ahxwd/esduo/blob/main/CHANGELOG.md"{ext_attr}>Changelog</a>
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
            <span>AGPL-3.0</span>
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
    for key, filename in [("en", ROOT / "docs" / "guide.en.md"), ("zh", ROOT / "docs" / "guide.md")]:
        lines = filename.read_text(encoding="utf-8").splitlines()
        intro_lines, raw_chapters = split_chapters(lines)
        if len(raw_chapters) != len(SLUGS):
            raise SystemExit(
                f"{filename}: expected {len(SLUGS)} chapters, found {len(raw_chapters)}"
            )
        cfg = LANGS[key]
        chapters = []
        for i, ch in enumerate(raw_chapters):
            label = re.sub(r"^\d+\.\s*", "", plain(ch["heading"]))
            chapters.append({"slug": SLUGS[i], "label": label, "lines": ch["lines"]})
        out_dir = ROOT / "website" / "public" / cfg["dir"]
        out_dir.mkdir(parents=True, exist_ok=True)
        intro_html = convert(intro_lines) if key == "en" else convert(intro_lines)
        for i, ch in enumerate(chapters):
            body = convert(ch["lines"])
            outfile = out_dir / ("index.html" if i == 0 else SLUGS[i] + ".html")
            outfile.write_text(
                render_page(cfg, chapters, i, body, intro_html if i == 0 else "", is_index=(i == 0)),
                encoding="utf-8",
            )
            print("wrote", outfile.relative_to(ROOT), "chapter:", ch["label"])


if __name__ == "__main__":
    build()
