package web

import (
	"net/http"
	"strconv"
	"strings"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func (s *Server) vmTemplateSave(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.Form.Get("template_name"))
	if err := validateDisplayText(name, 64, "模板名称"); err != nil || name == "" {
		s.redirectError(w, r, "/hosts/"+r.PathValue("id")+"/vms/new", "模板名称无效")
		return
	}
	vcpus, cpuErr := strconv.Atoi(r.Form.Get("vcpus"))
	memory, memoryErr := strconv.Atoi(r.Form.Get("memory"))
	disk, diskErr := strconv.Atoi(r.Form.Get("disk"))
	if cpuErr != nil || memoryErr != nil || diskErr != nil || vcpus < 1 || memory < 1 || disk < 1 {
		s.redirectError(w, r, "/hosts/"+r.PathValue("id")+"/vms/new", "模板容量无效")
		return
	}
	item := store.VMTemplate{
		Name: name, VCPUs: vcpus, MemoryGB: memory, DiskGB: disk,
		Network: strings.TrimSpace(r.Form.Get("network")), OSVariant: strings.TrimSpace(r.Form.Get("os_profile")),
		Hostname: strings.TrimSpace(r.Form.Get("hostname")), Username: strings.TrimSpace(r.Form.Get("cloud_user")),
		Address: strings.TrimSpace(r.Form.Get("guest_address")), Gateway: strings.TrimSpace(r.Form.Get("guest_gateway")), DNS: strings.TrimSpace(r.Form.Get("guest_dns")),
	}
	if err := validateVMTemplate(item); err != nil {
		s.redirectError(w, r, "/hosts/"+r.PathValue("id")+"/vms/new", err.Error())
		return
	}
	if err := s.db.SaveVMTemplate(r.Context(), item); err != nil {
		s.redirectError(w, r, "/hosts/"+r.PathValue("id")+"/vms/new", "无法保存模板")
		return
	}
	http.Redirect(w, r, flashURL("/hosts/"+r.PathValue("id")+"/vms/new", "模板已保存", "ok"), http.StatusSeeOther)
}

func validateVMTemplate(item store.VMTemplate) error {
	if item.VCPUs > 128 || item.MemoryGB > 1024 || item.DiskGB > 10000 {
		return errorString("模板容量超出允许范围")
	}
	if item.Network != "" {
		if err := libvirt.ValidateName(item.Network); err != nil {
			return errorString("模板网络名称无效")
		}
	}
	if _, err := osProfileByID(item.OSVariant); err != nil {
		return errorString("模板操作系统配置无效")
	}
	if item.Hostname != "" || item.Username != "" || item.Address != "" || item.Gateway != "" || item.DNS != "" {
		if err := (cloudInitSpec{Hostname: item.Hostname, Username: item.Username, Address: item.Address, Gateway: item.Gateway, DNS: item.DNS}).validate(); err != nil {
			return err
		}
	}
	return nil
}
