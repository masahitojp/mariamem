package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL8find_colP12dict_table_tPPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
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
	var v121 int64
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v214 int64
	_ = v214
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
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
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v258 int32
	_ = v258
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = F_strlen(m, v14)
	mBase = m.M
	v17 = v15
	goto L3
L2:
	;
	v17 = int32(0)
	goto L3
L3:
	;
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(41))), 0, 2))))
	if v20&int32(4092) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v12 + int32(16)
	return v258
L5:
	;
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(46))), 0, 2))))
	if v161&int32(16368) != 0 {
		goto L37
	} else {
		goto L38
	}
L6:
	;
	v30 = v3
	v31 = v3
	goto L7
L7:
	;
	v37 = v12 + int32(8)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v39 = v38 + v30
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if v44&int32(32) != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v148 = F___stpcpy(m, v146, v147)
	mBase = m.M
	goto L36
L9:
	;
	goto L8
L10:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v14, v17, base.I32_wrap_i64(v121), base.I32_wrap_i64(int64(base.Ui64(v121)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L32
	} else {
		goto L33
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v47 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v83 = base.I32_div_s(v39-v80, int32(20))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v84 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = int64(0)
	goto L10
L15:
	;
	goto L16
L16:
	;
	v52 = F_strlen(m, v47)
	mBase = m.M
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v53 != v39 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v61 = v47
	v62 = v52
	v63 = (v39 - v53) >> (uint(int32(5)) % 32)
	goto L20
L18:
	;
	v74 = v47
	v75 = v52
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v75
	goto L10
L20:
	;
	v66 = int32(1)
	v67 = v61 + v62 + v66
	v68 = F_strlen(m, v67)
	mBase = m.M
	v70 = v63 - v66
	if v70 != 0 {
		v61 = v67
		v62 = v68
		v63 = v70
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v74 = v67
	v75 = v68
	goto L19
L22:
	;
	goto L21
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = int64(0)
	goto L10
L24:
	;
	goto L25
L25:
	;
	v89 = F_strlen(m, v84)
	mBase = m.M
	if v39 != v80 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v94 = v84
	v95 = v89
	v96 = v83
	goto L29
L27:
	;
	v107 = v84
	v108 = v89
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v108
	goto L10
L29:
	;
	v99 = int32(1)
	v100 = v94 + v95 + v99
	v101 = F_strlen(m, v100)
	mBase = m.M
	v103 = v96 - v99
	if v103 != 0 {
		v94 = v100
		v95 = v101
		v96 = v103
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v107 = v100
	v108 = v101
	goto L28
L31:
	;
	goto L30
L32:
	;
	return int32(0)
L33:
	;
	if v130 == int32(0) {
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v139 = v31 + int32(1)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
	if base.Ui32(v139) < base.Ui32(int32(base.Ui32(v140)>>(uint(int32(10))%32))&int32(1023)) {
		v30 = v30 + int32(20)
		v31 = v139
		goto L7
	} else {
		goto L35
	}
L35:
	;
	goto L5
L36:
	;
	v258 = int32(1)
	goto L4
L37:
	;
	v170 = int32(0)
	goto L40
L38:
	;
	goto L39
L39:
	;
	v258 = int32(0)
	goto L4
L40:
	;
	v177 = v12 + int32(8)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(base.Ui32(v179)>>(uint(int32(10))%32))&int32(1023)) <= base.Ui32(v170) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L39
L42:
	;
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4)))
	v223 = m.T0[v222].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v14, v17, base.I32_wrap_i64(v214), base.I32_wrap_i64(int64(base.Ui64(v214)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L32
	} else {
		goto L55
	}
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8))) = int64(0)
	goto L42
L44:
	;
	goto L45
L45:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v187 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8))) = int64(0)
	goto L42
L47:
	;
	goto L48
L48:
	;
	v192 = F_strlen(m, v187)
	mBase = m.M
	if v170 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v194 = v187
	v195 = v170
	v196 = v192
	goto L52
L50:
	;
	v204 = v187
	v206 = v192
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))) = v206
	goto L42
L52:
	;
	v198 = int32(1)
	v199 = v194 + v196 + v198
	v200 = F_strlen(m, v199)
	mBase = m.M
	v202 = v195 - v198
	if v202 != 0 {
		v194 = v199
		v195 = v202
		v196 = v200
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v204 = v199
	v206 = v200
	goto L51
L54:
	;
	goto L53
L55:
	;
	if v223 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v229 = F___stpcpy(m, v227, v228)
	mBase = m.M
	goto L59
L57:
	;
	goto L58
L58:
	;
	v232 = v170 + int32(1)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(44))), 0, 4)))
	if base.Ui32(v232) < base.Ui32(int32(base.Ui32(v233)>>(uint(int32(20))%32))&int32(1023)) {
		v170 = v232
		goto L40
	} else {
		goto L60
	}
L59:
	;
	v258 = int32(1)
	goto L4
L60:
	;
	goto L41
}
