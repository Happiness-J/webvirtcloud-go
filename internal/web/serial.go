package web

import (
	"context"
	"io"
	"strings"

	"github.com/gorilla/websocket"

	"net/http"
	"net/url"
	"time"
	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/store"

	consolepkg "webvirtcloud-go/internal/console"
	"webvirtcloud-go/internal/libvirt"
)

func (s *Server) serialPage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("host"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	vmName := r.PathValue("vm")
	if err := validateSerialName(vmName); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "名称无效", "虚拟机名称无效")
		return
	}
	allowed, accessErr := s.canUseConsole(r, host.ID, vmName)
	if accessErr != nil || !allowed {
		s.renderError(w, r, http.StatusForbidden, "无权打开串口", "当前账号没有该虚拟机的授权。")
		return
	}
	info, err := s.libvirt.DomainInfo(r.Context(), host.ID, vmName)
	if err != nil {
		s.logRequestError(r, "read serial page VM state", err)
		s.renderError(w, r, http.StatusBadGateway, "无法打开串口", "无法读取虚拟机状态，请检查主机连接或查看服务日志。")
		return
	}
	if !consoleAvailable(info["State"]) {
		s.renderError(w, r, http.StatusConflict, "虚拟机未运行", stoppedCaptureMessage("串口"))
		return
	}
	sess, _ := sessionFrom(r.Context())
	token, err := s.tokens.Issue(host.ID, vmName, sess.User.ID, consolepkg.ScopeWebSocket, time.Now())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	wsPath := "/serial/" + url.PathEscape(host.ID) + "/" + url.PathEscape(vmName) + "/ws?token=" + url.QueryEscape(token)
	s.render(w, r, "serial", pageData{Title: "串口终端 · " + vmName, Nav: "vms", Data: map[string]any{"HostID": host.ID, "HostName": host.Name, "VM": vmName, "WSURL": wsPath}})
}

func (s *Server) serialWS(w http.ResponseWriter, r *http.Request) {
	claims, host, token, ok := s.validateConsoleRequest(w, r, consolepkg.ScopeWebSocket)
	if !ok {
		return
	}
	info, err := s.libvirt.DomainInfo(r.Context(), host.ID, claims.VM)
	if err != nil {
		s.logRequestError(r, "read serial VM state", err)
		http.Error(w, "无法读取虚拟机状态", http.StatusBadGateway)
		return
	}
	if !consoleAvailable(info["State"]) {
		http.Error(w, stoppedCaptureMessage("串口"), http.StatusConflict)
		return
	}
	if !s.claimConsoleToken(w, r, token, claims) {
		return
	}
	uri, err := s.hostURI(r.Context(), host)
	if err != nil {
		http.Error(w, "serial backend unavailable", http.StatusBadGateway)
		return
	}
	target, err := command.ResolveTarget(uri)
	if err != nil {
		http.Error(w, "serial backend unavailable", http.StatusBadGateway)
		return
	}
	request := target.Request("virsh", []string{"console", claims.VM, "--safe"}, "", false, 30*time.Minute)
	request.Interactive = true
	if err := s.runner.Validate(request); err != nil {
		s.logRequestError(r, "validate serial console", err)
		http.Error(w, "serial backend unavailable", http.StatusBadGateway)
		return
	}
	upgrader := websocket.Upgrader{CheckOrigin: s.proxy.CheckOrigin}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	guestInput, inputWriter := io.Pipe()
	guestOutput, outputWriter := io.Pipe()
	request.Input = guestInput
	request.Output = outputWriter
	resultCh := make(chan command.Result, 1)
	errCh := make(chan error, 1)
	go func() {
		result, runErr := s.runner.Run(ctx, request)
		_ = outputWriter.Close()
		resultCh <- result
		errCh <- runErr
	}()
	go func() {
		defer inputWriter.Close()
		for {
			_, message, readErr := conn.ReadMessage()
			if readErr != nil {
				cancel()
				return
			}
			if len(message) == 0 {
				continue
			}
			if _, writeErr := inputWriter.Write(message); writeErr != nil {
				cancel()
				return
			}
		}
	}()
	buf := make([]byte, 4096)
	for {
		n, readErr := guestOutput.Read(buf)
		if n > 0 {
			if writeErr := conn.WriteMessage(websocket.TextMessage, append([]byte(nil), buf[:n]...)); writeErr != nil {
				cancel()
				return
			}
		}
		if readErr != nil {
			break
		}
	}
	result := <-resultCh
	runErr := <-errCh
	if runErr != nil && !strings.Contains(result.Output(), "Connected to domain") {
		s.logRequestError(r, "serial console closed", runErr)
		message := strings.TrimSpace(result.Output())
		if message == "" {
			message = "串口连接失败"
		}
		_ = conn.WriteMessage(websocket.TextMessage, []byte(message))
	}
}

func (s *Server) hostURI(ctx context.Context, host store.Host) (string, error) {
	return libvirt.DecryptURI(s.cipher, host)
}

func validateSerialName(name string) error { return libvirt.ValidateName(name) }
