const probe = document.getElementById('spice-probe');
const status = document.getElementById('spice-status');
const warning = document.getElementById('spice-security-warning');
const allowInsecureConsole = probe?.dataset.allowInsecureConsole === 'true';

const setStatus = (text, kind) => {
  if (!status) return;
  status.textContent = text;
  status.className = 'pill ' + kind;
};

const showWarning = (text) => {
  if (!warning) return;
  warning.hidden = false;
  warning.textContent = text;
};

const wsURL = () => {
  const raw = probe?.dataset.ws || '';
  if (!raw) return '';
  const resolved = new URL(raw, window.location.href);
  resolved.protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return resolved.toString();
};

if (!window.isSecureContext && !allowInsecureConsole) {
  setStatus('需要 HTTPS', 'bad');
  showWarning('当前页面不是浏览器安全上下文，SPICE 代理检测已停止。面板与浏览器在同一台机器时可使用 http://localhost' + window.location.port.replace(/^(.+)$/, ':$1') + '；远程设备请通过 HTTPS 地址访问。');
  if (probe) probe.disabled = true;
}

probe?.addEventListener('click', () => {
  if (!window.isSecureContext && !allowInsecureConsole) return;
  if (!window.isSecureContext) {
    showWarning('HTTP 内网模式已启用。登录凭据、会话和 SPICE 流量未加密，请仅在可信内网或 VPN 中使用。');
  }
  const target = wsURL();
  if (!target || !window.WebSocket) {
    setStatus('浏览器不支持', 'bad');
    return;
  }
  probe.disabled = true;
  setStatus('连接中', 'warn');
  const socket = new WebSocket(target);
  socket.binaryType = 'arraybuffer';
  const stop = window.setTimeout(() => {
    setStatus('代理已接通', 'ok');
    showWarning('WebSocket 已转到 SPICE 端口。网页仍不能显示画面：可分发的浏览器客户端受许可证限制，QEMU 默认发送 QUIC 绘制。请用 remote-viewer 打开连接文件。');
    socket.close();
  }, 1500);
  socket.addEventListener('error', () => {
    window.clearTimeout(stop);
    setStatus('代理失败', 'bad');
    probe.disabled = false;
  });
  socket.addEventListener('close', (event) => {
    window.clearTimeout(stop);
    if (event.code === 1000 || event.code === 1005) return;
    if (status?.textContent === '代理已接通') return;
    setStatus('代理已关闭', 'bad');
    probe.disabled = false;
  });
});
