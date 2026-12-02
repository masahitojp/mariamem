package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_bin_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	v10 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	if v20 < v10 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 300, 4)))
	v29 = v28
	goto L3
L2:
	;
	v29 = v10
	goto L3
L3:
	;
	v31 = int32(2)
	v32 = l2 + v29 + v31
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v42 = v29 + v23
	v43 = base.I32_div_u_s(v33+(v20&int32(255)<<(uint(int32(8))%32)&int32(32512)-v29)-v31, v42)
	v45 = v43 - int32(1)
	if v45 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v32 + (int32(base.Ui32(v115)>>(uint(int32(31))%32))+v111)*v42
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))) = uint8(base.B2i32(v111 == v45))
	m.G0 = v18 + int32(16)
	return v115
L5:
	;
	v54 = v45
	v56 = int32(0)
	goto L8
L6:
	;
	v89 = v10
	goto L7
L7:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v102 = F_ha_key_cmp(m, v97, v32+v89*v42, l3, l4, l5, v18+int32(8))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L10
	} else {
		goto L20
	}
L8:
	;
	v64 = base.I32_div_s(v54+v56, int32(2))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v72 = F_ha_key_cmp(m, v67, v32+v64*v42, l3, l4, l5, v18+int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v64 == v79 {
		v111 = v79
		v115 = v72
		goto L4
	} else {
		goto L19
	}
L10:
	;
	return int32(0)
L11:
	;
	v77 = base.B2i32(int32(0) <= v72)
	if int32(0) <= v72 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v78 = v56
	goto L14
L13:
	;
	v78 = v64 + int32(1)
	goto L14
L14:
	;
	if int32(0) <= v72 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v79 = v64
	goto L17
L16:
	;
	v79 = v54
	goto L17
L17:
	;
	if v78 != v79 {
		v54 = v79
		v56 = v78
		goto L8
	} else {
		goto L18
	}
L18:
	;
	goto L9
L19:
	;
	v89 = v79
	goto L7
L20:
	;
	v111 = v89
	v115 = v102
	goto L4
}
func F__mi_calc_bin_pack_key_length(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v358 int32
	_ = v358
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v15&int32(40) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 32, 4))) = l5
	v117 = v114 + l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = v117
	if l4 != 0 {
		goto L25
	} else {
		goto L26
	}
L2:
	;
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
	v114 = v20
	goto L1
L3:
	;
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))))
	if v22 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 2))))
	v114 = v97 + (v90 - l5)
	goto L1
L6:
	;
	v90 = l5
	v91 = v21
	goto L5
L7:
	;
	goto L8
L8:
	;
	v32 = l5
	v33 = v21
	goto L9
L9:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(14))), 0, 2))))
	if v41&int32(16) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v90 = v77
	v91 = v79
	goto L5
L11:
	;
	v79 = v33 + int32(24)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(44))), 0, 1))))
	if v82 != 0 {
		v32 = v77
		v33 = v79
		goto L9
	} else {
		goto L23
	}
L12:
	;
	if v41&int32(41) != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v51 = v32
	goto L12
L14:
	;
	goto L15
L15:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	v48 = v32 + int32(1)
	if v46 == int32(0) {
		v77 = v48
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v51 = v48
	goto L12
L17:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v55 != int32(255) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(16))), 0, 2))))
	v77 = v51 + v71
	goto L11
L20:
	;
	v65 = v55
	v66 = int32(1)
	goto L22
L21:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 1))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 1))))
	v65 = v59 | v60<<(uint(int32(8))%32)
	v66 = int32(3)
	goto L22
L22:
	;
	v77 = v51 + v66 + v65
	goto L11
L23:
	;
	goto L10
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 40, 4))) = l2
	if l2 != 0 {
		goto L39
	} else {
		goto L40
	}
L25:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v119 != v120 {
		v156 = l5
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v179 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v179
	v184 = v179
	v198 = v117 + int32(1)
	goto L24
L28:
	;
	v170 = v156 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v170
	if base.Ui32(int32(254)) < base.Ui32(v170) {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	if v117 == int32(0) {
		v156 = l5
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v125 = int32(1)
	v129 = l5 + v125
	v136 = l4 + v125
	goto L31
L31:
	;
	v144 = v129 + int32(1)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v145 != v146 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v156 = v144 - int32(1)
	goto L28
L33:
	;
	goto L32
L34:
	;
	if base.Ui32(v129) < base.Ui32(l5+v117) {
		v129 = v144
		v136 = v136 + int32(1)
		goto L31
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v177 = int32(3)
	goto L38
L37:
	;
	v177 = int32(1)
	goto L38
L38:
	;
	v184 = v170
	v198 = v117 - v170 + v177
	goto L24
L39:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v200 != int32(255) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v358 = v198
	goto L41
L41:
	;
	return v358
L42:
	;
	if l3 == int32(0) {
		v270 = v184
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v212 = v200
	v213 = int32(1)
	v214 = int32(-1)
	goto L42
L44:
	;
	goto L45
L45:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v212 = v205 | v206<<(uint(int32(8))%32)
	v213 = int32(3)
	v214 = int32(-3)
	goto L42
L46:
	;
	if base.Ui32(v270) < base.Ui32(v212) {
		goto L58
	} else {
		goto L59
	}
L47:
	;
	if l4 != 0 {
		v270 = v184
		goto L46
	} else {
		goto L48
	}
L48:
	;
	if v212 == int32(0) {
		v270 = v184
		goto L46
	} else {
		goto L49
	}
L49:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v219 == v220 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v223 = int32(1)
	v227 = l5 + v223
	v234 = l3 + v223
	goto L53
L51:
	;
	v268 = l5
	goto L52
L52:
	;
	v270 = v268 - l5
	goto L46
L53:
	;
	v242 = v227 + int32(1)
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	if v243 != v244 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v268 = v242 - int32(1)
	goto L52
L55:
	;
	goto L54
L56:
	;
	if base.Ui32(v227) < base.Ui32(l5+v212) {
		v227 = v242
		v234 = v234 + int32(1)
		goto L53
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 36, 4))) = v270 + l3
	v288 = v212 - v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4))) = v288
	if base.Ui32(int32(254)) < base.Ui32(v270) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	v300 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4))) = v300
	v304 = v300
	goto L64
L61:
	;
	v296 = int32(3)
	goto L63
L62:
	;
	v296 = int32(1)
	goto L63
L63:
	;
	return v198 + v214 + v288 + v296
L64:
	;
	v321 = v304 + int32(1)
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+(v212+l5))), 0, 1))))
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+(l2+v213))), 0, 1))))
	if v322 == v323 {
		v304 = v321
		goto L64
	} else {
		goto L66
	}
L65:
	;
	if v321 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L65
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 40, 4))) = int32(0)
	return v198
L68:
	;
	goto L69
L69:
	;
	v331 = int32(1)
	v332 = v321 + v212 - v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v332
	if base.Ui32(int32(254)) < base.Ui32(v332) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v339 = int32(3)
	goto L72
L71:
	;
	v339 = v331
	goto L72
L72:
	;
	v358 = v198 + v214 + v339 - v321 + int32(1)
	goto L41
}
func F__mi_enlarge_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	if v13 != int64(-1) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 300, 4)))
		v18 = v17
	} else {
		v18 = int32(0)
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	F__mi_kpointer(m, l0, v19+int32(2), v13)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = int32(0)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
		v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v18, v26, v26, v26, l2, v11)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v34 = v18 + int32(2)
			v35 = v30 + v34
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v35)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			if v18 != 0 {
				v40 = int32(32768)
			} else {
				v40 = int32(0)
			}
			v43 = int32(base.Ui32(v35+v40) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v43)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			m.T0[v47].(func(*base.Module, int32, int32, int32))(m, l1, v34+v45, v11)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				v50 = int32(257)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 2))) = uint16(v50)
				v52 = F__mi_new(m, l0, l1)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v52
					if v52 == int64(-1) {
						v64 = int32(-1)
						m.G0 = v11 + int32(48)
						return v64
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
						v61 = F__mi_write_keypage(m, l0, l1, v52, v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if v61 != 0 {
								v63 = int32(-1)
							} else {
								v63 = int32(0)
							}
							v64 = v63
							m.G0 = v11 + int32(48)
							return v64
						}
					}
				}
			}
		}
	}
}
func F__mi_ft_erase(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 float64
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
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
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(272)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v16 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(272)
	return v104
L2:
	;
	v104 = v6
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = v14 | int32(6)
	if l4 != int64(-1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = l3 + int32(24)
	v31 = v6
	v32 = v16
	goto L8
L6:
	;
	goto L7
L7:
	;
	v73 = l3 + int32(24)
	v76 = v6
	v77 = v16
	goto L20
L8:
	;
	v36 = int32(8)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-v36)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v38)
	v40 = int32(16)
	v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-v40)), 0, 8)))
	v44 = base.I32_reinterpret_f32(base.F32_demote_f64(v42))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(base.Ui32((v44^base.I32_rotr(v44, v40))&int32(-16711936))>>(uint(v36)%32)) ^ base.I32_rotr(v44, v36)
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v104 = v64
	goto L1
L10:
	;
	base.MemoryCopy(m, v20, v32, v38)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v58 = F__mi_make_key(m, l0, l1, l2, v14, l4)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v62 = F__mi_ck_delete(m, l0, l1, l2, v58)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v62 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v64 = int32(1)
	goto L18
L17:
	;
	v64 = v31
	goto L18
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v65 != 0 {
		v28 = v28 + int32(24)
		v31 = v64
		v32 = v65
		goto L8
	} else {
		goto L19
	}
L19:
	;
	goto L9
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(0)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-int32(8))), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v85)
	if v85 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v104 = v94
	goto L1
L22:
	;
	base.MemoryCopy(m, v20, v77, v85)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v90 = F__mi_make_key(m, l0, l1, l2, v14, int64(-1))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L13
	} else {
		goto L25
	}
L25:
	;
	v92 = F__mi_ck_delete(m, l0, l1, l2, v90)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L13
	} else {
		goto L26
	}
L26:
	;
	if v92 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v94 = int32(1)
	goto L29
L28:
	;
	v94 = v76
	goto L29
L29:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v95 != 0 {
		v73 = v73 + int32(24)
		v76 = v94
		v77 = v95
		goto L20
	} else {
		goto L30
	}
L30:
	;
	goto L21
}
func F__mi_get_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175, v175__h uint64
	_, _ = v175, v175__h
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 1))))
	if v16 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 16, 2))))
	v427 = l1 + v426
	if v427 != 0 {
		goto L111
	} else {
		goto L112
	}
L2:
	;
	v417 = l3
	v418 = v15
	v419 = v14
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = l3
	v24 = v15
	v25 = v14
	goto L5
L5:
	;
	v33 = v24 + int32(14)
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))))
	if v34&int32(2) != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v417 = v399
	v418 = v409
	v419 = v407
	goto L1
L7:
	;
	v409 = v24 + int32(24)
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(44))), 0, 1))))
	if v412 != 0 {
		v23 = v399
		v24 = v409
		v25 = v407
		goto L5
	} else {
		goto L110
	}
L8:
	;
	if v390 != 0 {
		goto L107
	} else {
		goto L108
	}
L9:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v38 = base.I32_extend8_s(v37)
	v40 = v24 + int32(16)
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(int32(127)) <= base.Ui32(v41) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	if v34&int32(16) == int32(0) {
		goto L97
	} else {
		goto L98
	}
L12:
	;
	if v38 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
	v56 = v44 | v37<<(uint(int32(8))%32)&int32(32512)
	v57 = v25 + int32(2)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v56 = v38 & int32(127)
	v57 = v25 + int32(1)
	goto L12
L16:
	;
	if base.Ui32(v41) < base.Ui32(v56) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if v34&int32(16) != 0 {
		goto L82
	} else {
		goto L83
	}
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 464, 4)))
	F_mi_report_error(m, int32(126), v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	if v56 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	return int32(0)
L23:
	;
	v68 = m.G1
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(368))), 0, 4)))
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(126)
	return int32(0)
L25:
	;
	if v34&int32(16) != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v118 = v23 + int32(base.Ui32(v34)>>(uint(int32(4))%32))&int32(1)
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v119 != int32(255) {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	v80 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v80)
	v84 = v23 + v80
	goto L30
L29:
	;
	v84 = v23
	goto L30
L30:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v85 != int32(255) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v95 = v85
	v96 = int32(1)
	goto L33
L32:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
	v95 = v89 | v90<<(uint(int32(8))%32)
	v96 = int32(3)
	goto L33
L33:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v95) <= base.Ui32(v97) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v399 = v84 + v96 + v95
	v407 = v57
	goto L7
L35:
	;
	goto L36
L36:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 464, 4)))
	F_mi_report_error(m, int32(126), v103)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L22
	} else {
		goto L37
	}
L37:
	;
	v106 = m.G1
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(368))), 0, 4)))
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(126)
	return int32(0)
L39:
	;
	v129 = v119
	v130 = int32(1)
	goto L41
L40:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2, 1))))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1, 1))))
	v129 = v123 | v124<<(uint(int32(8))%32)
	v130 = int32(3)
	goto L41
L41:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v132 = v56 + v129
	if base.Ui32(int32(255)) <= base.Ui32(v132) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v304 = v57 + v130
	if v129 != 0 {
		goto L79
	} else {
		goto L80
	}
L43:
	;
	v302 = v299 + v118 + v56
	goto L42
L44:
	;
	v290 = int32(8)
	v296 = v132<<(uint(v290)%32) | int32(base.Ui32(v132&int32(65280))>>(uint(v290)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 2))) = uint16(v296)
	v299 = int32(3)
	goto L43
L45:
	;
	v135 = int32(255)
	if v131&v135 == v135 {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v277 = int32(255)
	if v131&v277 == v277 {
		goto L73
	} else {
		goto L74
	}
L48:
	;
	v139 = v118 + v56
	v141 = v139 + int32(3)
	v143 = v139 + int32(1)
	if v56 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v132)
	v272 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v272)
	v275 = int32(base.Ui32(v132) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v275)
	v302 = v141
	goto L42
L50:
	;
	goto L49
L51:
	;
	if base.Ui32(v56) < base.Ui32(int32(16)) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v196 = v190 & int32(3)
	if v196 != 0 {
		goto L63
	} else {
		goto L64
	}
L53:
	;
	v185 = v141
	v186 = v143
	v190 = v56
	goto L52
L54:
	;
	goto L55
L55:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v141-v143) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v185 = v141
	v186 = v143
	v190 = v56
	goto L52
L57:
	;
	goto L58
L58:
	;
	v156 = int32(16)
	v163 = v56 & int32(-16)
	v169 = v143 - v156
	v170 = v141 - v156
	v173 = v163
	goto L59
L59:
	;
	v174 = int32(0)
	base.Simd_p_fx0(m, v169, v170)
	v178 = int32(16)
	v183 = v173 - v178
	if v183 != 0 {
		v169 = v169 - v178
		v170 = v170 - v178
		v173 = v183
		goto L59
	} else {
		goto L61
	}
L60:
	;
	if v56 == v163 {
		goto L50
	} else {
		goto L62
	}
L61:
	;
	goto L60
L62:
	;
	v185 = v141 - v163
	v186 = v143 - v163
	v190 = v56 & int32(15)
	goto L52
L63:
	;
	v199 = v185
	v200 = v186
	v202 = v196
	goto L66
L64:
	;
	v215 = v185
	v216 = v186
	v220 = v190
	goto L65
L65:
	;
	if base.Ui32(v190-int32(1)) < base.Ui32(int32(3)) {
		goto L50
	} else {
		goto L69
	}
L66:
	;
	v207 = int32(1)
	v208 = v199 - v207
	v210 = v200 - v207
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v211)
	v214 = v202 - v207
	if v214 != 0 {
		v199 = v208
		v200 = v210
		v202 = v214
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v215 = v208
	v216 = v210
	v220 = v190 & int32(-4)
	goto L65
L68:
	;
	goto L67
L69:
	;
	v225 = int32(4)
	v232 = v215 - v225
	v233 = v216 - v225
	v234 = v220
	goto L70
L70:
	;
	v237 = int32(3)
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v237)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v237)), 0, 1))) = uint8(v241)
	v243 = int32(2)
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v243)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v243)), 0, 1))) = uint8(v247)
	v249 = int32(1)
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v249)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v249)), 0, 1))) = uint8(v253)
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))) = uint8(v255)
	v257 = int32(4)
	v262 = v234 - v257
	if v262 != 0 {
		v232 = v232 - v257
		v233 = v233 - v257
		v234 = v262
		goto L70
	} else {
		goto L72
	}
L71:
	;
	goto L50
L72:
	;
	goto L71
L73:
	;
	v282 = v118 + int32(1)
	if v56 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v132)
	v299 = int32(1)
	goto L43
L76:
	;
	base.MemoryCopy(m, v282, v118+int32(3), v56)
	goto L78
L77:
	;
	goto L78
L78:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v132)
	v302 = v56 + v282
	goto L42
L79:
	;
	base.MemoryCopy(m, v302, v304, v129)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v399 = v129 + v302
	v407 = v304 + v129
	goto L7
L82:
	;
	if v56 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v323 = v23
	v324 = v56
	v325 = v41
	goto L84
L84:
	;
	if base.Ui32(v325) < base.Ui32(v324) {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	v312 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v312)
	v399 = v23 + int32(1)
	v407 = v57
	goto L7
L86:
	;
	goto L87
L87:
	;
	v316 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v316)
	v320 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	v323 = v23 + v316
	v324 = v56 - v316
	v325 = v320
	goto L84
L88:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 464, 4)))
	F_mi_report_error(m, int32(126), v329)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L22
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	if base.Ui32(v324) <= base.Ui32(int32(254)) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v332 = m.G1
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(368))), 0, 4)))
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(126)
	return int32(0)
L93:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v324)
	v389 = v323 + int32(1)
	v390 = v324
	v391 = v57
	goto L8
L94:
	;
	goto L95
L95:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 2, 1))) = uint8(v324)
	v346 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v346)
	v349 = int32(base.Ui32(v324) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 1, 1))) = uint8(v349)
	v389 = v323 + int32(3)
	v390 = v324
	v391 = v57
	goto L8
L96:
	;
	if v368&int32(41) != 0 {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	v366 = v23
	v367 = v25
	v368 = v34
	goto L96
L98:
	;
	goto L99
L99:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v357)
	v359 = int32(1)
	v360 = v23 + v359
	v362 = v25 + v359
	if v357 == int32(0) {
		v399 = v360
		v407 = v362
		goto L7
	} else {
		goto L100
	}
L100:
	;
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))))
	v366 = v360
	v367 = v362
	v368 = v365
	goto L96
L101:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	if v371 != int32(255) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	v388 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(16))), 0, 2))))
	v389 = v366
	v390 = v388
	v391 = v367
	goto L8
L104:
	;
	v381 = v371
	v382 = int32(1)
	goto L106
L105:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 2, 1))))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 1, 1))))
	v381 = v375 | v376<<(uint(int32(8))%32)
	v382 = int32(3)
	goto L106
L106:
	;
	v389 = v366
	v390 = v382 + v367 + (v381 - v367)
	v391 = v367
	goto L8
L107:
	;
	base.MemoryCopy(m, v389, v391, v390)
	goto L109
L108:
	;
	goto L109
L109:
	;
	v399 = v389 + v390
	v407 = v390 + v391
	goto L7
L110:
	;
	goto L6
L111:
	;
	base.MemoryCopy(m, v417, v419, v427)
	goto L113
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v419 + v427
	v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 16, 2))))
	return v431 + (v417 - l3)
}
func F__mi_get_static_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
	v7 = l1 + v6
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		base.MemoryCopy(m, l3, v8, v7)
	} else {
	}
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v10 + (v11 + l1)
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
	return v15
}
func F__mi_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int64
	_ = v70
	var v77 int64
	_ = v77
	var v85 int64
	_ = v85
	var v91 int64
	_ = v91
	var v99 int64
	_ = v99
	var v109 int64
	_ = v109
	var v120 int64
	_ = v120
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v150 int64
	_ = v150
	var v154 int64
	_ = v154
	var v157 int64
	_ = v157
	var v161 int64
	_ = v161
	var v165 int64
	_ = v165
	var v169 int64
	_ = v169
	var v172 int64
	_ = v172
	var v176 int64
	_ = v176
	var v180 int64
	_ = v180
	var v183 int64
	_ = v183
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v247 int32
	_ = v247
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int64
	_ = v309
	var v316 int64
	_ = v316
	var v324 int64
	_ = v324
	var v330 int64
	_ = v330
	var v338 int64
	_ = v338
	var v348 int64
	_ = v348
	var v359 int64
	_ = v359
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v389 int64
	_ = v389
	var v393 int64
	_ = v393
	var v396 int64
	_ = v396
	var v400 int64
	_ = v400
	var v404 int64
	_ = v404
	var v408 int64
	_ = v408
	var v411 int64
	_ = v411
	var v415 int64
	_ = v415
	var v419 int64
	_ = v419
	var v422 int64
	_ = v422
	var v426 int64
	_ = v426
	var v429 int64
	_ = v429
	var v432 int64
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v475 int64
	_ = v475
	var v476 int64
	_ = v476
	var v478 int64
	_ = v478
	var v480 int64
	_ = v480
	var v483 int64
	_ = v483
	var v485 int64
	_ = v485
	var v487 int64
	_ = v487
	var v489 int64
	_ = v489
	var v511 int64
	_ = v511
	var v520 int64
	_ = v520
	var v528 int64
	_ = v528
	var v534 int64
	_ = v534
	var v540 int64
	_ = v540
	var v550 int64
	_ = v550
	var v561 int64
	_ = v561
	var v573 int64
	_ = v573
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v591 int64
	_ = v591
	var v592 int64
	_ = v592
	var v596 int64
	_ = v596
	var v600 int64
	_ = v600
	var v604 int64
	_ = v604
	var v605 int64
	_ = v605
	var v609 int64
	_ = v609
	var v613 int64
	_ = v613
	var v614 int64
	_ = v614
	var v619 int64
	_ = v619
	var v620 int32
	_ = v620
	var v623 int64
	_ = v623
	var v625 int64
	_ = v625
	var v633 int32
	_ = v633
	v7 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(1216)
	m.G0 = v16
	v19 = l4 & int32(8)
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v16 + int32(1216)
	return v633
L2:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if int32(0) <= v52 {
		goto L24
	} else {
		goto L25
	}
L3:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
	if v38 == int32(0) {
		goto L2
	} else {
		goto L15
	}
L4:
	;
	v34 = F__mi_search(m, l0, l1, l2, int32(2416), l4|int32(32), l5)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v21) <= base.Ui32(v20) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
	if v23 != 0 {
		goto L4
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v24 == v25 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v27 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
	if v28 == int32(0) {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	goto L4
L13:
	;
	return int32(0)
L14:
	;
	v633 = v34
	goto L1
L15:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v44 = F__mi_fetch_keypage(m, l0, l1, v41, v42, int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	if v44 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v633 = int32(-1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v49)
	goto L2
L20:
	;
	if v448 != 0 {
		goto L83
	} else {
		goto L84
	}
L21:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v221&int32(40) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L22:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 300, 4)))
	v217 = v60
	v218 = v214
	v219 = l0 + int32(184)
	v220 = v216
	goto L21
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v66 = v64 - v63
	switch v63 - int32(1) {
	case 0:
		goto L31
	case 1:
		goto L32
	case 2:
		goto L33
	case 3:
		goto L34
	case 4:
		goto L35
	case 5:
		goto L36
	case 6:
		goto L37
	default:
		v190 = int64(-1)
		goto L30
	}
L24:
	;
	if v19 != 0 {
		v63 = v7
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 300, 4)))
	if v19 == int32(0) {
		goto L22
	} else {
		goto L28
	}
L27:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v217 = v7
	v218 = v57
	v219 = l0 + int32(184)
	v220 = int32(0)
	goto L21
L28:
	;
	v63 = v60
	goto L23
L29:
	;
	if v193 != int64(-1) {
		goto L38
	} else {
		goto L39
	}
L30:
	;
	v193 = v190
	goto L29
L31:
	;
	v187 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v190 = v187 << (uint(int64(10)) % 64)
	goto L30
L32:
	;
	v180 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v183 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1, 1))))
	v193 = v180<<(uint(int64(18))%64) | v183<<(uint(int64(10))%64)
	goto L29
L33:
	;
	v169 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1, 1))))
	v172 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2, 1))))
	v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v193 = v169<<(uint(int64(18))%64) | v172<<(uint(int64(10))%64) | v176<<(uint(int64(26))%64)
	goto L29
L34:
	;
	v154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2, 1))))
	v157 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 3, 1))))
	v161 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1, 1))))
	v165 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v193 = v154<<(uint(int64(18))%64) | v157<<(uint(int64(10))%64) | v161<<(uint(int64(26))%64) | v165<<(uint(int64(34))%64)
	goto L29
L35:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(1))), 0, 4)))
	v142 = int32(8)
	v150 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v193 = base.I64_extend_i32_u(int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32))^base.I32_rotr(v136, v142))<<(uint(int64(10))%64) | v150<<(uint(int64(42))%64)
	goto L29
L36:
	;
	v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))))
	v109 = int64(8)
	v120 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(4))), 0, 2))))
	v193 = (v99<<(uint(int64(40))%64)&int64(280375465082880) | v99<<(uint(int64(24))%64)&int64(1095216660480) | (v99<<(uint(v109)%64)&int64(4278190080) | int64(base.Ui64(v99)>>(uint(v109)%64))&int64(16711680) | (v120<<(uint(v109)%64)&int64(65280) | int64(base.Ui64(v120<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L29
L37:
	;
	v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))))
	v77 = int64(16)
	v85 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 2))))
	v91 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 6, 1))))
	v193 = (v70<<(uint(int64(48))%64) | (v70<<(uint(int64(32))%64)&int64(280375465082880) | v70<<(uint(v77)%64)&int64(1095216660480)) | (v70&int64(4278190080) | v85<<(uint(v77)%64)&int64(16711680) | (v91 | v85&int64(65280)))) << (uint(int64(10)) % 64)
	goto L29
L38:
	;
	v199 = F__mi_search(m, l0, l1, l2, int32(2416), l4|int32(32), v193)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L13
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if l3 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	if v199 <= int32(0) {
		v633 = v199
		goto L1
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	base.MemoryCopy(m, v16, l2, l3)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v63, l0+int32(184), v16)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L13
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v208
	if v208 != 0 {
		v448 = v208
		goto L20
	} else {
		goto L47
	}
L47:
	;
	v633 = int32(-1)
	goto L1
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v280
	if v280 == int32(0) {
		v633 = int32(-1)
		goto L1
	} else {
		goto L65
	}
L49:
	;
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v228 = v218 - v226 - v220
	if base.Ui32(v228) <= base.Ui32(v51) {
		v280 = v228
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v234 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v234)
	v238 = v220 + v51 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1212, 4))) = v238
	if base.Ui32(v218) <= base.Ui32(v238) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v230 = v226 + v220
	if v230 == int32(0) {
		v280 = v228
		goto L48
	} else {
		goto L53
	}
L53:
	;
	base.MemoryCopy(m, v16, v228, v230)
	v280 = v228
	goto L48
L54:
	;
	v280 = v238
	goto L48
L55:
	;
	goto L56
L56:
	;
	v247 = v238
	goto L57
L57:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v257 = m.T0[v256].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v220, v16+int32(1212), v16)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L13
	} else {
		goto L60
	}
L58:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 464, 4)))
	F_mi_report_error(m, int32(126), v265)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L13
	} else {
		goto L63
	}
L59:
	;
	goto L58
L60:
	;
	if v257 == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1212, 4)))
	if base.Ui32(v261) < base.Ui32(v218) {
		v247 = v261
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v280 = v247
	goto L48
L63:
	;
	v268 = m.G1
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(368))), 0, 4)))
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(0)
	v633 = int32(-1)
	goto L1
L65:
	;
	v295 = l4 | int32(32)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	if v296+int32(2) == v280 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v301 = F__mi_search(m, l0, l1, l2, int32(2416), v295, l5)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L13
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v305 = v280 - v217
	switch v217 - int32(1) {
	case 0:
		goto L72
	case 1:
		goto L73
	case 2:
		goto L74
	case 3:
		goto L75
	case 4:
		goto L76
	case 5:
		goto L77
	case 6:
		goto L78
	default:
		v429 = int64(-1)
		goto L71
	}
L69:
	;
	v633 = v301
	goto L1
L70:
	;
	v433 = F__mi_search(m, l0, l1, l2, int32(2416), v295, v432)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L13
	} else {
		goto L79
	}
L71:
	;
	v432 = v429
	goto L70
L72:
	;
	v426 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	v429 = v426 << (uint(int64(10)) % 64)
	goto L71
L73:
	;
	v419 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	v422 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 1))))
	v432 = v419<<(uint(int64(18))%64) | v422<<(uint(int64(10))%64)
	goto L70
L74:
	;
	v408 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 1))))
	v411 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 2, 1))))
	v415 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	v432 = v408<<(uint(int64(18))%64) | v411<<(uint(int64(10))%64) | v415<<(uint(int64(26))%64)
	goto L70
L75:
	;
	v393 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 2, 1))))
	v396 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 3, 1))))
	v400 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 1))))
	v404 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	v432 = v393<<(uint(int64(18))%64) | v396<<(uint(int64(10))%64) | v400<<(uint(int64(26))%64) | v404<<(uint(int64(34))%64)
	goto L70
L76:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+int32(1))), 0, 4)))
	v381 = int32(8)
	v389 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	v432 = base.I64_extend_i32_u(int32(base.Ui32((v375^base.I32_rotr(v375, int32(16)))&int32(-16711936))>>(uint(v381)%32))^base.I32_rotr(v375, v381))<<(uint(int64(10))%64) | v389<<(uint(int64(42))%64)
	goto L70
L77:
	;
	v338 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))))
	v348 = int64(8)
	v359 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+int32(4))), 0, 2))))
	v432 = (v338<<(uint(int64(40))%64)&int64(280375465082880) | v338<<(uint(int64(24))%64)&int64(1095216660480) | (v338<<(uint(v348)%64)&int64(4278190080) | int64(base.Ui64(v338)>>(uint(v348)%64))&int64(16711680) | (v359<<(uint(v348)%64)&int64(65280) | int64(base.Ui64(v359<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L70
L78:
	;
	v309 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))))
	v316 = int64(16)
	v324 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 2))))
	v330 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 6, 1))))
	v432 = (v309<<(uint(int64(48))%64) | (v309<<(uint(int64(32))%64)&int64(280375465082880) | v309<<(uint(v316)%64)&int64(1095216660480)) | (v309&int64(4278190080) | v324<<(uint(v316)%64)&int64(16711680) | (v330 | v324&int64(65280)))) << (uint(int64(10)) % 64)
	goto L70
L79:
	;
	if v433 <= int32(0) {
		v633 = v433
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v441 = l0 + int32(316)
	v442 = F__mi_get_last_key(m, l0, l1, v438, v16, v439, v441)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L13
	} else {
		goto L81
	}
L81:
	;
	if v442 == int32(0) {
		v633 = int32(-1)
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	v448 = v446
	goto L20
L83:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryCopy(m, v460, v16, v448)
	goto L85
L84:
	;
	goto L85
L85:
	;
	v462 = int32(0)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 576, 4)))
	v472 = v464 + v465 - (v462 + v470)
	switch v470 - int32(2) {
	case 0:
		goto L88
	case 1:
		goto L89
	case 2:
		goto L90
	case 3:
		goto L91
	case 4:
		goto L92
	case 5:
		goto L93
	case 6:
		goto L94
	default:
		v619 = int64(0)
		goto L87
	}
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v625
	v633 = v462
	goto L1
L87:
	;
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 560, 1))))
	if v620&int32(5) != 0 {
		goto L95
	} else {
		goto L96
	}
L88:
	;
	v613 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 1, 1))))
	v614 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	v619 = v613 | v614<<(uint(int64(8))%64)
	goto L87
L89:
	;
	v604 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 2, 1))))
	v605 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 1, 1))))
	v609 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	v619 = v604 | v605<<(uint(int64(8))%64) | v609<<(uint(int64(16))%64)
	goto L87
L90:
	;
	v591 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 3, 1))))
	v592 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 2, 1))))
	v596 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 1, 1))))
	v600 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	v619 = v591 | v592<<(uint(int64(8))%64) | v596<<(uint(int64(16))%64) | v600<<(uint(int64(24))%64)
	goto L87
L91:
	;
	v573 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+int32(1))), 0, 4)))
	v584 = int32(8)
	v619 = v573<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v578^base.I32_rotr(v578, int32(16)))&int32(-16711936))>>(uint(v584)%32))^base.I32_rotr(v578, v584))
	goto L87
L92:
	;
	v540 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4))))
	v550 = int64(8)
	v561 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+int32(4))), 0, 2))))
	v619 = v540<<(uint(int64(40))%64)&int64(280375465082880) | v540<<(uint(int64(24))%64)&int64(1095216660480) | (v540<<(uint(v550)%64)&int64(4278190080) | int64(base.Ui64(v540)>>(uint(v550)%64))&int64(16711680) | (v561<<(uint(v550)%64)&int64(65280) | int64(base.Ui64(v561<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L87
L93:
	;
	v511 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4))))
	v520 = int64(16)
	v528 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 2))))
	v534 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 6, 1))))
	v619 = v511<<(uint(int64(48))%64)&int64(71776119061217280) | (v511<<(uint(int64(32))%64)&int64(280375465082880) | v511<<(uint(v520)%64)&int64(1095216660480)) | (v511&int64(4278190080) | v528<<(uint(v520)%64)&int64(16711680) | (v534 | v528&int64(65280)))
	goto L87
L94:
	;
	v475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 8)))
	v476 = int64(56)
	v478 = int64(65280)
	v480 = int64(40)
	v483 = int64(16711680)
	v485 = int64(24)
	v487 = int64(4278190080)
	v489 = int64(8)
	v619 = v475<<(uint(v476)%64) | v475&v478<<(uint(v480)%64) | (v475&v483<<(uint(v485)%64) | v475&v487<<(uint(v489)%64)) | (int64(base.Ui64(v475)>>(uint(v489)%64))&v487 | int64(base.Ui64(v475)>>(uint(v485)%64))&v483 | (int64(base.Ui64(v475)>>(uint(v480)%64))&v478 | int64(base.Ui64(v475)>>(uint(v476)%64))))
	goto L87
L95:
	;
	v625 = v619
	goto L97
L96:
	;
	v623 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 272, 4))))
	v625 = v619 * v623
	goto L97
L97:
	;
	goto L86
}
func F_mi_check_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int64
	_ = v11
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v76 int64
	_ = v76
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
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int64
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
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	v4 = l3
	v6 = int32(0)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 420, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v18 = v14 + v15*int32(68)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v20)), 3, 1))) = uint8(v4)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v27 = int32(base.Ui32(v4) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v24)), 2, 1))) = uint8(v27)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v33 = int32(base.Ui32(v4) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v30)), 1, 1))) = uint8(v33)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v39 = int32(base.Ui32(v4) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v36)), 0, 1))) = uint8(v39)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v43 = F__mi_make_key(m, l0, v41, v12, l2, int64(0))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v47 & int32(-4097)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 420, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 128, 4)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v53<<(uint(int32(3))%32))), 0, 8)))
	v64 = F__mi_search(m, l0, v52+v53*int32(68), v12, int32(4), int32(1), v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v11
	v124 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v124)
	return v120
L4:
	;
	if v64 != 0 {
		v120 = v6
		goto L3
	} else {
		goto L5
	}
L5:
	;
	goto L6
L6:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v76 == l4 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v120 = v6
	goto L3
L8:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 420, 4)))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 128, 4)))
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v95<<(uint(int32(3))%32))), 0, 8)))
	v107 = F__mi_search_next(m, l0, v94+v95*int32(68), v99, int32(4), int32(8), v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L13
	}
L9:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 528, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, l1, l2, v76)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v80 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v82 = m.G1
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(141)
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = v88
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 8))) = v90
	v120 = int32(1)
	goto L3
L13:
	;
	if v107 != 0 {
		v120 = v6
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v110 == v111 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L7
}
func F_mi_delete_all_rows(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 562, 1))))
	if v9&int32(1) != 0 {
		v12 = m.G1
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(368))), 0, 4)))
		v16 = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v16
		return v16
	} else {
		v20 = int32(1)
		v22 = F__mi_readinfo(m, l0, v20, v20)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				v26 = m.G1
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				return v30
			} else {
				v32 = F__mi_mark_file_changed(m, l0)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v32 != 0 {
						v227 = m.G1
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
						v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
						v233 = F__mi_writeinfo(m, l0, int32(1))
						mBase = m.M
						v234 = m.ExcPending
						if v234 != 0 {
							return int32(0)
						} else {
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
							v239 = m.G1
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
							return v231
						}
					} else {
						v34 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 8))) = v34
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8))) = v34
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v34
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = int32(65535)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 8))) = int64(-1)
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 8))) = v47
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 8))) = v34
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 8))) = v34
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 8))) = v34
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v59 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 4))) = v59
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 320, 4)))
						v63 = int32(base.Ui32(v61) >> (uint(int32(10)) % 32))
						if v63 == v59 {
						} else {
							v67 = v63 & int32(3)
							if v67 != 0 {
								v78 = v63<<(uint(int32(3))%32) - int32(8)
								v80 = v67
								for {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v78)), 0, 8))) = int64(-1)
									v90 = v80 - int32(1)
									if v90 != 0 {
										v78 = v78 - int32(8)
										v80 = v90
										continue
									} else {
										break
									}
									break
								}
								v94 = int32(base.Ui32(v61)>>(uint(int32(10))%32)) & int32(4194300)
							} else {
								v94 = v63
							}
							if base.Ui32(v61) < base.Ui32(int32(4096)) {
							} else {
								v106 = v94<<(uint(int32(3))%32) - int32(16)
								v107 = v94
								for {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
									v113 = int32(8)
									v115 = int64(-1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v106+v113)), 0, 8))) = v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v106)), 0, 8))) = v115
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v106-v113)), 0, 8))) = v115
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v106-int32(16))), 0, 8))) = v115
									v136 = v107 - int32(4)
									if v136 != 0 {
										v106 = v106 - int32(32)
										v107 = v136
										continue
									} else {
										break
									}
									break
								}
							}
						}
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 304, 4)))
						if v144 != 0 {
							v145 = int32(0)
							v149 = v145
							v151 = v145
							for {
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v149)), 0, 8))) = int64(-1)
								v161 = v151 + int32(1)
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 304, 4)))
								if base.Ui32(v161) < base.Ui32(v162) {
									v149 = v149 + int32(8)
									v151 = v161
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
						if int32(0) <= v172 {
							v176 = int32(0)
							F__myisam_log_command(m, int32(7), l0, v176, v176, v176)
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								return int32(0)
							} else {
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 472, 4)))
								v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
								v186 = F_flush_key_blocks(m, v181, v182, v8+int32(480), int32(2))
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 468, 4)))
									if v188 != 0 {
										F_mi_munmap_file(m, l0)
										mBase = m.M
										v190 = m.ExcPending
										if v190 != 0 {
											return int32(0)
										} else {
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
											v195 = F_my_chsize(m, v191, int64(0), int32(0), int32(1))
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
												return int32(0)
											} else {
												if v195 != 0 {
													v227 = m.G1
													v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
													v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
													v233 = F__mi_writeinfo(m, l0, int32(1))
													mBase = m.M
													v234 = m.ExcPending
													if v234 != 0 {
														return int32(0)
													} else {
														v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
														v239 = m.G1
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
														return v231
													}
												} else {
													v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
													v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 8)))
													v201 = F_my_chsize(m, v197, v198, int32(0), int32(16))
													mBase = m.M
													v202 = m.ExcPending
													if v202 != 0 {
														return int32(0)
													} else {
														if int32(0) < v201 {
															v227 = m.G1
															v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
															v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
															v233 = F__mi_writeinfo(m, l0, int32(1))
															mBase = m.M
															v234 = m.ExcPending
															if v234 != 0 {
																return int32(0)
															} else {
																v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
																v239 = m.G1
																v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
																return v231
															}
														} else {
															v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
															if v205&int32(16) != 0 {
																v213 = F_reinit_io_cache(m, l0+int32(376), int32(2), int64(0), int32(1))
																mBase = m.M
																v214 = m.ExcPending
																if v214 != 0 {
																	return int32(0)
																} else {
																	v216 = F__mi_writeinfo(m, l0, int32(1))
																	mBase = m.M
																	v217 = m.ExcPending
																	if v217 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																}
															} else {
																v216 = F__mi_writeinfo(m, l0, int32(1))
																mBase = m.M
																v217 = m.ExcPending
																if v217 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													}
												}
											}
										}
									} else {
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
										v195 = F_my_chsize(m, v191, int64(0), int32(0), int32(1))
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
											return int32(0)
										} else {
											if v195 != 0 {
												v227 = m.G1
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
												v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
												v233 = F__mi_writeinfo(m, l0, int32(1))
												mBase = m.M
												v234 = m.ExcPending
												if v234 != 0 {
													return int32(0)
												} else {
													v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
													v239 = m.G1
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
													return v231
												}
											} else {
												v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
												v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 8)))
												v201 = F_my_chsize(m, v197, v198, int32(0), int32(16))
												mBase = m.M
												v202 = m.ExcPending
												if v202 != 0 {
													return int32(0)
												} else {
													if int32(0) < v201 {
														v227 = m.G1
														v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
														v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
														v233 = F__mi_writeinfo(m, l0, int32(1))
														mBase = m.M
														v234 = m.ExcPending
														if v234 != 0 {
															return int32(0)
														} else {
															v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
															v239 = m.G1
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
															return v231
														}
													} else {
														v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
														if v205&int32(16) != 0 {
															v213 = F_reinit_io_cache(m, l0+int32(376), int32(2), int64(0), int32(1))
															mBase = m.M
															v214 = m.ExcPending
															if v214 != 0 {
																return int32(0)
															} else {
																v216 = F__mi_writeinfo(m, l0, int32(1))
																mBase = m.M
																v217 = m.ExcPending
																if v217 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														} else {
															v216 = F__mi_writeinfo(m, l0, int32(1))
															mBase = m.M
															v217 = m.ExcPending
															if v217 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 472, 4)))
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
							v186 = F_flush_key_blocks(m, v181, v182, v8+int32(480), int32(2))
							mBase = m.M
							v187 = m.ExcPending
							if v187 != 0 {
								return int32(0)
							} else {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 468, 4)))
								if v188 != 0 {
									F_mi_munmap_file(m, l0)
									mBase = m.M
									v190 = m.ExcPending
									if v190 != 0 {
										return int32(0)
									} else {
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
										v195 = F_my_chsize(m, v191, int64(0), int32(0), int32(1))
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
											return int32(0)
										} else {
											if v195 != 0 {
												v227 = m.G1
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
												v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
												v233 = F__mi_writeinfo(m, l0, int32(1))
												mBase = m.M
												v234 = m.ExcPending
												if v234 != 0 {
													return int32(0)
												} else {
													v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
													v239 = m.G1
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
													return v231
												}
											} else {
												v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
												v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 8)))
												v201 = F_my_chsize(m, v197, v198, int32(0), int32(16))
												mBase = m.M
												v202 = m.ExcPending
												if v202 != 0 {
													return int32(0)
												} else {
													if int32(0) < v201 {
														v227 = m.G1
														v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
														v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
														v233 = F__mi_writeinfo(m, l0, int32(1))
														mBase = m.M
														v234 = m.ExcPending
														if v234 != 0 {
															return int32(0)
														} else {
															v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
															v239 = m.G1
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
															return v231
														}
													} else {
														v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
														if v205&int32(16) != 0 {
															v213 = F_reinit_io_cache(m, l0+int32(376), int32(2), int64(0), int32(1))
															mBase = m.M
															v214 = m.ExcPending
															if v214 != 0 {
																return int32(0)
															} else {
																v216 = F__mi_writeinfo(m, l0, int32(1))
																mBase = m.M
																v217 = m.ExcPending
																if v217 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														} else {
															v216 = F__mi_writeinfo(m, l0, int32(1))
															mBase = m.M
															v217 = m.ExcPending
															if v217 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												}
											}
										}
									}
								} else {
									v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
									v195 = F_my_chsize(m, v191, int64(0), int32(0), int32(1))
									mBase = m.M
									v196 = m.ExcPending
									if v196 != 0 {
										return int32(0)
									} else {
										if v195 != 0 {
											v227 = m.G1
											v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
											v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
											v233 = F__mi_writeinfo(m, l0, int32(1))
											mBase = m.M
											v234 = m.ExcPending
											if v234 != 0 {
												return int32(0)
											} else {
												v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
												v239 = m.G1
												v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
												return v231
											}
										} else {
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 592, 4)))
											v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 8)))
											v201 = F_my_chsize(m, v197, v198, int32(0), int32(16))
											mBase = m.M
											v202 = m.ExcPending
											if v202 != 0 {
												return int32(0)
											} else {
												if int32(0) < v201 {
													v227 = m.G1
													v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
													v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
													v233 = F__mi_writeinfo(m, l0, int32(1))
													mBase = m.M
													v234 = m.ExcPending
													if v234 != 0 {
														return int32(0)
													} else {
														v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v235 | int32(4)
														v239 = m.G1
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v231
														return v231
													}
												} else {
													v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
													if v205&int32(16) != 0 {
														v213 = F_reinit_io_cache(m, l0+int32(376), int32(2), int64(0), int32(1))
														mBase = m.M
														v214 = m.ExcPending
														if v214 != 0 {
															return int32(0)
														} else {
															v216 = F__mi_writeinfo(m, l0, int32(1))
															mBase = m.M
															v217 = m.ExcPending
															if v217 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													} else {
														v216 = F__mi_writeinfo(m, l0, int32(1))
														mBase = m.M
														v217 = m.ExcPending
														if v217 != 0 {
															return int32(0)
														} else {
															return int32(0)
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
func F_mi_keyseg_read(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v70 int32
	_ = v70
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v8)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 2))) = uint16(v10)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))) = uint8(v12)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 22, 1))) = uint8(v14)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v17 = int32(8)
	v19 = v10 | v16<<(uint(v17)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 2))) = uint16(v19)
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 23, 1))) = uint8(v21)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	v28 = v23<<(uint(v17)%32) | int32(base.Ui32(v23)>>(uint(v17)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v28)
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v35 = v30<<(uint(v17)%32) | int32(base.Ui32(v30)>>(uint(v17)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 2))) = uint16(v35)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 4)))
	v38 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v37^base.I32_rotr(v37, v38))&int32(-16711936))>>(uint(v17)%32)) ^ base.I32_rotr(v37, v17)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v57 = v49 | v50<<(uint(v17)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v57 | (v51<<(uint(v38)%32) | v52<<(uint(int32(24))%32))
	if v12 != 0 {
		v70 = v57 + base.B2i32(v12 == int32(128))
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
		v70 = v57
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v70)
	return l0 + int32(18)
}
func F_mi_killed_in_mariadb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 32, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 10404, 4)))
	return base.B2i32(v4 != int32(0))
}
func F_mi_log(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v3 = m.G0
	v5 = v3 - int32(512)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997444, 0, 4))) = l0
	if l0 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997440, 0, 4)))
		if v10 == int32(0) {
			v14 = F_getpid(m)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997440, 0, 4))) = v14
		} else {
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
		if int32(0) <= v17 {
			m.G0 = v5 + int32(512)
			return
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542120, 0, 4)))
			v26 = F_fn_format(m, v5, v22, int32(8951523), int32(8596534), int32(4))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v28 = int32(0)
				v31 = F_my_create(m, v26, v28, int32(335544321), v28)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4))) = v31
					if int32(0) <= v31 {
					} else {
						v36 = m.G1
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(368))), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
					}
					m.G0 = v5 + int32(512)
					return
				}
			}
		}
	} else {
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
		if v42 < int32(0) {
			m.G0 = v5 + int32(512)
			return
		} else {
			v46 = F_my_close(m, v42, int32(0))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				if v46 != 0 {
					v48 = m.G1
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(368))), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4))) = int32(-1)
				m.G0 = v5 + int32(512)
				return
			}
		}
	}
}
func F_mi_nommap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v7 = F_my_pread(m, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_mi_nommap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v7 = F_my_pwrite(m, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_mi_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int64
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v265 int64
	_ = v265
	var v266 int32
	_ = v266
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int64
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v453 int64
	_ = v453
	var v456 int32
	_ = v456
	var v457 int64
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v520 int64
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v563 int32
	_ = v563
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v607 int32
	_ = v607
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int64
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v684 int32
	_ = v684
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = F__mi_check_index(m, l0, l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(16)
	return v710
L2:
	;
	return int32(0)
L3:
	;
	if v21 < int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = m.G1
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(368))), 0, 4)))
	goto L7
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = l5
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v33 & int32(1025)
	v38 = v21 * int32(68)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 420, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if v40&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v710 = v31
	goto L1
L8:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v82 == int32(2) {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4))) = v40 & int32(-2)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 324, 4)))
	v49 = v46 + v48
	if l4 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 324, 4)))
	v65 = v62 + v64
	v68 = F__mi_pack_key(m, l0, v21, v65, l3, l4, v18+int32(12))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L2
	} else {
		goto L15
	}
L12:
	;
	base.MemoryCopy(m, v49, l3, l4)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 420, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v21*int32(68))), 32, 4)))
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v56 + v57*int32(24)
	v80 = l4
	v81 = v49
	goto L8
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v68
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 420, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v38)), 32, 4)))
	v78 = base.I32_div_s(v71-v75, int32(24))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 2))) = uint16(v78)
	v80 = v68
	v81 = v65
	goto L8
L16:
	;
	v703 = m.G1
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703+int32(368))), 0, 4)))
	goto L218
L17:
	;
	v87 = F__mi_readinfo(m, l0, int32(0), int32(1))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L2
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 644, 1))))
	if v89 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	if v87 != 0 {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 792, 4)))
	v93 = v90 + v21*int32(36)
	v96 = F___pthread_rwlock_tryrdlock(m, v93)
	mBase = m.M
	if v96 != int32(10) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v164 = v39 + v38
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5<<(uint(int32(2))%32))), 18542176, 4)))
	if v168&int32(259) != 0 {
		goto L50
	} else {
		goto L51
	}
L25:
	;
	goto L24
L26:
	;
	goto L25
L27:
	;
	v101 = int32(-100)
	goto L28
L28:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if v103 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v116 = F___pthread_rwlock_tryrdlock(m, v93)
	mBase = m.M
	if v116 != int32(10) {
		goto L26
	} else {
		goto L36
	}
L30:
	;
	goto L29
L31:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v106 != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v107 = base.AtomicFence(m)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if v108 == int32(0) {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v111 != 0 {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v112 = base.AtomicFence(m)
	v114 = v101 + int32(2)
	if v114 != 0 {
		v101 = v114
		goto L28
	} else {
		goto L35
	}
L35:
	;
	goto L30
L36:
	;
	goto L37
L37:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v123 = int32(2147483647)
	if v122&v123 != v123 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L26
L39:
	;
	v158 = F___pthread_rwlock_tryrdlock(m, v93)
	mBase = m.M
	if v158 == int32(10) {
		goto L37
	} else {
		goto L49
	}
L40:
	;
	goto L41
L41:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v134 = base.AtomicRmwCmpxchg32(m, v93, int32(4), v130, v130+int32(1))
	if v130 != v134 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v136 = int32(-1)
	v138 = base.AtomicRmwCmpxchg32(m, v93, int32(0), v122, v136)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	v141 = F___timedwait(m, v93, v136)
	mBase = m.M
	goto L44
L43:
	;
	goto L42
L44:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v149 = base.AtomicRmwCmpxchg32(m, v93, int32(4), v145, v145-int32(1))
	if v145 != v149 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	if v141 == int32(0) {
		goto L39
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	if v141 != int32(27) {
		goto L26
	} else {
		goto L48
	}
L48:
	;
	goto L39
L49:
	;
	goto L38
L50:
	;
	v171 = v80
	goto L52
L51:
	;
	v171 = int32(2416)
	goto L52
L52:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 420, 4)))
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v21*int32(68))), 8, 1))))
	if v177 == int32(2) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 644, 1))))
	if v482 != 0 {
		goto L155
	} else {
		goto L156
	}
L54:
	;
	v180 = F_rtree_find_first(m, l0, v21, v81, v171)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L2
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 128, 4)))
	v239 = v21 << (uint(int32(3)) % 32)
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v239)), 0, 8)))
	v242 = F__mi_search(m, l0, v164, v81, v171, v168, v241)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L2
	} else {
		goto L79
	}
L57:
	;
	if int32(0) <= v180 {
		v468 = l1
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 464, 4)))
	F_mi_report_error(m, int32(126), v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L2
	} else {
		goto L59
	}
L59:
	;
	v189 = m.G1
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(368))), 0, 4)))
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = int32(126)
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 644, 1))))
	if v195 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 792, 4)))
	v199 = v196 + v21*int32(36)
	goto L65
L62:
	;
	goto L63
L63:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 620, 4)))
	if v233 != 0 {
		goto L16
	} else {
		goto L77
	}
L64:
	;
	goto L63
L65:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v211 = int32(1)
	v215 = v210 & int32(2147483647)
	if v215 != v211 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v222 != 0 {
		goto L74
	} else {
		goto L75
	}
L67:
	;
	v218 = v210 - v211
	goto L69
L68:
	;
	v218 = int32(0)
	goto L69
L69:
	;
	if v215 != int32(2147483647) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v222 = v218
	goto L72
L71:
	;
	v222 = int32(0)
	goto L72
L72:
	;
	v224 = base.AtomicRmwCmpxchg32(m, v199, int32(0), v210, v222)
	if v224 != v210 {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	goto L66
L74:
	;
	goto L64
L75:
	;
	v226 = int32(0)
	if base.B2i32(v209 == v226)&base.B2i32(v226 <= v210) != 0 {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	F___wasilibc_futex_wake_wasix(m, v199, v215)
	mBase = m.M
	goto L74
L77:
	;
	v235 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L2
	} else {
		goto L78
	}
L78:
	;
	goto L16
L79:
	;
	if v242 != 0 {
		v468 = l1
		goto L53
	} else {
		goto L80
	}
L80:
	;
	v249 = v21 * int32(36)
	goto L82
L81:
	;
	v453 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v453 == int64(-1) {
		v468 = v451
		goto L53
	} else {
		goto L152
	}
L82:
	;
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8)))
	if base.Ui64(v267) <= base.Ui64(v265) {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v444 = m.G1
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+int32(368))), 0, 4)))
	goto L151
L84:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5<<(uint(int32(2))%32)+int32(18542240))), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 128, 4)))
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v239)), 0, 8)))
	v302 = F__mi_search_next(m, l0, v164, v295, v296, v297, v301)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L2
	} else {
		goto L98
	}
L85:
	;
	if l5 != 0 {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))))
	if v276 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 32, 4)))
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 2))))
	if v269 != v270+v271*int32(24) {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v279 == int32(0) {
		v451 = l1
		goto L81
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v282 = F_mi_check_index_tuple_real(m, l0, v21, l1)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L2
	} else {
		goto L94
	}
L93:
	;
	goto L92
L94:
	;
	if v282 == int32(0) {
		goto L84
	} else {
		goto L95
	}
L95:
	;
	if v282 != int32(2) {
		v451 = l1
		goto L81
	} else {
		goto L96
	}
L96:
	;
	v288 = m.G1
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(368))), 0, 4)))
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4))) = int32(120)
	v451 = l1
	goto L81
L98:
	;
	if v302 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v451 = l1
	goto L81
L100:
	;
	goto L101
L101:
	;
	if l5 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v323) < base.Ui32(v324) {
		goto L82
	} else {
		goto L107
	}
L103:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 32, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v311 = F_ha_key_cmp(m, v306, v81, v307, v171, int32(1), v18+int32(4))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L2
	} else {
		goto L104
	}
L104:
	;
	if v311 == int32(0) {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v315 = m.G1
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+int32(368))), 0, 4)))
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = int32(120)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v451 = l1
	goto L81
L107:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542168, 0, 4)))
	v328 = m.T0[v327].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L2
	} else {
		goto L108
	}
L108:
	;
	if v328 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 644, 1))))
	if v333 == int32(0) {
		goto L82
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	goto L83
L112:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 792, 4)))
	v337 = v336 + v249
	goto L114
L113:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 792, 4)))
	v371 = v370 + v249
	v374 = F___pthread_rwlock_tryrdlock(m, v371)
	mBase = m.M
	if v374 != int32(10) {
		goto L127
	} else {
		goto L128
	}
L114:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	v349 = int32(1)
	v353 = v348 & int32(2147483647)
	if v353 != v349 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v360 != 0 {
		goto L123
	} else {
		goto L124
	}
L116:
	;
	v356 = v348 - v349
	goto L118
L117:
	;
	v356 = int32(0)
	goto L118
L118:
	;
	if v353 != int32(2147483647) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v360 = v356
	goto L121
L120:
	;
	v360 = int32(0)
	goto L121
L121:
	;
	v362 = base.AtomicRmwCmpxchg32(m, v337, int32(0), v348, v360)
	if v362 != v348 {
		goto L114
	} else {
		goto L122
	}
L122:
	;
	goto L115
L123:
	;
	goto L113
L124:
	;
	v364 = int32(0)
	if base.B2i32(v347 == v364)&base.B2i32(v364 <= v348) != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	F___wasilibc_futex_wake_wasix(m, v337, v353)
	mBase = m.M
	goto L123
L126:
	;
	goto L82
L127:
	;
	goto L126
L128:
	;
	v379 = int32(-100)
	goto L129
L129:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	if v381 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v394 = F___pthread_rwlock_tryrdlock(m, v371)
	mBase = m.M
	if v394 != int32(10) {
		goto L127
	} else {
		goto L137
	}
L131:
	;
	goto L130
L132:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4)))
	if v384 != 0 {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v385 = base.AtomicFence(m)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	if v386 == int32(0) {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4)))
	if v389 != 0 {
		goto L131
	} else {
		goto L135
	}
L135:
	;
	v390 = base.AtomicFence(m)
	v392 = v379 + int32(2)
	if v392 != 0 {
		v379 = v392
		goto L129
	} else {
		goto L136
	}
L136:
	;
	goto L131
L137:
	;
	goto L138
L138:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v401 = int32(2147483647)
	if v400&v401 != v401 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	goto L127
L140:
	;
	v436 = F___pthread_rwlock_tryrdlock(m, v371)
	mBase = m.M
	if v436 == int32(10) {
		goto L138
	} else {
		goto L150
	}
L141:
	;
	goto L142
L142:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4)))
	v412 = base.AtomicRmwCmpxchg32(m, v371, int32(4), v408, v408+int32(1))
	if v408 != v412 {
		goto L142
	} else {
		goto L144
	}
L143:
	;
	v414 = int32(-1)
	v416 = base.AtomicRmwCmpxchg32(m, v371, int32(0), v400, v414)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 8, 4)))
	v419 = F___timedwait(m, v371, v414)
	mBase = m.M
	goto L145
L144:
	;
	goto L143
L145:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4)))
	v427 = base.AtomicRmwCmpxchg32(m, v371, int32(4), v423, v423-int32(1))
	if v423 != v427 {
		goto L145
	} else {
		goto L147
	}
L146:
	;
	if v419 == int32(0) {
		goto L140
	} else {
		goto L148
	}
L147:
	;
	goto L146
L148:
	;
	if v419 != int32(27) {
		goto L127
	} else {
		goto L149
	}
L149:
	;
	goto L140
L150:
	;
	goto L139
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = int32(188)
	v451 = int32(0)
	goto L81
L152:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v457 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 40, 8)))
	if base.Ui64(v453) < base.Ui64(v457) {
		v468 = v451
		goto L53
	} else {
		goto L153
	}
L153:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v461 = m.G1
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+int32(368))), 0, 4)))
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4))) = int32(120)
	v468 = v451
	goto L53
L155:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 792, 4)))
	v486 = v483 + v21*int32(36)
	goto L159
L156:
	;
	goto L157
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v80
	v520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v520 == int64(-1) {
		goto L172
	} else {
		goto L173
	}
L158:
	;
	goto L157
L159:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 4, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	v498 = int32(1)
	v502 = v497 & int32(2147483647)
	if v502 != v498 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	if v509 != 0 {
		goto L168
	} else {
		goto L169
	}
L161:
	;
	v505 = v497 - v498
	goto L163
L162:
	;
	v505 = int32(0)
	goto L163
L163:
	;
	if v502 != int32(2147483647) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v509 = v505
	goto L166
L165:
	;
	v509 = int32(0)
	goto L166
L166:
	;
	v511 = base.AtomicRmwCmpxchg32(m, v486, int32(0), v497, v509)
	if v511 != v497 {
		goto L159
	} else {
		goto L167
	}
L167:
	;
	goto L160
L168:
	;
	goto L158
L169:
	;
	v513 = int32(0)
	if base.B2i32(v496 == v513)&base.B2i32(v513 <= v497) != 0 {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	F___wasilibc_futex_wake_wasix(m, v486, v502)
	mBase = m.M
	goto L168
L171:
	;
	if v80 != 0 {
		goto L211
	} else {
		goto L212
	}
L172:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 620, 4)))
	if v524 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	goto L174
L174:
	;
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 6, 1))))
	if v535&int32(8) == int32(0) {
		goto L181
	} else {
		goto L182
	}
L175:
	;
	v528 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L2
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	if v468 != 0 {
		goto L171
	} else {
		goto L179
	}
L178:
	;
	goto L177
L179:
	;
	v530 = m.G1
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+int32(368))), 0, 4)))
	goto L180
L180:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 4)))
	v710 = v534
	goto L1
L181:
	;
	if v468 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L182:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v540 == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 32, 4)))
	if v540 != v544 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v549 = v544
	v552 = v543
	goto L187
L185:
	;
	v607 = v543
	goto L186
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v607 - v543
	goto L181
L187:
	;
	v563 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549+int32(14))), 0, 2))))
	if v563&int32(16) == int32(0) {
		goto L191
	} else {
		goto L192
	}
L188:
	;
	v607 = v597
	goto L186
L189:
	;
	v599 = v549 + int32(24)
	if v599 != v540 {
		v549 = v599
		v552 = v597
		goto L187
	} else {
		goto L201
	}
L190:
	;
	if v563&int32(41) != 0 {
		goto L195
	} else {
		goto L196
	}
L191:
	;
	v573 = v552
	goto L190
L192:
	;
	goto L193
L193:
	;
	v569 = v552 + int32(1)
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 1))))
	if v570 == int32(0) {
		v597 = v569
		goto L189
	} else {
		goto L194
	}
L194:
	;
	v573 = v569
	goto L190
L195:
	;
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
	if v576 != int32(255) {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	goto L197
L197:
	;
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549+int32(16))), 0, 2))))
	v597 = v573 + v592
	goto L189
L198:
	;
	v586 = v576
	v587 = int32(1)
	goto L200
L199:
	;
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 2, 1))))
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 1, 1))))
	v586 = v580 | v581<<(uint(int32(8))%32)
	v587 = int32(3)
	goto L200
L200:
	;
	v597 = v587 + v573 + v586
	goto L189
L201:
	;
	goto L188
L202:
	;
	v635 = int32(0)
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 620, 4)))
	if v637 != 0 {
		v710 = v635
		goto L1
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v643 = m.T0[v642].(func(*base.Module, int32, int64, int32) int32)(m, l0, v641, v468)
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L2
	} else {
		goto L207
	}
L205:
	;
	v639 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L2
	} else {
		goto L206
	}
L206:
	;
	v710 = v635
	goto L1
L207:
	;
	if v643 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v647 | int32(2)
	v710 = int32(0)
	goto L1
L209:
	;
	goto L210
L210:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	goto L171
L211:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryCopy(m, v669, v81, v80)
	goto L213
L212:
	;
	goto L213
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v80
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 296, 4)))
	if v673 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryFill(m, v674+v80, int32(0), v673)
	goto L216
L215:
	;
	goto L216
L216:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v679 + v80
	if l5 != int32(3) {
		goto L16
	} else {
		goto L217
	}
L217:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v684 | int32(16)
	goto L16
L218:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 4)))
	v710 = v707
	goto L1
}
func F_mi_rlast(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v6 | int32(16)
	v10 = F_mi_rprev(m, l0, l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_mi_rrnd(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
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
	if l2 == int64(-1) {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
		if v8 == int64(-1) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 436, 4))))
			v14 = v12
		} else {
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
			v14 = v13
		}
		v16 = v14
		v17 = int32(1)
	} else {
		v16 = l2
		v17 = int32(0)
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if v18&int32(2) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4))) = v18 & int32(-3)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = int32(-1)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v26 & int32(1025)
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v30&int32(16) == int32(0) {
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 512, 4)))
		v52 = m.T0[v51].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, l1, v16, v17)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			return v52
		}
	} else {
		v38 = F_my_b_flush_io_cache(m, l0+int32(376), int32(1))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			if v38 == int32(0) {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 512, 4)))
				v52 = m.T0[v51].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, l1, v16, v17)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					return v52
				}
			} else {
				v44 = m.G1
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(368))), 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
				return v48
			}
		}
	}
}
