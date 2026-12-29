package command

import "testing"

func TestValidateOVAArgs(t *testing.T) {
	ok := []string{"-i", "ova", "/var/lib/libvirt/images/guest.ova", "-o", "local", "-os", "/var/lib/libvirt/images"}
	if err := validateOVAArgs(ok); err != nil {
		t.Fatal(err)
	}
	bad := []string{"-i", "ova", "/tmp/../guest.ova", "-o", "local", "-os", "/var/lib/libvirt/images"}
	if err := validateOVAArgs(bad); err == nil {
		t.Fatal("unsafe ova accepted")
	}
}

func TestValidateOVAArgsExport(t *testing.T) {
	// The storage page's OVA export builds "virt-v2v -i disk <source> -o local -os <dir>".
	// The source is a converted VMDK disk, not an .ova file, so the .ova suffix
	// check must only apply to the import case.
	export := []string{"-i", "disk", "/var/lib/libvirt/images/guest.vmdk", "-o", "local", "-os", "/var/lib/libvirt/images"}
	if err := validateOVAArgs(export); err != nil {
		t.Fatalf("valid ova export rejected: %v", err)
	}
	stillBad := []string{"-i", "disk", "/tmp/../guest.vmdk", "-o", "local", "-os", "/var/lib/libvirt/images"}
	if err := validateOVAArgs(stillBad); err == nil {
		t.Fatal("unsafe ova export accepted")
	}
}
