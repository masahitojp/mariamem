package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNK10Ge_creator6createEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16363304)
			v51 = v44 | v43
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16232392)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16231480)
		} else {
		}
		return v11
	}
}
func F__ZNK10Lt_creator11create_swapEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16233352)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16232440)
		} else {
		}
		return v11
	}
}
func F__ZNK10StringPack15rtrimmed_lengthEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v8) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = base.I32_div_u_s(v6, v8)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, v7, l1, l1+v6, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	if v6 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return int32(0)
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, v19, l1, v15)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	return v22
L7:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 100, 1))))
	v30 = v6
	goto L10
L8:
	;
	goto L9
L9:
	;
	return int32(0)
L10:
	;
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(1)+v30)), 0, 1))))
	if v27 != v34 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	return v30
L13:
	;
	goto L14
L14:
	;
	v38 = v30 - int32(1)
	if v38 != 0 {
		v30 = v38
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
}
func F__ZNK10buf_pool_t16print_flush_infoEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v46 int64
	_ = v46
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v73 int64
	_ = v73
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	if v18 != 0 {
		v22 = base.I32_div_u_s(v16*int32(100), v18+v14)
		v24 = v22
	} else {
		v24 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v18
	F__Z21sql_print_informationPKcz(m, int32(8864313), v11+int32(96))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v109 = m.ExcPending
		if v109 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v34 = F__Z11log_get_lsnv(m)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v109 = m.ExcPending
			if v109 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v37 = int32(0)
			v38 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
			v41 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618928), int32(0), 8)))))
			v46 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8)))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(88))), 0, 8))) = v46
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(80))), 0, 8))) = v41
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 8))) = v38
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = v34
			F__Z21sql_print_informationPKcz(m, int32(8863996), v11-int32(-64))
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v109 = m.ExcPending
				if v109 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v58 = v34 - v38
				v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746432, 0, 8)))
				if v60 == int64(0) {
					v67 = int64(0)
				} else {
					v66 = base.I64_div_u_s(v58*int64(100), v60)
					v67 = v66
				}
				v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746424, 0, 8)))
				v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746416, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(48))), 0, 8))) = v73
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(40))), 0, 8))) = v60
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(32))), 0, 8))) = v69
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v67
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v58
				F__Z21sql_print_informationPKcz(m, int32(8864153), v11+int32(16))
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 100, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4)))
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 100, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v93
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v90
					F__Z21sql_print_informationPKcz(m, int32(8863717), v11)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v109 = m.ExcPending
						if v109 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v11 + int32(112)
						return
					}
				}
			}
		}
	}
}
func F__ZNK11Sys_var_set17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v6 = F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l1, int32(0), v4, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK11buf_dblwr_t10print_infoEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v12 = int32(27588980)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4)))
	v16 = base.B2i32(v14 == v12)
	if v14 == v12 {
		v17 = int32(27588996)
	} else {
		v17 = v12
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27588964, 0, 1))))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	if v14 == v12 {
		v26 = int32(27588996)
	} else {
		v26 = int32(27588980)
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = v21
	if v20 != 0 {
		v33 = int32(8616459)
	} else {
		v33 = int32(8625645)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v33
	F__Z21sql_print_informationPKcz(m, int32(8863820), v9)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		m.G0 = v9 + int32(32)
		return
	}
}
func F__ZNK11fil_space_t13set_corruptedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v9) {
		v32 = v2
		m.G0 = v6 + int32(16)
		return v32
	} else {
		v12 = int32(1)
		v14 = base.AtomicRmwXchg32_8u(m, l0, int32(139), v12)
		if v14&v12 != 0 {
			v32 = v2
			m.G0 = v6 + int32(16)
			return v32
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v18
			F__Z15sql_print_errorPKcz(m, int32(8672491), v6)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v32 = int32(1)
				m.G0 = v6 + int32(16)
				return v32
			}
		}
	}
}
func F__ZNK11fil_space_t4nameEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	switch v9 + int32(2) {
	case 0:
		v57 = int32(16)
		v58 = int32(8412101)
	default:
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
		if base.Ui32(v16-int32(1)) < base.Ui32(v9) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
			if base.Ui32(v9) < base.Ui32(v22+v16) {
				v57 = int32(0)
				v58 = int32(0)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v28 = int32(47)
				v29 = F___strchrnul(m, v27, v28)
				mBase = m.M
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
				if v31 == v28 {
					v35 = v29
				} else {
					v35 = int32(0)
				}
				v37 = v35
				v38 = v27
				for {
					v43 = v37 + int32(1)
					v44 = int32(47)
					v45 = F___strchrnul(m, v43, v44)
					mBase = m.M
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
					if v47 == v44 {
						v51 = v45
					} else {
						v51 = int32(0)
					}
					if v51 != 0 {
						v37 = v51
						v38 = v43
						continue
					} else {
						break
					}
					break
				}
				v52 = F_strlen(m, v38)
				mBase = m.M
				v57 = v52 - int32(4)
				v58 = v38
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			v28 = int32(47)
			v29 = F___strchrnul(m, v27, v28)
			mBase = m.M
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
			if v31 == v28 {
				v35 = v29
			} else {
				v35 = int32(0)
			}
			v37 = v35
			v38 = v27
			for {
				v43 = v37 + int32(1)
				v44 = int32(47)
				v45 = F___strchrnul(m, v43, v44)
				mBase = m.M
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
				if v47 == v44 {
					v51 = v45
				} else {
					v51 = int32(0)
				}
				if v51 != 0 {
					v37 = v51
					v38 = v43
					continue
				} else {
					break
				}
				break
			}
			v52 = F_strlen(m, v38)
			mBase = m.M
			v57 = v52 - int32(4)
			v58 = v38
		}
	case 2:
		v57 = int32(13)
		v58 = int32(8571922)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v58
	return
}
func F__ZNK11purge_sys_t8iterator12free_historyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v30 int32
	_ = v30
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v235 int64
	_ = v235
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v244 int64
	_ = v244
	var v265 int64
	_ = v265
	var v266 int64
	_ = v266
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v331 int32
	_ = v331
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int64
	_ = v362
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	var v415 int64
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int64
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v484 int64
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v531 int32
	_ = v531
	var v535 int64
	_ = v535
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v544 int64
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v700 int32
	_ = v700
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v779 int32
	_ = v779
	var v786 int64
	_ = v786
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v830 int32
	_ = v830
	var v837 int32
	_ = v837
	var v838 int64
	_ = v838
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v847 int32
	_ = v847
	var v873 int32
	_ = v873
	var v879 int32
	_ = v879
	var v882 int64
	_ = v882
	var v884 int64
	_ = v884
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v947 int32
	_ = v947
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v971 int32
	_ = v971
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v986 int32
	_ = v986
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1088 int64
	_ = v1088
	var v1091 int64
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1102 int32
	_ = v1102
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1118 int32
	_ = v1118
	var v1130 int32
	_ = v1130
	var v1134 int64
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1162 int32
	_ = v1162
	var v1167 int64
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1176 int32
	_ = v1176
	var v1186 int32
	_ = v1186
	var v1190 int32
	_ = v1190
	var v1193 int64
	_ = v1193
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1210 int64
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1242 int32
	_ = v1242
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1252 int32
	_ = v1252
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1332 int32
	_ = v1332
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1350 int32
	_ = v1350
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1379 int32
	_ = v1379
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1403 int32
	_ = v1403
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1501 int32
	_ = v1501
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1523 int32
	_ = v1523
	var v1526 int32
	_ = v1526
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1534 int32
	_ = v1534
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1545 int32
	_ = v1545
	var v1548 int32
	_ = v1548
	var v1550 int32
	_ = v1550
	var v1553 int32
	_ = v1553
	var v1555 int32
	_ = v1555
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1574 int32
	_ = v1574
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1600 int32
	_ = v1600
	var v1605 int32
	_ = v1605
	var v1629 int32
	_ = v1629
	var v1634 int32
	_ = v1634
	var v1642 int32
	_ = v1642
	var v1670 int32
	_ = v1670
	var v1671 int64
	_ = v1671
	var v1675 int32
	_ = v1675
	var v1682 int32
	_ = v1682
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1695 int32
	_ = v1695
	var v1697 int32
	_ = v1697
	var v1700 int32
	_ = v1700
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1709 int32
	_ = v1709
	var v1711 int32
	_ = v1711
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1730 int32
	_ = v1730
	var v1733 int32
	_ = v1733
	var v1737 int32
	_ = v1737
	var v1739 int32
	_ = v1739
	var v1741 int32
	_ = v1741
	var v1778 int32
	_ = v1778
	var v1787 int32
	_ = v1787
	v30 = l0
	v49 = int32(-16384)
	goto L2
L1:
	;
	return v1787
L2:
	;
	v60 = v49 + int32(18672960)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v61 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v1787 = int32(0)
	goto L1
L4:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v1778 = v49 + int32(128)
	if v1778 != 0 {
		v49 = v1778
		goto L2
	} else {
		goto L330
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v67 = v49 + int32(18672964)
	v69 = int32(0)
	v73 = base.AtomicRmwCmpxchg32(m, v67, v69, v69, int32(2147483647))
	goto L13
L10:
	;
	if v73 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	goto L10
L13:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v67)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L7
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v80 = int32(0)
	v82 = m.G0
	v84 = v82 - int32(736)
	m.G0 = v84
	v87 = v84 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 688, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 160, 4))) = v80
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v80
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4))) = v84 + int32(48)
	v103 = v84 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 176, 4))) = v103
	v106 = v84 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 164, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 172, 4))) = v103
	goto L20
L19:
	;
	goto L18
L20:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 76, 4)))
	goto L21
L21:
	;
	v114 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 688, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 160, 4))) = v114
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 2))) = uint16(v114)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v114
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 712, 4))) = v114
	v131 = v84 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 176, 4))) = v131
	v134 = v84 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 164, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 172, 4))) = v131
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))))
	v140 = v138 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))) = uint8(v140)
	goto L24
L22:
	;
	if v1629&v1634 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L23:
	;
	v1670 = int32(m.ExcTag)
	v1671 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v84
	F__ZN5mtr_tD2Ev(m, v87)
	mBase = m.M
	v1675 = m.ExcPending
	if v1675 != 0 {
		goto L7
	} else {
		goto L299
	}
L24:
	;
	v144 = F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t(m, v60, v87, v84+int32(12))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	F__ZN5mtr_t6commitEv(m, v87)
	mBase = m.M
	v1642 = m.ExcPending
	if v1642 != 0 {
		goto L23
	} else {
		goto L298
	}
L26:
	;
	if v144 == int32(0) {
		v1629 = v80
		v1634 = v80
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 168, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 56, 4)))
	if v149 == int32(-1) {
		v1629 = v80
		v1634 = v80
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v157 = int32(8)
	v161 = int32(base.Ui32((v149^base.I32_rotr(v149, int32(16)))&int32(-16711936))>>(uint(v157)%32)) ^ base.I32_rotr(v149, v157)
	if base.Ui32(v113) <= base.Ui32(v161) {
		v1600 = v80
		v1605 = v80
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = int32(37)
	v1629 = v1600
	v1634 = v1605
	goto L25
L30:
	;
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 60, 2))))
	v164 = int32(8)
	v168 = v163<<(uint(v164)%32) | int32(base.Ui32(v163)>>(uint(v164)%32))
	v170 = v168 & int32(65535)
	if base.Ui32(v170) < base.Ui32(int32(44)) {
		v1600 = v80
		v1605 = v80
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v174 = v111 - int32(46)
	if base.Ui32(v174) <= base.Ui32(v170) {
		v1600 = v80
		v1605 = v80
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v177 = v144 + int32(32)
	v179 = v49 + int32(18673040)
	v181 = v84 + int32(36)
	v185 = v161
	v190 = v168
	v197 = v80
	v202 = v80
	goto L33
L33:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v211 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 32, 4))))
	v220 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v185)|v211<<(uint(int64(32))%64), int32(2), int32(0), int32(16), v87, v84+int32(12))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L23
	} else {
		goto L35
	}
L34:
	;
	v1629 = v1578
	v1634 = v879
	goto L25
L35:
	;
	if v220 == int32(0) {
		v1629 = v197
		v1634 = v202
		goto L25
	} else {
		goto L36
	}
L36:
	;
	v225 = v190 - int32(34)
	v227 = v225 & int32(65535)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 168, 4)))
	v229 = v227 + v228
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 8)))
	v231 = int64(56)
	v233 = int64(65280)
	v235 = int64(40)
	v238 = int64(16711680)
	v240 = int64(24)
	v242 = int64(4278190080)
	v244 = int64(8)
	v265 = v230<<(uint(v231)%64) | v230&v233<<(uint(v235)%64) | (v230&v238<<(uint(v240)%64) | v230&v242<<(uint(v244)%64)) | (int64(base.Ui64(v230)>>(uint(v244)%64))&v242 | int64(base.Ui64(v230)>>(uint(v240)%64))&v238 | (int64(base.Ui64(v230)>>(uint(v235)%64))&v233 | int64(base.Ui64(v230)>>(uint(v231)%64))))
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(v266) <= base.Ui64(v265) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if v265 != v266 {
		v1629 = v197
		v1634 = v202
		goto L25
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v879 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v60, int32(56), 4)))))
	if base.Ui32(v879) <= base.Ui32(int32(1)) {
		goto L156
	} else {
		goto L157
	}
L40:
	;
	v270 = v225 & int32(65535)
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	v272 = int32(0)
	v273 = m.G0
	v275 = v273 - int32(736)
	m.G0 = v275
	v278 = v275 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 688, 4))) = v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 160, 4))) = v272
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 12, 4))) = v272
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 20, 4))) = v275 + int32(48)
	v294 = v275 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 176, 4))) = v294
	v297 = v275 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 168, 4))) = v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 164, 4))) = v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 172, 4))) = v294
	goto L41
L41:
	;
	if v271 != int64(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	goto L45
L43:
	;
	v847 = v272
	goto L44
L44:
	;
	F__ZN5mtr_tD2Ev(m, v278)
	mBase = m.M
	v873 = m.ExcPending
	if v873 != 0 {
		goto L23
	} else {
		goto L154
	}
L45:
	;
	goto L48
L46:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 12, 4)))
	v847 = v844
	goto L44
L47:
	;
	v837 = int32(m.ExcTag)
	v838 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v275
	F__ZN5mtr_tD2Ev(m, v278)
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L23
	} else {
		goto L153
	}
L48:
	;
	v331 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 688, 4))) = v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 160, 4))) = v331
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 2))) = uint16(v331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))) = v331
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 16, 4))) = v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 712, 4))) = v331
	v348 = v275 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 176, 4))) = v348
	v351 = v275 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 168, 4))) = v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 164, 4))) = v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 172, 4))) = v348
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 6, 1))))
	v357 = v355 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 6, 1))) = uint8(v357)
	goto L50
L49:
	;
	F__ZN5mtr_t6commitEv(m, v278)
	mBase = m.M
	v830 = m.ExcPending
	if v830 != 0 {
		goto L47
	} else {
		goto L152
	}
L50:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v362 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+int32(32))), 0, 4))))
	v371 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v362<<(uint(int64(32))%64)|base.I64_extend_i32_u(v185), int32(2), int32(0), int32(10), v278, v275+int32(12))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L47
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	if v371 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v379 = base.AtomicLoad32_16u(m, v371, int32(30))
	if v379 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if base.B2i32(v379 != int32(0)) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L55:
	;
	v384 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	base.AtomicStore32_16(m, v371, int32(30), v384)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v388 = base.AtomicLoad32_16u(m, v371, int32(178))
	if v388&int32(16) != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	goto L54
L59:
	;
	v393 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v393 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v395 = base.AtomicLoad32_16u(m, v371, int32(30))
	if v395 == int32(0) {
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v408 = base.AtomicRmwOr32_16u(m, v371, int32(178), int32(16))
	goto L58
L63:
	;
	v400 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v400-v395)&int32(65535)) <= base.Ui32(v393) {
		goto L58
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 8)))
	F__Z21buf_read_ahead_linear9page_id_t(m, v415)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L47
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 168, 4)))
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 8)))
	if base.I32_wrap_i64(v419) == v185 {
		goto L75
	} else {
		goto L76
	}
L68:
	;
	goto L67
L69:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 168, 4)))
	if v185 != base.I32_wrap_i64(v544) {
		v564 = int32(56)
		goto L91
	} else {
		goto L92
	}
L70:
	;
	if v536 == int32(0) {
		goto L51
	} else {
		goto L89
	}
L71:
	;
	v524 = int32(65535)
	v525 = v521 & v524
	if base.Ui32(v523&v524) <= base.Ui32(v525) {
		goto L51
	} else {
		goto L88
	}
L72:
	;
	v515 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 42, 2))))
	v516 = int32(8)
	v521 = v513
	v523 = v515<<(uint(v516)%32) | int32(base.Ui32(v515)>>(uint(v516)%32))
	goto L71
L73:
	;
	v502 = int32(65535)
	v503 = v428 & v502
	v504 = int32(8)
	if base.Ui32((v429<<(uint(v504)%32)|int32(base.Ui32(v429)>>(uint(v504)%32)))&v502) <= base.Ui32(v503) {
		goto L51
	} else {
		goto L87
	}
L74:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 50, 4)))
	if v457 == int32(-1) {
		goto L51
	} else {
		goto L82
	}
L75:
	;
	v422 = v418 + v270
	v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 18, 2))))
	v424 = int32(8)
	v428 = v423<<(uint(v424)%32) | int32(base.Ui32(v423)>>(uint(v424)%32))
	v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 30, 2))))
	if v429 != 0 {
		goto L73
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v444 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 42, 2))))
	v445 = int32(8)
	if base.Ui32(int32(56)) < base.Ui32((v444<<(uint(v445)%32)|int32(base.Ui32(v444)>>(uint(v445)%32)))&int32(65535)) {
		v540 = v371
		v544 = v419
		goto L69
	} else {
		goto L81
	}
L78:
	;
	v430 = int32(65535)
	v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 42, 2))))
	v433 = int32(8)
	if base.Ui32(v428&v430) < base.Ui32((v432<<(uint(v433)%32)|int32(base.Ui32(v432)>>(uint(v433)%32)))&v430) {
		v540 = v371
		v544 = v419
		goto L69
	} else {
		goto L79
	}
L79:
	;
	v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 30, 2))))
	if v441 == int32(0) {
		goto L74
	} else {
		goto L80
	}
L80:
	;
	goto L51
L81:
	;
	goto L74
L82:
	;
	v460 = int32(16)
	v465 = int32(8)
	v475 = int32(0)
	v478 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v457^base.I32_rotr(v457, v460))&int32(-16711936))>>(uint(v465)%32))^base.I32_rotr(v457, v465))|v419&int64(-4294967296), int32(2), v475, v460, v278, v475)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L47
	} else {
		goto L83
	}
L83:
	;
	if v478 == int32(0) {
		goto L51
	} else {
		goto L84
	}
L84:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 168, 4)))
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 8)))
	if v185 != base.I32_wrap_i64(v484) {
		v513 = int32(56)
		goto L72
	} else {
		goto L85
	}
L85:
	;
	v487 = v482 + v270
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 18, 2))))
	v489 = int32(8)
	v493 = v488<<(uint(v489)%32) | int32(base.Ui32(v488)>>(uint(v489)%32))
	v494 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 30, 2))))
	if v494 == int32(0) {
		v513 = v493
		goto L72
	} else {
		goto L86
	}
L86:
	;
	v497 = int32(8)
	v521 = v493
	v523 = v494<<(uint(v497)%32) | int32(base.Ui32(v494)>>(uint(v497)%32))
	goto L71
L87:
	;
	v531 = v371
	v535 = v419
	v536 = v418 + v503
	goto L70
L88:
	;
	v531 = v478
	v535 = v484
	v536 = v482 + v525
	goto L70
L89:
	;
	v540 = v531
	v544 = v535
	goto L69
L90:
	;
	v575 = int32(65535)
	v578 = v574 & v575
	if base.Ui32(v572&v575) < base.Ui32(v578) {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	v566 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 42, 2))))
	v567 = int32(8)
	v572 = v564
	v574 = v566<<(uint(v567)%32) | int32(base.Ui32(v566)>>(uint(v567)%32))
	goto L90
L92:
	;
	v549 = v545 + v270
	v550 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 18, 2))))
	v551 = int32(8)
	v555 = v550<<(uint(v551)%32) | int32(base.Ui32(v550)>>(uint(v551)%32))
	v556 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 30, 2))))
	if v556 == int32(0) {
		v564 = v555
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v559 = int32(8)
	v572 = v555
	v574 = v556<<(uint(v559)%32) | int32(base.Ui32(v556)>>(uint(v559)%32))
	goto L90
L94:
	;
	v583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545+v578-int32(2))), 0, 2))))
	v584 = int32(8)
	v594 = v545 + (v583<<(uint(v584)%32)|int32(base.Ui32(v583)>>(uint(v584)%32)))&int32(65535)
	goto L96
L95:
	;
	v594 = int32(0)
	goto L96
L96:
	;
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 3, 1))))
	if v598 != int32(255) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if base.Ui64(v271) <= base.Ui64(v786) {
		goto L51
	} else {
		goto L139
	}
L98:
	;
	if base.I32_extend8_s(v598) < int32(0) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	v659 = v594 + int32(4)
	v660 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 4, 1))))
	if int32(0) <= v660 {
		goto L114
	} else {
		goto L115
	}
L101:
	;
	if base.Ui32(v598) <= base.Ui32(int32(191)) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	v656 = v598
	goto L103
L103:
	;
	v786 = base.I64_extend_i32_u(v656)
	goto L97
L104:
	;
	v606 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 3, 2))))
	v607 = int32(8)
	v786 = base.I64_extend_i32_u((v606<<(uint(v607)%32) | int32(base.Ui32(v606)>>(uint(v607)%32))) & int32(16383))
	goto L97
L105:
	;
	goto L106
L106:
	;
	if base.Ui32(v598) <= base.Ui32(int32(223)) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594+int32(5))), 0, 1))))
	v620 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 3, 2))))
	v786 = base.I64_extend_i32_u(v619 | (v620<<(uint(int32(16))%32)|v620)&int32(2096896))
	goto L97
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(v598) <= base.Ui32(int32(239)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 3, 4)))
	v632 = v630 & int32(-241)
	v638 = int32(8)
	v786 = base.I64_extend_i32_u(int32(base.Ui32((v630^base.I32_rotr(v632, int32(16)))&int32(-16711936))>>(uint(v638)%32)) ^ base.I32_rotr(v632, v638))
	goto L97
L111:
	;
	goto L112
L112:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 4, 4)))
	v650 = int32(8)
	v656 = int32(base.Ui32((v644^base.I32_rotr(v644, int32(16)))&int32(-16711936))>>(uint(v650)%32)) ^ base.I32_rotr(v644, v650)
	goto L103
L113:
	;
	v724 = v720 + v659
	v725 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 1))))
	if int32(0) <= v725 {
		goto L127
	} else {
		goto L128
	}
L114:
	;
	v718 = v660 & int32(255)
	v720 = int32(1)
	goto L113
L115:
	;
	goto L116
L116:
	;
	if base.Ui32(v660) <= base.Ui32(int32(-65)) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v668 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 2))))
	v669 = int32(8)
	v718 = (v668<<(uint(v669)%32) | int32(base.Ui32(v668)>>(uint(v669)%32))) & int32(16383)
	v720 = int32(2)
	goto L113
L118:
	;
	goto L119
L119:
	;
	if base.Ui32(v660) <= base.Ui32(int32(-33)) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594+int32(6))), 0, 1))))
	v682 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 4, 2))))
	v718 = v681 | (v682<<(uint(int32(16))%32)|v682)&int32(2096896)
	v720 = int32(3)
	goto L113
L121:
	;
	goto L122
L122:
	;
	if base.Ui32(v660) <= base.Ui32(int32(-17)) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	v694 = v692 & int32(-241)
	v700 = int32(8)
	v718 = int32(base.Ui32((v692^base.I32_rotr(v694, int32(16)))&int32(-16711936))>>(uint(v700)%32)) ^ base.I32_rotr(v694, v700)
	v720 = int32(4)
	goto L113
L124:
	;
	goto L125
L125:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 5, 4)))
	v712 = int32(8)
	v718 = int32(base.Ui32((v706^base.I32_rotr(v706, int32(16)))&int32(-16711936))>>(uint(v712)%32)) ^ base.I32_rotr(v706, v712)
	v720 = int32(5)
	goto L113
L126:
	;
	v786 = base.I64_extend_i32_u(v718)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v779)
	goto L97
L127:
	;
	v779 = v725 & int32(255)
	goto L126
L128:
	;
	goto L129
L129:
	;
	if base.Ui32(v725) <= base.Ui32(int32(-65)) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v732 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 2))))
	v733 = int32(8)
	v779 = (v732<<(uint(v733)%32) | int32(base.Ui32(v732)>>(uint(v733)%32))) & int32(16383)
	goto L126
L131:
	;
	goto L132
L132:
	;
	if base.Ui32(v725) <= base.Ui32(int32(-33)) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v744 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724+int32(2))), 0, 1))))
	v745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 2))))
	v779 = v744 | (v745<<(uint(int32(16))%32)|v745)&int32(2096896)
	goto L126
L134:
	;
	goto L135
L135:
	;
	if base.Ui32(v725) <= base.Ui32(int32(-17)) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	v756 = v754 & int32(-241)
	v762 = int32(8)
	v779 = int32(base.Ui32((v754^base.I32_rotr(v756, int32(16)))&int32(-16711936))>>(uint(v762)%32)) ^ base.I32_rotr(v756, v762)
	goto L126
L137:
	;
	goto L138
L138:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 1, 4)))
	v773 = int32(8)
	v779 = int32(base.Ui32((v767^base.I32_rotr(v767, int32(16)))&int32(-16711936))>>(uint(v773)%32)) ^ base.I32_rotr(v767, v773)
	goto L126
L139:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4)))
	if v788 == v185 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	F__ZN5mtr_t6commitEv(m, v278)
	mBase = m.M
	v822 = m.ExcPending
	if v822 != 0 {
		goto L47
	} else {
		goto L151
	}
L141:
	;
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 168, 4)))
	v791 = v790 + v270
	v792 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 30, 2))))
	if v792 != 0 {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	goto L143
L143:
	;
	v815 = F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t(m, v60, int32(1), v185, v788, v278, v275+int32(12))
	mBase = m.M
	v816 = m.ExcPending
	if v816 != 0 {
		goto L47
	} else {
		goto L149
	}
L144:
	;
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, v278, v540, v791+int32(18), v805&int32(65535))
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L47
	} else {
		goto L148
	}
L145:
	;
	v793 = int32(8)
	v805 = v792<<(uint(v793)%32) | int32(base.Ui32(v792)>>(uint(v793)%32))
	goto L144
L146:
	;
	goto L147
L147:
	;
	v798 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 42, 2))))
	v799 = int32(8)
	v805 = v798<<(uint(v799)%32) | int32(base.Ui32(v798)>>(uint(v799)%32))
	goto L144
L148:
	;
	goto L140
L149:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 12, 4)))
	if v817 != 0 {
		goto L51
	} else {
		goto L150
	}
L150:
	;
	goto L140
L151:
	;
	goto L48
L152:
	;
	goto L46
L153:
	;
	{
		m.ExcTag = uint32(v837)
		m.ExcVals[0] = uint64(v838)
		m.ExcPending = 1
	}
	goto L23
L154:
	;
	m.G0 = v275 + int32(736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = v847
	v1629 = v197
	v1634 = v202
	goto L25
L155:
	;
	v901 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 38, 2))))
	v902 = int32(8)
	v906 = v901<<(uint(v902)%32) | int32(base.Ui32(v901)>>(uint(v902)%32))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 34, 4)))
	v917 = int32(base.Ui32((v907^base.I32_rotr(v907, int32(16)))&int32(-16711936))>>(uint(v902)%32)) ^ base.I32_rotr(v907, v902)
	v919 = base.B2i32(v907 == int32(-1))
	if v919 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L156:
	;
	v882 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 48, 8)))
	v884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587048, 0, 8)))
	if base.Ui64(v882) < base.Ui64(v884) {
		goto L155
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	if (v197|v879)&int32(1) != 0 {
		v1629 = v197
		v1634 = v879
		goto L25
	} else {
		goto L160
	}
L159:
	;
	goto L158
L160:
	;
	v889 = int32(0)
	v892 = base.AtomicLoad32_8u(m, int32(27587082), v889)
	if v60 != v892<<(uint(int32(7))%32)+int32(18656576) {
		v1629 = v889
		v1634 = v879
		goto L25
	} else {
		goto L161
	}
L161:
	;
	v900 = base.AtomicRmwOr32(m, v60, int32(56), int32(1))
	v1629 = v889
	v1634 = v879
	goto L25
L162:
	;
	if base.Ui32(v113) <= base.Ui32(v917) {
		v1600 = v197
		v1605 = v879
		goto L29
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v932 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, v144, int32(46), v220, v190&int32(65535), v113, v87)
	mBase = m.M
	v933 = m.ExcPending
	if v933 != 0 {
		goto L23
	} else {
		goto L168
	}
L165:
	;
	v924 = v906 & int32(65535)
	if base.Ui32(v924) < base.Ui32(int32(44)) {
		v1600 = v197
		v1605 = v879
		goto L29
	} else {
		goto L166
	}
L166:
	;
	if base.Ui32(v174) <= base.Ui32(v924) {
		v1600 = v197
		v1605 = v879
		goto L29
	} else {
		goto L167
	}
L167:
	;
	goto L164
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = v932
	if v932 != 0 {
		v1629 = v197
		v1634 = v879
		goto L25
	} else {
		goto L169
	}
L169:
	;
	v937 = base.AtomicRmwAdd32(m, v144, int32(180), int32(1))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 168, 4)))
	v940 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938+v227)), 30, 2))))
	if v940 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	F__ZN5mtr_t6commitEv(m, v87)
	mBase = m.M
	v1501 = m.ExcPending
	if v1501 != 0 {
		goto L23
	} else {
		goto L278
	}
L171:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 70, 4)))
	v947 = int32(8)
	v951 = int32(base.Ui32((v941^base.I32_rotr(v941, int32(16)))&int32(-16711936))>>(uint(v947)%32)) ^ base.I32_rotr(v941, v947)
	v952 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 56, 2))))
	switch (v952<<(uint(v947)%32)|int32(base.Ui32(v952)>>(uint(v947)%32)))&int32(65535) - int32(2) {
	case 0:
		goto L173
	default:
		goto L170
	case 2:
		goto L174
	}
L172:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 4))) = v1242 - v951
	v1247 = F__Z25fseg_free_step_not_headerP11buf_block_tmP5mtr_tb(m, v220, int32(60), v87, int32(0))
	mBase = m.M
	v1248 = m.ExcPending
	if v1248 != 0 {
		goto L23
	} else {
		goto L231
	}
L173:
	;
	v979 = int32(0)
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 4)))
	if v980 == v979 {
		goto L177
	} else {
		goto L178
	}
L174:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 168, 4)))
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 42, 4)))
	v971 = int32(8)
	v977 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v87, v144, v962+int32(42), int32(base.Ui32((v965^base.I32_rotr(v965, int32(16)))&int32(-16711936))>>(uint(v971)%32))^base.I32_rotr(v965, v971)-v951)
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L23
	} else {
		goto L175
	}
L175:
	;
	goto L172
L176:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 168, 4)))
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 38, 4)))
	if v1043 != 0 {
		goto L186
	} else {
		goto L187
	}
L177:
	;
	v1028 = v979
	v1030 = int32(1)
	goto L176
L178:
	;
	goto L179
L179:
	;
	v986 = v980
	goto L180
L180:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 164, 4)))
	v1012 = base.B2i32(v1011 != v185)
	if v185 == v1011 {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	v1028 = v979
	v1030 = v1012
	goto L176
L182:
	;
	v1028 = v986
	v1030 = v1012
	goto L176
L183:
	;
	goto L184
L184:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 208, 4)))
	if v1014 != 0 {
		v986 = v1014
		goto L180
	} else {
		goto L185
	}
L185:
	;
	goto L181
L186:
	;
	F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t(m, v144, v87)
	mBase = m.M
	v1045 = m.ExcPending
	if v1045 != 0 {
		goto L23
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	if v1030 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	goto L188
L190:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4)))
	if v1048 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L191:
	;
	goto L192
L192:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 168, 4)))
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1210 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, v87, v144, v1198+int32(base.Ui32(v1200)>>(uint(int32(2))%32))&int32(1073741820)+int32(72), v1210-int64(1))
	mBase = m.M
	v1214 = m.ExcPending
	if v1214 != 0 {
		goto L23
	} else {
		goto L230
	}
L193:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v1055 = m.ExcPending
	if v1055 != 0 {
		goto L23
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4)))
	v1057 = v1028 + v1056
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 4, 4)))
	if v1058 != 0 {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L197:
	;
	if v1064 != 0 {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058+v1056)), 0, 4))) = v1060
	v1064 = v1060
	goto L197
L199:
	;
	goto L200
L200:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 88, 4))) = v1062
	v1064 = v1062
	goto L197
L201:
	;
	v1066 = v1064 + v1056
	goto L203
L202:
	;
	v1066 = v179
	goto L203
L203:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 4, 4))) = v1067
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 8))) = int64(0)
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v1071 - int32(1)
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 0, 4)))
	v1077 = v1075 << (uint(int32(2)) % 32)
	v1079 = v1077 + int32(72)
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079+v1080)), 0, 4))) = int32(-1)
	v1088 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1088) {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	v1162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))))
	if v1162&int32(1) == int32(0) {
		goto L222
	} else {
		goto L223
	}
L205:
	;
	v1091 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(16), 8))), uint64(v1091))
	goto L204
L206:
	;
	goto L207
L207:
	;
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))))
	v1096 = v1094 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))) = uint8(v1096)
	if v1094&int32(3) == int32(1) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	goto L204
L209:
	;
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	if v1102 == int32(0) {
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
	v1110 = v1107
	v1111 = v1102 << (uint(int32(3)) % 32)
	goto L211
L211:
	;
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4)))
	if v1114 != v144 {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	goto L208
L213:
	;
	v1146 = int32(8)
	v1149 = v1111 - v1146
	if v1149 != 0 {
		v1110 = v1110 + v1146
		v1111 = v1149
		goto L211
	} else {
		goto L221
	}
L214:
	;
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110+int32(4))), 0, 4)))
	if v1118&int32(6) == int32(0) {
		goto L213
	} else {
		goto L215
	}
L215:
	;
	if v1118&int32(16) != 0 {
		goto L208
	} else {
		goto L216
	}
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110+int32(4))), 0, 4))) = v1118 | int32(16)
	v1130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))))
	if v1130&int32(8) != 0 {
		goto L208
	} else {
		goto L217
	}
L217:
	;
	v1134 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(16), 8)))))
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))))
	if base.Ui64(v1134) < base.Ui64(int64(2)) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v1142 = int32(8)
	goto L220
L219:
	;
	v1142 = int32(0)
	goto L220
L220:
	;
	v1143 = v1135&int32(247) | v1142
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))) = uint8(v1143)
	goto L204
L221:
	;
	goto L212
L222:
	;
	v1167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
	v1169 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, v87, v1167, v144, int32(2), v1079)
	mBase = m.M
	v1170 = m.ExcPending
	if v1170 != 0 {
		goto L23
	} else {
		goto L225
	}
L223:
	;
	goto L224
L224:
	;
	if v1028 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L225:
	;
	v1171 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 0, 2))) = uint16(v1171)
	v1174 = v1077 + int32(76)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 2))) = uint16(v1174)
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 516, 4))) = v1169 - v1176 - int32(6)
	goto L224
L226:
	;
	goto L192
L227:
	;
	F_dlfree(m, v1028)
	mBase = m.M
	goto L226
L228:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1186 == int32(0) {
		goto L227
	} else {
		goto L229
	}
L229:
	;
	v1190 = F_malloc_usable_size(m, v1028)
	mBase = m.M
	v1193 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1190))
	goto L227
L230:
	;
	goto L172
L231:
	;
	if v1247 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v1252 = v220 + int32(32)
	goto L235
L233:
	;
	goto L234
L234:
	;
	goto L274
L235:
	;
	v1280 = int32(1)
	v1281 = int32(180)
	v1282 = base.AtomicRmwAdd32(m, v144, v1281, v1280)
	v1285 = base.AtomicRmwAdd32(m, v220, v1281, v1280)
	F__ZN5mtr_t6commitEv(m, v87)
	mBase = m.M
	v1287 = m.ExcPending
	if v1287 != 0 {
		goto L23
	} else {
		goto L237
	}
L236:
	;
	goto L234
L237:
	;
	v1288 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 688, 4))) = v1288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 160, 4))) = v1288
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 2))) = uint16(v1288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v1288
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))) = v1288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 712, 4))) = v1288
	v1305 = v84 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 176, 4))) = v1305
	v1308 = v84 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4))) = v1308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 164, 4))) = v1308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 172, 4))) = v1305
	v1312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))))
	v1314 = v1312 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))) = uint8(v1314)
	goto L238
L238:
	;
	v1316 = m.G1
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+int32(4))), 0, 4)))
	goto L240
L239:
	;
	v1344 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v220, int32(164), 4)))))
	if v1319 == v1344 {
		goto L253
	} else {
		goto L254
	}
L240:
	;
	v1321 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(164), 4)))))
	if v1319 == v1321 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 160, 4))) = v1323 + int32(1)
	goto L239
L242:
	;
	goto L243
L243:
	;
	v1327 = int32(0)
	v1330 = base.AtomicRmwCmpxchg32(m, v177, v1327, v1327, int32(3))
	if v1330 != 0 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v177)
	mBase = m.M
	v1332 = m.ExcPending
	if v1332 != 0 {
		goto L23
	} else {
		goto L247
	}
L245:
	;
	goto L246
L246:
	;
	v1335 = base.AtomicRmwOr32(m, v144, int32(156), int32(-2147483648))
	if v1335 != 0 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	goto L246
L248:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v177, v1335)
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L23
	} else {
		goto L251
	}
L249:
	;
	goto L250
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(164), 4))), uint32(v1319))
	goto L239
L251:
	;
	goto L250
L252:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 4)))
	if base.Ui32(v1367) <= base.Ui32(v1366) {
		goto L264
	} else {
		goto L265
	}
L253:
	;
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 160, 4))) = v1346 + int32(1)
	goto L252
L254:
	;
	goto L255
L255:
	;
	v1350 = int32(0)
	v1353 = base.AtomicRmwCmpxchg32(m, v1252, v1350, v1350, int32(3))
	if v1353 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v1252)
	mBase = m.M
	v1355 = m.ExcPending
	if v1355 != 0 {
		goto L23
	} else {
		goto L259
	}
L257:
	;
	goto L258
L258:
	;
	v1358 = base.AtomicRmwOr32(m, v220, int32(156), int32(-2147483648))
	if v1358 != 0 {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	goto L258
L260:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v1252, v1358)
	mBase = m.M
	v1360 = m.ExcPending
	if v1360 != 0 {
		goto L23
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v220, int32(164), 4))), uint32(v1319))
	goto L252
L263:
	;
	goto L262
L264:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v181, v84+int32(48), int32(8))
	mBase = m.M
	v1373 = m.ExcPending
	if v1373 != 0 {
		goto L23
	} else {
		goto L267
	}
L265:
	;
	v1375 = v1366
	goto L266
L266:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
	v1379 = v1376 + v1375<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 0, 4))) = v144
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	v1385 = v1383 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4))) = v1385
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 4)))
	if base.Ui32(v1387) <= base.Ui32(v1385) {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	v1375 = v1374
	goto L266
L268:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v181, v84+int32(48), int32(8))
	mBase = m.M
	v1393 = m.ExcPending
	if v1393 != 0 {
		goto L23
	} else {
		goto L271
	}
L269:
	;
	v1395 = v1385
	goto L270
L270:
	;
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
	v1399 = v1396 + v1395<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 0, 4))) = v220
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4))) = v1403 + int32(1)
	v1409 = F__Z25fseg_free_step_not_headerP11buf_block_tmP5mtr_tb(m, v220, int32(60), v87, int32(0))
	mBase = m.M
	v1410 = m.ExcPending
	if v1410 != 0 {
		goto L23
	} else {
		goto L272
	}
L271:
	;
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	v1395 = v1394
	goto L270
L272:
	;
	if v1409 == int32(0) {
		goto L235
	} else {
		goto L273
	}
L273:
	;
	goto L236
L274:
	;
	v1469 = F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m, v220, int32(60), v87, int32(0))
	mBase = m.M
	v1470 = m.ExcPending
	if v1470 != 0 {
		goto L23
	} else {
		goto L276
	}
L275:
	;
	goto L170
L276:
	;
	if v1469 == int32(0) {
		goto L274
	} else {
		goto L277
	}
L277:
	;
	goto L275
L278:
	;
	v1502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 40, 4))) = v1502 - int32(1)
	v1506 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 688, 4))) = v1506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 160, 4))) = v1506
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 2))) = uint16(v1506)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v1506
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))) = v1506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 712, 4))) = v1506
	v1523 = v84 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 176, 4))) = v1523
	v1526 = v84 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4))) = v1526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 164, 4))) = v1526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 172, 4))) = v1523
	v1530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))))
	v1532 = v1530 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 6, 1))) = uint8(v1532)
	goto L279
L279:
	;
	v1534 = m.G1
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534+int32(4))), 0, 4)))
	goto L281
L280:
	;
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 4)))
	if base.Ui32(v1562) <= base.Ui32(v1561) {
		goto L293
	} else {
		goto L294
	}
L281:
	;
	v1539 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(164), 4)))))
	if v1537 == v1539 {
		goto L282
	} else {
		goto L283
	}
L282:
	;
	v1541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 160, 4))) = v1541 + int32(1)
	goto L280
L283:
	;
	goto L284
L284:
	;
	v1545 = int32(0)
	v1548 = base.AtomicRmwCmpxchg32(m, v177, v1545, v1545, int32(3))
	if v1548 != 0 {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v177)
	mBase = m.M
	v1550 = m.ExcPending
	if v1550 != 0 {
		goto L23
	} else {
		goto L288
	}
L286:
	;
	goto L287
L287:
	;
	v1553 = base.AtomicRmwOr32(m, v144, int32(156), int32(-2147483648))
	if v1553 != 0 {
		goto L289
	} else {
		goto L290
	}
L288:
	;
	goto L287
L289:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v177, v1553)
	mBase = m.M
	v1555 = m.ExcPending
	if v1555 != 0 {
		goto L23
	} else {
		goto L292
	}
L290:
	;
	goto L291
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(164), 4))), uint32(v1537))
	goto L280
L292:
	;
	goto L291
L293:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v181, v84+int32(48), int32(8))
	mBase = m.M
	v1568 = m.ExcPending
	if v1568 != 0 {
		goto L23
	} else {
		goto L296
	}
L294:
	;
	v1570 = v1561
	goto L295
L295:
	;
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
	v1574 = v1571 + v1570<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 0, 4))) = v144
	v1578 = int32(1)
	v1579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4))) = v1579 + v1578
	if v919 == int32(0) {
		v185 = v917
		v190 = v906
		v197 = v1578
		v202 = v879
		goto L33
	} else {
		goto L297
	}
L296:
	;
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
	v1570 = v1569
	goto L295
L297:
	;
	goto L34
L298:
	;
	goto L22
L299:
	;
	{
		m.ExcTag = uint32(v1670)
		m.ExcVals[0] = uint64(v1671)
		m.ExcPending = 1
	}
	goto L7
L300:
	;
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	F__ZN5mtr_tD2Ev(m, v87)
	mBase = m.M
	v1711 = m.ExcPending
	if v1711 != 0 {
		goto L7
	} else {
		goto L312
	}
L301:
	;
	v1682 = base.AtomicLoad32_8u(m, int32(27587082), int32(0))
	if v60 != v1682<<(uint(int32(7))%32)+int32(18656576) {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1690 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587328), int32(0), 4)))))
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v1690 != v1691 {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v1695 = base.AtomicRmwAnd32(m, v60, int32(56), int32(-2))
	goto L305
L304:
	;
	goto L305
L305:
	;
	v1697 = int32(1)
	v1700 = (v1682 + v1697) & int32(127)
	v1703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if v1703 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1704 = v1697
	goto L308
L307:
	;
	v1704 = v1700
	goto L308
L308:
	;
	if v1700 != 0 {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v1705 = v1700
	goto L311
L310:
	;
	v1705 = v1704
	goto L311
L311:
	;
	base.AtomicStore32_8(m, int32(27587082), int32(0), v1705)
	goto L300
L312:
	;
	m.G0 = v84 + int32(736)
	goto L313
L313:
	;
	goto L317
L314:
	;
	if v1709 != 0 {
		v1787 = v1709
		goto L1
	} else {
		goto L329
	}
L316:
	;
	goto L314
L317:
	;
	v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v1726 = int32(1)
	v1730 = v1725 & int32(2147483647)
	if v1730 != v1726 {
		goto L319
	} else {
		goto L320
	}
L318:
	;
	if v1737 != 0 {
		goto L326
	} else {
		goto L327
	}
L319:
	;
	v1733 = v1725 - v1726
	goto L321
L320:
	;
	v1733 = int32(0)
	goto L321
L321:
	;
	if v1730 != int32(2147483647) {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1737 = v1733
	goto L324
L323:
	;
	v1737 = int32(0)
	goto L324
L324:
	;
	v1739 = base.AtomicRmwCmpxchg32(m, v67, int32(0), v1725, v1737)
	if v1739 != v1725 {
		goto L317
	} else {
		goto L325
	}
L325:
	;
	goto L318
L326:
	;
	goto L316
L327:
	;
	v1741 = int32(0)
	if base.B2i32(v1724 == v1741)&base.B2i32(v1741 <= v1725) != 0 {
		goto L326
	} else {
		goto L328
	}
L328:
	;
	F___wasilibc_futex_wake_wasix(m, v67, v1730)
	mBase = m.M
	goto L326
L329:
	;
	goto L6
L330:
	;
	goto L3
}
func F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	v10 = m.G0
	v12 = v10 - int32(672)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v16 = int32(47)
	v17 = F___strchrnul(m, v15, v16)
	mBase = m.M
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v19 == v16 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v23 = v17
	goto L4
L3:
	;
	v23 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	v26 = v23 - v15
	goto L7
L6:
	;
	v26 = int32(0)
	goto L7
L7:
	;
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	base.MemoryCopy(m, v12+int32(336), v14, v26)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v33 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(336)+v26)), 0, 1))) = uint8(v33)
	v36 = F_strstr(m, v14, int32(8573973))
	mBase = m.M
	if v36 == v33 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	m.G0 = v12 + int32(672)
	return base.B2i32(v36 == int32(0))
L12:
	;
	v39 = v26 + v14
	v41 = v39 + int32(1)
	v43 = F_strlen(m, v41)
	mBase = m.M
	v44 = int32(0)
	if v41&int32(3) == v44 {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	goto L14
L14:
	;
	v215 = F__Z21filename_to_tablenamePKcPcmb(m, v12+int32(336), l1, int32(193), int32(1))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L55
	} else {
		goto L58
	}
L15:
	;
	if v190 != 0 {
		goto L49
	} else {
		goto L50
	}
L16:
	;
	v190 = int32(0)
	goto L15
L17:
	;
	v168 = v160
	v169 = v161
	goto L43
L18:
	;
	if v115 == int32(0) {
		goto L16
	} else {
		goto L34
	}
L19:
	;
	v113 = v41
	v114 = v43
	v115 = base.B2i32(v43 != v44)
	goto L18
L20:
	;
	if v43 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v55 == int32(35) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v160 = v41
	v161 = v43
	goto L17
L23:
	;
	goto L24
L24:
	;
	v60 = v43 - int32(1)
	v61 = int32(0)
	v62 = base.B2i32(v60 != v61)
	v64 = v39 + int32(2)
	if v64&int32(3) == v61 {
		v113 = v64
		v114 = v60
		v115 = v62
		goto L18
	} else {
		goto L25
	}
L25:
	;
	if v60 == int32(0) {
		v113 = v64
		v114 = v60
		v115 = v62
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	if v71 == int32(35) {
		v160 = v64
		v161 = v60
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v76 = v43 - int32(2)
	v77 = int32(0)
	v78 = base.B2i32(v76 != v77)
	v228 = int32(3)
	v80 = v39 + v228
	if v80&v228 == v77 {
		v113 = v80
		v114 = v76
		v115 = v78
		goto L18
	} else {
		goto L28
	}
L28:
	;
	if v76 == int32(0) {
		v113 = v80
		v114 = v76
		v115 = v78
		goto L18
	} else {
		goto L29
	}
L29:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v87 == int32(35) {
		v160 = v80
		v161 = v76
		goto L17
	} else {
		goto L30
	}
L30:
	;
	v91 = int32(3)
	v92 = v43 - v91
	v93 = int32(0)
	v94 = base.B2i32(v92 != v93)
	v96 = v39 + int32(4)
	if v96&v91 == v93 {
		v113 = v96
		v114 = v92
		v115 = v94
		goto L18
	} else {
		goto L31
	}
L31:
	;
	if v92 == int32(0) {
		v113 = v96
		v114 = v92
		v115 = v94
		goto L18
	} else {
		goto L32
	}
L32:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v103 == int32(35) {
		v160 = v96
		v161 = v92
		goto L17
	} else {
		goto L33
	}
L33:
	;
	v110 = v43 - int32(4)
	v113 = v39 + int32(5)
	v114 = v110
	v115 = base.B2i32(v110 != int32(0))
	goto L18
L34:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v118 == int32(35) {
		v152 = v113
		v153 = v114
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if v153 == int32(0) {
		goto L16
	} else {
		goto L42
	}
L36:
	;
	if base.Ui32(v114) < base.Ui32(int32(4)) {
		v152 = v113
		v153 = v114
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v131 = v113
	v132 = v114
	goto L38
L38:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v136 = v135 ^ int32(589505315)
	v139 = int32(-2139062144)
	if (int32(16843008)-v136|v136)&v139 != v139 {
		v160 = v131
		v161 = v132
		goto L17
	} else {
		goto L40
	}
L39:
	;
	v152 = v144
	v153 = v146
	goto L35
L40:
	;
	v143 = int32(4)
	v144 = v131 + v143
	v146 = v132 - v143
	if base.Ui32(int32(3)) < base.Ui32(v146) {
		v131 = v144
		v132 = v146
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v160 = v152
	v161 = v153
	goto L17
L43:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if int32(35) == v171 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L16
L45:
	;
	v190 = v168
	goto L15
L46:
	;
	goto L47
L47:
	;
	v173 = int32(1)
	v176 = v169 - v173
	if v176 != 0 {
		v168 = v168 + v173
		v169 = v176
		goto L43
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	v192 = v190 - v41
	goto L51
L50:
	;
	v192 = v43
	goto L51
L51:
	;
	if v192 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	base.MemoryCopy(m, v12, v41, v192)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v192)), 0, 1))) = uint8(v195)
	v201 = F__Z21filename_to_tablenamePKcPcmb(m, v12+int32(336), l1, int32(193), int32(1))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	return int32(0)
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v201
	v208 = F__Z21filename_to_tablenamePKcPcmb(m, v12, l2, int32(193), int32(1))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v208
	goto L11
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v215
	goto L11
}
func F__ZNK12sp_instr_set14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3
	return
}
func F__ZNK13Schema_oracle13map_data_typeEP3THDPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	if l2 == int32(18769992) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397891, 0, 1))))
		if v9 != 0 {
			v10 = int32(18770004)
		} else {
			v10 = int32(18769968)
		}
		v11 = v10
	} else {
		v11 = l2
	}
	return v11
}
func F__ZNK13Time_zone_utc15TIME_to_gmt_secEPK13st_mysql_timePj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
	return int32(0)
}
func F__ZNK14Sql_cmd_update16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v4 != 0 {
		v5 = int32(72)
	} else {
		v5 = int32(4)
	}
	return v5
}
func F__ZNK14Sys_var_plugin16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27402856))), 0, 4)))
	if v7 == int32(0) {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		v15 = F_strmake_root(m, v12, v13, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}
func F__ZNK14select_dumpvar19check_simple_selectEv(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	v3 = int32(0)
	F_my_error(m, int32(1323), v3, v3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return int32(1)
	}
}
func F__ZNK16Sql_cmd_resignal16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	return int32(130)
}
func F__ZNK20Field_datetime_hires8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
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
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18769972, 0, 8)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16951992, 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16951996, 0, 4)))
	if v30 != 0 {
		v31 = int32(8827213)
	} else {
		v31 = int32(8953159)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v30
	if v30 != 0 {
		v41 = int32(8930950)
	} else {
		v41 = int32(8953159)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = base.I64_rotl(v16, int64(32))
	v48 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v20, v19, v18, int32(8505579), v13)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v48
		m.G0 = v13 + int32(32)
		return
	}
}
func F__ZNK21Optimizer_hint_parser13Subquery_hint19resolve_for_qb_nameEP13Parse_contextN24Optimizer_hint_tokenizer7TokenIDEPK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v54 int32
	_ = v54
	v9 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, l1, l3, int32(8), int32(1))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4)))
			if v17 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v22 = int32(0)
				F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v18, int32(4219), int32(8), int32(1), l3, v22, v22, l0)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
				if v28&int64(256) != int64(0) {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v37 = int32(0)
					F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v33, int32(4219), int32(8), int32(1), l3, v37, v37, l0)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					v43 = int64(256)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v28 | v43
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v46 | v43
					switch l2 - int32(269) {
					case 0:
						v54 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v54
					default:
					case 4:
						v54 = int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v54
					}
					return v9
				}
			}
		}
	}
}
func F__ZNK22subselect_union_engine9no_tablesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v5 = v2 + int32(12)
	goto L1
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return base.B2i32(v6 == int32(0))
L3:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 320, 4)))
	if v7 == int32(0) {
		v5 = v6
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	goto L5
}
func F__ZNK24subselect_hash_sj_engine4colsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 24, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK25Sp_rcontext_handler_local10get_cursorEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+l2<<(uint(int32(2))%32))), 0, 4)))
	return v9
}
func F__ZNK25Sp_rcontext_handler_local13get_pvariableEPK11sp_pcontextj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	v7 = l1
	goto L2
L1:
	;
	return v50
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
	if base.Ui32(l2) < base.Ui32(v12) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v50 = int32(0)
	goto L1
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
	if v43 != 0 {
		v7 = v43
		goto L2
	} else {
		goto L14
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4)))
	if v14 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v14<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if base.Ui32(v24) < base.Ui32(l2) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v28 = v14
	v29 = v17
	goto L8
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if l2 != v32 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v50 = v31
	goto L1
L10:
	;
	v37 = v28 - int32(1)
	if v37 != 0 {
		v28 = v37
		v29 = v29 + int32(4)
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	goto L4
L14:
	;
	goto L3
}
func F__ZNK27Default_object_creation_ctx10change_envEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4))) = v4
	v9 = m.G0
	v10 = int32(16)
	v11 = v9 - v10
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v18 = v11 + int32(12)
	v19 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v3, v14, v16, v18)
	mBase = m.M
	v20 = int32(1)
	v21 = v19 ^ v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10456, 1))) = uint8(v21)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
	v28 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v3, v24, v25, v18)
	mBase = m.M
	v30 = v28 ^ v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10457, 1))) = uint8(v30)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2480, 4)))
	v37 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v3, v33, v34, v18)
	mBase = m.M
	v39 = v37 ^ v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10458, 1))) = uint8(v39)
	m.G0 = v11 + v10
	return
}
func F__ZNK27Stored_routine_creation_ctx17create_backup_ctxEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	v4 = m.G0
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	v10 = F_thd_alloc(m, v8, int32(16))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v4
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16844116)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v22
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16769212)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16769076)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v28
		} else {
		}
		return v10
	}
}
func F__ZNK27sp_instr_set_ps_placeholder14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3
	return
}
func F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	v8 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
	if v18&int32(128) == v8 {
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v23
		v45 = v8
		v46 = v8
	} else {
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v27
		v31 = base.I32_wrap_i64(int64(base.Ui64(v27) >> (uint(int64(32)) % 64)))
		v34 = int32(7)
		v35 = (v31 + int32(1)) & v34
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))) = uint8(v35)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = base.I32_wrap_i64(v27) + base.B2i32(v31&int32(255) == v34)
		v45 = v26
		v46 = v25
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v17
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 388, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, l2, l5, v15+int32(20), v15+int32(8), l0, l6)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		return int32(0)
	} else {
		m.G0 = v15 + int32(32)
		return v57
	}
}
func F__ZNK28Sp_handler_package_procedure15sp_find_routineEP3THDPK23Database_qualified_nameb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	var v71 int64
	_ = v71
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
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
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	v11 = m.G0
	v13 = v11 - int32(240)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v19 = F_strlen(m, v15)
	mBase = m.M
	v26 = v19 + int32(1)
	goto L4
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v60
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v60
	v63 = m.G0
	v65 = v63 - int32(32)
	m.G0 = v65
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 8))) = v67
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 8))) = v71
	v77 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, l1+int32(260), v65+int32(16))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	if v38 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	goto L2
L4:
	;
	v28 = int32(0)
	if v26 == v28 {
		v38 = v28
		goto L3
	} else {
		goto L6
	}
L5:
	;
	v38 = v33
	goto L3
L6:
	;
	v32 = v26 - int32(1)
	v33 = v32 + v15
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v34 != int32(46) {
		v26 = v32
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v42
	v60 = v42
	goto L1
L9:
	;
	goto L10
L10:
	;
	v45 = v13 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v45
	v47 = int32(201)
	v48 = v38 - v15
	if base.Ui32(v47) <= base.Ui32(v48) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v51 = v47
	goto L13
L12:
	;
	v51 = v48
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v51
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	base.MemoryCopy(m, v45, v15, v51)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v45)), 0, 1))) = uint8(v55)
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
	v60 = v57
	goto L1
L17:
	;
	return int32(0)
L18:
	;
	if l3 != 0 {
		v100 = v77
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v100 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L20:
	;
	if v77 != 0 {
		v100 = v77
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v86 = F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m, int32(18561416), l1, v65+int32(16), v65+int32(12))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	if v86 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v90 = int32(18561416)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561416, 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 52, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32) int32)(m, v90, l1)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L17
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	v100 = v99
	goto L19
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	F__Z15sp_cache_insertPP8sp_cacheP7sp_head(m, v94, v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v100 = v96
	goto L19
L28:
	;
	m.G0 = v65 + int32(32)
	m.G0 = v13 + int32(240)
	return v165
L29:
	;
	v165 = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v105 = base.I32_wrap_i64(v104)
	v109 = F_strlen(m, v105)
	mBase = m.M
	v116 = v109 + int32(1)
	goto L34
L32:
	;
	v129 = int32(0)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 20, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L17
	} else {
		goto L38
	}
L33:
	;
	goto L32
L34:
	;
	v118 = int32(0)
	if v116 == v118 {
		v128 = v118
		goto L33
	} else {
		goto L36
	}
L35:
	;
	v128 = v123
	goto L33
L36:
	;
	v122 = v116 - int32(1)
	v123 = v122 + v105
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	if v124 != int32(46) {
		v116 = v122
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	if v128 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v141 = v128 - v105 + int32(1)
	goto L41
L40:
	;
	v141 = int32(0)
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = base.I32_wrap_i64(int64(base.Ui64(v104)>>(uint(int64(32))%64))) - v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v141 + v105
	if v132 == int32(0) {
		v165 = v129
		goto L28
	} else {
		goto L42
	}
L42:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 24, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L17
	} else {
		goto L43
	}
L43:
	;
	v156 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v132+int32(2520), v65+int32(4), v154)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L17
	} else {
		goto L44
	}
L44:
	;
	if v156 == int32(0) {
		v165 = v129
		goto L28
	} else {
		goto L45
	}
L45:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4396, 4)))
	if v160 == int32(0) {
		v165 = v129
		goto L28
	} else {
		goto L46
	}
L46:
	;
	v163 = F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head(m, l0, l1, l2, v160)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L17
	} else {
		goto L47
	}
L47:
	;
	v165 = v163
	goto L28
}
func F__ZNK29Func_handler_assoc_array_next7val_strEP17Item_handled_funcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	v14 = F___dynamic_cast(m, l1, int32(16265756), int32(16888780), int32(-2))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10476, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v18, v20)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v26<<(uint(int32(2))%32))), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4)))
			if v31 != 0 {
				v35 = F___dynamic_cast(m, v31, int32(16042980), int32(16889856), int32(0))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = v35
					v38 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18521900)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v38)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(343597383680)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4)))
					v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v50, v9+int32(8))
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						v64 = int32(m.ExcTag)
						v65 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v68 == int32(1) {
							v71 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v55 == int32(0) {
							v83 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v83)
							v90 = int32(0)
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v91 == int32(1) {
								v94 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v96)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(112)
									return v90
								}
							} else {
								m.G0 = v9 + int32(112)
								return v90
							}
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 596, 4)))
							v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v37, v55, l2)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								v64 = int32(m.ExcTag)
								v65 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v68 == int32(1) {
									v71 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v73)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v64)
											m.ExcVals[0] = uint64(v65)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v61)
								if v61 != 0 {
									v88 = int32(0)
								} else {
									v88 = l2
								}
								v90 = v88
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v91 == int32(1) {
									v94 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v96)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(112)
										return v90
									}
								} else {
									m.G0 = v9 + int32(112)
									return v90
								}
							}
						}
					}
				}
			} else {
				v37 = int32(0)
				v38 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18521900)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v38)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(343597383680)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4)))
				v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v50, v9+int32(8))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v68 == int32(1) {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v55 == int32(0) {
						v83 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v83)
						v90 = int32(0)
						v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v91 == int32(1) {
							v94 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v96)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(112)
								return v90
							}
						} else {
							m.G0 = v9 + int32(112)
							return v90
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 596, 4)))
						v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v37, v55, l2)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v68 == int32(1) {
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v61)
							if v61 != 0 {
								v88 = int32(0)
							} else {
								v88 = l2
							}
							v90 = v88
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v91 == int32(1) {
								v94 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v96)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(112)
									return v90
								}
							} else {
								m.G0 = v9 + int32(112)
								return v90
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK30Func_handler_assoc_array_first18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v6 = F___dynamic_cast(m, l1, int32(16265756), int32(16888780), int32(-2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10476, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v10, v12)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v18<<(uint(int32(2))%32))), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4)))
			v27 = F___dynamic_cast(m, v23, int32(16042980), int32(16889856), int32(0))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 488, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 444, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v31)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v34
					return int32(0)
				}
			}
		}
	}
}
func F__ZNK33Item_nodeset_func_attributebyname17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8636513)
	return
}
func F__ZNK39Func_handler_bit_count_decimal_to_slong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = F__ZN4VDecC2EP4Item(m, v5+int32(-60), v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		if v15 == int32(0) {
			v33 = int64(0)
			v34 = int32(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v33
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v34)
			m.G0 = v7 - int32(-64)
			return
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))))
			v22 = F__ZNK10my_decimal11to_longlongEb(m, v15, base.B2i32(v19 == int32(0)))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v33 = base.I64_extend_i32_u(base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v22)>>(uint(int64(32))%64)))) + base.I32_popcnt(base.I32_wrap_i64(v22)))
				v34 = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v33
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v34)
				m.G0 = v7 - int32(-64)
				return
			}
		}
	}
}
func F__ZNK39Func_handler_date_add_interval_datetime8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v14&int32(4) != 0 {
		v17 = int32(64)
	} else {
		v17 = int32(32)
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v10+int32(12), l1, v21, v17)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
		switch v26 {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(1)
			v32 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, l1, v10+int32(12), int32(25165824))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if v32 == int32(0) {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
					if v37 == int32(-2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(-2)
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v42
						v45, v45__h, v49, v49__h = base.Simd_p_fx225(m, v10, l3)
					}
					v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
					v59 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v55, v56, v10+int32(48))
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						if v59 != 0 {
							v72 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v72)
							m.G0 = v10 + int32(96)
							return v72
						} else {
							if v52&int32(1) != 0 {
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
								v65 = v63 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v65)
							} else {
							}
							v70 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l3, v56, v10+int32(48), int32(1))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v72 = v70
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v72)
								m.G0 = v10 + int32(96)
								return v72
							}
						}
					}
				} else {
					v72 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v72)
					m.G0 = v10 + int32(96)
					return v72
				}
			}
		case 1:
			v32 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, l1, v10+int32(12), int32(25165824))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if v32 == int32(0) {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
					if v37 == int32(-2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(-2)
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v42
						v45, v45__h, v49, v49__h = base.Simd_p_fx225(m, v10, l3)
					}
					v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
					v59 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v55, v56, v10+int32(48))
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						if v59 != 0 {
							v72 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v72)
							m.G0 = v10 + int32(96)
							return v72
						} else {
							if v52&int32(1) != 0 {
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
								v65 = v63 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v65)
							} else {
							}
							v70 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l3, v56, v10+int32(48), int32(1))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v72 = v70
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v72)
								m.G0 = v10 + int32(96)
								return v72
							}
						}
					}
				} else {
					v72 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v72)
					m.G0 = v10 + int32(96)
					return v72
				}
			}
		default:
			v72 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v72)
			m.G0 = v10 + int32(96)
			return v72
		}
	}
}
func F__ZNK3LEX13find_type_defERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v6 = F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m, v4, l1, int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v22 = v6
			return v22
		} else {
			v10 = int32(0)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
			if v12 == v10 {
				v22 = v10
				return v22
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2328, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v19 = F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m, v17, l1, int32(1))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v22 = v19
					return v22
				}
			}
		}
	}
}
func F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v90 int32
	_ = v90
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
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
	if v14 != 0 {
		v15 = int32(1)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v21 = F_alloc_root(m, v17, v18+v15)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v21
			if v21 == int32(0) {
				v132 = v15
				m.G0 = v12 + int32(16)
				return v132
			} else {
				if v18 != 0 {
					v31 = v21
					v35 = v16
					for {
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v38)
						v40 = int32(1)
						v41 = v31 + v40
						if v38 == v14 {
							v45 = int32(2)
						} else {
							v45 = v40
						}
						v46 = v35 + v45
						if base.Ui32(v46) < base.Ui32(v16+v18) {
							v31 = v41
							v35 = v46
							continue
						} else {
							break
						}
						break
					}
					v50 = v41
				} else {
					v50 = v21
				}
				v57 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v57)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v50 - v21
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10456, 1))))
				if v61 == int32(1) {
					v66 = F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string(m, l1, l0, v12+int32(8))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v132 = v66
						m.G0 = v12 + int32(16)
						return v132
					}
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
					v69 = m.G0
					v71 = v69 - int32(16)
					m.G0 = v71
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
					v75 = int32(8)
					v78 = v12 + v75
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
					v81 = F__ZNK3THD18convert_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm(m, l0, v74, v71+v75, v68, v79, v80)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						if v81 == int32(0) {
							v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v85
						} else {
						}
						m.G0 = v71 + int32(16)
						v132 = v81
						m.G0 = v12 + int32(16)
						return v132
					}
				}
			}
		}
	} else {
		v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10456, 1))))
		if v90 == int32(1) {
			v93 = F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string(m, l1, l0, l2)
			mBase = m.M
			v94 = m.ExcPending
			if v94 != 0 {
				return int32(0)
			} else {
				v132 = v93
				m.G0 = v12 + int32(16)
				return v132
			}
		} else {
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
			v96 = m.G0
			v98 = v96 - int32(16)
			m.G0 = v98
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
			if v100 == int32(0) {
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v106 = F_strmake_root(m, v103, v104, v105)
				mBase = m.M
				v107 = m.ExcPending
				if v107 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v106
					if v106 != 0 {
						v110 = v105
					} else {
						v110 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v110
					v125 = base.B2i32(v106 == int32(0))
					m.G0 = v98 + int32(16)
					v132 = v125
					m.G0 = v12 + int32(16)
					return v132
				}
			} else {
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v120 = F__ZNK3THD18convert_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm(m, l0, v115, v98+int32(8), v95, v118, v119)
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					return int32(0)
				} else {
					if v120 != 0 {
						v125 = v120
					} else {
						v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v122
						v125 = v120
					}
					m.G0 = v98 + int32(16)
					v132 = v125
					m.G0 = v12 + int32(16)
					return v132
				}
			}
		}
	}
}
func F__ZNK4Item17real_type_handlerEv(m *base.Module, l0 int32) int32 {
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
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 92, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK4Item2eqEPKS_RKNS_9Eq_configE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v5 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v8 != v14 {
				v42 = v5
				return v42
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				if v17 == int32(0) {
					v42 = v5
					return v42
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
					if v20 == int32(0) {
						v42 = v5
						return v42
					} else {
						v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
						v26 = int64(32)
						v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 8)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
						v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v24), base.I32_wrap_i64(int64(base.Ui64(v24)>>(uint(v26)%64))), base.I32_wrap_i64(v29), base.I32_wrap_i64(int64(base.Ui64(v29)>>(uint(v26)%64))), int32(0))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							v42 = base.B2i32(v38 == int32(0))
							return v42
						}
					}
				}
			}
		}
	}
}
func F__ZNK5TABLE25trace_range_rowid_filtersEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 float64
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	v3 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	if v19 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(32)
	return
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	goto L4
L3:
	;
	if v54 != 0 {
		goto L1
	} else {
		goto L64
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v23 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L3
L6:
	;
	v209 = int32(m.ExcTag)
	v210 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v215 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(16))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L62
	} else {
		goto L63
	}
L7:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v55 != 0 {
		goto L22
	} else {
		goto L23
	}
L8:
	;
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16259480)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v38
	if v38 == v34 {
		v53 = v3
		v54 = int32(1)
		goto L7
	} else {
		goto L13
	}
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
	if v24 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v27 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v27)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16259480)
	v53 = v3
	v54 = int32(1)
	goto L7
L12:
	;
	goto L11
L13:
	;
	goto L14
L14:
	;
	F__ZN11Json_writer12start_objectEv(m, v38)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v47 = F__ZN11Json_writer10add_memberEPKc(m, v38, int32(8647212))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L6
	} else {
		goto L18
	}
L16:
	;
	goto L6
L17:
	;
	goto L15
L18:
	;
	F__ZN11Json_writer14add_table_nameEPK5TABLE(m, v38, l0)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v53 = v38
	v54 = int32(0)
	goto L7
L20:
	;
	v92 = v22
	goto L29
L21:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16764744)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v70
	if v70 == v66 {
		v82 = v66
		goto L20
	} else {
		goto L26
	}
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 4)))
	if v56 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v59 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v59)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16764744)
	v82 = v59
	goto L20
L25:
	;
	goto L24
L26:
	;
	v77 = F__ZN11Json_writer10add_memberEPKc(m, v70, int32(8466854))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	F__ZN11Json_writer11start_arrayEv(m, v70)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v82 = v70
	goto L20
L29:
	;
	goto L31
L30:
	;
	if v82 == int32(0) {
		goto L3
	} else {
		goto L56
	}
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v101 = m.G0
	v103 = v101 - int32(16)
	m.G0 = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v105 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v183 = v92 + int32(4)
	if base.Ui32(v183) < base.Ui32(v22+v19<<(uint(int32(2))%32)) {
		v92 = v183
		goto L29
	} else {
		goto L55
	}
L33:
	;
	v175 = int32(m.ExcTag)
	v176 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v179 = F__ZN17Json_writer_arrayD2Ev(m, v17)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L6
	} else {
		goto L54
	}
L34:
	;
	m.G0 = v103 + int32(16)
	goto L32
L35:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 36, 4)))
	if v108 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 1))) = uint8(v109)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(16259480)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4))) = v113
	if v113 == v109 {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	F__ZN11Json_writer12start_objectEv(m, v113)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 112, 4)))
	goto L39
L39:
	;
	v124 = F__ZN11Json_writer10add_memberEPKc(m, v113, int32(8416957))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L49
L41:
	;
	v148 = int32(m.ExcTag)
	v149 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v103
	v152 = F__ZN18Json_writer_objectD2Ev(m, v103)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L33
	} else {
		goto L48
	}
L42:
	;
	v128 = v122 + v120*int32(120)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 56, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v113, v129, v130)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v133 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 8)))
	v135 = F__ZN11Json_writer10add_memberEPKc(m, v113, int32(8436136))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	F__ZN11Json_writer10add_doubleEd(m, v113, v133)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8)))
	v141 = F__ZN11Json_writer10add_memberEPKc(m, v113, int32(8458825))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L41
	} else {
		goto L46
	}
L46:
	;
	F__ZN11Json_writer7add_ullEy(m, v113, v139)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L41
	} else {
		goto L47
	}
L47:
	;
	goto L40
L48:
	;
	{
		m.ExcTag = uint32(v148)
		m.ExcVals[0] = uint64(v149)
		m.ExcPending = 1
	}
	goto L33
L49:
	;
	F__ZN11Json_writer10end_objectEv(m, v113)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L34
L51:
	;
	m.ExcPending = 0
	m.G0 = v103
	F__ZSt9terminatev(m)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L33
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	{
		m.ExcTag = uint32(v175)
		m.ExcVals[0] = uint64(v176)
		m.ExcPending = 1
	}
	goto L6
L55:
	;
	goto L30
L56:
	;
	goto L57
L57:
	;
	F__ZN11Json_writer9end_arrayEv(m, v82)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L5
L59:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L6
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	return
L63:
	;
	{
		m.ExcTag = uint32(v209)
		m.ExcVals[0] = uint64(v210)
		m.ExcPending = 1
	}
	goto L62
L64:
	;
	goto L65
L65:
	;
	F__ZN11Json_writer10end_objectEv(m, v53)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L1
L67:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L62
	} else {
		goto L69
	}
L68:
	;
	goto L66
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK6String5printEPS_(m *base.Module, l0 int32, l1 int32) {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = F__ZN6String23append_for_single_quoteEPKcm(m, l1, v3, v4)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZNK7handler27max_supported_record_lengthEv(m *base.Module, l0 int32) int32 {
	return int32(65535)
}
func F__ZNK7sp_head10is_invokedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	return int32(base.Ui32(v2&int32(32)) >> (uint(int32(5)) % 32))
}
func F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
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
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l1 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v10 != 0 {
			v16 = l1
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v11 != 0 {
				v16 = l0 + int32(28)
			} else {
				v16 = l0 + int32(396)
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v11 != 0 {
			v16 = l0 + int32(28)
		} else {
			v16 = l0 + int32(396)
		}
	}
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v22 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v22
	v28 = int32(8)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	v36 = F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj(m, l2+v28, v19, v21, v8+int32(20), v32, v8+v28, v35)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		return int32(0)
	} else {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = l3 + int32(168)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 124, 4))) = v40
		m.G0 = v8 + int32(32)
		return v36
	}
}
func F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int64
	_ = v206
	var v207 int64
	_ = v207
	var v210 int64
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int64
	_ = v295
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int64
	_ = v319
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int64
	_ = v363
	var v364 int64
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int64
	_ = v426
	var v427 int64
	_ = v427
	var v428 int64
	_ = v428
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int64
	_ = v462
	var v464 int64
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v482 int64
	_ = v482
	var v483 int64
	_ = v483
	var v486 int64
	_ = v486
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v518, v518__h uint64
	_, _ = v518, v518__h
	var v542 int32
	_ = v542
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v615 int64
	_ = v615
	var v617 int64
	_ = v617
	var v620 int64
	_ = v620
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v636 int64
	_ = v636
	var v638 int64
	_ = v638
	var v641 int64
	_ = v641
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v673 int32
	_ = v673
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v759 int32
	_ = v759
	var v760 int64
	_ = v760
	var v762 int64
	_ = v762
	var v765 int64
	_ = v765
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v778 int64
	_ = v778
	var v780 int64
	_ = v780
	var v783 int64
	_ = v783
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	v7 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(32)
	m.G0 = v24
	v26 = int32(1)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
	if v27 == v26 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v24 + int32(32)
	return
L2:
	;
	v550 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))) = uint8(v550)
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v552 == v550 {
		goto L118
	} else {
		goto L119
	}
L3:
	;
	v542 = int32(0)
	goto L2
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v31 = int32(46)
	v32 = F___strchrnul(m, v30, v31)
	mBase = m.M
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v34 == v31 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	if l2 == int32(0) {
		v542 = v26
		goto L2
	} else {
		goto L57
	}
L7:
	;
	if v38 != 0 {
		goto L1
	} else {
		goto L11
	}
L8:
	;
	v38 = v32
	goto L10
L9:
	;
	v38 = int32(0)
	goto L10
L10:
	;
	goto L7
L11:
	;
	if l2 == int32(0) {
		v542 = v26
		goto L2
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = int32(0)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v46 = m.G0
	v48 = v46 + int32(-64)
	m.G0 = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	v56 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4))) = v50
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 8))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4))) = int32(16769836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 8))) = int64(0)
	v69 = v46 + int32(-36)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v71 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4))) = int32(0)
	v77 = int32(18561412)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561412, 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 76, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, int32, int32) int32)(m, v77, l1, v46+int32(-20), v46+int32(-4))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L13
	} else {
		goto L19
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v71
	goto L18
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v69
	goto L15
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4))) = v74
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v89
	goto L20
L20:
	;
	v92 = l3 + int32(8)
	if v85 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	m.G0 = v48 - int32(-64)
	if v229 != 0 {
		goto L1
	} else {
		goto L55
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v50
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 8))) = v188
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 20, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L13
	} else {
		goto L49
	}
L23:
	;
	v107 = int32(0)
	if l2 == v107 {
		v229 = v107
		goto L21
	} else {
		goto L30
	}
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	if v93 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v93)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L13
	} else {
		goto L26
	}
L26:
	;
	if v98 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v104 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v98+int32(2532), v92, v54)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	if v104 != 0 {
		goto L22
	} else {
		goto L29
	}
L29:
	;
	goto L23
L30:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	if v110 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L13
	} else {
		goto L40
	}
L32:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 8)))
	v120 = int64(32)
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v118), base.I32_wrap_i64(int64(base.Ui64(v118)>>(uint(v120)%64))), base.I32_wrap_i64(v123), base.I32_wrap_i64(int64(base.Ui64(v123)>>(uint(v120)%64))), int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L13
	} else {
		goto L34
	}
L34:
	;
	if v132 != 0 {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v136 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v110+int32(2532), v92, v115)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L13
	} else {
		goto L36
	}
L36:
	;
	if v136 != 0 {
		goto L22
	} else {
		goto L37
	}
L37:
	;
	v140 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v110+int32(2520), v92, v115)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L13
	} else {
		goto L38
	}
L38:
	;
	if v140 != 0 {
		goto L22
	} else {
		goto L39
	}
L39:
	;
	goto L31
L40:
	;
	if v146 == int32(0) {
		v229 = v107
		goto L21
	} else {
		goto L41
	}
L41:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 24, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L13
	} else {
		goto L42
	}
L42:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 28, 8)))
	v157 = int64(32)
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v169 = m.T0[v168].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v155), base.I32_wrap_i64(int64(base.Ui64(v155)>>(uint(v157)%64))), base.I32_wrap_i64(v160), base.I32_wrap_i64(int64(base.Ui64(v160)>>(uint(v157)%64))), int32(0))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L13
	} else {
		goto L43
	}
L43:
	;
	if v169 != 0 {
		v229 = v107
		goto L21
	} else {
		goto L44
	}
L44:
	;
	v173 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v146+int32(2532), v92, v152)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L13
	} else {
		goto L45
	}
L45:
	;
	if v173 != 0 {
		goto L22
	} else {
		goto L46
	}
L46:
	;
	v177 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v146+int32(2520), v92, v152)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L13
	} else {
		goto L47
	}
L47:
	;
	if v177 == int32(0) {
		v229 = v107
		goto L21
	} else {
		goto L48
	}
L48:
	;
	goto L22
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4))) = v192
	v195 = int32(1)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v201 = v197 + v198 + int32(2)
	v202 = F_alloc_root(m, v196, v201)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L13
	} else {
		goto L50
	}
L50:
	;
	if v202 == int32(0) {
		v229 = v195
		goto L21
	} else {
		goto L51
	}
L51:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = int32(46)
	v210 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 8))) = base.I64_rotl(v207, v210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8))) = base.I64_rotl(v206, v210)
	v217 = F_my_snprintf(m, v202, v201, int32(8505069), v48)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L13
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v217
	v221 = F_strmake_root(m, v196, v50, v51)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L13
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v221
	if v221 == int32(0) {
		v229 = v195
		goto L21
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v51
	v229 = int32(0)
	goto L21
L55:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	if v239 == int32(0) {
		goto L3
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v239
	goto L1
L57:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v245
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = v247
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = v249
	v251 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v251
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v255 = v24 + int32(8)
	v257 = v24 + int32(4)
	v258 = m.G0
	v260 = v258 - int32(272)
	m.G0 = v260
	if l2 == v251 {
		v498 = v7
		goto L58
	} else {
		goto L59
	}
L58:
	;
	m.G0 = v260 + int32(272)
	if v498 != 0 {
		goto L1
	} else {
		goto L116
	}
L59:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v264 == int32(0) {
		v498 = v7
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	if v267 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v272 = F_strlen(m, v268)
	mBase = m.M
	v279 = v272 + int32(1)
	goto L67
L62:
	;
	goto L63
L63:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 20, 4)))
	v446 = m.T0[v445].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L13
	} else {
		goto L105
	}
L64:
	;
	v317 = l2 + int32(20)
	v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 8)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	v334 = m.T0[v333].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v319), base.I32_wrap_i64(int64(base.Ui64(v319)>>(uint(int64(32))%64))), v313+v268+int32(1), v264+(v313^int32(-1)), int32(0))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L13
	} else {
		goto L81
	}
L65:
	;
	if v291 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L66:
	;
	goto L65
L67:
	;
	v281 = int32(0)
	if v279 == v281 {
		v291 = v281
		goto L66
	} else {
		goto L69
	}
L68:
	;
	v291 = v286
	goto L66
L69:
	;
	v285 = v279 - int32(1)
	v286 = v285 + v268
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	if v287 != int32(46) {
		v279 = v285
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 56, 8))) = v295
	v313 = base.I32_wrap_i64(int64(base.Ui64(v295) >> (uint(int64(32)) % 64)))
	goto L64
L72:
	;
	goto L73
L73:
	;
	v301 = v260 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 56, 4))) = v301
	v303 = int32(201)
	v304 = v291 - v268
	if base.Ui32(v303) <= base.Ui32(v304) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v307 = v303
	goto L76
L75:
	;
	v307 = v304
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 60, 4))) = v307
	if v307 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	base.MemoryCopy(m, v301, v268, v307)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v311 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+v301)), 0, 1))) = uint8(v311)
	v313 = v307
	goto L64
L80:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 20, 4)))
	v406 = m.T0[v405].(func(*base.Module, int32) int32)(m, v253)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L13
	} else {
		goto L97
	}
L81:
	;
	if v334 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v342 = v24 + int32(16)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 24, 4)))
	v345 = m.T0[v344].(func(*base.Module, int32) int32)(m, v253)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L13
	} else {
		goto L83
	}
L83:
	;
	v347 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v338+int32(2520), v342, v345)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L13
	} else {
		goto L84
	}
L84:
	;
	if v347 != 0 {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 4)))
	v354 = m.T0[v353].(func(*base.Module, int32) int32)(m, v253)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L13
	} else {
		goto L86
	}
L86:
	;
	v356 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v349+int32(2532), v342, v354)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L13
	} else {
		goto L87
	}
L87:
	;
	if v356 != 0 {
		goto L80
	} else {
		goto L88
	}
L88:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 24, 4)))
	v360 = m.T0[v359].(func(*base.Module, int32) int32)(m, v253)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L13
	} else {
		goto L89
	}
L89:
	;
	v363 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 8)))
	v364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 56, 8)))
	v365 = m.G0
	v367 = v365 - int32(16)
	m.G0 = v367
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 8))) = v364
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 8))) = v363
	v373 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, l1+int32(256), v367)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L13
	} else {
		goto L91
	}
L90:
	;
	m.G0 = v367 + int32(16)
	if v390 == int32(0) {
		v498 = int32(0)
		goto L58
	} else {
		goto L96
	}
L91:
	;
	if v373 == int32(0) {
		v390 = v7
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 20, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32) int32)(m, v373)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L13
	} else {
		goto L93
	}
L93:
	;
	if v379 == int32(0) {
		v390 = v7
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v385 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v379+int32(2532), v342, v360)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L13
	} else {
		goto L95
	}
L95:
	;
	v390 = base.B2i32(v385 != int32(0))
	goto L90
L96:
	;
	goto L80
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4))) = v406
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v412 = F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string(m, l5, v409, v317, v260+int32(56))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L13
	} else {
		goto L98
	}
L98:
	;
	if v412 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v498 = int32(1)
	goto L58
L100:
	;
	goto L101
L101:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 60, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4)))
	v421 = v417 + v418 + int32(2)
	v422 = F_alloc_root(m, v416, v421)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L13
	} else {
		goto L102
	}
L102:
	;
	if v422 == int32(0) {
		v498 = int32(1)
		goto L58
	} else {
		goto L103
	}
L103:
	;
	v426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 8)))
	v427 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 56, 8)))
	v428 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 32, 8))) = base.I64_rotl(v427, v428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 40, 4))) = int32(46)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 44, 8))) = base.I64_rotl(v426, v428)
	v439 = F_my_snprintf(m, v422, v421, int32(8505069), v260+int32(32))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L13
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 4))) = v422
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4))) = v439
	v498 = int32(0)
	goto L58
L105:
	;
	if v446 == int32(0) {
		v498 = v7
		goto L58
	} else {
		goto L106
	}
L106:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 24, 4)))
	v456 = m.T0[v455].(func(*base.Module, int32) int32)(m, v253)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L13
	} else {
		goto L107
	}
L107:
	;
	v458 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v446+int32(2520), v24+int32(16), v456)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L13
	} else {
		goto L108
	}
L108:
	;
	if v458 == int32(0) {
		v498 = v7
		goto L58
	} else {
		goto L109
	}
L109:
	;
	v462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v462
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 8))) = v464
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 20, 4)))
	v468 = m.T0[v467].(func(*base.Module, int32) int32)(m, v253)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L13
	} else {
		goto L110
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4))) = v468
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4)))
	v476 = v472 + v473 + int32(2)
	v477 = F_alloc_root(m, v471, v476)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L13
	} else {
		goto L111
	}
L111:
	;
	if v477 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v498 = int32(1)
	goto L58
L113:
	;
	goto L114
L114:
	;
	v482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
	v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4))) = int32(46)
	v486 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 12, 8))) = base.I64_rotl(v483, v486)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 8))) = base.I64_rotl(v482, v486)
	v493 = F_my_snprintf(m, v477, v476, int32(8505069), v260)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L13
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4))) = v493
	v498 = v7
	goto L58
L116:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v511 == int32(0) {
		goto L3
	} else {
		goto L117
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v511
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v515)
	base.Simd_p_fx666(m, v24, l3)
	goto L1
L118:
	;
	goto L1
L119:
	;
	v556 = l1 + int32(12)
	v558 = l2 + int32(20)
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v559 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v820 != 0 {
		goto L118
	} else {
		goto L205
	}
L121:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(v673) < base.Ui32(int32(2)) {
		goto L1
	} else {
		goto L160
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v658
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v655
	v665 = F__ZNK8Sql_path21try_resolve_in_schemaEP3THDRK23Lex_ident_db_normalizedP7sp_namePPK10Sp_handlerP23Database_qualified_namePb(m, l1, v24+int32(8), l3, l4, l5, v24+int32(4))
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L13
	} else {
		goto L157
	}
L123:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v655 = v560
	v658 = v559
	goto L122
L124:
	;
	goto L125
L125:
	;
	if v552 == int32(1) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
	if v563 != int32(1) {
		goto L120
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	if v542 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L128
L130:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v608 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L131:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v581 == int32(0) {
		goto L121
	} else {
		goto L136
	}
L132:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v566 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v24+int32(8), v556, v558, base.B2i32(v572 != int32(0)))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L13
	} else {
		goto L134
	}
L134:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	if v577 == int32(0) {
		goto L121
	} else {
		goto L135
	}
L135:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v605 = v577
	v606 = v580
	goto L130
L136:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v587 != int32(2) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v600 == int32(0) {
		goto L121
	} else {
		goto L146
	}
L138:
	;
	v591 = F_strmake_root(m, v585, v581, v584)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L13
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	F_lex_string_casedn_root(m, v24+int32(8), v585, v581, v584)
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L13
	} else {
		goto L145
	}
L141:
	;
	if v591 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v593 = v584
	goto L144
L143:
	;
	v593 = int32(0)
	goto L144
L144:
	;
	v600 = v591
	v601 = v593
	goto L137
L145:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v600 = v598
	v601 = v599
	goto L137
L146:
	;
	if v542 != 0 {
		v655 = v600
		v658 = v601
		goto L122
	} else {
		goto L147
	}
L147:
	;
	v605 = v600
	v606 = v601
	goto L130
L148:
	;
	v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	v638 = int64(32)
	v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 4, 4)))
	v650 = m.T0[v649].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v636), base.I32_wrap_i64(int64(base.Ui64(v636)>>(uint(v638)%64))), base.I32_wrap_i64(v641), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(v638)%64))), int32(0))
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L13
	} else {
		goto L155
	}
L149:
	;
	if v607 != v608 {
		v655 = v605
		v658 = v606
		goto L122
	} else {
		goto L154
	}
L150:
	;
	if v607 == int32(0) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v615 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v617 = int64(32)
	v620 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 8)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 108, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 4, 4)))
	v628 = m.T0[v627].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v614, base.I32_wrap_i64(v615), base.I32_wrap_i64(int64(base.Ui64(v615)>>(uint(v617)%64))), base.I32_wrap_i64(v620), base.I32_wrap_i64(int64(base.Ui64(v620)>>(uint(v617)%64))), int32(0))
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L13
	} else {
		goto L152
	}
L152:
	;
	if v628 == int32(0) {
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v655 = v605
	v658 = v606
	goto L122
L154:
	;
	goto L148
L155:
	;
	if v650 == int32(0) {
		goto L1
	} else {
		goto L156
	}
L156:
	;
	v655 = v605
	v658 = v606
	goto L122
L157:
	;
	if v665 != 0 {
		goto L1
	} else {
		goto L158
	}
L158:
	;
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))))
	if v667 != 0 {
		goto L118
	} else {
		goto L159
	}
L159:
	;
	goto L121
L160:
	;
	v686 = int32(1)
	v691 = l0 + int32(8)
	goto L161
L161:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+int32(4))), 0, 4)))
	if v702 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	goto L118
L163:
	;
	v817 = v686 + int32(1)
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(v817) < base.Ui32(v818) {
		v686 = v817
		v691 = v691 + int32(8)
		goto L161
	} else {
		goto L204
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v796
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v797
	v806 = F__ZNK8Sql_path21try_resolve_in_schemaEP3THDRK23Lex_ident_db_normalizedP7sp_namePPK10Sp_handlerP23Database_qualified_namePb(m, l1, v24+int32(8), l3, l4, l5, v24+int32(4))
	mBase = m.M
	v807 = m.ExcPending
	if v807 != 0 {
		goto L13
	} else {
		goto L201
	}
L165:
	;
	if v542 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L166:
	;
	goto L167
L167:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 4)))
	v796 = v702
	v797 = v794
	goto L164
L168:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v753 != 0 {
		goto L190
	} else {
		goto L191
	}
L169:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v24+int32(8), v556, v558, base.B2i32(v738 != int32(0)))
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L13
	} else {
		goto L187
	}
L170:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v707 != 0 {
		goto L169
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v708 == int32(0) {
		goto L163
	} else {
		goto L174
	}
L173:
	;
	goto L172
L174:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v714 == int32(2) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	F_lex_string_casedn_root(m, v24+int32(8), v712, v708, v711)
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L13
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	v727 = F_strmake_root(m, v712, v708, v711)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L13
	} else {
		goto L181
	}
L178:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	if v721 == int32(0) {
		goto L163
	} else {
		goto L179
	}
L179:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	if v542 == int32(0) {
		v749 = v721
		v750 = v724
		goto L168
	} else {
		goto L180
	}
L180:
	;
	v796 = v724
	v797 = v721
	goto L164
L181:
	;
	if v727 == int32(0) {
		goto L163
	} else {
		goto L182
	}
L182:
	;
	if v727 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v732 = v711
	goto L185
L184:
	;
	v732 = int32(0)
	goto L185
L185:
	;
	if v542 == int32(0) {
		v749 = v727
		v750 = v732
		goto L168
	} else {
		goto L186
	}
L186:
	;
	v796 = v732
	v797 = v727
	goto L164
L187:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	if v743 == int32(0) {
		goto L163
	} else {
		goto L188
	}
L188:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v749 = v743
	v750 = v746
	goto L168
L189:
	;
	v778 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	v780 = int64(32)
	v783 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 4, 4)))
	v792 = m.T0[v791].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v778), base.I32_wrap_i64(int64(base.Ui64(v778)>>(uint(v780)%64))), base.I32_wrap_i64(v783), base.I32_wrap_i64(int64(base.Ui64(v783)>>(uint(v780)%64))), int32(0))
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L13
	} else {
		goto L199
	}
L190:
	;
	v754 = v751
	goto L192
L191:
	;
	v754 = int32(0)
	goto L192
L192:
	;
	if v754 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	if v753 == v751 {
		goto L189
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v762 = int64(32)
	v765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 8)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 108, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 4, 4)))
	v773 = m.T0[v772].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v759, base.I32_wrap_i64(v760), base.I32_wrap_i64(int64(base.Ui64(v760)>>(uint(v762)%64))), base.I32_wrap_i64(v765), base.I32_wrap_i64(int64(base.Ui64(v765)>>(uint(v762)%64))), int32(0))
	mBase = m.M
	v774 = m.ExcPending
	if v774 != 0 {
		goto L13
	} else {
		goto L197
	}
L196:
	;
	v796 = v750
	v797 = v749
	goto L164
L197:
	;
	if v773 != 0 {
		v796 = v750
		v797 = v749
		goto L164
	} else {
		goto L198
	}
L198:
	;
	goto L189
L199:
	;
	if v792 != 0 {
		v796 = v750
		v797 = v749
		goto L164
	} else {
		goto L200
	}
L200:
	;
	goto L1
L201:
	;
	if v806 != 0 {
		goto L1
	} else {
		goto L202
	}
L202:
	;
	v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))))
	if v808 != 0 {
		goto L118
	} else {
		goto L203
	}
L203:
	;
	goto L163
L204:
	;
	goto L162
L205:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v821 == int32(0) {
		goto L1
	} else {
		goto L206
	}
L206:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v827 == int32(2) {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v841
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v840
	goto L118
L208:
	;
	F_lex_string_casedn_root(m, v24+int32(8), v825, v821, v824)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L13
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	v837 = F_strmake_root(m, v825, v821, v824)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L13
	} else {
		goto L212
	}
L211:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v840 = v834
	v841 = v835
	goto L207
L212:
	;
	if v837 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v839 = v824
	goto L215
L214:
	;
	v839 = int32(0)
	goto L215
L215:
	;
	v840 = v837
	v841 = v839
	goto L207
}
func F__ZNK8ha_maria11auto_repairEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27396648, 0, 1))))
	return base.B2i32(l1 == int32(145))&base.B2i32(v6&int32(15) != int32(0)) | base.B2i32(l1 == int32(132))
}
func F__ZNK9XID_STATE7get_xidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	return v2 + int32(12)
}
func F__ZNK9ha_myisam11index_flagsEjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 260, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+l1*int32(120))), 64, 4)))
	if v12 == int32(2) {
		v15 = int32(207)
	} else {
		v15 = int32(1359)
	}
	if v12 != int32(4) {
		v19 = v15
	} else {
		v19 = int32(0)
	}
	return v19
}
func F__ZNK9sp_cursor24Select_fetch_into_spvars19view_structure_onlyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	return v2
}
