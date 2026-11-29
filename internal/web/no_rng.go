package web

// noRNG marks a VM whose definition has no virtio RNG device. Shut-off VMs
// are included. A definition that cannot be read or parsed is not marked, so
// a lookup failure is not shown as a missing device. The result never adds,
// changes, or removes an RNG device.
func noRNG(xmlText string) bool {
	if xmlText == "" {
		return false
	}
	state, ok := parseGuestDeviceState(xmlText)
	return ok && !state.RNG
}
