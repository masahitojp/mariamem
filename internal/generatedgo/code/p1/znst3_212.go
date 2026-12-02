package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEED2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != 0 {
		v6 = v4
		for {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			if v6 == int32(0) {
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v12 == int32(0) {
				} else {
					v16 = F_malloc_usable_size(m, v6)
					mBase = m.M
					v19 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v16))
				}
			}
			F_dlfree(m, v6)
			mBase = m.M
			if v8 != 0 {
				v6 = v8
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	if v24 != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v24 == int32(0) {
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v31 == int32(0) {
			} else {
				v35 = F_malloc_usable_size(m, v24)
				mBase = m.M
				v38 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v35))
			}
		}
		F_dlfree(m, v24)
		mBase = m.M
	} else {
	}
	return
}
func F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int64
	_ = v113
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int64
	_ = v136
	var v138 float32
	_ = v138
	var v139 int32
	_ = v139
	var v142 float32
	_ = v142
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 float32
	_ = v181
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int64
	_ = v227
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	v5 = int32(0)
	v14 = m.G0
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v17 = int32(1540483477)
	v18 = base.I32_wrap_i64(v15) * v17
	v19 = int32(24)
	v32 = base.I32_wrap_i64(int64(base.Ui64(v15)>>(uint(int64(32))%64))) * v17
	v38 = ((int32(base.Ui32(v18)>>(uint(v19)%32))^v18)*v17^int32(-561034072))*v17 ^ (int32(base.Ui32(v32)>>(uint(v19)%32))^v32)*v17
	v43 = (int32(base.Ui32(v38)>>(uint(int32(13))%32)) ^ v38) * v17
	v46 = int32(base.Ui32(v43)>>(uint(int32(15))%32)) ^ v43
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v47 == v5 {
		v124 = v5
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v299)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v288
	return
L2:
	;
	v131 = F__Znwm(m, int32(16))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v51 = int32(1)
	v54 = base.I32_popcnt(v47)
	if base.Ui32(v54) <= base.Ui32(v51) {
		v59 = v46 & (v47 - v51)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v59<<(uint(int32(2))%32))), 0, 4)))
	if v63 == int32(0) {
		v124 = v59
		goto L2
	} else {
		goto L7
	}
L5:
	;
	if base.Ui32(v46) < base.Ui32(v47) {
		v59 = v46
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v58 = base.I32_rem_u_s(v46, v47)
	v59 = v58
	goto L4
L7:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v66 == int32(0) {
		v124 = v59
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v54) < base.Ui32(int32(2)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v75 = v66
	goto L12
L10:
	;
	goto L11
L11:
	;
	v96 = v66
	goto L21
L12:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v46 != v86 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v124 = v59
	goto L2
L14:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v93 != 0 {
		v75 = v93
		goto L12
	} else {
		goto L20
	}
L15:
	;
	if v86&(v47-int32(1)) != v59 {
		v124 = v59
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 8)))
	if v90 != v15 {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	v288 = v75
	v299 = int32(0)
	goto L1
L20:
	;
	goto L13
L21:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v46 != v107 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v124 = v59
	goto L2
L23:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if v116 != 0 {
		v96 = v116
		goto L21
	} else {
		goto L32
	}
L24:
	;
	if base.Ui32(v47) <= base.Ui32(v107) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 8)))
	if v113 != v15 {
		goto L23
	} else {
		goto L31
	}
L27:
	;
	v110 = base.I32_rem_u_s(v107, v47)
	v111 = v110
	goto L29
L28:
	;
	v111 = v107
	goto L29
L29:
	;
	if v111 != v59 {
		v124 = v59
		goto L2
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v288 = v96
	v299 = int32(0)
	goto L1
L32:
	;
	goto L22
L33:
	;
	return
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(0)
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8))) = v136
	v138 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v142 = base.F32_convert_i32_u(v139 + int32(1))
	if v47 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v248 = v245 + v244<<(uint(int32(2))%32)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v249 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L36:
	;
	if base.F32_lt(base.F32_mul(v138, base.F32_convert_i32_u(v47)), v142) == int32(0) {
		v242 = v47
		v244 = v124
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L41
L39:
	;
	goto L38
L40:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v234 = v232 - int32(1)
	if v232&v234 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L41:
	;
	v149 = int32(1)
	v159 = base.B2i32(v47&(v47-v149) != int32(0)) | base.B2i32(base.Ui32(v47) < base.Ui32(int32(3))) | v47<<(uint(v149)%32)
	v162 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(v142, v138)))
	if base.Ui32(v162) < base.Ui32(v159) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L40
L43:
	;
	v213 = int32(m.ExcTag)
	v214 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	if v131 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L44:
	;
	if base.Ui32(v176) <= base.Ui32(v175) {
		goto L53
	} else {
		goto L54
	}
L45:
	;
	v164 = v159
	goto L47
L46:
	;
	v164 = v162
	goto L47
L47:
	;
	if v164 == int32(1) {
		v175 = v47
		v176 = int32(2)
		goto L44
	} else {
		goto L48
	}
L48:
	;
	if v164&(v164-int32(1)) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v175 = v47
	v176 = v164
	goto L44
L50:
	;
	goto L51
L51:
	;
	v172 = F__ZNSt3__212__next_primeEm(m, v164)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v175 = v174
	v176 = v172
	goto L44
L53:
	;
	if base.Ui32(v175) <= base.Ui32(v176) {
		goto L40
	} else {
		goto L56
	}
L54:
	;
	v207 = v176
	goto L55
L55:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m, l1, v207)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L43
	} else {
		goto L69
	}
L56:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v181 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v184 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(v179), v181)))
	if base.Ui32(v175) < base.Ui32(int32(3)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if base.Ui32(v202) < base.Ui32(v176) {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v200 = F__ZNSt3__212__next_primeEm(m, v184)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L43
	} else {
		goto L64
	}
L59:
	;
	if base.Ui32(int32(1)) < base.Ui32(base.I32_popcnt(v175)) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v190 = int32(1)
	if base.Ui32(v184) < base.Ui32(int32(2)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v199 = v184
	goto L63
L62:
	;
	v199 = v190 << (uint(int32(32)-base.I32_clz(v184-v190)) % 32)
	goto L63
L63:
	;
	v202 = v199
	goto L57
L64:
	;
	v202 = v200
	goto L57
L65:
	;
	v204 = v176
	goto L67
L66:
	;
	v204 = v202
	goto L67
L67:
	;
	if base.Ui32(v175) <= base.Ui32(v204) {
		goto L40
	} else {
		goto L68
	}
L68:
	;
	v207 = v204
	goto L55
L69:
	;
	goto L42
L70:
	;
	{
		m.ExcTag = uint32(v213)
		m.ExcVals[0] = uint64(v214)
		m.ExcPending = 1
	}
	goto L33
L71:
	;
	F_dlfree(m, v131)
	mBase = m.M
	goto L70
L72:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v220 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v224 = F_malloc_usable_size(m, v131)
	mBase = m.M
	v227 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v224))
	goto L71
L74:
	;
	v242 = v232
	v244 = v46 & v234
	goto L35
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v46) < base.Ui32(v232) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v242 = v232
	v244 = v46
	goto L35
L78:
	;
	goto L79
L79:
	;
	v240 = base.I32_rem_u_s(v46, v232)
	v242 = v232
	v244 = v240
	goto L35
L80:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v282 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v281 + v282
	v288 = v131
	v299 = v282
	goto L1
L81:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = l1 + int32(8)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v258 == int32(0) {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v131
	goto L80
L84:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4)))
	v263 = v242 - int32(1)
	if v242&v263 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v270<<(uint(int32(2))%32))), 0, 4))) = v131
	goto L80
L86:
	;
	v270 = v261 & v263
	goto L85
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v261) < base.Ui32(v242) {
		v270 = v261
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v269 = base.I32_rem_u_s(v261, v242)
	v270 = v269
	goto L85
}
