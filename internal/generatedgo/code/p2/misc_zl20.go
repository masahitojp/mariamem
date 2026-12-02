package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL20buf_buddy_block_freePv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v3 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(2))%32)+int32(16874736))), 0, 4)))
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0&int32(-2097152)+int32(base.Ui32(l0&int32(2097151)-v14)>>(uint(v9)%32))*int32(224))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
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
func F__ZL20check_vers_constantsP3THDP14partition_info(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int64
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v181 int32
	_ = v181
	var v192 int32
	_ = v192
	v3 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(48)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v21
	v26 = v18 - int32(1)
	v29 = l1 + int32(16)
	v34 = v3
	goto L2
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 4))) = v47
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4)))
	if int32(19) < v50 {
		v192 = v3
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v40 == int32(18584248) {
		v47 = v3
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v47 = v46
	goto L1
L4:
	;
	v44 = v34 + int32(1)
	if base.Ui32(v44) <= base.Ui32(v26) {
		v29 = v40
		v34 = v44
		goto L2
	} else {
		goto L5
	}
L5:
	;
	goto L3
L6:
	;
	m.G0 = v16 + int32(48)
	return v192
L7:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	v57 = F_alloc_root(m, v53, v54<<(uint(int32(3))%32))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = v57
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630824, 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	m.T0[v68].(func(*base.Module, int32, int32, int32))(m, v63, v16+int32(12), v66)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 96, 4)))
	if base.Ui32(v26) <= base.Ui32(v73) {
		v150 = v72
		v153 = v73
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8762267)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(8747539)
	F_my_error(m, int32(1690), int32(0), v16)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L8
	} else {
		goto L28
	}
L12:
	;
	v161 = int64(9223372036854775807)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 8))) = v161
	v163 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 92, 1))) = uint8(v163)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v153<<(uint(int32(3))%32))), 0, 8))) = v161
	v192 = v3
	goto L6
L13:
	;
	v81 = v72
	v85 = v72 + int32(96)
	v86 = v71
	goto L14
L14:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4)))
	v96 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l0, v16+int32(12), v94, v19+int32(8), int32(1))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L8
	} else {
		goto L16
	}
L15:
	;
	v150 = v143
	v153 = v146
	goto L12
L16:
	;
	if v96 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(0)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630824, 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32, int32, int32) int32)(m, v101, v16+int32(12), v16+int32(8))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	v110 = base.I64_extend_i32_s(v108)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 8))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v113<<(uint(int32(3))%32))), 0, 8))) = v110
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v118 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v118 != int32(1264) {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 48, 8)))
	v139 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4))))
	if v138 <= v139 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if base.Ui32(v121) < base.Ui32(v18-int32(2)) {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v125 = int64(2147483647)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 8))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v121<<(uint(int32(3))%32))), 0, 8))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v81
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 96, 4)))
	v150 = v135
	v153 = v136
	goto L12
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v81
	goto L26
L25:
	;
	goto L26
L26:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 96, 4)))
	if base.Ui32(v146) < base.Ui32(v26) {
		v81 = v143
		v85 = v143 + int32(96)
		v86 = v142
		goto L14
	} else {
		goto L27
	}
L27:
	;
	goto L15
L28:
	;
	v192 = int32(1)
	goto L6
}
func F__ZL20fill_answer_1_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(84))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8637830)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
			v34 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v14, l0, v10, v10+int32(8), int32(18482912), int32(6))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v27 << (uint(int32(6)) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(16282788)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16281908)
				v46 = F_alloc_root(m, v12, int32(8))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v46 == int32(0) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v14
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(18584248)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v46
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67 + int32(1)
					}
					v72 = F_alloc_root(m, v12, int32(84))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v72 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(11)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8547966)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
							v92 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v72, l0, v10, v10+int32(8), int32(18482912), int32(6))
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v85 * int32(1000)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = int32(16282788)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(16281908)
								v104 = F_alloc_root(m, v12, int32(8))
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v104 == int32(0) {
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
									}
									v130 = F_alloc_root(m, v12, int32(84))
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v130 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(7)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8638235)
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
											v150 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v130, l0, v10, v10+int32(8), int32(18482912), int32(6))
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4))) = v143 * int32(1000)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 80, 4))) = int32(16282788)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(16281908)
												v162 = F_alloc_root(m, v12, int32(8))
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v162 == int32(0) {
														v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
														v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
													}
													m.G0 = v10 + int32(16)
													return
												}
											}
										} else {
											v162 = F_alloc_root(m, v12, int32(8))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v162 == int32(0) {
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
													v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
												}
												m.G0 = v10 + int32(16)
												return
											}
										}
									}
								}
							}
						} else {
							v104 = F_alloc_root(m, v12, int32(8))
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v104 == int32(0) {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
								}
								v130 = F_alloc_root(m, v12, int32(84))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v130 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(7)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8638235)
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
										v150 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v130, l0, v10, v10+int32(8), int32(18482912), int32(6))
										mBase = m.M
										v151 = m.ExcPending
										if v151 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4))) = v143 * int32(1000)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 80, 4))) = int32(16282788)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(16281908)
											v162 = F_alloc_root(m, v12, int32(8))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v162 == int32(0) {
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
													v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
												}
												m.G0 = v10 + int32(16)
												return
											}
										}
									} else {
										v162 = F_alloc_root(m, v12, int32(8))
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v162 == int32(0) {
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
												v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
											}
											m.G0 = v10 + int32(16)
											return
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v46 = F_alloc_root(m, v12, int32(8))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v46 == int32(0) {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v14
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(18584248)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v46
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67 + int32(1)
				}
				v72 = F_alloc_root(m, v12, int32(84))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v72 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(11)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8547966)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
						v92 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v72, l0, v10, v10+int32(8), int32(18482912), int32(6))
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v85 * int32(1000)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = int32(16282788)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(16281908)
							v104 = F_alloc_root(m, v12, int32(8))
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v104 == int32(0) {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
								}
								v130 = F_alloc_root(m, v12, int32(84))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v130 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(7)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8638235)
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
										v150 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v130, l0, v10, v10+int32(8), int32(18482912), int32(6))
										mBase = m.M
										v151 = m.ExcPending
										if v151 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4))) = v143 * int32(1000)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 80, 4))) = int32(16282788)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(16281908)
											v162 = F_alloc_root(m, v12, int32(8))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v162 == int32(0) {
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
													v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
												}
												m.G0 = v10 + int32(16)
												return
											}
										}
									} else {
										v162 = F_alloc_root(m, v12, int32(8))
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v162 == int32(0) {
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
												v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
											}
											m.G0 = v10 + int32(16)
											return
										}
									}
								}
							}
						}
					} else {
						v104 = F_alloc_root(m, v12, int32(8))
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v104 == int32(0) {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
							}
							v130 = F_alloc_root(m, v12, int32(84))
							mBase = m.M
							v131 = m.ExcPending
							if v131 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v130 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(7)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8638235)
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
									v150 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v130, l0, v10, v10+int32(8), int32(18482912), int32(6))
									mBase = m.M
									v151 = m.ExcPending
									if v151 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4))) = v143 * int32(1000)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 80, 4))) = int32(16282788)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(16281908)
										v162 = F_alloc_root(m, v12, int32(8))
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v162 == int32(0) {
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
												v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
											}
											m.G0 = v10 + int32(16)
											return
										}
									}
								} else {
									v162 = F_alloc_root(m, v12, int32(8))
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v169 = m.ExcPending
										if v169 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v162 == int32(0) {
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v130
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(18584248)
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v162
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v181
											v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + int32(1)
										}
										m.G0 = v10 + int32(16)
										return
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
func F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v26 int32
	_ = v26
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v367 int32
	_ = v367
	var v373 int64
	_ = v373
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v387 int64
	_ = v387
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v537 int64
	_ = v537
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v907 int32
	_ = v907
	var v908, v908__h uint64
	_, _ = v908, v908__h
	var v911, v911__h uint64
	_, _ = v911, v911__h
	var v914, v914__h uint64
	_, _ = v914, v914__h
	var v917, v917__h uint64
	_, _ = v917, v917__h
	var v918, v918__h uint64
	_, _ = v918, v918__h
	var v926 int32
	_ = v926
	var v939 int32
	_ = v939
	var v947 int32
	_ = v947
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v975 int32
	_ = v975
	var v982 int32
	_ = v982
	var v997 int32
	_ = v997
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1039 int32
	_ = v1039
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1056 int32
	_ = v1056
	var v1075 int32
	_ = v1075
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1086 int32
	_ = v1086
	var v1091 int32
	_ = v1091
	var v1107 int32
	_ = v1107
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1176 int32
	_ = v1176
	var v1192 int32
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1207 int32
	_ = v1207
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1234 int32
	_ = v1234
	var v1246 int32
	_ = v1246
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1262 int32
	_ = v1262
	var v1266 int32
	_ = v1266
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1280 int32
	_ = v1280
	v3 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(272)
	m.G0 = v21
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v25 = int32(-1)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = F__Z19check_stack_overrunP3THDlPh(m, v26, int32(48000))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(272)
	return v1280
L2:
	;
	return int32(0)
L3:
	;
	if v28 != 0 {
		v1280 = v25
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v32 != int32(18558896) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v35 = F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG(m, l0, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	v39 = v3
	goto L7
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v24)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v40 + v43
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v24)), 0, 1))))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v49 + int32(4)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v48 + v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = l1
	if v23&int32(255) != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	if v35 == int32(-1) {
		v1280 = v25
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v39 = v35
	goto L7
L10:
	;
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v1246 - int32(4)
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v1253 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v24)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v1250 - v1253
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	v1259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1257+v24)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v1256 - v1259
	v1262 = int32(-1)
	if v1234 == v1262 {
		v1280 = v1262
		goto L1
	} else {
		goto L251
	}
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v59 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v65 = int32(0)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v66 != int32(3) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v1234 = int32(-1)
	goto L10
L15:
	;
	goto L16
L16:
	;
	v63 = F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG(m, l0, v59)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v1234 = v63
	goto L10
L18:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v1155 != 0 {
		goto L232
	} else {
		goto L233
	}
L19:
	;
	v1139 = v65
	v1141 = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 228, 4)))
	if v71 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 4)))
	v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 3, 1))))
	if v846 != 0 {
		goto L198
	} else {
		goto L199
	}
L23:
	;
	if v702 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L24:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	v586 = v21 + int32(268)
	v587 = int32(1)
	v592 = m.G0
	v594 = v592 - int32(16)
	m.G0 = v594
	v596 = v157
	goto L147
L25:
	;
	v578 = v576 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v578
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 260, 4))) = v580
	if v578 != 0 {
		v702 = v580
		goto L23
	} else {
		goto L145
	}
L26:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
	if v235 != v24 {
		goto L76
	} else {
		goto L77
	}
L27:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v75 < v74 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 264, 4))) = v77
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v74*int32(20))), 4, 2))))
	v86 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if int32(0) <= v86 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 1))))
	if v126&int32(10) != 0 {
		v156 = v77
		goto L43
	} else {
		goto L44
	}
L30:
	;
	if v86&int32(1) != 0 {
		v124 = v85
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v95 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4)))
	if v91&int32(5) != 0 {
		v124 = v85
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4))) = v113 + v85
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v118*int32(20))), 4, 2))))
	v124 = v122
	goto L29
L36:
	;
	if v85 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if v98 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v101 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v101)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	v105 = v85 - v101
	if v105 == int32(0) {
		v113 = v103
		goto L35
	} else {
		goto L39
	}
L39:
	;
	base.MemoryFill(m, v103+int32(1), int32(0), v105)
	v113 = v103
	goto L35
L40:
	;
	base.MemoryCopy(m, v78, v94, v85)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v113 = v78
	goto L35
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v157 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L44:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v129&int32(2) != 0 {
		v156 = v77
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v133 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v153 = v77 + v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 264, 4))) = v153
	v156 = v153
	goto L43
L47:
	;
	if v124 == int32(0) {
		goto L46
	} else {
		goto L51
	}
L48:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if v136 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v139 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v139)
	v142 = v124 - v139
	if v142 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	base.MemoryFill(m, v77+int32(1), int32(0), v142)
	goto L46
L51:
	;
	base.MemoryCopy(m, v77, v132, v124)
	goto L46
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v170
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4)))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4))) = v219 | v220
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v223 | v224
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v228 = F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG(m, l0, v227)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L2
	} else {
		goto L75
	}
L53:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v837 = v156
	v840 = v214 | v215
	goto L22
L54:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 3, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	if v160 != v161+int32(1) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v165 < v160 {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 56, 4)))
	if v167 != int32(3) {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	v171 = v170 - v78
	if v171 != v156-v77 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v576 = v174
	goto L25
L59:
	;
	goto L60
L60:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v176 = int32(0)
	if v171 == v176 {
		v200 = v176
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v200 != 0 {
		v576 = v175
		goto L25
	} else {
		goto L70
	}
L62:
	;
	goto L61
L63:
	;
	v181 = v78
	v182 = v77
	v183 = v171
	goto L64
L64:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	if v187 == v188 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v200 = v187 - v188
	goto L62
L66:
	;
	v190 = int32(1)
	v195 = v183 - v190
	if v195 != 0 {
		v181 = v181 + v190
		v182 = v182 + v190
		v183 = v195
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L65
L69:
	;
	v200 = v176
	goto L62
L70:
	;
	if v175 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v175
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 260, 4))) = v204
	v702 = v204
	goto L23
L72:
	;
	goto L73
L73:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v206 == int32(0) {
		goto L52
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 260, 4))) = v206
	v583 = v206
	goto L24
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4))) = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v78
	v1234 = v228
	goto L10
L76:
	;
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v424|v425 != 0 {
		goto L108
	} else {
		goto L109
	}
L77:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 232, 4)))
	if v237 == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v241 = int32(0)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v249 = m.T0[v237].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v70, int32(1), v241, v242, v243, v241, v241, v246|v247, v21)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L2
	} else {
		goto L80
	}
L79:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	v259 = int32(base.Ui32(v253+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v259 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	switch v249 + int32(1) {
	case 0:
		v1234 = v249
		goto L10
	case 1:
		v1280 = v65
		goto L1
	default:
		goto L79
	}
L81:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	base.MemoryFill(m, v260, int32(0), v259)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L2
	} else {
		goto L84
	}
L84:
	;
	if v264 != int32(-1) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v270 = v264
	goto L88
L86:
	;
	goto L87
L87:
	;
	v322 = l0 + int32(656)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v324 = m.T0[v323].(func(*base.Module, int32) int32)(m, v322)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L2
	} else {
		goto L92
	}
L88:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v291 = v286 + int32(base.Ui32(v270)>>(uint(int32(3))%32))&int32(536870904)
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 8))) = v292 | int64(1)<<(uint(base.I64_extend_i32_u(v270))%64)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v299 = m.T0[v298].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L2
	} else {
		goto L90
	}
L89:
	;
	goto L87
L90:
	;
	if v299 != int32(-1) {
		v270 = v299
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	if v324 == int32(-1) {
		v1234 = v249
		goto L10
	} else {
		goto L93
	}
L93:
	;
	v335 = v324
	goto L94
L94:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 332, 4)))
	if v347 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v1234 = v249
	goto L10
L96:
	;
	v351 = int32(0)
	v352 = v347
	v353 = v346
	goto L99
L97:
	;
	goto L98
L98:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v419 = m.T0[v418].(func(*base.Module, int32) int32)(m, v322)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L2
	} else {
		goto L105
	}
L99:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(base.Ui32(v351)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v373)>>(uint(base.I64_extend_i32_u(v351))%64))&int64(1)) != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L98
L101:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	v381 = v351 + v352*v335
	v386 = v379 + int32(base.Ui32(v381)>>(uint(int32(3))%32))&int32(536870904)
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 8))) = v387 | int64(1)<<(uint(base.I64_extend_i32_u(v381))%64)
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v395 = v393
	goto L103
L102:
	;
	v395 = v353
	goto L103
L103:
	;
	v397 = v351 + int32(1)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 332, 4)))
	if base.Ui32(v397) < base.Ui32(v398) {
		v351 = v397
		v352 = v398
		v353 = v395
		goto L99
	} else {
		goto L104
	}
L104:
	;
	goto L100
L105:
	;
	if v419 != int32(-1) {
		v335 = v419
		goto L94
	} else {
		goto L106
	}
L106:
	;
	goto L95
L107:
	;
	v1280 = v65
	goto L1
L108:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v570 <= v24 {
		goto L142
	} else {
		goto L143
	}
L109:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v429 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v448 != v24 {
		goto L118
	} else {
		goto L119
	}
L111:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	if v430 != v431 {
		goto L108
	} else {
		goto L114
	}
L112:
	;
	v437 = v428
	v438 = v427
	goto L113
L113:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 284, 4)))
	v443 = m.T0[v442].(func(*base.Module, int32, int32, int32) int32)(m, v440, v437, v438)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L2
	} else {
		goto L116
	}
L114:
	;
	if v430 != 0 {
		goto L110
	} else {
		goto L115
	}
L115:
	;
	v433 = int32(1)
	v437 = v428 + v433
	v438 = v427 + v433
	goto L113
L116:
	;
	if v443 != 0 {
		goto L108
	} else {
		goto L117
	}
L117:
	;
	goto L110
L118:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
	if v24 != v482 {
		goto L127
	} else {
		goto L128
	}
L119:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	if v450 != v451 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 228, 4)))
	if v454 != 0 {
		goto L118
	} else {
		goto L121
	}
L121:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	F__ZL20store_selargs_to_recP19st_part_prune_paramPP7SEL_ARGi(m, v457, v458, v450)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L2
	} else {
		goto L122
	}
L122:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v465 = m.T0[v464].(func(*base.Module, int32, int32, int32) int32)(m, v461, v21+int32(268), v21)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L2
	} else {
		goto L123
	}
L123:
	;
	if v465 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4))) = v469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4))) = v469
	v472 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = int32(9632)
	v477 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 4))) = v469 + v477
	v1139 = v477
	v1141 = v472
	goto L18
L125:
	;
	goto L126
L126:
	;
	v1234 = v3
	goto L10
L127:
	;
	v1139 = v65
	v1141 = int32(0)
	goto L18
L128:
	;
	goto L129
L129:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
	if v486 != v487 {
		v1139 = v65
		v1141 = int32(0)
		goto L18
	} else {
		goto L130
	}
L130:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	F__ZL20store_selargs_to_recP19st_part_prune_paramPP7SEL_ARGi(m, v491, v492-v486<<(uint(int32(2))%32), v486)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L2
	} else {
		goto L131
	}
L131:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 72, 4)))
	v500 = m.T0[v499].(func(*base.Module, int32, int32) int32)(m, v498, v21)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L2
	} else {
		goto L132
	}
L132:
	;
	if v500 != 0 {
		goto L107
	} else {
		goto L133
	}
L133:
	;
	v503 = l0 + int32(656)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v505 = m.T0[v504].(func(*base.Module, int32) int32)(m, v503)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L2
	} else {
		goto L134
	}
L134:
	;
	if v505 != int32(-1) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v511 = v505
	goto L138
L136:
	;
	goto L137
L137:
	;
	v1234 = int32(1)
	goto L10
L138:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 332, 4)))
	v531 = v528 + v529*v511
	v536 = v527 + int32(base.Ui32(v531)>>(uint(int32(3))%32))&int32(536870904)
	v537 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 8))) = v537 | int64(1)<<(uint(base.I64_extend_i32_u(v531))%64)
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v544 = m.T0[v543].(func(*base.Module, int32) int32)(m, v503)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L2
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	if v544 != int32(-1) {
		v511 = v544
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	v1234 = int32(-1)
	goto L10
L143:
	;
	goto L144
L144:
	;
	v573 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 1))) = uint8(v573)
	v1139 = v65
	v1141 = v573
	goto L18
L145:
	;
	v583 = v580
	goto L24
L146:
	;
	v702 = v583
	goto L23
L147:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 28, 4)))
	if v606 != int32(18558896) {
		v596 = v606
		goto L147
	} else {
		goto L149
	}
L148:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 3, 1))))
	v614 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584+v610*int32(20))), 4, 2))))
	v615 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	if int32(0) <= v615 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L148
L150:
	;
	m.G0 = v594 + int32(16)
	goto L146
L151:
	;
	if v615&int32(1) != 0 {
		goto L150
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 20, 4)))
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 1))))
	if v624 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v620&int32(5) != 0 {
		goto L150
	} else {
		goto L155
	}
L155:
	;
	goto L153
L156:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4))) = v647 + v614
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	v652 = v650 | v651
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v652
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 48, 4)))
	if v655 == int32(0) {
		goto L150
	} else {
		goto L162
	}
L157:
	;
	if v614 == int32(0) {
		goto L156
	} else {
		goto L161
	}
L158:
	;
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))))
	if v627 == int32(0) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	v631 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 1))) = uint8(v631)
	v634 = v614 - v631
	if v634 == int32(0) {
		goto L156
	} else {
		goto L160
	}
L160:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	base.MemoryFill(m, v637+int32(1), int32(0), v634)
	goto L156
L161:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	base.MemoryCopy(m, v644, v623, v614)
	goto L156
L162:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 56, 4)))
	if v658 != int32(3) {
		goto L150
	} else {
		goto L163
	}
L163:
	;
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 3, 1))))
	if v165 == v661 {
		goto L150
	} else {
		goto L164
	}
L164:
	;
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 3, 1))))
	if v663 != v661+int32(1) {
		goto L150
	} else {
		goto L165
	}
L165:
	;
	if v652&int32(5) != 0 {
		goto L150
	} else {
		goto L166
	}
L166:
	;
	v672 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584+v661*int32(20))), 9, 1))))
	if base.B2i32(v672 < int32(0)) != v587 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L150
L168:
	;
	v676 = F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb(m, v655, v584, v586, v21, v165, v587)
	mBase = m.M
	goto L167
L169:
	;
	goto L170
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 12, 4))) = v652
	v680 = F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb(m, v655, v584, v586, v594+int32(12), v165, v587)
	mBase = m.M
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(base.Ui32(v681)>>(uint(int32(1))%32))&int32(5) | v681&int32(-11)
	goto L167
L171:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	v708 = v21 + int32(264)
	v710 = v21 + int32(260)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v712 = int32(0)
	v717 = m.G0
	v719 = v717 - int32(16)
	m.G0 = v719
	v721 = v705
	goto L175
L172:
	;
	v830 = v702
	v831 = v156
	goto L173
L173:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v837 = v831
	v840 = v830 | v832
	goto L22
L174:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 260, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 264, 4)))
	v830 = v828
	v831 = v829
	goto L173
L175:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 32, 4)))
	if v731 != int32(18558896) {
		v721 = v731
		goto L175
	} else {
		goto L177
	}
L176:
	;
	v735 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 1))))
	if v735&int32(10) != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	goto L176
L178:
	;
	m.G0 = v719 + int32(16)
	goto L174
L179:
	;
	v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 1, 1))))
	if v738&int32(2) != 0 {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v741 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 3, 1))))
	v745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+v741*int32(20))), 4, 2))))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 24, 4)))
	v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 4, 1))))
	if v747 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4))) = v770 + v745
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4)))
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 1, 1))))
	v775 = v773 | v774
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4))) = v775
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 48, 4)))
	if v778 == int32(0) {
		goto L178
	} else {
		goto L187
	}
L182:
	;
	if v745 == int32(0) {
		goto L181
	} else {
		goto L186
	}
L183:
	;
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
	if v750 == int32(0) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	v754 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 1))) = uint8(v754)
	v757 = v745 - v754
	if v757 == int32(0) {
		goto L181
	} else {
		goto L185
	}
L185:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	base.MemoryFill(m, v760+int32(1), int32(0), v757)
	goto L181
L186:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	base.MemoryCopy(m, v767, v746, v745)
	goto L181
L187:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 56, 4)))
	if v781 != int32(3) {
		goto L178
	} else {
		goto L188
	}
L188:
	;
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 3, 1))))
	if v711 == v784 {
		goto L178
	} else {
		goto L189
	}
L189:
	;
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 3, 1))))
	if v786 != v784+int32(1) {
		goto L178
	} else {
		goto L190
	}
L190:
	;
	if v775&int32(10) != 0 {
		goto L178
	} else {
		goto L191
	}
L191:
	;
	v795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+v784*int32(20))), 9, 1))))
	v798 = int32(0)
	if v712^base.B2i32(v795<<(uint(int32(24))%32) < v798) == v798 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	goto L178
L193:
	;
	v803 = F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb(m, v778, v706, v708, v710, v711, v712)
	mBase = m.M
	goto L192
L194:
	;
	goto L195
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4))) = v775
	v807 = F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb(m, v778, v706, v708, v719+int32(12), v711, v712)
	mBase = m.M
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4))) = v808<<(uint(int32(1))%32)&int32(10) | v808&int32(-6)
	goto L192
L196:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v24 < v1131 {
		goto L229
	} else {
		goto L230
	}
L197:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 8))) = int64(0)
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 4))) = v1107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = int32(9632)
	goto L196
L198:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 316, 4)))
	if v848 != int32(4) {
		v1091 = v847
		goto L197
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	if v837 == v843 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	goto L200
L202:
	;
	v859 = int32(2)
	goto L204
L203:
	;
	v859 = int32(0)
	goto L204
L204:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	if v861 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 228, 4)))
	v1082 = m.T0[v1081].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v1075, int32(0), v21, v841, v843, v842-v841, v837-v843, v840&int32(-4)|base.B2i32(v841 == v842)|v859, l0+int32(656))
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L2
	} else {
		goto L228
	}
L206:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	if base.Ui32(v861) < base.Ui32(int32(16)) {
		v939 = v3
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v947 = v861 & int32(3)
	if v947 != 0 {
		goto L217
	} else {
		goto L218
	}
L208:
	;
	if base.Ui32(v21) < base.Ui32(v864+v861*int32(20)-int32(14)) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	if base.Ui32(v864+int32(4)) < base.Ui32(v21+v861<<(uint(int32(2))%32)) {
		v939 = v3
		goto L207
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v882 = v861 & int32(-4)
	v885 = v864 - int32(-64)
	v886 = v882
	v887 = v21
	goto L213
L212:
	;
	goto L211
L213:
	;
	v907 = int32(0)
	v908, v908__h = base.Simd_p_v128_load16_splat(m, v885-int32(60), v907)
	v911, v911__h = base.Simd_p_v128_load16_lane(m, v885-int32(40), v907, int32(1), v908, v908__h)
	v914, v914__h = base.Simd_p_v128_load16_lane(m, v885-int32(20), v907, int32(2), v911, v911__h)
	v917, v917__h = base.Simd_p_v128_load16_lane(m, v885, v907, int32(3), v914, v914__h)
	base.Simd_p_fx432(m, v887, v917, v917__h)
	v926 = v886 - int32(4)
	if v926 != 0 {
		v885 = v885 + int32(80)
		v886 = v926
		v887 = v887 + int32(16)
		goto L213
	} else {
		goto L215
	}
L214:
	;
	if v861 == v882 {
		goto L205
	} else {
		goto L216
	}
L215:
	;
	goto L214
L216:
	;
	v939 = v882
	goto L207
L217:
	;
	v959 = v939*int32(20) + v864 + int32(4)
	v960 = v947
	v961 = v21 + v939<<(uint(int32(2))%32)
	goto L220
L218:
	;
	v997 = v939
	goto L219
L219:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v939-v861) {
		goto L205
	} else {
		goto L223
	}
L220:
	;
	v975 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 4))) = v975
	v982 = v960 - int32(1)
	if v982 != 0 {
		v959 = v959 + int32(20)
		v960 = v982
		v961 = v961 + int32(4)
		goto L220
	} else {
		goto L222
	}
L221:
	;
	v997 = v947 + v939
	goto L219
L222:
	;
	goto L221
L223:
	;
	v1015 = v997*int32(20) + v864 - int32(-64)
	v1016 = v861 - v997
	v1017 = v21 + v997<<(uint(int32(2))%32)
	goto L224
L224:
	;
	v1033 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015-int32(60))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4))) = v1033
	v1035 = int32(4)
	v1039 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015-int32(40))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+v1035)), 0, 4))) = v1039
	v1045 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015-int32(20))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(8))), 0, 4))) = v1045
	v1049 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(12))), 0, 4))) = v1049
	v1056 = v1016 - v1035
	if v1056 != 0 {
		v1015 = v1015 + int32(80)
		v1016 = v1056
		v1017 = v1017 + int32(16)
		goto L224
	} else {
		goto L226
	}
L225:
	;
	goto L205
L226:
	;
	goto L225
L227:
	;
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v1091 = v1086
	goto L197
L228:
	;
	switch v1082 + int32(1) {
	case 0:
		goto L227
	case 1:
		v1234 = v1082
		goto L10
	default:
		goto L196
	}
L229:
	;
	v1133 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 1))) = uint8(v1133)
	goto L231
L230:
	;
	goto L231
L231:
	;
	v1139 = int32(1)
	v1141 = base.B2i32(v24 < v1131)
	goto L18
L232:
	;
	v1156 = F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG(m, l0, v1155)
	mBase = m.M
	v1157 = m.ExcPending
	if v1157 != 0 {
		goto L2
	} else {
		goto L235
	}
L233:
	;
	v1159 = int32(-1)
	goto L234
L234:
	;
	if v1141 != 0 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	v1159 = v1156
	goto L234
L236:
	;
	v1160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 1))) = uint8(v1160)
	goto L238
L237:
	;
	goto L238
L238:
	;
	if v1139 == int32(0) {
		v1234 = v1159
		goto L10
	} else {
		goto L239
	}
L239:
	;
	if v1159 != int32(-1) {
		v1207 = v1159
		goto L240
	} else {
		goto L241
	}
L240:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 8))) = int64(0)
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 4))) = v1222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = int32(9632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = int32(0)
	v1234 = v1207
	goto L10
L241:
	;
	v1167 = l0 + int32(656)
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v1169 = m.T0[v1168].(func(*base.Module, int32) int32)(m, v1167)
	mBase = m.M
	v1170 = m.ExcPending
	if v1170 != 0 {
		goto L2
	} else {
		goto L242
	}
L242:
	;
	if v1169 == int32(-1) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v1207 = int32(0)
	goto L240
L244:
	;
	goto L245
L245:
	;
	v1176 = v1169
	goto L246
L246:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	m.T0[v1192].(func(*base.Module, int32, int32))(m, l0, v1176)
	mBase = m.M
	v1194 = m.ExcPending
	if v1194 != 0 {
		goto L2
	} else {
		goto L248
	}
L247:
	;
	v1207 = int32(1)
	goto L240
L248:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v1196 = m.T0[v1195].(func(*base.Module, int32) int32)(m, v1167)
	mBase = m.M
	v1197 = m.ExcPending
	if v1197 != 0 {
		goto L2
	} else {
		goto L249
	}
L249:
	;
	if v1196 != int32(-1) {
		v1176 = v1196
		goto L246
	} else {
		goto L250
	}
L250:
	;
	goto L247
L251:
	;
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v1266 != int32(18558896) {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v1269 = F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG(m, l0, v1266)
	mBase = m.M
	v1270 = m.ExcPending
	if v1270 != 0 {
		goto L2
	} else {
		goto L255
	}
L253:
	;
	v1273 = int32(0)
	goto L254
L254:
	;
	v1280 = base.B2i32(v1273|v39|v1234 != int32(0))
	goto L1
L255:
	;
	if v1269 == int32(-1) {
		v1280 = v1262
		goto L1
	} else {
		goto L256
	}
L256:
	;
	v1273 = v1269
	goto L254
}
func F__ZL20fix_general_log_fileP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	v4 = m.G0
	v6 = v4 - int32(512)
	m.G0 = v6
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395636, 0, 1))))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405080, 0, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v6 + int32(512)
	return v156
L2:
	;
	v22 = int32(27464404)
	v25 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v25 != int32(10) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	F__Z21make_default_log_namePPcPKcb(m, int32(27405080), int32(8596534), int32(0))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405080, 0, 4)))
	if v20 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v156 = int32(1)
	goto L1
L7:
	;
	v92 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	if v9&int32(255) != 0 {
		goto L32
	} else {
		goto L33
	}
L8:
	;
	goto L7
L9:
	;
	v30 = int32(-100)
	goto L10
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v32 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v45 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v45 != int32(10) {
		goto L8
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	if v35 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v36 = base.AtomicFence(m)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v37 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	if v40 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v41 = base.AtomicFence(m)
	v43 = v30 + int32(2)
	if v43 != 0 {
		v30 = v43
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	goto L19
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v51 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L8
L21:
	;
	v85 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v85 == int32(10) {
		goto L19
	} else {
		goto L31
	}
L22:
	;
	goto L23
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v61 = base.AtomicRmwCmpxchg32(m, v22, int32(4), v57, v57+int32(1))
	if v57 != v61 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v64 = v51 | int32(-2147483648)
	v66 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v51, v64)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 8, 4)))
	v68 = F___timedwait(m, v22, v64)
	mBase = m.M
	goto L26
L25:
	;
	goto L24
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v76 = base.AtomicRmwCmpxchg32(m, v22, int32(4), v72, v72-int32(1))
	if v72 != v76 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if v68 == int32(0) {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v68 != int32(27) {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L21
L31:
	;
	goto L20
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405080, 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464448, 0, 4)))
	F__ZN9MYSQL_LOG5closeEj(m, v98+int32(8), int32(0))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v118 = int32(27464404)
	goto L39
L35:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464448, 0, 4)))
	v110 = F__ZN9MYSQL_LOG13generate_nameEPKcS1_bPc(m, v96, int32(8596534), int32(0), v6)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v114 = F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m, v105+int32(8), v110, int32(1), int32(2))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	goto L34
L38:
	;
	v152 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	v156 = int32(0)
	goto L1
L39:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	v130 = int32(1)
	v134 = v129 & int32(2147483647)
	if v134 != v130 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v141 != 0 {
		goto L48
	} else {
		goto L49
	}
L41:
	;
	v137 = v129 - v130
	goto L43
L42:
	;
	v137 = int32(0)
	goto L43
L43:
	;
	if v134 != int32(2147483647) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v141 = v137
	goto L46
L45:
	;
	v141 = int32(0)
	goto L46
L46:
	;
	v143 = base.AtomicRmwCmpxchg32(m, v118, int32(0), v129, v141)
	if v143 != v129 {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	goto L40
L48:
	;
	goto L38
L49:
	;
	v145 = int32(0)
	if base.B2i32(v128 == v145)&base.B2i32(v145 <= v129) != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	F___wasilibc_futex_wake_wasix(m, v118, v134)
	mBase = m.M
	goto L48
}
func F__ZL20fts_init_recover_docPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int64
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int64
	_ = v260
	var v261 int32
	_ = v261
	var v269 int64
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v317 int32
	_ = v317
	var v321 int64
	_ = v321
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	v3 = int32(0)
	v6 = int64(0)
	v13 = m.G0
	v15 = v13 - int32(192)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
	v25 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v3, int32(32), v3)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = int32(0)
	v44, v44__h = 0x0, 0x0
	v45 = int32(24)
	base.Simd_p_v128_store(m, v15, v45, v44, v44__h)
	base.Simd_p_v128_store(m, v15, int32(8), v44, v44__h)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(36))), 0, 4)))
	v54 = v52 + int32(16)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v45)), 0, 4)))
	if base.Ui32(v57) < base.Ui32(v54) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	return int32(0)
L3:
	;
	if v25 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v41 = v32
	goto L1
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v25
	v41 = v25
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(12399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = int32(12400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(12401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v76
	if v18 != 0 {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v60 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v25, int32(16))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L11
	}
L9:
	;
	v69 = v41
	v70 = v52
	v71 = v54
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(36))), 0, 4))) = v71
	v76 = v69 + v70
	goto L7
L11:
	;
	if v60 == int32(0) {
		v76 = v3
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(36))), 0, 4)))
	v69 = v60
	v70 = v66
	v71 = v66 + int32(16)
	goto L10
L13:
	;
	F__ZN2ib5fatalD2Ev(m, v180)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L2
	} else {
		goto L76
	}
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725476), int32(8702557), int32(5346))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L2
	} else {
		goto L75
	}
L15:
	;
	v94 = int32(0)
	v96 = v18
	v99 = v94
	v101 = v6
	v102 = v94
	goto L18
L16:
	;
	v269 = v6
	goto L17
L17:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t(m, v17, v276, v269, v277)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L2
	} else {
		goto L60
	}
L18:
	;
	if v99 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v269 = v260
	goto L17
L20:
	;
	if v257 != 0 {
		v96 = v257
		v99 = v258
		v101 = v260
		v102 = v261
		goto L18
	} else {
		goto L59
	}
L21:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(28))), 0, 1))))
	if v112 != int32(6) {
		goto L14
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	if v156 == int32(-1) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	v117 = int64(56)
	v119 = int64(65280)
	v121 = int64(40)
	v124 = int64(16711680)
	v126 = int64(24)
	v128 = int64(4278190080)
	v130 = int64(8)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(8))), 0, 4)))
	v257 = v154
	v258 = int32(1)
	v260 = v116<<(uint(v117)%64) | v116&v119<<(uint(v121)%64) | (v116&v124<<(uint(v126)%64) | v116&v128<<(uint(v130)%64)) | (int64(base.Ui64(v116)>>(uint(v130)%64))&v128 | int64(base.Ui64(v116)>>(uint(v126)%64))&v124 | (int64(base.Ui64(v116)>>(uint(v121)%64))&v119 | int64(base.Ui64(v116)>>(uint(v117)%64))))
	v261 = v102
	goto L20
L25:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(8))), 0, 4)))
	v257 = v161
	v258 = v99
	v260 = v101
	v261 = v102
	goto L20
L26:
	;
	goto L27
L27:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 20, 4)))
	if v163 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v203 = v163
	goto L30
L29:
	;
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 26, 2))))
	v166 = v164 & int32(32767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4))) = v166
	v169 = F_get_charset(m, v166, int32(16))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L2
	} else {
		goto L31
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v203
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 1))))
	if v205&int32(1) != 0 {
		goto L43
	} else {
		goto L44
	}
L31:
	;
	if v169 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v174 = v15 + int32(44)
	base.MemoryFill(m, v174, int32(0), int32(140))
	v180 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v174)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L2
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 20, 4))) = v169
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 20, 4)))
	v203 = v201
	goto L30
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4))) = int32(8919445)
	goto L36
L36:
	;
	v186 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v180, v15+int32(188))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZN2ib5fatalD2Ev(m, v180)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L2
	} else {
		goto L41
	}
L39:
	;
	v190 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v186, v15+int32(184))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	goto L13
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	if v99 == int32(1) {
		goto L54
	} else {
		goto L55
	}
L43:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 28, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 192, 4)))
	if v212&int32(16) != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v156
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v232
	goto L42
L46:
	;
	v225 = int32(0)
	goto L48
L47:
	;
	v220 = int32(base.Ui32(v212)>>(uint(int32(1))%32)) & int32(7)
	if v220 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 4)))
	v228 = F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m, v15+int32(8)|int32(4), v208, v225, v156, v227)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L2
	} else {
		goto L52
	}
L49:
	;
	v223 = int32(512) << (uint(v220) % 32)
	goto L51
L50:
	;
	v223 = int32(0)
	goto L51
L51:
	;
	v225 = v223
	goto L48
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v228
	goto L42
L53:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(8))), 0, 4)))
	v257 = v251
	v258 = v99 + int32(1)
	v260 = v101
	v261 = v156 + v102 + base.B2i32(v251 != int32(0))
	goto L20
L54:
	;
	F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser(m, v15+int32(8), int32(0), v21)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L2
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	F__ZL26fts_tokenize_document_nextP9fts_doc_tmS0_P17st_mysql_ftparser(m, v15+int32(8), v102, int32(0), v21)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L2
	} else {
		goto L58
	}
L57:
	;
	goto L53
L58:
	;
	goto L53
L59:
	;
	goto L19
L60:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	if v282 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v283, v284)
	mBase = m.M
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	F___wrap_free(m, v286)
	mBase = m.M
	F___wrap_free(m, v282)
	mBase = m.M
	goto L64
L62:
	;
	goto L63
L63:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4)))
	if v289 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L63
L65:
	;
	v290 = v289
	goto L68
L66:
	;
	goto L67
L67:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4))) = v317 + int32(1)
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 8)))
	if base.Ui64(v321) <= base.Ui64(v269) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v281, v290)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L2
	} else {
		goto L70
	}
L69:
	;
	goto L67
L70:
	;
	if v302 != 0 {
		v290 = v302
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 8))) = v269 + int64(1)
	goto L74
L73:
	;
	goto L74
L74:
	;
	m.G0 = v15 + int32(192)
	return int32(1)
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int64
	_ = v449
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(752)
	m.G0 = v14
	v16 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 720, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 728, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 740, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 732, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 724, 4))) = v14 + int32(720)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 736, 4))) = v14 + int32(732)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v32 = F___strchrnul(m, v30, int32(-1))
	mBase = m.M
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v34 == int32(255) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v56 = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v59 = F_strstr(m, v57, int32(8573954))
	mBase = m.M
	if v59 == v56 {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	if v38 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v38 = v32
	goto L5
L4:
	;
	v38 = v3
	goto L5
L5:
	;
	goto L2
L6:
	;
	v41 = int32(47)
	v42 = F___strchrnul(m, v30, v41)
	mBase = m.M
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v44 == v41 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v51 = v38
	goto L8
L8:
	;
	v55 = v51 + int32(1)
	goto L1
L9:
	;
	if v48 == int32(0) {
		v55 = v30
		goto L1
	} else {
		goto L13
	}
L10:
	;
	v48 = v42
	goto L12
L11:
	;
	v48 = int32(0)
	goto L12
L12:
	;
	goto L9
L13:
	;
	v51 = v48
	goto L8
L14:
	;
	v63 = F_strlen(m, v55)
	mBase = m.M
	v65 = F_thd_make_lex_string(m, l0, int32(0), v55, v63, int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v495 = v56
	goto L16
L16:
	;
	m.G0 = v14 + int32(752)
	return v495
L17:
	;
	return int32(0)
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v65
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v71 = int32(47)
	v72 = F___strchrnul(m, v70, v71)
	mBase = m.M
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v74 == v71 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v472 = int32(0)
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v473 == v472 {
		v485 = v472
		goto L148
	} else {
		goto L149
	}
L20:
	;
	F__ZN2ib4infoD2Ev(m, v429)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L17
	} else {
		goto L147
	}
L21:
	;
	if v78 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v78 = v72
	goto L24
L23:
	;
	v78 = int32(0)
	goto L24
L24:
	;
	goto L21
L25:
	;
	v81 = v78 - v70
	goto L27
L26:
	;
	v81 = int32(0)
	goto L27
L27:
	;
	if base.Ui32(v81) < base.Ui32(int32(321)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if v81 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876545), int32(8706011), int32(16044))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L17
	} else {
		goto L146
	}
L31:
	;
	base.MemoryCopy(m, v14+int32(352), v70, v81)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v88 = l1 + int32(12)
	v90 = l1 + int32(28)
	v92 = v14 + int32(352)
	v94 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v81)), 0, 1))) = uint8(v94)
	v98 = v14 + int32(144)
	v105 = F__Z21filename_to_tablenamePKcPcmb(m, v92, v98, int32(193), v94)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L17
	} else {
		goto L34
	}
L34:
	;
	v108 = F_thd_make_lex_string(m, l0, v94, v98, v105, int32(1))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L17
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 700, 4))) = v108
	v111 = int32(0)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v115 = int32(47)
	v116 = F___strchrnul(m, v114, v115)
	mBase = m.M
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if v118 == v115 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v123 = int32(1)
	v129 = F__Z21filename_to_tablenamePKcPcmb(m, v122+v123, v14+int32(144), int32(193), v123)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L17
	} else {
		goto L40
	}
L37:
	;
	v122 = v116
	goto L39
L38:
	;
	v122 = v111
	goto L39
L39:
	;
	goto L36
L40:
	;
	v132 = F_thd_make_lex_string(m, l0, v111, v14+int32(144), v129, int32(1))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L17
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 704, 4))) = v132
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v136 = int32(47)
	v137 = F___strchrnul(m, v135, v136)
	mBase = m.M
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if v139 == v136 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v143 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v143 = v137
	goto L45
L44:
	;
	v143 = int32(0)
	goto L45
L45:
	;
	goto L42
L46:
	;
	v146 = v143 - v135
	goto L48
L47:
	;
	v146 = int32(0)
	goto L48
L48:
	;
	if base.Ui32(v146) < base.Ui32(int32(321)) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v146 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876545), int32(8706011), int32(16060))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L17
	} else {
		goto L145
	}
L52:
	;
	base.MemoryCopy(m, v14+int32(352), v135, v146)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v153 = v14 + int32(352)
	v155 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v146)), 0, 1))) = uint8(v155)
	v159 = v14 + int32(144)
	v166 = F__Z21filename_to_tablenamePKcPcmb(m, v153, v159, int32(193), v155)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L17
	} else {
		goto L55
	}
L55:
	;
	v169 = F_thd_make_lex_string(m, l0, v155, v159, v166, int32(1))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L17
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 692, 4))) = v169
	v172 = int32(0)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v176 = int32(47)
	v177 = F___strchrnul(m, v175, v176)
	mBase = m.M
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	if v179 == v176 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v184 = int32(1)
	v190 = F__Z21filename_to_tablenamePKcPcmb(m, v183+v184, v14+int32(144), int32(193), v184)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L17
	} else {
		goto L61
	}
L58:
	;
	v183 = v177
	goto L60
L59:
	;
	v183 = v172
	goto L60
L60:
	;
	goto L57
L61:
	;
	v193 = F_thd_make_lex_string(m, l0, v172, v14+int32(144), v190, int32(1))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L17
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 696, 4))) = v193
	v201 = int32(0)
	v202 = v3
	v203 = v3
	v205 = v3
	goto L63
L63:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v201)), 0, 4)))
	v211 = F_strlen(m, v210)
	mBase = m.M
	v213 = F_thd_make_lex_string(m, l0, v202, v210, v211, int32(1))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L17
	} else {
		goto L65
	}
L64:
	;
	v378 = base.I32_extend16_s(v374)
	v382 = int32(base.Ui32(v378&int32(64512)) >> (uint(int32(10)) % 32))
	if v382&int32(1) != 0 {
		goto L111
	} else {
		goto L112
	}
L65:
	;
	goto L66
L66:
	;
	v215 = m.G1
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+int32(372))), 0, 4)))
	goto L69
L67:
	;
	if v220 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L17
	} else {
		goto L71
	}
L69:
	;
	v220 = F_thd_alloc(m, v218, int32(8))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	goto L67
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v245 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(0)
	goto L72
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = int32(18584248)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v220
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 724, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 724, 4))) = v239
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 728, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 728, 4))) = v241 + int32(1)
	goto L72
L76:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v201)), 0, 4)))
	v290 = F_strlen(m, v289)
	mBase = m.M
	v292 = F_thd_make_lex_string(m, l0, v213, v289, v290, int32(1))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L17
	} else {
		goto L87
	}
L77:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 40, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v205)), 0, 4)))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))))
	if v251&int32(1) != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 744, 4)))
	if v254 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	goto L82
L80:
	;
	v275 = v254
	goto L81
L81:
	;
	v278 = v275 + int32(base.Ui32(v203)>>(uint(int32(3))%32))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	v284 = v279 | int32(1)<<(uint(v203&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v284)
	goto L76
L82:
	;
	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	v266 = F_thd_calloc(m, l0, int32(base.Ui32(v257<<(uint(int32(1))%32)&int32(2046)+int32(6))>>(uint(int32(3))%32)))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 744, 4))) = v266
	v275 = v266
	goto L81
L84:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L17
	} else {
		goto L86
	}
L85:
	;
	goto L83
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	goto L88
L88:
	;
	v294 = m.G1
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(372))), 0, 4)))
	goto L91
L89:
	;
	if v299 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L17
	} else {
		goto L93
	}
L91:
	;
	v299 = F_thd_alloc(m, v297, int32(8))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	goto L89
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v324 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4))) = int32(0)
	goto L94
L96:
	;
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = int32(18584248)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = v299
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 736, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 736, 4))) = v318
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 740, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 740, 4))) = v320 + int32(1)
	goto L94
L98:
	;
	v373 = v203 + int32(1)
	v374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	if base.Ui32(v373) < base.Ui32(v374&int32(1023)) {
		v201 = v201 + int32(4)
		v202 = v292
		v203 = v373
		v205 = v205 + int32(12)
		goto L63
	} else {
		goto L109
	}
L99:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 40, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+v205)), 0, 4)))
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 1, 1))))
	if v330&int32(1) != 0 {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	v335 = v333 & int32(1023)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 744, 4)))
	if v336 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	goto L104
L102:
	;
	v354 = v336
	goto L103
L103:
	;
	v355 = v203 + v335
	v358 = v354 + int32(base.Ui32(v355)>>(uint(int32(3))%32))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))))
	v364 = v359 | int32(1)<<(uint(v355&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))) = uint8(v364)
	goto L98
L104:
	;
	v345 = F_thd_calloc(m, l0, int32(base.Ui32(v335<<(uint(int32(1))%32)+int32(6))>>(uint(int32(3))%32)))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 744, 4))) = v345
	v354 = v345
	goto L103
L106:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L17
	} else {
		goto L108
	}
L107:
	;
	goto L105
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	goto L64
L110:
	;
	if v382&int32(4) != 0 {
		goto L121
	} else {
		goto L122
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = int32(3)
	goto L110
L112:
	;
	goto L113
L113:
	;
	if v382&int32(2) != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = int32(4)
	goto L110
L115:
	;
	goto L116
L116:
	;
	if v382&int32(16) != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = int32(2)
	goto L110
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = int32(1)
	goto L110
L120:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v411 != 0 {
		goto L19
	} else {
		goto L130
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 708, 4))) = int32(3)
	goto L120
L122:
	;
	goto L123
L123:
	;
	if v382&int32(8) != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 708, 4))) = int32(4)
	goto L120
L125:
	;
	goto L126
L126:
	;
	if v378 < int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 708, 4))) = int32(2)
	goto L120
L128:
	;
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 708, 4))) = int32(1)
	goto L120
L130:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v415 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v412, int32(1), int32(0))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L17
	} else {
		goto L131
	}
L131:
	;
	if v415 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v419&int32(4) != 0 {
		goto L19
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v457 = base.AtomicRmwSub32(m, v415, int32(352), int32(1))
	goto L19
L135:
	;
	v423 = v14 + int32(4)
	base.MemoryFill(m, v423, int32(0), int32(140))
	v429 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v423)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L17
	} else {
		goto L136
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 748, 4))) = int32(8923570)
	goto L137
L137:
	;
	v435 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v429, v14+int32(748))
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v448 = int32(m.ExcTag)
	v449 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib4infoD2Ev(m, v429)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L17
	} else {
		goto L144
	}
L140:
	;
	v437 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v435, v90)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 748, 4))) = int32(8922848)
	v443 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v437, v14+int32(748))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L139
	} else {
		goto L142
	}
L142:
	;
	v445 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v443, v88)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L139
	} else {
		goto L143
	}
L143:
	;
	goto L20
L144:
	;
	{
		m.ExcTag = uint32(v448)
		m.ExcVals[0] = uint64(v449)
		m.ExcPending = 1
	}
	goto L17
L145:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	goto L19
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 716, 4))) = v485
	v490 = F_thd_memdup(m, l0, v14+int32(688), int32(60))
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L17
	} else {
		goto L152
	}
L149:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 12, 4)))
	if v476 == int32(0) {
		v485 = v472
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v480 = F_strlen(m, v476)
	mBase = m.M
	v482 = F_thd_make_lex_string(m, l0, int32(0), v476, v480, int32(1))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L17
	} else {
		goto L151
	}
L151:
	;
	v485 = v482
	goto L148
L152:
	;
	v495 = v490
	goto L16
}
func F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v13
	if v13 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 580, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v18
			if v18 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 304, 4)))
				v23 = v22
			} else {
				v23 = int32(0)
			}
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 523, 1))) = uint8(v24)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 552, 4)))
			if v27 == v24 {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v30 != 0 {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
					if v31 != 0 {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
						v37 = v32
						for {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4))) = int32(0)
							v47 = v37 + int32(4)
							if base.Ui32(v47) < base.Ui32(v32+v31<<(uint(int32(2))%32)) {
								v37 = v47
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
				} else {
				}
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 404, 4)))
				switch v64 - int32(1) {
				case 0:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 388, 4))) = int32(64)
					v69 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 404, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 352, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 332, 4))) = v69
					v81 = int32(636)
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v81)), 0, 4)))
					v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v63)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return
					} else {
						F__Z18close_thread_tableP3THDPP5TABLE(m, v12, v10+int32(12))
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return
						} else {
							if v23 != 0 {
								F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m, v12, v23, v10+int32(8))
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									return
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
									F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v12+int32(296), v98)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
										F_my_free(m, v139)
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return
										} else {
											v142 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
											m.G0 = v10 + int32(16)
											return
										}
									}
								}
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
								F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v12+int32(296), v98)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									F_my_free(m, v139)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
										m.G0 = v10 + int32(16)
										return
									}
								}
							}
						}
					}
				case 1:
					v76 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 352, 4))) = v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 404, 4))) = v76
					v81 = int32(644)
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v81)), 0, 4)))
					v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v63)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return
					} else {
						F__Z18close_thread_tableP3THDPP5TABLE(m, v12, v10+int32(12))
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return
						} else {
							if v23 != 0 {
								F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m, v12, v23, v10+int32(8))
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									return
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
									F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v12+int32(296), v98)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
										F_my_free(m, v139)
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return
										} else {
											v142 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
											m.G0 = v10 + int32(16)
											return
										}
									}
								}
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
								F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v12+int32(296), v98)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									F_my_free(m, v139)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
										m.G0 = v10 + int32(16)
										return
									}
								}
							}
						}
					}
				default:
					F__Z18close_thread_tableP3THDPP5TABLE(m, v12, v10+int32(12))
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return
					} else {
						if v23 != 0 {
							F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m, v12, v23, v10+int32(8))
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								return
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
								F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v12+int32(296), v98)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									F_my_free(m, v139)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
										m.G0 = v10 + int32(16)
										return
									}
								}
							}
						} else {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v12+int32(296), v98)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								return
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
								F_my_free(m, v139)
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									return
								} else {
									v142 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
									m.G0 = v10 + int32(16)
									return
								}
							}
						}
					}
				}
			} else {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 404, 4)))
				switch v102 - int32(1) {
				case 0:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 388, 4))) = int32(64)
					v107 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 404, 4))) = v107
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 352, 4))) = v107
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 332, 4))) = v107
					v119 = int32(636)
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v119)), 0, 4)))
					v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, v101)
					mBase = m.M
					v124 = m.ExcPending
					if v124 != 0 {
						return
					} else {
						if v23 != 0 {
							F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m, v12, v23, v10+int32(8))
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								return
							} else {
								F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, v12, v13)
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									F_my_free(m, v139)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
										m.G0 = v10 + int32(16)
										return
									}
								}
							}
						} else {
							F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, v12, v13)
							mBase = m.M
							v131 = m.ExcPending
							if v131 != 0 {
								return
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
								F_my_free(m, v139)
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									return
								} else {
									v142 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
									m.G0 = v10 + int32(16)
									return
								}
							}
						}
					}
				case 1:
					v114 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 352, 4))) = v114
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 404, 4))) = v114
					v119 = int32(644)
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v119)), 0, 4)))
					v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, v101)
					mBase = m.M
					v124 = m.ExcPending
					if v124 != 0 {
						return
					} else {
						if v23 != 0 {
							F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m, v12, v23, v10+int32(8))
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								return
							} else {
								F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, v12, v13)
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									F_my_free(m, v139)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
										m.G0 = v10 + int32(16)
										return
									}
								}
							}
						} else {
							F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, v12, v13)
							mBase = m.M
							v131 = m.ExcPending
							if v131 != 0 {
								return
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
								F_my_free(m, v139)
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									return
								} else {
									v142 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
									m.G0 = v10 + int32(16)
									return
								}
							}
						}
					}
				default:
					if v23 != 0 {
						F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m, v12, v23, v10+int32(8))
						mBase = m.M
						v129 = m.ExcPending
						if v129 != 0 {
							return
						} else {
							F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, v12, v13)
							mBase = m.M
							v131 = m.ExcPending
							if v131 != 0 {
								return
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
								F_my_free(m, v139)
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									return
								} else {
									v142 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
									m.G0 = v10 + int32(16)
									return
								}
							}
						}
					} else {
						F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, v12, v13)
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							return
						} else {
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							F_my_free(m, v139)
							mBase = m.M
							v141 = m.ExcPending
							if v141 != 0 {
								return
							} else {
								v142 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(-1)
								m.G0 = v10 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		m.G0 = v10 + int32(16)
		return
	}
}
func F__ZL20repartition_keycacheP3THDP12st_key_cachely(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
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
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+l2)), 0, 8))) = l3
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v11)
	v14 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 1))))
	if v15 != 0 {
		v16 = int32(27404240)
		v17 = F___pthread_mutex_lock(m, v16)
		mBase = m.M
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v25 = F___pthread_mutex_unlock(m, v16)
		mBase = m.M
		v27 = F_repartition_key_cache_internal(m, l1, v22, v23, v21, v20, v18, v19, int32(1))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v40 = base.B2i32(v27 == int32(0))
			v42 = F___pthread_mutex_lock(m, int32(27404240))
			mBase = m.M
			v43 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v43)
			return base.B2i32(v40 != v43)
		}
	} else {
		v40 = int32(0)
		v42 = F___pthread_mutex_lock(m, int32(27404240))
		mBase = m.M
		v43 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v43)
		return base.B2i32(v40 != v43)
	}
}
func F__ZL20serialize_gtid_stateP21rpl_binlog_state_basePhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int64
	_ = v203
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v213 int64
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v265 int64
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int64
	_ = v270
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v315 int32
	_ = v315
	var v316 int64
	_ = v316
	var v317 int64
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int64
	_ = v322
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	goto L1
L1:
	;
	v15 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v17 == v15 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v35 = base.I64_extend_i32_u(v34)
	v43 = l1 & int32(-8)
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
	v45 = int64(-1)
	v47 = l1 & int32(7)
	v48 = int32(3)
	v49 = v47 << (uint(v48) % 32)
	v50 = base.I64_extend_i32_u(v49)
	v60 = int32(66) - base.I32_wrap_i64(base.I64_clz(v35|int64(1)))
	v62 = int32(base.Ui32(v60) >> (uint(v48) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = v44&(v45<<(uint(v50)%64)^v45) | (base.I64_extend_i32_u(v62-int32(base.Ui32(v60)>>(uint(int32(6))%32)))|v35<<(uint(int64(3))%64))<<(uint(v50)%64)
	v74 = v62 + int32(1)
	v77 = int32(base.Ui32(v74)>>(uint(v48)%32)) | v74
	if base.Ui32(int32(8)) <= base.Ui32(v77+v47) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v34 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v22 = v15
	v23 = v15
	goto L8
L8:
	;
	v24 = F_my_hash_element(m, l0, v23)
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v26 = v25 + v22
	v28 = v23 + int32(1)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v28) < base.Ui32(v29) {
		v22 = v26
		v23 = v28
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v34 = v26
	goto L4
L10:
	;
	goto L9
L11:
	;
	v89 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587560), int32(0), 8)))))
	v90 = int64(1)
	v91 = v89 + v90
	v99 = v86 & int32(-8)
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
	v101 = int64(-1)
	v103 = v86 & int32(7)
	v104 = int32(3)
	v105 = v103 << (uint(v104) % 32)
	v106 = base.I64_extend_i32_u(v105)
	v116 = int32(66) - base.I32_wrap_i64(base.I64_clz(v91|v90))
	v118 = int32(base.Ui32(v116) >> (uint(v104) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v100&(v101<<(uint(v106)%64)^v101) | (base.I64_extend_i32_u(v118-int32(base.Ui32(v116)>>(uint(int32(6))%32)))|v91<<(uint(int64(3))%64))<<(uint(v106)%64)
	v130 = v118 + int32(1)
	v133 = int32(base.Ui32(v130)>>(uint(v104)%32)) | v130
	if base.Ui32(int32(8)) <= base.Ui32(v133+v103) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 8))) = int64(base.Ui64(v35) >> (uint(base.I64_extend_i32_u(int32(61)-v49)) % 64))
	goto L14
L13:
	;
	goto L14
L14:
	;
	v86 = l1 + v77
	goto L11
L15:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v143 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 8))) = int64(base.Ui64(v91) >> (uint(base.I64_extend_i32_u(int32(61)-v105)) % 64))
	goto L18
L17:
	;
	goto L18
L18:
	;
	v142 = v86 + v133
	goto L15
L19:
	;
	v150 = v142
	v152 = int32(0)
	goto L22
L20:
	;
	v383 = v142
	goto L21
L21:
	;
	return v383 - l1
L22:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v152) < base.Ui32(v161) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v383 = v367
	goto L21
L24:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4)))
	if v169 != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v152*int32(12))), 8, 4)))
	v168 = v167
	goto L27
L26:
	;
	v168 = int32(0)
	goto L27
L27:
	;
	goto L24
L28:
	;
	v171 = v168 + int32(4)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4)))
	v176 = int32(0)
	v177 = v150
	goto L31
L29:
	;
	v367 = v150
	goto L30
L30:
	;
	v378 = v152 + int32(1)
	if v378 != v143 {
		v150 = v367
		v152 = v378
		goto L22
	} else {
		goto L59
	}
L31:
	;
	if base.Ui32(v176) < base.Ui32(v172) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v367 = v359
	goto L30
L33:
	;
	v362 = v176 + int32(1)
	if base.Ui32(v362) <= base.Ui32(v172) {
		v176 = v362
		v177 = v359
		goto L31
	} else {
		goto L58
	}
L34:
	;
	if base.Ui32(l2+v142-int32(19)) < base.Ui32(v177) {
		goto L43
	} else {
		goto L44
	}
L35:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 12, 4)))
	if base.Ui32(v176) < base.Ui32(v189) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L37
L37:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4)))
	v199 = v198
	goto L34
L38:
	;
	if v169 != v196 {
		v199 = v196
		goto L34
	} else {
		goto L42
	}
L39:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v176*int32(12))), 8, 4)))
	v196 = v195
	goto L41
L40:
	;
	v196 = int32(0)
	goto L41
L41:
	;
	goto L38
L42:
	;
	v359 = v177
	goto L33
L43:
	;
	return int32(-1)
L44:
	;
	goto L45
L45:
	;
	v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))))
	v211 = v177 & int32(-8)
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 8)))
	v213 = int64(-1)
	v215 = v177 & int32(7)
	v216 = int32(3)
	v217 = v215 << (uint(v216) % 32)
	v218 = base.I64_extend_i32_u(v217)
	v228 = int32(66) - base.I32_wrap_i64(base.I64_clz(v203|int64(1)))
	v230 = int32(base.Ui32(v228) >> (uint(v216) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 8))) = v212&(v213<<(uint(v218)%64)^v213) | (base.I64_extend_i32_u(v230-int32(base.Ui32(v228)>>(uint(int32(6))%32)))|v203<<(uint(int64(3))%64))<<(uint(v218)%64)
	v242 = v230 + int32(1)
	v245 = int32(base.Ui32(v242)>>(uint(v216)%32)) | v242
	if base.Ui32(int32(8)) <= base.Ui32(v245+v215) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v255 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4))))
	v263 = v254 & int32(-8)
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 8)))
	v265 = int64(-1)
	v267 = v254 & int32(7)
	v268 = int32(3)
	v269 = v267 << (uint(v268) % 32)
	v270 = base.I64_extend_i32_u(v269)
	v280 = int32(66) - base.I32_wrap_i64(base.I64_clz(v255|int64(1)))
	v282 = int32(base.Ui32(v280) >> (uint(v268) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 8))) = v264&(v265<<(uint(v270)%64)^v265) | (base.I64_extend_i32_u(v282-int32(base.Ui32(v280)>>(uint(int32(6))%32)))|v255<<(uint(int64(3))%64))<<(uint(v270)%64)
	v294 = v282 + int32(1)
	v297 = int32(base.Ui32(v294)>>(uint(v268)%32)) | v294
	if base.Ui32(int32(8)) <= base.Ui32(v297+v267) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 8))) = int64(base.Ui64(v203) >> (uint(base.I64_extend_i32_u(int32(61)-v217)) % 64))
	goto L49
L48:
	;
	goto L49
L49:
	;
	v254 = v177 + v245
	goto L46
L50:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 8)))
	v315 = v306 & int32(-8)
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 8)))
	v317 = int64(-1)
	v319 = v306 & int32(7)
	v320 = int32(3)
	v321 = v319 << (uint(v320) % 32)
	v322 = base.I64_extend_i32_u(v321)
	v332 = int32(66) - base.I32_wrap_i64(base.I64_clz(v307|int64(1)))
	v334 = int32(base.Ui32(v332) >> (uint(v320) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 8))) = v316&(v317<<(uint(v322)%64)^v317) | (base.I64_extend_i32_u(v334-int32(base.Ui32(v332)>>(uint(int32(6))%32)))|v307<<(uint(int64(3))%64))<<(uint(v322)%64)
	v346 = v334 + int32(1)
	v349 = int32(base.Ui32(v346)>>(uint(v320)%32)) | v346
	if base.Ui32(int32(8)) <= base.Ui32(v349+v319) {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 8))) = int64(base.Ui64(v255) >> (uint(base.I64_extend_i32_u(int32(61)-v269)) % 64))
	goto L53
L52:
	;
	goto L53
L53:
	;
	v306 = v254 + v297
	goto L50
L54:
	;
	v359 = v306 + v349
	goto L33
L55:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 8))) = int64(base.Ui64(v307) >> (uint(base.I64_extend_i32_u(int32(61)-v321)) % 64))
	goto L57
L56:
	;
	goto L57
L57:
	;
	goto L54
L58:
	;
	goto L32
L59:
	;
	goto L23
}
