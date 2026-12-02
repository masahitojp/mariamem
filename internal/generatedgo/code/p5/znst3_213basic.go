package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4syncEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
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
	var v87 int32
	_ = v87
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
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
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v11 == v2 {
		v151 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v151
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v151 = int32(-1)
	goto L1
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v15&int32(16) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L13
	} else {
		goto L41
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v18 != v19 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	if v15&int32(8) == int32(0) {
		v151 = v2
		goto L1
	} else {
		goto L25
	}
L10:
	;
	v21 = int32(-1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l0, v21)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	goto L16
L13:
	;
	return int32(0)
L14:
	;
	if v25 == int32(-1) {
		v151 = v21
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v40, l0+int32(72), v41, v41+v42, v9+int32(12))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L13
	} else {
		goto L18
	}
L17:
	;
	if v48 == int32(2) {
		goto L3
	} else {
		goto L22
	}
L18:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v53 = v52 - v50
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v55 = F_fwrite(m, v50, int32(1), v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	if v55 != v53 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v48 == int32(1) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v64 = F_fflush(m, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	if v64 == int32(0) {
		v151 = int32(0)
		goto L1
	} else {
		goto L24
	}
L24:
	;
	goto L3
L25:
	;
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v72
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 98, 1))))
	if v74 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v127 = F___fseeko(m, v123, int64(0)-v121, int32(1))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L13
	} else {
		goto L36
	}
L27:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v121 = base.I64_extend_i32_s(v77 - v78)
	v122 = int32(0)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 24, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v89 = base.I64_extend_i32_s(v86 - v87)
	if int32(0) < v84 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v121 = base.I64_extend_i32_s((v92-v93)*v84) + v89
	v122 = int32(0)
	goto L26
L32:
	;
	goto L33
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v100 == v101 {
		v121 = v89
		v122 = int32(0)
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v103, v9, v104, v87, v100-v105)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L13
	} else {
		goto L35
	}
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v121 = base.I64_extend_i32_s(v111-(v109+v112)) + v89
	v122 = int32(1)
	goto L26
L36:
	;
	if v127 != 0 {
		goto L3
	} else {
		goto L37
	}
L37:
	;
	if v122 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v129
	goto L40
L39:
	;
	goto L40
L40:
	;
	v131 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v138
	v151 = v131
	goto L1
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE5closeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v6 == int32(0) {
		return int32(0)
	} else {
		v11 = m.G0
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			v27 = v6
			v30 = int32(m.ExcTag)
			v31 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			if v27 != 0 {
				v34 = F_fclose(m, v27)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
				} else {
					{
						m.ExcTag = uint32(v30)
						m.ExcVals[0] = uint64(v31)
						m.ExcPending = 1
					}
				}
			} else {
				{
					m.ExcTag = uint32(v30)
					m.ExcVals[0] = uint64(v31)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v16 = F_fclose(m, v6)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				v27 = v6
				v30 = int32(m.ExcTag)
				v31 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				if v27 != 0 {
					v34 = F_fclose(m, v27)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
					} else {
						{
							m.ExcTag = uint32(v30)
							m.ExcVals[0] = uint64(v31)
							m.ExcPending = 1
						}
					}
				} else {
					{
						m.ExcTag = uint32(v30)
						m.ExcVals[0] = uint64(v31)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v18 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, l0, v18, v18)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					v27 = v18
					v30 = int32(m.ExcTag)
					v31 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if v27 != 0 {
						v34 = F_fclose(m, v27)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
						} else {
							{
								m.ExcTag = uint32(v30)
								m.ExcVals[0] = uint64(v31)
								m.ExcPending = 1
							}
						}
					} else {
						{
							m.ExcTag = uint32(v30)
							m.ExcVals[0] = uint64(v31)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v14|v16 != 0 {
						v41 = int32(0)
					} else {
						v41 = l0
					}
					return v41
				}
			}
		}
	}
}
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE8overflowEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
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
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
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
	var v127 int32
	_ = v127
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
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v177 int32
	_ = v177
	var v194 int32
	_ = v194
	v2 = l1
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v14 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v194
L2:
	;
	v194 = int32(-1)
	goto L1
L3:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v17&int32(16) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v2 == int32(-1) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v50 = v21
	v51 = v20
	goto L4
L6:
	;
	goto L7
L7:
	;
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if base.Ui32(v27) < base.Ui32(int32(9)) {
		v42 = v3
		v43 = v22
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
	v50 = v42
	v51 = v43
	goto L4
L9:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 98, 1))))
	if v30 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v42 = v33
	v43 = v33 + v27 - int32(1)
	goto L8
L11:
	;
	goto L12
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v42 = v37
	v43 = v37 + v38 - int32(1)
	goto L8
L13:
	;
	v73 = v52
	v74 = v50
	goto L15
L14:
	;
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v73 != v74 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v66 = v52
	goto L18
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v12 + int32(16)
	v59 = v12 + int32(15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v59
	v66 = v59
	goto L18
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v2)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v70 = v68 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v73 = v70
	v74 = v72
	goto L15
L19:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 98, 1))))
	if v76 == int32(1) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	if v2 != int32(-1) {
		goto L47
	} else {
		goto L48
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v50
	goto L21
L23:
	;
	v81 = v73 - v74
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v83 = F_fwrite(m, v74, int32(1), v81, v82)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v90 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	return int32(0)
L27:
	;
	if v83 != v81 {
		v194 = int32(-1)
		goto L1
	} else {
		goto L28
	}
L28:
	;
	goto L22
L29:
	;
	v95 = v73
	v96 = v74
	v99 = v90
	goto L32
L30:
	;
	goto L31
L31:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L26
	} else {
		goto L46
	}
L32:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v99, l0+int32(72), v96, v95, v12+int32(4), v104, v104+v105, v12+int32(8))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L26
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v113 == v114 {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	if v111 == int32(3) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v120 = v119 - v113
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v122 = F_fwrite(m, v113, int32(1), v120, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L26
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(int32(1)) < base.Ui32(v111) {
		goto L2
	} else {
		goto L41
	}
L39:
	;
	if v122 != v120 {
		goto L2
	} else {
		goto L40
	}
L40:
	;
	goto L22
L41:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v130 = v129 - v127
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v132 = F_fwrite(m, v127, int32(1), v130, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L26
	} else {
		goto L42
	}
L42:
	;
	if v132 != v130 {
		goto L2
	} else {
		goto L43
	}
L43:
	;
	if v111 != int32(1) {
		goto L22
	} else {
		goto L44
	}
L44:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v141 != 0 {
		v95 = v139
		v96 = v137
		v99 = v141
		goto L32
	} else {
		goto L45
	}
L45:
	;
	goto L33
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	v177 = v2
	goto L49
L48:
	;
	v177 = int32(0)
	goto L49
L49:
	;
	v194 = v177
	goto L1
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE4peekEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v39 int64
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v99 int32
	_ = v99
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v15 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(15), l0, int32(1))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
		if v20 == int32(1) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25-int32(12))), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v28)), 24, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
			if v31 == v32 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v30)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v38 = int32(m.ExcTag)
					v39 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v38 == int32(1) {
						m.G0 = v8
						v45 = F___cxa_begin_catch(m, int32(v39))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v47 = int32(1)
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v50 = v48 - int32(12)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v52 = l0 + v51
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = v53 | v47
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v57)), 20, 1))))
							if v59&v47 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									v64 = int32(m.ExcTag)
									v65 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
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
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v86 = int32(-1)
									v87 = v47
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89-int32(12))), 0, 4)))
									v93 = l0 + v92
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v93, v94|v87)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v99 = v86
										m.G0 = v8 + int32(16)
										return v99
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v82 = v36
					if v82 == int32(-1) {
						v85 = int32(2)
					} else {
						v85 = int32(0)
					}
					v86 = v82
					v87 = v85
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89-int32(12))), 0, 4)))
					v93 = l0 + v92
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v93, v94|v87)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
						return int32(0)
					} else {
						v99 = v86
						m.G0 = v8 + int32(16)
						return v99
					}
				}
			} else {
				v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
				v82 = v81
				if v82 == int32(-1) {
					v85 = int32(2)
				} else {
					v85 = int32(0)
				}
				v86 = v82
				v87 = v85
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89-int32(12))), 0, 4)))
				v93 = l0 + v92
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
				F__ZNSt3__28ios_base5clearEj(m, v93, v94|v87)
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					return int32(0)
				} else {
					v99 = v86
					m.G0 = v8 + int32(16)
					return v99
				}
			}
		} else {
			v99 = int32(-1)
			m.G0 = v8 + int32(16)
			return v99
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERe(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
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
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(12))), 0, 4)))
			v29 = F__ZNSt3__26localeC1ERKS0_(m, v8, l0+v25+int32(28))
			mBase = m.M
			v31 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8, int32(27462208))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v50 = int32(m.ExcTag)
				v51 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v54 = F__ZNSt3__26localeD1Ev(m, v8)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
				} else {
					{
						m.ExcTag = uint32(v50)
						m.ExcVals[0] = uint64(v51)
						m.ExcPending = 1
					}
				}
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v57 == int32(1) {
					m.G0 = v8
					v64 = F___cxa_begin_catch(m, int32(v58))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v67 = int32(1)
						v68 = v66 | v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v68
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v72 = v70 - int32(12)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v74 = l0 + v73
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v75 | v68
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 20, 1))))
						if v80&v67 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124-int32(12))), 0, 4)))
								v128 = l0 + v127
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v128, v129|v130)
								mBase = m.M
								v133 = m.ExcPending
								if v133 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = int32(12)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-v34)), 0, 4)))
				v37 = l0 + v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v31, v38, int32(0), v37, v8+v34, v8+int32(4))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v50 = int32(m.ExcTag)
					v51 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v54 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
					} else {
						{
							m.ExcTag = uint32(v50)
							m.ExcVals[0] = uint64(v51)
							m.ExcPending = 1
						}
					}
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v57 == int32(1) {
						m.G0 = v8
						v64 = F___cxa_begin_catch(m, int32(v58))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v67 = int32(1)
							v68 = v66 | v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v68
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v72 = v70 - int32(12)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							v74 = l0 + v73
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v75 | v68
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 20, 1))))
							if v80&v67 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124-int32(12))), 0, 4)))
									v128 = l0 + v127
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v128, v129|v130)
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v101 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						if v103 <= int32(-32769) {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v106 | int32(4)
							v110 = int32(32768)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v110)
						} else {
							if int32(32768) <= v103 {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v114 | int32(4)
								v118 = int32(32767)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v118)
							} else {
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v103)
							}
						}
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124-int32(12))), 0, 4)))
						v128 = l0 + v127
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v128, v129|v130)
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERx(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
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
	var v16 int64
	_ = v16
	v4 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(4))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v9 == int32(0) {
			} else {
				v13 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v16 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v13))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8-int32(12))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11)), 24, 4)))
	if v13 == int32(0) {
		m.G0 = v6 + int32(16)
		return l0
	} else {
		v18 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v6+int32(8), l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			v56 = int32(m.ExcTag)
			v57 = int64(m.ExcVals[0])
			m.ExcPending = 0
			if v56 == int32(1) {
				m.G0 = v6
				v63 = F___cxa_begin_catch(m, int32(v57))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(12))), 0, 4)))
					F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v70)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						v74 = int32(m.ExcTag)
						v75 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						F___cxa_end_catch(m)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						F___cxa_end_catch(m)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							m.G0 = v6 + int32(16)
							return l0
						}
					}
				}
			} else {
				m.ExcPending = 1
				return int32(0)
			}
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 1))))
			if v20 != int32(1) {
				v93 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v6+int32(8))
				mBase = m.M
				v94 = m.ExcPending
				if v94 != 0 {
					return int32(0)
				} else {
					m.G0 = v6 + int32(16)
					return l0
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(12))), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v26)), 24, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v28)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					v46 = int32(m.ExcTag)
					v47 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					v52 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v6+int32(8))
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
					} else {
						{
							m.ExcTag = uint32(v46)
							m.ExcVals[0] = uint64(v47)
							m.ExcPending = 1
						}
					}
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v56 == int32(1) {
						m.G0 = v6
						v63 = F___cxa_begin_catch(m, int32(v57))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v70)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								v74 = int32(m.ExcTag)
								v75 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v6
								F___cxa_end_catch(m)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									m.ExcPending = 0
									m.G0 = v6
									F__ZSt9terminatev(m)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									m.G0 = v6 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					if v31 != int32(-1) {
						v93 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v6+int32(8))
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							return int32(0)
						} else {
							m.G0 = v6 + int32(16)
							return l0
						}
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(12))), 0, 4)))
						v39 = l0 + v38
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v39, v40|int32(1))
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							v46 = int32(m.ExcTag)
							v47 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							v52 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v6+int32(8))
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
							} else {
								{
									m.ExcTag = uint32(v46)
									m.ExcVals[0] = uint64(v47)
									m.ExcPending = 1
								}
							}
							v56 = int32(m.ExcTag)
							v57 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v56 == int32(1) {
								m.G0 = v6
								v63 = F___cxa_begin_catch(m, int32(v57))
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v70)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										v74 = int32(m.ExcTag)
										v75 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v6
										F___cxa_end_catch(m)
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											m.ExcPending = 0
											m.G0 = v6
											F__ZSt9terminatev(m)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v74)
												m.ExcVals[0] = uint64(v75)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											m.G0 = v6 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v93 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v6+int32(8))
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								m.G0 = v6 + int32(16)
								return l0
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IPKvEERS3_T_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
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
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v10+int32(4), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v121 = int32(m.ExcTag)
		v122 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v121 == int32(1) {
			m.G0 = v10
			v128 = F___cxa_begin_catch(m, int32(v122))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				return int32(0)
			} else {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
					v139 = int32(m.ExcTag)
					v140 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_end_catch(m)
					mBase = m.M
					v144 = m.ExcPending
					if v144 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v139)
							m.ExcVals[0] = uint64(v140)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v153 = m.ExcPending
					if v153 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
		if v16 != int32(1) {
			v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
			mBase = m.M
			v162 = m.ExcPending
			if v162 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return l0
			}
		} else {
			v19 = int32(12)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v19)), 0, 4)))
			v28 = F__ZNSt3__26localeC1ERKS0_(m, v10+v19, l0+v24+int32(28))
			mBase = m.M
			v32 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462224))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v40 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
				}
				v108 = int32(m.ExcTag)
				v109 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
				} else {
					{
						m.ExcTag = uint32(v108)
						m.ExcVals[0] = uint64(v109)
						m.ExcPending = 1
					}
				}
				v121 = int32(m.ExcTag)
				v122 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v121 == int32(1) {
					m.G0 = v10
					v128 = F___cxa_begin_catch(m, int32(v122))
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						return int32(0)
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							v139 = int32(m.ExcTag)
							v140 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F___cxa_end_catch(m)
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v139)
									m.ExcVals[0] = uint64(v140)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v153 = m.ExcPending
							if v153 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v45 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v108 = int32(m.ExcTag)
					v109 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
					} else {
						{
							m.ExcTag = uint32(v108)
							m.ExcVals[0] = uint64(v109)
							m.ExcPending = 1
						}
					}
					v121 = int32(m.ExcTag)
					v122 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v121 == int32(1) {
						m.G0 = v10
						v128 = F___cxa_begin_catch(m, int32(v122))
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							return int32(0)
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								v139 = int32(m.ExcTag)
								v140 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F___cxa_end_catch(m)
								mBase = m.M
								v144 = m.ExcPending
								if v144 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v139)
										m.ExcVals[0] = uint64(v140)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47-int32(12))), 0, 4)))
					v51 = l0 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))))
					if v53 == int32(1) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
						v89 = v56
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 40, 4)))
						v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, v89, l1)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v92 != 0 {
								v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v162 = m.ExcPending
								if v162 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
								v98 = l0 + v97
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v61 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v51+int32(28))
						mBase = m.M
						v65 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462528))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(32))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
								}
								v108 = int32(m.ExcTag)
								v109 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
								} else {
									{
										m.ExcTag = uint32(v108)
										m.ExcVals[0] = uint64(v109)
										m.ExcPending = 1
									}
								}
								v121 = int32(m.ExcTag)
								v122 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v121 == int32(1) {
									m.G0 = v10
									v128 = F___cxa_begin_catch(m, int32(v122))
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											v139 = int32(m.ExcTag)
											v140 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v144 = m.ExcPending
											if v144 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v150 = m.ExcPending
												if v150 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v139)
													m.ExcVals[0] = uint64(v140)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v84 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = v70
									v87 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))) = uint8(v87)
									v89 = v70
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 40, 4)))
									v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, v89, l1)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										v108 = int32(m.ExcTag)
										v109 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
										} else {
											{
												m.ExcTag = uint32(v108)
												m.ExcVals[0] = uint64(v109)
												m.ExcPending = 1
											}
										}
										v121 = int32(m.ExcTag)
										v122 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v121 == int32(1) {
											m.G0 = v10
											v128 = F___cxa_begin_catch(m, int32(v122))
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												return int32(0)
											} else {
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
													v139 = int32(m.ExcTag)
													v140 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F___cxa_end_catch(m)
													mBase = m.M
													v144 = m.ExcPending
													if v144 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v139)
															m.ExcVals[0] = uint64(v140)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v153 = m.ExcPending
													if v153 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v92 != 0 {
											v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										} else {
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
											v98 = l0 + v97
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v108 = int32(m.ExcTag)
												v109 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
												} else {
													{
														m.ExcTag = uint32(v108)
														m.ExcVals[0] = uint64(v109)
														m.ExcPending = 1
													}
												}
												v121 = int32(m.ExcTag)
												v122 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v121 == int32(1) {
													m.G0 = v10
													v128 = F___cxa_begin_catch(m, int32(v122))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														return int32(0)
													} else {
														v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															v139 = int32(m.ExcTag)
															v140 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F___cxa_end_catch(m)
															mBase = m.M
															v144 = m.ExcPending
															if v144 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v150 = m.ExcPending
																if v150 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v139)
																	m.ExcVals[0] = uint64(v140)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v153 = m.ExcPending
															if v153 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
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
