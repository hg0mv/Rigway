package setup

import "testing"

func TestParseRigList(t *testing.T) {
	out := []byte(` Rig #  Mfg                    Model                   Version         Status      Macro
     1  Hamlib                 Dummy                   20221128.0      Stable      RIG_MODEL_DUMMY
  1036  Yaesu                  FT-891                  20230328.7      Stable      RIG_MODEL_FT891
  2029  Elecraft               K3/KX3                  20230309.0      Stable      RIG_MODEL_K3
 25016  Ham Radio Deluxe       HRD Remote              20231201.0      Alpha       RIG_MODEL_HRD
`)
	rigs := ParseRigList(out)
	if len(rigs) != 4 {
		t.Fatalf("got %d rigs: %+v", len(rigs), rigs)
	}
	if r := rigs[1]; r.Model != 1036 || r.Mfg != "Yaesu" || r.Name != "FT-891" || r.Status != "Stable" {
		t.Fatalf("FT-891 parsed as %+v", r)
	}
	if r := rigs[3]; r.Mfg != "Ham Radio Deluxe" || r.Name != "HRD Remote" {
		t.Fatalf("multi-word names parsed as %+v", r)
	}
}

func TestParseCaps(t *testing.T) {
	c := ParseCaps([]byte("Model name:\tFT-891\nSerial speed: 4800..38400 bauds, 8N2 CTS/RTS\n"))
	if c.MinSpeed != 4800 || c.MaxSpeed != 38400 {
		t.Fatalf("caps %+v", c)
	}
}
