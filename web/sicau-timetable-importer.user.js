// ==UserScript==
// @name         川农课表 HTML 获取助手 (SICAU Timetable)
// @namespace    https://github.com/z2pdwy/go-sicau-timetable
// @version      1.0.0
// @description  在四川农业大学教务网 / WebVPN 登录后，一键提取并导出课表 .html 文件或复制源码（含同源 iframe）
// @author       z2pdwy & Antigravity
// @match        *://jiaowu.sicau.edu.cn/*
// @match        *://webvpn.sicau.edu.cn/*
// @noframes
// @run-at       document-idle
// @grant        GM_registerMenuCommand
// @grant        GM_setClipboard
// @grant        GM_getValue
// @grant        GM_setValue
// ==/UserScript==

(() => {
  'use strict';

  const COLLAPSED_KEY = 'tcb_html_helper_collapsed';
  const DAY_KEYS = ['星期一', '星期二', '星期三', '星期四', '星期五', '星期六', '星期日'];
  const DAY_SHORT = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];

  /** Recursively collect same-origin Window documents (supports ASP framesets & iframes). */
  function collectDocs(win, depth = 0, out = []) {
    if (!win || depth > 4) return out;
    try {
      const doc = win.document;
      if (doc && doc.documentElement) out.push(doc);
    } catch {
      return out;
    }
    try {
      const len = win.frames ? win.frames.length : 0;
      for (let i = 0; i < len; i += 1) {
        collectDocs(win.frames[i], depth + 1, out);
      }
    } catch {
      // Ignore cross-origin frames
    }
    return out;
  }

  function normalizeMetaCharset(html) {
    return html.replace(
      /(<meta\b[^>]*charset\s*=\s*["']?\s*)(?:gb2312|gbk|gb18030)/gi,
      '$1utf-8',
    );
  }

  function collectFullHtml() {
    const docs = collectDocs(window);
    const parts = [];
    for (const doc of docs) {
      try {
        if (doc.documentElement && doc.documentElement.outerHTML) {
          parts.push(normalizeMetaCharset(doc.documentElement.outerHTML));
        }
      } catch {
        // Ignore inaccessible frame
      }
    }
    return {
      html: parts.join('\n<!--frame-->\n'),
      frameCount: Math.max(0, docs.length - 1),
    };
  }

  function docHasTimetable(doc) {
    try {
      const tables = doc.getElementsByTagName('table');
      for (let i = 0; i < tables.length; i += 1) {
        const text = (tables[i].innerText || tables[i].textContent || '').replace(/\s+/g, '');
        if (!text.includes('节')) continue;
        const fullHits = DAY_KEYS.filter((k) => text.includes(k)).length;
        const shortHits = DAY_SHORT.filter((k) => text.includes(k)).length;
        if (fullHits >= 5 || shortHits >= 5) return true;
      }
    } catch {
      // ignore
    }
    return false;
  }

  function findLink(docs, testFn) {
    for (const doc of docs) {
      try {
        const links = doc.getElementsByTagName('a');
        for (let i = 0; i < links.length; i += 1) {
          const a = links[i];
          const text = (a.innerText || a.textContent || '').trim();
          const href = a.getAttribute('href') || a.href || '';
          if (testFn(text, href, a)) return a;
        }
      } catch {
        // ignore
      }
    }
    return null;
  }

  function detectPageState() {
    const docs = collectDocs(window);
    let hasTimetable = false;
    let hasPassword = false;
    let hasLogout = false;

    for (const doc of docs) {
      if (docHasTimetable(doc)) hasTimetable = true;
      try {
        if (doc.querySelector('input[type="password"]')) hasPassword = true;
        const bodyText = doc.body ? (doc.body.innerText || '') : '';
        if (/退出|注销|安全退出|欢迎|同学|老师/.test(bodyText)) hasLogout = true;
      } catch {
        // ignore
      }
    }

    const isWebVPN = location.hostname === 'webvpn.sicau.edu.cn';
    const isPortal = isWebVPN && !/jiaowu/i.test(location.pathname) && !hasTimetable;

    const jiaowuLink = isPortal
      ? findLink(docs, (text, href) => /教务/.test(text) || /jiaowu/i.test(href))
      : null;

    const timetableLink = !hasTimetable
      ? findLink(docs, (text, href) => /(课表|我的课表|个人课表|kbcx|kbxx)/i.test(text + ' ' + href))
      : null;

    const loggedIn = hasLogout && !hasPassword;
    return { hasTimetable, hasPassword, loggedIn, isPortal, jiaowuLink, timetableLink };
  }

  let ui = null;
  let lastState = null;

  function setStatus(msg, tone = 'info') {
    if (!ui) return;
    ui.status.textContent = msg;
    ui.status.style.display = msg ? 'block' : 'none';
    if (tone === 'err') {
      ui.status.style.background = '#fbeae8';
      ui.status.style.color = '#a8322a';
    } else if (tone === 'ok') {
      ui.status.style.background = '#e1f2e7';
      ui.status.style.color = '#0a5c33';
    } else {
      ui.status.style.background = '#eef3ed';
      ui.status.style.color = '#3b4d42';
    }
  }

  function todayStamp() {
    const d = new Date();
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}${m}${day}`;
  }

  function downloadHtml() {
    const { html, frameCount } = collectFullHtml();
    if (!html || html.length < 200) {
      setStatus('页面内容过短，请先登录并打开课表页面', 'err');
      return;
    }
    const fileName = `sicau-timetable-${todayStamp()}.html`;
    const blob = new Blob([html], { type: 'text/html;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = fileName;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    setStatus(`已导出 ${fileName}（含 ${frameCount} 个子框架），上传到课表页即可`, 'ok');
  }

  function copyHtml() {
    const { html, frameCount } = collectFullHtml();
    if (!html || html.length < 200) {
      setStatus('页面内容过短，请先登录并打开课表页面', 'err');
      return;
    }
    if (typeof GM_setClipboard === 'function') {
      GM_setClipboard(html, 'text');
      setStatus(`已复制源码（${html.length} 字符，含 ${frameCount} 个子框架）`, 'ok');
      return;
    }
    if (navigator.clipboard) {
      navigator.clipboard.writeText(html).then(
        () => setStatus(`已复制源码（${html.length} 字符）`, 'ok'),
        () => setStatus('复制失败，请使用「导出课表 (.html)」', 'err'),
      );
      return;
    }
    setStatus('当前环境不支持剪贴板，请使用「导出课表 (.html)」', 'err');
  }

  function createWidget() {
    if (ui || !document.body) return;

    const host = document.createElement('div');
    host.id = 'sicau-timetable-html-helper';
    Object.assign(host.style, {
      position: 'fixed',
      right: '16px',
      bottom: '16px',
      zIndex: '2147483640',
      fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif',
      fontSize: '13px',
      lineHeight: '1.4',
      color: '#12201a',
    });

    const card = document.createElement('div');
    Object.assign(card.style, {
      background: '#ffffff',
      border: '1px solid #d7e3d9',
      borderRadius: '14px',
      boxShadow: '0 10px 28px rgba(10, 40, 22, 0.18)',
      padding: '10px 12px',
      width: '248px',
      display: 'flex',
      flexDirection: 'column',
      gap: '8px',
    });

    const header = document.createElement('div');
    Object.assign(header.style, {
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      gap: '8px',
    });

    const title = document.createElement('div');
    title.textContent = '川农课表 HTML 助手';
    Object.assign(title.style, {
      fontWeight: '700',
      fontSize: '13px',
      color: '#0e7a43',
    });

    const collapseBtn = document.createElement('button');
    collapseBtn.type = 'button';
    collapseBtn.textContent = '—';
    collapseBtn.title = '收起悬浮窗';
    Object.assign(collapseBtn.style, {
      border: '1px solid #dfe8df',
      background: '#f4f7f3',
      color: '#4a5a50',
      borderRadius: '7px',
      padding: '2px 8px',
      fontSize: '11.5px',
      cursor: 'pointer',
    });
    header.append(title, collapseBtn);

    const hint = document.createElement('div');
    Object.assign(hint.style, {
      fontSize: '12px',
      color: '#4a5a50',
    });

    const primaryBtn = document.createElement('button');
    primaryBtn.type = 'button';
    Object.assign(primaryBtn.style, {
      border: 'none',
      borderRadius: '10px',
      padding: '8px 10px',
      fontSize: '13px',
      fontWeight: '700',
      cursor: 'pointer',
      background: '#0e7a43',
      color: '#ffffff',
      width: '100%',
    });

    const secondaryRow = document.createElement('div');
    Object.assign(secondaryRow.style, {
      display: 'flex',
      gap: '6px',
    });

    const mkSecBtn = (text, onClick) => {
      const b = document.createElement('button');
      b.type = 'button';
      b.textContent = text;
      Object.assign(b.style, {
        flex: '1',
        border: '1px solid #dfe8df',
        background: '#f4f7f3',
        color: '#2b3b31',
        borderRadius: '8px',
        padding: '5px 6px',
        fontSize: '12px',
        fontWeight: '600',
        cursor: 'pointer',
      });
      b.addEventListener('click', onClick);
      return b;
    };

    const exportBtn = mkSecBtn('导出此页 (.html)', downloadHtml);
    const copyBtn = mkSecBtn('复制源码', copyHtml);
    secondaryRow.append(exportBtn, copyBtn);

    const status = document.createElement('div');
    Object.assign(status.style, {
      display: 'none',
      fontSize: '11.5px',
      padding: '6px 8px',
      borderRadius: '8px',
      wordBreak: 'break-word',
    });

    card.append(header, hint, primaryBtn, secondaryRow, status);

    const pill = document.createElement('button');
    pill.type = 'button';
    pill.textContent = '获取课表 HTML';
    Object.assign(pill.style, {
      display: 'none',
      border: '1px solid #0e7a43',
      background: '#0e7a43',
      color: '#ffffff',
      borderRadius: '999px',
      padding: '7px 14px',
      fontSize: '12.5px',
      fontWeight: '700',
      boxShadow: '0 6px 18px rgba(10, 40, 22, 0.22)',
      cursor: 'pointer',
    });

    const toggleCollapse = (collapsed) => {
      GM_setValue(COLLAPSED_KEY, collapsed);
      card.style.display = collapsed ? 'none' : 'flex';
      pill.style.display = collapsed ? 'inline-block' : 'none';
    };

    collapseBtn.addEventListener('click', () => toggleCollapse(true));
    pill.addEventListener('click', () => toggleCollapse(false));

    host.append(card, pill);
    document.body.appendChild(host);

    ui = { host, card, pill, hint, primaryBtn, exportBtn, copyBtn, status };

    if (GM_getValue(COLLAPSED_KEY, false)) {
      toggleCollapse(true);
    }
  }

  function refreshWidget() {
    createWidget();
    if (!ui) return;

    const st = detectPageState();
    lastState = st;

    if (st.hasTimetable) {
      ui.hint.textContent = '已检测到课表表格，可导出文件或复制源码';
      ui.primaryBtn.textContent = '导出课表 (.html)';
      ui.primaryBtn.style.background = '#0e7a43';
      ui.primaryBtn.onclick = downloadHtml;
      ui.exportBtn.style.display = 'none';
      ui.pill.textContent = '导出课表 (.html)';
      return;
    }

    ui.exportBtn.style.display = 'inline-block';

    if (st.isPortal && st.jiaowuLink) {
      ui.hint.textContent = 'WebVPN 门户页：请先进入教务系统';
      ui.primaryBtn.textContent = '进入教务系统';
      ui.primaryBtn.style.background = '#0e7a43';
      ui.primaryBtn.onclick = () => st.jiaowuLink.click();
      ui.pill.textContent = '课表 HTML 助手';
      return;
    }

    if (st.loggedIn && st.timetableLink) {
      ui.hint.textContent = '已登录教务系统，可跳转到个人课表页';
      ui.primaryBtn.textContent = '前往课表页';
      ui.primaryBtn.style.background = '#0e7a43';
      ui.primaryBtn.onclick = () => st.timetableLink.click();
      ui.pill.textContent = '课表 HTML 助手';
      return;
    }

    if (st.hasPassword || !st.loggedIn) {
      ui.hint.textContent = '请先登录并打开「个人课表」页';
      ui.primaryBtn.textContent = '导出此页 (.html)';
      ui.primaryBtn.style.background = '#4a5a50';
      ui.primaryBtn.onclick = downloadHtml;
      ui.pill.textContent = '获取课表 HTML';
      return;
    }

    ui.hint.textContent = '打开课表页后点击导出（支持含 iframe 页面）';
    ui.primaryBtn.textContent = '导出此页 (.html)';
    ui.primaryBtn.style.background = '#0e7a43';
    ui.primaryBtn.onclick = downloadHtml;
    ui.pill.textContent = '获取课表 HTML';
  }

  if (typeof GM_registerMenuCommand === 'function') {
    GM_registerMenuCommand('导出当前页课表 (.html)', downloadHtml);
    GM_registerMenuCommand('复制当前页 HTML 源码', copyHtml);
  }

  let timer = null;
  const scheduleRefresh = () => {
    if (timer) return;
    timer = setTimeout(() => {
      timer = null;
      refreshWidget();
    }, 400);
  };

  refreshWidget();
  const obs = new MutationObserver(scheduleRefresh);
  if (document.documentElement) {
    obs.observe(document.documentElement, { childList: true, subtree: true });
  }
  setInterval(() => {
    const cur = detectPageState();
    if (!lastState || cur.hasTimetable !== lastState.hasTimetable || cur.loggedIn !== lastState.loggedIn) {
      refreshWidget();
    }
  }, 1500);
})();
