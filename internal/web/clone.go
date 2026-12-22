package web

import "webvirtcloud-go/internal/libvirt"

func cloneArgs(source, target string, linked bool) ([]string, error) {
	if err := libvirt.ValidateName(source); err != nil {
		return nil, err
	}
	if err := libvirt.ValidateName(target); err != nil {
		return nil, err
	}
	if source == target {
		return nil, errorString("克隆名称不能与源虚拟机相同")
	}
	if linked {
		return nil, errorString("链接克隆不可用。virt-clone 的 --reflink 不会为 qcow2 建立后端镜像，只会尝试 raw 磁盘的文件系统轻量复制，本面板不提交这种克隆。")
	}
	return []string{"--original", source, "--name", target, "--auto-clone"}, nil
}

func errOr(err error, fallback string) error {
	if err != nil {
		return err
	}
	return errorString(fallback)
}

type errorString string

func (e errorString) Error() string { return string(e) }
