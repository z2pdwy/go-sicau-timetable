(() => {
  'use strict';

  const PALETTE = [
    { bg: '#DCEFE3', fg: '#0B5C33', darkBg: '#1C3B2A', darkFg: '#9BE3B9' },
    { bg: '#FBE7D3', fg: '#8A4B12', darkBg: '#3B2A19', darkFg: '#F0C48F' },
    { bg: '#E4E3F7', fg: '#3E3A99', darkBg: '#2A2745', darkFg: '#C2BEF5' },
    { bg: '#FADDE3', fg: '#9A2F47', darkBg: '#3D1F27', darkFg: '#F3A8B8' },
    { bg: '#D9EEF4', fg: '#155B70', darkBg: '#16323B', darkFg: '#9BD8E8' },
    { bg: '#F3ECD3', fg: '#6E5A16', darkBg: '#37301A', darkFg: '#E6D79B' },
    { bg: '#E2EFD8', fg: '#3D6417', darkBg: '#26361B', darkFg: '#BCE29A' },
  ];

  const WEEKDAYS = ['一', '二', '三', '四', '五', '六', '日'];
  const WEEKDAYS_FULL = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];


  const $ = (id) => document.getElementById(id);

  const state = {
    data: null,
    periods: [],
    periodGroups: [],
    selectedWeek: 1,
    currentWeek: 1,
    selectedDay: todayDayIndex(),
    mobileView: 'week', // 'week' | 'day'
    showNonCurrent: true,
    theme: 'light',
    pendingImport: null,
  };

  function initTheme() {
    const saved = localStorage.getItem('tcb_theme');
    const theme = saved === 'dark' || saved === 'light'
      ? saved
      : (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
    applyTheme(theme);
    return theme;
  }

  function applyTheme(theme) {
    state.theme = theme;
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('tcb_theme', theme);
    const sun = $('icon-sun');
    const moon = $('icon-moon');
    if (sun && moon) {
      sun.classList.toggle('hidden', theme !== 'dark');
      moon.classList.toggle('hidden', theme === 'dark');
    }
  }

  function courseColor(index) {
    const c = PALETTE[Math.abs(index || 0) % PALETTE.length];
    return state.theme === 'dark' ? { bg: c.darkBg, fg: c.darkFg } : { bg: c.bg, fg: c.fg };
  }

  function parseISODate(str) {
    const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec((str || '').trim());
    if (!m) return new Date();
    return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
  }

  function mondayOf(d) {
    const x = new Date(d.getFullYear(), d.getMonth(), d.getDate());
    const wd = (x.getDay() + 6) % 7;
    x.setDate(x.getDate() - wd);
    return x;
  }

  function addDays(d, n) {
    const x = new Date(d.getFullYear(), d.getMonth(), d.getDate());
    x.setDate(x.getDate() + n);
    return x;
  }

  function formatMD(d) {
    return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  }

  function formatCN(d) {
    return `${d.getMonth() + 1}月${d.getDate()}日`;
  }

  function isSameDay(a, b) {
    return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
  }

  function todayDayIndex() {
    return ((new Date().getDay() + 6) % 7) + 1;
  }

  function computeWeekNumber(termStart, totalWeeks, date = new Date()) {
    const start = mondayOf(parseISODate(termStart));
    const cur = mondayOf(date);
    const diffDays = Math.round((cur.getTime() - start.getTime()) / (24 * 60 * 60 * 1000));
    const raw = Math.floor(diffDays / 7) + 1;
    if (raw < 1) return 1;
    if (raw > totalWeeks) return totalWeeks;
    return raw;
  }

  function weekDates(termStart, week) {
    const base = addDays(mondayOf(parseISODate(termStart)), (week - 1) * 7);
    return Array.from({ length: 7 }, (_, i) => addDays(base, i));
  }

  function toMinutes(hhmm) {
    const [h, m] = hhmm.split(':').map(Number);
    return h * 60 + m;
  }

  function periodByIndex(idx) {
    const list = state.periods;
    const safe = Math.min(Math.max(idx, 1), list.length);
    return list[safe - 1];
  }

  function periodGroupIndex(period) {
    return state.periodGroups.findIndex((g) => period >= g.from && period <= g.to);
  }

  function mergeEntries(entries) {
    const groups = new Map();
    for (const entry of entries) {
      const key = `${entry.course.id}#${entry.slot.day}`;
      if (!groups.has(key)) groups.set(key, []);
      groups.get(key).push(entry);
    }
    const merged = [];
    for (const list of groups.values()) {
      list.sort((a, b) => a.slot.start - b.slot.start);
      let cur = { course: list[0].course, slot: { ...list[0].slot } };
      for (let i = 1; i < list.length; i++) {
        const next = list[i];
        const adjacent = next.slot.start <= cur.slot.end + 1;
        const sameGroup = periodGroupIndex(next.slot.start) === periodGroupIndex(cur.slot.end);
        const sameRoom = (next.slot.room || '') === (cur.slot.room || '');
        if (adjacent && sameGroup && sameRoom) {
          cur = { course: cur.course, slot: { ...cur.slot, end: Math.max(cur.slot.end, next.slot.end) } };
          continue;
        }
        merged.push(cur);
        cur = { course: next.course, slot: { ...next.slot } };
      }
      merged.push(cur);
    }
    return merged.sort((a, b) => a.slot.day - b.slot.day || a.slot.start - b.slot.start);
  }

  function formatWeeksLabel(weeks) {
    if (!weeks || !weeks.length) return '全学期';
    const sorted = [...new Set(weeks)].sort((a, b) => a - b);
    const runs = [];
    let first = sorted[0], count = 1, step = 0;
    for (let i = 1; i < sorted.length; i++) {
      const d = sorted[i] - sorted[i - 1];
      if (step === 0 && (d === 1 || d === 2)) { step = d; count++; continue; }
      if (d === step) { count++; continue; }
      runs.push({ first, step: step || 1, count });
      first = sorted[i]; count = 1; step = 0;
    }
    runs.push({ first, step: step || 1, count });
    return runs.map((r) => {
      const last = r.first + (r.count - 1) * r.step;
      if (r.count === 1) return `${r.first}`;
      if (r.step === 2) return `${r.first}-${last} ${r.first % 2 ? '单' : '双'}周`;
      return `${r.first}-${last}`;
    }).join('、') + '周';
  }

  function escapeHtml(str) {
    return String(str || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function showToast(msg) {
    const el = $('toast');
    el.textContent = msg;
    el.classList.remove('hidden');
    clearTimeout(showToast._timer);
    showToast._timer = setTimeout(() => el.classList.add('hidden'), 2600);
  }

  async function api(url) {
    const resp = await fetch(url);
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok && !data.message) {
      throw new Error(`HTTP ${resp.status}`);
    }
    return { ok: resp.ok, data };
  }

  const STORAGE_KEY = 'tcb_timetable_v1';

  function loadLocalData(defaults) {
    const base = {
      termName: (defaults && defaults.termName) || '2026-2027 学年第一学期',
      termStart: (defaults && defaults.termStart) || '2026-09-07',
      totalWeeks: (defaults && defaults.totalWeeks) || 20,
      campus: (defaults && defaults.campus) || '成都',
      courses: Array.isArray(defaults && defaults.courses) ? defaults.courses : [],
      updatedAt: (defaults && defaults.updatedAt) || Date.now(),
    };
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) return base;
      const parsed = JSON.parse(raw);
      if (!parsed || typeof parsed !== 'object') return base;
      const weeks = Number(parsed.totalWeeks);
      return {
        termName: typeof parsed.termName === 'string' && parsed.termName.trim() ? parsed.termName.trim() : base.termName,
        termStart: /^\d{4}-\d{2}-\d{2}$/.test(parsed.termStart || '') ? parsed.termStart : base.termStart,
        totalWeeks: weeks >= 1 && weeks <= 30 ? weeks : base.totalWeeks,
        campus: typeof parsed.campus === 'string' && parsed.campus.trim() ? parsed.campus.trim() : base.campus,
        courses: Array.isArray(parsed.courses) ? parsed.courses : base.courses,
        updatedAt: parsed.updatedAt || base.updatedAt,
      };
    } catch {
      return base;
    }
  }

  function saveLocalData(data) {
    const payload = { ...data, updatedAt: Date.now() };
    state.data = payload;
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(payload));
    } catch {
      showToast('浏览器本地存储空间不足，保存失败');
    }
  }

  async function loadTimetable(resetWeek = false) {
    const { data } = await api('./api/timetable');
    state.data = loadLocalData(data.data);
    state.periods = data.periods || [];
    state.periodGroups = data.periodGroups || [];
    state.currentWeek = computeWeekNumber(state.data.termStart, state.data.totalWeeks);
    if (resetWeek || state.selectedWeek > state.data.totalWeeks || state.selectedWeek < 1) {
      state.selectedWeek = state.currentWeek;
    }
    renderAll();
  }

  function renderWeekSelectors() {
    const total = state.data.totalWeeks || 20;
    const buildOpts = (sel) => {
      sel.innerHTML = '';
      for (let w = 1; w <= total; w++) {
        const opt = document.createElement('option');
        opt.value = String(w);
        opt.textContent = w === state.currentWeek ? `第 ${w} 周 (本周)` : `第 ${w} 周`;
        if (w === state.selectedWeek) opt.selected = true;
        sel.appendChild(opt);
      }
    };
    buildOpts($('week-select'));
    buildOpts($('week-select-m'));

    const notCur = state.selectedWeek !== state.currentWeek;
    $('btn-today-week').classList.toggle('hidden', !notCur);
    $('btn-today-week-m').classList.toggle('hidden', !notCur);
  }

  function renderHeaderAndStatus() {
    const d = state.data;
    $('term-badge-text').textContent = `${d.termName} · ${d.campus}校区`;
    renderWeekSelectors();

    $('btn-toggle-ghost').setAttribute('aria-pressed', String(state.showNonCurrent));
    $('btn-toggle-ghost-m').setAttribute('aria-pressed', String(state.showNonCurrent));

    const now = new Date();
    const courses = d.courses || [];
    const activeWeekCount = mergeEntries(
      courses.flatMap((c) => c.slots.filter((s) => s.weeks.includes(state.selectedWeek)).map((s) => ({ course: c, slot: s })))
    ).length;

    $('status-summary').textContent =
      `第 ${state.selectedWeek} 周 · 共 ${courses.length} 门课（本周 ${activeWeekCount} 节次块） · 今天 ${formatCN(now)} ${WEEKDAYS_FULL[todayDayIndex() - 1]}`;

    // Live class status for today
    const todayEntries = mergeEntries(
      courses.flatMap((c) =>
        c.slots
          .filter((s) => s.day === todayDayIndex() && s.weeks.includes(state.currentWeek))
          .map((s) => ({ course: c, slot: s }))
      )
    );
    const nowMin = now.getHours() * 60 + now.getMinutes();
    const cur = todayEntries.find((e) => {
      const s = toMinutes(periodByIndex(e.slot.start).start);
      const t = toMinutes(periodByIndex(e.slot.end).end);
      return nowMin >= s && nowMin < t;
    });
    const next = todayEntries.find((e) => toMinutes(periodByIndex(e.slot.start).start) > nowMin);

    let liveText = '';
    if (!courses.length) liveText = '';
    else if (cur) {
      const left = toMinutes(periodByIndex(cur.slot.end).end) - nowMin;
      liveText = `正在上：${cur.course.name}（还有 ${left} 分钟下课）`;
    } else if (next) {
      const wait = toMinutes(periodByIndex(next.slot.start).start) - nowMin;
      const room = next.slot.room || next.course.room || '';
      liveText = `下一节：${next.course.name}${room ? ' @ ' + room : ''}（${wait} 分钟后）`;
    } else if (todayEntries.length) {
      liveText = '今日课程已全部结束';
    } else {
      liveText = '今天没课';
    }
    $('status-live').textContent = liveText;
  }

  function layoutDayBlocks(blocks) {
    // Assign horizontal sub-columns when two active blocks overlap in time on the same day.
    const sorted = [...blocks].sort((a, b) => a.slot.start - b.slot.start || (b.slot.end - b.slot.start) - (a.slot.end - a.slot.start));
    const clusters = [];
    for (const item of sorted) {
      let placed = false;
      for (const cl of clusters) {
        if (cl.some((x) => x.slot.start <= item.slot.end && item.slot.start <= x.slot.end)) {
          cl.push(item);
          placed = true;
          break;
        }
      }
      if (!placed) clusters.push([item]);
    }

    const laidOut = [];
    for (const cl of clusters) {
      const cols = [];
      for (const item of cl) {
        let colIdx = cols.findIndex((lastEnd) => lastEnd < item.slot.start);
        if (colIdx < 0) {
          colIdx = cols.length;
          cols.push(item.slot.end);
        } else {
          cols[colIdx] = item.slot.end;
        }
        item._col = colIdx;
      }
      const totalCols = cols.length;
      for (const item of cl) {
        laidOut.push({ ...item, _totalCols: totalCols });
      }
    }
    return laidOut;
  }

  function renderWeekGrid() {
    const dates = weekDates(state.data.termStart, state.selectedWeek);
    const today = new Date();
    const header = $('grid-header');
    header.innerHTML = `<div class="grid-corner">${dates[0].getMonth() + 1}月</div>`;

    dates.forEach((d, idx) => {
      const col = document.createElement('div');
      col.className = 'day-col-header' + (isSameDay(d, today) ? ' is-today' : '');
      col.innerHTML = `<span class="day-name">周${WEEKDAYS[idx]}</span><span class="day-date">${formatMD(d)}</span>`;
      header.appendChild(col);
    });

    const rail = $('time-rail');
    rail.innerHTML = '';
    state.periods.forEach((p) => {
      const cell = document.createElement('div');
      const isBreak = p.index === 4 || p.index === 8;
      cell.className = 'period-cell' + (isBreak ? ' session-break' : '');
      cell.innerHTML = `<span class="period-idx">${p.index}</span><span class="period-time">${p.start}</span>`;
      rail.appendChild(cell);
    });

    const canvas = $('days-canvas');
    canvas.innerHTML = '';

    const bgRows = document.createElement('div');
    bgRows.className = 'grid-bg-rows';
    for (let i = 1; i <= 10; i++) {
      const r = document.createElement('div');
      r.className = 'grid-bg-row' + (i === 4 || i === 8 ? ' session-break' : '');
      bgRows.appendChild(r);
    }
    canvas.appendChild(bgRows);

    const bgCols = document.createElement('div');
    bgCols.className = 'grid-bg-cols';
    dates.forEach((d) => {
      const c = document.createElement('div');
      c.className = 'grid-bg-col' + (isSameDay(d, today) ? ' is-today' : '');
      bgCols.appendChild(c);
    });
    canvas.appendChild(bgCols);

    // Current time indicator line when viewing current week
    if (state.selectedWeek === state.currentWeek && state.periods.length >= 10) {
      const nowMin = today.getHours() * 60 + today.getMinutes();
      const dayIdx = todayDayIndex();
      let fracPeriod = -1;
      for (const p of state.periods) {
        const s = toMinutes(p.start);
        const e = toMinutes(p.end);
        if (nowMin >= s && nowMin <= e) {
          fracPeriod = (p.index - 1) + (nowMin - s) / (e - s);
          break;
        }
        if (nowMin < s && p.index > 1) {
          const prevE = toMinutes(state.periods[p.index - 2].end);
          if (nowMin > prevE) {
            fracPeriod = p.index - 1;
            break;
          }
        }
      }
      if (fracPeriod >= 0) {
        const line = document.createElement('div');
        line.className = 'now-line';
        line.style.top = `${(fracPeriod / 10) * 100}%`;
        line.style.left = `${((dayIdx - 1) / 7) * 100}%`;
        line.style.width = `${100 / 7}%`;
        canvas.appendChild(line);
      }
    }

    const courses = state.data.courses || [];
    const activeRaw = [];
    const ghostRaw = [];

    for (const course of courses) {
      for (const slot of course.slots) {
        if (slot.weeks.includes(state.selectedWeek)) {
          activeRaw.push({ course, slot, isCurrent: true });
        } else if (state.showNonCurrent) {
          ghostRaw.push({ course, slot, isCurrent: false });
        }
      }
    }

    const activeMerged = mergeEntries(activeRaw).map((x) => ({ ...x, isCurrent: true }));
    const occupiedKeys = new Set();
    for (const a of activeMerged) {
      for (let p = a.slot.start; p <= a.slot.end; p++) {
        occupiedKeys.add(`${a.slot.day}-${p}`);
      }
    }
    const ghostMerged = mergeEntries(ghostRaw)
      .filter((g) => {
        for (let p = g.slot.start; p <= g.slot.end; p++) {
          if (occupiedKeys.has(`${g.slot.day}-${p}`)) return false;
        }
        return true;
      })
      .map((x) => ({ ...x, isCurrent: false }));

    const renderList = (items, allowSplit) => {
      const byDay = new Map();
      for (const item of items) {
        if (!byDay.has(item.slot.day)) byDay.set(item.slot.day, []);
        byDay.get(item.slot.day).push(item);
      }
      for (const [day, list] of byDay.entries()) {
        const placed = allowSplit ? layoutDayBlocks(list) : list.map((x) => ({ ...x, _col: 0, _totalCols: 1 }));
        for (const item of placed) {
          const { course, slot, isCurrent, _col, _totalCols } = item;
          const start = Math.min(Math.max(slot.start, 1), 10);
          const end = Math.min(Math.max(slot.end, start), 10);
          const span = end - start + 1;

          const colWidthPct = 100 / 7;
          const subWidthPct = colWidthPct / _totalCols;
          const leftPct = (day - 1) * colWidthPct + _col * subWidthPct;

          const block = document.createElement('button');
          block.type = 'button';
          block.className = 'course-block' + (isCurrent ? '' : ' is-ghost');
          block.style.top = `calc(${((start - 1) / 10) * 100}% + 2px)`;
          block.style.height = `calc(${(span / 10) * 100}% - 4px)`;
          block.style.left = `calc(${leftPct}% + 2px)`;
          block.style.width = `calc(${subWidthPct}% - 4px)`;

          if (isCurrent) {
            const c = courseColor(course.colorIndex);
            block.style.background = c.bg;
            block.style.color = c.fg;
          }

          const room = slot.room || course.room || '';
          const teacher = course.teacher || '';
          let html = '';
          if (!isCurrent) {
            html += `<span class="course-block-tag">[非本周]</span>`;
          }
          html += `<span class="course-block-name">${escapeHtml(course.name)}</span>`;
          if (room) html += `<span class="course-block-meta">@${escapeHtml(room)}</span>`;
          if (teacher && span > 1) html += `<span class="course-block-meta">${escapeHtml(teacher)}</span>`;
          block.innerHTML = html;
          block.addEventListener('click', () => openCourseModal(course, slot, isCurrent));
          canvas.appendChild(block);
        }
      }
    };

    renderList(ghostMerged, false);
    renderList(activeMerged, true);
  }

  function renderDayView() {
    const dates = weekDates(state.data.termStart, state.selectedWeek);
    const courses = state.data.courses || [];
    const pills = $('day-pills');
    pills.innerHTML = '';

    for (let d = 1; d <= 7; d++) {
      const hasClass = courses.some((c) => c.slots.some((s) => s.day === d && s.weeks.includes(state.selectedWeek)));
      const pill = document.createElement('button');
      pill.type = 'button';
      pill.className = 'day-pill' + (state.selectedDay === d ? ' active' : '');
      pill.innerHTML = `
        <span class="day-pill-wd">${WEEKDAYS[d - 1]}</span>
        <span class="day-pill-dt">${formatMD(dates[d - 1])}</span>
        <span class="day-pill-dot${hasClass ? '' : ' empty'}"></span>
      `;
      pill.addEventListener('click', () => {
        state.selectedDay = d;
        renderDayView();
      });
      pills.appendChild(pill);
    }

    const active = mergeEntries(
      courses.flatMap((c) =>
        c.slots
          .filter((s) => s.day === state.selectedDay && s.weeks.includes(state.selectedWeek))
          .map((s) => ({ course: c, slot: s }))
      )
    ).map((x) => ({ ...x, isCurrent: true }));

    const ghost = state.showNonCurrent
      ? mergeEntries(
          courses.flatMap((c) =>
            c.slots
              .filter((s) => s.day === state.selectedDay && !s.weeks.includes(state.selectedWeek))
              .map((s) => ({ course: c, slot: s }))
          )
        ).map((x) => ({ ...x, isCurrent: false }))
      : [];

    const combined = [...active, ...ghost].sort((a, b) => a.slot.start - b.slot.start);
    const agenda = $('day-agenda');
    agenda.innerHTML = '';

    if (!combined.length) {
      agenda.innerHTML = `<div class="agenda-empty">${WEEKDAYS_FULL[state.selectedDay - 1]}没有课程安排，好好休息吧。</div>`;
      return;
    }

    for (const item of combined) {
      const { course, slot, isCurrent } = item;
      const pStart = periodByIndex(slot.start);
      const pEnd = periodByIndex(slot.end);
      const c = courseColor(course.colorIndex);
      const room = slot.room || course.room || '待定教室';

      const card = document.createElement('div');
      card.className = 'agenda-card' + (isCurrent ? '' : ' is-ghost');
      card.innerHTML = `
        <div class="agenda-bar" style="background:${isCurrent ? c.fg : 'var(--ghost-fg)'}"></div>
        <div class="agenda-time-col">
          <div class="agenda-period">第 ${slot.start}${slot.end > slot.start ? '-' + slot.end : ''} 节</div>
          <div class="agenda-clock">${pStart.start}-${pEnd.end}</div>
        </div>
        <div class="agenda-info">
          <div class="agenda-name">${isCurrent ? '' : '<span style="opacity:.7">[非本周] </span>'}${escapeHtml(course.name)}</div>
          <div class="agenda-meta">
            <span>教室：${escapeHtml(room)}</span>
            ${course.teacher ? `<span>教师：${escapeHtml(course.teacher)}</span>` : ''}
            <span>${escapeHtml(formatWeeksLabel(slot.weeks))}</span>
          </div>
        </div>
      `;
      card.addEventListener('click', () => openCourseModal(course, slot, isCurrent));
      agenda.appendChild(card);
    }
  }

  function renderAll() {
    if (!state.data) return;
    renderHeaderAndStatus();

    const isEmpty = !(state.data.courses && state.data.courses.length);
    $('empty-state').classList.toggle('hidden', !isEmpty);

    const isMobile = window.innerWidth < 768;
    const showDay = !isEmpty && isMobile && state.mobileView === 'day';
    const showWeek = !isEmpty && !showDay;

    $('week-view').classList.toggle('hidden', !showWeek);
    $('day-view').classList.toggle('hidden', !showDay);

    if (showWeek) renderWeekGrid();
    if (showDay) renderDayView();
  }

  function openModal(id) {
    $(id).classList.remove('hidden');
  }

  function closeModal(id) {
    if (id === 'modal-import') {
      endImport();
      $('html-textarea').value = '';
      state.pendingImport = null;
    }
    $(id).classList.add('hidden');
  }

  function openCourseModal(course, slot, isCurrent) {
    const c = courseColor(course.colorIndex);
    const badge = $('course-modal-badge');
    badge.textContent = isCurrent ? `第 ${state.selectedWeek} 周有课` : `第 ${state.selectedWeek} 周不上`;
    badge.style.background = isCurrent ? c.bg : 'var(--ghost-bg)';
    badge.style.color = isCurrent ? c.fg : 'var(--ghost-fg)';

    $('course-modal-title').textContent = course.name;

    const pStart = periodByIndex(slot.start);
    const pEnd = periodByIndex(slot.end);
    const room = slot.room || course.room || '未填写';
    const slotsHtml = (course.slots || []).map((s) => {
      const ps = periodByIndex(s.start);
      const pe = periodByIndex(s.end);
      return `
        <div class="slot-chip">
          <span>${WEEKDAYS_FULL[s.day - 1]} 第 ${s.start}${s.end > s.start ? '-' + s.end : ''} 节（${ps.start}-${pe.end}）</span>
          <span>${escapeHtml(s.room || course.room || '')} · ${escapeHtml(formatWeeksLabel(s.weeks))}</span>
        </div>
      `;
    }).join('');

    $('course-modal-body').innerHTML = `
      <div class="detail-kv-list">
        <div class="detail-kv"><span class="detail-k">当前时段</span><span class="detail-v">${WEEKDAYS_FULL[slot.day - 1]} 第 ${slot.start}${slot.end > slot.start ? '-' + slot.end : ''} 节（${pStart.start}-${pEnd.end}）</span></div>
        <div class="detail-kv"><span class="detail-k">上课教室</span><span class="detail-v">${escapeHtml(room)}</span></div>
        <div class="detail-kv"><span class="detail-k">任课教师</span><span class="detail-v">${escapeHtml(course.teacher || '未填写')}</span></div>
        <div class="detail-kv"><span class="detail-k">上课周次</span><span class="detail-v">${escapeHtml(formatWeeksLabel(slot.weeks))}</span></div>
      </div>
      <div>
        <div class="slot-list-title">该课程全部时段（共 ${course.slots.length} 个）</div>
        ${slotsHtml}
      </div>
    `;
    openModal('modal-course');
  }

  function resetImportModal() {
    state.pendingImport = null;
    $('import-form-panel').classList.remove('hidden');
    $('import-preview-panel').classList.add('hidden');
    hideFeedback();
  }

  function showFeedback(res) {
    const box = $('import-feedback');
    box.className = 'feedback ' + (res.ok ? 'info' : 'error');
    const stepsHtml = (res.steps && res.steps.length)
      ? `<ul class="step-list">${res.steps.map((s) => `<li>${s.ok ? '✓' : '✗'} ${escapeHtml(s.title)}：${escapeHtml(s.detail)}</li>`).join('')}</ul>`
      : '';
    box.innerHTML = `<div>${escapeHtml(res.message || '操作失败')}</div>${stepsHtml}`;
    box.classList.remove('hidden');
  }

  function hideFeedback() {
    $('import-feedback').classList.add('hidden');
  }

  function showImportPreview(res) {
    if (!res.ok) {
      showFeedback(res);
      return;
    }
    hideFeedback();
    state.pendingImport = res;
    $('import-form-panel').classList.add('hidden');
    $('import-preview-panel').classList.remove('hidden');

    $('preview-title').textContent = `解析成功：共 ${res.courses.length} 门课程`;
    const skipNote = res.bookingSkipped > 0 ? ` · 已自动过滤 ${res.bookingSkipped} 条教室借用记录` : '';
    $('preview-meta').textContent = `包含 ${res.slotCount} 个课程时段${skipNote}`;

    const campusBadge = $('preview-campus-badge');
    if (res.campus) {
      campusBadge.textContent = `识别校区：${res.campus}`;
      campusBadge.classList.remove('hidden');
    } else {
      campusBadge.classList.add('hidden');
    }

    const list = $('preview-list');
    list.innerHTML = res.courses.map((c) => {
      const slotDesc = c.slots.map((s) => `${WEEKDAYS_FULL[s.day - 1]} ${s.start}-${s.end}节 (${formatWeeksLabel(s.weeks)})`).join('；');
      return `
        <div class="preview-item">
          <div class="preview-item-title">${escapeHtml(c.name)}</div>
          <div class="preview-item-sub">${escapeHtml([c.teacher, c.room, slotDesc].filter(Boolean).join(' · '))}</div>
        </div>
      `;
    }).join('');
  }

  let parserDownload;
  let activeImport;

  function loadParser() {
    if (!parserDownload) {
      parserDownload = fetch('./parser.wasm', { signal: AbortSignal.timeout?.(60000) })
        .then(response => {
          if (!response.ok) throw new Error();
          return response.arrayBuffer();
        })
        .catch(() => {
          parserDownload = null;
          throw new Error('本地解析器加载失败，请检查网络后重试。课表未上传。');
        });
    }
    return parserDownload;
  }

  // One worker per preview. Termination releases Go memory and raw input.
  function parseLocally(wasm, bytes, signal) {
    return new Promise((resolve, reject) => {
      const worker = new Worker('./parser-worker.js');
      const timer = setTimeout(() => finish(null), 30000);
      function finish(result) {
        clearTimeout(timer);
        worker.terminate();
        if (result) resolve(result);
        else reject(new Error('本地解析失败，请检查课表格式或更新浏览器。课表未上传。'));
      }
      signal.addEventListener('abort', () => finish(null), { once: true });
      worker.onmessage = event => finish(event.data);
      worker.onerror = () => finish(null);
      worker.postMessage({ wasm, bytes }, [bytes.buffer]);
    });
  }

  async function previewLocal(input) {
    if (activeImport) return;
    if (typeof WebAssembly === 'undefined' || typeof Worker === 'undefined') {
      showFeedback({ ok: false, message: '当前浏览器不支持本地解析，请使用新版浏览器。课表未上传。' });
      return;
    }
    const job = new AbortController();
    activeImport = job;
    const btn = $('btn-parse-html');
    btn.disabled = true;
    hideFeedback();
    try {
      const source = typeof input === 'string' ? new Blob([input]) : input;
      if (!source.size) throw new Error('请先粘贴课表或选择文件。');
      if (source.size > 10 * 1024 * 1024) throw new Error('请选择不超过 10 MB 的课表文件或缩短粘贴内容。');
      btn.textContent = '加载本地解析器…';
      const wasm = await loadParser();
      const bytes = new Uint8Array(await source.arrayBuffer());
      if (job.signal.aborted) return;
      btn.textContent = '本地解析中…';
      const result = await parseLocally(wasm, bytes, job.signal);
      if (!job.signal.aborted) showImportPreview(result);
    } catch (err) {
      if (!job.signal.aborted) showFeedback({ ok: false, message: err.message });
    } finally {
      if (activeImport === job) endImport();
    }
  }

  function endImport() {
    activeImport?.abort();
    activeImport = null;
    $('btn-parse-html').disabled = false;
    $('btn-parse-html').textContent = '本地解析并预览';
  }

  function bindEvents() {
    const code = $('grab-script-code');
    const helper = code.closest('details');
    const copyButton = $('btn-copy-script');
    copyButton.disabled = true;
    helper.addEventListener('toggle', async () => {
      if (!helper.open || !copyButton.disabled || code.dataset.loading) return;
      code.dataset.loading = '1';
      code.textContent = '正在加载提取脚本…';
      try {
        const response = await fetch('./sicau-timetable-importer.user.js');
        const script = await response.text();
        if (!response.ok || !script.startsWith('// ==UserScript==')) throw new Error();
        code.textContent = script;
        copyButton.disabled = false;
      } catch {
        code.textContent = '加载失败，请收起后重新打开。';
      } finally {
        delete code.dataset.loading;
      }
    });

    $('btn-theme').addEventListener('click', () => {
      applyTheme(state.theme === 'dark' ? 'light' : 'dark');
      renderAll();
    });

    const stepWeek = (delta) => {
      const total = state.data.totalWeeks || 20;
      const next = Math.min(Math.max(state.selectedWeek + delta, 1), total);
      if (next !== state.selectedWeek) {
        state.selectedWeek = next;
        renderAll();
      }
    };
    $('btn-prev-week').addEventListener('click', () => stepWeek(-1));
    $('btn-next-week').addEventListener('click', () => stepWeek(1));
    $('btn-prev-week-m').addEventListener('click', () => stepWeek(-1));
    $('btn-next-week-m').addEventListener('click', () => stepWeek(1));

    const onSelectWeek = (e) => {
      state.selectedWeek = Number(e.target.value) || 1;
      renderAll();
    };
    $('week-select').addEventListener('change', onSelectWeek);
    $('week-select-m').addEventListener('change', onSelectWeek);

    const jumpToday = () => {
      state.selectedWeek = state.currentWeek;
      state.selectedDay = todayDayIndex();
      renderAll();
    };
    $('btn-today-week').addEventListener('click', jumpToday);
    $('btn-today-week-m').addEventListener('click', jumpToday);

    const toggleGhost = () => {
      state.showNonCurrent = !state.showNonCurrent;
      renderAll();
    };
    $('btn-toggle-ghost').addEventListener('click', toggleGhost);
    $('btn-toggle-ghost-m').addEventListener('click', toggleGhost);

    $('seg-week').addEventListener('click', () => {
      state.mobileView = 'week';
      $('seg-week').classList.add('active');
      $('seg-week').setAttribute('aria-selected', 'true');
      $('seg-day').classList.remove('active');
      $('seg-day').setAttribute('aria-selected', 'false');
      renderAll();
    });
    $('seg-day').addEventListener('click', () => {
      state.mobileView = 'day';
      $('seg-day').classList.add('active');
      $('seg-day').setAttribute('aria-selected', 'true');
      $('seg-week').classList.remove('active');
      $('seg-week').setAttribute('aria-selected', 'false');
      renderAll();
    });

    // Modals close
    document.querySelectorAll('[data-close]').forEach((btn) => {
      btn.addEventListener('click', () => closeModal(btn.getAttribute('data-close')));
    });
    document.querySelectorAll('.modal-backdrop').forEach((bg) => {
      bg.addEventListener('click', (e) => {
        if (e.target === bg) closeModal(bg.id);
      });
    });

    // Open import
    const openImport = () => {
      resetImportModal();
      if (typeof WebAssembly !== 'undefined' && typeof Worker !== 'undefined') {
        loadParser().catch(() => {});
      }
      openModal('modal-import');
    };
    $('btn-open-import').addEventListener('click', openImport);
    $('btn-empty-import').addEventListener('click', openImport);

    $('btn-empty-sample').addEventListener('click', async () => {
      const { ok, data } = await api('./api/import/sample');
      if (ok && data.ok) {
        saveLocalData({
          ...state.data,
          courses: data.courses || [],
          campus: data.campus || state.data.campus,
        });
        state.currentWeek = computeWeekNumber(state.data.termStart, state.data.totalWeeks);
        state.selectedWeek = state.currentWeek;
        renderAll();
        showToast('已载入示例课表（保存在当前浏览器）');
      }
    });

    // Import tabs
    document.querySelectorAll('.tab-btn').forEach((btn) => {
      btn.addEventListener('click', () => {
        endImport();
        document.querySelectorAll('.tab-btn').forEach((b) => b.classList.remove('active'));
        document.querySelectorAll('.tab-pane').forEach((p) => p.classList.remove('active'));
        btn.classList.add('active');
        $('tab-' + btn.dataset.tab).classList.add('active');
        hideFeedback();
      });
    });

    // Copy script
    $('btn-copy-script').addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(code.textContent);
        showToast('已复制提取脚本');
      } catch {
        showToast('请手动全选复制上方脚本');
      }
    });

    // File drop & pick
    const dropzone = $('html-dropzone');
    const fileInput = $('html-file-input');
    $('btn-pick-file').addEventListener('click', () => fileInput.click());
    fileInput.addEventListener('change', (e) => {
      if (e.target.files && e.target.files[0]) {
        previewLocal(e.target.files[0]);
        e.target.value = '';
      }
    });
    dropzone.addEventListener('dragover', (e) => { e.preventDefault(); dropzone.classList.add('dragover'); });
    dropzone.addEventListener('dragleave', () => dropzone.classList.remove('dragover'));
    dropzone.addEventListener('drop', (e) => {
      e.preventDefault();
      dropzone.classList.remove('dragover');
      if (e.dataTransfer.files && e.dataTransfer.files[0]) {
        previewLocal(e.dataTransfer.files[0]);
      }
    });

    $('btn-parse-html').addEventListener('click', () => previewLocal($('html-textarea').value.trim()));
    $('btn-parse-sample').addEventListener('click', async () => {
      try {
        const { data } = await api('./api/import/sample');
        if ($('tab-sample').classList.contains('active')) showImportPreview(data);
      } catch {
        showFeedback({ ok: false, message: '示例课表加载失败，请重试。' });
      }
    });

    $('btn-preview-back').addEventListener('click', () => {
      $('import-preview-panel').classList.add('hidden');
      $('import-form-panel').classList.remove('hidden');
    });

    $('btn-preview-commit').addEventListener('click', () => {
      if (!state.pendingImport) return;
      const count = (state.pendingImport.courses || []).length;
      saveLocalData({
        ...state.data,
        courses: state.pendingImport.courses || [],
        campus: state.pendingImport.campus || state.data.campus,
      });
      closeModal('modal-import');
      state.currentWeek = computeWeekNumber(state.data.termStart, state.data.totalWeeks);
      state.selectedWeek = state.currentWeek;
      renderAll();
      showToast(`已导入 ${count} 门课程（保存在当前浏览器）`);
    });

    // Settings
    const openSettings = () => {
      const d = state.data;
      $('set-term-name').value = d.termName || '';
      $('set-term-start').value = d.termStart || '';
      $('set-total-weeks').value = String(d.totalWeeks || 20);
      $('set-campus').value = d.campus || '成都';
      openModal('modal-settings');
    };
    $('btn-open-settings').addEventListener('click', openSettings);
    $('btn-term-badge').addEventListener('click', openSettings);

    $('settings-form').addEventListener('submit', (e) => {
      e.preventDefault();
      const termName = $('set-term-name').value.trim();
      const termStart = $('set-term-start').value;
      const totalWeeks = Number($('set-total-weeks').value);
      const campus = $('set-campus').value;
      if (!/^\d{4}-\d{2}-\d{2}$/.test(termStart)) {
        showToast('开学日期格式应为 YYYY-MM-DD');
        return;
      }
      if (!Number.isFinite(totalWeeks) || totalWeeks < 1 || totalWeeks > 30) {
        showToast('总周数应在 1 到 30 之间');
        return;
      }
      saveLocalData({
        ...state.data,
        termName: termName || state.data.termName,
        termStart,
        totalWeeks,
        campus: campus || state.data.campus,
      });
      state.currentWeek = computeWeekNumber(state.data.termStart, state.data.totalWeeks);
      if (state.selectedWeek > state.data.totalWeeks || state.selectedWeek < 1) {
        state.selectedWeek = state.currentWeek;
      }
      closeModal('modal-settings');
      renderAll();
      showToast('设置已保存');
    });

    $('btn-clear-courses').addEventListener('click', () => {
      if (!confirm('确定要清空当前所有课程吗？')) return;
      saveLocalData({ ...state.data, courses: [] });
      closeModal('modal-settings');
      renderAll();
      showToast('课表已清空');
    });

    window.addEventListener('resize', () => renderAll());
    setInterval(() => {
      if (state.data) renderAll();
    }, 60 * 1000);
  }

  initTheme();
  bindEvents();
  loadTimetable(true).catch((err) => {
    $('status-summary').textContent = '加载课表失败：' + err.message;
  });
})();
