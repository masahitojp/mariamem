package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_check_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v252 int32
	_ = v252
	var v280 int32
	_ = v280
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v7 + int32(160)
	return v320
L2:
	;
	v320 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v12 = int32(-134)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v13&int32(2) == int32(0) {
		v320 = v12
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v13&int32(1) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v23 = m.G0
	v25 = v23 - int32(288)
	m.G0 = v25
	v27 = int32(-173)
	if l0 == int32(0) {
		v83 = v27
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v114 = v12
	v115 = v13
	goto L8
L8:
	;
	if v115&int32(1) != 0 {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	if v83 != 0 {
		v320 = v83
		goto L1
	} else {
		goto L20
	}
L10:
	;
	m.G0 = v25 + int32(288)
	goto L9
L11:
	;
	if v7 == int32(0) {
		v83 = v27
		goto L10
	} else {
		goto L12
	}
L12:
	;
	goto L13
L13:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v35&int32(1) == int32(0) {
		v83 = int32(-216)
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 4)))
	v46 = F_wc_InitSha512_ex(m, v25-int32(-64), v44, int32(-2))
	mBase = m.M
	if v46 != 0 {
		v83 = v46
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v49 = int32(32)
	v52 = F_wc_Sha512Update(m, v25-int32(-64), l0+v49, v49)
	mBase = m.M
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	F_wc_Sha512Free(m, v25-int32(-64))
	mBase = m.M
	v83 = v52
	goto L10
L17:
	;
	goto L18
L18:
	;
	v57 = v25 - int32(-64)
	v58 = F_wc_Sha512Final(m, v57, v25)
	mBase = m.M
	F_wc_Sha512Free(m, v57)
	mBase = m.M
	if v58 != 0 {
		v83 = v58
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v64 = v62 & int32(248)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v64)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 31, 1))))
	v70 = v66&int32(63) | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 31, 1))) = uint8(v70)
	v73 = v25 - int32(-64)
	F_ge_scalarmult_base(m, v73, v25)
	mBase = m.M
	F_ge_tobytes(m, v7, v73)
	mBase = m.M
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	v80 = v78 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v80)
	v83 = int32(0)
	goto L10
L20:
	;
	v87 = int32(-134)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v91 = int32(16)
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v91)), 0, 8)))
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v91)), 0, 8)))
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v102 = int32(24)
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v102)), 0, 8)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 8)))
	if v88^v89|(v93^v96)|(v99^v100|(v104^v107)) != int64(0) {
		v320 = v87
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	v114 = v87
	v115 = v113
	goto L8
L22:
	;
	v320 = int32(0)
	goto L1
L23:
	;
	goto L24
L24:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))))
	v120 = int32(127)
	if v119&v120 != v120 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v222 = m.G0
	v224 = v222 - int32(240)
	m.G0 = v224
	v227 = v7 + int32(40)
	F_fe_frombytes(m, v227, l0)
	mBase = m.M
	v230 = v7 + int32(80)
	F_fe_1(m, v230)
	mBase = m.M
	v233 = v224 + int32(192)
	F_fe_sq(m, v233, v227)
	mBase = m.M
	v236 = v224 + int32(144)
	F_fe_mul(m, v236, v233, int32(15955488))
	mBase = m.M
	F_fe_sub(m, v233, v233, v230)
	mBase = m.M
	F_fe_add(m, v236, v236, v230)
	mBase = m.M
	v252 = v224 + int32(96)
	F_fe_sq(m, v252, v236)
	mBase = m.M
	F_fe_mul(m, v252, v252, v236)
	mBase = m.M
	F_fe_sq(m, v7, v252)
	mBase = m.M
	F_fe_mul(m, v7, v7, v236)
	mBase = m.M
	F_fe_mul(m, v7, v7, v233)
	mBase = m.M
	F_fe_pow22523(m, v7, v7)
	mBase = m.M
	F_fe_mul(m, v7, v7, v252)
	mBase = m.M
	F_fe_mul(m, v7, v7, v233)
	mBase = m.M
	v280 = v224 + int32(48)
	F_fe_sq(m, v280, v7)
	mBase = m.M
	F_fe_mul(m, v280, v280, v236)
	mBase = m.M
	F_fe_sub(m, v224, v280, v233)
	mBase = m.M
	v294 = F_fe_isnonzero(m, v224)
	mBase = m.M
	if v294 != 0 {
		goto L60
	} else {
		goto L61
	}
L26:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))))
	if v124 != int32(255) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))))
	if v127 != int32(255) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v130 != int32(255) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	if v133 != int32(255) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))))
	if v136 != int32(255) {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v139 != int32(255) {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v142 != int32(255) {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v145 != int32(255) {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))))
	if v148 != int32(255) {
		goto L25
	} else {
		goto L35
	}
L35:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
	if v151 != int32(255) {
		goto L25
	} else {
		goto L36
	}
L36:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v154 != int32(255) {
		goto L25
	} else {
		goto L37
	}
L37:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	if v157 != int32(255) {
		goto L25
	} else {
		goto L38
	}
L38:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	if v160 != int32(255) {
		goto L25
	} else {
		goto L39
	}
L39:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	if v163 != int32(255) {
		goto L25
	} else {
		goto L40
	}
L40:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v166 != int32(255) {
		goto L25
	} else {
		goto L41
	}
L41:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
	if v169 != int32(255) {
		goto L25
	} else {
		goto L42
	}
L42:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v172 != int32(255) {
		goto L25
	} else {
		goto L43
	}
L43:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	if v175 != int32(255) {
		goto L25
	} else {
		goto L44
	}
L44:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v178 != int32(255) {
		goto L25
	} else {
		goto L45
	}
L45:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v181 != int32(255) {
		goto L25
	} else {
		goto L46
	}
L46:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	if v184 != int32(255) {
		goto L25
	} else {
		goto L47
	}
L47:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
	if v187 != int32(255) {
		goto L25
	} else {
		goto L48
	}
L48:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v190 != int32(255) {
		goto L25
	} else {
		goto L49
	}
L49:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))))
	if v193 != int32(255) {
		goto L25
	} else {
		goto L50
	}
L50:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v196 != int32(255) {
		goto L25
	} else {
		goto L51
	}
L51:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v199 != int32(255) {
		goto L25
	} else {
		goto L52
	}
L52:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v202 != int32(255) {
		goto L25
	} else {
		goto L53
	}
L53:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v205 != int32(255) {
		goto L25
	} else {
		goto L54
	}
L54:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v208 != int32(255) {
		goto L25
	} else {
		goto L55
	}
L55:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v211 != int32(255) {
		goto L25
	} else {
		goto L56
	}
L56:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32(int32(236)) < base.Ui32(v214) {
		v320 = v114
		goto L1
	} else {
		goto L57
	}
L57:
	;
	goto L25
L58:
	;
	if v315 != 0 {
		goto L67
	} else {
		goto L68
	}
L59:
	;
	m.G0 = v224 + int32(240)
	goto L58
L60:
	;
	F_fe_add(m, v224, v224+int32(48), v224+int32(192))
	mBase = m.M
	v301 = F_fe_isnonzero(m, v224)
	mBase = m.M
	if v301 != 0 {
		v315 = int32(-1)
		goto L59
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v305 = F_fe_isnegative(m, v7)
	mBase = m.M
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))))
	if v305 == int32(base.Ui32(v306)>>(uint(int32(7))%32)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	F_fe_mul(m, v7, v7, int32(15955536))
	mBase = m.M
	goto L62
L64:
	;
	F_fe_neg(m, v7, v7)
	mBase = m.M
	goto L66
L65:
	;
	goto L66
L66:
	;
	F_fe_mul(m, v7+int32(120), v7, v227)
	mBase = m.M
	v315 = int32(0)
	goto L59
L67:
	;
	v319 = int32(-134)
	goto L69
L68:
	;
	v319 = int32(0)
	goto L69
L69:
	;
	v320 = v319
	goto L1
}
func F_wc_ed25519_export_public(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v36 int32
	_ = v36
	v5 = int32(-173)
	if l0 == int32(0) {
		v36 = v5
		return v36
	} else {
		if l1 == int32(0) {
			v36 = v5
			return v36
		} else {
			if l2 == int32(0) {
				v36 = v5
				return v36
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if base.Ui32(v12) <= base.Ui32(int32(31)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
					return int32(-132)
				} else {
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
					if v20&int32(2) == int32(0) {
						v36 = int32(-134)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
						v27 = int32(16)
						v31 = int32(0)
						base.Simd_p_fx42(m, l0, l1)
						v36 = v31
					}
					return v36
				}
			}
		}
	}
}
func F_wc_ed25519_free(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	if l0 != 0 {
		v4 = base.AtomicFence(m)
		v6 = l0 & int32(3)
		if v6 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(104))
		} else {
			v13 = int32(4) - v6
			if v13 != 0 {
				base.MemoryFill(m, l0, int32(0), v13)
			} else {
			}
			v16 = l0 + v13
			v17 = int32(0)
			base.MemoryFill(m, v16, v17, int32(100))
			if v6 == v17 {
			} else {
				if v6 == int32(0) {
				} else {
					base.MemoryFill(m, v16+int32(100), int32(0), v6)
				}
			}
		}
		v30 = base.AtomicFence(m)
	} else {
	}
	return
}
func F_wc_ed25519_import_public(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v37 int32
	_ = v37
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	v5 = int32(-173)
	if base.Ui32(l1) < base.Ui32(int32(32)) {
		v198 = v5
		return v198
	} else {
		if l0 == int32(0) {
			v198 = v5
			return v198
		} else {
			if l2 == int32(0) {
				v198 = v5
				return v198
			} else {
				v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				if l1 != int32(33) {
					if base.B2i32(v12&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(l1)) != 0 {
						v42 = l0 + int32(1)
						v44 = l0 + int32(33)
						v45 = int32(32)
						v46 = int32(0)
						v50 = m.G0
						v52 = v50 - int32(368)
						m.G0 = v52
						v58 = int32(16)
						v55, v55__h, v59, v59__h, v63, v63__h, v67, v67__h = base.Simd_p_fx49(m, v42, v46, v52, v45, v58, v44)
						v71 = v52 + int32(104)
						F_fe_frombytes(m, v71, v52+v45)
						mBase = m.M
						v76 = v52 + int32(144)
						F_fe_frombytes(m, v76, v52)
						mBase = m.M
						v79 = v52 + int32(184)
						F_fe_1(m, v79)
						mBase = m.M
						v82 = v52 + int32(320)
						F_fe_invert(m, v82, v79)
						mBase = m.M
						v85 = v52 + int32(272)
						F_fe_mul(m, v85, v71, v82)
						mBase = m.M
						v92 = v52 + int32(224)
						F_fe_mul(m, v92, v76, v82)
						mBase = m.M
						F_fe_tobytes(m, v52-int32(-64), v92)
						mBase = m.M
						v103 = F_fe_isnegative(m, v85)
						mBase = m.M
						v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 95, 1))))
						v107 = v103<<(uint(int32(7))%32) ^ v106
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 95, 1))) = uint8(v107)
						v121 = l2 + v45 - int32(16)
						v122 = v52 - int32(-64)
						v126 = int32(32)
						for {
							v128 = int32(0)
							v129, v129__h, v131, v131__h = base.Simd_p_fx50(m, v122, v128, v121, 0x0, 0x0)
							v134 = int32(16)
							v139 = v126 - v134
							if v139 != 0 {
								v121 = v121 - v134
								v122 = v122 + v134
								v126 = v139
								continue
							} else {
								break
							}
							break
						}
						m.G0 = v52 + int32(368)
						v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
						v186 = v184 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v186)
						v188 = F_wc_ed25519_check_key(m, l2)
						mBase = m.M
						if v188 != 0 {
							v192 = v188
							v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v195 = v193 & int32(253)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
							v198 = v192
							return v198
						} else {
							return int32(0)
						}
					} else {
						if l1 != int32(32) {
							v192 = int32(-173)
							v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v195 = v193 & int32(253)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
							v198 = v192
							return v198
						} else {
							v31 = l0
							v33 = int32(16)
							v37 = int32(0)
							v34, v34__h, v38, v38__h = base.Simd_p_fx51(m, v31, v33, l2, v37)
							v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v186 = v184 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v186)
							v188 = F_wc_ed25519_check_key(m, l2)
							mBase = m.M
							if v188 != 0 {
								v192 = v188
								v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v195 = v193 & int32(253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
								v198 = v192
								return v198
							} else {
								return int32(0)
							}
						}
					}
				} else {
					if v12&int32(255) != int32(64) {
						if base.B2i32(v12&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(l1)) != 0 {
							v42 = l0 + int32(1)
							v44 = l0 + int32(33)
							v45 = int32(32)
							v46 = int32(0)
							v50 = m.G0
							v52 = v50 - int32(368)
							m.G0 = v52
							v58 = int32(16)
							v55, v55__h, v59, v59__h, v63, v63__h, v67, v67__h = base.Simd_p_fx49(m, v42, v46, v52, v45, v58, v44)
							v71 = v52 + int32(104)
							F_fe_frombytes(m, v71, v52+v45)
							mBase = m.M
							v76 = v52 + int32(144)
							F_fe_frombytes(m, v76, v52)
							mBase = m.M
							v79 = v52 + int32(184)
							F_fe_1(m, v79)
							mBase = m.M
							v82 = v52 + int32(320)
							F_fe_invert(m, v82, v79)
							mBase = m.M
							v85 = v52 + int32(272)
							F_fe_mul(m, v85, v71, v82)
							mBase = m.M
							v92 = v52 + int32(224)
							F_fe_mul(m, v92, v76, v82)
							mBase = m.M
							F_fe_tobytes(m, v52-int32(-64), v92)
							mBase = m.M
							v103 = F_fe_isnegative(m, v85)
							mBase = m.M
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 95, 1))))
							v107 = v103<<(uint(int32(7))%32) ^ v106
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 95, 1))) = uint8(v107)
							v121 = l2 + v45 - int32(16)
							v122 = v52 - int32(-64)
							v126 = int32(32)
							for {
								v128 = int32(0)
								v129, v129__h, v131, v131__h = base.Simd_p_fx50(m, v122, v128, v121, 0x0, 0x0)
								v134 = int32(16)
								v139 = v126 - v134
								if v139 != 0 {
									v121 = v121 - v134
									v122 = v122 + v134
									v126 = v139
									continue
								} else {
									break
								}
								break
							}
							m.G0 = v52 + int32(368)
							v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v186 = v184 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v186)
							v188 = F_wc_ed25519_check_key(m, l2)
							mBase = m.M
							if v188 != 0 {
								v192 = v188
								v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v195 = v193 & int32(253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
								v198 = v192
								return v198
							} else {
								return int32(0)
							}
						} else {
							if l1 != int32(32) {
								v192 = int32(-173)
								v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v195 = v193 & int32(253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
								v198 = v192
								return v198
							} else {
								v31 = l0
								v33 = int32(16)
								v37 = int32(0)
								v34, v34__h, v38, v38__h = base.Simd_p_fx51(m, v31, v33, l2, v37)
								v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v186 = v184 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v186)
								v188 = F_wc_ed25519_check_key(m, l2)
								mBase = m.M
								if v188 != 0 {
									v192 = v188
									v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
									v195 = v193 & int32(253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
									v198 = v192
									return v198
								} else {
									return int32(0)
								}
							}
						}
					} else {
						v31 = l0 + int32(1)
						v33 = int32(16)
						v37 = int32(0)
						v34, v34__h, v38, v38__h = base.Simd_p_fx51(m, v31, v33, l2, v37)
						v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
						v186 = v184 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v186)
						v188 = F_wc_ed25519_check_key(m, l2)
						mBase = m.M
						if v188 != 0 {
							v192 = v188
							v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v195 = v193 & int32(253)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
							v198 = v192
							return v198
						} else {
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F_wc_ed25519_verify_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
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
	var v124 int32
	_ = v124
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
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v243 int32
	_ = v243
	var v271 int32
	_ = v271
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320, v320__h uint64
	_, _ = v320, v320__h
	var v323 int32
	_ = v323
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v327 int32
	_ = v327
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v331 int32
	_ = v331
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v335, v335__h uint64
	_, _ = v335, v335__h
	var v338, v338__h uint64
	_, _ = v338, v338__h
	var v341, v341__h uint64
	_, _ = v341, v341__h
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v350, v350__h uint64
	_, _ = v350, v350__h
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v566 int32
	_ = v566
	var v572 int32
	_ = v572
	v7 = l6
	v9 = l8
	v12 = m.G0
	v14 = v12 - int32(608)
	m.G0 = v14
	v16 = int32(-173)
	if l0 == int32(0) {
		v572 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(608)
	return v572
L2:
	;
	if l2 == int32(0) {
		v572 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l4 == int32(0) {
		v572 = v16
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l5 == int32(0) {
		v572 = v16
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v9 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v26 = l7
	goto L8
L7:
	;
	v26 = int32(1)
	goto L8
L8:
	;
	if v26 == int32(0) {
		v572 = v16
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if l3 != int32(64) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if v7 == int32(1) {
		v572 = int32(-279)
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(100))), 0, 4)))
	if v14 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L12
L14:
	;
	if v64 < int32(0) {
		v572 = v64
		goto L1
	} else {
		goto L18
	}
L15:
	;
	v64 = int32(-173)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v44 = int32(0)
	base.MemoryFill(m, v14-int32(-64), v44, int32(160))
	v47, v47__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
	base.Simd_p_v128_store(m, v14, int32(48), v47, v47__h)
	v50, v50__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
	base.Simd_p_v128_store(m, v14, int32(32), v50, v50__h)
	v53, v53__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
	base.Simd_p_v128_store(m, v14, int32(16), v53, v53__h)
	v56, v56__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
	base.Simd_p_v128_store(m, v14, v44, v56, v56__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4))) = v37
	v60, v60__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(200), v60, v60__h)
	v64 = v44
	goto L14
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 1))) = uint8(v7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 232, 1))) = uint8(v9)
	v69 = int32(-173)
	if l1 != int32(64) {
		v537 = v69
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v14 != 0 {
		goto L104
	} else {
		goto L105
	}
L20:
	;
	v72 = int32(0)
	if base.B2i32(v9 == v72)|base.B2i32(l7 != v72) == v72 {
		v537 = v69
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 63, 1))))
	if base.Ui32(int32(31)) < base.Ui32(v79) {
		v537 = v69
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v7) <= base.Ui32(int32(1)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v86 = F_wc_Sha512Update(m, v14, int32(15954480), int32(32))
	mBase = m.M
	if v86 != 0 {
		v537 = v86
		goto L19
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v102 = F_wc_Sha512Update(m, v14, l0, int32(32))
	mBase = m.M
	if v102 != 0 {
		v537 = v102
		goto L19
	} else {
		goto L32
	}
L26:
	;
	v90 = F_wc_Sha512Update(m, v14, v14+int32(352), int32(1))
	mBase = m.M
	if v90 != 0 {
		v537 = v90
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v94 = F_wc_Sha512Update(m, v14, v14+int32(232), int32(1))
	mBase = m.M
	if l7 == int32(0) {
		v99 = v94
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if v99 != 0 {
		v537 = v99
		goto L19
	} else {
		goto L31
	}
L29:
	;
	if v94 != 0 {
		v99 = v94
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 232, 1))))
	v98 = F_wc_Sha512Update(m, v14, l7, v97)
	mBase = m.M
	v99 = v98
	goto L28
L31:
	;
	goto L25
L32:
	;
	v104 = F_wc_Sha512Update(m, v14, l5, int32(32))
	mBase = m.M
	if v104 != 0 {
		v537 = v104
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v105 = F_wc_Sha512Update(m, v14, l2, l3)
	mBase = m.M
	if v105 != 0 {
		v537 = v105
		goto L19
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v108 = int32(-173)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 63, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v109) {
		v537 = v108
		goto L19
	} else {
		goto L35
	}
L35:
	;
	if v109 != int32(16) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v209 = v14 + int32(352)
	v213 = m.G0
	v215 = v213 - int32(240)
	m.G0 = v215
	v218 = v14 + int32(392)
	F_fe_frombytes(m, v218, l5)
	mBase = m.M
	v221 = v14 + int32(432)
	F_fe_1(m, v221)
	mBase = m.M
	v224 = v215 + int32(192)
	F_fe_sq(m, v224, v218)
	mBase = m.M
	v227 = v215 + int32(144)
	F_fe_mul(m, v227, v224, int32(15955488))
	mBase = m.M
	F_fe_sub(m, v224, v224, v221)
	mBase = m.M
	F_fe_add(m, v227, v227, v221)
	mBase = m.M
	v243 = v215 + int32(96)
	F_fe_sq(m, v243, v227)
	mBase = m.M
	F_fe_mul(m, v243, v243, v227)
	mBase = m.M
	F_fe_sq(m, v209, v243)
	mBase = m.M
	F_fe_mul(m, v209, v209, v227)
	mBase = m.M
	F_fe_mul(m, v209, v209, v224)
	mBase = m.M
	F_fe_pow22523(m, v209, v209)
	mBase = m.M
	F_fe_mul(m, v209, v209, v243)
	mBase = m.M
	F_fe_mul(m, v209, v209, v224)
	mBase = m.M
	v271 = v215 + int32(48)
	F_fe_sq(m, v271, v209)
	mBase = m.M
	F_fe_mul(m, v271, v271, v227)
	mBase = m.M
	F_fe_sub(m, v215, v271, v224)
	mBase = m.M
	v285 = F_fe_isnonzero(m, v215)
	mBase = m.M
	if v285 != 0 {
		goto L86
	} else {
		goto L87
	}
L37:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 62, 1))))
	if v114 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L38
	}
L38:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 61, 1))))
	if v115 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L39
	}
L39:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))))
	if v116 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L40
	}
L40:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))))
	if v117 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L41
	}
L41:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 58, 1))))
	if v118 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L42
	}
L42:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
	if v119 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L43
	}
L43:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v120 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L44
	}
L44:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 55, 1))))
	if v121 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L45
	}
L45:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 1))))
	if v122 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L46
	}
L46:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
	if v123 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L47
	}
L47:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v124 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L48
	}
L48:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 51, 1))))
	if v125 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L49
	}
L49:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 50, 1))))
	if v126 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L50
	}
L50:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v127 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L51
	}
L51:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v128 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L52
	}
L52:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
	if base.Ui32(int32(20)) < base.Ui32(v129) {
		v537 = v108
		goto L19
	} else {
		goto L53
	}
L53:
	;
	if v129 != int32(20) {
		goto L36
	} else {
		goto L54
	}
L54:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 46, 1))))
	if base.Ui32(int32(222)) < base.Ui32(v134) {
		v537 = v108
		goto L19
	} else {
		goto L55
	}
L55:
	;
	if v134 != int32(222) {
		goto L36
	} else {
		goto L56
	}
L56:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
	if base.Ui32(int32(249)) < base.Ui32(v139) {
		v537 = v108
		goto L19
	} else {
		goto L57
	}
L57:
	;
	if v139 != int32(249) {
		goto L36
	} else {
		goto L58
	}
L58:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	if base.Ui32(int32(222)) < base.Ui32(v144) {
		v537 = v108
		goto L19
	} else {
		goto L59
	}
L59:
	;
	if v144 != int32(222) {
		goto L36
	} else {
		goto L60
	}
L60:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if base.Ui32(int32(162)) < base.Ui32(v149) {
		v537 = v108
		goto L19
	} else {
		goto L61
	}
L61:
	;
	if v149 != int32(162) {
		goto L36
	} else {
		goto L62
	}
L62:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	if base.Ui32(int32(247)) < base.Ui32(v154) {
		v537 = v108
		goto L19
	} else {
		goto L63
	}
L63:
	;
	if v154 != int32(247) {
		goto L36
	} else {
		goto L64
	}
L64:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	if base.Ui32(int32(156)) < base.Ui32(v159) {
		v537 = v108
		goto L19
	} else {
		goto L65
	}
L65:
	;
	if v159 != int32(156) {
		goto L36
	} else {
		goto L66
	}
L66:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if base.Ui32(int32(214)) < base.Ui32(v164) {
		v537 = v108
		goto L19
	} else {
		goto L67
	}
L67:
	;
	if v164 != int32(214) {
		goto L36
	} else {
		goto L68
	}
L68:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if base.Ui32(int32(88)) < base.Ui32(v169) {
		v537 = v108
		goto L19
	} else {
		goto L69
	}
L69:
	;
	if v169 != int32(88) {
		goto L36
	} else {
		goto L70
	}
L70:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))))
	if base.Ui32(int32(18)) < base.Ui32(v174) {
		v537 = v108
		goto L19
	} else {
		goto L71
	}
L71:
	;
	if v174 != int32(18) {
		goto L36
	} else {
		goto L72
	}
L72:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if base.Ui32(int32(99)) < base.Ui32(v179) {
		v537 = v108
		goto L19
	} else {
		goto L73
	}
L73:
	;
	if v179 != int32(99) {
		goto L36
	} else {
		goto L74
	}
L74:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if base.Ui32(int32(26)) < base.Ui32(v184) {
		v537 = v108
		goto L19
	} else {
		goto L75
	}
L75:
	;
	if v184 != int32(26) {
		goto L36
	} else {
		goto L76
	}
L76:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
	if base.Ui32(int32(92)) < base.Ui32(v189) {
		v537 = v108
		goto L19
	} else {
		goto L77
	}
L77:
	;
	if v189 != int32(92) {
		goto L36
	} else {
		goto L78
	}
L78:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))))
	if base.Ui32(int32(245)) < base.Ui32(v194) {
		v537 = v108
		goto L19
	} else {
		goto L79
	}
L79:
	;
	if v194 != int32(245) {
		goto L36
	} else {
		goto L80
	}
L80:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 1))))
	if base.Ui32(int32(211)) < base.Ui32(v199) {
		v537 = v108
		goto L19
	} else {
		goto L81
	}
L81:
	;
	if v199 != int32(211) {
		goto L36
	} else {
		goto L82
	}
L82:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if base.Ui32(int32(236)) < base.Ui32(v204) {
		v537 = v108
		goto L19
	} else {
		goto L83
	}
L83:
	;
	goto L36
L84:
	;
	if v306 != 0 {
		v537 = v108
		goto L19
	} else {
		goto L93
	}
L85:
	;
	m.G0 = v215 + int32(240)
	goto L84
L86:
	;
	F_fe_add(m, v215, v215+int32(48), v215+int32(192))
	mBase = m.M
	v292 = F_fe_isnonzero(m, v215)
	mBase = m.M
	if v292 != 0 {
		v306 = int32(-1)
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v296 = F_fe_isnegative(m, v209)
	mBase = m.M
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 31, 1))))
	if v296 == int32(base.Ui32(v297)>>(uint(int32(7))%32)) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	F_fe_mul(m, v209, v209, int32(15955536))
	mBase = m.M
	goto L88
L90:
	;
	F_fe_neg(m, v209, v209)
	mBase = m.M
	goto L92
L91:
	;
	goto L92
L92:
	;
	F_fe_mul(m, v14+int32(472), v209, v218)
	mBase = m.M
	v306 = int32(0)
	goto L85
L93:
	;
	v311 = v14 + int32(512)
	v313 = int32(-173)
	if v14 == int32(0) {
		v353 = v313
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v353 != 0 {
		v537 = v353
		goto L19
	} else {
		goto L99
	}
L95:
	;
	goto L94
L96:
	;
	if v311 == int32(0) {
		v353 = v313
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v318 = F_Sha512Final(m, v14)
	mBase = m.M
	if v318 != 0 {
		v353 = v318
		goto L95
	} else {
		goto L98
	}
L98:
	;
	v319 = int32(48)
	v323 = int32(32)
	v327 = int32(16)
	v331 = int32(0)
	v335, v335__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
	v338, v338__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
	v341, v341__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
	v344, v344__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
	base.Simd_p_fx122(m, v14, v311, v335, v335__h, v338, v338__h, v341, v341__h, v344, v344__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4))) = v331
	v350, v350__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(200), v350, v350__h)
	v353 = v331
	goto L95
L99:
	;
	v355 = v14 + int32(512)
	F_sc_reduce(m, v355)
	mBase = m.M
	v365 = F_ge_double_scalarmult_vartime(m, v14+int32(232), v355, v14+int32(352), l0+int32(32))
	mBase = m.M
	if v365 != 0 {
		v537 = v365
		goto L19
	} else {
		goto L100
	}
L100:
	;
	v367 = v14 + int32(576)
	v371 = m.G0
	v372 = int32(144)
	v373 = v371 - v372
	m.G0 = v373
	v376 = v373 + int32(96)
	F_fe_invert(m, v376, v14+int32(312))
	mBase = m.M
	v381 = v373 + int32(48)
	F_fe_mul(m, v381, v14+int32(232), v376)
	mBase = m.M
	F_fe_mul(m, v373, v14+int32(272), v376)
	mBase = m.M
	F_fe_tobytes(m, v367, v373)
	mBase = m.M
	v393 = F_fe_isnegative(m, v381)
	mBase = m.M
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 31, 1))))
	v397 = v393<<(uint(int32(7))%32) ^ v396
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 31, 1))) = uint8(v397)
	m.G0 = v373 + v372
	goto L101
L101:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v405 = v14 + int32(576)
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 1, 1))))
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 2, 1))))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 3, 1))))
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 4, 1))))
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 5, 1))))
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 6, 1))))
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))))
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 7, 1))))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 8, 1))))
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 9, 1))))
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 10, 1))))
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 11, 1))))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 12, 1))))
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 13, 1))))
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 14, 1))))
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 15, 1))))
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 16, 1))))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 17, 1))))
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 18, 1))))
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 19, 1))))
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 20, 1))))
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 21, 1))))
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))))
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 22, 1))))
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 23, 1))))
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 24, 1))))
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 25, 1))))
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))))
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 26, 1))))
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 27, 1))))
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 28, 1))))
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))))
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 29, 1))))
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))))
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 30, 1))))
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))))
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 31, 1))))
	if v403^v406|(v408^v409)|(v412^v413)|(v416^v417)|(v420^v421)|(v424^v425)|(v428^v429)|(v432^v433)|(v436^v437)|(v440^v441)|(v444^v445)|(v448^v449)|(v452^v453)|(v456^v457)|(v460^v461)|(v464^v465)|(v468^v469)|(v472^v473)|(v476^v477)|(v480^v481)|(v484^v485)|(v488^v489)|(v492^v493)|(v496^v497)|(v500^v501)|(v504^v505)|(v508^v509)|(v512^v513)|(v516^v517)|(v520^v521)|(v524^v525)|(v528^v529) != 0 {
		v537 = int32(-229)
		goto L19
	} else {
		goto L102
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	v537 = int32(0)
	goto L19
L103:
	;
	v572 = v537
	goto L1
L104:
	;
	v540 = base.AtomicFence(m)
	v542 = v14 & int32(3)
	if v542 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	goto L106
L106:
	;
	goto L103
L107:
	;
	v566 = base.AtomicFence(m)
	goto L106
L108:
	;
	base.MemoryFill(m, v14, int32(0), int32(224))
	goto L107
L109:
	;
	goto L110
L110:
	;
	v549 = int32(4) - v542
	if v549 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	base.MemoryFill(m, v14, int32(0), v549)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v552 = v14 + v549
	v553 = int32(0)
	base.MemoryFill(m, v552, v553, int32(220))
	if v542 == v553 {
		goto L107
	} else {
		goto L114
	}
L114:
	;
	if v542 == int32(0) {
		goto L107
	} else {
		goto L115
	}
L115:
	;
	base.MemoryFill(m, v552+int32(220), int32(0), v542)
	goto L107
}
