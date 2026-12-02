package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Json_stringC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v3 = F_strlen(m, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3 + l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v13
	return l0
}
func F__ZN11Json_writer14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(18519724)
	v10, v10__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v6, int32(12), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 2))) = uint16(v3)
	F__Z24get_table_name_for_tracePK13st_join_tableP6String(m, l1, v6+int32(8))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		v23 = int32(m.ExcTag)
		v24 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
		if v27 == int32(1) {
			v30 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v30)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			F_my_free(m, v32)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v23)
					m.ExcVals[0] = uint64(v24)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v23)
				m.ExcVals[0] = uint64(v24)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		F__ZN11Json_writer7add_strEPKcm(m, l0, v19, v20)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			v23 = int32(m.ExcTag)
			v24 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v27 == int32(1) {
				v30 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v30)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				F_my_free(m, v32)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v23)
						m.ExcVals[0] = uint64(v24)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v23)
					m.ExcVals[0] = uint64(v24)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v42 == int32(1) {
				v45 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v45)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				F_my_free(m, v47)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v6 + int32(32)
					return
				}
			} else {
				m.G0 = v6 + int32(32)
				return
			}
		}
	}
}
func F__ZN11Json_writer7add_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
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
	var v43 int32
	_ = v43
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
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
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
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 != int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return
L2:
	;
	F__ZN29Single_line_formatting_helper17disable_and_flushEv(m, l0+int32(8))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L43
	} else {
		goto L44
	}
L3:
	;
	v15 = int32(0)
	if l1&int32(3) == v15 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	if v162 != 0 {
		goto L2
	} else {
		goto L38
	}
L5:
	;
	v162 = int32(0)
	goto L4
L6:
	;
	v140 = v132
	v141 = v133
	goto L32
L7:
	;
	if v87 == int32(0) {
		goto L5
	} else {
		goto L23
	}
L8:
	;
	v85 = l1
	v86 = l2
	v87 = base.B2i32(l2 != v15)
	goto L7
L9:
	;
	if l2 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v27 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v132 = l1
	v133 = l2
	goto L6
L12:
	;
	goto L13
L13:
	;
	v31 = int32(1)
	v32 = l2 - v31
	v33 = int32(0)
	v34 = base.B2i32(v32 != v33)
	v36 = l1 + v31
	if v36&int32(3) == v33 {
		v85 = v36
		v86 = v32
		v87 = v34
		goto L7
	} else {
		goto L14
	}
L14:
	;
	if v32 == int32(0) {
		v85 = v36
		v86 = v32
		v87 = v34
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v43 == int32(0) {
		v132 = v36
		v133 = v32
		goto L6
	} else {
		goto L16
	}
L16:
	;
	v47 = int32(2)
	v48 = l2 - v47
	v49 = int32(0)
	v50 = base.B2i32(v48 != v49)
	v52 = l1 + v47
	if v52&int32(3) == v49 {
		v85 = v52
		v86 = v48
		v87 = v50
		goto L7
	} else {
		goto L17
	}
L17:
	;
	if v48 == int32(0) {
		v85 = v52
		v86 = v48
		v87 = v50
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v59 == int32(0) {
		v132 = v52
		v133 = v48
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v63 = int32(3)
	v64 = l2 - v63
	v65 = int32(0)
	v66 = base.B2i32(v64 != v65)
	v68 = l1 + v63
	if v68&v63 == v65 {
		v85 = v68
		v86 = v64
		v87 = v66
		goto L7
	} else {
		goto L20
	}
L20:
	;
	if v64 == int32(0) {
		v85 = v68
		v86 = v64
		v87 = v66
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v75 == int32(0) {
		v132 = v68
		v133 = v64
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v79 = int32(4)
	v82 = l2 - v79
	v85 = l1 + v79
	v86 = v82
	v87 = base.B2i32(v82 != int32(0))
	goto L7
L23:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v90 == int32(0) {
		v124 = v85
		v125 = v86
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if v125 == int32(0) {
		goto L5
	} else {
		goto L31
	}
L25:
	;
	if base.Ui32(v86) < base.Ui32(int32(4)) {
		v124 = v85
		v125 = v86
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v103 = v85
	v104 = v86
	goto L27
L27:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v108 = v107 ^ int32(0)
	v111 = int32(-2139062144)
	if (int32(16843008)-v108|v108)&v111 != v111 {
		v132 = v103
		v133 = v104
		goto L6
	} else {
		goto L29
	}
L28:
	;
	v124 = v116
	v125 = v118
	goto L24
L29:
	;
	v115 = int32(4)
	v116 = v103 + v115
	v118 = v104 - v115
	if base.Ui32(int32(3)) < base.Ui32(v118) {
		v103 = v116
		v104 = v118
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v132 = v124
	v133 = v125
	goto L6
L32:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if int32(0) == v143 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L5
L34:
	;
	v162 = v140
	goto L4
L35:
	;
	goto L36
L36:
	;
	v145 = int32(1)
	v148 = v141 - v145
	if v148 != 0 {
		v140 = v140 + v145
		v141 = v148
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(l2+v163-int32(77)) < base.Ui32(int32(-81)) {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	if l2 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	base.MemoryCopy(m, v169, l1, l2)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v172 = v171 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v172 + int32(1)
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v176)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = l2 + v178 + int32(4)
	goto L1
L43:
	;
	return
L44:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v187 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	F__ZN11Json_writer13start_elementEv(m, l0)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v193 = l0 + int32(104)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v194) < base.Ui32(v195+int32(1)) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L47
L49:
	;
	if base.Ui32(l2+v212) <= base.Ui32(v213) {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v199 + int32(1)
	v212 = v195
	v213 = v194
	goto L49
L51:
	;
	goto L52
L52:
	;
	v203 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v203)
	v208 = F__ZN6String6appendEPKcm(m, v193, v10+int32(14), int32(1))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L43
	} else {
		goto L53
	}
L53:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v212 = v211
	v213 = v210
	goto L49
L54:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v230) < base.Ui32(v231+int32(1)) {
		goto L64
	} else {
		goto L65
	}
L55:
	;
	v216 = F__ZN6String6appendEPKcm(m, v193, l1, l2)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L43
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v212) < base.Ui32(v213) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L54
L59:
	;
	v219 = v213 - v212
	v220 = F__ZN6String6appendEPKcm(m, v193, l1, v219)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L43
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v226 + l2
	goto L54
L62:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v222 + (l2 - v219)
	goto L54
L63:
	;
	v246 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v246)
	goto L1
L64:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v235 + int32(1)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v239 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v239)
	v244 = F__ZN6String6appendEPKcm(m, v193, v10+int32(15), int32(1))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L43
	} else {
		goto L67
	}
L67:
	;
	goto L63
}
func F__ZN11Json_writer8add_boolEb(m *base.Module, l0 int32, l1 int32) {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l1 != 0 {
		v5 = int32(8616440)
	} else {
		v5 = int32(8625626)
	}
	if l1 != 0 {
		v8 = int32(4)
	} else {
		v8 = int32(5)
	}
	F__ZN11Json_writer16add_unquoted_strEPKcm(m, l0, v5, v8)
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		return
	}
}
func F__ZN11Json_writer8add_sizeEx(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	v4 = m.G0
	v6 = v4 - int32(112)
	m.G0 = v6
	if l1 <= int64(1023) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = l1
		v17 = F_my_snprintf(m, v6+int32(48), int32(64), int32(8664894), v6)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v43 = v17
			F__ZN11Json_writer7add_strEPKcm(m, l0, v6+int32(48), v43)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return
			} else {
				m.G0 = v6 + int32(112)
				return
			}
		}
	} else {
		if base.Ui64(l1) <= base.Ui64(int64(16777215)) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(base.Ui64(l1) >> (uint(int64(10)) % 64))
			v30 = F_my_snprintf(m, v6+int32(48), int32(64), int32(8796396), v6+int32(16))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				v43 = v30
				F__ZN11Json_writer7add_strEPKcm(m, l0, v6+int32(48), v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return
				} else {
					m.G0 = v6 + int32(112)
					return
				}
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 8))) = int64(base.Ui64(l1) >> (uint(int64(20)) % 64))
			v41 = F_my_snprintf(m, v6+int32(48), int32(64), int32(8796191), v6+int32(32))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return
			} else {
				v43 = v41
				F__ZN11Json_writer7add_strEPKcm(m, l0, v6+int32(48), v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return
				} else {
					m.G0 = v6 + int32(112)
					return
				}
			}
		}
	}
}
