package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNK10Alter_info19algorithm_is_nocopyEPK3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	return base.B2i32(base.Ui32(v2-int32(2)) < base.Ui32(int32(3)))
}
func F__ZNK10Eq_creator11create_swapEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(448))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l3
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16363304)
			v51 = v43 | v44
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18769668)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 440, 4))) = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16230468)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16229556)
		} else {
		}
		return v11
	}
}
func F__ZNK10Ge_creator11create_swapEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l3
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16363304)
			v51 = v43 | v44
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18769668)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16234312)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16233400)
		} else {
		}
		return v11
	}
}
func F__ZNK10Ne_creator6symbolEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(8802712)
	} else {
		v5 = int32(8801382)
	}
	return v5
}
func F__ZNK10Sys_var_tz17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		return v11
	}
}
func F__ZNK10recv_sys_t15report_progressEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 8)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	if v12 == v14 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v10
		F__Z21sql_print_informationPKcz(m, int32(8497300), v7)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			m.G0 = v7 + int32(48)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(32))), 0, 4))) = v10
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = v14
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739400, 0, 8)))
		if base.Ui64(v25) < base.Ui64(v12) {
			v27 = v12
		} else {
			v27 = v25
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8))) = v27
		F__Z21sql_print_informationPKcz(m, int32(8497193), v7+int32(16))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return
		} else {
			m.G0 = v7 + int32(48)
			return
		}
	}
}
func F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	v4 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 == v4 {
		if l2 == int32(0) {
			v69 = v4
			return v69
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(41)
			return int32(0)
		}
	} else {
		v16 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))))
		v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))))
		v24 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v16|v17<<(uint(int64(32))%64), int32(2), int32(0), int32(10), l1, l2)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 == int32(0) {
				v69 = v4
			} else {
				v34 = base.AtomicLoad32_16u(m, v24, int32(30))
				if v34 == int32(0) {
					v39 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
					base.AtomicStore32_16(m, v24, int32(30), v39)
				} else {
				}
				v43 = base.AtomicLoad32_16u(m, v24, int32(178))
				if v43&int32(16) != 0 {
				} else {
					v48 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
					if v48 != 0 {
						v50 = base.AtomicLoad32_16u(m, v24, int32(30))
						if v50 == int32(0) {
						} else {
							v55 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
							if base.Ui32((v55-v50)&int32(65535)) <= base.Ui32(v48) {
							} else {
								v63 = base.AtomicRmwOr32_16u(m, v24, int32(178), int32(16))
							}
						}
					} else {
						v63 = base.AtomicRmwOr32_16u(m, v24, int32(178), int32(16))
					}
				}
				v69 = v24
			}
			return v69
		}
	}
}
func F__ZNK11Foreign_key5cloneEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	v9 = m.G0
	goto L1
L1:
	;
	v11 = F_alloc_root(m, l1, int32(132))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	v21 = m.G0
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16782016)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v22
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v26
	v28 = int32(12)
	v32 = int32(28)
	base.Simd_p_fx440(m, l0, v11)
	v36 = int32(44)
	v40 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v11+v36, l0+v36, l1)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	return v11
L10:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v44
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	v47 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 69, 1))) = uint8(v47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 1))) = uint8(v46)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 70, 1))) = uint8(v50)
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 71, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 71, 1))) = uint8(v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v54
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 8))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v59 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v66 = v58
	v67 = v59
	v68 = v58 + int32(4)
	goto L14
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16782036)
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 8))) = v98
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 8))) = v100
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 8))) = v102
	v104 = int32(108)
	v108 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v11+v104, l0+v104, l1)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L25
	}
L14:
	;
	goto L16
L15:
	;
	goto L13
L16:
	;
	v71 = F_alloc_root(m, l1, int32(16))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v71 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v79 = int32(0)
	base.Simd_p_fx0(m, v67, v71)
	goto L23
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v71
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	if v87 != 0 {
		v66 = v84
		v67 = v87
		v68 = v84 + int32(4)
		goto L14
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 4))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 124, 4))) = v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4)))
	if v117 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v124 = v116
	v125 = v117
	v126 = v116 + int32(4)
	goto L29
L27:
	;
	goto L28
L28:
	;
	goto L9
L29:
	;
	goto L31
L30:
	;
	goto L28
L31:
	;
	v129 = F_alloc_root(m, l1, int32(16))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v129 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L5
	} else {
		goto L35
	}
L34:
	;
	goto L32
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v137 = int32(0)
	base.Simd_p_fx0(m, v125, v129)
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v129
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v145 != 0 {
		v124 = v142
		v125 = v145
		v126 = v142 + int32(4)
		goto L29
	} else {
		goto L39
	}
L39:
	;
	goto L30
}
func F__ZNK11Sys_var_bit17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 1))) = uint8(base.B2i32(v3 != int64(0)))
	return l1 + int32(10536)
}
func F__ZNK11Type_holder21type_extra_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3
	return
}
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	v11 = m.G0
	v13 = v11 - int32(560)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v15 == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v19 = l5 + l6
		if base.Ui32(v19) <= base.Ui32(v18) {
			m.G0 = v13 + int32(560)
			return
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 104, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, v18, v19, int32(2))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				if v24+v18 == v19 {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if base.Ui32(v19) <= base.Ui32(v62) {
						m.G0 = v13 + int32(560)
						return
					} else {
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if v64&int32(1) == int32(0) {
							m.G0 = v13 + int32(560)
							return
						} else {
							if l1 == int32(0) {
								v71 = m.G1
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(372))), 0, 4)))
								v75 = v74
							} else {
								v75 = l1
							}
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2516, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1168, 4)))
							v80 = v13 + int32(36)
							v82 = int32(512)
							base.MemoryFill(m, v80, int32(0), v82)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = l4
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = l6
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4))) = l5
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(16060348)
							v90 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v80, v82, l5, l6, l4)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v80
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l3
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v75, int32(0), int32(1292), v78, v13+int32(16))
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return
								} else {
									m.G0 = v13 + int32(560)
									return
								}
							}
						}
					}
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
					if v30 != int32(1) {
						m.G0 = v13 + int32(560)
						return
					} else {
						if l1 == int32(0) {
							v35 = m.G1
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(372))), 0, 4)))
							v39 = v38
						} else {
							v39 = l1
						}
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2516, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1168, 4)))
						v44 = v13 + int32(36)
						v46 = int32(512)
						base.MemoryFill(m, v44, int32(0), v46)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = l6
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4))) = l5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(16060348)
						v54 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v44, v46, l5, l6, l4)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l3
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v39, int32(1), int32(1292), v42, v13)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return
							} else {
								m.G0 = v13 + int32(560)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		if v30 != int32(1) {
			m.G0 = v13 + int32(560)
			return
		} else {
			if l1 == int32(0) {
				v35 = m.G1
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(372))), 0, 4)))
				v39 = v38
			} else {
				v39 = l1
			}
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2516, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1168, 4)))
			v44 = v13 + int32(36)
			v46 = int32(512)
			base.MemoryFill(m, v44, int32(0), v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = l6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4))) = l5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(16060348)
			v54 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v44, v46, l5, l6, l4)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l3
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v39, int32(1), int32(1292), v42, v13)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return
				} else {
					m.G0 = v13 + int32(560)
					return
				}
			}
		}
	}
}
func F__ZNK12dict_index_t14get_n_nullableEm(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v74 int32
	_ = v74
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = int32(1023)
	v13 = int32(base.Ui32(v9)>>(uint(int32(10))%32)) & v12
	v15 = v9 & v12
	if base.Ui32(l1) < base.Ui32(v15) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v18 = v15 - l1
		if base.Ui32(int32(5)) <= base.Ui32(v18) {
			v28 = v18 & int32(3)
			if v28 != 0 {
				v30 = v28
			} else {
				v30 = int32(4)
			}
			v35 = v17 + l1*int32(12)
			v37 = v30 + l1 - v15
			v39, v39__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v13)
			for {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(36))), 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(24))), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(12))), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v53 = int32(0)
				v70, v70__h = base.Simd_p_fx181(m, v52, v51, v48, v45, v39, v39__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
				v74 = v37 + int32(4)
				if v74 != 0 {
					v35 = v35 + int32(48)
					v37 = v74
					v39, v39__h = v70, v70__h
					continue
				} else {
					break
				}
				break
			}
			v77, v77__h = base.Simd_p_fx96(m, v70, v70__h)
			v84 = l1 + (v18 - v30)
			__sv1, __sv1__h = base.Simd_p_fx97(m, v77, v77__h)
			v85 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
		} else {
			v84 = l1
			v85 = v13
		}
		v95 = v17 + v84*int32(12)
		v97 = v85
		v98 = v15 - v84
		for {
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
			v107 = int32(1)
			v111 = v97 + int32(base.Ui32(v104)>>(uint(int32(8))%32))&v107 - v107
			v115 = v98 - v107
			if v115 != 0 {
				v95 = v95 + int32(12)
				v97 = v111
				v98 = v115
				continue
			} else {
				break
			}
			break
		}
		v118 = v111
	} else {
		v118 = v13
	}
	return v118
}
func F__ZNK12dict_table_t14is_stats_tableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8464872, 0, 1))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))))
	if v7 == int32(0) {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v31-v30 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	goto L1
L3:
	;
	if v6 != v7 {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v15 = v2 + int32(1)
	v16 = int32(8464873)
	goto L5
L5:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v20 == int32(0) {
		v30 = v19
		v31 = v20
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v30 = v19
	v31 = v20
	goto L2
L7:
	;
	v23 = int32(1)
	if v19 == v20 {
		v15 = v15 + v23
		v16 = v16 + v23
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	return int32(1)
L10:
	;
	goto L11
L11:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8464794, 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))))
	if v41 == int32(0) {
		v64 = v40
		v65 = v41
		goto L13
	} else {
		goto L14
	}
L12:
	;
	return base.B2i32(v65-v64 == int32(0))
L13:
	;
	goto L12
L14:
	;
	if v40 != v41 {
		v64 = v40
		v65 = v41
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v49 = v2 + int32(1)
	v50 = int32(8464795)
	goto L16
L16:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v54 == int32(0) {
		v64 = v53
		v65 = v54
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v64 = v53
	v65 = v54
	goto L13
L18:
	;
	v57 = int32(1)
	if v53 == v54 {
		v49 = v49 + v57
		v50 = v50 + v57
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
}
func F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	v12 = m.G0
	v14 = v12 - int32(160)
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 152, 8))) = l0
	goto L2
L1:
	;
	m.G0 = v14 + int32(160)
	return v307
L2:
	;
	if base.I32_wrap_i64(l0) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v301 = F__ZN2ib4warnD2Ev(m, v267)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L105
	} else {
		goto L107
	}
L4:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L105
	} else {
		goto L106
	}
L5:
	;
	v261 = v14 + int32(12)
	base.MemoryFill(m, v261, int32(0), int32(140))
	v267 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v261)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L4
	} else {
		goto L100
	}
L6:
	;
	v252 = F__Z21buf_page_is_corruptedbPKhj(m, base.B2i32(l1 != int64(-1)), v243, v246)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L4
	} else {
		goto L99
	}
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(54))), 0, 4)))
	v23 = int32(16)
	v28 = int32(8)
	v32 = int32(base.Ui32((v22^base.I32_rotr(v22, v23))&int32(-16711936))>>(uint(v28)%32)) ^ base.I32_rotr(v22, v28)
	if v32&v23 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	if v133&int32(16) != 0 {
		v243 = l3
		v246 = v133
		goto L6
	} else {
		goto L54
	}
L10:
	;
	if v22 != int32(-1) {
		v243 = l3
		v246 = v32
		goto L6
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if v22 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L5
L14:
	;
	v243 = l3
	v246 = int32(0)
	goto L6
L15:
	;
	goto L16
L16:
	;
	v41 = v32 & int32(33)
	if v32&int32(-67584) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32(int32(262143)) < base.Ui32(v32) {
		goto L5
	} else {
		goto L36
	}
L18:
	;
	if v41 == int32(32) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v49 = int32(base.Ui32(v32)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v49)%32)&int32(38) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v57 = base.B2i32(base.Ui32(v49) <= base.Ui32(int32(5)))
	goto L22
L21:
	;
	v57 = int32(0)
	goto L22
L22:
	;
	if v57 != 0 {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	if v32&int32(512) != 0 {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v63 = int32(base.Ui32(v32)>>(uint(int32(1))%32)) & int32(7)
	if v63 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v41 != int32(33) {
		goto L17
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if l0 == int64(0) {
		v243 = l3
		v246 = v32
		goto L6
	} else {
		goto L33
	}
L28:
	;
	if v49 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v67 = v49
	goto L31
L30:
	;
	v67 = int32(5)
	goto L31
L31:
	;
	if base.Ui32(v67) < base.Ui32(v63) {
		goto L17
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	if v49 == int32(0) {
		v243 = l3
		v246 = v32
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v74 != int32(16384) {
		v243 = l3
		v246 = v32
		goto L6
	} else {
		goto L35
	}
L35:
	;
	goto L17
L36:
	;
	if v41 == int32(32) {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	v83 = int32(6144)
	if v32&v83 == v83 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	v88 = int32(base.Ui32(v32) >> (uint(int32(6)) % 32))
	v92 = int32(base.Ui32(v32)>>(uint(int32(7))%32)) & int32(15)
	if (v88^base.B2i32(v92 != int32(0)))&int32(1) != 0 {
		goto L5
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(int32(9)) < base.Ui32(v92) {
		goto L5
	} else {
		goto L40
	}
L40:
	;
	v103 = int32(base.Ui32(v32)>>(uint(int32(13))%32)) & int32(15)
	if int32(1)<<(uint(v103)%32)&int32(38) != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v111 = base.B2i32(base.Ui32(v103) <= base.Ui32(int32(5)))
	goto L43
L42:
	;
	v111 = int32(0)
	goto L43
L43:
	;
	if v111 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	if v32&int32(65536) != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v117 = int32(base.Ui32(v32)>>(uint(int32(1))%32)) & int32(7)
	if v117 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v41 != int32(33) {
		goto L5
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v243 = l3
	v246 = v88<<(uint(int32(16))%32)&int32(65536) | (v32&int32(47) | v103<<(uint(int32(6))%32))
	goto L6
L49:
	;
	if v103 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v121 = v103
	goto L52
L51:
	;
	v121 = int32(5)
	goto L52
L52:
	;
	if base.Ui32(v121) < base.Ui32(v117) {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	goto L48
L54:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v139 = l4 + v138
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	if v140 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	if v226&int32(16) != 0 {
		goto L93
	} else {
		goto L94
	}
L56:
	;
	v202 = int32(8)
	v208 = (v136<<(uint(v202)%32) | int32(base.Ui32(v136)>>(uint(v202)%32))) & int32(65535)
	if v208 == int32(37401) {
		goto L55
	} else {
		goto L87
	}
L57:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
	if v143 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 26, 4)))
	if v146 == int32(0) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v149 = int32(0)
	v154 = int32(base.Ui32(v133)>>(uint(int32(1))%32)) & int32(7)
	if v154 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v157 = int32(512) << (uint(v154) % 32)
	goto L62
L61:
	;
	v157 = v149
	goto L62
L62:
	;
	v158 = F__Z31fil_space_verify_crypt_checksumPKhm(m, l3, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	if v158 == int32(0) {
		v307 = v149
		goto L1
	} else {
		goto L64
	}
L64:
	;
	if v136 != int32(6546) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v307 = int32(1)
	goto L1
L66:
	;
	goto L67
L67:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	if v165&int32(14) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v171 = v165 & int32(16)
	goto L70
L69:
	;
	v171 = int32(1)
	goto L70
L70:
	;
	if v171 == int32(0) {
		v307 = v149
		goto L1
	} else {
		goto L71
	}
L71:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	if v175&int32(16) != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v198 != 0 {
		goto L82
	} else {
		goto L83
	}
L73:
	;
	v181 = v175&int32(15) - int32(3)
	if base.Ui32(v181) < base.Ui32(int32(5)) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	v192 = int32(base.Ui32(v175)>>(uint(int32(1))%32)) & int32(7)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v192 != 0 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181<<(uint(int32(2))%32))), 16876320, 4)))
	v187 = v186
	goto L78
L77:
	;
	v187 = int32(0)
	goto L78
L78:
	;
	v198 = v187
	goto L72
L79:
	;
	v196 = int32(512) << (uint(v192) % 32)
	goto L81
L80:
	;
	v196 = v195
	goto L81
L81:
	;
	v198 = v196
	goto L72
L82:
	;
	base.MemoryCopy(m, v139, l3, v198)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v200 = F__Z17fil_space_decryptPK11fil_space_tPhS2_(m, l2, l4, v139)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L4
	} else {
		goto L85
	}
L85:
	;
	if v200 != 0 {
		goto L55
	} else {
		goto L86
	}
L86:
	;
	v307 = v149
	goto L1
L87:
	;
	if v208 != int32(34354) {
		v243 = l3
		v246 = v133
		goto L6
	} else {
		goto L88
	}
L88:
	;
	v217 = int32(base.Ui32(v133)>>(uint(int32(1))%32)) & int32(7)
	if v217 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v219 = int32(512) << (uint(v217) % 32)
	goto L91
L90:
	;
	v219 = v138
	goto L91
L91:
	;
	if v219 == int32(0) {
		goto L55
	} else {
		goto L92
	}
L92:
	;
	base.MemoryCopy(m, v139, l3, v219)
	goto L55
L93:
	;
	v234 = F__Z19fil_page_decompressPhS_j(m, l4, v139, v226)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L4
	} else {
		goto L96
	}
L94:
	;
	if v226&int32(14) == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v307 = int32(0)
	goto L1
L96:
	;
	v236 = int32(0)
	if v234 == v236 {
		v307 = v236
		goto L1
	} else {
		goto L97
	}
L97:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v234 == v240 {
		v307 = v236
		goto L1
	} else {
		goto L98
	}
L98:
	;
	v243 = v139
	v246 = v133
	goto L6
L99:
	;
	v307 = base.B2i32(v252 == int32(0))
	goto L1
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(8925630)
	v271 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v267, v14)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L4
	} else {
		goto L101
	}
L101:
	;
	v275 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v271, v14+int32(152))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L4
	} else {
		goto L102
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(8919028)
	v279 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v275, v14)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L4
	} else {
		goto L103
	}
L103:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = base.I64_extend_i32_u(v32)
	v283 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v279, v14)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L4
	} else {
		goto L104
	}
L104:
	;
	goto L3
L105:
	;
	return int32(0)
L106:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L107:
	;
	v307 = int32(0)
	goto L1
}
func F__ZNK13ErrConvDQName11lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 516, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v12 != 0 {
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(46)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = base.I64_rotl(v13, int64(32))
		v23 = l1 + int32(4)
		v26 = F_my_snprintf(m, v23, int32(512), int32(8505069), v9)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			v30 = v26
			v31 = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
			m.G0 = v9 + int32(32)
			return
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		v30 = v28
		v31 = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
		m.G0 = v9 + int32(32)
		return
	}
}
func F__ZNK13Key_part_spec18check_key_for_blobEPK7handler(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v11 = v9 & int64(1024)
	if v11 == int64(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 440, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v14
			F_my_error(m, int32(1073), int32(0), v7)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(16)
				return base.B2i32(v11 == int64(0))
			}
		}
	} else {
		m.G0 = v7 + int32(16)
		return base.B2i32(v11 == int64(0))
	}
}
func F__ZNK13Time_zone_utc15gmt_sec_to_TIMEEP13st_mysql_timel(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = base.I64_extend_i32_s(l2)
	v13 = v4 + int32(-48)
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(-56))), 0, 8)))
	v15 = F___secs_to_tm(m, v14, v13)
	mBase = m.M
	if v15 < int32(0) {
		v18 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(61)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = int32(15921811)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = int64(0)
	}
	v28 = v4 + int32(-48)
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v29
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v29)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	v37 = base.I32_rem_s(v33+int32(1900), int32(10000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v39 + int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v53&int32(-2) == int32(60) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(59)
	} else {
	}
	m.G0 = v6 - int32(-64)
	return
}
func F__ZNK13sp_instr_stmt10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))))
	return (v2 ^ int32(-1)) & int32(1)
}
func F__ZNK14Sql_cmd_signal16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	return int32(129)
}
func F__ZNK14Sys_var_plugin17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v4+int32(1800))), 0, 4)))
	if v8 == int32(0) {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		v16 = F_strmake_root(m, v13, v14, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return v16
		}
	}
}
func F__ZNK14partition_info24error_if_requires_valuesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v8 - int32(1) {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(8757402)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(8783398)
		F_my_error(m, int32(1479), int32(0), v6+int32(16))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v32 = int32(1)
			m.G0 = v6 + int32(32)
			return v32
		}
	default:
		v32 = int32(0)
		m.G0 = v6 + int32(32)
		return v32
	case 2:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(8756175)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8724459)
		F_my_error(m, int32(1479), int32(0), v6)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v32 = int32(1)
			m.G0 = v6 + int32(32)
			return v32
		}
	}
}
func F__ZNK15Vers_parse_info16check_sys_fieldsERK15Lex_ident_tableRK12Lex_ident_dbP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = int32(1)
	v15 = F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db(m, l0, l1, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v93 = v14
			m.G0 = v12 + int32(32)
			return v93
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
			if v20 == int32(0) {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v57
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v56
				F_my_error(m, int32(4126), int32(0), v12)
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					return int32(0)
				} else {
					v93 = v14
					m.G0 = v12 + int32(32)
					return v93
				}
			} else {
				v23 = int32(0)
				v27 = v23
				v28 = v23
				v29 = v20
				v32 = v19
				for {
					if v28 != 0 {
						v34 = v28
					} else {
						v34 = v29
					}
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4)))
					if v35&int32(268435456) != 0 {
						v38 = v34
					} else {
						v38 = v28
					}
					if v27 != 0 {
						v39 = v27
					} else {
						v39 = v29
					}
					if v35&int32(134217728) != 0 {
						v42 = v39
					} else {
						v42 = v27
					}
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
					if v44 != 0 {
						v27 = v42
						v28 = v38
						v29 = v44
						v32 = v43
						continue
					} else {
						break
					}
					break
				}
				if v42 == int32(0) {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v56
					F_my_error(m, int32(4126), int32(0), v12)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v93 = v14
						m.G0 = v12 + int32(32)
						return v93
					}
				} else {
					if v38 != 0 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 756, 4)))
						v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v64)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							if v67 == int32(0) {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8890976)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v71
								F_my_error(m, int32(4110), int32(0), v12+int32(16))
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									v93 = v14
									m.G0 = v12 + int32(32)
									return v93
								}
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
								v85 = m.T0[v84].(func(*base.Module, int32, int32, int32, int32) int32)(m, v67, l1, v42, v38)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									v93 = v85
									m.G0 = v12 + int32(32)
									return v93
								}
							}
						}
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v56
						F_my_error(m, int32(4126), int32(0), v12)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							v93 = v14
							m.G0 = v12 + int32(32)
							return v93
						}
					}
				}
			}
		}
	}
}
func F__ZNK15mtr_memo_slot_t7releaseEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.I32_popcnt(v5) != int32(1) {
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v94 = int32(1)
		v96 = base.AtomicRmwSub32(m, v93, int32(180), v94)
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		switch v97 - v94 {
		case 0:
			v102 = base.AtomicRmwSub32(m, v93, int32(156), int32(1))
			if v102 != int32(-2147483647) {
				return
			} else {
				F__ZN14ssux_lock_implILb1EE4wakeEv(m, v93+int32(32))
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					return
				} else {
					return
				}
			}
		default:
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 4)))
			v113 = v97 & int32(4)
			if v113 != 0 {
				v114 = int32(-65536)
			} else {
				v114 = int32(-1)
			}
			v115 = v109 + v114
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 4))) = v115
			if v115 != 0 {
				return
			} else {
				v118 = v93 + int32(32)
				v119 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v93, int32(164), 4))), uint32(v119))
				if v113 != 0 {
					v122 = int32(3)
					v124 = base.AtomicRmwSub32(m, v118, int32(0), v122)
					if v124 != v122 {
						F__ZN14srw_mutex_implILb1EE4wakeEv(m, v118)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return
						} else {
							return
						}
					} else {
						return
					}
				} else {
					v127 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v93, int32(156), 4))), uint32(v127))
					v130 = int32(3)
					v132 = base.AtomicRmwSub32(m, v93, int32(32), v130)
					if v132 == v130 {
						return
					} else {
						F__ZN14srw_mutex_implILb1EE4wakeEv(m, v118)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		case 7:
			return
		}
	} else {
		switch base.I32_ctz(v5) - int32(5) {
		case 0:
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v15 = base.AtomicRmwSub32(m, v12, int32(124), int32(1))
			if v15 != int32(-2147483647) {
				return
			} else {
				F__ZN14ssux_lock_implILb1EE4wakeEv(m, v12)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					return
				}
			}
		case 1, 2:
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4)))
			if v5 == int32(128) {
				v26 = int32(-65536)
			} else {
				v26 = int32(-1)
			}
			v27 = v21 + v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = v27
			if v27 != 0 {
				return
			} else {
				v29 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(132), 4))), uint32(v29))
				if v5 == int32(128) {
					v34 = int32(3)
					v36 = base.AtomicRmwSub32(m, v20, int32(0), v34)
					if v36 != v34 {
						F__ZN14srw_mutex_implILb1EE4wakeEv(m, v20)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return
						} else {
							return
						}
					} else {
						return
					}
				} else {
					v39 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(124), 4))), uint32(v39))
					v42 = int32(3)
					v44 = base.AtomicRmwSub32(m, v20, v39, v42)
					if v44 == v42 {
						return
					} else {
						F__ZN14srw_mutex_implILb1EE4wakeEv(m, v20)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		case 3:
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v49, int32(88), 4))), uint32(v50))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 128, 4))) = int32(0)
			v57 = v53 + int32(96)
			for {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
				v69 = int32(1)
				v73 = v68 & int32(2147483647)
				if v73 != v69 {
					v76 = v68 - v69
				} else {
					v76 = int32(0)
				}
				if v73 != int32(2147483647) {
					v80 = v76
				} else {
					v80 = int32(0)
				}
				v82 = base.AtomicRmwCmpxchg32(m, v57, int32(0), v68, v80)
				if v82 != v68 {
					continue
				} else {
					break
				}
				break
			}
			if v80 != 0 {
			} else {
				v84 = int32(0)
				if base.B2i32(v67 == v84)&base.B2i32(v84 <= v68) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v57, v73)
					mBase = m.M
				}
			}
			return
		default:
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v94 = int32(1)
			v96 = base.AtomicRmwSub32(m, v93, int32(180), v94)
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			switch v97 - v94 {
			case 0:
				v102 = base.AtomicRmwSub32(m, v93, int32(156), int32(1))
				if v102 != int32(-2147483647) {
					return
				} else {
					F__ZN14ssux_lock_implILb1EE4wakeEv(m, v93+int32(32))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return
					} else {
						return
					}
				}
			default:
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 4)))
				v113 = v97 & int32(4)
				if v113 != 0 {
					v114 = int32(-65536)
				} else {
					v114 = int32(-1)
				}
				v115 = v109 + v114
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 4))) = v115
				if v115 != 0 {
					return
				} else {
					v118 = v93 + int32(32)
					v119 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v93, int32(164), 4))), uint32(v119))
					if v113 != 0 {
						v122 = int32(3)
						v124 = base.AtomicRmwSub32(m, v118, int32(0), v122)
						if v124 != v122 {
							F__ZN14srw_mutex_implILb1EE4wakeEv(m, v118)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return
							} else {
								return
							}
						} else {
							return
						}
					} else {
						v127 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v93, int32(156), 4))), uint32(v127))
						v130 = int32(3)
						v132 = base.AtomicRmwSub32(m, v93, int32(32), v130)
						if v132 == v130 {
							return
						} else {
							F__ZN14srw_mutex_implILb1EE4wakeEv(m, v118)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			case 7:
				return
			}
		}
	}
}
func F__ZNK16Parser_templates3OR7I21Optimizer_hint_parserNS1_16Index_level_hintENS1_16Table_level_hintENS1_12Qb_name_hintENS1_23Max_execution_time_hintENS1_13Semijoin_hintENS1_13Subquery_hintENS1_15Join_order_hintEEcvbEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v23 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v15&int32(1) != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v18 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	return int32(1)
L8:
	;
	return v148
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v46 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v26 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v29 = int32(1)
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v32 = int32(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if (v30|(base.B2i32(v31 == v32)|base.B2i32(v34 == v32)))&v29 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v41&int32(1) != 0 {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v44 != 0 {
		v148 = v29
		goto L8
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	goto L9
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v60 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v49 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v52 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v55 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	return int32(1)
L22:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	if v74 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v63 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v66 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v69 == int32(0) {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	return int32(1)
L27:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	if v97 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L28:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v77 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v80 = int32(1)
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 1))))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v83 = int32(0)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if (v81|(base.B2i32(v82 == v83)|base.B2i32(v85 == v83)))&v80 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 1))))
	if v92&int32(1) != 0 {
		goto L27
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	if v95 != 0 {
		v148 = v80
		goto L8
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	goto L27
L35:
	;
	v124 = int32(0)
	v126 = l0 + int32(460)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	if v127 == v124 {
		v146 = v124
		goto L43
	} else {
		goto L44
	}
L36:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v100 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
	v104 = int32(0)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
	if base.B2i32(v103 != v104)&base.B2i32(v106 != v104)&base.B2i32(v110 != v104) == v104 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	if v116 == int32(0) {
		goto L35
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
	if v119 == int32(0) {
		goto L35
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	return int32(1)
L43:
	;
	v148 = v146
	goto L8
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 4)))
	if v130 == int32(0) {
		v146 = v124
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 32, 4)))
	v134 = int32(0)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 44, 4)))
	if base.B2i32(v133 == v134)|base.B2i32(v136 == v134) != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 60, 1))))
	if v140&int32(1) != 0 {
		v146 = v124
		goto L43
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 72, 4)))
	v146 = base.B2i32(v143 != int32(0))
	goto L43
L49:
	;
	goto L48
}
func F__ZNK16Security_context17priv_user_matchesEPKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v4 == v3 {
		v58 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v58
L2:
	;
	v7 = int32(12)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v7)), 0, 1))))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v7)), 0, 1))))
	if v14 == int32(0) {
		v37 = v13
		v38 = v14
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v38-v37 != 0 {
		v58 = v3
		goto L1
	} else {
		goto L11
	}
L4:
	;
	goto L3
L5:
	;
	if v13 != v14 {
		v37 = v13
		v38 = v14
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v60 = int32(13)
	v22 = l1 + v60
	v23 = l0 + v60
	goto L7
L7:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v27 == int32(0) {
		v37 = v26
		v38 = v27
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v37 = v26
	v38 = v27
	goto L4
L9:
	;
	v30 = int32(1)
	if v26 == v27 {
		v22 = v22 + v30
		v23 = v23 + v30
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v40 = int32(1041)
	v41 = l0 + v40
	v44 = l1 + v40
	v45 = F_strlen(m, v44)
	mBase = m.M
	v46 = F_strlen(m, v41)
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v44, v45, v41, v46, int32(0))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	v58 = base.B2i32(v51 == int32(0))
	goto L1
}
func F__ZNK16fmt_locale_comma11do_groupingEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v3)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v5)
	return
}
func F__ZNK17Column_definition17pack_flag_numericEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v7 = int32(4)
	return int32(base.Ui32(v2)>>(uint(int32(5))%32))&int32(1) | int32(base.Ui32(v2)>>(uint(v7)%32))&v7 ^ int32(3)
}
func F__ZNK19Field_sys_refcursor12type_handlerEv(m *base.Module, l0 int32) int32 {
	return int32(18763528)
}
func F__ZNK19Materialized_cursor7is_openEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
	return base.B2i32(v2 != int32(0))
}
func F__ZNK19Vers_type_timestamp16check_sys_fieldsERK25st_mysql_const_lex_stringPK17Column_definitionS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v10 != int32(18769956) {
		v31 = l2
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8890976)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v32
		F_my_error(m, int32(4110), int32(0), v8)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			v44 = int32(1)
			m.G0 = v8 + int32(16)
			return v44
		}
	} else {
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		if v13 != int64(26) {
			v31 = l2
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8890976)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v32
			F_my_error(m, int32(4110), int32(0), v8)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				v44 = int32(1)
				m.G0 = v8 + int32(16)
				return v44
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 756, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v19 != l0 {
					v31 = l3
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8890976)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v32
					F_my_error(m, int32(4110), int32(0), v8)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v44 = int32(1)
						m.G0 = v8 + int32(16)
						return v44
					}
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					if v24 != int32(18769956) {
						v31 = l3
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8890976)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v32
						F_my_error(m, int32(4110), int32(0), v8)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							v44 = int32(1)
							m.G0 = v8 + int32(16)
							return v44
						}
					} else {
						v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
						if v28 == int64(26) {
							v44 = int32(0)
							m.G0 = v8 + int32(16)
							return v44
						} else {
							v31 = l3
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8890976)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v32
							F_my_error(m, int32(4110), int32(0), v8)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								v44 = int32(1)
								m.G0 = v8 + int32(16)
								return v44
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK20Sys_var_charptr_fscs7charsetEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2480, 4)))
	return v3
}
func F__ZNK20XA_prepare_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	return base.B2i32(v2 != int32(-1))
}
func F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v6 = F_my_hash_search(m, l0, v4, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			if v10 != 0 {
				v24 = v10
				return v24
			} else {
				v13 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l1, l2, int32(11))
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					if v13 == int32(0) {
						return int32(0)
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						F__Z13plugin_unlockP3THDP13st_plugin_int(m, l1, v13)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return int32(0)
						} else {
							v24 = v21
							return v24
						}
					}
				}
			}
		} else {
			v13 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l1, l2, int32(11))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					return int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
					F__Z13plugin_unlockP3THDP13st_plugin_int(m, l1, v13)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v24 = v21
						return v24
					}
				}
			}
		}
	}
}
func F__ZNK21Optimizer_hint_parser13Semijoin_hint11append_argsEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v7 != int32(18586424) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = v7
	goto L4
L2:
	;
	goto L3
L3:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v49 != int32(18586424) {
		goto L21
	} else {
		goto L22
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v6) < base.Ui32(v16) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v20 = F__ZN6String6appendEPKcm(m, l2, int32(8930938), int32(2))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	switch v22 - int32(269) {
	case 0:
		goto L12
	case 1:
		goto L14
	case 2:
		goto L13
	case 3:
		goto L15
	default:
		goto L11
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v41 != int32(18586424) {
		v11 = v41
		goto L4
	} else {
		goto L20
	}
L12:
	;
	v39 = F__ZN6String6appendEPKcm(m, l2, int32(8753179), int32(15))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L19
	}
L13:
	;
	v35 = F__ZN6String6appendEPKcm(m, l2, int32(8757450), int32(9))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L18
	}
L14:
	;
	v31 = F__ZN6String6appendEPKcm(m, l2, int32(8765969), int32(10))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	v27 = F__ZN6String6appendEPKcm(m, l2, int32(8723166), int32(11))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L11
L18:
	;
	goto L11
L19:
	;
	goto L11
L20:
	;
	goto L5
L21:
	;
	v53 = v49
	goto L24
L22:
	;
	goto L23
L23:
	;
	return
L24:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v6) < base.Ui32(v58) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v62 = F__ZN6String6appendEPKcm(m, l2, int32(8930938), int32(2))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L9
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	switch v64 - int32(269) {
	case 0:
		goto L31
	case 1:
		goto L33
	case 2:
		goto L32
	case 3:
		goto L34
	default:
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v83 != int32(18586424) {
		v53 = v83
		goto L24
	} else {
		goto L39
	}
L31:
	;
	v81 = F__ZN6String6appendEPKcm(m, l2, int32(8753179), int32(15))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L9
	} else {
		goto L38
	}
L32:
	;
	v77 = F__ZN6String6appendEPKcm(m, l2, int32(8757450), int32(9))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L9
	} else {
		goto L37
	}
L33:
	;
	v73 = F__ZN6String6appendEPKcm(m, l2, int32(8765969), int32(10))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L9
	} else {
		goto L36
	}
L34:
	;
	v69 = F__ZN6String6appendEPKcm(m, l2, int32(8723166), int32(11))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L9
	} else {
		goto L35
	}
L35:
	;
	goto L30
L36:
	;
	goto L30
L37:
	;
	goto L30
L38:
	;
	goto L30
L39:
	;
	goto L25
}
func F__ZNK22Sys_var_optimizer_cost16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	var v14 float64
	_ = v14
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(27402856))), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 8))) = v8
	v11 = l1 + int32(10536)
	if base.F64_gt(v8, float64(0)) != 0 {
		v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = base.F64_mul(v8, v14)
	} else {
	}
	return v11
}
func F__ZNK22subselect_union_engine11is_executedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1472, 1))))
	return int32(base.Ui32(v3&int32(8)) >> (uint(int32(3)) % 32))
}
func F__ZNK23Binlog_commit_by_rotate23should_commit_by_rotateEPKN13MYSQL_BIN_LOG18group_commit_entryE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	v2 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = v9 + int32(8)
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18560464, 0, 8)))
	v15 = v9 + int32(272)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 376, 4)))
	if v18 == int32(2) {
		v21 = int32(40)
	} else {
		v21 = int32(16)
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v21)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 300, 4)))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 8)))
	v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 528, 4))))
	if base.Ui64(base.I64_extend_i32_s(v23-v24)+(v27-v28)) <= base.Ui64(v13) {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
		if v34 == int32(2) {
			v37 = int32(40)
		} else {
			v37 = int32(16)
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v37)), 0, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
		v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
		v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4))))
		if base.Ui64(base.I64_extend_i32_s(v39-v40)+(v43-v44)) <= base.Ui64(v13) {
			v114 = v2
		} else {
			v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1212, 1))))
			if v48 != int32(1) {
				v67 = v15
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4)))
				if v51 == int32(0) {
					v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4))))
					v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
					if v54 == v55+base.I64_extend_i32_s(v56-v57) {
						v67 = v15
					} else {
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 1))))
						if v62&int32(10) == int32(0) {
							v67 = v15
						} else {
							v67 = v11
						}
					}
				} else {
					v67 = v11
				}
			}
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 256, 4)))
			if v68 == int32(0) {
				v114 = v2
			} else {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 108, 4)))
				if v71 == int32(0) {
					v114 = v2
				} else {
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27402764, 0, 1))))
					if v75 != 0 {
						v114 = v2
					} else {
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18560472, 0, 1))))
						if v77 == int32(0) {
							v114 = v2
						} else {
							if v48 == int32(0) {
								v114 = int32(1)
							} else {
								v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1213, 1))))
								if v82 != int32(1) {
									v114 = int32(1)
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4)))
									if v85 == int32(0) {
										v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4))))
										v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
										if v88 == v89+base.I64_extend_i32_s(v90-v91) {
											v114 = int32(1)
										} else {
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 1))))
											if v96&int32(10) == int32(0) {
												v114 = int32(1)
											} else {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 496, 4)))
												if v101 != 0 {
													v114 = v2
												} else {
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 312, 4)))
													v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 304, 4)))
													if v27+base.I64_extend_i32_s(v102-v103) == v28 {
														v114 = int32(1)
													} else {
														v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 500, 1))))
														if v108&int32(10) != 0 {
															v114 = v2
														} else {
															v114 = int32(1)
														}
													}
												}
											}
										}
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 496, 4)))
										if v101 != 0 {
											v114 = v2
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 312, 4)))
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 304, 4)))
											if v27+base.I64_extend_i32_s(v102-v103) == v28 {
												v114 = int32(1)
											} else {
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 500, 1))))
												if v108&int32(10) != 0 {
													v114 = v2
												} else {
													v114 = int32(1)
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1212, 1))))
		if v48 != int32(1) {
			v67 = v15
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4)))
			if v51 == int32(0) {
				v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4))))
				v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
				if v54 == v55+base.I64_extend_i32_s(v56-v57) {
					v67 = v15
				} else {
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 1))))
					if v62&int32(10) == int32(0) {
						v67 = v15
					} else {
						v67 = v11
					}
				}
			} else {
				v67 = v11
			}
		}
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 256, 4)))
		if v68 == int32(0) {
			v114 = v2
		} else {
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 108, 4)))
			if v71 == int32(0) {
				v114 = v2
			} else {
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27402764, 0, 1))))
				if v75 != 0 {
					v114 = v2
				} else {
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18560472, 0, 1))))
					if v77 == int32(0) {
						v114 = v2
					} else {
						if v48 == int32(0) {
							v114 = int32(1)
						} else {
							v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1213, 1))))
							if v82 != int32(1) {
								v114 = int32(1)
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4)))
								if v85 == int32(0) {
									v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4))))
									v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
									if v88 == v89+base.I64_extend_i32_s(v90-v91) {
										v114 = int32(1)
									} else {
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 1))))
										if v96&int32(10) == int32(0) {
											v114 = int32(1)
										} else {
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 496, 4)))
											if v101 != 0 {
												v114 = v2
											} else {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 312, 4)))
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 304, 4)))
												if v27+base.I64_extend_i32_s(v102-v103) == v28 {
													v114 = int32(1)
												} else {
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 500, 1))))
													if v108&int32(10) != 0 {
														v114 = v2
													} else {
														v114 = int32(1)
													}
												}
											}
										}
									}
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 496, 4)))
									if v101 != 0 {
										v114 = v2
									} else {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 312, 4)))
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 304, 4)))
										if v27+base.I64_extend_i32_s(v102-v103) == v28 {
											v114 = int32(1)
										} else {
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 500, 1))))
											if v108&int32(10) != 0 {
												v114 = v2
											} else {
												v114 = int32(1)
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return v114
}
func F__ZNK23Sql_cmd_get_diagnostics16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	return int32(132)
}
func F__ZNK25Sp_rcontext_handler_local12get_variableEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+l2<<(uint(int32(2))%32))), 0, 4)))
	return v9
}
func F__ZNK26Func_handler_add_time_time18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 284, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v11)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 256, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, v20, v9, v11)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v33 = v24
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v36 = F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m, v9, v35)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
						if base.Ui32(v36) < base.Ui32(v33) {
							v44 = v33
						} else {
							v44 = v36
						}
						if base.Ui32(int32(6)) <= base.Ui32(v44) {
							v47 = int32(6)
						} else {
							v47 = v44
						}
						v48 = base.I64_extend_i32_u(v47)
						if v44 != 0 {
							v53 = int64(11)
						} else {
							v53 = int64(10)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v48<<(uint(int64(32))%64) | (v53 + v48)
						return int32(0)
					}
				}
			}
		} else {
			v26 = int32(6)
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))))
			if base.Ui32(v26) <= base.Ui32(v27) {
				v30 = v26
			} else {
				v30 = v27
			}
			v33 = v30
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
			v36 = F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m, v9, v35)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
				if base.Ui32(v36) < base.Ui32(v33) {
					v44 = v33
				} else {
					v44 = v36
				}
				if base.Ui32(int32(6)) <= base.Ui32(v44) {
					v47 = int32(6)
				} else {
					v47 = v44
				}
				v48 = base.I64_extend_i32_u(v47)
				if v44 != 0 {
					v53 = int64(11)
				} else {
					v53 = int64(10)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v48<<(uint(int64(32))%64) | (v53 + v48)
				return int32(0)
			}
		}
	}
}
func F__ZNK27Stored_program_creation_ctx10change_envEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2496, 4))) = v3
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4))) = v6
	F__ZN3THD14update_charsetEv(m, l1)
	mBase = m.M
	return
}
func F__ZNK27sp_instr_cursor_copy_struct14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int64
	_ = v157
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v5 = int32(8742425)
	goto L4
L1:
	;
	v81 = int32(8735884)
	goto L25
L2:
	;
	if v49-v51 != 0 {
		v80 = v4
		goto L1
	} else {
		goto L19
	}
L4:
	;
	goto L5
L5:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v49 = F_tolower(m, v47)
	mBase = m.M
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v51 = F_tolower(m, v50)
	mBase = m.M
	goto L2
L7:
	;
	v17 = v4 + int32(1)
	v18 = v5
	v19 = int32(2)
	v20 = v12
	goto L10
L8:
	;
	v39 = v5
	goto L9
L9:
	;
	v45 = v39
	v47 = int32(0)
	goto L6
L10:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v22 == int32(0) {
		v45 = v18
		v47 = v20
		goto L6
	} else {
		goto L12
	}
L11:
	;
	v39 = v34
	goto L9
L12:
	;
	if v19 == int32(0) {
		v45 = v18
		v47 = v20
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v20 != v22 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v28 = F_tolower(m, v20)
	mBase = m.M
	v29 = F_tolower(m, v22)
	mBase = m.M
	if v28 != v29 {
		v45 = v18
		v47 = v20
		goto L6
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v31 = int32(1)
	v34 = v18 + v31
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v35 != 0 {
		v17 = v17 + v31
		v18 = v34
		v19 = v19 - v31
		v20 = v35
		goto L10
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	goto L11
L19:
	;
	v59 = m.G1
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(372))), 0, 4)))
	goto L20
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2484, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 3, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v66)), 1, 1))))
	if v68&int32(8) == int32(0) {
		v80 = v65
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v73 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v65 + v73
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v76 - v73
	return
L22:
	;
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v157
	return
L23:
	;
	if v125-v127 != 0 {
		goto L22
	} else {
		goto L40
	}
L25:
	;
	goto L26
L26:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v88 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v125 = F_tolower(m, v123)
	mBase = m.M
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	v127 = F_tolower(m, v126)
	mBase = m.M
	goto L23
L28:
	;
	v89 = int32(1)
	v93 = v80 + v89
	v94 = v81
	v95 = v89
	v96 = v88
	goto L31
L29:
	;
	v115 = v81
	goto L30
L30:
	;
	v121 = v115
	v123 = int32(0)
	goto L27
L31:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if v98 == int32(0) {
		v121 = v94
		v123 = v96
		goto L27
	} else {
		goto L33
	}
L32:
	;
	v115 = v110
	goto L30
L33:
	;
	if v95 == int32(0) {
		v121 = v94
		v123 = v96
		goto L27
	} else {
		goto L34
	}
L34:
	;
	if v96 != v98 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v104 = F_tolower(m, v96)
	mBase = m.M
	v105 = F_tolower(m, v98)
	mBase = m.M
	if v104 != v105 {
		v121 = v94
		v123 = v96
		goto L27
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v107 = int32(1)
	v110 = v94 + v107
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v111 != 0 {
		v93 = v93 + v107
		v94 = v110
		v95 = v95 - v107
		v96 = v111
		goto L31
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	goto L32
L40:
	;
	v135 = m.G1
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(372))), 0, 4)))
	goto L41
L41:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2484, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 2, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v142)), 1, 1))))
	if v144&int32(8) == int32(0) {
		goto L22
	} else {
		goto L42
	}
L42:
	;
	v149 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v141 + v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v152 - v149
	return
}
func F__ZNK28Execute_load_query_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	return base.B2i32(v2 != v3) & base.B2i32(v5 != v3)
}
func F__ZNK29Sys_var_engine_optimizer_cost16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 float64
	_ = v61
	var v64 int32
	_ = v64
	var v67 float64
	_ = v67
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v11 == v4 {
		v56 = int32(18586320)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v20 = int32(27475232)
	goto L4
L3:
	;
	v56 = v44
	goto L1
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v25 == int32(27475236) {
		v44 = v4
		goto L3
	} else {
		goto L6
	}
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v44 = v43
	goto L3
L6:
	;
	if v25 == int32(0) {
		v44 = v4
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v33, v34, v35, v14, v11, int32(0))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v39 != 0 {
		v20 = v25 + int32(8)
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L5
L11:
	;
	v58 = v56
	goto L13
L12:
	;
	v58 = int32(18586320)
	goto L13
L13:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v59)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 8))) = v61
	v64 = l1 + int32(10536)
	if base.F64_gt(v61, float64(0)) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = base.F64_mul(v61, v67)
	goto L16
L15:
	;
	goto L16
L16:
	;
	return v64
}
func F__ZNK29my_var_sp_assoc_array_element19check_assignabilityEP3THDRK4ListI4ItemEPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	v7 = F__ZN3THD12get_variableERK16sp_rcontext_addr(m, l1, l0+int32(16))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 492, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(base.B2i32(v16 != int32(0)))
		if v16 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			return base.B2i32(v21 != v22)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			return base.B2i32(v25 != int32(1))
		}
	}
}
func F__ZNK30Item_func_json_array_intersect17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559216, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK30Item_nodeset_func_parentbyname12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(800))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16708840)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 2))) = uint16(v36)
			v77 = int32(146)
			v81 = int32(192)
			base.MemoryCopy(m, v9+v77, l0+v77, v81)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 344, 4))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 352, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4))) = v87
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 2))) = uint16(v36)
			v93 = int32(358)
			base.MemoryCopy(m, v9+v93, l0+v93, v81)
			v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 8))) = v99
			v101 = int32(552)
			base.Simd_p_fx303(m, l0, v9)
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 576, 4))) = v105
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 580, 4))) = v107
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 588, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 584, 4))) = v109
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 2))) = uint16(v36)
			v115 = int32(594)
			base.MemoryCopy(m, v9+v115, l0+v115, v81)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16709732)
			v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16700204)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 788, 8))) = v123
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v127
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK31Item_partition_func_safe_string12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v53 int32
	_ = v53
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(84))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			v44 = int32(60)
			v45, v45__h = base.Simd_p_v128_load(m, l0, v44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = int32(16322068)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16321188)
			base.Simd_p_v128_store(m, v9, v44, v45, v45__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v43)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK33Item_nodeset_func_attributebyname12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(800))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16708840)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 2))) = uint16(v36)
			v77 = int32(146)
			v81 = int32(192)
			base.MemoryCopy(m, v9+v77, l0+v77, v81)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 344, 4))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 352, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4))) = v87
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 2))) = uint16(v36)
			v93 = int32(358)
			base.MemoryCopy(m, v9+v93, l0+v93, v81)
			v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 8))) = v99
			v101 = int32(552)
			base.Simd_p_fx303(m, l0, v9)
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 576, 4))) = v105
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 580, 4))) = v107
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 588, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 584, 4))) = v109
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 2))) = uint16(v36)
			v115 = int32(594)
			base.MemoryCopy(m, v9+v115, l0+v115, v81)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16709732)
			v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16701144)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 788, 8))) = v123
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v127
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK35Item_date_literal_for_invalid_dates12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v57 int32
	_ = v57
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v68 int32
	_ = v68
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(120))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v20
			v22 = int32(4)
			base.Simd_p_fx113(m, l0, v10)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16260496)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v34
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v37 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v36
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 2))) = uint16(v37)
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 8))) = v42
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			v45 = int32(60)
			v46, v46__h = base.Simd_p_v128_load(m, l0, v45)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16288808)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16287932)
			base.Simd_p_v128_store(m, v10, v45, v46, v46__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v44)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			v55 = int32(100)
			v56, v56__h = base.Simd_p_v128_load_rng(m, l0, v55, int32(84), int32(32))
			v57 = int32(84)
			v58, v58__h = base.Simd_p_v128_load_nc(m, l0, v57)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16062576)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16061700)
			base.Simd_p_v128_store(m, v10, v57, v58, v58__h)
			base.Simd_p_v128_store(m, v10, v55, v56, v56__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4))) = v54
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v10
		} else {
		}
		return v10
	}
}
func F__ZNK3THD15copy_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v17 = v16 * l5
	v20 = F_alloc_root(m, v15, v17+v14)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v20
		if v20 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
			v69 = v14
			m.G0 = v12 + int32(560)
			return v69
		} else {
			v31 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v12+int32(20), l1, v20, v17, l3, l4, l5, l5)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v31
				v34 = int32(0)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v35)), 0, 1))) = uint8(v34)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
				if v39|v40 == v34 {
					v69 = v34
					m.G0 = v12 + int32(560)
					return v69
				} else {
					v45 = v12 + int32(36)
					v47 = int32(512)
					base.MemoryFill(m, v45, int32(0), v47)
					v49 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = l5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4))) = l4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(16060348)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
					v58 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v45, v47, l4, l5, v49)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v45
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v55
						F_my_error(m, int32(1300), int32(0), v12)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v69 = int32(1)
							m.G0 = v12 + int32(560)
							return v69
						}
					}
				}
			}
		}
	}
}
func F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v243 int32
	_ = v243
	var v244, v244__h uint64
	_, _ = v244, v244__h
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v391 int32
	_ = v391
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v448 int32
	_ = v448
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v496 int32
	_ = v496
	var v497 int64
	_ = v497
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v512 int64
	_ = v512
	v4 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(2032)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v26 = v22 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(7457)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = int64(2147483648001)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v35 < v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = v34
	goto L3
L2:
	;
	v38 = l0
	goto L3
L3:
	;
	goto L4
L4:
	;
	v42 = v4
	v45 = v38
	goto L7
L6:
	;
	v496 = int32(m.ExcTag)
	v497 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v26 != v500 {
		goto L90
	} else {
		goto L91
	}
L7:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v59 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v134 = v4
	v135 = v120 - int32(1)
	goto L31
L9:
	;
	goto L8
L10:
	;
	v62 = v58
	goto L12
L11:
	;
	v62 = v59
	goto L12
L12:
	;
	if v62 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v68 = base.B2i32(v66 < int32(0))
	if v66 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v89 = v42 + base.I32_extend8_s(v86)
	if v89 == int32(0) {
		goto L9
	} else {
		goto L25
	}
L15:
	;
	v69 = v65
	goto L17
L16:
	;
	v69 = l0
	goto L17
L17:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v66 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v71 = v70
	goto L20
L19:
	;
	v71 = v66
	goto L20
L20:
	;
	v72 = v69 + v71
	if v72 == v45 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72-int32(1))), 0, 1))))
	v86 = v76
	v87 = v45
	goto L14
L22:
	;
	goto L23
L23:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if base.Ui32((v77-int32(127))&int32(255)) < base.Ui32(int32(130)) {
		goto L9
	} else {
		goto L24
	}
L24:
	;
	v86 = v77
	v87 = v45 + int32(1)
	goto L14
L25:
	;
	if v24 <= v89 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v95 = v93 + int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	if base.Ui32(v96) < base.Ui32(v95) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	m.T0[v100].(func(*base.Module, int32, int32))(m, v22+int32(12), v95)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L6
	} else {
		goto L30
	}
L28:
	;
	v106 = v93
	v107 = v95
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v106<<(uint(int32(2))%32))), 0, 4))) = v89
	v42 = v89
	v45 = v87
	goto L7
L30:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v106 = v103
	v107 = v103 + int32(1)
	goto L29
L31:
	;
	if v24 <= v134 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v26 != v144 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v135<<(uint(int32(2))%32))), 0, 4)))
	if v166 == v24-v134 {
		goto L43
	} else {
		goto L44
	}
L36:
	;
	if v144 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L38
L38:
	;
	m.G0 = v22 + int32(2032)
	return l1
L39:
	;
	goto L38
L40:
	;
	F_dlfree(m, v144)
	mBase = m.M
	goto L39
L41:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v149 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v153 = F_malloc_usable_size(m, v144)
	mBase = m.M
	v156 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v153))
	goto L40
L43:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	v172 = base.B2i32(v170 < int32(0))
	if v170 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v448 = v135
	goto L45
L45:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v123)), 0, 1))))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v460 = v458 + int32(1)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v461) < base.Ui32(v460) {
		goto L86
	} else {
		goto L87
	}
L46:
	;
	v173 = v169
	goto L48
L47:
	;
	v173 = v170
	goto L48
L48:
	;
	if v173 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v170 < int32(0) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v448 = v135 - int32(1)
	goto L45
L52:
	;
	v175 = v174
	goto L54
L53:
	;
	v175 = l0 + int32(12)
	goto L54
L54:
	;
	v176 = v175 + v173
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v181 = v177
	v187 = v175
	goto L55
L55:
	;
	v197 = v176 - v187
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v198-v181) < base.Ui32(v197) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L51
L57:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v202].(func(*base.Module, int32, int32))(m, l1, v181+v197)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L6
	} else {
		goto L60
	}
L58:
	;
	v210 = v181
	v212 = v197
	goto L59
L59:
	;
	if v212 != 0 {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v207 = v205 - v206
	if base.Ui32(v197) < base.Ui32(v207) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v209 = v197
	goto L63
L62:
	;
	v209 = v207
	goto L63
L63:
	;
	v210 = v206
	v212 = v209
	goto L59
L64:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v214 = v213 + v210
	v215 = int32(0)
	if base.Ui32(v212) < base.Ui32(int32(16)) {
		v266 = v215
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v411 = v210
	goto L66
L66:
	;
	v412 = v411 + v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v412
	v414 = v212 + v187
	if v414 != v176 {
		v181 = v412
		v187 = v414
		goto L55
	} else {
		goto L85
	}
L67:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v411 = v391
	goto L66
L68:
	;
	v274 = v212 & int32(3)
	if v274 != 0 {
		goto L75
	} else {
		goto L76
	}
L69:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v187-(v210+v213)) {
		v266 = v215
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v223 = v212 & int32(-16)
	v227 = v187
	v228 = v214
	v232 = v223
	goto L71
L71:
	;
	v243 = int32(0)
	base.Simd_p_fx0(m, v227, v228)
	v247 = int32(16)
	v252 = v232 - v247
	if v252 != 0 {
		v227 = v227 + v247
		v228 = v228 + v247
		v232 = v252
		goto L71
	} else {
		goto L73
	}
L72:
	;
	if v212 == v223 {
		goto L67
	} else {
		goto L74
	}
L73:
	;
	goto L72
L74:
	;
	v266 = v223
	goto L68
L75:
	;
	v278 = v266
	v279 = v274
	goto L78
L76:
	;
	v305 = v266
	goto L77
L77:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v266-v212) {
		goto L67
	} else {
		goto L81
	}
L78:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v187)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v214)), 0, 1))) = uint8(v296)
	v298 = int32(1)
	v299 = v278 + v298
	v301 = v279 - v298
	if v301 != 0 {
		v278 = v299
		v279 = v301
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v305 = v299
	goto L77
L80:
	;
	goto L79
L81:
	;
	v326 = v187
	v330 = v214
	v340 = v212
	goto L82
L82:
	;
	v343 = v305 + v330
	v344 = v326 + v305
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))) = uint8(v345)
	v347 = int32(1)
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v347)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v347)), 0, 1))) = uint8(v351)
	v353 = int32(2)
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v353)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v353)), 0, 1))) = uint8(v357)
	v359 = int32(3)
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v359)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v359)), 0, 1))) = uint8(v363)
	v365 = int32(4)
	v370 = v340 - v365
	if v305 != v370 {
		v326 = v326 + v365
		v330 = v330 + v365
		v340 = v370
		goto L82
	} else {
		goto L84
	}
L83:
	;
	goto L67
L84:
	;
	goto L83
L85:
	;
	goto L56
L86:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v463].(func(*base.Module, int32, int32))(m, l1, v460)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L6
	} else {
		goto L89
	}
L87:
	;
	v469 = v458
	v470 = v460
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v470
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v469)), 0, 1))) = uint8(v457)
	v134 = v134 + int32(1)
	v135 = v448
	goto L31
L89:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v469 = v466
	v470 = v466 + int32(1)
	goto L88
L90:
	;
	if v500 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	goto L92
L92:
	;
	{
		m.ExcTag = uint32(v496)
		m.ExcVals[0] = uint64(v497)
		m.ExcPending = 1
	}
	goto L97
L93:
	;
	goto L92
L94:
	;
	F_dlfree(m, v500)
	mBase = m.M
	goto L93
L95:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v505 == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v509 = F_malloc_usable_size(m, v500)
	mBase = m.M
	v512 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v509))
	goto L94
L97:
	;
	return int32(0)
}
func F__ZNK5Field13get_key_imageEPhjPKhNS_9imagetypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 388, 4)))
	m.T0[v8].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, int32(18521900))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return l2
	}
}
func F__ZNK5Field17do_last_null_byteEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
		return v3 - v9 + int32(1)
	}
}
func F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l1 == v5 {
		v36 = v5
		m.G0 = v9 + int32(16)
		return v36
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
		v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, v16, v9+int32(12))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 == int32(0) {
				v36 = int32(4)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if v29 < int32(0) {
					v32 = int32(2)
				} else {
					v32 = int32(3)
				}
				if v29 != 0 {
					v34 = v32
				} else {
					v34 = int32(0)
				}
				v36 = v34
			}
			m.G0 = v9 + int32(16)
			return v36
		}
	}
}
func F__ZNK5Field39information_schema_character_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	return
}
func F__ZNK5Field4typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 236, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v4)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZNK5Inet49to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v11
	v21 = F_my_snprintf(m, l1, v8, int32(8696093), v9)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		m.G0 = v9 + int32(16)
		return v21
	}
}
func F__ZNK6ha_seq11table_flagsEv(m *base.Module, l0 int32) int64 {
	return int64(51539607552)
}
func F__ZNK7Item_sp17func_name_cstringEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 1))))
	if v15 == int32(1) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v20 = int32(17)
		v21 = v18
	} else {
		v20 = int32(14)
		v21 = int32(0)
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v27 = v20 + (v23+v21)<<(uint(int32(1))%32)
	v28 = F_alloc_root(m, v22, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return
	} else {
		v30 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v30
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 2))) = uint16(v30)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v27
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v28
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v30
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v39
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 1))))
		if v42 == int32(1) {
			v45 = int32(4)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v45)), 0, 4)))
			v51 = F__Z17append_identifierP3THDP6StringPKcm(m, l2, v11+v45, v47, v50)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				v131 = int32(m.ExcTag)
				v132 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
				if v135 == int32(1) {
					v138 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					F_my_free(m, v140)
					mBase = m.M
					v142 = m.ExcPending
					if v142 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v148 = m.ExcPending
						if v148 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v131)
							m.ExcVals[0] = uint64(v132)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v131)
						m.ExcVals[0] = uint64(v132)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v53 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))) = uint8(v53)
				v60 = F__ZN6String6appendEPKcm(m, v11+int32(4), v11+int32(31), int32(1))
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					v131 = int32(m.ExcTag)
					v132 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v135 == int32(1) {
						v138 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v140)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v131)
								m.ExcVals[0] = uint64(v132)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v131)
							m.ExcVals[0] = uint64(v132)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
					if l3 != 0 {
						v66 = int32(46)
						v67 = F___strchrnul(m, v63, v66)
						mBase = m.M
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
						if v69 == v66 {
							v73 = v67
						} else {
							v73 = int32(0)
						}
						if v73 == int32(0) {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
							v77 = int32(0)
							v86 = v63
							v87 = v77
							v88 = v76
							v89 = v77
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
							v82 = v73 - v63
							v86 = v73 + int32(1)
							v87 = v82
							v88 = v81 + (v82 ^ int32(-1))
							v89 = v63
						}
						v90 = F__Z17append_identifierP3THDP6StringPKcm(m, l2, v11+int32(4), v89, v87)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							v131 = int32(m.ExcTag)
							v132 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v135 == int32(1) {
								v138 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v140)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v131)
										m.ExcVals[0] = uint64(v132)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v131)
									m.ExcVals[0] = uint64(v132)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v92 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))) = uint8(v92)
							v99 = F__ZN6String6appendEPKcm(m, v11+int32(4), v11+int32(31), int32(1))
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								v131 = int32(m.ExcTag)
								v132 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
								if v135 == int32(1) {
									v138 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									F_my_free(m, v140)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v131)
											m.ExcVals[0] = uint64(v132)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v131)
										m.ExcVals[0] = uint64(v132)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v103 = F__Z17append_identifierP3THDP6StringPKcm(m, l2, v11+int32(4), v86, v88)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									v131 = int32(m.ExcTag)
									v132 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v135 == int32(1) {
										v138 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										F_my_free(m, v140)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v131)
												m.ExcVals[0] = uint64(v132)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v131)
											m.ExcVals[0] = uint64(v132)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									if v116 != 0 {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
										if base.Ui32(v115) < base.Ui32(v117) {
											v151 = v116
											v153 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
											v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
											if v160 == int32(1) {
												v163 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
												F_my_free(m, v156)
												mBase = m.M
												v166 = m.ExcPending
												if v166 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v11 + int32(32)
													return
												}
											} else {
												m.G0 = v11 + int32(32)
												return
											}
										} else {
											v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												v131 = int32(m.ExcTag)
												v132 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
												if v135 == int32(1) {
													v138 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													F_my_free(m, v140)
													mBase = m.M
													v142 = m.ExcPending
													if v142 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v131)
															m.ExcVals[0] = uint64(v132)
															m.ExcPending = 1
														}
														return
													}
												} else {
													{
														m.ExcTag = uint32(v131)
														m.ExcVals[0] = uint64(v132)
														m.ExcPending = 1
													}
													return
												}
											} else {
												if v123 != 0 {
												} else {
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													v151 = v150
													v153 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
												}
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
												v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
												if v160 == int32(1) {
													v163 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
													F_my_free(m, v156)
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v172 = m.ExcPending
														if v172 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v11 + int32(32)
														return
													}
												} else {
													m.G0 = v11 + int32(32)
													return
												}
											}
										}
									} else {
										v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											v131 = int32(m.ExcTag)
											v132 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
											if v135 == int32(1) {
												v138 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												F_my_free(m, v140)
												mBase = m.M
												v142 = m.ExcPending
												if v142 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v131)
														m.ExcVals[0] = uint64(v132)
														m.ExcPending = 1
													}
													return
												}
											} else {
												{
													m.ExcTag = uint32(v131)
													m.ExcVals[0] = uint64(v132)
													m.ExcPending = 1
												}
												return
											}
										} else {
											if v123 != 0 {
											} else {
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												v151 = v150
												v153 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
											}
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
											v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
											if v160 == int32(1) {
												v163 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
												F_my_free(m, v156)
												mBase = m.M
												v166 = m.ExcPending
												if v166 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v11 + int32(32)
													return
												}
											} else {
												m.G0 = v11 + int32(32)
												return
											}
										}
									}
								}
							}
						}
					} else {
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(12))), 0, 4)))
						v110 = F__Z17append_identifierP3THDP6StringPKcm(m, l2, v11+int32(4), v63, v109)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							v131 = int32(m.ExcTag)
							v132 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v135 == int32(1) {
								v138 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v140)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v131)
										m.ExcVals[0] = uint64(v132)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v131)
									m.ExcVals[0] = uint64(v132)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							if v116 != 0 {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
								if base.Ui32(v115) < base.Ui32(v117) {
									v151 = v116
									v153 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
									v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v160 == int32(1) {
										v163 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
										F_my_free(m, v156)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 + int32(32)
											return
										}
									} else {
										m.G0 = v11 + int32(32)
										return
									}
								} else {
									v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										v131 = int32(m.ExcTag)
										v132 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
										if v135 == int32(1) {
											v138 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											F_my_free(m, v140)
											mBase = m.M
											v142 = m.ExcPending
											if v142 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v131)
													m.ExcVals[0] = uint64(v132)
													m.ExcPending = 1
												}
												return
											}
										} else {
											{
												m.ExcTag = uint32(v131)
												m.ExcVals[0] = uint64(v132)
												m.ExcPending = 1
											}
											return
										}
									} else {
										if v123 != 0 {
										} else {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											v151 = v150
											v153 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
										}
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
										v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
										if v160 == int32(1) {
											v163 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
											F_my_free(m, v156)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v11 + int32(32)
												return
											}
										} else {
											m.G0 = v11 + int32(32)
											return
										}
									}
								}
							} else {
								v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									v131 = int32(m.ExcTag)
									v132 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v135 == int32(1) {
										v138 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										F_my_free(m, v140)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v131)
												m.ExcVals[0] = uint64(v132)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v131)
											m.ExcVals[0] = uint64(v132)
											m.ExcPending = 1
										}
										return
									}
								} else {
									if v123 != 0 {
									} else {
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										v151 = v150
										v153 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
									}
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
									v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v160 == int32(1) {
										v163 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
										F_my_free(m, v156)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 + int32(32)
											return
										}
									} else {
										m.G0 = v11 + int32(32)
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
			if l3 != 0 {
				v66 = int32(46)
				v67 = F___strchrnul(m, v63, v66)
				mBase = m.M
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
				if v69 == v66 {
					v73 = v67
				} else {
					v73 = int32(0)
				}
				if v73 == int32(0) {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
					v77 = int32(0)
					v86 = v63
					v87 = v77
					v88 = v76
					v89 = v77
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
					v82 = v73 - v63
					v86 = v73 + int32(1)
					v87 = v82
					v88 = v81 + (v82 ^ int32(-1))
					v89 = v63
				}
				v90 = F__Z17append_identifierP3THDP6StringPKcm(m, l2, v11+int32(4), v89, v87)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					v131 = int32(m.ExcTag)
					v132 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v135 == int32(1) {
						v138 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v140)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v131)
								m.ExcVals[0] = uint64(v132)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v131)
							m.ExcVals[0] = uint64(v132)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v92 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))) = uint8(v92)
					v99 = F__ZN6String6appendEPKcm(m, v11+int32(4), v11+int32(31), int32(1))
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						v131 = int32(m.ExcTag)
						v132 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
						if v135 == int32(1) {
							v138 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							F_my_free(m, v140)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v131)
									m.ExcVals[0] = uint64(v132)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v131)
								m.ExcVals[0] = uint64(v132)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v103 = F__Z17append_identifierP3THDP6StringPKcm(m, l2, v11+int32(4), v86, v88)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							v131 = int32(m.ExcTag)
							v132 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v135 == int32(1) {
								v138 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v140)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v131)
										m.ExcVals[0] = uint64(v132)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v131)
									m.ExcVals[0] = uint64(v132)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							if v116 != 0 {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
								if base.Ui32(v115) < base.Ui32(v117) {
									v151 = v116
									v153 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
									v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v160 == int32(1) {
										v163 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
										F_my_free(m, v156)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 + int32(32)
											return
										}
									} else {
										m.G0 = v11 + int32(32)
										return
									}
								} else {
									v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										v131 = int32(m.ExcTag)
										v132 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
										if v135 == int32(1) {
											v138 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											F_my_free(m, v140)
											mBase = m.M
											v142 = m.ExcPending
											if v142 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v131)
													m.ExcVals[0] = uint64(v132)
													m.ExcPending = 1
												}
												return
											}
										} else {
											{
												m.ExcTag = uint32(v131)
												m.ExcVals[0] = uint64(v132)
												m.ExcPending = 1
											}
											return
										}
									} else {
										if v123 != 0 {
										} else {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											v151 = v150
											v153 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
										}
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
										v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
										if v160 == int32(1) {
											v163 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
											F_my_free(m, v156)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v11 + int32(32)
												return
											}
										} else {
											m.G0 = v11 + int32(32)
											return
										}
									}
								}
							} else {
								v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									v131 = int32(m.ExcTag)
									v132 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v135 == int32(1) {
										v138 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										F_my_free(m, v140)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v131)
												m.ExcVals[0] = uint64(v132)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v131)
											m.ExcVals[0] = uint64(v132)
											m.ExcPending = 1
										}
										return
									}
								} else {
									if v123 != 0 {
									} else {
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										v151 = v150
										v153 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
									}
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
									v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v160 == int32(1) {
										v163 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
										F_my_free(m, v156)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 + int32(32)
											return
										}
									} else {
										m.G0 = v11 + int32(32)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(12))), 0, 4)))
				v110 = F__Z17append_identifierP3THDP6StringPKcm(m, l2, v11+int32(4), v63, v109)
				mBase = m.M
				v111 = m.ExcPending
				if v111 != 0 {
					v131 = int32(m.ExcTag)
					v132 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v135 == int32(1) {
						v138 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v140)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v131)
								m.ExcVals[0] = uint64(v132)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v131)
							m.ExcVals[0] = uint64(v132)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					if v116 != 0 {
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
						if base.Ui32(v115) < base.Ui32(v117) {
							v151 = v116
							v153 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
							v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v160 == int32(1) {
								v163 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
								F_my_free(m, v156)
								mBase = m.M
								v166 = m.ExcPending
								if v166 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v172 = m.ExcPending
									if v172 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(32)
									return
								}
							} else {
								m.G0 = v11 + int32(32)
								return
							}
						} else {
							v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
							mBase = m.M
							v124 = m.ExcPending
							if v124 != 0 {
								v131 = int32(m.ExcTag)
								v132 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
								if v135 == int32(1) {
									v138 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									F_my_free(m, v140)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v131)
											m.ExcVals[0] = uint64(v132)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v131)
										m.ExcVals[0] = uint64(v132)
										m.ExcPending = 1
									}
									return
								}
							} else {
								if v123 != 0 {
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v151 = v150
									v153 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
								}
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
								v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
								if v160 == int32(1) {
									v163 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
									F_my_free(m, v156)
									mBase = m.M
									v166 = m.ExcPending
									if v166 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v172 = m.ExcPending
										if v172 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v11 + int32(32)
										return
									}
								} else {
									m.G0 = v11 + int32(32)
									return
								}
							}
						}
					} else {
						v123 = F__ZN13Binary_string11realloc_rawEm(m, v11+int32(8), v115+int32(1))
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							v131 = int32(m.ExcTag)
							v132 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v135 == int32(1) {
								v138 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v138)
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v140)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v131)
										m.ExcVals[0] = uint64(v132)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v131)
									m.ExcVals[0] = uint64(v132)
									m.ExcPending = 1
								}
								return
							}
						} else {
							if v123 != 0 {
							} else {
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v151 = v150
								v153 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v151)), 0, 1))) = uint8(v153)
							}
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v156
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
							v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v160 == int32(1) {
								v163 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v163)
								F_my_free(m, v156)
								mBase = m.M
								v166 = m.ExcPending
								if v166 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v172 = m.ExcPending
									if v172 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(32)
									return
								}
							} else {
								m.G0 = v11 + int32(32)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK7ha_tina10is_crashedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 692, 1))))
	return v3
}
func F__ZNK7ha_tina11table_flagsEv(m *base.Module, l0 int32) int64 {
	return int64(36064170378002441)
}
func F__ZNK7set_var22is_var_optimizer_traceEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633384, 0, 4)))
	return base.B2i32(v2 == v4)
}
func F__ZNK8Sql_path25text_format_nbytes_neededEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	v2 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v11 == v2 {
		return int32(1)
	} else {
		v21 = v2
		v23 = v2
		for {
			v29 = l0 + v23<<(uint(int32(3))%32)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
			if v31 != 0 {
				v32 = v29
			} else {
				v32 = int32(17040960)
			}
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
			if v33 == int32(0) {
				v110 = int32(0)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				if base.Ui32(int32(4)) <= base.Ui32(v33) {
					v44 = v33 & int32(-4)
					v46 = v36
					v48 = v44
					v49, v49__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v33)
					for {
						v63, v63__h = base.Simd_p_fx291(m, v46, v49, v49__h, 0x6060606060606060, 0x6060606060606060, 0x100000001, 0x100000001)
						v64 = int32(4)
						v67 = v48 - v64
						if v67 != 0 {
							v46 = v46 + v64
							v48 = v67
							v49, v49__h = v63, v63__h
							continue
						} else {
							break
						}
						break
					}
					v70, v70__h = base.Simd_p_fx96(m, v63, v63__h)
					__sv1, __sv1__h = base.Simd_p_fx97(m, v70, v70__h)
					v75 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
					if v33 == v44 {
						v110 = v75
					} else {
						v80 = v75
						v83 = v44
						v90 = v83 + v36
						v91 = v33 - v83
						v92 = v80
						for {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
							v102 = v92 + base.B2i32(v99 == int32(96))
							v103 = int32(1)
							v106 = v91 - v103
							if v106 != 0 {
								v90 = v90 + v103
								v91 = v106
								v92 = v102
								continue
							} else {
								break
							}
							break
						}
						v110 = v102
					}
				} else {
					v80 = v33
					v83 = int32(0)
					v90 = v83 + v36
					v91 = v33 - v83
					v92 = v80
					for {
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
						v102 = v92 + base.B2i32(v99 == int32(96))
						v103 = int32(1)
						v106 = v91 - v103
						if v106 != 0 {
							v90 = v90 + v103
							v91 = v106
							v92 = v102
							continue
						} else {
							break
						}
						break
					}
					v110 = v102
				}
			}
			v119 = v110 + v21 + int32(3)
			v121 = v23 + int32(1)
			if v121 != v11 {
				v21 = v119
				v23 = v121
				continue
			} else {
				break
			}
			break
		}
		v123 = int32(1)
		if base.Ui32(v119) <= base.Ui32(v123) {
			v126 = v123
		} else {
			v126 = v119
		}
		return v126
	}
}
func F__ZNK9XID_STATE24check_has_uncommitted_xaEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 == v2 {
		v26 = v2
		m.G0 = v6 + int32(16)
		return v26
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		if v11 == int32(0) {
			v26 = v2
			m.G0 = v6 + int32(16)
			return v26
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11<<(uint(int32(2))%32))), 17029952, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v16
			F_my_error(m, int32(1399), int32(0), v6)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v26 = int32(1)
				m.G0 = v6 + int32(16)
				return v26
			}
		}
	}
}
func F__ZNK9ha_myisam24max_supported_key_lengthEv(m *base.Module, l0 int32) int32 {
	return int32(1000)
}
func F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m *base.Module, l0 int32, l1 int32) int64 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int64
	_ = v19
	var v23 int64
	_ = v23
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v56 int64
	_ = v56
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v168, v168__h uint64
	_, _ = v168, v168__h
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v210 int64
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int64
	_ = v265
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v295 int64
	_ = v295
	var v304 int32
	_ = v304
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v341 int64
	_ = v341
	var v347 int32
	_ = v347
	var v349 int64
	_ = v349
	var v351 int64
	_ = v351
	var v352 int64
	_ = v352
	var v377 int32
	_ = v377
	v3 = int32(0)
	v19 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639808), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v19
	v23 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if v23 != v19 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L4
L2:
	;
	v56 = v19
	goto L3
L3:
	;
	v65 = m.G0
	v67 = v65 - int32(16)
	m.G0 = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
	goto L7
L4:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v42 = int32(0)
	v43 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639808), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v43
	v47 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if v43 != v47 {
		goto L4
	} else {
		goto L6
	}
L5:
	;
	v56 = v43
	goto L3
L6:
	;
	goto L5
L7:
	;
	v71 = int32(18639936)
	goto L13
L8:
	;
	if v92 != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	goto L8
L11:
	;
	v92 = v90
	goto L10
L12:
	;
	v90 = int32(10)
	goto L11
L13:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 0, 4)))
	switch v78&int32(2147483647) - int32(2147483646) {
	case 0:
		v90 = int32(6)
		goto L11
	case 1:
		goto L12
	default:
		goto L15
	}
L14:
	;
	v92 = int32(0)
	goto L10
L15:
	;
	v86 = base.AtomicRmwCmpxchg32(m, v71, int32(0), v78, v78+int32(1))
	if v86 != v78 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(18639936))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	goto L23
L20:
	;
	return int64(0)
L21:
	;
	goto L19
L22:
	;
	m.G0 = v67 + int32(16)
	return v295
L23:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639876, 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639872, 0, 4)))
	v107 = (v102 - v104) >> (uint(int32(4)) % 32)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v107) <= base.Ui32((v108-v109)>>(uint(int32(3))%32)) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v67
	F__ZSt9terminatev(m)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L20
	} else {
		goto L81
	}
L26:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639876, 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639872, 0, 4)))
	v288 = v286
	v295 = v56
	goto L53
L27:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v107) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L25
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v120 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, v107)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L25
	} else {
		goto L32
	}
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v122 = v118 - v109 + v120
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v126 = v122 + (v123 - v124)
	if v123 != v124 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v133 = v124 - v123 - int32(8)
	if base.Ui32(v133) < base.Ui32(int32(72)) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v237 = v123
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v120 + v107<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v126
	if v237 == int32(0) {
		goto L26
	} else {
		goto L48
	}
L36:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v237 = v233
	goto L35
L37:
	;
	v195 = v179
	v198 = v182
	goto L45
L38:
	;
	v179 = v123
	v182 = v126
	goto L37
L39:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v109+v124-(v120+v118)) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v141 = int32(3)
	v144 = int32(base.Ui32(v133)>>(uint(v141)%32)) + int32(1)
	v146 = v144 & int32(1073741822)
	v148 = v146 << (uint(v141) % 32)
	v154 = v123
	v157 = v126
	v160 = v146
	goto L41
L41:
	;
	v167 = int32(0)
	base.Simd_p_fx0(m, v154, v157)
	v171 = int32(16)
	v176 = v160 - int32(2)
	if v176 != 0 {
		v154 = v154 + v171
		v157 = v157 + v171
		v160 = v176
		goto L41
	} else {
		goto L43
	}
L42:
	;
	if v146 == v144 {
		goto L36
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v179 = v148 + v123
	v182 = v126 + v148
	goto L37
L45:
	;
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 8))) = v210
	v212 = int32(8)
	v215 = v195 + v212
	if v215 != v124 {
		v195 = v215
		v198 = v198 + v212
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L36
L47:
	;
	goto L46
L48:
	;
	if v237 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L26
L50:
	;
	F_dlfree(m, v237)
	mBase = m.M
	goto L49
L51:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v258 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v262 = F_malloc_usable_size(m, v237)
	mBase = m.M
	v265 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v262))
	goto L50
L53:
	;
	if v288 == v284 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	goto L58
L56:
	;
	goto L57
L57:
	;
	v341 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v288, int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 8))) = v341
	if base.Ui64(v341) < base.Ui64(v56) {
		goto L74
	} else {
		goto L75
	}
L58:
	;
	v304 = int32(18639936)
	goto L62
L61:
	;
	goto L22
L62:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 4, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 0, 4)))
	v316 = int32(1)
	v320 = v315 & int32(2147483647)
	if v320 != v316 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v327 != 0 {
		goto L71
	} else {
		goto L72
	}
L64:
	;
	v323 = v315 - v316
	goto L66
L65:
	;
	v323 = int32(0)
	goto L66
L66:
	;
	if v320 != int32(2147483647) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v327 = v323
	goto L69
L68:
	;
	v327 = int32(0)
	goto L69
L69:
	;
	v329 = base.AtomicRmwCmpxchg32(m, v304, int32(0), v315, v327)
	if v329 != v315 {
		goto L62
	} else {
		goto L70
	}
L70:
	;
	goto L63
L71:
	;
	goto L61
L72:
	;
	v331 = int32(0)
	if base.B2i32(v314 == v331)&base.B2i32(v331 <= v315) != 0 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	F___wasilibc_futex_wake_wasix(m, v304, v320)
	mBase = m.M
	goto L71
L74:
	;
	F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m, l0, v67+int32(8))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L25
	} else {
		goto L77
	}
L75:
	;
	v352 = v295
	goto L76
L76:
	;
	v288 = v288 + int32(16)
	v295 = v352
	goto L53
L77:
	;
	v349 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v288, int32(8), 8)))))
	if base.Ui64(v349) < base.Ui64(v295) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v351 = v349
	goto L80
L79:
	;
	v351 = v295
	goto L80
L80:
	;
	v352 = v351
	goto L76
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNKSt11logic_error4whatEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	return v2
}
func F__ZNKSt8bad_cast4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8441056)
}
