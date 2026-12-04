package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL16append_json_pathP6StringPK14st_json_path_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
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
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v19 = F__ZN6String6appendEPKcm(m, l0, int32(8913481), int32(2))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v141
L2:
	;
	return int32(0)
L3:
	;
	if v19 != 0 {
		v141 = int32(1)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if int32(0) < v23 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v27 = int32(20)
	v31 = l0 + int32(4)
	v35 = v26 + v27
	goto L8
L6:
	;
	goto L7
L7:
	;
	v131 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 15, 1))) = uint8(v131)
	v136 = F__ZN6String6appendEPKcm(m, l0, v14+int32(15), int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L2
	} else {
		goto L34
	}
L8:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v45&int32(1) != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L7
L10:
	;
	v118 = v35 + int32(20)
	if base.Ui32(v118) <= base.Ui32(v26+v23*v27) {
		v35 = v118
		goto L8
	} else {
		goto L33
	}
L11:
	;
	v48 = int32(1)
	v51 = F__ZN6String6appendEPKcm(m, l0, int32(8863664), v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L2
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v91 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))) = uint8(v91)
	v93 = int32(1)
	v97 = F__ZN6String6appendEPKcm(m, l0, v14+int32(13), v93)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L2
	} else {
		goto L27
	}
L14:
	;
	if v51 != 0 {
		v141 = v48
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(8))), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(4))), 0, 4)))
	v59 = v55 - v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v61 = v59 + v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v62) <= base.Ui32(v61) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v64) <= base.Ui32(int32(4095)) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v61)), 0, 1))) = uint8(v79)
	if v58 == v55 {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	v70 = v64<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v70
	v72 = v70
	goto L21
L20:
	;
	v72 = v64
	goto L21
L21:
	;
	v74 = F__ZN13Binary_string11realloc_rawEm(m, v31, v72+v61)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	if v74 != 0 {
		v141 = v48
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L18
L24:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v88 + v59
	goto L10
L25:
	;
	if v59 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	base.MemoryCopy(m, v84+v85, v58, v59)
	goto L24
L27:
	;
	if v97 != 0 {
		v141 = v93
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v101 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(12))), 0, 4))))
	v102 = F__ZN13Binary_string16append_ulonglongEy(m, v31, v101)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L2
	} else {
		goto L29
	}
L29:
	;
	if v102 != 0 {
		v141 = v93
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v104 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v104)
	v109 = F__ZN6String6appendEPKcm(m, l0, v14+int32(14), int32(1))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	if v109 != 0 {
		v141 = v93
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L10
L33:
	;
	goto L9
L34:
	;
	v141 = v136
	goto L1
}
func F__ZL16cmp_quick_rangesPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
	if v6 != v8 {
		return base.B2i32(base.Ui64(v8) < base.Ui64(v6)) - base.B2i32(base.Ui64(v6) < base.Ui64(v8))
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		return base.B2i32(base.Ui32(v15) < base.Ui32(v14)) - base.B2i32(base.Ui32(v14) < base.Ui32(v15))
	}
}
func F__ZL16create_func_lastP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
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
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v70 int64
	_ = v70
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	v5 = int32(0)
	v7 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v9 == v5 {
		v83 = v5
		return v83
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
		v15 = F_alloc_root(m, v13, int32(344))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v15 == int32(0) {
				v83 = v5
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v30 = F__ZN4ItemC2EP3THD(m, v15, v29)
				mBase = m.M
				v31 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = v31
				v33 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = v33
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 1))) = uint8(v31)
				v37 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 8))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4))) = v28
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 84, 4))) = v30 + int32(88)
				v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))))
				v49 = v47 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))) = uint16(v49)
				v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16363304)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))) = uint16(v51)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 4))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4))) = v30 + int32(150)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 128, 4))) = v27
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 148, 2))) = uint16(v33)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 136, 8))) = int64(824633720832)
				v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16705840)
				v75 = v70 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(32))%64))) != 0 {
					v80 = int32(-1)
				} else {
					v80 = base.I32_wrap_i64(v75)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v80
				v83 = v30
			}
			return v83
		}
	}
}
func F__ZL16do_varstring2_mbPK10Copy_field(m *base.Module, l0 int32) {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 444, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = int32(2)
		v17 = v15 + v16
		v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
		v24 = base.I32_div_u_s(v20-v16, v23)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v13, v17, v17+v18, v24, v8+int32(4))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v17
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			if base.Ui32(v18) <= base.Ui32(v32-v17) {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v50 = v48 - v49
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v50)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v54 = v52 - v53
				if v54 != 0 {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					base.MemoryCopy(m, v55+int32(2), v17, v54)
				} else {
				}
				m.G0 = v8 + int32(16)
				return
			} else {
				v35 = m.G1
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(372))), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10364, 4)))
				if v39 < int32(2) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v50 = v48 - v49
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v50)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v54 = v52 - v53
					if v54 != 0 {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						base.MemoryCopy(m, v55+int32(2), v17, v54)
					} else {
					}
					m.G0 = v8 + int32(16)
					return
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v42, int32(1265), int32(0))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v50 = v48 - v49
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v50)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v54 = v52 - v53
						if v54 != 0 {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							base.MemoryCopy(m, v55+int32(2), v17, v54)
						} else {
						}
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZL16emb_store_resultP8st_mysql(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_mysql_store_result(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}
func F__ZL16end_of_statementP5trx_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))))
	switch int32(base.Ui32(v11)>>(uint(int32(5))%32)) & int32(3) {
	case 0:
		goto L3
	default:
		goto L4
	case 3:
		goto L2
	}
L1:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
	if v134 != 0 {
		goto L45
	} else {
		goto L46
	}
L2:
	;
	if v11&int32(96) == int32(64) {
		goto L36
	} else {
		goto L37
	}
L3:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1520, 8))) = v61
	v63 = int32(96)
	if v11&v63 == v63 {
		goto L1
	} else {
		goto L21
	}
L4:
	;
	if v11&int32(24) != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	v20 = l0 + int32(1756)
	if v18 == v20 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v23 = v18
	goto L7
L7:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	if v28 < int64(0) {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	goto L3
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v31 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v49 != v20 {
		v23 = v49
		goto L7
	} else {
		goto L20
	}
L11:
	;
	v35 = v31
	goto L14
L12:
	;
	goto L13
L13:
	;
	v40 = v23
	goto L17
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v38 != 0 {
		v35 = v38
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v49 = v35
	goto L10
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v40 != v46 {
		v40 = v45
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v49 = v45
	goto L10
L19:
	;
	goto L18
L20:
	;
	goto L8
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	v69 = l0 + int32(1756)
	if v67 == v69 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v72 = v67
	goto L23
L23:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 8))) = v77 & int64(9223372036854775807)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	if v81 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L1
L25:
	;
	if v99 != v69 {
		v72 = v99
		goto L23
	} else {
		goto L35
	}
L26:
	;
	v85 = v81
	goto L29
L27:
	;
	goto L28
L28:
	;
	v90 = v72
	goto L32
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v88 != 0 {
		v85 = v88
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v99 = v85
	goto L25
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v90 != v96 {
		v90 = v95
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v99 = v95
	goto L25
L34:
	;
	goto L33
L35:
	;
	goto L24
L36:
	;
	goto L39
L37:
	;
	v126 = int32(0)
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v126
	goto L1
L39:
	;
	v116 = F__ZN5trx_t21bulk_insert_apply_lowEv(m, l0)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v126 = v116
	goto L38
L41:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	return int32(0)
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
	v139 = F__ZN5trx_t8rollbackEPKy(m, l0, v9+int32(8))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	m.G0 = v9 + int32(16)
	return base.B2i32(v134 != int32(0))
L48:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1520, 8))) = int64(0)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))))
	v147 = int32(base.Ui32(v145) >> (uint(int32(5)) % 32))
	if v147&int32(1) != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v150 = int32(3)
	goto L51
L50:
	;
	v150 = int32(0)
	goto L51
L51:
	;
	v156 = v150&v147<<(uint(int32(5))%32) | v145&int32(159)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))) = uint8(v156)
	goto L47
}
func F__ZL16field_enumeratorPh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v2 + int32(1)
	return v2
}
func F__ZL16fil_crypt_threadv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v56 int32
	_ = v56
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v160 int64
	_ = v160
	var v161 int64
	_ = v161
	var v165 int64
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v436 int32
	_ = v436
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int64
	_ = v565
	var v568 int32
	_ = v568
	var v573 int64
	_ = v573
	var v577 int64
	_ = v577
	var v581 int64
	_ = v581
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int64
	_ = v681
	var v684 int32
	_ = v684
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v720 int64
	_ = v720
	var v723 int32
	_ = v723
	var v724 int64
	_ = v724
	var v726 int64
	_ = v726
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v836 int32
	_ = v836
	var v837 int64
	_ = v837
	var v841 int32
	_ = v841
	var v846 int32
	_ = v846
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v863 int64
	_ = v863
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v906 int32
	_ = v906
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v947 int32
	_ = v947
	var v954 int32
	_ = v954
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1012 int32
	_ = v1012
	var v1015 int32
	_ = v1015
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1032 int32
	_ = v1032
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1043 int32
	_ = v1043
	var v1049 int32
	_ = v1049
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1064 int32
	_ = v1064
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1108 int32
	_ = v1108
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1177 int32
	_ = v1177
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1235 int32
	_ = v1235
	var v1263 int32
	_ = v1263
	var v1272 int32
	_ = v1272
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1298 int32
	_ = v1298
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1326 int32
	_ = v1326
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1340 int32
	_ = v1340
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1395 int32
	_ = v1395
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1403 int32
	_ = v1403
	var v1406 int32
	_ = v1406
	var v1410 int32
	_ = v1410
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1436 int32
	_ = v1436
	var v1439 int32
	_ = v1439
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1459 int32
	_ = v1459
	var v1466 int32
	_ = v1466
	var v1489 int32
	_ = v1489
	var v1495 int32
	_ = v1495
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1510 int32
	_ = v1510
	var v1530 int32
	_ = v1530
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1550 int32
	_ = v1550
	var v1573 int32
	_ = v1573
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1590 int32
	_ = v1590
	var v1596 int32
	_ = v1596
	var v1598 int32
	_ = v1598
	var v1603 int64
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1607 int64
	_ = v1607
	var v1609 int64
	_ = v1609
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1625 int32
	_ = v1625
	var v1629 int64
	_ = v1629
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1656 int32
	_ = v1656
	var v1659 int32
	_ = v1659
	var v1663 int32
	_ = v1663
	var v1665 int32
	_ = v1665
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1681 int32
	_ = v1681
	var v1683 int32
	_ = v1683
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1690 int32
	_ = v1690
	var v1692 int32
	_ = v1692
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1703 int32
	_ = v1703
	var v1706 int32
	_ = v1706
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1716 int64
	_ = v1716
	var v1719 int32
	_ = v1719
	var v1743 int64
	_ = v1743
	var v1745 int64
	_ = v1745
	var v1750 int64
	_ = v1750
	var v1754 int64
	_ = v1754
	var v1760 int32
	_ = v1760
	var v1764 int32
	_ = v1764
	var v1766 int32
	_ = v1766
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1772 int32
	_ = v1772
	var v1774 int32
	_ = v1774
	var v1785 int32
	_ = v1785
	var v1793 int32
	_ = v1793
	var v1803 int32
	_ = v1803
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1826 int32
	_ = v1826
	var v1829 int32
	_ = v1829
	var v1833 int32
	_ = v1833
	var v1850 int32
	_ = v1850
	var v1853 int32
	_ = v1853
	var v1857 int32
	_ = v1857
	var v1859 int32
	_ = v1859
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1873 int32
	_ = v1873
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1878 int64
	_ = v1878
	var v1880 int32
	_ = v1880
	var v1884 int32
	_ = v1884
	var v1885 int32
	_ = v1885
	var v1886 int32
	_ = v1886
	var v1888 int32
	_ = v1888
	var v1890 int32
	_ = v1890
	var v1894 int32
	_ = v1894
	var v1900 int32
	_ = v1900
	var v1903 int32
	_ = v1903
	var v1906 int32
	_ = v1906
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1930 int32
	_ = v1930
	var v1933 int32
	_ = v1933
	var v1937 int32
	_ = v1937
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1961 int32
	_ = v1961
	var v1962 int32
	_ = v1962
	var v1963 int32
	_ = v1963
	var v1967 int32
	_ = v1967
	var v1970 int32
	_ = v1970
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v1978 int32
	_ = v1978
	var v1991 int32
	_ = v1991
	var v1995 int64
	_ = v1995
	var v1998 int32
	_ = v1998
	var v2000 int32
	_ = v2000
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2005 int32
	_ = v2005
	var v2007 int32
	_ = v2007
	var v2009 int32
	_ = v2009
	var v2014 int32
	_ = v2014
	var v2015 int32
	_ = v2015
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2022 int32
	_ = v2022
	var v2025 int32
	_ = v2025
	var v2027 int32
	_ = v2027
	var v2031 int32
	_ = v2031
	var v2034 int32
	_ = v2034
	var v2041 int32
	_ = v2041
	var v2042 int32
	_ = v2042
	var v2048 int32
	_ = v2048
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2054 int32
	_ = v2054
	var v2058 int32
	_ = v2058
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2072 int32
	_ = v2072
	var v2075 int32
	_ = v2075
	var v2076 int32
	_ = v2076
	var v2082 int32
	_ = v2082
	var v2083 int32
	_ = v2083
	var v2084 int32
	_ = v2084
	var v2087 int32
	_ = v2087
	var v2088 int64
	_ = v2088
	var v2089 int64
	_ = v2089
	var v2095 int64
	_ = v2095
	var v2097 int32
	_ = v2097
	var v2100 int32
	_ = v2100
	var v2101 int32
	_ = v2101
	var v2105 int32
	_ = v2105
	var v2106 int32
	_ = v2106
	var v2107 int32
	_ = v2107
	var v2110 int32
	_ = v2110
	var v2111 int64
	_ = v2111
	var v2112 int64
	_ = v2112
	var v2118 int64
	_ = v2118
	var v2119 int32
	_ = v2119
	var v2121 int32
	_ = v2121
	var v2124 int64
	_ = v2124
	var v2125 int64
	_ = v2125
	var v2128 int64
	_ = v2128
	var v2129 int64
	_ = v2129
	var v2131 int64
	_ = v2131
	var v2133 int32
	_ = v2133
	var v2134 int32
	_ = v2134
	var v2136 int64
	_ = v2136
	var v2137 int32
	_ = v2137
	var v2141 int32
	_ = v2141
	var v2143 int32
	_ = v2143
	var v2146 int32
	_ = v2146
	var v2151 int32
	_ = v2151
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2160 int64
	_ = v2160
	var v2163 int32
	_ = v2163
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2170 int64
	_ = v2170
	var v2174 int32
	_ = v2174
	var v2182 int32
	_ = v2182
	var v2186 int32
	_ = v2186
	var v2190 int32
	_ = v2190
	var v2192 int32
	_ = v2192
	var v2196 int32
	_ = v2196
	var v2200 int32
	_ = v2200
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2204 int32
	_ = v2204
	var v2207 int32
	_ = v2207
	var v2209 int32
	_ = v2209
	var v2211 int32
	_ = v2211
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2218 int32
	_ = v2218
	var v2221 int32
	_ = v2221
	var v2225 int32
	_ = v2225
	var v2235 int32
	_ = v2235
	var v2236 int32
	_ = v2236
	var v2237 int32
	_ = v2237
	var v2239 int32
	_ = v2239
	var v2240, v2240__h uint64
	_, _ = v2240, v2240__h
	var v2242, v2242__h uint64
	_, _ = v2242, v2242__h
	var v2243, v2243__h uint64
	_, _ = v2243, v2243__h
	var v2246 int32
	_ = v2246
	var v2247 int32
	_ = v2247
	var v2249 int32
	_ = v2249
	var v2250 int32
	_ = v2250
	var v2255 int32
	_ = v2255
	var v2256, v2256__h uint64
	_, _ = v2256, v2256__h
	var v2259 int32
	_ = v2259
	var v2262 int32
	_ = v2262
	var v2271 int32
	_ = v2271
	var v2273 int32
	_ = v2273
	var v2275 int64
	_ = v2275
	var v2279 int64
	_ = v2279
	var v2283 int64
	_ = v2283
	var v2285 int32
	_ = v2285
	var v2291 int32
	_ = v2291
	var v2292 int32
	_ = v2292
	var v2296 int32
	_ = v2296
	var v2299 int32
	_ = v2299
	var v2311 int32
	_ = v2311
	var v2313 int32
	_ = v2313
	var v2315 int32
	_ = v2315
	var v2317 int32
	_ = v2317
	var v2318 int32
	_ = v2318
	var v2320 int32
	_ = v2320
	var v2328 int32
	_ = v2328
	var v2331 int32
	_ = v2331
	var v2333 int32
	_ = v2333
	var v2334 int32
	_ = v2334
	var v2338 int32
	_ = v2338
	var v2347 int32
	_ = v2347
	var v2350 int32
	_ = v2350
	var v2351 int32
	_ = v2351
	var v2355 int32
	_ = v2355
	var v2357 int32
	_ = v2357
	var v2359 int32
	_ = v2359
	var v2364 int64
	_ = v2364
	var v2367 int64
	_ = v2367
	var v2370 int32
	_ = v2370
	var v2372 int32
	_ = v2372
	var v2378 int32
	_ = v2378
	var v2383 int32
	_ = v2383
	var v2386 int32
	_ = v2386
	var v2387 int32
	_ = v2387
	var v2390 int32
	_ = v2390
	var v2394 int32
	_ = v2394
	var v2406 int32
	_ = v2406
	var v2410 int64
	_ = v2410
	var v2411 int32
	_ = v2411
	var v2418 int32
	_ = v2418
	var v2419 int32
	_ = v2419
	var v2422 int32
	_ = v2422
	var v2425 int32
	_ = v2425
	var v2438 int32
	_ = v2438
	var v2443 int64
	_ = v2443
	var v2444 int32
	_ = v2444
	var v2447 int32
	_ = v2447
	var v2448 int32
	_ = v2448
	var v2451 int32
	_ = v2451
	var v2452 int32
	_ = v2452
	var v2453 int32
	_ = v2453
	var v2455 int32
	_ = v2455
	var v2461 int32
	_ = v2461
	var v2467 int32
	_ = v2467
	var v2468 int32
	_ = v2468
	var v2472 int32
	_ = v2472
	var v2473 int32
	_ = v2473
	var v2476 int32
	_ = v2476
	var v2478 int32
	_ = v2478
	var v2484 int32
	_ = v2484
	var v2488 int32
	_ = v2488
	var v2489 int64
	_ = v2489
	var v2491 int64
	_ = v2491
	var v2493 int64
	_ = v2493
	var v2496 int64
	_ = v2496
	var v2498 int64
	_ = v2498
	var v2500 int64
	_ = v2500
	var v2502 int64
	_ = v2502
	var v2523 int64
	_ = v2523
	var v2524 int64
	_ = v2524
	var v2527 int64
	_ = v2527
	var v2533 int32
	_ = v2533
	var v2539 int32
	_ = v2539
	var v2541 int32
	_ = v2541
	var v2543 int64
	_ = v2543
	var v2556 int32
	_ = v2556
	var v2560 int32
	_ = v2560
	var v2561 int32
	_ = v2561
	var v2562 int32
	_ = v2562
	var v2565 int32
	_ = v2565
	var v2566 int64
	_ = v2566
	var v2567 int64
	_ = v2567
	var v2574 int64
	_ = v2574
	var v2581 int64
	_ = v2581
	var v2582 int64
	_ = v2582
	var v2583 int64
	_ = v2583
	var v2587 int64
	_ = v2587
	var v2590 int32
	_ = v2590
	var v2593 int32
	_ = v2593
	var v2595 int32
	_ = v2595
	var v2605 int32
	_ = v2605
	var v2606 int64
	_ = v2606
	var v2610 int32
	_ = v2610
	var v2615 int32
	_ = v2615
	var v2617 int32
	_ = v2617
	var v2627 int32
	_ = v2627
	var v2650 int32
	_ = v2650
	var v2651 int32
	_ = v2651
	var v2652 int32
	_ = v2652
	var v2675 int32
	_ = v2675
	var v2677 int32
	_ = v2677
	var v2678 int32
	_ = v2678
	var v2680 int32
	_ = v2680
	var v2681 int32
	_ = v2681
	var v2682 int32
	_ = v2682
	var v2684 int32
	_ = v2684
	var v2707 int32
	_ = v2707
	var v2708 int32
	_ = v2708
	var v2709 int32
	_ = v2709
	var v2710 int32
	_ = v2710
	var v2714 int64
	_ = v2714
	var v2719 int32
	_ = v2719
	var v2723 int64
	_ = v2723
	var v2724 int32
	_ = v2724
	var v2727 int32
	_ = v2727
	var v2728 int32
	_ = v2728
	var v2731 int32
	_ = v2731
	var v2735 int32
	_ = v2735
	var v2737 int32
	_ = v2737
	var v2739 int32
	_ = v2739
	var v2740 int32
	_ = v2740
	var v2742 int32
	_ = v2742
	var v2744 int32
	_ = v2744
	var v2745 int32
	_ = v2745
	var v2748 int32
	_ = v2748
	var v2750 int32
	_ = v2750
	var v2754 int32
	_ = v2754
	var v2756 int32
	_ = v2756
	var v2760 int32
	_ = v2760
	var v2761 int32
	_ = v2761
	var v2763 int32
	_ = v2763
	var v2766 int32
	_ = v2766
	var v2770 int32
	_ = v2770
	var v2781 int32
	_ = v2781
	var v2783 int32
	_ = v2783
	var v2787 int32
	_ = v2787
	var v2790 int32
	_ = v2790
	var v2798 int32
	_ = v2798
	var v2799 int32
	_ = v2799
	var v2800 int32
	_ = v2800
	var v2802 int32
	_ = v2802
	var v2803, v2803__h uint64
	_, _ = v2803, v2803__h
	var v2805, v2805__h uint64
	_, _ = v2805, v2805__h
	var v2806, v2806__h uint64
	_, _ = v2806, v2806__h
	var v2809 int32
	_ = v2809
	var v2810 int32
	_ = v2810
	var v2812 int32
	_ = v2812
	var v2813 int32
	_ = v2813
	var v2818 int32
	_ = v2818
	var v2819, v2819__h uint64
	_, _ = v2819, v2819__h
	var v2822 int32
	_ = v2822
	var v2825 int32
	_ = v2825
	var v2830 int32
	_ = v2830
	var v2836 int32
	_ = v2836
	var v2855 int32
	_ = v2855
	var v2878 int32
	_ = v2878
	var v2884 int32
	_ = v2884
	var v2908 int32
	_ = v2908
	var v2920 int32
	_ = v2920
	var v2921 int32
	_ = v2921
	var v2932 int32
	_ = v2932
	var v2933 int32
	_ = v2933
	var v2935 int32
	_ = v2935
	var v2940 int32
	_ = v2940
	var v2942 int32
	_ = v2942
	var v2946 int32
	_ = v2946
	var v2947 int32
	_ = v2947
	var v2949 int32
	_ = v2949
	var v2952 int32
	_ = v2952
	var v2956 int32
	_ = v2956
	var v2966 int32
	_ = v2966
	var v2967 int32
	_ = v2967
	var v2968 int32
	_ = v2968
	var v2970 int32
	_ = v2970
	var v2971, v2971__h uint64
	_, _ = v2971, v2971__h
	var v2973, v2973__h uint64
	_, _ = v2973, v2973__h
	var v2974, v2974__h uint64
	_, _ = v2974, v2974__h
	var v2977 int32
	_ = v2977
	var v2978 int32
	_ = v2978
	var v2980 int32
	_ = v2980
	var v2981 int32
	_ = v2981
	var v2986 int32
	_ = v2986
	var v2987, v2987__h uint64
	_, _ = v2987, v2987__h
	var v2990 int32
	_ = v2990
	var v2992 int32
	_ = v2992
	var v2995 int32
	_ = v2995
	var v3023 int32
	_ = v3023
	var v3024 int32
	_ = v3024
	var v3047 int32
	_ = v3047
	var v3072 int32
	_ = v3072
	var v3075 int32
	_ = v3075
	var v3079 int32
	_ = v3079
	var v3100 int32
	_ = v3100
	var v3102 int32
	_ = v3102
	var v3103 int32
	_ = v3103
	var v3105 int32
	_ = v3105
	var v3108 int32
	_ = v3108
	var v3110 int32
	_ = v3110
	var v3114 int32
	_ = v3114
	var v3115 int32
	_ = v3115
	var v3117 int32
	_ = v3117
	var v3120 int32
	_ = v3120
	var v3124 int32
	_ = v3124
	var v3135 int32
	_ = v3135
	var v3136 int32
	_ = v3136
	var v3138 int32
	_ = v3138
	var v3140 int32
	_ = v3140
	var v3141 int32
	_ = v3141
	var v3146 int32
	_ = v3146
	var v3151 int32
	_ = v3151
	var v3154 int32
	_ = v3154
	var v3156 int32
	_ = v3156
	var v3157 int32
	_ = v3157
	var v3159 int32
	_ = v3159
	var v3161 int32
	_ = v3161
	var v3166 int32
	_ = v3166
	var v3168 int32
	_ = v3168
	v23 = m.G0
	v25 = v23 - int32(832)
	m.G0 = v25
	v27 = F_my_thread_init(m)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v30 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v31 = int32(27589032)
	v33 = int32(0)
	v34 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v31, int32(0), 4)))))
	v35 = int32(1)
	v36 = v34 + v35
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v31, int32(0), 4))), uint32(v36))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 2))) = uint16(v35)
	v41 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 8))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 8))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4))) = int32(18741656)
	v51, v51__h = 0x0, 0x14
	base.Simd_p_v128_store(m, v25, int32(20), v51, v51__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v34
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589300, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v56
	v58, v58__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v25, int32(72), v58, v58__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4))) = v33
	v63 = int32(27589252)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589252, 0, 4)))
	if v65 == v33 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v90 != 0 {
		v3079 = v25
		goto L13
	} else {
		goto L14
	}
L4:
	;
	v69 = F___private_cond_signal(m, v63, int32(-1))
	mBase = m.M
	goto L3
L5:
	;
	goto L6
L6:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589252, 12, 4)))
	if v70 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v72 = int32(27589260)
	goto L10
L8:
	;
	goto L9
L9:
	;
	goto L3
L10:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589260, 0, 4)))
	v79 = base.AtomicRmwCmpxchg32(m, v72, int32(0), v75, v75+int32(1))
	if v75 != v79 {
		goto L10
	} else {
		goto L12
	}
L11:
	;
	F___wasilibc_futex_wake_wasix(m, v72, int32(2147483647))
	mBase = m.M
	goto L9
L12:
	;
	goto L11
L13:
	;
	v3100 = int32(27589032)
	v3102 = int32(0)
	v3103 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3100, int32(0), 4)))))
	v3105 = v3103 - int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3100, int32(0), 4))), uint32(v3105))
	v3108 = int32(27589252)
	v3110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589252, 0, 4)))
	if v3110 == v3102 {
		goto L776
	} else {
		goto L777
	}
L14:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if base.Ui32(v92) <= base.Ui32(v34) {
		v3079 = v25
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v100 = v25
	v103 = int32(1)
	v110 = int32(0)
	v116 = v25 + int32(72)
	v117 = v25 + int32(132)
	goto L17
L16:
	;
	if v3047 != 0 {
		goto L772
	} else {
		goto L773
	}
L17:
	;
	if v110&int32(1) != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589300, 0, 4)))
	v198 = v197
	v199 = v100
	v215 = v116
	v216 = v117
	goto L38
L20:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v124 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if base.Ui32(v127) <= base.Ui32(v125) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L24
L23:
	;
	goto L19
L24:
	;
	if v103&int32(1) != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L23
L27:
	;
	v134 = m.G0
	v135 = int32(16)
	v136 = v134 - v135
	m.G0 = v136
	v139 = F___clock_gettime(m, int32(0), v136)
	mBase = m.M
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8)))
	v141 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))))
	m.G0 = v136 + v135
	v148 = base.I64_div_u_s(v141, int64(1000))
	goto L30
L28:
	;
	goto L29
L29:
	;
	v184 = F___pthread_cond_timedwait(m, int32(27589076), int32(27589048), int32(0))
	mBase = m.M
	goto L37
L30:
	;
	v152 = int64(60000000000)
	v154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 9, 1))))
	v155 = int64(5000000000) << (uint(v154) % 64)
	if base.Ui64(v152) <= base.Ui64(v155) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v158 = v152
	goto L33
L32:
	;
	v158 = v155
	goto L33
L33:
	;
	v159 = (v140*int64(1000000)+v148)*int64(1000) + v158
	v160 = int64(1000000000)
	v161 = base.I64_div_u_s(v159, v160)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 112, 8))) = v161
	v165 = v159 - v161*v160
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 120, 4))) = uint32(v165)
	v171 = F___pthread_cond_timedwait(m, int32(27589076), int32(27589048), v100+int32(112))
	mBase = m.M
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 9, 1))))
	if v171 == int32(73) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v179 = v172 + base.B2i32(base.Ui32(v172) < base.Ui32(int32(5)))
	goto L36
L35:
	;
	v179 = int32(0)
	goto L36
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 9, 1))) = uint8(v179)
	goto L23
L37:
	;
	goto L25
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4))) = v198
	v221 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 1))) = uint8(v221)
	v224 = int32(0)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	v229 = v221
	v230 = v199
	v237 = v224
	v239 = v224
	v240 = v224
	v241 = v226
	v246 = v215
	v247 = v216
	goto L40
L39:
	;
	goto L18
L40:
	;
	if v229&int32(1) != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L39
L42:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v279 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L43:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 1))) = uint8(v253)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	if v255 == int32(18741656) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v276 = v275
	goto L42
L46:
	;
	v273 = int32(18741656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4))) = v273
	v276 = v273
	goto L42
L47:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	if v259 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v263 = v259 + int32(16)
	goto L50
L49:
	;
	v263 = int32(0)
	goto L50
L50:
	;
	if v255 == v263 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	if v255 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v268 = v255 - int32(16)
	goto L54
L53:
	;
	v268 = int32(0)
	goto L54
L54:
	;
	v271 = base.AtomicRmwSub32(m, v268, int32(92), int32(1))
	goto L46
L55:
	;
	v290 = m.G0
	goto L61
L56:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if base.Ui32(v282) < base.Ui32(v284) {
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if v276 == int32(18741656) {
		v3079 = v230
		goto L13
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	v3047 = v276
	goto L16
L61:
	;
	v292 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	if v294 != 0 {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4))) = v416
	v466 = v416
	v474 = v237
	v476 = v239
	v477 = v240
	v478 = v241
	goto L105
L63:
	;
	m.ExcPending = 0
	m.G0 = v290
	F__ZSt9terminatev(m)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L1
	} else {
		goto L104
	}
L64:
	;
	v436 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L62
L65:
	;
	v310 = int32(18741656)
	if v310 != v276 {
		goto L77
	} else {
		goto L78
	}
L66:
	;
	v297 = base.AtomicLoad32_8u(m, int32(27589040), int32(0))
	if v297 != 0 {
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	if v276 != int32(18741656) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L68
L70:
	;
	v303 = v276 - int32(16)
	goto L72
L71:
	;
	v303 = int32(0)
	goto L72
L72:
	;
	v304 = F__ZN12fil_system_t20default_encrypt_nextEP11fil_space_tbb(m, v303, v240&int32(1))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L63
	} else {
		goto L73
	}
L73:
	;
	if v304 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v309 = v304 + int32(16)
	goto L76
L75:
	;
	v309 = int32(18741656)
	goto L76
L76:
	;
	v416 = v309
	goto L64
L77:
	;
	if v276 != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	if v319 == int32(18741656) {
		v416 = v310
		goto L64
	} else {
		goto L83
	}
L80:
	;
	v315 = v276 - int32(16)
	goto L82
L81:
	;
	v315 = int32(0)
	goto L82
L82:
	;
	v318 = base.AtomicRmwSub32(m, v315, int32(92), int32(1))
	goto L79
L83:
	;
	v324 = v319
	goto L84
L84:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 16, 4)))
	if v344 == int32(-2) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v416 = v310
	goto L64
L86:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	if v410 != int32(18741656) {
		v324 = v410
		goto L84
	} else {
		goto L103
	}
L87:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 122, 1))))
	if v347 != 0 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v349 = v324 - int32(16)
	if v324 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v351 = v349
	goto L91
L90:
	;
	v351 = int32(0)
	goto L91
L91:
	;
	v353 = int32(0)
	goto L92
L92:
	;
	v378 = base.AtomicRmwCmpxchg32(m, v351, int32(92), v353, v353+int32(1))
	if v353 != v378 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v353) {
		goto L98
	} else {
		goto L99
	}
L94:
	;
	if base.Ui32(v378) < base.Ui32(int32(1073741824)) {
		v353 = v378
		goto L92
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	goto L93
L97:
	;
	goto L86
L98:
	;
	v384 = F__ZN11fil_space_t16prepare_acquiredEv(m, v349)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L63
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v416 = v324
	goto L64
L101:
	;
	if v384 == int32(0) {
		goto L86
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	goto L85
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	goto L108
L106:
	;
	goto L41
L107:
	;
	goto L106
L108:
	;
	if v466 == int32(18741656) {
		v1272 = v474
		v1274 = v476
		v1275 = v477
		v1276 = v478
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v3024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v466 = v3024
	v474 = v1073
	v476 = v1075
	v477 = v1076
	v478 = v1077
	goto L105
L110:
	;
	m.ExcPending = 0
	m.G0 = v230
	F__ZSt9terminatev(m)
	mBase = m.M
	v3023 = m.ExcPending
	if v3023 != 0 {
		goto L1
	} else {
		goto L771
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4))) = v1214
	v2995 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	goto L109
L112:
	;
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589300, 0, 4)))
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 12, 4)))
	if v1287 != v1288 {
		v198 = v1287
		v199 = v230
		v215 = v246
		v216 = v247
		goto L38
	} else {
		goto L302
	}
L113:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	if v496 != 0 {
		goto L120
	} else {
		goto L121
	}
L114:
	;
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	goto L258
L115:
	;
	if v947 == int32(-1) {
		v1073 = v474
		v1075 = v476
		v1076 = v954
		v1077 = v478
		goto L114
	} else {
		goto L218
	}
L116:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 116, 4)))
	if v917 == int32(0) {
		v1073 = v474
		v1075 = v476
		v1076 = v906
		v1077 = v478
		goto L114
	} else {
		goto L212
	}
L117:
	;
	v894 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v906 = int32(0)
	goto L116
L118:
	;
	F__ZN5mtr_tD2Ev(m, v630)
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L110
	} else {
		goto L211
	}
L119:
	;
	goto L200
L120:
	;
	v500 = v496 + int32(16)
	goto L122
L121:
	;
	v500 = int32(0)
	goto L122
L122:
	;
	if v500 != v466 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	if v493 != 0 {
		v3047 = v466
		goto L16
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	if v493 != 0 {
		v3079 = v230
		goto L13
	} else {
		goto L198
	}
L126:
	;
	if base.Ui32(v491) <= base.Ui32(v494) {
		v3047 = v466
		goto L16
	} else {
		goto L127
	}
L127:
	;
	v504 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 116, 4)))
	if v506 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v521 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 116, 4)))
	if v522 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L129:
	;
	F__ZL25fil_crypt_read_crypt_dataP11fil_space_t(m, v505-int32(16))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L110
	} else {
		goto L132
	}
L130:
	;
	v517 = v506
	v518 = v505
	goto L131
L131:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 128, 4)))
	v943 = v517
	v945 = v518
	v947 = v519
	v954 = v477
	goto L115
L132:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 116, 4)))
	if v514 == int32(0) {
		goto L128
	} else {
		goto L133
	}
L133:
	;
	v517 = v514
	v518 = v513
	goto L131
L134:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
	if v526 == int32(0) {
		goto L117
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589332, 0, 1))))
	if v522 != 0 {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	goto L136
L138:
	;
	v541 = F___wrap_calloc(m, int32(1), int32(176))
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L110
	} else {
		goto L143
	}
L139:
	;
	v538 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v906 = v530
	goto L116
L140:
	;
	if v530&int32(1) != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v534 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v513, int32(76), 4)))))
	if base.Ui32(v534) < base.Ui32(int32(1073741824)) {
		goto L138
	} else {
		goto L142
	}
L142:
	;
	goto L139
L143:
	;
	if v541 == int32(0) {
		goto L117
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 80, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 96, 4))) = int32(0)
	v550 = F_my_random_bytes(m, v541, int32(16))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L110
	} else {
		goto L145
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 124, 4))) = int32(0)
	v555 = v541 + int32(100)
	v560 = m.G0
	v562 = v560 - int32(32)
	v564 = v562 + int32(16)
	v565 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 8))) = v565
	v568 = v562 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 8))) = v565
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 8, 8))) = v565
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 8))) = v573
	v577 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541+int32(108))), 0, 8))) = v577
	v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541+int32(116))), 0, 8))) = v581
	goto L148
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 88, 4))) = int32(12465)
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
	if v589 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	goto L149
L149:
	;
	goto L146
L150:
	;
	v624 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589332, 0, 1))) = uint8(v624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 128, 4))) = v622
	v628 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v630 = v230 + int32(112)
	v631 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 688, 4))) = v631
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 160, 4))) = v631
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 12, 4))) = v631
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4))) = v230 + int32(144)
	v646 = v230 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 176, 4))) = v646
	v649 = v230 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 164, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 172, 4))) = v646
	goto L161
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 84, 4))) = int32(0)
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 92, 4)))
	v622 = v594
	goto L150
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 84, 4))) = int32(1)
	v597 = int32(-1)
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 128, 4)))
	if v598 != v597 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 80, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
	v604 = m.T0[v603].(func(*base.Module, int32) int32)(m, v601)
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L110
	} else {
		goto L157
	}
L155:
	;
	v620 = v597
	goto L156
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 92, 4))) = v620
	v622 = v620
	goto L150
L157:
	;
	v608 = base.AtomicLoad32_8u(m, int32(27589040), int32(0))
	if v608 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v619 = base.AtomicRmwAdd32(m, int32(27711616), int32(0), int32(1))
	v620 = v604
	goto L156
L159:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	if base.Ui32(v604) <= base.Ui32(v610) {
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v613 = int32(1)
	base.AtomicStore32_8(m, int32(27589040), int32(0), v613)
	goto L158
L161:
	;
	goto L162
L162:
	;
	v653 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 688, 4))) = v653
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 160, 4))) = v653
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 4, 2))) = uint16(v653)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v653
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 16, 4))) = v653
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 712, 4))) = v653
	v670 = v230 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 176, 4))) = v670
	v673 = v230 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4))) = v673
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 164, 4))) = v673
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 172, 4))) = v670
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 6, 1))))
	v679 = v677 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 6, 1))) = uint8(v679)
	goto L165
L164:
	;
	v836 = int32(m.ExcTag)
	v837 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v230
	F__ZN5mtr_tD2Ev(m, v630)
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L110
	} else {
		goto L197
	}
L165:
	;
	v681 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 16, 4))))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 176, 4)))
	if v684&int32(16) != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	goto L168
L167:
	;
	goto L169
L168:
	;
	v699 = int32(0)
	v702 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v681<<(uint(int64(32))%64), int32(2), v699, int32(16), v630, v699)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L164
	} else {
		goto L173
	}
L169:
	;
	goto L171
L171:
	;
	goto L168
L172:
	;
	F__ZN5mtr_t6commitEv(m, v630)
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L164
	} else {
		goto L196
	}
L173:
	;
	if v702 == int32(0) {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v706 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 92, 4))) = v706
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 84, 4))) = int32(1)
	v713 = m.G0
	v715 = v713 - int32(16)
	m.G0 = v715
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 8, 8))) = int64(0)
	v720 = int64(1000000000)
	v723 = F___wasi_clock_time_get(m, v706, v720, v715+int32(8))
	mBase = m.M
	v724 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 8, 8)))
	v726 = base.I64_div_u_s(v724, v720)
	goto L177
L175:
	;
	v731 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 160, 1))) = uint8(v731)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 136, 8))) = v726
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 144, 4))) = v731
	v737 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v739 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v513, int32(76), 4)))))
	v741 = base.B2i32(base.Ui32(int32(1073741823)) < base.Ui32(v739))
	if v741 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	m.G0 = v715 + int32(16)
	goto L175
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 116, 4))) = v541
	goto L181
L180:
	;
	goto L181
L181:
	;
	v746 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	if base.Ui32(int32(1073741823)) < base.Ui32(v739) {
		goto L172
	} else {
		goto L182
	}
L182:
	;
	v748 = v513 - int32(16)
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 16, 4)))
	if v749 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 128, 4))) = v748
	goto L185
L184:
	;
	goto L185
L185:
	;
	F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t(m, v541, v702, v630)
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L164
	} else {
		goto L186
	}
L186:
	;
	F__ZN5mtr_t6commitEv(m, v630)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L164
	} else {
		goto L187
	}
L187:
	;
	goto L188
L188:
	;
	v778 = F__Z20buf_flush_list_spaceP11fil_space_tPm(m, v748, int32(0))
	mBase = m.M
	v779 = m.ExcPending
	if v779 != 0 {
		goto L164
	} else {
		goto L190
	}
L189:
	;
	v781 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v782 = F___pthread_mutex_lock(m, v555)
	mBase = m.M
	v783 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 84, 4))) = v783
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 144, 4)))
	if v785 != v783 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	if v778 != 0 {
		goto L188
	} else {
		goto L191
	}
L191:
	;
	goto L189
L192:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820467), int32(8702263), int32(1021))
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L164
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	v793 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 160, 1))) = uint8(v793)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 144, 4))) = v793
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589332, 0, 1))) = uint8(v793)
	v801 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v802 = F___pthread_mutex_unlock(m, v555)
	mBase = m.M
	goto L118
L195:
	;
	goto L107
L196:
	;
	v807 = int32(27589048)
	v808 = F___pthread_mutex_lock(m, v807)
	mBase = m.M
	v810 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589332, 0, 1))) = uint8(v810)
	v813 = F___pthread_mutex_unlock(m, v807)
	mBase = m.M
	goto L119
L197:
	;
	{
		m.ExcTag = uint32(v836)
		m.ExcVals[0] = uint64(v837)
		m.ExcPending = 1
	}
	goto L110
L198:
	;
	if base.Ui32(v491) <= base.Ui32(v494) {
		v3079 = v230
		goto L13
	} else {
		goto L199
	}
L199:
	;
	v1272 = v474
	v1274 = v476
	v1275 = v477
	v1276 = v478
	goto L112
L200:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	goto L204
L201:
	;
	if v541 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L203:
	;
	goto L201
L204:
	;
	goto L206
L206:
	;
	goto L203
L207:
	;
	goto L118
L208:
	;
	F_dlfree(m, v541)
	mBase = m.M
	goto L207
L209:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v856 == int32(0) {
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v860 = F_malloc_usable_size(m, v541)
	mBase = m.M
	v863 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v860))
	goto L208
L211:
	;
	v906 = int32(0)
	goto L116
L212:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 128, 4)))
	if v920 == int32(-1) {
		v1073 = v474
		v1075 = v476
		v1076 = v906
		v1077 = v478
		goto L114
	} else {
		goto L213
	}
L213:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 80, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
	v926 = m.T0[v925].(func(*base.Module, int32) int32)(m, v923)
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L110
	} else {
		goto L214
	}
L214:
	;
	v930 = base.AtomicLoad32_8u(m, int32(27589040), int32(0))
	if v930 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v941 = base.AtomicRmwAdd32(m, int32(27711616), int32(0), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 128, 4))) = v926
	v943 = v917
	v945 = v513
	v947 = v926
	v954 = v906
	goto L115
L216:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	if base.Ui32(v926) <= base.Ui32(v932) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v935 = int32(1)
	base.AtomicStore32_8(m, int32(27589040), int32(0), v935)
	goto L215
L218:
	;
	v968 = v943 + int32(100)
	v969 = F___pthread_mutex_lock(m, v968)
	mBase = m.M
	v970 = int32(0)
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 160, 1))))
	if v971 != 0 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	v1059 = F___pthread_mutex_unlock(m, v968)
	mBase = m.M
	if v1054 == int32(0) {
		v1073 = v1055
		v1075 = v1056
		v1076 = v1057
		v1077 = v1058
		goto L114
	} else {
		goto L257
	}
L220:
	;
	v1054 = v970
	v1055 = v474
	v1056 = v476
	v1057 = int32(1)
	v1058 = v478
	goto L219
L221:
	;
	goto L222
L222:
	;
	v974 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v945, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v974) {
		v1054 = v970
		v1055 = v474
		v1056 = v476
		v1057 = v954
		v1058 = v478
		goto L219
	} else {
		goto L223
	}
L223:
	;
	v977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 161, 1))))
	if v977 != 0 {
		v1054 = v970
		v1055 = v474
		v1056 = v476
		v1057 = v954
		v1058 = v478
		goto L219
	} else {
		goto L224
	}
L224:
	;
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 96, 4)))
	if v978 == int32(2) {
		v1054 = v970
		v1055 = v474
		v1056 = v476
		v1057 = v954
		v1058 = v478
		goto L219
	} else {
		goto L225
	}
L225:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 80, 4)))
	if v981 == v476 {
		v1023 = v474
		v1024 = v476
		v1025 = v478
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 92, 4)))
	if v1026 == int32(-1) {
		v1054 = v970
		v1055 = v1023
		v1056 = v1024
		v1057 = v954
		v1058 = v1025
		goto L219
	} else {
		goto L243
	}
L227:
	;
	v983 = int32(0)
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
	if v985 == v983 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v1023 = v983
	v1024 = v981
	v1025 = int32(0)
	goto L226
L229:
	;
	goto L230
L230:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 128, 4)))
	if v989 == int32(-1) {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	v1023 = v1021
	v1024 = v981
	v1025 = v1022
	goto L226
L232:
	;
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	v1021 = int32(-1)
	v1022 = v993
	goto L231
L233:
	;
	goto L234
L234:
	;
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
	v997 = m.T0[v996].(func(*base.Module, int32) int32)(m, v981)
	mBase = m.M
	v998 = m.ExcPending
	if v998 != 0 {
		goto L110
	} else {
		goto L235
	}
L235:
	;
	v1001 = base.AtomicLoad32_8u(m, int32(27589040), int32(0))
	if v1001 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1012 = base.AtomicRmwAdd32(m, int32(27711616), int32(0), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 128, 4))) = v997
	if v997 != 0 {
		goto L239
	} else {
		goto L240
	}
L237:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	if base.Ui32(v997) <= base.Ui32(v1003) {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v1006 = int32(1)
	base.AtomicStore32_8(m, int32(27589040), int32(0), v1006)
	goto L236
L239:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	v1021 = v997
	v1022 = v1015
	goto L231
L240:
	;
	goto L241
L241:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8789994), int32(8702263), int32(855))
	mBase = m.M
	v1020 = m.ExcPending
	if v1020 != 0 {
		goto L110
	} else {
		goto L242
	}
L242:
	;
	goto L107
L243:
	;
	if v1023 == int32(0) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 96, 4)))
	if v1023 != 0 {
		goto L247
	} else {
		goto L248
	}
L245:
	;
	if v1026 != 0 {
		goto L244
	} else {
		goto L246
	}
L246:
	;
	v1054 = int32(1)
	v1055 = v1023
	v1056 = v1024
	v1057 = v954
	v1058 = v1025
	goto L219
L247:
	;
	if v1032 != 0 {
		goto L250
	} else {
		goto L251
	}
L248:
	;
	if v1026 == int32(0) {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v1035 = int32(0)
	v1054 = base.B2i32(v1032 == v1035)
	v1055 = v1035
	v1056 = v1024
	v1057 = v954
	v1058 = v1025
	goto L219
L250:
	;
	if v1025 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L251:
	;
	v1038 = int32(1)
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 84, 4)))
	if v1039 != v1038 {
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
	if v1043 == int32(0) {
		v1054 = v1038
		v1055 = v1023
		v1056 = v1024
		v1057 = v954
		v1058 = v1025
		goto L219
	} else {
		goto L253
	}
L253:
	;
	goto L250
L254:
	;
	v1049 = int32(0)
	v1054 = v1049
	v1055 = v1023
	v1056 = v1024
	v1057 = v954
	v1058 = v1049
	goto L219
L255:
	;
	goto L256
L256:
	;
	v1054 = base.B2i32(base.Ui32(v1026+v1025) < base.Ui32(v1023))
	v1055 = v1023
	v1056 = v1024
	v1057 = v954
	v1058 = v1025
	goto L219
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 24, 4))) = v1055
	v1064 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v1272 = v1055
	v1274 = v1056
	v1275 = v1057
	v1276 = v1058
	goto L112
L258:
	;
	v1089 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589036, 0, 4)))
	if v1091 != 0 {
		goto L263
	} else {
		goto L264
	}
L260:
	;
	m.ExcPending = 0
	m.G0 = v230
	F__ZSt9terminatev(m)
	mBase = m.M
	v1263 = m.ExcPending
	if v1263 != 0 {
		goto L110
	} else {
		goto L301
	}
L261:
	;
	v1235 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L111
L262:
	;
	if v1087 != int32(18741656) {
		goto L274
	} else {
		goto L275
	}
L263:
	;
	v1094 = base.AtomicLoad32_8u(m, int32(27589040), int32(0))
	if v1094 != 0 {
		goto L262
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	if v1087 != int32(18741656) {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	goto L265
L267:
	;
	v1100 = v1087 - int32(16)
	goto L269
L268:
	;
	v1100 = int32(0)
	goto L269
L269:
	;
	v1103 = F__ZN12fil_system_t20default_encrypt_nextEP11fil_space_tbb(m, v1100, v1076&int32(1))
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L260
	} else {
		goto L270
	}
L270:
	;
	if v1103 != 0 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1108 = v1103 + int32(16)
	goto L273
L272:
	;
	v1108 = int32(18741656)
	goto L273
L273:
	;
	v1214 = v1108
	goto L261
L274:
	;
	if v1087 != 0 {
		goto L277
	} else {
		goto L278
	}
L275:
	;
	goto L276
L276:
	;
	v1118 = int32(18741656)
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	if v1118 == v1119 {
		v1214 = v1118
		goto L261
	} else {
		goto L280
	}
L277:
	;
	v1114 = v1087 - int32(16)
	goto L279
L278:
	;
	v1114 = int32(0)
	goto L279
L279:
	;
	v1117 = base.AtomicRmwSub32(m, v1114, int32(92), int32(1))
	goto L276
L280:
	;
	v1124 = v1119
	goto L281
L281:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 16, 4)))
	if v1143 == int32(-2) {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	v1214 = v1210
	goto L261
L283:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 4)))
	v1210 = int32(18741656)
	if v1209 != v1210 {
		v1124 = v1209
		goto L281
	} else {
		goto L300
	}
L284:
	;
	v1146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 122, 1))))
	if v1146 != 0 {
		goto L283
	} else {
		goto L285
	}
L285:
	;
	v1148 = v1124 - int32(16)
	if v1124 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1150 = v1148
	goto L288
L287:
	;
	v1150 = int32(0)
	goto L288
L288:
	;
	v1152 = int32(0)
	goto L289
L289:
	;
	v1177 = base.AtomicRmwCmpxchg32(m, v1150, int32(92), v1152, v1152+int32(1))
	if v1152 != v1177 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v1152) {
		goto L295
	} else {
		goto L296
	}
L291:
	;
	if base.Ui32(v1177) < base.Ui32(int32(1073741824)) {
		v1152 = v1177
		goto L289
	} else {
		goto L294
	}
L292:
	;
	goto L293
L293:
	;
	goto L290
L294:
	;
	goto L283
L295:
	;
	v1183 = F__ZN11fil_space_t16prepare_acquiredEv(m, v1148)
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L260
	} else {
		goto L298
	}
L296:
	;
	goto L297
L297:
	;
	v1214 = v1124
	goto L261
L298:
	;
	if v1183 == int32(0) {
		goto L283
	} else {
		goto L299
	}
L299:
	;
	goto L297
L300:
	;
	goto L282
L301:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L302:
	;
	v1290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v1292 = base.B2i32(v1290 == int32(18741656))
	if v1290 == int32(18741656) {
		v100 = v230
		v103 = v1292
		v110 = v1275
		v116 = v246
		v117 = v247
		goto L17
	} else {
		goto L303
	}
L303:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	if v1294 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1298 = v1294 + int32(16)
	goto L306
L305:
	;
	v1298 = int32(0)
	goto L306
L306:
	;
	if v1290 == v1298 {
		v100 = v230
		v103 = v1292
		v110 = v1275
		v116 = v246
		v117 = v247
		goto L17
	} else {
		goto L307
	}
L307:
	;
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v1301 != 0 {
		v3047 = v1290
		goto L16
	} else {
		goto L308
	}
L308:
	;
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if base.Ui32(v1304) <= base.Ui32(v1302) {
		v3047 = v1290
		goto L16
	} else {
		goto L309
	}
L309:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589044, 0, 4)))
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	if base.Ui32(v1309) < base.Ui32(v1307) {
		goto L312
	} else {
		goto L313
	}
L310:
	;
	v2932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4)))
	if v2932 != 0 {
		goto L752
	} else {
		goto L753
	}
L311:
	;
	v1573 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 9, 1))) = uint8(v1573)
	goto L395
L312:
	;
	v1311 = v1307 - v1309
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	if base.Ui32(v1311) < base.Ui32(v1312) {
		goto L315
	} else {
		goto L316
	}
L313:
	;
	goto L314
L314:
	;
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 16, 4)))
	if v1290 != 0 {
		goto L318
	} else {
		goto L319
	}
L315:
	;
	v1314 = v1311
	goto L317
L316:
	;
	v1314 = v1312
	goto L317
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4))) = v1314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4))) = v1314 + v1309
	goto L311
L318:
	;
	v1323 = v1290 - int32(16)
	goto L320
L319:
	;
	v1323 = int32(0)
	goto L320
L320:
	;
	v1326 = base.AtomicRmwSub32(m, v1323, int32(92), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4))) = int32(18741656)
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589044, 0, 4)))
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	if base.Ui32(v1333) < base.Ui32(v1331) {
		goto L322
	} else {
		goto L323
	}
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4))) = v1410
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4))) = v1406 + v1410
	goto L349
L322:
	;
	v1335 = v1331 - v1333
	if base.Ui32(v1335) < base.Ui32(v1329) {
		goto L325
	} else {
		goto L326
	}
L323:
	;
	goto L324
L324:
	;
	v1338 = v1333
	v1340 = v1331
	goto L328
L325:
	;
	v1337 = v1335
	goto L327
L326:
	;
	v1337 = v1329
	goto L327
L327:
	;
	v1406 = v1333
	v1410 = v1337
	goto L321
L328:
	;
	v1360 = v1340 - v1338
	if base.Ui32(v1360) < base.Ui32(v1329) {
		goto L330
	} else {
		goto L331
	}
L329:
	;
	v1406 = v1338
	v1410 = v1362
	goto L321
L330:
	;
	v1362 = v1360
	goto L332
L331:
	;
	v1362 = v1329
	goto L332
L332:
	;
	goto L333
L333:
	;
	if base.Ui32(v1340) <= base.Ui32(v1338) {
		goto L335
	} else {
		goto L336
	}
L334:
	;
	goto L329
L335:
	;
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v1387 != 0 {
		goto L338
	} else {
		goto L339
	}
L336:
	;
	goto L337
L337:
	;
	if v1362 == int32(0) {
		goto L333
	} else {
		goto L348
	}
L338:
	;
	v1389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 1))))
	v229 = v1389
	v237 = v1272
	v239 = v1274
	v240 = int32(1)
	v241 = v1276
	goto L40
L339:
	;
	goto L340
L340:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if base.Ui32(v1392) <= base.Ui32(v1390) {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v1395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 1))))
	v229 = v1395
	v237 = v1272
	v239 = v1274
	v240 = int32(1)
	v241 = v1276
	goto L40
L342:
	;
	goto L343
L343:
	;
	goto L344
L344:
	;
	v1399 = F___pthread_cond_timedwait(m, int32(27589204), int32(27589048), int32(0))
	mBase = m.M
	goto L347
L345:
	;
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589044, 0, 4)))
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	v1338 = v1403
	v1340 = v1401
	goto L328
L347:
	;
	goto L345
L348:
	;
	goto L334
L349:
	;
	v1433 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	goto L350
L350:
	;
	v1434 = m.G0
	goto L352
L352:
	;
	v1436 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741612, 0, 4)))
	v1441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741608, 0, 4)))
	v1442 = base.I32_rem_u_s(v1319, v1441)
	v1446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1439+v1442<<(uint(int32(2))%32))), 0, 4)))
	if v1446 != 0 {
		goto L357
	} else {
		goto L358
	}
L353:
	;
	if v1510 != 0 {
		goto L385
	} else {
		goto L386
	}
L354:
	;
	m.ExcPending = 0
	m.G0 = v1434
	F__ZSt9terminatev(m)
	mBase = m.M
	v1536 = m.ExcPending
	if v1536 != 0 {
		goto L110
	} else {
		goto L383
	}
L355:
	;
	v1530 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L353
L356:
	;
	if v1459 == int32(0) {
		goto L366
	} else {
		goto L367
	}
L357:
	;
	v1448 = v1446
	goto L360
L358:
	;
	goto L359
L359:
	;
	v1459 = int32(0)
	goto L356
L360:
	;
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448+int32(32))), 0, 4)))
	if v1319 == v1451 {
		goto L362
	} else {
		goto L363
	}
L361:
	;
	goto L359
L362:
	;
	v1459 = v1448
	goto L356
L363:
	;
	goto L364
L364:
	;
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 36, 4)))
	if v1453 != 0 {
		v1448 = v1453
		goto L360
	} else {
		goto L365
	}
L365:
	;
	goto L361
L366:
	;
	v1510 = int32(0)
	goto L355
L367:
	;
	goto L368
L368:
	;
	v1466 = int32(0)
	goto L369
L369:
	;
	v1489 = base.AtomicRmwCmpxchg32(m, v1459, int32(92), v1466, v1466+int32(1))
	if v1466 != v1489 {
		goto L371
	} else {
		goto L372
	}
L370:
	;
	if v1495&int32(1073741824) != 0 {
		goto L375
	} else {
		goto L376
	}
L371:
	;
	if v1489&int32(1073741824) == int32(0) {
		v1466 = v1489
		goto L369
	} else {
		goto L374
	}
L372:
	;
	v1495 = v1466
	goto L373
L373:
	;
	goto L370
L374:
	;
	v1495 = v1489
	goto L373
L375:
	;
	v1510 = int32(0)
	goto L355
L376:
	;
	goto L377
L377:
	;
	if v1495&int32(536870912) == int32(0) {
		v1510 = v1459
		goto L355
	} else {
		goto L378
	}
L378:
	;
	v1504 = F__ZN11fil_space_t16prepare_acquiredEv(m, v1459)
	mBase = m.M
	v1505 = m.ExcPending
	if v1505 != 0 {
		goto L354
	} else {
		goto L379
	}
L379:
	;
	if v1504 != 0 {
		goto L380
	} else {
		goto L381
	}
L380:
	;
	v1506 = v1459
	goto L382
L381:
	;
	v1506 = int32(0)
	goto L382
L382:
	;
	v1510 = v1506
	goto L355
L383:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4))) = v1510 + int32(16)
	goto L392
L385:
	;
	v1537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 138, 1))))
	if v1537 != int32(1) {
		goto L384
	} else {
		goto L388
	}
L386:
	;
	goto L387
L387:
	;
	goto L389
L388:
	;
	v1542 = base.AtomicRmwSub32(m, v1510, int32(92), int32(1))
	goto L387
L389:
	;
	v1544 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	goto L390
L390:
	;
	v2920 = v1274
	v2921 = int32(1)
	goto L310
L392:
	;
	v1550 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	goto L393
L393:
	;
	goto L311
L395:
	;
	v1576 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577)), 116, 4)))
	v1580 = v1578 + int32(100)
	v1581 = F___pthread_mutex_lock(m, v1580)
	mBase = m.M
	goto L396
L396:
	;
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 144, 4)))
	if v1582 != 0 {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	v1625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 144, 4))) = v1625 + int32(1)
	v1629 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 48, 8))) = v1629
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 24, 4))) = v1631
	goto L410
L399:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 148, 4))) = int32(1)
	v1585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1585)), 48, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 168, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 152, 4))) = v1586
	v1590 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 162, 1))) = uint8(v1590)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 156, 4))) = v1272
	goto L400
L400:
	;
	v1596 = m.G0
	v1598 = v1596 - int32(16)
	m.G0 = v1598
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1598)), 8, 8))) = int64(0)
	v1603 = int64(1000000000)
	v1606 = F___wasi_clock_time_get(m, int32(0), v1603, v1598+int32(8))
	mBase = m.M
	v1607 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1598)), 8, 8)))
	v1609 = base.I64_div_u_s(v1607, v1603)
	goto L405
L401:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 136, 8))) = v1609
	v1615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 84, 4)))
	if v1615 != 0 {
		goto L398
	} else {
		goto L407
	}
L403:
	;
	goto L401
L405:
	;
	goto L406
L406:
	;
	m.G0 = v1598 + int32(16)
	goto L403
L407:
	;
	v1616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 96, 4)))
	if v1616 == int32(2) {
		goto L398
	} else {
		goto L408
	}
L408:
	;
	if v1272 == int32(0) {
		goto L398
	} else {
		goto L409
	}
L409:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 84, 4))) = int32(1)
	goto L398
L410:
	;
	v1633 = F___pthread_mutex_unlock(m, v1580)
	mBase = m.M
	goto L411
L411:
	;
	goto L417
L413:
	;
	goto L749
L414:
	;
	v2878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	if v2878 == int32(18741656) {
		goto L413
	} else {
		goto L744
	}
L415:
	;
	goto L741
L416:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 148, 4))) = v1669 + v1676
	v2836 = v1673
	goto L415
L417:
	;
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	if v1656 == int32(18741656) {
		goto L413
	} else {
		goto L419
	}
L418:
	;
	goto L737
L419:
	;
	v1659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4)))
	if v1656 != 0 {
		goto L420
	} else {
		goto L421
	}
L420:
	;
	v1663 = v1656 - int32(16)
	goto L422
L421:
	;
	v1663 = int32(0)
	goto L422
L422:
	;
	v1665 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1663, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v1665) {
		goto L414
	} else {
		goto L423
	}
L423:
	;
	v1669 = v1659 * int32(3)
	goto L424
L424:
	;
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 116, 4)))
	v1673 = v1671 + int32(100)
	v1674 = F___pthread_mutex_lock(m, v1673)
	mBase = m.M
	goto L425
L425:
	;
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 152, 4)))
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 148, 4)))
	if base.Ui32(v1675) < base.Ui32(v1676) {
		goto L416
	} else {
		goto L427
	}
L427:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 20, 4))) = v1676
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 148, 4))) = v1669 + v1676
	v1681 = v1675 - v1676
	if base.Ui32(v1669) < base.Ui32(v1681) {
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v1683 = v1669
	goto L430
L429:
	;
	v1683 = v1681
	goto L430
L430:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4))) = v1683
	goto L431
L431:
	;
	v1685 = F___pthread_mutex_unlock(m, v1673)
	mBase = m.M
	goto L432
L432:
	;
	v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	if v1686 != 0 {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	v1690 = v1686 - int32(16)
	goto L436
L435:
	;
	v1690 = int32(0)
	goto L436
L436:
	;
	v1692 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1690, int32(92), 4)))))
	if base.Ui32(int32(1073741824)) <= base.Ui32(v1692) {
		goto L437
	} else {
		goto L438
	}
L437:
	;
	goto L440
L438:
	;
	goto L439
L439:
	;
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 60, 4)))
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 20, 4)))
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4)))
	v1713 = v1711 + v1712
	if base.Ui32(v1710) < base.Ui32(v1713) {
		goto L447
	} else {
		goto L448
	}
L440:
	;
	F__ZL31fil_crypt_complete_rotate_spaceP15rotate_thread_t(m, v230+int32(8))
	mBase = m.M
	v1698 = m.ExcPending
	if v1698 != 0 {
		goto L442
	} else {
		goto L443
	}
L441:
	;
	v1699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	if v1699 != 0 {
		goto L444
	} else {
		goto L445
	}
L442:
	;
	goto L110
L443:
	;
	goto L441
L444:
	;
	v1703 = v1699 - int32(16)
	goto L446
L445:
	;
	v1703 = int32(0)
	goto L446
L446:
	;
	v1706 = base.AtomicRmwSub32(m, v1703, int32(92), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4))) = int32(18741656)
	goto L413
L447:
	;
	v1715 = v1710
	goto L449
L448:
	;
	v1715 = v1713
	goto L449
L449:
	;
	v1716 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 16, 4))))
	v1719 = v1711
	goto L451
L450:
	;
	v2707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 1))))
	if v2707 != 0 {
		goto L414
	} else {
		goto L695
	}
L451:
	;
	if base.Ui32(v1715) <= base.Ui32(v1719) {
		goto L450
	} else {
		goto L453
	}
L452:
	;
	goto L692
L453:
	;
	v1743 = v1716<<(uint(int64(32))%64) | base.I64_extend_i32_u(v1719)
	v1745 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 8)))
	if base.Ui64(v1743) <= base.Ui64(v1745-int64(1)) {
		goto L456
	} else {
		goto L457
	}
L454:
	;
	goto L452
L455:
	;
	v2675 = v2652 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 20, 4))) = v2675
	v1719 = v2675
	goto L451
L456:
	;
	v1760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	if v1760 != 0 {
		goto L461
	} else {
		goto L462
	}
L457:
	;
	v1750 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27589016, 0, 4))))
	if base.Ui64(v1743) < base.Ui64(v1745+v1750) {
		v2652 = v1719
		goto L455
	} else {
		goto L458
	}
L458:
	;
	v1754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588880, 0, 8)))
	if base.Ui64(v1743) < base.Ui64(v1754) {
		goto L456
	} else {
		goto L459
	}
L459:
	;
	if base.Ui64(v1743) < base.Ui64(v1754+v1750) {
		v2652 = v1719
		goto L455
	} else {
		goto L460
	}
L460:
	;
	goto L456
L461:
	;
	v1764 = v1760 - int32(16)
	goto L463
L462:
	;
	v1764 = int32(0)
	goto L463
L463:
	;
	v1766 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1764, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v1766) {
		goto L450
	} else {
		goto L464
	}
L464:
	;
	v1769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v1770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1769)), 116, 4)))
	v1771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1769)), 16, 4)))
	v1772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 20, 4)))
	v1774 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1769, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v1774) {
		goto L465
	} else {
		goto L466
	}
L465:
	;
	v2650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 1))))
	if v2650 != 0 {
		goto L454
	} else {
		goto L691
	}
L466:
	;
	if base.B2i32(v1771 == int32(0))&base.B2i32(v1772 == int32(5)) != 0 {
		goto L465
	} else {
		goto L467
	}
L467:
	;
	v1785 = int32(0)
	v1793 = v1785
	v1803 = v1785
	goto L468
L468:
	;
	goto L472
L469:
	;
	F__ZN5mtr_tD2Ev(m, v1810)
	mBase = m.M
	v2627 = m.ExcPending
	if v2627 != 0 {
		goto L110
	} else {
		goto L690
	}
L470:
	;
	goto L469
L471:
	;
	F__ZN5mtr_tD2Ev(m, v1810)
	mBase = m.M
	v2617 = m.ExcPending
	if v2617 != 0 {
		goto L110
	} else {
		goto L689
	}
L472:
	;
	goto L475
L474:
	;
	v2605 = int32(m.ExcTag)
	v2606 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v230
	F__ZN5mtr_tD2Ev(m, v1810)
	mBase = m.M
	v2610 = m.ExcPending
	if v2610 != 0 {
		goto L110
	} else {
		goto L685
	}
L475:
	;
	v1810 = v230 + int32(112)
	v1811 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 688, 4))) = v1811
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 160, 4))) = v1811
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 12, 4))) = v1811
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 20, 4))) = v230 + int32(144)
	v1826 = v230 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 176, 4))) = v1826
	v1829 = v230 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 168, 4))) = v1829
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 164, 4))) = v1829
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 172, 4))) = v1826
	goto L478
L476:
	;
	v1833 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 688, 4))) = v1833
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 160, 4))) = v1833
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 4, 2))) = uint16(v1833)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 0, 4))) = v1833
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 16, 4))) = v1833
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 712, 4))) = v1833
	v1850 = v230 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 176, 4))) = v1850
	v1853 = v230 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 168, 4))) = v1853
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 164, 4))) = v1853
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 172, 4))) = v1850
	v1857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 6, 1))))
	v1859 = v1857 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 6, 1))) = uint8(v1859)
	goto L479
L478:
	;
	goto L476
L479:
	;
	v1861 = int32(0)
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v1864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 176, 4)))
	if v1864&int32(16) == v1861 {
		goto L480
	} else {
		goto L481
	}
L480:
	;
	v1873 = int32(base.Ui32(v1864)>>(uint(int32(1))%32)) & int32(7)
	if v1873 != 0 {
		goto L483
	} else {
		goto L484
	}
L481:
	;
	v1877 = v1861
	goto L482
L482:
	;
	v1878 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 16, 4))))
	v1880 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1863, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v1880) {
		v2146 = v1861
		v2151 = v1803
		goto L486
	} else {
		goto L487
	}
L483:
	;
	v1876 = int32(512) << (uint(v1873) % 32)
	goto L485
L484:
	;
	v1876 = int32(0)
	goto L485
L485:
	;
	v1877 = v1876
	goto L482
L486:
	;
	if v2146 != int32(-1) {
		goto L587
	} else {
		goto L588
	}
L487:
	;
	v1884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v1877 != 0 {
		goto L488
	} else {
		goto L489
	}
L488:
	;
	v1885 = v1877
	goto L490
L489:
	;
	v1885 = v1884
	goto L490
L490:
	;
	v1886 = base.I32_rem_u_s(v1772, v1885)
	if v1886 != 0 {
		goto L491
	} else {
		goto L492
	}
L491:
	;
	goto L494
L492:
	;
	goto L493
L493:
	;
	v1991 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 96, 4))) = v1991
	v1995 = v1878<<(uint(int64(32))%64) | base.I64_extend_i32_u(v1772)
	v1998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 124, 4)))
	v2000 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v1995, v230+int32(96), v1998, v1991)
	mBase = m.M
	v2001 = m.ExcPending
	if v2001 != 0 {
		goto L474
	} else {
		goto L543
	}
L494:
	;
	v1888 = v1863 + int32(80)
	v1890 = int32(0)
	v1894 = base.AtomicRmwCmpxchg32(m, v1888, v1890, v1890, int32(2147483647))
	goto L498
L495:
	;
	if v1894 != 0 {
		goto L501
	} else {
		goto L502
	}
L497:
	;
	goto L495
L498:
	;
	goto L500
L500:
	;
	goto L497
L501:
	;
	v2146 = int32(-1)
	v2151 = v1803
	goto L486
L502:
	;
	goto L503
L503:
	;
	v1900 = m.G1
	v1903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1900+int32(4))), 0, 4)))
	goto L504
L504:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 112, 4))) = v1903
	v1906 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1863, int32(76), 4)))))
	if base.Ui32(v1906) <= base.Ui32(int32(1073741823)) {
		goto L506
	} else {
		goto L507
	}
L505:
	;
	if v1911 != int32(9) {
		v2146 = v1861
		v2151 = v1803
		goto L486
	} else {
		goto L542
	}
L506:
	;
	v1911 = F__Z22fseg_page_is_allocatedP5mtr_tP11fil_space_tj(m, v1810, v1863-int32(16), v1772)
	mBase = m.M
	v1912 = m.ExcPending
	if v1912 != 0 {
		goto L474
	} else {
		goto L509
	}
L507:
	;
	goto L508
L508:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 112, 4))) = int32(0)
	goto L526
L509:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 112, 4))) = int32(0)
	goto L510
L510:
	;
	goto L514
L513:
	;
	goto L505
L514:
	;
	v1924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 4, 4)))
	v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 0, 4)))
	v1926 = int32(1)
	v1930 = v1925 & int32(2147483647)
	if v1930 != v1926 {
		goto L516
	} else {
		goto L517
	}
L515:
	;
	if v1937 != 0 {
		goto L523
	} else {
		goto L524
	}
L516:
	;
	v1933 = v1925 - v1926
	goto L518
L517:
	;
	v1933 = int32(0)
	goto L518
L518:
	;
	if v1930 != int32(2147483647) {
		goto L519
	} else {
		goto L520
	}
L519:
	;
	v1937 = v1933
	goto L521
L520:
	;
	v1937 = int32(0)
	goto L521
L521:
	;
	v1939 = base.AtomicRmwCmpxchg32(m, v1888, int32(0), v1925, v1937)
	if v1939 != v1925 {
		goto L514
	} else {
		goto L522
	}
L522:
	;
	goto L515
L523:
	;
	goto L513
L524:
	;
	v1941 = int32(0)
	if base.B2i32(v1924 == v1941)&base.B2i32(v1941 <= v1925) != 0 {
		goto L523
	} else {
		goto L525
	}
L525:
	;
	F___wasilibc_futex_wake_wasix(m, v1888, v1930)
	mBase = m.M
	goto L523
L526:
	;
	goto L530
L529:
	;
	v2146 = v1861
	v2151 = v1803
	goto L486
L530:
	;
	v1961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 4, 4)))
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 0, 4)))
	v1963 = int32(1)
	v1967 = v1962 & int32(2147483647)
	if v1967 != v1963 {
		goto L532
	} else {
		goto L533
	}
L531:
	;
	if v1974 != 0 {
		goto L539
	} else {
		goto L540
	}
L532:
	;
	v1970 = v1962 - v1963
	goto L534
L533:
	;
	v1970 = int32(0)
	goto L534
L534:
	;
	if v1967 != int32(2147483647) {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v1974 = v1970
	goto L537
L536:
	;
	v1974 = int32(0)
	goto L537
L537:
	;
	v1976 = base.AtomicRmwCmpxchg32(m, v1888, int32(0), v1962, v1974)
	if v1976 != v1962 {
		goto L530
	} else {
		goto L538
	}
L538:
	;
	goto L531
L539:
	;
	goto L529
L540:
	;
	v1978 = int32(0)
	if base.B2i32(v1961 == v1978)&base.B2i32(v1978 <= v1962) != 0 {
		goto L539
	} else {
		goto L541
	}
L541:
	;
	F___wasilibc_futex_wake_wasix(m, v1888, v1967)
	mBase = m.M
	goto L539
L542:
	;
	goto L493
L543:
	;
	if v2000 != 0 {
		goto L544
	} else {
		goto L545
	}
L544:
	;
	v2002 = m.G1
	v2005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002+int32(4))), 0, 4)))
	goto L548
L545:
	;
	goto L546
L546:
	;
	v2069 = int32(0)
	v2070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 96, 4)))
	if v2070 != 0 {
		v2146 = v2069
		v2151 = v1803
		goto L486
	} else {
		goto L563
	}
L547:
	;
	v2041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 136, 4)))
	v2042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 140, 4)))
	if base.Ui32(v2042) <= base.Ui32(v2041) {
		goto L558
	} else {
		goto L559
	}
L548:
	;
	v2007 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v2000, int32(164), 4)))))
	if v2005 == v2007 {
		goto L549
	} else {
		goto L550
	}
L549:
	;
	v2009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 160, 4))) = v2009 + int32(1)
	goto L547
L550:
	;
	goto L551
L551:
	;
	v2014 = v2000 + int32(32)
	v2015 = int32(0)
	v2018 = base.AtomicRmwCmpxchg32(m, v2014, v2015, v2015, int32(3))
	if v2018 != 0 {
		goto L553
	} else {
		goto L554
	}
L552:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v2000, int32(164), 4))), uint32(v2005))
	goto L547
L553:
	;
	v2034 = base.AtomicRmwSub32(m, v2000, int32(180), int32(1))
	v2146 = int32(-1)
	v2151 = v1803
	goto L486
L554:
	;
	v2019 = int32(0)
	v2022 = base.AtomicRmwCmpxchg32(m, v2000, int32(156), v2019, int32(-2147483648))
	if v2022 == v2019 {
		goto L552
	} else {
		goto L555
	}
L555:
	;
	v2025 = int32(3)
	v2027 = base.AtomicRmwSub32(m, v2014, int32(0), v2025)
	if v2027 == v2025 {
		goto L553
	} else {
		goto L556
	}
L556:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v2014)
	mBase = m.M
	v2031 = m.ExcPending
	if v2031 != 0 {
		goto L474
	} else {
		goto L557
	}
L557:
	;
	goto L553
L558:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v247, v230+int32(144), int32(8))
	mBase = m.M
	v2048 = m.ExcPending
	if v2048 != 0 {
		goto L474
	} else {
		goto L561
	}
L559:
	;
	v2050 = v2041
	goto L560
L560:
	;
	v2051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 132, 4)))
	v2054 = v2051 + v2050<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2054)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2054)), 0, 4))) = v2000
	v2058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 136, 4))) = v2058 + int32(1)
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v2000, int32(-1))
	mBase = m.M
	v2064 = m.ExcPending
	if v2064 != 0 {
		goto L474
	} else {
		goto L562
	}
L561:
	;
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 136, 4)))
	v2050 = v2049
	goto L560
L562:
	;
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 72, 4))) = v2065 + int32(1)
	v2146 = v2000
	v2151 = v1803
	goto L486
L563:
	;
	v2072 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1863, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v2072) {
		v2146 = v2069
		v2151 = v1803
		goto L486
	} else {
		goto L564
	}
L564:
	;
	v2075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 76, 4)))
	v2076 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 76, 4))) = v2075 + v2076
	v2082 = m.G0
	v2083 = int32(16)
	v2084 = v2082 - v2083
	m.G0 = v2084
	v2087 = F___clock_gettime(m, v2076, v2084)
	mBase = m.M
	v2088 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084)), 0, 8)))
	v2089 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084)), 8, 4))))
	m.G0 = v2084 + v2083
	v2095 = v2089 + v2088*int64(1000000000)
	goto L565
L565:
	;
	v2097 = int32(0)
	v2100 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v1995, int32(2), v2097, int32(16), v1810, v2097)
	mBase = m.M
	v2101 = m.ExcPending
	if v2101 != 0 {
		goto L474
	} else {
		goto L566
	}
L566:
	;
	v2105 = m.G0
	v2106 = int32(16)
	v2107 = v2105 - v2106
	m.G0 = v2107
	v2110 = F___clock_gettime(m, int32(1), v2107)
	mBase = m.M
	v2111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2107)), 0, 8)))
	v2112 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2107)), 8, 4))))
	m.G0 = v2107 + v2106
	v2118 = v2112 + v2111*int64(1000000000)
	goto L567
L567:
	;
	v2119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 56, 4)))
	v2121 = v2119 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 56, 4))) = v2121
	if base.Ui64(v2118) <= base.Ui64(v2095) {
		goto L569
	} else {
		goto L570
	}
L568:
	;
	v2133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4)))
	v2134 = base.I32_div_u_s(int32(1000000), v2133)
	v2136 = base.I64_div_u_s(v2131, base.I64_extend_i32_u(v2121))
	v2137 = base.I32_wrap_i64(v2136)
	if base.Ui32(v2137) < base.Ui32(v2134) {
		goto L572
	} else {
		goto L573
	}
L569:
	;
	v2124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 64, 8)))
	v2131 = v2124
	goto L568
L570:
	;
	goto L571
L571:
	;
	v2125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 64, 8)))
	v2128 = base.I64_div_u_s(v2118-v2095, int64(1000))
	v2129 = v2125 + v2128
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 64, 8))) = v2129
	v2131 = v2129
	goto L568
L572:
	;
	v2141 = base.I32_div_u_s(v2134-v2137, int32(1000))
	v2143 = v2141
	goto L574
L573:
	;
	v2143 = int32(0)
	goto L574
L574:
	;
	v2146 = v2100
	v2151 = v2143 + v1803
	goto L486
L575:
	;
	if v2151 == int32(0) {
		goto L470
	} else {
		goto L683
	}
L576:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 48, 8))) = v2543
	goto L575
L577:
	;
	if base.Ui64(v2523) <= base.Ui64(v2524) {
		goto L575
	} else {
		goto L682
	}
L578:
	;
	F__ZN5mtr_t6commitEv(m, v1810)
	mBase = m.M
	v2541 = m.ExcPending
	if v2541 != 0 {
		goto L474
	} else {
		goto L681
	}
L579:
	;
	F__ZN5mtr_t6commitEv(m, v1810)
	mBase = m.M
	v2488 = m.ExcPending
	if v2488 != 0 {
		goto L474
	} else {
		goto L673
	}
L580:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 24, 4))) = v2186
	v2484 = v2168
	goto L579
L581:
	;
	v2478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 24, 4)))
	if base.Ui32(v2478) <= base.Ui32(v2186) {
		v2484 = v2168
		goto L579
	} else {
		goto L672
	}
L582:
	;
	if v2473 == int32(2) {
		v2484 = v2168
		goto L579
	} else {
		goto L670
	}
L583:
	;
	v2472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 96, 4)))
	v2473 = v2472
	goto L582
L584:
	;
	v2357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1769)), 16, 4)))
	if v2357 != 0 {
		goto L645
	} else {
		goto L646
	}
L585:
	;
	v2347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2159)), 24, 2))))
	if v2347 == int32(0) {
		v2484 = v2168
		goto L579
	} else {
		goto L640
	}
L586:
	;
	v2333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 96, 4)))
	if v1272 != 0 {
		goto L630
	} else {
		goto L631
	}
L587:
	;
	if v2146 == int32(0) {
		goto L578
	} else {
		goto L590
	}
L588:
	;
	goto L589
L589:
	;
	F__ZN5mtr_t6commitEv(m, v1810)
	mBase = m.M
	v2190 = m.ExcPending
	if v2190 != 0 {
		goto L474
	} else {
		goto L597
	}
L590:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v2146, int32(-1))
	mBase = m.M
	v2158 = m.ExcPending
	if v2158 != 0 {
		goto L474
	} else {
		goto L591
	}
L591:
	;
	v2159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2146)), 168, 4)))
	v2160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2159)), 16, 8)))
	v2163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1769)), 176, 1))))
	if v2163&int32(16) != 0 {
		goto L592
	} else {
		goto L593
	}
L592:
	;
	v2166 = v2159
	goto L594
L593:
	;
	v2166 = v2159 + int32(26)
	goto L594
L594:
	;
	v2167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 0, 4)))
	v2168 = int32(0)
	v2170 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v2146, int32(16), 8)))))
	if base.Ui64(int64(1)) < base.Ui64(v2170) {
		v2484 = v2168
		goto L579
	} else {
		goto L595
	}
L595:
	;
	v2174 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1769, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v2174) {
		v2484 = v2168
		goto L579
	} else {
		goto L596
	}
L596:
	;
	v2182 = int32(8)
	v2186 = int32(base.Ui32((v2167^base.I32_rotr(v2167, int32(16)))&int32(-16711936))>>(uint(v2182)%32)) ^ base.I32_rotr(v2167, v2182)
	switch v2167 + int32(1) {
	case 0:
		goto L583
	case 1:
		goto L585
	default:
		goto L586
	}
L597:
	;
	v2192 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1769, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v2192) {
		goto L470
	} else {
		goto L598
	}
L598:
	;
	v2196 = v1793 + int32(1)
	if base.Ui32(v2196) < base.Ui32(int32(11)) {
		v2615 = v2196
		goto L471
	} else {
		goto L599
	}
L599:
	;
	v2200 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v2201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4)))
	if v2201 != 0 {
		goto L600
	} else {
		goto L601
	}
L600:
	;
	v2202 = int32(27589336)
	v2204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4))) = v2204 - v2201
	v2207 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4))) = v2207
	v2209 = int32(27589204)
	v2211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 0, 4)))
	if v2211 == v2207 {
		goto L604
	} else {
		goto L605
	}
L601:
	;
	goto L602
L602:
	;
	v2235 = int32(27589172)
	v2236 = F___pthread_mutex_lock(m, v2235)
	mBase = m.M
	v2237 = int32(27589312)
	v2239 = int32(0)
	base.Simd_p_fx331(m, v230)
	v2246 = int32(27589328)
	v2247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	v2249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589328, 0, 4)))
	v2250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589328, 0, 4))) = v2247 + (v2249 - v2250)
	v2255 = F___pthread_mutex_unlock(m, v2235)
	mBase = m.M
	v2256, v2256__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v246, v2239, v2256, v2256__h)
	v2259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 88, 4))) = v2259
	v2262 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 96, 8))) = int64(10000000)
	v2271 = m.G0
	v2273 = v2271 - int32(16)
	m.G0 = v2273
	v2275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(96))), 0, 8)))
	if v2275 <= int64(0) {
		goto L614
	} else {
		goto L615
	}
L603:
	;
	goto L602
L604:
	;
	v2215 = F___private_cond_signal(m, v2209, int32(-1))
	mBase = m.M
	goto L603
L605:
	;
	goto L606
L606:
	;
	v2216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 12, 4)))
	if v2216 != 0 {
		goto L607
	} else {
		goto L608
	}
L607:
	;
	v2218 = int32(27589212)
	goto L610
L608:
	;
	goto L609
L609:
	;
	goto L603
L610:
	;
	v2221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589212, 0, 4)))
	v2225 = base.AtomicRmwCmpxchg32(m, v2218, int32(0), v2221, v2221+int32(1))
	if v2221 != v2225 {
		goto L610
	} else {
		goto L612
	}
L611:
	;
	F___wasilibc_futex_wake_wasix(m, v2218, int32(2147483647))
	mBase = m.M
	goto L609
L612:
	;
	goto L611
L613:
	;
	v2311 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v2313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589044, 0, 4)))
	v2315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	if base.Ui32(v2315) < base.Ui32(v2313) {
		goto L623
	} else {
		goto L624
	}
L614:
	;
	m.G0 = v2273 + int32(16)
	goto L613
L615:
	;
	v2279 = base.I64_div_u_s(v2275, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2273)), 0, 8))) = v2279
	v2283 = v2279*int64(3294967296) + v2275
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2273)), 8, 4))) = uint32(v2283)
	v2285 = m.G1
	goto L616
L616:
	;
	v2291 = F_clock_nanosleep(m, v2273)
	mBase = m.M
	if v2291 != 0 {
		goto L618
	} else {
		goto L619
	}
L617:
	;
	goto L614
L618:
	;
	v2292 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2292)), 0, 4))) = v2291
	v2296 = int32(-1)
	goto L620
L619:
	;
	v2296 = int32(0)
	goto L620
L620:
	;
	if v2296 != int32(-1) {
		goto L614
	} else {
		goto L621
	}
L621:
	;
	v2299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2285)), 0, 4)))
	if v2299 == int32(27) {
		goto L616
	} else {
		goto L622
	}
L622:
	;
	goto L617
L623:
	;
	v2317 = v2313 - v2315
	v2318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	if base.Ui32(v2317) < base.Ui32(v2318) {
		goto L626
	} else {
		goto L627
	}
L624:
	;
	goto L625
L625:
	;
	v2328 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	if base.Ui32(v2315) < base.Ui32(v2313) {
		v2615 = int32(0)
		goto L471
	} else {
		goto L629
	}
L626:
	;
	v2320 = v2317
	goto L628
L627:
	;
	v2320 = v2318
	goto L628
L628:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4))) = v2320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4))) = v2315 + v2320
	goto L625
L629:
	;
	v2331 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 1))) = uint8(v2331)
	goto L470
L630:
	;
	if v2333 != 0 {
		goto L633
	} else {
		goto L634
	}
L631:
	;
	goto L632
L632:
	;
	if v2333 == int32(0) {
		goto L584
	} else {
		goto L639
	}
L633:
	;
	if v1276 == int32(0) {
		v2473 = v2333
		goto L582
	} else {
		goto L637
	}
L634:
	;
	v2334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 84, 4)))
	if v2334 != int32(1) {
		goto L633
	} else {
		goto L635
	}
L635:
	;
	v2338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
	if v2338 == int32(0) {
		goto L584
	} else {
		goto L636
	}
L636:
	;
	goto L633
L637:
	;
	if base.Ui32(v2186+v1276) < base.Ui32(v1272) {
		goto L584
	} else {
		goto L638
	}
L638:
	;
	v2473 = v2333
	goto L582
L639:
	;
	v2473 = v2333
	goto L582
L640:
	;
	if v1272 != 0 {
		goto L584
	} else {
		goto L641
	}
L641:
	;
	v2350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 96, 4)))
	if v2350 != 0 {
		v2473 = v2350
		goto L582
	} else {
		goto L642
	}
L642:
	;
	v2351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 84, 4)))
	if v2351 != int32(1) {
		goto L581
	} else {
		goto L643
	}
L643:
	;
	v2355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
	if v2355 != 0 {
		goto L581
	} else {
		goto L644
	}
L644:
	;
	goto L584
L645:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 128, 4))) = v1769 - int32(16)
	goto L647
L646:
	;
	goto L647
L647:
	;
	v2359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2146)), 168, 4)))
	v2364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2146)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v2364) {
		goto L649
	} else {
		goto L650
	}
L648:
	;
	v2438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 118, 1))))
	if v2438&int32(1) == int32(0) {
		goto L666
	} else {
		goto L667
	}
L649:
	;
	v2367 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v2146, int32(16), 8))), uint64(v2367))
	goto L648
L650:
	;
	goto L651
L651:
	;
	v2370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 6, 1))))
	v2372 = v2370 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 6, 1))) = uint8(v2372)
	if v2370&int32(3) == int32(1) {
		goto L652
	} else {
		goto L653
	}
L652:
	;
	goto L648
L653:
	;
	v2378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 24, 4)))
	if v2378 == int32(0) {
		goto L652
	} else {
		goto L654
	}
L654:
	;
	v2383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 20, 4)))
	v2386 = v2383
	v2387 = v2378 << (uint(int32(3)) % 32)
	goto L655
L655:
	;
	v2390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2386)), 0, 4)))
	if v2390 != v2146 {
		goto L657
	} else {
		goto L658
	}
L656:
	;
	goto L652
L657:
	;
	v2422 = int32(8)
	v2425 = v2387 - v2422
	if v2425 != 0 {
		v2386 = v2386 + v2422
		v2387 = v2425
		goto L655
	} else {
		goto L665
	}
L658:
	;
	v2394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2386+int32(4))), 0, 4)))
	if v2394&int32(6) == int32(0) {
		goto L657
	} else {
		goto L659
	}
L659:
	;
	if v2394&int32(16) != 0 {
		goto L652
	} else {
		goto L660
	}
L660:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2386+int32(4))), 0, 4))) = v2394 | int32(16)
	v2406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 6, 1))))
	if v2406&int32(8) != 0 {
		goto L652
	} else {
		goto L661
	}
L661:
	;
	v2410 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v2146, int32(16), 8)))))
	v2411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 6, 1))))
	if base.Ui64(v2410) < base.Ui64(int64(2)) {
		goto L662
	} else {
		goto L663
	}
L662:
	;
	v2418 = int32(8)
	goto L664
L663:
	;
	v2418 = int32(0)
	goto L664
L664:
	;
	v2419 = v2411&int32(247) | v2418
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 6, 1))) = uint8(v2419)
	goto L648
L665:
	;
	goto L656
L666:
	;
	v2443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2146)), 0, 8)))
	v2444 = int32(1)
	v2447 = v2159 + int32(34)
	v2448 = v2447 - v2359
	v2451 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v1810, v2443, v2146, v2444, v2444, v2448&int32(65535))
	mBase = m.M
	v2452 = m.ExcPending
	if v2452 != 0 {
		goto L474
	} else {
		goto L669
	}
L667:
	;
	goto L668
L668:
	;
	v2467 = int32(1)
	v2468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 80, 4))) = v2468 + v2467
	v2484 = v2467
	goto L579
L669:
	;
	v2453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2447)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2451)), 0, 1))) = uint8(v2453)
	v2455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 516, 4))) = v2451 - v2455 - int32(7)
	v2461 = v2448 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 116, 2))) = uint16(v2461)
	goto L668
L670:
	;
	v2476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 24, 4)))
	if base.Ui32(v2186) < base.Ui32(v2476) {
		goto L580
	} else {
		goto L671
	}
L671:
	;
	v2484 = v2168
	goto L579
L672:
	;
	goto L580
L673:
	;
	v2489 = int64(56)
	v2491 = int64(65280)
	v2493 = int64(40)
	v2496 = int64(16711680)
	v2498 = int64(24)
	v2500 = int64(4278190080)
	v2502 = int64(8)
	v2523 = v2160<<(uint(v2489)%64) | v2160&v2491<<(uint(v2493)%64) | (v2160&v2496<<(uint(v2498)%64) | v2160&v2500<<(uint(v2502)%64)) | (int64(base.Ui64(v2160)>>(uint(v2502)%64))&v2500 | int64(base.Ui64(v2160)>>(uint(v2498)%64))&v2496 | (int64(base.Ui64(v2160)>>(uint(v2493)%64))&v2491 | int64(base.Ui64(v2160)>>(uint(v2489)%64))))
	v2524 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 48, 8)))
	if v2484 == int32(0) {
		goto L577
	} else {
		goto L674
	}
L674:
	;
	v2527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 808, 8)))
	if base.Ui64(v2527) <= base.Ui64(v2524) {
		goto L675
	} else {
		goto L676
	}
L675:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8545311), int32(8702263), int32(1992))
	mBase = m.M
	v2533 = m.ExcPending
	if v2533 != 0 {
		goto L474
	} else {
		goto L678
	}
L676:
	;
	goto L677
L677:
	;
	if base.Ui64(v2523) < base.Ui64(v2527) {
		v2543 = v2527
		goto L576
	} else {
		goto L679
	}
L678:
	;
	goto L107
L679:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8545291), int32(8702263), int32(1993))
	mBase = m.M
	v2539 = m.ExcPending
	if v2539 != 0 {
		goto L474
	} else {
		goto L680
	}
L680:
	;
	goto L107
L681:
	;
	goto L575
L682:
	;
	v2543 = v2523
	goto L576
L683:
	;
	v2556 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v2560 = m.G0
	v2561 = int32(16)
	v2562 = v2560 - v2561
	m.G0 = v2562
	v2565 = F___clock_gettime(m, int32(0), v2562)
	mBase = m.M
	v2566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2562)), 0, 8)))
	v2567 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2562)), 8, 4))))
	m.G0 = v2562 + v2561
	v2574 = base.I64_div_u_s(v2567, int64(1000))
	goto L684
L684:
	;
	v2581 = (v2566*int64(1000000)+v2574)*int64(1000) + base.I64_extend_i32_u(v2151)*int64(1000000)
	v2582 = int64(1000000000)
	v2583 = base.I64_div_u_s(v2581, v2582)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 96, 8))) = v2583
	v2587 = v2581 - v2583*v2582
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 104, 4))) = uint32(v2587)
	v2590 = int32(27589048)
	v2593 = F___pthread_cond_timedwait(m, int32(27589124), v2590, v230+int32(96))
	mBase = m.M
	v2595 = F___pthread_mutex_unlock(m, v2590)
	mBase = m.M
	goto L470
L685:
	;
	goto L686
L686:
	;
	{
		m.ExcTag = uint32(v2605)
		m.ExcVals[0] = uint64(v2606)
		m.ExcPending = 1
	}
	goto L688
L688:
	;
	goto L110
L689:
	;
	v1793 = v2615
	v1803 = v2151
	goto L468
L690:
	;
	goto L465
L691:
	;
	v2651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 20, 4)))
	v2652 = v2651
	goto L455
L692:
	;
	v2677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v2678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2677)), 116, 4)))
	v2680 = v2678 + int32(100)
	v2681 = F___pthread_mutex_lock(m, v2680)
	mBase = m.M
	v2682 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2678)), 162, 1))) = uint8(v2682)
	v2684 = F___pthread_mutex_unlock(m, v2680)
	mBase = m.M
	goto L693
L693:
	;
	goto L450
L695:
	;
	v2708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4)))
	if v2708 != 0 {
		goto L696
	} else {
		goto L697
	}
L696:
	;
	v2709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4)))
	v2710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 56, 4)))
	if base.Ui32(v2709) < base.Ui32(v2710*int32(10)) {
		goto L699
	} else {
		goto L700
	}
L697:
	;
	goto L698
L698:
	;
	goto L418
L699:
	;
	v2714 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 64, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 56, 4))) = int32(0)
	v2719 = int32(1)
	v2723 = base.I64_div_u_s(v2714, base.I64_extend_i32_u(v2710))
	v2724 = base.I32_wrap_i64(v2723)
	if base.Ui32(v2724) <= base.Ui32(v2719) {
		goto L702
	} else {
		goto L703
	}
L700:
	;
	goto L701
L701:
	;
	v2735 = int32(27589048)
	goto L708
L702:
	;
	v2727 = v2719
	goto L704
L703:
	;
	v2727 = v2724
	goto L704
L704:
	;
	v2728 = base.I32_div_u_s(int32(1000000), v2727)
	if base.Ui32(v2728) <= base.Ui32(int32(1)) {
		goto L705
	} else {
		goto L706
	}
L705:
	;
	v2731 = v2719
	goto L707
L706:
	;
	v2731 = v2728
	goto L707
L707:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4))) = v2731
	goto L701
L708:
	;
	v2737 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	goto L709
L709:
	;
	v2739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v2739 != 0 {
		v2836 = v2735
		goto L415
	} else {
		goto L711
	}
L711:
	;
	v2740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
	v2742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if base.Ui32(v2742) <= base.Ui32(v2740) {
		v2836 = v2735
		goto L415
	} else {
		goto L712
	}
L712:
	;
	v2744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	v2745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4)))
	if base.Ui32(v2744) < base.Ui32(v2745) {
		goto L714
	} else {
		goto L715
	}
L713:
	;
	goto L734
L714:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4))) = v2744
	v2748 = int32(27589336)
	v2750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4))) = v2750 + (v2744 - v2745)
	goto L717
L715:
	;
	goto L716
L716:
	;
	v2781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589044, 0, 4)))
	v2783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	if base.Ui32(v2781) <= base.Ui32(v2783) {
		goto L713
	} else {
		goto L730
	}
L717:
	;
	v2754 = int32(27589204)
	v2756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 0, 4)))
	if v2756 == int32(0) {
		goto L721
	} else {
		goto L722
	}
L718:
	;
	goto L713
L720:
	;
	goto L718
L721:
	;
	v2760 = F___private_cond_signal(m, v2754, int32(-1))
	mBase = m.M
	goto L720
L722:
	;
	goto L723
L723:
	;
	v2761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 12, 4)))
	if v2761 != 0 {
		goto L724
	} else {
		goto L725
	}
L724:
	;
	v2763 = int32(27589212)
	goto L727
L725:
	;
	goto L726
L726:
	;
	goto L720
L727:
	;
	v2766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589212, 0, 4)))
	v2770 = base.AtomicRmwCmpxchg32(m, v2763, int32(0), v2766, v2766+int32(1))
	if v2766 != v2770 {
		goto L727
	} else {
		goto L729
	}
L728:
	;
	F___wasilibc_futex_wake_wasix(m, v2763, int32(2147483647))
	mBase = m.M
	goto L726
L729:
	;
	goto L728
L730:
	;
	v2787 = v2781 - v2783
	if base.Ui32(v2744) < base.Ui32(v2745+v2787) {
		goto L731
	} else {
		goto L732
	}
L731:
	;
	v2790 = v2744 - v2745
	goto L733
L732:
	;
	v2790 = v2787
	goto L733
L733:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4))) = v2790 + v2783
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4))) = v2790 + v2745
	goto L713
L734:
	;
	v2798 = int32(27589172)
	v2799 = F___pthread_mutex_lock(m, v2798)
	mBase = m.M
	v2800 = int32(27589312)
	v2802 = int32(0)
	base.Simd_p_fx331(m, v230)
	v2809 = int32(27589328)
	v2810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	v2812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589328, 0, 4)))
	v2813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589328, 0, 4))) = v2810 + (v2812 - v2813)
	v2818 = F___pthread_mutex_unlock(m, v2798)
	mBase = m.M
	v2819, v2819__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v246, v2802, v2819, v2819__h)
	v2822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 88, 4))) = v2822
	v2825 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	goto L735
L735:
	;
	goto L417
L737:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824067), int32(8702263), int32(1345))
	mBase = m.M
	v2830 = m.ExcPending
	if v2830 != 0 {
		goto L739
	} else {
		goto L740
	}
L738:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L739:
	;
	goto L110
L740:
	;
	goto L738
L741:
	;
	v2855 = F___pthread_mutex_unlock(m, v2836)
	mBase = m.M
	goto L742
L742:
	;
	goto L414
L744:
	;
	goto L745
L745:
	;
	F__ZL31fil_crypt_complete_rotate_spaceP15rotate_thread_t(m, v230+int32(8))
	mBase = m.M
	v2884 = m.ExcPending
	if v2884 != 0 {
		goto L747
	} else {
		goto L748
	}
L746:
	;
	goto L413
L747:
	;
	goto L110
L748:
	;
	goto L746
L749:
	;
	v2908 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	goto L750
L750:
	;
	v2920 = int32(0)
	v2921 = v1275
	goto L310
L752:
	;
	v2933 = int32(27589336)
	v2935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589336, 0, 4))) = v2935 - v2932
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4))) = int32(0)
	goto L755
L753:
	;
	goto L754
L754:
	;
	goto L768
L755:
	;
	v2940 = int32(27589204)
	v2942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 0, 4)))
	if v2942 == int32(0) {
		goto L759
	} else {
		goto L760
	}
L756:
	;
	goto L754
L758:
	;
	goto L756
L759:
	;
	v2946 = F___private_cond_signal(m, v2940, int32(-1))
	mBase = m.M
	goto L758
L760:
	;
	goto L761
L761:
	;
	v2947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 12, 4)))
	if v2947 != 0 {
		goto L762
	} else {
		goto L763
	}
L762:
	;
	v2949 = int32(27589212)
	goto L765
L763:
	;
	goto L764
L764:
	;
	goto L758
L765:
	;
	v2952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589212, 0, 4)))
	v2956 = base.AtomicRmwCmpxchg32(m, v2949, int32(0), v2952, v2952+int32(1))
	if v2952 != v2956 {
		goto L765
	} else {
		goto L767
	}
L766:
	;
	F___wasilibc_futex_wake_wasix(m, v2949, int32(2147483647))
	mBase = m.M
	goto L764
L767:
	;
	goto L766
L768:
	;
	v2966 = int32(27589172)
	v2967 = F___pthread_mutex_lock(m, v2966)
	mBase = m.M
	v2968 = int32(27589312)
	v2970 = int32(0)
	base.Simd_p_fx331(m, v230)
	v2977 = int32(27589328)
	v2978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	v2980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589328, 0, 4)))
	v2981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589328, 0, 4))) = v2978 + (v2980 - v2981)
	v2986 = F___pthread_mutex_unlock(m, v2966)
	mBase = m.M
	goto L769
L769:
	;
	v2987, v2987__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v246, int32(0), v2987, v2987__h)
	v2990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 88, 4))) = v2990
	v2992 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 1))))
	v229 = v2992
	v237 = v1272
	v239 = v2920
	v240 = v2921
	v241 = v1276
	goto L40
L771:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L772:
	;
	v3072 = v3047 - int32(16)
	goto L774
L773:
	;
	v3072 = int32(0)
	goto L774
L774:
	;
	v3075 = base.AtomicRmwSub32(m, v3072, int32(92), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4))) = int32(18741656)
	v3079 = v230
	goto L13
L775:
	;
	v3135 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v3136 = int32(0)
	v3138 = m.G1
	v3140 = v3138 + int32(368)
	v3141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3140)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3140)), 0, 4))) = v3136
	if v3141 == v3136 {
		goto L786
	} else {
		goto L787
	}
L776:
	;
	v3114 = F___private_cond_signal(m, v3108, int32(-1))
	mBase = m.M
	goto L775
L777:
	;
	goto L778
L778:
	;
	v3115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589252, 12, 4)))
	if v3115 != 0 {
		goto L779
	} else {
		goto L780
	}
L779:
	;
	v3117 = int32(27589260)
	goto L782
L780:
	;
	goto L781
L781:
	;
	goto L775
L782:
	;
	v3120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589260, 0, 4)))
	v3124 = base.AtomicRmwCmpxchg32(m, v3117, int32(0), v3120, v3120+int32(1))
	if v3120 != v3124 {
		goto L782
	} else {
		goto L784
	}
L783:
	;
	F___wasilibc_futex_wake_wasix(m, v3117, int32(2147483647))
	mBase = m.M
	goto L781
L784:
	;
	goto L783
L785:
	;
	m.G0 = v3079 + int32(832)
	return
L786:
	;
	goto L785
L787:
	;
	v3146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3141)), 144, 1))))
	if v3146 == int32(0) {
		goto L786
	} else {
		goto L788
	}
L788:
	;
	v3151 = F_pthread_mutex_destroy(m, v3141+int32(56))
	mBase = m.M
	v3154 = F_pthread_cond_destroy(m, v3141+int32(4))
	mBase = m.M
	v3156 = F___pthread_mutex_lock(m, int32(18968800))
	mBase = m.M
	v3157 = int32(18968600)
	v3159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
	v3161 = v3159 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4))) = v3161
	if v3161 == int32(0) {
		goto L789
	} else {
		goto L790
	}
L789:
	;
	v3166 = F_pthread_cond_signal(m, int32(18968856))
	mBase = m.M
	goto L791
L790:
	;
	goto L791
L791:
	;
	v3168 = F___pthread_mutex_unlock(m, int32(18968800))
	mBase = m.M
	F___wrap_free(m, v3141)
	mBase = m.M
	goto L786
}
func F__ZL16item_is_unsignedP14st_mysql_value(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 10, 1))))
	return v3
}
func F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v96 int32
	_ = v96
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
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v272 int32
	_ = v272
	v4 = l3
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v17 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v272
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(18521900)
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = int64(85899345940)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 2))) = uint16(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v13 + int32(-32)
	goto L7
L3:
	;
	goto L4
L4:
	;
	v272 = int32(0)
	goto L1
L5:
	;
	v241 = int32(1)
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v242 == v241 {
		goto L50
	} else {
		goto L51
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v4)
	v240 = int32(1)
	goto L5
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 148, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, l1, v13+int32(-56))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v213 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v213)
	v240 = v6
	goto L5
L9:
	;
	v192 = int32(m.ExcTag)
	v193 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v196 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L10:
	;
	if v35 == int32(0) {
		v240 = v6
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v39 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v110 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v96 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v96)
	goto L12
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v43 = v42 + v39
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v47 = v42
	v52 = int32(8633019)
	goto L15
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 104, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32, int32, int32) int32)(m, v44, v13+int32(-8), v47, v43)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L9
	} else {
		goto L17
	}
L16:
	;
	v77 = int32(0)
	v80 = base.B2i32(v72 == v77) & base.B2i32(base.Ui32(v43) <= base.Ui32(v71))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v80)
	if v80 == v77 {
		goto L12
	} else {
		goto L24
	}
L17:
	;
	if v62 <= int32(0) {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
	if v66 != v67|int32(32) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v71 = v47 + v62
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))))
	if v72 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32(v71) < base.Ui32(v43) {
		v47 = v71
		v52 = v52 + int32(1)
		goto L15
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L16
L23:
	;
	goto L22
L24:
	;
	goto L6
L25:
	;
	v161 = m.G1
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+int32(372))), 0, 4)))
	goto L38
L26:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v114 = v113 + v110
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v118 = v113
	v123 = int32(8576324)
	goto L27
L27:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 104, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 20, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32, int32, int32) int32)(m, v115, v13+int32(-8), v118, v114)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L9
	} else {
		goto L29
	}
L28:
	;
	if v143 != 0 {
		goto L25
	} else {
		goto L36
	}
L29:
	;
	if v133 <= int32(0) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
	if v137 != v138|int32(32) {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v142 = v118 + v133
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
	if v143 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if base.Ui32(v142) < base.Ui32(v114) {
		v118 = v142
		v123 = v123 + int32(1)
		goto L27
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L28
L35:
	;
	goto L34
L36:
	;
	if base.Ui32(v114) <= base.Ui32(v142) {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	goto L25
L38:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2516, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 184, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 860, 4)))
	m.T0[v171].(func(*base.Module, int32, int32))(m, v13+int32(-8), l0)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v174
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v164, int32(1), int32(4046), v167, v15)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L9
	} else {
		goto L40
	}
L40:
	;
	goto L8
L41:
	;
	v199 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v199)
	goto L44
L42:
	;
	goto L43
L43:
	;
	{
		m.ExcTag = uint32(v192)
		m.ExcVals[0] = uint64(v193)
		m.ExcPending = 1
	}
	goto L48
L44:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v201)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	return int32(0)
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v245 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v245)
	goto L53
L51:
	;
	goto L52
L52:
	;
	if v240 == int32(0) {
		v272 = v241
		goto L1
	} else {
		goto L58
	}
L53:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v247)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L48
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	goto L4
}
func F__ZL16sel_set_rec_lockP10btr_pcur_tPKhP12dict_index_tPKtjjP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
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
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v222 int32
	_ = v222
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int64
	_ = v295
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v591 int32
	_ = v591
	v17 = m.G0
	v19 = v17 - int32(608)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v22 = int32(40)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v22)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1284, 4)))
	if base.Ui32(int32(10001)) <= base.Ui32(v28) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(608)
	return v591
L2:
	;
	v34 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v48&int32(64) != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	if v46 != 0 {
		v591 = int32(42)
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v46 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v46 = base.B2i32(base.Ui32(v37+v39) < base.Ui32(int32(base.Ui32(v42)>>(uint(int32(2))%32))))
	goto L5
L9:
	;
	goto L4
L10:
	;
	v51 = F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m, v21, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if v48&int32(4096) != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	return int32(0)
L14:
	;
	v591 = v51
	goto L1
L15:
	;
	F__ZN2ib5errorD2Ev(m, v65)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L13
	} else {
		goto L114
	}
L16:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 160, 4)))
	v522 = v520 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 160, 4))) = v522
	if v522 != 0 {
		goto L103
	} else {
		goto L104
	}
L17:
	;
	if l5&int32(1535) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v501 = F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m, v21, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L13
	} else {
		goto L102
	}
L20:
	;
	v61 = int32(0)
	base.MemoryFill(m, v19, v61, int32(140))
	v65 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v19)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L13
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	v82 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = v82
	v86 = int32(40)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v86)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v86)), 0, 4)))
	v92 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v92)
	v94 = int32(9)
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 41, 1))))
	if v95 != 0 {
		v591 = v94
		goto L1
	} else {
		goto L29
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4))) = int32(8655804)
	goto L24
L24:
	;
	v71 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v65, v19+int32(604))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v73 = int32(m.ExcTag)
	v74 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN2ib5errorD2Ev(m, v65)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L13
	} else {
		goto L28
	}
L27:
	;
	goto L15
L28:
	;
	{
		m.ExcTag = uint32(v73)
		m.ExcVals[0] = uint64(v74)
		m.ExcPending = 1
	}
	goto L13
L29:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if l1&(v97-int32(1))&int32(65531) == int32(112) {
		v591 = v94
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v105 = m.G1
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(4))), 0, 4)))
	goto L32
L31:
	;
	v137 = v81 + int32(12)
	v139 = l1
	v141 = l3
	goto L45
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v111 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(164), 4)))))
	if v108 == v111 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 160, 4))) = v113 + int32(1)
	goto L31
L34:
	;
	goto L35
L35:
	;
	v118 = v109 + int32(32)
	v119 = int32(0)
	v122 = base.AtomicRmwCmpxchg32(m, v118, v119, v119, int32(3))
	if v122 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v118)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L13
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v127 = base.AtomicRmwOr32(m, v109, int32(156), int32(-2147483648))
	if v127 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L38
L40:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v118, v127)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L13
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(164), 4))), uint32(v108))
	goto L31
L43:
	;
	goto L42
L44:
	;
	v473 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 688, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 160, 4))) = v473
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 2))) = uint16(v473)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v473
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 16, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 712, 4))) = v473
	v490 = l7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 176, 4))) = v490
	v493 = l7 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 168, 4))) = v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 164, 4))) = v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 172, 4))) = v490
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))))
	v499 = v497 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))) = uint8(v499)
	goto L101
L45:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v155 = F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m, v154, v139, l2, v141, l4, l5, l6)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L13
	} else {
		goto L47
	}
L46:
	;
	F__ZN5mtr_t6commitEv(m, l7)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L13
	} else {
		goto L99
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = v155
	if v155 == int32(15) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	F__ZN5mtr_t6commitEv(m, l7)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L13
	} else {
		goto L63
	}
L49:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	if v161 != v162 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v165 = v19
	v172 = v161
	goto L53
L51:
	;
	goto L52
L52:
	;
	v222 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 41, 1))) = uint8(v222)
	goto L16
L53:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v187 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v180, l2, v165, v181&int32(1023), int32(-1), v19+int32(604))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L13
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v191 = F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m, v189, v190, l2, v187, l4, l5, l6)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L13
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = v191
	switch v191 {
	case 0, 9:
		goto L58
	default:
		v200 = int32(1)
		goto L57
	case 15:
		goto L48
	}
L57:
	;
	switch v191 {
	case 0, 9:
		goto L59
	default:
		goto L60
	}
L58:
	;
	v197 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(4))), 0, 1))) = uint8(v197)
	v200 = int32(0)
	goto L57
L59:
	;
	v204 = v172 + int32(8)
	if v204 != v162 {
		v165 = v187
		v172 = v204
		goto L53
	} else {
		goto L62
	}
L60:
	;
	if v200 == int32(0) {
		goto L48
	} else {
		goto L61
	}
L61:
	;
	goto L16
L62:
	;
	goto L54
L63:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1496, 4))) = v242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 60, 4))) = int32(1)
	v249 = F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m, v19+int32(600), v91, l6, int32(0))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L13
	} else {
		goto L64
	}
L64:
	;
	if v249 == int32(0) {
		goto L44
	} else {
		goto L65
	}
L65:
	;
	v253 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 60, 4))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 688, 4))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 160, 4))) = v253
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 2))) = uint16(v253)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v253
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 16, 4))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 712, 4))) = v253
	v272 = l7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 176, 4))) = v272
	v275 = l7 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 168, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 164, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 172, 4))) = v272
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))))
	v281 = v279 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))) = uint8(v281)
	goto L66
L66:
	;
	v283 = F___pthread_mutex_lock(m, v137)
	mBase = m.M
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 1))))
	if v284 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v293 = F___pthread_mutex_unlock(m, v137)
	mBase = m.M
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 8)))
	v297 = base.AtomicLoad32_16u(m, v294, int32(178))
	v303 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v295, int32(2), int32(0), int32(10), l7, v19+int32(600))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L13
	} else {
		goto L70
	}
L68:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	if v286 != v287 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v289 = F___pthread_mutex_unlock(m, v137)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = int32(1500)
	goto L16
L70:
	;
	if v303 == int32(0) {
		goto L16
	} else {
		goto L71
	}
L71:
	;
	v311 = base.AtomicLoad32_16u(m, v303, int32(30))
	if v311 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 1))))
	if v345 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L73:
	;
	v316 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	base.AtomicStore32_16(m, v303, int32(30), v316)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v320 = base.AtomicLoad32_16u(m, v303, int32(178))
	if v320&int32(16) != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	goto L72
L77:
	;
	v325 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v325 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v327 = base.AtomicLoad32_16u(m, v303, int32(30))
	if v327 == int32(0) {
		goto L76
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v340 = base.AtomicRmwOr32_16u(m, v303, int32(178), int32(16))
	goto L76
L81:
	;
	v332 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v332-v327)&int32(65535)) <= base.Ui32(v325) {
		goto L76
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	F__ZN5mtr_t6commitEv(m, l7)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L13
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4))) = v381
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 92, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 96, 4)))
	v386 = F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m, v303, l2, v384, v385, l0, v383)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L13
	} else {
		goto L88
	}
L86:
	;
	v350 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 688, 4))) = v350
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 160, 4))) = v350
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 2))) = uint16(v350)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v350
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 16, 4))) = v350
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 712, 4))) = v350
	v367 = l7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 176, 4))) = v367
	v370 = l7 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 168, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 164, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 172, 4))) = v367
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))))
	v376 = v374 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))) = uint8(v376)
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = int32(1500)
	goto L16
L88:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 168, 4)))
	v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 64, 2))))
	if v389 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	F__ZN5mtr_t6commitEv(m, l7)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L13
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v429 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v422, l2, v19, v423&int32(1023), int32(-1), v19+int32(604))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L13
	} else {
		goto L94
	}
L92:
	;
	v392 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 688, 4))) = v392
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 160, 4))) = v392
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 2))) = uint16(v392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v392
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 16, 4))) = v392
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 712, 4))) = v392
	v409 = l7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 176, 4))) = v409
	v412 = l7 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 168, 4))) = v412
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 164, 4))) = v412
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 172, 4))) = v409
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))))
	v418 = v416 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))) = uint8(v418)
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = int32(1500)
	goto L16
L94:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v422&(v432-int32(1))&int32(65531) != int32(112) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 1))))
	if v440 != 0 {
		v139 = v422
		v141 = v429
		goto L45
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	goto L46
L98:
	;
	goto L97
L99:
	;
	v443 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 688, 4))) = v443
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 160, 4))) = v443
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 2))) = uint16(v443)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v443
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 16, 4))) = v443
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 712, 4))) = v443
	v460 = l7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 176, 4))) = v460
	v463 = l7 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 168, 4))) = v463
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 164, 4))) = v463
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 172, 4))) = v460
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))))
	v469 = v467 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))) = uint8(v469)
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = int32(1500)
	goto L16
L101:
	;
	goto L16
L102:
	;
	v591 = v501
	goto L1
L103:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4)))
	if v539 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	v524 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v519, int32(164), 4))), uint32(v524))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v519, int32(156), 4))), uint32(v524))
	v530 = int32(3)
	v532 = base.AtomicRmwSub32(m, v519, int32(32), v530)
	if v532 == v530 {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v519+int32(32))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L13
	} else {
		goto L106
	}
L106:
	;
	goto L103
L107:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4)))
	v591 = v580
	goto L1
L108:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4)))
	if v542 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v547 = v542
	goto L110
L110:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v539, v547)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L13
	} else {
		goto L112
	}
L111:
	;
	goto L107
L112:
	;
	if v561 != 0 {
		v547 = v561
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v591 = v61
	goto L1
}
func F__ZL16show_memory_usedP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v73 int64
	_ = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(4)
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1136, 8)))
	if l4 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v10 == int64(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v73 = v10
	goto L3
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v73
	return int32(0)
L4:
	;
	v15 = int32(27406220)
	v16 = F___pthread_mutex_lock(m, v15)
	mBase = m.M
	base.MemoryCopy(m, l3, int32(27404824), int32(1160))
	v21 = F___pthread_mutex_unlock(m, v15)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1136, 8))) = int64(0)
	v28 = int32(27402808)
	F___pthread_rwlock_rdlock(m, v28)
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402792, 0, 4)))
	if v31 == int32(27402796) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1136, 8)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1144, 8)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18919072, 0, 8)))
	v73 = v67 + (v68 + v70)
	goto L3
L7:
	;
	goto L6
L8:
	;
	F___pthread_rwlock_unlock(m, v28)
	mBase = m.M
	goto L7
L9:
	;
	if v31 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v38 = v31
	goto L11
L11:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 7544, 1))))
	if v42 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L8
L13:
	;
	F__Z13add_to_statusP17system_status_varS0_(m, l3, v38+int32(2784))
	mBase = m.M
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 3920, 8)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1136, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1136, 8))) = v48 + v49
	goto L15
L14:
	;
	goto L15
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 7404, 4)))
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1104, 4))) = v53 + int32(1)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v59 == int32(27402796) {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	if v59 != 0 {
		v38 = v59
		goto L11
	} else {
		goto L20
	}
L20:
	;
	goto L12
}
func F__ZL16update_insert_idP3THDP7set_var(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v71 int32
	_ = v71
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v5 != 0 {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
		if v6 != int64(0) {
			v40 = l0 + int32(10036)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10036, 4)))
			if v41 != 0 {
				v42 = v41
				for {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
					if v42 == int32(0) {
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v50 == int32(0) {
						} else {
							v54 = F_malloc_usable_size(m, v42)
							mBase = m.M
							v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
						}
					}
					F_dlfree(m, v42)
					mBase = m.M
					if v46 != 0 {
						v42 = v46
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v63, v63__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v40, int32(0), v63, v63__h)
			F__ZN23Discrete_intervals_list6appendEyyy(m, v40, v6, int64(-1), int64(0))
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10036, 4)))
			if v12 != 0 {
				v13 = v12
				for {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
					if v13 == int32(0) {
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v21 == int32(0) {
						} else {
							v25 = F_malloc_usable_size(m, v13)
							mBase = m.M
							v28 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v25))
						}
					}
					F_dlfree(m, v13)
					mBase = m.M
					if v17 != 0 {
						v13 = v17
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v34, v34__h = 0x0, 0x0
			v35 = int32(0)
			base.Simd_p_v128_store(m, l0+int32(10036), v35, v34, v34__h)
			return v35
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10036, 4)))
		if v12 != 0 {
			v13 = v12
			for {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
				if v13 == int32(0) {
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v21 == int32(0) {
					} else {
						v25 = F_malloc_usable_size(m, v13)
						mBase = m.M
						v28 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v25))
					}
				}
				F_dlfree(m, v13)
				mBase = m.M
				if v17 != 0 {
					v13 = v17
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v34, v34__h = 0x0, 0x0
		v35 = int32(0)
		base.Simd_p_v128_store(m, l0+int32(10036), v35, v34, v34__h)
		return v35
	}
}
