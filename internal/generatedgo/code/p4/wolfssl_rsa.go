package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_meth_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	if l0 == int32(0) {
		return
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		if v5&int32(1) == int32(0) {
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 != 0 {
				F_wolfSSL_Free(m, v10)
				mBase = m.M
				v12 = m.ExcPending
				if v12 != 0 {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v14 = m.ExcPending
					if v14 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F_wolfSSL_RSA_print_fp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	if l0 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(32)
	return v161
L2:
	;
	v161 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v161 = v4
	goto L1
L6:
	;
	goto L7
L7:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v15&int32(2) != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v22 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v18 = F_SetRsaExternal(m, l1)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v18 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v161 = v4
	goto L1
L13:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v117 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L14:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v25 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v161 = int32(0)
	goto L1
L16:
	;
	goto L17
L17:
	;
	if v25 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v86 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L19:
	;
	v86 = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
	if v35 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v86 = int32(0)
	goto L18
L23:
	;
	goto L24
L24:
	;
	v48 = v35<<(uint(int32(2))%32) + v25 + int32(4)
	v50 = v35 << (uint(int32(5)) % 32)
	v51 = v35 + int32(1)
	goto L26
L25:
	;
	if base.Ui32(v52) <= base.Ui32(int32(65535)) {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v52 != 0 {
		goto L25
	} else {
		goto L28
	}
L27:
	;
	v86 = int32(0)
	goto L18
L28:
	;
	v58 = v51 - int32(1)
	if int32(2) <= v58 {
		v48 = v48 - int32(4)
		v50 = v50 - int32(32)
		v51 = v58
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v86 = v50 - base.I32_clz(v52)
	goto L18
L31:
	;
	goto L32
L32:
	;
	if int32(0) <= v52 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v69 = v52
	v70 = v50
	goto L36
L34:
	;
	v80 = v50
	goto L35
L35:
	;
	v86 = v80
	goto L18
L36:
	;
	v72 = int32(1)
	v73 = v70 - v72
	v75 = v69 << (uint(v72) % 32)
	if int32(0) <= v75 {
		v69 = v75
		v70 = v73
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v80 = v73
	goto L35
L38:
	;
	goto L37
L39:
	;
	v161 = int32(0)
	goto L1
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(8953159)
	v93 = int32(0)
	v97 = F_fprintf(m, l0, int32(8505395), v9+int32(16))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L10
	} else {
		goto L42
	}
L42:
	;
	if v97 < int32(0) {
		v161 = v93
		goto L1
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v86
	v103 = F_fprintf(m, l0, int32(8951243), v9)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L10
	} else {
		goto L44
	}
L44:
	;
	if v103 < int32(0) {
		v161 = v93
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v107 == int32(0) {
		goto L13
	} else {
		goto L46
	}
L46:
	;
	v111 = F_pk_bn_field_print_fp(m, l0, l2, int32(8460157), v107)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L10
	} else {
		goto L47
	}
L47:
	;
	if v111 == int32(0) {
		v161 = v93
		goto L1
	} else {
		goto L48
	}
L48:
	;
	goto L13
L49:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v124 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v121 = F_pk_bn_field_print_fp(m, l0, l2, int32(8446629), v117)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L10
	} else {
		goto L51
	}
L51:
	;
	if v121 != 0 {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v161 = int32(0)
	goto L1
L53:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v131 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v128 = F_pk_bn_field_print_fp(m, l0, l2, int32(8818728), v124)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L10
	} else {
		goto L55
	}
L55:
	;
	if v128 != 0 {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v161 = int32(0)
	goto L1
L57:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v138 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v135 = F_pk_bn_field_print_fp(m, l0, l2, int32(8816970), v131)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L10
	} else {
		goto L59
	}
L59:
	;
	if v135 != 0 {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v161 = int32(0)
	goto L1
L61:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v145 != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v142 = F_pk_bn_field_print_fp(m, l0, l2, int32(8818464), v138)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L10
	} else {
		goto L63
	}
L63:
	;
	if v142 != 0 {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v161 = int32(0)
	goto L1
L65:
	;
	v148 = F_pk_bn_field_print_fp(m, l0, l2, int32(8816681), v145)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L10
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v153 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	if v148 == int32(0) {
		v161 = int32(0)
		goto L1
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v161 = int32(1)
	goto L1
L71:
	;
	goto L72
L72:
	;
	v158 = F_pk_bn_field_print_fp(m, l0, l2, int32(8449032), v153)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L10
	} else {
		goto L73
	}
L73:
	;
	v161 = v158
	goto L1
}
func F_wolfSSL_RSA_set0_factors(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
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
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l1 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	return int32(0)
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l1|v8 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l2|v12 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L2
L6:
	;
	if v8 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if l2 != 0 {
		goto L43
	} else {
		goto L44
	}
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v17 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
	goto L8
L12:
	;
	F_wolfSSL_Free(m, v8)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L41
	} else {
		goto L42
	}
L13:
	;
	if v17 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	goto L12
L15:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))))
	v25 = v23 << (uint(int32(2)) % 32)
	v26 = base.AtomicFence(m)
	v28 = v17 + int32(8)
	if v28&int32(3) == int32(0) {
		v71 = v25
		v72 = v28
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	v95 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v95)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v95)
	goto L17
L19:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v71) {
		goto L31
	} else {
		goto L32
	}
L20:
	;
	if v23 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))) = uint8(v35)
	v38 = v17 + int32(9)
	if v38&int32(3) == v35 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v71 = v25 - int32(1)
	v72 = v38
	goto L19
L23:
	;
	goto L24
L24:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 9, 1))) = uint8(v45)
	v48 = v17 + int32(10)
	if v48&int32(3) == v45 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v71 = v25 - int32(2)
	v72 = v48
	goto L19
L26:
	;
	goto L27
L27:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10, 1))) = uint8(v55)
	v58 = v17 + int32(11)
	if v58&int32(3) == v55 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v71 = v25 - int32(3)
	v72 = v58
	goto L19
L29:
	;
	goto L30
L30:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 11, 1))) = uint8(v65)
	v71 = v25 - int32(4)
	v72 = v17 + int32(12)
	goto L19
L31:
	;
	v76 = v71 & int32(-4)
	if v76 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v82 = v71
	v83 = v72
	goto L33
L33:
	;
	if v82 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	base.MemoryFill(m, v72, int32(0), v76)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v82 = v71 & int32(3)
	v83 = v72 + v76
	goto L33
L37:
	;
	v91 = base.AtomicFence(m)
	goto L18
L38:
	;
	if v82 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	base.MemoryFill(m, v83, int32(0), v82)
	goto L37
L41:
	;
	return int32(0)
L42:
	;
	goto L11
L43:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v114 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if l0 != 0 {
		goto L82
	} else {
		goto L83
	}
L46:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	if v115 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
	goto L45
L49:
	;
	F_wolfSSL_Free(m, v114)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L41
	} else {
		goto L78
	}
L50:
	;
	if v115 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	goto L49
L52:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2, 2))))
	v123 = v121 << (uint(int32(2)) % 32)
	v124 = base.AtomicFence(m)
	v126 = v115 + int32(8)
	if v126&int32(3) == int32(0) {
		v169 = v123
		v170 = v126
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	v193 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 2))) = uint16(v193)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v193
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 1))) = uint8(v193)
	goto L54
L56:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v169) {
		goto L68
	} else {
		goto L69
	}
L57:
	;
	if v121 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 1))) = uint8(v133)
	v136 = v115 + int32(9)
	if v136&int32(3) == v133 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v169 = v123 - int32(1)
	v170 = v136
	goto L56
L60:
	;
	goto L61
L61:
	;
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 9, 1))) = uint8(v143)
	v146 = v115 + int32(10)
	if v146&int32(3) == v143 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v169 = v123 - int32(2)
	v170 = v146
	goto L56
L63:
	;
	goto L64
L64:
	;
	v153 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 10, 1))) = uint8(v153)
	v156 = v115 + int32(11)
	if v156&int32(3) == v153 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v169 = v123 - int32(3)
	v170 = v156
	goto L56
L66:
	;
	goto L67
L67:
	;
	v163 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 11, 1))) = uint8(v163)
	v169 = v123 - int32(4)
	v170 = v115 + int32(12)
	goto L56
L68:
	;
	v174 = v169 & int32(-4)
	if v174 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v180 = v169
	v181 = v170
	goto L70
L70:
	;
	if v180 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	base.MemoryFill(m, v170, int32(0), v174)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v180 = v169 & int32(3)
	v181 = v170 + v174
	goto L70
L74:
	;
	v189 = base.AtomicFence(m)
	goto L55
L75:
	;
	if v180 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	base.MemoryFill(m, v181, int32(0), v180)
	goto L74
L78:
	;
	goto L48
L79:
	;
	return v328
L80:
	;
	if v318 == int32(1) {
		v328 = int32(1)
		goto L79
	} else {
		goto L133
	}
L81:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v217 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L82:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v214 != 0 {
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v318 = int32(-1)
	goto L80
L85:
	;
	goto L84
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16488, 4))) = int32(0)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v245 != 0 {
		goto L95
	} else {
		goto L96
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16488, 4))) = int32(0)
	v318 = int32(-1)
	goto L80
L88:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v227 == int32(0) {
		goto L86
	} else {
		goto L92
	}
L89:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
	if v220 == int32(0) {
		goto L87
	} else {
		goto L90
	}
L90:
	;
	v223 = F_sp_copy(m, v220, v214)
	mBase = m.M
	if v223 == int32(0) {
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L87
L92:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	if v230 == int32(0) {
		goto L87
	} else {
		goto L93
	}
L93:
	;
	v235 = F_sp_copy(m, v230, v214+int32(2060))
	mBase = m.M
	if v235 == int32(0) {
		goto L86
	} else {
		goto L94
	}
L94:
	;
	goto L87
L95:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	if v246 != 0 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v256 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16488, 4))) = int32(1)
	goto L97
L99:
	;
	v249 = F_sp_copy(m, v246, v214+int32(4120))
	mBase = m.M
	if v249 == int32(0) {
		goto L98
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v318 = int32(-1)
	goto L80
L102:
	;
	goto L101
L103:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v267 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L104:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 4, 4)))
	if v259 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v262 = F_sp_copy(m, v259, v214+int32(6180))
	mBase = m.M
	if v262 == int32(0) {
		goto L103
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v318 = int32(-1)
	goto L80
L108:
	;
	goto L107
L109:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v278 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L110:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	if v270 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v273 = F_sp_copy(m, v270, v214+int32(8240))
	mBase = m.M
	if v273 == int32(0) {
		goto L109
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v318 = int32(-1)
	goto L80
L114:
	;
	goto L113
L115:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v289 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L116:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
	if v281 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v284 = F_sp_copy(m, v281, v214+int32(10300))
	mBase = m.M
	if v284 == int32(0) {
		goto L115
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v318 = int32(-1)
	goto L80
L120:
	;
	goto L119
L121:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v300 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L122:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4)))
	if v292 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v295 = F_sp_copy(m, v292, v214+int32(12360))
	mBase = m.M
	if v295 == int32(0) {
		goto L121
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v318 = int32(-1)
	goto L80
L126:
	;
	goto L125
L127:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v312 = int32(1)
	v313 = v311 | v312
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v313)
	v318 = v312
	goto L80
L128:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4)))
	if v303 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v306 = F_sp_copy(m, v303, v214+int32(14420))
	mBase = m.M
	if v306 == int32(0) {
		goto L127
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v318 = int32(-1)
	goto L80
L132:
	;
	goto L131
L133:
	;
	if l1 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	goto L136
L135:
	;
	goto L136
L136:
	;
	v323 = int32(0)
	if l2 == v323 {
		v328 = v323
		goto L79
	} else {
		goto L137
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	v328 = v323
	goto L79
}
