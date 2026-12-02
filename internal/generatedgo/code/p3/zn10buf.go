package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v3 = m.G0
	v5 = F___pthread_mutex_lock(m, int32(18740096))
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v9 = F___pthread_mutex_unlock(m, int32(18740096))
		return
	}
}
