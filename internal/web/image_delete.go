package web

import (
	"fmt"
	"os"
	"strings"
)

func deleteLibraryImage(dir, name string, referenced []string) error {
	if !validLibraryName(name) {
		return fmt.Errorf("镜像名称无效")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("镜像目录不可用")
	}
	defer root.Close()
	info, err := root.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("镜像不存在")
	}
	if libraryImageReferenced(name, referenced) {
		return fmt.Errorf("镜像仍被虚拟机使用")
	}
	if err := root.Remove(name); err != nil {
		return fmt.Errorf("无法删除镜像")
	}
	return nil
}

func libraryImageReferenced(name string, referenced []string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, item := range referenced {
		if strings.ToLower(strings.TrimSpace(item)) == name && name != "" {
			return true
		}
	}
	return false
}
