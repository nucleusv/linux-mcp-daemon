package raid

import "testing"

func TestParseRAID(t *testing.T) {
	raw := `Personalities : [raid1] [raid6]
md0 : active (auto-read-only) raid1 vda1[0] vdb1[1]
      100 blocks super 1.2 [2/2] [UU]

md10 : active raid6 vdc1[0] vdd1[1] vde1[2](F) vdf1[3]
      200 blocks super 1.2 [4/3] [UU_U]
      [======>..............]  recovery = 30.4% (30/100) finish=2.0min

md127 : inactive vdg1[0](S)
      400 blocks

unused devices: <none>
`
	got := parse(raw)
	if len(got) != 3 {
		t.Fatalf("got %v", got)
	}
	if got[0].Level != "raid1" || got[0].Mode != "auto-read-only" || got[0].Degraded == nil || *got[0].Degraded != 0 {
		t.Fatalf("healthy: %+v", got[0])
	}
	broken := got[1]
	if broken.Degraded == nil || *broken.Degraded != 1 || broken.Members[2].Flags != "(F)" || broken.Progress == nil || broken.Progress.Operation != "recovery" || broken.Progress.Percent == nil || *broken.Progress.Percent != 30.4 {
		t.Fatalf("degraded: %+v", broken)
	}
	if got[2].State != "inactive" || got[2].Members[0].Flags != "(S)" || got[2].Degraded != nil {
		t.Fatalf("inactive: %+v", got[2])
	}
}
