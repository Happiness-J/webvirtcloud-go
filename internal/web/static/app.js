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
  const select = form.querySelector('select[name="action"]');
  const button = form.querySelector('button[data-confirm]');
  const confirmBox = form.querySelector('input[name="confirm"]');
  const nameInput = form.querySelector('input[name="snapshot"]');
  if (!select || !button) return;
  const name = nameInput ? nameInput.value.trim() : '';
  const shown = name || '所选快照';
  const messages = {
    'snapshot-create': '创建快照时会先通过客户机代理冻结文件系统，确定继续吗？',
    'snapshot-revert': '恢复会回滚磁盘和内存，未保存的数据会丢失。确定恢复到 ' + shown + ' 吗？',
    'snapshot-delete': '确定删除快照 ' + shown + ' 吗？删除后无法恢复。',
  };
  if (messages[select.value]) button.dataset.confirm = messages[select.value];
  if (confirmBox) confirmBox.required = select.value !== 'snapshot-create';
}

function snapshotFormOf(target) {
  const form = target.closest('form');
  if (!form) return null;
  const select = form.querySelector('select[name="action"]');
  if (!select || !select.querySelector('option[value="snapshot-create"]')) return null;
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
  const render = (payload) => {
    const root = board.querySelector('.resource-groups') || board.appendChild(Object.assign(document.createElement('div'), {className:'resource-groups'}));
    root.innerHTML = '';
    (payload.hosts || []).forEach((host) => {
      const section = document.createElement('section'); section.className='resource-group';
      const title = document.createElement('h3'); title.textContent = host.Host && host.Host.Name ? host.Host.Name : '主机';
      section.appendChild(title);
      if (host.Warning) { const warn = document.createElement('p'); warn.className='flash warn'; warn.textContent = host.Warning; section.appendChild(warn); }
      const grid = document.createElement('div'); grid.className='resource-grid';
      (host.Domains || []).forEach((vm) => {
        const key = host.Host.ID + ':' + vm.Name;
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
        const card = document.createElement('article'); card.className='resource-card';
        card.innerHTML = '<header><strong><a></a></strong><span class="pill"></span></header><dl><div><dt>内存</dt><dd class="memory"></dd></div><div><dt>磁盘</dt><dd class="disk"></dd></div><div><dt>CPU</dt><dd class="cpu"></dd></div></dl><canvas aria-label="内存趋势"></canvas><div class="meter"><span></span></div>';
        const name = card.querySelector('strong a');
        name.textContent = vm.Name || '';
        if (host.Host && host.Host.ID && vm.Name) name.href = '/hosts/' + encodeURIComponent(host.Host.ID) + '/vms/' + encodeURIComponent(vm.Name);
        const pill = card.querySelector('.pill'); const stateLabels = {running:'运行中','shut off':'已关机',paused:'已挂起',crashed:'崩溃',active:'运行',inactive:'停止'}; pill.textContent = stateLabels[vm.State] || vm.State || '-'; pill.classList.add(vm.State === 'running' ? 'ok' : 'muted');
        card.querySelector('.memory').textContent = vm.Memory || '-';
        let diskText = vm.Disk || '-';
        if (previousDisk && now > previousDisk.time && vm.BlockReadBytes >= previousDisk.read && vm.BlockWriteBytes >= previousDisk.write) {
          const elapsed = now - previousDisk.time;
          const read = rateText(vm.BlockReadBytes - previousDisk.read, elapsed);
          const write = rateText(vm.BlockWriteBytes - previousDisk.write, elapsed);
          if (read && write) diskText += ' · 读 ' + read + ' / 写 ' + write;
        }
        card.querySelector('.disk').textContent = diskText;
        card.querySelector('.cpu').textContent = cpuText;
        card.querySelector('.meter span').style.width = (vm.Usage || 0) + '%';
        grid.appendChild(card); draw(card, values);
      });
      if (!host.Domains || host.Domains.length === 0) grid.innerHTML = '<p class="empty">没有正在运行的虚拟机。</p>';
      section.appendChild(grid); root.appendChild(section);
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

document.querySelectorAll('.help-tip').forEach((tip) => {
  tip.addEventListener('click', (event) => { event.preventDefault(); event.stopPropagation(); tip.focus(); });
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
