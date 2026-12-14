// ==UserScript==
// @name         川农课表 HTML 获取助手 (SICAU Timetable)
// @namespace    https://github.com/z2pdwy/go-sicau-timetable
// @version      1.2.0
// @description  只复制或下载课表网格，供 TCB 导入。支持同源子框架。
// @author       z2pdwy & Antigravity
// @match        *://jiaowu.sicau.edu.cn/*
// @match        https://webvpn.sicau.edu.cn/*
// @noframes
// @run-at       document-idle
// @grant        GM_registerMenuCommand
// @grant        GM_setClipboard
// ==/UserScript==

(() => {
  'use strict';
  const period = /^(?:上午|下午|晚上|晚间|早晨|中午)?第?\d{1,4}(?:[-－~至、,，]\d{1,2})?节?$/;
  const compact = s => s.replace(/\s/g, '');
  const escape = s => s.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');

  function hidden(node) {
    if (node.hidden || node.getAttribute('aria-hidden') === 'true') return true;
    const style = node.ownerDocument.defaultView.getComputedStyle(node);
    return style.display === 'none' || style.visibility === 'hidden';
  }

  // 只生成文本和换行，不复制原节点、事件、URL 或表单值。
  function content(node) {
    if (node.nodeType === 3) return escape(node.nodeValue);
    if (node.nodeType !== 1 || hidden(node) ||
        /^(SCRIPT|STYLE|NOSCRIPT|TEMPLATE|INPUT|BUTTON|SELECT|TEXTAREA|IFRAME|OBJECT|SVG|TABLE)$/i.test(node.tagName)) return '';
    if (node.tagName === 'BR' || node.tagName === 'HR') return '<br>';
    const text = Array.from(node.childNodes, content).join('');
    return /^(DIV|P|LI|H[1-6])$/.test(node.tagName) ? text + '<br>' : text;
  }

  function serializeCell(cell) {
    const span = (cell.rowSpan > 1 ? ' rowspan="' + cell.rowSpan + '"' : '') +
                 (cell.colSpan > 1 ? ' colspan="' + cell.colSpan + '"' : '');
    return '<td' + span + '>' + content(cell).trim() + '</td>';
  }

  function extract(doc) {
    const tables = [];
    let days = [];
    for (const table of doc.querySelectorAll('table')) {
      let ancestor = table;
      while (ancestor && !hidden(ancestor)) ancestor = ancestor.parentElement;
      if (ancestor) continue;
      const rows = [];
      let header = false;
      let occupied = [];
      for (const row of table.rows) {
        if (hidden(row) || hidden(row.parentElement)) continue;
        const cells = [...row.cells];
        if (!cells.length || cells.length > 10 || row.querySelector('table')) continue;
        const labels = cells.map(c => compact(c.textContent));
        const found = labels.map(s => /^(?:星期|周)([一二三四五六日天])|^([一二三四五六日天])$/.exec(s))
          .map(m => m ? (m[1] || m[2]).replace('天','日') : '').filter(Boolean);
        if (found.length >= 5 && new Set(found).size === found.length) {
          if (rows.length && days.join('') !== found.join('')) break;
          days = found;
          header = true;
          continue;
        }
        if (!days.length) continue;
        // 续表可能省略时段列和星期行。
        const index = labels.findIndex((s,i) => i < 3 && period.test(s));
        if (index < 0 || (!header && !labels[index].includes('节'))) continue;
        const data = cells.slice(index + 1);
        const width = data.reduce((n,c) => n + c.colSpan,0);
        // 只允许由上方跨行课程占据的列缺席。
        if (width + occupied.length !== days.length) continue;
        occupied = occupied.map(n => n - 1).filter(n => n > 0);
        for (const cell of data) {
          if (cell.rowSpan > 1) occupied.push(...Array(cell.colSpan).fill(cell.rowSpan - 1));
        }
        rows.push('<tr><td>' + escape(labels[index]) + '</td>' + data.map(serializeCell).join('') + '</tr>');
      }
      if (!rows.length) continue;
      const heading = '<tr><td>节次</td>' + days.map(d => '<td>星期' + d + '</td>').join('') + '</tr>';
      tables.push('<table>' + heading + rows.join('') + '</table>');
    }
    return tables;
  }

  function collect(win, out = new Set()) {
    let doc;
    try { doc = win.document; } catch { return out; }
    if (!doc) return out;
    if (!doc.querySelector('input[type=password]')) {
      for (const html of extract(doc)) out.add(html);
    }
    for (let i = 0; i < win.frames.length; i++) collect(win.frames[i],out);
    return out;
  }

  async function run(copy) {
    const tables = [...collect(window)];
    if (!tables.length) {
      alert('未识别到课表，请先打开个人课表并等待加载完成。');
      return;
    }
    const html = '<!doctype html><meta charset="utf-8">' + tables.join('\n');
    if (copy) {
      try {
        if (typeof GM_setClipboard === 'function') await GM_setClipboard(html, 'text');
        else await navigator.clipboard.writeText(html);
        alert('已复制课表，可粘贴到 TCB 导入。');
        return;
      } catch {
        alert('剪贴板不可用，将下载课表文件。');
      }
    }
    downloadHtml(html);
  }

  function downloadHtml(html) {
    const a = document.createElement('a');
    a.href = URL.createObjectURL(new Blob([html], {type:'text/html;charset=utf-8'}));
    a.download = 'sicau-timetable.html';
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 5000);
  }

  // 控制台模式直接提取一次。
  if (typeof GM_registerMenuCommand !== 'function') return run(true);

  const bar = document.createElement('div');
  bar.style.cssText = 'position:fixed;right:16px;bottom:16px;z-index:2147483640;display:flex;gap:5px';
  for (const [label,copy] of [['复制课表',true],['下载课表',false]]) {
    const action = () => run(copy);
    GM_registerMenuCommand(label, action);
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = label;
    button.style.cssText = 'background:#08704b;color:white;border:none;border-radius:6px;padding:8px 12px;cursor:pointer';
    button.onclick = action;
    bar.append(button);
  }
  document.body.append(bar);
})();
