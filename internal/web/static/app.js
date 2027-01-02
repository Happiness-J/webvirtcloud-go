'use strict';

const navToggle = document.getElementById('nav-toggle');
const appNav = document.getElementById('app-nav');
if (navToggle && appNav) {
  const setNav = (open) => {
    document.body.classList.toggle('nav-open', open);
    navToggle.setAttribute('aria-expanded', open ? 'true' : 'false');
    navToggle.textContent = open ? '关闭' : '导航';
  };
  navToggle.addEventListener('click', () => setNav(!document.body.classList.contains('nav-open')));
  appNav.addEventListener('click', (event) => {
    if (event.target.closest('a')) setNav(false);
  });
  document.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape' || !document.body.classList.contains('nav-open')) return;
    setNav(false);
    navToggle.focus();
  });
}


const sidebarCollapse = document.getElementById('sidebar-collapse');
if (sidebarCollapse) {
  const storedNav = localStorage.getItem('wvc-sidebar');
  const paintSidebar = (collapsed) => {
    document.body.classList.toggle('sidebar-collapsed', collapsed);
    sidebarCollapse.setAttribute('aria-pressed', collapsed ? 'true' : 'false');
    sidebarCollapse.setAttribute('aria-label', collapsed ? '展开侧栏' : '折叠侧栏');
    sidebarCollapse.title = collapsed ? '展开侧栏' : '折叠侧栏';
  };
  paintSidebar(storedNav === 'collapsed');
  sidebarCollapse.addEventListener('click', () => {
    const next = !document.body.classList.contains('sidebar-collapsed');
    localStorage.setItem('wvc-sidebar', next ? 'collapsed' : 'expanded');
    paintSidebar(next);
  });
}

const themeToggle = document.getElementById('theme-toggle');
if (themeToggle) {
  const stored = localStorage.getItem('wvc-theme');
  const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
  if (stored === 'dark' || stored === 'light') document.documentElement.dataset.theme = stored;
  const isDark = () => document.documentElement.dataset.theme === 'dark' || (!document.documentElement.dataset.theme && prefersDark);
  const paintTheme = () => {
    const dark = isDark();
    themeToggle.textContent = dark ? '浅色' : '深色';
    themeToggle.setAttribute('aria-pressed', dark ? 'true' : 'false');
    themeToggle.setAttribute('aria-label', dark ? '切换为浅色' : '切换为深色');
  };
  const paintThemeFromDocument = () => paintTheme();
  paintTheme();
  new MutationObserver(paintThemeFromDocument).observe(document.documentElement, {attributes: true, attributeFilter: ['data-theme']});
  themeToggle.addEventListener('click', () => {
    const nextTheme = isDark() ? 'light' : 'dark';
    document.documentElement.dataset.theme = nextTheme;
    localStorage.setItem('wvc-theme', nextTheme);
    paintTheme();
  });
}


const densityToggle = document.getElementById('density-toggle');
if (densityToggle) {
  const storedDensity = localStorage.getItem('wvc-density');
  if (storedDensity !== 'comfortable') document.documentElement.dataset.density = 'compact';
  const isComfortable = () => document.documentElement.dataset.density === 'comfortable';
  const paintDensity = () => {
    const comfortable = isComfortable();
    densityToggle.textContent = comfortable ? '舒适' : '紧凑';
    densityToggle.setAttribute('aria-pressed', comfortable ? 'true' : 'false');
    densityToggle.setAttribute('aria-label', comfortable ? '切换为紧凑' : '切换为舒适');
  };
  const paintDensityFromDocument = () => paintDensity();
  paintDensity();
  new MutationObserver(paintDensityFromDocument).observe(document.documentElement, {attributes: true, attributeFilter: ['data-density']});
  densityToggle.addEventListener('click', () => {
    const nextDensity = isComfortable() ? 'compact' : 'comfortable';
    document.documentElement.dataset.density = nextDensity;
    localStorage.setItem('wvc-density', nextDensity);
    paintDensity();
  });
}


document.addEventListener('click', (event) => {
  const button = event.target.closest('button[data-confirm]');
  if (!button || button.dataset.confirmed === 'yes' || button.disabled) return;
  const form = button.form;
  if (form && !form.checkValidity()) return;
  event.preventDefault();
  showChangePreview(button);
});

function previewFocusable(dialog) {
  return [...dialog.querySelectorAll('button, [href], input, select, textarea, [tabindex]')]
    .filter((node) => !node.disabled && node.tabIndex !== -1 && node.getClientRects().length);
}

function closeChangePreview(dialog) {
  const back = dialog.returnFocus;
  dialog.remove();
  if (back && typeof back.focus === 'function') back.focus();
}

function showChangePreview(button) {
  document.querySelector('.change-preview')?.remove();
  const dialog = document.createElement('section');
  dialog.className = 'panel change-preview';
  dialog.setAttribute('role', 'dialog');
  dialog.setAttribute('aria-modal', 'true');
  dialog.setAttribute('aria-labelledby', 'change-preview-title');
  dialog.tabIndex = -1;
  dialog.returnFocus = button;
  const impact = safePreviewText(button.dataset.confirm || '确定继续吗？');
  const danger = button.classList.contains('danger') || button.dataset.deleteSubmit === '';
  dialog.innerHTML = '<h2 id="change-preview-title">确认变更 <button type="button" class="help-tip" aria-label="说明" data-tip="提交前先看这次操作会影响什么。这里只显示动作和影响，不会显示连接地址、密钥或口令。">?</button></h2><p class="hint">用来在危险操作真正提交前再确认一次。确认后才会继续。</p>' + (danger ? '<p class="hint danger-note">此操作不可恢复。取消是默认选择，按 Esc 也会关闭且不会提交。</p>' : '') + '<p><strong>动作</strong> ' + escapePreview(button.textContent.trim()) + '</p><p><strong>影响</strong> ' + escapePreview(impact) + '</p><div class="actions"><button type="button" class="btn" data-preview-cancel>返回</button><button type="button" class="btn danger" data-preview-continue>确认并继续</button></div>';
  const anchor = document.querySelector('main') || document.body;
  anchor.parentElement.insertBefore(dialog, anchor);
  const cancel = dialog.querySelector('[data-preview-cancel]');
  dialog.querySelector('[data-preview-cancel]').addEventListener('click', () => closeChangePreview(dialog));
  dialog.querySelector('[data-preview-continue]').addEventListener('click', () => {
    button.dataset.confirmed = 'yes';
    button.click();
    delete button.dataset.confirmed;
  });
  dialog.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      closeChangePreview(dialog);
      return;
    }
    if (event.key !== 'Tab') return;
    const items = previewFocusable(dialog);
    if (!items.length) return;
    const first = items[0];
    const last = items[items.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  });
  cancel.focus();
}

function syncVMDeleteConfirm(form) {
  const input = form.querySelector('input[name="confirm_name"][data-delete-name]');
  const button = form.querySelector('button[data-delete-submit]');
  if (!input || !button || input.disabled) return;
  button.disabled = input.value !== input.dataset.deleteName;
}

document.addEventListener('input', (event) => {
  const input = event.target.closest('input[name="confirm_name"][data-delete-name]');
  if (!input || !input.form) return;
  syncVMDeleteConfirm(input.form);
});

function safePreviewText(value) {
  return value
    .replace(/qemu\+[a-z]+:\/\/\S+/gi, '[连接已隐藏]')
    .replace(/(password|passwd|secret|token|key)\s*[:=]\s*\S+/gi, '$1 [已隐藏]');
}

function escapePreview(value) {
  return value.replace(/[&<>"']/g, (char) => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[char]));
}

document.addEventListener('click', (event) => {
  const sample = event.target.closest('.sample-args');
  if (!sample) return;
  const input = document.getElementById('command-raw-args');
  if (input) {
    input.value = sample.dataset.args || '';
    const advanced = document.getElementById('command-advanced-toggle');
    if (advanced && !advanced.checked) {
      advanced.checked = true;
      advanced.dispatchEvent(new Event('change', { bubbles: true }));
    }
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.focus();
  }
});

// 批量操作只显示当前动作需要的字段，避免无关输入干扰。
const batchForm = document.getElementById('vm-batch-form');
if (batchForm) {
  const batchAction = batchForm.querySelector('select[name="action"]');
  const toggleBatchFields = () => {
    const point = batchAction.value === 'snapshot' || batchAction.value === 'snapshot-delete' || batchAction.value === 'backup' || batchAction.value === 'backup-delete';
    batchForm.querySelectorAll('[data-batch-field]').forEach((field) => {
      const visible = field.dataset.batchField === batchAction.value;
      field.classList.toggle('hidden', !visible);
      field.querySelectorAll('input').forEach((input) => {
        input.disabled = !visible;
      });
    });
    const name = batchForm.querySelector('[data-batch-field="' + batchAction.value + '"] input[name="snapshot"]');
    if (name) name.required = point;
  };
  batchAction.addEventListener('change', toggleBatchFields);
  toggleBatchFields();
}

document.querySelectorAll('[data-xml-find]').forEach((field) => {
  const section = field.closest('section');
  const source = section?.querySelector('pre.output.xml');
  const status = section?.querySelector('[data-xml-find-status]');
  if (!source) return;
  let marks = [];
  const clearMarks = () => {
    marks.forEach((mark) => mark.replaceWith(document.createTextNode(mark.textContent)));
    source.normalize();
    marks = [];
    if (status) status.textContent = '';
  };
  field.addEventListener('input', () => {
    clearMarks();
    const query = field.value.trim();
    if (!query) return;
    const text = source.textContent;
    const lower = text.toLowerCase();
    const needle = query.toLowerCase();
    const hits = [];
    let from = 0;
    while (hits.length < 200) {
      const at = lower.indexOf(needle, from);
      if (at < 0) break;
      hits.push(at);
      from = at + needle.length;
    }
    if (hits.length === 0) {
      if (status) status.textContent = '没有匹配';
      return;
    }
    let offset = 0;
    const walker = document.createTreeWalker(source, NodeFilter.SHOW_TEXT);
    let node = walker.nextNode();
    let index = 0;
    while (node && index < hits.length) {
      const end = offset + node.textContent.length;
      const pieces = [];
      let cursor = 0;
      while (index < hits.length && hits[index] < end) {
        const start = hits[index] - offset;
        pieces.push(node.textContent.slice(cursor, start));
        pieces.push(node.textContent.slice(start, start + needle.length));
        cursor = start + needle.length;
        index += 1;
      }
      if (cursor > 0) {
        pieces.push(node.textContent.slice(cursor));
        const fragment = document.createDocumentFragment();
        pieces.forEach((piece, pieceIndex) => {
          if (piece === '') return;
          if (pieceIndex % 2 === 1) {
            const mark = document.createElement('mark');
            mark.className = 'xml-hit';
            mark.textContent = piece;
            fragment.appendChild(mark);
            marks.push(mark);
          } else {
            fragment.appendChild(document.createTextNode(piece));
          }
        });
        node.parentNode.replaceChild(fragment, node);
      }
      offset = end;
      node = walker.nextNode();
    }
    if (status) status.textContent = hits.length === 200 ? '已显示前 200 处' : '找到 ' + hits.length + ' 处';
    marks[0]?.scrollIntoView({block: 'nearest', inline: 'nearest'});
  });
});

document.addEventListener('click', async (event) => {
  const button = event.target.closest('button[data-copy]');
  if (!button) return;
  const target = button.dataset.copyTarget ? document.getElementById(button.dataset.copyTarget) : null;
  const value = target ? target.textContent.trim() : (button.dataset.copy || '');
  try {
    await navigator.clipboard.writeText(value);
    const label = button.textContent;
    button.textContent = '已复制';
    button.classList.add('copied');
    setTimeout(() => {
      button.textContent = label;
      button.classList.remove('copied');
    }, 1400);
  } catch (_) {
    const textarea = document.createElement('textarea');
    textarea.value = value;
    textarea.setAttribute('readonly', '');
    textarea.style.position = 'fixed';
    textarea.style.opacity = '0';
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand('copy');
    textarea.remove();
  }
});

document.addEventListener('submit', (event) => {
  const form = event.target;
  if (!(form instanceof HTMLFormElement) || form.id !== 'vm-batch-form') return;
  const selected = document.querySelectorAll('input[type="checkbox"][data-select-group="vm-batch"]:checked');
  if (selected.length === 0) {
    event.preventDefault();
    window.alert('请先选择至少一台虚拟机。');
  }
});

function syncSnapshotConfirm(form) {
  const action = form.querySelector('input[name="action"]');
  const button = form.querySelector('button[data-confirm]');
  const nameInput = form.querySelector('input[name="snapshot"]');
  if (!action || !button || !nameInput) return;
  const name = nameInput.value.trim();
  const shown = name || '所选快照';
  const messages = {
    'snapshot-create': '创建快照时会先通过客户机代理冻结文件系统，确定继续吗？',
    'snapshot-revert': '恢复会回滚磁盘和内存，未保存的数据会丢失。确定恢复到 ' + shown + ' 吗？',
    'snapshot-delete': '确定删除快照 ' + shown + ' 吗？删除后无法从这个名称恢复。',
  };
  if (messages[action.value]) button.dataset.confirm = messages[action.value];
}

function snapshotFormOf(target) {
  const form = target.closest('form');
  if (!form) return null;
  const action = form.querySelector('input[name="action"]');
  if (!action || !Object.prototype.hasOwnProperty.call({
    'snapshot-create': true,
    'snapshot-revert': true,
    'snapshot-delete': true,
  }, action.value)) return null;
  return form;
}

document.addEventListener('change', (event) => {
  const form = snapshotFormOf(event.target);
  if (form) syncSnapshotConfirm(form);
});
document.addEventListener('input', (event) => {
  const form = snapshotFormOf(event.target);
  if (form) syncSnapshotConfirm(form);
});

document.addEventListener('change', (event) => {
  const master = event.target.closest('input[type="checkbox"][data-select-all]');
  if (!master) return;
  const group = master.dataset.selectAll;
  document.querySelectorAll('input[type="checkbox"][data-select-group]').forEach((item) => {
    if (item.dataset.selectGroup === group && !item.disabled) item.checked = master.checked;
  });
});

(() => {
  const panel = document.getElementById('job-output-panel');
  if (!panel) return;
  const id = panel.dataset.jobId;
  if (!id) return;
  const status = document.getElementById('job-status');
  const output = document.getElementById('job-output');
  const error = document.getElementById('job-error');
  const refresh = document.getElementById('job-refresh');
  const created = document.getElementById('job-created');
  const started = document.getElementById('job-started');
  const finished = document.getElementById('job-finished');
  const elapsed = document.getElementById('job-elapsed');
  const progress = document.getElementById('job-progress');
  const cancelForm = document.getElementById('job-cancel-form');
  if (!status || !output) return;
  let failures = 0;

  const formatTime = (value) => {
    if (!value) return '-';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '-';
    const pad = (part) => String(part).padStart(2, '0');
    return date.getFullYear() + '-' + pad(date.getMonth() + 1) + '-' + pad(date.getDate()) +
      ' ' + pad(date.getHours()) + ':' + pad(date.getMinutes()) + ':' + pad(date.getSeconds());
  };

  const classify = (value) => {
    if (value === 'succeeded' || value === 'running') return 'ok';
    if (value === 'failed' || value === 'cancelled') return 'bad';
    if (value === 'queued') return 'warn';
    return 'muted';
  };

  const labels = {queued:'排队', running:'运行中', succeeded:'成功', failed:'失败', cancelled:'已取消'};
  const poll = async () => {
    if (!['queued', 'running'].includes(status.dataset.status || '')) return;
    try {
      const response = await fetch('/api/jobs/' + encodeURIComponent(id), {
        credentials: 'same-origin',
        headers: { 'Accept': 'application/json' },
      });
      if (!response.ok) throw new Error('HTTP ' + response.status);
      const job = await response.json();
      status.dataset.status = job.status;
      status.textContent = labels[job.status] || job.status;
      status.className = 'pill ' + classify(job.status);
      if (job.status === 'running' && !job.output) {
        const ran = job.elapsed || '不到 1 秒';
        const stage = job.progress ? '阶段：' + job.progress + '。' : '';
        output.textContent = '正在执行，已运行 ' + ran + '。' + stage + '命令还没有返回输出，这里不显示百分比。';
      } else {
        output.textContent = job.output || '（暂无输出）';
      }
      if (elapsed) elapsed.textContent = job.status === 'running' ? (job.elapsed || '不到 1 秒') : '';
      if (progress) progress.textContent = job.progress || '正在执行，命令还没有返回输出';
      if (created) created.textContent = formatTime(job.created_at);
      if (started) started.textContent = formatTime(job.started_at);
      if (finished) finished.textContent = formatTime(job.finished_at);
      if (job.error) {
        error.textContent = job.error;
        error.classList.remove('hidden');
      } else {
        error.classList.add('hidden');
      }
      failures = 0;
      if (!['queued', 'running'].includes(job.status)) {
        if (refresh) refresh.textContent = '已结束';
        if (cancelForm) cancelForm.classList.add('hidden');
        if (job.status === 'failed' && job.retry_href && job.retry_label && !document.getElementById('job-retry')) {
          const hint = document.createElement('p');
          hint.className = 'hint';
          hint.id = 'job-retry';
          hint.append('这里不会自动重做。请回到原页面核对后再提交。');
          const link = document.createElement('a');
          link.href = job.retry_href;
          link.textContent = job.retry_label;
          hint.append(link);
          error.insertAdjacentElement('afterend', hint);
        }
        return;
      }
    } catch (err) {
      failures += 1;
      if (refresh) refresh.textContent = '刷新失败，重试中';
    }
    setTimeout(poll, Math.min(10000, 1500 + failures * 1000));
  };
  setTimeout(poll, 1200);
})();

(() => {
  const board = document.getElementById('resource-board');
  if (!board) return;
  const history = new Map();
  const cpuSamples = new Map();
  const diskSamples = new Map();
  const netSamples = new Map();
  const rateText = (bytes, elapsedMs) => {
    if (!Number.isFinite(bytes) || bytes < 0 || elapsedMs <= 0) return '';
    const units = ['B/s', 'KB/s', 'MB/s', 'GB/s'];
    let value = bytes / (elapsedMs / 1000);
    let index = 0;
    while (value >= 1024 && index < units.length - 1) { value /= 1024; index += 1; }
    return (index === 0 ? value.toFixed(0) : value.toFixed(1)) + ' ' + units[index];
  };
  const draw = (card, values) => {
    const canvas = card.querySelector('canvas');
    if (!canvas) return;
    const rect = canvas.getBoundingClientRect();
    canvas.width = Math.max(240, Math.floor(rect.width * devicePixelRatio));
    canvas.height = Math.floor(72 * devicePixelRatio);
    const ctx = canvas.getContext('2d');
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    const line = getComputedStyle(document.documentElement).getPropertyValue('--line').trim() || 'rgba(23, 26, 33, 0.10)';
    ctx.strokeStyle = line;
    ctx.beginPath(); ctx.moveTo(0, canvas.height - 1); ctx.lineTo(canvas.width, canvas.height - 1); ctx.stroke();
    ctx.strokeStyle = getComputedStyle(document.documentElement).getPropertyValue('--brand').trim() || '#5E6AD2'; ctx.lineWidth = 2 * devicePixelRatio; ctx.beginPath();
    values.forEach((value, index) => {
      const x = values.length === 1 ? 0 : (index / (values.length - 1)) * canvas.width;
      const y = canvas.height - (Math.max(0, Math.min(100, value)) / 100) * (canvas.height - 4);
      if (index === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
    });
    ctx.stroke();
  };
  const stateLabels = {running:'运行中','shut off':'已关机',paused:'已挂起',crashed:'崩溃',active:'运行',inactive:'停止'};
  const fillCard = (card, host, vm, values, cpuText, diskText) => {
    const name = card.querySelector('strong a');
    const label = vm.Name || '';
    if (name.textContent !== label) name.textContent = label;
    const href = host.id && vm.Name ? '/hosts/' + encodeURIComponent(host.id) + '/vms/' + encodeURIComponent(vm.Name) : '';
    if ((name.getAttribute('href') || '') !== href) {
      if (href) name.href = href; else name.removeAttribute('href');
    }
    const pill = card.querySelector('.pill');
    const state = stateLabels[vm.State] || vm.State || '-';
    if (pill.textContent !== state) pill.textContent = state;
    pill.classList.toggle('ok', vm.State === 'running');
    pill.classList.toggle('muted', vm.State !== 'running');
    const setMetric = (selector, text) => {
      const node = card.querySelector(selector);
      if (!node) return;
      const flow = node.querySelector('number-flow') || node.appendChild(document.createElement('number-flow'));
      const next = text == null || text === '' ? '-' : String(text);
      if (flow.getAttribute('data-value') === next && flow.textContent === next) return;
      flow.setAttribute('data-value', next);
      const numeric = Number(String(next).replace(/[^0-9.eE+-]/g, ''));
      const plainNumber = Number.isFinite(numeric) && String(numeric) === next;
      if (typeof flow.update === 'function' && plainNumber) {
        try { flow.update(numeric); } catch (e) {}
      }
      if (!plainNumber || flow.textContent !== next) flow.textContent = next;
    };
    setMetric('.memory', vm.Memory || '-');
    setMetric('.disk', diskText);
    setMetric('.cpu', cpuText);
    setMetric('.net', card.dataset.netText || '-');
    const usage = Math.max(0, Math.min(100, Number(vm.Usage) || 0));
    card.querySelector('.meter span').style.width = usage + '%';
    const meter = card.querySelector('.meter');
    if (meter) meter.setAttribute('aria-label', '内存占用 ' + usage + '%');
    setMetric('[data-metric="usage"]', usage);
    draw(card, values);
  };
  const render = (payload) => {
    const root = board.querySelector('.resource-groups') || board.appendChild(Object.assign(document.createElement('div'), {className:'resource-groups'}));
    const seenHosts = new Set();
    (payload.hosts || []).forEach((host) => {
      const hostID = host.id || (host.Host && host.Host.ID) || '';
      const hostName = host.name || (host.Host && host.Host.Name) || '';
      const hostKey = hostID || hostName || 'host';
      seenHosts.add(hostKey);
      let section = root.querySelector('section[data-host="' + CSS.escape(hostKey) + '"]');
      if (!section) {
        section = document.createElement('section');
        section.className = 'resource-group';
        section.dataset.host = hostKey;
        const title = document.createElement('h3');
        section.appendChild(title);
        section.appendChild(Object.assign(document.createElement('div'), {className:'resource-grid'}));
        root.appendChild(section);
      }
      const title = section.querySelector('h3');
      const titleName = hostName || '主机';
      if (title.textContent !== titleName) title.textContent = titleName;
      let warn = section.querySelector(':scope > .flash.warn');
      if (host.Warning) {
        if (!warn) {
          warn = document.createElement('p');
          warn.className = 'flash warn';
          title.insertAdjacentElement('afterend', warn);
        }
        if (warn.textContent !== host.Warning) warn.textContent = host.Warning;
      } else if (warn) {
        warn.remove();
      }
      const grid = section.querySelector('.resource-grid');
      const seen = new Set();
      const domains = host.domains || host.Domains || [];
      domains.forEach((vm) => {
        const key = hostKey + ':' + vm.Name;
        seen.add(key);
        const values = (history.get(key) || []).concat(vm.Usage || 0).slice(-30);
        history.set(key, values);
        const now = Date.now();
        const previous = cpuSamples.get(key);
        cpuSamples.set(key, {time: now, cpu: vm.CPUTimeNanos || 0});
        const previousDisk = diskSamples.get(key);
        diskSamples.set(key, {time: now, read: vm.BlockReadBytes || 0, write: vm.BlockWriteBytes || 0});
        const previousNet = netSamples.get(key);
        netSamples.set(key, {time: now, rx: vm.NetRxBytes || 0, tx: vm.NetTxBytes || 0});
        let cpuText = vm.CPU || '-';
        const running = vm.State === 'running';
        if (running && previous && vm.CPUTimeNanos > previous.cpu && now > previous.time) {
          const elapsed = (now - previous.time) * 1000000;
          const vcpus = Math.max(1, vm.VCPUs || 1);
          const percent = Math.max(0, Math.min(100, ((vm.CPUTimeNanos - previous.cpu) / elapsed) * 100 / vcpus));
          cpuText = '当前 ' + percent.toFixed(1) + '% · ' + (vm.CPU || '');
        }
        let diskText = vm.Disk || '-';
        if (running && previousDisk && now > previousDisk.time) {
          if (vm.BlockReadBytes < previousDisk.read || vm.BlockWriteBytes < previousDisk.write) {
            diskText += ' · 计数已重置';
          } else {
            const elapsed = now - previousDisk.time;
            const read = rateText(vm.BlockReadBytes - previousDisk.read, elapsed);
            const write = rateText(vm.BlockWriteBytes - previousDisk.write, elapsed);
            if (read && write) diskText += ' · 读 ' + read + ' / 写 ' + write;
          }
        }
        let netText = running ? '等待下一次采样' : '已关机，不再采样';
        if (running && previousNet && now > previousNet.time) {
          if (vm.NetRxBytes < previousNet.rx || vm.NetTxBytes < previousNet.tx) {
            netText = '计数已重置';
          } else {
            const elapsed = now - previousNet.time;
            const rx = rateText(vm.NetRxBytes - previousNet.rx, elapsed);
            const tx = rateText(vm.NetTxBytes - previousNet.tx, elapsed);
            if (rx && tx) netText = '收 ' + rx + ' / 发 ' + tx;
          }
        }
        let card = grid.querySelector('article[data-vm="' + CSS.escape(key) + '"]');
        if (!card) {
          card = document.createElement('article');
          card.className = 'resource-card';
          card.dataset.vm = key;
          card.innerHTML = '<header><strong><a></a></strong><span class="pill"></span></header><dl><div><dt>内存</dt><dd class="memory"><number-flow></number-flow></dd></div><div><dt>磁盘</dt><dd class="disk"><number-flow></number-flow></dd></div><div><dt>CPU</dt><dd class="cpu"><number-flow></number-flow></dd></div><div><dt>网络</dt><dd class="net"><number-flow></number-flow></dd></div></dl><canvas aria-label="内存趋势"></canvas><div class="meter" aria-label="内存占用"><span></span></div><div class="meter-caption"><span>内存</span><span><number-flow data-metric="usage"></number-flow>%</span></div>';
          grid.appendChild(card);
        }
        card.dataset.netText = netText;
        fillCard(card, host, vm, values, cpuText, diskText);
      });
      [...grid.querySelectorAll('article.resource-card')].forEach((card) => {
        if (!seen.has(card.dataset.vm)) card.remove();
      });
      let empty = grid.querySelector(':scope > .empty');
      if (domains.length === 0 && !host.Warning) {
        if (!empty) {
          empty = document.createElement('p');
          empty.className = 'empty';
          empty.textContent = '没有正在运行的虚拟机。';
          grid.appendChild(empty);
        }
      } else if (empty) {
        empty.remove();
      }
    });
    [...root.querySelectorAll(':scope > section.resource-group')].forEach((section) => {
      if (!seenHosts.has(section.dataset.host)) section.remove();
    });
  };
  const poll = async () => {
    try {
      const response = await fetch(board.dataset.resourceUrl, {credentials:'same-origin', headers:{'Accept':'application/json'}});
      if (response.ok) render(await response.json());
    } catch (_) {}
  };
  poll(); setInterval(poll, 15000);
})();

(() => {
  const root = document.getElementById('vm-history');
  if (!root || !window.wvcMonitorChart) return;
  const charts = [...root.querySelectorAll('canvas[data-series]')];
  if (charts.length === 0) return;
  const note = root.querySelector('[data-history-note]');
  const buttons = [...root.querySelectorAll('[data-history-range]')];
  const cards = [...root.querySelectorAll('#vm-history-kpis .monitor-kpi')];
  const alerts = document.getElementById('vm-history-alerts');
  const rows = document.getElementById('vm-history-rows');
  const live = document.getElementById('vm-history-live');
  const chartApi = window.wvcMonitorChart;
  const pad = { left: 8, right: 8, top: 12, bottom: 18 };
  const fields = {
    cpu: [{ key: 'CPUPercent', label: 'CPU', color: 'brand', series: 'cpu' }],
    memory: [{ key: 'MemoryPercent', label: '内存', color: 'brand', series: 'memory' }],
    net: [{ key: 'NetRxBps', label: '收', color: 'brand', series: 'net-rx' }, { key: 'NetTxBps', label: '发', color: 'ok', series: 'net-tx' }],
    disk: [{ key: 'DiskReadBps', label: '读', color: 'brand', series: 'disk-read' }, { key: 'DiskWriteBps', label: '写', color: 'ok', series: 'disk-write' }],
  };
  let current = '24h';
  let liveOn = false;
  let timer = 0;
  let lastPayload = null;
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  const bps = (value) => {
    if (value == null || Number.isNaN(Number(value))) return '—';
    const n = Number(value);
    const abs = Math.abs(n);
    const sign = n < 0 ? '-' : '';
    if (abs >= 1073741824) return `${sign}${(abs / 1073741824).toFixed(1)} GiB/s`;
    if (abs >= 1048576) return `${sign}${(abs / 1048576).toFixed(1)} MiB/s`;
    if (abs >= 1024) return `${sign}${(abs / 1024).toFixed(1)} KiB/s`;
    return `${sign}${Math.round(abs)} B/s`;
  };
  const paintAxis = (card, scale) => {
    const axis = card.querySelector('.monitor-axis');
    if (!axis) return;
    axis.replaceChildren();
    if (!scale) return;
    const plot = axis.closest('.monitor-chart-body')?.querySelector('.monitor-plot');
    const height = plot ? plot.getBoundingClientRect().height : 180;
    const innerH = Math.max(1, height - pad.top - pad.bottom);
    scale.ticks.forEach((tick) => {
      const label = document.createElement('span');
      const ratio = scale.max > 0 ? Math.max(0, Math.min(1, tick.value / scale.max)) : 0;
      label.textContent = tick.text;
      label.style.top = `${pad.top + innerH * (1 - ratio)}px`;
      axis.appendChild(label);
    });
  };
  const cssColor = (name) => {
    const brand = getComputedStyle(document.documentElement).getPropertyValue('--brand').trim() || '#5E6AD2';
    if (name !== 'brand') {
      const extra = getComputedStyle(document.documentElement).getPropertyValue(`--${name}`).trim();
      return extra || brand;
    }
    return brand;
  };
  const seriesHasBaseline = (sample, name) => {
    if (name === 'cpu') return sample.CPUPercent != null;
    if (name === 'memory') return sample.MemoryPercent != null;
    if (name === 'disk-read' || name === 'disk') return sample.DiskReadBps != null;
    if (name === 'disk-write') return sample.DiskWriteBps != null;
    if (name === 'net-rx' || name === 'net') return sample.NetRxBps != null;
    if (name === 'net-tx') return sample.NetTxBps != null;
    return false;
  };
  const finite = (value) => {
    if (value == null || value === '') return null;
    const number = Number(value);
    return Number.isFinite(number) ? number : null;
  };
  const setFlow = (node, value, suffix) => {
    const flow = node.querySelector('number-flow') || node;
    const numeric = /^-?\d+(?:\.\d+)?$/.test(value) ? Number(value) : null;
    flow.numberSuffix = numeric == null ? '' : (suffix || '');
    flow.animated = !reduced && numeric != null;
    flow.textContent = value;
    flow.setAttribute('data-value', value);
    if (numeric == null || typeof flow.update !== 'function') return;
    flow.locales = 'zh-CN';
    const fraction = String(value).includes('.') ? 1 : 0;
    flow.format = { minimumFractionDigits: fraction, maximumFractionDigits: fraction };
    try { flow.update(numeric); } catch (_) {}
  };
  const sparkPoints = (samples, keys) => {
    const values = samples.map((sample) => {
      const parts = keys.map((key) => finite(sample[key])).filter((value) => value != null);
      return parts.length ? parts.reduce((sum, value) => sum + value, 0) : null;
    });
    const present = values.filter((value) => value != null);
    if (!present.length) return '';
    const percent = keys.some((key) => key.endsWith('Percent'));
    const max = percent ? 100 : Math.max(1, ...present);
    return values.map((value, index) => {
      if (value == null) return null;
      const x = values.length < 2 ? 60 : 4 + index * 112 / (values.length - 1);
      const y = 22 - Math.max(0, Math.min(max, value)) / max * 16;
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    }).filter(Boolean).join(' ');
  };
  const paintMessage = (canvas, message) => {
    const rect = canvas.getBoundingClientRect();
    const ratio = window.devicePixelRatio || 1;
    canvas.width = Math.max(1, Math.floor((rect.width || 320) * ratio));
    canvas.height = Math.max(1, Math.floor((rect.height || 180) * ratio));
    const ctx = canvas.getContext('2d');
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.fillStyle = '#66758c';
    ctx.font = `${13 * ratio}px Inter, sans-serif`;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(message, canvas.width / 2, canvas.height / 2);
  };
  const paintCharts = (samples) => {
    root.querySelectorAll('.monitor-chart').forEach((card) => {
      const kind = card.dataset.chart;
      const spec = fields[kind] || [];
      const canvas = card.querySelector(`canvas[data-series="${kind}"]`);
      const empty = card.querySelector('.monitor-empty');
      if (!canvas) return;
      const ready = samples.some((sample) => spec.some((item) => seriesHasBaseline(sample, item.series)));
      if (!samples.length) {
        paintAxis(card, null);
        empty.hidden = false;
        empty.textContent = '所选范围没有采样';
        paintMessage(canvas, '所选范围没有采样');
        return;
      }
      if (!ready) {
        paintAxis(card, null);
        empty.hidden = false;
        empty.textContent = '等待下一次采样';
        paintMessage(canvas, '等待下一次采样');
        return;
      }
      const model = chartApi.chartModel(samples, spec.map((item) => item.key));
      const axis = chartApi.axisScale(model.peak, kind === 'cpu' || kind === 'memory');
      const drawModel = { ...model, peak: axis.max };
      paintAxis(card, axis);
      const rect = canvas.getBoundingClientRect();
      const ratio = window.devicePixelRatio || 1;
      canvas.width = Math.max(1, Math.floor((rect.width || 320) * ratio));
      canvas.height = Math.max(1, Math.floor((rect.height || 180) * ratio));
      const ctx = canvas.getContext('2d');
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
      const width = canvas.width / ratio;
      const height = canvas.height / ratio;
      ctx.clearRect(0, 0, width, height);
      empty.hidden = model.present;
      if (!model.present) {
        paintAxis(card, null);
        paintMessage(canvas, '等待下一次采样');
        return;
      }
      ctx.strokeStyle = cssColor('line');
      ctx.lineWidth = 1;
      ctx.globalAlpha = 0.7;
      for (let step = 0; step < 4; step += 1) {
        const y = pad.top + ((height - pad.top - pad.bottom) / 3) * step;
        ctx.beginPath();
        ctx.moveTo(pad.left, y);
        ctx.lineTo(width - pad.right, y);
        ctx.stroke();
      }
      ctx.globalAlpha = 1;
      spec.forEach((item, lineIndex) => {
        const color = cssColor(item.color);
        ctx.beginPath();
        let open = false;
        let first = null;
        let last = null;
        model.lines[lineIndex].forEach((_, index) => {
          const point = chartApi.coordinates(drawModel, index, width, height, pad)[lineIndex];
          if (!point) { open = false; return; }
          if (!open) { ctx.moveTo(point.x, point.y); first = point; open = true; }
          else ctx.lineTo(point.x, point.y);
          last = point;
        });
        if (!first || !last) return;
        if (spec.length === 1) {
          ctx.lineTo(last.x, height - pad.bottom);
          ctx.lineTo(first.x, height - pad.bottom);
          ctx.closePath();
          ctx.fillStyle = color;
          ctx.globalAlpha = 0.16;
          ctx.fill();
          ctx.globalAlpha = 1;
          ctx.beginPath();
          open = false;
          model.lines[lineIndex].forEach((_, index) => {
            const point = chartApi.coordinates(drawModel, index, width, height, pad)[lineIndex];
            if (!point) { open = false; return; }
            if (!open) { ctx.moveTo(point.x, point.y); open = true; }
            else ctx.lineTo(point.x, point.y);
          });
        }
        ctx.strokeStyle = color;
        ctx.lineWidth = 1.75;
        ctx.stroke();
      });
      canvas._model = drawModel;
      canvas._samples = samples;
      canvas._spec = spec;
    });
  };
  const latest = (samples, key) => {
    for (let index = samples.length - 1; index >= 0; index -= 1) {
      const value = finite(samples[index][key]);
      if (value != null) return value;
    }
    return null;
  };
  const band = (samples, key) => {
    const values = samples.map((sample) => finite(sample[key])).filter((value) => value != null);
    if (!values.length) return null;
    const avg = values.reduce((sum, value) => sum + value, 0) / values.length;
    return `均值 ${avg.toFixed(1)}% · 峰值 ${Math.max(...values).toFixed(1)}%`;
  };
  const paintKpis = (samples) => {
    const cpu = latest(samples, 'CPUPercent');
    const memory = latest(samples, 'MemoryPercent');
    const rx = latest(samples, 'NetRxBps');
    const tx = latest(samples, 'NetTxBps');
    const read = latest(samples, 'DiskReadBps');
    const write = latest(samples, 'DiskWriteBps');
    const values = [
      ['cpu', cpu == null ? '等待采样' : cpu.toFixed(1), '%', sparkPoints(samples, ['CPUPercent']), band(samples, 'CPUPercent') || '等待采样'],
      ['memory', memory == null ? '等待采样' : memory.toFixed(1), '%', sparkPoints(samples, ['MemoryPercent']), band(samples, 'MemoryPercent') || '等待采样'],
      ['net', rx == null && tx == null ? '等待采样' : bps((rx || 0) + (tx || 0)), '', sparkPoints(samples, ['NetRxBps', 'NetTxBps']), rx == null && tx == null ? '等待采样' : `收 ${rx == null ? '—' : bps(rx)} · 发 ${tx == null ? '—' : bps(tx)}`],
      ['disk', read == null && write == null ? '等待采样' : bps((read || 0) + (write || 0)), '', sparkPoints(samples, ['DiskReadBps', 'DiskWriteBps']), read == null && write == null ? '等待采样' : `读 ${read == null ? '—' : bps(read)} · 写 ${write == null ? '—' : bps(write)}`],
    ];
    values.forEach(([key, value, suffix, points, noteText]) => {
      const card = cards.find((item) => item.dataset.kpi === key);
      if (!card) return;
      setFlow(card.querySelector('.monitor-value'), value, suffix);
      const note = card.querySelector('[data-note]');
      if (note) note.textContent = noteText;
      const svg = card.querySelector('svg');
      svg.replaceChildren();
      if (!points) return;
      const line = document.createElementNS('http://www.w3.org/2000/svg', 'polyline');
      line.setAttribute('points', points);
      svg.appendChild(line);
    });
  };
  const paintRows = (samples) => {
    if (!rows) return;
    rows.replaceChildren();
    const measured = samples.filter((sample) => sample.CPUPercent != null || sample.MemoryPercent != null || sample.DiskReadBps != null || sample.NetRxBps != null);
    const shown = measured.slice(-12).reverse();
    if (!shown.length) {
      const tr = document.createElement('tr');
      const td = document.createElement('td');
      td.colSpan = 7;
      td.className = 'muted';
      td.textContent = samples.length ? '等待下一次采样' : '所选范围没有采样';
      tr.appendChild(td);
      rows.appendChild(tr);
      return;
    }
    shown.forEach((sample) => {
      const tr = document.createElement('tr');
      const cells = [
        chartApi.tooltip([sample], 0, [{ key: 'CPUPercent', label: 'CPU' }], (value) => String(value))?.at || '—',
        sample.CPUPercent == null ? '—' : `${Number(sample.CPUPercent).toFixed(1)}%`,
        sample.MemoryPercent == null ? '—' : `${Number(sample.MemoryPercent).toFixed(1)}%`,
        sample.DiskReadBps == null ? '—' : bps(sample.DiskReadBps),
        sample.DiskWriteBps == null ? '—' : bps(sample.DiskWriteBps),
        sample.NetRxBps == null ? '—' : bps(sample.NetRxBps),
        sample.NetTxBps == null ? '—' : bps(sample.NetTxBps),
      ];
      cells.forEach((value, index) => {
        const td = document.createElement('td');
        if (index > 0) td.className = 'num';
        td.textContent = value;
        tr.appendChild(td);
      });
      rows.appendChild(tr);
    });
  };
  const paintAlerts = (samples) => {
    if (!alerts) return;
    const rules = [
      ['CPU', latest(samples, 'CPUPercent')],
      ['内存', latest(samples, 'MemoryPercent')],
    ];
    const hits = rules.filter(([, value]) => value != null && value >= 90);
    alerts.hidden = false;
    alerts.replaceChildren();
    alerts.dataset.quiet = hits.length ? '0' : '1';
    if (!hits.length) {
      alerts.textContent = '无告警';
      return;
    }
    hits.forEach(([label, value]) => {
      const line = document.createElement('p');
      line.textContent = `这台虚拟机 · ${label} ${value.toFixed(1)}% · 页面提示 90.0%`;
      alerts.appendChild(line);
    });
  };
  const paint = (payload) => {
    lastPayload = payload;
    const samples = payload && payload.samples || [];
    const interval = payload && payload.interval_seconds;
    if (note) note.textContent = interval ? `采样间隔 ${interval} 秒。关机后不再追加新点，已有采样仍按所选范围显示。Live 每 30 秒刷新，页面不可见时暂停。` : '';
    paintKpis(samples);
    paintCharts(samples);
    paintRows(samples);
    paintAlerts(samples);
  };
  const fail = () => {
    if (lastPayload) return;
    charts.forEach((canvas) => { if (!canvas.hidden) paintMessage(canvas, '历史数据暂时不可用'); });
  };
  const load = async (range) => {
    const url = new URL(root.dataset.url, window.location.href);
    url.searchParams.set('range', range || current);
    try {
      const response = await fetch(url, {credentials:'same-origin', headers:{'Accept':'application/json'}});
      if (!response.ok) throw new Error('unavailable');
      paint(await response.json());
    } catch (_) {
      fail();
    }
  };
  const arm = () => {
    window.clearTimeout(timer);
    const delay = chartApi.liveDelay(document.visibilityState !== 'hidden', liveOn);
    if (!delay) return;
    timer = window.setTimeout(async () => {
      await load(current);
      arm();
    }, delay);
  };
  buttons.forEach((button) => {
    button.addEventListener('click', () => {
      current = button.dataset.historyRange || '24h';
      buttons.forEach((item) => item.setAttribute('aria-pressed', item === button ? 'true' : 'false'));
      load(button.dataset.historyRange || '24h');
    });
  });
  if (live) {
    live.addEventListener('click', () => {
      liveOn = !liveOn;
      live.setAttribute('aria-pressed', liveOn ? 'true' : 'false');
      live.classList.toggle('is-on', liveOn);
      if (liveOn) load(current);
      arm();
    });
  }
  document.addEventListener('visibilitychange', arm);
  window.addEventListener('resize', () => { if (lastPayload) paint(lastPayload); });
  root.querySelectorAll('.monitor-plot').forEach((plot) => {
    const canvas = plot.querySelector('canvas:not([hidden])');
    const tip = plot.querySelector('.monitor-tip');
    if (!canvas || !tip) return;
    plot.addEventListener('pointermove', (event) => {
      const model = canvas._model;
      if (!model || !model.present) { tip.hidden = true; return; }
      const rect = canvas.getBoundingClientRect();
      const x = Math.min(rect.width - pad.right, Math.max(pad.left, event.clientX - rect.left));
      const index = chartApi.nearestIndex(model, x, rect.width, pad);
      const info = chartApi.tooltip(canvas._samples, index, canvas._spec, (value) => canvas.dataset.series === 'cpu' || canvas.dataset.series === 'memory' ? `${Number(value).toFixed(1)}%` : bps(value));
      if (!info) { tip.hidden = true; return; }
      tip.hidden = false;
      tip.replaceChildren();
      const time = document.createElement('strong');
      time.textContent = info.at;
      tip.appendChild(time);
      info.lines.forEach((line) => {
        const row = document.createElement('span');
        row.textContent = `${line.label} ${line.text}`;
        tip.appendChild(row);
      });
      const plotWidth = plot.getBoundingClientRect().width;
      const half = tip.getBoundingClientRect().width / 2;
      tip.style.left = `${Math.min(Math.max(half, plotWidth - half), Math.max(half, x))}px`;
    });
    plot.addEventListener('pointerleave', () => { tip.hidden = true; });
  });
  load('24h');
})();

(() => {
  const image = document.getElementById('vm-preview');
  const size = document.getElementById('preview-size');
  const refresh = document.getElementById('preview-refresh');
  if (!image || !size || !refresh) return;
  const showSize = () => { size.textContent = image.naturalWidth && image.naturalHeight ? image.naturalWidth + ' × ' + image.naturalHeight : '画面尺寸不可用'; };
  image.addEventListener('load', () => { image.classList.remove('preview-error'); showSize(); });
  image.addEventListener('error', () => { image.classList.add('preview-error'); size.textContent = '画面暂时不可用'; });
  refresh.addEventListener('click', () => {
    const url = new URL(image.src, window.location.href);
    url.searchParams.set('t', Date.now().toString());
    image.src = url.toString();
  });
})();

function placeHelpTip(tip) {
  const margin = 12;
  const gap = 8;
  const rect = tip.getBoundingClientRect();
  const width = Math.min(260, Math.max(120, window.innerWidth - margin * 2));
  const narrowWidth = Math.min(width, 180);
  const header = document.querySelector('header.topbar');
  const headerBottom = header ? header.getBoundingClientRect().bottom : 0;
  const bounds = {
    left: margin,
    top: margin,
    right: window.innerWidth - margin,
    bottom: window.innerHeight - margin
  };
  const regions = textRegions();
  const widths = [...new Set([width, narrowWidth].filter((item) => item >= 120))];
  const seeds = [];
  widths.forEach((candidateWidth, widthIndex) => {
    tip.style.setProperty('--tip-width', candidateWidth + 'px');
    const natural = tipHeight(tip);
    const room = Math.max(48, bounds.bottom - bounds.top);
    const candidateHeight = Math.min(natural, room);
    const clearTop = Math.max(bounds.top, headerBottom + gap);
    const aboveTop = rect.top - gap - candidateHeight;
    const belowTop = rect.bottom + gap;
    const aboveClear = aboveTop >= clearTop - 0.5;
    const belowClear = belowTop + candidateHeight <= bounds.bottom + 0.5;
    const preferBelow = !aboveClear && (belowClear || (bounds.bottom - belowTop) > (rect.top - gap - clearTop));
    [
      {left: rect.left, top: aboveTop, prefer: preferBelow ? 4 : 0},
      {left: rect.right - candidateWidth, top: aboveTop, prefer: preferBelow ? 5 : 1},
      {left: rect.right + gap, top: rect.top, prefer: 2},
      {left: rect.left - gap - candidateWidth, top: rect.top, prefer: 3},
      {left: rect.left, top: belowTop, prefer: preferBelow ? 0 : 4},
      {left: rect.right - candidateWidth, top: belowTop, prefer: preferBelow ? 1 : 5}
    ].forEach((seed) => seeds.push({...seed, width: candidateWidth, height: candidateHeight, prefer: seed.prefer + widthIndex * 6}));
  });
  let best = null;
  seeds.forEach((seed) => {
    tip.style.setProperty('--tip-width', seed.width + 'px');
    const box = settleTipBox(seed, seed.width, seed.height, regions, bounds);
    const score = scoreTipBox(box, regions, bounds) + seed.prefer;
    if (!best || score < best.score) best = {box, score};
  });
  if (!best) return;
  tip.dataset.tipScore = String(Math.round(best.score));
  tip.style.setProperty('--tip-width', best.box.width + 'px');
  tip.style.setProperty('--tip-max-height', best.box.height + 'px');
  tip.style.setProperty('--tip-x', (best.box.left - rect.left) + 'px');
  tip.style.setProperty('--tip-y', (best.box.top - rect.top) + 'px');
}

function settleTipBox(seed, width, height, regions, bounds) {
  const fitted = Math.min(height, Math.max(48, bounds.bottom - bounds.top));
  height = fitted;
  let left = clampTip(seed.left, bounds.left, bounds.right - width);
  let top = clampTip(seed.top, bounds.top, bounds.bottom - height);
  for (let pass = 0; pass < 6; pass++) {
    const box = {left, top, right: left + width, bottom: top + height};
    const hits = regions.filter((region) => intersectionArea(box, region) > 0);
    if (hits.length === 0) break;
    const headings = hits.filter((region) => region.kind === 'heading');
    const blockers = headings.length ? headings : hits;
    const next = blockers.reduce((best, region) => !best || region.top < best.top || (region.top === best.top && region.left < best.left) ? region : best, null);
    const clearedRight = next.right + 8;
    const clearedLeft = next.left - 8 - width;
    const clearedBelow = next.bottom + 8;
    if (clearedRight + width <= bounds.right && clearedRight > left) left = clearedRight;
    else if (clearedLeft >= bounds.left && clearedLeft < left) left = clearedLeft;
    else if (clearedBelow + height <= bounds.bottom && clearedBelow > top) top = clearedBelow;
    else if (next.top - 8 - height >= bounds.top) { top = next.top - 8 - height; left = bounds.left; }
    else break;
  }
  return {left, top, right: left + width, bottom: top + height, width, height};
}

function clampTip(value, min, max) {
  if (max < min) return min;
  return Math.min(Math.max(value, min), max);
}

function scoreTipBox(box, regions, bounds) {
  let score = 0;
  let headingOverlap = 0;
  regions.forEach((region) => {
    const overlap = intersectionArea(box, region);
    if (overlap <= 0) return;
    if (region.kind === 'heading') headingOverlap += overlap;
    else score += overlap * 40;
  });
  if (headingOverlap > 0) return 1000000000 + headingOverlap;
  if (box.left < bounds.left - 0.5 || box.top < bounds.top - 0.5 || box.right > bounds.right + 0.5 || box.bottom > bounds.bottom + 0.5) score += 1000000000;
  const header = document.querySelector('header.topbar');
  if (header) {
    const bar = header.getBoundingClientRect();
    const covered = intersectionArea(box, {left: bar.left, top: bar.top, right: bar.right, bottom: bar.bottom});
    if (covered > 0) score += 1000000000 + covered;
  }
  return score;
}

function intersectionArea(a, b) {
  const width = Math.min(a.right, b.right) - Math.max(a.left, b.left);
  const height = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
  if (width <= 0 || height <= 0) return 0;
  return width * height;
}

function textRegions() {
  const root = document.querySelector('main') || document.body;
  const regions = [];
  root.querySelectorAll('h1, h2, h3, p.hint').forEach((node) => {
    const kind = node.matches('p.hint') ? 'hint' : 'heading';
    const lines = nodeLineBoxes(node);
    if (lines.length === 0) {
      const box = node.getBoundingClientRect();
      if (box.width > 0 && box.height > 0 && kind === 'heading') regions.push({left: box.left, top: box.top, right: box.right, bottom: box.bottom, kind});
      return;
    }
    lines.forEach((line) => regions.push({left: line.left, top: line.top, right: line.right, bottom: line.bottom, kind}));
  });
  return regions;
}

function nodeLineBoxes(node) {
  const range = document.createRange();
  const lines = [];
  for (const child of node.childNodes) {
    if (child.nodeType !== Node.TEXT_NODE || !child.textContent.trim()) continue;
    range.selectNodeContents(child);
    for (const box of range.getClientRects()) {
      if (box.width <= 0 || box.height <= 0) continue;
      const line = lines.find((item) => Math.abs(item.top - box.top) < 2);
      if (line) {
        line.left = Math.min(line.left, box.left);
        line.right = Math.max(line.right, box.right);
        line.bottom = Math.max(line.bottom, box.bottom);
      } else lines.push({left: box.left, top: box.top, right: box.right, bottom: box.bottom});
    }
  }
  return lines;
}

function heightFor(tip, width) {
  tip.style.setProperty('--tip-width', width + 'px');
  return tipHeight(tip);
}
function gapBetween(rect, regions, bounds) {
  const above = regions.filter((region) => region.bottom <= rect.top + 2).reduce((max, region) => Math.max(max, region.bottom), bounds.top);
  const below = regions.filter((region) => region.top >= rect.bottom - 2).reduce((min, region) => Math.min(min, region.top), bounds.bottom);
  return Math.max(rect.top - above, below - rect.bottom) - 16;
}
function tipHeight(tip) {
  const measuring = !tip.matches(':hover') && document.activeElement !== tip;
  if (measuring) tip.classList.add('is-measuring');
  const after = getComputedStyle(tip, '::after');
  const measured = parseFloat(after.height);
  if (measuring) tip.classList.remove('is-measuring');
  if (measured > 0) return measured;
  const text = tip.getAttribute('data-tip') || '';
  const width = parseFloat(tip.style.getPropertyValue('--tip-width')) || 260;
  return Math.min(320, Math.max(48, Math.ceil(text.length * 13 / Math.max(80, width - 24)) * 20 + 20));
}
document.querySelectorAll('.help-tip').forEach((tip) => {
  if (!tip.hasAttribute('tabindex')) tip.tabIndex = 0;
  tip.addEventListener('pointerdown', () => { tip.dataset.tipWasFocused = document.activeElement === tip ? '1' : '0'; });
  tip.addEventListener('click', (event) => {
    event.preventDefault();
    event.stopPropagation();
    if (tip.dataset.tipWasFocused === '1') { tip.blur(); return; }
    placeHelpTip(tip);
    tip.focus();
  });
  tip.addEventListener('mouseenter', () => placeHelpTip(tip));
  tip.addEventListener('focus', () => placeHelpTip(tip));
  tip.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape' || document.activeElement !== tip) return;
    event.preventDefault();
    tip.blur();
  });
});
document.addEventListener('pointerdown', (event) => {
  const tip = document.activeElement;
  if (!tip || !tip.classList || !tip.classList.contains('help-tip') || tip.contains(event.target)) return;
  tip.blur();
});

function fieldValueValid(field) {
  const value = field.value.trim();
  if (field.hasAttribute('required') && value === '') return false;
  const pattern = field.getAttribute('pattern');
  if (pattern && value !== '' && !new RegExp('^(?:' + pattern + ')$').test(value)) return false;
  return true;
}

const createForm = document.querySelector('#vm-create-form');
if (createForm) {
  const applyPreset = () => {
    const os = createForm.querySelector('#os-profile')?.selectedOptions[0];
    const size = createForm.querySelector('#vm-size')?.selectedOptions[0];
    const source = size?.dataset.vcpus ? size : os;
    if (!source) return;
    createForm.vcpus.value = source.dataset.vcpus;
    createForm.memory.value = source.dataset.memory;
    createForm.disk.value = source.dataset.disk;
    if (os?.dataset.bus) createForm.disk_bus.value = os.dataset.bus;
    if (os?.dataset.firmware) createForm.firmware.value = os.dataset.firmware;
    createForm.sockets.value = "1";
    createForm.cores.value = source.dataset.vcpus;
    createForm.threads.value = "1";
  };
  createForm.querySelector('#vm-template')?.addEventListener('change', () => {
    const option = createForm.querySelector('#vm-template').selectedOptions[0];
    if (!option?.dataset.vcpus) return;
    createForm.vcpus.value = option.dataset.vcpus;
    createForm.memory.value = option.dataset.memory;
    createForm.disk.value = option.dataset.disk;
    if (option.dataset.network) createForm.network.value = option.dataset.network;
    if (option.dataset.os) createForm.os_profile.value = option.dataset.os;
    createForm.hostname.value = option.dataset.hostname || '';
    createForm.cloud_user.value = option.dataset.user || '';
    createForm.guest_address.value = option.dataset.address || '';
    createForm.guest_gateway.value = option.dataset.gateway || '';
    createForm.guest_dns.value = option.dataset.dns || '';
  });
  createForm.querySelector('#os-profile')?.addEventListener('change', applyPreset);
  createForm.querySelector('#vm-size')?.addEventListener('change', applyPreset);
  applyPreset();
  const steps = document.querySelector('#create-steps');
  const stepOrder = ['os', 'size', 'name'];
  const stepField = { os: 'os_profile', size: 'size', name: 'name' };
  let stepOverride = '';
  const stepFor = (field) => {
    if (!field || !field.name) return '';
    if (field.name === 'os_profile') return 'os';
    if (field.name === 'size') return 'size';
    if (field.name === 'name') return 'name';
    return '';
  };
  const stepFieldOf = (key) => createForm.elements.namedItem(stepField[key]);
  const paintSteps = (activeName, invalidName) => {
    if (!steps) return;
    const active = stepFor({name: activeName || ''}) || 'os';
    const invalid = invalidName ? stepFor({name: invalidName}) : '';
    const activeAt = stepOrder.indexOf(active);
    steps.querySelectorAll('[data-step]').forEach((item) => {
      const key = item.dataset.step;
      const at = stepOrder.indexOf(key);
      const field = stepFieldOf(key);
      const filled = key === 'name' ? fieldValueValid(field) : (field && field.value.trim() !== '');
      const on = key === active;
      item.classList.toggle('is-current', on);
      item.classList.toggle('is-done', filled && !on && at < activeAt);
      item.classList.toggle('is-invalid', key === invalid);
      if (on) item.setAttribute('aria-current', 'step');
      else item.removeAttribute('aria-current');
    });
  };
  const fieldMessage = (field) => {
    const label = field.dataset.label || '这一项';
    if (field.hasAttribute('required') && field.value.trim() === '') return '请填写' + label + '。';
    return label + '请填写符合格式的数字。';
  };
  const showFieldError = (field, message) => {
    const slot = field.parentElement && field.parentElement.querySelector('.field-error-text');
    if (!slot) return;
    slot.hidden = !message;
    slot.textContent = message || '';
  };
  const clearFieldError = (field) => {
    field.classList.remove('field-error');
    field.setCustomValidity('');
    showFieldError(field, '');
  };
  const clearCreateErrors = () => {
    for (const field of createForm.querySelectorAll('[required], [pattern], .field-error')) {
      clearFieldError(field);
    }
    const error = document.querySelector('#create-error');
    if (error) {
      error.hidden = true;
      error.textContent = '';
    }
  };
  const syncSteps = (invalidName) => {
    const focused = stepFor(document.activeElement);
    const active = stepOverride || focused || 'os';
    if (focused) stepOverride = '';
    paintSteps(stepField[active] || 'os_profile', invalidName || '');
    if (!steps || invalidName) return;
    const flow = steps.querySelector('.is-current number-flow');
    const value = Number(flow && flow.getAttribute('data-value'));
    if (!flow || !isFinite(value) || typeof flow.update !== 'function') return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    try { flow.update(value); } catch (e) {}
  };
  createForm.addEventListener('submit', (event) => {
    const error = document.querySelector('#create-error');
    let first = null;
    let firstMessage = '';
    for (const field of createForm.querySelectorAll('[required], [pattern]')) {
      clearFieldError(field);
      if (!fieldValueValid(field)) {
        const message = fieldMessage(field);
        field.setCustomValidity(message);
        field.classList.add('field-error');
        showFieldError(field, message);
        const group = field.closest('details');
        if (group) group.open = true;
        if (!first) { first = field; firstMessage = message; }
      }
    }
    const vcpus = Number(createForm.vcpus.value || 0);
    const product = ['sockets','cores','threads'].reduce((total, name) => total * Number(createForm[name].value || 1), 1);
    if (product !== vcpus) {
      for (const name of ['sockets','cores','threads']) {
        createForm[name].classList.add('field-error');
        showFieldError(createForm[name], '插槽、核心和线程的乘积要等于处理器数量。');
      }
      createForm.querySelector('[data-group="cpu"]').open = true;
      if (!first) { first = createForm.sockets; firstMessage = '插槽、核心和线程的乘积要等于处理器数量。'; }
    }
    if (!first) stepOverride = '';
    paintSteps(first ? first.name : (stepOverride || (stepFor(document.activeElement) ? stepField[stepFor(document.activeElement)] : 'os_profile')), first ? first.name : '');
    if (first) {
      event.preventDefault();
      for (const field of createForm.querySelectorAll('[required], [pattern]')) {
        if (!fieldValueValid(field) && field.placeholder) field.placeholder = '';
      }
      error.hidden = false;
      error.textContent = firstMessage;
      first.scrollIntoView({behavior:'smooth', block:'center'});
      first.focus();
    } else if (error) {
      error.hidden = true;
      error.textContent = '';
    }
  });
  createForm.addEventListener('focusin', () => syncSteps());
  createForm.addEventListener('input', (event) => {
    if (event.target && event.target.classList && event.target.classList.contains('field-error') && fieldValueValid(event.target)) {
      clearFieldError(event.target);
      if (![...createForm.querySelectorAll('.field-error')].length) {
        const error = document.querySelector('#create-error');
        if (error) { error.hidden = true; error.textContent = ''; }
      }
    }
    syncSteps();
  });
  createForm.addEventListener('change', () => syncSteps());
  steps?.querySelectorAll('[data-step]').forEach((item) => {
    item.addEventListener('click', () => {
      const field = stepFieldOf(item.dataset.step);
      if (!field) return;
      stepOverride = item.dataset.step;
      document.querySelectorAll('.help-tip').forEach((tip) => tip.blur());
      document.body.classList.add('create-step-moving');
      window.setTimeout(() => document.body.classList.remove('create-step-moving'), 400);
      const group = field.closest('details');
      if (group) group.open = true;
      syncSteps();
      field.scrollIntoView({behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth', block: 'center'});
      field.focus();
    });
    item.addEventListener('keydown', (event) => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      item.click();
    });
  });
  const cancelCreate = document.querySelector('#create-cancel');
  cancelCreate?.addEventListener('click', () => {
    stepOverride = '';
    clearCreateErrors();
    if (typeof createForm.reset === 'function') createForm.reset();
    syncSteps();
  });
  createForm.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape' || !event.target || !event.target.classList) return;
    if (!event.target.classList.contains('field-error')) return;
    event.preventDefault();
    clearFieldError(event.target);
    if (![...createForm.querySelectorAll('.field-error')].length) {
      const error = document.querySelector('#create-error');
      if (error) { error.hidden = true; error.textContent = ''; }
    }
    syncSteps();
  });
  syncSteps();
}

const commandPalette = document.getElementById('command-palette');
const paletteQuery = document.getElementById('palette-query');
const paletteList = document.getElementById('palette-list');
const paletteEmpty = document.getElementById('palette-empty');
const paletteItems = [
  {label: '概览', href: '/', keys: 'dashboard 概览'},
  {label: '虚拟机', href: '/vms', keys: 'vms 虚拟机'},
  {label: '主机', href: '/hosts', keys: 'hosts 主机'},
  {label: '集群调度', href: '/cluster', keys: 'cluster 集群'},
  {label: '镜像库', href: '/images', keys: 'images 镜像'},
  {label: '任务', href: '/jobs', keys: 'jobs 任务'},
  {label: '审计', href: '/audit', keys: 'audit 审计'},
  {label: 'Webhook', href: '/webhooks', keys: 'webhook'},
  {label: '用户', href: '/users', keys: 'users 用户 ldap'},
  {label: 'OpenAPI', href: '/api/v1', keys: 'openapi api'},
  {label: '账号安全', href: '/account/security', keys: 'account 账号'}
].filter((item) => document.querySelector('#app-nav a[href="' + item.href + '"], .account a[href="' + item.href + '"]'));
if (commandPalette && paletteQuery && paletteList && paletteItems.length) {
  let paletteIndex = 0;
  let paletteReturn = null;
  const visiblePaletteItems = () => Array.from(paletteList.querySelectorAll('[data-palette-href]'));
  const paintPalette = () => {
    const query = paletteQuery.value.trim().toLowerCase();
    const matches = paletteItems.filter((item) => (item.label + ' ' + item.keys).toLowerCase().includes(query));
    paletteIndex = Math.min(paletteIndex, Math.max(matches.length - 1, 0));
    paletteList.innerHTML = matches.map((item, index) => '<li role="presentation"><a role="option" data-palette-href="' + item.href + '" href="' + item.href + '"' + (index === paletteIndex ? ' aria-selected="true"' : '') + '>' + item.label + '</a></li>').join('');
    paletteEmpty.hidden = matches.length > 0;
    paletteList.hidden = matches.length === 0;
    visiblePaletteItems()[paletteIndex]?.scrollIntoView({block: 'nearest'});
  };
  const openPalette = () => {
    if (!commandPalette.hidden) return;
    paletteReturn = focusable(document.activeElement) ? document.activeElement : null;
    commandPalette.hidden = false;
    document.body.classList.add('palette-open');
    paletteQuery.value = '';
    paletteIndex = 0;
    paintPalette();
    paletteQuery.focus();
  };
  const focusable = (node) => {
    if (!node || node === document.body || typeof node.focus !== 'function' || node.disabled || node.tabIndex === -1 || commandPalette.contains(node)) return false;
    const box = node.getBoundingClientRect();
    return box.width > 0 && box.height > 0;
  };
  const closePalette = () => {
    if (commandPalette.hidden) return;
    const fallback = Array.from(document.querySelectorAll('.palette-open')).find(focusable);
    const back = focusable(paletteReturn) ? paletteReturn : fallback;
    commandPalette.hidden = true;
    document.body.classList.remove('palette-open');
    paletteReturn = null;
    const jobCenter = document.getElementById('job-center');
    const jobOpen = document.getElementById('job-center-open');
    if (jobCenter && !jobCenter.hidden && jobOpen) jobOpen.focus();
    else if (back) back.focus();
  };
  const movePalette = (delta) => {
    const items = visiblePaletteItems();
    if (!items.length) return;
    paletteIndex = (paletteIndex + delta + items.length) % items.length;
    items.forEach((item, index) => item.setAttribute('aria-selected', index === paletteIndex ? 'true' : 'false'));
    items[paletteIndex].scrollIntoView({block: 'nearest'});
  };
  document.querySelectorAll('.palette-open').forEach((button) => button.addEventListener('click', () => {
    const jobCenter = document.getElementById('job-center');
    if (jobCenter && !jobCenter.hidden) {
      document.querySelectorAll('#job-center [data-job-close]').forEach((close) => close.click());
    }
    openPalette();
  }));
  commandPalette.querySelector('[data-palette-close]').addEventListener('click', closePalette);
  paletteQuery.addEventListener('input', () => { paletteIndex = 0; paintPalette(); });
  const paletteComposing = (event) => event.isComposing || event.keyCode === 229;
  commandPalette.addEventListener('keydown', (event) => {
    if (paletteComposing(event)) return;
    if (event.key === 'Escape') { event.preventDefault(); closePalette(); return; }
    if (event.key === 'ArrowDown') { event.preventDefault(); movePalette(1); return; }
    if (event.key === 'ArrowUp') { event.preventDefault(); movePalette(-1); return; }
    if (event.key === 'Enter') {
      const target = visiblePaletteItems()[paletteIndex];
      if (!target) return;
      event.preventDefault();
      window.location.assign(target.getAttribute('data-palette-href'));
    }
  });
  document.addEventListener('keydown', (event) => {
    const editable = event.target && (event.target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(event.target.tagName));
    if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === 'k' && !paletteComposing(event)) {
      const jobCenter = document.getElementById('job-center');
      if (jobCenter && !jobCenter.hidden) return;
      if (editable && event.target !== paletteQuery && commandPalette.hidden) return;
      event.preventDefault();
      if (commandPalette.hidden) openPalette();
      else closePalette();
    }
  });
}

function bindDetailNav(nav) {
  const links = [...nav.querySelectorAll('a[href^="#"]')];
  if (!links.length) return;
  const targets = links.map((link) => {
    const id = decodeURIComponent(link.getAttribute('href').slice(1));
    return { link, section: document.getElementById(id) };
  }).filter((item) => item.section);
  const mark = (current) => {
    for (const item of targets) {
      const on = item === current;
      if (on) item.link.setAttribute('aria-current', 'location');
      else item.link.removeAttribute('aria-current');
    }
    const link = current && current.link;
    if (!link) return;
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const gutter = 16;
    const max = Math.max(0, nav.scrollWidth - nav.clientWidth);
    const navBox = nav.getBoundingClientRect();
    const linkBox = link.getBoundingClientRect();
    const fits = linkBox.width <= Math.max(0, navBox.width - gutter * 2);
    const edge = fits ? gutter : 0;
    let next = nav.scrollLeft;
    if (linkBox.left < navBox.left + edge) next -= navBox.left + edge - linkBox.left;
    else if (linkBox.right > navBox.right - edge) next += linkBox.right - (navBox.right - edge);
    next = Math.min(max, Math.max(0, next));
    if (Math.abs(next - nav.scrollLeft) > 1) {
      if (reduce) nav.scrollLeft = next;
      else nav.scrollTo({ left: next, behavior: 'smooth' });
    }
  };
  const current = () => {
    const pinned = targets.find((item) => item.section.id === nav.dataset.pinned);
    if (pinned) return pinned;
    const sticky = nav.closest('.detail-sticky');
    const cover = sticky ? sticky.getBoundingClientRect().bottom : nav.getBoundingClientRect().bottom;
    const line = cover + 16;
    let active = targets[0];
    for (const item of targets) {
      const heading = item.section.querySelector('h2, h3') || item.section;
      if (heading.getBoundingClientRect().top <= line) active = item;
    }
    return active;
  };
  const scroller = () => nav.closest('main') || document.scrollingElement || document.documentElement;
  const reveal = (item) => {
    if (!item) return;
    const box = scroller();
    const sticky = nav.closest('.detail-sticky');
    const stickyBox = (sticky || nav).getBoundingClientRect();
    const margin = parseFloat(getComputedStyle(item.section).marginTop) || 0;
    const heading = item.section.querySelector('h2, h3') || item.section;
    const line = stickyBox.bottom + 16;
    const maxTop = Math.max(0, box.scrollHeight - box.clientHeight);
    const nextTop = Math.min(maxTop, Math.max(0, box.scrollTop + heading.getBoundingClientRect().top - (stickyBox.bottom + 16) + margin + 4));
    box.scrollTo({ top: nextTop, behavior: 'auto' });
    nav.dataset.pinnedTop = String(box.scrollTop);
    if (heading.getBoundingClientRect().top - line > 24) {
      delete nav.dataset.pinned;
      delete nav.dataset.pinnedTop;
      const visible = current();
      mark(visible);
      const href = visible ? '#' + visible.section.id : '';
      if (href && location.hash !== href) history.replaceState(null, '', href);
    } else mark(item);
  };
  nav.addEventListener('click', (event) => {
    const link = event.target.closest('a[href^="#"]');
    if (!link || !nav.contains(link)) return;
    const item = targets.find((entry) => entry.link === link);
    if (!item) return;
    event.preventDefault();
    const href = link.getAttribute('href');
    if (location.hash !== href) history.pushState(null, '', href);
    delete nav.dataset.pinned;
    reveal(item);
  });
  let frame = 0;
  const sync = () => {
    if (frame) return;
    frame = window.requestAnimationFrame(() => {
      frame = 0;
      mark(current());
    });
  };
  if (!nav.dataset.navBound) {
    nav.dataset.navBound = '1';
    const box = nav.closest('main') || document;
    box.addEventListener('scroll', () => {
      if (nav.dataset.pinned) {
        if (Math.abs(box.scrollTop - Number(nav.dataset.pinnedTop || 0)) > 48) delete nav.dataset.pinned;
        else return;
      }
      const item = current();
      mark(item);
      const href = item ? '#' + item.section.id : '';
      if (href && location.hash !== href) history.replaceState(null, '', href);
    }, { passive: true });
    window.addEventListener('resize', sync);
    window.addEventListener('hashchange', () => {
      const item = targets.find((entry) => '#' + entry.section.id === location.hash);
      if (item) { nav.dataset.pinned = item.section.id; reveal(item); }
      else sync();
    });
  }
  const initial = targets.find((entry) => '#' + entry.section.id === location.hash);
  if (initial) {
    nav.dataset.pinned = initial.section.id;
    mark(initial);
    window.requestAnimationFrame(() => reveal(initial));
  } else sync();
}

document.querySelectorAll('.detail-nav').forEach(bindDetailNav);

const jobCenter = document.getElementById('job-center');
const jobCenterOpen = document.getElementById('job-center-open');
if (jobCenter && jobCenterOpen) {
  const jobList = jobCenter.querySelector('[data-job-list]');
  const jobEmpty = jobCenter.querySelector('[data-job-empty]');
  const jobSummary = jobCenter.querySelector('[data-job-summary]');
  const jobCount = jobCenterOpen.querySelector('[data-job-count]');
  const jobEndpoint = jobCenterOpen.getAttribute('data-job-recent');
  let jobReturn = null;
  let jobSnapshot = null;
  const jobFocusable = (node) => {
    if (!node || node === document.body || typeof node.focus !== 'function' || node.disabled || node.tabIndex === -1 || jobCenter.contains(node)) return false;
    const box = node.getBoundingClientRect();
    return box.width > 0 && box.height > 0;
  };
  const paintJobCount = (active) => {
    const count = Number(active) || 0;
    jobCount.textContent = String(count);
    jobCount.hidden = count < 1;
    jobCenterOpen.setAttribute('aria-label', count > 0 ? '任务中心，' + count + ' 个运行或排队' : '任务中心');
  };
  const paintJobs = (payload) => {
    const jobs = Array.isArray(payload.jobs) ? payload.jobs : [];
    paintJobCount(payload.active);
    const running = Number(payload.running) || 0;
    const queued = Number(payload.queued) || 0;
    jobSummary.textContent = running + queued > 0 ? '运行中 ' + running + ' · 排队 ' + queued : '没有运行中或排队的任务';
    jobList.innerHTML = jobs.map((job) => {
      const status = String(job.status || '');
      return '<li><a href="' + String(job.href || '/jobs') + '"><span class="job-status-dot" data-status="' + status + '"></span><span class="job-row-main"><span class="job-row-title"><strong></strong><span class="pill"></span></span><span class="job-row-meta"></span><span class="job-row-error" hidden></span></span></a></li>';
    }).join('');
    const links = jobList.querySelectorAll('a');
    jobs.forEach((job, index) => {
      const link = links[index];
      if (!link) return;
      const status = String(job.status || '');
      link.querySelector('strong').textContent = String(job.label || '任务');
      const pill = link.querySelector('.pill');
      pill.textContent = String(job.status_name || status);
      pill.className = 'pill ' + (status === 'failed' || status === 'cancelled' ? 'bad' : status === 'queued' ? 'warn' : status === 'running' || status === 'succeeded' ? 'ok' : 'muted');
      link.querySelector('.job-row-meta').textContent = [job.kind_name, job.target, job.created, job.elapsed].filter(Boolean).join(' · ');
      const error = link.querySelector('.job-row-error');
      const message = status === 'failed' || status === 'cancelled' ? String(job.error || '').trim() : '';
      error.hidden = message === '';
      error.textContent = message;
    });
    jobEmpty.hidden = jobs.length > 0;
    if (jobEmpty.hidden) delete jobEmpty.dataset.state;
    else jobEmpty.dataset.state = "empty";
    jobList.hidden = jobs.length === 0;
  };
  const loadJobs = async () => {
    if (!jobEndpoint || document.hidden) return;
    try {
      const response = await fetch(jobEndpoint, { headers: { Accept: 'application/json' }, credentials: 'same-origin' });
      if (!response.ok) return;
      const payload = await response.json();
      jobSnapshot = payload;
      paintJobs(payload);
    } catch (error) {
      if (jobSnapshot) {
        paintJobs(jobSnapshot);
        if (jobSummary) jobSummary.textContent = '刷新失败，仍显示上次任务。';
        return;
      }
      if (jobSummary) jobSummary.textContent = '最近任务暂时不可用。';
      if (jobEmpty) {
        jobEmpty.hidden = false;
        jobEmpty.dataset.state = "error";
        jobEmpty.textContent = '最近任务暂时不可用。打开任务队列查看全部。';
      }
      if (jobList) jobList.hidden = true;
    }
  };
  const placeJobDrawer = () => {
    const bar = document.querySelector('.topbar');
    if (!bar) return;
    document.documentElement.style.setProperty('--topbar-bottom', Math.ceil(bar.getBoundingClientRect().bottom) + 'px');
  };
  const openJobCenter = () => {
    if (!jobCenter.hidden) return;
    const commandPalette = document.getElementById('command-palette');
    if (commandPalette && !commandPalette.hidden) {
      const close = commandPalette.querySelector('[data-palette-close]');
      if (close) close.click();
    }
    placeJobDrawer();
    jobReturn = jobFocusable(document.activeElement) ? document.activeElement : jobCenterOpen;
    jobCenter.hidden = false;
    jobCenterOpen.setAttribute('aria-expanded', 'true');
    document.body.classList.add('job-center-open');
    const close = jobCenter.querySelector('.job-drawer-head [data-job-close]');
    if (close) close.focus();
    loadJobs();
  };
  const closeJobCenter = () => {
    if (jobCenter.hidden) return;
    jobCenter.hidden = true;
    jobCenterOpen.setAttribute('aria-expanded', 'false');
    document.body.classList.remove('job-center-open');
    const back = jobFocusable(jobReturn) ? jobReturn : jobCenterOpen;
    jobReturn = null;
    if (back) back.focus();
  };
  const jobItems = () => Array.from(jobCenter.querySelectorAll('.job-drawer-list a, .job-drawer-foot a'));
  jobCenterOpen.addEventListener('click', openJobCenter);
  jobCenterOpen.addEventListener('keydown', (event) => {
    if (event.key !== 'ArrowDown' || event.altKey || event.metaKey || event.ctrlKey) return;
    event.preventDefault();
    openJobCenter();
  });
  jobCenter.querySelectorAll('[data-job-close]').forEach((button) => button.addEventListener('click', closeJobCenter));
  jobCenter.addEventListener('keydown', (event) => {
    if (event.isComposing || event.keyCode === 229) return;
    if (event.key === 'Escape') { event.preventDefault(); closeJobCenter(); return; }
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    const items = jobItems();
    if (!items.length) return;
    const current = items.indexOf(document.activeElement);
    if (current < 0 && event.key === 'ArrowUp') return;
    event.preventDefault();
    const next = event.key === 'ArrowDown' ? Math.min(items.length - 1, current + 1) : Math.max(0, current - 1);
    items[next].focus();
  });
  document.addEventListener('visibilitychange', () => { if (!document.hidden) loadJobs(); });
  window.setInterval(loadJobs, 15000);
  window.addEventListener('resize', placeJobDrawer);
  loadJobs();
}

const vmRows = [...document.querySelectorAll('.vm-table tbody tr[data-vm-row]')];
if (vmRows.length) {
  const moveVMRow = (from, step) => {
    const index = vmRows.indexOf(from);
    if (index < 0) return;
    const next = vmRows[(index + step + vmRows.length) % vmRows.length];
    next.focus();
  };
  vmRows.forEach((row) => {
    row.addEventListener('keydown', (event) => {
      if (event.target !== row) return;
      if (event.key === 'ArrowDown') { event.preventDefault(); moveVMRow(row, 1); }
      else if (event.key === 'ArrowUp') { event.preventDefault(); moveVMRow(row, -1); }
      else if (event.key === 'Home') { event.preventDefault(); vmRows[0].focus(); }
      else if (event.key === 'End') { event.preventDefault(); vmRows[vmRows.length - 1].focus(); }
      else if (event.key === 'Enter') {
        const open = row.querySelector('a.vm-name');
        if (!open) return;
        event.preventDefault();
        open.click();
      }
    });
  });
}
