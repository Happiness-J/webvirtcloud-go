'use strict';

document.addEventListener('click', (event) => {
  const button = event.target.closest('button[data-confirm]');
  if (!button || button.dataset.confirmed === 'yes') return;
  const form = button.form;
  if (form && !form.checkValidity()) return;
  event.preventDefault();
  showChangePreview(button);
});

function showChangePreview(button) {
  document.querySelector('.change-preview')?.remove();
  const dialog = document.createElement('section');
  dialog.className = 'panel change-preview';
  dialog.tabIndex = -1;
  const impact = safePreviewText(button.dataset.confirm || '确定继续吗？');
  dialog.innerHTML = '<h2>确认变更 <button type="button" class="help-tip" aria-label="说明" data-tip="提交前先看这次操作会影响什么。这里只显示动作和影响，不会显示连接地址、密钥或口令。">?</button></h2><p class="hint">用来在危险操作真正提交前再确认一次。确认后才会继续。</p><p><strong>动作</strong> ' + escapePreview(button.textContent.trim()) + '</p><p><strong>影响</strong> ' + escapePreview(impact) + '</p><div class="actions"><button type="button" class="btn" data-preview-cancel>返回</button><button type="button" class="btn danger" data-preview-continue>确认并继续</button></div>';
  button.closest('section, form, body').prepend(dialog);
  dialog.querySelector('[data-preview-cancel]').addEventListener('click', () => dialog.remove());
  dialog.querySelector('[data-preview-continue]').addEventListener('click', () => {
    button.dataset.confirmed = 'yes';
    button.click();
    delete button.dataset.confirmed;
  });
  dialog.focus();
}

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
    batchForm.querySelectorAll('[data-batch-field]').forEach((field) => {
      field.classList.toggle('hidden', field.dataset.batchField !== batchAction.value);
    });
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
      output.textContent = job.output || '（暂无输出）';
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
    ctx.strokeStyle = '#d5e0ea';
    ctx.beginPath(); ctx.moveTo(0, canvas.height - 1); ctx.lineTo(canvas.width, canvas.height - 1); ctx.stroke();
    ctx.strokeStyle = '#2f80ed'; ctx.lineWidth = 2 * devicePixelRatio; ctx.beginPath();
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
    const href = host.Host && host.Host.ID && vm.Name ? '/hosts/' + encodeURIComponent(host.Host.ID) + '/vms/' + encodeURIComponent(vm.Name) : '';
    if ((name.getAttribute('href') || '') !== href) {
      if (href) name.href = href; else name.removeAttribute('href');
    }
    const pill = card.querySelector('.pill');
    const state = stateLabels[vm.State] || vm.State || '-';
    if (pill.textContent !== state) pill.textContent = state;
    pill.classList.toggle('ok', vm.State === 'running');
    pill.classList.toggle('muted', vm.State !== 'running');
    const memory = vm.Memory || '-';
    const memoryNode = card.querySelector('.memory');
    if (memoryNode.textContent !== memory) memoryNode.textContent = memory;
    const diskNode = card.querySelector('.disk');
    if (diskNode.textContent !== diskText) diskNode.textContent = diskText;
    const cpuNode = card.querySelector('.cpu');
    if (cpuNode.textContent !== cpuText) cpuNode.textContent = cpuText;
    card.querySelector('.meter span').style.width = (vm.Usage || 0) + '%';
    draw(card, values);
  };
  const render = (payload) => {
    const root = board.querySelector('.resource-groups') || board.appendChild(Object.assign(document.createElement('div'), {className:'resource-groups'}));
    const seenHosts = new Set();
    (payload.hosts || []).forEach((host) => {
      const hostKey = host.Host && host.Host.ID ? host.Host.ID : (host.Host && host.Host.Name ? host.Host.Name : 'host');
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
      const hostName = host.Host && host.Host.Name ? host.Host.Name : '主机';
      if (title.textContent !== hostName) title.textContent = hostName;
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
      (host.Domains || []).forEach((vm) => {
        const key = hostKey + ':' + vm.Name;
        seen.add(key);
        const values = (history.get(key) || []).concat(vm.Usage || 0).slice(-30);
        history.set(key, values);
        const now = Date.now();
        const previous = cpuSamples.get(key);
        cpuSamples.set(key, {time: now, cpu: vm.CPUTimeNanos || 0});
        const previousDisk = diskSamples.get(key);
        diskSamples.set(key, {time: now, read: vm.BlockReadBytes || 0, write: vm.BlockWriteBytes || 0});
        let cpuText = vm.CPU || '-';
        if (previous && vm.CPUTimeNanos > previous.cpu && now > previous.time) {
          const elapsed = (now - previous.time) * 1000000;
          const vcpus = Math.max(1, vm.VCPUs || 1);
          const percent = Math.max(0, Math.min(100 * vcpus, ((vm.CPUTimeNanos - previous.cpu) / elapsed) * 100));
          cpuText = '当前 ' + percent.toFixed(1) + '% · ' + (vm.CPU || '');
        }
        let diskText = vm.Disk || '-';
        if (previousDisk && now > previousDisk.time && vm.BlockReadBytes >= previousDisk.read && vm.BlockWriteBytes >= previousDisk.write) {
          const elapsed = now - previousDisk.time;
          const read = rateText(vm.BlockReadBytes - previousDisk.read, elapsed);
          const write = rateText(vm.BlockWriteBytes - previousDisk.write, elapsed);
          if (read && write) diskText += ' · 读 ' + read + ' / 写 ' + write;
        }
        let card = grid.querySelector('article[data-vm="' + CSS.escape(key) + '"]');
        if (!card) {
          card = document.createElement('article');
          card.className = 'resource-card';
          card.dataset.vm = key;
          card.innerHTML = '<header><strong><a></a></strong><span class="pill"></span></header><dl><div><dt>内存</dt><dd class="memory"></dd></div><div><dt>磁盘</dt><dd class="disk"></dd></div><div><dt>CPU</dt><dd class="cpu"></dd></div></dl><canvas aria-label="内存趋势"></canvas><div class="meter"><span></span></div>';
          grid.appendChild(card);
        }
        fillCard(card, host, vm, values, cpuText, diskText);
      });
      [...grid.querySelectorAll('article.resource-card')].forEach((card) => {
        if (!seen.has(card.dataset.vm)) card.remove();
      });
      let empty = grid.querySelector(':scope > .empty');
      if (!host.Domains || host.Domains.length === 0) {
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
  const canvas = document.getElementById('vm-history');
  if (!canvas) return;
  const sizeCanvas = () => {
    const rect = canvas.getBoundingClientRect();
    canvas.width = Math.max(320, Math.floor(rect.width * devicePixelRatio));
    canvas.height = Math.floor(120 * devicePixelRatio);
  };
  const emptyState = (message) => {
    sizeCanvas();
    const ctx = canvas.getContext('2d');
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.fillStyle = '#66758c';
    ctx.font = `${13 * devicePixelRatio}px sans-serif`;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(message, canvas.width / 2, canvas.height / 2);
  };
  fetch(canvas.dataset.url, {credentials:'same-origin', headers:{'Accept':'application/json'}}).then(r => r.ok ? r.json() : null).then(payload => {
    const samples = payload && payload.samples || [];
    if (samples.length === 0) { emptyState('暂无 24 小时历史数据'); return; }
    const values = samples.map(sample => sample.MemoryPercent || 0);
    sizeCanvas();
    const ctx = canvas.getContext('2d');
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.strokeStyle = '#2f80ed'; ctx.lineWidth = 2 * devicePixelRatio; ctx.beginPath();
    values.forEach((value, index) => {
      const x = values.length < 2 ? 0 : index / (values.length - 1) * canvas.width;
      const y = canvas.height - Math.max(0, Math.min(100, value)) / 100 * canvas.height;
      if (index === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
    });
    ctx.stroke();
  }).catch(() => { emptyState('历史数据暂时不可用'); });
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
  const width = Math.min(260, window.innerWidth - 24);
  const rect = tip.getBoundingClientRect();
  const margin = 12;
  const overflowsRight = rect.left + width > window.innerWidth - margin;
  const fitsLeft = rect.right - width >= margin;
  if (!tip.hasAttribute('data-tip-side')) tip.classList.toggle('tip-left', overflowsRight && fitsLeft);
  tip.style.setProperty('--tip-shift', '0px');
  tip.style.setProperty('--tip-drop', '0px');
  const bubble = tipHeight(tip);
  const header = document.querySelector('header.topbar') || document.querySelector('header');
  const headerBottom = header ? header.getBoundingClientRect().bottom : 0;
  const roomAbove = rect.top - Math.max(margin, headerBottom);
  const blockedAbove = roomAbove < bubble + 8;
  const heading = tip.closest('h1, h2, h3');
  const headingRight = headingTextRight(heading, rect.top, rect.right);
  const besideLeft = clearBesideLeft(heading, rect, bubble, headingRight + 16, width);
  const fitsRightOfHeading = heading && besideLeft + width <= window.innerWidth - margin;
  const anchorLeft = heading ? Math.max(margin, Math.min(rect.left, headingRight - width)) : rect.left;
  const leftCoversHeading = tip.getAttribute('data-tip-side') === 'left' && heading && anchorLeft < heading.getBoundingClientRect().left + 48;
  const coversPrevious = bubbleCoversHeading(rect, bubble, heading, anchorLeft);
  const coversHintAbove = bubbleCoversHint(rect, bubble, heading, anchorLeft);
  const besideStillCovers = fitsRightOfHeading && (bubbleCoversHeading(rect, bubble, heading, besideLeft) || bubbleCoversHint(rect, bubble, heading, besideLeft));
  const shiftedTop = rect.top - 24 - bubble;
  const underHeader = headerBottom > 0 && rect.top - bubble - 8 < headerBottom;
  const roomBelow = window.innerHeight - rect.bottom - 52;
  const belowLeavesView = roomBelow < bubble + 8;
  const aboveLeavesView = rect.top - 24 - bubble < 12;
  const placeBeside = fitsRightOfHeading && !besideStillCovers && (blockedAbove || underHeader || leftCoversHeading || coversPrevious || coversHintAbove || belowLeavesView || aboveLeavesView);
  if (placeBeside) {
    tip.classList.remove('tip-left', 'tip-below');
    tip.style.setProperty('--tip-shift', (besideLeft - anchorLeft) + 'px');
  } else if (fitsRightOfHeading && (blockedAbove || underHeader || leftCoversHeading || coversPrevious || coversHintAbove || besideStillCovers || belowLeavesView || aboveLeavesView)) {
    tip.classList.remove('tip-left', 'tip-below');
    tip.style.setProperty('--tip-shift', (besideLeft - anchorLeft) + 'px');
  } else if (tip.getAttribute('data-tip-side') === 'left' && (blockedAbove || leftCoversHeading || coversPrevious || coversHintAbove || besideStillCovers)) {
    tip.classList.add('tip-below');
  }
  if (!tip.classList.contains('tip-below') && !placeBeside) tip.classList.toggle('tip-below', (blockedAbove || coversPrevious || coversHintAbove) && !fitsRightOfHeading && !belowLeavesView);
  if (tip.classList.contains('tip-below')) nudgeTipBelowContent(tip, rect, width);
  else nudgeTipAboveContent(tip, rect, width, bubble);
  const placedShift = parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0;
  if (!tip.classList.contains('tip-below') && placedShift > 0 && heading && !aboveLeavesView) {
    const placedLeft = anchorLeft + placedShift;
    const placedTop = rect.top - 24 - bubble;
    const shiftedStillCovers = bubbleCoversHeading(rect, bubble, heading, placedLeft, placedTop) || bubbleCoversHint(rect, bubble, heading, placedLeft, placedTop);
    const shiftedCoversEarlier = shiftedStillCovers || shiftedBubbleCoversEarlier(rect, bubble, heading, placedLeft, placedTop);
    if (shiftedStillCovers || shiftedCoversEarlier) {
      tip.classList.remove('tip-left');
      tip.classList.add('tip-below');
      tip.style.setProperty('--tip-shift', '0px');
      nudgeTipBelowContent(tip, rect, width);
    }
  }
  tip.classList.toggle('tip-clear', tip.classList.contains('tip-below') && (parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0) > 0);
  if (!overflowsRight || fitsLeft) {
    keepTipInView(tip, rect);
    return;
  }
  const minLeft = margin;
  const shift = Math.min(0, minLeft - rect.left);
  tip.style.setProperty('--tip-shift', shift + 'px');
  keepTipInView(tip, rect);
}


function shiftedBubbleCoversEarlier(rect, height, heading, anchorLeft, bubbleTop) {
  if (!heading) return false;
  const top = bubbleTop == null ? rect.top - height - 8 : bubbleTop;
  const left = anchorLeft == null ? rect.left : anchorLeft;
  const bottom = top + height;
  const right = left + Math.min(260, window.innerWidth - 24);
  const root = heading.closest('section, details, main') || document.body;
  const nodes = [...root.querySelectorAll('h1, h2, h3, p.hint')];
  for (const node of nodes) {
    if (node === heading || heading.contains(node)) continue;
    const box = node.getBoundingClientRect();
    if (box.width === 0 || box.bottom <= top || box.top >= bottom) continue;
    if (box.top >= rect.top - 1) continue;
    if (bubbleOverlapsLines(node, top, bottom, left, right)) return true;
  }
  return false;
}
function keepTipInView(tip, rect) {
  const shown = parseFloat(getComputedStyle(tip, '::after').width);
  if (!(shown > 0)) return;
  const anchorLeft = rect.left + (parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0);
  const maxShift = Math.max(0, window.innerWidth - 12 - shown - rect.left);
  const current = parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0;
  if (anchorLeft + shown > window.innerWidth - 12 && current > maxShift) {
    tip.style.setProperty('--tip-shift', maxShift + 'px');
  }
}




function nudgeTipAboveContent(tip, rect, width, bubbleHeight) {
  const heading = tip.closest('h1, h2, h3');
  if (!heading || tip.classList.contains('tip-below')) return;
  const root = heading.closest('section, details, main') || document.body;
  const anchorLeft = rect.left + (parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0);
  const top = rect.top - bubbleHeight - 8;
  const bottom = rect.top - 4;
  if (bottom <= top) return;
  const earlier = [...root.querySelectorAll('h1, h2, h3, p.hint')].filter((node) => {
    if (node === heading || heading.contains(node)) return false;
    const box = node.getBoundingClientRect();
    return box.width > 0 && box.bottom > top && box.top < bottom;
  });
  let shift = 0;
  for (const node of earlier) {
    const box = node.getBoundingClientRect();
    const lines = node.tagName === 'P' ? paragraphLineRights(node, top, bottom - top) : headingLineRights(node, top, bottom - top);
    const rights = lines.length > 0 ? lines.map((line) => line.right) : [node.tagName === 'P' ? paragraphTextRight(node, top, box.right, bottom - top) : headingTextRight(node, box.top, box.right, bottom - top)];
    const overlapping = rights.filter((right) => !(anchorLeft + width <= box.left || anchorLeft >= right));
    if (overlapping.length === 0) continue;
    const candidate = Math.max(...overlapping) + 16 - anchorLeft;
    if (candidate > shift) shift = candidate;
  }
  if (shift <= 0) return;
  const maxShift = Math.max(0, window.innerWidth - 12 - width - anchorLeft);
  if (shift > maxShift) return;
  const nextShift = (parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0) + shift;
  const movedTop = rect.top - 24 - bubbleHeight;
  if (movedTop < 12 && rect.left + nextShift + width <= window.innerWidth - 12) return;
  tip.style.setProperty('--tip-shift', nextShift + 'px');
}

function nudgeTipBelowContent(tip, rect, width) {
  const heading = tip.closest('h1, h2, h3');
  if (!heading) return;
  const hint = heading.nextElementSibling;
  const next = heading.parentElement ? heading.parentElement.nextElementSibling : null;
  const nextTitle = next ? next.querySelector('h1, h2, h3') : null;
  const targets = [hint, nextTitle].filter(Boolean);
  if (targets.length === 0) return;
  const below = tip.classList.contains('tip-below');
  const top = below ? rect.top + 52 + (parseFloat(tip.style.getPropertyValue('--tip-drop')) || 0) : rect.bottom + 8;
  const bubbleHeight = tipHeight(tip);
  let shift = 0;
  const anchorLeft = below ? rect.left : rect.left + (parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0);
  const root = heading.closest('section, details, main') || document.body;
  const reachBottom = top + bubbleHeight;
  const later = [...root.querySelectorAll('h1, h2, h3, p.hint')].filter((node) => {
    if (node === heading || heading.contains(node)) return false;
    return node.getBoundingClientRect().top >= top - 1;
  });
  for (const node of [...targets, ...later]) {
    const box = node.getBoundingClientRect();
    if (box.width === 0 || box.bottom <= top || box.top >= reachBottom) continue;
    const lines = node.tagName === 'P' ? paragraphLineRights(node, top, bubbleHeight) : headingLineRights(node, top, bubbleHeight);
    if (lines.length === 0) {
      const textRight = node.tagName === 'P' ? paragraphTextRight(node, top, box.right, bubbleHeight) : headingTextRight(node, box.top, box.right, bubbleHeight);
      if (anchorLeft + width <= box.left || anchorLeft >= textRight) continue;
      const candidate = textRight + 16 - anchorLeft;
      if (candidate > shift) shift = candidate;
      continue;
    }
    const textRight = lines.reduce((max, line) => Math.max(max, line.right), box.left);
    if (textRight > box.left && anchorLeft >= textRight) continue;
    if (lines.every((line) => line.right <= box.left)) continue;
    if (node.tagName !== 'P') {
      const controls = [...node.querySelectorAll('button, a')].map((item) => item.getBoundingClientRect()).filter((item) => item.bottom > top && item.top < reachBottom);
      if (controls.length > 0 && controls.every((item) => anchorLeft < item.right && anchorLeft + width > box.left)) {
        const candidate = Math.max(...controls.map((item) => item.right)) + 16 - anchorLeft;
        if (candidate > shift) shift = candidate;
      }
    }
    const overlapping = lines.filter((line) => !(anchorLeft + width <= box.left || anchorLeft >= line.right));
    if (overlapping.length > 0 && overlapping.length < lines.length) {
      const cleared = overlapping.every((line) => line.right <= box.left);
      if (!cleared) {
        const candidate = Math.max(...overlapping.map((line) => line.right)) + 16 - anchorLeft;
        if (candidate > shift) shift = candidate;
      }
      continue;
    }
    for (const line of lines) {
      let lineRight = line.right;
      if (node.tagName !== 'P') {
        const control = [...node.querySelectorAll('button, a')].find((item) => Math.abs(item.getBoundingClientRect().top - line.top) < 8);
        if (control) lineRight = Math.max(lineRight, control.getBoundingClientRect().right);
      }
      if (anchorLeft + width <= box.left || anchorLeft >= lineRight) continue;
      const candidate = lineRight + 16 - anchorLeft;
      if (candidate > shift) shift = candidate;
    }
  }
  if (shift === 0) return;
  const maxShift = Math.max(0, window.innerWidth - 12 - width - anchorLeft);
  if (shift > maxShift) {
    const covered = [...targets, ...later].filter((node) => {
      const box = node.getBoundingClientRect();
      if (box.width === 0 || box.bottom <= top || box.top >= reachBottom) return false;
      const lines = node.tagName === 'P' ? paragraphLineRights(node, top, bubbleHeight) : headingLineRights(node, top, bubbleHeight);
      if (lines.length === 0) return anchorLeft < (node.tagName === 'P' ? paragraphTextRight(node, top, box.right, bubbleHeight) : headingTextRight(node, box.top, box.right, bubbleHeight));
      return lines.some((line) => anchorLeft < line.right && anchorLeft + width > box.left);
    });
    const floor = covered.length ? covered : targets;
    const currentDrop = parseFloat(tip.style.getPropertyValue('--tip-drop')) || 0;
    const drop = Math.max(...floor.map((node) => node.getBoundingClientRect().bottom)) + 8 - (rect.top + 52);
    tip.style.setProperty('--tip-shift', '0px');
    const visibleDrop = Math.min(Math.max(currentDrop, drop), Math.max(0, window.innerHeight - rect.top - 52 - bubbleHeight - 8));
    tip.style.setProperty('--tip-drop', visibleDrop + 'px');
    if (visibleDrop > currentDrop + 1) nudgeTipBelowContent(tip, rect, width);
    return;
  }
  tip.style.setProperty('--tip-shift', Math.min((parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0) + shift, maxShift) + 'px');
}

function clearBesideLeft(heading, rect, bubble, start, width) {
  if (!heading) return start;
  const top = rect.top - bubble - 8;
  const bottom = rect.top - 4;
  const root = heading.closest('section, details, main') || document.body;
  const nodes = [...root.querySelectorAll('h1, h2, h3, p.hint')].filter((node) => {
    if (node === heading || heading.contains(node)) return false;
    const box = node.getBoundingClientRect();
    return box.width > 0 && box.bottom > top && box.top < bottom;
  });
  let left = start;
  for (let pass = 0; pass < 6; pass++) {
    let blocked = left;
    for (const node of nodes) {
      const lines = node.tagName === 'P' ? paragraphLineRights(node, top, bottom - top) : headingLineRights(node, top, bottom - top);
      for (const line of lines) {
        if (line.top >= bottom || line.top + 4 <= top || line.right <= line.left) continue;
        if (left < line.right && left + width > line.left) blocked = Math.max(blocked, line.right + 16);
      }
    }
    if (blocked === left) break;
    left = blocked;
  }
  return left;
}
function bubbleOverlapsLines(node, top, bottom, left, right) {
  const lines = node.tagName === 'P' ? paragraphLineRights(node, top, bottom - top) : headingLineRights(node, top, bottom - top);
  if (lines.length === 0) {
    const box = node.getBoundingClientRect();
    return !(right < box.left || left > box.right || bottom < box.top || top > box.bottom);
  }
  return lines.some((line) => line.top < bottom && line.top + 4 > top && !(right <= line.left || left >= line.right) && line.right > line.left);
}
function bubbleCoversHint(rect, height, heading, anchorLeft, bubbleTop) {
  if (!heading) return false;
  const top = bubbleTop == null ? rect.top - height - 8 : bubbleTop;
  const left = anchorLeft == null ? rect.left : anchorLeft;
  const bottom = rect.top - 4;
  const right = left + Math.min(260, window.innerWidth - 24);
  let node = heading.previousElementSibling;
  while (node && !/^(H1|H2|H3|P|DIV)$/.test(node.tagName)) node = node.previousElementSibling;
  if (!node || node.tagName !== 'P') return false;
  const box = node.getBoundingClientRect();
  if (box.width === 0 || box.bottom > rect.top) return false;
  return bubbleOverlapsLines(node, top, bottom, left, right);
}
function bubbleCoversHeading(rect, height, heading, anchorLeft, bubbleTop) {
  if (!heading) return false;
  const top = bubbleTop == null ? rect.top - height - 8 : bubbleTop;
  const left = anchorLeft == null ? rect.left : anchorLeft;
  const bottom = rect.top - 4;
  const right = left + Math.min(260, window.innerWidth - 24);
  const root = heading.closest('section, details, main') || document.body;
  const titles = [...root.querySelectorAll('h1, h2, h3')];
  const index = titles.indexOf(heading);
  for (let i = index - 1; i >= 0 && i > index - 3; i--) {
    const box = titles[i].getBoundingClientRect();
    if (box.width === 0) continue;
    if (bubbleOverlapsLines(titles[i], top, bottom, left, right)) return true;
  }
  return false;
}

function paragraphLineRights(paragraph, tipTop, bubbleHeight) {
  const range = document.createRange();
  const reach = bubbleHeight > 0 ? bubbleHeight : 220;
  const lines = [];
  for (const node of paragraph.childNodes) {
    if (node.nodeType !== Node.TEXT_NODE || !node.textContent.trim()) continue;
    range.selectNodeContents(node);
    for (const box of range.getClientRects()) {
      if (box.bottom <= tipTop || box.top >= tipTop + reach) continue;
      const line = lines.find((item) => Math.abs(item.top - box.top) < 2);
      if (line) {
        line.right = Math.max(line.right, box.right);
        line.left = Math.min(line.left, box.left);
      } else lines.push({top: box.top, left: box.left, right: box.right});
    }
  }
  return lines;
}
function headingLineRights(heading, tipTop, bubbleHeight) {
  const range = document.createRange();
  const reach = bubbleHeight > 0 ? bubbleHeight : 220;
  const lines = [];
  for (const node of heading.childNodes) {
    if (node.nodeType !== Node.TEXT_NODE || !node.textContent.trim()) continue;
    range.selectNodeContents(node);
    for (const box of range.getClientRects()) {
      if (box.bottom <= tipTop || box.top >= tipTop + reach) continue;
      const line = lines.find((item) => Math.abs(item.top - box.top) < 2);
      if (line) {
        line.right = Math.max(line.right, box.right);
        line.left = Math.min(line.left, box.left);
      } else lines.push({top: box.top, left: box.left, right: box.right});
    }
  }
  return lines;
}
function paragraphTextRight(paragraph, tipTop, fallback, bubbleHeight) {
  const range = document.createRange();
  const reach = bubbleHeight > 0 ? bubbleHeight : 220;
  const lines = [];
  for (const node of paragraph.childNodes) {
    if (node.nodeType !== Node.TEXT_NODE || !node.textContent.trim()) continue;
    range.selectNodeContents(node);
    for (const box of range.getClientRects()) {
      if (box.bottom <= tipTop || box.top >= tipTop + reach) continue;
      const line = lines.find((item) => Math.abs(item.top - box.top) < 2);
      if (line) {
        line.right = Math.max(line.right, box.right);
        line.left = Math.min(line.left, box.left);
      } else lines.push({top: box.top, left: box.left, right: box.right});
    }
  }
  if (lines.length === 0) return fallback;
  lines.sort((a, b) => a.top - b.top);
  const covered = lines.filter((line) => line.top < tipTop + reach);
  const shortest = covered.reduce((min, line) => Math.min(min, line.right), covered[0].right);
  return shortest;
}
function headingTextRight(heading, tipRight, fallback, reach) {
  if (!heading) return fallback;
  const range = document.createRange();
  const boxes = [];
  for (const node of heading.childNodes) {
    if (node.nodeType !== Node.TEXT_NODE || !node.textContent.trim()) continue;
    range.selectNodeContents(node);
    boxes.push(...range.getClientRects());
  }
  const limit = reach > 0 ? tipRight + reach : tipRight + 8;
  let right = 0;
  for (const box of boxes) {
    if (box.bottom < tipRight - 8 || box.top > limit) continue;
    right = Math.max(right, box.right);
  }
  return right || fallback;
}
function tipHeight(tip) {
  const after = getComputedStyle(tip, '::after');
  const measured = parseFloat(after.height);
  const width = Math.min(260, window.innerWidth - 24);
  const probe = document.createElement('div');
  probe.style.cssText = 'position:absolute;visibility:hidden;box-sizing:border-box;width:' + width + 'px;padding:10px 12px;font-size:13px;font-weight:450;line-height:1.45;white-space:normal;overflow-wrap:anywhere;';
  probe.textContent = tip.getAttribute('data-tip') || '';
  document.body.appendChild(probe);
  const wrapped = probe.getBoundingClientRect().height;
  probe.remove();
  if (measured > 0) return Math.max(measured, wrapped);
  return wrapped > 0 ? wrapped : Math.min(220, Math.max(72, (tip.getAttribute('data-tip') || '').length));
}
document.querySelectorAll('.help-tip').forEach((tip) => {
  if (!tip.hasAttribute('tabindex')) tip.tabIndex = 0;
  tip.addEventListener('click', (event) => { event.preventDefault(); event.stopPropagation(); placeHelpTip(tip); tip.focus(); });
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
  createForm.addEventListener('submit', (event) => {
    const error = document.querySelector('#create-error');
    let first = null;
    for (const field of createForm.querySelectorAll('[required], [pattern]')) {
      field.classList.remove('field-error');
      field.setCustomValidity('');
      if (!fieldValueValid(field)) {
        const label = field.dataset.label || '这一项';
        field.setCustomValidity(field.hasAttribute('required') && field.value.trim() === ''
          ? `请填写${label}。`
          : `${label}请填写符合格式的数字。`);
        field.classList.add('field-error');
        const group = field.closest('details');
        if (group) group.open = true;
        first = first || field;
      }
    }
    const vcpus = Number(createForm.vcpus.value || 0);
    const product = ['sockets','cores','threads'].reduce((total, name) => total * Number(createForm[name].value || 1), 1);
    if (product !== vcpus) {
      for (const name of ['sockets','cores','threads']) createForm[name].classList.add('field-error');
      createForm.querySelector('[data-group="cpu"]').open = true;
      first = first || createForm.sockets;
    }
    if (first) {
      event.preventDefault();
      error.hidden = false;
      error.textContent = `请检查${first.dataset.label || '字段'}。必填项在常用区，高级项已展开到对应分组。`;
      first.scrollIntoView({behavior:'smooth', block:'center'});
      first.focus();
    } else if (error) {
      error.hidden = true;
      error.textContent = '';
    }
  });
}
