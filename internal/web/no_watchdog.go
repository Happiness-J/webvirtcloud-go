package web

// noWatchdog marks a running VM whose definition has no watchdog device.
// Shut-off VMs stay unmarked. A definition that cannot be read is not marked,
// so a lookup failure is not shown as a missing watchdog. The result never
// adds, changes, or removes a watchdog.
func noWatchdog(state, xmlText string) bool {
	if state != "running" || xmlText == "" {
		return false
	}
	return parseGuestDevices(xmlText).Watchdog == ""
}
