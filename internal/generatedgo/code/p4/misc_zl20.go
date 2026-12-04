package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL20admin_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int64
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	v5 = int32(0)
	v10 = F__Z19trans_rollback_stmtP3THD(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v14 = F__Z14trans_rollbackP3THD(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7190, 1))) = uint8(v16)
	v19 = F__Z19close_thread_tablesP3THD(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v21&int32(1) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l0+int32(296))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v30 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 772, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v30
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v34&int64(-4398046773249) | int64(4398046511104)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v30
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v43 == v30 {
		v60 = v5
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	if v60 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v46 == int32(0) {
		v60 = v5
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	if v50 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v53 = v51
	goto L14
L13:
	;
	v53 = int32(0)
	goto L14
L14:
	;
	if v53 == l1 {
		v60 = v5
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	if v55 != 0 {
		v60 = v5
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v56 != 0 {
		v60 = v5
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v57 = F__ZN3THD20open_temporary_tableEP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v60 = v57
	goto L9
L19:
	;
	v63 = F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob(m, l0, l1, l2, l3)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L22
	}
L20:
	;
	v65 = v16
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v34
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 556, 4)))
	if v69 == int32(1) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v65 = v63
	goto L21
L23:
	;
	v72 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 544, 8))) = v72
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 8))) = v72
	v76 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 17, 2))) = uint16(v76)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 564, 1))))
	if v78 == v76 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = int32(0)
	return v65
L26:
	;
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 536, 8))) = int64(0)
	goto L29
L28:
	;
	goto L29
L29:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 688, 4)))
	v86 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 80, 4))) = v86
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 1))) = uint8(v86)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 560, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 564, 1))))
	if v92 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v93 = v90
	goto L32
L31:
	;
	v93 = v86
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 556, 4))) = v93
	goto L26
}
func F__ZL20bka_skip_index_tuplePvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 368, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3580, 4))) = v6 + int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
	m.T0[v11].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 652, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3584, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3584, 4))) = v22 + int32(1)
			} else {
			}
			return v20 ^ int32(1)
		}
	}
}
func F__ZL20create_func_containsP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v88 int64
	_ = v88
	var v93 int64
	_ = v93
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int64
	_ = v112
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v147 int64
	_ = v147
	var v152 int64
	_ = v152
	var v157 int32
	_ = v157
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(352))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
			v27 = F_alloc_root(m, v25, int32(192))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v27 != 0 {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v38 = F__ZN4ItemC2EP3THD(m, v27, v37)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4))) = int32(2)
					v41 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4))) = v41
					v43 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 1))) = uint8(v43)
					v45 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 104, 8))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 4))) = v36
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 88, 4))) = v35
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 120, 8))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4))) = v38 + int32(88)
					v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 2))))
					v58 = v56 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 2))) = uint16(v58)
					v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 70, 2))))
					v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 70, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = int32(18522012)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16363304)
					v68 = v61 | v60
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))) = uint16(v68)
					v70 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 4))) = v70
					v72, v72__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v38, int32(132), v72, v72__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 148, 2))) = uint16(v41)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 152, 4))) = v70
					base.Simd_p_v128_store(m, v38, int32(156), v9, v9__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 2))) = uint16(v41)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 180, 8))) = int64(1095216660481)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v70
					v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16401748)
					v93 = v88 * int64(21)
					if base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(32))%64))) != 0 {
						v98 = int32(-1)
					} else {
						v98 = base.I32_wrap_i64(v93)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v98
				} else {
				}
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v105 = F__ZN4ItemC2EP3THD(m, v14, v24)
				mBase = m.M
				v106 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 96, 4))) = v106
				v108 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 4))) = v108
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 112, 1))) = uint8(v106)
				v112 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 104, 8))) = v112
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))) = v27
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 120, 8))) = v112
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 84, 4))) = v105 + int32(88)
				v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 68, 2))))
				v124 = v122 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 68, 2))) = uint16(v124)
				v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(16363304)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 70, 2))) = uint16(v126)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 148, 4))) = v108
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 136, 4))) = v105 + int32(154)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 132, 4))) = v104
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 128, 4))) = int32(16705784)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 152, 2))) = uint16(v108)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 140, 8))) = int64(824633720832)
				v147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(16704884)
				v152 = v147 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v152)>>(uint(int64(32))%64))) != 0 {
					v157 = int32(-1)
				} else {
					v157 = base.I32_wrap_i64(v152)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v157
				return v14
			}
		} else {
			return v14
		}
	}
}
func F__ZL20histogram_build_walkPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZL20innobase_show_statusP10handlertonP3THDPFbS2_PKcmS4_mS4_mE12ha_stat_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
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
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l3 != 0 {
		v139 = v5
		m.G0 = v10 + int32(16)
		return v139
	} else {
		v13 = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v13
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
		if v18 != 0 {
			v139 = v5
			m.G0 = v10 + int32(16)
			return v139
		} else {
			F__ZN11purge_sys_t18wake_if_not_activeEv(m)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v24 = F___pthread_mutex_lock(m, int32(27745008))
				mBase = m.M
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
				F_rewind(m, v26)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
					v36 = F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_(m, v30, int32(0), v10+int32(12), v10+int32(8))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
						v40 = F__Z15os_file_set_eofP8_IO_FILE(m, v39)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
							v44 = F_ftell(m, v43)
							mBase = m.M
							v45 = int32(0)
							if v45 < v44 {
								v48 = v44
							} else {
								v48 = v45
							}
							v49 = int32(1048577)
							if v49 <= v44 {
								v52 = int32(27749736)
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749736, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749736, 0, 4))) = v54 + int32(1)
								v60 = v49
							} else {
								v60 = v48 + int32(1)
							}
							v62 = F_my_malloc(m, v60, int32(0))
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return int32(0)
							} else {
								if v62 == int32(0) {
									v67 = F___pthread_mutex_unlock(m, int32(27745008))
									mBase = m.M
									v139 = int32(1)
									m.G0 = v10 + int32(16)
									return v139
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
									F_rewind(m, v70)
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										if v44 <= int32(1048575) {
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
											v78 = F_fread(m, v62, int32(1), v48, v77)
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int32(0)
											} else {
												v128 = v78
												v130 = F___pthread_mutex_unlock(m, int32(27745008))
												mBase = m.M
												v135 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, int32(16880260), int32(6), int32(8953159), int32(0), v62, v128)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return int32(0)
												} else {
													F_my_free(m, v62)
													mBase = m.M
													v138 = m.ExcPending
													if v138 != 0 {
														return int32(0)
													} else {
														v139 = v135
														m.G0 = v10 + int32(16)
														return v139
													}
												}
											}
										} else {
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
											if base.Ui32(v48) <= base.Ui32(v80) {
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
												v124 = F_fread(m, v62, int32(1), int32(1048575), v123)
												mBase = m.M
												v125 = m.ExcPending
												if v125 != 0 {
													return int32(0)
												} else {
													v128 = v124
													v130 = F___pthread_mutex_unlock(m, int32(27745008))
													mBase = m.M
													v135 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, int32(16880260), int32(6), int32(8953159), int32(0), v62, v128)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return int32(0)
													} else {
														F_my_free(m, v62)
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															return int32(0)
														} else {
															v139 = v135
															m.G0 = v10 + int32(16)
															return v139
														}
													}
												}
											} else {
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												if base.Ui32(v80) <= base.Ui32(v82) {
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
													v124 = F_fread(m, v62, int32(1), int32(1048575), v123)
													mBase = m.M
													v125 = m.ExcPending
													if v125 != 0 {
														return int32(0)
													} else {
														v128 = v124
														v130 = F___pthread_mutex_unlock(m, int32(27745008))
														mBase = m.M
														v135 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, int32(16880260), int32(6), int32(8953159), int32(0), v62, v128)
														mBase = m.M
														v136 = m.ExcPending
														if v136 != 0 {
															return int32(0)
														} else {
															F_my_free(m, v62)
															mBase = m.M
															v138 = m.ExcPending
															if v138 != 0 {
																return int32(0)
															} else {
																v139 = v135
																m.G0 = v10 + int32(16)
																return v139
															}
														}
													}
												} else {
													if base.Ui32(int32(1048556)) < base.Ui32(v48-v80+v82) {
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
														v124 = F_fread(m, v62, int32(1), int32(1048575), v123)
														mBase = m.M
														v125 = m.ExcPending
														if v125 != 0 {
															return int32(0)
														} else {
															v128 = v124
															v130 = F___pthread_mutex_unlock(m, int32(27745008))
															mBase = m.M
															v135 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, int32(16880260), int32(6), int32(8953159), int32(0), v62, v128)
															mBase = m.M
															v136 = m.ExcPending
															if v136 != 0 {
																return int32(0)
															} else {
																F_my_free(m, v62)
																mBase = m.M
																v138 = m.ExcPending
																if v138 != 0 {
																	return int32(0)
																} else {
																	v139 = v135
																	m.G0 = v10 + int32(16)
																	return v139
																}
															}
														}
													} else {
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
														v91 = F_fread(m, v62, int32(1), v82, v90)
														mBase = m.M
														v92 = m.ExcPending
														if v92 != 0 {
															return int32(0)
														} else {
															v93 = v62 + v91
															v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16881696, 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 1))) = uint8(v95)
															v98 = int32(0)
															base.Simd_p_fx683(m, v93)
															v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
															v105 = int32(1048558) - v91
															v108 = F_fseek(m, v103, v48-v105, v98)
															mBase = m.M
															v109 = m.ExcPending
															if v109 != 0 {
																return int32(0)
															} else {
																v111 = v91 + int32(17)
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
																v116 = F_fread(m, v62+v111, int32(1), v105, v115)
																mBase = m.M
																v117 = m.ExcPending
																if v117 != 0 {
																	return int32(0)
																} else {
																	v128 = v116 + v111
																	v130 = F___pthread_mutex_unlock(m, int32(27745008))
																	mBase = m.M
																	v135 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, int32(16880260), int32(6), int32(8953159), int32(0), v62, v128)
																	mBase = m.M
																	v136 = m.ExcPending
																	if v136 != 0 {
																		return int32(0)
																	} else {
																		F_my_free(m, v62)
																		mBase = m.M
																		v138 = m.ExcPending
																		if v138 != 0 {
																			return int32(0)
																		} else {
																			v139 = v135
																			m.G0 = v10 + int32(16)
																			return v139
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
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL20innodb_check_versionP10handlertonPKcPK34st_mysql_const_unsigned_lex_stringy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	v6 = m.G0
	v8 = v6 - int32(512)
	m.G0 = v8
	if l3 == int64(0) {
		v32 = int32(0)
		m.G0 = v8 + int32(512)
		return v32
	} else {
		v14 = F__Z20normalize_table_namePcmPKc(m, v8, int32(512), l1)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v19 = int32(0)
			v21 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v8, v19, v19)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v21 == int32(0) {
					v32 = int32(2)
				} else {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 160, 8)))
					v28 = base.AtomicRmwSub32(m, v21, int32(352), int32(1))
					v32 = base.B2i32(l3 != v25)
				}
				m.G0 = v8 + int32(512)
				return v32
			}
		}
	}
}
func F__ZL20mysql_rm_db_internalP3THDRK12Lex_ident_dbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v192 int64
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int64
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v214 int32
	_ = v214
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v462 int32
	_ = v462
	var v492 int32
	_ = v492
	var v493 int64
	_ = v493
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v532 int32
	_ = v532
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v542 int64
	_ = v542
	var v544 int64
	_ = v544
	var v547 int64
	_ = v547
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v649 int32
	_ = v649
	var v652 int64
	_ = v652
	var v655 int64
	_ = v655
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int64
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v794 int32
	_ = v794
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v819 int32
	_ = v819
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v845 int32
	_ = v845
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v941 int32
	_ = v941
	var v942 int64
	_ = v942
	var v946 int32
	_ = v946
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1001 int32
	_ = v1001
	var v1007 int32
	_ = v1007
	var v1020 int32
	_ = v1020
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1073 int32
	_ = v1073
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1108 int32
	_ = v1108
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1138 int64
	_ = v1138
	var v1142 int64
	_ = v1142
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1213 int32
	_ = v1213
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1250 int32
	_ = v1250
	var v1256 int32
	_ = v1256
	var v1260 int32
	_ = v1260
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1271 int32
	_ = v1271
	var v1275 int32
	_ = v1275
	var v1284 int32
	_ = v1284
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1330 int32
	_ = v1330
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1342 int32
	_ = v1342
	var v1362 int32
	_ = v1362
	var v1376 int64
	_ = v1376
	var v1381 int32
	_ = v1381
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1393 int32
	_ = v1393
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1408 int32
	_ = v1408
	var v1416 int32
	_ = v1416
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1428 int64
	_ = v1428
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1438 int64
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1455 int32
	_ = v1455
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1462 int64
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1466, v1466__h uint64
	_, _ = v1466, v1466__h
	var v1469 int32
	_ = v1469
	var v1477 int32
	_ = v1477
	var v1480 int32
	_ = v1480
	var v1485 int32
	_ = v1485
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1511 int32
	_ = v1511
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1530 int32
	_ = v1530
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1541 int64
	_ = v1541
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1557 int32
	_ = v1557
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1569 int32
	_ = v1569
	var v1575 int32
	_ = v1575
	var v1578 int32
	_ = v1578
	var v1581 int32
	_ = v1581
	var v1587 int32
	_ = v1587
	var v1592 int32
	_ = v1592
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1604 int32
	_ = v1604
	var v1609 int32
	_ = v1609
	var v1611 int32
	_ = v1611
	var v1616 int32
	_ = v1616
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1623 int32
	_ = v1623
	var v1628 int32
	_ = v1628
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1641 int32
	_ = v1641
	var v1644 int32
	_ = v1644
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1689 int32
	_ = v1689
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1701 int32
	_ = v1701
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1706 int64
	_ = v1706
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1716 int32
	_ = v1716
	var v1723 int32
	_ = v1723
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1733 int32
	_ = v1733
	var v1734 int64
	_ = v1734
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1742 int32
	_ = v1742
	var v1744 int32
	_ = v1744
	var v1750 int32
	_ = v1750
	var v1753 int32
	_ = v1753
	var v1756 int32
	_ = v1756
	var v1762 int32
	_ = v1762
	var v1768 int32
	_ = v1768
	var v1778 int32
	_ = v1778
	var v1780 int32
	_ = v1780
	var v1786 int32
	_ = v1786
	var v1789 int32
	_ = v1789
	var v1792 int32
	_ = v1792
	var v1798 int32
	_ = v1798
	var v1804 int32
	_ = v1804
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1813 int64
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1819 int32
	_ = v1819
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1831 int32
	_ = v1831
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1846 int32
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1849 int64
	_ = v1849
	var v1851 int32
	_ = v1851
	var v1855 int64
	_ = v1855
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1862 int32
	_ = v1862
	var v1870 int32
	_ = v1870
	var v1873 int32
	_ = v1873
	var v1874 int32
	_ = v1874
	var v1875 int64
	_ = v1875
	var v1878 int32
	_ = v1878
	var v1881 int32
	_ = v1881
	var v1882 int32
	_ = v1882
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1900 int32
	_ = v1900
	var v1934 int32
	_ = v1934
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1958 int32
	_ = v1958
	var v1959 int64
	_ = v1959
	var v1961 int64
	_ = v1961
	var v1967 int32
	_ = v1967
	var v1972 int32
	_ = v1972
	var v1976 int32
	_ = v1976
	var v1978 int64
	_ = v1978
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1993 int32
	_ = v1993
	var v2000 int32
	_ = v2000
	var v2003 int32
	_ = v2003
	var v2011 int32
	_ = v2011
	var v2012 int32
	_ = v2012
	var v2030 int32
	_ = v2030
	var v2035 int32
	_ = v2035
	var v2036 int32
	_ = v2036
	v5 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(2000)
	m.G0 = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 892, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 864, 4))) = int32(16783572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 868, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 860, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 652, 1))) = uint8(v5)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v38 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v66 = v25 + int32(652)
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v64)), 0, 1))) = uint8(v68)
	v70, v70__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v25, int32(872), v70, v70__h)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 860, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 644, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 640, 4))) = v66
	v78 = int32(1)
	v81 = F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized(m, l0, v25+int32(640))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L5
	} else {
		goto L14
	}
L2:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v40, v41, v25+int32(652), int32(207))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v53 = int32(207)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v53) <= base.Ui32(v54) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 860, 4))) = v48
	v64 = v48
	goto L1
L7:
	;
	v57 = v53
	goto L9
L8:
	;
	v57 = v54
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 860, 4))) = v57
	if v57 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v25+int32(652), v61, v57)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 860, 4)))
	v64 = v63
	goto L1
L13:
	;
	m.G0 = v2035 + int32(2000)
	return v2036
L14:
	;
	if v81 != 0 {
		v2035 = v25
		v2036 = v78
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v87 = int32(8953159)
	v90 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v25+int32(896), int32(527), v86, v87, v87, int32(0))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v95 = F_my_dir(m, v25+int32(896), int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L5
	} else {
		goto L25
	}
L17:
	;
	F_my_dirend(m, v95)
	mBase = m.M
	v2030 = m.ExcPending
	if v2030 != 0 {
		goto L5
	} else {
		goto L486
	}
L18:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v25+int32(872))
	mBase = m.M
	v1954 = m.ExcPending
	if v1954 != 0 {
		goto L5
	} else {
		goto L471
	}
L19:
	;
	v1934 = int32(1)
	goto L18
L20:
	;
	v1809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 556, 4)))
	if v1810 == int32(5) {
		goto L441
	} else {
		goto L442
	}
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 4))) = int32(16754308)
	v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 72, 4)))
	if v1778 != 0 {
		goto L424
	} else {
		goto L425
	}
L22:
	;
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	v1452 = int32(1)
	if l3 != 0 {
		v1934 = v1452
		goto L18
	} else {
		goto L328
	}
L23:
	;
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1445
	goto L327
L24:
	;
	v1362 = int32(0)
	base.MemoryFill(m, v25+int32(120), v1362, int32(68))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 148, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 144, 4))) = int32(8775089)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 116, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4))) = int32(8747624)
	v1376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 8))) = v1376
	F__Z14backup_log_ddlPK15backup_log_info(m, v25+int32(112))
	mBase = m.M
	v1381 = m.ExcPending
	if v1381 != 0 {
		goto L5
	} else {
		goto L303
	}
L25:
	;
	if v95 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if l2 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v119 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1484, 4))) = v119
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v129 = F_init_dynamic_array2(m, v119, v25+int32(1456), int32(4), v119, v126, int32(16), v119)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L5
	} else {
		goto L34
	}
L29:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v101
	F_my_error(m, int32(1008), int32(0), v25+int32(16))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L5
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v112
	v114 = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v114, int32(1008), v111, v25)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L5
	} else {
		goto L33
	}
L32:
	;
	v2035 = v25
	v2036 = v78
	goto L13
L33:
	;
	v1342 = v114
	goto L24
L34:
	;
	v131 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1448, 1))) = uint8(v131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1440, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1436, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1432, 4))) = int32(16073272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1452, 4))) = v25 + int32(1456)
	goto L36
L35:
	;
	goto L116
L36:
	;
	v147 = F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb(m, l0, v25+int32(640), v95, v25+int32(1432), int32(1))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v492 = int32(m.ExcTag)
	v493 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	goto L111
L39:
	;
	if v147 != 0 {
		v520 = v5
		v522 = v131
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v151 = v25 + int32(1484)
	v154 = int32(0)
	v158 = v151
	v167 = v151
	goto L41
L41:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1460, 4)))
	if base.Ui32(v154) < base.Ui32(v174) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 892, 4))) = v238
	v240 = int32(0)
	v247 = v240
	goto L56
L43:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1456, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+v154<<(uint(int32(2))%32))), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v183 = F_alloc_root(m, v181, int32(1304))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L38
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	if v183 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v520 = int32(0)
	v522 = int32(1)
	goto L35
L48:
	;
	goto L49
L49:
	;
	base.MemoryFill(m, v183, int32(0), int32(1304))
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 640, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 20, 8))) = v192
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397924, 0, 1))))
	if v195 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v218 = base.I64_extend_i32_u(v211) | v212<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 28, 8))) = v218
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 44, 8))) = v218
	v221 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 616, 4))) = v221
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v183+int32(756), v221, v214, v211, int32(9), int32(1), int32(8706217), int32(1408))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L38
	} else {
		goto L55
	}
L51:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	F_lex_string_casedn_root(m, v25+int32(112), v198, v199, v200)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L38
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 8)))
	v211 = base.I32_wrap_i64(v206)
	v212 = int64(base.Ui64(v206) >> (uint(int64(32)) % 64))
	v214 = base.I32_wrap_i64(v192)
	goto L50
L54:
	;
	v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 116, 4))))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 20, 4)))
	v211 = v204
	v212 = v203
	v214 = v205
	goto L50
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v183
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v183
	v154 = v154 + int32(1)
	v158 = v183
	v167 = v183 + int32(4)
	goto L41
L56:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if base.Ui32(v264) <= base.Ui32(v247) {
		v520 = v238
		v522 = v240
		goto L35
	} else {
		goto L58
	}
L58:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v266 != 0 {
		v520 = v238
		v522 = v240
		goto L35
	} else {
		goto L59
	}
L59:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v270 = v267 + v247<<(uint(int32(3))%32)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	if v272 != int32(97) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v247 = v247 + int32(1)
	goto L56
L61:
	;
	v520 = v238
	v522 = int32(1)
	goto L35
L62:
	;
	v345 = F_strlen(m, v271)
	mBase = m.M
	v352 = v345 + int32(1)
	goto L84
L63:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 1, 1))))
	if v275 != int32(114) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 2, 1))))
	if v278 != int32(99) {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 3, 1))))
	if v281 != 0 {
		goto L62
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 4))) = int32(8698550)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 4))) = int32(8827215)
	v289 = v25 + int32(112)
	v291 = v25 + int32(896)
	v296 = m.G0
	v298 = v296 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4))) = v25 - int32(-64)
	if v291 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v324 = v25 + int32(112)
	v327 = F_unpack_filename(m, v324, v324)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L38
	} else {
		goto L77
	}
L68:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4)))
	v301 = v289
	v302 = v291
	v303 = v300
	goto L71
L69:
	;
	v316 = v289
	goto L70
L70:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))) = uint8(v321)
	goto L67
L71:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v306)
	if v306 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v316 = v301
	goto L70
L73:
	;
	v308 = int32(1)
	v301 = v301 + v308
	v302 = v302 + v308
	goto L71
L74:
	;
	goto L75
L75:
	;
	v313 = v303 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4))) = v313
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	if v315 != 0 {
		v302 = v315
		v303 = v313
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v332 = F_my_dir(m, v25+int32(112), int32(0))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L38
	} else {
		goto L78
	}
L78:
	;
	if v332 == int32(0) {
		goto L60
	} else {
		goto L79
	}
L79:
	;
	v338 = F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc(m, l0, v332, v25+int32(112))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L38
	} else {
		goto L80
	}
L80:
	;
	if v338 < int32(0) {
		goto L61
	} else {
		goto L81
	}
L81:
	;
	goto L60
L82:
	;
	if v364 != 0 {
		goto L88
	} else {
		goto L89
	}
L83:
	;
	goto L82
L84:
	;
	v354 = int32(0)
	if v352 == v354 {
		v364 = v354
		goto L83
	} else {
		goto L86
	}
L85:
	;
	v364 = v359
	goto L83
L86:
	;
	v358 = v352 - int32(1)
	v359 = v358 + v271
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
	if v360 != int32(46) {
		v352 = v358
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v367 = v364
	goto L90
L89:
	;
	v365 = F_strlen(m, v271)
	mBase = m.M
	goto L91
L90:
	;
	v371 = m.G0
	v372 = int32(16)
	v373 = v371 - v372
	m.G0 = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 12, 4))) = v367
	v378 = F_strlen(m, v367)
	mBase = m.M
	v380 = F_find_type_eol(m, v373+int32(12), int32(18562008), int32(1), v378+v367)
	mBase = m.M
	m.G0 = v373 + v372
	goto L92
L91:
	;
	v367 = v365 + v271
	goto L90
L92:
	;
	if v380 <= int32(0) {
		goto L60
	} else {
		goto L93
	}
L93:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 104, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 100, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4))) = int32(8827215)
	v393 = v25 + int32(1488)
	v395 = v25 + int32(896)
	v400 = m.G0
	v402 = v400 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4))) = v25 + int32(96)
	if v395 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v431 = int32(8953159)
	v434 = F_fn_format(m, v25+int32(112), v25+int32(1488), v431, v431, int32(260))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L38
	} else {
		goto L104
	}
L95:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
	v405 = v393
	v406 = v395
	v407 = v404
	goto L98
L96:
	;
	v420 = v393
	goto L97
L97:
	;
	v425 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 1))) = uint8(v425)
	goto L94
L98:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))) = uint8(v410)
	if v410 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v420 = v405
	goto L97
L100:
	;
	v412 = int32(1)
	v405 = v405 + v412
	v406 = v406 + v412
	goto L98
L101:
	;
	goto L102
L102:
	;
	v417 = v407 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4))) = v417
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	if v419 != 0 {
		v406 = v419
		v407 = v417
		goto L98
	} else {
		goto L103
	}
L103:
	;
	goto L99
L104:
	;
	v437 = F_my_handler_delete_with_symlink(m, v434, int32(0))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L38
	} else {
		goto L105
	}
L105:
	;
	if v437 == int32(0) {
		goto L60
	} else {
		goto L106
	}
L106:
	;
	v441 = m.G1
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+int32(368))), 0, 4)))
	goto L107
L107:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v445 == int32(44) {
		goto L60
	} else {
		goto L108
	}
L108:
	;
	v448 = m.G1
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(368))), 0, 4)))
	goto L109
L109:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 4))) = v25 + int32(1488)
	F_my_error(m, int32(6), int32(0), v25+int32(80))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L38
	} else {
		goto L110
	}
L110:
	;
	goto L61
L111:
	;
	F_delete_dynamic(m, v25+int32(1456))
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	{
		m.ExcTag = uint32(v492)
		m.ExcVals[0] = uint64(v493)
		m.ExcPending = 1
	}
	goto L5
L113:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L5
	} else {
		goto L115
	}
L114:
	;
	goto L112
L115:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L116:
	;
	F_delete_dynamic(m, v25+int32(1456))
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if v522 != 0 {
		goto L19
	} else {
		goto L121
	}
L118:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L5
	} else {
		goto L120
	}
L119:
	;
	goto L117
L120:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L121:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v542 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	v544 = int64(32)
	v547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 108, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 4, 4)))
	v555 = m.T0[v554].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v540, base.I32_wrap_i64(v542), base.I32_wrap_i64(int64(base.Ui64(v542)>>(uint(v544)%64))), base.I32_wrap_i64(v547), base.I32_wrap_i64(int64(base.Ui64(v547)>>(uint(v544)%64))), int32(0))
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L5
	} else {
		goto L123
	}
L122:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v616 = int32(0)
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v619 = F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m, l0, v613+int32(3528), v520, v616, v617, v616)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L5
	} else {
		goto L130
	}
L123:
	;
	if v555 != 0 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v561 = v25 + int32(892)
	goto L125
L125:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4)))
	if v581 == int32(0) {
		goto L122
	} else {
		goto L127
	}
L126:
	;
	v1934 = v584
	goto L18
L127:
	;
	v584 = int32(1)
	v587 = F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m, v581, v584, int32(8747624))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L5
	} else {
		goto L128
	}
L128:
	;
	if v587 == int32(0) {
		v561 = v581
		goto L125
	} else {
		goto L129
	}
L129:
	;
	goto L126
L130:
	;
	if v619 != 0 {
		goto L19
	} else {
		goto L131
	}
L131:
	;
	v623 = v25 + int32(640)
	v624 = m.G0
	v626 = v624 - int32(5632)
	m.G0 = v626
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 5624, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 5616, 4))) = int32(16769768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 5620, 4))) = int32(0)
	v636 = F__ZN15start_new_transC2EP3THD(m, v626+int32(8), l0)
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L5
	} else {
		goto L132
	}
L132:
	;
	goto L135
L133:
	;
	goto L205
L134:
	;
	v993 = int32(1)
	goto L133
L135:
	;
	v639 = v626 + int32(5616)
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v641 != 0 {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	goto L134
L137:
	;
	v941 = int32(m.ExcTag)
	v942 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v626
	F__ZN15start_new_transD2Ev(m, v636)
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L5
	} else {
		goto L204
	}
L138:
	;
	base.MemoryFill(m, v626+int32(2448), int32(0), int32(1304))
	v649 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 3004, 4))) = v649
	v652 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 2468, 8))) = v652
	v655 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632664, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 2492, 8))) = v655
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 2476, 8))) = v655
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v626+int32(3204), int32(2), base.I32_wrap_i64(v652), base.I32_wrap_i64(v655), v649, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L137
	} else {
		goto L142
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4))) = v641
	goto L141
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v639
	goto L138
L142:
	;
	v671 = F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m, l0, v626+int32(2448))
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L137
	} else {
		goto L144
	}
L143:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v685
	goto L151
L144:
	;
	if v671 != 0 {
		v683 = v5
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 2596, 4)))
	v676 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18561432), v674, int32(16768524))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L137
	} else {
		goto L146
	}
L146:
	;
	if v676 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 2596, 4)))
	v683 = v680
	goto L143
L148:
	;
	goto L149
L149:
	;
	v681 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L137
	} else {
		goto L150
	}
L150:
	;
	v683 = v5
	goto L143
L151:
	;
	if v683 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v636)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L137
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 116, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 4, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 48, 4)))
	v706 = m.T0[v705].(func(*base.Module, int32, int32, int32, int32) int32)(m, v699, v700, v701, v703)
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L137
	} else {
		goto L157
	}
L155:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 556, 4)))
	if v692 == int32(5) {
		goto L134
	} else {
		goto L156
	}
L156:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	v993 = base.B2i32(v695 != int32(0))
	goto L133
L157:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 116, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 112, 4)))
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 72, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 16, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 4, 4)))
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4)))
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 396, 4)))
	v719 = m.T0[v718].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v709, v626+int32(2448), v714, v715, int32(0))
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L137
	} else {
		goto L158
	}
L158:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	v724 = F__ZN7handler13ha_index_initEjb(m, v721, int32(0), int32(1))
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L137
	} else {
		goto L159
	}
L159:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	if v724 != 0 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v915 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
	mBase = m.M
	v916 = m.ExcPending
	if v916 != 0 {
		goto L137
	} else {
		goto L202
	}
L161:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 4)))
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 40, 4)))
	m.T0[v729].(func(*base.Module, int32, int32, int32))(m, v726, v724, int32(0))
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L137
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v732 = int32(0)
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 36, 4)))
	v738 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v726, v733, v626+int32(2448), int32(1), v732)
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L137
	} else {
		goto L165
	}
L164:
	;
	goto L160
L165:
	;
	if v738 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	goto L169
L167:
	;
	v845 = v732
	goto L168
L168:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 388, 4))) = int32(64)
	v861 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 404, 4))) = v861
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 352, 4))) = v861
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 332, 4))) = v861
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 636, 4)))
	v869 = m.T0[v868].(func(*base.Module, int32) int32)(m, v858)
	mBase = m.M
	v870 = m.ExcPending
	if v870 != 0 {
		goto L137
	} else {
		goto L194
	}
L169:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 116, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 4, 4)))
	v769 = F__Z9get_fieldP11st_mem_rootP5Field(m, v766, v768)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L137
	} else {
		goto L171
	}
L170:
	;
	v845 = v832
	goto L168
L171:
	;
	if v769 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 116, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 8, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 4)))
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 116, 4)))
	v775 = m.T0[v774].(func(*base.Module, int32) int64)(m, v772)
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L137
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 36, 4)))
	v832 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v828, v829, v626+int32(2448), v714)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L137
	} else {
		goto L192
	}
L175:
	;
	goto L176
L176:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v779 = F_alloc_root(m, v777, int32(424))
	mBase = m.M
	v780 = m.ExcPending
	if v780 != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v779 != 0 {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	m.ExcPending = 0
	m.G0 = v626
	F__ZSt9terminatev(m)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L137
	} else {
		goto L180
	}
L179:
	;
	goto L177
L180:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 4))) = int32(-1)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v794 = base.I32_wrap_i64(v775) - int32(1)
	if base.Ui32(v794) <= base.Ui32(int32(4)) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794<<(uint(int32(2))%32))), 16769892, 4)))
	v800 = v799
	goto L186
L185:
	;
	v800 = int32(18561404)
	goto L186
L186:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 44, 4)))
	v803 = m.T0[v802].(func(*base.Module, int32) int32)(m, v800)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L137
	} else {
		goto L187
	}
L187:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v779, v803, v805, v769, int32(9), int32(1), int32(8703543), int32(1886))
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L137
	} else {
		goto L188
	}
L188:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 5628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 8, 4))) = v812
	if v812 != 0 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 12, 4))) = v779 + int32(8)
	goto L191
L190:
	;
	goto L191
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 12, 4))) = v626 + int32(5628)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 5628, 4))) = v779
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 5624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 5624, 4))) = v819 + int32(1)
	goto L174
L192:
	;
	if v832 == int32(0) {
		goto L169
	} else {
		goto L193
	}
L193:
	;
	goto L170
L194:
	;
	if v845 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v881 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
	mBase = m.M
	v882 = m.ExcPending
	if v882 != 0 {
		goto L137
	} else {
		goto L199
	}
L196:
	;
	if v845 == int32(137) {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 0, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 40, 4)))
	m.T0[v878].(func(*base.Module, int32, int32, int32))(m, v875, v845, int32(0))
	mBase = m.M
	v880 = m.ExcPending
	if v880 != 0 {
		goto L137
	} else {
		goto L198
	}
L198:
	;
	goto L160
L199:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v636)
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L137
	} else {
		goto L200
	}
L200:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v891 = F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m, l0+int32(296), v626+int32(5624), base.F64_convert_i32_u(v889))
	mBase = m.M
	v892 = m.ExcPending
	if v892 != 0 {
		goto L137
	} else {
		goto L201
	}
L201:
	;
	v993 = v891
	goto L133
L202:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v636)
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L137
	} else {
		goto L203
	}
L203:
	;
	goto L136
L204:
	;
	{
		m.ExcTag = uint32(v941)
		m.ExcVals[0] = uint64(v942)
		m.ExcPending = 1
	}
	goto L5
L205:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 2420, 4)))
	if v994 != 0 {
		goto L208
	} else {
		goto L209
	}
L206:
	;
	m.G0 = v626 + int32(5632)
	if v993 != 0 {
		v1934 = int32(1)
		goto L18
	} else {
		goto L214
	}
L207:
	;
	m.ExcPending = 0
	m.G0 = v626
	F__ZSt9terminatev(m)
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L5
	} else {
		goto L213
	}
L208:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v636)
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		goto L207
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	F_free_root(m, v636+int32(2324), int32(0))
	mBase = m.M
	v1001 = m.ExcPending
	if v1001 != 0 {
		goto L207
	} else {
		goto L212
	}
L211:
	;
	goto L210
L212:
	;
	goto L206
L213:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L214:
	;
	if v555 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	if v520 != 0 {
		goto L228
	} else {
		goto L229
	}
L216:
	;
	if v520 == int32(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v1020 = v520
	goto L218
L218:
	;
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 616, 4)))
	if v1037 != int32(2) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	goto L215
L220:
	;
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 0, 4)))
	if v1049 != 0 {
		v1020 = v1049
		goto L218
	} else {
		goto L227
	}
L221:
	;
	v1041 = F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE(m, l0, v1020, int32(0))
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L5
	} else {
		goto L224
	}
L222:
	;
	goto L223
L223:
	;
	F__Z27delete_statistics_for_tableP3THDPK25st_mysql_const_lex_stringS3_(m, l0, v1020+int32(20), v1020+int32(28))
	mBase = m.M
	v1048 = m.ExcPending
	if v1048 != 0 {
		goto L5
	} else {
		goto L226
	}
L224:
	;
	if v1041 != 0 {
		goto L220
	} else {
		goto L225
	}
L225:
	;
	goto L223
L226:
	;
	goto L220
L227:
	;
	goto L219
L228:
	;
	F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m, l0, v520)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L5
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v1079 = int32(-1)
	v1082 = v25 + int32(892)
	goto L232
L231:
	;
	goto L230
L232:
	;
	v1100 = v1079 + int32(1)
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 0, 4)))
	if v1101 != 0 {
		v1079 = v1100
		v1082 = v1101
		goto L232
	} else {
		goto L234
	}
L233:
	;
	v1103 = v25 + int32(864)
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v1105 != 0 {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	goto L233
L235:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v1108 != 0 {
		goto L23
	} else {
		goto L239
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 4, 4))) = v1105
	goto L238
L237:
	;
	goto L238
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1103
	goto L235
L239:
	;
	if v520 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v1113 = int32(1)
	v1114 = int32(0)
	v1119 = F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb(m, l0, v520, v25+int32(640), v25+int32(872), v1113, v1114, v1113, v1114, v1113, v1114)
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L5
	} else {
		goto L243
	}
L241:
	;
	goto L242
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4))) = v25 + int32(896)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 116, 4))) = v90
	v1125 = m.G0
	v1127 = v1125 - int32(128)
	m.G0 = v1127
	v1130 = v1127 + int32(8)
	base.MemoryFill(m, v1130, int32(0), int32(120))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 120, 4))) = int32(11)
	v1138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(640))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 32, 8))) = v1138
	v1142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(112))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 56, 8))) = v1142
	v1148 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, v25+int32(872), v1130)
	mBase = m.M
	v1149 = m.ExcPending
	if v1149 != 0 {
		goto L5
	} else {
		goto L245
	}
L243:
	;
	if v1119 != 0 {
		goto L23
	} else {
		goto L244
	}
L244:
	;
	goto L242
L245:
	;
	m.G0 = v1127 + int32(128)
	F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b(m, l0, v25+int32(112), v25+int32(640), base.B2i32(v555 == int32(0)))
	mBase = m.M
	v1160 = m.ExcPending
	if v1160 != 0 {
		goto L5
	} else {
		goto L246
	}
L246:
	;
	v1162 = v25 + int32(896)
	v1163 = v1162 + v90
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8443749, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 3, 4))) = v1165
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8443746, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 0, 4))) = v1168
	v1170 = m.G0
	v1172 = v1170 - int32(512)
	m.G0 = v1172
	v1176 = int32(8953159)
	v1179 = F_fn_format(m, v1172, v1162, v1176, v1176, int32(260))
	mBase = m.M
	v1180 = m.ExcPending
	if v1180 != 0 {
		goto L5
	} else {
		goto L247
	}
L247:
	;
	v1182 = F_my_handler_delete_with_symlink(m, v1179, int32(0))
	mBase = m.M
	v1183 = m.ExcPending
	if v1183 != 0 {
		goto L5
	} else {
		goto L248
	}
L248:
	;
	m.G0 = v1172 + int32(512)
	if v1182 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1220 = v25 + int32(896)
	v1221 = int32(27473816)
	v1224 = F___pthread_rwlock_trywrlock(m, v1221)
	mBase = m.M
	if v1224 != int32(10) {
		goto L258
	} else {
		goto L259
	}
L250:
	;
	v1189 = m.G1
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1189+int32(368))), 0, 4)))
	goto L251
L251:
	;
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 4)))
	if v1193 == int32(44) {
		goto L249
	} else {
		goto L252
	}
L252:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1197
	goto L253
L253:
	;
	v1199 = m.G1
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1199+int32(368))), 0, 4)))
	goto L254
L254:
	;
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4))) = v1203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = v25 + int32(896)
	F_my_error(m, int32(6), int32(0), v25+int32(48))
	mBase = m.M
	v1213 = m.ExcPending
	if v1213 != 0 {
		goto L5
	} else {
		goto L255
	}
L255:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v25+int32(872))
	mBase = m.M
	v1217 = m.ExcPending
	if v1217 != 0 {
		goto L5
	} else {
		goto L256
	}
L256:
	;
	v2011 = v25
	v2012 = int32(1)
	goto L17
L257:
	;
	v1291 = F_strlen(m, v1220)
	mBase = m.M
	v1292 = F_my_hash_search(m, int32(27473856), v1220, v1291)
	mBase = m.M
	v1293 = m.ExcPending
	if v1293 != 0 {
		goto L5
	} else {
		goto L282
	}
L258:
	;
	goto L257
L259:
	;
	v1229 = int32(-100)
	goto L260
L260:
	;
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	if v1231 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	v1244 = F___pthread_rwlock_trywrlock(m, v1221)
	mBase = m.M
	if v1244 != int32(10) {
		goto L258
	} else {
		goto L268
	}
L262:
	;
	goto L261
L263:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	if v1234 != 0 {
		goto L262
	} else {
		goto L264
	}
L264:
	;
	v1235 = base.AtomicFence(m)
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	if v1236 == int32(0) {
		goto L262
	} else {
		goto L265
	}
L265:
	;
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	if v1239 != 0 {
		goto L262
	} else {
		goto L266
	}
L266:
	;
	v1240 = base.AtomicFence(m)
	v1242 = v1229 + int32(2)
	if v1242 != 0 {
		v1229 = v1242
		goto L260
	} else {
		goto L267
	}
L267:
	;
	goto L262
L268:
	;
	goto L269
L269:
	;
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	if v1250 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	goto L258
L271:
	;
	v1284 = F___pthread_rwlock_trywrlock(m, v1221)
	mBase = m.M
	if v1284 == int32(10) {
		goto L269
	} else {
		goto L281
	}
L272:
	;
	goto L273
L273:
	;
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	v1260 = base.AtomicRmwCmpxchg32(m, v1221, int32(4), v1256, v1256+int32(1))
	if v1256 != v1260 {
		goto L273
	} else {
		goto L275
	}
L274:
	;
	v1263 = v1250 | int32(-2147483648)
	v1265 = base.AtomicRmwCmpxchg32(m, v1221, int32(0), v1250, v1263)
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 8, 4)))
	v1267 = F___timedwait(m, v1221, v1263)
	mBase = m.M
	goto L276
L275:
	;
	goto L274
L276:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	v1275 = base.AtomicRmwCmpxchg32(m, v1221, int32(4), v1271, v1271-int32(1))
	if v1271 != v1275 {
		goto L276
	} else {
		goto L278
	}
L277:
	;
	if v1267 == int32(0) {
		goto L271
	} else {
		goto L279
	}
L278:
	;
	goto L277
L279:
	;
	if v1267 != int32(27) {
		goto L258
	} else {
		goto L280
	}
L280:
	;
	goto L271
L281:
	;
	goto L270
L282:
	;
	if v1292 != 0 {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v1295 = F_my_hash_delete(m, int32(27473856), v1292)
	mBase = m.M
	v1296 = m.ExcPending
	if v1296 != 0 {
		goto L5
	} else {
		goto L286
	}
L284:
	;
	goto L285
L285:
	;
	v1297 = int32(27473816)
	goto L288
L286:
	;
	goto L285
L287:
	;
	v1330 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 0, 1))) = uint8(v1330)
	v1335 = F__Z16rm_dir_w_symlinkPKcc(m, v25+int32(896), int32(1))
	mBase = m.M
	v1336 = m.ExcPending
	if v1336 != 0 {
		goto L5
	} else {
		goto L300
	}
L288:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	v1309 = int32(1)
	v1313 = v1308 & int32(2147483647)
	if v1313 != v1309 {
		goto L290
	} else {
		goto L291
	}
L289:
	;
	if v1320 != 0 {
		goto L297
	} else {
		goto L298
	}
L290:
	;
	v1316 = v1308 - v1309
	goto L292
L291:
	;
	v1316 = int32(0)
	goto L292
L292:
	;
	if v1313 != int32(2147483647) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1320 = v1316
	goto L295
L294:
	;
	v1320 = int32(0)
	goto L295
L295:
	;
	v1322 = base.AtomicRmwCmpxchg32(m, v1297, int32(0), v1308, v1320)
	if v1322 != v1308 {
		goto L288
	} else {
		goto L296
	}
L296:
	;
	goto L289
L297:
	;
	goto L287
L298:
	;
	v1324 = int32(0)
	if base.B2i32(v1307 == v1324)&base.B2i32(v1324 <= v1308) != 0 {
		goto L297
	} else {
		goto L299
	}
L299:
	;
	F___wasilibc_futex_wake_wasix(m, v1297, v1313)
	mBase = m.M
	goto L297
L300:
	;
	v1337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1337)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1338
	goto L301
L301:
	;
	if v1335 != 0 {
		goto L22
	} else {
		goto L302
	}
L302:
	;
	v1342 = v1100
	goto L24
L303:
	;
	if l3 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	v1934 = v1362
	goto L18
L305:
	;
	goto L306
L306:
	;
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v1387 == int32(1) {
		goto L20
	} else {
		goto L307
	}
L307:
	;
	v1393 = int32(1)
	goto L312
L308:
	;
	v1423 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v25+int32(112), l0, v1385, v1384, int32(0), v1393, v1393, v1422)
	mBase = m.M
	v1424 = m.ExcPending
	if v1424 != 0 {
		goto L5
	} else {
		goto L320
	}
L309:
	;
	v1422 = int32(0)
	goto L308
L312:
	;
	goto L313
L313:
	;
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 556, 4)))
	if v1405 != int32(5) {
		goto L309
	} else {
		goto L315
	}
L315:
	;
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 8, 4)))
	if v1408 == int32(0) {
		goto L309
	} else {
		goto L316
	}
L316:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v1408, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	v1416 = int32(0)
	goto L319
L318:
	;
	v1416 = v1408
	goto L319
L319:
	;
	v1422 = v1416
	goto L308
L320:
	;
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 84, 4))) = v1425
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = v1428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 92, 4))) = v1427
	goto L321
L321:
	;
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v25+int32(872), v1428)
	mBase = m.M
	v1434 = m.ExcPending
	if v1434 != 0 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1437 = int32(m.ExcTag)
	v1438 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	v1441 = F__ZN15Query_log_eventD2Ev(m, v1423)
	mBase = m.M
	v1442 = m.ExcPending
	if v1442 != 0 {
		goto L5
	} else {
		goto L326
	}
L324:
	;
	v1435 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v1423)
	mBase = m.M
	v1436 = m.ExcPending
	if v1436 != 0 {
		goto L323
	} else {
		goto L325
	}
L325:
	;
	goto L21
L326:
	;
	{
		m.ExcTag = uint32(v1437)
		m.ExcVals[0] = uint64(v1438)
		m.ExcPending = 1
	}
	goto L5
L327:
	;
	goto L22
L328:
	;
	if v1451 == int32(1) {
		v1934 = v1452
		goto L18
	} else {
		goto L329
	}
L329:
	;
	v1455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1457 = F_alloc_root(m, v1455, int32(1024))
	mBase = m.M
	v1458 = m.ExcPending
	if v1458 != 0 {
		goto L5
	} else {
		goto L330
	}
L330:
	;
	if v1457 == int32(0) {
		goto L19
	} else {
		goto L331
	}
L331:
	;
	v1462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8927135, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1457)), 14, 8))) = v1462
	v1465 = int32(0)
	base.Simd_p_fx665(m, v1457)
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 892, 4)))
	if v1469 == v1465 {
		v1934 = v1452
		goto L18
	} else {
		goto L332
	}
L332:
	;
	v1477 = v1457 + int32(21)
	v1480 = v1469
	v1485 = v1477
	goto L333
L333:
	;
	v1503 = v1480 + int32(28)
	v1504 = int32(0)
	v1507 = F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m, l0, v1480+int32(20), v1503, v1504, v1504, v1504)
	mBase = m.M
	v1508 = m.ExcPending
	if v1508 != 0 {
		goto L5
	} else {
		goto L335
	}
L334:
	;
	v1704 = int32(1)
	if v1701 == v1477 {
		v1934 = v1704
		goto L18
	} else {
		goto L400
	}
L335:
	;
	if v1507 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v1511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = v1511
	v1519 = F_my_snprintf(m, v25+int32(112), int32(515), int32(8746994), v25+int32(32))
	mBase = m.M
	v1520 = m.ExcPending
	if v1520 != 0 {
		goto L5
	} else {
		goto L339
	}
L337:
	;
	v1701 = v1485
	goto L338
L338:
	;
	v1703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 0, 4)))
	if v1703 != 0 {
		v1480 = v1703
		v1485 = v1701
		goto L333
	} else {
		goto L399
	}
L339:
	;
	if base.Ui32(v1457+int32(1024)) <= base.Ui32(v1519+v1485+int32(2)) {
		goto L340
	} else {
		goto L341
	}
L340:
	;
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1530 = int32(0)
	v1534 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v25+int32(1488), l0, v1457, v1485+(v1457^int32(-1)), v1530, int32(1), v1530, v1530)
	mBase = m.M
	v1535 = m.ExcPending
	if v1535 != 0 {
		goto L5
	} else {
		goto L343
	}
L341:
	;
	v1578 = v1485
	goto L342
L342:
	;
	v1581 = v25 + int32(112)
	if (v1578^v1581)&int32(3) != 0 {
		goto L369
	} else {
		goto L370
	}
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1580, 4))) = v1526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1572, 4))) = v1525
	goto L344
L344:
	;
	v1538 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v1534)
	mBase = m.M
	v1539 = m.ExcPending
	if v1539 != 0 {
		goto L346
	} else {
		goto L347
	}
L345:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 0, 4))) = int32(16754308)
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1560, 4)))
	if v1549 != 0 {
		goto L349
	} else {
		goto L350
	}
L346:
	;
	v1540 = int32(m.ExcTag)
	v1541 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	v1544 = F__ZN15Query_log_eventD2Ev(m, v1534)
	mBase = m.M
	v1545 = m.ExcPending
	if v1545 != 0 {
		goto L5
	} else {
		goto L348
	}
L347:
	;
	goto L345
L348:
	;
	{
		m.ExcTag = uint32(v1540)
		m.ExcVals[0] = uint64(v1541)
		m.ExcPending = 1
	}
	goto L5
L349:
	;
	goto L352
L350:
	;
	goto L351
L351:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 0, 4))) = int32(16752116)
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1504, 4)))
	if v1560 == int32(0) {
		goto L357
	} else {
		goto L358
	}
L352:
	;
	F_my_free(m, v1549)
	mBase = m.M
	v1551 = m.ExcPending
	if v1551 != 0 {
		goto L354
	} else {
		goto L355
	}
L353:
	;
	goto L351
L354:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v1557 = m.ExcPending
	if v1557 != 0 {
		goto L5
	} else {
		goto L356
	}
L355:
	;
	goto L353
L356:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L357:
	;
	if v1538 != 0 {
		goto L19
	} else {
		goto L365
	}
L358:
	;
	v1563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1530, 1))))
	if v1563&int32(1) == int32(0) {
		goto L357
	} else {
		goto L359
	}
L359:
	;
	goto L360
L360:
	;
	F_my_free(m, v1560)
	mBase = m.M
	v1569 = m.ExcPending
	if v1569 != 0 {
		goto L362
	} else {
		goto L363
	}
L361:
	;
	goto L357
L362:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L5
	} else {
		goto L364
	}
L363:
	;
	goto L361
L364:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L365:
	;
	v1578 = v1477
	goto L342
L366:
	;
	v1695 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 0, 1))) = uint8(v1695)
	v1701 = v1694 + int32(1)
	goto L338
L367:
	;
	v1694 = v1689
	goto L366
L368:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1665)), 0, 1))) = uint8(v1667)
	if v1667&int32(255) == int32(0) {
		goto L393
	} else {
		goto L394
	}
L369:
	;
	v1587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 0, 1))))
	v1665 = v1578
	v1666 = v1581
	v1667 = v1587
	goto L368
L370:
	;
	goto L371
L371:
	;
	if v1581&int32(3) == int32(0) {
		v1636 = v1578
		v1637 = v1581
		goto L372
	} else {
		goto L373
	}
L372:
	;
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4)))
	v1644 = int32(-2139062144)
	if (int32(16843008)-v1641|v1641)&v1644 != v1644 {
		v1665 = v1636
		v1666 = v1637
		v1667 = v1641
		goto L368
	} else {
		goto L389
	}
L373:
	;
	v1592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 0, 1))) = uint8(v1592)
	if v1592 == int32(0) {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	v1694 = v1578
	goto L366
L375:
	;
	goto L376
L376:
	;
	v1597 = v1578 + int32(1)
	v1599 = v25 + int32(113)
	if v1599&int32(3) == int32(0) {
		goto L377
	} else {
		goto L378
	}
L377:
	;
	v1636 = v1597
	v1637 = v1599
	goto L372
L378:
	;
	goto L379
L379:
	;
	v1604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1597)), 0, 1))) = uint8(v1604)
	if v1604 == int32(0) {
		v1689 = v1597
		goto L367
	} else {
		goto L380
	}
L380:
	;
	v1609 = v1578 + int32(2)
	v1611 = v25 + int32(114)
	if v1611&int32(3) == int32(0) {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1636 = v1609
	v1637 = v1611
	goto L372
L382:
	;
	goto L383
L383:
	;
	v1616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 0, 1))) = uint8(v1616)
	if v1616 == int32(0) {
		v1689 = v1609
		goto L367
	} else {
		goto L384
	}
L384:
	;
	v1620 = int32(3)
	v1621 = v1578 + v1620
	v1623 = v25 + int32(115)
	if v1623&v1620 == int32(0) {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v1636 = v1621
	v1637 = v1623
	goto L372
L386:
	;
	goto L387
L387:
	;
	v1628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1623)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 0, 1))) = uint8(v1628)
	if v1628 == int32(0) {
		v1689 = v1621
		goto L367
	} else {
		goto L388
	}
L388:
	;
	v1636 = v1578 + int32(4)
	v1637 = v25 + int32(116)
	goto L372
L389:
	;
	v1648 = v1636
	v1649 = v1637
	v1650 = v1641
	goto L390
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1648)), 0, 4))) = v1650
	v1653 = int32(4)
	v1654 = v1648 + v1653
	v1657 = v1649 + v1653
	v1658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1657)), 0, 4)))
	v1661 = int32(-2139062144)
	if (int32(16843008)-v1658|v1658)&v1661 == v1661 {
		v1648 = v1654
		v1649 = v1657
		v1650 = v1658
		goto L390
	} else {
		goto L392
	}
L391:
	;
	v1665 = v1654
	v1666 = v1657
	v1667 = v1658
	goto L368
L392:
	;
	goto L391
L393:
	;
	v1694 = v1665
	goto L366
L394:
	;
	goto L395
L395:
	;
	v1678 = v1666 + int32(1)
	v1679 = v1665
	goto L396
L396:
	;
	v1680 = int32(1)
	v1681 = v1679 + v1680
	v1682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1681)), 0, 1))) = uint8(v1682)
	if v1682 != 0 {
		v1678 = v1678 + v1680
		v1679 = v1681
		goto L396
	} else {
		goto L398
	}
L397:
	;
	v1689 = v1681
	goto L367
L398:
	;
	goto L397
L399:
	;
	goto L334
L400:
	;
	v1706 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = v1706
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v25+int32(872), v1706)
	mBase = m.M
	v1711 = m.ExcPending
	if v1711 != 0 {
		goto L5
	} else {
		goto L401
	}
L401:
	;
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1714 = m.G0
	v1716 = v1714 - int32(224)
	m.G0 = v1716
	v1723 = int32(0)
	v1727 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v1716+int32(8), l0, v1457, v1457^int32(-1)+v1701, v1723, int32(1), v1723, v1723)
	mBase = m.M
	v1728 = m.ExcPending
	if v1728 != 0 {
		goto L5
	} else {
		goto L402
	}
L402:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 92, 4))) = v1713
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 84, 4))) = v1712
	goto L403
L403:
	;
	v1731 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v1727)
	mBase = m.M
	v1732 = m.ExcPending
	if v1732 != 0 {
		goto L405
	} else {
		goto L406
	}
L404:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 4))) = int32(16754308)
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 72, 4)))
	if v1742 != 0 {
		goto L408
	} else {
		goto L409
	}
L405:
	;
	v1733 = int32(m.ExcTag)
	v1734 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1716
	v1737 = F__ZN15Query_log_eventD2Ev(m, v1727)
	mBase = m.M
	v1738 = m.ExcPending
	if v1738 != 0 {
		goto L5
	} else {
		goto L407
	}
L406:
	;
	goto L404
L407:
	;
	{
		m.ExcTag = uint32(v1733)
		m.ExcVals[0] = uint64(v1734)
		m.ExcPending = 1
	}
	goto L5
L408:
	;
	goto L411
L409:
	;
	goto L410
L410:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 4))) = int32(16752116)
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 16, 4)))
	if v1753 == int32(0) {
		goto L416
	} else {
		goto L417
	}
L411:
	;
	F_my_free(m, v1742)
	mBase = m.M
	v1744 = m.ExcPending
	if v1744 != 0 {
		goto L413
	} else {
		goto L414
	}
L412:
	;
	goto L410
L413:
	;
	m.ExcPending = 0
	m.G0 = v1716
	F__ZSt9terminatev(m)
	mBase = m.M
	v1750 = m.ExcPending
	if v1750 != 0 {
		goto L5
	} else {
		goto L415
	}
L414:
	;
	goto L412
L415:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L416:
	;
	m.G0 = v1716 + int32(224)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	v1934 = v1704
	goto L18
L417:
	;
	v1756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 42, 1))))
	if v1756&int32(1) == int32(0) {
		goto L416
	} else {
		goto L418
	}
L418:
	;
	goto L419
L419:
	;
	F_my_free(m, v1753)
	mBase = m.M
	v1762 = m.ExcPending
	if v1762 != 0 {
		goto L421
	} else {
		goto L422
	}
L420:
	;
	goto L416
L421:
	;
	m.ExcPending = 0
	m.G0 = v1716
	F__ZSt9terminatev(m)
	mBase = m.M
	v1768 = m.ExcPending
	if v1768 != 0 {
		goto L5
	} else {
		goto L423
	}
L422:
	;
	goto L420
L423:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L424:
	;
	goto L427
L425:
	;
	goto L426
L426:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 4))) = int32(16752116)
	v1789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 16, 4)))
	if v1789 == int32(0) {
		goto L432
	} else {
		goto L433
	}
L427:
	;
	F_my_free(m, v1778)
	mBase = m.M
	v1780 = m.ExcPending
	if v1780 != 0 {
		goto L429
	} else {
		goto L430
	}
L428:
	;
	goto L426
L429:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v1786 = m.ExcPending
	if v1786 != 0 {
		goto L5
	} else {
		goto L431
	}
L430:
	;
	goto L428
L431:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L432:
	;
	if v1435 != 0 {
		goto L19
	} else {
		goto L440
	}
L433:
	;
	v1792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 42, 1))))
	if v1792&int32(1) == int32(0) {
		goto L432
	} else {
		goto L434
	}
L434:
	;
	goto L435
L435:
	;
	F_my_free(m, v1789)
	mBase = m.M
	v1798 = m.ExcPending
	if v1798 != 0 {
		goto L437
	} else {
		goto L438
	}
L436:
	;
	goto L432
L437:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v1804 = m.ExcPending
	if v1804 != 0 {
		goto L5
	} else {
		goto L439
	}
L438:
	;
	goto L436
L439:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L440:
	;
	goto L20
L441:
	;
	v1813 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 544, 8))) = v1813
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 8, 8))) = v1813
	v1817 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 17, 2))) = uint16(v1817)
	v1819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 564, 1))))
	if v1819 == v1817 {
		goto L445
	} else {
		goto L446
	}
L442:
	;
	goto L443
L443:
	;
	v1836 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v1836)
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v1838 == int32(2) {
		goto L451
	} else {
		goto L452
	}
L444:
	;
	goto L443
L445:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 536, 8))) = int64(0)
	goto L447
L446:
	;
	goto L447
L447:
	;
	v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 688, 4)))
	v1827 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1826)), 80, 4))) = v1827
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 16, 1))) = uint8(v1827)
	v1831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 560, 4)))
	v1833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 564, 1))))
	if v1833 != 0 {
		goto L448
	} else {
		goto L449
	}
L448:
	;
	v1834 = v1831
	goto L450
L449:
	;
	v1834 = v1827
	goto L450
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 556, 4))) = v1834
	goto L444
L451:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v1842 = m.ExcPending
	if v1842 != 0 {
		goto L5
	} else {
		goto L454
	}
L452:
	;
	goto L453
L453:
	;
	v1843 = m.G1
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1843+int32(368))), 0, 4)))
	goto L455
L454:
	;
	goto L453
L455:
	;
	v1847 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 0, 4))) = v1847
	v1849 = base.I64_extend_i32_u(v1342)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = v1849
	v1851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v1851 | int32(256)
	v1855 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8))) = v1855 + v1849
	v1858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v1859 == v1847 {
		goto L456
	} else {
		goto L457
	}
L456:
	;
	v1870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 556, 4)))
	switch v1870 - int32(3) {
	case 0:
		goto L463
	default:
		goto L462
	case 2, 3:
		goto L460
	}
L457:
	;
	v1862 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 564, 1))))
	if v1862 == int32(0) {
		goto L456
	} else {
		goto L458
	}
L458:
	;
	v1934 = int32(0)
	goto L18
L459:
	;
	v1934 = int32(0)
	goto L18
L460:
	;
	goto L459
L461:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 544, 8))) = int64(0)
	goto L469
L462:
	;
	v1881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 688, 4)))
	v1882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1881)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 552, 4))) = v1882
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 536, 8))) = v1849
	v1887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 564, 1))))
	if v1887 != 0 {
		goto L464
	} else {
		goto L465
	}
L463:
	;
	v1873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 688, 4)))
	v1874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 60, 4)))
	v1875 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 536, 8))) = v1875 + v1849
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 552, 4))) = v1874 + v1878
	goto L461
L464:
	;
	v1888 = int32(3)
	goto L466
L465:
	;
	v1888 = int32(1)
	goto L466
L466:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 556, 4))) = v1888
	if v1887 == int32(0) {
		goto L461
	} else {
		goto L467
	}
L467:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 560, 4))) = int32(3)
	goto L461
L469:
	;
	goto L470
L470:
	;
	v1900 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858+int32(18))), 0, 1))) = uint8(v1900)
	goto L460
L471:
	;
	v1955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v1955 == int32(0) {
		v2011 = v25
		v2012 = v1934
		goto L17
	} else {
		goto L472
	}
L472:
	;
	v1958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1959 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
	v1961 = int64(base.Ui64(v1959) >> (uint(int64(32)) % 64))
	if v1961 == int64(0) {
		goto L474
	} else {
		goto L475
	}
L473:
	;
	if v1993 == int32(0) {
		v2011 = v25
		v2012 = v1934
		goto L17
	} else {
		goto L483
	}
L474:
	;
	if v1958 == int32(0) {
		v1993 = int32(1)
		goto L473
	} else {
		goto L477
	}
L475:
	;
	goto L476
L476:
	;
	v1967 = base.I32_wrap_i64(v1961)
	if v1958 != 0 {
		goto L478
	} else {
		goto L479
	}
L477:
	;
	goto L476
L478:
	;
	v1972 = base.B2i32(v1961 != int64(0))
	goto L480
L479:
	;
	v1972 = int32(0)
	goto L480
L480:
	;
	if v1972 == int32(0) {
		v1993 = base.B2i32(v1967 == v1958)
		goto L473
	} else {
		goto L481
	}
L481:
	;
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v1978 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v1984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 108, 4)))
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 4, 4)))
	v1986 = m.T0[v1985].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v1976, base.I32_wrap_i64(v1959), v1967, base.I32_wrap_i64(v1978), base.I32_wrap_i64(int64(base.Ui64(v1978)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v1987 = m.ExcPending
	if v1987 != 0 {
		goto L5
	} else {
		goto L482
	}
L482:
	;
	v1993 = base.B2i32(v1986 == int32(0))
	goto L473
L483:
	;
	if v1934^int32(1) == int32(0) {
		v2011 = v25
		v2012 = v1934
		goto L17
	} else {
		goto L484
	}
L484:
	;
	v2000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2492, 4)))
	F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m, l0, int32(16786520))
	mBase = m.M
	v2003 = m.ExcPending
	if v2003 != 0 {
		goto L5
	} else {
		goto L485
	}
L485:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v2000
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10124, 4))) = v2000
	v2011 = v25
	v2012 = int32(0)
	goto L17
L486:
	;
	v2035 = v2011
	v2036 = v2012
	goto L13
}
func F__ZL20partition_initializePv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(3025)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(3026)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(3027)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(3028)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(18551560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(104)
	return int32(0)
}
func F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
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
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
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
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v233 int32
	_ = v233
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
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int64
	_ = v308
	var v309 int32
	_ = v309
	var v322 int32
	_ = v322
	v5 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v22 = v19 + l2*int32(120)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 412, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 684, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 17, 1))))
	if v30&int32(128) == v5 {
		v45 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+l2<<(uint(int32(2))%32))), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 396, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 644, 4)))
	if base.Ui32(v35) <= base.Ui32(l2) {
		v45 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
	v45 = base.B2i32(v28 != int32(64)) & base.B2i32(l2 != v28) & base.B2i32(v41 != int32(0))
	goto L1
L4:
	;
	return v322
L5:
	;
	return int32(0)
L6:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 112, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v54)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v60 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v66 = v47 + v46*int32(28)
	v74 = l0
	v78 = v49
	v79 = v47
	v81 = v5
	goto L12
L9:
	;
	goto L10
L10:
	;
	v299 = int32(0)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v300 != 0 {
		v322 = v299
		goto L4
	} else {
		goto L57
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v285
	v322 = v286
	goto L4
L12:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 396, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+l2*int32(120))), 72, 4)))
	v243 = base.I32_div_s(v234-v240, int32(28))
	if v217 != int32(-1) {
		goto L49
	} else {
		goto L50
	}
L14:
	;
	if v78&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if base.Ui32(v215) < base.Ui32(v66) {
		goto L45
	} else {
		goto L46
	}
L16:
	;
	v147 = int32(0)
	if v45&base.B2i32(v81 == v147) == v147 {
		goto L27
	} else {
		goto L28
	}
L17:
	;
	v134 = v79
	v140 = v78
	goto L16
L18:
	;
	goto L19
L19:
	;
	v106 = v78
	v107 = v79
	goto L20
L20:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v121 = F__ZN10Item_field8containsEP5Field(m, v96, v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L5
	} else {
		goto L22
	}
L21:
	;
	v134 = v124
	v140 = v128
	goto L16
L22:
	;
	if v121 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v215 = v107
	v217 = v81
	v221 = v106
	goto L15
L24:
	;
	goto L25
L25:
	;
	v124 = v107 + int32(28)
	v128 = int32(base.Ui32(v106) >> (uint(int32(1)) % 32))
	if v106&int32(2) != 0 {
		v106 = v128
		v107 = v124
		goto L20
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	v185 = int32(0)
	if v134 == v66 {
		v322 = v185
		goto L4
	} else {
		goto L31
	}
L28:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v153 = v152 + l2*int32(120)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 72, 4)))
	v157 = base.I32_div_s(v134-v154, int32(28))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 24, 4)))
	if v157 != v158 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v160 = int32(1)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 412, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v28<<(uint(int32(2))%32))), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v28*int32(120))), 16, 4)))
	if v163 != (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v168-v160))%64))^int32(-1))<<(uint(v160)%32)|v160 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v285 = int32(0)
	v286 = v160
	goto L11
L31:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 80, 8)))
	if v188&(int64(1)<<(uint(base.I64_extend_i32_u(l2))%64)) == int64(0) {
		v322 = v185
		goto L4
	} else {
		goto L32
	}
L32:
	;
	v192 = F__ZN10Item_field8containsEP5Field(m, v96, v187)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	if v192 == int32(0) {
		v322 = v185
		goto L4
	} else {
		goto L34
	}
L34:
	;
	v196 = int32(1)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 24, 1))))
	if v201&int32(128) != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v204 = int32(2)
	goto L37
L36:
	;
	v204 = v196
	goto L37
L37:
	;
	if v198 == v204 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v206 = v196
	goto L40
L39:
	;
	v206 = int32(-1)
	goto L40
L40:
	;
	if v81 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v215 = v134
	v217 = v206
	v221 = v140
	goto L15
L42:
	;
	goto L43
L43:
	;
	if v206 != v81 {
		v322 = v185
		goto L4
	} else {
		goto L44
	}
L44:
	;
	v215 = v134
	v217 = v206
	v221 = v140
	goto L15
L45:
	;
	v233 = int32(28)
	goto L47
L46:
	;
	v233 = int32(0)
	goto L47
L47:
	;
	v234 = v215 + v233
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v235 != 0 {
		v74 = v235
		v78 = int32(base.Ui32(v221) >> (uint(int32(1)) % 32))
		v79 = v234
		v81 = v217
		goto L12
	} else {
		goto L48
	}
L48:
	;
	goto L13
L49:
	;
	v285 = v243
	v286 = v217
	goto L11
L50:
	;
	goto L51
L51:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v249 = int32(1)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 468, 4)))
	v254 = m.T0[v253].(func(*base.Module, int32, int32, int32, int32) int32)(m, v248, l2, v48-v249, v249)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L5
	} else {
		goto L52
	}
L52:
	;
	v257 = v254 << (uint(int32(30)) % 32)
	if base.B2i32(v45 == int32(0))|base.B2i32(int32(0) <= v257) != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v285 = v243
	v286 = v257 >> (uint(int32(31)) % 32)
	goto L11
L54:
	;
	goto L55
L55:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v28*int32(120))), 16, 4)))
	v269 = int32(1)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 468, 4)))
	v274 = m.T0[v273].(func(*base.Module, int32, int32, int32, int32) int32)(m, v263, v28, v268-v269, v269)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	v285 = v243
	v286 = v274 << (uint(int32(30)) % 32) >> (uint(int32(31)) % 32)
	goto L11
L57:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v301 != int32(1) {
		v322 = v299
		goto L4
	} else {
		goto L58
	}
L58:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 312, 4)))
	v308 = m.T0[v307].(func(*base.Module, int32) int64)(m, v305)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	return base.I32_wrap_i64(int64(base.Ui64(v308)>>(uint(base.I64_extend_i32_u(l2))%64))) & int32(1)
}
func F__ZL20update_log_file_sizeP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v6 = int32(27395174)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v11 = v7*int32(1048800) + int32(20053408)
	v12 = F___pthread_mutex_lock(m, v11)
	mBase = m.M
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v14 != v7 {
		v17 = v11
		for {
			v20 = F___pthread_mutex_unlock(m, v17)
			mBase = m.M
			v21 = int32(27395174)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			v26 = v22*int32(1048800) + int32(20053408)
			v27 = F___pthread_mutex_lock(m, v26)
			mBase = m.M
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			if v22 != v29 {
				v17 = v26
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004092, 0, 4))) = v5
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 4)))
	if base.Ui32(v40) < base.Ui32(v5) {
		v44 = F___pthread_mutex_unlock(m, v38+int32(1048704))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
		return
	} else {
		v48 = F_translog_buffer_next(m, int32(27395136), int32(27395144), int32(1))
		mBase = m.M
		v49 = m.ExcPending
		if v49 != 0 {
			return
		} else {
			v50 = int32(1048704)
			v51 = v38 + v50
			v52 = F___pthread_mutex_unlock(m, v51)
			mBase = m.M
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
			v57 = F___pthread_mutex_unlock(m, v54+v50)
			mBase = m.M
			v58 = F___pthread_mutex_lock(m, v51)
			mBase = m.M
			v59 = F_translog_buffer_flush(m, v38)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				v61 = F___pthread_mutex_unlock(m, v51)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
				return
			}
		}
	}
}
