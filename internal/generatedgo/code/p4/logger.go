package p4

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_logger_rotate(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v4 = l0 + int32(700)
	v5 = F___pthread_mutex_lock(m, v4)
	v6 = F_do_rotate(m, l0)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = F___pthread_mutex_unlock(m, v4)
		return v6
	}
}
