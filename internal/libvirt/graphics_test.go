package libvirt

import "testing"

func TestParseGraphics(t *testing.T) {
	got := ParseGraphics(`<domain><devices><graphics type="vnc" port="5901" listen="127.0.0.1" passwd="secret"/><graphics type="spice" port="5902" listen="0.0.0.0"/></devices></domain>`)
	if len(got) != 2 || got[0].Type != "vnc" || !got[0].Password || got[1].Type != "spice" || got[1].Port != 5902 || got[1].Password {
		t.Fatalf("graphics=%#v", got)
	}
}

func TestParseGraphicsPresenceOmitsSecret(t *testing.T) {
	secret := "do-not-render"
	redacted := `<domain><devices><graphics type="vnc" port="5900" listen="127.0.0.1" passwd="` + secret + `"/></devices></domain>`
	got := ParseGraphicsPresence(redacted)
	if len(got) != 1 || !got[0].Password || got[0].Type != "vnc" {
		t.Fatalf("presence = %+v", got)
	}
	plain := ParseGraphics(redacted)
	if len(plain) != 1 || !plain[0].Password {
		t.Fatal("full parser lost the password flag")
	}
	missing := ParseGraphicsPresence(`<domain><devices><graphics type="vnc" port="5900" listen="127.0.0.1"/></devices></domain>`)
	if len(missing) != 1 || missing[0].Password {
		t.Fatal("absent password looked set")
	}
	blank := ParseGraphicsPresence(`<domain><devices><graphics type="spice" passwd="  "/></devices></domain>`)
	if len(blank) != 1 || blank[0].Password {
		t.Fatal("blank password looked set")
	}
	if ParseGraphicsPresence("<not") != nil {
		t.Fatal("unreadable XML reported a display")
	}
}

func TestParseGraphicsKeepsTLSPortOffPlainPort(t *testing.T) {
	got := ParseGraphics(`<domain><devices><graphics type="spice" port="-1" tlsPort="5902" listen="0.0.0.0"/></devices></domain>`)
	if len(got) != 1 || got[0].Type != "spice" || got[0].Port != 0 || got[0].Address != "0.0.0.0" {
		t.Fatalf("tls-only graphics = %#v", got)
	}
	plain := ParseGraphics(`<domain><devices><graphics type="vnc" port="5901" tlsPort="5902" listen="127.0.0.1"/></devices></domain>`)
	if len(plain) != 1 || plain[0].Port != 5901 {
		t.Fatalf("plain port = %#v", plain)
	}
	invalid := ParseGraphics(`<domain><devices><graphics type="spice" port="70000" tlsPort="5902" listen="127.0.0.1"/></devices></domain>`)
	if len(invalid) != 1 || invalid[0].Port != 0 {
		t.Fatalf("invalid plain port = %#v", invalid)
	}
}
