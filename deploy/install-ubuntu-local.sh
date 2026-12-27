#!/usr/bin/env bash
set -Eeuo pipefail

umask 077

CONFIG_DIR=/etc/webvirtcloud-go
ENV_FILE=${CONFIG_DIR}/env
PANEL_ADDR=${WVC_PANEL_ADDR:-0.0.0.0:8080}

installer_listen_endpoint() {
  local addr="${PANEL_ADDR}"
  if [[ -s ${ENV_FILE} ]]; then
    local configured
    configured=$(sed -n 's/^WVC_ADDR=//p' "${ENV_FILE}" | head -n 1 || true)
    configured=${configured%$'\r'}
    if [[ -n ${configured} ]]; then
      addr=${configured}
    fi
  fi
  local host port
  # Match net.SplitHostPort: one unbracketed host, or a bracketed IPv6 host,
  # then ":" and a port. Do not trim the value; Go does not trim it either.
  if [[ ${addr} == \[*\]:* ]]; then
    host=${addr#\[}
    host=${host%%\]:*}
    port=${addr#*\]:}
    if [[ ${addr} != "[${host}]:${port}" || ${host} == *']'* ]]; then
      echo "Listen address must be host:port, got ${addr}" >&2
      exit 1
    fi
  elif [[ ${addr} == *:* && ${addr} != *:*:* ]]; then
    host=${addr%:*}
    port=${addr##*:}
  else
    echo "Listen address must be host:port, got ${addr}" >&2
    exit 1
  fi
  # strconv.Atoi accepts leading zeros. A leading sign is not a listen port
  # the installer can probe, so only a decimal number is accepted.
  if [[ ! ${port} =~ ^[0-9]+$ ]] || ((10#${port} < 1 || 10#${port} > 65535)); then
    echo "Listen address must be host:port, got ${addr}" >&2
    exit 1
  fi
  # Go refuses hosts that contain spaces or path separators before it binds.
  if [[ ${host} == *[' \t/\\']* ]]; then
    echo "Listen address must be host:port, got ${addr}" >&2
    exit 1
  fi
  port=$((10#${port}))
  case ${host} in
    ""|0.0.0.0|::) host=127.0.0.1 ;;
  esac
  INSTALLER_PROBE_HOST=${host}
  INSTALLER_PROBE_PORT=${port}
  if [[ ${host} == *:* ]]; then
    INSTALLER_READY_URL="http://[${host}]:${port}/readyz"
  else
    INSTALLER_READY_URL="http://${host}:${port}/readyz"
  fi
}

if [[ ${1:-} == --ready-url ]]; then
  installer_listen_endpoint
  printf '%s %s\n' "${INSTALLER_READY_URL}" "${INSTALLER_PROBE_PORT}"
  exit 0
fi

installer_binary_identity() {
  local binary=$1
  if [[ ! -x ${binary} ]]; then
    echo "Built binary not found or not executable: ${binary}" >&2
    return 1
  fi
  if [[ ! -f ${binary} || -L ${binary} ]]; then
    echo "Built binary must be a regular executable: ${binary}" >&2
    return 1
  fi
  local identity
  if ! identity=$(timeout --signal=KILL 5s "${binary}" version 2>/dev/null); then
    echo "Built binary failed version check: ${binary}" >&2
    return 1
  fi
  if [[ ${identity} != wvc\ * ]]; then
    echo "Built binary failed version check: ${binary}" >&2
    return 1
  fi
}

installer_install_binary() {
  local source=$1
  local target=$2
  local backup_dir=$3
  installer_binary_identity "${source}"
  local replaced=false
  local backup=""
  if [[ -e ${target} || -L ${target} ]]; then
    install -d -m 0700 "${backup_dir}"
    backup=$(mktemp "${backup_dir}/wvc.previous.XXXXXX")
    # cp -a keeps mode, owner, and timestamps for an exact rollback.
    cp -a -- "${target}" "${backup}"
    replaced=true
  fi
  # Copy without changing ownership so an unprivileged upgrade rehearsal can
  # exercise the same replacement path. The service file remains root-owned
  # through the surrounding installer, which still runs as root.
  local staged
  staged=$(mktemp "${target}.new.XXXXXX")
  if ! cp -a -- "${source}" "${staged}"; then
    rm -f -- "${staged}"
    return 1
  fi
  chmod 0755 "${staged}"
  if ! mv -f -- "${staged}" "${target}"; then
    rm -f -- "${staged}"
    if [[ ${replaced} == true ]]; then
      cp -a -- "${backup}" "${target}"
    fi
    return 1
  fi
  INSTALLER_BINARY_REPLACED=${replaced}
  INSTALLER_BINARY_BACKUP=${backup}
}

installer_rollback_binary() {
  local target=$1
  local backup=$2
  local replaced=$3
  if [[ ${replaced} != true || -z ${backup} || ! -f ${backup} ]]; then
    echo "WebVirtCloud Go did not become ready and no previous binary can be restored." >&2
    return 1
  fi
  echo "Readiness failed; restoring the previous binary." >&2
  cp -a -- "${backup}" "${target}"
  ${INSTALLER_SYSTEMCTL:-systemctl} restart webvirtcloud-go
}

if [[ ${1:-} == --install-binary ]]; then
  if [[ $# -ne 4 ]]; then
    echo "usage: install-ubuntu-local.sh --install-binary SOURCE TARGET BACKUP_DIR" >&2
    exit 1
  fi
  installer_install_binary "$2" "$3" "$4"
  printf '%s %s\n' "${INSTALLER_BINARY_REPLACED}" "${INSTALLER_BINARY_BACKUP}"
  exit 0
fi

if [[ ${1:-} == --rollback-binary ]]; then
  if [[ $# -ne 4 ]]; then
    echo "usage: install-ubuntu-local.sh --rollback-binary TARGET BACKUP REPLACED" >&2
    exit 1
  fi
  installer_rollback_binary "$2" "$3" "$4"
  exit 0
fi

installer_uninstall() {
  local unit=${INSTALLER_UNIT_PATH:-/etc/systemd/system/webvirtcloud-go.service}
  local binary=${INSTALLER_BINARY_PATH:-/usr/local/bin/wvc}
  local unit_name=${INSTALLER_UNIT_NAME:-webvirtcloud-go}
  local config_dir=${INSTALLER_CONFIG_DIR:-/etc/webvirtcloud-go}
  local data_dir=${INSTALLER_DATA_DIR:-/var/lib/webvirtcloud-go}
  local backup_dir=${INSTALLER_BINARY_BACKUP_DIR:-/var/backups/webvirtcloud-go}
  local systemctl=${INSTALLER_SYSTEMCTL:-systemctl}
  "${systemctl}" disable --now "${unit_name}"
  "${systemctl}" daemon-reload
  rm -f -- "${unit}"
  rm -f -- "${binary}"
  echo "Removed systemd unit ${unit} and binary ${binary}."
  echo "Kept configuration: ${config_dir}"
  echo "Kept data directory: ${data_dir}"
  echo "Kept upgrade backups: ${backup_dir}"
  echo "Database, configuration, and VM disks were not deleted."
  echo "Remove them manually only after confirming they are no longer needed."
}

if [[ ${1:-} == --uninstall ]]; then
  installer_uninstall
  exit 0
fi


if [[ ${EUID} -ne 0 ]]; then
  echo "This installer must run as root." >&2
  exit 1
fi

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
PROJECT_DIR=${PROJECT_DIR:-$(cd "${SCRIPT_DIR}/.." && pwd)}
SOURCE_BINARY=${SOURCE_BINARY:-${PROJECT_DIR}/bin/wvc}
SERVICE_USER=wvc
SERVICE_DIR=/var/lib/webvirtcloud-go
DB_NAME=wvc
DB_USER=wvc
IMAGE_DIR=${WVC_IMAGE_DIR:-/var/lib/libvirt/images}
GRANT_IMAGE_ACCESS=${WVC_GRANT_IMAGE_ACCESS:-0}

# Readiness and the optional firewall rule follow the address the service
# actually keeps. A rerun preserves an existing env file, so that WVC_ADDR
# wins over a different WVC_PANEL_ADDR. Wildcard binds are probed on loopback.

if ! installer_binary_identity "${SOURCE_BINARY}"; then
  exit 1
fi

if [[ ! -f ${PROJECT_DIR}/deploy/wvc.service ]]; then
  echo "Service file not found under ${PROJECT_DIR}/deploy" >&2
  exit 1
fi

echo "[1/8] Installing PostgreSQL"
export DEBIAN_FRONTEND=noninteractive
apt-get update
packages=(ca-certificates curl openssl postgresql postgresql-client)
if [[ ${GRANT_IMAGE_ACCESS} == 1 ]]; then
  packages+=(acl)
fi
if [[ ${WVC_INSTALL_EXTENDED_TOOLS:-0} == 1 ]]; then
  packages+=(
    guestfs-tools libguestfs-tools virtinst virt-v2v virt-what virt-top
    libvirt-login-shell virt-p2v
  )
fi
apt-get install -y --no-install-recommends "${packages[@]}"
systemctl enable --now postgresql
systemctl enable --now libvirtd
systemctl is-active --quiet libvirtd

echo "[2/8] Creating service user and directories"
if ! id "${SERVICE_USER}" >/dev/null 2>&1; then
  useradd --system --user-group --groups libvirt \
    --create-home --home-dir "${SERVICE_DIR}" \
    --shell /usr/sbin/nologin "${SERVICE_USER}"
else
  usermod -aG libvirt "${SERVICE_USER}"
fi

install -d -o "${SERVICE_USER}" -g "${SERVICE_USER}" -m 0750 "${SERVICE_DIR}"
install -d -o "${SERVICE_USER}" -g "${SERVICE_USER}" -m 0700 \
  "${SERVICE_DIR}/data" "${SERVICE_DIR}/.ssh" "${SERVICE_DIR}/tmp"
install -d -o root -g "${SERVICE_USER}" -m 0750 "${CONFIG_DIR}"
if [[ ${GRANT_IMAGE_ACCESS} == 1 ]]; then
  if [[ ! -d ${IMAGE_DIR} ]]; then
    echo "WVC_GRANT_IMAGE_ACCESS=1 requires an existing image directory: ${IMAGE_DIR}" >&2
    exit 1
  fi
  setfacl -R -m "u:${SERVICE_USER}:rwX" "${IMAGE_DIR}"
  setfacl -d -m "u:${SERVICE_USER}:rwx" "${IMAGE_DIR}"
  echo "Granted reviewed ACL access to ${SERVICE_USER} for ${IMAGE_DIR}"
fi

echo "[3/8] Preparing PostgreSQL database"
if [[ ! -s ${ENV_FILE} ]]; then
  DB_PASSWORD=$(openssl rand -hex 24)
  if [[ $(runuser -u postgres -- psql -tAc \
    "SELECT 1 FROM pg_roles WHERE rolname='${DB_USER}'") == "1" ]]; then
    runuser -u postgres -- psql -v ON_ERROR_STOP=1 -c \
      "ALTER ROLE ${DB_USER} WITH LOGIN PASSWORD '${DB_PASSWORD}';"
  else
    runuser -u postgres -- psql -v ON_ERROR_STOP=1 -c \
      "CREATE ROLE ${DB_USER} WITH LOGIN PASSWORD '${DB_PASSWORD}';"
  fi

  if [[ $(runuser -u postgres -- psql -tAc \
    "SELECT 1 FROM pg_database WHERE datname='${DB_NAME}'") != "1" ]]; then
    runuser -u postgres -- createdb --owner="${DB_USER}" "${DB_NAME}"
  fi

  {
    printf '%s\n' \
      "WVC_ADDR=${PANEL_ADDR}" \
      "WVC_DATABASE_URL=postgres://${DB_USER}:${DB_PASSWORD}@127.0.0.1:5432/${DB_NAME}?sslmode=disable" \
      "WVC_MASTER_KEY_FILE=${SERVICE_DIR}/data/master.key" \
      "WVC_LOCAL_IMAGE_DIR=${IMAGE_DIR}" \
      "WVC_ADMIN_USERNAME=admin" \
      "WVC_ADMIN_PASSWORD=" \
      "WVC_WORKERS=2" \
      "WVC_SECURE_COOKIES=false" \
      "WVC_TRUST_PROXY=false" \
      "WVC_LOG_LEVEL=info" \
      "WVC_LOG_FORMAT=text" \
      "WVC_ALLOW_INSECURE_VNC=false"
  } >"${ENV_FILE}"
  chown root:"${SERVICE_USER}" "${ENV_FILE}"
  chmod 0640 "${ENV_FILE}"
  unset DB_PASSWORD
else
  echo "Keeping existing ${ENV_FILE}"
fi

echo "[4/8] Installing application and systemd unit"
INSTALLER_BINARY_BACKUP_DIR=${INSTALLER_BINARY_BACKUP_DIR:-/var/backups/webvirtcloud-go}
installer_install_binary "${SOURCE_BINARY}" /usr/local/bin/wvc "${INSTALLER_BINARY_BACKUP_DIR}"
install -o root -g root -m 0644 \
  "${PROJECT_DIR}/deploy/wvc.service" \
  /etc/systemd/system/webvirtcloud-go.service
install -d -o root -g root -m 0755 /etc/polkit-1/rules.d
install -o root -g root -m 0644 \
  "${PROJECT_DIR}/deploy/60-webvirtcloud-go.rules" \
  /etc/polkit-1/rules.d/60-webvirtcloud-go.rules
systemctl daemon-reload
systemctl restart polkit

echo "[5/8] Starting WebVirtCloud Go"
systemctl enable webvirtcloud-go
systemctl restart webvirtcloud-go

echo "[6/8] Waiting for readiness"
installer_listen_endpoint
ready=false
for _ in $(seq 1 90); do
  if curl -fsS --max-time 3 "${INSTALLER_READY_URL}" >/dev/null 2>&1; then
    ready=true
    break
  fi
  if ! systemctl is-active --quiet webvirtcloud-go; then
    break
  fi
  sleep 1
done

if [[ ${ready} != true ]]; then
  systemctl status webvirtcloud-go --no-pager || true
  journalctl -u webvirtcloud-go -n 100 --no-pager || true
  if ! installer_rollback_binary /usr/local/bin/wvc "${INSTALLER_BINARY_BACKUP}" "${INSTALLER_BINARY_REPLACED}"; then
    echo "WebVirtCloud Go did not become ready." >&2
    exit 1
  fi
  rollback_ready=false
  for _ in $(seq 1 90); do
    if curl -fsS --max-time 3 "${INSTALLER_READY_URL}" >/dev/null 2>&1; then
      rollback_ready=true
      break
    fi
    if ! systemctl is-active --quiet webvirtcloud-go; then
      break
    fi
    sleep 1
  done
  if [[ ${rollback_ready} != true ]]; then
    echo "WebVirtCloud Go did not become ready after restoring the previous binary." >&2
    exit 1
  fi
  echo "WebVirtCloud Go did not become ready; the previous binary was restored." >&2
  exit 1
fi

echo "[7/8] Verifying libvirt access as the service user"
runuser -u "${SERVICE_USER}" -- virsh -c qemu:///system list --all

echo "[8/8] Network summary"
if systemctl is-active --quiet ufw 2>/dev/null; then
  IFS=',' read -r -a allow_cidrs <<<"${WVC_UFW_ALLOW_CIDRS:-}"
  for cidr in "${allow_cidrs[@]}"; do
    cidr=${cidr//[[:space:]]/}
    if [[ -n ${cidr} ]]; then
      ufw allow from "${cidr}" to any port "${INSTALLER_PROBE_PORT}" proto tcp
    fi
  done
  ufw status
else
  echo "UFW is not active; no firewall changes made."
fi

systemctl --no-pager --full status webvirtcloud-go | sed -n '1,20p'
curl -fsS "${INSTALLER_READY_URL}"
echo
lan_ip=$(hostname -I | awk '{print $1}')
tailscale_ip=$(ip -4 -brief address show dev tailscale0 2>/dev/null |
  awk 'NR == 1 {split($3, parts, "/"); print parts[1]}')
echo "Panel URL (LAN): http://${lan_ip}:${INSTALLER_PROBE_PORT}"
if [[ -n ${tailscale_ip} ]]; then
  echo "Panel URL (Tailscale): http://${tailscale_ip}:${INSTALLER_PROBE_PORT}"
fi

initial_password_file=$(find "${SERVICE_DIR}/data" -maxdepth 1 \
  -name 'initial-admin-password-*.txt' -print -quit)
if [[ -n ${initial_password_file} ]]; then
  echo "Initial admin password file: ${initial_password_file}"
  echo "Read it locally with: sudo cat ${initial_password_file}"
  echo "The password is intentionally not printed here so installer logs do not capture it."
else
  echo "No one-time admin password file is present."
fi
