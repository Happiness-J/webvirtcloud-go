# Changelog

All notable changes to this project will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases use [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- VM detail device area marks PCI host devices whose display is blank or not on or off. The notice is read-only and is separate from the host-device framebuffer.

- VM detail device area marks PCI host devices whose source writeFiltering is blank or not yes or no. The notice is read-only and is separate from the host-device guest reset.

- VM detail device area marks PCI host devices whose ramfb is blank or not on or off. The notice is read-only and is separate from the host-device boot ROM.

- VM detail device area marks USB redirection devices whose log append is blank or not on or off. The notice is read-only and is separate from the USB redirection log.

- VM detail device area marks USB redirection devices whose source host is blank. The notice is read-only, does not show the host, and is separate from the USB redirection source path.

- VM detail device area marks crypto devices whose driver iommu is blank or not on or off. The notice is read-only and is separate from the crypto model.

- VM detail device area marks input devices whose driver page_per_vq is blank or not on or off. The notice is read-only and is separate from the input grab policy.

- VM detail device area marks input devices whose driver packed is blank or not on or off. The notice is read-only and is separate from the input grab policy.

- VM detail device area marks IOMMUs whose driver granule mode is not host, whose size is blank or not a positive integer, or whose unit is blank or not a known capacity unit. The notice is read-only and is separate from the IOMMU hardware acceleration switch.

- VM detail device area marks persistent stores whose path is missing, blank, or not an absolute path. The notice is read-only, does not show the path, and is separate from the persistent-store backend.

- VM detail device area marks persistent stores whose size unit is blank or not a known capacity unit. The notice is read-only and is separate from the shared-memory size unit.

- VM detail device area marks shared-memory devices whose server path is blank or not an absolute path. The notice is read-only, does not show the path, and is separate from the shared-memory name.

- VM detail device area marks shared-memory devices whose MSI ioeventfd is blank or not on or off. The notice is read-only and is separate from the shared-memory size.

- Snapshot and backup rows ask for confirmation before deleting a named snapshot or checkpoint.

- VM detail device area marks memory devices whose source pagesize unit is blank or not a known capacity unit. The notice is read-only and is separate from the memory device source page size.

- VM detail device area marks memory devices whose source alignsize unit is blank or not a known capacity unit. The notice is read-only and is separate from the memory device alignment size.

- VM detail device area marks memory devices whose source pmem element has child content. The notice is read-only, does not show the content, and is separate from the memory device source path.

- VM detail device area marks memory devices whose driver page_per_vq is blank or not on or off. The notice is read-only and is separate from the memory device driver packed switch.

- VM detail device area marks nvdimm devices whose target readonly element has child content. The notice is read-only, does not show the content, and is separate from the memory device label size.

- VM detail device area marks memory devices whose source path is blank or not an absolute path. The notice is read-only, does not show the path, and is separate from the memory device source node.

- VM detail device area marks memory devices whose source alignsize is blank or not a non-negative integer. The notice is read-only and is separate from the memory device source page size.

- VM detail device area marks external TPM devices whose source is not a unix socket in connect mode with a non-empty path. The notice is read-only, does not show the path, and is separate from the TPM backend.

- VM detail device area marks emulator TPM devices whose source is not a file with an absolute path or a dir with an absolute directory. The notice is read-only, does not show the path, and is separate from the TPM version.
- Host command center recounts the full catalog when the search box is cleared.

- VM detail device area marks JACK audio devices whose input or output connectPorts is blank. The notice is read-only and is separate from the audio SDL driver.
- Overview resource cards update in place, so a live refresh keeps a text selection on a virtual machine name.
- Audit date filters use the server local day, matching the timestamps shown in the log.
- VM detail device area marks SDL audio devices whose driver is blank or not esd, alsa, arts, or pulseaudio. The notice is read-only and is separate from the audio device type.
- VM detail device area marks PipeWire audio devices whose runtimeDir is blank or not an absolute path. The notice is read-only and is separate from the audio device type.
- VM detail device area marks OSS audio devices whose dspPolicy is blank or not an integer. The notice is read-only and is separate from the audio polling switch.
- VM detail device area marks OSS audio devices whose exclusive is blank or not yes or no. The notice is read-only and is separate from the audio polling switch.
- VM detail page links power, devices, network, and snapshots from the top so those sections can be reached without scrolling the whole page.
- VM detail device area marks OSS audio devices whose tryMMap is blank or not yes or no. The notice is read-only and is separate from the audio polling switch.
- VM detail device area marks guests whose audio input or output settings frequency is blank or not a non-negative integer. The notice is read-only and is separate from the audio buffer length.
- VM detail device area marks guests whose audio input or output settings channels is blank or not a non-negative integer. The notice is read-only and is separate from the audio voice count.
- VM detail device area marks guests whose graphics clipboard copypaste is blank or not yes or no. The notice is read-only and is separate from the graphics streaming mode.
- VM detail device area marks guests whose filesystem driver iommu is blank or not on or off. The notice is read-only and is separate from the filesystem driver format.
- VM detail device area marks guests whose filesystem driver queue is blank or not a positive integer. The notice is read-only and is separate from the filesystem driver type.
- VM detail device area marks guests whose video resolution x or y is blank or not a positive integer. The notice is read-only and is separate from the video model.
- VM detail device area marks guests whose intel IOMMU does not set xtsup to on. The notice is read-only and is separate from whether an address width is stated and whether the device IOTLB is on.
- VM detail device area marks guests whose intel IOMMU does not set passthrough to on. The notice is read-only and is separate from whether an IOMMU exists and whether address translation is on.
- VM detail device area marks guests whose video model does not set edid to on. The notice is read-only and is separate from the heads and primary flags.
- VM detail device area marks guests whose SMM is on but whose tseg size is blank. The notice is read-only and is separate from whether SMM itself is enabled.
- VM detail device area marks guests whose features do not turn ps2 on. The notice is read-only and is separate from whether a USB tablet pointer is present.
- VM detail device area marks guests whose features do not turn async-teardown on. The notice is read-only and is separate from whether ACPI itself is enabled.
- VM detail device area marks guests whose APIC is on but whose eoi shortcut is not on. The notice is read-only and is separate from whether APIC itself is enabled.
- VM detail device area marks guests whose tsc timer does not state a frequency. The notice is read-only and is separate from whether the timer mode is paravirt.
- VM detail device area marks guests whose Hyper-V stimer direct mode is not on. The notice is read-only and is separate from whether the synthetic timer itself is on.
- VM detail device area marks guests whose features do not turn Hyper-V xmm_input on. The notice is read-only and is separate from the inter-processor interrupt flag.
- VM detail device area marks guests whose features do not turn Hyper-V emsr_bitmap on. The notice is read-only and is separate from the nested virtualization flag.

- VM detail device area marks guests whose video model does not state vgamem. The notice is read-only and is separate from the vram and heads flags.
- Help tips on section titles paint above the following panel instead of being clipped by it.
- VM detail disk area lists virtio data disks whose driver does not state max_transfer. The notice is read-only and is separate from the sector cap, block size, and queue depth.
- VM detail disk area lists virtio data disks whose driver does not state max_sectors. The notice is read-only and is separate from block size, discard granularity, and queue depth.
- VM detail device area marks guests whose video model does not state heads. The notice is read-only and is separate from the vram and emulated-model flags.
- VM detail device area marks guests whose video model does not state vram. The notice is read-only and is separate from the emulated video model flag.
- VM detail device area marks guests whose features do not enable SMM. The notice is read-only and is separate from the secure-boot flag.
- VM detail device area marks guests whose features do not turn vmport off. The notice is read-only and is separate from the SMM flag.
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
