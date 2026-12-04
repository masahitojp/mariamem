package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_json_get_array_item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	F_init_alloc_root(m, v6, v13+int32(4), int32(4096), v6, v6)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v25 = int32(4)
	v27 = int32(0)
	F_mem_root_dynamic_array_init(m, v13+v25, v27, v13+int32(104), v25, v27)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v35 = v13 + int32(40)
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = int32(18486768)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18486872, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v42
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 4))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 8))) = int64(0)
	v56 = v13 + int32(48)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v64 = v57
	goto L5
L4:
	;
	F_free_root(m, v13+int32(4), int32(0))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L1
	} else {
		goto L51
	}
L5:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32) int32)(m, v68, v56, v64, v69)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v97 - v71
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(2))%32)+int32(15992684))), 0, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L1
	} else {
		goto L19
	}
L7:
	;
	goto L6
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v71
	if v71 <= int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if base.Ui32(v78) < base.Ui32(v79) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v82) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v81 = int32(14)
	goto L14
L13:
	;
	v81 = int32(0)
	goto L14
L14:
	;
	v97 = v78
	v98 = v81
	goto L7
L15:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v86 = v85 + v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v86
	v97 = v86
	v98 = int32(12)
	goto L7
L16:
	;
	goto L17
L17:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v90 = v89 + v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v90
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(int32(2))%32))), 15991632, 4)))
	if v94 == int32(16) {
		v64 = v90
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v97 = v90
	v98 = v94
	goto L7
L19:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 4))) = v108
	v110 = int32(-1)
	if v106 != 0 {
		v202 = v110
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v213 = v202
	goto L4
L21:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
	if v111 != int32(2) {
		v202 = v110
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v116 = v108
	v122 = int32(0)
	goto L23
L23:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32, int32, int32) int32)(m, v125, v56, v116, v126)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v187 - v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v122
	v202 = int32(0)
	goto L20
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v128
	if v128 <= int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4)))
	if v157 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L27:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if base.Ui32(v136) < base.Ui32(v137) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v140) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v139 = int32(14)
	goto L32
L31:
	;
	v139 = int32(0)
	goto L32
L32:
	;
	v156 = v139
	goto L26
L33:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v143 + v128
	v156 = int32(12)
	goto L26
L34:
	;
	goto L35
L35:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v148 = v147 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v148
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140<<(uint(int32(2))%32))), 15991632, 4)))
	if v152 == int32(16) {
		v116 = v148
		goto L23
	} else {
		goto L36
	}
L36:
	;
	v156 = v152
	goto L26
L37:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166*int32(60)+v156<<(uint(int32(2))%32)+int32(15992144))), 0, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L1
	} else {
		goto L40
	}
L38:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v160 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = int32(-8)
	v213 = int32(-1)
	goto L4
L40:
	;
	if v175 != 0 {
		v202 = v110
		goto L20
	} else {
		goto L41
	}
L41:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
	switch v177 {
	case 0:
		goto L44
	default:
		v185 = v122
		goto L43
	case 5:
		goto L42
	}
L42:
	;
	goto L24
L43:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v116 = v186
	v122 = v185
	goto L23
L44:
	;
	if l2 == v122 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v179 = F_smart_read_value(m, v35, l3, l4)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v181 = F_json_skip_key(m, v35)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L1
	} else {
		goto L49
	}
L48:
	;
	v213 = v179
	goto L4
L49:
	;
	if v181 != 0 {
		v202 = v110
		goto L20
	} else {
		goto L50
	}
L50:
	;
	v185 = v122 + int32(1)
	goto L43
L51:
	;
	m.G0 = v13 + int32(144)
	return v213
}
func F_json_handle_esc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = l0 + int32(8)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, v11, v13, v14, v15)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v17
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v17 <= int32(0) {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if base.Ui32(v22) < base.Ui32(v27) {
				v29 = int32(-1)
			} else {
				v29 = int32(-3)
			}
			v238 = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v238
			v242 = v238
			m.G0 = v9 + int32(16)
			return v242
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17 + v22
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			switch v32 - int32(98) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8)
				v242 = int32(0)
				m.G0 = v9 + int32(16)
				return v242
			default:
				if base.Ui32(v32) <= base.Ui32(int32(31)) {
					v52 = int32(-6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
					v242 = v52
					m.G0 = v9 + int32(16)
					return v242
				} else {
					v56 = int32(0)
					if v32 != int32(117) {
						v242 = v56
						m.G0 = v9 + int32(16)
						return v242
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
						v63 = F_read_4_hexdigits(m, l0, v9+int32(12))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							if v63 != 0 {
								v242 = int32(1)
								m.G0 = v9 + int32(16)
								return v242
							} else {
								v68 = v9 + int32(12)
								v72 = v68 | int32(2)
								v76 = v9 + int32(14)
								if base.Ui32(v72) < base.Ui32(v76) {
									v126 = int32(-102)
								} else {
									v79 = int32(0)
									v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
									switch v80&int32(252) - int32(216) {
									case 0:
										if base.Ui32(v72) < base.Ui32(v9+int32(16)) {
											v126 = int32(-104)
										} else {
											v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
											if v89&int32(252) != int32(220) {
												v119 = v79
											} else {
												v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 3, 1))))
												v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1, 1))))
												v115 = v94 | (v80<<(uint(int32(18))%32)|v89<<(uint(int32(8))%32))&int32(787200) | v103<<(uint(int32(10))%32) + int32(65536)
												v117 = int32(4)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v115
												v119 = v117
											}
											v126 = v119
										}
									default:
										v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1, 1))))
										v115 = v110 | v80<<(uint(int32(8))%32)
										v117 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v115
										v119 = v117
										v126 = v119
									case 4:
										v119 = v79
										v126 = v119
									}
								}
								if v126 == int32(2) {
									v242 = v56
									m.G0 = v9 + int32(16)
									return v242
								} else {
									if v126 != int32(-104) {
										v238 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v238
										v242 = v238
										m.G0 = v9 + int32(16)
										return v242
									} else {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32) int32)(m, v132, v13, v133, v134)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v136
											if v136 <= int32(0) {
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if base.Ui32(v171) < base.Ui32(v172) {
													v174 = int32(-1)
												} else {
													v174 = int32(-3)
												}
												v238 = v174
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v238
												v242 = v238
												m.G0 = v9 + int32(16)
												return v242
											} else {
												v141 = int32(-4)
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
												if v142 != int32(92) {
													v238 = v141
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v238
													v242 = v238
													m.G0 = v9 + int32(16)
													return v242
												} else {
													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v146 = v145 + v136
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v146
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v151 = m.T0[v150].(func(*base.Module, int32, int32, int32, int32) int32)(m, v148, v13, v146, v149)
													mBase = m.M
													v152 = m.ExcPending
													if v152 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v151
														if v151 <= int32(0) {
															v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															if base.Ui32(v171) < base.Ui32(v172) {
																v174 = int32(-1)
															} else {
																v174 = int32(-3)
															}
															v238 = v174
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v238
															v242 = v238
															m.G0 = v9 + int32(16)
															return v242
														} else {
															v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															if v156 != int32(117) {
																v238 = v141
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v238
																v242 = v238
																m.G0 = v9 + int32(16)
																return v242
															} else {
																v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v159 + v151
																v162 = F_read_4_hexdigits(m, l0, v72)
																mBase = m.M
																v163 = m.ExcPending
																if v163 != 0 {
																	return int32(0)
																} else {
																	if v162 == int32(0) {
																		v178 = v9 + int32(12)
																		v180 = v9 + int32(16)
																		v184 = v9 + int32(14)
																		if base.Ui32(v180) < base.Ui32(v184) {
																			v234 = int32(-102)
																		} else {
																			v187 = int32(0)
																			v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
																			switch v188&int32(252) - int32(216) {
																			case 0:
																				if base.Ui32(v180) < base.Ui32(v9+int32(16)) {
																					v234 = int32(-104)
																				} else {
																					v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
																					if v197&int32(252) != int32(220) {
																						v227 = v187
																					} else {
																						v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 3, 1))))
																						v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 1, 1))))
																						v223 = v202 | (v188<<(uint(int32(18))%32)|v197<<(uint(int32(8))%32))&int32(787200) | v211<<(uint(int32(10))%32) + int32(65536)
																						v225 = int32(4)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v223
																						v227 = v225
																					}
																					v234 = v227
																				}
																			default:
																				v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 1, 1))))
																				v223 = v218 | v188<<(uint(int32(8))%32)
																				v225 = int32(2)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v223
																				v227 = v225
																				v234 = v227
																			case 4:
																				v227 = v187
																				v234 = v227
																			}
																		}
																		if v234 == int32(4) {
																			v242 = int32(0)
																		} else {
																			v238 = int32(-1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v238
																			v242 = v238
																		}
																	} else {
																		v242 = int32(1)
																	}
																	m.G0 = v9 + int32(16)
																	return v242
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
			case 4:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(12)
				v242 = int32(0)
				m.G0 = v9 + int32(16)
				return v242
			case 12:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(10)
				v242 = int32(0)
				m.G0 = v9 + int32(16)
				return v242
			case 16:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(13)
				v242 = int32(0)
				m.G0 = v9 + int32(16)
				return v242
			case 18:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(9)
				v242 = int32(0)
				m.G0 = v9 + int32(16)
				return v242
			}
		}
	}
}
func F_json_norm_kv_comp(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18486876, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18486768), v5, v6, v7, v8, int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v23 = v13
			return v23
		} else {
			v17 = int32(8)
			v21 = F_json_norm_value_comp(m, l0+v17, l1+v17)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = v21
				return v23
			}
		}
	}
}
func F_json_norm_value_init(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v723 int32
	_ = v723
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v800 int32
	_ = v800
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v826 int32
	_ = v826
	var v839 int32
	_ = v839
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v859 int32
	_ = v859
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v895 int32
	_ = v895
	var v899 int32
	_ = v899
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v928 int32
	_ = v928
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v956 int32
	_ = v956
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1076 int32
	_ = v1076
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1110 int32
	_ = v1110
	v18 = m.G0
	v20 = v18 - int32(1792)
	m.G0 = v20
	v22 = int32(1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	switch v23 - v22 {
	case 0:
		goto L4
	case 1:
		goto L5
	case 2:
		goto L9
	case 3:
		goto L3
	case 4:
		goto L7
	case 5:
		goto L6
	case 6:
		goto L8
	default:
		v1110 = v22
		goto L1
	}
L1:
	;
	m.G0 = v20 + int32(1792)
	return v1110
L2:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(44))), 0, 4)))
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(56))), 0, 4)))
	v1104 = F_json_norm_value_raw_string_init(m, l0, v1100, v1103)
	mBase = m.M
	v1105 = m.ExcPending
	if v1105 != 0 {
		goto L16
	} else {
		goto L284
	}
L3:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v747 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v747
	v750 = l0 + v747
	v751 = int32(0)
	v754 = F_init_dynamic_string(m, v750, v751, v751, v751)
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L16
	} else {
		goto L213
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	v735 = int32(0)
	v740 = int32(3200)
	v743 = F_init_dynamic_array2(m, v735, l0+int32(4), int32(40), v735, v740, v740, int32(65552))
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L16
	} else {
		goto L212
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
	v723 = int32(0)
	v728 = int32(3200)
	v731 = F_init_dynamic_array2(m, v723, l0+int32(4), int32(32), v723, v728, v728, int32(65552))
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L16
	} else {
		goto L211
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(6)
	v1110 = int32(0)
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(5)
	v1110 = int32(0)
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(7)
	v1110 = int32(0)
	goto L1
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if base.Ui32(int32(257)) <= base.Ui32(v29) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(56))), 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(44))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(3)
	v520 = v514 - v517
	v522 = v520 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v522
	v525 = F_my_malloc(m, v522, int32(65552))
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L16
	} else {
		goto L158
	}
L13:
	;
	v33 = F_my_malloc(m, v29, int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v40 = v29
	v41 = v20 + int32(1536)
	goto L15
L15:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v46 = F_json_unescape(m, v42, v43, v40+v43, v42, v41, v40+v41)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L16
	} else {
		goto L19
	}
L16:
	;
	return int32(0)
L17:
	;
	if v33 == int32(0) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v40 = v39
	v41 = v33
	goto L15
L19:
	;
	if v46 < int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v20+int32(1536) != v41 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v259 = v46*int32(6) + int32(3)
	if base.Ui32(v259) < base.Ui32(int32(1537)) {
		v278 = v20
		goto L80
	} else {
		goto L81
	}
L23:
	;
	F_my_free(m, v41)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L16
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(56))), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(44))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(3)
	v63 = int32(1)
	v64 = v57 - v60
	v66 = v64 + v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v66
	v69 = F_my_malloc(m, v66, int32(65552))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L16
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
	if v69 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v1110 = v63
	goto L1
L29:
	;
	goto L30
L30:
	;
	if (v69^v60)&int32(3) != 0 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v64)), 0, 1))) = uint8(v253)
	v1110 = v253
	goto L1
L32:
	;
	if v242 != 0 {
		goto L77
	} else {
		goto L78
	}
L33:
	;
	v242 = int32(0)
	v244 = v235
	goto L32
L34:
	;
	v216 = v208
	v217 = v209
	v218 = v210
	goto L71
L35:
	;
	if v198 == int32(0) {
		v235 = v199
		goto L33
	} else {
		goto L70
	}
L36:
	;
	v198 = v64
	v199 = v69
	v200 = v60
	goto L35
L37:
	;
	goto L38
L38:
	;
	v84 = int32(0)
	v85 = base.B2i32(v64 != v84)
	if v60&int32(3) == v84 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v162 == int32(0) {
		v235 = v160
		goto L33
	} else {
		goto L61
	}
L40:
	;
	v159 = v64
	v160 = v69
	v161 = v60
	v162 = v85
	goto L39
L41:
	;
	goto L42
L42:
	;
	if v64 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v159 = v64
	v160 = v69
	v161 = v60
	v162 = v85
	goto L39
L44:
	;
	goto L45
L45:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v92)
	if v92 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v242 = v64
	v244 = v69
	goto L32
L47:
	;
	goto L48
L48:
	;
	v96 = int32(1)
	v97 = v69 + v96
	v99 = v64 - v96
	v100 = int32(0)
	v103 = v60 + v96
	if v103&int32(3) == v100 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v159 = v99
	v160 = v97
	v161 = v103
	v162 = base.B2i32(v99 != v100)
	goto L39
L50:
	;
	if v99 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v110)
	if v110 == int32(0) {
		v242 = v99
		v244 = v97
		goto L32
	} else {
		goto L52
	}
L52:
	;
	v114 = int32(2)
	v115 = v69 + v114
	v117 = v64 - v114
	v118 = int32(0)
	v121 = v60 + v114
	if v121&int32(3) == v118 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v159 = v117
	v160 = v115
	v161 = v121
	v162 = base.B2i32(v117 != v118)
	goto L39
L54:
	;
	if v117 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v128)
	if v128 == int32(0) {
		v242 = v117
		v244 = v115
		goto L32
	} else {
		goto L56
	}
L56:
	;
	v132 = int32(3)
	v133 = v69 + v132
	v135 = v64 - v132
	v136 = int32(0)
	v139 = v60 + v132
	if v139&v132 == v136 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v159 = v135
	v160 = v133
	v161 = v139
	v162 = base.B2i32(v135 != v136)
	goto L39
L58:
	;
	if v135 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v146)
	if v146 == int32(0) {
		v242 = v135
		v244 = v133
		goto L32
	} else {
		goto L60
	}
L60:
	;
	v150 = int32(4)
	v155 = v64 - v150
	v159 = v155
	v160 = v69 + v150
	v161 = v60 + v150
	v162 = base.B2i32(v155 != int32(0))
	goto L39
L61:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	if v166 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v242 = v159
	v244 = v160
	goto L32
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(v159) < base.Ui32(int32(4)) {
		v198 = v159
		v199 = v160
		v200 = v161
		goto L35
	} else {
		goto L65
	}
L65:
	;
	v173 = v159
	v174 = v160
	v175 = v161
	goto L66
L66:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v183 = int32(-2139062144)
	if (int32(16843008)-v180|v180)&v183 != v183 {
		v208 = v173
		v209 = v174
		v210 = v175
		goto L34
	} else {
		goto L68
	}
L67:
	;
	v198 = v193
	v199 = v189
	v200 = v191
	goto L35
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v180
	v188 = int32(4)
	v189 = v174 + v188
	v191 = v175 + v188
	v193 = v173 - v188
	if base.Ui32(int32(3)) < base.Ui32(v193) {
		v173 = v193
		v174 = v189
		v175 = v191
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v208 = v198
	v209 = v199
	v210 = v200
	goto L34
L71:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v222)
	if v222 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v235 = v227
	goto L33
L73:
	;
	v242 = v216
	v244 = v217
	goto L32
L74:
	;
	goto L75
L75:
	;
	v226 = int32(1)
	v227 = v217 + v226
	v231 = v216 - v226
	if v231 != 0 {
		v216 = v231
		v217 = v227
		v218 = v218 + v226
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	base.MemoryFill(m, v244, int32(0), v242)
	goto L79
L78:
	;
	goto L79
L79:
	;
	goto L31
L80:
	;
	v279 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v279)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v283 = int32(1)
	v288 = F_json_escape(m, v281, v41, v46+v41, v281, v278+v283, v278+v259-v283)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L16
	} else {
		goto L89
	}
L81:
	;
	v263 = F_my_malloc(m, v259, int32(0))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L16
	} else {
		goto L82
	}
L82:
	;
	if v263 != 0 {
		v278 = v263
		goto L80
	} else {
		goto L83
	}
L83:
	;
	if v20+int32(1536) != v41 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	F_my_free(m, v41)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L16
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(44))), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(56))), 0, 4)))
	v276 = F_json_norm_value_raw_string_init(m, l0, v272, v275)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L16
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v1110 = v276
	goto L1
L89:
	;
	if v20+int32(1536) != v41 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	F_my_free(m, v41)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L16
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if v288 < int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L92
L94:
	;
	if v278 != v20 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v309 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v278)), 1, 1))) = uint8(v309)
	v311 = int32(3)
	v312 = v288 + v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v311
	v318 = F_my_malloc(m, v312, int32(65552))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L16
	} else {
		goto L102
	}
L97:
	;
	F_my_free(m, v278)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L16
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(44))), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(56))), 0, 4)))
	v306 = F_json_norm_value_raw_string_init(m, l0, v302, v305)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L16
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	v1110 = v306
	goto L1
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v318
	if v318 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v278 == v20 {
		v1110 = v508
		goto L1
	} else {
		goto L156
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v508 = int32(1)
	goto L103
L105:
	;
	goto L106
L106:
	;
	v327 = v288 + int32(2)
	if (v318^v278)&int32(3) != 0 {
		goto L112
	} else {
		goto L113
	}
L107:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v505 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503+v327)), 0, 1))) = uint8(v505)
	v508 = int32(0)
	goto L103
L108:
	;
	if v494 != 0 {
		goto L153
	} else {
		goto L154
	}
L109:
	;
	v494 = int32(0)
	v496 = v487
	goto L108
L110:
	;
	v468 = v460
	v469 = v461
	v470 = v462
	goto L147
L111:
	;
	if v450 == int32(0) {
		v487 = v451
		goto L109
	} else {
		goto L146
	}
L112:
	;
	v450 = v327
	v451 = v318
	v452 = v278
	goto L111
L113:
	;
	goto L114
L114:
	;
	v336 = int32(0)
	v337 = base.B2i32(v327 != v336)
	if v278&int32(3) == v336 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v414 == int32(0) {
		v487 = v412
		goto L109
	} else {
		goto L137
	}
L116:
	;
	v411 = v327
	v412 = v318
	v413 = v278
	v414 = v337
	goto L115
L117:
	;
	goto L118
L118:
	;
	if v327 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v411 = v327
	v412 = v318
	v413 = v278
	v414 = v337
	goto L115
L120:
	;
	goto L121
L121:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))) = uint8(v344)
	if v344 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v494 = v327
	v496 = v318
	goto L108
L123:
	;
	goto L124
L124:
	;
	v348 = int32(1)
	v349 = v318 + v348
	v351 = v327 - v348
	v352 = int32(0)
	v355 = v278 + v348
	if v355&int32(3) == v352 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v411 = v351
	v412 = v349
	v413 = v355
	v414 = base.B2i32(v351 != v352)
	goto L115
L126:
	;
	if v351 == int32(0) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))) = uint8(v362)
	if v362 == int32(0) {
		v494 = v351
		v496 = v349
		goto L108
	} else {
		goto L128
	}
L128:
	;
	v366 = int32(2)
	v367 = v318 + v366
	v369 = v327 - v366
	v370 = int32(0)
	v373 = v278 + v366
	if v373&int32(3) == v370 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v411 = v369
	v412 = v367
	v413 = v373
	v414 = base.B2i32(v369 != v370)
	goto L115
L130:
	;
	if v369 == int32(0) {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))) = uint8(v380)
	if v380 == int32(0) {
		v494 = v369
		v496 = v367
		goto L108
	} else {
		goto L132
	}
L132:
	;
	v384 = int32(3)
	v385 = v318 + v384
	v387 = v327 - v384
	v388 = int32(0)
	v391 = v278 + v384
	if v391&v384 == v388 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v411 = v387
	v412 = v385
	v413 = v391
	v414 = base.B2i32(v387 != v388)
	goto L115
L134:
	;
	if v387 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))) = uint8(v398)
	if v398 == int32(0) {
		v494 = v387
		v496 = v385
		goto L108
	} else {
		goto L136
	}
L136:
	;
	v402 = int32(4)
	v407 = v327 - v402
	v411 = v407
	v412 = v318 + v402
	v413 = v278 + v402
	v414 = base.B2i32(v407 != int32(0))
	goto L115
L137:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 1))))
	if v418 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v494 = v411
	v496 = v412
	goto L108
L139:
	;
	goto L140
L140:
	;
	if base.Ui32(v411) < base.Ui32(int32(4)) {
		v450 = v411
		v451 = v412
		v452 = v413
		goto L111
	} else {
		goto L141
	}
L141:
	;
	v425 = v411
	v426 = v412
	v427 = v413
	goto L142
L142:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v435 = int32(-2139062144)
	if (int32(16843008)-v432|v432)&v435 != v435 {
		v460 = v425
		v461 = v426
		v462 = v427
		goto L110
	} else {
		goto L144
	}
L143:
	;
	v450 = v445
	v451 = v441
	v452 = v443
	goto L111
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = v432
	v440 = int32(4)
	v441 = v426 + v440
	v443 = v427 + v440
	v445 = v425 - v440
	if base.Ui32(int32(3)) < base.Ui32(v445) {
		v425 = v445
		v426 = v441
		v427 = v443
		goto L142
	} else {
		goto L145
	}
L145:
	;
	goto L143
L146:
	;
	v460 = v450
	v461 = v451
	v462 = v452
	goto L110
L147:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 1))) = uint8(v474)
	if v474 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v487 = v479
	goto L109
L149:
	;
	v494 = v468
	v496 = v469
	goto L108
L150:
	;
	goto L151
L151:
	;
	v478 = int32(1)
	v479 = v469 + v478
	v483 = v468 - v478
	if v483 != 0 {
		v468 = v483
		v469 = v479
		v470 = v470 + v478
		goto L147
	} else {
		goto L152
	}
L152:
	;
	goto L148
L153:
	;
	base.MemoryFill(m, v496, int32(0), v494)
	goto L155
L154:
	;
	goto L155
L155:
	;
	goto L107
L156:
	;
	F_my_free(m, v278)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L16
	} else {
		goto L157
	}
L157:
	;
	v1110 = v508
	goto L1
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v525
	if v525 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v1110 = v22
	goto L1
L160:
	;
	goto L161
L161:
	;
	if (v525^v517)&int32(3) != 0 {
		goto L167
	} else {
		goto L168
	}
L162:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v709 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+v520)), 0, 1))) = uint8(v709)
	v1110 = v709
	goto L1
L163:
	;
	if v698 != 0 {
		goto L208
	} else {
		goto L209
	}
L164:
	;
	v698 = int32(0)
	v700 = v691
	goto L163
L165:
	;
	v672 = v664
	v673 = v665
	v674 = v666
	goto L202
L166:
	;
	if v654 == int32(0) {
		v691 = v655
		goto L164
	} else {
		goto L201
	}
L167:
	;
	v654 = v520
	v655 = v525
	v656 = v517
	goto L166
L168:
	;
	goto L169
L169:
	;
	v540 = int32(0)
	v541 = base.B2i32(v520 != v540)
	if v517&int32(3) == v540 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	if v618 == int32(0) {
		v691 = v616
		goto L164
	} else {
		goto L192
	}
L171:
	;
	v615 = v520
	v616 = v525
	v617 = v517
	v618 = v541
	goto L170
L172:
	;
	goto L173
L173:
	;
	if v520 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v615 = v520
	v616 = v525
	v617 = v517
	v618 = v541
	goto L170
L175:
	;
	goto L176
L176:
	;
	v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 1))) = uint8(v548)
	if v548 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v698 = v520
	v700 = v525
	goto L163
L178:
	;
	goto L179
L179:
	;
	v552 = int32(1)
	v553 = v525 + v552
	v555 = v520 - v552
	v556 = int32(0)
	v559 = v517 + v552
	if v559&int32(3) == v556 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v615 = v555
	v616 = v553
	v617 = v559
	v618 = base.B2i32(v555 != v556)
	goto L170
L181:
	;
	if v555 == int32(0) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))) = uint8(v566)
	if v566 == int32(0) {
		v698 = v555
		v700 = v553
		goto L163
	} else {
		goto L183
	}
L183:
	;
	v570 = int32(2)
	v571 = v525 + v570
	v573 = v520 - v570
	v574 = int32(0)
	v577 = v517 + v570
	if v577&int32(3) == v574 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v615 = v573
	v616 = v571
	v617 = v577
	v618 = base.B2i32(v573 != v574)
	goto L170
L185:
	;
	if v573 == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 1))) = uint8(v584)
	if v584 == int32(0) {
		v698 = v573
		v700 = v571
		goto L163
	} else {
		goto L187
	}
L187:
	;
	v588 = int32(3)
	v589 = v525 + v588
	v591 = v520 - v588
	v592 = int32(0)
	v595 = v517 + v588
	if v595&v588 == v592 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v615 = v591
	v616 = v589
	v617 = v595
	v618 = base.B2i32(v591 != v592)
	goto L170
L189:
	;
	if v591 == int32(0) {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v602)
	if v602 == int32(0) {
		v698 = v591
		v700 = v589
		goto L163
	} else {
		goto L191
	}
L191:
	;
	v606 = int32(4)
	v611 = v520 - v606
	v615 = v611
	v616 = v525 + v606
	v617 = v517 + v606
	v618 = base.B2i32(v611 != int32(0))
	goto L170
L192:
	;
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 1))))
	if v622 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v698 = v615
	v700 = v616
	goto L163
L194:
	;
	goto L195
L195:
	;
	if base.Ui32(v615) < base.Ui32(int32(4)) {
		v654 = v615
		v655 = v616
		v656 = v617
		goto L166
	} else {
		goto L196
	}
L196:
	;
	v629 = v615
	v630 = v616
	v631 = v617
	goto L197
L197:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 4)))
	v639 = int32(-2139062144)
	if (int32(16843008)-v636|v636)&v639 != v639 {
		v664 = v629
		v665 = v630
		v666 = v631
		goto L165
	} else {
		goto L199
	}
L198:
	;
	v654 = v649
	v655 = v645
	v656 = v647
	goto L166
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v636
	v644 = int32(4)
	v645 = v630 + v644
	v647 = v631 + v644
	v649 = v629 - v644
	if base.Ui32(int32(3)) < base.Ui32(v649) {
		v629 = v649
		v630 = v645
		v631 = v647
		goto L197
	} else {
		goto L200
	}
L200:
	;
	goto L198
L201:
	;
	v664 = v654
	v665 = v655
	v666 = v656
	goto L165
L202:
	;
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 1))) = uint8(v678)
	if v678 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v691 = v683
	goto L164
L204:
	;
	v698 = v672
	v700 = v673
	goto L163
L205:
	;
	goto L206
L206:
	;
	v682 = int32(1)
	v683 = v673 + v682
	v687 = v672 - v682
	if v687 != 0 {
		v672 = v687
		v673 = v683
		v674 = v674 + v682
		goto L202
	} else {
		goto L207
	}
L207:
	;
	goto L203
L208:
	;
	base.MemoryFill(m, v700, int32(0), v698)
	goto L210
L209:
	;
	goto L210
L210:
	;
	goto L162
L211:
	;
	v1110 = v731
	goto L1
L212:
	;
	v1110 = v743
	goto L1
L213:
	;
	if v754 != 0 {
		v1110 = v22
		goto L1
	} else {
		goto L214
	}
L214:
	;
	v757 = m.G0
	v759 = v757 - int32(16)
	m.G0 = v759
	v761 = int32(1)
	v762 = v745 - v746
	v764 = v762 + v761
	v766 = F_my_malloc(m, v764, int32(65552))
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L16
	} else {
		goto L216
	}
L215:
	;
	m.G0 = v759 + int32(16)
	if v1076 == int32(0) {
		v1110 = int32(0)
		goto L1
	} else {
		goto L282
	}
L216:
	;
	if v766 == int32(0) {
		v1076 = v761
		goto L215
	} else {
		goto L217
	}
L217:
	;
	if v764 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	base.MemoryFill(m, v766, int32(0), v764)
	goto L220
L219:
	;
	goto L220
L220:
	;
	v772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
	v774 = base.B2i32(v772 == int32(45))
	if base.Ui32(v762) <= base.Ui32(v774) {
		goto L224
	} else {
		goto L225
	}
L221:
	;
	v956 = v944 + int32(1)
	v961 = int32(0)
	v964 = v766 + v956
	goto L248
L222:
	;
	v939 = v921
	v944 = int32(1)
	v946 = v928
	goto L221
L223:
	;
	v895 = v878
	v899 = v882
	goto L244
L224:
	;
	v776 = int32(-1)
	v877 = v774
	v878 = v776
	v882 = int32(0)
	v884 = v776
	goto L223
L225:
	;
	goto L226
L226:
	;
	v780 = v762 - v774
	v784 = int32(0)
	goto L229
L227:
	;
	v870 = int32(1)
	v871 = v855 - v870
	v873 = v859 - v870
	if v873 == int32(0) {
		v921 = v854
		v928 = v871
		goto L222
	} else {
		goto L243
	}
L228:
	;
	v814 = v774 + base.B2i32(v800 == int32(46))
	v815 = v814 + v784
	if base.Ui32(v762) <= base.Ui32(v815) {
		goto L235
	} else {
		goto L236
	}
L229:
	;
	v800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784+(v774+v746))), 0, 1))))
	if v800 == int32(46) {
		goto L228
	} else {
		goto L231
	}
L230:
	;
	v854 = v762
	v855 = v780
	v859 = v780
	goto L227
L231:
	;
	if v800 == int32(69) {
		goto L228
	} else {
		goto L232
	}
L232:
	;
	if v800 == int32(101) {
		goto L228
	} else {
		goto L233
	}
L233:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784+v766)), 0, 1))) = uint8(v800)
	v810 = v784 + int32(1)
	if v774-v762+v810 != 0 {
		v784 = v810
		goto L229
	} else {
		goto L234
	}
L234:
	;
	goto L230
L235:
	;
	v854 = v815
	v855 = v784
	v859 = v784
	goto L227
L236:
	;
	goto L237
L237:
	;
	v818 = v784 + v814
	v826 = int32(0)
	goto L239
L238:
	;
	v851 = v784 + v826
	v854 = v851 + v814
	v855 = v784
	v859 = v851
	goto L227
L239:
	;
	v839 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+(v818+v746))), 0, 1))))
	if v839|int32(32) == int32(101) {
		goto L238
	} else {
		goto L241
	}
L240:
	;
	v854 = v762
	v855 = v784
	v859 = v784 + v847
	goto L227
L241:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+(v784+v766))), 0, 1))) = uint8(v839)
	v847 = v826 + int32(1)
	if base.Ui32(v847+v818) < base.Ui32(v762) {
		v826 = v847
		goto L239
	} else {
		goto L242
	}
L242:
	;
	goto L240
L243:
	;
	v877 = v854
	v878 = v873
	v882 = v859
	v884 = v871
	goto L223
L244:
	;
	v910 = v895 + v766
	v911 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))))
	if v911 != int32(48) {
		v939 = v877
		v944 = v899
		v946 = v884
		goto L221
	} else {
		goto L246
	}
L245:
	;
	v921 = v877
	v928 = v884
	goto L222
L246:
	;
	v914 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))) = uint8(v914)
	v916 = int32(1)
	v919 = v895 - v916
	if v919 != 0 {
		v895 = v919
		v899 = v899 - v916
		goto L244
	} else {
		goto L247
	}
L247:
	;
	goto L245
L248:
	;
	v976 = int32(1)
	v977 = v964 - v976
	v980 = v961 + v976
	v981 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961+v766)), 0, 1))))
	if v981 == int32(48) {
		v961 = v980
		v964 = v977
		goto L248
	} else {
		goto L250
	}
L249:
	;
	if v980 != int32(1) {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	goto L249
L251:
	;
	v986 = v956 - v980
	if v986 != 0 {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	v1000 = v944
	v1001 = v946
	goto L253
L253:
	;
	if v1000 == int32(0) {
		goto L257
	} else {
		goto L258
	}
L254:
	;
	base.MemoryCopy(m, v766, v766+v980-int32(1), v986)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v991 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v977)), 0, 1))) = uint8(v991)
	v994 = int32(1)
	v1000 = v944 - v980 + v994
	v1001 = v946 - v980 + v994
	goto L253
L257:
	;
	v1006 = F_dynstr_append_mem(m, v750, int32(8821378), int32(5))
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L16
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	if v772 == int32(45) {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	F_my_free(m, v766)
	mBase = m.M
	v1009 = m.ExcPending
	if v1009 != 0 {
		goto L16
	} else {
		goto L261
	}
L261:
	;
	v1076 = v1006
	goto L215
L262:
	;
	v1015 = F_dynstr_append_mem(m, v750, int32(8864451), int32(1))
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L16
	} else {
		goto L265
	}
L263:
	;
	v1017 = int32(0)
	goto L264
L264:
	;
	v1019 = F_dynstr_append_mem(m, v750, v766, int32(1))
	mBase = m.M
	v1020 = m.ExcPending
	if v1020 != 0 {
		goto L16
	} else {
		goto L266
	}
L265:
	;
	v1017 = v1015
	goto L264
L266:
	;
	v1024 = F_dynstr_append_mem(m, v750, int32(8863664), int32(1))
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L16
	} else {
		goto L267
	}
L267:
	;
	if v1000 == int32(1) {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	v1040 = F_dynstr_append_mem(m, v750, int32(8785370), int32(1))
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L16
	} else {
		goto L274
	}
L269:
	;
	v1031 = F_dynstr_append_mem(m, v750, int32(8826259), int32(1))
	mBase = m.M
	v1032 = m.ExcPending
	if v1032 != 0 {
		goto L16
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	v1035 = F_dynstr_append(m, v750, v766+int32(1))
	mBase = m.M
	v1036 = m.ExcPending
	if v1036 != 0 {
		goto L16
	} else {
		goto L273
	}
L272:
	;
	v1037 = v1031
	goto L268
L273:
	;
	v1037 = v1035
	goto L268
L274:
	;
	if base.Ui32(v762) <= base.Ui32(v939) {
		v1062 = v1001
		goto L275
	} else {
		goto L276
	}
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4))) = v1062
	v1065 = F_snprintf(m, v766, v764, int32(8665653), v759)
	mBase = m.M
	v1066 = m.ExcPending
	if v1066 != 0 {
		goto L16
	} else {
		goto L279
	}
L276:
	;
	v1045 = v939 + v746
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 1))))
	if v1046|int32(32) != int32(101) {
		v1062 = v1001
		goto L275
	} else {
		goto L277
	}
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 12, 4))) = int32(0)
	v1058 = F_strtol(m, v1045+int32(1), v759+int32(12), int32(10))
	mBase = m.M
	v1059 = m.ExcPending
	if v1059 != 0 {
		goto L16
	} else {
		goto L278
	}
L278:
	;
	v1062 = v1058 + v1001
	goto L275
L279:
	;
	v1067 = F_dynstr_append(m, v750, v766)
	mBase = m.M
	v1068 = m.ExcPending
	if v1068 != 0 {
		goto L16
	} else {
		goto L280
	}
L280:
	;
	F_my_free(m, v766)
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		goto L16
	} else {
		goto L281
	}
L281:
	;
	v1076 = base.B2i32(v1040|(v1019|v1017|v1024|v1037)|v1067 != int32(0))
	goto L215
L282:
	;
	F_dynstr_free(m, v750)
	mBase = m.M
	v1097 = m.ExcPending
	if v1097 != 0 {
		goto L16
	} else {
		goto L283
	}
L283:
	;
	v1110 = v1076
	goto L1
L284:
	;
	v1110 = v1104
	goto L1
}
func F_json_skip_to_level(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	v8 = l0 + int32(8)
	goto L2
L1:
	;
	return v85
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v15 < l1 {
		v85 = int32(0)
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v85 = int32(1)
	goto L1
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = v17
	goto L5
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, v8, v20, v25)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v58 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L7:
	;
	goto L6
L8:
	;
	return int32(0)
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v27
	if v27 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v37) < base.Ui32(v38) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v41) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v40 = int32(14)
	goto L15
L14:
	;
	v40 = int32(0)
	goto L15
L15:
	;
	v57 = v40
	goto L7
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v44 + v27
	v57 = int32(12)
	goto L7
L17:
	;
	goto L18
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = v48 + v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v49
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41<<(uint(int32(2))%32))), 15991632, 4)))
	if v53 == int32(16) {
		v20 = v49
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v57 = v53
	goto L7
L20:
	;
	goto L3
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66*int32(60)+v57<<(uint(int32(2))%32)+int32(15992144))), 0, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L8
	} else {
		goto L24
	}
L22:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v61 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	goto L20
L24:
	;
	if v75 == int32(0) {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	goto L20
}
func F_json_string_compare(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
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
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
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
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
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
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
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
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	if l3|l6 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 - int32(-64)
	return v211
L2:
	;
	if l2 != l5 {
		v211 = int32(1)
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = l0
	v46 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v46
	v51 = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l4
	v59 = l4 + l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v59
	v62 = v9 + int32(-20)
	v63 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, l1, v51)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v18 = int32(0)
	if l2 == v18 {
		v42 = v18
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v211 = v42
	goto L1
L7:
	;
	goto L6
L8:
	;
	v23 = l1
	v24 = l4
	v25 = l2
	goto L9
L9:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v29 == v30 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v42 = v29 - v30
	goto L7
L11:
	;
	v32 = int32(1)
	v37 = v25 - v32
	if v37 != 0 {
		v23 = v23 + v32
		v24 = v24 + v32
		v25 = v37
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	v42 = v18
	goto L7
L15:
	;
	return int32(0)
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v63
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	if int32(0) < v63 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v174 = m.T0[v167].(func(*base.Module, int32, int32, int32, int32) int32)(m, v164, v9+int32(-48), v168, v169)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L15
	} else {
		goto L54
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v63 + v68
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if v73 == int32(92) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	if base.Ui32(v68) < base.Ui32(v160) {
		goto L51
	} else {
		goto L52
	}
L21:
	;
	v78 = F_json_handle_esc(m, v9+int32(-28))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L15
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v82 = v9 + int32(-48)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32) int32)(m, v80, v82, v83, v84)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L15
	} else {
		goto L26
	}
L24:
	;
	if v78 != 0 {
		v164 = l0
		v167 = v54
		v168 = l4
		v169 = v59
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v86
	v89 = int32(1)
	if v86 <= int32(0) {
		v211 = v89
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v92 = v86
	goto L29
L28:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	v164 = v156
	v167 = v157
	v168 = v155
	v169 = v154
	goto L17
L29:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v100 + v92
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if v104 == int32(92) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	if base.Ui32(v127) < base.Ui32(v150) {
		goto L48
	} else {
		goto L49
	}
L31:
	;
	v109 = F_json_handle_esc(m, v9+int32(-56))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L15
	} else {
		goto L34
	}
L32:
	;
	v114 = int32(1)
	v115 = v104
	goto L33
L33:
	;
	if v114 == int32(0) {
		v211 = v89
		goto L1
	} else {
		goto L35
	}
L34:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v114 = base.B2i32(v109 == int32(0))
	v115 = v113
	goto L33
L35:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if v118 != v115 {
		v211 = v89
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32, int32, int32) int32)(m, v120, v62, v121, v122)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v124
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	if int32(0) < v124 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v124 + v127
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if v132 == int32(92) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	goto L30
L41:
	;
	v137 = F_json_handle_esc(m, v9+int32(-28))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L15
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32, int32, int32) int32)(m, v139, v82, v140, v141)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L15
	} else {
		goto L46
	}
L44:
	;
	if v137 != 0 {
		goto L28
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v143
	if int32(0) < v143 {
		v92 = v143
		goto L29
	} else {
		goto L47
	}
L47:
	;
	v211 = v89
	goto L1
L48:
	;
	v152 = int32(-1)
	goto L50
L49:
	;
	v152 = int32(-3)
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v152
	goto L28
L51:
	;
	v162 = int32(-1)
	goto L53
L52:
	;
	v162 = int32(-3)
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v162
	v164 = l0
	v167 = v54
	v168 = l4
	v169 = v59
	goto L17
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v174
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if int32(0) < v174 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
	v201 = int32(-3)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v211 = v199 | base.B2i32(v200 != v201) | base.B2i32(v204 != v201)
	goto L1
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v174 + v178
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if v183 != int32(92) {
		v199 = int32(1)
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if base.Ui32(v178) < base.Ui32(v194) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v188 = F_json_handle_esc(m, v9+int32(-56))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L15
	} else {
		goto L60
	}
L60:
	;
	v199 = base.B2i32(v188 == int32(0))
	goto L55
L61:
	;
	v196 = int32(-1)
	goto L63
L62:
	;
	v196 = int32(-3)
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v196
	v199 = int32(0)
	goto L55
}
func F_json_unescape_json(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v8 = F_json_unescape(m, int32(18486768), l0, l1, v7, l2, l3)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
