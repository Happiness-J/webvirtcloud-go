package web

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"webvirtcloud-go/internal/libvirt"
)

func exportArgs(vm, destination string) ([]string, error) {
	if err := libvirt.ValidateName(vm); err != nil {
		return nil, fmt.Errorf("虚拟机名称无效")
	}
	if !validTransferDir(destination) {
		return nil, fmt.Errorf("导出目录无效")
	}
	// Inactive dumpxml omits security-info. Callers redact before writing.
	return []string{"dumpxml", "--inactive", vm}, nil
}

func importArgs(source, name string) ([]string, error) {
	path, err := transferXMLPath(source, name)
	if err != nil {
		return nil, fmt.Errorf("导入参数无效")
	}
	return []string{"define", path}, nil
}

func validTransferDir(value string) bool {
	if value == "" || !strings.HasPrefix(value, "/") || strings.Contains(value, "..") || strings.ContainsAny(value, " \t\r\n") {
		return false
	}
	return filepath.Clean(value) == value
}

func validTransferFile(dir, path string) bool {
	if !validTransferDir(dir) || !strings.HasSuffix(path, ".xml") || strings.Contains(path, "..") {
		return false
	}
	if filepath.Clean(path) != path {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(dir), path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return false
	}
	return rel == filepath.Base(path)
}

func readTransferXML(dir, name string) ([]byte, error) {
	if _, err := transferXMLPath(dir, name); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name + ".xml")
}

func writeTransferXML(dir, name string, data []byte) error {
	if _, err := transferXMLPath(dir, name); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.WriteFile(name+".xml", data, 0o600)
}

func transferXMLPath(dir, name string) (string, error) {
	if err := libvirt.ValidateName(name); err != nil || !validTransferDir(dir) {
		return "", fmt.Errorf("导入参数无效")
	}
	path := filepath.Join(dir, name+".xml")
	if !validTransferFile(dir, path) {
		return "", fmt.Errorf("导入参数无效")
	}
	return path, nil
}

// inspectImportXML rejects documents that are not the requested domain, or
// that carry host-command XML, secrets, or graphics passwords.
func inspectImportXML(raw, wantName string) error {
	raw = strings.TrimSpace(raw)
	lower := strings.ToLower(raw)
	if raw == "" || strings.Contains(lower, "<!doctype") || strings.Contains(lower, "<!entity") {
		return fmt.Errorf("导入的虚拟机定义无效")
	}
	for _, marker := range []string{
		"<qemu:commandline", "<commandline", "xmlns:qemu", "<qemu:arg",
		"<secret", "passwd=", "password=",
	} {
		if strings.Contains(lower, marker) {
			return fmt.Errorf("导入定义包含不允许的内容")
		}
	}
	decoder := xml.NewDecoder(strings.NewReader(raw))
	decoder.Strict = true
	decoder.Entity = map[string]string{}
	var name string
	var domains int
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("导入的虚拟机定义无效")
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		local := strings.ToLower(start.Name.Local)
		if local == "domain" && start.Name.Space == "" {
			domains++
		}
		if local == "secret" || local == "encryption" || strings.Contains(strings.ToLower(start.Name.Space), "qemu") {
			return fmt.Errorf("导入定义包含不允许的内容")
		}
		if local == "name" && start.Name.Space == "" && name == "" {
			var text string
			if err := decoder.DecodeElement(&text, &start); err != nil {
				return fmt.Errorf("导入的虚拟机定义无效")
			}
			name = text
		}
		for _, attr := range start.Attr {
			key := strings.ToLower(attr.Name.Local)
			if key == "passwd" || key == "password" || key == "secret" || strings.Contains(strings.ToLower(attr.Name.Space), "qemu") {
				return fmt.Errorf("导入定义包含不允许的内容")
			}
		}
	}
	if domains != 1 || name != wantName || libvirt.ValidateName(name) != nil {
		return fmt.Errorf("导入定义中的名称与目标虚拟机不一致")
	}
	return nil
}

// redactExportXML drops graphics passwords so an export cannot persist them.
func redactExportXML(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("导出的虚拟机定义为空")
	}
	decoder := xml.NewDecoder(strings.NewReader(raw))
	var builder strings.Builder
	encoder := xml.NewEncoder(&builder)
	skipSecret := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("导出的虚拟机定义无效")
		}
		if skipSecret > 0 {
			switch token.(type) {
			case xml.StartElement:
				skipSecret++
			case xml.EndElement:
				skipSecret--
			}
			continue
		}
		if start, ok := token.(xml.StartElement); ok {
			if strings.ToLower(start.Name.Local) == "secret" {
				skipSecret = 1
				continue
			}
			kept := make([]xml.Attr, 0, len(start.Attr))
			for _, attr := range start.Attr {
				key := strings.ToLower(attr.Name.Local)
				if key == "passwd" || key == "password" || key == "passwdvalidto" || key == "secret" {
					continue
				}
				kept = append(kept, attr)
			}
			start.Attr = kept
			token = start
		}
		if err := encoder.EncodeToken(token); err != nil {
			return "", fmt.Errorf("导出的虚拟机定义无效")
		}
	}
	if err := encoder.Flush(); err != nil {
		return "", fmt.Errorf("导出的虚拟机定义无效")
	}
	out := builder.String()
	lower := strings.ToLower(out)
	if strings.Contains(lower, "passwd=") || strings.Contains(lower, "password=") || strings.Contains(lower, "<secret") || strings.Contains(lower, " secret=") {
		return "", fmt.Errorf("导出仍包含图形口令")
	}
	return out, nil
}
