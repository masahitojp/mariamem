package p7

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN10buf_page_t10make_youngEv(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	v3 = m.G0
	v6 = base.AtomicRmwAnd32_16u(m, l0, int32(178), int32(-17))
	v9 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, l0, int32(30), v9)
	F__ZL20buf_LRU_remove_blockP10buf_page_t(m, l0)
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F__Z17buf_LRU_add_blockP10buf_page_tb(m, l0, int32(0))
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN10buf_page_t5touchEv(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	v6 = base.AtomicLoad32_16u(m, l0, int32(30))
	if v6 == int32(0) {
		v11 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
		base.AtomicStore32_16(m, l0, int32(30), v11)
	} else {
	}
	v15 = base.AtomicLoad32_16u(m, l0, int32(178))
	if v15&int32(16) != 0 {
	} else {
		v20 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
		if v20 != 0 {
			v22 = base.AtomicLoad32_16u(m, l0, int32(30))
			if v22 == int32(0) {
			} else {
				v27 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
				if base.Ui32((v27-v22)&int32(65535)) <= base.Ui32(v20) {
				} else {
					v35 = base.AtomicRmwOr32_16u(m, l0, int32(178), int32(16))
				}
			}
		} else {
			v35 = base.AtomicRmwOr32_16u(m, l0, int32(178), int32(16))
		}
	}
	return base.B2i32(v6 != int32(0))
}
