package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK16Type_handler_bit32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if v8 == int64(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = int32(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(1)
		v37 = int32(0)
		m.G0 = v6 + int32(16)
		return v37
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = int32(base.Ui32(base.I32_wrap_i64(v8)+int32(7)) >> (uint(int32(3)) % 32))
		if base.Ui64(v8) < base.Ui64(int64(65)) {
			v37 = int32(0)
			m.G0 = v6 + int32(16)
			return v37
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v25
			F_my_error(m, int32(1439), int32(0), v6)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v37 = int32(1)
				m.G0 = v6 + int32(16)
				return v37
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE16Item_literal_fbt12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(100))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			v44 = int32(60)
			v45, v45__h = base.Simd_p_v128_load(m, l0, v44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = int32(16928496)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16927624)
			base.Simd_p_v128_store(m, v9, v44, v45, v45__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v43)
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE21Item_param_val_nativeEP3THDP10Item_paramP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int64
	_ = v386
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = int64(158913789952)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v8 + int32(46)
	goto L2
L1:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 1))))
	if v409 == int32(1) {
		goto L94
	} else {
		goto L95
	}
L2:
	;
	v21 = F__ZNK10Item_param16can_return_valueEv(m, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v406 = v380
	goto L1
L4:
	;
	v385 = int32(m.ExcTag)
	v386 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 1))))
	if v389 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L5:
	;
	v23 = int32(1)
	if v21 == int32(0) {
		v406 = v23
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes(m, l2+int32(120), v8+int32(24), l2+int32(4))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v32 == int32(0) {
		v406 = v23
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 13, 1))))
	if v39&int32(32) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v380 = F__ZN13Binary_string4copyEPKcm(m, l3, v8+int32(7), int32(16))
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L4
	} else {
		goto L84
	}
L10:
	;
	v43 = v8 + int32(7)
	v45 = v8 + int32(96)
	v52 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v8+int32(84), int32(18522012), v45, int32(37), v38, v37, v36, v36)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v215 = v8 + int32(7)
	if base.Ui32(v36) < base.Ui32(int32(32)) {
		goto L51
	} else {
		goto L52
	}
L13:
	;
	if base.Ui32(v52) < base.Ui32(int32(32)) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 23, 1))) = uint8(v209)
	if v209 == int32(0) {
		goto L9
	} else {
		goto L48
	}
L15:
	;
	goto L14
L16:
	;
	v198, v198__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v43, int32(0), v198, v198__h)
	v209 = int32(1)
	goto L15
L17:
	;
	v60 = v45 + v52
	v62 = v45
	v64 = int32(0)
	goto L18
L18:
	;
	if base.Ui32(v60) <= base.Ui32(v62) {
		goto L16
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(v176) < base.Ui32(v60) {
		goto L16
	} else {
		goto L46
	}
L20:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if base.Ui32((v70-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v91 = int32(208)
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v93 = v62 + int32(1)
	if base.Ui32(v60) <= base.Ui32(v93) {
		v109 = v93
		goto L25
	} else {
		goto L26
	}
L22:
	;
	if base.Ui32((v70-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v91 = int32(169)
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(int32(5)) < base.Ui32((v70-int32(65))&int32(255)) {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v91 = int32(201)
	goto L21
L25:
	;
	if base.Ui32(v60) <= base.Ui32(v109) {
		goto L16
	} else {
		goto L31
	}
L26:
	;
	v96 = v93
	goto L27
L27:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v102 != int32(45) {
		v109 = v96
		goto L25
	} else {
		goto L29
	}
L28:
	;
	v109 = v60
	goto L25
L29:
	;
	v106 = v96 + int32(1)
	if v106 != v60 {
		v96 = v106
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if base.Ui32((v118-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v139 = int32(208)
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v144 = v139 + (v118 + (v70+v91)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v64)), 0, 1))) = uint8(v144)
	v147 = v109 + int32(1)
	if v64 != int32(15) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	if base.Ui32((v118-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v139 = int32(169)
		goto L32
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(int32(5)) < base.Ui32((v118-int32(65))&int32(255)) {
		goto L16
	} else {
		goto L35
	}
L35:
	;
	v139 = int32(201)
	goto L32
L36:
	;
	if base.Ui32(v60) <= base.Ui32(v147) {
		v165 = v147
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v176 = v147
	goto L38
L38:
	;
	goto L19
L39:
	;
	v172 = v64 + int32(1)
	if v172 != int32(16) {
		v62 = v165
		v64 = v172
		goto L18
	} else {
		goto L45
	}
L40:
	;
	v152 = v147
	goto L41
L41:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	if v158 != int32(45) {
		v165 = v152
		goto L39
	} else {
		goto L43
	}
L42:
	;
	v165 = v60
	goto L39
L43:
	;
	v162 = v152 + int32(1)
	if v162 != v60 {
		v152 = v162
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v176 = v165
	goto L38
L46:
	;
	v183 = int32(0)
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 1))))
	if base.Ui32(v184&(v183-v186)) < base.Ui32(int32(128)) {
		v209 = v183
		goto L15
	} else {
		goto L47
	}
L47:
	;
	goto L16
L48:
	;
	v406 = int32(1)
	goto L1
L49:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 23, 1))) = uint8(v371)
	if v371 == int32(0) {
		goto L9
	} else {
		goto L83
	}
L50:
	;
	goto L49
L51:
	;
	v360, v360__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v215, int32(0), v360, v360__h)
	v371 = int32(1)
	goto L50
L52:
	;
	v222 = v37 + v36
	v224 = v37
	v226 = int32(0)
	goto L53
L53:
	;
	if base.Ui32(v222) <= base.Ui32(v224) {
		goto L51
	} else {
		goto L55
	}
L54:
	;
	if base.Ui32(v338) < base.Ui32(v222) {
		goto L51
	} else {
		goto L81
	}
L55:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if base.Ui32((v232-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v253 = int32(208)
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v255 = v224 + int32(1)
	if base.Ui32(v222) <= base.Ui32(v255) {
		v271 = v255
		goto L60
	} else {
		goto L61
	}
L57:
	;
	if base.Ui32((v232-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v253 = int32(169)
		goto L56
	} else {
		goto L58
	}
L58:
	;
	if base.Ui32(int32(5)) < base.Ui32((v232-int32(65))&int32(255)) {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	v253 = int32(201)
	goto L56
L60:
	;
	if base.Ui32(v222) <= base.Ui32(v271) {
		goto L51
	} else {
		goto L66
	}
L61:
	;
	v258 = v255
	goto L62
L62:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if v264 != int32(45) {
		v271 = v258
		goto L60
	} else {
		goto L64
	}
L63:
	;
	v271 = v222
	goto L60
L64:
	;
	v268 = v258 + int32(1)
	if v268 != v222 {
		v258 = v268
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	if base.Ui32((v280-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v301 = int32(208)
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v306 = v301 + (v280 + (v232+v253)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v226)), 0, 1))) = uint8(v306)
	v309 = v271 + int32(1)
	if v226 != int32(15) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	if base.Ui32((v280-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v301 = int32(169)
		goto L67
	} else {
		goto L69
	}
L69:
	;
	if base.Ui32(int32(5)) < base.Ui32((v280-int32(65))&int32(255)) {
		goto L51
	} else {
		goto L70
	}
L70:
	;
	v301 = int32(201)
	goto L67
L71:
	;
	if base.Ui32(v222) <= base.Ui32(v309) {
		v327 = v309
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v338 = v309
	goto L73
L73:
	;
	goto L54
L74:
	;
	v334 = v226 + int32(1)
	if v334 != int32(16) {
		v224 = v327
		v226 = v334
		goto L53
	} else {
		goto L80
	}
L75:
	;
	v314 = v309
	goto L76
L76:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	if v320 != int32(45) {
		v327 = v314
		goto L74
	} else {
		goto L78
	}
L77:
	;
	v327 = v222
	goto L74
L78:
	;
	v324 = v314 + int32(1)
	if v324 != v222 {
		v314 = v324
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	v338 = v327
	goto L73
L81:
	;
	v345 = int32(0)
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 6, 1))))
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 1))))
	if base.Ui32(v346&(v345-v348)) < base.Ui32(int32(128)) {
		v371 = v345
		goto L50
	} else {
		goto L82
	}
L82:
	;
	goto L51
L83:
	;
	v406 = int32(1)
	goto L1
L84:
	;
	goto L3
L85:
	;
	v392 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 1))) = uint8(v392)
	goto L88
L86:
	;
	goto L87
L87:
	;
	{
		m.ExcTag = uint32(v385)
		m.ExcVals[0] = uint64(v386)
		m.ExcPending = 1
	}
	goto L92
L88:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	F_my_free(m, v394)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L89
L92:
	;
	return int32(0)
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	v412 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 1))) = uint8(v412)
	goto L97
L95:
	;
	goto L96
L96:
	;
	m.G0 = v8 + int32(144)
	return v406
L97:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	F_my_free(m, v414)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L92
	} else {
		goto L101
	}
L100:
	;
	goto L98
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE25Item_func_min_max_val_strEP17Item_func_min_maxP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v14 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v9+int32(15), l1, int32(1))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 31, 1))) = uint8(v14)
		v19 = int32(0)
		if v14 != 0 {
			v72 = v19
			m.G0 = v9 + int32(32)
			return v72
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
			v23 = l2 + int32(4)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v24) <= base.Ui32(int32(36)) {
				v28 = F__ZN13Binary_string10real_allocEm(m, v23, int32(37))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					if v28 != 0 {
						v72 = v19
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v33 = int32(0)
						v34 = v30
						v37 = int32(680)
						for {
							v39 = int32(15)
							v41 = v9 + v39 + v33
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v42)>>(uint(int32(4))%32)))), 9692560, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v45)
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
							v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47&v39+int32(9692560))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))) = uint8(v52)
							if v37&int32(1) != 0 {
								v56 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 1))) = uint8(v56)
								v62 = v34 + int32(3)
							} else {
								v62 = v34 + int32(2)
							}
							v63 = int32(1)
							v66 = v33 + v63
							if v66 != int32(16) {
								v33 = v66
								v34 = v62
								v37 = int32(base.Ui32(v37) >> (uint(v63) % 32))
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(36)
						v72 = l2
					}
					m.G0 = v9 + int32(32)
					return v72
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v33 = int32(0)
				v34 = v30
				v37 = int32(680)
				for {
					v39 = int32(15)
					v41 = v9 + v39 + v33
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v42)>>(uint(int32(4))%32)))), 9692560, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v45)
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
					v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47&v39+int32(9692560))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))) = uint8(v52)
					if v37&int32(1) != 0 {
						v56 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 1))) = uint8(v56)
						v62 = v34 + int32(3)
					} else {
						v62 = v34 + int32(2)
					}
					v63 = int32(1)
					v66 = v33 + v63
					if v66 != int32(16) {
						v33 = v66
						v34 = v62
						v37 = int32(base.Ui32(v37) >> (uint(v63) % 32))
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(36)
				v72 = l2
				m.G0 = v9 + int32(32)
				return v72
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v41 int64
	_ = v41
	var v76 int32
	_ = v76
	v9 = m.G0
	v11 = F_alloc_root(m, l2, int32(136))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
			if v23 != 0 {
				v28 = int32(1) << (uint(v25) % 32)
			} else {
				v28 = int32(0)
			}
			v30 = v28 & int32(255)
			v31 = int32(0)
			v32, v32__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v31
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16040584)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v41
			base.Simd_p_v128_store(m, v11, int32(40), v32, v32__h)
			base.Simd_p_v128_store(m, v11, int32(56), v32, v32__h)
			base.Simd_p_v128_store(m, v11, int32(72), v32, v32__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 103, 1))) = uint8(v31)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 102, 1))) = uint8(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = int32(36)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 89, 1))) = uint8(v31)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))) = uint8(v31)
			base.Simd_p_v128_store(m, v11, int32(116), v32, v32__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = base.B2i32(v23 == v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v31
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 2))) = uint16(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16926952)
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v76 | int32(160)
		} else {
		}
		return v11
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt11dtcollationEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	v4 = base.AtomicLoad32_8u(m, int32(27751096), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751084)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751096))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751084)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751088, 0, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751084, 0, 4))) = int32(18522012)
				F___cxa_guard_release(m, int32(27751096))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return int32(27751084)
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE10cmp_nativeERK6NativeS6_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v10 int64
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v10
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765840, 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765848, 0, 4)))
	v23 = F_memcmp(m, v15+v17, v17+v19, v22)
	mBase = m.M
	if v23 != 0 {
		v52 = v23
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765828, 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765836, 0, 4)))
		v30 = F_memcmp(m, v15+v25, v19+v25, v29)
		mBase = m.M
		if v30 != 0 {
			v52 = v30
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765816, 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765824, 0, 4)))
			v37 = F_memcmp(m, v15+v32, v19+v32, v36)
			mBase = m.M
			if v37 != 0 {
				v52 = v37
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765804, 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765812, 0, 4)))
				v44 = F_memcmp(m, v15+v39, v19+v39, v43)
				mBase = m.M
				if v44 != 0 {
					v52 = v44
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765792, 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765800, 0, 4)))
					v51 = F_memcmp(m, v15+v46, v19+v46, v50)
					mBase = m.M
					v52 = v51
				}
			}
		}
	}
	m.G0 = v6 + int32(16)
	return v52
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE13default_valueEv(m *base.Module, l0 int32) int32 {
	return int32(18765780)
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int64
	_ = v39
	var v74 int32
	_ = v74
	v7 = m.G0
	v9 = F_alloc_root(m, l1, int32(136))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
			if v21 != 0 {
				v26 = int32(1) << (uint(v23) % 32)
			} else {
				v26 = int32(0)
			}
			v28 = v26 & int32(255)
			v29 = int32(0)
			v30, v30__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16040584)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v39
			base.Simd_p_v128_store(m, v9, int32(40), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(56), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(72), v30, v30__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 103, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 102, 1))) = uint8(v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(36)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 89, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 1))) = uint8(v29)
			base.Simd_p_v128_store(m, v9, int32(116), v30, v30__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = base.B2i32(v21 == v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16936080)
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v74 | int32(160)
		} else {
		}
		return v9
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v35 int64
	_ = v35
	var v70 int32
	_ = v70
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(136))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = int32(0)
			v22 = int32(8953159)
			v23 = int32(1)
			v26, v26__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16040584)
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v35
			base.Simd_p_v128_store(m, v10, int32(40), v26, v26__h)
			base.Simd_p_v128_store(m, v10, int32(56), v26, v26__h)
			base.Simd_p_v128_store(m, v10, int32(72), v26, v26__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 103, 1))) = uint8(v20)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 102, 1))) = uint8(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = int32(36)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 89, 1))) = uint8(v20)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v20)
			base.Simd_p_v128_store(m, v10, int32(116), v26, v26__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16936080)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v70 | int32(160)
		} else {
		}
		return v10
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE28partition_field_append_valueEP6StringP4ItemPK15charset_info_st28partition_value_print_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = int64(429496729600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v10 + int32(54)
	v26 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v10+int32(15), l2, int32(1))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v147 = int32(m.ExcTag)
		v148 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
		if v151 == int32(1) {
			v154 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
			v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
			F_my_free(m, v156)
			mBase = m.M
			v158 = m.ExcPending
			if v158 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v166 = m.ExcPending
				if v166 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v147)
					m.ExcVals[0] = uint64(v148)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v147)
				m.ExcVals[0] = uint64(v148)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))) = uint8(v26)
		if v26 != 0 {
			v30 = int32(0)
			F_my_error(m, int32(1564), v30, v30)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v147 = int32(m.ExcTag)
				v148 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
				if v151 == int32(1) {
					v154 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
					F_my_free(m, v156)
					mBase = m.M
					v158 = m.ExcPending
					if v158 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v166 = m.ExcPending
						if v166 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v147)
							m.ExcVals[0] = uint64(v148)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v147)
						m.ExcVals[0] = uint64(v148)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v170 = int32(1)
				v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
				if v175 == int32(1) {
					v178 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
					F_my_free(m, v180)
					mBase = m.M
					v182 = m.ExcPending
					if v182 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v188 = m.ExcPending
						if v188 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(160)
						return v170
					}
				} else {
					m.G0 = v10 + int32(160)
					return v170
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(18522012)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
			if base.Ui32(int32(36)) < base.Ui32(v37) {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
				v53 = v50
				v54 = int32(0)
				v55 = int32(680)
				for {
					v58 = int32(15)
					v60 = v10 + v58 + v54
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v61)>>(uint(int32(4))%32)))), 9692560, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v64)
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66&v58+int32(9692560))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))) = uint8(v71)
					if v55&int32(1) != 0 {
						v75 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2, 1))) = uint8(v75)
						v81 = v53 + int32(3)
					} else {
						v81 = v53 + int32(2)
					}
					v82 = int32(1)
					v85 = v54 + v82
					if v85 != int32(16) {
						v53 = v81
						v54 = v85
						v55 = int32(base.Ui32(v55) >> (uint(v82) % 32))
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(36)
				v90 = int32(39)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v90)
				v92 = int32(1)
				v96 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), v92)
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					v147 = int32(m.ExcTag)
					v148 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
					if v151 == int32(1) {
						v154 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
						F_my_free(m, v156)
						mBase = m.M
						v158 = m.ExcPending
						if v158 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v166 = m.ExcPending
							if v166 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v147)
								m.ExcVals[0] = uint64(v148)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v147)
							m.ExcVals[0] = uint64(v148)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v96 != 0 {
						v170 = v92
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
						if v175 == int32(1) {
							v178 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
							F_my_free(m, v180)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v188 = m.ExcPending
								if v188 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(160)
								return v170
							}
						} else {
							m.G0 = v10 + int32(160)
							return v170
						}
					} else {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
						if v98 != 0 {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v101 = v100 + v98
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if base.Ui32(v102) <= base.Ui32(v101) {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								if base.Ui32(v104) <= base.Ui32(int32(4095)) {
									v110 = v104<<(uint(int32(1))%32) + int32(128)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v110
									v112 = v110
								} else {
									v112 = v104
								}
								v116 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v101+v112)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
									v147 = int32(m.ExcTag)
									v148 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
									if v151 == int32(1) {
										v154 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
										F_my_free(m, v156)
										mBase = m.M
										v158 = m.ExcPending
										if v158 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v147)
												m.ExcVals[0] = uint64(v148)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v147)
											m.ExcVals[0] = uint64(v148)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									if v116 != 0 {
										v170 = v92
										v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
										if v175 == int32(1) {
											v178 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
											F_my_free(m, v180)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v188 = m.ExcPending
												if v188 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v10 + int32(160)
												return v170
											}
										} else {
											m.G0 = v10 + int32(160)
											return v170
										}
									} else {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v121 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v101)), 0, 1))) = uint8(v121)
										if v98 != 0 {
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											base.MemoryCopy(m, v123+v124, v99, v98)
										} else {
										}
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 + v98
										v133 = int32(39)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v133)
										v138 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), int32(1))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											v147 = int32(m.ExcTag)
											v148 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
											if v151 == int32(1) {
												v154 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
												F_my_free(m, v156)
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v147)
														m.ExcVals[0] = uint64(v148)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v147)
													m.ExcVals[0] = uint64(v148)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											v170 = v138
											v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
											if v175 == int32(1) {
												v178 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
												F_my_free(m, v180)
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v188 = m.ExcPending
													if v188 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v10 + int32(160)
													return v170
												}
											} else {
												m.G0 = v10 + int32(160)
												return v170
											}
										}
									}
								}
							} else {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v121 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v101)), 0, 1))) = uint8(v121)
								if v98 != 0 {
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									base.MemoryCopy(m, v123+v124, v99, v98)
								} else {
								}
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 + v98
								v133 = int32(39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v133)
								v138 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), int32(1))
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									v147 = int32(m.ExcTag)
									v148 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
									if v151 == int32(1) {
										v154 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
										F_my_free(m, v156)
										mBase = m.M
										v158 = m.ExcPending
										if v158 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v147)
												m.ExcVals[0] = uint64(v148)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v147)
											m.ExcVals[0] = uint64(v148)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v170 = v138
									v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
									if v175 == int32(1) {
										v178 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
										F_my_free(m, v180)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v188 = m.ExcPending
											if v188 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v10 + int32(160)
											return v170
										}
									} else {
										m.G0 = v10 + int32(160)
										return v170
									}
								}
							}
						} else {
							v133 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v133)
							v138 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), int32(1))
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								v147 = int32(m.ExcTag)
								v148 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
								if v151 == int32(1) {
									v154 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
									F_my_free(m, v156)
									mBase = m.M
									v158 = m.ExcPending
									if v158 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v147)
											m.ExcVals[0] = uint64(v148)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v147)
										m.ExcVals[0] = uint64(v148)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v170 = v138
								v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
								if v175 == int32(1) {
									v178 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
									F_my_free(m, v180)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v188 = m.ExcPending
										if v188 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(160)
										return v170
									}
								} else {
									m.G0 = v10 + int32(160)
									return v170
								}
							}
						}
					}
				}
			} else {
				v43 = F__ZN13Binary_string10real_allocEm(m, v10+int32(36), int32(37))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					v147 = int32(m.ExcTag)
					v148 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
					if v151 == int32(1) {
						v154 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
						F_my_free(m, v156)
						mBase = m.M
						v158 = m.ExcPending
						if v158 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v166 = m.ExcPending
							if v166 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v147)
								m.ExcVals[0] = uint64(v148)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v147)
							m.ExcVals[0] = uint64(v148)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v43 == int32(0) {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
						v53 = v50
						v54 = int32(0)
						v55 = int32(680)
						for {
							v58 = int32(15)
							v60 = v10 + v58 + v54
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v61)>>(uint(int32(4))%32)))), 9692560, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v64)
							v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66&v58+int32(9692560))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))) = uint8(v71)
							if v55&int32(1) != 0 {
								v75 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2, 1))) = uint8(v75)
								v81 = v53 + int32(3)
							} else {
								v81 = v53 + int32(2)
							}
							v82 = int32(1)
							v85 = v54 + v82
							if v85 != int32(16) {
								v53 = v81
								v54 = v85
								v55 = int32(base.Ui32(v55) >> (uint(v82) % 32))
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(36)
						v90 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v90)
						v92 = int32(1)
						v96 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), v92)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							v147 = int32(m.ExcTag)
							v148 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
							if v151 == int32(1) {
								v154 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
								F_my_free(m, v156)
								mBase = m.M
								v158 = m.ExcPending
								if v158 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v166 = m.ExcPending
									if v166 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v147)
										m.ExcVals[0] = uint64(v148)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v147)
									m.ExcVals[0] = uint64(v148)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							if v96 != 0 {
								v170 = v92
								v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
								if v175 == int32(1) {
									v178 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
									F_my_free(m, v180)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v188 = m.ExcPending
										if v188 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(160)
										return v170
									}
								} else {
									m.G0 = v10 + int32(160)
									return v170
								}
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
								if v98 != 0 {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v101 = v100 + v98
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									if base.Ui32(v102) <= base.Ui32(v101) {
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										if base.Ui32(v104) <= base.Ui32(int32(4095)) {
											v110 = v104<<(uint(int32(1))%32) + int32(128)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v110
											v112 = v110
										} else {
											v112 = v104
										}
										v116 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v101+v112)
										mBase = m.M
										v117 = m.ExcPending
										if v117 != 0 {
											v147 = int32(m.ExcTag)
											v148 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
											if v151 == int32(1) {
												v154 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
												F_my_free(m, v156)
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v147)
														m.ExcVals[0] = uint64(v148)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v147)
													m.ExcVals[0] = uint64(v148)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											if v116 != 0 {
												v170 = v92
												v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
												if v175 == int32(1) {
													v178 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
													F_my_free(m, v180)
													mBase = m.M
													v182 = m.ExcPending
													if v182 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v188 = m.ExcPending
														if v188 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v10 + int32(160)
														return v170
													}
												} else {
													m.G0 = v10 + int32(160)
													return v170
												}
											} else {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v121 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v101)), 0, 1))) = uint8(v121)
												if v98 != 0 {
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													base.MemoryCopy(m, v123+v124, v99, v98)
												} else {
												}
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 + v98
												v133 = int32(39)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v133)
												v138 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), int32(1))
												mBase = m.M
												v139 = m.ExcPending
												if v139 != 0 {
													v147 = int32(m.ExcTag)
													v148 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
													if v151 == int32(1) {
														v154 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
														F_my_free(m, v156)
														mBase = m.M
														v158 = m.ExcPending
														if v158 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v166 = m.ExcPending
															if v166 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v147)
																m.ExcVals[0] = uint64(v148)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														{
															m.ExcTag = uint32(v147)
															m.ExcVals[0] = uint64(v148)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													v170 = v138
													v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
													if v175 == int32(1) {
														v178 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
														F_my_free(m, v180)
														mBase = m.M
														v182 = m.ExcPending
														if v182 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v188 = m.ExcPending
															if v188 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v10 + int32(160)
															return v170
														}
													} else {
														m.G0 = v10 + int32(160)
														return v170
													}
												}
											}
										}
									} else {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v121 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v101)), 0, 1))) = uint8(v121)
										if v98 != 0 {
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											base.MemoryCopy(m, v123+v124, v99, v98)
										} else {
										}
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 + v98
										v133 = int32(39)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v133)
										v138 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), int32(1))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											v147 = int32(m.ExcTag)
											v148 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
											if v151 == int32(1) {
												v154 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
												F_my_free(m, v156)
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v147)
														m.ExcVals[0] = uint64(v148)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v147)
													m.ExcVals[0] = uint64(v148)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											v170 = v138
											v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
											if v175 == int32(1) {
												v178 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
												F_my_free(m, v180)
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v188 = m.ExcPending
													if v188 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v10 + int32(160)
													return v170
												}
											} else {
												m.G0 = v10 + int32(160)
												return v170
											}
										}
									}
								} else {
									v133 = int32(39)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 159, 1))) = uint8(v133)
									v138 = F__ZN6String6appendEPKcm(m, l1, v10+int32(159), int32(1))
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										v147 = int32(m.ExcTag)
										v148 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
										if v151 == int32(1) {
											v154 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v154)
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
											F_my_free(m, v156)
											mBase = m.M
											v158 = m.ExcPending
											if v158 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v166 = m.ExcPending
												if v166 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v147)
													m.ExcVals[0] = uint64(v148)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v147)
												m.ExcVals[0] = uint64(v148)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v170 = v138
										v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
										if v175 == int32(1) {
											v178 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
											F_my_free(m, v180)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v188 = m.ExcPending
												if v188 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v10 + int32(160)
												return v170
											}
										} else {
											m.G0 = v10 + int32(160)
											return v170
										}
									}
								}
							}
						}
					} else {
						v170 = int32(1)
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
						if v175 == int32(1) {
							v178 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v178)
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
							F_my_free(m, v180)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v188 = m.ExcPending
								if v188 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(160)
								return v170
							}
						} else {
							m.G0 = v10 + int32(160)
							return v170
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE37Item_char_typecast_fix_length_and_decEP18Item_char_typecast(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	if v3 == int32(18521900) {
		v8 = base.AtomicLoad32_8u(m, int32(27751200), int32(0))
		if v8&int32(1) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(2)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
			if v29 == int32(-1) {
				v32 = int32(16)
			} else {
				v32 = v29
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
			if v28&int32(4096) != 0 {
				v38 = int32(223)
			} else {
				v38 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v38
			v40 = F__current_thd(m)
			mBase = m.M
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1882, 1))))
			if v41&int32(96) != 0 {
				v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
				v46 = v44 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v46)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18765852)
			return int32(0)
		} else {
			v12 = F___cxa_guard_acquire(m, int32(27751200))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(2)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					if v29 == int32(-1) {
						v32 = int32(16)
					} else {
						v32 = v29
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
					if v28&int32(4096) != 0 {
						v38 = int32(223)
					} else {
						v38 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v38
					v40 = F__current_thd(m)
					mBase = m.M
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1882, 1))))
					if v41&int32(96) != 0 {
						v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
						v46 = v44 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v46)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18765852)
					return int32(0)
				} else {
					F___cxa_guard_release(m, int32(27751200))
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(2)
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
						if v29 == int32(-1) {
							v32 = int32(16)
						} else {
							v32 = v29
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
						if v28&int32(4096) != 0 {
							v38 = int32(223)
						} else {
							v38 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v38
						v40 = F__current_thd(m)
						mBase = m.M
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1882, 1))))
						if v41&int32(96) != 0 {
							v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
							v46 = v44 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v46)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18765852)
						return int32(0)
					}
				}
			}
		}
	} else {
		F__ZN18Item_char_typecast22fix_length_and_dec_strEv(m, l1)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	v4 = base.AtomicLoad32_8u(m, int32(27751144), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751132)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751144))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751132)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
				F___cxa_guard_release(m, int32(27751144))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return int32(27751132)
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE10cmp_nativeERK6NativeS5_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v7 = int32(0)
	if v6 == v7 {
		v31 = v7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v31
L2:
	;
	goto L1
L3:
	;
	v12 = v4
	v13 = v5
	v14 = v6
	goto L4
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v18 == v19 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v31 = v18 - v19
	goto L2
L6:
	;
	v21 = int32(1)
	v26 = v14 - v21
	if v26 != 0 {
		v12 = v12 + v21
		v13 = v13 + v21
		v14 = v26
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v31 = v7
	goto L2
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE13Item_copy_fbt12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(112))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v18
			v20 = int32(4)
			base.Simd_p_fx113(m, l0, v8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16260496)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v35 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v34
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 2))) = uint16(v35)
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 8))) = v40
			v42 = int32(60)
			base.Simd_p_fx114(m, l0, v8)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 1))) = uint8(v46)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v48
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16322112)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16917144)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = v52
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))) = v56
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = v58
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v60
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 2))) = uint16(v35)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 106, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 106, 4))) = v66
			v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 110, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 110, 1))) = uint8(v68)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v70
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v8
		} else {
		}
		return v8
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE14make_in_vectorEP3THDPK12Item_func_inj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(32))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16258380)
			v22 = F_thd_calloc(m, l1, l3<<(uint(int32(2))%32))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l3
				v26 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(13729)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16918212)
				return v8
			}
		} else {
			return v8
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE16print_item_valueEP3THDP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(339302416384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(30)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, l2, v8+int32(8))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v57 = int32(m.ExcTag)
		v58 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v61 == int32(1) {
			v64 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v64)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v66)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v57)
				m.ExcVals[0] = uint64(v58)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v26 == int32(0) {
			v80 = v5
			v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v83 == int32(1) {
				v86 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v88)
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
					m.G0 = v8 + int32(112)
					return v80
				}
			} else {
				m.G0 = v8 + int32(112)
				return v80
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
			v35 = F__ZN13Binary_string11realloc_rawEm(m, l3+int32(4), v32+int32(3))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
				if v61 == int32(1) {
					v64 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					F_my_free(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v35 != 0 {
					v80 = v5
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v83 == int32(1) {
						v86 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v88)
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
							m.G0 = v8 + int32(112)
							return v80
						}
					} else {
						m.G0 = v8 + int32(112)
						return v80
					}
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v32+int32(2))), 0, 1))) = uint8(v41)
					v45 = F__ZN6String6appendEPKcm(m, l3, int32(8912782), int32(1))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v61 == int32(1) {
							v64 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v64)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v66)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v57)
									m.ExcVals[0] = uint64(v58)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v45 != 0 {
							v80 = v5
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v83 == int32(1) {
								v86 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v88)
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
									m.G0 = v8 + int32(112)
									return v80
								}
							} else {
								m.G0 = v8 + int32(112)
								return v80
							}
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
							v49 = F__ZN6String6appendEPKcm(m, l3, v47, v48)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								v57 = int32(m.ExcTag)
								v58 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
								if v61 == int32(1) {
									v64 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v64)
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F_my_free(m, v66)
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v76 = m.ExcPending
										if v76 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v57)
											m.ExcVals[0] = uint64(v58)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v57)
										m.ExcVals[0] = uint64(v58)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v49 != 0 {
									v80 = v5
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
									if v83 == int32(1) {
										v86 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
										F_my_free(m, v88)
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
											m.G0 = v8 + int32(112)
											return v80
										}
									} else {
										m.G0 = v8 + int32(112)
										return v80
									}
								} else {
									v53 = F__ZN6String6appendEPKcm(m, l3, int32(8912782), int32(1))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										v57 = int32(m.ExcTag)
										v58 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
										if v61 == int32(1) {
											v64 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v64)
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
											F_my_free(m, v66)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v76 = m.ExcPending
												if v76 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v57)
													m.ExcVals[0] = uint64(v58)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v57)
												m.ExcVals[0] = uint64(v58)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v53 != 0 {
											v79 = int32(0)
										} else {
											v79 = l3
										}
										v80 = v79
										v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
										if v83 == int32(1) {
											v86 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
											F_my_free(m, v88)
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
												m.G0 = v8 + int32(112)
												return v80
											}
										} else {
											m.G0 = v8 + int32(112)
											return v80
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
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE17Item_typecast_fbt12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(128))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16916092)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE18Item_save_in_valueEP3THDP4ItemP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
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
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v128 int32
	_ = v128
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v230 int32
	_ = v230
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v306 int32
	_ = v306
	v10 = m.G0
	v12 = v10 - int32(1072)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
	v17 = l3 + int32(48)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, l2, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(1072)
	return
L2:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
	if v306 == int32(1) {
		goto L75
	} else {
		goto L76
	}
L3:
	;
	return
L4:
	;
	if v20 == v17 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
	if v23 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 13, 1))))
	if v27&int32(32) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 1))))
	if v288 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L8:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v248 = v12 + int32(20)
	v250 = int32(512)
	base.MemoryFill(m, v248, int32(0), v250)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16060348)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v258
	v261 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v248, v250, v252, v256, v258)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L3
	} else {
		goto L67
	}
L9:
	;
	v31 = v12 + int32(555)
	v32 = int32(16)
	v33 = v12 + v32
	v40 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v12+int32(560), int32(18522012), v33, v32, v26, v25, v24, v24)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v143 = v12 + int32(555)
	v144 = int32(0)
	if base.Ui32(v24-int32(16)) < base.Ui32(int32(-9)) {
		goto L41
	} else {
		goto L42
	}
L12:
	;
	v42 = int32(0)
	if base.Ui32(v40-int32(16)) < base.Ui32(int32(-9)) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v141 != 0 {
		goto L8
	} else {
		goto L39
	}
L14:
	;
	v141 = int32(1)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v52 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v141 = v128
	goto L13
L18:
	;
	if v113&int32(255) == int32(46) {
		goto L35
	} else {
		goto L36
	}
L19:
	;
	v111 = v42
	v112 = v42
	v113 = v42
	goto L18
L20:
	;
	goto L21
L21:
	;
	v60 = int32(0)
	v61 = v12 + int32(17)
	v62 = v52
	v63 = v42
	v64 = v42
	goto L22
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v68)), 1, 1))))
	if v70&int32(4) != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v111 = v100
	v112 = v101
	v113 = v62
	goto L18
L24:
	;
	if base.Ui32(v33+v40) <= base.Ui32(v61) {
		v111 = v100
		v112 = v101
		v113 = v62
		goto L18
	} else {
		goto L33
	}
L25:
	;
	v73 = int32(1)
	if int32(2) < v60 {
		v128 = v73
		goto L17
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v86 = int32(1)
	if v62 != int32(46) {
		v128 = v86
		goto L17
	} else {
		goto L30
	}
L28:
	;
	v81 = base.I32_extend8_s(v62) + v63*int32(10) - int32(48)
	if int32(255) < v81 {
		v128 = v73
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v100 = v81
	v101 = v64
	v102 = v60 + int32(1)
	goto L24
L30:
	;
	if v60 == int32(0) {
		v128 = v86
		goto L17
	} else {
		goto L31
	}
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v64)), 0, 1))) = uint8(v63)
	if int32(2) < v64 {
		v128 = v86
		goto L17
	} else {
		goto L32
	}
L32:
	;
	v97 = int32(0)
	v100 = v97
	v101 = v64 + int32(1)
	v102 = v97
	goto L24
L33:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v104 != 0 {
		v60 = v102
		v61 = v61 + int32(1)
		v62 = v104
		v63 = v100
		v64 = v101
		goto L22
	} else {
		goto L34
	}
L34:
	;
	goto L23
L35:
	;
	v141 = int32(1)
	goto L13
L36:
	;
	goto L37
L37:
	;
	if v112 != int32(3) {
		v128 = int32(1)
		goto L17
	} else {
		goto L38
	}
L38:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 3, 1))) = uint8(v111)
	v128 = int32(0)
	goto L17
L39:
	;
	goto L7
L40:
	;
	if v243 == int32(0) {
		goto L7
	} else {
		goto L66
	}
L41:
	;
	v243 = int32(1)
	goto L40
L42:
	;
	goto L43
L43:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v154 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v243 = v230
	goto L40
L45:
	;
	if v215&int32(255) == int32(46) {
		goto L62
	} else {
		goto L63
	}
L46:
	;
	v213 = v144
	v214 = v144
	v215 = v144
	goto L45
L47:
	;
	goto L48
L48:
	;
	v162 = int32(0)
	v163 = v25 + int32(1)
	v164 = v154
	v165 = v144
	v166 = v144
	goto L49
L49:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v170)), 1, 1))))
	if v172&int32(4) != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v213 = v202
	v214 = v203
	v215 = v164
	goto L45
L51:
	;
	if base.Ui32(v25+v24) <= base.Ui32(v163) {
		v213 = v202
		v214 = v203
		v215 = v164
		goto L45
	} else {
		goto L60
	}
L52:
	;
	v175 = int32(1)
	if int32(2) < v162 {
		v230 = v175
		goto L44
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v188 = int32(1)
	if v164 != int32(46) {
		v230 = v188
		goto L44
	} else {
		goto L57
	}
L55:
	;
	v183 = base.I32_extend8_s(v164) + v165*int32(10) - int32(48)
	if int32(255) < v183 {
		v230 = v175
		goto L44
	} else {
		goto L56
	}
L56:
	;
	v202 = v183
	v203 = v166
	v204 = v162 + int32(1)
	goto L51
L57:
	;
	if v162 == int32(0) {
		v230 = v188
		goto L44
	} else {
		goto L58
	}
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v166)), 0, 1))) = uint8(v165)
	if int32(2) < v166 {
		v230 = v188
		goto L44
	} else {
		goto L59
	}
L59:
	;
	v199 = int32(0)
	v202 = v199
	v203 = v166 + int32(1)
	v204 = v199
	goto L51
L60:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v206 != 0 {
		v162 = v204
		v163 = v163 + int32(1)
		v164 = v206
		v165 = v202
		v166 = v203
		goto L49
	} else {
		goto L61
	}
L61:
	;
	goto L50
L62:
	;
	v243 = int32(1)
	goto L40
L63:
	;
	goto L64
L64:
	;
	if v214 != int32(3) {
		v230 = int32(1)
		goto L44
	} else {
		goto L65
	}
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 3, 1))) = uint8(v213)
	v230 = int32(0)
	goto L44
L66:
	;
	goto L8
L67:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 40, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v248
	v275 = m.T0[v265].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v12+int32(560), int32(512), v268, v12)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L3
	} else {
		goto L68
	}
L68:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1292), v12+int32(560))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L3
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	goto L1
L70:
	;
	v291 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 1))) = uint8(v291)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 52, 4)))
	F_my_free(m, v293)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L3
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 52, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4))) = v285
	goto L2
L73:
	;
	goto L72
L74:
	;
	goto L1
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	goto L77
L76:
	;
	goto L77
L77:
	;
	goto L74
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE22Item_decimal_precisionEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(9)
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE27Item_param_setup_conversionEP3THDP10Item_param(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
	v14 = l2 + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v4
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v16
	v21 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, int32(0), v4, v12, v10+int32(12))
	mBase = m.M
	if v21 != 0 {
		v22 = v12
	} else {
		v22 = v4
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v22
	m.G0 = v10 + int32(16)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	v29 = v27 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 1))) = uint8(v29)
	return
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v4 = F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m, l0, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			return v4
		} else {
			v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			if v8&int32(1) != 0 {
				return v4
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v13 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v12)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					if v13 == int32(0) {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
						v18 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v17)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return int32(0)
						} else {
							if v18 == int32(0) {
							} else {
								v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
								v24 = v22 | int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v24)
							}
							return v4
						}
					} else {
						v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
						v24 = v22 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v24)
						return v4
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE44Item_func_in_fix_comparator_compatible_typesEP3THDP12Item_func_in(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	if v6&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v40 = v38 - int32(1)
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v13 = v9
	v16 = v12
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v19 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v31 = v29 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v31)
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v19 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v28 = v13 - int32(1)
	if v28 != 0 {
		v13 = v28
		v16 = v16 + int32(4)
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L5
L11:
	;
	goto L1
L12:
	;
	v75 = int32(1)
	v76 = F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD(m, l2, l1)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L6
	} else {
		goto L24
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v46 = v43 + int32(4)
	v50 = v40
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 284, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v67 = F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m, l2, l1, int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L22
	}
L16:
	;
	goto L15
L17:
	;
	if v54 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 800, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v60 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v65 = v50 - int32(1)
	if v65 != 0 {
		v46 = v46 + int32(4)
		v50 = v65
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L12
L22:
	;
	return v67
L23:
	;
	return v93
L24:
	;
	if v76 != 0 {
		v93 = v75
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 676, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32, int32) int32)(m, v78, l1, l2, v79-int32(1))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v84
	if v84 == int32(0) {
		v93 = v75
		goto L23
	} else {
		goto L27
	}
L27:
	;
	F__ZN12Item_func_in13fix_in_vectorEv(m, l2)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v93 = int32(0)
	goto L23
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE45Item_char_typecast_func_handler_fbt_to_binary19return_type_handlerEPK17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(int32(65533)) <= base.Ui32(v3) {
		if base.Ui32(v3) < base.Ui32(int32(256)) {
			v17 = int32(18770100)
		} else {
			if base.Ui32(v3) < base.Ui32(int32(65536)) {
				v17 = int32(18770136)
			} else {
				if base.Ui32(v3) < base.Ui32(int32(16777216)) {
					v16 = int32(18770112)
				} else {
					v16 = int32(18770124)
				}
				v17 = v16
			}
		}
		return v17
	} else {
		if base.Ui32(int32(255)) < base.Ui32(v3) {
			v23 = int32(18770064)
		} else {
			v23 = int32(18770040)
		}
		return v23
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt16get_copy_func_toEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 236, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v5 == v11 {
				return int32(2972)
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 444, 4)))
				v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					if v18 != int32(18521900) {
						return int32(1967)
					} else {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
						v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							if v24 == int32(0) {
								return int32(1967)
							} else {
								v31 = F___dynamic_cast(m, v24, int32(16952276), int32(16952344), int32(0))
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return int32(0)
								} else {
									if v31 == int32(0) {
										return int32(1967)
									} else {
										return int32(13730)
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
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v3 = m.G0
	v6 = base.AtomicLoad32_8u(m, int32(27750856), int32(0))
	if v6&int32(1) != 0 {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750848, 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750852, 0, 4)))
		F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			return
		}
	} else {
		v10 = F___cxa_guard_acquire(m, int32(27750856))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			if v10 == int32(0) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750848, 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750852, 0, 4)))
				F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					return
				}
			} else {
				v14 = F__ZL5inet4v(m)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					v16 = int32(m.ExcTag)
					v17 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v3
					F___cxa_guard_abort(m, int32(27750856))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
					} else {
						{
							m.ExcTag = uint32(v16)
							m.ExcVals[0] = uint64(v17)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750848, 0, 8))) = v25
					F___cxa_guard_release(m, int32(27750856))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750848, 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750852, 0, 4)))
						F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE27Item_func_hex_val_str_asciiEP13Item_func_hexP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(73014444032)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(30)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, v19, v23, v7+int32(12))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		v41 = int32(m.ExcTag)
		v42 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
		if v45 == int32(1) {
			v48 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v48)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			F_my_free(m, v50)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v41)
					m.ExcVals[0] = uint64(v42)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v41)
				m.ExcVals[0] = uint64(v42)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v28)
		if v28 != 0 {
			v67 = int32(0)
			v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
			if v68 == int32(1) {
				v71 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v71)
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				F_my_free(m, v73)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(48)
					return v67
				}
			} else {
				m.G0 = v7 + int32(48)
				return v67
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			v38 = F__ZN13Binary_string7set_hexEPKcj(m, l2+int32(4), v36, v37)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				v41 = int32(m.ExcTag)
				v42 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v45 == int32(1) {
					v48 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v48)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v50)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v41)
							m.ExcVals[0] = uint64(v42)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v41)
						m.ExcVals[0] = uint64(v42)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v38 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
				} else {
				}
				v67 = l2
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v68 == int32(1) {
					v71 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v71)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v7 + int32(48)
						return v67
					}
				} else {
					m.G0 = v7 + int32(48)
					return v67
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v35 int64
	_ = v35
	var v70 int32
	_ = v70
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(136))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = int32(0)
			v22 = int32(8953159)
			v23 = int32(1)
			v26, v26__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16040584)
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v35
			base.Simd_p_v128_store(m, v10, int32(40), v26, v26__h)
			base.Simd_p_v128_store(m, v10, int32(56), v26, v26__h)
			base.Simd_p_v128_store(m, v10, int32(72), v26, v26__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 103, 1))) = uint8(v20)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 102, 1))) = uint8(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = int32(39)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 89, 1))) = uint8(v20)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v20)
			base.Simd_p_v128_store(m, v10, int32(116), v26, v26__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16919324)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v70 | int32(160)
		} else {
		}
		return v10
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(39)
	return int32(0)
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE37Item_char_typecast_fix_length_and_decEP18Item_char_typecast(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	if v3 == int32(18521900) {
		v8 = base.AtomicLoad32_8u(m, int32(27750960), int32(0))
		if v8&int32(1) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(2)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
			if v29 == int32(-1) {
				v32 = int32(16)
			} else {
				v32 = v29
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
			if v28&int32(4096) != 0 {
				v38 = int32(223)
			} else {
				v38 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v38
			v40 = F__current_thd(m)
			mBase = m.M
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1882, 1))))
			if v41&int32(96) != 0 {
				v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
				v46 = v44 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v46)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18765268)
			return int32(0)
		} else {
			v12 = F___cxa_guard_acquire(m, int32(27750960))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(2)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					if v29 == int32(-1) {
						v32 = int32(16)
					} else {
						v32 = v29
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
					if v28&int32(4096) != 0 {
						v38 = int32(223)
					} else {
						v38 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v38
					v40 = F__current_thd(m)
					mBase = m.M
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1882, 1))))
					if v41&int32(96) != 0 {
						v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
						v46 = v44 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v46)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18765268)
					return int32(0)
				} else {
					F___cxa_guard_release(m, int32(27750960))
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(2)
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
						if v29 == int32(-1) {
							v32 = int32(16)
						} else {
							v32 = v29
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
						if v28&int32(4096) != 0 {
							v38 = int32(223)
						} else {
							v38 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v38
						v40 = F__current_thd(m)
						mBase = m.M
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1882, 1))))
						if v41&int32(96) != 0 {
							v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
							v46 = v44 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v46)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18765268)
						return int32(0)
					}
				}
			}
		}
	} else {
		F__ZN18Item_char_typecast22fix_length_and_dec_strEv(m, l1)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE38Item_val_native_with_conversion_resultEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 == l0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l3)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v78 = v20
				m.G0 = v9 - int32(-64)
				return v78
			}
		} else {
			v22 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(18521900)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))) = uint16(v22)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(171798691840)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v7 + int32(-42)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 216, 4)))
			v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, l2, v9)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v44 = int32(m.ExcTag)
				v45 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
				if v48 == int32(1) {
					v51 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v51)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					F_my_free(m, v53)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v44)
							m.ExcVals[0] = uint64(v45)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v44)
						m.ExcVals[0] = uint64(v45)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v35 == int32(0) {
					v63 = int32(1)
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
					if v64 != int32(1) {
						v78 = v63
						m.G0 = v9 - int32(-64)
						return v78
					} else {
						v67 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v67)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						F_my_free(m, v69)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v78 = v63
							m.G0 = v9 - int32(-64)
							return v78
						}
					}
				} else {
					v40 = F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m, l0, l1, v35, l3)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						v44 = int32(m.ExcTag)
						v45 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
						if v48 == int32(1) {
							v51 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v51)
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							F_my_free(m, v53)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v44)
									m.ExcVals[0] = uint64(v45)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v44)
								m.ExcVals[0] = uint64(v45)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v63 = v40
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
						if v64 != int32(1) {
							v78 = v63
							m.G0 = v9 - int32(-64)
							return v78
						} else {
							v67 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v67)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							F_my_free(m, v69)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v78 = v63
								m.G0 = v9 - int32(-64)
								return v78
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(18521900)
	v14 = F__ZNK10StringPack4packEPhPKh(m, v6+int32(8), l1, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return v14
	}
}
func F__ZNK16Type_handler_row14make_in_vectorEP3THDPK12Item_func_inj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(44))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			v24 = m.G0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16215740)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = int32(16215920)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = l3
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v36 = int32(4)
			v37 = l3 << (uint(v36) % 32)
			if base.Ui32(int32(268435455)) < base.Ui32(l3) {
				v42 = int32(-1)
			} else {
				v42 = v37 | v36
			}
			v43 = F_alloc_root(m, v34, v42)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				m.ExcPending = 0
				m.G0 = v24
				F__ZSt9terminatev(m)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v43 == int32(0) {
					v146 = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = l3
					v54 = int32(4)
					v56 = v43 + v54
					if l3 == int32(0) {
						v146 = v56
					} else {
						v60 = v37 - int32(16)
						if base.Ui32(int32(48)) <= base.Ui32(v60) {
							v63 = int32(4)
							v68 = int32(base.Ui32(v60)>>(uint(v63)%32)) + int32(1)
							v70 = v68 & int32(536870908)
							v76 = v43 + v63
							v77 = v70
							for {
								v85, v85__h = 0x11a9f2c00f76f70, 0x0
								base.Simd_p_v128_store(m, v76, int32(48), v85, v85__h)
								base.Simd_p_v128_store(m, v76, int32(32), v85, v85__h)
								base.Simd_p_v128_store(m, v76, int32(16), v85, v85__h)
								base.Simd_p_v128_store(m, v76, int32(0), v85, v85__h)
								v100 = v77 - int32(4)
								if v100 != 0 {
									v76 = v76 - int32(-64)
									v77 = v100
									continue
								} else {
									break
								}
								break
							}
							if v70 == v68 {
								v146 = v56
							} else {
								v107 = v70<<(uint(v63)%32) | v63
								v117 = v43 + v107
								v118 = v107 - v37 - int32(4)
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16215920)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(8))), 0, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(4))), 0, 4))) = int32(18521900)
									v136 = int32(16)
									v139 = v118 + v136
									if v139 != 0 {
										v117 = v117 + v136
										v118 = v139
										continue
									} else {
										break
									}
									break
								}
								v146 = v56
							}
						} else {
							v107 = v54
							v117 = v43 + v107
							v118 = v107 - v37 - int32(4)
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16215920)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(8))), 0, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(4))), 0, 4))) = int32(18521900)
								v136 = int32(16)
								v139 = v118 + v136
								if v139 != 0 {
									v117 = v117 + v136
									v118 = v139
									continue
								} else {
									break
								}
								break
							}
							v146 = v56
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(3369)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v146
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(0)
				return v14
			}
		} else {
			return v14
		}
	}
}
func F__ZNK16Type_handler_row18get_or_create_itemEP3THDP10Item_fieldRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 772, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNK16Type_handler_row27type_handler_for_comparisonEv(m *base.Module, l0 int32) int32 {
	return int32(18770360)
}
func F__ZNK16Type_handler_set32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v14 = F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj(m, l1, int32(8729636), int32(512), v7+int32(12))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v32 = int32(1)
			m.G0 = v7 + int32(16)
			return v32
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			if base.Ui32(v20-v21) < base.Ui32(int32(65)) {
				v32 = int32(0)
				m.G0 = v7 + int32(16)
				return v32
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v25
				F_my_error(m, int32(1097), int32(0), v7)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v32 = int32(1)
					m.G0 = v7 + int32(16)
					return v32
				}
			}
		}
	}
}
