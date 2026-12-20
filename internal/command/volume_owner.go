package command

import (
	"fmt"
	"os/user"
	"strconv"
)

// VolumeOwnerID is the uid written into a new volume definition. It follows
// the panel process so unprivileged qemu:///session hosts can create the file.
// Root-owned volumes only work when libvirt itself runs as root.
func VolumeOwnerID() (int, error) {
	current, err := user.Current()
	if err != nil {
		return 0, fmt.Errorf("查找卷属主失败")
	}
	uid, err := strconv.Atoi(current.Uid)
	if err != nil || uid < 0 {
		return 0, fmt.Errorf("卷属主无效")
	}
	return uid, nil
}
