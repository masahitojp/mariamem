package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9FT_SELECT5cloneEPb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	v5 = m.G0
	v7 = F__Znwm(m, int32(208))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		v32 = int32(0)
		v33 = int32(m.ExcTag)
		v34 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		if v32 == int32(0) {
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v40 == int32(0) {
			} else {
				v44 = F_malloc_usable_size(m, v32)
				mBase = m.M
				v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
			}
		}
		F_dlfree(m, v32)
		mBase = m.M
		{
			m.ExcTag = uint32(v33)
			m.ExcVals[0] = uint64(v34)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v14 = F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m, v7, v9, v10, v11, int32(1), int32(0), l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			v32 = v7
			v33 = int32(m.ExcTag)
			v34 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			if v32 == int32(0) {
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v40 == int32(0) {
				} else {
					v44 = F_malloc_usable_size(m, v32)
					mBase = m.M
					v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
				}
			}
			F_dlfree(m, v32)
			mBase = m.M
			{
				m.ExcTag = uint32(v33)
				m.ExcVals[0] = uint64(v34)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16764812)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 264, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				v23 = int32(m.ExcTag)
				v24 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v5
				v27 = F__ZN18QUICK_RANGE_SELECTD2Ev(m, v14)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					v32 = v7
				} else {
					{
						m.ExcTag = uint32(v23)
						m.ExcVals[0] = uint64(v24)
						m.ExcPending = 1
					}
					v32 = v7
				}
				v33 = int32(m.ExcTag)
				v34 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v5
				if v32 == int32(0) {
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v40 == int32(0) {
					} else {
						v44 = F_malloc_usable_size(m, v32)
						mBase = m.M
						v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
					}
				}
				F_dlfree(m, v32)
				mBase = m.M
				{
					m.ExcTag = uint32(v33)
					m.ExcVals[0] = uint64(v34)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				return v14
			}
		}
	}
}
func F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 float64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 float64
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 float64
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v135 float64
	_ = v135
	var v136 float64
	_ = v136
	var v137 int32
	_ = v137
	var v147 float64
	_ = v147
	var v148 float64
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v187 int32
	_ = v187
	v7 = float64(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v13 != int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v187
L2:
	;
	v16 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
	v187 = v16
	goto L1
L3:
	;
	goto L4
L4:
	;
	v19 = F_json_scan_next(m, l1)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v155 = F__ZN13Binary_string11realloc_rawEm(m, l3+int32(4), v152+int32(17))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L7
	} else {
		goto L47
	}
L6:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v137 == int32(0) {
		v147 = v135
		v148 = v136
		goto L5
	} else {
		goto L46
	}
L7:
	;
	return int32(0)
L8:
	;
	if v19 != 0 {
		v135 = v7
		v136 = v7
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v23 == int32(5) {
		v135 = v7
		v136 = v7
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v26 = F_json_read_value(m, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L7
	} else {
		goto L14
	}
L11:
	;
	v135 = v40
	v136 = v7
	goto L6
L12:
	;
	if v104 == int32(0) {
		v147 = v40
		v148 = v62
		goto L5
	} else {
		goto L45
	}
L13:
	;
	v187 = int32(1)
	goto L1
L14:
	;
	if v26 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v28 != int32(4) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(1)
	goto L13
L17:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v31, v32, v33, v11+int32(8), v11+int32(12))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v42 != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v43 = F_json_scan_next(m, l1)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	if v43 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v45 == int32(5) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v48 = F_json_read_value(m, l1)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	if v48 != 0 {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v50 != int32(4) {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 104, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 72, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v53, v54, v55, v11+int32(8), v11+int32(12))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L7
	} else {
		goto L26
	}
L26:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v64 != 0 {
		goto L16
	} else {
		goto L27
	}
L27:
	;
	v65 = F_json_scan_next(m, l1)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	if v65 != 0 {
		v135 = v40
		v136 = v62
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v72 = int32(2)
	goto L30
L30:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v76 != int32(5) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v104 != 0 {
		goto L12
	} else {
		goto L42
	}
L32:
	;
	v79 = F_json_read_value(m, l1)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	v102 = v72
	goto L34
L34:
	;
	goto L31
L35:
	;
	if v79 != 0 {
		goto L13
	} else {
		goto L36
	}
L36:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v81 != int32(4) {
		goto L16
	} else {
		goto L37
	}
L37:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 104, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 72, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v84, v85, v86, v11+int32(8), v11+int32(12))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v95 != 0 {
		goto L16
	} else {
		goto L39
	}
L39:
	;
	v97 = v72 + int32(1)
	v98 = F_json_scan_next(m, l1)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L7
	} else {
		goto L40
	}
L40:
	;
	if v98 == int32(0) {
		v72 = v97
		goto L30
	} else {
		goto L41
	}
L41:
	;
	v102 = v97
	goto L34
L42:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L43
	}
L43:
	;
	if base.Ui32(v102) < base.Ui32(int32(3)) {
		goto L12
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(4)
	v187 = int32(1)
	goto L1
L45:
	;
	v187 = int32(1)
	goto L1
L46:
	;
	v187 = int32(1)
	goto L1
L47:
	;
	if v155 != 0 {
		v187 = int32(1)
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v161 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v152+int32(16))), 0, 1))) = uint8(v161)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v164)), 0, 8))) = v147
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v168 = int32(8)
	v169 = v167 + v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v169
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v169)), 0, 8))) = v148
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v174 + v168
	v187 = v161
	goto L1
}
func F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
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
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	goto L1
L1:
	;
	v7 = int32(27587584)
	goto L7
L2:
	;
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L2
L5:
	;
	v28 = v26
	goto L4
L6:
	;
	v26 = int32(10)
	goto L5
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	switch v14&int32(2147483647) - int32(2147483646) {
	case 0:
		v26 = int32(6)
		goto L5
	case 1:
		goto L6
	default:
		goto L9
	}
L8:
	;
	v28 = int32(0)
	goto L4
L9:
	;
	v22 = base.AtomicRmwCmpxchg32(m, v7, int32(0), v14, v14+int32(1))
	if v22 != v14 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27587584))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v45)
	v47 = int32(2)
	v51 = base.I32_div_u_s(v46, int32(15))
	v56 = v44 + v46<<(uint(v47)%32) + v51<<(uint(v47)%32) + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v56
	v59 = v56 & int32(-64)
	v60 = int32(0)
	v63 = base.AtomicRmwCmpxchg32(m, v59, v60, v60, int32(-2147483648))
	if v63 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	goto L13
L16:
	;
	v65 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v66 = int32(0)
	v69 = base.AtomicRmwCmpxchg32(m, v59, v66, v66, int32(-2147483648))
	if v69 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	return l0
L19:
	;
	goto L22
L20:
	;
	goto L21
L21:
	;
	v89 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L18
L22:
	;
	v78 = F___pthread_cond_timedwait(m, int32(27587640), int32(27587616), int32(0))
	mBase = m.M
	goto L24
L23:
	;
	goto L21
L24:
	;
	v79 = int32(0)
	v82 = base.AtomicRmwCmpxchg32(m, v59, v79, v79, int32(-2147483648))
	if v82 != 0 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
}
func F__ZN9MYSQL_LOG13generate_nameEPKcS1_bPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l2 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v5 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v8 = F_strlen(m, l1)
	mBase = m.M
	v9 = int32(511) - v8
	if v9 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L4
L6:
	;
	v37 = F_fn_format(m, l3, l3, int32(8953159), l1, int32(3))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	goto L6
L8:
	;
	v11 = l3
	v12 = int32(27398944)
	v13 = v9
	goto L11
L9:
	;
	v25 = l3
	goto L10
L10:
	;
	v29 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v29)
	goto L7
L11:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v15)
	if v15 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L12:
	;
	v25 = v20
	goto L10
L13:
	;
	v19 = int32(1)
	v20 = v11 + v19
	v24 = v13 - v19
	if v24 != 0 {
		v11 = v20
		v12 = v12 + v19
		v13 = v24
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	return int32(0)
L16:
	;
	return v37
L17:
	;
	return l0
L18:
	;
	goto L19
L19:
	;
	v48 = F_strrchr(m, l0, int32(47))
	mBase = m.M
	if v48 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v54 = v53 - l0
	if base.Ui32(int32(511)) <= base.Ui32(v54) {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v49 = v48
	goto L23
L22:
	;
	v49 = l0
	goto L23
L23:
	;
	v51 = F_strchr(m, v49, int32(46))
	mBase = m.M
	if v51 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v53 = v51
	goto L26
L25:
	;
	v52 = F_strend(m, v49)
	mBase = m.M
	v53 = v52
	goto L26
L26:
	;
	goto L20
L27:
	;
	v57 = int32(511)
	goto L29
L28:
	;
	v57 = v54
	goto L29
L29:
	;
	if v57 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	return l3
L31:
	;
	goto L30
L32:
	;
	v59 = l3
	v60 = l0
	v61 = v57
	goto L35
L33:
	;
	v73 = l3
	goto L34
L34:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v77)
	goto L31
L35:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v63)
	if v63 == int32(0) {
		goto L31
	} else {
		goto L37
	}
L36:
	;
	v73 = v68
	goto L34
L37:
	;
	v67 = int32(1)
	v68 = v59 + v67
	v72 = v61 - v67
	if v72 != 0 {
		v59 = v68
		v60 = v60 + v67
		v61 = v72
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
}
func F__ZN9Opt_hints13check_unfixedEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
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
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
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
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	v3 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v14 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = m.G0
	v19 = v17 + int32(-64)
	m.G0 = v19
	v21 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v21
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v19, int32(44), v23, v23__h)
	v26 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 2))) = uint16(v26)
	base.Simd_p_v128_store(m, v19, int32(20), v23, v23__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 2))) = uint16(v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v21
	goto L5
L2:
	;
	goto L3
L3:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v247 == v248 {
		goto L73
	} else {
		goto L74
	}
L4:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))))
	if v217 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	m.T0[v38].(func(*base.Module, int32, int32, int32))(m, l0, l1, v17+int32(-24))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v184 = int32(m.ExcTag)
	v185 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))))
	if v188 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L8:
	;
	v49 = v3
	goto L9
L9:
	;
	if base.Ui32(int32(22)) <= base.Ui32(v49) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))))
	if v60 != int32(1) {
		goto L4
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v75 = base.I64_extend_i32_u(v49)
	if base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(v75)%64)))&int32(1) != 0 {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))) = uint8(v63)
	goto L15
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	F_my_free(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L7
	} else {
		goto L19
	}
L18:
	;
	goto L4
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v80 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v80
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v82)>>(uint(v75)%64)))&int32(1) == v80 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v49 = v49 + int32(1)
	goto L9
L23:
	;
	v93 = F__ZN6String6appendEPKcm(m, v17+int32(-48), int32(8714371), int32(3))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L7
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v98 = v49 * int32(12)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 27752352, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 27752356, 4)))
	v101 = F__ZN6String6appendEPKcm(m, v17+int32(-48), v99, v100)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L7
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v112 = int32(1000)
	v115 = base.I32_div_u_s(v110-v112, v112)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v115<<(uint(int32(2))%32))), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 24, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v125 = base.I32_rem_u_s(v122, int32(1000))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v125<<(uint(int32(2))%32))), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	if v131 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	if v146 != 0 {
		goto L41
	} else {
		goto L42
	}
L32:
	;
	v141 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v139)), 0, 1))) = uint8(v141)
	goto L31
L33:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
	if base.Ui32(v130) < base.Ui32(v132) {
		v139 = v131
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v136 = F__ZN13Binary_string11realloc_rawEm(m, v17+int32(-20), v130+int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L7
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	if v136 != 0 {
		goto L31
	} else {
		goto L38
	}
L38:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v139 = v138
	goto L32
L39:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v145
	F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v105, v129, v19)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L7
	} else {
		goto L47
	}
L40:
	;
	v156 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v154)), 0, 1))) = uint8(v156)
	goto L39
L41:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	if base.Ui32(v144) < base.Ui32(v147) {
		v154 = v146
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v151 = F__ZN13Binary_string11realloc_rawEm(m, v17+int32(-44), v144+int32(1))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L7
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	if v151 != 0 {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	v154 = v153
	goto L40
L47:
	;
	goto L22
L48:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))) = uint8(v191)
	goto L51
L49:
	;
	goto L50
L50:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))))
	if v202 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	F_my_free(m, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L50
L53:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	return
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	v205 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))) = uint8(v205)
	goto L60
L58:
	;
	goto L59
L59:
	;
	{
		m.ExcTag = uint32(v184)
		m.ExcVals[0] = uint64(v185)
		m.ExcPending = 1
	}
	goto L55
L60:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	F_my_free(m, v207)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L55
	} else {
		goto L64
	}
L63:
	;
	goto L61
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))) = uint8(v220)
	goto L68
L66:
	;
	goto L67
L67:
	;
	m.G0 = v19 - int32(-64)
	goto L3
L68:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	F_my_free(m, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L55
	} else {
		goto L72
	}
L71:
	;
	goto L69
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	return
L74:
	;
	if v247 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v255 = int32(0)
	v265 = v3
	goto L76
L76:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v255)), 0, 4)))
	F__ZN9Opt_hints13check_unfixedEP3THD(m, v268, l1)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L55
	} else {
		goto L78
	}
L77:
	;
	goto L73
L78:
	;
	v274 = v265 + int32(1)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v274) < base.Ui32(v275) {
		v255 = v255 + int32(4)
		v265 = v274
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
}
func F__ZN9Opt_hints8is_fixedE14opt_hints_enum(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	return base.B2i32(v3 == int32(1))
}
func F__ZN9StatementC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	v2 = int32(0)
	v5 = m.G0
	v6 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v6
	v8 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v8
	v14, v14__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(80), v14, v14__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 8))) = v8
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(16782352)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16782328)
	v29 = int32(0)
	v31 = l0 + int32(124)
	v34 = int32(16)
	v37 = F_init_dynamic_array2(m, v29, v31, int32(4), v29, v34, v34, v29)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		v62 = int32(m.ExcTag)
		v63 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		F__ZN6StringD2Ev(m, l0+int32(76))
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
		} else {
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v71 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v70
			} else {
			}
			if v70 != 0 {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v73
			} else {
			}
			{
				m.ExcTag = uint32(v62)
				m.ExcVals[0] = uint64(v63)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v39 = int32(0)
		v44 = int32(16)
		v47 = F_init_dynamic_array2(m, v39, l0+int32(152), int32(4), v39, v44, v44, v39)
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			v49 = int32(m.ExcTag)
			v50 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			F_delete_dynamic(m, v31)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					v62 = int32(m.ExcTag)
					v63 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v5
					F__ZN6StringD2Ev(m, l0+int32(76))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v71 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v70
						} else {
						}
						if v70 != 0 {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v73
						} else {
						}
						{
							m.ExcTag = uint32(v62)
							m.ExcVals[0] = uint64(v63)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v49)
					m.ExcVals[0] = uint64(v50)
					m.ExcPending = 1
				}
				v62 = int32(m.ExcTag)
				v63 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v5
				F__ZN6StringD2Ev(m, l0+int32(76))
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v71 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v70
					} else {
					}
					if v70 != 0 {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v73
					} else {
					}
					{
						m.ExcTag = uint32(v62)
						m.ExcVals[0] = uint64(v63)
						m.ExcPending = 1
					}
				}
				return int32(0)
			}
		} else {
			return l0
		}
	}
}
func F__ZN9TRP_RANGE10make_quickEP5PARAMbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 float64
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v9 = F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root(m, l1, v5, v6, v7, v8, l3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v13
			v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v15
		} else {
		}
		return v9
	}
}
func F__ZN9base_list4copyEPKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v6 == int32(0) {
		v53 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
		v59 = l0
		v62 = base.B2i32(v6 != v53)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(18586424)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59
		return v62
	} else {
		v11 = F_alloc_root(m, l2, v6<<(uint(int32(3))%32))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v11
			if v11 == int32(0) {
				v53 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
				v59 = l0
				v62 = base.B2i32(v6 != v53)
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if base.Ui32(int32(2)) <= base.Ui32(v18) {
					v24 = v20
					v25 = v11
					for {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
						v29 = int32(8)
						v30 = v25 + v29
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v30
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(4))), 0, 4))) = v28
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if base.Ui32(v30) < base.Ui32(v36+v37<<(uint(int32(3))%32)-v29) {
							v24 = v35
							v25 = v30
							continue
						} else {
							break
						}
						break
					}
					v45 = v35
					v46 = v30
				} else {
					v45 = v20
					v46 = v11
				}
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v49
				v59 = v46
				v62 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59
			return v62
		}
	}
}
func F__ZN9mtr_buf_t4pushEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = l1
	v14 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 516, 4)))
	v23 = int32(508)
	if base.Ui32(v23) <= base.Ui32(v14) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v26 = v23
	goto L8
L7:
	;
	v26 = v14
	goto L8
L8:
	;
	v27 = v22 + v26
	if base.Ui32(int32(509)) <= base.Ui32(v27) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v30 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v82 = v21
	v83 = v27
	v84 = v22
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = v83
	if v26 != 0 {
		goto L24
	} else {
		goto L25
	}
L12:
	;
	v33 = int32(0)
	v36 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v33, int32(520), v33)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v47 = v30
	goto L14
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(24))), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(36))), 0, 4)))
	v56 = v54 + int32(520)
	if base.Ui32(v51) < base.Ui32(v56) {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	return
L16:
	;
	if v36 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v36
	goto L19
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v36
	v47 = v36
	goto L14
L20:
	;
	v59 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, int32(520))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L15
	} else {
		goto L23
	}
L21:
	;
	v66 = v48
	v67 = v54
	v68 = v56
	goto L22
L22:
	;
	v69 = v66 + v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 516, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(36))), 0, 4))) = v68
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = l0 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v75
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 516, 4)))
	v82 = v69
	v83 = v80 + v26
	v84 = v80
	goto L11
L23:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(36))), 0, 4)))
	v66 = v59
	v67 = v63
	v68 = v63 + int32(520)
	goto L22
L24:
	;
	base.MemoryCopy(m, v82+v84+int32(8), v13, v26)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v92 = v14 - v26
	if v92 != 0 {
		v13 = v13 + v26
		v14 = v92
		goto L4
	} else {
		goto L27
	}
L27:
	;
	goto L5
}
