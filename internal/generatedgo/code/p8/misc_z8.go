package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	v17 = m.G0
	v19 = v17 + int32(-64)
	m.G0 = v19
	if base.Ui32(l5+int32(1)) < base.Ui32(int32(2)) {
		v190 = int32(-1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v19 - int32(-64)
	return v190
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = l5
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.T0[v27].(func(*base.Module, int32, int32))(m, l4, int32(0))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v34 = l4 + int32(16)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	if v35 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L5
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = l8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = l6
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 80, 4)))
	v137 = m.G0
	v139 = v137 - int32(16)
	m.G0 = v139
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749912, 0, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32) int32)(m, v136, l5)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L6
	} else {
		goto L31
	}
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 4))) = v66 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = int32(32)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 80, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749908, 0, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, v72, l5, v17+int32(-32), v17+int32(-36))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L22
	}
L10:
	;
	if l5 == v35 {
		v52 = v34
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v53
	v55 = int32(0)
	base.Simd_p_fx0(m, v52, v19)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
	if v59 == v55 {
		goto L8
	} else {
		goto L19
	}
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
	if v39 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	if l5 == v39 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v52 = l4 + int32(36)
	goto L11
L15:
	;
	goto L16
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 56, 4)))
	if v45 == int32(0) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	if l5 != v45 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v52 = l4 + int32(56)
	goto L11
L19:
	;
	m.T0[v59].(func(*base.Module, int32, int32))(m, l4, int32(1))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	goto L8
L21:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
	if v121 != 0 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	if v79 != 0 {
		v118 = v79
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v81 = int32(0)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v93 = F_my_aes_crypt(m, v81, int32(3), l4, int32(16), v19|int32(4), v17+int32(-40), v17+int32(-32), v90, v81, v81)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	if v93 != 0 {
		v118 = v93
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v96, v96__h = base.Simd_p_v128_load_rng(m, v34, int32(24), int32(8), int32(32))
	v98, v98__h = base.Simd_p_v128_load_nc(m, v34, int32(8))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(36))), 0, 8))) = v101
	v105 = int32(0)
	base.Simd_p_v128_store(m, l4+int32(44), v105, v98, v98__h)
	base.Simd_p_v128_store(m, l4+int32(60), v105, v96, v96__h)
	base.Simd_p_fx0(m, v19, v34)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v115
	v118 = v105
	goto L21
L26:
	;
	m.T0[v121].(func(*base.Module, int32, int32))(m, l4, int32(1))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L6
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if v118 != 0 {
		v190 = v118
		goto L1
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	goto L8
L31:
	;
	v149 = v139 - (v143+int32(15))&int32(-16)
	m.G0 = v149
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v152 = int32(16)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749916, 0, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v149, v19|int32(4), v152, v17+int32(-32), v152, l9, v136, l5)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	if v156 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749920, 0, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v149, l0, l1, l2, v139+int32(12))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L6
	} else {
		goto L36
	}
L34:
	;
	v181 = v156
	goto L35
L35:
	;
	m.G0 = v139 + int32(16)
	v190 = v181
	goto L1
L36:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4))) = v151 - v166
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749924, 0, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32, int32, int32) int32)(m, v149, l2+v166, v139+int32(8))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v176 + v177
	if v164 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v180 = v164
	goto L40
L39:
	;
	v180 = v174
	goto L40
L40:
	;
	v181 = v180
	goto L35
}
func F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v76 int64
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v141 int32
	_ = v141
	v5 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v17) <= base.Ui32(v18) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v44 = l2 + int32(base.Ui32(v37+int32(7))>>(uint(int32(3))%32))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v45 == int32(0) {
		v141 = v44
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v21 = v5
	v22 = v17
	goto L5
L3:
	;
	v37 = v5
	goto L4
L4:
	;
	goto L1
L5:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v32 = base.I32_popcnt(base.I32_wrap_i64(v24)) + v21 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v24)>>(uint(int64(32))%64))))
	v34 = v22 + int32(8)
	if base.Ui32(v34) <= base.Ui32(v18) {
		v21 = v32
		v22 = v34
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v37 = v32
	goto L4
L7:
	;
	goto L6
L8:
	;
	return v141 - l2
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v49 = l3 - v48
	v58 = v45
	v59 = int32(1)
	v60 = int32(255)
	v61 = v13 + int32(4)
	v62 = v13
	v63 = l2
	v64 = v44
	goto L10
L10:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v70 = (v62 - v67) >> (uint(int32(2)) % 32)
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(base.Ui32(v70)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v76)>>(uint(base.I64_extend_i32_u(v70))%64))&int64(1) == int64(0) {
		v116 = v59
		v117 = v60
		v119 = v63
		v120 = v64
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v116&int32(254) == int32(0) {
		v141 = v120
		goto L8
	} else {
		goto L28
	}
L12:
	;
	v121 = int32(4)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v125 != 0 {
		v58 = v125
		v59 = v116
		v60 = v117
		v61 = v61 + v121
		v62 = v62 + v121
		v63 = v119
		v64 = v120
		goto L10
	} else {
		goto L27
	}
L13:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	if v83 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if v59&int32(127) != 0 {
		goto L24
	} else {
		goto L25
	}
L15:
	;
	if v90&int32(255) != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 102, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v49)), 0, 1))))
	v90 = v84 & v86
	goto L15
L17:
	;
	goto L18
L18:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 506, 1))))
	v90 = v89
	goto L15
L19:
	;
	v105 = v59 | v60
	v106 = v64
	goto L14
L20:
	;
	goto L21
L21:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 408, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32, int32, int32) int32)(m, v58, v64, v97+v49)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	v105 = v60 & (v59 ^ int32(-1))
	v106 = v101
	goto L14
L24:
	;
	v116 = v59 << (uint(int32(1)) % 32)
	v117 = v105
	v119 = v63
	v120 = v106
	goto L12
L25:
	;
	goto L26
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v105)
	v112 = int32(1)
	v116 = v112
	v117 = int32(255)
	v119 = v63 + v112
	v120 = v106
	goto L12
L27:
	;
	goto L11
L28:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v117)
	v141 = v120
	goto L8
}
