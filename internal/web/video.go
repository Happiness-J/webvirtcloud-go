package web

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type videoDevice struct {
	Model string
	VRAM  int
}

func videoArg(model string, vram int, graphics string) (string, error) {
	switch model {
	case "", "virtio":
		model = "virtio"
	case "qxl", "vga", "none":
	default:
		return "", fmt.Errorf("显卡型号无效")
	}
	if model == "none" {
		if graphics != "none" {
			return "", fmt.Errorf("无头显卡只能与无图形控制台一起使用")
		}
		return "model=none", nil
	}
	if graphics == "none" {
		return "", fmt.Errorf("选择图形控制台时必须配置显卡")
	}
	if vram < 16 || vram > 512 || vram%16 != 0 {
		return "", fmt.Errorf("显存必须是 16 到 512 MiB 之间的 16 倍数")
	}
	return fmt.Sprintf("model=%s,vram=%d", model, vram*1024), nil
}

func videoEditArgs(vm, model string, vram int, graphics string) ([]string, error) {
	value, err := videoArg(model, vram, graphics)
	if err != nil {
		return nil, err
	}
	return []string{vm, "--edit", "--video", value}, nil
}

func parseVideo(xmlText string) videoDevice {
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type string `xml:"type,attr"`
					VRAM int    `xml:"vram,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return videoDevice{}
	}
	item := parsed.Devices.Videos[0]
	return videoDevice{Model: item.Model.Type, VRAM: item.Model.VRAM / 1024}
}

func videoVRAM(value string) int {
	number, _ := strconv.Atoi(value)
	if number == 0 {
		return 64
	}
	return number
}

// emulatedVideo is a graphics adapter that is not virtio. The notice only
// compares the configured model and never changes it. A missing video device
// is not listed.
type emulatedVideo struct {
	Model string
	VRAM  int
}

func emulatedVideoModel(xmlText string) *emulatedVideo {
	device := parseVideo(xmlText)
	model := strings.ToLower(strings.TrimSpace(device.Model))
	if model == "" || model == "virtio" {
		return nil
	}
	return &emulatedVideo{Model: model, VRAM: device.VRAM}
}

// blankVideoVRAM reports a graphics adapter whose model does not state vram.
// Left unset, the framebuffer stays at the hypervisor default. A video device
// without a model, or a model whose vram is missing or not a positive number,
// is marked. A definition that cannot be parsed, or one with no video device,
// is not marked. The result never changes the adapter and is independent of
// whether the model is virtio or emulated.
func blankVideoVRAM(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type string `xml:"type,attr"`
					VRAM string `xml:"vram,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	model := parsed.Devices.Videos[0].Model
	if strings.TrimSpace(model.Type) == "" {
		return false
	}
	value := strings.TrimSpace(model.VRAM)
	if value == "" {
		return true
	}
	number, err := strconv.Atoi(value)
	return err != nil || number <= 0
}

// blankVideoHeads reports a graphics adapter whose model does not state heads.
// Left unset, the display count stays at the hypervisor default, so a
// multi-screen guest does not show how many outputs are attached. A video
// device without a model, or a model whose heads attribute is missing or not
// a positive number, is marked. A definition that cannot be parsed, or one
// with no video device, is not marked. The result never changes the display
// count or the model and is independent of the vram and emulated-model notices.
func blankVideoHeads(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type  string `xml:"type,attr"`
					Heads string `xml:"heads,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	model := parsed.Devices.Videos[0].Model
	if strings.TrimSpace(model.Type) == "" {
		return false
	}
	value := strings.TrimSpace(model.Heads)
	if value == "" {
		return true
	}
	number, err := strconv.Atoi(value)
	return err != nil || number <= 0
}

// blankVideoVGAMem reports a graphics adapter whose model does not state
// vgamem. Left unset, the count of 64 KiB video-memory blocks stays at the
// hypervisor default. A video device without a model, or a model whose
// vgamem attribute is missing or not a positive number, is marked. A
// definition that cannot be parsed, or one with no video device, is not
// marked. The result never changes video memory or the display count and is
// independent of the vram and heads notices.
func blankVideoVGAMem(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type   string `xml:"type,attr"`
					VGAMem string `xml:"vgamem,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	model := parsed.Devices.Videos[0].Model
	if strings.TrimSpace(model.Type) == "" {
		return false
	}
	value := strings.TrimSpace(model.VGAMem)
	if value == "" {
		return true
	}
	number, err := strconv.Atoi(value)
	return err != nil || number <= 0
}

// blankVideoVGAConf reports a graphics adapter whose model does not state
// vgaconf. Left unset, the text console stays on the hypervisor default
// policy. A video device without a model, or a model whose vgaconf attribute
// is missing or blank, is marked. A definition that cannot be parsed, or one
// with no video device, is not marked. The result never changes the adapter
// and is independent of the model, vram, heads, and vgamem notices.
func blankVideoVGAConf(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type    string `xml:"type,attr"`
					VGAConf string `xml:"vgaconf,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	model := parsed.Devices.Videos[0].Model
	if strings.TrimSpace(model.Type) == "" {
		return false
	}
	return strings.TrimSpace(model.VGAConf) == ""
}

// blankVideoPrimary reports a graphics adapter whose model does not set
// primary to yes. Without that, boot output is ambiguous when more than one
// adapter is attached. Any video device that has a model, but whose primary
// attribute is missing, blank, or anything other than yes, is marked. A
// definition that cannot be parsed, or one with no video device, is not
// marked. A video element without a model is ignored. The result never
// changes the adapter and is independent of the model, vram, heads, vgamem,
// and vgaconf notices.
func blankVideoPrimary(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type    string `xml:"type,attr"`
					Primary string `xml:"primary,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if strings.TrimSpace(video.Model.Type) == "" {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(video.Model.Primary), "yes") {
			return true
		}
	}
	return false
}

// blankVideoAccel3D reports a graphics adapter whose model does not set
// accel3d to yes. Without that, drawing stays on the software path. Any
// video device that has a model, but whose accel3d attribute is missing,
// blank, or anything other than yes, is marked. A definition that cannot be
// parsed, or one with no video device, is not marked. A video element without
// a model is ignored. The result never changes the adapter and is independent
// of the model, vram, heads, vgamem, vgaconf, and primary notices.
func blankVideoAccel3D(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type    string `xml:"type,attr"`
					Accel3D string `xml:"accel3d,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if strings.TrimSpace(video.Model.Type) == "" {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(video.Model.Accel3D), "yes") {
			return true
		}
	}
	return false
}

// blankVideoAccel2D reports a graphics adapter whose model does not set
// accel2d to yes. Without that, flat drawing stays on the software path. Any
// video device that has a model, but whose accel2d attribute is missing,
// blank, or anything other than yes, is marked. A definition that cannot be
// parsed, or one with no video device, is not marked. A video element without
// a model is ignored. The result never changes the adapter and is independent
// of the model, vram, heads, primary, accel3d, and edid notices.
func blankVideoAccel2D(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type    string `xml:"type,attr"`
					Accel2D string `xml:"accel2d,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if strings.TrimSpace(video.Model.Type) == "" {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(video.Model.Accel2D), "yes") {
			return true
		}
	}
	return false
}

// blankVideoEDID reports a graphics adapter whose model does not set edid
// to on. Without that, the guest may not read a display identifier. Any
// video device that has a model, but whose edid attribute is missing, blank,
// or anything other than on, is marked. A definition that cannot be parsed,
// or one with no video device, is not marked. A video element without a
// model is ignored. The result never changes the adapter and is independent
// of the model, heads, primary, and accel3d notices.
func blankVideoEDID(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type string `xml:"type,attr"`
					EDID string `xml:"edid,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if strings.TrimSpace(video.Model.Type) == "" {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(video.Model.EDID), "on") {
			return true
		}
	}
	return false
}

// blankVideoVRAM64 reports a graphics adapter whose model does not state
// vram64. Left unset, the 64-bit video-memory window stays at the hypervisor
// default. Any video device that has a model, but whose vram64 attribute is
// missing, blank, or not a positive number, is marked. A definition that
// cannot be parsed, or one with no video device, is not marked. A video
// element without a model is ignored. The result never changes the adapter
// and is independent of the vram and vgamem notices.
func blankVideoVRAM64(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type   string `xml:"type,attr"`
					VRAM64 string `xml:"vram64,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if strings.TrimSpace(video.Model.Type) == "" {
			continue
		}
		value := strings.TrimSpace(video.Model.VRAM64)
		if value == "" {
			return true
		}
		number, err := strconv.Atoi(value)
		if err != nil || number <= 0 {
			return true
		}
	}
	return false
}

// blankVideoRenderNode reports a graphics adapter whose model does not name
// a rendernode. Left unset, rendering falls back to the default node. Any
// video device that has a model, but whose rendernode attribute is missing
// or blank, is marked. A definition that cannot be parsed, or one with no
// video device, is not marked. A video element without a model is ignored.
// The result never changes the adapter and is independent of the accel3d
// and accel2d notices.
func blankVideoRenderNode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type       string `xml:"type,attr"`
					RenderNode string `xml:"rendernode,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if strings.TrimSpace(video.Model.Type) == "" {
			continue
		}
		if strings.TrimSpace(video.Model.RenderNode) == "" {
			return true
		}
	}
	return false
}

// blankVideoBlob reports a virtio graphics adapter whose model does not set
// blob to on. Without that, display resources stay with the hypervisor
// instead of the guest driver. Only a virtio model is considered. A missing
// blob attribute, a blank value, and any value other than on are marked. A
// definition that cannot be parsed, a guest with no video device, and a
// non-virtio adapter are not marked. The result never changes the adapter
// and is independent of the accel3d, edid, and rendernode notices.
func blankVideoBlob(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type string `xml:"type,attr"`
					Blob string `xml:"blob,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil || len(parsed.Devices.Videos) == 0 {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if !strings.EqualFold(strings.TrimSpace(video.Model.Type), "virtio") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(video.Model.Blob), "on") {
			return true
		}
	}
	return false
}
