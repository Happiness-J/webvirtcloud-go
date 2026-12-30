# R1317 VM list density

Isolated from production. The audit instance used database `wvc_r1317` on `127.0.0.1:5432` and listened on `127.0.0.1:41661`. It did not use database `wvc` or port `8080`. The only guest was defined on `qemu:///session`, not the system libvirt connection.

## Defect

At a 390px viewport the VM table was forced to the panel width and wrapped every column. One row with seven status labels was 214px tall, and the panel itself overflowed the viewport by 11px. Status is text (`已关机` plus warning labels), not color alone. Search by name returns the guest; an unmatched query shows the empty filter state.

## Fix

The VM table now scrolls inside `.vm-table-wrap`. Below 720px the status cell stays at 11rem so its labels wrap inside the scroll container instead of being clipped. Other columns stay on one line. After the change, document overflow is 0 at 1440 and 390, all seven labels sit inside the wrap, and the narrow row is 187px.

## Evidence

Viewport screenshots, not full-page captures:

- `desktop-light-1440.png` and `desktop-dark-1440.png` at 1440x900
- `mobile-light-390.png` and `mobile-dark-390.png` at 390x844
- `desktop-filter-r1317.png` for `?q=r1317`

Stored under `~/codex-nightly/drive-20261231/shots-r1317/`.
