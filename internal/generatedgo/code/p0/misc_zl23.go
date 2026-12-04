package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL23create_group_by_handlerP3THDP5Query(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v9 != 0 {
		v127 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v127
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v10 != 0 {
		v127 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v11 != 0 {
		v127 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v14 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = v14
	v20 = v13
	goto L8
L6:
	;
	goto L7
L7:
	;
	v101 = F__Znwm(m, int32(56))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L10
	} else {
		goto L39
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	if v24 != int32(2) {
		v127 = v3
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 868, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v32 != int32(2) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 868, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L10
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L10
	} else {
		goto L20
	}
L17:
	;
	if v38 != 0 {
		v127 = v3
		goto L1
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 != 0 {
		v17 = v92
		v20 = v91
		goto L8
	} else {
		goto L38
	}
L20:
	;
	if v44 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 868, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L10
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 152, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 148, 4)))
	if v55 != v57 {
		v127 = v3
		goto L1
	} else {
		goto L28
	}
L24:
	;
	if v48 != 0 {
		v127 = v3
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 248, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	if v52 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v127 = v3
	goto L1
L28:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8537551, 0, 1))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v64 == int32(0) {
		v87 = v63
		v88 = v64
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v88-v87 != 0 {
		v127 = v3
		goto L1
	} else {
		goto L37
	}
L30:
	;
	goto L29
L31:
	;
	if v63 != v64 {
		v87 = v63
		v88 = v64
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v72 = v59 + int32(1)
	v73 = int32(8537552)
	goto L33
L33:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v77 == int32(0) {
		v87 = v76
		v88 = v77
		goto L30
	} else {
		goto L35
	}
L34:
	;
	v87 = v76
	v88 = v77
	goto L30
L35:
	;
	v80 = int32(1)
	if v76 == v77 {
		v72 = v72 + v80
		v73 = v73 + v80
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	goto L19
L38:
	;
	goto L9
L39:
	;
	v103 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16882952)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749832, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 44, 4))) = v111
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 40, 4))) = v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v117, v117__h = base.Simd_p_v128_load(m, v115, v103)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8))) = int64(-1)
	base.Simd_p_v128_store(m, v101, int32(16), v117, v117__h)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 1))) = uint8(v122)
	v127 = v101
	goto L1
}
func F__ZL23create_json_schema_typeP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(40))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v16)
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v18
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16747724)
		} else {
		}
		return v6
	}
}
func F__ZL23fk_check_column_changesP3THDPK5TABLEP10Alter_infoP19st_foreign_key_infoPPKcb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v65 int64
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v6
	if l4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v209
	return v200
L2:
	;
	v18 = int32(44)
	goto L4
L3:
	;
	v18 = int32(32)
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v18)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v26 = l4 ^ int32(1)
	v34 = v6
	v35 = v21
	v36 = v20
	goto L8
L6:
	;
	v187 = v6
	goto L7
L7:
	;
	return v187
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v41 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v187 = int32(0)
	goto L7
L10:
	;
	v200 = int32(3)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v49 = v41
	v50 = v40
	goto L14
L13:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 24, 8)))
	v88 = int64(32)
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 8)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v86), base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(v88)%64))), base.I32_wrap_i64(v91), base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(v88)%64))), int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L19
	} else {
		goto L23
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
	if v58 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v200 = int32(3)
	goto L1
L16:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 8)))
	v62 = int64(32)
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v60), base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v62)%64))), base.I32_wrap_i64(v65), base.I32_wrap_i64(int64(base.Ui64(v65)>>(uint(v62)%64))), int32(0))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	if v82 != 0 {
		v49 = v82
		v50 = v81
		goto L14
	} else {
		goto L22
	}
L19:
	;
	return int32(0)
L20:
	;
	if v74 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	goto L15
L23:
	;
	if v100 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v200 = int32(2)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 4))) = v103 & int32(-513)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 484, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32) int32)(m, v85, v49)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 4))) = v103
	v112 = int32(1)
	if v109 == int32(0) {
		v200 = v112
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if v22&int64(6291456) == int64(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	if v181 != 0 {
		v34 = v34 + int32(1)
		v35 = v181
		v36 = v180
		goto L8
	} else {
		goto L48
	}
L30:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 96, 4)))
	if (v117^v103)&int32(1) == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if (v103|v26)&int32(1) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if v128 != int32(3) {
		goto L29
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if v103&v26 != int32(1) {
		goto L29
	} else {
		goto L38
	}
L35:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	if v131 == int32(0) {
		v200 = v112
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(base.Ui32(v34)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v137)>>(uint(v34&int32(7))%32))&int32(1) != 0 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	v200 = v112
	goto L1
L38:
	;
	v146 = int32(4)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if v147 == v146 {
		v200 = v146
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v150 == int32(4) {
		v200 = v146
		goto L1
	} else {
		goto L40
	}
L40:
	;
	if v147 != int32(3) {
		goto L29
	} else {
		goto L41
	}
L41:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v155 == int32(0) {
		goto L29
	} else {
		goto L42
	}
L42:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	if v158 == int32(0) {
		goto L29
	} else {
		goto L43
	}
L43:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	if v161 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v163 = v161
	goto L46
L45:
	;
	v163 = v162
	goto L46
L46:
	;
	v164 = v163 + v34
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(base.Ui32(v164)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v168)>>(uint(v164&int32(7))%32))&int32(1) != 0 {
		v200 = v146
		goto L1
	} else {
		goto L47
	}
L47:
	;
	goto L29
L48:
	;
	goto L9
}
func F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	v15 = m.G0
	v17 = v15 - int32(144)
	m.G0 = v17
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v21 != 0 {
		v186 = int32(54)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(144)
	return v186
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if l3 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v26 = F__Z10trx_createv(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v33 = l3
	goto L5
L5:
	;
	v37 = v23 + int32(84)
	goto L9
L6:
	;
	return int32(0)
L7:
	;
	F__Z22trx_start_internal_lowP5trx_tb(m, v26, int32(0))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v33 = v26
	goto L5
L9:
	;
	v52 = F__ZL22fts_read_synced_doc_idPK12dict_table_tPyP5trx_t(m, l0, l2, v33)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L11
	}
L10:
	;
	F__ZN5trx_t4freeEv(m, v33)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L6
	} else {
		goto L59
	}
L11:
	;
	if v52 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.Ui64(v56) < base.Ui64(l1) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v87 = v52
	goto L14
L14:
	;
	if l3 != 0 {
		v186 = v87
		goto L1
	} else {
		goto L31
	}
L15:
	;
	v58 = l1
	goto L17
L16:
	;
	v58 = v56
	goto L17
L17:
	;
	if v56 == int64(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v63 = v58
	goto L20
L19:
	;
	v63 = v56 - int64(1)
	goto L20
L20:
	;
	if l1 != int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v66 = v58
	goto L23
L22:
	;
	v66 = v63
	goto L23
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 8))) = v66
	v68 = F___pthread_mutex_lock(m, v37)
	mBase = m.M
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 8)))
	v71 = v69 + int64(1)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 144, 8)))
	if base.Ui64(v72) < base.Ui64(v71) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 144, 8))) = v71
	goto L26
L25:
	;
	goto L26
L26:
	;
	v75 = F___pthread_mutex_unlock(m, v37)
	mBase = m.M
	v76 = int32(0)
	if l1 == int64(0) {
		v84 = v76
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v85
	v87 = v84
	goto L14
L28:
	;
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.Ui64(l1) < base.Ui64(v79) {
		v84 = v76
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 8)))
	v82 = F__Z22fts_update_sync_doc_idPK12dict_table_tyP5trx_t(m, l0, v81, v33)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L30
	}
L30:
	;
	v84 = v82
	goto L27
L31:
	;
	if v87 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L10
L33:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v33)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L6
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	base.MemoryFill(m, v17, int32(0), int32(140))
	v99 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v17)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L6
	} else {
		goto L37
	}
L36:
	;
	goto L32
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 4))) = int32(8897850)
	goto L38
L38:
	;
	v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v17+int32(140))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	F__ZN2ib5errorD2Ev(m, v99)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L6
	} else {
		goto L46
	}
L40:
	;
	v118 = int32(m.ExcTag)
	v119 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	F__ZN2ib5errorD2Ev(m, v99)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L6
	} else {
		goto L45
	}
L41:
	;
	v107 = F__ZN2ib6loggerlsE7dberr_t(m, v105, v87)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 4))) = int32(8924163)
	v113 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v107, v17+int32(140))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v115 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v113, l0+int32(12))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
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
		m.ExcTag = uint32(v118)
		m.ExcVals[0] = uint64(v119)
		m.ExcPending = 1
	}
	goto L6
L46:
	;
	v128 = F__ZN5trx_t8rollbackEPKy(m, v33, int32(0))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L6
	} else {
		goto L47
	}
L47:
	;
	switch v87 - int32(16) {
	case 0, 17:
		goto L48
	default:
		goto L32
	}
L48:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = int64(100000000)
	v138 = m.G0
	v140 = v138 - int32(16)
	m.G0 = v140
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	if v142 <= int64(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L9
L50:
	;
	m.G0 = v140 + int32(16)
	goto L49
L51:
	;
	v146 = base.I64_div_u_s(v142, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8))) = v146
	v150 = v146*int64(3294967296) + v142
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4))) = uint32(v150)
	v152 = m.G1
	goto L52
L52:
	;
	v158 = F_clock_nanosleep(m, v140)
	mBase = m.M
	if v158 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L50
L54:
	;
	v159 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v158
	v163 = int32(-1)
	goto L56
L55:
	;
	v163 = int32(0)
	goto L56
L56:
	;
	if v163 != int32(-1) {
		goto L50
	} else {
		goto L57
	}
L57:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v166 == int32(27) {
		goto L52
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	v186 = v87
	goto L1
}
func F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v164 int64
	_ = v164
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v287 int32
	_ = v287
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(v12) < base.Ui32(int32(337)) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8813837), int32(8702357), int32(403))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L13
	} else {
		goto L54
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759360), int32(8702357), int32(375))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L13
	} else {
		goto L53
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824822), int32(8574850), int32(202))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L13
	} else {
		goto L52
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 4)))
	if v18 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756735), int32(8702357), int32(427))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L13
	} else {
		goto L51
	}
L7:
	;
	v21 = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v22 == v21 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v47 = v18
	goto L9
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v54 = v49 + v50*(v47-int32(1))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l3, v55, v56, v15, v12)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L13
	} else {
		goto L18
	}
L10:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, l2)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v32 = v21
	goto L12
L12:
	;
	v34 = l2 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v32 + int32(1)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v42 = F__ZL13fts_word_initP10fts_word_tPhm(m, v38+v39*v32, v15, v12)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L13
	} else {
		goto L15
	}
L13:
	;
	return int32(0)
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 4)))
	v32 = v31
	goto L12
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v44 == int32(0) {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v47 = v44
	goto L9
L17:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(12))), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	if base.Ui32(v94) <= base.Ui32(v93) {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	if v59 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v85 = v54
	v86 = base.B2i32(v18 == int32(0))
	goto L17
L20:
	;
	goto L21
L21:
	;
	v66 = l2 + int32(8)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v68) <= base.Ui32(v67) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, l2)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L13
	} else {
		goto L25
	}
L23:
	;
	v73 = v67
	goto L24
L24:
	;
	v74 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v73 + v74
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v82 = F__ZL13fts_word_initP10fts_word_tPhm(m, v78+v79*v73, v15, v12)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L13
	} else {
		goto L26
	}
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v73 = v72
	goto L24
L26:
	;
	v85 = v82
	v86 = v74
	goto L17
L27:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v92)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L13
	} else {
		goto L30
	}
L28:
	;
	v99 = v93
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v99 + int32(1)
	if v89 == int32(0) {
		goto L1
	} else {
		goto L31
	}
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v99 = v98
	goto L29
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4)))
	v108 = v105 + v106*v99
	v110 = v89
	v114 = int32(1)
	goto L32
L32:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4)))
	if v121 == int32(-1) {
		goto L2
	} else {
		goto L34
	}
L33:
	;
	if v230 != int32(5) {
		goto L1
	} else {
		goto L45
	}
L34:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
	switch v114 - int32(1) {
	case 0:
		goto L36
	case 1:
		goto L40
	case 2:
		goto L39
	case 3:
		goto L38
	default:
		goto L37
	}
L35:
	;
	v230 = v114 + int32(1)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(8))), 0, 4)))
	if v233 != 0 {
		v110 = v233
		v114 = v230
		goto L32
	} else {
		goto L44
	}
L36:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v220 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4))) = int32(base.Ui32((v214^base.I32_rotr(v214, int32(16)))&int32(-16711936))>>(uint(v220)%32)) ^ base.I32_rotr(v214, v220)
	goto L35
L37:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702357), int32(398))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L13
	} else {
		goto L43
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 28, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 4))) = v121
	v203 = F___wrap_malloc(m, v121)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L13
	} else {
		goto L41
	}
L39:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
	v165 = int64(56)
	v167 = int64(65280)
	v169 = int64(40)
	v172 = int64(16711680)
	v174 = int64(24)
	v176 = int64(4278190080)
	v178 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 8))) = v164<<(uint(v165)%64) | v164&v167<<(uint(v169)%64) | (v164&v172<<(uint(v174)%64) | v164&v176<<(uint(v178)%64)) | (int64(base.Ui64(v164)>>(uint(v178)%64))&v176 | int64(base.Ui64(v164)>>(uint(v174)%64))&v172 | (int64(base.Ui64(v164)>>(uint(v169)%64))&v167 | int64(base.Ui64(v164)>>(uint(v165)%64))))
	goto L35
L40:
	;
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
	v128 = int64(56)
	v130 = int64(65280)
	v132 = int64(40)
	v135 = int64(16711680)
	v137 = int64(24)
	v139 = int64(4278190080)
	v141 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v127<<(uint(v128)%64) | v127&v130<<(uint(v132)%64) | (v127&v135<<(uint(v137)%64) | v127&v139<<(uint(v141)%64)) | (int64(base.Ui64(v127)>>(uint(v141)%64))&v139 | int64(base.Ui64(v127)>>(uint(v137)%64))&v135 | (int64(base.Ui64(v127)>>(uint(v132)%64))&v130 | int64(base.Ui64(v127)>>(uint(v128)%64))))
	goto L35
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4))) = v203
	if v121 == int32(0) {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	base.MemoryCopy(m, v203, v124, v121)
	goto L35
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	goto L33
L45:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 4)))
	v238 = v236 + v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v238
	if v86 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570324, 0, 4)))
	return base.B2i32(base.Ui32(v252) < base.Ui32(v254))
L47:
	;
	v250 = v238 + v12 + int32(2616)
	goto L49
L48:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 4)))
	if base.Ui32(v245) < base.Ui32(int32(65)) {
		v252 = v238
		goto L46
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v250
	v252 = v250
	goto L46
L50:
	;
	v250 = v238 + int32(40)
	goto L49
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL23get_best_disjunct_quickP5PARAMbbP10SEL_IMERGEdybb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int64, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v143 int32
	_ = v143
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int64
	_ = v165
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v200 int64
	_ = v200
	var v213 int32
	_ = v213
	var v217 int64
	_ = v217
	var v224 int32
	_ = v224
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v253 int64
	_ = v253
	var v258 int32
	_ = v258
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v280 int32
	_ = v280
	var v297 int64
	_ = v297
	var v315 int32
	_ = v315
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v382 int32
	_ = v382
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v445 int32
	_ = v445
	var v448 int64
	_ = v448
	var v449 int64
	_ = v449
	var v456 int32
	_ = v456
	var v457 int64
	_ = v457
	var v458 int64
	_ = v458
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int64
	_ = v548
	var v550 int32
	_ = v550
	var v562 int32
	_ = v562
	var v564 float64
	_ = v564
	var v565 int32
	_ = v565
	var v566 int64
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int64
	_ = v570
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int64
	_ = v660
	var v661 int64
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 float64
	_ = v664
	var v665 float64
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v672 int64
	_ = v672
	var v673 int64
	_ = v673
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v701 int32
	_ = v701
	var v702 int64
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
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v727 int64
	_ = v727
	var v736 int32
	_ = v736
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 float64
	_ = v776
	var v778 float64
	_ = v778
	var v779 float64
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v789 float64
	_ = v789
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int64
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 float64
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int64
	_ = v803
	var v804 int32
	_ = v804
	var v809 float64
	_ = v809
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int64
	_ = v812
	var v813 int32
	_ = v813
	var v814 float64
	_ = v814
	var v816 float64
	_ = v816
	var v818 int32
	_ = v818
	var v819 float64
	_ = v819
	var v820 float64
	_ = v820
	var v823 float64
	_ = v823
	var v824 float64
	_ = v824
	var v826 float64
	_ = v826
	var v828 float64
	_ = v828
	var v830 float64
	_ = v830
	var v831 float64
	_ = v831
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v922 float64
	_ = v922
	var v923 int32
	_ = v923
	var v925 float64
	_ = v925
	var v926 float64
	_ = v926
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v951 int64
	_ = v951
	var v953 int32
	_ = v953
	var v954 int64
	_ = v954
	var v959 int64
	_ = v959
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v986 int32
	_ = v986
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v1004 int32
	_ = v1004
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1173 int32
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1180 int32
	_ = v1180
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1217 int64
	_ = v1217
	var v1228 int32
	_ = v1228
	var v1240 int32
	_ = v1240
	var v1245 int32
	_ = v1245
	var v1266 int32
	_ = v1266
	var v1269 int32
	_ = v1269
	var v1273 int32
	_ = v1273
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1286 int32
	_ = v1286
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1378 int32
	_ = v1378
	var v1413 int32
	_ = v1413
	var v1425 float64
	_ = v1425
	var v1429 int32
	_ = v1429
	var v1436 int32
	_ = v1436
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1479 float64
	_ = v1479
	var v1490 int32
	_ = v1490
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1516 int32
	_ = v1516
	var v1523 int32
	_ = v1523
	var v1527 int32
	_ = v1527
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1559 int32
	_ = v1559
	var v1560 int64
	_ = v1560
	var v1562 int32
	_ = v1562
	var v1565 float64
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1568 int32
	_ = v1568
	var v1571 float64
	_ = v1571
	var v1583 int32
	_ = v1583
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1589 int32
	_ = v1589
	var v1595 int32
	_ = v1595
	var v1599 int32
	_ = v1599
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1611 int32
	_ = v1611
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1631 int64
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1633 int32
	_ = v1633
	var v1635 int32
	_ = v1635
	var v1636 float64
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1638 int32
	_ = v1638
	var v1639 int64
	_ = v1639
	var v1640 int32
	_ = v1640
	var v1645 float64
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1648 int64
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1651 float64
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 float64
	_ = v1653
	var v1654 float64
	_ = v1654
	var v1656 int32
	_ = v1656
	var v1657 float64
	_ = v1657
	var v1658 float64
	_ = v1658
	var v1661 float64
	_ = v1661
	var v1664 float64
	_ = v1664
	var v1666 float64
	_ = v1666
	var v1670 int32
	_ = v1670
	var v1674 float64
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1686 int32
	_ = v1686
	var v1687 int64
	_ = v1687
	var v1692 int32
	_ = v1692
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1700 float64
	_ = v1700
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1705 int64
	_ = v1705
	var v1709 int64
	_ = v1709
	var v1710 float64
	_ = v1710
	var v1711 int64
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1716 float64
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1719 int64
	_ = v1719
	var v1720 int32
	_ = v1720
	var v1725 float64
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1728 int64
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1730 float64
	_ = v1730
	var v1732 float64
	_ = v1732
	var v1734 int32
	_ = v1734
	var v1735 float64
	_ = v1735
	var v1736 float64
	_ = v1736
	var v1739 float64
	_ = v1739
	var v1740 float64
	_ = v1740
	var v1742 float64
	_ = v1742
	var v1743 float64
	_ = v1743
	var v1745 float64
	_ = v1745
	var v1754 float64
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1772 int32
	_ = v1772
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1778 int32
	_ = v1778
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1810 int32
	_ = v1810
	var v1811 int64
	_ = v1811
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1823 int32
	_ = v1823
	var v1832 int32
	_ = v1832
	var v1833 int32
	_ = v1833
	var v1834 int64
	_ = v1834
	var v1836 float64
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1839 int64
	_ = v1839
	var v1840 int64
	_ = v1840
	var v1844 int32
	_ = v1844
	var v1847 int64
	_ = v1847
	var v1849 float64
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1851 float64
	_ = v1851
	var v1854 int32
	_ = v1854
	var v1857 int32
	_ = v1857
	var v1861 int32
	_ = v1861
	var v1867 int32
	_ = v1867
	var v1868 int32
	_ = v1868
	var v1877 int32
	_ = v1877
	var v1883 int32
	_ = v1883
	var v1892 int32
	_ = v1892
	var v1923 int32
	_ = v1923
	var v1926 int32
	_ = v1926
	var v1930 int32
	_ = v1930
	var v1936 int32
	_ = v1936
	var v1946 int32
	_ = v1946
	var v1974 int32
	_ = v1974
	var v1975 int64
	_ = v1975
	var v1980 int32
	_ = v1980
	var v1981 int32
	_ = v1981
	var v1984 float64
	_ = v1984
	var v1985 int64
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1988 int64
	_ = v1988
	var v1989 int32
	_ = v1989
	var v1990 int32
	_ = v1990
	var v1996 int32
	_ = v1996
	var v1999 int32
	_ = v1999
	var v2003 int32
	_ = v2003
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2023 int32
	_ = v2023
	var v2051 int32
	_ = v2051
	var v2052 int64
	_ = v2052
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2068 int32
	_ = v2068
	v38 = m.G0
	v40 = v38 - int32(96)
	m.G0 = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	if v43 == v44 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v421 = int32(0)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v423 = int32(21)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 144, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1188, 4)))
	if v429 == v421 {
		v462 = v421
		goto L32
	} else {
		goto L33
	}
L2:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v62 = v50
	v71 = v43
	goto L3
L3:
	;
	if v62 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4))) = v382
	goto L1
L5:
	;
	goto L4
L6:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v104 = v62
	v111 = int64(0)
	v114 = int32(0)
	goto L8
L7:
	;
	v342 = v71 + int32(4)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	if v342 != v343 {
		v62 = v315
		v71 = v342
		goto L3
	} else {
		goto L30
	}
L8:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v131 = base.I32_wrap_i64(v111)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v131<<(uint(int32(2))%32))), 0, 4)))
	if v135 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	if v280&int32(1) == int32(0) {
		goto L5
	} else {
		goto L29
	}
L10:
	;
	v297 = v273 + int64(1)
	if base.Ui64(v297) < base.Ui64(base.I64_extend_i32_u(v270)) {
		v104 = v270
		v111 = v297
		v114 = v280
		goto L8
	} else {
		goto L28
	}
L11:
	;
	v270 = v104
	v273 = v111
	v280 = v114
	goto L10
L12:
	;
	goto L13
L13:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 3, 1))))
	if v138 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v241 = v213 << (uint(int32(2)) % 32)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(-64)+v241)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(592)+v243<<(uint(int32(3))%32))), 0, 8))) = int64(-1)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+v241)), 0, 4))) = int32(0)
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 8))) = v253 & base.I64_rotl(int64(-2), v217)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v270 = v258
	v273 = v217
	v280 = v224
	goto L10
L15:
	;
	v213 = v131
	v217 = v111
	v224 = v114
	goto L14
L16:
	;
	goto L17
L17:
	;
	v140 = v111 + int64(1)
	v141 = base.I64_extend_i32_u(v104)
	if base.Ui64(v141) <= base.Ui64(v140) {
		v315 = v104
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v143 = base.I32_wrap_i64(v111)
	v159 = v130 + v143<<(uint(int32(2))%32) + int32(4)
	v161 = v143 + int32(1)
	v165 = v140
	goto L19
L19:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v188 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v213 = v161
	v217 = v165
	v224 = int32(1)
	goto L14
L21:
	;
	v270 = v104
	v273 = v165
	v280 = int32(1)
	goto L10
L22:
	;
	goto L23
L23:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 3, 1))))
	if v192 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v200 = v165 + int64(1)
	if base.Ui64(v200) < base.Ui64(v141) {
		v159 = v159 + int32(4)
		v161 = v161 + int32(1)
		v165 = v200
		goto L19
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L20
L27:
	;
	v315 = v104
	goto L7
L28:
	;
	goto L9
L29:
	;
	v315 = v270
	goto L7
L30:
	;
	goto L1
L31:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	if v467 == v468 {
		v2068 = v421
		goto L42
	} else {
		goto L43
	}
L32:
	;
	v466 = v462 & int32(1)
	goto L31
L33:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 252, 27752361, 1))))
	if v434 != 0 {
		v462 = v421
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1184, 4)))
	if v435 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v458 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 16, 8)))
	v462 = base.I32_wrap_i64(int64(base.Ui64(v458) >> (uint(v457) % 64)))
	goto L32
L36:
	;
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 24, 8)))
	v437 = base.I64_extend_i32_u(v423)
	if base.I32_wrap_i64(int64(base.Ui64(v436)>>(uint(v437)%64)))&int32(1) != 0 {
		v456 = v435
		v457 = v437
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27752604, 8, 1))))
	if v445 != int32(1) {
		v462 = v421
		goto L32
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 24, 8)))
	v449 = base.I64_extend_i32_u(v423)
	if base.I32_wrap_i64(int64(base.Ui64(v448)>>(uint(v449)%64)))&int32(1) == int32(0) {
		v462 = v421
		goto L32
	} else {
		goto L41
	}
L41:
	;
	v456 = v429
	v457 = v449
	goto L35
L42:
	;
	m.G0 = v40 + int32(96)
	return v2068
L43:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v471 = v467 - v468
	v472 = F_alloc_root(m, v470, v471)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(0)
L45:
	;
	if v472 == int32(0) {
		v2068 = v421
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L48
L47:
	;
	v2068 = v1892
	goto L42
L48:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10300, 4)))
	if v478 != 0 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	v2051 = int32(m.ExcTag)
	v2052 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2023
	v2057 = F__ZN18Json_writer_objectD2Ev(m, v2023-int32(-64))
	mBase = m.M
	v2058 = m.ExcPending
	if v2058 != 0 {
		goto L44
	} else {
		goto L410
	}
L51:
	;
	v540 = v471 >> (uint(int32(2)) % 32)
	v544 = v40 + int32(84)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v546 = int32(1)
	v548 = int64(0)
	v550 = int32(0)
	v562 = v545
	v564 = float64(0)
	v565 = v472
	v566 = v548
	v567 = v546
	v568 = v550
	v570 = v548
	v572 = v550
	v573 = v546
	goto L78
L52:
	;
	v521 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 1))) = uint8(v521)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4))) = int32(16764744)
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4))) = v525
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 52, 4))) = v525
	if v525 == v521 {
		v538 = v521
		goto L51
	} else {
		goto L75
	}
L53:
	;
	v514 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 1))) = uint8(v514)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 52, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4))) = int32(16764744)
	v538 = v514
	goto L51
L54:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 36, 4)))
	if v509 == int32(0) {
		goto L52
	} else {
		goto L74
	}
L55:
	;
	if v503 == int32(0) {
		goto L53
	} else {
		goto L73
	}
L56:
	;
	v488 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 76, 1))) = uint8(v488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 4))) = int32(16259480)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4))) = v492
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4))) = v492
	if v492 == v488 {
		v507 = v478
		goto L54
	} else {
		goto L61
	}
L57:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 36, 4)))
	if v479 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v482 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 76, 1))) = uint8(v482)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 4))) = int32(16259480)
	v503 = v478
	goto L55
L60:
	;
	goto L59
L61:
	;
	if l6 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	goto L65
L63:
	;
	goto L64
L64:
	;
	goto L69
L65:
	;
	v498 = F__ZN11Json_writer10add_memberEPKc(m, v492, int32(8582298))
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L64
L67:
	;
	v2023 = v40
	goto L50
L68:
	;
	goto L66
L69:
	;
	F__ZN11Json_writer12start_objectEv(m, v492)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10300, 4)))
	v503 = v502
	goto L55
L71:
	;
	v2023 = v40
	goto L50
L72:
	;
	goto L70
L73:
	;
	v507 = v503
	goto L54
L74:
	;
	goto L53
L75:
	;
	v532 = F__ZN11Json_writer10add_memberEPKc(m, v525, int32(8651872))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		v2023 = v40
		goto L50
	} else {
		goto L76
	}
L76:
	;
	F__ZN11Json_writer11start_arrayEv(m, v525)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		v2023 = v40
		goto L50
	} else {
		goto L77
	}
L77:
	;
	v538 = v525
	goto L51
L78:
	;
	goto L81
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4))) = int32(16259480)
	v1996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4)))
	if v1996 == int32(0) {
		goto L402
	} else {
		goto L403
	}
L81:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	if v589 != v562 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v1974 = int32(m.ExcTag)
	v1975 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1946
	v1980 = F__ZN17Json_writer_arrayD2Ev(m, v1946+int32(48))
	mBase = m.M
	v1981 = m.ExcPending
	if v1981 != 0 {
		v2023 = v1946
		goto L50
	} else {
		goto L401
	}
L84:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10300, 4)))
	if v591 != 0 {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	goto L86
L86:
	;
	if v538 != 0 {
		goto L121
	} else {
		goto L122
	}
L87:
	;
	goto L95
L88:
	;
	v601 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 92, 1))) = uint8(v601)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4))) = int32(16259480)
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 4))) = v605
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4))) = v605
	if v605 == v601 {
		goto L87
	} else {
		goto L93
	}
L89:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 36, 4)))
	if v592 == int32(0) {
		goto L88
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v595 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 8, 1))) = uint8(v595)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4))) = int32(16259480)
	goto L87
L92:
	;
	goto L91
L93:
	;
	F__ZN11Json_writer12start_objectEv(m, v605)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L94
	}
L94:
	;
	goto L87
L95:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v616 = F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb(m, l0, v613, int32(1), int32(0), l4, l5, l7)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v701 = int32(m.ExcTag)
	v702 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v40
	v707 = F__ZN18Json_writer_objectD2Ev(m, v40+int32(80))
	mBase = m.M
	v708 = m.ExcPending
	if v708 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L120
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4))) = v616
	v621 = v568 | base.B2i32(v616 == int32(0))
	if v621&int32(1) != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4)))
	if v624 == int32(0) {
		v1984 = v564
		v1985 = v566
		v1986 = v567
		v1988 = v570
		v1989 = v572
		v1990 = v573
		goto L80
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 32, 4)))
	v645 = int32(2)
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(-64)+v644<<(uint(v645)%32))), 0, 4)))
	v650 = v648 * int32(120)
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 4, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 8, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 112, 4)))
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+v654)), 9, 1))))
	v658 = v656 & v645
	if v658 != 0 {
		goto L108
	} else {
		goto L109
	}
L102:
	;
	v628 = F__ZN11Json_writer10add_memberEPKc(m, v624, int32(8567998))
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L97
	} else {
		goto L103
	}
L103:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 4)))
	F__ZN11Json_writer8add_boolEb(m, v630, int32(0))
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L97
	} else {
		goto L104
	}
L104:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4)))
	if v634 == int32(0) {
		v1984 = v564
		v1985 = v566
		v1986 = v567
		v1988 = v570
		v1989 = v572
		v1990 = v573
		goto L80
	} else {
		goto L105
	}
L105:
	;
	v638 = F__ZN11Json_writer10add_memberEPKc(m, v634, int32(8624848))
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L97
	} else {
		goto L106
	}
L106:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v640, int32(8436255))
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L97
	} else {
		goto L107
	}
L107:
	;
	v1984 = v564
	v1985 = v566
	v1986 = v567
	v1988 = v570
	v1989 = v572
	v1990 = v573
	goto L80
L108:
	;
	v659 = v565
	goto L110
L109:
	;
	v659 = v572
	goto L110
L110:
	;
	v660 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 16, 8)))
	if v658 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v661 = v660
	goto L113
L112:
	;
	v661 = v570
	goto L113
L113:
	;
	v662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 24, 1))))
	v663 = v567 & v662
	v664 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 8, 8)))
	v665 = base.F64_add(v564, v664)
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 56, 4)))
	v670 = v573 & base.B2i32(v667 != int32(0))
	if v658 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v672 = int64(0)
	goto L116
L115:
	;
	v672 = v660
	goto L116
L116:
	;
	v673 = v566 + v672
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4)))
	if v674 == int32(0) {
		v1984 = v665
		v1985 = v673
		v1986 = v663
		v1988 = v661
		v1989 = v659
		v1990 = v670
		goto L80
	} else {
		goto L117
	}
L117:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 112, 4)))
	v684 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v40+int32(80), int32(8651857), v680+v650+int32(56))
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L97
	} else {
		goto L118
	}
L118:
	;
	v687 = F__ZN18Json_writer_object3addEPKcd(m, v684, int32(8436147), v665)
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L97
	} else {
		goto L119
	}
L119:
	;
	v1984 = v665
	v1985 = v673
	v1986 = v663
	v1988 = v661
	v1989 = v659
	v1990 = v670
	goto L80
L120:
	;
	{
		m.ExcTag = uint32(v701)
		m.ExcVals[0] = uint64(v702)
		m.ExcPending = 1
	}
	v1946 = v40
	goto L83
L121:
	;
	F__ZN11Json_writer9end_arrayEv(m, v538)
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v712 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 1))) = uint8(v712)
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v714 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L123
L125:
	;
	v716 = F__ZN11Json_writer10add_memberEPKc(m, v714, int32(8495413))
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	if v568&int32(1) != 0 {
		goto L132
	} else {
		goto L133
	}
L128:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v718, v564)
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 4))) = int32(16259480)
	v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v1923 == int32(0) {
		goto L47
	} else {
		goto L394
	}
L131:
	;
	v758 = l1 | v466
	if v758&v567 == int32(1) {
		goto L148
	} else {
		goto L149
	}
L132:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v736 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L133:
	;
	if base.F64_lt(l4, v564) == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 392, 8)))
	if v466|(base.B2i32(base.Ui64(v566+v570) < base.Ui64(v727))|base.F64_eq(l4, float64(1.7976931348623157e+308))) == int32(0) {
		goto L132
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	if v466 != 0 {
		goto L131
	} else {
		goto L138
	}
L137:
	;
	goto L131
L138:
	;
	goto L132
L139:
	;
	v1892 = int32(0)
	goto L130
L140:
	;
	goto L141
L141:
	;
	v741 = F__ZN11Json_writer10add_memberEPKc(m, v736, int32(8567998))
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L142
	}
L142:
	;
	v743 = int32(0)
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	F__ZN11Json_writer8add_boolEb(m, v744, v743)
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L143
	}
L143:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v748 == int32(0) {
		v1892 = v743
		goto L130
	} else {
		goto L144
	}
L144:
	;
	v752 = F__ZN11Json_writer10add_memberEPKc(m, v748, int32(8624848))
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L145
	}
L145:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v754, int32(8436255))
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L146
	}
L146:
	;
	v1892 = v743
	goto L130
L147:
	;
	v1512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10300, 4)))
	if v1512 != 0 {
		goto L294
	} else {
		goto L295
	}
L148:
	;
	v762 = int32(0)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v763 == v762 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	v776 = base.F64_convert_i64_u(v566)
	if v572 != 0 {
		goto L156
	} else {
		goto L157
	}
L151:
	;
	v1479 = l4
	v1490 = v762
	v1495 = v572
	v1496 = v472
	goto L147
L152:
	;
	goto L153
L153:
	;
	v770 = F__ZN18Json_writer_object3addEPKcb(m, v40-int32(-64), int32(8561422), int32(1))
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L154
	}
L154:
	;
	v774 = F__ZN18Json_writer_object3addEPKcS1_(m, v770, int32(8624848), int32(8578003))
	mBase = m.M
	v775 = m.ExcPending
	if v775 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L155
	}
L155:
	;
	v1479 = l4
	v1490 = v762
	v1495 = v572
	v1496 = v472
	goto L147
L156:
	;
	v778 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18586400, 0, 8)))
	v779 = base.F64_mul(v778, v776)
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v780 != 0 {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	v789 = v564
	goto L158
L158:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 4, 4)))
	v795 = base.I64_trunc_sat_f64_u(v776)
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 80, 4)))
	m.T0[v797].(func(*base.Module, int32, int32, int64))(m, v40+int32(80), v794, v795)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L164
	}
L159:
	;
	v782 = F__ZN11Json_writer10add_memberEPKc(m, v780, int32(8570141))
	mBase = m.M
	v783 = m.ExcPending
	if v783 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	v789 = base.F64_add(v564, v779)
	goto L158
L162:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v784, v779)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L163
	}
L163:
	;
	goto L161
L164:
	;
	v800 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 60, 4)))
	v803 = m.T0[v802].(func(*base.Module, int32) int64)(m, v794)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L166
	}
L165:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 120, 4)))
	v819 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 64, 8)))
	v820 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 56, 8)))
	v823 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 8)))
	v824 = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v795), base.F64_add(v819, v820)), v823)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 8))) = v824
	v826 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 8)))
	v828 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 48, 8)))
	v830 = base.F64_add(v824, base.F64_mul(base.F64_mul(v816, v826), v828))
	v831 = base.F64_add(v789, v830)
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v832 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L166:
	;
	if base.F64_gt(v800, base.F64_convert_i64_u(v803)) == int32(0) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v809 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8)))
	v816 = v809
	goto L165
L168:
	;
	goto L169
L169:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 60, 4)))
	v812 = m.T0[v811].(func(*base.Module, int32) int64)(m, v794)
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L170
	}
L170:
	;
	v814 = base.F64_convert_i64_u(v812)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8))) = v814
	v816 = v814
	goto L165
L171:
	;
	v860 = base.F64_lt(l4, v831)
	v861 = int32(0)
	if v466|l2&base.B2i32(v860 == v861) == v861 {
		goto L183
	} else {
		goto L184
	}
L172:
	;
	v836 = F__ZN11Json_writer10add_memberEPKc(m, v832, int32(8458825))
	mBase = m.M
	v837 = m.ExcPending
	if v837 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L173
	}
L173:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	F__ZN11Json_writer7add_ullEy(m, v838, v566)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L174
	}
L174:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v841 == int32(0) {
		goto L171
	} else {
		goto L175
	}
L175:
	;
	v845 = F__ZN11Json_writer10add_memberEPKc(m, v841, int32(8579064))
	mBase = m.M
	v846 = m.ExcPending
	if v846 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L176
	}
L176:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v847, v830)
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L177
	}
L177:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v850 == int32(0) {
		goto L171
	} else {
		goto L178
	}
L178:
	;
	v854 = F__ZN11Json_writer10add_memberEPKc(m, v850, int32(8436255))
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L179
	}
L179:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v856, v831)
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L180
	}
L180:
	;
	goto L171
L181:
	;
	if v573&int32(1) == int32(0) {
		goto L284
	} else {
		goto L285
	}
L182:
	;
	v1425 = l4
	v1429 = v1413
	v1436 = int32(0)
	goto L181
L183:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v867 == int32(0) {
		v1413 = v860
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v883 = base.I32_wrap_i64(v566)
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 1976, 4)))
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 4, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 396, 4)))
	v893 = (v889 + int32(19)) & int32(-8)
	v894 = base.I32_div_u_s(v886, v893)
	if base.Ui32(v886) < base.Ui32(v893) {
		goto L193
	} else {
		goto L194
	}
L186:
	;
	v870 = int32(0)
	v875 = F__ZN18Json_writer_object3addEPKcb(m, v40-int32(-64), int32(8651819), v870)
	mBase = m.M
	v876 = m.ExcPending
	if v876 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L187
	}
L187:
	;
	if v860 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v880 = int32(8436255)
	goto L190
L189:
	;
	v880 = int32(8686625)
	goto L190
L190:
	;
	v881 = F__ZN18Json_writer_object3addEPKcS1_(m, v875, int32(8624848), v880)
	mBase = m.M
	v882 = m.ExcPending
	if v882 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L191
	}
L191:
	;
	v1425 = l4
	v1429 = v860
	v1436 = v870
	goto L181
L192:
	;
	v922 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18586400, 0, 8)))
	v923 = int32(0)
	v925 = F__ZN6Unique12get_use_costEP3THDPjmjmdbPb(m, v919, v883, v920, v918, v922, v923, v923)
	mBase = m.M
	v926 = base.F64_add(v831, v925)
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v927 != 0 {
		goto L203
	} else {
		goto L204
	}
L193:
	;
	v896 = int32(1)
	goto L195
L194:
	;
	v896 = v894
	goto L195
L195:
	;
	v897 = base.I32_div_u_s(v883, v896)
	v901 = v897<<(uint(int32(2))%32) + int32(4)
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 4)))
	if base.Ui32(v901) <= base.Ui32(v902) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	v918 = v886
	v919 = v904
	v920 = v889
	goto L192
L197:
	;
	goto L198
L198:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v906 = F_alloc_root(m, v905, v901)
	mBase = m.M
	v907 = m.ExcPending
	if v907 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L199
	}
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4))) = v906
	if v906 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1892 = int32(0)
	goto L130
L201:
	;
	goto L202
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 4))) = v901
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 1976, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 4, 4)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 396, 4)))
	v918 = v914
	v919 = v906
	v920 = v917
	goto L192
L203:
	;
	v931 = F__ZN18Json_writer_object3addEPKcd(m, v40-int32(-64), int32(8577878), v925)
	mBase = m.M
	v932 = m.ExcPending
	if v932 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L206
	}
L204:
	;
	v936 = v918
	goto L205
L205:
	;
	if base.B2i32(base.F64_gt(l4, v926) == int32(0))&(v466^int32(-1)) != 0 {
		v1413 = v936
		goto L182
	} else {
		goto L208
	}
L206:
	;
	v934 = F__ZN18Json_writer_object3addEPKcd(m, v931, int32(8435848), v926)
	mBase = m.M
	v935 = m.ExcPending
	if v935 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L207
	}
L207:
	;
	v936 = v931
	goto L205
L208:
	;
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v945 = F_alloc_root(m, v943, int32(40))
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L209
	}
L209:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 8, 8))) = v926
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 4, 1))) = uint8(v466)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 0, 4))) = int32(16764444)
	v951 = v566 + v570
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 16, 8))) = v951
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v954 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 392, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 32, 4))) = v472 + v471
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 28, 4))) = v472
	if base.Ui64(v951) < base.Ui64(v954) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v959 = v951
	goto L212
L211:
	;
	v959 = v954
	goto L212
L212:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 16, 8))) = v959
	v962 = m.G0
	v964 = v962 - int32(128)
	m.G0 = v964
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v968 = v966 << (uint(int32(1)) % 32)
	if v968 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	base.MemoryFill(m, v964, int32(0), v968)
	goto L215
L214:
	;
	goto L215
L215:
	;
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	if v971 == v972 {
		v1378 = v945
		goto L216
	} else {
		goto L217
	}
L216:
	;
	m.G0 = v964 + int32(128)
	if v1378 != v945 {
		v1892 = v1378
		goto L130
	} else {
		goto L283
	}
L217:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 28, 4)))
	v986 = v972
	v991 = int32(0)
	v992 = v971
	v1004 = v974
	goto L218
L218:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 4)))
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 32, 4)))
	v1017 = v964 + v1014<<(uint(int32(1))%32)
	v1018 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 2))))
	if v1018 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	if v1245 == int32(0) {
		v1378 = v945
		goto L216
	} else {
		goto L268
	}
L220:
	;
	v1266 = int32(4)
	v1269 = v992 + v1266
	if v1269 != v1240 {
		v986 = v1240
		v991 = v1245
		v992 = v1269
		v1004 = v1004 + v1266
		goto L218
	} else {
		goto L267
	}
L221:
	;
	v1025 = int32(base.Ui32(v992-v1012)>>(uint(int32(2))%32)) + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 2))) = uint16(v1025)
	v1240 = v986
	v1245 = v991
	goto L220
L222:
	;
	goto L223
L223:
	;
	v1027 = int32(2)
	v1028 = v1014 << (uint(v1027) % 32)
	v1033 = v1012 + v1018<<(uint(v1027)%32) - int32(4)
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 8, 4)))
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028+v1035)), 0, 4)))
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v1038 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1039 = int32(0)
	v1048 = v1039
	v1052 = v1039
	goto L227
L225:
	;
	v1127 = v1034
	goto L226
L226:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 24, 8))) = int64(0)
	if v1037 != 0 {
		goto L230
	} else {
		goto L231
	}
L227:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079+v1052)), 0, 4))) = int32(0)
	v1086 = v1048 + int32(1)
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v1086) < base.Ui32(v1087) {
		v1048 = v1086
		v1052 = v1052 + int32(4)
		goto L227
	} else {
		goto L229
	}
L228:
	;
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	v1127 = v1089
	goto L226
L229:
	;
	goto L228
L230:
	;
	v1130 = int32(1)
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 48, 4)))
	if v1132 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L231:
	;
	goto L232
L232:
	;
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 8, 4)))
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165+v1028)), 0, 4)))
	if v1167 != 0 {
		goto L246
	} else {
		goto L247
	}
L233:
	;
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 12, 4))) = v1160 + int32(1)
	goto L232
L234:
	;
	goto L233
L235:
	;
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 12, 4))) = v1135 + v1130
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 48, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 28, 4)))
	if v1139 == int32(0) {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 12, 4)))
	v1147 = v1138
	goto L237
L237:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 28, 4)))
	if v1148 != int32(18561072) {
		v1147 = v1148
		goto L237
	} else {
		goto L239
	}
L238:
	;
	v1151 = v1147
	goto L240
L239:
	;
	goto L238
L240:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 48, 4)))
	if v1154 != 0 {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	goto L234
L242:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v1151, (v1142-v1130)*v1130)
	mBase = m.M
	goto L244
L243:
	;
	goto L244
L244:
	;
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 36, 4)))
	if v1156 != 0 {
		v1151 = v1156
		goto L240
	} else {
		goto L245
	}
L245:
	;
	goto L241
L246:
	;
	v1168 = int32(1)
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 48, 4)))
	if v1170 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L247:
	;
	v1207 = int32(0)
	goto L248
L248:
	;
	v1208 = F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_(m, l0, v1037, v1207)
	mBase = m.M
	v1209 = m.ExcPending
	if v1209 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L262
	}
L249:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 12, 4))) = v1198 + int32(1)
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4)))
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 8, 4)))
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203+v1028)), 0, 4)))
	v1207 = v1205
	goto L248
L250:
	;
	goto L249
L251:
	;
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 12, 4))) = v1173 + v1168
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 48, 4)))
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 28, 4)))
	if v1177 == int32(0) {
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 12, 4)))
	v1185 = v1176
	goto L253
L253:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 28, 4)))
	if v1186 != int32(18561072) {
		v1185 = v1186
		goto L253
	} else {
		goto L255
	}
L254:
	;
	v1189 = v1185
	goto L256
L255:
	;
	goto L254
L256:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1189)), 48, 4)))
	if v1192 != 0 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	goto L250
L258:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v1189, (v1180-v1168)*v1168)
	mBase = m.M
	goto L260
L259:
	;
	goto L260
L260:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1189)), 36, 4)))
	if v1194 != 0 {
		v1189 = v1194
		goto L256
	} else {
		goto L261
	}
L261:
	;
	goto L257
L262:
	;
	v1210 = F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG(m, l0, v1014, v1208)
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L263
	}
L263:
	;
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213+v1028)), 0, 4))) = v1210
	if v1210 != 0 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	v1217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 24, 8))) = v1217 | int64(1)<<(uint(base.I64_extend_i32_u(v1014))%64)
	goto L266
L265:
	;
	goto L266
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4))) = int32(0)
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	v1240 = v1228
	v1245 = v991 + int32(1)
	goto L220
L267:
	;
	goto L219
L268:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	if v1240 != v1273 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1282 = v1273
	v1283 = v1273
	v1286 = v1240
	goto L272
L270:
	;
	v1333 = v1273
	v1336 = v1240
	goto L271
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4))) = v1333
	if v1333-v1336 < int32(5) {
		v1378 = int32(0)
		goto L216
	} else {
		goto L281
	}
L272:
	;
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 4)))
	if v1312 != 0 {
		goto L274
	} else {
		goto L275
	}
L273:
	;
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v1333 = v1319
	v1336 = v1324
	goto L271
L274:
	;
	if base.Ui32(v1283) < base.Ui32(v1282) {
		goto L277
	} else {
		goto L278
	}
L275:
	;
	v1319 = v1283
	v1320 = v1286
	goto L276
L276:
	;
	v1322 = v1282 + int32(4)
	if v1322 != v1320 {
		v1282 = v1322
		v1283 = v1319
		v1286 = v1320
		goto L272
	} else {
		goto L280
	}
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283)), 0, 4))) = v1312
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	v1316 = v1315
	goto L279
L278:
	;
	v1316 = v1286
	goto L279
L279:
	;
	v1319 = v1283 + int32(4)
	v1320 = v1316
	goto L276
L280:
	;
	goto L273
L281:
	;
	v1370 = F__ZL23get_best_disjunct_quickP5PARAMbbP10SEL_IMERGEdybb(m, l0, l1, l2, l3, l4, int64(-1), int32(1), int32(0))
	mBase = m.M
	v1371 = m.ExcPending
	if v1371 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L282
	}
L282:
	;
	v1378 = v1370
	goto L216
L283:
	;
	v1425 = v926
	v1429 = v1378
	v1436 = v945
	goto L181
L284:
	;
	v1892 = v1436
	goto L130
L285:
	;
	goto L286
L286:
	;
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464)), 48, 4)))
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 4, 4)))
	if v758^int32(1)|base.B2i32(v1466 == int32(7)) != 0 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1892 = v1436
	goto L130
L288:
	;
	goto L289
L289:
	;
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1471 = F_alloc_root(m, v1470, v471)
	mBase = m.M
	v1472 = m.ExcPending
	if v1472 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L290
	}
L290:
	;
	if v1471 == int32(0) {
		v1892 = v1436
		goto L130
	} else {
		goto L291
	}
L291:
	;
	v1479 = v1425
	v1490 = v1436
	v1495 = v1429
	v1496 = v1471
	goto L147
L292:
	;
	v1541 = v40 + int32(16)
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v1559 = v1542
	v1560 = int64(0)
	v1562 = v1496
	v1565 = float64(1)
	v1566 = v1495
	v1568 = v472
	v1571 = float64(0)
	goto L301
L293:
	;
	v1523 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 1))) = uint8(v1523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4))) = int32(16764744)
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4))) = v1527
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4))) = v1527
	if v1527 == v1523 {
		v1539 = v1523
		goto L292
	} else {
		goto L298
	}
L294:
	;
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 36, 4)))
	if v1513 == int32(0) {
		goto L293
	} else {
		goto L297
	}
L295:
	;
	goto L296
L296:
	;
	v1516 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 1))) = uint8(v1516)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4))) = int32(16764744)
	v1539 = v1516
	goto L292
L297:
	;
	goto L296
L298:
	;
	v1534 = F__ZN11Json_writer10add_memberEPKc(m, v1527, int32(8477708))
	mBase = m.M
	v1535 = m.ExcPending
	if v1535 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L299
	}
L299:
	;
	F__ZN11Json_writer11start_arrayEv(m, v1527)
	mBase = m.M
	v1537 = m.ExcPending
	if v1537 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L300
	}
L300:
	;
	v1539 = v1527
	goto L292
L301:
	;
	goto L304
L302:
	;
	if v1539 == int32(0) {
		goto L386
	} else {
		goto L387
	}
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 0, 4))) = v1679
	if v1679 == int32(0) {
		goto L369
	} else {
		goto L370
	}
L304:
	;
	v1583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	if v1583 != v1559 {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	v1810 = int32(m.ExcTag)
	v1811 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v40
	v1816 = F__ZN17Json_writer_arrayD2Ev(m, v40+int32(28))
	mBase = m.M
	v1817 = m.ExcPending
	if v1817 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L366
	}
L307:
	;
	goto L310
L308:
	;
	goto L309
L309:
	;
	if v1539 != 0 {
		goto L341
	} else {
		goto L342
	}
L310:
	;
	v1585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10300, 4)))
	if v1585 != 0 {
		goto L317
	} else {
		goto L318
	}
L312:
	;
	v1686 = int32(m.ExcTag)
	v1687 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v40
	v1692 = F__ZN18Json_writer_objectD2Ev(m, v40+int32(12))
	mBase = m.M
	v1693 = m.ExcPending
	if v1693 != 0 {
		goto L306
	} else {
		goto L340
	}
L313:
	;
	v1623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1568)), 0, 4)))
	v1624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1623)), 24, 1))))
	if v1624 != int32(1) {
		goto L329
	} else {
		goto L330
	}
L314:
	;
	v1613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 36, 4)))
	if v1613 != 0 {
		goto L313
	} else {
		goto L327
	}
L315:
	;
	if v1607 == int32(0) {
		goto L313
	} else {
		goto L326
	}
L316:
	;
	v1595 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 1))) = uint8(v1595)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = int32(16259480)
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1585)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v1599
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v1599
	if v1599 == v1595 {
		v1611 = v1585
		goto L314
	} else {
		goto L321
	}
L317:
	;
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1585)), 36, 4)))
	if v1586 == int32(0) {
		goto L316
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	v1589 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 8, 1))) = uint8(v1589)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = int32(16259480)
	v1607 = v1585
	goto L315
L320:
	;
	goto L319
L321:
	;
	goto L322
L322:
	;
	F__ZN11Json_writer12start_objectEv(m, v1599)
	mBase = m.M
	v1605 = m.ExcPending
	if v1605 != 0 {
		goto L324
	} else {
		goto L325
	}
L323:
	;
	v1606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10300, 4)))
	v1607 = v1606
	goto L315
L324:
	;
	goto L306
L325:
	;
	goto L323
L326:
	;
	v1611 = v1607
	goto L314
L327:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1568)), 0, 4)))
	v1617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 0, 4)))
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 12, 4)))
	m.T0[v1618].(func(*base.Module, int32, int32, int32))(m, v1614, l0, v40+int32(12))
	mBase = m.M
	v1620 = m.ExcPending
	if v1620 != 0 {
		goto L312
	} else {
		goto L328
	}
L328:
	;
	goto L313
L329:
	;
	v1670 = v1623
	v1674 = v1479
	goto L331
L330:
	;
	v1629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629)), 4, 4)))
	v1631 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1623)), 16, 8)))
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 0, 4)))
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1632)), 80, 4)))
	m.T0[v1633].(func(*base.Module, int32, int32, int64))(m, v40+int32(80), v1630, v1631)
	mBase = m.M
	v1635 = m.ExcPending
	if v1635 != 0 {
		goto L312
	} else {
		goto L332
	}
L331:
	;
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559)), 0, 4)))
	v1679 = F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb(m, l0, v1675, v1674, v40+int32(47), int32(0))
	mBase = m.M
	v1680 = m.ExcPending
	if v1680 != 0 {
		goto L312
	} else {
		goto L339
	}
L332:
	;
	v1636 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8)))
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 0, 4)))
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 60, 4)))
	v1639 = m.T0[v1638].(func(*base.Module, int32) int64)(m, v1630)
	mBase = m.M
	v1640 = m.ExcPending
	if v1640 != 0 {
		goto L312
	} else {
		goto L334
	}
L333:
	;
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1568)), 0, 4)))
	v1653 = base.F64_convert_i64_u(v1631)
	v1654 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 1224, 8)))
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 120, 4)))
	v1657 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 64, 8)))
	v1658 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 56, 8)))
	v1661 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 8)))
	v1664 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 0, 8)))
	v1666 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 48, 8)))
	v1670 = v1652
	v1674 = base.F64_add(base.F64_add(base.F64_mul(v1653, v1654), base.F64_add(base.F64_mul(v1653, base.F64_add(v1657, v1658)), v1661)), base.F64_mul(base.F64_mul(v1651, v1664), v1666))
	goto L331
L334:
	;
	if base.F64_gt(v1636, base.F64_convert_i64_u(v1639)) == int32(0) {
		goto L335
	} else {
		goto L336
	}
L335:
	;
	v1645 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8)))
	v1651 = v1645
	goto L333
L336:
	;
	goto L337
L337:
	;
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 0, 4)))
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646)), 60, 4)))
	v1648 = m.T0[v1647].(func(*base.Module, int32) int64)(m, v1630)
	mBase = m.M
	v1649 = m.ExcPending
	if v1649 != 0 {
		goto L312
	} else {
		goto L338
	}
L338:
	;
	v1651 = base.F64_convert_i64_u(v1648)
	goto L333
L339:
	;
	goto L303
L340:
	;
	{
		m.ExcTag = uint32(v1686)
		m.ExcVals[0] = uint64(v1687)
		m.ExcPending = 1
	}
	goto L306
L341:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1539)
	mBase = m.M
	v1696 = m.ExcPending
	if v1696 != 0 {
		goto L306
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	v1697 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 1))) = uint8(v1697)
	v1700 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18586400, 0, 8)))
	v1703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1703)), 4, 4)))
	v1705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1703)), 392, 8)))
	v1709 = v1560 - base.I64_trunc_sat_f64_u(base.F64_mul(v1565, base.F64_convert_i64_u(v1705)))
	v1710 = base.F64_convert_i64_u(v1709)
	v1711 = base.I64_trunc_sat_f64_u(v1710)
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 4)))
	v1713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 80, 4)))
	m.T0[v1713].(func(*base.Module, int32, int32, int64))(m, v40+int32(80), v1704, v1711)
	mBase = m.M
	v1715 = m.ExcPending
	if v1715 != 0 {
		goto L306
	} else {
		goto L345
	}
L344:
	;
	goto L343
L345:
	;
	v1716 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8)))
	v1717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 4)))
	v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1717)), 60, 4)))
	v1719 = m.T0[v1718].(func(*base.Module, int32) int64)(m, v1704)
	mBase = m.M
	v1720 = m.ExcPending
	if v1720 != 0 {
		goto L306
	} else {
		goto L347
	}
L346:
	;
	v1734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 120, 4)))
	v1735 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 64, 8)))
	v1736 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 56, 8)))
	v1739 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 8)))
	v1740 = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v1711), base.F64_add(v1735, v1736)), v1739)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 8))) = v1740
	v1742 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 0, 8)))
	v1743 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 48, 8)))
	goto L352
L347:
	;
	if base.F64_gt(v1716, base.F64_convert_i64_u(v1719)) == int32(0) {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1725 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8)))
	v1732 = v1725
	goto L346
L349:
	;
	goto L350
L350:
	;
	v1726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 4)))
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1726)), 60, 4)))
	v1728 = m.T0[v1727].(func(*base.Module, int32) int64)(m, v1704)
	mBase = m.M
	v1729 = m.ExcPending
	if v1729 != 0 {
		goto L306
	} else {
		goto L351
	}
L351:
	;
	v1730 = base.F64_convert_i64_u(v1728)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8))) = v1730
	v1732 = v1730
	goto L346
L352:
	;
	v1745 = F_log(m, base.F64_convert_i32_u(v540))
	mBase = m.M
	goto L353
L353:
	;
	v1754 = base.F64_add(base.F64_add(v1571, base.F64_div(base.F64_mul(v1700, base.F64_mul(v1745, v1710)), float64(0.6931471805599453))), base.F64_add(v1740, base.F64_mul(v1743, base.F64_mul(v1732, v1742))))
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
	if v1755 != 0 {
		goto L355
	} else {
		goto L356
	}
L355:
	;
	v1759 = F__ZN18Json_writer_object3addEPKcd(m, v40-int32(-64), int32(8435706), v1754)
	mBase = m.M
	v1760 = m.ExcPending
	if v1760 != 0 {
		goto L306
	} else {
		goto L358
	}
L356:
	;
	goto L357
L357:
	;
	v1765 = int32(0)
	if base.B2i32(base.F64_gt(v1479, v1754) == v1765)&(v466^int32(-1)) == v1765 {
		goto L360
	} else {
		goto L361
	}
L358:
	;
	F__ZN18Json_writer_object3addIjvEERS_PKcT_(m, v1759, int32(8468502), v540)
	mBase = m.M
	v1763 = m.ExcPending
	if v1763 != 0 {
		goto L306
	} else {
		goto L359
	}
L359:
	;
	goto L357
L360:
	;
	v1772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1774 = F_alloc_root(m, v1772, int32(40))
	mBase = m.M
	v1775 = m.ExcPending
	if v1775 != 0 {
		goto L306
	} else {
		goto L363
	}
L361:
	;
	goto L362
L362:
	;
	v1796 = F__ZN18Json_writer_object3addEPKcb(m, v40-int32(-64), int32(8567998), int32(0))
	mBase = m.M
	v1797 = m.ExcPending
	if v1797 != 0 {
		goto L306
	} else {
		goto L365
	}
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 0, 4))) = int32(16764500)
	v1778 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 4, 1))) = uint8(v1778)
	v1784 = F__ZN18Json_writer_object3addEPKcb(m, v40-int32(-64), int32(8567998), int32(1))
	mBase = m.M
	v1785 = m.ExcPending
	if v1785 != 0 {
		goto L306
	} else {
		goto L364
	}
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 28, 4))) = v1496
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 4, 1))) = uint8(v466)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 16, 8))) = v1709
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 8, 8))) = v1754
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 32, 4))) = v1496 + v471
	v1892 = v1774
	goto L130
L365:
	;
	v1892 = v1490
	goto L130
L366:
	;
	{
		m.ExcTag = uint32(v1810)
		m.ExcVals[0] = uint64(v1811)
		m.ExcPending = 1
	}
	v1946 = v40
	goto L83
L367:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = int32(16259480)
	v1854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	if v1854 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L368:
	;
	v1834 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 16, 8)))
	v1836 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1833)), 0, 8)))
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1839 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1838)), 392, 8)))
	v1840 = base.I64_div_u_s(v1834, v1839)
	v1844 = int32(1)
	v1847 = v1834 + v1560
	v1849 = base.F64_mul(v1565, base.F64_convert_i64_u(v1840))
	v1850 = v1566
	v1851 = base.F64_add(v1571, v1836)
	goto L367
L369:
	;
	v1823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 24, 1))))
	if v1823 != int32(1) {
		goto L372
	} else {
		goto L373
	}
L370:
	;
	goto L371
L371:
	;
	v1832 = v1679
	v1833 = v1679 + int32(48)
	goto L368
L372:
	;
	v1844 = int32(0)
	v1847 = v1560
	v1849 = v1565
	v1850 = v1490
	v1851 = v1571
	goto L367
L373:
	;
	goto L374
L374:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 0, 4))) = v1670
	v1832 = v1670
	v1833 = v1670 + int32(8)
	goto L368
L375:
	;
	if v1844 != 0 {
		goto L383
	} else {
		goto L384
	}
L376:
	;
	v1857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 1))))
	if v1857&int32(1) != 0 {
		goto L375
	} else {
		goto L377
	}
L377:
	;
	goto L378
L378:
	;
	F__ZN11Json_writer10end_objectEv(m, v1854)
	mBase = m.M
	v1861 = m.ExcPending
	if v1861 != 0 {
		goto L380
	} else {
		goto L381
	}
L379:
	;
	goto L375
L380:
	;
	m.ExcPending = 0
	m.G0 = v40
	F__ZSt9terminatev(m)
	mBase = m.M
	v1867 = m.ExcPending
	if v1867 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L382
	}
L381:
	;
	goto L379
L382:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L383:
	;
	v1868 = int32(4)
	v1559 = v1559 + v1868
	v1560 = v1847
	v1562 = v1562 + v1868
	v1565 = v1849
	v1566 = v1850
	v1568 = v1568 + v1868
	v1571 = v1851
	goto L301
L384:
	;
	goto L385
L385:
	;
	goto L302
L386:
	;
	v1892 = v1850
	goto L130
L387:
	;
	goto L388
L388:
	;
	goto L389
L389:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1539)
	mBase = m.M
	v1877 = m.ExcPending
	if v1877 != 0 {
		goto L391
	} else {
		goto L392
	}
L390:
	;
	v1892 = v1850
	goto L130
L391:
	;
	m.ExcPending = 0
	m.G0 = v40
	F__ZSt9terminatev(m)
	mBase = m.M
	v1883 = m.ExcPending
	if v1883 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L393
	}
L392:
	;
	goto L390
L393:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L394:
	;
	v1926 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 76, 1))))
	if v1926&int32(1) != 0 {
		goto L47
	} else {
		goto L395
	}
L395:
	;
	goto L396
L396:
	;
	F__ZN11Json_writer10end_objectEv(m, v1923)
	mBase = m.M
	v1930 = m.ExcPending
	if v1930 != 0 {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	m.ExcPending = 0
	m.G0 = v40
	F__ZSt9terminatev(m)
	mBase = m.M
	v1936 = m.ExcPending
	if v1936 != 0 {
		v1946 = v40
		goto L83
	} else {
		goto L400
	}
L399:
	;
	goto L47
L400:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L401:
	;
	{
		m.ExcTag = uint32(v1974)
		m.ExcVals[0] = uint64(v1975)
		m.ExcPending = 1
	}
	v2023 = v1946
	goto L50
L402:
	;
	v2010 = int32(4)
	v562 = v562 + v2010
	v564 = v1984
	v565 = v565 + v2010
	v566 = v1985
	v567 = v1986
	v568 = v621
	v570 = v1988
	v572 = v1989
	v573 = v1990
	goto L78
L403:
	;
	v1999 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 92, 1))))
	if v1999&int32(1) != 0 {
		goto L402
	} else {
		goto L404
	}
L404:
	;
	goto L405
L405:
	;
	F__ZN11Json_writer10end_objectEv(m, v1996)
	mBase = m.M
	v2003 = m.ExcPending
	if v2003 != 0 {
		goto L407
	} else {
		goto L408
	}
L406:
	;
	goto L402
L407:
	;
	m.ExcPending = 0
	m.G0 = v40
	F__ZSt9terminatev(m)
	mBase = m.M
	v2009 = m.ExcPending
	if v2009 != 0 {
		v2023 = v40
		goto L50
	} else {
		goto L409
	}
L408:
	;
	goto L406
L409:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L410:
	;
	{
		m.ExcTag = uint32(v2051)
		m.ExcVals[0] = uint64(v2052)
		m.ExcPending = 1
	}
	goto L44
}
func F__ZL23get_field_default_valueP3THDP5FieldP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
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
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v246 int32
	_ = v246
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v317 int32
	_ = v317
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int64
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int64
	_ = v503
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(1584)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 240, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v10 + int32(1584)
	return v563
L4:
	;
	v32 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 812, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 796, 4))) = int32(18486656)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 816, 2))) = uint16(v32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4))) = v10 + int32(818)
	v44 = l1 + int32(4)
	goto L16
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v21&int32(402657280) != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v563 = v4
	goto L3
L9:
	;
	goto L10
L10:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	if v26 == int32(15) {
		v563 = v4
		goto L3
	} else {
		goto L11
	}
L11:
	;
	goto L4
L12:
	;
	v563 = int32(0)
	goto L3
L13:
	;
	v544 = int32(1)
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 816, 1))))
	if v545 != v544 {
		v563 = v544
		goto L3
	} else {
		goto L167
	}
L14:
	;
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v526 != int32(1) {
		goto L13
	} else {
		goto L161
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8911554)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v489
	goto L13
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v45 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L15
L18:
	;
	v502 = int32(m.ExcTag)
	v503 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 816, 1))))
	if v506 == int32(1) {
		goto L153
	} else {
		goto L154
	}
L19:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v46, v10+int32(796), int32(41625), int32(0))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v142 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 368, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v54)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	if v57 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18486656)
	v61 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v61)
	v66 = F__ZN6String6appendEPKcm(m, l1, v10+int32(8), int32(1))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L18
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4)))
	if v110 == int32(0) {
		goto L13
	} else {
		goto L42
	}
L27:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4)))
	if v68 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v103 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v103)
	v108 = F__ZN6String6appendEPKcm(m, l1, v10+int32(8), int32(1))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L18
	} else {
		goto L41
	}
L29:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v73 = v72 + v68
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v74) <= base.Ui32(v73) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v76) <= base.Ui32(int32(4095)) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v73)), 0, 1))) = uint8(v91)
	if v68 != 0 {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	v82 = v76<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v82
	v84 = v82
	goto L35
L34:
	;
	v84 = v76
	goto L35
L35:
	;
	v86 = F__ZN13Binary_string11realloc_rawEm(m, v44, v84+v73)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	if v86 != 0 {
		goto L28
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v93+v94, v71, v68)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v97 + v68
	goto L28
L41:
	;
	goto L13
L42:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v115 = v114 + v110
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v116) <= base.Ui32(v115) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v118) <= base.Ui32(int32(4095)) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v115)), 0, 1))) = uint8(v133)
	if v110 != 0 {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v124 = v118<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v124
	v126 = v124
	goto L48
L47:
	;
	v126 = v118
	goto L48
L48:
	;
	v128 = F__ZN13Binary_string11realloc_rawEm(m, v44, v126+v115)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L18
	} else {
		goto L49
	}
L49:
	;
	if v128 != 0 {
		goto L13
	} else {
		goto L50
	}
L50:
	;
	goto L45
L51:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v135+v136, v113, v110)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v139 + v110
	goto L13
L54:
	;
	if v384 == int32(0) {
		goto L13
	} else {
		goto L150
	}
L55:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	if v473 == int32(1) {
		goto L146
	} else {
		goto L147
	}
L56:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L145
	}
L57:
	;
	if v14 == int32(16) {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 506, 1))))
	if v146 == int32(0) {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v152&v153 != 0 {
		goto L56
	} else {
		goto L64
	}
L61:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L62
	}
L62:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 484, 4)))
	if v151 != 0 {
		goto L55
	} else {
		goto L63
	}
L63:
	;
	goto L12
L64:
	;
	goto L57
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4))) = int32(2)
	v160 = int32(10082)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 818, 2))) = uint16(v160)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 116, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L18
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v373 = v10 + int32(796)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 132, 4)))
	v378 = m.T0[v377].(func(*base.Module, int32, int32, int32) int32)(m, l0, v373, v373)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L18
	} else {
		goto L117
	}
L68:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4)))
	v168 = v166 + v167
	v169 = int32(2)
	v177 = m.G0
	v179 = v177 - int32(80)
	goto L72
L69:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4)))
	v331 = v329 + (v328 - v168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4))) = v331
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	v335 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+v331)), 0, 1))) = uint8(v335)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4)))
	v339 = v337 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4))) = v339
	if v339 == int32(0) {
		goto L13
	} else {
		goto L105
	}
L70:
	;
	if v164 == int64(0) {
		goto L81
	} else {
		goto L82
	}
L72:
	;
	goto L73
L73:
	;
	goto L70
L81:
	;
	v209 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))) = uint16(v209)
	v328 = v168 + int32(1)
	goto L69
L82:
	;
	goto L83
L83:
	;
	v215 = int32(9692560)
	goto L85
L85:
	;
	goto L86
L86:
	;
	goto L88
L88:
	;
	goto L89
L89:
	;
	v222 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 64, 1))) = uint8(v222)
	v225 = v179 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v164) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v228 = base.I64_extend_i32_u(v169)
	v229 = v164
	v231 = v225
	goto L93
L91:
	;
	v250 = v164
	v252 = v225
	goto L92
L92:
	;
	v265 = base.I32_wrap_i64(v250)
	v267 = v252 + int32(1)
	goto L96
L93:
	;
	v240 = v231 - int32(1)
	v241 = base.I64_div_u_s(v229, v228)
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+base.I32_wrap_i64(v229-v241*v228))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))) = uint8(v246)
	if base.Ui64(int64(2147483647)) < base.Ui64(v241) {
		v229 = v241
		v231 = v240
		goto L93
	} else {
		goto L95
	}
L94:
	;
	v250 = v241
	v252 = v240
	goto L92
L95:
	;
	goto L94
L96:
	;
	v275 = base.I32_div_u_s(v265, v169)
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+(v265-v275*v169)&int32(255))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267-int32(2))), 0, 1))) = uint8(v281)
	v284 = v267 - int32(1)
	if base.Ui32(v169) <= base.Ui32(v265) {
		v265 = v275
		v267 = v284
		goto L96
	} else {
		goto L98
	}
L97:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v281)
	if v281 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L97
L99:
	;
	v290 = int32(0)
	goto L102
L100:
	;
	v317 = v168
	goto L101
L101:
	;
	v328 = v317
	goto L69
L102:
	;
	v299 = int32(1)
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v284)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v290+v299)), 0, 1))) = uint8(v302)
	v305 = v290 + v299
	if v302 != 0 {
		v290 = v305
		goto L102
	} else {
		goto L104
	}
L103:
	;
	v317 = v168 + v305
	goto L101
L104:
	;
	goto L103
L105:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v345 = v344 + v339
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v346) <= base.Ui32(v345) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v348) <= base.Ui32(int32(4095)) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v363 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361+v345)), 0, 1))) = uint8(v363)
	if v339 != 0 {
		goto L114
	} else {
		goto L115
	}
L109:
	;
	v354 = v348<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v354
	v356 = v354
	goto L111
L110:
	;
	v356 = v348
	goto L111
L111:
	;
	v358 = F__ZN13Binary_string11realloc_rawEm(m, v44, v356+v345)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L18
	} else {
		goto L112
	}
L112:
	;
	if v358 != 0 {
		goto L13
	} else {
		goto L113
	}
L113:
	;
	goto L108
L114:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v365+v366, v343, v339)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v369 + v339
	goto L13
L117:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 140, 4)))
	v382 = m.T0[v381].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L18
	} else {
		goto L118
	}
L118:
	;
	v384 = v382 & l2
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4)))
	if v385 == int32(0) {
		goto L54
	} else {
		goto L119
	}
L119:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 796, 4)))
	if v388 == int32(18521900) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v391 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v391)
	v396 = F__ZN6String6appendEPKcm(m, l1, v10+int32(8), int32(1))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L18
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v416 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v416
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v416)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(30)
	goto L127
L123:
	;
	v398 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v398)
	v403 = F__ZN6String6appendEPKcm(m, l1, v10+int32(8), int32(1))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L18
	} else {
		goto L124
	}
L124:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 804, 4)))
	v407 = F__ZN13Binary_string10append_hexEPKcj(m, v44, v405, v406)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L18
	} else {
		goto L125
	}
L125:
	;
	v409 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v409)
	v414 = F__ZN6String6appendEPKcm(m, l1, v10+int32(8), int32(1))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L18
	} else {
		goto L126
	}
L126:
	;
	goto L13
L127:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 444, 4)))
	v432 = m.T0[v431].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v449 = int32(m.ExcTag)
	v450 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v453 == int32(1) {
		goto L137
	} else {
		goto L138
	}
L130:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v438 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v10+int32(8), v429, v385, v432, v435, v10+int32(4))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	if v384 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	F__Z16append_unescapedP6StringPKcmb(m, l1, v440, v441, int32(0))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L129
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	F__ZN6String6appendERKS_(m, l1, v10+int32(8))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L129
	} else {
		goto L136
	}
L135:
	;
	goto L14
L136:
	;
	goto L14
L137:
	;
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v456)
	goto L140
L138:
	;
	goto L139
L139:
	;
	{
		m.ExcTag = uint32(v449)
		m.ExcVals[0] = uint64(v450)
		m.ExcPending = 1
	}
	goto L18
L140:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v458)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	goto L139
L142:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L18
	} else {
		goto L144
	}
L143:
	;
	goto L141
L144:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L145:
	;
	goto L55
L146:
	;
	v476 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v476)
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F_my_free(m, v478)
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L18
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8761110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v472
	goto L13
L149:
	;
	goto L148
L150:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	if v490 != int32(1) {
		goto L15
	} else {
		goto L151
	}
L151:
	;
	v493 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v493)
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F_my_free(m, v495)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L18
	} else {
		goto L152
	}
L152:
	;
	goto L17
L153:
	;
	v509 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 816, 1))) = uint8(v509)
	goto L156
L154:
	;
	goto L155
L155:
	;
	{
		m.ExcTag = uint32(v502)
		m.ExcVals[0] = uint64(v503)
		m.ExcPending = 1
	}
	goto L1
L156:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	F_my_free(m, v511)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	goto L155
L158:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L1
	} else {
		goto L160
	}
L159:
	;
	goto L157
L160:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L161:
	;
	v529 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v529)
	goto L162
L162:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v531)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	goto L13
L164:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L1
	} else {
		goto L166
	}
L165:
	;
	goto L163
L166:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L167:
	;
	v548 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 816, 1))) = uint8(v548)
	goto L168
L168:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 800, 4)))
	F_my_free(m, v550)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L1
	} else {
		goto L172
	}
L171:
	;
	v563 = v544
	goto L3
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL23innobase_table_is_emptyP14row_prebuilt_tb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v66 int32
	_ = v66
	var v83 int32
	_ = v83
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
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v364 int32
	_ = v364
	var v377 int32
	_ = v377
	var v378 int64
	_ = v378
	var v384 int32
	_ = v384
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	v11, v11__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(832)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	if v18 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(832)
	return v402
L2:
	;
	v402 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4)))
	v24 = v15 + int32(112)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v26 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 688, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v15 + int32(144)
	v40 = v15 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v40
	v43 = v15 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v40
	goto L5
L5:
	;
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v47
	v49 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 8))) = v49
	v51, v51__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(24), v51, v51__h)
	base.Simd_p_v128_store(m, v15, int32(8), v11, v11__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v47
	base.Simd_p_v128_store(m, v15, int32(72), v11, v11__h)
	base.Simd_p_v128_store(m, v15, int32(88), v11, v11__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = v47
	goto L7
L6:
	;
	F__ZN5mtr_tD2Ev(m, v24)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L59
	} else {
		goto L61
	}
L7:
	;
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 688, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = v66
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v66
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 712, 4))) = v66
	v83 = v15 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v83
	v86 = v15 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v83
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 1))))
	v92 = v90 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 1))) = uint8(v92)
	goto L10
L8:
	;
	v399 = int32(0)
	goto L6
L9:
	;
	v377 = int32(m.ExcTag)
	v378 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN5mtr_tD2Ev(m, v24)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L59
	} else {
		goto L60
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 8))) = int64(4294967299)
	v100 = int32(1)
	v102 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, v15+int32(8), v100, v22, v100, v24)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	F__ZN5mtr_t6commitEv(m, v24)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L9
	} else {
		goto L58
	}
L12:
	;
	if v102 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(2))), 0, 2))))
	v108 = int32(8)
	v114 = (v107<<(uint(v108)%32) | int32(base.Ui32(v107)>>(uint(v108)%32))) & int32(65535)
	v116 = int32(0)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v120 = (v116 - v118) & v104
	v121 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 42, 1))))
	if v121 < v116 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v107 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v131 = v114
	v132 = int32(116)
	goto L16
L16:
	;
	if base.Ui32(v131) < base.Ui32(v132) {
		goto L11
	} else {
		goto L18
	}
L17:
	;
	v131 = (v118 - int32(1)) & (v104 + v114)
	v132 = int32(112)
	goto L16
L18:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(40))), 0, 2))))
	v137 = int32(8)
	if base.Ui32((v136<<(uint(v137)%32)|int32(base.Ui32(v136)>>(uint(v137)%32)))&int32(65535)) < base.Ui32(v131) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v145 = v131 + v120
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 36, 4)))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v147&int32(1)-int32(6))), 0, 1))))
	if v153&int32(16) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v145
	v157 = v145
	goto L22
L21:
	;
	v157 = v104
	goto L22
L22:
	;
	v158 = v157
	goto L23
L23:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158-int32(2))), 0, 2))))
	v173 = int32(8)
	v179 = (v172<<(uint(v173)%32) | int32(base.Ui32(v172)>>(uint(v173)%32))) & int32(65535)
	v181 = int32(0)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v185 = (v181 - v183) & v158
	v186 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 42, 1))))
	if v186 < v181 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	goto L11
L25:
	;
	goto L24
L26:
	;
	if v172 == int32(0) {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	v196 = v179
	v197 = int32(116)
	goto L28
L28:
	;
	if base.Ui32(v196) < base.Ui32(v197) {
		goto L25
	} else {
		goto L30
	}
L29:
	;
	v196 = (v183 - int32(1)) & (v158 + v179)
	v197 = int32(112)
	goto L28
L30:
	;
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(40))), 0, 2))))
	v202 = int32(8)
	if base.Ui32((v201<<(uint(v202)%32)|int32(base.Ui32(v201)>>(uint(v202)%32)))&int32(65535)) < base.Ui32(v196) {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v210 = v196 + v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v210
	v213 = v210
	v216 = int32(0)
	goto L32
L32:
	;
	if v216&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L11
L34:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 168, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4)))
	if v229 == int32(-1) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v312 = v213
	goto L36
L36:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v318&int32(1)-int32(6))), 0, 1))))
	if v324&int32(32) != 0 {
		goto L53
	} else {
		goto L54
	}
L37:
	;
	F__ZN5mtr_t6commitEv(m, v24)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L9
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v240 = int32(8)
	v246 = int32(0)
	v248 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v22, int32(base.Ui32((v229^base.I32_rotr(v229, int32(16)))&int32(-16711936))>>(uint(v240)%32))^base.I32_rotr(v229, v240), int32(1), v24, v246, v246)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L9
	} else {
		goto L41
	}
L40:
	;
	v399 = int32(1)
	goto L6
L41:
	;
	if v248 == int32(0) {
		goto L11
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v248
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	v256 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 42, 1))))
	if int32(0) <= v256 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v259 = int32(101)
	goto L45
L44:
	;
	v259 = int32(99)
	goto L45
L45:
	;
	v260 = v253 + v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v260
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260-int32(2))), 0, 2))))
	v265 = int32(8)
	v271 = (v264<<(uint(v265)%32) | int32(base.Ui32(v264)>>(uint(v265)%32))) & int32(65535)
	v273 = int32(0)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v277 = v260 & (v273 - v275)
	v278 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 42, 1))))
	if v278 < v273 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v264 == int32(0) {
		goto L25
	} else {
		goto L49
	}
L47:
	;
	v288 = v271
	v289 = int32(116)
	goto L48
L48:
	;
	if base.Ui32(v288) < base.Ui32(v289) {
		goto L25
	} else {
		goto L50
	}
L49:
	;
	v288 = (v275 - int32(1)) & (v271 + v260)
	v289 = int32(112)
	goto L48
L50:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(40))), 0, 2))))
	v294 = int32(8)
	if base.Ui32((v293<<(uint(v294)%32)|int32(base.Ui32(v293)>>(uint(v294)%32)))&int32(65535)) < base.Ui32(v288) {
		goto L25
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v288 + v277
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v24, v304-int32(2), v304-int32(1))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L9
	} else {
		goto L52
	}
L52:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v312 = v311
	goto L36
L53:
	;
	if l1 != 0 {
		v158 = v312
		goto L23
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v327 = int32(1)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v312&(v329-v327)&int32(65531) == int32(112) {
		v213 = v312
		v216 = v327
		goto L32
	} else {
		goto L57
	}
L56:
	;
	goto L11
L57:
	;
	goto L33
L58:
	;
	goto L8
L59:
	;
	return int32(0)
L60:
	;
	{
		m.ExcTag = uint32(v377)
		m.ExcVals[0] = uint64(v378)
		m.ExcPending = 1
	}
	goto L59
L61:
	;
	v402 = v399
	goto L1
}
func F__ZL23innodb_sys_foreign_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12613)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18753632)
	return int32(0)
}
func F__ZL23innodb_sys_virtual_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12611)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18753184)
	return int32(0)
}
func F__ZL23sequence_create_handlerP10handlertonP11TABLE_SHAREP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	v4, v4__h = 0x0, 0x0
	v5 = int32(0)
	v7 = m.G0
	if l1 == v5 {
		v113 = v5
		return v113
	} else {
		v11 = F_alloc_root(m, l2, int32(1256))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v7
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
			if v11 == int32(0) {
				v113 = v5
			} else {
				v23 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 124, 4))) = v23
				v27 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 8))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = v23
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v11
				base.MemoryFill(m, v11+int32(144), v23, int32(68))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 232, 8))) = v27
				v45, v45__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v11, int32(216), v45, v45__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 368, 4))) = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 352, 4))) = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 332, 4))) = v23
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 252, 8))) = v27
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 248, 1))) = uint8(v23)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 240, 8))) = int64(8192)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 372, 1))) = uint8(v23)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1064, 8))) = v27
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 392, 8))) = int64(34359738432)
				v66, v66__h = 0xffffffffffffffff, 0x4000000040
				base.Simd_p_v128_store(m, v11, int32(376), v66, v66__h)
				base.Simd_p_v128_store(m, v11, int32(400), v4, v4__h)
				base.Simd_p_v128_store(m, v11, int32(416), v4, v4__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1080, 1))) = uint8(v23)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1084, 4))) = v23
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1088, 1))) = uint8(v23)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1072, 8))) = int64(64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1120, 4))) = v23
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1112, 8))) = v27
				base.Simd_p_v128_store(m, v11, int32(1096), v4, v4__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1136, 4))) = v23
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1144, 8))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1152, 4))) = v23
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1128, 8))) = v27
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1212, 8))) = int64(2)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1208, 2))) = uint16(v23)
				base.MemoryFill(m, v11+int32(432), v23, int32(632))
				base.Simd_p_v128_store(m, v11, int32(1224), v4, v4__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1248, 1))) = uint8(v23)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16071944)
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 752, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1244, 4))) = v110
				v113 = v11
			}
			return v113
		}
	}
}
