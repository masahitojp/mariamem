package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL14check_equalityP20Dep_analysis_contextPP15Dep_module_exprjP14Item_bool_funcP4ItemS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v53 int32
	_ = v53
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
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int64)(m, l4)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	return
L3:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v15&v17 == int64(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 236, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int64)(m, l5)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v23 < int64(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 396, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if v33 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 396, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 152, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 544, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32, int32) int32)(m, v39, l3, l5)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	if v42 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 68, 2))))
	if v45&int32(1) != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 460, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v49<<(uint(int32(2))%32))), 20, 4)))
	v55 = v53 + int32(12)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	if v56 == int32(0) {
		v100 = v55
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L15
L17:
	;
	F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E(m, l0, l1, l2, v131, l5, int32(0))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L2
	} else {
		goto L37
	}
L18:
	;
	goto L31
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 100, 2))))
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 2))))
	if base.Ui32(v60) < base.Ui32(v61) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v67 = v56
	goto L24
L21:
	;
	v85 = v60
	v86 = v56
	v88 = v55
	goto L22
L22:
	;
	if v85 == v61 {
		v131 = v86
		goto L17
	} else {
		goto L30
	}
L23:
	;
	v85 = v76
	v86 = v74
	v88 = v67 + int32(16)
	goto L22
L24:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v74 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v100 = v67 + int32(16)
	goto L18
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 2))))
	if base.Ui32(v76) < base.Ui32(v61) {
		v67 = v74
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	goto L23
L30:
	;
	v100 = v88
	goto L18
L31:
	;
	v105 = m.G1
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(372))), 0, 4)))
	goto L34
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(16829376)
	v122 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))) = uint8(v122)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v110
	v131 = v110
	goto L17
L33:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L36
	}
L34:
	;
	v110 = F_thd_alloc(m, v108, int32(24))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	goto L1
}
func F__ZL14create_polygonPc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16764648)
	return l0
}
func F__ZL14discover_namesP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 280, 4)))
	if v10 == int32(0) {
		v37 = int32(0)
		return v37
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v19 = m.T0[v10].(func(*base.Module, int32, int32, int32, int32) int32)(m, v9, v17, v18, v13)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 != 0 {
				v37 = int32(1)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 280, 4)))
				if v23 == int32(3287) {
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v26 + (v29 - v15)
				}
				v37 = int32(0)
			}
			return v37
		}
	}
}
func F__ZL14dtype_sql_namejjjPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v18 = int32(8951523)
	switch l0 - int32(1) {
	case 0, 11:
		v44 = int32(8745159)
		if l1&int32(256) != 0 {
			v49 = int32(8759515)
		} else {
			v49 = int32(8951523)
		}
		if l2 == int32(0) {
			v79 = v49
			v80 = v18
			v82 = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
			v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				v95 = v88
				m.G0 = v13 + int32(32)
				return v95
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v49
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(8951523)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v44
			v60 = F_snprintf(m, l3, l4, int32(8505699), v13+int32(16))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				v95 = v60
				m.G0 = v13 + int32(32)
				return v95
			}
		}
	case 1, 12:
		v44 = int32(8745168)
		if l1&int32(256) != 0 {
			v49 = int32(8759515)
		} else {
			v49 = int32(8951523)
		}
		if l2 == int32(0) {
			v79 = v49
			v80 = v18
			v82 = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
			v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				v95 = v88
				m.G0 = v13 + int32(32)
				return v95
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v49
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(8951523)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v44
			v60 = F_snprintf(m, l3, l4, int32(8505699), v13+int32(16))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				v95 = v60
				m.G0 = v13 + int32(32)
				return v95
			}
		}
	case 2:
		v44 = int32(8718244)
		if l1&int32(256) != 0 {
			v49 = int32(8759515)
		} else {
			v49 = int32(8951523)
		}
		if l2 == int32(0) {
			v79 = v49
			v80 = v18
			v82 = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
			v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				v95 = v88
				m.G0 = v13 + int32(32)
				return v95
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v49
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(8951523)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v44
			v60 = F_snprintf(m, l3, l4, int32(8505699), v13+int32(16))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				v95 = v60
				m.G0 = v13 + int32(32)
				return v95
			}
		}
	case 3:
		v44 = int32(8718241)
		if l1&int32(256) != 0 {
			v49 = int32(8759515)
		} else {
			v49 = int32(8951523)
		}
		if l2 == int32(0) {
			v79 = v49
			v80 = v18
			v82 = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
			v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				v95 = v88
				m.G0 = v13 + int32(32)
				return v95
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v49
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(8951523)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v44
			v60 = F_snprintf(m, l3, l4, int32(8505699), v13+int32(16))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				v95 = v60
				m.G0 = v13 + int32(32)
				return v95
			}
		}
	case 4:
		v34 = l2 - int32(9)
		if base.Ui32(int32(3)) < base.Ui32(v34) {
			v41 = int32(8749509)
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34<<(uint(int32(2))%32))), 16872108, 4)))
			v41 = v40
		}
		v71 = int32(8951523)
		v72 = v41
		if l1&int32(256) != 0 {
			v78 = int32(8759515)
		} else {
			v78 = int32(8951523)
		}
		v79 = v78
		v80 = v71
		v82 = v72
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
		v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
		mBase = m.M
		v89 = m.ExcPending
		if v89 != 0 {
			return int32(0)
		} else {
			v95 = v88
			m.G0 = v13 + int32(32)
			return v95
		}
	case 5:
		v22 = l2 - int32(1)
		if base.Ui32(int32(7)) < base.Ui32(v22) {
			v65 = int32(8749509)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32))), 16872076, 4)))
			v65 = v28
		}
		if l1&int32(512) != 0 {
			v70 = int32(8792923)
		} else {
			v70 = int32(8951523)
		}
		v71 = v70
		v72 = v65
		if l1&int32(256) != 0 {
			v78 = int32(8759515)
		} else {
			v78 = int32(8951523)
		}
		v79 = v78
		v80 = v71
		v82 = v72
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
		v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
		mBase = m.M
		v89 = m.ExcPending
		if v89 != 0 {
			return int32(0)
		} else {
			v95 = v88
			m.G0 = v13 + int32(32)
			return v95
		}
	default:
		v44 = int32(8749509)
		if l1&int32(256) != 0 {
			v49 = int32(8759515)
		} else {
			v49 = int32(8951523)
		}
		if l2 == int32(0) {
			v79 = v49
			v80 = v18
			v82 = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
			v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				v95 = v88
				m.G0 = v13 + int32(32)
				return v95
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v49
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(8951523)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v44
			v60 = F_snprintf(m, l3, l4, int32(8505699), v13+int32(16))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				v95 = v60
				m.G0 = v13 + int32(32)
				return v95
			}
		}
	case 8:
		v65 = int32(8730591)
		if l1&int32(512) != 0 {
			v70 = int32(8792923)
		} else {
			v70 = int32(8951523)
		}
		v71 = v70
		v72 = v65
		if l1&int32(256) != 0 {
			v78 = int32(8759515)
		} else {
			v78 = int32(8951523)
		}
		v79 = v78
		v80 = v71
		v82 = v72
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
		v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
		mBase = m.M
		v89 = m.ExcPending
		if v89 != 0 {
			return int32(0)
		} else {
			v95 = v88
			m.G0 = v13 + int32(32)
			return v95
		}
	case 9:
		v65 = int32(8779917)
		if l1&int32(512) != 0 {
			v70 = int32(8792923)
		} else {
			v70 = int32(8951523)
		}
		v71 = v70
		v72 = v65
		if l1&int32(256) != 0 {
			v78 = int32(8759515)
		} else {
			v78 = int32(8951523)
		}
		v79 = v78
		v80 = v71
		v82 = v72
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
		v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
		mBase = m.M
		v89 = m.ExcPending
		if v89 != 0 {
			return int32(0)
		} else {
			v95 = v88
			m.G0 = v13 + int32(32)
			return v95
		}
	case 13:
		v71 = v18
		v72 = int32(8717702)
		if l1&int32(256) != 0 {
			v78 = int32(8759515)
		} else {
			v78 = int32(8951523)
		}
		v79 = v78
		v80 = v71
		v82 = v72
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v79
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v80
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v82
		v88 = F_snprintf(m, l3, l4, int32(8505684), v13)
		mBase = m.M
		v89 = m.ExcPending
		if v89 != 0 {
			return int32(0)
		} else {
			v95 = v88
			m.G0 = v13 + int32(32)
			return v95
		}
	}
}
func F__ZL14fix_autocommitP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v12 int64
	_ = v12
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int64
	_ = v84
	var v90 int32
	_ = v90
	if l2 == int32(2) {
		v7 = int32(27400784)
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27400784, 0, 8)))
		v12 = int64(524288)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27400784, 0, 8))) = v9<<(uint(int64(11))%64)&v12 | v9&int64(-524289) ^ v12
		return int32(0)
	} else {
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
		v24 = v22 & int64(524544)
		if v24 != int64(0) {
			if v24 != int64(524544) {
				v90 = int32(0)
				return v90
			} else {
				v30 = F__Z17trans_commit_stmtP3THD(m, l1)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v30 == int32(0) {
						v36 = F__Z12trans_commitP3THD(m, l1)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							if v36 == int32(0) {
								v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v54 & int64(-43515905)
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
								v59 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 1))) = uint8(v59)
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4))) = v62 & int32(-9)
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v66 | int32(2)
								return v59
							} else {
								v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v40 & int64(-257)
								v44 = int32(1)
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
								if v45&v44 != 0 {
									v90 = v44
									return v90
								} else {
									F__ZN11MDL_context27release_transactional_locksEP3THD(m, l1+int32(296))
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										return int32(1)
									}
								}
							}
						}
					} else {
						v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v40 & int64(-257)
						v44 = int32(1)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
						if v45&v44 != 0 {
							v90 = v44
							return v90
						} else {
							F__ZN11MDL_context27release_transactional_locksEP3THD(m, l1+int32(296))
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								return int32(1)
							}
						}
					}
				}
			}
		} else {
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
			v73 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 1))) = uint8(v73)
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4))) = v76 & int32(-9)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v80 & int32(-3)
			v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v84 | int64(524288)
			v90 = v73
			return v90
		}
	}
}
func F__ZL14fts_drop_tableP5trx_tPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4))) = l1
	v15 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, l1, int32(1), int32(15))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(160)
	return v159
L2:
	;
	return int32(0)
L3:
	;
	if v15 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v159 = int32(1000)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v24 = base.AtomicRmwSub32(m, v15, int32(352), int32(1))
	if l2 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	F__ZN2ib5errorD2Ev(m, v75)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L2
	} else {
		goto L47
	}
L8:
	;
	v110 = F__ZN5trx_t10drop_tableERK12dict_table_t(m, l0, v15)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L2
	} else {
		goto L33
	}
L9:
	;
	v27 = int32(0)
	v30 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v27, int32(512), v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	if v30 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v30
	goto L13
L12:
	;
	goto L13
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	v42 = F__Z35dict_mem_create_temporary_tablenameP16mem_block_info_tPKcy(m, v30, v40, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v46 = F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk(m, v44, v42, l0, int32(0))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	if v48 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v50 = v48
	goto L19
L17:
	;
	goto L18
L18:
	;
	if v46 == int32(0) {
		goto L8
	} else {
		goto L23
	}
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v30, v50)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L2
	} else {
		goto L21
	}
L20:
	;
	goto L18
L21:
	;
	if v56 != 0 {
		v50 = v56
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v69 = v10 + int32(12)
	base.MemoryFill(m, v69, int32(0), int32(140))
	v75 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v69)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8923222)
	goto L25
L25:
	;
	v81 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v75, v10+int32(156))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v96 = int32(m.ExcTag)
	v97 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5errorD2Ev(m, v75)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L2
	} else {
		goto L32
	}
L28:
	;
	v85 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v81, v10+int32(152))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8928244)
	v91 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v85, v10+int32(156))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v93 = F__ZN2ib6loggerlsE7dberr_t(m, v91, v46)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	goto L7
L32:
	;
	{
		m.ExcTag = uint32(v96)
		m.ExcVals[0] = uint64(v97)
		m.ExcPending = 1
	}
	goto L2
L33:
	;
	if v110 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v159 = int32(0)
	goto L1
L35:
	;
	goto L36
L36:
	;
	v116 = v10 + int32(12)
	base.MemoryFill(m, v116, int32(0), int32(140))
	v122 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v116)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L2
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8922698)
	goto L38
L38:
	;
	v128 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v122, v10+int32(156))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	F__ZN2ib5errorD2Ev(m, v122)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L2
	} else {
		goto L46
	}
L40:
	;
	v143 = int32(m.ExcTag)
	v144 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5errorD2Ev(m, v122)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L2
	} else {
		goto L45
	}
L41:
	;
	v132 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v128, v15+int32(12))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8928244)
	v138 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v132, v10+int32(156))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v140 = F__ZN2ib6loggerlsE7dberr_t(m, v138, v110)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	goto L39
L45:
	;
	{
		m.ExcTag = uint32(v143)
		m.ExcVals[0] = uint64(v144)
		m.ExcPending = 1
	}
	goto L2
L46:
	;
	v159 = v110
	goto L1
L47:
	;
	v159 = v46
	goto L1
}
func F__ZL14get_field_namePKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
	return v8
}
func F__ZL14invalidate_rqpPK4ItemPv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	if l0 == int32(0) {
		return
	} else {
		if base.B2i32(l0 == l1)&base.B2i32(l1 != int32(0)) != 0 {
			return
		} else {
			v12 = F___dynamic_cast(m, l0, int32(16263628), int32(16274956), int32(-2))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				if v12 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
				}
				return
			}
		}
	}
}
func F__ZL14join_read_nextP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
	v7 = F__ZN7handler13ha_index_nextEPh(m, v5, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = F__Z12report_errorP5TABLEi(m, v11, v7)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v12
				return v14
			}
		} else {
			v14 = int32(0)
			return v14
		}
	}
}
func F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v43 int32
	_ = v43
	var v51 int64
	_ = v51
	var v89 int32
	_ = v89
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v108 int32
	_ = v108
	var v116 int64
	_ = v116
	var v153 int32
	_ = v153
	v4 = l3
	v5 = l4
	v9 = m.G0
	if l6 == int32(0) {
		v13 = F_alloc_root(m, l0, int32(144))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v13 == int32(0) {
				return int32(0)
			} else {
				v107, v107__h = 0x0, 0x0
				v108 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v108
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16038456)
				v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v116
				base.Simd_p_v128_store(m, v13, int32(40), v107, v107__h)
				base.Simd_p_v128_store(m, v13, int32(56), v107, v107__h)
				base.Simd_p_v128_store(m, v13, int32(72), v107, v107__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 103, 1))) = uint8(v108)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))) = uint8(v4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = int32(10)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 89, 1))) = uint8(v108)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 1))) = uint8(v5)
				base.Simd_p_v128_store(m, v13, int32(116), v107, v107__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v108
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = base.B2i32(l2 == v108)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v108
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 2))) = uint16(v108)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v108
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(8951523)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16049824)
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v153 | int32(128)
				return v13
			}
		}
	} else {
		v24 = F_alloc_root(m, l0, int32(152))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v9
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
			if v24 == int32(0) {
				return int32(0)
			} else {
				if base.Ui32(int32(30)) < base.Ui32(l6) {
					v39 = int32(6)
				} else {
					v39 = l6
				}
				v42, v42__h = 0x0, 0x0
				v43 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v43
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16038456)
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = v51
				base.Simd_p_v128_store(m, v24, int32(40), v42, v42__h)
				base.Simd_p_v128_store(m, v24, int32(56), v42, v42__h)
				base.Simd_p_v128_store(m, v24, int32(72), v42, v42__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 103, 1))) = uint8(v43)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 102, 1))) = uint8(v4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v39 + int32(11)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 89, 1))) = uint8(v43)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 1))) = uint8(v5)
				base.Simd_p_v128_store(m, v24, int32(116), v42, v42__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4))) = v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = base.B2i32(l2 == v43)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4))) = v43
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 2))) = uint16(v43)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = int32(8951523)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 140, 2))) = uint16(v39)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16050484)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v89 | int32(128)
				v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v39)<<(uint(int32(3))%32))), 18548192, 8)))
				v99 = base.I64_div_s(int64(3020400000000), v98)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 8))) = v99
				return v24
			}
		}
	}
}
func F__ZL14timer_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, v3, int32(27567936))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZL14yy_fatal_errorPKc(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = l0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v11 = F_fprintf(m, v9, int32(8934758), v5)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701261), int32(2519))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
