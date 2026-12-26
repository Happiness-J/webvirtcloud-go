# WebVirtCloud Go

一个面向单组织、多用户的 QEMU/KVM / libvirt 生产级控制面。它不是旧 Python WebVirtCloud 的逐行移植，而是保留核心能力后重新实现的 Go 版本：

> 开源协作入口：[English overview](README.en.md) · [开发指南](docs/DEVELOPMENT.md) · [运维与备份](docs/OPERATIONS.md) · [威胁模型](docs/THREAT-MODEL.md) · [GitHub 发布指南](docs/PUBLISHING.md) · [安全政策](SECURITY.md)

- 服务端渲染 Web UI，模板和静态资源全部嵌入单个二进制；运行时不依赖 Node。
- PostgreSQL + `pgx`，任务队列使用 `FOR UPDATE SKIP LOCKED`，支持多 worker、取消、心跳和重启回收；同一主机的写任务串行执行，只读任务仍可并行。
- Argon2id 密码、服务端会话、CSRF、登录限流、角色权限和审计留痕；主审计链暂时失败时事件进入 PostgreSQL durable outbox，由后台任务重试写回，业务操作不会因此回滚。
- 主机 URI 与任务载荷使用 AES-256-GCM 加密，密文通过 AAD 绑定到主机 ID、任务 ID 和字段。
- 本机命令不经过 shell，以 argv 直接执行；`qemu+ssh` 主机的命令经服务端严格 POSIX 转义后通过加固 OpenSSH 执行。连接 URI 只能来自加密的主机配置。
- 内置 noVNC 和 WebSocket-to-TCP 控制台代理；`qemu+ssh` 主机通过 OpenSSH `-W` 隧道连接 VNC。
- 三层操作入口：常用 VM 快捷操作、完整异步任务、管理员高级命令中心。
- 主机运维工作台：节点 CPU/内存状态、虚拟机 balloon/vCPU 资源视图、最多 50 台虚拟机的批量启停/重启/挂起/自启动策略，以及 vCPU 和内存的持久化/在线调优。

## 架构

一句话数据流：浏览器 → Go Web/API → PostgreSQL 任务队列 → Worker → `virsh` / QEMU 独立工具 → libvirt / QEMU KVM；控制台流量由 Go 内置的 noVNC WebSocket 代理转发到 VM VNC。

```mermaid
flowchart TB
    User["管理员 / 运维用户<br/>浏览器"]
    Proxy["Nginx / TLS 反向代理<br/>可选"]

    subgraph App["WebVirtCloud Go（单二进制）"]
        Web["Web UI / REST API<br/>会话、CSRF、RBAC、限流"]
        Console["noVNC 控制台代理<br/>WebSocket → TCP / SSH"]
        Worker["异步任务 Worker<br/>领取、取消、心跳、超时"]
        Runner["命令执行器<br/>结构化 argv，不经过 shell"]
        Assets["内嵌模板 / 静态资源 / noVNC"]
    end

    PG[("PostgreSQL 16<br/>用户、主机、任务、会话、审计")]
    Key["master.key<br/>AES-256-GCM 主密钥"]

    subgraph Tools["面板主机命令执行层<br/>本机 / qemu+tcp / qemu+tls"]
        Virsh["virsh<br/>连接本机或远程 libvirt"]
        QEMU["qemu-img / qemu-io / qemu-nbd<br/>qemu-storage-daemon / qemu-pr-helper 等"]
        Virt["virt-install / virt-xml<br/>libguestfs / virt-v2v"]
    end

    SSHExec["加固 OpenSSH 执行器<br/>BatchMode + 严格 known_hosts<br/>argv 逐项 POSIX 转义"]

    subgraph Targets["多台 KVM 物理机（每台独立 Host 配置）"]
        Local["本机 libvirt<br/>qemu:///system"]
        RemoteA["KVM 物理机 A<br/>qemu+ssh / qemu+tcp / qemu+tls"]
        RemoteB["KVM 物理机 B<br/>qemu+ssh / qemu+tcp / qemu+tls"]
        VNC["各 VM 的 VNC 控制台"]
    end

    User -->|HTTP / HTTPS| Proxy
    Proxy -->|127.0.0.1:8080| Web
    Proxy <-->|WebSocket /console/...| Console
    User -.->|无 Nginx：IP:8080| Web
    User -.->|无 Nginx：WebSocket| Console

    Web -->|读取会话、审计、资源| PG
    Web -->|提交异步任务| PG
    Worker -->|FOR UPDATE SKIP LOCKED| PG
    Worker --> Runner
    Runner --> Virsh
    Runner --> QEMU
    Runner --> Virt
    Runner -->|qemu+ssh 目标| SSHExec

    Virsh --> Local
    Virsh -->|qemu+tcp/tls：仅 libvirt 感知工具| RemoteA
    Virsh -->|qemu+tcp/tls：仅 libvirt 感知工具| RemoteB
    SSHExec -->|远程 virsh / qemu-img / virt-*| RemoteA
    SSHExec -->|远程 virsh / qemu-img / virt-*| RemoteB
    Console -->|本机 TCP / SSH -W 隧道| VNC
    Local --- VNC
    RemoteA --- VNC
    RemoteB --- VNC

    Key -.->|加解密主机 URI / 任务载荷| Web
    Key -.->|加解密任务载荷| Worker
    Assets -.-> Web
    Assets -.-> Console
```

主要路径：

- **管理请求**：浏览器访问 Web/API，Go 进程直接读写 PostgreSQL 中的用户、主机、会话和审计数据。
- **命令执行**：Web 只负责校验并写入任务；Worker 通过 `FOR UPDATE SKIP LOCKED` 领取任务。本机/本地 libvirt 目标直接以 argv 启动；`qemu+ssh` 目标通过加固 OpenSSH 在对应物理机执行 `virsh`、QEMU 独立工具或 virt/libguestfs 工具。VM、存储和网络页面读取也使用同一执行链路，不会把 `qemu+ssh://...` 交给面板本机 `virsh`。
- **控制台**：浏览器与 Go 内置的 noVNC 代理建立同源 WebSocket；代理使用本机 TCP 或 `qemu+ssh -W` 隧道连接目标 VM 的 VNC 端口。
- **信任边界**：`master.key` 不存数据库；主机 URI 和任务载荷以 AES-256-GCM 加密并绑定用途。`qemu-system-*` 不由 Web 直接裸启动；生产 VM 生命周期经过 libvirt，`virt-qemu-run` 仅作为管理员排障/测试的独立临时 guest 例外。

## 部署

支持两种部署方式：

1. **本机直接部署**：Go 二进制由 systemd 管理，PostgreSQL 可以是本机服务或外部数据库。
2. **Docker Compose 部署**：应用和 PostgreSQL 都由 Compose 管理，适合快速上线和隔离运行环境。

两种方式都使用同一套环境变量。最小生产配置必须包含 `WVC_DATABASE_URL`、`WVC_MASTER_KEY_FILE`、`WVC_ADDR`、管理员初始化配置，以及是否经过反向代理的 `WVC_SECURE_COOKIES` / `WVC_TRUST_PROXY`。完整变量表见[配置](#配置)。

> 程序本身只监听 HTTP，不终止 TLS。需要 HTTPS 时必须使用 Nginx、Caddy、Traefik 或云负载均衡器。没有反向代理时可以直接使用 `http://面板IP:8080`，但密码、会话和 VNC 流量不加密，只适合可信内网或 VPN。

> noVNC 需要浏览器安全上下文。面板和浏览器在同一台机器时可使用 `http://localhost:8080`。可信内网明确接受明文传输时，可设置 `WVC_ALLOW_INSECURE_CONSOLE=true` 允许普通 HTTP 地址初始化 noVNC；登录凭据、会话和 VNC 流量不会被加密。

### 部署前准备

- 一台或多台运行 QEMU/KVM/libvirt 的 Linux 物理机。每台机器在“主机”页面单独配置；`qemu+ssh` 主机的 VM/存储/网络读取、独立 QEMU 工具和 virt/libguestfs 工具都会在该物理机执行，不会回退到面板本机。
- PostgreSQL 16。原生部署需要自行安装；Compose 方式由 `db` 服务提供。
- 面板机的依赖按实际启用的主机类型决定：管理本机 `qemu://`、`qemu+unix://` 或远程 `qemu+tcp/tls` 主机时需要本机 `virsh`；管理 `qemu+ssh` 主机时需要 `openssh-client`。`qemu-img`、`qemu-io`、`qemu-nbd`、virtinst、guestfs-tools 和 virt-v2v 属于可选命令能力，缺失只会让对应命令不可用，不会让整个 `/readyz` 失败。纯远程 `qemu+ssh` 部署的面板机不需要安装本机 `virsh` 或 QEMU 工具。若要让 `qemu+ssh` 目标执行完整命令中心，还需在各台 KVM 物理机的 `WVC_REMOTE_PATH` 中安装对应工具；页面会按目标主机 PATH 显示可用性。控制台和远程命令执行都使用 `WVC_SSH_BIN` 指定的 OpenSSH 客户端。
- 面板主机时间同步正常，且能访问目标 libvirt 主机。使用 `qemu+ssh://` 时，需要提前配置免密 SSH、`known_hosts` 和面板专用密钥。

可用 `openssl rand -hex 24` 生成 URL-safe 的数据库密码，用 `openssl rand -hex 16` 生成管理员初始密码。

Debian 13（trixie）或 Ubuntu 可参考下面的命令。Debian 12（bookworm）仓库没有 `virt-top`，请先升级到 trixie，或省略该包并接受命令中心将 `virt-top` 标记为“缺失”。项目 Docker 镜像固定使用 `debian:trixie-slim`，安装 Debian 能提供的常用 QEMU/libvirt/libguestfs 工具；镜像并不等于完整上游工具集，Debian 未打包的工具（例如 `qemu-vnc`、`virt-convert`、`virt-list-filesystems` 等）不会伪装成已安装。请以页面中的“缺失”状态和实际 `command -v` 结果为准，必要时用 `WVC_*_BIN` 指向自建二进制。

```bash
sudo apt update
sudo apt install -y ca-certificates postgresql postgresql-client \
  libvirt-daemon-system libvirt-clients \
  qemu-system-x86 qemu-utils openssh-client
# 可选：扩展 virt/libguestfs 命令能力
sudo apt install -y virtinst guestfs-tools libguestfs-tools virt-v2v virt-what virt-top
```

RHEL/Fedora 系使用对应的 `postgresql-server`、`libvirt-daemon-kvm`、`libvirt-client`、`qemu-kvm`、`qemu-img`、`openssh-clients`、`virt-install`、`guestfs-tools` 等包。以发行版实际包名为准。

### 方式一：本机直接部署

#### 自动化安装（Ubuntu）

仓库提供可重复执行的 Ubuntu 本机安装脚本。先构建二进制，再以 root 运行：

```bash
make build
sudo ./deploy/install-ubuntu-local.sh
```

脚本会安装 PostgreSQL、创建 `wvc` 运行用户、生成环境文件、注册 systemd 服务并执行就绪检查。可通过 `WVC_PANEL_ADDR` 修改监听地址；UFW 不会自动修改，除非显式设置 `WVC_UFW_ALLOW_CIDRS`。已有 `/etc/webvirtcloud-go/env` 会被保留。设置 `WVC_INSTALL_EXTENDED_TOOLS=1` 可同时安装发行版提供的 libguestfs、virt-v2v、virt-what、virt-top、virt-p2v 等完整工具集。

Debian/Ubuntu 默认的 `/var/lib/libvirt/images` 通常不允许 `wvc` 写入，因此离线 `qemu-img` 扩缩容会失败。确认要让面板直接管理本机镜像后，可运行：

```bash
sudo env WVC_GRANT_IMAGE_ACCESS=1 ./deploy/install-ubuntu-local.sh
```

安装器会通过 POSIX ACL 仅授予 `wvc` 对 `WVC_IMAGE_DIR` 的读写和执行权限，并把同一路径写入 `WVC_LOCAL_IMAGE_DIR` 供 `wvc doctor` 检查。若只管理远程 `qemu+ssh` 主机，不需要开启该选项。

#### 手工安装步骤

#### 1. 启动 libvirt 并验证连接

```bash
sudo systemctl enable --now libvirtd
sudo virsh -c qemu:///system list --all
```

如果发行版使用模块化 daemon，也可以用 `virtqemud.socket`；无论服务名是什么，最终必须保证 `/var/run/libvirt/libvirt-sock` 存在，并且面板运行用户可以访问。

#### 2. 创建运行用户、目录和权限

```bash
sudo useradd --system --create-home --home-dir /var/lib/webvirtcloud-go --shell /usr/sbin/nologin wvc
sudo usermod -aG libvirt wvc
sudo install -d -o wvc -g wvc -m 0750 /var/lib/webvirtcloud-go
sudo install -d -o wvc -g wvc -m 0700 /var/lib/webvirtcloud-go/data
sudo install -d -o wvc -g wvc -m 0700 /var/lib/webvirtcloud-go/.ssh
sudo install -d -o wvc -g wvc -m 0700 /var/lib/webvirtcloud-go/tmp
sudo install -d -o root -g wvc -m 0750 /etc/webvirtcloud-go
sudo -u wvc virsh -c qemu:///system list --all
```

`master.key` 会自动创建在 `WVC_MASTER_KEY_FILE` 所在目录。该目录必须由运行用户拥有，且不能对 group/other 可写。面板专用 SSH 私钥、`config` 和 `known_hosts` 放到 `/var/lib/webvirtcloud-go/.ssh`，权限保持 `0600`/`0700`。

#### 3. 创建 PostgreSQL 用户和数据库

原生 PostgreSQL 默认端口是 `5432`，不是 Compose 示例中映射到宿主机的 `55433`：

```bash
sudo systemctl enable --now postgresql
sudo -u postgres psql <<'SQL'
CREATE ROLE wvc LOGIN PASSWORD 'CHANGE_ME_URL_SAFE_PASSWORD';
CREATE DATABASE wvc OWNER wvc;
SQL
```

数据库密码放在 `WVC_DATABASE_URL` 时必须做 URL 编码；建议直接使用只含 `A-Z a-z 0-9 . _ ~ -` 的随机密码。示例：

```text
postgres://wvc:CHANGE_ME_URL_SAFE_PASSWORD@127.0.0.1:5432/wvc?sslmode=disable
```

如果 PostgreSQL 已配置 TLS，把 `sslmode` 改为 `verify-full`，并配置 CA。程序启动时会自动执行 schema migration，不需要手工建表。

#### 4. 构建并安装二进制

本地构建按 `go.mod` 使用 Go 1.26.12 工具链。也可以在其他机器交叉/静态构建后只拷贝二进制：

```bash
make build
sudo install -o root -g root -m 0755 bin/wvc /usr/local/bin/wvc
sudo install -o root -g root -m 0644 deploy/wvc.service /etc/systemd/system/webvirtcloud-go.service
sudo install -o root -g root -m 0644 deploy/60-webvirtcloud-go.rules /etc/polkit-1/rules.d/60-webvirtcloud-go.rules
sudo systemctl daemon-reload
sudo systemctl restart polkit
```

`deploy/wvc.service` 使用 `/etc/webvirtcloud-go/env`、运行用户 `wvc` 和 `libvirt` 组；如目录不同，先修改 unit 中的 `WorkingDirectory`、`EnvironmentFile` 和 `ReadWritePaths`。`deploy/60-webvirtcloud-go.rules` 只允许 `wvc` 读取 libvirt secure domain XML，这是带密码 VNC 控制台正常工作所必需的。

#### 5. 写环境变量文件

```bash
sudo install -o root -g wvc -m 0640 /dev/null /etc/webvirtcloud-go/env
sudo editor /etc/webvirtcloud-go/env
```

最小内容示例（直接通过 `IP:8080` 访问，不经过 Nginx）：

```bash
WVC_ADDR=0.0.0.0:8080
WVC_DATABASE_URL=postgres://wvc:CHANGE_ME_URL_SAFE_PASSWORD@127.0.0.1:5432/wvc?sslmode=disable
WVC_MASTER_KEY_FILE=/var/lib/webvirtcloud-go/data/master.key
WVC_ADMIN_USERNAME=admin
WVC_ADMIN_PASSWORD=CHANGE_ME_AT_LEAST_10_CHARS
WVC_WORKERS=2
WVC_SECURE_COOKIES=false
WVC_TRUST_PROXY=false
WVC_LOG_LEVEL=info
WVC_LOG_FORMAT=text
```

说明：

- `WVC_ADDR=0.0.0.0:8080` 监听所有 IPv4 地址；`127.0.0.1:8080` 只允许本机访问（适合前面有 Nginx）。
- `WVC_ADMIN_PASSWORD` 只在空数据库首次启动时使用。首次启动本身不检查长度；页面创建用户和修改密码才要求至少 10 个字符。留空则由程序生成一次性密码。首次管理员创建后应从服务环境删除该变量，后续改密请使用页面或 `reset-password`。
- 修改数据库密码后必须同步修改 `WVC_DATABASE_URL`。密码含 `@ : / ? # [ ] %` 等字符时必须百分号编码。
- 如果 `virsh`、`virt-*` 或 `qemu-*` 不在 systemd 默认 PATH，使用绝对路径设置 `WVC_VIRSH_BIN`、`WVC_QEMU_IMG_BIN` 等变量；完整清单见 `.env.example`。
- systemd 单元已将 `TMPDIR` 固定为 `/var/lib/webvirtcloud-go/tmp`；确认该目录有足够空间且属于 `wvc`。若在 `/etc/webvirtcloud-go/env` 中覆盖 `TMPDIR`，也要保证目录可写。仓库自带的单元使用 `ProtectSystem=strict`、`ProtectHome=true`、空 capability 集合、`RestrictAddressFamilies`、`RestrictNamespaces=~user`、`LimitCORE=0` 和 `TasksMax=1024`；可用 `systemd-analyze security webvirtcloud-go.service` 检查实际生效情况。
- 直接通过 HTTP 访问时不要设置 `WVC_TRUST_PROXY=true`；经过反向代理时必须设置，并把 `WVC_TRUSTED_PROXY_CIDRS` 收紧到实际代理地址。

#### 6. 启动并获取初始密码

```bash
sudo systemctl enable --now webvirtcloud-go
sudo systemctl status webvirtcloud-go
sudo journalctl -u webvirtcloud-go -f
# 另一个终端确认 HTTP 已监听：
curl -I http://127.0.0.1:8080/login
```

如果未设置 `WVC_ADMIN_PASSWORD`：

```bash
sudo ls -l /var/lib/webvirtcloud-go/data/initial-admin-password-*.txt
sudo cat /var/lib/webvirtcloud-go/data/initial-admin-password-*.txt
```

文件为 `0600`，内容是 `username:`、`password:` 和一行删除提示。登录时只使用 `password:` 后面的值，不要把整文件当作密码。

CLI 排障：

```bash
wvc version
wvc doctor
wvc healthcheck
```

管理员密码遗失时，可以生成新的随机密码并撤销全部现有会话：

```bash
sudo -u wvc bash -c 'set -a; . /etc/webvirtcloud-go/env; /usr/local/bin/wvc reset-password'
sudo -u wvc cat /var/lib/webvirtcloud-go/data/reset-password-*.txt
```

命令会以 `0600` 权限写入一次性密码文件。登录后立即修改密码并删除该文件。

登录后点击右上角用户名进入“修改密码”，立即更换管理员密码并删除一次性密码文件；修改后所有会话都会失效。然后在“主机”页面添加 libvirt 连接，本机通常使用 `qemu:///system`，远程使用 `qemu+ssh://用户@宿主机/system`。主机连接 URI 为必填项，空 URI 不会回退到面板进程的默认 libvirt 连接。

#### 7. 无 Nginx 时直接访问

确认 `WVC_ADDR=0.0.0.0:8080`，放行防火墙：

```bash
sudo ufw allow 8080/tcp
# firewalld:
sudo firewall-cmd --permanent --add-port=8080/tcp && sudo firewall-cmd --reload
```

浏览器访问 `http://面板服务器IP:8080`。浏览器只需要访问 Web 端口，控制台通过同一个 Web 端口和 WebSocket 转发；如果面板使用 `qemu+tcp`/`qemu+tls` 连接远程 VNC，面板到 KVM 宿主机之间仍需允许对应 VNC 端口，或改用 `qemu+ssh`。

这种方式没有 TLS：不要把 8080 直接暴露到公网；如必须公网访问，请使用 VPN 或增加 Nginx/负载均衡器终止 TLS。增加反向代理后必须同时设置 `WVC_SECURE_COOKIES=true`、`WVC_TRUST_PROXY=true`，并把 `WVC_TRUSTED_PROXY_CIDRS` 收紧到代理的实际来源地址。

#### 8. 有 Nginx 时通过域名/HTTPS 访问

应用改为只监听本机：

```bash
WVC_ADDR=127.0.0.1:8080
WVC_SECURE_COOKIES=true
WVC_TRUST_PROXY=true
WVC_TRUSTED_PROXY_CIDRS=127.0.0.1/32,::1/128
```

修改环境变量后执行 `sudo systemctl restart webvirtcloud-go`。

安装并修改示例配置中的域名、证书路径：

```bash
sudo cp deploy/nginx.conf.example /etc/nginx/sites-available/webvirtcloud-go
sudo ln -s /etc/nginx/sites-available/webvirtcloud-go /etc/nginx/sites-enabled/webvirtcloud-go
sudo editor /etc/nginx/sites-available/webvirtcloud-go
sudo nginx -t
sudo systemctl reload nginx
```

示例包含 HTTPS 跳转、安全响应头、登录限流、`/metrics` 限制和 VNC WebSocket 升级。访问 `https://wvc.example.com`。Nginx 日志格式使用 `$uri` 而不是 `$request`，避免控制台短时 token 进入 access log。

示例直接引用 Let's Encrypt 证书路径；执行 `nginx -t` 前必须先签发证书，或把 `ssl_certificate`/`ssl_certificate_key` 改成已有证书。证书可以由 `certbot`、企业 CA 或云负载均衡器签发。

### 方式二：Docker Compose 部署

#### 1. 安装 Docker 和准备 libvirt

需要 Linux 主机上的 Docker Engine 24+ 和 Compose v2；Docker Desktop 无法直接使用宿主机 libvirt socket，不适用于本部署方式。Compose 默认使用 `postgres:16-alpine`，应用镜像默认从 `golang:1.26.12-bookworm` 和 `debian:trixie-slim` 构建。持续集成改为从 AWS Public ECR 拉取同一 PostgreSQL 标签，以及 `golang:1.26.12-bookworm` 和 `debian:trixie-slim`，并从 `mirror.gcr.io/moby/buildkit:buildx-stable-1` 启动 Buildx，避免未认证访问 Docker Hub 时触发限流；本机 `docker compose` 不改变这些默认镜像。若构建环境无法拉取 Docker Hub 基础镜像，可在构建时传入已核对过的 `BUILD_IMAGE` 和 `RUNTIME_IMAGE`。

```bash
docker version
docker compose version
sudo systemctl enable --now libvirtd
if ! sudo test -S /var/run/libvirt/libvirt-sock; then
  echo "错误：/var/run/libvirt/libvirt-sock 不存在，拒绝启动挂载该 socket 的 Compose" >&2
  exit 1
fi
echo libvirt-socket-ok
```

Compose 把宿主机 libvirt socket **以读写方式**挂载进容器；libvirt 客户端需要通过该 socket 双向通信，不能加 `:ro`。容器仍受宿主机 socket 权限和组 ID 约束。`LIBVIRT_GID` 必须等于宿主机 libvirt socket 的组 ID：

> 不要先启动 Compose 再补 socket。Compose 对该 bind mount 使用 `create_host_path: false`；宿主机路径不存在时会直接拒绝启动，不会悄悄创建同名目录。若面板只管理远程 `qemu+ssh://` 主机，可以删除 Compose 中的 libvirt socket bind mount 和 `group_add`，但仍需保留 SSH 私钥及 `known_hosts` 配置。

```bash
getent group libvirt
stat -c '%g' /var/run/libvirt/libvirt-sock
```

把结果写入 `.env` 的 `LIBVIRT_GID`。

#### 2. 创建 .env

```bash
install -d -m 0700 deploy/ssh
cp .env.example .env
chmod 600 .env
editor .env
```

最小必改项：

| 变量 | 说明 |
|---|---|
| `POSTGRES_PASSWORD` | PostgreSQL 密码；Compose 会用它生成 `WVC_DATABASE_URL`。建议使用 URL-safe 强密码 |
| `WVC_ADMIN_PASSWORD` | 首次启动管理员密码；首次启动不检查长度，页面改密至少 10 位。留空则生成一次性密码文件 |
| `LIBVIRT_GID` | 宿主机 `/var/run/libvirt/libvirt-sock` 的组 ID |
| `WVC_DATABASE_URL` | 通常留空，由 `POSTGRES_*` 自动生成；只有密码包含 URL 保留字符时才显式设置并编码 |
| `WVC_MASTER_KEY_FILE` | Compose 已固定为 `/app/data/master.key`，持久化在 `wvc-data` 卷，必须与数据库一起备份 |
| `WVC_SECURE_COOKIES` | 直接 HTTP 访问时为 `false`；HTTPS 反向代理后为 `true` |
| `WVC_TRUST_PROXY` | 无反向代理时为 `false`；经过 Nginx 时为 `true` |
| `WVC_SSH_DIR` | 面板专用 SSH 材料目录，默认 `./deploy/ssh` |
| `GOPROXY` | 构建镜像时访问 Go 模块代理；国内网络可改为 `https://goproxy.cn,direct` |
| `APT_MIRROR` / `APT_SECURITY_MIRROR` | 可选 Debian 软件包镜像；Debian 官方源不可达时可设置，例如清华镜像 |
| `BUILD_IMAGE` / `RUNTIME_IMAGE` | 可选构建参数，默认仍是 `golang:1.26.12-bookworm` 和 `debian:trixie-slim`；只有构建环境拉取 Docker Hub 基础镜像受限时才改成已核对的镜像地址 |

可选配置：

- `WVC_WORKERS=2`：任务并发数，按 CPU 和磁盘 I/O 调整。
- `WVC_LOG_LEVEL`、`WVC_LOG_FORMAT`：日志级别和格式。
- `WVC_METRICS_TOKEN`：启用受 Bearer token 保护的 `/metrics` 和只读 API。
- `WVC_API_TOKEN`：可选的运维级 API token，可读取、创建虚拟机和执行生命周期操作；不能删除虚拟机。
- `WVC_API_ADMIN_TOKEN`：可选的运维护理员 API token，额外允许删除已关机虚拟机定义。
- `WVC_IMAGE_DIR`：需要让容器内 QEMU 工具访问宿主机镜像时设置，并取消 Compose 中对应 volume 注释；容器以 uid `10001` 运行，挂载目录必须可写。
- `WVC_APP_MEM_LIMIT`、`WVC_APP_CPUS`：应用容器资源上限，默认 `4g` 和 `2.0`。运行大磁盘 `virt-v2v`/libguestfs 转换前应按数据量调高内存。
- `WVC_TMP_DIR`：默认不需要设置，Compose 已把命名卷 `wvc-tmp` 挂到 `/var/tmp`。若改用独立宿主机目录，删除 Compose 中的 `wvc-tmp:/var/tmp`，取消 `${WVC_TMP_DIR:-./data/tmp}:/var/tmp` 注释，并确保目录可由 uid `10001` 写入。
- `WVC_HEALTHCHECK_URL`：容器内健康检查地址，默认 `http://127.0.0.1:8080/readyz`；只有修改 `WVC_ADDR` 或监听端口时才需调整。
- `WVC_PUBLISH_ADDR`：Compose 映射到宿主机的地址，默认 `127.0.0.1`。有 Nginx 时保持默认；无反向代理直接访问时才改为 `0.0.0.0` 或具体网卡 IP。
- KVM 加速：取消 `/dev/kvm:/dev/kvm` 注释，并把宿主机 `kvm` 组 GID 加入 `group_add`。具体步骤见下节。

不要同时保留旧的 `WVC_DATABASE_URL`：Compose 会优先使用显式值；只有密码含 URL 保留字符时才建议手工设置并做百分号编码。

SSH 目录只放面板专用私钥、`config` 和 `known_hosts`，不要挂载整个宿主机的 `~/.ssh`。`qemu+ssh` 强制 `BatchMode=yes` 和 `StrictHostKeyChecking=yes`，主机密钥必须预先写入 `known_hosts`。

容器固定以 uid/gid `10001:10001` 运行，而绑定挂载不会自动改变宿主文件所有权。若 `deploy/ssh` 由宿主普通用户创建，容器内的 `wvc` 用户会因目录或私钥不可读而无法建立 `qemu+ssh` 连接。按实际文件名修正：

```bash
sudo chown -R 10001:10001 deploy/ssh
sudo chmod 700 deploy/ssh
sudo find deploy/ssh -maxdepth 1 -type f \( -name 'id_*' -o -name config \) -exec chmod 600 {} +
sudo find deploy/ssh -maxdepth 1 -type f -name known_hosts -exec chmod 644 {} +
```

不要把私钥设置为 `644`，也不要把整个宿主 `~/.ssh` 目录挂进容器。验证时可在容器内检查：

```bash
docker compose exec app sh -c 'id && ls -la /home/wvc/.ssh'
```

若使用 SSH `config`，可再用 `ssh -G <Host别名>` 检查实际生效的用户、私钥和主机密钥策略。启用 `/dev/kvm` 时，除取消 `devices` 中的注释外，还必须把宿主机 `kvm` 组 GID 加入 `group_add`：

```bash
getent group kvm
stat -c '%g' /dev/kvm
```

在 `docker-compose.yml` 中追加实际 GID，例如：

```yaml
    group_add:
      - "${LIBVIRT_GID:-992}"
      - "108"
```

不要为了省事加入 `0` 或宿主机 `root` 组。修改后执行 `docker compose up -d --force-recreate app`，并用 `docker compose exec app sh -c 'id; test -r /dev/kvm && test -w /dev/kvm'` 验证。`guestmount` 会 fork 并持续等待卸载，不符合有限异步任务模型，命令中心会禁用它；不要为了它放开 `/dev/fuse` 和 `CAP_SYS_ADMIN`，请改用 `guestfish`、`virt-copy-*` 等非挂载方式。

#### 3. 启动 Compose

```bash
docker compose config
docker compose up -d --build
docker compose ps
docker compose logs -f app
# 等待 app 显示 healthy，并验证就绪端点：
curl -fsS http://127.0.0.1:8080/readyz
```

Compose 会启动 PostgreSQL 和应用；数据库 schema 在应用启动时自动迁移。数据卷为 `wvc-db`（数据库）、`wvc-data`（`master.key`、初始化密码等）和 `wvc-tmp`（libguestfs/virt-v2v 临时数据）。镜像自带 `/readyz` 健康检查，`docker compose ps` 中 app 应从 `starting` 变为 `healthy`；首次启动执行迁移时可能需要几分钟。首次启动后获取管理员密码：

```bash
docker compose exec app sh -c 'cat /app/data/initial-admin-password-*.txt'
```

输出同样包含 `username:` 与 `password:` 两行。只把 `password:` 后面的值填进登录表单。如果已设置 `WVC_ADMIN_PASSWORD`，直接使用该密码登录，不会生成这个文件。

Compose 通过 `WVC_PUBLISH_ADDR` 控制 Web 的宿主机绑定地址，默认 `127.0.0.1:8080`；数据库固定映射到 `127.0.0.1:55433`。因此默认只能从宿主机本机访问；远程访问要么加 Nginx，要么按下节把 `WVC_PUBLISH_ADDR` 改为 `0.0.0.0`。

#### 4. 无 Nginx 时直接访问

在 `.env` 中把宿主机发布地址改为所有网卡（或替换成具体面板 IP）：

```bash
WVC_PUBLISH_ADDR=0.0.0.0
WVC_ADDR=:8080
WVC_SECURE_COOKIES=false
WVC_TRUST_PROXY=false
```

`docker-compose.yml` 使用 `"${WVC_PUBLISH_ADDR:-127.0.0.1}:8080:8080"`，不需要手工修改 YAML。改完 `.env` 后执行 `docker compose up -d --force-recreate app` 让端口映射生效。

然后重建并放行防火墙：

```bash
docker compose up -d
sudo ufw allow 8080/tcp
# firewalld:
sudo firewall-cmd --permanent --add-port=8080/tcp && sudo firewall-cmd --reload
```

访问 `http://面板服务器IP:8080`。数据库的 `55433` 端口默认只绑定 `127.0.0.1`，不要为了面板访问而把它暴露到公网。直接 HTTP 模式同样只适合可信内网/VPN；如果使用 HTTPS，必须让 Nginx 终止 TLS 并设置 `WVC_SECURE_COOKIES=true`、`WVC_TRUST_PROXY=true`。

#### 5. 有 Nginx 时

保持 `.env` 中 Compose 默认的 `WVC_PUBLISH_ADDR=127.0.0.1`，在宿主机安装 Nginx，复制 `deploy/nginx.conf.example`，修改 `server_name` 和证书路径：

```bash
sudo cp deploy/nginx.conf.example /etc/nginx/sites-available/webvirtcloud-go
sudo ln -s /etc/nginx/sites-available/webvirtcloud-go /etc/nginx/sites-enabled/webvirtcloud-go
sudo editor /etc/nginx/sites-available/webvirtcloud-go
sudo nginx -t && sudo systemctl reload nginx
```

`.env` 设置：

```bash
WVC_SECURE_COOKIES=true
WVC_TRUST_PROXY=true
# Nginx 在宿主机、应用在容器内时，容器看到的对端通常是 Docker 网关，
# 不是 Compose 服务子网。查看实际网关：
docker inspect -f '{{range .NetworkSettings.Networks}}{{.Gateway}}{{end}}' "$(docker compose ps -q app)"
# 假设输出 172.18.0.1，则只信任该地址：
WVC_TRUSTED_PROXY_CIDRS=172.18.0.1/32
```

如果 Nginx 也运行在该 Compose 网络中，则改为信任 Compose 的实际子网，可通过 `docker network inspect` 查看。不要照搬示例网段。先确保证书已签发，再执行 `docker compose up -d --force-recreate app` 使环境变量生效，并刷新 Nginx。访问 `https://wvc.example.com`。Nginx 示例已经处理 `/console/.../ws` 的 WebSocket 升级、长连接超时和 `$uri` 安全日志格式。

Compose 默认设置 `WVC_CONSOLE_LOOPBACK_ADDRESS=host.docker.internal` 并添加 `host.docker.internal:host-gateway`。当 libvirt XML 中的 VNC 监听 `0.0.0.0` 时，容器可通过宿主机网关访问；但仅绑定在宿主机 `127.0.0.1`：端口上的 VNC **不能**可靠地通过 Docker 网关访问，单靠这个变量无法穿透宿主回环监听。遇到这种情况，应把 VNC 改为监听宿主机受防火墙保护的私网地址，或使用 `qemu+ssh` 控制台通道；远程 `qemu+ssh` 和非回环的私有 VNC 地址不会被改写。原生部署必须把该变量留空。

### 本地开发（可选）

本地直接运行和容器构建都按 `go.mod` 使用 Go 1.26.12 工具链，另外需要 PostgreSQL 16 和上述 libvirt/QEMU 软件。

```bash
export PATH=/path/to/go/bin:$PATH
export WVC_DATABASE_URL='postgres://wvc:CHANGE_ME_URL_SAFE_PASSWORD@127.0.0.1:55433/wvc?sslmode=disable'
export WVC_ADMIN_PASSWORD='change-this-password'
make build
./bin/wvc
```

集成测试需要独立测试库（测试会生成唯一 schema、用户和主机，不会清空已有数据）。下面默认使用 Compose 映射到宿主机的 `55433`；如果使用本机 PostgreSQL，把端口改为 `5432`：

```bash
createdb -h 127.0.0.1 -p 55433 -U wvc wvc_test
make test-integration
```

## 功能范围

### Web 页面

- 概览、主机、虚拟机列表与详情、存储池/卷、虚拟网络、VNC 控制台。
- 宿主机 KVM/cgroup/设备健康检查，以及虚拟机块设备错误、guest 内存统计和近期事件诊断。
- 主机运维工作台、节点和虚拟机资源视图、批量生命周期/自启动操作，以及 vCPU/内存持久化与在线调优。
- 虚拟机磁盘在线扩容和关机态扩容/缩容，包含分区与文件系统前置风险提示。
- 存储卷创建、克隆、扩容、缩容和删除，以及存储池刷新、启动和自启动管理。
- 虚拟网络启动、停止和自启动管理。
- 异步任务列表、详情、自动刷新输出、取消任务。
- 用户创建、角色调整、禁用、密码重置。
- 主机授权、桌面控制台授权、资源配额和地址池。
- 审计日志（登录、主机、用户、命令入队、任务结果）。
- 管理员命令中心与完整命令目录。


### 功能怎么用

下面按页面说明入口、常见步骤和注意事项。危险操作在页面上会先给出确认；这里不重复命令参数，完整命令见 `docs/COMMANDS.md`。

- **概览**：登录后的首页。看主机和虚拟机数量、排队与运行中的任务。点主机名进入该主机，点任务进入任务详情。
- **主机**：在「主机」页添加一台 KVM 物理机，填写名称和 libvirt 连接地址。添加后可测试连接、进入维护模式，或把虚拟机疏散走。更换连接地址前，先等这台主机上的任务结束。
- **创建虚拟机**：主机详情里打开「新建虚拟机」。先选规格档位和安装镜像，名称、CPU、内存和磁盘都有默认值。需要固定地址、SSH 公钥或主机名时，展开 cloud-init。模板只保存可复用的配置，不保存口令、私钥或令牌。
- **电源与生命周期**：虚拟机详情页顶部。优先用正常关机；强制关闭会丢失未写入磁盘的数据。删除在独立的危险区域，默认保留磁盘，并要求再确认一次。
- **防删锁**：详情页「防删锁」。打开后不能删除这台虚拟机的定义。它不会在主机故障后自动重启，那是集群调度里的高可用保护。
- **名称、克隆与迁移**：详情页「名称」可改名。「克隆、迁移和 USB」里，克隆要求虚拟机已关机。在线迁移先看「在线迁移向导」：检查共享存储、目标主机和任务锁，未通过时按钮保持禁用，通过后仍要手动确认。
- **热插拔与磁盘容量**：虚拟机运行时，可在「运行中热插拔」添加磁盘或网卡。「磁盘容量」区分在线扩容和关机后的扩容或缩容；缩容前先在客户机里缩小文件系统。
- **快照**：详情页「快照树」。创建前看清是内部还是外部快照。运行中恢复会丢掉当前未保存的变化，页面会要求确认。
- **固件与引导**：详情页「更多设置」里的「启动与固件」。上面的清单是当前生效的固件、安全启动、虚拟 TPM 和启动顺序，只读。要修改启动顺序或安全启动，先关机再展开下面的表单。
- **更多设置**：详情页把直通设备、磁盘与网卡性能、显示、调试、CPU 与内存绑定、定时任务和备份收在「更多设置」。这些组默认收起，点开就是原来的入口，没有删除。多数改动要先关机。
- **客户机代理**：详情页「客户机代理」。标题旁的「代理在线」表示这次打开页面时探活成功，「代理离线」表示探活没有成功。客户机安装并运行 qemu-guest-agent 后，可读真实主机名、IP 和磁盘。冻结文件系统只用于备份或快照前短暂停止写入，用完要点解冻。这里不能在客户机里执行任意命令。
- **存储**：主机的「存储」页看容量、已分配和可用。打开一个池后，「超配提示」比较卷承诺容量合计和池容量：已超配表示精简磁盘的承诺超过上限，现在还能写，一起写满时空间不够。提示不阻止创建卷。卷列表的「使用中」只说明哪台虚拟机引用了它，不会自动解除引用。
- **网络与地址**：主机的「网络」页启停虚拟网络。地址池在同一页分配地址；普通 IPv4 网段不分配网络地址和广播地址。
- **镜像库**：顶部「镜像库」上传或选择安装镜像。创建虚拟机时从这里选。文件名只允许字母、数字、下划线、点和短横线，最长 128 个字符，不能以点开头，后缀须是 `.iso`、`.qcow2`、`.raw` 或 `.vmdk`。从地址拉取可以选预置 virtio 镜像，或确认本机固定地址上的文件。地址无效、连不上、没有返回文件、没有声明大小、超过大小限制和重定向到其它网络会分别说明。
- **集群调度**：管理员打开「集群调度」。放置建议按当前 CPU、内存和运行中的虚拟机排序。CPU 与运维工作台相同，用空闲时间计算，内存把缓存算作可用。禁用、维护、失联或只能本地连接的主机不会被选中。创建页和虚拟机列表的创建入口使用同一条建议，只展示，不会自动迁移。「最近一天的容量趋势」看负载升降，超过一天的采样会删除。高可用保护要单独勾选，且磁盘必须在共享存储上。
- **任务**：顶部「任务」。每个变更都会变成一条任务，可看进度、输出和取消运行中的任务。「最近失败归类」把最近的失败按原因分组，只用于判断哪类问题在重复，不会重试或重新执行。
- **审计**：管理员和操作员打开「审计」。可按主机、虚拟机、动作和时间筛选，也能导出。详情里不显示连接地址、口令和密钥。
- **备份**：虚拟机详情的「更多设置」→「定时任务与备份」。增量检查点只记录变化链，不是一份可以直接开机的整机副本。定时任务创建检查点后按保留数量删除更旧的检查点；恢复校验报告只核对记录，不会自动恢复虚拟机。演练摘要由系统按所选快照的磁盘和内存标记计算，留空即用该值，手填不一致会拒绝。它不是磁盘内容校验。回到磁盘和内存的某一时刻用检查点旁的整机恢复向导：先建快照，删掉会挡住内部回滚的检查点，再恢复那份快照。向导不会从检查点恢复磁盘；只有单独创建、名称相同的快照才会链到快照恢复。
- **用户与权限**：管理员在「用户 / LDAP」创建用户、改角色、重置密码，并给非管理员分配主机。桌面用户还要逐台授权虚拟机后，才能打开控制台和开关机。配额在同一区域设置。
- **控制台**：运行中的虚拟机详情有 VNC 控制台入口。只有 SPICE 时，同一入口提供已登录的 WebSocket 字节转发，并下载 remote-viewer 连接文件（`.vv`）。网页不渲染 SPICE 画面：现有浏览器客户端是 LGPL-3.0 或 AGPL-3.0，不能并进 Apache-2.0 产物；QEMU 默认发送 QUIC 绘制，关闭压缩后也不是浏览器可直接画的 JPEG 或裸位图。网页不代理只有 TLS 端口的 SPICE，也不代填口令。文件含地址和密码，只给已授权用户，不写入面板日志。控制台地址和密码不要复制到工单或聊天里。

这些提示只帮助发现遗漏，页面不会因此改配置、迁移、删除或重试：

- **维护前影响**：主机详情「维护前影响」。进入维护或疏散前，先看运行中的虚拟机、开了自启动的虚拟机和还没结束的任务。清单只展示，不会自动迁移或取消任务。
- **自启动与电源不一致**：虚拟机列表的「自启动」列，以及主机运维工作台的同一列。「该开未开」表示自启动已开但虚拟机现在关机，宿主机重启后才会拉起；「关机后不拉起」表示虚拟机正在运行却没有自启动。标记只提示，不改自启动。
- **租约与地址池**：主机「网络」页的「租约与地址池」。同一地址把 DHCP 租约和地址池占用放在一行。两边都有表示记录一致；只有一边时，再核对是没登记还是租约已过期。这里只对照，不释放地址。
- **光驱里的安装镜像**：虚拟机详情「更多设置」→「启动与固件」里的光驱清单。看每个光驱现在挂的是哪份安装镜像。装完后如果还挂着，下次启动可能再次进入安装程序。清单只展示，不弹出或更换介质。
- **关机后的残留设备**：同一区域，虚拟机已经关机时列出仍挂着的安装镜像、USB 和宿主机磁盘。下次开机可能从安装盘启动，宿主机设备也会继续被占用。这里只列出残留，不卸载。
- **快照摘要**：详情页「快照树」上方。先看一共有多少份、当前是哪一份、最深几层，以及哪些快照下面还有子快照。删掉有子快照的父快照会连带下面的恢复点。摘要只汇总，不删除、不恢复。
- **重启后谁会拉起**：主机详情「重启后拉起」。按当前自启动和电源状态预览：开了自启动的会拉起，正在运行但没开自启动的不会回来。这里只预览，不重启主机，也不改自启动。
- **同一目标反复失败**：任务页「同一目标反复失败」。最近失败里，同一台虚拟机或同一个存储对象出现两次及以上才列出。这里只汇总，不重试、不重新执行。
- **无人认领的关机虚拟机**：虚拟机列表上方。列出当前关机、也没有随宿主机自动启动的虚拟机。面板不知道具体关了多久。这里只列出，不开机、不删除。
- **没人挂载的安装镜像**：镜像库「没人挂载的安装镜像」。安装镜像的文件名没有出现在可见虚拟机的光驱里才列出；工具镜像不参与比较。某台主机暂时读不到时，结果可能不完整。清单只提示，不删除文件。
- **备份新旧**：虚拟机详情「更多设置」→「定时任务与备份」。看最近一次增量检查点距现在多久；超过两周算过期，从来没有检查点会单独标出。这里只提示，不创建备份、不删除旧检查点。
- **多台虚拟机共用的磁盘**：存储页打开一个池后的「同一路径」。同一路径挂在两台或更多虚拟机上时列出来。迁移或删除前先确认是不是同一份磁盘。这里只汇总，不解除引用。
- **重复 MAC**：主机「网络」页「重复 MAC」。同一个 MAC 出现在两台或更多虚拟机上时，按地址列出涉及的虚拟机。同网段里会抢地址。这里只展示，不改网卡。
- **没有客户机代理**：虚拟机列表的状态列会出现「没有代理」，表示运行中的虚拟机没有响应客户机代理。标记只提示，不安装代理。
- **没有 virtio 串口通道**：虚拟机详情「客户机代理」旁。定义里没有 virtio-serial 通道时才标。已有 virtio 通道（含客户机代理通道名），或定义读不到的不标。ISA 串口不算。这里只对照，不添加通道。
- **没有写明 virtio 通道目标类型**：虚拟机详情的设备区。已有 `channel`，但 `target type` 不是 virtio、guestfwd 或 xen 时才标。已写明目标类型、没有通道，或定义读不到的不标。通道名称不能代替目标类型，和「没有写明 virtio 通道名称」不是同一项。这里只对照，不改通道。
- **没有写明通道目标端口**：虚拟机详情的设备区。已有 `channel` 且填写了 `target`，但 `port` 为空或不是非负整数时才标。没有 `target` 元素、省略 `port`、端口已是非负整数、没有通道，或定义读不到的不标。通道目标类型不能代替端口，和「没有写明 virtio 通道目标类型」不是同一项。这里只对照，不改通道。
- **没有写明 virtio 通道来源**：虚拟机详情的设备区。已有 `channel`，但 `type` 不是 pty、unix、spicevmc、spiceport 或 qemu-vdagent 时才标。已写明来源、没有通道，或定义读不到的不标。通道名称和目标类型都不能代替来源，和「没有写明 virtio 通道目标类型」不是同一项。这里只对照，不改通道。
- **没有写明通道来源模式**：虚拟机详情的设备区。已有 `channel` 且填写了 `source`，但 `mode` 为空或不是 bind、connect 或 server 时才标。没有 `source` 元素、模式已是这三项、没有通道，或定义读不到的不标。通道来源类型不能代替来源模式，和「没有写明 virtio 通道来源」不是同一项。这里只对照，不改通道。
- **即将写满的存储池**：概览「计算主机」旁。可用空间不到容量一成的池列在这里，并链到该池。这里只提示，不迁移虚拟机，也不扩容。
- **防删锁与高可用不一致**：集群调度「受保护的虚拟机」旁。只开了高可用、没有防删锁的虚拟机会被标出：主机故障后会重启，但仍可能被删除。标记只对照，不改高可用，也不加防删锁。
- **控制台暴露**：虚拟机列表的状态列会出现「控制台暴露」，表示运行中的图形控制台不是回环地址，或没有密码。关机的不标记，页面也不显示监听地址。标记只提示，不改监听、不改密码。
- **同一虚拟机挂了重复磁盘**：虚拟机详情磁盘区上方的「重复挂载」。同一路径在这台虚拟机上挂了两次或更多次才列出。启动或扩容前先确认哪一个目标才是数据盘。这里只列出，不卸载。
- **排队过久的任务**：任务页失败归类上面的「排队过久」。列出仍在排队、且从创建起已超过十五分钟的任务。这里只展示，不取消、不重试。
- **长期未活动的会话**：账号安全页「登录会话」上面。除了正在使用的这一次，最近活动已超过一天的登录会计数。改密或人员离开后，到下面逐条退出。这里只计数，不强制下线。
- **暂停中的虚拟机**：虚拟机列表上方。暂停和关机不同，内存还占在宿主机上。这里只列出，不恢复、不关机。没有暂停的虚拟机时，这一段不显示。
- **配额快用完**：用户页上方。虚拟机、处理器、内存、磁盘四项里，已用量达到该项配额八成及以上才列出账号，并链到该账号的授权页。配额为 0 不算。这里只提示，不改配额。
- **很久没用的 API 令牌**：账号安全页「API 令牌」上面。只计当前账号仍有效的令牌：上次使用已超过三十天，或创建后从未使用且已超过三十天。已吊销和已过期的不计入。这里只计数，不吊销。
- **失联仍在运行**：概览「计算主机」旁。最近一次探活失败、而且当时仍有虚拟机在运行的主机和数量会列在这里。没有探活记录的主机不列出。这里只提示，不疏散、不重启。

- **即将到期的定时任务**：任务页顶部。已启用的定时快照和定时电源，下次运行落在七天内才列出。未启用、超过七天，以及当前账号看不到的主机不列出。这里只展示，不提前执行。
- **没有虚拟机引用的卷**：打开一个存储池后，列在卷表上方。路径没有出现在可见虚拟机磁盘里的卷会列出名称和容量。安装镜像和准备中的磁盘也会出现。这里只提示，不删除。
- **探活已过期**：概览「计算主机」旁。最近一次探活早于一天的主机会列出，并标早于一天或早于两天。没有探活记录的主机不列出。这里只提示，不重新探活。
- **没有客户机地址**：虚拟机列表的状态旁。代理已响应，但客户机地址和 DHCP 租约都没有地址时才标。代理没响应仍标「没有代理」。这里只提示，不改网络。
- **未启用的定时任务**：任务页「即将到期」下面。已保存但当前未启用的定时快照和定时电源会列出。这里只列出，不启用、不删除。
- **没有当前快照**：虚拟机列表的状态旁。有快照但没有任何一份被标成当前时才标。没有快照、已有当前快照，或快照查询失败的不标。这里不指定当前快照，也不回滚。
- **没有限速**：虚拟机详情的磁盘区。数据盘没有读写字节上限，也没有读写 IOPS 上限时才列出目标和来源。光驱不参与；已有其中任一上限的不列出。这里只列出，不设置限速。
- **没有开启空间回收**：虚拟机详情的磁盘区。数据盘的 discard 不是 unmap 时才列出目标和来源。光驱不参与；已设为 unmap 的不列出。这里只列出，不改配置。
- **没有 IO 线程**：虚拟机详情的磁盘区。有两块及以上数据盘、又没有单独 IO 线程时才标出。光驱不计入。已有 IO 线程，或数据盘不到两块的不标。这里只标出，不添加线程。
- **缓存仍是默认**：虚拟机详情「磁盘容量」上方。数据盘没有填写缓存模式时列出目标和来源。光驱和已经写明缓存模式的不列出。这里只列出，不改缓存。
- **没有 IOMMU**：虚拟机详情的设备区。定义里没有 IOMMU 设备时才标，关机的也标。已有 intel、virtio 或 smmuv3 等 IOMMU，以及定义读不到的不标。这里只标出，不添加，也不直通。
- **IOMMU 没有打开中断重映射**：虚拟机详情的设备区。已有 intel IOMMU，但没有把 `intremap` 写成 `on` 时才标，关机的也标。已写成 on、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。直通中断仍可能走软件路径，和「没有 IOMMU」不是同一项。这里只标出，不改设备。
- **IOMMU 没有打开缓存模式**：虚拟机详情的设备区。已有 intel IOMMU，但没有把 `caching_mode` 写成 `on` 时才标，关机的也标。已写成 on、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。设备缓存仍可能不经过 IOMMU，和「没有 IOMMU」「IOMMU 没有打开中断重映射」不是同一项。这里只标出，不改设备。
- **IOMMU 没有打开设备 IOTLB**：虚拟机详情的设备区。已有 intel IOMMU，但没有把 `iotlb` 写成 `on` 时才标，关机的也标。已写成 on、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。直通设备仍可能不缓存地址翻译，和「没有 IOMMU」「IOMMU 没有打开中断重映射」「IOMMU 没有打开缓存模式」不是同一项。这里只标出，不改设备。
- **IOMMU 没有打开扩展中断**：虚拟机详情的设备区。已有 intel IOMMU，但没有把 `eim` 写成 `on` 时才标，关机的也标。已写成 on、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。x2APIC 中断仍可能无法重映射，和「没有 IOMMU」「IOMMU 没有打开中断重映射」不是同一项。这里只标出，不改设备。
- **IOMMU 没有写明地址宽度**：虚拟机详情的设备区。已有 intel IOMMU，但没有填写 `aw_bits` 时才标，关机的也标。已填写、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。客户机地址宽度仍用默认值，和「没有 IOMMU」「IOMMU 没有打开缓存模式」不是同一项。这里只标出，不改设备。
- **IOMMU 没有打开地址翻译**：虚拟机详情的设备区。已有 intel IOMMU，但没有把 `dma_translation` 写成 `on` 时才标，关机的也标。已写成 on、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。直通设备仍可能不做地址翻译，和「没有 IOMMU」「IOMMU 没有打开缓存模式」不是同一项。这里只标出，不改设备。
- **IOMMU 没有打开直通模式**：虚拟机详情的设备区。已有 intel IOMMU，但没有把 `passthrough` 写成 `on` 时才标，关机的也标。已写成 on、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。设备仍可能不走直通，和「没有 IOMMU」「IOMMU 没有打开地址翻译」不是同一项。这里只标出，不改设备。
- **IOMMU 没有打开扩展页表**：虚拟机详情的设备区。已有 intel IOMMU，但没有把 `xtsup` 写成 `on` 时才标，关机的也标。已写成 on、没有 IOMMU、virtio 或 smmuv3，以及定义读不到的不标。仍可能不用扩展页表，和「IOMMU 没有写明地址宽度」「IOMMU 没有打开设备 IOTLB」不是同一项。这里只标出，不改设备。
- **显卡没有打开显示器标识**：虚拟机详情「客户机与显示」里的图形控制台区。已有显卡但没有把 `edid` 写成 `on` 时才标，关机的也标。已写成 on、没有显卡，或定义读不到的不标。客户机仍可能读不到显示器标识，和「显卡没有写明显示头」「显卡没有写明主显卡」不是同一项。这里只标出，不改显卡。
- **没有打开嵌套虚拟化**：虚拟机详情的设备区。features 里没有把 `nested-hv` 写成 `on` 时才标，关机的也标。已写成 on，以及定义读不到的不标。客户机里仍不能再开虚拟机，和「没有打开 Hyper-V 嵌套虚拟化」、硬件辅助分页不是同一项。这里只标出，不改特性。
- **没有打开 PS/2**：虚拟机详情的设备区（客户机与显示）。features 里没有把 `ps2` 写成 `on` 时才标，关机的也标。已写成 on，以及定义读不到的不标。键盘和鼠标仍可能缺少 PS/2 控制器，和「没有指针平板」不是同一项。这里只标出，不改特性。
- **光驱缓存没有写明**：虚拟机详情的磁盘区。只标缓存模式留空的光驱。数据盘和已经写明缓存模式的光驱不列出。这里只标出，不改缓存，也不弹出。
- **写穿透磁盘**：虚拟机详情「磁盘容量」上方。驱动缓存为写穿透的数据盘会列出目标和来源。光驱和其他缓存模式不列出。这里只列出，不改缓存。
- **启动仍失败**：任务页「最近失败归类」上方。只看名称形如「虚拟机: start」的任务，每台只取最新一条；失败且之后没有成功启动才列出。这里只列出，不重试。
- **显卡没有写明显存**：虚拟机详情「客户机与显示」里的图形控制台区。video model 没有写明 `vram` 时才标。已写明显存、没有显卡，或定义读不到的不标。这里只对照，不改显存，也不改型号。
- **显卡没有写明显示头**：虚拟机详情「客户机与显示」里的图形控制台区。video model 没有填写 `heads` 时才标。已填写显示头、没有显卡，或定义读不到的不标。这里只对照，不改显示头，也不改型号。和「显卡没有写明显存」「模拟显卡」不是同一项。
- **显卡没有写明显存 64K 块**：虚拟机详情「客户机与显示」里的图形控制台区。video model 没有填写 `vgamem` 时才标。已填写显存块、没有显卡，或定义读不到的不标。这里只对照，不改显存，也不改显示头。和「显卡没有写明显存」「显卡没有写明显示头」不是同一项。
- **模拟显卡**：虚拟机详情「客户机与显示」里的图形控制台区。显卡不是 virtio 时标出型号。virtio、没有显卡，或定义读不到的不标。这里只对照，不改显卡。
- **内存气球没有开启**：虚拟机详情「CPU、内存与绑定」里的内存区。定义里没有 virtio 气球，或型号是 `none` 等非 virtio 时才标。已有 virtio（含未写型号的默认气球），或定义读不到的不标。这里只提示，不添加设备，也不调整内存。
- **内存气泡没有在内存不足时收缩**：虚拟机详情「CPU、内存与绑定」里的设备提示。已有 virtio 内存气泡，但 driver 的 `deflate-on-oom` 不是 `on` 时才标。没有 virtio 气泡、型号不是 virtio，或定义读不到的不标。这里只提示，不改气泡。
- **没有指针平板**：虚拟机详情「客户机与显示」里的图形控制台区。定义里没有 USB 平板指针时才标。已有 `tablet`（总线为 usb 或未写总线），或定义读不到的不标。这里只对照，不添加设备。
- **模拟网卡**：虚拟机详情的磁盘区旁。创建时通用、Linux 和 BSD 推荐 virtio。网卡仍是 e1000、e1000e、rtl8139 等模拟型号时列出型号和 MAC。virtio 和没有型号的不列出。这里只对照，不改型号。
- **没有关闭卸载**：虚拟机详情的网卡区。virtio 网卡的 host 或 guest 卸载没有写成 off 时列出 MAC 和仍开启的一侧。没写该侧时按仍开启处理；非 virtio 网卡不列出。这里只对照，不改卸载。
- **网卡没有多队列**：虚拟机详情诊断区的网络接口旁。virtio 网卡没有写队列，或队列数小于 2 时，列出 MAC 和队列数。队列数至少为 2、不是 virtio，或定义读不到的不列出。这里只提示，不改队列。
- **网卡没有按队列分页**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `page_per_vq` 没有写成 `on` 时，列出 MAC 和当前值。没写或写成其它值时，多个队列仍共用同一组描述符页。已写成 `on`、不是 virtio，或定义读不到的不列出。这里只提示，不改队列。
- **网卡没有写明队列深度**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `queue_size` 没有填写时，列出 MAC。留空时仍用默认描述符环深度，队列再多也是默认深度。已经填写、不是 virtio，或定义读不到的不列出。这里只提示，不改队列。
- **网卡没有写明接收队列深度**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `rx_queue_size` 没有填写时，列出 MAC。留空时接收环仍用默认深度。共用的 `queue_size` 不算接收环深度，和「没有写明队列深度」不是同一项。已经填写、不是 virtio，或定义读不到的不列出。这里只提示，不改队列。
- **网卡没有写明发送队列深度**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `tx_queue_size` 没有填写时，列出 MAC。留空时发送环仍用默认深度。已经填写的 `rx_queue_size` 不算发送环深度，和「没有写明接收队列深度」不是同一项。已经填写、不是 virtio，或定义读不到的不列出。这里只提示，不改队列。
- **网卡没有写明发送模式**：虚拟机详情诊断区的网络接口旁。已有网卡的驱动没有填写 `txmode` 时，列出 MAC。没写或空白时，发送仍按默认方式排队。队列深度、卸载和接收队列深度已经对照过，也不会自动填写这项，和「网卡没有写明队列深度」「网卡没有关闭卸载」不是同一项。已经填写，或定义读不到的不列出。这里只提示，不改网卡。
- **网卡没有关闭事件文件描述符**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `ioeventfd` 没有写成 `off` 时，列出 MAC 和当前值。没写或写成其它值时，通知仍走事件文件描述符。事件索引、磁盘 ioeventfd 已经对照过，也不会自动关掉这项，和「磁盘没有关闭 ioeventfd」「网卡没有关闭事件索引」不是同一项。已写成 `off`、不是 virtio，或定义读不到的不列出。这里只提示，不改网卡。
- **没有写明网卡链路**：虚拟机详情的设备区。已有网卡且填写了 `link`，但 `state` 为空或不是 up 或 down 时，列出 MAC、型号或连接类型。没有 `link` 元素不列出。已写明 up 或 down、没有网卡，或定义读不到的不列出。写成 down 不能代替链路状态，和「没有写明网卡链路状态」不是同一项。这里只对照，不改网卡。
- **没有写明网卡链路状态**：虚拟机详情的设备区。已有网卡，且 `link state` 写成 down 时，列出 MAC 和型号。没写、空白或写成 up 的不列出。已有的 virtio「网卡链路没有写明开启」只看有没有明确写成 up，和这一项不是同一项。这里只对照，不改链路。
- **没有写明磁盘引导顺序**：虚拟机详情的设备区。已有数据盘且写了 `boot`，但 `order` 为空或不是数字时，列出目标和来源。省略 `boot` 元素时按固件默认处理，不算没写。光驱不列出。已填写或已省略、没有数据盘，或定义读不到的不列出。磁盘目标不能代替顺序，和「没有写明磁盘目标」「磁盘没有写明引导顺序」不是同一项。这里只对照，不改磁盘。\n- **没有写明磁盘启动参数**：虚拟机详情的设备区。已有数据盘且填写了 `boot loadparm`，但值为空或不是 1 到 8 位字母、数字、点或空格时，列出目标和来源。没有 `loadparm` 属性、参数已写成合法值、没有数据盘，或定义读不到的不列出。光驱不列出。这里不显示参数。磁盘引导顺序不能代替启动参数，和「没有写明磁盘引导顺序」不是同一项。这里只对照，不改磁盘。\n- **没有写明磁盘别名**：虚拟机详情的设备区。已有数据盘且填写了 `alias`，但 `name` 为空或不是字母、数字、下划线、连字符或点时，列出目标和来源。没有 `alias` 元素、别名已写成合法值、没有数据盘，或定义读不到的不列出。光驱不列出。这里不显示别名。磁盘目标不能代替别名，和「没有写明磁盘目标」不是同一项。这里只对照，不改磁盘。\n- **没有写明磁盘 ACPI 序号**：虚拟机详情的设备区。已有数据盘且填写了 `acpi index`，但值为空或不是非负整数时，列出目标和来源。没有 `index` 属性、序号已是非负整数、没有数据盘，或定义读不到的不列出。光驱不列出。这里不显示序号。磁盘别名不能代替 ACPI 序号，和「没有写明磁盘别名」不是同一项。这里只对照，不改磁盘。\n- **没有写明磁盘 ACPI 节点集**：虚拟机详情的设备区。已有数据盘且填写了 `acpi nodeset`，但值为空或不是数字、范围、排除项或其逗号组合时，列出目标和来源。没有 `nodeset` 属性、节点集已是 CPU 集合、没有数据盘，或定义读不到的不列出。光驱不列出。这里不显示节点集。磁盘 ACPI 序号不能代替节点集，和「没有写明磁盘 ACPI 序号」不是同一项。这里只对照，不改磁盘。\n- **磁盘没有写明引导顺序**：虚拟机详情诊断区的磁盘旁。已有磁盘没有填写 `boot order` 时，列出目标和来源。没有 `boot` 元素、或 order 留空时，启动顺序仍靠固件默认。总线和启动策略已经对照过，也不会自动填上这项，和「磁盘没有启动策略」不是同一项。已填写、光驱，或定义读不到的不列出。这里只提示，不改磁盘。
- **网卡没有关闭启动只读存储器**：虚拟机详情诊断区的网络接口旁。已有网卡没有把 `rom enabled` 写成 `no` 时，列出 MAC 和当前值。没有 `rom` 元素、没写或写成其它值时，网卡仍可能加载自带只读存储器。型号、链路和发送模式已经对照过，也不会自动关掉这项，和「网卡仍走模拟后端」「网卡没有写明发送模式」不是同一项。已写成 `no`、没有网卡，或定义读不到的不列出。这里只提示，不改网卡。
- **网卡没有打开地址翻译**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `iommu` 没有写成 `on` 时，列出 MAC 和当前值。没写或写成其它值时，网卡仍不走地址翻译，和「没有 IOMMU」不是同一项。已写成 `on`、不是 virtio，或定义读不到的不列出。这里只提示，不改驱动。
- **网卡没有打开地址类型服务**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `ats` 没有写成 `on` 时，列出 MAC 和当前值。没写或写成其它值时，PCIe 地址类型服务仍关着，直通设备翻译不了地址。卸载和队列已经对照过，也不会自动打开这项。已写成 `on`、不是 virtio，或定义读不到的不列出。这里只提示，不改驱动。
- **Hyper-V 页表刷新没有直接模式**：虚拟机详情的设备区。hyperv `tlbflush` 的 `direct` 没有写成 `on` 时才标，关机的也标。已写成 on，以及定义读不到的不标。没有直接模式时，跨 vCPU 的页表刷新仍要经过超级调用。tlbflush 本身是否打开不在这项里。这里只标出，不改特性。
- **没有打开 Hyper-V 重置**：虚拟机详情的设备区。features 里没有把 hyperv `reset` 写成 `on` 时才标，关机的也标。已写成 on，以及定义读不到的不标。没有合成重置时，客户机复位仍要退出到宿主机。处理器间中断、刷新缓存和虚拟中断是否打开不在这项里。这里只标出，不改特性。
- **没有打开 Hyper-V 运行时**：虚拟机详情的设备区。features 里没有把 hyperv `runtime` 写成 `on` 时才标，关机的也标。已写成 on，以及定义读不到的不标。没有运行时参考时，客户机仍缺少合成运行时钟。Hyper-V 时钟、时钟定时器和时钟频率是否打开不在这项里。这里只标出，不改特性。
- **网卡没有打开接收扩展**：虚拟机详情诊断区的网络接口旁。virtio 网卡的 `rss` 没有写成 `on` 时，列出 MAC 和当前值。没写或写成其它值时，多队列接收扩展仍是默认关闭，和「没有写明队列深度」不是同一项。队列深度、卸载和主机通知已经对照过，也不会自动打开这项。已写成 `on`、不是 virtio，或定义读不到的不列出。这里只提示，不改驱动。
- **磁盘没有写明队列深度**：虚拟机详情诊断区的磁盘旁。virtio 数据盘的 `queue_size` 没有填写时，列出目标和来源。留空时仍用默认描述符环深度，和「仍是单队列」不是同一项。已经填写、不是 virtio、光驱，或定义读不到的不列出。这里只提示，不改队列。
- **磁盘没有打开地址翻译**：虚拟机详情诊断区的磁盘旁。virtio 数据盘的 `iommu` 没有写成 `on` 时，列出目标和来源。没写或写成其它值时，磁盘仍不走地址翻译，和「没有 IOMMU」不是同一项。已写成 `on`、不是 virtio、光驱，或定义读不到的不列出。这里只提示，不改驱动。
- **磁盘没有写明逻辑块大小**：虚拟机详情诊断区的磁盘旁。virtio 数据盘的 `logical_block_size` 没有填写时，列出目标和来源。留空时仍用默认逻辑块，客户机看到的块大小和镜像对不上，和「磁盘没有写明物理块大小」不是同一项。已经填写、不是 virtio、光驱，或定义读不到的不列出。这里只提示，不改块大小。
- **磁盘没有写明物理块大小**：虚拟机详情诊断区的磁盘旁。virtio 数据盘的 `physical_block_size` 没有填写时，列出目标和来源。留空时物理块仍是默认值，和「磁盘没有写明逻辑块大小」不是同一项。已经填写、不是 virtio、光驱，或定义读不到的不列出。这里只提示，不改块大小。
- **磁盘没有写明扇区上限**：虚拟机详情诊断区的磁盘旁。virtio 数据盘的 `max_sectors` 没有填写时，列出目标和来源。留空时单次请求扇区数仍是默认值，和「磁盘没有写明逻辑块大小」「磁盘没有写明物理块大小」「磁盘没有写明丢弃粒度」「磁盘没有写明队列深度」不是同一项。已经填写、不是 virtio、光驱，或定义读不到的不列出。这里只提示，不改扇区上限。
- **磁盘没有写明请求大小**：虚拟机详情诊断区的磁盘旁。virtio 数据盘的 `max_transfer` 没有填写时，列出目标和来源。留空时单次请求字节数仍是默认值，和「磁盘没有写明扇区上限」「磁盘没有写明块大小」「磁盘没有写明队列深度」不是同一项。已经填写、不是 virtio、光驱，或定义读不到的不列出。这里只提示，不改请求大小。
- **磁盘没有写明异步模式**：虚拟机详情诊断区的磁盘旁。virtio 数据盘的 `aio` 没有填写时，列出目标和来源。留空时仍用默认异步提交，和「IO 模式留空」不是同一项。已经填写、不是 virtio、光驱，或定义读不到的不列出。这里只提示，不改驱动。
- **总线不一致**：虚拟机详情的磁盘区。通用、Linux 和 BSD 推荐 virtio；数据盘不是 virtio 时列出当前总线。光驱不参与。这里只对照，不改总线。
- **安全启动没有打开**：虚拟机详情「启动与固件」的固件表旁。固件已是 UEFI，但 loader 没有 `secure="yes"` 时才标出。BIOS、安全启动已打开，以及定义读不到的不标。这里只对照，不改固件。
- **没有打开 SMM**：虚拟机详情的设备区（客户机与显示）。features 里没有 `<smm state="on">` 时才标，关机的也标。SMM 已打开，以及定义读不到的不标。安全启动是否打开不在这项里。这里只标出，不改特性。
- **没有写明客户机套接字地址细节**：虚拟机详情的设备区。已有 `vsock` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出型号。`usb` 需要 `bus`，`virtio-serial` 和 `ccid` 需要 `controller`。`pci`、`drive`、`spapr-vio`、`ccw`、`isa`、`virtio-mmio`、`dimm` 和 `unassigned` 没有必填细节，空值不列出。没有 `address` 元素、地址类型未知、细节已填写、没有 vsock，或定义读不到的不列出。这里不显示地址细节。地址类型不能代替地址细节，和「没有写明客户机套接字地址」不是同一项。这里只对照，不改设备。
- **没有写明客户机套接字驱动 IOMMU**：虚拟机详情的设备区。已有 vsock 且填写了 `driver iommu`，但值为空或不是 on 或 off 时才标。没有 `iommu` 属性、已写成 on 或 off、没有 vsock，或定义读不到的不标。客户机套接字型号不能代替驱动 IOMMU，和「没有写明客户机套接字型号」不是同一项。这里只对照，不改设备。
- **没有写明客户机套接字驱动打包**：虚拟机详情的设备区。已有 vsock 且填写了 `driver packed`，但值为空或不是 on 或 off 时才标。没有 `packed` 属性、已写成 on 或 off、没有 vsock，或定义读不到的不标。客户机套接字驱动地址转换不能代替打包，和「没有写明客户机套接字驱动地址转换」不是同一项。这里只对照，不改设备。
- **没有写明客户机套接字按队列分页**：虚拟机详情的设备区。已有 vsock 且填写了 `driver page_per_vq`，但值为空或不是 on 或 off 时才标。没有 `page_per_vq` 属性、已写成 on 或 off、没有 vsock，或定义读不到的不标。客户机套接字驱动地址转换不能代替按队列分页，和「没有写明客户机套接字驱动地址转换」不是同一项。这里只对照，不改设备。
- **没有写明客户机套接字驱动地址转换**：虚拟机详情的设备区。已有 vsock 且填写了 `driver ats`，但值为空或不是 on 或 off 时才标。没有 `ats` 属性、已写成 on 或 off、没有 vsock，或定义读不到的不标。客户机套接字驱动 IOMMU 不能代替地址转换，和「没有写明客户机套接字驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明客户机套接字 ACPI 节点集**：虚拟机详情的设备区。已有 vsock 且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时才标。没有 `nodeset` 属性、节点集已是 CPU 集合、没有 vsock，或定义读不到的不标。客户机套接字 ACPI 序号不能代替节点集，和「没有写明客户机套接字 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改设备。
- **没有写明客户机套接字 ACPI 序号**：虚拟机详情的设备区。已有 vsock 且填写了 `acpi index`，但值为空或不是非负整数时才标。没有 `index` 属性、序号已是非负整数、没有 vsock，或定义读不到的不标。客户机套接字型号不能代替 ACPI 序号，和「没有写明客户机套接字型号」不是同一项。这里只对照，不改设备。
- **没有写明客户机套接字别名**：虚拟机详情的设备区。已有 vsock 且填写了 `alias`，但 `name` 为空或不是字母、数字、下划线、连字符或点时才标。没有 `alias` 元素、别名已由这些字符组成、没有 vsock，或定义读不到的不标。客户机套接字型号不能代替别名，和「没有写明客户机套接字型号」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明客户机套接字型号**：虚拟机详情的设备区。已有 vsock 且填写了 `model`，但值为空或不是 virtio、virtio-transitional 或 virtio-non-transitional 时才标。没有 `model` 属性、型号已是这三项、没有 vsock，或定义读不到的不标。客户机套接字标识不能代替型号，和「没有写明客户机套接字标识」不是同一项。这里只对照，不改设备。
- **没有写明客户机套接字标识**：虚拟机详情的设备区。已有 vsock，但没有填写 `cid address`，也没有把 `cid auto` 写成 `yes` 或 `no` 时才标。已填写地址、已写明自动分配、没有 vsock，或定义读不到的不标。virtio 通道名称不能代替它，和「没有 virtio 串口通道」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向类型**：虚拟机详情的设备区。已有 `redirdev`，但 `type` 不是 spicevmc、tcp、unix 等允许的连接类型时才标。已写明类型、没有重定向设备，或定义读不到的不标。USB 控制器型号不能代替它，和「USB 控制器仍是老式分控」不是同一项。这里只对照，不改设备。
- **没有写明重定向启动策略**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `startupPolicy`，但值为空或不是 mandatory、requisite 或 optional 时才标。没有 `startupPolicy` 属性、已写成这三项、没有重定向设备，或定义读不到的不标。重定向类型不能代替启动策略，和「没有写明 USB 重定向类型」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向总线**：虚拟机详情的设备区。已有 `redirdev`，但 `bus` 为空或不是 usb 时才标。省略 `bus` 时按 usb 处理，不算没写。已写明或已省略、没有重定向设备，或定义读不到的不标。重定向类型不能代替总线，和「没有写明 USB 重定向类型」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向地址**：虚拟机详情的设备区。已有 `redirdev`，但没有填写 `address type` 时，列出类型和总线。已填写地址、没有重定向设备，或定义读不到的不列出。重定向类型和总线都不能代替地址，和「没有写明 USB 重定向类型」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向过滤动作**：虚拟机详情的设备区。已有 `redirfilter` 且填写了 `usbdev`，但 `allow` 为空或不是 yes 或 no 时才标。没有 `usbdev` 元素、已写成 yes 或 no、没有重定向过滤，或定义读不到的不标。重定向启动策略不能代替过滤动作，和「没有写明重定向启动策略」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向过滤类别**：虚拟机详情的设备区。已有 `redirfilter` 且填写了 `usbdev` 的 `class`，但值为空、不是 1 到 2 位十六进制（可带 `0x`）、也不是 `-1` 时才标。没有 `class` 属性、已写成合法类别或 `-1`、没有重定向过滤，或定义读不到的不标。过滤动作不能代替过滤类别，和「没有写明 USB 重定向过滤动作」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向过滤厂商**：虚拟机详情的设备区。已有 `redirfilter` 且填写了 `usbdev` 的 `vendor`，但值为空、不是 1 到 4 位十六进制（可带 `0x`）、也不是 `-1` 时才标。没有 `vendor` 属性、已写成合法厂商或 `-1`、没有重定向过滤，或定义读不到的不标。过滤类别不能代替过滤厂商，和「没有写明 USB 重定向过滤类别」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向过滤产品**：虚拟机详情的设备区。已有 `redirfilter` 且填写了 `usbdev` 的 `product`，但值为空、不是 1 到 4 位十六进制（可带 `0x`）、也不是 `-1` 时才标。没有 `product` 属性、已写成合法产品或 `-1`、没有重定向过滤，或定义读不到的不标。过滤厂商不能代替过滤产品，和「没有写明 USB 重定向过滤厂商」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向过滤版本**：虚拟机详情的设备区。已有 `redirfilter` 且填写了 `usbdev` 的 `version`，但值为空、不是 1 到 2 位主版本加 1 到 2 位次版本、也不是 `-1` 时才标。没有 `version` 属性、已写成合法版本或 `-1`、没有重定向过滤，或定义读不到的不标。过滤产品不能代替过滤版本，和「没有写明 USB 重定向过滤产品」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向别名**：虚拟机详情的设备区。已有 `redirdev`，但没有填写 `alias name`，或名称不是字母、数字、下划线、点或短横线时，列出类型和总线。已写成合法别名、没有重定向设备，或定义读不到的不列出。过滤版本不能代替别名，和「没有写明 USB 重定向过滤版本」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向启动顺序**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `boot`，但 `order` 为空或不是正整数时，列出类型和总线。没有 `boot` 元素、顺序已是正整数、没有重定向设备，或定义读不到的不列出。重定向别名不能代替启动顺序，和「没有写明 USB 重定向别名」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源模式**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source`，但 `mode` 为空或不是 bind、connect 或 server 时，列出类型和总线。没有 `source` 元素、模式已是这三项、没有重定向设备，或定义读不到的不列出。重定向启动顺序不能代替来源模式，和「没有写明 USB 重定向启动顺序」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向协议**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `protocol type`，但值为空或不是 raw、telnet、telnets 或 tls 时，列出类型和总线。没有 `type` 属性、协议已是这四项、没有重定向设备，或定义读不到的不列出。重定向来源模式不能代替协议，和「没有写明 USB 重定向来源模式」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向日志**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `log`，但 `file` 为空或不是绝对路径时，列出类型和总线。没有 `log` 元素、路径已是绝对路径、没有重定向设备，或定义读不到的不列出。这里不显示路径。重定向协议不能代替日志，和「没有写明 USB 重定向协议」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源路径**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source path`，但值为空或不是绝对路径时，列出类型和总线。没有 `path` 属性、路径已是绝对路径、没有重定向设备，或定义读不到的不列出。这里不显示路径。重定向日志不能代替来源路径，和「没有写明 USB 重定向日志」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源主机**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source host`，但值为空时，列出类型和总线。没有 `host` 属性、主机已填写、没有重定向设备，或定义读不到的不列出。这里不显示主机。重定向来源路径不能代替来源主机，和「没有写明 USB 重定向来源路径」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源端口**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source service`，但值为空或不是 1 到 65535 的端口时，列出类型和总线。没有 `service` 属性、端口已是 1 到 65535、没有重定向设备，或定义读不到的不列出。重定向来源主机不能代替来源端口，和「没有写明 USB 重定向来源主机」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源通道**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source channel`，但值为空时，列出类型和总线。没有 `channel` 属性、通道已填写、没有重定向设备，或定义读不到的不列出。这里不显示通道名。重定向来源端口不能代替来源通道，和「没有写明 USB 重定向来源端口」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向日志追加**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `log append`，但值为空或不是 on 或 off 时，列出类型和总线。没有 `append` 属性、追加已写成 on 或 off、没有重定向设备，或定义读不到的不列出。重定向日志不能代替日志追加，和「没有写明 USB 重定向日志」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源 TLS**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source tls`，但值为空或不是 yes 或 no 时，列出类型和总线。没有 `tls` 属性、TLS 已写成 yes 或 no、没有重定向设备，或定义读不到的不列出。重定向日志追加不能代替来源 TLS，和「没有写明 USB 重定向日志追加」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源主端**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source master`，但值为空或不是非负整数时，列出类型和总线。没有 `master` 属性、主端已写成非负整数、没有重定向设备，或定义读不到的不列出。重定向来源 TLS 不能代替来源主端，和「没有写明 USB 重定向来源 TLS」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源从端**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source slave`，但值为空或不是非负整数时，列出类型和总线。没有 `slave` 属性、从端已写成非负整数、没有重定向设备，或定义读不到的不列出。重定向来源主端不能代替来源从端，和「没有写明 USB 重定向来源主端」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源重连**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source reconnect`，但 `enabled` 为空或不是 yes 或 no 时，列出类型和总线。没有 `reconnect` 元素、`enabled` 已写成 yes 或 no、没有重定向设备，或定义读不到的不列出。重定向来源从端不能代替来源重连，和「没有写明 USB 重定向来源从端」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源重连等待**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source reconnect timeout`，但值为空或不是非负整数时，列出类型和总线。没有 `timeout` 属性、等待已写成非负整数、没有重定向设备，或定义读不到的不列出。重定向来源重连不能代替来源重连等待，和「没有写明 USB 重定向来源重连」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源追加**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source append`，但值为空或不是 on 或 off 时，列出类型和总线。没有 `append` 属性、追加已写成 on 或 off、没有重定向设备，或定义读不到的不列出。重定向来源重连等待不能代替来源追加，和「没有写明 USB 重定向来源重连等待」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源安全标签重标**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source seclabel relabel`，但值为空或不是 yes 或 no 时，列出类型和总线。没有 `relabel` 属性、重标已写成 yes 或 no、没有重定向设备，或定义读不到的不列出。重定向来源追加不能代替来源安全标签重标，和「没有写明 USB 重定向来源追加」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源安全标签跳过**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source seclabel labelskip`，但值为空或不是 yes 时，列出类型和总线。没有 `labelskip` 属性、跳过已写成 yes、没有重定向设备，或定义读不到的不列出。重定向来源安全标签重标不能代替来源安全标签跳过，和「没有写明 USB 重定向来源安全标签重标」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源安全标签型号**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source seclabel model`，但值为空时，列出类型和总线。没有 `model` 属性、型号已填写、没有重定向设备，或定义读不到的不列出。这里不显示型号名。重定向来源安全标签跳过不能代替来源安全标签型号，和「没有写明 USB 重定向来源安全标签跳过」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向来源安全标签**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `source seclabel label`，但值为空时，列出类型和总线。没有 `label` 元素、标签已填写、没有重定向设备，或定义读不到的不列出。这里不显示标签文本。重定向来源安全标签型号不能代替来源安全标签，和「没有写明 USB 重定向来源安全标签型号」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向启动参数**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `boot loadparm`，但值为空或不是 1 到 8 位字母、数字、点或空格时，列出类型和总线。没有 `loadparm` 属性、参数已写成合法值、没有重定向设备，或定义读不到的不列出。这里不显示参数。重定向启动顺序不能代替启动参数，和「没有写明 USB 重定向启动顺序」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向 ACPI 序号**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `acpi index`，但值为空或不是非负整数时，列出类型和总线。没有 `index` 属性、序号已写成非负整数、没有重定向设备，或定义读不到的不列出。重定向启动参数不能代替 ACPI 序号，和「没有写明 USB 重定向启动参数」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向 ACPI 节点集**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `acpi nodeset`，但值为空或不是数字、范围、排除项或其逗号组合时，列出类型和总线。没有 `nodeset` 属性、节点集已写成 CPU 集合、没有重定向设备，或定义读不到的不列出。这里不显示节点集。重定向 ACPI 序号不能代替节点集，和「没有写明 USB 重定向 ACPI 序号」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向地址类型**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `address`，但 `type` 为空或不是 pci、drive、virtio-serial、ccid、usb、spapr-vio、ccw、isa、virtio-mmio、dimm 或 unassigned 时，列出类型和总线。没有 `address` 元素、类型已是这些值、没有重定向设备，或定义读不到的不列出。这里不显示地址类型。重定向地址不能代替地址类型，和「没有写明 USB 重定向地址」不是同一项。这里只对照，不改设备。
- **没有写明 USB 重定向地址细节**：虚拟机详情的设备区。已有 `redirdev` 且填写了 `address type`，但该类型要求的地址细节为空时，列出类型和总线。`usb` 需要 `bus`，`virtio-serial` 和 `ccid` 需要 `controller`。`pci`、`drive`、`spapr-vio`、`ccw`、`isa`、`virtio-mmio`、`dimm` 和 `unassigned` 没有必填细节，空值不列出。没有 `address` 元素、地址类型为空或不是已知类型、细节已填写、没有重定向设备，或定义读不到的不列出。这里不显示地址细节。地址类型不能代替地址细节，和「没有写明 USB 重定向地址类型」不是同一项。这里只对照，不改设备。
- **没有写明共享内存名称**：虚拟机详情的设备区。已有 `shmem` 但没有填写 `name` 时才标。已填写名称、没有共享内存，或定义读不到的不标。内存来源不能代替这块共享内存的名称，和「没有写明内存来源」不是同一项。这里只对照，不改内存。
- **没有写明共享内存型号**：虚拟机详情的设备区。已有 `shmem`，但 `model type` 不是 ivshmem、ivshmem-plain 或 ivshmem-doorbell 时才标。已写明型号、没有共享内存，或定义读不到的不标。共享内存名称不能代替型号，和「没有写明共享内存名称」不是同一项。这里只对照，不改内存。
- **没有写明共享内存角色**：虚拟机详情的设备区。已有 `shmem`，但 `role` 不是 master 或 peer 时才标。已写明角色、没有共享内存，或定义读不到的不标。共享内存名称和型号都不能代替角色，和「没有写明共享内存型号」不是同一项。这里只对照，不改内存。
- **没有写明共享内存大小**：虚拟机详情的设备区。已有 `shmem`，但没有填写 `size` 时，列出名称。已填写大小、没有共享内存，或定义读不到的不列出。共享内存名称、型号和角色都不能代替大小，和「没有写明共享内存名称」不是同一项。这里只对照，不改内存。
- **没有写明共享内存大小单位**：虚拟机详情的设备区。已有 `shmem` 且填写了 `size`，但 `unit` 为空或不是 b、bytes、KB、K、KiB、MB、M、MiB、GB、G、GiB、TB、T 或 TiB 时才标。没有 `size` 元素、单位已是这些值、没有共享内存，或定义读不到的不标。共享内存大小不能代替单位，和「没有写明共享内存大小」不是同一项。这里只对照，不改内存。
- **没有写明共享内存 MSI 开关**：虚拟机详情的设备区。已有 `shmem` 且 `msi` 元素存在，但正文为空或不是 on 或 off 时，列出名称。没有 `msi` 元素、正文已是 on 或 off、没有共享内存，或定义读不到的不列出。事件描述符不能代替开关，和「没有写明共享内存 MSI 事件描述符」不是同一项。这里只对照，不改共享内存。
- **没有写明共享内存服务路径**：虚拟机详情的设备区。已有 `shmem` 且填写了 `server path`，但值为空或不是绝对路径时，列出名称。没有 `path` 属性、路径已是绝对路径、没有共享内存，或定义读不到的不列出。这里不显示路径。共享内存名称不能代替服务路径，和「没有写明共享内存名称」不是同一项。这里只对照，不改共享内存。
- **没有写明共享内存别名**：虚拟机详情的设备区。已有 `shmem` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出名称。没有 `alias` 元素、别名已由这些字符组成、没有共享内存，或定义读不到的不列出。共享内存名称不能代替它，和「没有写明共享内存名称」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明共享内存 ACPI 序号**：虚拟机详情的设备区。已有 `shmem` 且填写了 `acpi index`，但值为空或不是非负整数时，列出名称。没有 `index` 属性、序号已是非负整数、没有共享内存，或定义读不到的不列出。共享内存名称不能代替它，和「没有写明共享内存名称」不是同一项。这里只对照，不显示序号，不改设备。
- **没有写明共享内存 ACPI 节点集**：虚拟机详情的设备区。已有 `shmem` 且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时，列出名称。没有 `nodeset` 属性、节点集已是数字、范围、排除项或其逗号组合、没有共享内存，或定义读不到的不列出。共享内存 ACPI 序号不能代替它，和「没有写明共享内存 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改设备。
- **没有写明共享内存地址**：虚拟机详情的设备区。已有 `shmem`，但没有填写 `address type` 时，列出名称。已填写地址、没有共享内存，或定义读不到的不列出。共享内存名称不能代替地址，和「没有写明共享内存名称」不是同一项。这里只对照，不改共享内存。
- **没有写明共享内存地址细节**：虚拟机详情的设备区。已有 `shmem` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出名称。usb 需要 bus，virtio-serial 和 ccid 需要 controller。pci、drive、spapr-vio、ccw、isa、virtio-mmio、dimm 和 unassigned 没有必填细节，空值不标。没有 `address` 元素、类型未知、没有共享内存，或定义读不到的不列出。共享内存地址不能代替地址细节，和「没有写明共享内存地址」不是同一项。这里只对照，不显示地址细节，不改共享内存。
- **没有写明持久存储大小单位**：虚拟机详情的设备区。已有 `pstore` 且填写了 `size`，但 `unit` 为空或不是 b、bytes、KB、K、KiB、MB、M、MiB、GB、G、GiB、TB、T、TiB、PB、P、PiB、EB、E 或 EiB 时才标。没有 `unit` 属性、单位已是这些值、没有持久存储，或定义读不到的不标。共享内存大小单位不能代替它，和「没有写明共享内存大小单位」不是同一项。这里只对照，不改持久存储。
- **没有写明持久存储后端**：虚拟机详情的设备区。已有 `pstore` 但 `backend` 为空或不是 acpi-erst 时才标。没有 `backend` 属性、后端已是 acpi-erst、没有持久存储，或定义读不到的不标。持久存储大小单位不能代替它，和「没有写明持久存储大小单位」不是同一项。这里只对照，不改持久存储。
- **没有写明持久存储路径**：虚拟机详情的设备区。已有 `pstore` 但 `path` 为空、缺失或不是绝对路径时才标。路径已是绝对路径、没有持久存储，或定义读不到的不标。这里不显示路径。持久存储后端不能代替它，和「没有写明持久存储后端」不是同一项。这里只对照，不改持久存储。
- **没有写明持久存储别名**：虚拟机详情的设备区。已有 `pstore` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时才标。没有 `alias` 元素、别名已由这些字符组成、没有持久存储，或定义读不到的不标。这里不显示别名。持久存储后端不能代替它，和「没有写明持久存储后端」不是同一项。这里只对照，不改持久存储。
- **没有写明持久存储地址**：虚拟机详情的设备区。已有 `pstore` 但没有填写 `address type` 时才标。已填写地址、没有持久存储，或定义读不到的不标。持久存储后端不能代替它，和「没有写明持久存储后端」不是同一项。这里只对照，不改持久存储。
- **没有写明持久存储地址细节**：虚拟机详情的设备区。已有 `pstore` 且填写了已知 `address type`，但该类型要求的地址细节为空时才标。usb 需要 bus，virtio-serial 和 ccid 需要 controller。pci、drive、spapr-vio、ccw、isa、virtio-mmio、dimm 和 unassigned 没有必填细节，空值不标。没有 `address` 元素、类型未知、没有持久存储，或定义读不到的不标。这里不显示地址细节。持久存储地址不能代替它，和「没有写明持久存储地址」不是同一项。这里只对照，不改持久存储。
- **没有写明 IOMMU 页粒度**：虚拟机详情的设备区。已有 IOMMU 且填写了 `driver granule`，但 `mode` 不是 host、`size` 为空或不是正整数、或 `unit` 为空或不是 b、bytes、KB、K、KiB、MB、M、MiB、GB、G、GiB、TB、T、TiB、PB、P、PiB、EB、E 或 EiB 时才标。没有 `granule` 元素、mode 已是 host 且 size 为正整数且单位已是这些值、没有 IOMMU，或定义读不到的不标。硬件加速开关不能代替页粒度，和「没有写明 IOMMU 硬件加速」不是同一项。这里只对照，不改设备。
- **没有写明 IOMMU 型号**：虚拟机详情的设备区。已有 IOMMU，但 `model` 不是 intel、smmuv3、virtio 或 amd 时才标。已写明型号、没有 IOMMU，或定义读不到的不标。有没有 IOMMU 不能代替型号，和「没有 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明 IOMMU 别名**：虚拟机详情的设备区。已有 IOMMU 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有 IOMMU，或定义读不到的不列出。IOMMU 型号不能代替它，和「没有写明 IOMMU 型号」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明控制器每逻辑单元命令数**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver cmd_per_lun`，但值为空或不是非负整数时，列出类型和索引。没有 `cmd_per_lun` 属性、没有 `driver` 元素、命令数已是非负整数、没有控制器，或定义读不到的不列出。这里不显示命令数。控制器队列不能代替命令数，和「没有写明控制器队列」不是同一项。这里只对照，不改控制器。
- **没有写明控制器扇区上限**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver max_sectors`，但值为空或不是非负整数时，列出类型和索引。没有 `max_sectors` 属性、没有 `driver` 元素、扇区上限已是非负整数、没有控制器，或定义读不到的不列出。这里不显示扇区上限。每逻辑单元命令数不能代替扇区上限，和「没有写明控制器每逻辑单元命令数」不是同一项。这里只对照，不改控制器。
- **没有写明控制器驱动 IOMMU**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver iommu`，但值为空或不是 on 或 off 时，列出类型和索引。没有 `iommu` 属性、没有 `driver` 元素、开关已写成 on 或 off、没有控制器，或定义读不到的不列出。这里不显示开关。控制器扇区上限不能代替驱动 IOMMU，和「没有写明控制器扇区上限」不是同一项。这里只对照，不改控制器。
- **没有写明控制器驱动地址转换**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver ats`，但值为空或不是 on 或 off 时，列出类型和索引。没有 `ats` 属性、没有 `driver` 元素、开关已写成 on 或 off、没有控制器，或定义读不到的不列出。这里不显示开关。控制器驱动 IOMMU 不能代替驱动地址转换，和「没有写明控制器驱动 IOMMU」不是同一项。这里只对照，不改控制器。
- **没有写明控制器驱动打包**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver packed`，但值为空或不是 on 或 off 时，列出类型和索引。没有 `packed` 属性、没有 `driver` 元素、开关已写成 on 或 off、没有控制器，或定义读不到的不列出。这里不显示开关。控制器驱动地址转换不能代替驱动打包，和「没有写明控制器驱动地址转换」不是同一项。这里只对照，不改控制器。
- **没有写明控制器按队列分页**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver page_per_vq`，但值为空或不是 on 或 off 时，列出类型和索引。没有 `page_per_vq` 属性、没有 `driver` 元素、开关已写成 on 或 off、没有控制器，或定义读不到的不列出。这里不显示开关。控制器驱动打包不能代替按队列分页，和「没有写明控制器驱动打包」不是同一项。这里只对照，不改控制器。
- **没有写明控制器事件文件描述符**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver ioeventfd`，但值为空或不是 on 或 off 时，列出类型和索引。没有 `ioeventfd` 属性、没有 `driver` 元素、开关已写成 on 或 off、没有控制器，或定义读不到的不列出。这里不显示开关。控制器按队列分页不能代替事件文件描述符，和「没有写明控制器按队列分页」不是同一项。这里只对照，不改控制器。
- **没有写明控制器驱动 IO 线程**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver iothread`，但值为空或不是正整数时，列出类型和索引。没有 `iothread` 属性、没有 `driver` 元素、线程号已是正整数、没有控制器，或定义读不到的不列出。这里不显示线程号。控制器事件文件描述符不能代替驱动 IO 线程，和「没有写明控制器事件文件描述符」不是同一项。这里只对照，不改控制器。
- **没有写明控制器 IO 线程映射**：虚拟机详情的设备区。已有 `controller` 且填写了 `driver iothreads`，但某个 `iothread id` 或 `queue id` 为空或不是非负整数时，列出类型和索引。没有 `iothreads` 元素、没有 `driver` 元素、线程 id 和队列 id 都已是非负整数、没有控制器，或定义读不到的不列出。这里不显示编号。控制器驱动 IO 线程不能代替队列映射，和「没有写明控制器驱动 IO 线程」不是同一项。这里只对照，不改控制器。
- **没有写明 virtio 串口控制器端口数**：虚拟机详情的设备区。已有 `type` 为 virtio-serial 的控制器且填写了 `ports`，但值为空或不是非负整数时，列出类型和索引。没有 `ports` 属性、不是 virtio-serial、端口数已是非负整数、没有控制器，或定义读不到的不列出。这里不显示端口数。控制器端口不能代替串口控制器端口数，和「没有写明控制器端口」不是同一项。这里只对照，不改控制器。
- **没有写明 virtio 串口控制器向量数**：虚拟机详情的设备区。已有 `type` 为 virtio-serial 的控制器且填写了 `vectors`，但值为空或不是非负整数时，列出类型和索引。没有 `vectors` 属性、不是 virtio-serial、向量数已是非负整数、没有控制器，或定义读不到的不列出。这里不显示向量数。串口控制器端口数不能代替向量数，和「没有写明 virtio 串口控制器端口数」不是同一项。这里只对照，不改控制器。
- **没有写明 NVMe 控制器序列号**：虚拟机详情的设备区。已有 `type` 为 nvme 的控制器且填写了 `serial`，但值为空或不是字母、数字、下划线、点、加号、连字符或空格时，列出类型和索引。没有 `serial` 元素、不是 nvme、序列号已由这些字符组成、没有控制器，或定义读不到的不列出。这里不显示序列号。磁盘序列号不能代替控制器序列号，和「没有写明磁盘序列号」不是同一项。这里只对照，不改控制器。
- **没有写明 USB 控制器起始端口**：虚拟机详情的设备区。已有 `type` 为 usb 的控制器且填写了 `master startport`，但值为空或不是最多四段、每段为可选 0x 加 1 到 3 位十六进制的分层端口时，列出类型和索引。没有 `startport` 属性、没有 `master` 元素、不是 usb、起始端口已是分层端口、没有控制器，或定义读不到的不列出。这里不显示端口。virtio 串口控制器端口数不能代替起始端口，和「没有写明 virtio 串口控制器端口数」不是同一项。这里只对照，不改控制器。
- **没有写明 xenbus 控制器授权帧**：虚拟机详情的设备区。已有 `type` 为 xenbus 的控制器且填写了 `maxGrantFrames`，但值为空或不是非负整数时，列出类型和索引。没有 `maxGrantFrames` 属性、不是 xenbus、授权帧已是非负整数、没有控制器，或定义读不到的不列出。这里不显示帧数。USB 控制器起始端口不能代替授权帧，和「没有写明 USB 控制器起始端口」不是同一项。这里只对照，不改控制器。
- **没有写明 xenbus 控制器事件通道**：虚拟机详情的设备区。已有 `type` 为 xenbus 的控制器且填写了 `maxEventChannels`，但值为空或不是非负整数时，列出类型和索引。没有 `maxEventChannels` 属性、不是 xenbus、事件通道已是非负整数、没有控制器，或定义读不到的不列出。这里不显示通道数。xenbus 控制器授权帧不能代替事件通道，和「没有写明 xenbus 控制器授权帧」不是同一项。这里只对照，不改控制器。
- **没有写明控制器队列**：虚拟机详情的设备区。已有 `type` 为 scsi 或 virtio-serial 的控制器且填写了 `driver`，但 `queues` 为空或不是正整数时，列出类型和索引。省略 `queues` 时按默认队列处理，不算没写。没有 `driver` 元素不列出。已填写或已省略、没有这类控制器，或定义读不到的不列出。SCSI 控制器型号不能代替队列，和「没有写明 SCSI 控制器型号」不是同一项。这里只对照，不改控制器。\n- **没有写明 SCSI 控制器型号**：虚拟机详情的设备区。已有 `type` 为 scsi 的控制器，但 `model` 不是 virtio-scsi、lsilogic、auto 等允许型号时才标。已写明型号、没有 SCSI 控制器，或定义读不到的不标。磁盘总线不能代替控制器型号，和「磁盘总线不是 virtio」不是同一项。这里只对照，不改控制器。
- **磁盘没有写明 SCSI 通用 IO**：虚拟机详情的设备区。已有 SCSI 数据盘，但 `source sgio` 不是 filtered、unfiltered 或 virtio-scsilun 时，列出目标和来源。非 SCSI 和光驱不列出。已写明策略、没有 SCSI 数据盘，或定义读不到的不列出。SCSI 控制器型号不能代替通用 IO，和「没有写明 SCSI 控制器型号」不是同一项。这里只对照，不改磁盘。
- **没有写明控制器类型**：虚拟机详情的设备区。已有 `controller`，但 `type` 不是 usb、pci、scsi、sata、ide、virtio-serial、fdc、ccid、isa 或 xenbus 时才标。已写明类型、没有控制器，或定义读不到的不标。SCSI 型号不能代替类型，和「没有写明 SCSI 控制器型号」不是同一项。这里只对照，不改控制器。
- **没有写明控制器索引**：虚拟机详情的设备区。已有 `controller`，但 `index` 为空或不是非负整数时才标。省略 `index` 时按 0 处理，不算没写。已写明或已省略、没有控制器，或定义读不到的不标。控制器类型不能代替序号，和「没有写明控制器类型」不是同一项。这里只对照，不改控制器。
- **没有写明控制器地址**：虚拟机详情的设备区。已有 `controller`，但没有填写 `address type` 时，列出类型和索引。已填写地址、没有控制器，或定义读不到的不列出。控制器类型和索引都不能代替地址，和「没有写明控制器类型」不是同一项。这里只对照，不改控制器。
- **没有写明控制器地址细节**：虚拟机详情的设备区。已有 `controller` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出类型和索引。`usb` 需要 `bus`，`virtio-serial` 和 `ccid` 需要 `controller`。`pci`、`drive`、`spapr-vio`、`ccw`、`isa`、`virtio-mmio`、`dimm` 和 `unassigned` 没有必填细节，空值不标。没有 `address` 元素、类型未知、地址细节已填写、没有控制器，或定义读不到的不列出。这里不显示地址细节。控制器地址不能代替地址细节，和「没有写明控制器地址」不是同一项。这里只对照，不改控制器。
- **没有写明控制器 ACPI 序号**：虚拟机详情的设备区。已有 `controller` 且填写了 `acpi index`，但值为空或不是非负整数时，列出类型和索引。没有 `index` 属性、序号已是非负整数、没有控制器，或定义读不到的不列出。这里不显示序号。控制器地址细节不能代替 ACPI 序号，和「没有写明控制器地址细节」不是同一项。这里只对照，不改控制器。
- **没有写明控制器 ACPI 节点集**：虚拟机详情的设备区。已有 `controller` 且填写了 `acpi nodeset`，但值为空或不是数字、范围、排除项或其逗号组合时，列出类型和索引。没有 `nodeset` 属性、节点集已是 CPU 集合、没有控制器，或定义读不到的不列出。这里不显示节点集。控制器 ACPI 序号不能代替节点集，和「没有写明控制器 ACPI 序号」不是同一项。这里只对照，不改控制器。
- **没有写明控制器别名**：虚拟机详情的设备区。已有 `controller`，但没有填写 `alias name` 时，列出类型和索引。已填写别名、没有控制器，或定义读不到的不列出。控制器类型和驱动都不能代替别名，和「没有写明控制器驱动」不是同一项。这里只对照，不改控制器。
- **没有写明控制器驱动**：虚拟机详情的设备区。已有 `controller`，但没有填写 `driver name` 时，列出类型和索引。已填写驱动、没有控制器，或定义读不到的不列出。控制器类型、索引、地址和型号都不能代替驱动，和「没有写明控制器型号」不是同一项。这里只对照，不改控制器。
- **没有写明控制器 PCI 孔**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `pcihole64`，但 `size` 为空或不是正整数时，列出类型和索引。没有 `pcihole64` 元素、`size` 已是正整数、没有 PCI 控制器，或定义读不到的不列出。控制器型号不能代替 PCI 孔，和「没有写明控制器型号」不是同一项。这里只对照，不改控制器。
- **没有写明控制器机箱号**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `target chassisNr`，但值为空、不是整数或不在 0 到 255 时，列出类型和索引。没有 `chassisNr` 属性、值已在 0 到 255、没有 PCI 控制器，或定义读不到的不列出。允许十六进制写法。控制器型号不能代替机箱号，和「没有写明控制器型号」「没有写明控制器 PCI 孔」不是同一项。这里只对照，不改控制器。
- **没有写明控制器机箱**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `target chassis`，但值为空、不是整数或不在 0 到 255 时，列出类型和索引。没有 `chassis` 属性、值已在 0 到 255、没有 PCI 控制器，或定义读不到的不列出。允许十六进制写法。机箱号不能代替机箱，和「没有写明控制器机箱号」不是同一项。这里只对照，不改控制器。
- **没有写明控制器总线号**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `target busNr`，但值为空、不是整数或不在 0 到 255 时，列出类型和索引。没有 `busNr` 属性、值已在 0 到 255、没有 PCI 控制器，或定义读不到的不列出。允许十六进制写法。控制器索引不能代替总线号，和「没有写明控制器索引」不是同一项。这里只对照，不改控制器。
- **没有写明控制器端口**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `target port`，但值为空、不是整数或不在 0 到 255 时，列出类型和索引。没有 `port` 属性、值已在 0 到 255、没有 PCI 控制器，或定义读不到的不列出。允许十六进制写法。控制器总线号不能代替端口，和「没有写明控制器总线号」不是同一项。这里只对照，不改控制器。
- **没有写明控制器热插拔**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `target hotplug`，但值为空或不是 on 或 off 时，列出类型和索引。没有 `hotplug` 属性、值已是 on 或 off、没有 PCI 控制器，或定义读不到的不列出。大小写不限。控制器型号不能代替热插拔，和「没有写明控制器型号」不是同一项。这里只对照，不改控制器。
- **没有写明控制器节点**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `target node`，但值为空或不是非负整数时，列出类型和索引。没有 `node` 元素、值已是非负整数、没有 PCI 控制器，或定义读不到的不列出。控制器索引不能代替节点，和「没有写明控制器索引」不是同一项。这里只对照，不改控制器。
- **没有写明控制器预留内存**：虚拟机详情的设备区。已有 `type` 为 pci 的控制器且填写了 `target memReserve`，但值为空或不是非负整数时，列出类型和索引。没有 `memReserve` 属性、值已是非负整数、没有 PCI 控制器，或定义读不到的不列出。PCI 孔不能代替预留内存，和「没有写明控制器 PCI 孔」不是同一项。这里只对照，不改控制器。
- **没有写明控制器型号**：虚拟机详情的设备区。已有 `controller`，且 `type` 不是 scsi 或 usb，但没有填写 `model` 时，列出类型和索引。SCSI 和 USB 控制器不在这里列出。已填写型号、没有这类控制器，或定义读不到的不列出。控制器类型、索引和地址都不能代替型号，和「没有写明 SCSI 控制器型号」「没有写明 USB 控制器型号」不是同一项。这里只对照，不改控制器。
- **没有写明 USB 控制器型号**：虚拟机详情的设备区。已有 `type` 为 usb 的控制器，但 `model` 不是 qemu-xhci、nec-xhci、ich9-ehci1、piix3-uhci 或 none 等允许型号时才标。已写明型号、没有 USB 控制器，或定义读不到的不标。控制器类型和 SCSI 型号都不能代替它，和「没有写明控制器类型」「没有写明 SCSI 控制器型号」不是同一项。这里只对照，不改控制器。
- **没有写明集线器别名**：虚拟机详情的设备区。已有 `hub` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出类型。没有 `alias` 元素、别名已由这些字符组成、没有集线器，或定义读不到的不列出。集线器类型不能代替它，和「没有写明集线器类型」不是同一项。这里只对照，不显示别名，不改集线器。
- **没有写明集线器地址细节**：虚拟机详情的设备区。已有 `hub` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出类型。usb 需要 bus，virtio-serial 和 ccid 需要 controller。pci、drive、spapr-vio、ccw、isa、virtio-mmio、dimm 和 unassigned 没有必填细节，空值不标。没有 `address` 元素、类型未知、没有集线器，或定义读不到的不列出。这里不显示地址细节。集线器地址不能代替它，和「没有写明集线器地址」不是同一项。这里只对照，不改集线器。
- **没有写明直通设备模式**：虚拟机详情的设备区。已有 `hostdev`，但 `mode` 不是 subsystem 或 capabilities 时，列出类型。已写明模式、没有直通设备，或定义读不到的不列出。直通设备类型不能代替模式，和「没有写明直通设备类型」不是同一项。这里只对照，不改设备。
- **没有写明直通设备别名**：虚拟机详情的设备区。已有 `hostdev`，但没有填写 `alias name` 时，列出类型。已填写别名、没有直通设备，或定义读不到的不列出。直通设备类型不能代替别名，和「没有写明直通设备类型」不是同一项。这里只对照，不改设备。\n- **没有写明直通设备类型**：虚拟机详情的设备区。已有 `hostdev`，但 `type` 不是 pci、usb、scsi、scsi_host、mdev、storage、misc 或 net 时才标。已写明类型、没有直通设备，或定义读不到的不标。有没有 IOMMU 不能代替类型，和「没有 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明直通设备驱动**：虚拟机详情的设备区。已有 `hostdev`，但 `driver name` 不是 vfio 或 kvm 时才标。已写明驱动、没有直通设备，或定义读不到的不标。直通设备类型不能代替驱动，和「没有写明直通设备类型」不是同一项。这里只对照，不改设备。
- **没有写明直通设备托管**：虚拟机详情的设备区。已有 `hostdev`，但 `managed` 不是 yes 或 no 时才标。已写明托管、没有直通设备，或定义读不到的不标。直通设备类型和驱动都不能代替托管，和「没有写明直通设备类型」「没有写明直通设备驱动」不是同一项。这里只对照，不改设备。
- **没有写明直通设备启动策略**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `startupPolicy`，但值为空或不是 mandatory、requisite 或 optional 时才标。没有 `startupPolicy` 属性、已写成这三项、没有直通设备，或定义读不到的不标。直通设备托管不能代替启动策略，和「没有写明直通设备托管」不是同一项。这里只对照，不改设备。
- **没有写明直通设备启动顺序**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `boot`，但 `order` 为空或不是正整数时，列出类型。没有 `boot` 元素、顺序已是正整数、没有直通设备，或定义读不到的不列出。直通设备启动策略不能代替启动顺序，和「没有写明直通设备启动策略」不是同一项。这里只对照，不改设备。
- **没有写明直通设备启动参数**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `boot loadparm`，但值为空或不是 1 到 8 位字母、数字、点或空格时，列出类型。没有 `loadparm` 属性、参数已写成合法值、没有直通设备，或定义读不到的不列出。这里不显示参数。直通设备启动顺序不能代替启动参数，和「没有写明直通设备启动顺序」不是同一项。这里只对照，不改设备。
- **没有写明直通设备启动映像**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `rom enabled`，但值为空或不是 yes 或 no 时，列出类型。没有 `enabled` 属性、已写成 yes 或 no、没有直通设备，或定义读不到的不列出。这里不显示启动映像路径。直通设备启动策略不能代替启动映像，和「没有写明直通设备启动策略」不是同一项。这里只对照，不改设备。
- **没有写明直通设备启动映像基址**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `rom bar`，但值为空或不是 on 或 off 时，列出类型。没有 `bar` 属性、已写成 on 或 off、没有直通设备，或定义读不到的不列出。直通设备启动映像不能代替启动映像基址，和「没有写明直通设备启动映像」不是同一项。这里只对照，不改设备。
- **没有写明直通设备启动映像文件**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `rom file`，但值为空或不是绝对路径时，列出类型。没有 `file` 属性、路径已是绝对路径、没有直通设备，或定义读不到的不列出。这里不显示路径。直通设备启动映像基址不能代替启动映像文件，和「没有写明直通设备启动映像基址」不是同一项。这里只对照，不改设备。
- **没有写明直通设备 ACPI 序号**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `acpi index`，但值为空或不是非负整数时，列出类型。没有 `index` 属性、序号已写成非负整数、没有直通设备，或定义读不到的不列出。直通设备启动策略不能代替 ACPI 序号，和「没有写明直通设备启动策略」不是同一项。这里只对照，不改设备。
- **没有写明直通设备 ACPI 节点集**：虚拟机详情的设备区。已有 `hostdev` 且填写了 `acpi nodeset`，但值为空或不是数字、范围、排除项或其逗号组合时，列出类型。没有 `nodeset` 属性、节点集已写成 CPU 集合、没有直通设备，或定义读不到的不列出。这里不显示节点集。直通设备 ACPI 序号不能代替节点集，和「没有写明直通设备 ACPI 序号」不是同一项。这里只对照，不改设备。
- **没有写明直通设备来宾复位**：虚拟机详情的设备区。已有 USB 直通设备且 `source` 填写了 `guestReset`，但值为空或不是 off、uninitialized 或 on 时，列出类型。没有 `guestReset` 属性、已写成这三项、不是 USB 直通设备、没有直通设备，或定义读不到的不列出。直通设备启动策略不能代替来宾复位，和「没有写明直通设备启动策略」不是同一项。这里只对照，不改设备。
- **没有写明直通设备 USB 厂商**：虚拟机详情的设备区。已有 USB 直通设备且 `source` 填写了 `vendor id`，但值为空或不是可选 0x 加 1 到 4 位十六进制时，列出类型。没有 `vendor` 元素、编号已是这个格式、不是 USB 直通、没有直通设备，或定义读不到的不列出。直通设备来宾复位不能代替 USB 厂商，和「没有写明直通设备来宾复位」不是同一项。这里只对照，不显示编号，不改设备。
- **没有写明直通设备 USB 产品**：虚拟机详情的设备区。已有 USB 直通设备且 `source` 填写了 `product id`，但值为空或不是可选 0x 加 1 到 4 位十六进制时，列出类型。没有 `product` 元素、编号已是这个格式、不是 USB 直通、没有直通设备，或定义读不到的不列出。直通设备来宾复位不能代替 USB 产品，和「没有写明直通设备来宾复位」不是同一项。这里只对照，不显示编号，不改设备。
- **没有写明直通设备写过滤**：虚拟机详情的设备区。已有 PCI 直通设备且 `source` 填写了 `writeFiltering`，但值为空或不是 yes 或 no 时，列出类型。没有 `writeFiltering` 属性、已写成 yes 或 no、不是 PCI 直通设备、没有直通设备，或定义读不到的不列出。直通设备来宾复位不能代替写过滤，和「没有写明直通设备来宾复位」不是同一项。这里只对照，不改设备。
- **没有写明直通设备帧缓冲**：虚拟机详情的设备区。已有 PCI 直通设备且填写了 `ramfb`，但值为空或不是 on 或 off 时，列出类型。没有 `ramfb` 属性、已写成 on 或 off、不是 PCI 直通设备、没有直通设备，或定义读不到的不列出。直通设备启动映像不能代替帧缓冲，和「没有写明直通设备启动映像」不是同一项。这里只对照，不改设备。
- **没有写明直通设备显示**：虚拟机详情的设备区。已有 PCI 直通设备且填写了 `display`，但值为空或不是 on 或 off 时，列出类型。没有 `display` 属性、已写成 on 或 off、不是 PCI 直通设备、没有直通设备，或定义读不到的不列出。直通设备帧缓冲不能代替显示，和「没有写明直通设备帧缓冲」不是同一项。这里只对照，不改设备。
- **没有写明直通设备地址类型**：虚拟机详情的设备区。已有直通设备且填写了 `address`，但 `type` 为空或不是 pci、drive、virtio-serial、ccid、usb、spapr-vio、ccw、isa、virtio-mmio、dimm 或 unassigned 时，列出类型。没有 `address` 元素、类型已是这些值、没有直通设备，或定义读不到的不列出。这里不显示地址类型。直通设备类型不能代替地址类型，和「没有写明直通设备类型」不是同一项。这里只对照，不改设备。
- **没有写明直通设备只读**：虚拟机详情的设备区。已有直通设备且填写了 `readonly`，但元素带了子内容时，列出类型。没有 `readonly` 元素、元素已是空的、没有直通设备，或定义读不到的不列出。直通设备地址类型不能代替只读，和「没有写明直通设备地址类型」不是同一项。这里只对照，不改设备。
- **没有写明直通设备可共享**：虚拟机详情的设备区。已有直通设备且填写了 `shareable`，但元素带了子内容时，列出类型。没有 `shareable` 元素、元素已是空的、没有直通设备，或定义读不到的不列出。直通设备只读不能代替可共享，和「没有写明直通设备只读」不是同一项。这里只对照，不改设备。
- **没有写明直通设备组队**：虚拟机详情的设备区。已有 PCI 直通设备且填写了 `teaming`，但 `type` 为空或不是 persistent 或 transient，或 `type` 为 transient 但 `persistent` 为空或不是别名时，列出类型。没有 `teaming` 元素、组队已写明、不是 PCI 直通、没有直通设备，或定义读不到的不列出。直通设备可共享不能代替组队，和「没有写明直通设备可共享」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明直通设备 SCSI 通用 IO**：虚拟机详情的设备区。已有 SCSI 直通设备且填写了 `sgio`，但值为空或不是 filtered 或 unfiltered 时，列出类型。没有 `sgio` 属性、已写成这两项、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备组队不能代替通用 IO，和「没有写明直通设备组队」不是同一项。这里只对照，不改设备。
- **没有写明直通设备原始 IO**：虚拟机详情的设备区。已有 SCSI 直通设备且填写了 `rawio`，但值为空或不是 yes 或 no 时，列出类型。没有 `rawio` 属性、已写成 yes 或 no、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 通用 IO 不能代替原始 IO，和「没有写明直通设备 SCSI 通用 IO」不是同一项。这里只对照，不改设备。
- **没有写明直通设备 SCSI 源协议**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source` 填写了 `protocol`，但值为空或不是 adapter 或 iscsi 时，列出类型。没有 `protocol` 属性、已写成这两项、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备原始 IO 不能代替源协议，和「没有写明直通设备原始 IO」不是同一项。这里只对照，不显示协议，不改设备。
- **没有写明直通设备 SCSI 源名称**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source protocol` 为 iscsi 并填写了 `name`，但值为空时，列出类型。没有 `name` 属性、名称已填写、不是 iSCSI 源、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源协议不能代替源名称，和「没有写明直通设备 SCSI 源协议」不是同一项。这里只对照，不显示名称，不改设备。
- **没有写明直通设备 SCSI 源主机**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source protocol` 为 iscsi 并填写了 `host name`，但值为空时，列出类型。没有 `host` 元素或没有 `name` 属性、主机名已填写、不是 iSCSI 源、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源名称不能代替源主机，和「没有写明直通设备 SCSI 源名称」不是同一项。这里只对照，不显示主机名，不改设备。
- **没有写明直通设备 SCSI 源端口**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source protocol` 为 iscsi 并填写了 `host port`，但值为空或不是 0 到 65535 时，列出类型。没有 `port` 属性、端口已是 0 到 65535、不是 iSCSI 源、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源主机不能代替源端口，和「没有写明直通设备 SCSI 源主机」不是同一项。这里只对照，不改设备。
- **没有写明直通设备 SCSI 认证用户**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source protocol` 为 iscsi 并填写了 `auth username`，但值为空或不是字母、数字、下划线、加号或短横线时，列出类型。没有 `username` 属性、用户名已是这些字符、不是 iSCSI 源、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源端口不能代替认证用户，和「没有写明直通设备 SCSI 源端口」不是同一项。这里只对照，不显示用户名，不改设备。
- **没有写明直通设备 SCSI 认证密钥**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source protocol` 为 iscsi 并填写了 `auth secret`，但 `type` 为空或不是 ceph 或 iscsi，或既没有合法 uuid 也没有合法 usage 时，列出类型。没有 `secret` 元素、type 已是 ceph 或 iscsi 且 uuid 或 usage 已填写、不是 iSCSI 源、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 认证用户不能代替认证密钥，和「没有写明直通设备 SCSI 认证用户」不是同一项。这里只对照，不显示密钥，不改设备。
- **没有写明直通设备 SCSI 发起者**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source protocol` 为 iscsi 并填写了 `initiator iqn name`，但值为空时，列出类型。没有 `initiator` 或没有 `iqn name`、名称已填写、不是 iSCSI 源、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源名称不能代替发起者，和「没有写明直通设备 SCSI 源名称」不是同一项。这里只对照，不显示名称，不改设备。
- **没有写明直通设备 SCSI 适配器**：虚拟机详情的设备区。已有 SCSI 直通设备且填写了 `adapter`，但 `type` 不是 scsi_host 或 fc_host，或 scsi_host 既没有名称也没有父地址，或 fc_host 的 `wwpn` 为空或不是 naa 加 16 位十六进制时，列出类型。没有 `adapter` 元素、适配器已写明、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源协议不能代替适配器，和「没有写明直通设备 SCSI 源协议」不是同一项。这里只对照，不显示名称或 wwpn，不改设备。
- **没有写明直通设备 SCSI 源总线**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source address` 填写了 `bus`，但值为空或不是 1 到 2 位十进制时，列出类型。没有 `bus` 属性、总线已写成 1 到 2 位十进制、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 适配器不能代替源总线，和「没有写明直通设备 SCSI 适配器」不是同一项。这里只对照，不改设备。
- **没有写明直通设备 SCSI 源目标**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source address` 填写了 `target`，但值为空或不是 1 到 10 位十进制时，列出类型。没有 `target` 属性、目标已写成 1 到 10 位十进制、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源总线不能代替源目标，和「没有写明直通设备 SCSI 源总线」不是同一项。这里只对照，不改设备。
- **没有写明直通设备 SCSI 源单元**：虚拟机详情的设备区。已有 SCSI 直通设备且 `source address` 填写了 `unit`，但值为空或不是 1 到 20 位十进制时，列出类型。没有 `unit` 属性、单元已写成 1 到 20 位十进制、不是 SCSI 直通、没有直通设备，或定义读不到的不列出。直通设备 SCSI 源目标不能代替源单元，和「没有写明直通设备 SCSI 源目标」不是同一项。这里只对照，不改设备。
- **没有写明直通设备主机 WWPN**：虚拟机详情的设备区。已有 `scsi_host` 直通设备且 `source` 填写了 `wwpn`，但值为空或不是 naa 加 16 位十六进制时，列出类型。没有 `wwpn` 属性、WWPN 已是 naa 加 16 位十六进制、不是 `scsi_host`、没有直通设备，或定义读不到的不列出。直通设备类型不能代替主机 WWPN，和「没有写明直通设备类型」不是同一项。这里只对照，不显示 wwpn，不改设备。
- **没有写明直通设备块路径**：虚拟机详情的设备区。已有 `storage` 直通设备且 `source` 填写了 `block`，但值为空或不是绝对路径时，列出类型。没有 `block` 元素、块路径已是绝对路径、不是 `storage` 直通、没有直通设备，或定义读不到的不列出。直通设备类型不能代替块路径，和「没有写明直通设备类型」不是同一项。这里只对照，不显示路径，不改设备。
- **没有写明直通设备字符路径**：虚拟机详情的设备区。已有 `misc` 直通设备且 `source` 填写了 `char`，但值为空或不是绝对路径时，列出类型。没有 `char` 元素、字符路径已是绝对路径、不是 `misc` 直通、没有直通设备，或定义读不到的不列出。直通设备类型不能代替字符路径，和「没有写明直通设备类型」不是同一项。这里只对照，不显示路径，不改设备。
- **没有写明直通设备网卡接口**：虚拟机详情的设备区。已有 `net` 直通设备且 `source` 填写了 `interface`，但值为空时，列出类型。没有 `interface` 元素、接口名已填写、不是 `net` 直通、没有直通设备，或定义读不到的不列出。直通设备类型不能代替网卡接口，和「没有写明直通设备类型」不是同一项。这里只对照，不显示接口名，不改设备。
- **没有写明直通设备主机协议**：虚拟机详情的设备区。已有 `scsi_host` 直通设备且 `source` 填写了 `protocol`，但值为空或不是 vhost 时，列出类型。没有 `protocol` 属性、协议已写成 vhost、不是 `scsi_host`、没有直通设备，或定义读不到的不列出。直通设备主机 WWPN 不能代替主机协议，和「没有写明直通设备主机 WWPN」不是同一项。这里只对照，不显示协议，不改设备。
- **没有写明直通设备中介型号**：虚拟机详情的设备区。已有 `mdev` 直通设备且填写了 `model`，但值为空或不是 vfio-pci、vfio-ccw 或 vfio-ap 时，列出类型。没有 `model` 属性、型号已是这三项之一、不是 `mdev`、没有直通设备，或定义读不到的不列出。直通设备类型不能代替中介型号，和「没有写明直通设备类型」不是同一项。这里只对照，不改设备。
- **没有写明直通设备中介标识**：虚拟机详情的设备区。已有 `mdev` 直通设备且 `source address` 填写了 `uuid`，但值为空或不是 32 位十六进制或带连字符的 UUID 时，列出类型。没有 `uuid` 属性、标识已是 UUID、不是 `mdev`、没有直通设备，或定义读不到的不列出。直通设备中介型号不能代替中介标识，和「没有写明直通设备中介型号」不是同一项。这里只对照，不显示标识，不改设备。
- **没有写明文件系统类型**：虚拟机详情的设备区。已有 `filesystem`，但 `type` 不是 file、block、mount、bind、template 或 ram 时才标。已写明类型、没有文件系统，或定义读不到的不标。内存来源不能代替它，和「没有写明内存来源」不是同一项。这里只对照，不改设备。
- **没有写明文件系统驱动**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `driver`，但 `type` 为空或不是 path、handle、loop、nbd 或 virtiofs 时才标。没有 `driver` 元素、驱动已是这些值、没有文件系统，或定义读不到的不标。文件系统类型不能代替驱动，和「没有写明文件系统类型」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统驱动队列**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `driver` 的 `queue`，但值为空或不是正整数时才标。没有 `queue` 属性、队列已是正整数、没有文件系统，或定义读不到的不标。文件系统驱动不能代替队列长度，和「没有写明文件系统驱动」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统写策略**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `driver` 的 `wrpolicy`，但值为空或不是 immediate 时才标。没有 `wrpolicy` 属性、写策略已是 immediate、没有文件系统，或定义读不到的不标。文件系统驱动不能代替写策略，和「没有写明文件系统驱动」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统多设备策略**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `target` 的 `multidevs`，但值为空或不是 default、remap、forbid 或 warn 时才标。没有 `multidevs` 属性、多设备策略已是这些值、没有文件系统，或定义读不到的不标。文件系统写策略不能代替多设备策略，和「没有写明文件系统写策略」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统文件权限**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `target` 的 `fmode`，但值为空或不是三位到四位八进制权限时才标。没有 `fmode` 属性、文件权限已是三位到四位八进制、没有文件系统，或定义读不到的不标。文件系统多设备策略不能代替文件权限，和「没有写明文件系统多设备策略」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统目录权限**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `target` 的 `dmode`，但值为空或不是三位到四位八进制权限时才标。没有 `dmode` 属性、目录权限已是三位到四位八进制、没有文件系统，或定义读不到的不标。文件系统文件权限不能代替目录权限，和「没有写明文件系统文件权限」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统沙箱**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `binary` 的 `sandbox`，但 `mode` 为空或不是 namespace 或 chroot 时才标。没有 `sandbox` 元素、沙箱模式已是 namespace 或 chroot、没有文件系统，或定义读不到的不标。文件系统目录权限不能代替沙箱，和「没有写明文件系统目录权限」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统缓存**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `binary` 的 `cache`，但 `mode` 为空或不是 none 或 always 时才标。没有 `cache` 元素、缓存模式已是 none 或 always、没有文件系统，或定义读不到的不标。文件系统扩展属性不能代替缓存，和「没有写明文件系统扩展属性」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统型号**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `model`，但值为空或不是 virtio、virtio-transitional 或 virtio-non-transitional 时才标。没有 `model` 属性、型号已是这些值、没有文件系统，或定义读不到的不标。文件系统目录权限不能代替型号，和「没有写明文件系统目录权限」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统目标**：虚拟机详情的设备区。已有 `filesystem`，但没有填写 `target dir` 时才标。已填写目标、没有文件系统，或定义读不到的不标。文件系统类型不能代替目标，和「没有写明文件系统类型」不是同一项。这里只对照，不改设备。
- **没有写明文件系统访问方式**：虚拟机详情的设备区。已有 `filesystem`，但 `accessmode` 不是 passthrough、mapped 或 squash 时才标。已写明访问方式、没有文件系统，或定义读不到的不标。文件系统类型和目标都不能代替访问方式，和「没有写明文件系统类型」「没有写明文件系统目标」不是同一项。这里只对照，不改设备。
- **没有写明文件系统只读**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `readonly`，但值不是 yes 或 no 时才标。没有 `readonly` 属性、已写成 yes 或 no、没有文件系统，或定义读不到的不标。文件系统访问方式不能代替只读，和「没有写明文件系统访问方式」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统块设备来源**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `source dev`，但值为空或不是以 `/` 开头的绝对路径时才标。没有 `dev` 属性、路径已是绝对路径、没有文件系统，或定义读不到的不标。目录、卷名或文件来源不能代替块设备，和「没有写明文件系统来源」「没有写明文件系统文件来源」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统套接字来源**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `source socket`，但值为空或不是以 `/` 开头的绝对路径时才标。没有 `socket` 属性、路径已是绝对路径、没有文件系统，或定义读不到的不标。目录、卷名、文件或块设备来源不能代替套接字，和「没有写明文件系统来源」「没有写明文件系统文件来源」「没有写明文件系统块设备来源」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统二进制路径**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `binary path`，但值为空或不是以 `/` 开头的绝对路径时才标。没有 `path` 属性、路径已是绝对路径、没有文件系统，或定义读不到的不标。文件系统沙箱不能代替二进制路径，和「没有写明文件系统沙箱」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统用户映射**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `idmap uid`，但 `start`、`target` 或 `count` 为空或不是非负整数时才标。没有 `uid` 元素、三项都已是非负整数、没有文件系统，或定义读不到的不标。文件系统二进制路径不能代替用户映射，和「没有写明文件系统二进制路径」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统驱动 IOMMU**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `driver iommu`，但值为空或不是 `on` 或 `off` 时才标。没有 `iommu` 属性、已写成 on 或 off、没有文件系统，或定义读不到的不标。文件系统驱动格式不能代替地址隔离开关，和「没有写明文件系统驱动格式」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统组映射**：虚拟机详情的设备区。已有 `filesystem` 且填写了 `idmap gid`，但 `start`、`target` 或 `count` 为空或不是非负整数时才标。没有 `gid` 元素、三项都已是非负整数、没有文件系统，或定义读不到的不标。文件系统用户映射不能代替组映射，和「没有写明文件系统用户映射」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统来源**：虚拟机详情的设备区。已有 `filesystem`，但没有填写 `source dir` 或 `name` 时，列出目标和类型。已填写来源、没有文件系统，或定义读不到的不列出。文件系统类型、目标和访问方式都不能代替来源，和「没有写明文件系统目标」不是同一项。这里只对照，不改设备。
- **没有写明文件系统启动顺序**：虚拟机详情的设备区。已有文件系统且填写了 `boot`，但 `order` 为空或不是正整数时，列出目标。没有 `boot` 元素、顺序已是正整数、没有文件系统，或定义读不到的不列出。文件系统目标不能代替启动顺序，和「没有写明文件系统目标」不是同一项。这里只对照，不改文件系统。
- **没有写明文件系统启动参数**：虚拟机详情的设备区。已有文件系统且填写了 `boot loadparm`，但值为空或不是 1 到 8 位字母、数字、点或空格时，列出目标。没有 `loadparm` 属性、参数已写成合法值、没有文件系统，或定义读不到的不列出。这里不显示参数。文件系统启动顺序不能代替启动参数，和「没有写明文件系统启动顺序」不是同一项。这里只对照，不改文件系统。
- **没有写明图形控制台类型**：虚拟机详情的设备区。已有 `graphics`，但 `type` 不是 vnc、spice、rdp、sdl、desktop、dbus 或 egl-headless 时才标。已写明类型、没有图形控制台，或定义读不到的不标。监听地址和密码不能代替协议类型，和「控制台暴露」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台压缩**：虚拟机详情的设备区。已有图形控制台且填写了 `compression`，但值为空或不是 auto、never、always 或 off 时才标。没有 `compression` 属性、已写成这四项、没有图形控制台，或定义读不到的不标。图形控制台类型不能代替压缩方式，和「没有写明图形控制台类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台默认通道**：虚拟机详情的设备区。已有图形控制台且填写了 `defaultMode`，但值为空或不是 any、secure 或 insecure 时才标。没有 `defaultMode` 属性、已写成这三项、没有图形控制台，或定义读不到的不标。图形控制台电源控制不能代替默认通道，和「没有写明图形控制台电源控制」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台通道名称**：虚拟机详情的设备区。已有图形控制台且填写了 `channel`，但 `name` 为空或不是 main、display、inputs、cursor、playback、record、smartcard 或 usbredir 时才标。没有 `channel` 元素、名称已是这八项、没有图形控制台，或定义读不到的不标。图形控制台默认通道不能代替通道名称，和「没有写明图形控制台默认通道」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台图像压缩**：虚拟机详情的设备区。已有图形控制台且填写了 image 的 compression，但值为空或不是 auto_glz、auto_lz、quic、glz、lz 或 off 时才标。没有 image 元素、已写成这六项、没有图形控制台，或定义读不到的不标。图形控制台压缩不能代替图像压缩，和「没有写明图形控制台压缩」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台 JPEG 压缩**：虚拟机详情的设备区。已有图形控制台且填写了 jpeg 的 compression，但值为空或不是 auto、never 或 always 时才标。没有 jpeg 元素、已写成这三项、没有图形控制台，或定义读不到的不标。图形控制台图像压缩不能代替 JPEG 压缩，和「没有写明图形控制台图像压缩」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台无损压缩**：虚拟机详情的设备区。已有图形控制台且填写了 zlib 的 compression，但值为空或不是 auto、never 或 always 时才标。没有 zlib 元素、已写成这三项、没有图形控制台，或定义读不到的不标。图形控制台 JPEG 压缩不能代替无损压缩，和「没有写明图形控制台 JPEG 压缩」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台音频压缩**：虚拟机详情的设备区。已有图形控制台且填写了 playback 的 compression，但值为空或不是 on 或 off 时才标。没有 playback 元素、已写成 on 或 off、没有图形控制台，或定义读不到的不标。图形控制台无损压缩不能代替音频压缩，和「没有写明图形控制台无损压缩」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台剪贴板**：虚拟机详情的设备区。已有图形控制台且填写了 clipboard 的 copypaste，但值为空或不是 yes 或 no 时才标。没有 clipboard 元素、已写成 yes 或 no、没有图形控制台，或定义读不到的不标。图形控制台视频流不能代替剪贴板开关，和「没有写明图形控制台视频流」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台监听类型**：虚拟机详情的设备区。已有 `graphics`，但 `listen type` 不是 address、network、socket 或 none 时才标。已写明监听类型、没有图形控制台，或定义读不到的不标。图形控制台类型不能代替监听类型，和「没有写明图形控制台类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台共享策略**：虚拟机详情的设备区。已有图形控制台且填写了 `sharePolicy`，但值不是 allow-exclusive、force-shared 或 ignore 时才标。没有 `sharePolicy` 属性不标。已写明、没有图形控制台，或定义读不到的不标。图形控制台监听类型不能代替共享策略，和「没有写明图形控制台监听类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台连接状态**：虚拟机详情的设备区。已有图形控制台且填写了 `connected`，但值不是 connect、disconnect 或 keep 时才标。没有 `connected` 属性不标。已写明、没有图形控制台，或定义读不到的不标。图形控制台类型不能代替连接状态，和「没有写明图形控制台类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台口令有效期**：虚拟机详情的设备区。已有图形控制台且填写了 `passwd`，但没有填写 `passwdValidTo` 时才标。没有 `passwd` 不标。这里只说明有没有填写，不显示口令或有效期内容。已填写、没有图形控制台，或定义读不到的不标。图形控制台口令不能代替有效期，和「没有写明图形控制台密码」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台安全通道**：虚拟机详情的设备区。已有图形控制台且填写了 `tlsPort`，但值为空或不是非负整数时才标。没有 `tlsPort` 属性不标。已写明、没有图形控制台，或定义读不到的不标。图形控制台监听类型不能代替安全通道，和「没有写明图形控制台监听类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台网页套接字**：虚拟机详情的设备区。已有图形控制台且填写了 `websocket`，但值为空或不是 -1 或非负整数时才标。没有 `websocket` 属性不标。已写明、没有图形控制台，或定义读不到的不标。图形控制台端口不能代替网页套接字，和「没有写明图形控制台端口」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台键位**：虚拟机详情的设备区。已有图形控制台但没有填写 `keymap` 时才标。已填写、没有图形控制台，或定义读不到的不标。图形控制台类型不能代替键位，和「没有写明图形控制台类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台密码**：虚拟机详情的设备区。已有图形控制台但没有填写 `passwd` 时才标。这里只说明有没有填写，不显示口令内容。已填写、没有图形控制台，或定义读不到的不标。图形控制台类型不能代替口令，和「没有写明图形控制台类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台自动端口**：虚拟机详情的设备区。已有图形控制台且填写了 `autoport`，但值不是 yes 或 no 时才标。没有 `autoport` 属性不标。已写明 yes 或 no、没有图形控制台，或定义读不到的不标。图形控制台端口不能代替自动端口，和「没有写明图形控制台端口」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台端口**：虚拟机详情的设备区。已有 `graphics`，但 `port` 为空或不是非负整数时才标。省略 `port` 时启动后再分配，不算没写。已写明或已省略、没有图形控制台，或定义读不到的不标。图形控制台类型和监听类型都不能代替端口，和「没有写明图形控制台类型」不是同一项。这里只对照，不改控制台。
- **没有写明图形控制台地址**：虚拟机详情的设备区。已有 `graphics`，但没有填写 `address type` 时，列出类型。已填写地址、没有图形控制台，或定义读不到的不列出。图形控制台类型、监听类型和端口都不能代替地址，和「没有写明图形控制台端口」不是同一项。这里只对照，不改控制台。
- **没有写明网卡连接类型**：虚拟机详情的设备区。已有网卡，但 `type` 不是 bridge、network、direct、user、vhostuser 等允许连接类型时，列出 MAC。已写明类型、没有网卡，或定义读不到的不列出。模拟后端和带宽上限不能代替连接类型，和「网卡仍走模拟后端」不是同一项。这里只对照，不改网卡。
- **没有写明网卡虚拟端口**：虚拟机详情的设备区。已有网卡，但没有填写 `virtualport type` 时，列出 MAC、型号或连接类型。已填写虚拟端口、没有网卡，或定义读不到的不列出。连接类型不能代替虚拟端口，和「没有写明网卡连接类型」不是同一项。这里只对照，不改网卡。\n- **没有写明网卡后端**：虚拟机详情的设备区。已有网卡，但没有填写 `backend type` 时，列出 MAC、型号或连接类型。已填写后端、没有网卡，或定义读不到的不列出。驱动名称不能代替后端，和「没有写明网卡驱动」不是同一项。这里只对照，不改网卡。\n- **没有写明网卡驱动**：虚拟机详情的设备区。已有网卡，但没有填写 `driver name` 时，列出 MAC、型号或连接类型。已填写驱动、没有网卡，或定义读不到的不列出。网卡型号和目标都不能代替驱动，和「没有写明网卡型号」不是同一项。这里只对照，不改网卡。\n- **没有写明网卡目标**：虚拟机详情的设备区。已有网卡，但没有填写 `target dev` 时，列出 MAC、型号或连接类型。已填写目标、没有网卡，或定义读不到的不列出。连接类型和型号都不能代替目标，和「没有写明网卡连接类型」不是同一项。这里只对照，不改网卡。
- **没有写明网卡 MTU**：虚拟机详情的设备区。已有网卡且填写了 `mtu`，但 `size` 为空或不是正整数时，列出 MAC。没有 `mtu` 元素、`size` 已是正整数、没有网卡，或定义读不到的不列出。网卡型号不能代替 MTU，和「没有写明网卡型号」不是同一项。这里只对照，不改网卡。
- **没有写明网卡型号**：虚拟机详情的设备区。已有网卡，但 `model type` 不是 virtio、e1000e、rtl8139 等允许型号时，列出 MAC。已写明型号、没有网卡，或定义读不到的不列出。连接类型和带宽上限都不能代替型号，和「没有写明网卡连接类型」不是同一项。这里只对照，不改网卡。
- **没有写明网卡启动顺序**：虚拟机详情的设备区。已有网卡且填写了 `boot`，但 `order` 为空或不是正整数时，列出 MAC、型号或连接类型。没有 `boot` 元素、顺序已是正整数、没有网卡，或定义读不到的不列出。网卡型号不能代替启动顺序，和「没有写明网卡型号」不是同一项。这里只对照，不改网卡。
- **没有写明网卡启动参数**：虚拟机详情的设备区。已有网卡且填写了 `boot loadparm`，但值为空或不是 1 到 8 位字母、数字、点或空格时，列出 MAC、型号或连接类型。没有 `loadparm` 属性、参数已写成合法值、没有网卡，或定义读不到的不列出。这里不显示参数。网卡启动顺序不能代替启动参数，和「没有写明网卡启动顺序」不是同一项。这里只对照，不改网卡。
- **没有写明网卡别名**：虚拟机详情的设备区。已有网卡，但没有填写 `alias name` 时，列出 MAC、型号或连接类型。已填写别名、没有网卡，或定义读不到的不列出。型号和地址都不能代替别名，和「没有写明网卡型号」不是同一项。这里只对照，不改网卡。
- **没有写明网卡过滤**：虚拟机详情的设备区。已有网卡，但没有填写 `filterref filter` 时，列出 MAC、型号或连接类型。已填写过滤、没有网卡，或定义读不到的不列出。型号和地址都不能代替过滤，和「没有写明网卡型号」不是同一项。这里只对照，不改网卡。
- **没有写明网卡脚本**：虚拟机详情的设备区。已有 `type` 为 ethernet 的网卡，但没有填写 `script path` 时，列出 MAC 或型号。其它连接类型不列出。已填写脚本、没有以太网网卡，或定义读不到的不列出。连接类型不能代替脚本，和「没有写明网卡连接类型」不是同一项。这里只对照，不改网卡。
- **没有写明网卡地址**：虚拟机详情的设备区。已有网卡，但没有填写 `mac address` 时，列出连接类型和型号。已填写地址、没有网卡，或定义读不到的不列出。连接类型和型号都不能代替地址，和「没有写明网卡型号」不是同一项。这里只对照，不改网卡。
- **没有写明串口目标类型**：虚拟机详情的设备区。已有 `serial`，但 `target type` 不是 isa-serial、usb-serial、pci-serial、system-serial、sclp-serial、spapr-vio-serial 或 isa-debug 时才标。已写明目标类型、没有串口，或定义读不到的不标。有没有 virtio 串口通道不能代替目标类型，和「没有 virtio 串口通道」不是同一项。这里只对照，不改串口。
- **没有写明串口类型**：虚拟机详情的设备区。已有 `serial`，但 `type` 不是 pty、file、tcp、unix、dev 等允许来源时才标。已写明类型、没有串口，或定义读不到的不标。串口目标类型不能代替来源，和「没有写明串口目标类型」不是同一项。这里只对照，不改串口。
- **没有写明串口来源模式**：虚拟机详情的设备区。已有 `serial` 且填写了 `source`，但 `mode` 为空或不是 bind、connect 或 server 时才标。没有 `source` 元素、模式已是这三项、没有串口，或定义读不到的不标。串口类型不能代替来源模式，和「没有写明串口类型」不是同一项。这里只对照，不改串口。
- **没有写明串口目标端口**：虚拟机详情的设备区。已有 `serial`，但 `target port` 为空或不是非负整数时才标。省略端口时按 0 处理，不算没写。已写明或已省略、没有串口，或定义读不到的不标。串口类型和目标类型都不能代替端口号，和「没有写明串口目标类型」不是同一项。这里只对照，不改串口。
- **没有写明看门狗别名**：虚拟机详情的设备区。已有看门狗且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有看门狗，或定义读不到的不列出。看门狗型号不能代替它，和「没有写明看门狗型号」不是同一项。这里只对照，不显示别名，不改看门狗。
- **没有写明看门狗 ACPI 序号**：虚拟机详情的设备区。已有看门狗且填写了 `acpi index`，但值为空或不是非负整数时，列出型号。没有 `index` 属性、序号已是非负整数、没有看门狗，或定义读不到的不列出。看门狗别名不能代替它，和「没有写明看门狗别名」不是同一项。这里只对照，不显示序号，不改看门狗。
- **没有写明看门狗 ACPI 节点集**：虚拟机详情的设备区。已有看门狗且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时，列出型号。没有 `nodeset` 属性、节点集已是数字、范围、排除项或其逗号组合、没有看门狗，或定义读不到的不列出。看门狗 ACPI 序号不能代替它，和「没有写明看门狗 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改看门狗。
- **没有写明看门狗地址**：虚拟机详情的设备区。已有看门狗，但没有填写 `address type` 时，列出型号。已填写地址、没有看门狗，或定义读不到的不列出。看门狗型号不能代替地址，和「没有写明看门狗型号」不是同一项。这里只对照，不改看门狗。
- **没有写明看门狗地址细节**：虚拟机详情的设备区。已有看门狗且填写了已知 `address type`，但该类型要求的地址细节为空时，列出型号。usb 需要 bus，virtio-serial 和 ccid 需要 controller。pci、drive、spapr-vio、ccw、isa、virtio-mmio、dimm 和 unassigned 没有必填细节，空值不标。没有 `address` 元素、类型未知、没有看门狗，或定义读不到的不列出。看门狗总线不能代替地址细节，和「没有写明看门狗总线」不是同一项。这里只对照，不显示地址细节，不改看门狗。
- **没有写明看门狗总线**：虚拟机详情的设备区。已有看门狗，但 `bus` 不是 isa、pci 或 usb 时才标。已写明总线、没有看门狗，或定义读不到的不标。型号和超时动作都不能代替总线，和「没有写明看门狗型号」「看门狗没有写明超时动作」不是同一项。这里只对照，不改看门狗。
- **没有写明看门狗动作**：虚拟机详情的设备区。已有看门狗且填写了 `action`，但值为空或不是 reset、shutdown、poweroff、pause、dump、none 或 inject-nmi 时才标。没有 `action` 属性、动作已是这七项、没有看门狗，或定义读不到的不标。看门狗型号不能代替动作，和「看门狗没有写明超时动作」「没有写明看门狗型号」不是同一项。这里只对照，不改看门狗。
- **没有写明崩溃通知动作**：虚拟机详情的设备区。已有 `panic`，但 `action` 不是 destroy、restart、pause 或 none 时才标。已写明动作、没有崩溃通知，或定义读不到的不标。崩溃通知型号不能代替动作，和「没有写明崩溃通知型号」不是同一项。这里只对照，不改设备。
- **没有写明崩溃通知别名**：虚拟机详情的设备区。已有 `panic` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有崩溃通知，或定义读不到的不列出。崩溃通知型号不能代替它，和「没有写明崩溃通知型号」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明崩溃通知地址**：虚拟机详情的设备区。已有 `panic`，但没有填写 `address type` 时，列出型号。已填写地址、没有崩溃通知，或定义读不到的不列出。崩溃通知型号和动作都不能代替地址，和「没有写明崩溃通知型号」不是同一项。这里只对照，不改设备。
- **没有写明崩溃通知地址细节**：虚拟机详情的设备区。已有 `panic` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出型号。usb 需要 bus，virtio-serial 和 ccid 需要 controller。pci、drive、spapr-vio、ccw、isa、virtio-mmio、dimm 和 unassigned 没有必填细节，空值不标。没有 `address` 元素、类型未知、没有崩溃通知，或定义读不到的不列出。这里不显示地址细节。崩溃通知地址不能代替它，和「没有写明崩溃通知地址」不是同一项。这里只对照，不改设备。
- **没有写明文本控制台目标类型**：虚拟机详情的设备区。已有 `console`，但 `target type` 不是 serial、virtio、xen、lxc、openvz、sclp 或 sclplm 时才标。已写明目标类型、没有文本控制台，或定义读不到的不标。图形控制台类型不能代替它，和「没有写明图形控制台类型」不是同一项。这里只对照，不改控制台。
- **没有写明文本控制台来源模式**：虚拟机详情的设备区。已有 `console` 且填写了 `source`，但 `mode` 为空或不是 bind、connect 或 server 时才标。没有 `source` 元素、模式已是这三项、没有文本控制台，或定义读不到的不标。文本控制台目标类型不能代替来源模式，和「没有写明文本控制台目标类型」不是同一项。这里只对照，不改控制台。
- **没有写明文本控制台目标端口**：虚拟机详情的设备区。已有 `console`，但 `target port` 为空或不是非负整数时才标。省略端口时按 0 处理，不算没写。已写明或已省略、没有文本控制台，或定义读不到的不标。文本控制台目标类型不能代替端口号，和「没有写明文本控制台目标类型」不是同一项。这里只对照，不改控制台。
- **没有写明随机数速率字节**：虚拟机详情的设备区。已有 `rng` 且填写了 `rate`，但 `bytes` 为空或不是正整数时才标。没有 `rate` 元素、字节已是正整数、没有随机数设备，或定义读不到的不标。随机数速率不能代替字节数，和「没有写明随机数速率」不是同一项。这里只对照，不改设备。
- **没有写明随机数速率周期**：虚拟机详情的设备区。已有 `rng` 且填写了 `rate`，但 `period` 为空或不是正整数时才标。没有 `rate` 元素、周期已是正整数、没有随机数设备，或定义读不到的不标。随机数速率和速率字节都不能代替周期，和「没有写明随机数速率」「没有写明随机数速率字节」不是同一项。这里只对照，不改设备。
- **没有写明随机数设备型号**：虚拟机详情的设备区。已有 `rng`，但 `model` 不是 virtio、virtio-transitional 或 virtio-non-transitional 时才标。已写明型号、没有随机数设备，或定义读不到的不标。后端和速率不能代替型号，和「随机数设备没有写明后端」不是同一项。这里只对照，不改设备。
- **没有写明随机数设备驱动 IOMMU**：虚拟机详情的设备区。已有 `rng` 且填写了 `driver iommu`，但值为空或不是 on 或 off 时，列出型号。没有 `iommu` 属性、已写成 on 或 off、没有随机数设备，或定义读不到的不列出。随机数设备型号不能代替它，和「没有写明随机数设备型号」不是同一项。这里只对照，不改设备。
- **没有写明随机数设备驱动地址转换**：虚拟机详情的设备区。已有 `rng` 且填写了 `driver ats`，但值为空或不是 on 或 off 时，列出型号。没有 `ats` 属性、已写成 on 或 off、没有随机数设备，或定义读不到的不列出。随机数设备驱动 IOMMU 不能代替它，和「没有写明随机数设备驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明随机数设备驱动打包**：虚拟机详情的设备区。已有 `rng` 且填写了 `driver packed`，但值为空或不是 on 或 off 时，列出型号。没有 `packed` 属性、已写成 on 或 off、没有随机数设备，或定义读不到的不列出。随机数设备驱动 IOMMU 不能代替它，和「没有写明随机数设备驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明随机数设备按队列分页**：虚拟机详情的设备区。已有 `rng` 且填写了 `driver page_per_vq`，但值为空或不是 on 或 off 时，列出型号。没有 `page_per_vq` 属性、已写成 on 或 off、没有随机数设备，或定义读不到的不列出。随机数设备驱动 IOMMU 不能代替它，和「没有写明随机数设备驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明随机数设备别名**：虚拟机详情的设备区。已有 `rng` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有随机数设备，或定义读不到的不列出。随机数设备型号不能代替它，和「没有写明随机数设备型号」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明随机数设备 ACPI 序号**：虚拟机详情的设备区。已有 `rng` 且填写了 `acpi index`，但值为空或不是非负整数时，列出型号。没有 `index` 属性、序号已是非负整数、没有随机数设备，或定义读不到的不列出。随机数设备型号不能代替它，和「没有写明随机数设备型号」不是同一项。这里只对照，不显示序号，不改设备。
- **没有写明随机数设备 ACPI 节点集**：虚拟机详情的设备区。已有 `rng` 且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时，列出型号。没有 `nodeset` 属性、节点集已是数字、范围、排除项或其逗号组合、没有随机数设备，或定义读不到的不列出。随机数设备 ACPI 序号不能代替它，和「没有写明随机数设备 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改设备。
- **没有写明随机数设备地址**：虚拟机详情的设备区。已有 `rng`，但没有填写 `address type` 时，列出型号。已填写地址、没有随机数设备，或定义读不到的不列出。随机数设备型号、后端和速率都不能代替地址，和「没有写明随机数设备型号」不是同一项。这里只对照，不改设备。
- **没有写明加密设备型号**：虚拟机详情的设备区。已有 `crypto`，但 `model` 不是 virtio 时才标。已写明型号、没有加密设备，或定义读不到的不标。随机数设备型号不能代替它，和「没有写明随机数设备型号」不是同一项。这里只对照，不改设备。
- **没有写明加密设备地址**：虚拟机详情的设备区。已有 `crypto`，但没有填写 `address type` 时，列出型号。已填写地址、没有加密设备，或定义读不到的不列出。加密设备型号不能代替地址，和「没有写明加密设备型号」不是同一项。这里只对照，不改设备。
- **没有写明加密设备驱动 IOMMU**：虚拟机详情的设备区。已有 `crypto` 且填写了 `driver iommu`，但值为空或不是 on 或 off 时，列出型号。没有 `iommu` 属性、已写成 on 或 off、没有加密设备，或定义读不到的不列出。加密设备型号不能代替它，和「没有写明加密设备型号」不是同一项。这里只对照，不改设备。
- **没有写明加密设备驱动地址转换**：虚拟机详情的设备区。已有 `crypto` 且填写了 `driver ats`，但值为空或不是 on 或 off 时，列出型号。没有 `ats` 属性、已写成 on 或 off、没有加密设备，或定义读不到的不列出。加密设备驱动 IOMMU 不能代替它，和「没有写明加密设备驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明加密设备驱动打包**：虚拟机详情的设备区。已有 `crypto` 且填写了 `driver packed`，但值为空或不是 on 或 off 时，列出型号。没有 `packed` 属性、已写成 on 或 off、没有加密设备，或定义读不到的不列出。加密设备驱动 IOMMU 不能代替它，和「没有写明加密设备驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明加密设备按队列分页**：虚拟机详情的设备区。已有 `crypto` 且填写了 `driver page_per_vq`，但值为空或不是 on 或 off 时，列出型号。没有 `page_per_vq` 属性、已写成 on 或 off、没有加密设备，或定义读不到的不列出。加密设备驱动 IOMMU 不能代替它，和「没有写明加密设备驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明加密设备别名**：虚拟机详情的设备区。已有 `crypto` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有加密设备，或定义读不到的不列出。加密设备型号不能代替它，和「没有写明加密设备型号」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明加密设备后端型号**：虚拟机详情的设备区。已有 `crypto` 且填写了 `backend model`，但值为空或不是 builtin 或 lkcf 时，列出型号。没有 `model` 属性、已写成 builtin 或 lkcf、没有加密设备，或定义读不到的不列出。加密设备型号不能代替它，和「没有写明加密设备型号」不是同一项。这里只对照，不改设备。
- **没有写明加密设备后端队列**：虚拟机详情的设备区。已有 `crypto` 且 `backend model` 为 builtin 或 lkcf 并填写了 `queues`，但值为空或不是正整数时，列出型号。没有 `queues` 属性、已写成正整数、后端型号不是这两项、没有加密设备，或定义读不到的不列出。加密设备后端型号不能代替它，和「没有写明加密设备后端型号」不是同一项。这里只对照，不改设备。
- **没有写明加密设备地址细节**：虚拟机详情的设备区。已有 `crypto` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出型号。`usb` 需要 `bus`，`virtio-serial` 和 `ccid` 需要 `controller`。`pci`、`drive`、`spapr-vio`、`ccw`、`isa`、`virtio-mmio`、`dimm` 和 `unassigned` 没有必填细节，空值不列出。没有 `address` 元素、地址类型未知、细节已填写、没有加密设备，或定义读不到的不列出。这里不显示地址细节。地址类型不能代替地址细节，和「没有写明加密设备地址」不是同一项。这里只对照，不改设备。
- **没有写明可信平台模块后端**：虚拟机详情的设备区。已有 `tpm`，但 `backend type` 不是 passthrough、emulator 或 external 时才标。已写明后端、没有可信平台模块，或定义读不到的不标。模块型号不能代替后端，和「没有写明可信平台模块型号」不是同一项。这里只对照，不改设备。
- **没有写明可信平台模块持久状态**：虚拟机详情的设备区。已有 `tpm` 且 `backend type` 为 emulator 并填写了 `persistent_state`，但值为空或不是 yes 或 no 时才标。没有 `persistent_state` 属性、已写成 yes 或 no、不是模拟器后端、没有可信平台模块，或定义读不到的不标。模块版本不能代替持久状态，和「没有写明可信平台模块版本」不是同一项。这里只对照，不改设备。
- **没有写明可信平台模块禁用算法**：虚拟机详情的设备区。已有 `tpm` 且 `backend type` 为 emulator 并填写了 profile 的 `removeDisabled`，但值为空或不是 check 或 fips-host 时才标。没有 `removeDisabled` 属性、已写成 check 或 fips-host、不是模拟器后端、没有可信平台模块，或定义读不到的不标。模块版本不能代替禁用算法处理，和「没有写明可信平台模块版本」不是同一项。这里只对照，不改设备。\n- **没有写明可信平台模块版本**：虚拟机详情的设备区。已有 `tpm`，但 `backend version` 不是 1.2 或 2.0 时才标。已写明版本、没有可信平台模块，或定义读不到的不标。模块型号和后端都不能代替版本，和「没有写明可信平台模块型号」「没有写明可信平台模块后端」不是同一项。这里只对照，不改设备。
- **没有写明可信平台模块别名**：虚拟机详情的设备区。已有 `tpm` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有可信平台模块，或定义读不到的不列出。可信平台模块型号不能代替它，和「没有写明可信平台模块型号」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明可信平台模块地址**：虚拟机详情的设备区。已有 `tpm`，但没有填写 `address type` 时，列出型号。已填写地址、没有可信平台模块，或定义读不到的不列出。模块型号、后端和版本都不能代替地址，和「没有写明可信平台模块型号」不是同一项。这里只对照，不改模块。
- **没有写明可信平台模块地址细节**：虚拟机详情的设备区。已有 `tpm` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出型号。usb 需要 bus，virtio-serial 和 ccid 需要 controller。pci、drive、spapr-vio、ccw、isa、virtio-mmio、dimm 和 unassigned 没有必填细节，空值不标。没有 `address` 元素、类型未知、没有可信平台模块，或定义读不到的不列出。可信平台模块地址不能代替地址细节，和「没有写明可信平台模块地址」不是同一项。这里只对照，不显示地址细节，不改设备。
- **没有写明磁盘总线**：虚拟机详情的设备区。已有数据盘，但 `target bus` 不是 virtio、scsi、sata、nvme 等允许总线时，列出目标和来源。光驱不参与。已填写总线、没有数据盘，或定义读不到的不列出。序列号和产品名不能代替总线，和「磁盘总线不是 virtio」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘只读**：虚拟机详情的设备区。已有数据盘，但没有 `readonly` 元素时，列出目标和来源。光驱不列出。已写明只读、没有数据盘，或定义读不到的不列出。设备种类不能代替只读，和「没有写明磁盘设备种类」「数据盘仍是只读」不是同一项。这里只对照，不改磁盘。\n- **没有写明磁盘设备种类**：虚拟机详情的设备区。已有磁盘，但 `device` 不是 disk、cdrom、floppy 或 lun 时，列出目标和来源。光驱也参与，因为没写种类和已写明光驱不是同一项。已写明种类、没有磁盘，或定义读不到的不列出。磁盘总线和格式都不能代替种类，和「没有写明磁盘总线」不是同一项。这里只对照，不改磁盘。
- **磁盘没有写明可移动**：虚拟机详情的设备区。已有数据盘，但 `target removable` 不是 on 或 off 时，列出目标和来源。光驱不参与。已写明 on 或 off、没有数据盘，或定义读不到的不列出。磁盘设备种类和目标都不能代替它，和「没有写明磁盘设备种类」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘强制访问**：虚拟机详情的设备区。已有数据盘且填写了 `target dpofua`，但值为空或不是 on 或 off 时，列出目标和来源。没有 `dpofua` 属性、已写成 on 或 off、没有数据盘，或定义读不到的不列出。光驱不参与。可移动设置不能代替强制访问，和「磁盘没有写明可移动」不是同一项。这里只对照，不显示开关，不改磁盘。
- **没有写明磁盘后端域**：虚拟机详情的设备区。已有数据盘且填写了 `backenddomain`，但 name 为空时，列出目标和来源。没有该元素、名称已填写、没有数据盘，或定义读不到的不列出。光驱不参与。强制访问不能代替后端域，和「没有写明磁盘强制访问」不是同一项。这里只对照，不显示名称，不改磁盘。
- **没有写明磁盘几何转换**：虚拟机详情的设备区。已有数据盘且填写了 `geometry trans`，但值为空或不是 auto、none 或 lba 时，列出目标和来源。没有 `trans` 属性、已写成这三项之一、没有数据盘，或定义读不到的不列出。光驱不参与。柱面、磁头和扇区不能代替转换方式，和「没有写明磁盘几何」不是同一项。这里只对照，不显示转换方式，不改磁盘。
- **磁盘没有写明托盘状态**：虚拟机详情的设备区。已有磁盘，但 `target tray` 不是 open 或 closed 时，列出目标和来源。光驱也参与。已写明 open 或 closed、没有磁盘，或定义读不到的不列出。可移动设置不能代替托盘状态，和「磁盘没有写明可移动」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘目标**：虚拟机详情的设备区。已有磁盘，但没有填写 `target dev` 时，列出来源和设备种类。光驱也参与。已填写目标、没有磁盘，或定义读不到的不列出。磁盘总线和设备种类都不能代替目标，和「没有写明磁盘总线」「没有写明磁盘设备种类」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘地址**：虚拟机详情的设备区。已有数据盘，但没有填写 `address type` 时，列出目标和来源。光驱不参与。已填写地址、没有数据盘，或定义读不到的不列出。磁盘目标和总线都不能代替地址，和「没有写明磁盘目标」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘几何**：虚拟机详情的设备区。已有数据盘，但 `geometry` 的 `cyls`、`heads`、`secs` 任一没有写成正整数时，列出目标和来源。光驱不参与。已写明几何、没有数据盘，或定义读不到的不列出。磁盘目标、总线和设备种类都不能代替几何，和「没有写明磁盘目标」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘快照策略**：虚拟机详情的设备区。已有数据盘，但 `snapshot` 不是 internal、external 或 no 时，列出目标和来源。光驱不参与。已写明策略、没有数据盘，或定义读不到的不列出。磁盘来源和格式都不能代替快照策略，和「没有进入备份链」不是同一项。这里只对照，不改磁盘。
- **磁盘仍是瞬时盘**：虚拟机详情的设备区。已有数据盘，且 `transient` 写成 yes 时，列出目标和来源。没写、不是 yes、光驱不列出。已是持久盘、没有数据盘，或定义读不到的不列出。快照策略不能代替它，和「没有写明磁盘快照策略」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘丢弃**：虚拟机详情的设备区。已有数据盘且填写了 `discard`，但值为空或不是 unmap、ignore 时，列出目标和来源。省略 `discard` 时按默认策略处理，不算没写。光驱不列出。已填写或已省略、没有数据盘，或定义读不到的不列出。驱动名称不能代替丢弃，和「没有写明磁盘驱动名称」「没有开启空间回收」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘缓存**：虚拟机详情的设备区。已有数据盘且填写了 `cache`，但值为空或不是 none、writethrough、writeback、directsync、unsafe 时，列出目标和来源。省略 `cache` 时按默认缓存处理，不算没写。光驱不列出。已填写或已省略、没有数据盘，或定义读不到的不列出。驱动名称不能代替缓存，和「没有写明磁盘驱动名称」「缓存仍是默认」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘驱动名称**：虚拟机详情的设备区。已有数据盘，但没有填写 `driver name` 时，列出目标和来源。光驱不参与。已填写驱动名称、没有数据盘，或定义读不到的不列出。异步模式不能代替驱动名称，和「磁盘没有写明异步模式」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘 IO 线程**：虚拟机详情的设备区。已有 `disk` 且填写了 `driver iothread`，但值为空或不是正整数时，列出目标和来源。没有 `iothread` 属性、值已是正整数、没有磁盘，或定义读不到的不列出。磁盘驱动名称不能代替 IO 线程，和「没有写明磁盘驱动名称」不是同一项。这里只对照，不改磁盘。
- **磁盘没有写明原始 IO**：虚拟机详情的设备区。已有数据盘，且 `source` 是块设备，但 `rawio` 不是 yes 或 no 时，列出目标和来源。文件来源和光驱不列出。已写明 yes 或 no、没有块设备数据盘，或定义读不到的不列出。驱动名称不能代替原始 IO，和「没有写明磁盘驱动名称」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘格式**：虚拟机详情的设备区。已有数据盘，但 `driver type` 不是 raw、qcow2、qcow、vmdk 等允许格式时，列出目标和来源。光驱不参与。已写明格式、没有数据盘，或定义读不到的不列出。驱动名称不能代替格式，和「没有写明磁盘驱动名称」不是同一项。这里只对照，不改磁盘。
- **磁盘没有写明加密格式**：虚拟机详情的设备区。已有数据盘，且填写了 `encryption`，但 `format` 不是 luks 或 qcow 时，列出目标和来源。没有 `encryption` 元素的不列出。光驱不参与。已写明加密格式、没有加密磁盘，或定义读不到的不列出。磁盘格式不能代替加密格式，和「没有写明磁盘格式」不是同一项。这里只对照，不改磁盘。
- **磁盘没有写明镜像密钥**：虚拟机详情的设备区。已有数据盘，且填写了 `encryption`，但没有填写 `secret` 的 type 或 uuid 时，列出目标和来源。没有 `encryption` 元素的不列出。光驱不参与。已写明密钥、没有加密磁盘，或定义读不到的不列出。加密格式不能代替密钥，和「磁盘没有写明加密格式」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘镜像链**：虚拟机详情的设备区。已有数据盘，且填写了 `backingStore` 时，列出目标、来源和下层。空的 backingStore 不算填写。光驱不参与。没有下层、没有数据盘，或定义读不到的不列出。磁盘来源和格式都不能代替镜像链，和「没有写明磁盘格式」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘存储切片**：虚拟机详情的设备区。已有数据盘且填写了 `type` 为 storage 的 `slice`，但 `offset` 为空或不是非负整数，或 `size` 为空或不是正整数时，列出目标和来源。没有 `slice` 元素、偏移和大小已写明、没有数据盘，或定义读不到的不列出。光驱不参与。磁盘来源和来源索引不能代替存储切片，和「没有写明磁盘来源索引」不是同一项。这里只对照，不显示偏移和大小，不改磁盘。
- **没有写明磁盘文件描述符组**：虚拟机详情的设备区。已有文件来源的数据盘且填写了 `source fdgroup`，但值为空时，列出目标和来源。没有 `fdgroup` 属性、组名已写明、没有文件来源的数据盘，或定义读不到的不列出。光驱和非文件来源不参与。磁盘存储切片不能代替文件描述符组，和「没有写明磁盘存储切片」不是同一项。这里只对照，不显示组名，不改磁盘。
- **没有写明磁盘元数据缓存**：虚拟机详情的设备区。已有数据盘且填写了 `driver metadata_cache max_size`，但值为空或不是带可选单位的非负整数时，列出目标和来源。没有 `max_size` 元素、上限已写明、没有数据盘，或定义读不到的不列出。光驱不参与。磁盘格式不能代替元数据缓存，和「没有写明磁盘格式」不是同一项。这里只对照，不显示上限，不改磁盘。
- **没有写明磁盘统计间隔**：虚拟机详情的设备区。已有数据盘且填写了 `driver statistics statistic interval`，但值为空或不是非负整数时，列出目标和来源。没有 `interval` 属性、间隔已是非负整数、没有数据盘，或定义读不到的不列出。光驱不参与。磁盘元数据缓存不能代替统计间隔，和「没有写明磁盘元数据缓存」不是同一项。这里只对照，不显示间隔，不改磁盘。
- **没有写明磁盘网络预读**：虚拟机详情的设备区。已有网络数据盘且填写了 `source readahead`，但 `size` 为空或不是正整数时，列出目标和来源。没有 `readahead` 元素、预读已是正整数、没有网络数据盘，或定义读不到的不列出。光驱和非网络来源不参与。磁盘统计间隔不能代替网络预读，和「没有写明磁盘统计间隔」不是同一项。这里只对照，不显示预读大小，不改磁盘。
- **没有写明磁盘网络超时**：虚拟机详情的设备区。已有网络数据盘且填写了 `source timeout`，但 `seconds` 为空或不是正整数时，列出目标和来源。没有 `timeout` 元素、超时已是正整数、没有网络数据盘，或定义读不到的不列出。光驱和非网络来源不参与。磁盘网络预读不能代替网络超时，和「没有写明磁盘网络预读」不是同一项。这里只对照，不显示秒数，不改磁盘。
- **没有写明磁盘网络查询**：虚拟机详情的设备区。已有协议为 http 或 https 的网络数据盘且填写了 `source query`，但值为空时，列出目标和来源。没有 `query` 属性、查询已是非空、没有这类网络数据盘，或定义读不到的不列出。其它协议、光驱和非网络来源不参与。网络磁盘协议不能代替网络查询，和「没有写明网络磁盘协议」不是同一项。这里只对照，不显示查询串，不改磁盘。
- **没有写明磁盘 TLS 主机名**：虚拟机详情的设备区。已有协议为 nbd 的网络数据盘且填写了 `source tlsHostname`，但值为空时，列出目标和来源。没有 `tlsHostname` 属性、主机名已是非空、没有这类网络数据盘，或定义读不到的不列出。其它协议、光驱和非网络来源不参与。磁盘网络查询不能代替 TLS 主机名，和「没有写明磁盘主机」不是同一项。这里只对照，不显示主机名，不改磁盘。
- **没有写明磁盘主机传输**：虚拟机详情的设备区。已有网络数据盘且填写了 `host transport`，但值为空或不是 tcp、rdma 或 unix 时，列出目标和来源。没有 `transport` 属性、传输已是这三项之一、没有网络数据盘，或定义读不到的不列出。光驱和非网络来源不参与。磁盘主机端口不能代替主机传输，和「没有写明磁盘主机端口」不是同一项。这里只对照，不显示传输方式，不改磁盘。
- **没有写明磁盘 SSL 校验**：虚拟机详情的设备区。已有协议为 https 或 ftps 的网络数据盘且填写了 `source ssl`，但 verify 为空或不是 yes 或 no 时，列出目标和来源。没有 `ssl` 元素、校验已是 yes 或 no、没有这类网络数据盘，或定义读不到的不列出。其它协议、光驱和非网络来源不参与。磁盘主机传输不能代替 SSL 校验，和「没有写明磁盘主机传输」不是同一项。这里只对照，不显示校验，不改磁盘。
- **没有写明磁盘网络 cookie**：虚拟机详情的设备区。已有协议为 http 或 https 的网络数据盘且填写了 `source cookie`，但 name 为空或不是 cookie 名称时，列出目标和来源。没有 `cookie` 元素、名称已是 cookie 名称、没有这类网络数据盘，或定义读不到的不列出。其它协议、光驱和非网络来源不参与。磁盘网络查询不能代替网络 cookie，和「没有写明磁盘网络查询」不是同一项。这里只对照，不显示名称和内容，不改磁盘。
- **没有写明磁盘已知主机**：虚拟机详情的设备区。已有协议为 ssh 的网络数据盘且填写了 `source knownHosts`，但 path 为空或不是绝对路径时，列出目标和来源。没有 `knownHosts` 元素、路径已是绝对路径、没有这类网络数据盘，或定义读不到的不列出。其它协议、光驱和非网络来源不参与。磁盘主机不能代替已知主机，和「没有写明磁盘主机」不是同一项。这里只对照，不显示路径，不改磁盘。
- **没有写明磁盘 SSH 身份**：虚拟机详情的设备区。已有协议为 ssh 的网络数据盘且填写了 `source identity`，但 username 为空或不是名称，或 keyfile 与 agentsock 都缺失、都填写、或路径不是绝对路径时，列出目标和来源。没有 `identity` 元素、身份已是名称并只指定一个绝对路径、没有这类网络数据盘，或定义读不到的不列出。其它协议、光驱和非网络来源不参与。磁盘认证不能代替 SSH 身份，和「没有写明磁盘认证」不是同一项。这里只对照，不显示用户名和路径，不改磁盘。
- **没有写明磁盘重连**：虚拟机详情的设备区。已有协议为 nbd 的网络数据盘且填写了 `source reconnect`，但 enabled 为空或不是 yes 或 no，或 delay 为空或不是非负整数，或两者都填写时，列出目标和来源。没有 `reconnect` 元素、重连已只填写 yes 或 no 或只填写非负整数 delay、没有这类网络数据盘，或定义读不到的不列出。其它协议、光驱和非网络来源不参与。磁盘 TLS 主机名不能代替重连，和「没有写明磁盘 TLS 主机名」不是同一项。这里只对照，不显示开关和秒数，不改磁盘。
- **没有写明磁盘逻辑块大小**：虚拟机详情的设备区。已有数据盘且填写了 `blockio logical_block_size`，但值为空或不是正整数时，列出目标和来源。没有该属性、没有 `blockio` 元素、逻辑块大小已是正整数、没有数据盘，或定义读不到的不列出。光驱不参与。没填写逻辑块大小不能代替已填写但无效的值，和「磁盘没有写明逻辑块大小」不是同一项。这里只对照，不显示块大小，不改磁盘。
- **没有写明磁盘物理块大小**：虚拟机详情的设备区。已有数据盘且填写了 `blockio physical_block_size`，但值为空或不是正整数时，列出目标和来源。没有该属性、没有 `blockio` 元素、物理块大小已是正整数、没有数据盘，或定义读不到的不列出。光驱不参与。没填写物理块大小不能代替已填写但无效的值，逻辑块大小也不能代替它，和「磁盘没有写明物理块大小」「没有写明磁盘逻辑块大小」不是同一项。这里只对照，不显示块大小，不改磁盘。
- **没有写明磁盘丢弃粒度**：虚拟机详情的设备区。已有数据盘且填写了 `blockio discard_granularity`，但值为空或不是正整数时，列出目标和来源。没有该属性、没有 `blockio` 元素、丢弃粒度已是正整数、没有数据盘，或定义读不到的不列出。光驱不参与。没填写丢弃粒度不能代替已填写但无效的值，物理块大小和丢弃策略也不能代替它，和「磁盘没有写明丢弃粒度」「没有写明磁盘丢弃」不是同一项。这里只对照，不显示粒度，不改磁盘。
- **没有写明磁盘瞬时共享后端**：虚拟机详情的设备区。已有数据盘且填写了 `transient shareBacking`，但值为空或不是 yes 或 no 时，列出目标和来源。没有该属性、没有 `transient` 元素、瞬时共享后端已是 yes 或 no、没有数据盘，或定义读不到的不列出。光驱不参与。没填写瞬时共享后端不能代替已填写但无效的值，瞬时盘也不能代替它，和「磁盘仍是瞬时盘」不是同一项。这里只对照，不显示开关，不改磁盘。
- **没有写明磁盘限流过滤组**：虚拟机详情的设备区。已有数据盘且填写了 `throttlefilter`，但 `group` 为空或不是名称时，列出目标和来源。没有该元素、过滤组已是名称、没有数据盘，或定义读不到的不列出。光驱不参与。没填写限流过滤组不能代替已填写但无效的组，磁盘限额组也不能代替它，和「没有写明磁盘限额组」不是同一项。这里只对照，不显示组名，不改磁盘。
- **没有写明时钟调整**：虚拟机详情的客户机优化旁。已有 `clock` 且填写了 `adjustment`，但值为空、不是带可选正负号的整数，或在 `utc` 与 `localtime` 以外写成 `reset` 时才标。没有 `adjustment` 属性、调整已是整数、`utc` 或 `localtime` 的 `reset` 可用、没有时钟，或定义读不到的不标。这里不显示调整值。时钟偏移不能代替调整，和「时钟没有使用 UTC」不是同一项。这里只对照，不改时钟。
- **没有写明时钟时区**：虚拟机详情的客户机优化旁。已有 `offset` 为 `timezone` 的 `clock` 且填写了 `timezone`，但值为空或不是字母、数字、下划线、点、加号、连字符或斜线时才标。没有 `timezone` 属性、时区已由这些字符组成、偏移不是 `timezone`、没有时钟，或定义读不到的不标。这里不显示时区。时钟调整不能代替时区，和「没有写明时钟调整」不是同一项。这里只对照，不改时钟。
- **没有写明时钟基准**：虚拟机详情的客户机优化旁。已有 `offset` 为 `variable` 的 `clock` 且填写了 `basis`，但值为空或不是 `utc` 或 `localtime` 时才标。没有 `basis` 属性、基准已是这两项、偏移不是 `variable`、没有时钟，或定义读不到的不标。这里不显示基准。时钟时区不能代替基准，和「没有写明时钟时区」不是同一项。这里只对照，不改时钟。
- **没有写明时钟起点**：虚拟机详情的客户机优化旁。已有 `offset` 为 `absolute` 的 `clock` 且填写了 `start`，但值为空或不是非负整数时才标。没有 `start` 属性、起点已是非负整数、偏移不是 `absolute`、没有时钟，或定义读不到的不标。这里不显示起点。时钟基准不能代替起点，和「没有写明时钟基准」不是同一项。这里只对照，不改时钟。
- **没有写明挂起到内存**：虚拟机详情的客户机优化旁。已有 `pm` 且填写了 `suspend-to-mem enabled`，但值为空或不是 yes 或 no 时才标。没有该元素、没有 `enabled` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。时钟起点不能代替挂起到内存，和「没有写明时钟起点」不是同一项。这里只对照，不改电源。
- **没有写明挂起到磁盘**：虚拟机详情的客户机优化旁。已有 `pm` 且填写了 `suspend-to-disk enabled`，但值为空或不是 yes 或 no 时才标。没有该元素、没有 `enabled` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。挂起到内存不能代替挂起到磁盘，和「没有写明挂起到内存」不是同一项。这里只对照，不改电源。
- **没有写明密钥封装算法**：虚拟机详情的客户机优化旁。已有 `keywrap` 且填写了 `cipher name`，但值为空或不是 aes 或 dea 时才标。没有 `cipher` 元素、没有 `name` 属性、值已是 aes 或 dea，或定义读不到的不标。这里不显示算法。挂起到磁盘不能代替密钥封装算法，和「没有写明挂起到磁盘」不是同一项。这里只对照，不改密钥封装。
- **没有写明密钥封装状态**：虚拟机详情的客户机优化旁。已有 `keywrap` 且填写了 `cipher state`，但值为空或不是 on 或 off 时才标。没有 `cipher` 元素、没有 `state` 属性、值已是 on 或 off，或定义读不到的不标。这里不显示状态。密钥封装算法不能代替密钥封装状态，和「没有写明密钥封装算法」不是同一项。这里只对照，不改密钥封装。
- **没有写明性能事件**：虚拟机详情的客户机优化旁。已有 `perf` 且填写了 `event name`，但值为空或不是允许的性能事件时才标。没有 `event` 元素、没有 `name` 属性、值已是允许的性能事件，或定义读不到的不标。这里不显示事件名。密钥封装状态不能代替性能事件，和「没有写明密钥封装状态」不是同一项。这里只对照，不改性能统计。
- **没有写明启动安全类型**：虚拟机详情的客户机优化旁。已有 `launchSecurity` 且填写了 `type`，但值为空或不是 sev、sev-snp、s390-pv 或 tdx 时才标。没有 `type` 属性、值已是这四者，或定义读不到的不标。这里不显示类型。性能事件不能代替启动安全类型，和「没有写明性能事件」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全策略**：虚拟机详情的客户机优化旁。已有 `type` 为 sev 或 sev-snp 的 `launchSecurity` 且填写了 `policy`，但值为空或不是十六进制数时才标。没有 `policy` 元素、类型不是 sev 或 sev-snp、值已是十六进制数，或定义读不到的不标。这里不显示策略。启动安全类型不能代替启动安全策略，和「没有写明启动安全类型」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全加密位**：虚拟机详情的客户机优化旁。已有 `type` 为 sev 或 sev-snp 的 `launchSecurity` 且填写了 `cbitpos`，但值为空或不是非负整数时才标。没有 `cbitpos` 元素、类型不是 sev 或 sev-snp、值已是非负整数，或定义读不到的不标。这里不显示位数。启动安全策略不能代替启动安全加密位，和「没有写明启动安全策略」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全物理位**：虚拟机详情的客户机优化旁。已有 `type` 为 sev 或 sev-snp 的 `launchSecurity` 且填写了 `reducedPhysBits`，但值为空或不是非负整数时才标。没有 `reducedPhysBits` 元素、类型不是 sev 或 sev-snp、值已是非负整数，或定义读不到的不标。这里不显示位数。启动安全加密位不能代替启动安全物理位，和「没有写明启动安全加密位」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全内核哈希**：虚拟机详情的客户机优化旁。已有 `type` 为 sev 或 sev-snp 的 `launchSecurity` 且填写了 `kernelHashes`，但值为空或不是 yes 或 no 时才标。没有该属性、类型不是 sev 或 sev-snp、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。启动安全物理位不能代替启动安全内核哈希，和「没有写明启动安全物理位」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全作者密钥**：虚拟机详情的客户机优化旁。已有 `type` 为 sev-snp 的 `launchSecurity` 且填写了 `authorKey`，但值为空或不是 yes 或 no 时才标。没有该属性、类型不是 sev-snp、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。启动安全内核哈希不能代替启动安全作者密钥，和「没有写明启动安全内核哈希」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全句柄**：虚拟机详情的客户机优化旁。已有 `type` 为 sev 的 `launchSecurity` 且填写了 `handle`，但值为空或不是非负整数时才标。没有该元素、类型不是 sev、值已是非负整数，或定义读不到的不标。这里不显示句柄。启动安全作者密钥不能代替启动安全句柄，和「没有写明启动安全作者密钥」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全协商证书**：虚拟机详情的客户机优化旁。已有 `type` 为 sev 的 `launchSecurity` 且填写了 `dhCert`，但值为空时才标。没有该元素、类型不是 sev、值已是非空字符串，或定义读不到的不标。这里不显示证书。启动安全句柄不能代替启动安全协商证书，和「没有写明启动安全句柄」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全会话**：虚拟机详情的客户机优化旁。已有 `type` 为 sev 的 `launchSecurity` 且填写了 `session`，但值为空时才标。没有该元素、类型不是 sev、值已是非空字符串，或定义读不到的不标。这里不显示会话。启动安全协商证书不能代替启动安全会话，和「没有写明启动安全协商证书」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全客户机变通**：虚拟机详情的客户机优化旁。已有 `type` 为 sev-snp 的 `launchSecurity` 且填写了 `guestVisibleWorkarounds`，但值为空时才标。没有该元素、类型不是 sev-snp、值已是非空字符串，或定义读不到的不标。这里不显示变通。启动安全会话不能代替启动安全客户机变通，和「没有写明启动安全会话」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全身份块**：虚拟机详情的客户机优化旁。已有 `type` 为 sev-snp 的 `launchSecurity` 且填写了 `idBlock`，但值为空时才标。没有该元素、类型不是 sev-snp、值已是非空字符串，或定义读不到的不标。这里不显示身份块。启动安全客户机变通不能代替启动安全身份块，和「没有写明启动安全客户机变通」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全身份认证**：虚拟机详情的客户机优化旁。已有 `type` 为 sev-snp 的 `launchSecurity` 且填写了 `idAuth`，但值为空时才标。没有该元素、类型不是 sev-snp、值已是非空字符串，或定义读不到的不标。这里不显示身份认证。启动安全身份块不能代替启动安全身份认证，和「没有写明启动安全身份块」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全主机数据**：虚拟机详情的客户机优化旁。已有 `type` 为 sev-snp 的 `launchSecurity` 且填写了 `hostData`，但值为空时才标。没有该元素、类型不是 sev-snp、值已是非空字符串，或定义读不到的不标。这里不显示主机数据。启动安全身份认证不能代替启动安全主机数据，和「没有写明启动安全身份认证」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全版本化芯片密钥**：虚拟机详情的客户机优化旁。已有 `type` 为 sev-snp 的 `launchSecurity` 且填写了 `vcek`，但值为空或不是 yes 或 no 时才标。没有该属性、类型不是 sev-snp、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。启动安全主机数据不能代替启动安全版本化芯片密钥，和「没有写明启动安全主机数据」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全信任域策略**：虚拟机详情的客户机优化旁。已有 `type` 为 tdx 的 `launchSecurity` 且填写了 `policy`，但值为空或不是十六进制数时才标。没有 `policy` 元素、类型不是 tdx、值已是十六进制数，或定义读不到的不标。这里不显示策略。启动安全版本化芯片密钥不能代替启动安全信任域策略，和「没有写明启动安全版本化芯片密钥」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全配置标识**：虚拟机详情的客户机优化旁。已有 `type` 为 tdx 的 `launchSecurity` 且填写了 `mrConfigId`，但值为空时才标。没有 `mrConfigId` 元素、类型不是 tdx、值已是非空字符串，或定义读不到的不标。这里不显示配置标识。启动安全信任域策略不能代替启动安全配置标识，和「没有写明启动安全信任域策略」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全所有者**：虚拟机详情的客户机优化旁。已有 `type` 为 tdx 的 `launchSecurity` 且填写了 `mrOwner`，但值为空时才标。没有 `mrOwner` 元素、类型不是 tdx、值已是非空字符串，或定义读不到的不标。这里不显示所有者。启动安全配置标识不能代替启动安全所有者，和「没有写明启动安全配置标识」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全所有者配置**：虚拟机详情的客户机优化旁。已有 `type` 为 tdx 的 `launchSecurity` 且填写了 `mrOwnerConfig`，但值为空时才标。没有 `mrOwnerConfig` 元素、类型不是 tdx、值已是非空字符串，或定义读不到的不标。这里不显示所有者配置。启动安全所有者不能代替启动安全所有者配置，和「没有写明启动安全所有者」不是同一项。这里只对照，不改启动安全。
- **没有写明启动安全引用生成路径**：虚拟机详情的客户机优化旁。已有 `type` 为 tdx 的 `launchSecurity` 且填写了 `quoteGenerationService`，但 `path` 为空或不是以斜线或盘符加反斜线开头的绝对路径时才标。没有该元素、没有 `path` 属性、类型不是 tdx、路径已是绝对路径，或定义读不到的不标。这里不显示路径。启动安全所有者配置不能代替启动安全引用生成路径，和「没有写明启动安全所有者配置」不是同一项。这里只对照，不改启动安全。
- **没有写明固件功能开关**：虚拟机详情的客户机优化旁。已有 `os` 的 `firmware` `feature` 且填写了 `enabled`，但值为空或不是 yes 或 no 时才标。没有 `feature` 元素、没有 `enabled` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。启动安全引用生成路径不能代替固件功能开关，和「没有写明启动安全引用生成路径」不是同一项。这里只对照，不改固件。
- **没有写明固件功能名称**：虚拟机详情的客户机优化旁。已有 `os` 的 `firmware` `feature` 且填写了 `name`，但值为空或不是 enrolled-keys 或 secure-boot 时才标。没有 `feature` 元素、没有 `name` 属性、值已是 enrolled-keys 或 secure-boot，或定义读不到的不标。这里不显示名称。固件功能开关不能代替固件功能名称，和「没有写明固件功能开关」不是同一项。这里只对照，不改固件。
- **没有写明固件加载器只读**：虚拟机详情的客户机优化旁。已有 `os` 的 `loader` 且填写了 `readonly`，但值为空或不是 yes 或 no 时才标。没有 `loader` 元素、没有 `readonly` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。固件功能名称不能代替固件加载器只读，和「没有写明固件功能名称」不是同一项。这里只对照，不改固件加载器。
- **没有写明固件加载器类型**：虚拟机详情的客户机优化旁。已有 `os` 的 `loader` 且填写了 `type`，但值为空或不是 rom 或 pflash 时才标。没有 `loader` 元素、没有 `type` 属性、值已是 rom 或 pflash，或定义读不到的不标。这里不显示类型。固件加载器只读不能代替固件加载器类型，和「没有写明固件加载器只读」不是同一项。这里只对照，不改固件加载器。
- **没有写明固件加载器安全启动**：虚拟机详情的客户机优化旁。已有 `os` 的 `loader` 且填写了 `secure`，但值为空或不是 yes 或 no 时才标。没有 `loader` 元素、没有 `secure` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。固件加载器类型不能代替固件加载器安全启动，和「没有写明固件加载器类型」不是同一项。这里只对照，不改固件加载器。
- **没有写明固件加载器无状态**：虚拟机详情的客户机优化旁。已有 `os` 的 `loader` 且填写了 `stateless`，但值为空或不是 yes 或 no 时才标。没有 `loader` 元素、没有 `stateless` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。固件加载器安全启动不能代替固件加载器无状态，和「没有写明固件加载器安全启动」不是同一项。这里只对照，不改固件加载器。
- **没有写明 ACPI 表类型**：虚拟机详情的客户机优化旁。已有 `os` 的 `acpi` `table` 且填写了 `type`，但值为空或不是 raw、rawset、slic 或 msdm 时才标。没有 `acpi` 元素、没有 `table` 元素、没有 `type` 属性、值已是 raw、rawset、slic 或 msdm，或定义读不到的不标。这里不显示类型。固件加载器无状态不能代替 ACPI 表类型，和「没有写明固件加载器无状态」不是同一项。这里只对照，不改 ACPI 表。
- **没有写明直接内核**：虚拟机详情的客户机优化旁。已有 `os` 的 `kernel`，但值为空或不是绝对路径时才标。没有 `kernel` 元素、值已是绝对路径，或定义读不到的不标。这里不显示路径。ACPI 表类型不能代替直接内核，和「没有写明 ACPI 表类型」不是同一项。这里只对照，不改内核。
- **没有写明内核参数**：虚拟机详情的客户机优化旁。已有 `os` 的 `cmdline`，但值为空时才标。没有 `cmdline` 元素、值已是非空字符串，或定义读不到的不标。这里不显示参数。非空字符串才算写明。直接内核不能代替内核参数，和「没有写明直接内核」不是同一项。这里只对照，不改内核。
- **没有写明设备树**：虚拟机详情的客户机优化旁。已有 `os` 的 `dtb`，但值为空或不是绝对路径时才标。没有 `dtb` 元素、值已是绝对路径，或定义读不到的不标。这里不显示路径。内核参数不能代替设备树，和「没有写明内核参数」不是同一项。这里只对照，不改设备树。
- **没有写明初始内存盘**：虚拟机详情的客户机优化旁。已有 `os` 的 `initrd`，但值为空或不是绝对路径时才标。没有 `initrd` 元素、值已是绝对路径，或定义读不到的不标。这里不显示路径。设备树不能代替初始内存盘，和「没有写明设备树」不是同一项。这里只对照，不改初始内存盘。
- **没有写明根设备**：虚拟机详情的客户机优化旁。已有 `os` 的 `root`，但值为空或不是绝对路径时才标。没有 `root` 元素、值已是绝对路径，或定义读不到的不标。这里不显示路径。初始内存盘不能代替根设备，和「没有写明初始内存盘」不是同一项。这里只对照，不改根设备。
- **没有写明 shim**：虚拟机详情的客户机优化旁。已有 `os` 的 `shim`，但值为空时才标。没有 `shim` 元素、值已是非空字符串，或定义读不到的不标。这里不显示内容。根设备不能代替 shim，和「没有写明根设备」不是同一项。这里只对照，不改 shim。
- **没有写明引导加载器**：虚拟机详情的客户机优化旁。已有 `domain` 的 `bootloader`，但值为空时才标。没有 `bootloader` 元素、值已是非空字符串，或定义读不到的不标。这里不显示路径。shim 不能代替引导加载器，和「没有写明 shim」不是同一项。这里只对照，不改引导加载器。
- **没有写明引导加载器参数**：虚拟机详情的客户机优化旁。已有 `domain` 的 `bootloader_args`，但值为空时才标。没有 `bootloader_args` 元素、值已是非空字符串，或定义读不到的不标。这里不显示参数。引导加载器不能代替引导加载器参数，和「没有写明引导加载器」不是同一项。这里只对照，不改引导加载器。
- **没有写明哈希页表大小调整**：虚拟机详情的客户机优化旁。已有 `features` 的 `hpt` 且填写了 `resizing`，但值为空或不是 enabled、disabled 或 required 时才标。没有 `hpt` 元素、没有 `resizing` 属性、值已是这三项，或定义读不到的不标。这里不显示调整。引导加载器参数不能代替哈希页表大小调整，和「没有写明引导加载器参数」不是同一项。这里只对照，不改特性。
- **没有写明哈希页表最大页**：虚拟机详情的客户机优化旁。已有 `features` 的 `hpt` 且填写了 `maxpagesize`，但值为空或不是非负整数，或 `unit` 为空或不是 b、bytes、KB、K、KiB、MB、M、MiB、GB、G、GiB、TB、T、TiB、PB、P、PiB、EB、E、EiB 时才标。没有 `maxpagesize` 元素、值已是带单位的非负整数，或定义读不到的不标。这里不显示页大小。哈希页表大小调整不能代替哈希页表最大页，和「没有写明哈希页表大小调整」不是同一项。这里只对照，不改特性。
- **没有写明时钟追赶速率**：虚拟机详情的客户机优化旁。已有 `tickpolicy` 为 `catchup` 的 `timer` 且填写了 `catchup` 的 `slew`，但值为空或不是非负整数时才标。没有 `catchup` 元素、没有 `slew` 属性、`tickpolicy` 不是 `catchup`，或定义读不到的不标。这里不显示速率。哈希页表最大页不能代替时钟追赶速率，和「没有写明哈希页表最大页」不是同一项。这里只对照，不改时钟。
- **没有写明内存核心转储**：虚拟机详情的客户机优化旁。已有 `domain` 的 `memory` 且填写了 `dumpCore`，但值为空或不是 on 或 off 时才标。没有 `memory` 元素、没有 `dumpCore` 属性，或定义读不到的不标。这里不显示开关。时钟追赶速率不能代替内存核心转储，和「没有写明时钟追赶速率」不是同一项。这里只对照，不改内存。
- **没有写明虚拟处理器可热插拔**：虚拟机详情的客户机优化旁。已有 `vcpus` 的 `vcpu` 且填写了 `hotpluggable`，但值为空或不是 yes 或 no 时才标。没有 `vcpu` 元素、没有 `hotpluggable` 属性，或定义读不到的不标。这里不显示开关。内存核心转储不能代替虚拟处理器可热插拔，和「没有写明内存核心转储」不是同一项。这里只对照，不改处理器。
- **没有写明网卡宿主机校验和**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `host` 的 `csum`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `host` 元素、没有 `csum` 属性，或定义读不到的不标。这里不显示开关。关闭卸载不能代替宿主机校验和，和「没有关闭卸载」不是同一项。这里只对照，不改网卡。
- **没有写明网卡宿主机通用分段**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `host` 的 `gso`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `host` 元素、没有 `gso` 属性，或定义读不到的不标。这里不显示开关。宿主机校验和不能代替宿主机通用分段，和「没有写明网卡宿主机校验和」不是同一项。这里只对照，不改网卡。
- **没有写明网卡宿主机 IPv4 分段**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `host` 的 `tso4`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `host` 元素、没有 `tso4` 属性，或定义读不到的不标。这里不显示开关。宿主机通用分段不能代替宿主机 IPv4 分段，和「没有写明网卡宿主机通用分段」不是同一项。这里只对照，不改网卡。
- **没有写明网卡宿主机 IPv6 分段**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `host` 的 `tso6`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `host` 元素、没有 `tso6` 属性，或定义读不到的不标。这里不显示开关。宿主机 IPv4 分段不能代替宿主机 IPv6 分段，和「没有写明网卡宿主机 IPv4 分段」不是同一项。这里只对照，不改网卡。
- **没有写明网卡宿主机显式拥塞通知**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `host` 的 `ecn`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `host` 元素、没有 `ecn` 属性，或定义读不到的不标。这里不显示开关。宿主机 IPv6 分段不能代替宿主机显式拥塞通知，和「没有写明网卡宿主机 IPv6 分段」不是同一项。这里只对照，不改网卡。
- **没有写明网卡宿主机 UDP 分片卸载**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `host` 的 `ufo`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `host` 元素、没有 `ufo` 属性，或定义读不到的不标。这里不显示开关。宿主机显式拥塞通知不能代替宿主机 UDP 分片卸载，和「没有写明网卡宿主机显式拥塞通知」不是同一项。这里只对照，不改网卡。
- **没有写明网卡宿主机合并接收**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `host` 的 `mrg_rxbuf`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `host` 元素、没有 `mrg_rxbuf` 属性，或定义读不到的不标。这里不显示开关。宿主机 UDP 分片卸载不能代替宿主机合并接收，和「没有写明网卡宿主机 UDP 分片卸载」不是同一项。这里只对照，不改网卡。
- **没有写明网卡客户机校验和**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `guest` 的 `csum`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `guest` 元素、没有 `csum` 属性，或定义读不到的不标。这里不显示开关。宿主机合并接收不能代替客户机校验和，和「没有写明网卡宿主机合并接收」不是同一项。这里只对照，不改网卡。
- **没有写明网卡客户机 IPv4 分段**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `guest` 的 `tso4`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `guest` 元素、没有 `tso4` 属性，或定义读不到的不标。这里不显示开关。客户机校验和不能代替客户机 IPv4 分段，和「没有写明网卡客户机校验和」不是同一项。这里只对照，不改网卡。
- **没有写明网卡客户机 IPv6 分段**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `guest` 的 `tso6`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `guest` 元素、没有 `tso6` 属性，或定义读不到的不标。这里不显示开关。客户机 IPv4 分段不能代替客户机 IPv6 分段，和「没有写明网卡客户机 IPv4 分段」不是同一项。这里只对照，不改网卡。
- **没有写明网卡客户机显式拥塞通知**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `guest` 的 `ecn`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `guest` 元素、没有 `ecn` 属性，或定义读不到的不标。这里不显示开关。客户机 IPv6 分段不能代替客户机显式拥塞通知，和「没有写明网卡客户机 IPv6 分段」不是同一项。这里只对照，不改网卡。
- **没有写明网卡客户机 UDP 分片卸载**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `guest` 的 `ufo`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `guest` 元素、没有 `ufo` 属性，或定义读不到的不标。这里不显示开关。客户机显式拥塞通知不能代替客户机 UDP 分片卸载，和「没有写明网卡客户机显式拥塞通知」不是同一项。这里只对照，不改网卡。
- **没有写明网卡接收扩展**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `rss`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `rss` 属性，或定义读不到的不标。这里不显示开关。客户机 UDP 分片卸载不能代替接收扩展，和「没有写明网卡客户机 UDP 分片卸载」不是同一项。已有「网卡没有打开接收扩展」只看 virtio 没有写成 on，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡哈希上报**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `rss_hash_report`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `rss_hash_report` 属性，或定义读不到的不标。这里不显示开关。接收扩展不能代替哈希上报，和「没有写明网卡接收扩展」不是同一项。已有「网卡没有打开哈希上报」只看 virtio 没有写成 on，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡队列数**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `queues`，但值为空或不是正整数时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `queues` 属性，或定义读不到的不标。这里不显示数量。哈希上报不能代替队列数，和「没有写明网卡哈希上报」不是同一项。这里只对照，不改网卡。
- **没有写明网卡接收队列大小**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `rx_queue_size`，但值为空或不是正整数时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `rx_queue_size` 属性，或定义读不到的不标。这里不显示数量。队列数不能代替接收队列大小，和「没有写明网卡队列数」不是同一项。已有「网卡没有写明接收队列深度」只看 virtio 有没有填写，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡发送队列大小**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `tx_queue_size`，但值为空或不是正整数时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `tx_queue_size` 属性，或定义读不到的不标。这里不显示数量。接收队列大小不能代替发送队列大小，和「没有写明网卡接收队列大小」不是同一项。已有「网卡没有写明发送队列深度」只看 virtio 有没有填写，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡发送模式**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `txmode`，但值为空或不是 iothread 或 timer 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `txmode` 属性，或定义读不到的不标。这里不显示模式。发送队列大小不能代替发送模式，和「没有写明网卡发送队列大小」不是同一项。已有「网卡没有写明发送模式」只看有没有填写，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡事件文件描述符**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `ioeventfd`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `ioeventfd` 属性，或定义读不到的不标。这里不显示开关。发送模式不能代替事件文件描述符，和「没有写明网卡发送模式」不是同一项。已有「网卡没有关闭事件文件描述符」只看 virtio 没有写成 off，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡事件索引**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `event_idx`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `event_idx` 属性，或定义读不到的不标。这里不显示开关。事件文件描述符不能代替事件索引，和「没有写明网卡事件文件描述符」不是同一项。已有「没有关闭事件索引」只看 virtio 没有写成 off，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡输入输出内存管理**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `iommu`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `iommu` 属性，或定义读不到的不标。这里不显示开关。事件索引不能代替输入输出内存管理，和「没有写明网卡事件索引」不是同一项。已有「网卡没有打开地址翻译」只看 virtio 没有写成 on，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡地址转换**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `ats`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `ats` 属性，或定义读不到的不标。这里不显示开关。输入输出内存管理不能代替地址转换，和「没有写明网卡输入输出内存管理」不是同一项。这里只对照，不改网卡。
- **没有写明网卡打包队列**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `packed`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `packed` 属性，或定义读不到的不标。这里不显示开关。地址转换不能代替打包队列，和「没有写明网卡地址转换」不是同一项。已有「网卡队列没有用打包模式」只看 virtio 没有写成 on，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡按队列分页**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `page_per_vq`，但值为空或不是 on 或 off 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `page_per_vq` 属性，或定义读不到的不标。这里不显示开关。打包队列不能代替按队列分页，和「没有写明网卡打包队列」不是同一项。已有「网卡没有按队列分页」只看 virtio 没有写成 on，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡驱动名称**：虚拟机详情的设备区。已有 `interface` 的 `driver` 且填写了 `name`，但值为空或不是 qemu 或 vhost 时，列出 MAC、型号或连接类型。没有 `driver` 元素、没有 `name` 属性，或定义读不到的不标。这里不显示名称。按队列分页不能代替驱动名称，和「没有写明网卡按队列分页」不是同一项。已有「没有写明网卡驱动」只看有没有填写驱动名称，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡组队**：虚拟机详情的设备区。已有 `interface` 且填写了 `teaming`，但 `type` 为空或不是 persistent 或 transient，或 `type` 为 transient 但 `persistent` 为空或不是别名时，列出 MAC、型号或连接类型。没有 `teaming` 元素，或定义读不到的不标。这里不显示别名。驱动名称不能代替组队，和「没有写明网卡驱动名称」不是同一项。已有「没有写明直通设备组队」只看 PCI hostdev，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡目标托管**：虚拟机详情的设备区。已有 `interface` 的 `target` 且填写了 `managed`，但值为空或不是 yes 或 no 时，列出 MAC、型号或连接类型。没有 `target` 元素、没有 `managed` 属性，或定义读不到的不标。这里不显示开关。网卡组队不能代替目标托管，和「没有写明网卡组队」不是同一项。已有「没有写明网卡目标」只看有没有填写 `target dev`，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡后端域**：虚拟机详情的设备区。已有 `interface` 且填写了 `backenddomain`，但 name 为空时，列出 MAC、型号或连接类型。没有该元素、名称已填写，或定义读不到的不标。这里不显示名称。目标托管不能代替后端域，和「没有写明网卡目标托管」不是同一项。已有「没有写明磁盘后端域」只看数据盘，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡停止脚本**：虚拟机详情的设备区。已有 `interface` 且填写了 `downscript`，但 path 为空时，列出 MAC、型号或连接类型。没有该元素、路径已填写，或定义读不到的不标。这里不显示路径。后端域不能代替停止脚本，和「没有写明网卡后端域」不是同一项。已有「没有写明网卡脚本」只看 ethernet 有没有填写启动脚本，和这一项不是同一项。这里只对照，不改网卡。
- **没有写明网卡发送缓冲**：虚拟机详情的设备区。已有 `interface` 的 `tune` 且填写了 `sndbuf`，但值为空或不是非负整数时，列出 MAC、型号或连接类型。没有 `tune` 元素、没有 `sndbuf` 元素、值已是非负整数，或定义读不到的不标。这里不显示数量。停止脚本不能代替发送缓冲，和「没有写明网卡停止脚本」不是同一项。这里只对照，不改网卡。
- **没有写明固件变量模板格式**：虚拟机详情的客户机优化旁。已有 `os` 的 `nvram` 且填写了 `templateFormat`，但值为空或不是 raw 或 qcow2 时才标。没有 `nvram` 元素、没有 `templateFormat` 属性、值已是 raw 或 qcow2，或定义读不到的不标。这里不显示格式。固件加载器安全启动不能代替固件变量模板格式，和「没有写明固件加载器安全启动」不是同一项。这里只对照，不改固件变量。
- **没有写明固件变量格式**：虚拟机详情的客户机优化旁。已有 `os` 的 `nvram` 且填写了 `format`，但值为空或不是 raw 或 qcow2 时才标。没有 `nvram` 元素、没有 `format` 属性、值已是 raw 或 qcow2，或定义读不到的不标。这里不显示格式。固件变量模板格式不能代替固件变量格式，和「没有写明固件变量模板格式」不是同一项。这里只对照，不改固件变量。
- **没有写明启动菜单开关**：虚拟机详情的客户机优化旁。已有 `os` 的 `bootmenu` 且填写了 `enable`，但值为空或不是 yes 或 no 时才标。没有 `bootmenu` 元素、没有 `enable` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。固件变量格式不能代替启动菜单开关，和「没有写明固件变量格式」不是同一项。这里只对照，不改启动菜单。
- **没有写明启动菜单超时**：虚拟机详情的客户机优化旁。已有 `os` 的 `bootmenu` 且填写了 `timeout`，但值为空或不是 0 到 65535 的整数时才标。没有 `bootmenu` 元素、没有 `timeout` 属性、值已是 0 到 65535 的整数，或定义读不到的不标。这里不显示超时。启动菜单开关不能代替启动菜单超时，和「没有写明启动菜单开关」不是同一项。这里只对照，不改启动菜单。
- **没有写明 SMBIOS 模式**：虚拟机详情的客户机优化旁。已有 `os` 的 `smbios` 且填写了 `mode`，但值为空或不是 emulate、host 或 sysinfo 时才标。没有 `smbios` 元素、没有 `mode` 属性、值已是 emulate、host 或 sysinfo，或定义读不到的不标。这里不显示模式。启动菜单超时不能代替 SMBIOS 模式，和「没有写明启动菜单超时」不是同一项。这里只对照，不改 SMBIOS。
- **没有写明 BIOS 串口输出**：虚拟机详情的客户机优化旁。已有 `os` 的 `bios` 且填写了 `useserial`，但值为空或不是 yes 或 no 时才标。没有 `bios` 元素、没有 `useserial` 属性、值已是 yes 或 no，或定义读不到的不标。这里不显示开关。SMBIOS 模式不能代替 BIOS 串口输出，和「没有写明 SMBIOS 模式」不是同一项。这里只对照，不改 BIOS。
- **没有写明 BIOS 重启超时**：虚拟机详情的客户机优化旁。已有 `os` 的 `bios` 且填写了 `rebootTimeout`，但值为空或不是 -1 到 32767 的整数时才标。没有 `bios` 元素、没有 `rebootTimeout` 属性、值已是 -1 到 32767 的整数，或定义读不到的不标。这里不显示超时。BIOS 串口输出不能代替 BIOS 重启超时，和「没有写明 BIOS 串口输出」不是同一项。这里只对照，不改 BIOS。
- **没有写明磁盘来源索引**：虚拟机详情的设备区。已有数据盘，但 `source index` 为空或不是非负整数时，列出目标和来源。省略 `index` 不算没写。光驱不参与。已写明或已省略、没有数据盘，或定义读不到的不列出。磁盘来源和目标都不能代替来源序号，和「没有写明磁盘目标」不是同一项。这里只对照，不改磁盘。
- **磁盘没有写明安全标签**：虚拟机详情的设备区。已有数据盘，但 `seclabel` 没有填写 model、label 或 relabel 时，列出目标和来源。空的 seclabel 不算填写。光驱不参与。已写明安全标签、没有数据盘，或定义读不到的不列出。磁盘来源不能代替安全标签，和「没有写明磁盘来源索引」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘读错误策略**：虚拟机详情的设备区。已有数据盘，但 `rerror_policy` 不是 stop、report 或 ignore 时，列出目标和来源。光驱不参与。已写明策略、没有数据盘，或定义读不到的不列出。写错误策略不能代替读错误策略，和「磁盘写错误策略留空」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘主机端口**：虚拟机详情的设备区。已有 `type` 为 network 的数据盘且填写了 `host name`，但 `port` 为空或不是数字时，列出目标和来源。省略 `port` 时按协议默认端口处理，不算没写。其它来源和光驱不列出。已填写或已省略端口、没有带主机名的网络数据盘，或定义读不到的不列出。主机名不能代替端口，和「没有写明磁盘主机」不是同一项。这里只对照，不改磁盘。
n- **没有写明磁盘主机**：虚拟机详情的设备区。已有 `type` 为 network 的数据盘，但没有填写 `host name` 时，列出目标和来源。其它来源和光驱不列出。已填写主机、没有网络数据盘，或定义读不到的不列出。网络磁盘协议不能代替主机，和「没有写明网络磁盘协议」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘认证密钥**：虚拟机详情的设备区。已有 `type` 为 network 的数据盘且填写了 `auth`，但没有填写 `secret type` 或 `uuid` 时，列出目标和来源。没有 `auth` 元素、其它来源和光驱不列出。已填写密钥、没有带认证的网络数据盘，或定义读不到的不列出。认证用户不能代替密钥，和「没有写明磁盘认证」不是同一项。这里只对照，不改磁盘。\n- **没有写明磁盘认证类型**：虚拟机详情的设备区。已有 `type` 为 network 的数据盘，但没有填写 `auth type` 时，列出目标和来源。其它来源和光驱不列出。已填写认证类型、没有网络数据盘，或定义读不到的不列出。认证用户不能代替认证类型，和「没有写明磁盘认证」不是同一项。这里只对照，不改磁盘。\n- **没有写明磁盘认证**：虚拟机详情的设备区。已有 `type` 为 network 的数据盘，但没有填写 `auth username` 时，列出目标和来源。其它来源和光驱不列出。已填写认证用户、没有网络数据盘，或定义读不到的不列出。网络磁盘协议不能代替认证用户，和「没有写明网络磁盘协议」不是同一项。这里只对照，不改磁盘。
- **没有写明网络磁盘协议**：虚拟机详情的设备区。已有 `type` 为 network 的数据盘，但 `source protocol` 不是 nbd、rbd、iscsi、http、https、ftp、ftps、ssh、gluster、nfs、sheepdog 或 tftp 时，列出目标和来源。文件盘和光驱不参与。已写明协议、没有网络磁盘，或定义读不到的不列出。磁盘总线不能代替协议，和「没有写明磁盘总线」不是同一项。这里只对照，不改磁盘。
- **没有写明磁盘租约**：虚拟机详情的设备区。已有 `lease`，但没有同时填写 `lockspace` 与 `key` 时才标。只填其中一项也标。已同时写明、没有租约，或定义读不到的不标。序列号不能代替租约，和「没有写明磁盘序列号」不是同一项。这里只对照，不改磁盘。
- **没有写明设备租约锁空间**：虚拟机详情的设备区。已有 `lease`，但 `lockspace` 为空时，列出键。已填写锁空间、没有租约，或定义读不到的不列出。租约键不能代替锁空间，和「没有写明磁盘租约」不是同一项。这里只对照，不改租约。
- **没有写明设备租约键**：虚拟机详情的设备区。已有 `lease`，但 `key` 为空时才标。已填写键、没有租约，或定义读不到的不标。锁空间不能代替租约键，和「没有写明磁盘租约」不是同一项。这里只对照，不改租约，也不显示键的内容。
- **磁盘没有写明预留**：虚拟机详情的设备区。已有数据盘，但 `source reservations` 没有填写 managed，也没有填写预留来源时，列出目标和来源。空的 reservations 不算填写。光驱不参与。已写明预留、没有数据盘，或定义读不到的不列出。磁盘来源和租约都不能代替预留，和「没有写明磁盘租约」不是同一项。这里只对照，不改磁盘。
- **没有写明输入设备重复**：虚拟机详情的设备区。已有输入设备且填写了 `repeat`，但值不是 on 或 off 时才标。没有 `repeat` 属性不标。已写明、没有输入设备，或定义读不到的不标。输入设备总线不能代替重复设置，和「没有写明输入设备总线」不是同一项。这里只对照，不改设备。
- **没有写明输入设备总线**：虚拟机详情的设备区。已有 `input`，但 `bus` 不是 ps2、usb、xen 或 virtio 时才标。已写明总线、没有输入设备，或定义读不到的不标。有没有指针平板不能代替总线，和「没有指针平板」不是同一项。这里只对照，不改设备。
- **没有写明输入设备抓取**：虚拟机详情的设备区。已有输入设备且填写了 `grab`，但值不是 all 或 mouse 时才标。没有 `grab` 属性不标。已写明、没有输入设备，或定义读不到的不标。输入设备类型不能代替抓取，和「没有写明输入设备类型」不是同一项。这里只对照，不改设备。
- **没有写明输入设备抓取策略**：虚拟机详情的设备区。已有输入设备且填写了 `grabToggle`，但值为空或不是 ctrl-ctrl、alt-alt、shift-shift、meta-meta 或 scrolllock 时才标。没有 `grabToggle` 属性、已写成这五项、没有输入设备，或定义读不到的不标。输入设备抓取不能代替抓取策略，和「没有写明输入设备抓取」「没有写明输入设备类型」不是同一项。这里只对照，不改设备。
- **没有写明输入设备驱动 IOMMU**：虚拟机详情的设备区。已有 `input` 且填写了 `driver iommu`，但值为空或不是 on 或 off 时，列出类型。没有 `iommu` 属性、已写成 on 或 off、没有输入设备，或定义读不到的不列出。输入设备抓取策略不能代替它，和「没有写明输入设备抓取策略」不是同一项。这里只对照，不改设备。
- **没有写明输入设备驱动地址转换**：虚拟机详情的设备区。已有 `input` 且填写了 `driver ats`，但值为空或不是 on 或 off 时，列出类型。没有 `ats` 属性、已写成 on 或 off、没有输入设备，或定义读不到的不列出。输入设备驱动 IOMMU 不能代替它，和「没有写明输入设备驱动 IOMMU」不是同一项。这里只对照，不改设备。
- **没有写明输入设备驱动打包**：虚拟机详情的设备区。已有 `input` 且填写了 `driver packed`，但值为空或不是 on 或 off 时，列出类型。没有 `packed` 属性、已写成 on 或 off、没有输入设备，或定义读不到的不列出。输入设备抓取策略不能代替它，和「没有写明输入设备抓取策略」不是同一项。这里只对照，不改设备。
- **没有写明输入设备驱动按队列分页**：虚拟机详情的设备区。已有 `input` 且填写了 `driver page_per_vq`，但值为空或不是 on 或 off 时，列出类型。没有 `page_per_vq` 属性、已写成 on 或 off、没有输入设备，或定义读不到的不列出。输入设备抓取策略不能代替它，和「没有写明输入设备抓取策略」不是同一项。这里只对照，不改设备。
- **没有写明输入设备类型**：虚拟机详情的设备区。已有 `input`，但 `type` 不是 tablet、mouse、keyboard、passthrough 或 evdev 时才标。已写明类型、没有输入设备，或定义读不到的不标。设备总线不能代替类型，和「没有写明输入设备总线」不是同一项。这里只对照，不改设备。
- **没有写明输入设备地址**：虚拟机详情的设备区。已有 `input`，但没有填写 `address type` 时，列出类型和总线。已填写地址、没有输入设备，或定义读不到的不列出。输入设备类型和总线都不能代替地址，和「没有写明输入设备类型」不是同一项。这里只对照，不改设备。
- **没有写明输入设备地址细节**：虚拟机详情的设备区。已有 `input` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出类型和总线。`usb` 需要 `bus`，`virtio-serial` 和 `ccid` 需要 `controller`。`pci`、`drive`、`spapr-vio`、`ccw`、`isa`、`virtio-mmio`、`dimm` 和 `unassigned` 没有必填细节，空值不列出。没有 `address` 元素、地址类型未知、细节已填写、没有输入设备，或定义读不到的不列出。这里不显示地址细节。输入设备地址不能代替地址细节，和「没有写明输入设备地址」不是同一项。这里只对照，不改设备。
- **没有写明输入设备别名**：虚拟机详情的设备区。已有 `input` 且填写了 `alias`，但 `name` 为空或不是字母、数字、下划线、连字符或点时，列出类型。没有 `alias` 元素、别名已由这些字符组成、没有输入设备，或定义读不到的不列出。这里不显示别名。输入设备类型不能代替别名，和「没有写明输入设备类型」不是同一项。这里只对照，不改设备。
- **没有写明输入设备 ACPI 序号**：虚拟机详情的设备区。已有 `input` 且填写了 `acpi index`，但值为空或不是非负整数时，列出类型。没有 `index` 属性、序号已是非负整数、没有输入设备，或定义读不到的不列出。这里不显示序号。输入设备别名不能代替 ACPI 序号，和「没有写明输入设备别名」不是同一项。这里只对照，不改设备。
- **没有写明输入设备 ACPI 节点集**：虚拟机详情的设备区。已有 `input` 且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时，列出类型。没有 `nodeset` 属性、节点集已是数字、范围、排除项或其逗号组合、没有输入设备，或定义读不到的不列出。输入设备 ACPI 序号不能代替它，和「没有写明输入设备 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改设备。
- **没有写明显卡分辨率**：虚拟机详情的设备区。已有 `video` 且填写了 `resolution`，但 `x` 或 `y` 为空或不是正整数时才标。没有 `resolution` 元素、宽和高都已是正整数、没有显卡，或定义读不到的不标。显卡型号不能代替分辨率，和「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡型号**：虚拟机详情的设备区。已有 `video`，但 `model type` 不是 virtio、qxl、vga、bochs、ramfb、cirrus、vmvga、xen、vbox、gop 或 none 时才标。已写明型号、没有显卡，或定义读不到的不标。显存和显示头不能代替型号，和「显卡仍是模拟型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡主显卡**：虚拟机详情的设备区。已有 `video` 且填写了 `model primary`，但值不是 yes 或 no 时才标。没有 `primary` 属性、已写成 yes 或 no、没有显卡，或定义读不到的不标。显卡型号不能代替主显卡设置，和「没有写明显卡型号」「显卡没有写明主显卡」不是同一项。这里只对照，不改显卡。
- **没有写明显卡显示头数量**：虚拟机详情的设备区。已有 `video` 且填写了 `model heads`，但值为空或不是正整数时才标。没有 `heads` 属性、数量已是正整数、没有显卡，或定义读不到的不标。显卡型号不能代替显示头数量，和「显卡没有写明显示头」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡文本模式**：虚拟机详情的设备区。已有 `video` 且填写了 `model vgaconf`，但值为空或不是 io、on 或 off 时才标。没有 `vgaconf` 属性、已是这三项、没有显卡，或定义读不到的不标。显卡型号不能代替文本模式，和「显卡没有写明文本模式」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡三维加速**：虚拟机详情的设备区。已有 `video` 且填写了 `model accel3d`，但值不是 yes 或 no 时才标。没有 `accel3d` 属性、已写成 yes 或 no、没有显卡，或定义读不到的不标。显卡型号不能代替三维加速，和「显卡没有打开三维加速」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡二维加速**：虚拟机详情的设备区。已有 `video` 且填写了 `model accel2d`，但值不是 yes 或 no 时才标。没有 `accel2d` 属性、已写成 yes 或 no、没有显卡，或定义读不到的不标。显卡型号不能代替二维加速，和「显卡没有打开二维加速」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明声卡多通道**：虚拟机详情的设备区。已有 `sound` 且填写了 `multichannel`，但值不是 yes 或 no 时才标。没有 `multichannel` 属性、已写成 yes 或 no、没有声卡，或定义读不到的不标。声卡型号不能代替多通道，和「声卡没有打开多通道」「没有写明声卡型号」不是同一项。这里只对照，不改声卡。
- **没有写明显卡显示器标识**：虚拟机详情的设备区。已有 `video` 且填写了 `model edid`，但值不是 yes 或 no 时才标。没有 `edid` 属性、已写成 yes 或 no、没有显卡，或定义读不到的不标。显卡型号不能代替显示器标识，和「显卡没有打开显示器标识」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡 64 位显存**：虚拟机详情的设备区。已有 `video` 且填写了 `model vram64`，但值为空或不是正整数时才标。没有 `vram64` 属性、数量已是正整数、没有显卡，或定义读不到的不标。显卡型号不能代替 64 位显存，和「显卡没有写明 64 位显存」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡显示缓冲**：虚拟机详情的设备区。已有 virtio `video` 且填写了 `model blob`，但值不是 on 或 off 时才标。没有 `blob` 属性、已写成 on 或 off、不是 virtio、没有显卡，或定义读不到的不标。显卡型号不能代替显示缓冲，和「显卡没有打开显示缓冲」不是同一项。这里只对照，不改显卡。
- **没有写明显卡显存**：虚拟机详情的设备区。已有 `video` 且填写了 `model vram`，但值为空或不是正整数时才标。没有 `vram` 属性、数量已是正整数、没有显卡，或定义读不到的不标。显卡型号不能代替显存，和「显卡没有写明显存」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡 64K 显存块**：虚拟机详情的设备区。已有 `video` 且填写了 `model vgamem`，但值为空或不是正整数时才标。没有 `vgamem` 属性、数量已是正整数、没有显卡，或定义读不到的不标。显卡型号不能代替 64K 显存块，和「显卡没有写明显存 64K 块」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡渲染节点**：虚拟机详情的设备区。已有 `video` 且填写了 `model rendernode`，但值为空或不以 `/dev/` 开头时才标。没有 `rendernode` 属性、路径已以 `/dev/` 开头、没有显卡，或定义读不到的不标。显卡型号不能代替渲染节点，和「显卡没有写明渲染节点」「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明显卡总线**：虚拟机详情的设备区。已有 `video`，但 `model bus` 不是 virtio、pci 或 usb 时才标。已写明总线、没有显卡，或定义读不到的不标。显卡型号不能代替总线，和「没有写明显卡型号」不是同一项。这里只对照，不改显卡。
- **没有写明声卡型号**：虚拟机详情的设备区。已有 `sound`，但 `model` 不是 virtio、ich9、ich6、ac97、usb、es1370、sb16、pcspk 或 ich7 时才标。已写明型号、没有声卡，或定义读不到的不标。多通道和编解码器不能代替型号，和「声卡仍是模拟型号」不是同一项。这里只对照，不改声卡。
- **没有写明声卡编解码器类型**：虚拟机详情的设备区。已有 `sound` 且填写了 `codec`，但 `type` 为空或不是 duplex、micro 或 output 时才标。没有 `codec` 元素、类型已是这三项、没有声卡，或定义读不到的不标。声卡型号不能代替编解码器类型，和「没有写明声卡型号」「声卡没有写明编解码器」不是同一项。这里只对照，不改声卡。
- **没有写明声卡音频流数量**：虚拟机详情的设备区。已有 `sound` 且填写了 `streams`，但值为空或不是正整数时才标。没有 `streams` 属性、数量已是正整数、没有声卡，或定义读不到的不标。多通道不能代替音频流数量，和「声卡没有打开多通道」「声卡没有写明音频流数量」不是同一项。这里只对照，不改声卡。
- **没有写明声卡地址**：虚拟机详情的设备区。已有 `sound`，但没有填写 `address type` 时，列出型号。已填写地址、没有声卡，或定义读不到的不列出。声卡型号不能代替地址，和「没有写明声卡型号」不是同一项。这里只对照，不改声卡。
- **没有写明音频设备标识**：虚拟机详情的设备区。已有 `audio`，但没有填写 `id` 时才标。已填写、没有音频设备，或定义读不到的不标。音频设备类型不能代替标识，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明声卡音频后端**：虚拟机详情的设备区。已有 `sound` 且填写了 `audio`，但 `id` 为空时才标。没有 `audio` 元素、标识已填写、没有声卡，或定义读不到的不标。声卡型号不能代替音频后端，和「声卡没有写明音频后端」「没有写明声卡型号」不是同一项。这里只对照，不改声卡。
- **没有写明声卡驱动 IOMMU**：虚拟机详情的设备区。已有 `sound` 且填写了 `driver iommu`，但值为空或不是 on 或 off 时，列出型号。没有 `iommu` 属性、已写成 on 或 off、没有声卡，或定义读不到的不列出。声卡音频后端不能代替它，和「没有写明声卡音频后端」不是同一项。这里只对照，不改声卡。
- **没有写明声卡驱动地址转换**：虚拟机详情的设备区。已有 `sound` 且填写了 `driver ats`，但值为空或不是 on 或 off 时，列出型号。没有 `ats` 属性、已写成 on 或 off、没有声卡，或定义读不到的不列出。声卡驱动 IOMMU 不能代替它，和「没有写明声卡驱动 IOMMU」不是同一项。这里只对照，不改声卡。
- **没有写明声卡驱动打包**：虚拟机详情的设备区。已有 `sound` 且填写了 `driver packed`，但值为空或不是 on 或 off 时，列出型号。没有 `packed` 属性、已写成 on 或 off、没有声卡，或定义读不到的不列出。声卡驱动 IOMMU 不能代替它，和「没有写明声卡驱动 IOMMU」不是同一项。这里只对照，不改声卡。
- **没有写明声卡按队列分页**：虚拟机详情的设备区。已有 `sound` 且填写了 `driver page_per_vq`，但值为空或不是 on 或 off 时，列出型号。没有 `page_per_vq` 属性、已写成 on 或 off、没有声卡，或定义读不到的不列出。声卡驱动 IOMMU 不能代替它，和「没有写明声卡驱动 IOMMU」不是同一项。这里只对照，不改声卡。
- **没有写明声卡别名**：虚拟机详情的设备区。已有 `sound` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有声卡，或定义读不到的不列出。声卡型号不能代替它，和「没有写明声卡型号」不是同一项。这里只对照，不显示别名，不改声卡。
- **没有写明声卡 ACPI 序号**：虚拟机详情的设备区。已有 `sound` 且填写了 `acpi index`，但值为空或不是非负整数时，列出型号。没有 `index` 属性、序号已是非负整数、没有声卡，或定义读不到的不列出。声卡型号不能代替它，和「没有写明声卡型号」不是同一项。这里只对照，不改声卡。
- **没有写明声卡 ACPI 节点集**：虚拟机详情的设备区。已有 `sound` 且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时，列出型号。没有 `nodeset` 属性、节点集已是数字、范围、排除项或其逗号组合、没有声卡，或定义读不到的不列出。声卡 ACPI 序号不能代替它，和「没有写明声卡 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改声卡。
- **没有写明声卡地址细节**：虚拟机详情的设备区。已有 `sound` 且填写了已知 `address type`，但该类型要求的地址细节为空时，列出型号。`usb` 需要 `bus`，`virtio-serial` 和 `ccid` 需要 `controller`。`pci`、`drive`、`spapr-vio`、`ccw`、`isa`、`virtio-mmio`、`dimm` 和 `unassigned` 没有必填细节，空值不列出。没有 `address` 元素、地址类型未知、细节已填写、没有声卡，或定义读不到的不列出。这里不显示地址细节。地址类型不能代替地址细节，和「没有写明声卡地址」不是同一项。这里只对照，不改声卡。
- **没有写明音频设备类型**：虚拟机详情的设备区。已有 `audio`，但 `type` 不是 none、dbus、alsa、coreaudio、jack、oss、pipewire、pulseaudio、sdl、spice 或 file 时才标。已写明类型、没有音频设备，或定义读不到的不标。声卡上的 audio id 不能代替类型，和「声卡没有写明音频后端」不是同一项。这里只对照，不改设备。
- **没有写明音频设备固定设置**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `fixedSettings`，但值为空或不是 yes 或 no 时才标。没有 `fixedSettings` 属性、已写成 yes 或 no、没有音频设备，或定义读不到的不标。音频设备类型不能代替固定设置，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明音频设备声道数**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `voices`，但值为空或不是非负整数时才标。没有 `voices` 属性、数量已是非负整数、没有音频设备，或定义读不到的不标。音频设备类型不能代替声道数，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明音频设备缓冲长度**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `bufferLength`，但值为空或不是非负整数时才标。没有 `bufferLength` 属性、长度已是非负整数、没有音频设备，或定义读不到的不标。音频设备类型不能代替缓冲长度，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明音频设备采样频率**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `settings frequency`，但值为空或不是非负整数时才标。没有 `settings` 元素、没有 `frequency` 属性、频率已是非负整数、没有音频设备，或定义读不到的不标。缓冲长度不能代替采样频率，和「没有写明音频设备缓冲长度」不是同一项。这里只对照，不改设备。
- **没有写明音频设备采样声道**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `settings channels`，但值为空或不是非负整数时才标。没有 `settings` 元素、没有 `channels` 属性、声道已是非负整数、没有音频设备，或定义读不到的不标。声道数不能代替采样声道，和「没有写明音频设备声道数」不是同一项。这里只对照，不改设备。
- **没有写明音频设备采样格式**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `settings format`，但值为空或不是 s8、u8、s16、u16、s32、u32 或 f32 时才标。没有 `settings` 元素、没有 `format` 属性、格式已是这七项、没有音频设备，或定义读不到的不标。音频设备类型不能代替采样格式，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明音频设备缓冲个数**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `bufferCount`，但值为空或不是非负整数时才标。没有 `bufferCount` 属性、个数已是非负整数、没有音频设备，或定义读不到的不标。缓冲长度不能代替缓冲个数，和「没有写明音频设备缓冲长度」不是同一项。这里只对照，不改设备。
- **没有写明音频设备轮询开关**：虚拟机详情的设备区。已有 `audio` 且填写了 input 或 output 的 `tryPoll`，但值为空或不是 yes 或 no 时才标。没有 `tryPoll` 属性、已写成 yes 或 no、没有音频设备，或定义读不到的不标。音频设备类型不能代替轮询开关，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明音频设备内存映射**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 oss 并填写了 `tryMMap`，但值为空或不是 yes 或 no 时才标。没有 `tryMMap` 属性、已写成 yes 或 no、不是 OSS、没有音频设备，或定义读不到的不标。轮询开关不能代替内存映射，和「没有写明音频设备轮询开关」不是同一项。这里只对照，不改设备。
- **没有写明音频设备数字处理策略**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 oss 并填写了 `dspPolicy`，但值为空或不是整数时才标。没有 `dspPolicy` 属性、已写成整数、不是 OSS、没有音频设备，或定义读不到的不标。轮询开关不能代替数字处理策略，和「没有写明音频设备轮询开关」不是同一项。这里只对照，不改设备。
- **没有写明音频设备运行目录**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 pipewire 并填写了 `runtimeDir`，但值为空或不是绝对路径时才标。没有 `runtimeDir` 属性、已写成绝对路径、不是 PipeWire、没有音频设备，或定义读不到的不标。音频设备类型不能代替运行目录，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明音频设备 SDL 驱动**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 sdl 并填写了 `driver`，但值为空或不是 esd、alsa、arts 或 pulseaudio 时才标。没有 `driver` 属性、已写成这四项、不是 SDL、没有音频设备，或定义读不到的不标。音频设备类型不能代替 SDL 驱动，和「没有写明音频设备类型」不是同一项。这里只对照，不改设备。
- **没有写明音频设备服务名**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 jack 并填写了 input 或 output 的 `serverName`，或 `type` 为 pulseaudio 并填写了 audio 的 `serverName`，但值为空时才标。没有 `serverName` 属性、名称已填写、不是 JACK 或 PulseAudio、没有音频设备，或定义读不到的不标。SDL 驱动不能代替服务名，和「没有写明音频设备 SDL 驱动」不是同一项。这里只对照，不改设备。
- **没有写明音频设备客户端名**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 jack 并填写了 input 或 output 的 `clientName`，但值为空时才标。没有 `clientName` 属性、名称已填写、不是 JACK、没有音频设备，或定义读不到的不标。SDL 驱动不能代替客户端名，和「没有写明音频设备 SDL 驱动」不是同一项。这里只对照，不改设备。
- **没有写明音频设备连接端口**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 jack 并填写了 input 或 output 的 `connectPorts`，但值为空时才标。没有 `connectPorts` 属性、端口表达式已填写、不是 JACK、没有音频设备，或定义读不到的不标。SDL 驱动不能代替连接端口，和「没有写明音频设备 SDL 驱动」不是同一项。这里只对照，不改设备。
- **没有写明音频设备名称**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 pipewire 或 pulseaudio 并填写了 input 或 output 的 `name`，但值为空时才标。没有 `name` 属性、名称已填写、不是 PipeWire 或 PulseAudio、没有音频设备，或定义读不到的不标。连接端口不能代替设备名称，和「没有写明音频设备连接端口」不是同一项。这里只对照，不改设备。
- **没有写明音频设备流名称**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 pipewire 或 pulseaudio 并填写了 input 或 output 的 `streamName`，但值为空时才标。没有 `streamName` 属性、流名称已填写、不是 PipeWire 或 PulseAudio、没有音频设备，或定义读不到的不标。连接端口不能代替流名称，和「没有写明音频设备连接端口」不是同一项。这里只对照，不改设备。
- **没有写明音频设备缓冲个数后端**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 coreaudio、oss 或 sdl 并填写了 input 或 output 的 `bufferCount`，但值为空或不是非负整数时才标。没有 `bufferCount` 属性、个数已是非负整数、不是 CoreAudio、OSS 或 SDL、没有音频设备，或定义读不到的不标。缓冲个数提示不能代替后端核对，和「没有写明音频设备缓冲个数」不是同一项。这里只对照，不改设备。
- **没有写明音频设备延迟**：虚拟机详情的设备区。已有 `audio` 且 `type` 为 pipewire 或 pulseaudio 并填写了 input 或 output 的 `latency`，但值为空或不是非负整数时才标。没有 `latency` 属性、延迟已是非负整数、不是 PipeWire 或 PulseAudio、没有音频设备，或定义读不到的不标。连接端口不能代替延迟，和「没有写明音频设备连接端口」不是同一项。这里只对照，不改设备。
- **没有写明内存气球型号**：虚拟机详情的设备区。已有 `memballoon`，但 `model` 不是 virtio、virtio-transitional、virtio-non-transitional、xen 或 none 时才标。已写明型号、没有内存气球元素，或定义读不到的不标。有没有开启气球不能代替型号，和「内存气球没有开启」不是同一项。这里只对照，不改气球。
- **没有写明内存气球地址**：虚拟机详情的设备区。已有 `memballoon`，但没有填写 `address type` 时，列出型号。已填写地址、没有内存气球元素，或定义读不到的不列出。内存气球型号不能代替地址，和「没有写明内存气球型号」不是同一项。这里只对照，不改气球。
- **没有写明内存气球驱动 IOMMU**：虚拟机详情的设备区。已有 `memballoon` 且填写了 `driver iommu`，但值为空或不是 on 或 off 时，列出型号。没有 `iommu` 属性、已写成 on 或 off、没有内存气球元素，或定义读不到的不列出。内存气球地址不能代替它，和「没有写明内存气球地址」不是同一项。这里只对照，不改气球。
- **没有写明内存气球驱动地址转换**：虚拟机详情的设备区。已有 `memballoon` 且填写了 `driver ats`，但值为空或不是 on 或 off 时，列出型号。没有 `ats` 属性、已写成 on 或 off、没有内存气球元素，或定义读不到的不列出。内存气球驱动 IOMMU 不能代替它，和「没有写明内存气球驱动 IOMMU」不是同一项。这里只对照，不改气球。
- **没有写明内存气球驱动打包**：虚拟机详情的设备区。已有 `memballoon` 且填写了 `driver packed`，但值为空或不是 on 或 off 时，列出型号。没有 `packed` 属性、已写成 on 或 off、没有内存气球元素，或定义读不到的不列出。内存气球驱动地址转换不能代替它，和「没有写明内存气球驱动地址转换」不是同一项。这里只对照，不改气球。
- **没有写明内存气球按队列分页**：虚拟机详情的设备区。已有 `memballoon` 且填写了 `driver page_per_vq`，但值为空或不是 on 或 off 时，列出型号。没有 `page_per_vq` 属性、已写成 on 或 off、没有内存气球元素，或定义读不到的不列出。内存气球驱动 IOMMU 不能代替它，和「没有写明内存气球驱动 IOMMU」不是同一项。这里只对照，不改气球。
- **没有写明内存气球别名**：虚拟机详情的设备区。已有 `memballoon` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出型号。没有 `alias` 元素、别名已由这些字符组成、没有内存气球元素，或定义读不到的不列出。内存气球型号不能代替它，和「没有写明内存气球型号」不是同一项。这里只对照，不显示别名，不改气球。
- **没有写明内存气球 ACPI 序号**：虚拟机详情的设备区。已有 `memballoon` 且填写了 `acpi index`，但值为空或不是非负整数时，列出型号。没有 `index` 属性、序号已是非负整数、没有内存气球元素，或定义读不到的不列出。内存气球型号不能代替它，和「没有写明内存气球型号」不是同一项。这里只对照，不显示序号，不改气球。
- **没有写明内存气球 ACPI 节点集**：虚拟机详情的设备区。已有 `memballoon` 且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时，列出型号。没有 `nodeset` 属性、节点集已是数字、范围、排除项或其逗号组合、没有内存气球元素，或定义读不到的不列出。内存气球 ACPI 序号不能代替它，和「没有写明内存气球 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改气球。
- **没有写明内存设备大小单位**：虚拟机详情的设备区。已有 `memory` 且填写了 `target size`，但 `unit` 为空或不是 b、bytes、KB、K、KiB、MB、M、MiB、GB、G、GiB、TB、T 或 TiB 时才标。没有 `size` 元素、单位已是这些值、没有内存设备，或定义读不到的不标。内存设备大小不能代替单位，和「没有写明内存设备大小」不是同一项。这里只对照，不改内存。
- **没有写明内存设备型号**：虚拟机详情的设备区。已有 `memory`，但 `model` 不是 dimm、nvdimm、virtio-pmem、virtio-mem 或 sgx-epc 时才标。已写明型号、没有内存设备，或定义读不到的不标。内存来源不能代替型号，和「没有写明内存来源」不是同一项。这里只对照，不改内存。
- **没有写明内存设备目标节点**：虚拟机详情的设备区。已有 `memory`，但没有填写 `target node` 时，列出型号。已填写目标节点、没有内存设备，或定义读不到的不列出。内存设备型号不能代替目标节点，和「没有写明内存设备型号」不是同一项。这里只对照，不改内存。
- **没有写明内存设备地址**：虚拟机详情的设备区。已有 `memory`，但没有填写 `address type` 时，列出型号。已填写地址、没有内存设备，或定义读不到的不列出。内存设备型号、大小和目标节点都不能代替地址，和「没有写明内存设备型号」不是同一项。这里只对照，不改内存。
- **没有写明内存设备持久标志**：虚拟机详情的设备区。已有 `memory` 且填写了 `source pmem`，但元素带了子内容时才标。没有 `pmem` 元素、元素已为空、没有内存设备，或定义读不到的不标。内存设备源路径不能代替持久标志，和「没有写明内存设备源路径」不是同一项。这里只对照，不显示内容，不改内存。
- **没有写明并口类型**：虚拟机详情的设备区。已有 `parallel`，但 `type` 不是 pty、file、tcp、unix、dev 等允许连接类型时才标。已写明类型、没有并口，或定义读不到的不标。串口目标类型不能代替它，和「没有写明串口目标类型」不是同一项。这里只对照，不改并口。
- **没有写明并口来源模式**：虚拟机详情的设备区。已有 `parallel` 且填写了 `source`，但 `mode` 为空或不是 bind、connect 或 server 时才标。没有 `source` 元素、模式已是这三项、没有并口，或定义读不到的不标。并口类型不能代替来源模式，和「没有写明并口类型」不是同一项。这里只对照，不改并口。
- **没有写明并口目标**：虚拟机详情的设备区。已有 `parallel`，但 `target port` 为空或不是非负整数时才标。省略端口时按 0 处理，不算没写。已写明或已省略、没有并口，或定义读不到的不标。并口类型不能代替端口号，和「没有写明并口类型」不是同一项。这里只对照，不改并口。
- **没有写明智能卡模式**：虚拟机详情的设备区。已有 `smartcard`，但 `mode` 不是 host、host-certificates 或 passthrough 时才标。已写明模式、没有智能卡，或定义读不到的不标。随机数设备型号不能代替它，和「没有写明随机数设备型号」不是同一项。这里只对照，不改设备。
- **没有写明智能卡地址**：虚拟机详情的设备区。已有 `smartcard`，但没有填写 `address type` 时，列出模式。已填写地址、没有智能卡，或定义读不到的不列出。智能卡模式不能代替地址，和「没有写明智能卡模式」不是同一项。这里只对照，不改设备。
- **没有写明智能卡别名**：虚拟机详情的设备区。已有 `smartcard` 且填写了 `alias`，但 name 为空或不是字母、数字、下划线、连字符或点时，列出模式。没有 `alias` 元素、别名已由这些字符组成、没有智能卡，或定义读不到的不列出。智能卡模式不能代替它，和「没有写明智能卡模式」不是同一项。这里只对照，不显示别名，不改设备。
- **没有写明智能卡 ACPI 序号**：虚拟机详情的设备区。已有 `smartcard` 且填写了 `acpi index`，但值为空或不是非负整数时，列出模式。没有 `index` 属性、序号已是非负整数、没有智能卡，或定义读不到的不列出。智能卡模式不能代替它，和「没有写明智能卡模式」不是同一项。这里只对照，不显示序号，不改设备。
- **没有写明智能卡 ACPI 节点集**：虚拟机详情的设备区。已有 `smartcard` 且填写了 `acpi nodeset`，但值为空或不是 CPU 集合时，列出模式。没有 `nodeset` 属性、节点集已是数字、范围、排除项或其逗号组合、没有智能卡，或定义读不到的不列出。智能卡 ACPI 序号不能代替它，和「没有写明智能卡 ACPI 序号」不是同一项。这里只对照，不显示节点集，不改设备。
- **没有写明 SMM 内存段**：虚拟机详情的设备区（客户机与显示）。SMM 已写成 `on` 但没有填写 `tseg` 时才标，关机的也标。已填写内存段、SMM 没有打开，以及定义读不到的不标。打开后仍用默认内存段，和「没有打开 SMM」不是同一项。这里只标出，不改特性。
- **没有关闭虚拟机端口**：虚拟机详情的设备区（客户机与显示）。features 里没有 `<vmport state="off">` 时才标，关机的也标。虚拟机端口已写成 off，以及定义读不到的不标。SMM 是否打开不在这项里。这里只标出，不改特性。
- **CPU 没有关闭特性检查**：虚拟机详情的 CPU 旁。cpu 没有把 `check` 写成 `none` 时才标，关机的也标。已写成 none，以及定义读不到的不标。CPU 模式是不是 host-passthrough 不在这项里。这里只标出，不改 CPU。
- **固件不一致**：虚拟机详情「启动与固件」的固件表旁。创建时 Linux 和 Windows 推荐 UEFI。记录的系统是这两类、当前仍是 BIOS 时才标出。通用、BSD、已经是 UEFI，或读不到系统的不标。这里只对照，不改固件。
- **启动菜单开着**：虚拟机列表的状态旁。虚拟机定义里启动菜单仍开启时才标。关闭的和定义读不到的不标。这里只提示，不关闭菜单。
- **没有看门狗**：虚拟机列表和主机里的虚拟机页都会在状态旁标。只标正在运行且定义里没有看门狗的虚拟机。关机的、已有看门狗的，以及定义读不到的不标。这里只提示，不添加，也不改看门狗。
- **没有随机数设备**：虚拟机列表和主机里的虚拟机页都会在状态旁标。定义里没有 virtio 随机数设备时才标，关机的也标。已有该设备，以及定义读不到的不标。这里只提示，不添加，也不改随机数设备。
- **没有 panic 设备**：虚拟机列表和主机里的虚拟机页都会在状态旁标。定义里没有 panic 设备时才标，关机的也标。已有该设备，以及定义读不到的不标。这里只提示，不添加，也不改 panic 设备。
- **关机后不重启**：虚拟机列表和主机里的虚拟机页都会在状态旁标。关机动作不是 `restart` 时才标，没有写 `on_poweroff` 的也标，关机的同样标。动作已是重启，以及定义读不到的不标。这里只提示，不改关机动作。
- **重启后不启动**：虚拟机列表和主机里的虚拟机页都会在状态旁标。客户机内部重启动作不是 `restart` 时才标，没有写 `on_reboot` 的也标，关机的同样标。动作已是重启，以及定义读不到的不标。这里只提示，不改重启动作。
- **锁屏失败后不启动**：虚拟机列表和主机里的虚拟机页都会在状态旁标。锁屏失败动作不是 `restart` 时才标，没有写 `on_lockfailure` 的也标，关机的同样标。动作已是重启，以及定义读不到的不标。这里只提示，不改锁屏动作。
- **光驱是空的**：虚拟机列表和主机里的虚拟机页都会标。有光驱且没有介质才标；没有光驱或已经放了介质的不标。这里不挂载，也不弹出。
- **控制台没有密码**：虚拟机详情的图形控制台区。已配置的 VNC 或 SPICE 没有密码时列出协议和地址，回环地址也列出。设置了密码或没有图形控制台的不列出。这里只提示，不改密码，也不改监听。
- **没有进入备份链**：虚拟机详情「增量备份检查点」上方。数据盘没有出现在任何增量检查点里才列出目标和来源。光驱不参与。这里只列出，不创建检查点。
- **快照链过深**：虚拟机总列表上方。快照树最深达到五层及以上才列出虚拟机、主机和层数。不到五层、没有快照，或快照查询失败的不列出。这里只列出，不合并，也不删除。
- **调整 CPU 和内存**：虚拟机详情的资源区显示真实的最大 vCPU 和最大内存。目标超过上限时，提交前就会拒绝，不会进入任务。运行中或已挂起的虚拟机默认选择在线并持久化；未关机时，最大 vCPU 和最大内存的修改保持禁用。
- **审计中文名**：概览的最近审计和审计页都显示中文操作名，并保留原始动作名。任务完成、删除镜像、删除地址池、删除用户、创建初始管理员和重置初始密码也有中文名。长详情会在列内换行。
- **主机里的虚拟机页**：从主机进入「主机视图」时，使用和总列表相同的状态标记。主机连接失败时，这一页不会因为缺少标记数据而打不开。
- **运行中扩容**：虚拟机正在运行时，在线扩容按 KiB 把目标容量交给 `blockresize`。容量会向上取整，避免缩成比请求更小的磁盘。
- **任务状态筛选**：任务页顶部可按排队、运行中、成功、失败或已取消筛选。清除后回到全部状态，翻页会保留当前筛选。
- **存储池未统计**：打开存储池前，超配提示显示「未统计」。只有打开该池并读到卷之后，才会比较承诺容量和池容量。
- **集群调度表单**：集群页的放置策略、保护虚拟机和容量趋势都有行内说明。放置建议仍只排序，不自动迁移。

### 多台 KVM 物理机纳管

本项目不是单机面板。每台 KVM 物理机在“主机”页面独立登记为一条 Host 记录，拥有自己的加密 libvirt URI、名称、描述和启用状态；同一个面板可以同时纳管多台物理机。典型配置：

```text
qemu+ssh://root@10.0.0.11/system
qemu+ssh://root@10.0.0.12/system
qemu+ssh://root@10.0.0.13/system
```

多主机行为由服务端和 PostgreSQL 共同保证：

- 任务保存明确的 `host_id`；Worker 只解密并连接该任务所属物理机的 URI。URI 密文以 `host:<hostID>` 为 AAD，不能把 A 主机的密文调换给 B 主机使用。
- 同一物理机上的写任务通过 `resource_key=host:<hostID>` 和数据库 partial unique index 串行执行；不同物理机的写任务可以并行，只读任务也可并行。该约束跨多个面板副本和多个 Worker 生效。
- 虚拟机列表按物理机分组展示；控制台令牌绑定“物理机 + 虚拟机 + 当前用户”，`qemu+ssh` 控制台通过对应物理机的 SSH 隧道连接。
- 主机存在排队或运行中任务时，禁止更换其连接 URI；主机被删除前也必须等待活动任务结束，避免任务在不知情的情况下切到另一台宿主机。


### 权限、配额与地址

- 管理员可以看到全部主机。其他账号没有主机授权时保持默认可视范围；一旦分配主机授权，概览、主机、虚拟机、存储、网络、备份和运维操作都只针对这些主机。
- 桌面用户还需要逐台虚拟机的控制台授权，只能启动或正常关闭已授权虚拟机。
- 非管理员创建虚拟机会预占配额。并发创建按用户串行检查；创建任务未能入队时释放预占，删除任务成功后释放对应用量。
- 地址池分配按地址池串行进行。普通 IPv4 网段不分配网络地址和广播地址；`/31` 与 `/32` 可以使用全部地址。
- 个人 API 令牌只在创建成功的当次页面完整显示，不会写入地址栏。审计页面显示当前动作的中文名称，并保留原始动作名。

使用 `qemu+ssh` 时，面板主机或 app 容器需要准备专用 SSH 私钥、`config` 和 `known_hosts`，并确保对每台物理机都能以非交互方式登录。Docker 部署的目录和权限见 `deploy/ssh/README.md`。

选择 `qemu+ssh://` 主机时，`virsh`、`qemu-img`、`qemu-io`、`qemu-nbd`、virt/libguestfs 等命令统一通过该 URI 对应的 OpenSSH 连接在目标物理机执行；远程工具按 `WVC_REMOTE_PATH` 查找，磁盘路径也是目标物理机路径。libvirt 工具在目标机使用 `qemu:///system` 或 `qemu:///session`，不会嵌套 `qemu+ssh`。`qemu+tcp://`/`qemu+tls://` 没有 SSH 端点，只允许接受 `--connect` 的 libvirt 工具；独立 QEMU 工具会被明确拒绝，绝不会静默回退到面板本机。完整边界见 `docs/COMMANDS.md`。

### QEMU/KVM 命令覆盖与边界

高级命令中心提供结构化命令目录和参数构建器，同时保留高级原始 argv 入口。目录按 libvirt、virtinst、libguestfs 与 QEMU 官方文档生成，并在运行时按执行目标探测工具可用性：本机目标读取版本和命令支持，`qemu+ssh` 目标通过一次 SSH 检查目标 PATH，避免面板目录与目标主机工具版本脱节。当前共 530 个结构化入口：

- `virsh`：官方 manpage 的 284 个命令入口，覆盖生命周期、XML define/edit、快照、检查点、备份、迁移、CPU/内存/NUMA/IO 调优、磁盘/网卡热插拔、存储池/卷、虚拟网络/端口、接口、nwfilter、secret、QMP、guest agent、宿主机能力和节点设备等。
- `qemu-img`：15 个官方子命令以及 `--help`/`--version`，共 17 个入口；包含全局 `-T` trace、多输入 `convert`、`dd` 的 `bs=/count=/skip=/if=/of=` 和 `resize` 的 `+size/-size` 形式。
- `qemu-io`：26 个 I/O 命令以及工具级 `--help`/`--version`，共 28 个入口；多长度 `readv/aio_read/writev` 和 `sleep <milliseconds>` 均有专用字段，文件级选项会正确放在 `-c` 之前。
- `qemu-nbd`：导出、列举、连接/断开、帮助/版本入口，覆盖共享、bitmap、TLS、offset、cache/AIO/discard、handshake 等帮助页选项；`connect` 使用块设备选项，`disconnect` 严格只接收设备路径。
- `qemu-storage-daemon`、`qemu-pr-helper`、`qemu-vmsr-helper`、`qemu-vnc`：官方帮助页上的守护进程/服务选项，包括 blockdev、chardev、export、NBD server、QMP monitor、PID、TLS、SASL、VNC 和降权参数。`qemu-vmsr-helper` 依赖宿主机的 Intel RAPL/powercap 驱动，没有 `/sys/class/powercap/intel-rapl/enabled` 时会直接启动失败。`qemu-vnc` 不由 Debian/Ubuntu 的常用 QEMU 软件包默认提供；它属于可选的独立上游工具，缺失时目录仍会显示但标记为“缺失”且不能执行。需要时请从与主机 QEMU 版本匹配的上游源码构建，或用 `WVC_QEMU_VNC_BIN` 指向可用二进制。
- `qemu-trace-stap`：`list` 和 `run` 两个 SystemTap 跟踪入口，支持探测模式、PID 和 QEMU 二进制路径。
- `virt-install`、`virt-clone`、`virt-convert`、`virt-xml`：创建、克隆、转换和离线编辑 libvirt domain；安装介质、磁盘、网络、图形、设备直通、cloud-init、调优、XML 动作等均有可点选字段。
- `virt-admin` 的 13 个子命令、`virt-host-validate`、`virt-qemu-run`、`virt-xml-validate`：服务端线程池/客户端/TLS/日志管理，宿主机 KVM 前置条件检查，guest XML 独立启动与 RNG 校验。
- `virt-pki-validate`、`virt-sanlock-cleanup`、`guestfish`、`guestunmount`、`libguestfs-test-tool`、`libguestfs-make-fixed-appliance`：TLS 证书校验、sanlock 锁清理、非交互 guestfish、FUSE 挂载清理，以及 libguestfs 自检和固定 appliance 构建。`guestmount` 默认 fork 并持续等待卸载，页面会保留说明但禁止异步提交；请改用 `guestfish`/`virt-copy-*`。
- `virt-builder`、`virt-customize`、`virt-sysprep`、`virt-format`、`virt-resize`、`virt-sparsify`、`virt-diff`、`virt-cat`、`virt-ls`、`virt-copy-in/out`、`virt-filesystems`、`virt-inspector` 等 libguestfs 工具：模板构建、离线定制、身份清理、磁盘格式化和扩容、差异比较、文件访问、检查与导出。
- `virt-v2v`、`virt-v2v-in-place`、`virt-v2v-inspector`、`virt-v2v-open`、`virt-p2v`、`virt-p2v-make-disk`、`virt-p2v-make-kickstart`：复制迁移、原地迁移、迁移前检查、在 virt-v2v 输入上运行工具，以及物理机迁移客户端/启动介质生成；`virt-p2v` 是物理机 ISO 图形客户端，页面中明确禁用异步提交。
- `virt-what` 与批处理模式的 `virt-top`：宿主机虚拟化识别和 CSV/流式资源采样。`virt-top` 必须同时提供 `-b`（或 `--script`）和正数 `-n`/`--iterations`，防止任务无限运行。

页面会为每条命令生成全局选项、位置参数、布尔开关、数值/文本选项、枚举选项和命令预览；点击即可提交，无需记忆命令语法。互斥分组和版本差异仍可通过“高级原始参数”补充。qemu-io 的 `break/remove_break/resume/wait_break` 等状态相关命令在页面中提供“前置命令”和“后续命令”字段，每一行生成一个独立的 `-c`，并按“前置命令 → 当前命令 → 后续命令 → 镜像路径”的顺序在同一 qemu-io 进程内执行，不需要切到高级模式。

覆盖范围是 libvirt CLI、QEMU 独立工具（`qemu-img`、`qemu-io`、`qemu-nbd`、`qemu-storage-daemon`、`qemu-pr-helper`、`qemu-vmsr-helper`、`qemu-vnc`、`qemu-trace-stap`）以及 virt/libguestfs。`qemu-system-*` 不由面板作为异步任务裸启动，生产 VM 生命周期应统一交给 libvirt，以免绕过其 cgroup、安全标签、锁和生命周期管理。`virt-qemu-run` 是唯一例外：它通过 libvirt 库启动绑定到该进程的独立临时 guest，不会进入常驻 libvirtd 的生命周期管理；因此它仅保留给管理员排障/测试，任务超时会终止整个进程组，日常创建和运行 VM 请使用 `virt-install` 与 `virsh`。交互式命令（`console`、`edit`、事件流、`connect`）、需要 TTY 的命令以及会脱离任务进程组的 `--daemonize`/`--daemon`/`--fork`/`--listen` 模式不会展示为可提交选项；对应参数字段会直接禁用并显示原因，服务端仍会再次拒绝原始 argv 中的同类模式。

`qemu-io -c` 的命令串按空白切分且不解析 shell 引号；页面不会给命令串添加 shell 引号，并会拒绝包含空白的命令级字段。镜像文件本身作为独立 argv，仍可包含空格。

参数通过独立的 shell 风格解析器转成 argv；本机目标**不会启动 shell**，`qemu+ssh` 目标由服务端逐项 POSIX 转义后交给远端 `sh -c` 执行，`|`、`$(...)`、重定向等仍是普通参数。`virsh`、virtinst 与 libguestfs 的连接 URI 强制从所选主机配置注入；`--connect`、对应工具的 `-c`、长选项缩写以及 `connect` 内建子命令都会被拒绝。`virt-install` 的 `-c` 是 `--cdrom`，不会被误判为连接覆盖。服务端仍会执行连接覆盖检查、只读分类、敏感命令判定、参数/输入/输出大小限制和进程组超时。

执行位置完全由当前主机配置决定：`qemu:///`/`qemu+unix://` 目标是面板本机，`qemu+ssh://` 目标是 SSH 登录的 KVM 物理机，`qemu+tcp://`/`qemu+tls://` 目标只支持 libvirt 感知工具。Docker Compose 部署时，面板容器仍需要基础 QEMU/virsh 工具用于本机管理；对远程 `qemu+ssh` 主机执行时，命令、磁盘路径和 `/dev/kvm` 等资源都属于目标物理机，不会落到 app 容器。`virt-format`、`virt-resize`、`virt-sparsify` 等不接受 `--connect` 的工具在 `qemu+ssh` 主机上通过 SSH 远程执行；在 `qemu+tcp/tls` 主机上则被拒绝。详细说明见 `docs/COMMANDS.md`。

直连 `qemu-system-*` 启动虚拟机不在支持范围内。由 libvirt 管理的 VM 应始终通过 `virsh` 操作，否则会绕过 libvirt 状态、锁、迁移和控制台管理。`virt-qemu-run` 只用于独立临时 guest 的排障/测试，不能替代 libvirtd 下的生产生命周期管理。

### libvirt URI

支持 `qemu:///system`、`qemu+ssh://`、`qemu+unix://`、`qemu+tcp://`、`qemu+tls://`。不支持的 scheme、URL 密码、片段和未知查询参数会被拒绝。

Web 控制台默认只允许本机 libvirt、`qemu+ssh`，或显式开启有风险的 `WVC_ALLOW_INSECURE_VNC=true`。`qemu+tcp` / `qemu+tls` 的 libvirt 管理连接可以加密，但 VNC 数据流本身没有传输加密，因此默认拒绝远程明文控制台。

## 安全模型

- `viewer`：只读页面；不能执行命令或打开控制台。
- `operator`：VM 常用生命周期、快照、连接测试；破坏性操作需要显式确认；只能看到自己的任务。
- `admin`：主机和用户管理、任意命令、XML/QMP/secret、本机 QEMU 工具。
- 所有状态变更 POST 都校验会话 CSRF；登录失败按 IP+用户名和独立 IP 阻断，用户名维度也会计数；全局失败计数仅用于观测，不硬阻断全站登录，避免密码喷洒把正常管理员一起锁在门外。
- 主机 URI 以 `host:<hostID>` 作为 AAD；任务参数、stdin、输出和错误以 `job:<jobID>:<field>` 作为 AAD。启动时会校验并把旧 `v1:` 密文迁移到绑定用途的 `v2:` 格式；普通读取路径拒绝旧格式。
- 任务执行前会重新读取发起人的当前角色和启用状态，并校验任务类型/工具组合及具体 `virsh` 动作的最低角色；排队期间被降权或禁用的用户不会继续执行敏感任务或管理员专属动作。
- 主机存在排队或运行中的任务时禁止修改其连接 URI，避免旧任务在执行时被静默重定向到另一台宿主机；名称、说明和启用状态仍可正常修改。
- 审计日志使用 HMAC-SHA256 哈希链；保留期清理会写 checkpoint，启动时验证链完整性，并拒绝在 HMAC 链后追加旧 SHA-256 行。主链写入暂时失败时，事件先进入 durable outbox，由各副本用租约式原子领取并退避重试；`source_id` 保证重复领取不会产生重复审计记录。
- 数据库迁移记录 checksum；二进制拒绝未知的更高版本 schema 和已应用迁移内容变化。
- `/metrics` 默认关闭；设置 `WVC_METRICS_TOKEN` 后只接受 `Authorization: Bearer <token>`。
- 控制台使用短时 HMAC 令牌，并同时绑定登录用户、主机和 VM；每个 WebSocket/密码令牌只能消费一次，使用 PostgreSQL 原子去重，多副本同样生效。WebSocket 强制同源，只有来自可信代理 CIDR 的对端才可影响 `X-Forwarded-Proto`。
- `qemu+ssh` 使用 `BatchMode=yes`、`StrictHostKeyChecking=yes`、`ClearAllForwardings=yes`、RFC/OpenSSH 连接超时与 keepalive；远程 argv 逐项 POSIX 转义，远端 shell 退出时通过 trap 终止子进程。需要预先配置 `known_hosts` 和免密密钥。
- 高级命令中心等价于宿主机管理员权限。只授予可信管理员，不要暴露到公网无防护环境。

## 配置

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `WVC_ADDR` | `:8080` | 监听地址 |
| `WVC_DATABASE_URL` | 必填 | PostgreSQL DSN；原生部署通常写 `5432`，Compose 未显式设置时由 `POSTGRES_*` 自动生成。程序不会使用内置弱口令连接数据库 |
| `WVC_MASTER_KEY_FILE` | `data/master.key` | AES-256-GCM 主密钥文件；必须独立备份且仅进程用户可读 |
| `WVC_LOCAL_IMAGE_DIR` | `/var/lib/libvirt/images` | `wvc doctor` 检查的本机镜像目录；必须与原生安装的 `WVC_IMAGE_DIR` 指向同一位置 |
| `WVC_ADMIN_USERNAME` | `admin` | 空库首次启动创建的管理员名 |
| `WVC_ADMIN_PASSWORD` | 空 | 留空则生成一次性密码并写入 `initial-admin-password-*.txt`，权限 `0600` |
| `WVC_WORKERS` | `2` | worker 数，1–32 |
| `WVC_MAX_ACTIVE_JOBS_PER_USER` | `20` | 每个用户允许的排队+运行任务上限，1–1000 |
| `WVC_MAX_ACTIVE_JOBS` | `200` | 全系统允许的排队+运行任务上限，必须不小于单用户上限且不超过 10000 |
| `WVC_SESSION_TTL` | `12h` | 会话有效期 |
| `WVC_MAX_SESSIONS_PER_USER` | `20` | 每个用户保留的有效会话上限，1–1000；新登录会淘汰最久未使用的会话 |
| `WVC_COMMAND_TIMEOUT` | `15m` | 默认命令超时 |
| `WVC_MAX_COMMAND_TIMEOUT` | `1h` | 单任务最大超时 |
| `WVC_MAX_OUTPUT_BYTES` | `1048576` | stdout/stderr 各自上限 |
| `WVC_MAX_ARGS` | `128` | 单任务最大参数数 |
| `WVC_MAX_STDIN_BYTES` | `1048576` | stdin 上限 |
| `WVC_CONSOLE_TOKEN_TTL` | `1m` | 控制台令牌有效期 |
| `WVC_MAX_CONSOLE_SESSIONS` | `64` | 单进程控制台 WebSocket 会话上限，1–1024 |
| `WVC_SECURE_COOKIES` | `false` | HTTPS 环境必须设为 `true` |
| `WVC_TRUST_PROXY` | `false` | 信任反向代理的 `X-Forwarded-*` |
| `WVC_TRUSTED_PROXY_CIDRS` | `127.0.0.0/8,::1/128` | 允许提供转发头的代理地址/CIDR |
| `WVC_LOGIN_WINDOW` | `15m` | 登录失败统计窗口 |
| `WVC_LOGIN_MAX_FAILURES` | `5` | IP+用户名窗口失败上限 |
| `WVC_LOGIN_IP_MAX_FAILURES` | `25` | 单一来源 IP 跨用户名窗口失败上限 |
| `WVC_LOGIN_GLOBAL_MAX_FAILURES` | `200` | 全局登录失败观测阈值，应高于 IP 上限；不硬阻断全站登录 |
| `WVC_ARGON2_CONCURRENCY` | `2` | 并发 Argon2 计算上限 |
| `WVC_LOG_LEVEL` | `info` | `debug/info/warn/error` |
| `WVC_LOG_FORMAT` | `text` | `text/json` |
| `WVC_JOB_RETENTION` | `720h` | 已完成任务保留期；`0` 禁用清理 |
| `WVC_AUDIT_RETENTION` | `4320h` | 审计保留期；`0` 禁用清理 |
| `WVC_AUDIT_VERIFY_TIMEOUT` | `30m` | 启动时完整校验审计哈希链的超时，1m–24h；历史量大时可调高 |
| `WVC_METRICS_TOKEN` | 空 | 空表示禁用 `/metrics` 和只读 Bearer API；设置后至少 32 字节 |
| `WVC_API_TOKEN` | 空 | 运维级 Bearer token，允许创建和生命周期操作；至少 32 个可打印 ASCII 字符 |
| `WVC_API_ADMIN_TOKEN` | 空 | 管理员级 Bearer token，额外允许删除已关机虚拟机定义；至少 32 个可打印 ASCII 字符 |
| `WVC_CONSOLE_LOOPBACK_ADDRESS` | 空 | 容器部署时改写 VNC 目标；Compose 默认 `host.docker.internal`，仅对可经宿主机网关访问的监听有效，不能穿透宿主 `127.0.0.1` 监听 |
| `WVC_VIRSH_BIN` | `virsh` | virsh 路径 |
| `WVC_QEMU_IMG_BIN` | `qemu-img` | qemu-img 路径 |
| `WVC_QEMU_IO_BIN` | `qemu-io` | qemu-io 路径 |
| `WVC_QEMU_NBD_BIN` | `qemu-nbd` | qemu-nbd 路径 |
| `WVC_QEMU_STORAGE_DAEMON_BIN` | `qemu-storage-daemon` | QEMU 存储守护进程路径 |
| `WVC_QEMU_PR_HELPER_BIN` | `qemu-pr-helper` | SCSI 持久保留 helper 路径 |
| `WVC_QEMU_TRACE_STAP_BIN` | `qemu-trace-stap` | SystemTap 跟踪工具路径 |
| `WVC_QEMU_VMSR_HELPER_BIN` | `qemu-vmsr-helper` | 虚拟 RAPL MSR helper 路径 |
| `WVC_QEMU_VNC_BIN` | `qemu-vnc` | 可选独立 QEMU VNC 服务路径；多数发行版不提供该二进制，缺失时命令不可执行 |
| `WVC_SSH_BIN` | `ssh` | OpenSSH 客户端路径；`qemu+ssh` 控制台和远程命令执行共用 |
| `WVC_REMOTE_PATH` | `/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin` | `qemu+ssh` 目标执行工具时使用的固定 PATH；远程工具按规范命令名查找 |
| `WVC_VIRT_*_BIN` / `WVC_GUEST*_BIN` / `WVC_LIBGUESTFS_*_BIN` | 工具同名 | 54 个 virt/libguestfs 可执行文件路径；完整变量见 `.env.example` |
| `WVC_ALLOW_INSECURE_VNC` | `false` | 允许远程 `qemu+tcp/tls` 的明文 VNC；仅用于受保护网络 |
| `WVC_ALLOW_INSECURE_CONSOLE` | `false` | 允许浏览器通过普通 HTTP 页面初始化 noVNC；仅用于可信内网或 VPN |
| `WVC_LDAP_ENABLED` | `false` | 为 `true` 时用 OpenLDAP/Active Directory 密码登录；未设置时管理员可在「用户 / LDAP」保存仅限回环的目录地址 |
| `WVC_LDAP_URL` | 空 | 目录地址，例如 `ldaps://ldap.example.com:636`；环境变量会覆盖页面保存的配置 |
| `WVC_LDAP_BIND_DN` | 空 | 可选的服务绑定 DN；绑定口令用 `WVC_LDAP_BIND_PASSWORD`，不写入日志、不回显 |
| `WVC_LDAP_BASE_DN` | 空 | 搜索用户的基准 DN |
| `WVC_LDAP_USER_FILTER` | `(uid=%s)` | 用户搜索过滤器；`%s` 替换为登录名 |
| `WVC_LDAP_STARTTLS` | `false` | 在 `ldap://` 上启用 StartTLS |
| `WVC_LDAP_INSECURE_TLS` | `false` | 跳过目录证书校验；只用于明确接受该风险的私有实验环境 |
| `WVC_LDAP_TIMEOUT` | `5s` | 单次目录请求超时 |
| `WVC_WEBHOOK_URL` | 空 | 变更任务被接受和用户登录时发送 JSON；拒绝回环、私网、链路本地地址和带用户信息的 URL |
| `WVC_WEBHOOK_TOKEN` | 空 | 可选 Bearer；不写入投递记录。公网接收端应同时使用 HTTPS |
| `WVC_WEBHOOK_SECRET` | 空 | 可选 HMAC 密钥，32–512 个可打印 ASCII 字符；空则保持不签名 |
| `WVC_WEBHOOK_TIMEOUT` | `3s` | 单次投递超时；失败不回滚已经接受的面板操作 |

## 生产加固与运维

### 网络与访问控制

- 公网部署优先使用 TLS 反向代理，并设置 `WVC_ADDR=127.0.0.1:8080`、`WVC_PUBLISH_ADDR=127.0.0.1`、`WVC_SECURE_COOKIES=true`、`WVC_TRUST_PROXY=true`；`WVC_TRUSTED_PROXY_CIDRS` 只包含实际代理地址，不能使用 `0.0.0.0/0`。
- 无反向代理时，`WVC_ADDR=0.0.0.0:8080` 或 Compose 的 `WVC_PUBLISH_ADDR=0.0.0.0` 只能用于可信内网、VPN 或跳板机环境。HTTP 模式下密码、会话和控制台数据都没有传输加密。
- 只放行实际需要的端口。PostgreSQL `5432`（Compose 宿主映射为 `55433`）、libvirt socket 和 QEMU VNC 端口不应暴露到公网。
- 把 libvirt VNC `listen` 绑定到 `127.0.0.1` 并使用面板内的 noVNC 代理。虚拟机详情页和控制台页会提示监听所有接口、非回环地址或未设置 VNC 密码的配置。
- 高级命令中心等价于宿主机管理员权限，只授予可信管理员；泄露管理员账号等同于泄露宿主机控制权。

### 备份与恢复

生产环境必须同时备份 PostgreSQL、`master.key` 和面板 SSH 材料。`master.key` 缺失后，数据库中已保存的主机 URI 和任务载荷无法解密；只备份数据库不够。

原生部署示例：

```bash
umask 077
pg_dump -h 127.0.0.1 -p 5432 -U wvc -Fc -f "wvc-$(date +%F).dump" wvc
sudo install -m 0600 /var/lib/webvirtcloud-go/data/master.key /安全备份目录/master.key
sudo tar -C /var/lib/webvirtcloud-go -czf /安全备份目录/wvc-ssh.tar.gz .ssh
```

Compose 示例：

```bash
umask 077
docker compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB"' > "wvc-$(date +%F).dump"
docker compose exec -T app cat /app/data/master.key > master.key
chmod 600 master.key
tar -C deploy -czf wvc-ssh.tar.gz ssh
```

恢复时先停止应用，把同一时间点的数据库、主密钥和 SSH 材料一起放回，再修正所有权与权限，最后启动应用。自定义格式（`-Fc` / `--format=custom`）必须用 `pg_restore`，不能交给 `psql`。原生 PostgreSQL 恢复到已经存在的 `wvc` 库：`pg_restore --clean --if-exists -h 127.0.0.1 -p 5432 -U wvc -d wvc wvc-YYYY-MM-DD.dump`。在 PostgreSQL 15 及更早版本，超级用户恢复会让迁移表属于 `postgres`。PostgreSQL 16 起 `public` 模式属于 `pg_database_owner`，恢复到已有且属主为应用角色的库时，迁移表仍属于该角色。启动前确认：`SELECT pg_get_userbyid(relowner) FROM pg_class WHERE relname='schema_migrations';`。若不是应用角色，执行 `ALTER TABLE schema_migrations OWNER TO wvc`。属主不对时应用无法补 checksum 列，也无法记录之后的 migration，并拒绝启动。远程库替换 host/port。恢复前先在测试库演练。Compose 恢复示例：`docker compose exec -T db sh -c 'pg_restore --clean --if-exists -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < wvc-YYYY-MM-DD.dump`。

### 升级

升级前先备份数据库和主密钥。应用启动时会自动执行数据库 migration，不需要手工建表；不要跳过多个大版本后直接覆盖，先阅读对应版本的发布说明。

从引入任务串行化的旧版本升级时，迁移 `009_job_serialization_backfill.sql` 会为历史排队/运行中任务补齐资源锁。如果旧数据库里同一主机存在多个历史 `running` 任务，迁移会保留最早的一条，并把其余记录标记为失败，避免升级后绕过串行约束。升级前请先确认宿主机上的真实任务状态；升级窗口中应停止新的写操作。

原生部署：

```bash
make build
sudo install -o root -g root -m 0755 bin/wvc /usr/local/bin/wvc
sudo systemctl restart webvirtcloud-go
sudo journalctl -u webvirtcloud-go -n 100 --no-pager
```

Compose：

```bash
docker compose build --pull app
docker compose up -d
docker compose logs --tail=100 app
```

多副本部署应共享同一个 PostgreSQL、同一个 `master.key` 和一致的 SSH 材料，并尽量在同一维护窗口内完成所有实例升级，避免长期混跑不兼容版本。本机目标命令只作用于接收任务的实例；如果要使用本机 QEMU/virt 工具，建议固定到单一执行节点或共享相同的镜像/工具环境。远程 `qemu+ssh` 命令作用于主机配置指向的物理机，不受接收任务的副本影响。

### 运行维护

- 任务和审计按 `WVC_JOB_RETENTION`、`WVC_AUDIT_RETENTION` 自动清理；审计 checkpoint 会保留被清理区间的链锚点。
- `/metrics` 暴露 `wvc_audit_outbox_total`、`wvc_audit_outbox_due`、`wvc_audit_outbox_failed`；持续增长表示主审计链写入异常，应检查 PostgreSQL 和进程日志。
- 控制台令牌的防重放记录存储在 PostgreSQL 中，多副本部署不需要粘性会话；过期记录由周期维护自动清理。
- 确保 `/var/lib/libvirt/images` 或自定义 `WVC_IMAGE_DIR` 有足够空间。Compose 默认把命名卷 `wvc-tmp` 挂到 `TMPDIR=/var/tmp`，避免临时镜像写满 Docker 可写层；该卷仍会占用 Docker 数据盘，需用 `docker system df -v` 监控其容量并定期清理残留临时文件。大磁盘转换也可以按上文改用独立宿主机目录。
- libguestfs 有 `/dev/kvm` 时才使用 KVM 加速；没有时退回软件模拟。Compose 默认 `cap_drop: ALL`；`guestmount` 因默认 fork 且需要长期挂载，不在异步任务中开放。
- 首次登录后修改管理员密码并删除 `initial-admin-password-*.txt`。定期检查 `WVC_LOG_LEVEL=warn/error` 日志、登录限流触发情况和审计页面。

## 已知边界

- 当前是单组织角色模型，没有租户、项目或按 VM 的细粒度 ACL；同角色用户看到同一套主机资源。
- 主机级写任务锁按 Host ID 生效。同一台物理机不要重复登记成多个 Host，否则这些记录不会自动互斥；`virsh migrate` 等跨主机操作只锁定发起任务的主机，目标主机上的并发写任务需由运维避让或在维护窗口执行。
- 支持可选 OpenLDAP/Active Directory 登录和任务 Webhook。没有内建 SMTP、OAuth、备份调度器或计费。
- 目录登录和 Webhook 的变量、默认值与限制见上面的配置表；投递记录和重试见 [运维与备份](docs/OPERATIONS.md)。
- `qemu+ssh` 远程执行依赖目标物理机已安装对应工具、SSH 用户权限和 `WVC_REMOTE_PATH`；`qemu+tcp/tls` 主机没有 SSH 端点，无法执行独立 QEMU 工具。远程目标有 `setsid` 时，命令以独立进程组运行，超时、取消或 SSH 通道断开会清理整个进程组；目标机没有 `setsid` 时退化为清理直接子进程，自行创建新会话并逃逸的孙进程仍可能残留。
- Docker 镜像只包含 Debian 可提供的工具子集，命令目录比镜像实际安装的二进制更完整。Debian 未打包的 `qemu-vnc`、`virt-convert`、`virt-list-filesystems` 等工具会显示“缺失”；没有安装或未设置可用的 `WVC_*_BIN` 时不会伪装成可执行。
- `qemu-vmsr-helper` 依赖 Intel RAPL/powercap；宿主机没有相应驱动时，即使二进制存在也无法启动。
- Web 控制台代理 VNC（含 `qemu+ssh` 隧道）。只有 SPICE 时下载 `.vv` 给 remote-viewer；明文远程 SPICE 不生成文件。不内置 spice-html5：上游是 LGPL-3.0，不能并进 Apache-2.0 产物。网页只转发明文 SPICE 字节，不解码 QUIC 画面，也不代理 SPICE TLS。
- libvirt 仍是 VM 事实来源，平台不维护独立 VM 清单。
- 历史 legacy SHA-256 审计链无法自动升级为 HMAC；升级后只能保证新链和迁移后链的完整性。
- 库内 HMAC 链能发现中间记录被修改或删除，但拥有数据库写权限的攻击者若删除最新尾部记录，必须依靠外部 WORM 存储、时间戳服务或定期导出的链尾锚点才能发现。
- 控制台令牌位于 WebSocket/密码请求的 URL query 中；应用和示例 Nginx 不记录 query，但浏览器历史、调试工具或错误采集系统仍可能捕获短时令牌。令牌已绑定会话并一次性消费，仍应避免复制或长期保留控制台 URL。
- 取消 running 任务会请求终止整个进程组；如果命令在取消信号生效前已经正常退出，任务仍可能记录为成功。最终结果以任务详情、退出码和审计记录为准。
- `virsh start/create --console` 会持续附着到串口控制台，因此命令中心禁止以异步任务执行；启动虚拟机后请使用 Web VNC 控制台。
- `virt-rescue`、`virt-login-shell` 需要 TTY，`virt-p2v` 是物理机图形客户端，`guestmount` 会 fork 并等待卸载；这些入口保留目录说明但禁止异步提交。`virt-tail` 会持续跟随文件，只能依赖任务超时终止，并通常以超时状态结束。
- 直接运行 `qemu-system-x86_64` 会绕过 libvirt 的 VM 生命周期和资源管理，因此不提供任意命令行入口；虚拟机应通过 libvirt、`virt-install` 和命令中心的 QEMU 工具管理。

## 验证

```bash
make check
make test-race
make test-integration
make staticcheck
make gosec
make vuln
```

测试包含命令注入/连接覆盖校验、加密用途绑定与旧密文迁移、审计降级检测、控制台 WebSocket 代理/同源边界、登录限流和输入校验、CSRF、多物理机并行与同物理机串行、主机创建、VM 分组页面、异步 `virsh` 任务及角色越权。

noVNC 资源随仓库分发，核心库按 MPL 2.0 授权；完整许可证文本见 `internal/web/static/novnc/docs/`。

## License

本项目使用 [Apache License 2.0](LICENSE)。第三方组件、Go 依赖许可证和上游文档来源见 [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md)、[NOTICE](NOTICE) 和 `third_party/`；noVNC 仍按其 MPL-2.0 许可证分发。
