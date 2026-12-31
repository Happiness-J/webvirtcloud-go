# Changelog

All notable changes to this project will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases use [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Changed

- The signed-in top bar keeps a job indicator. It opens a drawer of recent jobs in the same scope as the jobs page, and the virtual-machine detail header stays visible with its section tabs.

- Data tables use a compact 36px row or a comfortable 44px row. The choice is kept in the browser and applied before the first paint. Viewports at 720px and below stay at least 44px tall.

- The panel uses local Inter and JetBrains Mono at a 13px base. Counts, tables, and resource figures use tabular figures. Chinese text still falls back to the CJK stack.
- The signed-in panel uses one type scale, quieter borders, and the same surfaces on every page. Mobile keeps a four-item bar. Counts still roll in, and motion stays off when reduced motion is requested.

- The signed-in panel uses a sidebar shell, warmer paper surfaces, and clearer type, cards, and status pills. Dashboard counts still roll in, and motion stays off when reduced motion is requested.

### Fixed

- The login button is at least 44px tall, so it can be tapped at a 390px viewport. Other buttons stay the same height.

- A help tip near the top of the page opens below the control, or stays inside the viewport, instead of being clipped above the window. Motion and reduced-motion behavior are unchanged.
- Saving a directory address while directory login is off rejects an invalid address with the same error as an enabled directory. An empty directory configuration can still be saved, and the submitted address is not cleared.

- Deleting a virtual network that is already gone returns 404. The panel checks the host network list before queueing the delete, so a second delete does not become a failed job. A network that is still defined is unchanged.

- A personal API token created from the account page can read the host list, and the same token is rejected after it is revoked. A wrong bearer token is also rejected. The stored credential remains a hash, and the token value is not written into the API response.


- A volume list shows the format stored in the volume definition. A raw volume named disk.qcow2 was labeled QCOW2 because the page guessed from the file name. The size is unchanged, and a volume without a stored format still uses the file name.

- A virtual network cannot reuse an existing IPv4 subnet. An overlapping address is rejected before the definition is written. A bridge without an address and a non-overlapping private subnet are unchanged.

- A webhook retry signs the same body with a new timestamp. The second and third attempts used the original `X-WVC-Timestamp`, so a receiver that rejects a stale signature dropped a delivery the panel still retried. The first attempt is unchanged.

- A Chinese disk report keeps its capacity. virsh domblkinfo prints 容量, and that field now matches Capacity. Growing a live disk and the disk page can read the current size. An English report is unchanged.

- A Chinese host report keeps its CPU count, memory size, and CPU idle percent. virsh nodeinfo prints 内存大小 and nodecpustats prints 闲置, and those fields now match Memory size and idle. The operations page can show host memory and CPU use. An English report is unchanged.

- Moving a volume between pools no longer leaves the export in the source pool. After the import, the panel deletes the staging volume. A later pool refresh does not keep that copy.

- A Chinese virtual network report is read as active. virsh net-info prints 活跃：是, and that field now matches the English Active value. Attaching a NIC can see the network. An inactive network stays inactive, and an English report is unchanged.

- A Chinese host CPU sample keeps its idle percent. virsh nodecpustats prints 闲置： instead of idle, and that field now matches the English idle value. Host health and placement can read the CPU percent. An English sample is unchanged.

- A Chinese volume report keeps its size. virsh vol-info prints 容量： and 分配： with a fullwidth colon, and those fields now match Capacity and Allocation. The storage page can show the volume capacity. An English report is unchanged.

- A Chinese storage pool report is read as an active pool with free space. virsh pool-info prints 状态：运行 and 可用, and those fields now match the English State and Available values. Creating, growing, or moving a volume can see the pool. An English report is unchanged.

- Deleting a parent incremental checkpoint is allowed while a child still names it. libvirt removes that checkpoint and reparents the child instead of rejecting the delete. The child and its disk bitmap stay. A shut-off guest is still refused.

- A Chinese storage volume list no longer splits the path. The header 名称 and 路径 are separate columns, so the volume name and its full path stay intact. English tables with an internal space, such as Creation Time, are unchanged.

- A clone or rename no longer treats a free name as unavailable when libvirt is localized. `dominfo` reports a missing guest as 无法获得域, and that message is now the same not-found result as the English text. A connection failure is unchanged.

- A memory alert must name one virtual machine. A blank name is not a host memory percent, and storing it applied one firing flag to every guest. Host CPU alerts still use the empty name.

- A host health check no longer accepts xen, vmx, or the libvirt test driver. virt-host-validate rejects those names before it checks the host, so the job is refused instead of being queued as a failed check. qemu, lxc, bhyve, and ch still run.

- A viewer API token cannot keep the desktop role. Viewer and desktop share a rank, so the old comparison left start and shutdown on a viewer bearer token. The token now stays a viewer. An operator or admin token still cannot mint desktop, and a real desktop token is unchanged.

- Hot-adding a virtio disk names its image format. A qcow2 or raw volume is attached with `--subdriver`, so the guest sees the filesystem instead of the container file. A path without a known disk extension is refused before a job is queued. USB block devices are unchanged.

- Creating or deleting an incremental checkpoint is refused while the virtual machine is shut off. libvirt cannot change a checkpoint bitmap on an inactive domain, so the panel no longer queues a job that would fail and leave the disk unchanged. A running or paused guest is unchanged.

- An IP pool cannot use an IPv4 link-local prefix. `169.254.0.0/16` and `169.254.0.0/31` are rejected before the pool is stored. A usable private prefix is unchanged.

## [0.4.77] - 2026-12-29

### Fixed

- Job queue sections no longer sit on one line: 「启动仍失败」 and 「最近失败归类」 each start on their own row. Virtual-machine status pills wrap inside the cell instead of running off in a single line.

- Account pages underline the signed-in username, and a virtual network in the `active` state shows 运行中 instead of the English word.

- On a narrow screen the top navigation wraps, so 审计, Webhook, 用户 / LDAP, and OpenAPI stay visible instead of sitting in a hidden horizontal scroll. Tables inside a panel scroll within that panel instead of clipping at the right edge.

- Deleting a shut-off virtual machine passes `--nvram`, so a UEFI domain is not left defined with the error `cannot undefine domain with nvram`. Disks stay unless storage removal was explicitly confirmed. A domain without NVRAM still uses the same confirmed delete.

- The top navigation underlines only the current page. 审计 is active on `/audit`, and Webhook is active on `/webhooks`.

## [0.4.76] - 2026-12-28

### Fixed

- An IP pool cannot use a deprecated IPv6 site-local prefix. `fec0::/10` and `fec0::/127` are rejected before the pool is stored. A usable global prefix is unchanged.

## [0.4.75] - 2026-12-28

### Fixed

- A static cloud-init address, gateway, or DNS address cannot use an IPv6 documentation address. `2001:db8::10/64`, `2001:db8::1`, and `2001:db8::53` are rejected before the seed is written. A usable global address is unchanged.

## [0.4.74] - 2026-12-28

### Fixed

- An IP pool cannot use an IPv6 documentation prefix. `2001:db8::/32` and `2001:db8::/127` are rejected before the pool is stored. A usable global prefix is unchanged.

## [0.4.73] - 2026-12-28

### Fixed

- An IP pool no longer allocates the IPv6 subnet-router anycast. `2001:db8::/127` hands out `2001:db8::1`, and a `/128` still uses its only address. An IPv4 pool is unchanged.

## [0.4.72] - 2026-12-28

### Fixed

- An IP pool cannot use an unspecified or loopback prefix. `0.0.0.0/8`, `127.0.0.0/8`, `::/128`, and `::1/128` are rejected before the pool is stored. A usable private prefix is unchanged.

## [0.4.71] - 2026-12-28

### Fixed

- An IP pool cannot use an IPv6 multicast or link-local prefix. `ff00::/8` and `fe80::/10` are rejected before the pool is stored. A usable global prefix is unchanged.

## [0.4.70] - 2026-12-28

### Fixed

- An IP pool cannot use a reserved IPv4 prefix. `240.0.0.0/8` and `255.255.255.0/24` are rejected before the pool is stored. A usable private prefix is unchanged.

## [0.4.69] - 2026-12-28

### Fixed

- A static cloud-init address, gateway, or DNS address cannot use a reserved IPv4 address. `240.0.0.10/8`, `240.1.1.1`, and `240.0.0.1` are rejected before the seed is written. A usable private address is unchanged.

## [0.4.68] - 2026-12-28

### Fixed

- A virtual network cannot use a multicast IPv4 network address. `224.0.0.0/4` and `239.0.0.0/8` are rejected before the definition is written. A usable private network address is unchanged.

## [0.4.67] - 2026-12-28

### Fixed

- A virtual network cannot use a reserved IPv4 network address. `240.0.0.0/8` and `255.0.0.0/8` are rejected before the definition is written. A usable private network address is unchanged.

## [0.4.66] - 2026-12-28

### Fixed

- A virtual network cannot use a link-local network address. `169.254.0.0/16` is rejected before the definition is written. A usable private network address is unchanged.

## [0.4.65] - 2026-12-28

### Fixed

- A static cloud-init DNS address cannot be the limited broadcast. `255.255.255.255` is rejected before the seed is written. A usable resolver address is unchanged.

## [0.4.64] - 2026-12-28

### Fixed

- A static cloud-init gateway cannot be multicast. `239.1.1.1` and `ff00::1` are rejected before the seed is written. A different host on that prefix is unchanged.

## [0.4.63] - 2026-12-28

### Fixed

- A static cloud-init guest address cannot be multicast. `239.1.1.10/8` and `ff00::10/8` are rejected before the seed is written. A global or private host address is unchanged.

## [0.4.62] - 2026-12-28

### Fixed

- A static cloud-init gateway cannot be loopback, unspecified, or link-local. `127.0.0.1`, `::`, `169.254.1.1`, and `224.0.0.1` are rejected before the seed is written. A different host on that prefix is unchanged.

## [0.4.61] - 2026-12-28

### Fixed

- A static cloud-init guest address cannot be unspecified or link-local. `0.0.0.0/8`, `::/128`, `169.254.1.10/16`, and `fe80::10/64` are rejected before the seed is written. A global or private host address is unchanged.

## [0.4.60] - 2026-12-28

### Fixed

- A virtual network cannot use the limited broadcast network address. `255.255.255.0/24` is rejected before the definition is written. A usable private network address is unchanged.

## [0.4.59] - 2026-12-28

### Fixed

- A static cloud-init guest address cannot be loopback. `127.0.0.10/8` and `::1/128` are rejected before the seed is written. A host address outside loopback is unchanged.

## [0.4.58] - 2026-12-28

### Fixed

- A static cloud-init guest address cannot be an IPv4-mapped IPv6 address. `::ffff:192.0.2.10/128` is rejected before the seed is written. A native IPv4 or IPv6 host address is unchanged.

## [0.4.57] - 2026-12-28

### Fixed

- A static cloud-init DNS address cannot be an IPv4-mapped IPv6 address. `::ffff:192.0.2.53` is rejected before the seed is written. A native IPv6 resolver is unchanged.

## [0.4.56] - 2026-12-28

### Fixed

- A DHCP range or static lease on a prefix wider than /24 cannot use the broadcast address. The last-address walk wrapped and treated that address as a host. A host inside the prefix is unchanged.

## [0.4.55] - 2026-12-28

### Fixed

- A static cloud-init DNS address cannot be loopback. `127.0.0.1` and `::1` are rejected before the seed is written. A different resolver on the same address family is unchanged.

## [0.4.54] - 2026-12-28

### Fixed

- A static cloud-init DNS address cannot be the guest network or broadcast address. Both are rejected before the seed is written. Both hosts on a point-to-point prefix stay valid.

## [0.4.53] - 2026-12-28

### Fixed

- A static cloud-init DNS address cannot be the guest address or a link-local address. Both are rejected before the seed is written. A different resolver on the same address family is unchanged.

## [0.4.52] - 2026-12-28

### Fixed

- A static cloud-init gateway cannot be the guest address itself. The default route would point at the interface and is rejected before the seed is written. A different host on that prefix is unchanged.

## [0.4.51] - 2026-12-28

### Fixed

- A static cloud-init DNS address must be a usable resolver on the same address family as the guest. An unspecified, multicast, or broadcast address is rejected, as is an IPv4 resolver on an IPv6 guest. A resolver on the same family is unchanged.

## [0.4.50] - 2026-12-28

### Fixed

- A static cloud-init address or gateway on a /31 or /127 prefix is a usable host. Both addresses on that point-to-point prefix are accepted. A network or broadcast address on a wider prefix is still rejected.

## [0.4.49] - 2026-12-28

### Fixed

- A static cloud-init address cannot be the last address of an IPv6 prefix shorter than /96. The host-bit walk used to wrap and accept that address. A host address on that prefix is unchanged.

## [0.4.48] - 2026-12-28

### Fixed

- A static cloud-init address cannot be the network address or the last address of its prefix. Both are rejected before the seed is written. A host address on that prefix is unchanged.

## [0.4.47] - 2026-12-28

### Fixed

- A static cloud-init IPv6 gateway cannot be the last address of the guest prefix. Prefixes of /96 and shorter used to wrap the address walk and accept that address. An address inside the prefix is unchanged.

- A static cloud-init gateway cannot be the subnet broadcast address. The last address of the guest prefix is rejected before the seed is written, the same as a gateway outside the subnet. A host address on that subnet is unchanged.

- A static cloud-init gateway must be a host on the guest address subnet. A gateway on another network, or the subnet's network address, is rejected before the seed is written. An address and gateway on the same subnet are unchanged.

- Host memory whose buffers and cache sum above the total is not published and is not stored as idle. The operations page already omits that sample. Prometheus and placement now do the same, while a reading that fits the total is unchanged.

- A static DHCP lease cannot use the virtual network gateway. The address is rejected before the update is queued, together with the network and broadcast addresses. An address inside the subnet can still be reserved.

- The virtual-machine history chart keeps a measured CPU of zero, including after a sample that itself has no CPU time. The first sample stores no CPU percent, and a later idle interval stores 0%. A counter that moves backwards is not drawn as idle. Existing stored zeroes were the unmeasured first sample, so they are cleared.

- A host probe whose CPU or memory command fails keeps the last measured load. The failed command is not stored as 0% and is not added to capacity history, so placement does not treat the host as idle. A real idle reading of zero is still recorded.

- The virtual-machine history chart keeps a measured CPU of zero. An idle guest is drawn at 0% instead of being omitted as a missing sample. The first sample, which has no previous CPU time, stays empty.

- Creating a checkpoint by hand no longer applies scheduled retention. A manual checkpoint uses the same job kind as the system schedule, so kind alone is not enough. Only the system backup job, and only a name it generated, may delete older checkpoints.

- A host probe with no CPU idle reading, or no usable memory total, keeps the last measured load. The missing sample is not stored as 0% and is not added to capacity history, so placement does not treat the host as idle. A real idle reading of zero is still recorded.
- Creating a snapshot by hand no longer applies scheduled retention. Only the system schedule job, and only a name it generated, may delete older automatic snapshots. A manual snapshot whose name looks like an automatic one does not list or delete anything.
- A scheduled virtual-machine snapshot is named from its recorded due time and deduped on that instant. A late worker tick or a second tick in the same second does not create another snapshot, and a retry after the job was queued stays the same job.
- Scheduled snapshot retention deletes only older automatic snapshots, children before parents. A manual snapshot is not counted and is not deleted. If an old automatic snapshot cannot be removed, the snapshot that was just created still succeeds.

## [0.4.46] - 2026-12-28

### Fixed

- Prometheus host memory matches the operations page. Available memory is free plus buffers and cache, and used memory is what remains. A sample whose free memory is above the total, or that has no total, omits the series instead of scraping free memory as the only available reading.

## [0.4.45] - 2026-12-28

### Fixed

- Prometheus host CPU is 100 minus reported idle, matching the operations page and host alerts. The libvirt usage field, which also folds in iowait and guest time, is not published. A sample without idle omits the series instead of scraping zero.

## [0.4.44] - 2026-12-28

### Security

- The guest detail page no longer shows logged-in guest account names. The guest-agent probe requests only OS, timezone, hostname, and load, account lines are dropped if a future probe returns them, and a failed probe shows a fixed message instead of the raw agent error, which can repeat a guest path or account.

## [0.4.43] - 2026-12-28

### Fixed

- LDAP dials use the configured timeout instead of the client library default, and login refuses an empty service account instead of falling through to an anonymous bind. A failed StartTLS closes the connection.
- Migration prechecks only treat network disks and registered shared block paths as shared storage. A typed target must match one enabled, reachable host that is not in maintenance, and batch migration uses the same disk and host checks as a single virtual machine.
- Backup schedules advance from the recorded due time. A late tick does not skip the interval or shift the local hour, the due instant is reused for checkpoint naming and dedupe, and a disabled policy is not moved.
- A failed audit outbox row stays leased for the backoff interval. The first failure is not due again in one second, so another replica cannot claim it during the in-flight attempt.

## [0.4.42] - 2026-12-28

### Security

- The doctor reports a master key that is a symlink or group-readable instead of following a safe target.
- Cloud-init SSH public keys must use the OpenSSH base64 alphabet. A key that only contains a base64 character, including `!` or a comment with spaces, is rejected before it is written into the seed.
- A scoped API token that cannot see a host gets 404 for VM and snapshot reads, the same as a missing host. A lookup failure stays 500.
- An alert that is already firing is remembered across a process restart, including after a VM rename, so a still-breached threshold is not sent again. A sensitive job omits command error text from its failure webhook.

### Changed

- GitHub Actions are pinned to the current Dependabot major versions.

## [0.4.41] - 2026-12-28

### Fixed

- Console listeners written as bracketed IPv6 loopback or wildcard addresses are classified as local.
- Image uploads accept a body up to the declared size limit.
- A cancelled job stays queued, and a job timeout stays classified as a timeout.
- Disabling an account revokes its API tokens.
- A host health sample with a non-finite load is rejected before placement.
- Batch delete includes crashed virtual machines.
- Restoring a snapshot that does not exist is rejected.
- Duplicate or unsafe IP pool names are rejected.
- Creating a volume rejects a duplicate name or a capacity above the limit.

## [0.4.40] - 2026-12-28

### Security

- Webhook delivery logs no longer keep transport error text that can repeat a URL or credential.
- A TOTP code cannot be reused, and disabling TOTP ends the account's sessions.
- An audit export is size-limited and does not include sensitive detail fields.

### Fixed

- Sessions idle for 24 hours are removed in one statement.
- An installer upgrade is replaced atomically and rolls back if the new binary fails. Uninstall keeps application data.

## [0.4.39] - 2026-12-27

### Fixed

- A VM schedule advances from its recorded due time, so a late worker tick does not skip the interval or run twice in the same second. A failed enqueue stays due, and a disabled schedule is not moved.

## [0.4.38] - 2026-12-27

### Security

- Job labels and saved task output no longer keep guest or libvirt passwords. A password argument is replaced before it is queued, and the same value is removed from command output.
- A rejected libvirt URI no longer repeats a query parameter name or value in the validation error.

## [0.4.37] - 2026-12-27

### Fixed

- Batch delete, snapshot delete, and backup create or delete check every selected VM before queueing. A missing grant, empty selection, more than 50 VMs, a protected VM, a missing or duplicate recovery point, or a recovery point that still has children cancels the whole batch. A failure after some jobs are queued names how many were submitted and says those jobs are not rolled back.
- Batch live migration rejects a target that is not qemu+ssh or qemu+tls before a job is queued. The failure uses the same explanation as the single-VM migration form.

## [0.4.36] - 2026-12-27

### Fixed

- Checkpoint times printed by virsh without a timezone are read as local time. A time that already includes an offset keeps that offset, so backup age is not shifted across time zones or daylight-saving boundaries.

## [0.4.35] - 2026-12-27

### Fixed

- An operator can act only on hosts granted to that account. A host outside the grant is refused before a job is queued.
- Canceling a job requires the operator role. A viewer no longer gets a cancel control, and the jobs list still supplies the viewer CSRF token.
- Desktop views list only virtual machines assigned to the account.
- A resource alert is sent when a threshold is crossed and when it recovers, not on every sample while it stays breached.
- Saving a qemu+ssh host checks the known_hosts file and private key before the host is stored. A path that is unsafe is refused without reading it.
- The job list keeps a stable order when two jobs share a timestamp.
- Deleting a snapshot keeps its parent link. A parent line that starts with a dash is not treated as an option, and a running external snapshot revert stays refused.
- A VM template refuses cloud-init user data that is not a safe field set.
- Importing VM XML refuses an unsafe definition. Export writes only inside the chosen directory, and the exported file is owner-only. Secrets are not copied into the export.
- Device edits use a bounded timeout and do not share host state with another edit.
- The OpenAPI document version is 0.4.35, matching this release.

## [0.4.34] - 2026-12-27

### Security

- GitHub Actions are pinned to commit SHAs, and the Go and Debian container base images are pinned by digest.

### Fixed

- The configuration table lists the directory login and webhook variables the service already reads. Defaults match `.env.example` and `internal/config`.
- A disabled directory account is refused before the directory bind. It no longer falls through to local password checks, and its assigned role stays unchanged.
- Login lockouts stay anchored to the start of the attempt window. A denied retry no longer refreshes the window and keeps an exhausted account or address locked past the configured time.
- A serial console login drops the console token from the post-login destination, matching VNC and SPICE.
- Uploading a library image refuses a name that already exists. The existing file is not replaced.
- An unreachable host's health failure count stays inside the recorded range. A long outage cannot overflow the next probe.
- Job recovery audits omit labels that carry command arguments. A sensitive virt-clone or similar label is not copied into plaintext audit detail.
- Scheduled checkpoint pruning refuses a checkpoint name that would become an extra flag or path. It uses the same operand policy as queued jobs.
- The empty dashboard no longer offers the first-run setup link to a viewer. That page is admin-only, and the admin empty state still links to it.
- Isolated schema migration and backup restore tests cover empty init, old-schema upgrade, failed migration rollback, and logical restore inside a disposable database. Restore copies child tables after their parents.
- Production dependency license texts match the modules linked by `go.mod`.
- The OpenAPI document version is 0.4.34, matching this release.

## [0.4.33] - 2026-12-27

### Fixed

- A webhook URL that points at loopback, a private or link-local address, or includes user info is refused at startup. Bearer tokens and HMAC secrets are not sent there.
- A virtual network that already exists is refused before it is defined again.
- A storage volume name is checked before the pool is scanned. An invalid name, and a name that already exists, is refused before a job is queued.
- A batch VM action stops when a selected guest is not assigned to the account. The batch is not queued.
- Changing an account password revokes that account's API tokens.
- TLS-only graphics stay off the plain console port.
- A batch snapshot is refused when a selected VM is not assigned to the account.
- A volume move that would stage beside the filesystem root is refused.
- A batch snapshot reuses one name for every selected VM. A name that already exists on any of them, including the default name `batch`, is refused before a job is queued. If a snapshot list cannot be read, the batch is not submitted.
- A CPU or NUMA placement value must be numbers or ranges joined by commas. A trailing dash, an empty item, or an oversized number is refused before a job is queued.
- Turning autostart off through the API requires confirmation, matching the VM detail button. The OpenAPI description and API docs now say so.
- First-run setup explains when the default storage pool is skipped.
- Checkpoint retention keeps a parent that a retained child still needs.
- A disk path that contains `..` still counts as volume use after it is cleaned. Deleting that volume is refused while a guest or snapshot names it.
- A VM stuck between power states can be destroyed from the panel, and the API accepts force-off for those states.
- After login, an audit date that is not `YYYY-MM-DD` is dropped. The audit page opens instead of showing its date error.
- A long guest-agent reply is cut on a character boundary. A multibyte character is no longer split in the VM detail page.
- The installer accepts the same listen ports Go can bind.
- A backup target address that includes credentials is refused.
- The default DHCP range stays off the gateway on a small network.
- Batch live migration asks for the same confirmation the handler already requires.
- An unknown `/api/v1` path returns the JSON not-found error. It no longer renders the HTML page used by the panel.
- A failed clone job links to the new VM name. The link no longer opens the source VM, and it still does not rerun the clone.
- A backup policy outside the allowed range is refused.
- Deleting a volume named by both pool and volume is refused while it is in use, including a directory disk.
- Renaming a VM that is not shut off is refused.
- After login, the VM create page stays open when that was the requested page.
- A finished job no longer shows an elapsed time after polling ends.
- Console and SPICE insecure-context hints, and the monitoring scrape example, use the port the panel is actually listening on.
- Deleting a checkpoint that still has children is refused.
- A recovered host no longer outranks a lower placement rank.
- The OpenAPI document version is 0.4.33, matching this release.

## [0.4.32] - 2026-12-26

### Changed

- The panel uses the same cold paper, square corners, and cinnabar action as the public page, and follows the light or dark theme.

### Fixed

- The local installer summary uses the port it just probed. A panel that listens on another port is no longer announced as port 8080.
- The installer readiness probe uses the configured listen port. A rerun that keeps another port is no longer checked, or firewalled, as port 8080.
- An internal snapshot name cannot contain a path or look like a flag. External snapshots already refused those names.
- A relative qcow2 backing file still counts as volume use. A resolved path that contains `..` is no longer dropped from the check.
- Batch reboot no longer accepts a paused VM. `virsh reboot` reports success and leaves the domain paused, so the batch is refused before a job is queued. Resume it first. Running VMs can still reboot together.
- After login, a destination that is not a readable page is dropped. The browser stays on a page it can open.
- A webhook that has used every retry is recorded as failed. It is no longer left looking active.
- Renaming a VM onto a name that already exists is refused before platform rows move. The other VM keeps its backup, access, and schedule records.
- A directory storage pool rooted at `/` is refused before it is defined. That target would let volume creation write anywhere the host connection can.
- Batch shutdown no longer accepts a paused VM. `virsh shutdown` reports that the domain is not running and leaves it paused, so the batch is refused before a job is queued. Resume it first. Running VMs can still shut down together.
- The OpenAPI document version is 0.4.32, matching this release.

## [0.4.31] - 2026-12-26

### Fixed

- A failed job explains a Chinese libvirt message that the VM is not running, is already running, or its guest agent did not respond. The raw message is no longer left as the only note.
- A disk or network counter that resets is labeled, and its rate is not calculated across the reset.
- Demoting an API token revokes it, and a failed webhook delivery remains available for retry.
- A static DHCP lease failure explains a missing network, an address outside the subnet, or a name that is already leased.
- Batch live migration is refused while a VM is shut off or still shutting down. The queued command is always `virsh migrate --live`, so those states no longer become a failed job. Running and paused VMs can still be submitted together.
- The OpenAPI document version is 0.4.31, matching this release.

## [0.4.30] - 2026-12-25

### Fixed

- A post-login destination that contains a fragment is dropped. The parser otherwise keeps the fragment in the path or query and opens a different local address.
- An image download that declares a length of zero is refused before a file is kept. A recovered host is labeled on the cluster page, and first-run setup stays on its own page when no enabled local host exists.
- A snapshot or checkpoint queued by another user with the same name is refused before the job starts. Filesystem freeze on a shut-off VM, and a clone that repeats an existing name, are refused before they are queued.
- The OpenAPI document version is 0.4.30, matching this release.

## [0.4.29] - 2026-12-25

### Fixed

- Starting a VM, or restoring it from managed save, is refused while libvirt still reports shutdown. An ACPI shutdown that is still in progress is not reported as powered off.
- Creating a VM on a disabled host says the host is disabled. The refusal is no longer a generic connection or queue error.
- A host that just recovered is still preferred when its load matches another migratable host.
- The OpenAPI document version is 0.4.29, matching this release.

## [0.4.28] - 2026-12-25

### Fixed

- A library download that stalls after the response headers is refused within two idle seconds. The incomplete file is not kept, and a checksum is checked before the name is published.
- Two downloads of the same image name no longer truncate each other. The name appears only after one download finishes.
- A host that just recovered is preferred when its load matches another host. A reachable host that cannot receive a migration is labeled instead of an unnamed dash.
- The OpenAPI document version is 0.4.28, matching this release.

## [0.4.27] - 2026-12-25

### Fixed

- Deleting a paused VM says it is paused. The refusal no longer calls that state running. Removing the definition is still refused until the VM is shut off.
- Creating a VM with a name that is already in use says the name exists. The existing VM and its disk stay unchanged.
- An image download that ends before the declared size is refused immediately. The short file is not kept.

## [0.4.26] - 2026-12-25

### Fixed

- A live memory change that leaves the domain at its maximum says the balloon was unavailable. A guest that stays below the maximum still says the balloon did not respond. Ejecting an empty optical drive is refused before a job is queued.
- An unknown job status filter says it was ignored and still shows the queue. It no longer looks like an unfiltered list.
- Changing optical media on a shut-off VM is no longer rejected as hotplug. An empty drive still cannot be ejected, and a drive that already has media still cannot take another disc.
- A blank network choice on a new VM stays empty. virt-install no longer adds a default NIC, and a static lease outside the subnet says why it was refused.
- A duplicate snapshot or checkpoint is refused before a job is queued. The existing snapshot, checkpoint, and disk stay unchanged.
- A signed-in server error keeps the signed-in navigation and a way back. It no longer sends the operator to the login page.
- The OpenAPI document version is 0.4.26, matching this release.

## [0.4.25] - 2026-12-24

### Fixed

- The image library says when the preset virtio download has moved to plain HTTP, instead of calling that an arbitrary redirect. A failed fetch still keeps no file. Listing images no longer waits on an unreachable host beyond the usual host-page limit.

- The OpenAPI document version matches the latest release instead of staying at 0.4.20. The API page shows that same version.

- A shut-off VM no longer reports a domain read failure when it is simply not running. An online memory decrease without a balloon, and freeze or unfreeze without a guest agent, say why they cannot be applied.

- Guest memory that was never reported is left off the history chart instead of being drawn as zero. A measured zero is still drawn.

- Restoring PostgreSQL 16 or newer leaves `schema_migrations` owned by the application role. The one-time admin file's password line is the login password.

## [0.4.24] - 2026-12-24

### Fixed

- A disabled host network page says the host is disabled. It is no longer described as a connection failure or a virtual-machine conflict. An unreachable host says the network list could not be read instead of looking empty.

- Attaching a NIC to a shut-off VM can select a network that is not currently running. Detaching uses the NIC's defined network and MAC. A firewall choice is saved only when it is one of the filters virt-xml accepts, `clean-traffic` or `allow-dhcp`.

- The backup section shows the saved interval, retention, target, and next run. It no longer falls back to the default 24-hour period, seven retained copies, and an unconfigured target after a plan has been saved.

- Creating or deleting a checkpoint while the VM is shut off says to start the VM first. The checkpoint and disk are left unchanged.

## [0.4.23] - 2026-12-24

### Fixed

- A failed volume create, resize, or clone caused by no free space says the volume was not created or resized. Existing volumes stay in place, and the command output remains on the job.

- Saving a global boot order is refused before a job is queued when a disk or NIC already has its own boot order. The two settings conflict and the domain is left unchanged. A VM read warning no longer hides that error.

- A disabled host storage page says storage cannot be read until the host is enabled. It is no longer described as a virtual-machine conflict or a storage connection failure.

- Deleting a host is refused while its domain list is non-empty, disabled, or unreadable. An SSH connection failure is shown in the job instead of an empty result.

- A failed job keeps its in-site return link after polling. An external or traversal destination is still rejected.

### Changed

- The console guide states that the browser cannot render SPICE because no distributable decoder is available for the required compression.

## [0.4.22] - 2026-12-23

### Fixed

- A running job shows that it is in progress, how long it has been running, and a stage label when one is known. The stage is not a percentage, and it is cleared when the job finishes so the saved command output stays the result.

- An expired login form is ready to submit again and keeps a local destination. An external destination is still dropped.

- A signed-out error page links to login. The home link only redirected there and dropped the page the visitor could not open. An unrecovered request uses the same Chinese page, and a versioned API failure stays JSON with a stable code. A job list filtered by status no longer says the queue itself is empty.

- Guest memory that has not been reported is labeled as not yet reported instead of the Unix epoch. Disk, memory, and guest-agent diagnostics stay visible on a read-only page. Freezing a filesystem submits the required confirmation.

- A clone that stops because the storage pool has no free space says the new disk was not created. The previous note claimed the copy was only partial.

- History charts leave CPU, disk, and network empty until a second sample can produce a rate. A later sample of zero is still drawn. Memory stays because it is a point reading.

- The user page shows directory settings without echoing the service bind password. A failed directory connection is distinct from a rejected local password. Saved loopback settings survive a restart unless environment variables override them. Local and directory accounts are labeled separately.

- The audit list and CSV export can filter by the exact operator. A username that appears only in another row's detail no longer matches, and a filter with no rows says so instead of claiming that nothing was ever written.

- The VM page shows per-device boot order when the domain has no legacy boot list. Inserting media into a drive that already has media is rejected before a job is queued. A live vCPU increase is rejected when the current count is already at the configured maximum.

## [0.4.21] - 2026-12-23

### Fixed

- Deleting a snapshot that still has children is refused before libvirt runs. The default delete does not cascade, so the page says to delete the children first. The snapshots and disk files stay in place.
- Stopping or deleting a storage pool is refused while a guest disk, snapshot, or qcow2 backing file still uses a volume in that pool. An unreadable guest fails closed, and the pool stays in its current state.
- The API docs page lists every versioned route from the OpenAPI document.
- Cluster placement uses the same host CPU and memory readings as the operations page. CPU is the complement of idle, and memory treats cache as available. A host that has not been probed, is disabled, or is unreachable no longer shows 0% load. A disabled host is not probed. A disabled, unreachable, or maintenance host says why it was not suggested. The create page repeats that suggestion. The VM list create action follows it, and a disabled host is not offered.
- A viewer without desktop access is no longer told to download a SPICE connection file they cannot open. The file and the SPICE proxy stay available only to accounts that can open that console.
- A failed job links back to the original VM, create, storage, network, or host page. The link does not resubmit the stored command. A job abandoned after its worker disappeared says the executor was lost and that host changes are not rolled back.
- Image library fetches stay on the preset virtio HTTPS URL or one fixed local receiver. A typed address cannot replace those targets. A failed fetch says whether the address, response, or checksum was rejected.
- Overview memory uses the guest balloon reading. Host RSS is no longer shown as guest memory when the guest did not report usage. A live refresh that fails says so instead of looking like the host has no virtual machines.

## [0.4.20] - 2026-12-23

### Added

- A signed-in SPICE WebSocket proxy forwards bytes to a plain SPICE port. The page states that it does not render a desktop, negotiate the password, or proxy SPICE TLS. The remote-viewer connection file remains the way to see the display.
- Console proxy frames keep an independent copy of each backend read, so a later read cannot overwrite bytes still queued for the browser.
- VM resource charts include CPU, memory, disk, and network. The history can be switched between 1 hour, 6 hours, and 24 hours, and samples are recorded once a minute.
- A virtual network can set its DHCP range and static leases. Addresses outside the network are rejected. A shut-off VM can attach or detach a virtio NIC by MAC address.
- The checkpoint page explains recovery through a separately created snapshot: create the snapshot, remove the checkpoint bitmaps that block an internal rollback, then restore that snapshot. A checkpoint still cannot roll a disk back by itself.

### Fixed

- A locked account no longer consumes the shared source-IP login limit. Repeated rejections of that account cannot lock other accounts from the same address.
- A disabled webhook still shows whether its deliveries are signed.
- A linked clone that does not copy a disk is rejected. A duplicate name or a full disk says the source VM was left unchanged.
- A shut-off VM keeps its last cumulative CPU time and allocated disk size instead of looking empty. An empty chart range stays blank instead of drawing a zero line. A libvirt counter that does not fit a signed sample is stored as zero instead of wrapping.
- A disabled host returns a conflict for VM detail and API reads. The request does not reach libvirt, and an expired API token stays unusable.
- An ACPI shutdown is successful only after the domain actually stops. If the guest is still running, the job fails and says the current state, so a forced power-off remains available. Deleting a VM can keep its disks or delete them; disks are kept unless deletion is selected.

## [0.4.19] - 2026-12-22

### Fixed

- The VM create wizard rejects an unknown graphics console instead of silently creating a VNC guest. Cloud-init is checked before a seed file is written, so a later form error does not leave that file in the image directory.
- A create that includes cloud-init places the boot order and virtual TPM where the job policy accepts them. The job is no longer rejected before virt-install runs.
- The ISO list shows the file name, not the full server path. An empty or invalid VM template name is rejected before it is saved.
- An empty optical drive stays visible, and mounting or ejecting an ISO works while the VM is shut off or running. Hot-adding a disk uses the next free virtio target instead of treating the image path as the device name.
- An unparseable database URL fails immediately instead of retrying. The restore procedure uses `pg_restore` and returns ownership of `schema_migrations` to the application role.
- A shut-off VM no longer returns the placeholder runtime ID `-`. The resource snapshot no longer includes the encrypted host URI, and a missing VM is reported as not found.
- The VM list can be filtered by name. A narrow layout no longer stacks the panel title one character per line.

## [0.4.18] - 2026-12-22

### Fixed

- An unreachable host no longer holds the overview or host page for the full probe timeout. The page reports the failure within a few seconds.
- Storage sizes use binary KiB and GiB. A qcow2 file whose only extra bytes are image metadata is not marked sparse.
- A console password that is set is shown as set, without displaying the password. A shut-off VM's console page says the VM is shut off.
- A failed command that names a missing VM, omits the VM name, or targets a VM that is already running or shut off explains what to do next. The original command output stays on the job, and the VM is not changed.
- The jobs and audit pages state how long finished jobs and audit rows are kept, and that cleanup does not remove a queued or running job.

## [0.4.17] - 2026-12-22

### Fixed

- Deleting a virtual machine that is still running is refused. The persistent definition stays in place, and the guest keeps running.
- A memory or maximum vCPU change that libvirt rejects says what to change next. CPU resize still works when no maximum is configured.
- A new address pool cannot use the network address, the broadcast address, or a range that overlaps an existing pool. An empty DHCP table says there are no leases.
- An API token that has passed its expiry is labeled expired, and a revoked token is labeled revoked. The two states no longer share one inactive label.
- Deleting a non-leaf external snapshot that is not in the active disk chain says to revert to its child or delete the child first. The snapshots and disk files stay in place.

### Changed

- The VM page explains how to install virt-viewer and open a SPICE connection file, and states that the file is not a one-time token. The browser still does not open SPICE.
- A recovery drill stores a SHA-256 of the named snapshot's disk and memory marks. An empty field uses that value, and a different value is rejected. The digest is not a hash of the disk contents, and recording a drill still does not restore the VM.
- The webhook page separates an in-process retry from a delivery abandoned at restart. Restart still does not resend it, because the raw body and signing secret are not stored. Counts show how many of the latest rows are in each state.

## [0.4.16] - 2026-12-22

### Fixed

- An image upload whose original filename contains a path is rejected. The computed SHA256 is shown once, a sparse file that occupies no bytes displays `0 B`, and an image still attached to a visible VM cannot be deleted.
- Placement advice says a reachable local libvirt host cannot receive a migration instead of claiming that no host is reachable. A host CPU alert uses the same idle-based percentage as the operations page, and a threshold below 1 is rejected before it is saved.
- Deleting a storage volume is refused while a VM disk or snapshot still names it. A qcow2 backing file that appears only in `qemu-img info --backing-chain` is also protected. An unreadable guest or image fails closed, and the file stays in place.

## [0.4.15] - 2026-12-21

### Added

- A running VM that only has SPICE can download a remote-viewer connection file. The file is limited to users who can open that console, and its password is not written to the panel log. The web console still proxies VNC only.
- The VM device section notes a NIC send buffer that is present but blank or not a non-negative integer. An omitted buffer is not marked, and the notice does not show the size or change the NIC.

## [0.4.14] - 2026-12-21

### Added

- Operators can create a shut-off external disk snapshot into the default pool. Reverting one while the VM is running is refused. Deleting one merges that layer into the parent disk and rebases any child snapshot.

### Fixed

- A recovery drill is saved only when it names a snapshot that already exists on that VM. A checkpoint is not treated as a restorable backup, and the VM page says to use snapshot restore instead.

## [0.4.13] - 2026-12-21

### Added

- Webhook deliveries are recorded without the token, HMAC secret, or raw body. A 5xx or network failure is retried up to three times; a 4xx response is not. Operators can read recent rows at `/webhooks`. A restart abandons a pending retry whose body is no longer in memory.
- Optional `WVC_WEBHOOK_SECRET` signs webhook bodies with HMAC-SHA256. An empty secret keeps the previous unsigned delivery. Each retry signs the same body with a fresh timestamp.

### Fixed

- Help tips stay inside the viewport and move clear of headings on narrow and wide layouts.

## [0.4.12] - 2026-12-21

### Fixed

- Job errors stored as encrypted audit text are decrypted before the panel shows them. A host CPU alert is raised when usage stays at or above the configured threshold.

### Added

- The serial console streams output while the capture is running and explains a stopped capture instead of failing with a generic error.
- Deleting a host is refused while one of its jobs is still queued or running, and allowed after that job finishes. The host virtual machines are left in place.

### Security

- Updated `golang.org/x/crypto` from 0.61.0 to 0.62.0 and the compatible indirect `golang.org/x/net` dependency from 0.64.0 to 0.65.0.

## [0.4.11] - 2026-12-21

### Fixed

- Web power actions are rejected before a job is queued when the virtual machine is in the wrong state. A suspended guest cannot be shut down with ACPI, and a running guest cannot be started again.
- Stopping or deleting a virtual network is refused while a virtual machine interface still uses it. The check reads inactive and current definitions, ignores a host bridge of the same name, and fails closed if a definition cannot be read or the request is cancelled.
- Virtual machine pages and read-only inventory stay inside the hosts granted to the signed-in user.
- Scheduled checkpoints pass a real retention count, and snapshot revert explains when a checkpoint blocks it.
- Placement suggestions include only hosts that can receive a migration.
- Creating a virtual machine without graphics is accepted.
- New storage volumes are owned by the panel user instead of root, so session libvirt can create them.

### Security

- Updated `golang.org/x/crypto` from 0.59.0 to 0.61.0 and `golang.org/x/sys` from 0.50.0 to 0.51.0, including their compatible `golang.org/x/net` and `golang.org/x/text` dependencies.

## [0.4.10] - 2026-12-21

### Added

- Read-only VM detail notices for NIC driver and queue settings that are present but unusable. Notices compare the current definition only and do not change the NIC.
- Guest explicit congestion notification and guest UDP fragment offload note a switch that is empty or not on or off. Receive-side scaling notes a hash report that is empty or not on or off, and a queue count that is empty or not a positive integer.
- Receive and transmit queue sizes note a value that is empty or not a positive integer. The transmit mode notes a value that is empty or not iothread or timer.
- Event file descriptors and event indexes note a switch that is empty or not on or off. IOMMU and address translation note a switch that is empty or not on or off.
- Packed queues note a switch that is empty or not on or off. Page-per-queue notes a switch that is empty or not on or off. The driver name notes a value that is empty.
- NIC teaming notes a type that is empty or not persistent or transient, and a transient team without a persistent alias. Target management notes a switch that is empty or not yes or no.
- The backend domain notes a name that is empty. The stop script notes a path that is empty.

### Changed

- Help tips that still cover a heading, or earlier text, shift clear of every covered line and stay inside the viewport.

## [0.4.9] - 2026-12-20

### Added

- Read-only VM detail notices for boot, feature, clock, memory, vCPU, and NIC offload settings that are present but unusable. Notices compare the current definition only and do not change the VM.
- The initial ramdisk and root device note a value that is empty or not absolute. The shim, bootloader, and bootloader arguments note a value that is empty.
- Hash page table resizing notes a value that is empty or not enabled, disabled, or required. The maximum page size notes a value that is empty or not a non-negative integer, or a unit that is empty or unknown.
- Clock catchup notes a slew threshold that is empty or not a non-negative integer. Memory notes a dump-core switch that is empty or not on or off. vCPU hotplug notes a value that is empty or not yes or no.
- NIC host offload notes a checksum, generic segmentation, IPv4 segmentation, IPv6 segmentation, explicit congestion notification, UDP fragmentation, or merged receive switch that is empty or not on or off.
- NIC guest offload notes a checksum, IPv4 segmentation, or IPv6 segmentation switch that is empty or not on or off.

### Changed

- Help tips sit beside the actual heading lines, skip empty lines when clearing space, and stay inside the viewport.
- A help tip that still covers a heading, or earlier text, after a sideways shift drops below that text.

## [0.4.8] - 2026-12-20

### Added

- Read-only VM detail notices for firmware, boot, and direct-boot settings that are present but unusable. Notices compare the current definition only and do not change the VM.
- Firmware loader notes a readonly, secure, or stateless switch that is not yes or no, and a loader type that is not rom or pflash.
- NVRAM notes a format or template format that is not raw or qcow2. The boot menu notes an enable switch that is not yes or no, and a timeout outside 0 to 65535.
- SMBIOS notes a mode that is not emulate, host, or sysinfo. BIOS notes a serial-output switch that is not yes or no, and a reboot timeout outside -1 to 32767.
- ACPI notes a table type that is not raw, rawset, slic, or msdm. Direct boot notes a kernel or device tree that is empty or not absolute, and kernel parameters that are empty.

### Changed

- Help tips that drop below a heading stay clear of the heading, its button, and only the following text they still cover, including text that is off screen or shorter than the bubble.

## [0.4.7] - 2026-12-19

### Added

- Read-only VM detail notices for launch-security and firmware settings that are present but unusable. Notices compare the current definition only and do not change the VM.
- SEV-SNP launch security notes an empty identity authentication value, an empty host data value, and a versioned chip endorsement key that is not yes or no.
- TDX launch security notes a policy that is not hexadecimal, and empty owner, owner-config, and config-id values. It also notes a quote generation service path that is empty or not absolute.
- Firmware notes a feature switch that is not yes or no, and a feature name that is not enrolled-keys or secure-boot.

### Changed

- Help tips that drop below a heading also clear the heading button, not only its text.
- Help tips that drop below a heading measure the whole bubble and stay clear of the heading, its controls, and the following text.

## [0.4.6] - 2026-12-19

### Added

- Read-only VM detail notices for power, key wrapping, performance, and launch-security settings that are present but unusable. Notices compare the current definition only and do not change the VM.
- Power management notes an unusable suspend-to-disk switch. Key wrapping notes an unusable cipher name or state. Performance notes an unusable event name.
- Launch security notes an unusable type, and SEV or SEV-SNP values that are blank or unusable: policy, encryption bit, reduced physical bits, kernel hashes, author key, handle, Diffie-Hellman certificate, session, guest workarounds, and identity block.

### Changed

- Help tips measure the bubble and stay beside the heading they cover. A tip that would still cover the heading drops below it and stays clear of the hint line.

## [0.4.5] - 2026-12-19

### Added

- Read-only VM detail notices for data-disk, clock, and power settings that are present but unusable. Notices compare the current definition only and do not change the VM.
- Data-disk checks cover logical block size, physical block size, discard granularity, transient shared backing, and throttle filter group.
- Clock checks cover adjustment, timezone, basis, and start. Power management notes an unusable suspend-to-memory switch.

### Changed

- Help tips stay beside their heading text, remain inside the viewport, and drop below the heading when that placement would still cover it.

## [0.4.4] - 2026-12-18

### Added

- Read-only VM detail notices for USB and xenbus controllers, and for data-disk settings that are blank or unusable. Notices compare the current definition only and do not change the VM.
- USB controllers note an unusable start port. Xenbus controllers note unusable grant frames and event channels.
- Data-disk checks cover force access, backend domain, geometry translation, storage slice, file descriptor group, metadata cache, and statistic interval.
- Network data-disk checks cover readahead size, timeout, query, TLS hostname, host transport, and SSL verification.

### Changed

- Help tips that name an explicit side stay on that side of the heading, including when the preferred side is blocked.

## [0.4.3] - 2026-12-18

### Added

- Read-only VM detail notices for controller and data-disk settings that are blank or unusable. Notices compare the current definition only and do not change the VM.
- Data-disk checks cover boot order, boot parameter, boot loadparm, alias, ACPI index, and ACPI node set.
- Controller checks cover address detail, ACPI index, ACPI node set, command count per LUN, sector cap, driver IOMMU, address translation, packed and page-per-queue switches, and event file descriptor.
- Controller checks also cover a driver IO thread, IO thread mapping, virtio-serial port and vector counts, and an NVMe serial.

## [0.4.2] - 2026-12-17

### Added

- Read-only VM detail notices for crypto, RNG, guest-socket, shared-memory, smartcard, watchdog, panic, hub, persistent-storage, TPM, IOMMU, and input settings that are blank or unusable. Notices compare the current definition only and do not change the VM.
- Crypto checks cover driver address translation, packed and page-per-queue switches, alias, address detail, backend model, and backend queue count.
- RNG checks cover alias, ACPI index, and ACPI node set. Guest sockets note packed and page-per-queue switches and a missing required address detail.
- Shared-memory checks cover alias, ACPI index, ACPI node set, address type, and address detail.
- Smartcard checks cover alias, ACPI index, and ACPI node set. Watchdog checks cover alias, ACPI index, ACPI node set, address type, and address detail.
- Panic, hub, and persistent-storage checks cover alias and address detail. Persistent storage also notes a missing address type.
- TPM checks cover alias and address detail. IOMMU checks cover alias. Input checks cover alias, address detail, ACPI index, and ACPI node set.
- NIC, filesystem, and host-device checks cover an unusable boot order. NIC and filesystem checks also cover an unusable boot parameter, and host devices cover an unusable boot loadparm.

### Changed

- Help tips stay clear of the page header.
- CI pulls container base images from verified public mirrors so unauthenticated Docker Hub rate limits do not block image builds.

## [0.4.1] - 2026-12-17

### Added

- Read-only VM detail notices for host-device, guest-socket, RNG, vsock, sound, and balloon settings that are blank, inconsistent, or unusable. Notices compare the current definition only and do not change the VM.
- Host-device checks cover read-only and shareable markers, PCI teaming, SCSI generic and raw I/O, SCSI source protocol, name, adapter, bus, target, unit, WWPN, iSCSI host, port, authentication, and initiator, storage block paths, character paths, network interfaces, and mediated-device model and UUID.
- Guest-socket checks cover model, alias, ACPI index, ACPI node set, and driver IOMMU.
- RNG, vsock, sound, and balloon checks cover driver IOMMU, address translation, packed, and page-per-queue switches where those devices use them.
- Sound and balloon checks cover alias, ACPI index, and ACPI node set. Sound devices also note a missing required address detail.

## [0.4.0] - 2026-12-16

### Added

- Read-only VM detail notices for incomplete or inconsistent device settings across disks, memory, graphics, filesystems, NICs, audio, video, USB redirection, host devices, controllers, TPM, IOMMU, input, shared memory, and related guest hardware. Notices compare the current definition only and do not change the VM.
- VM setup and diagnostics for CPU mode, machine type, firmware, NUMA, I/O threads, watchdogs, guest-agent presence, crash and power behavior, and missing common devices.
- Snapshot and backup rows ask for confirmation before deleting a named snapshot or checkpoint.
- Host command center recounts the full catalog when the search box is cleared.
- Overview resource cards update in place, so a live refresh keeps a text selection on a virtual machine name.
- Audit date filters use the server local day, matching the timestamps shown in the log.
- VM detail CPU area marks guests whose cpu check is not none. The notice is read-only and is separate from the host-passthrough mode flag.
- Versioned OpenAPI 0.4.0 contract with operator-scoped VM creation/lifecycle endpoints, admin-scoped VM deletion, structured errors, and asynchronous job polling.
- Separate read-only, operator, and admin API bearer tokens with startup validation that prevents cross-scope token reuse.
- Dedicated VM deletion danger zone with exact-name confirmation, and direct VM management entry points from the dashboard.
- VM creation from the API or web UI can create a blank-disk VM without an active network or installation ISO.
- Per-host operations workbench with host CPU/memory measurements, per-domain balloon/vCPU statistics, state-aware bulk lifecycle controls, autostart policy changes, and persisted/online vCPU and memory tuning.
- Host virtualization health checks using `virt-host-validate`, plus VM diagnostics for block-device errors, guest memory statistics, and recent libvirt events.
- VM backup creation, restore, and deletion with explicit confirmation.
- Desktop-user role with per-VM VNC console authorization for Windows and other graphical guests.
- Desktop users now see only their assigned VMs and can open those consoles directly.
- Desktop users can start or gracefully shut down only their assigned VMs.
- VM pages now show a pending guest ACPI shutdown request reported by libvirt.
- Authorized users can view a read-only VM screenshot before opening the VNC console.
- VM pages show guest IP addresses from the QEMU Guest Agent, with libvirt DHCP leases as a fallback.
- VM clone, live migration, and host USB attach/detach workflows.
- Storage volumes now show readable sizes and recognized disk container or ISO filesystem types.
- Read-only `/api/v1` endpoints accept the existing bearer token for external automation.
- Read-only `/api/v1` endpoints for hosts, VM inventory, and VM status.
- Optional OpenLDAP and Active Directory login, with directory users provisioned as local viewers.
- Optional operations webhook for accepted VM, storage, network, backup, and host jobs.
- Dashboard live CPU, memory, and disk statistics for running VMs.
- noVNC clipboard transfer between the guest and the operator's browser.
- QEMU Guest Agent status on the VM diagnostics page.
- Storage-pool capacity checks and virtual-network diagnostics, including DHCP lease inspection.
- Direct restore and delete controls for existing VM snapshots.
- `wvc version`, `wvc doctor`, `wvc reset-password`, and `wvc help` commands.
- Trusted-intranet HTTP mode for noVNC via `WVC_ALLOW_INSECURE_CONSOLE`.
- Console security diagnostics for wildcard/non-loopback VNC listeners and unpassworded VNC.
- Console password retrieval now requests libvirt security-sensitive XML, which is required when VNC passwords are configured.
- Console dialing now accepts the RFC 6598 shared address range used by Tailscale and private VPNs.
- Optional installer ACL setup and `wvc doctor` diagnostics for local QEMU image directory access.
- VM disk growth and offline grow/shrink controls with explicit destructive confirmation.
- Storage pool refresh/start/autostart controls and volume create/clone/resize/delete operations.
- Virtual-network start/stop/autostart controls.
- GitHub CI, CodeQL, Dependabot, tagged release automation, checksums, and build provenance.
- Contributor, security, support, operational, publishing, and threat-model documentation.
- Complete noVNC and Go dependency license texts for source, release, and container distribution.
- Container image version labels, SBOM/provenance publishing, and a read-only Compose root filesystem.
- Make targets for formatting, dependency tidiness, race tests, vulnerability scans, snapshots, and Docker builds.

### Changed

- Container builds use the Go 1.26.12 toolchain selected by `go.mod`, matching native builds. The runtime image remains Debian trixie.
- Listen addresses are validated before database startup.
- Updated Go dependencies to current compatible patch/minor releases.
- The native Ubuntu installer is now repository-relative and no longer contains machine-specific paths.
- VM lifecycle actions now follow the current power state, and console links are only shown for running consoles.
- VM deletion is separated from ordinary power actions and removes libvirt metadata/NVRAM while retaining disks unless storage removal is explicitly requested.
- USB attachment now selects the next free guest disk target, and detach validates target names instead of treating them as host device paths.
- The command center limits its initial rendered list and correctly discovers current virsh and qemu-img help formats.
- Audit details, stopped-VM console errors, job timestamps, favicon handling, and dashboard tool-list density were corrected.
- noVNC now refuses insecure HTTP contexts with a clear message instead of reporting a false connected state.
- Native systemd deployment now uses a strict filesystem view, an empty capability set, private home directories, process limits, and additional kernel/namespace protections.
- The Ubuntu installer no longer prints the generated initial administrator password into installer logs.

### Security

- Updated `golang.org/x/crypto` to a revision containing the `GO-2026-5932` module fix.
- The service logs explicit startup warnings for plain-HTTP consoles and for a bootstrap password left in the service environment.
- VM and console pages now warn when libvirt exposes VNC on all interfaces, a non-loopback address, or without a password.
- Native installation includes a scoped polkit rule that permits only the `wvc` service account to read libvirt secure domain XML for authenticated VNC access.

## [0.1.0] - Initial development

- Single-binary Go control plane with PostgreSQL-backed users, hosts, sessions, jobs, and audit history.
- QEMU/KVM lifecycle management through libvirt.
- Async task queue with deduplication, quotas, cancellation, heartbeat, and stale-job recovery.
- Purpose-bound AES-256-GCM storage for host URIs and sensitive job data.
- Server-rendered Web UI, RBAC, CSRF protection, login throttling, and audit hash chain.
- Built-in noVNC WebSocket proxy.
- Local and `qemu+ssh` host execution modes.
- Structured command center covering libvirt, QEMU tools, virtinst, and libguestfs.
- Native systemd, Ubuntu installer, Docker Compose, and Nginx deployment examples.
