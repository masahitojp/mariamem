package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN17Frame_range_n_top14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	var v4 int32
	_ = v4
	F__ZN17Frame_range_n_top18walk_till_non_peerEv(m, l0)
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F__ZN17Frame_scan_cursor14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	var v4 int32
	_ = v4
	F__ZN17Frame_scan_cursor30compute_values_for_current_rowEv(m, l0)
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
