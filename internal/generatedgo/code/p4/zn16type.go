package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE12cmp_item_fbt12cmp_not_nullEPK5Value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v360 int32
	_ = v360
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))))
	if v13&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 19, 1))) = uint8(v344)
	v346 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = l0 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v8 + int32(3)
	v360 = F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m, v8+int32(32), v8+int32(20))
	mBase = m.M
	m.G0 = v8 + int32(80)
	return v360
L2:
	;
	v17 = v8 + int32(3)
	v19 = v8 + int32(32)
	v26 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v8+int32(20), int32(18519836), v19, int32(37), v12, v11, v10, v10)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v187 = v8 + int32(3)
	if base.Ui32(v10) < base.Ui32(int32(32)) {
		goto L43
	} else {
		goto L44
	}
L5:
	;
	return int32(0)
L6:
	;
	if base.Ui32(v26) < base.Ui32(int32(32)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v344 = v185
	goto L1
L8:
	;
	goto L7
L9:
	;
	v174, v174__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(0), v174, v174__h)
	v185 = int32(1)
	goto L8
L10:
	;
	v36 = v19 + v26
	v38 = v19
	v40 = int32(0)
	goto L11
L11:
	;
	if base.Ui32(v36) <= base.Ui32(v38) {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(v152) < base.Ui32(v36) {
		goto L9
	} else {
		goto L39
	}
L13:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if base.Ui32((v46-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v67 = int32(208)
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v69 = v38 + int32(1)
	if base.Ui32(v36) <= base.Ui32(v69) {
		v85 = v69
		goto L18
	} else {
		goto L19
	}
L15:
	;
	if base.Ui32((v46-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v67 = int32(169)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(int32(5)) < base.Ui32((v46-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v67 = int32(201)
	goto L14
L18:
	;
	if base.Ui32(v36) <= base.Ui32(v85) {
		goto L9
	} else {
		goto L24
	}
L19:
	;
	v72 = v69
	goto L20
L20:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v78 != int32(45) {
		v85 = v72
		goto L18
	} else {
		goto L22
	}
L21:
	;
	v85 = v36
	goto L18
L22:
	;
	v82 = v72 + int32(1)
	if v82 != v36 {
		v72 = v82
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if base.Ui32((v94-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v115 = int32(208)
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v120 = v115 + (v94 + (v46+v67)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v40)), 0, 1))) = uint8(v120)
	v123 = v85 + int32(1)
	if v40 != int32(15) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	if base.Ui32((v94-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v115 = int32(169)
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(int32(5)) < base.Ui32((v94-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v115 = int32(201)
	goto L25
L29:
	;
	if base.Ui32(v36) <= base.Ui32(v123) {
		v141 = v123
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v152 = v123
	goto L31
L31:
	;
	goto L12
L32:
	;
	v148 = v40 + int32(1)
	if v148 != int32(16) {
		v38 = v141
		v40 = v148
		goto L11
	} else {
		goto L38
	}
L33:
	;
	v128 = v123
	goto L34
L34:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if v134 != int32(45) {
		v141 = v128
		goto L32
	} else {
		goto L36
	}
L35:
	;
	v141 = v36
	goto L32
L36:
	;
	v138 = v128 + int32(1)
	if v138 != v36 {
		v128 = v138
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v152 = v141
	goto L31
L39:
	;
	v159 = int32(0)
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))))
	if base.Ui32(v160&(v159-v162)) < base.Ui32(int32(128)) {
		v185 = v159
		goto L8
	} else {
		goto L40
	}
L40:
	;
	goto L9
L41:
	;
	v344 = v343
	goto L1
L42:
	;
	goto L41
L43:
	;
	v332, v332__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v187, int32(0), v332, v332__h)
	v343 = int32(1)
	goto L42
L44:
	;
	v194 = v11 + v10
	v196 = v11
	v198 = int32(0)
	goto L45
L45:
	;
	if base.Ui32(v194) <= base.Ui32(v196) {
		goto L43
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v310) < base.Ui32(v194) {
		goto L43
	} else {
		goto L73
	}
L47:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	if base.Ui32((v204-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v225 = int32(208)
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v227 = v196 + int32(1)
	if base.Ui32(v194) <= base.Ui32(v227) {
		v243 = v227
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if base.Ui32((v204-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v225 = int32(169)
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(int32(5)) < base.Ui32((v204-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v225 = int32(201)
	goto L48
L52:
	;
	if base.Ui32(v194) <= base.Ui32(v243) {
		goto L43
	} else {
		goto L58
	}
L53:
	;
	v230 = v227
	goto L54
L54:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	if v236 != int32(45) {
		v243 = v230
		goto L52
	} else {
		goto L56
	}
L55:
	;
	v243 = v194
	goto L52
L56:
	;
	v240 = v230 + int32(1)
	if v240 != v194 {
		v230 = v240
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if base.Ui32((v252-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v273 = int32(208)
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v278 = v273 + (v252 + (v204+v225)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v198)), 0, 1))) = uint8(v278)
	v281 = v243 + int32(1)
	if v198 != int32(15) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if base.Ui32((v252-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v273 = int32(169)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(int32(5)) < base.Ui32((v252-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v273 = int32(201)
	goto L59
L63:
	;
	if base.Ui32(v194) <= base.Ui32(v281) {
		v299 = v281
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v310 = v281
	goto L65
L65:
	;
	goto L46
L66:
	;
	v306 = v198 + int32(1)
	if v306 != int32(16) {
		v196 = v299
		v198 = v306
		goto L45
	} else {
		goto L72
	}
L67:
	;
	v286 = v281
	goto L68
L68:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	if v292 != int32(45) {
		v299 = v286
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v299 = v194
	goto L66
L70:
	;
	v296 = v286 + int32(1)
	if v296 != v194 {
		v286 = v296
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v310 = v299
	goto L65
L73:
	;
	v317 = int32(0)
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 6, 1))))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))))
	if base.Ui32(v318&(v317-v320)) < base.Ui32(int32(128)) {
		v343 = v317
		goto L42
	} else {
		goto L74
	}
L74:
	;
	goto L43
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE13Item_copy_fbtD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16928568)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE14Item_cache_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v12 != 0 {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v20 != 0 {
			v88 = int32(0)
			m.G0 = v10 + int32(32)
			return v88
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			if v22 != int32(16) {
				v88 = int32(0)
				m.G0 = v10 + int32(32)
				return v88
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				v27 = int32(0)
				v28, v28__h = base.Simd_p_v128_load(m, v26, v27)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v27)
				base.Simd_p_v128_store(m, v10, int32(8), v28, v28__h)
				v36 = l1 + int32(4)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(int32(36)) < base.Ui32(v37) {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v48 = v46
					v51 = int32(0)
					v52 = int32(680)
					for {
						v57 = v10 + int32(8) + v51
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v58)>>(uint(int32(4))%32)))), 9690432, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v61)
						v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63&int32(15)+int32(9690432))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))) = uint8(v68)
						if v52&int32(1) != 0 {
							v72 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2, 1))) = uint8(v72)
							v78 = v48 + int32(3)
						} else {
							v78 = v48 + int32(2)
						}
						v79 = int32(1)
						v82 = v51 + v79
						if v82 != int32(16) {
							v48 = v78
							v51 = v82
							v52 = int32(base.Ui32(v52) >> (uint(v79) % 32))
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
					v88 = l1
					m.G0 = v10 + int32(32)
					return v88
				} else {
					v41 = F__ZN13Binary_string10real_allocEm(m, v36, int32(37))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 == int32(0) {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v48 = v46
							v51 = int32(0)
							v52 = int32(680)
							for {
								v57 = v10 + int32(8) + v51
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v58)>>(uint(int32(4))%32)))), 9690432, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v61)
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63&int32(15)+int32(9690432))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))) = uint8(v68)
								if v52&int32(1) != 0 {
									v72 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2, 1))) = uint8(v72)
									v78 = v48 + int32(3)
								} else {
									v78 = v48 + int32(2)
								}
								v79 = int32(1)
								v82 = v51 + v79
								if v82 != int32(16) {
									v48 = v78
									v51 = v82
									v52 = int32(base.Ui32(v52) >> (uint(v79) % 32))
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
							v88 = l1
						} else {
							v88 = int32(0)
						}
						m.G0 = v10 + int32(32)
						return v88
					}
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 876, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 != 0 {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v20 != 0 {
					v88 = int32(0)
					m.G0 = v10 + int32(32)
					return v88
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					if v22 != int32(16) {
						v88 = int32(0)
						m.G0 = v10 + int32(32)
						return v88
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						v27 = int32(0)
						v28, v28__h = base.Simd_p_v128_load(m, v26, v27)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v27)
						base.Simd_p_v128_store(m, v10, int32(8), v28, v28__h)
						v36 = l1 + int32(4)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if base.Ui32(int32(36)) < base.Ui32(v37) {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v48 = v46
							v51 = int32(0)
							v52 = int32(680)
							for {
								v57 = v10 + int32(8) + v51
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v58)>>(uint(int32(4))%32)))), 9690432, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v61)
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63&int32(15)+int32(9690432))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))) = uint8(v68)
								if v52&int32(1) != 0 {
									v72 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2, 1))) = uint8(v72)
									v78 = v48 + int32(3)
								} else {
									v78 = v48 + int32(2)
								}
								v79 = int32(1)
								v82 = v51 + v79
								if v82 != int32(16) {
									v48 = v78
									v51 = v82
									v52 = int32(base.Ui32(v52) >> (uint(v79) % 32))
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
							v88 = l1
							m.G0 = v10 + int32(32)
							return v88
						} else {
							v41 = F__ZN13Binary_string10real_allocEm(m, v36, int32(37))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								if v41 == int32(0) {
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v48 = v46
									v51 = int32(0)
									v52 = int32(680)
									for {
										v57 = v10 + int32(8) + v51
										v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
										v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v58)>>(uint(int32(4))%32)))), 9690432, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v61)
										v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
										v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63&int32(15)+int32(9690432))), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))) = uint8(v68)
										if v52&int32(1) != 0 {
											v72 = int32(45)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2, 1))) = uint8(v72)
											v78 = v48 + int32(3)
										} else {
											v78 = v48 + int32(2)
										}
										v79 = int32(1)
										v82 = v51 + v79
										if v82 != int32(16) {
											v48 = v78
											v51 = v82
											v52 = int32(base.Ui32(v52) >> (uint(v79) % 32))
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
									v88 = l1
								} else {
									v88 = int32(0)
								}
								m.G0 = v10 + int32(32)
								return v88
							}
						}
					}
				}
			} else {
				v88 = int32(0)
				m.G0 = v10 + int32(32)
				return v88
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt10val_nativeEP6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v83 int32
	_ = v83
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v5) <= base.Ui32(int32(15)) {
		v10 = F__ZN13Binary_string10real_allocEm(m, l1, int32(16))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 != 0 {
				v83 = int32(1)
				return v83
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(16)
				v17 = int32(0)
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 1))))
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 1))))
				if base.Ui32(int32(128)) <= base.Ui32((v17-v21)&v23) {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763512, 0, 4)))
					if v28 != 0 {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763504, 0, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763508, 0, 4)))
						base.MemoryCopy(m, v18+v30, v20+v33, v28)
					} else {
					}
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763524, 0, 4)))
					if v37 != 0 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763516, 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763520, 0, 4)))
						base.MemoryCopy(m, v18+v39, v20+v42, v37)
					} else {
					}
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763536, 0, 4)))
					if v46 != 0 {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763528, 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763532, 0, 4)))
						base.MemoryCopy(m, v18+v48, v20+v51, v46)
					} else {
					}
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763548, 0, 4)))
					if v55 != 0 {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763540, 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763544, 0, 4)))
						base.MemoryCopy(m, v18+v57, v20+v60, v55)
					} else {
					}
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763560, 0, 4)))
					if v64 == int32(0) {
						v83 = v17
						return v83
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763552, 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763556, 0, 4)))
						base.MemoryCopy(m, v18+v68, v20+v71, v64)
						return int32(0)
					}
				} else {
					v76 = int32(0)
					v77, v77__h = base.Simd_p_fx119(m, v20, v76, v18)
					v83 = v17
					return v83
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(16)
		v17 = int32(0)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 1))))
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 1))))
		if base.Ui32(int32(128)) <= base.Ui32((v17-v21)&v23) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763512, 0, 4)))
			if v28 != 0 {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763504, 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763508, 0, 4)))
				base.MemoryCopy(m, v18+v30, v20+v33, v28)
			} else {
			}
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763524, 0, 4)))
			if v37 != 0 {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763516, 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763520, 0, 4)))
				base.MemoryCopy(m, v18+v39, v20+v42, v37)
			} else {
			}
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763536, 0, 4)))
			if v46 != 0 {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763528, 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763532, 0, 4)))
				base.MemoryCopy(m, v18+v48, v20+v51, v46)
			} else {
			}
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763548, 0, 4)))
			if v55 != 0 {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763540, 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763544, 0, 4)))
				base.MemoryCopy(m, v18+v57, v20+v60, v55)
			} else {
			}
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763560, 0, 4)))
			if v64 == int32(0) {
				v83 = v17
				return v83
			} else {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763552, 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763556, 0, 4)))
				base.MemoryCopy(m, v18+v68, v20+v71, v64)
				return int32(0)
			}
		} else {
			v76 = int32(0)
			v77, v77__h = base.Simd_p_fx119(m, v20, v76, v18)
			v83 = v17
			return v83
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v104 int32
	_ = v104
	v4 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v5 == int32(1) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v8 == int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 484, 4)))
			if v12 == int32(0) {
				F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, l2)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v32, v32__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v31, int32(0), v32, v32__h)
					return int32(1)
				}
			} else {
				F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, l2)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v20 == int32(0) {
						v104 = int32(1)
						return v104
					} else {
						v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v25 = v23 | v24
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
						return int32(1)
					}
				}
			}
		} else {
			F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, l2)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v20 == int32(0) {
					v104 = int32(1)
					return v104
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v25 = v23 | v24
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
					return int32(1)
				}
			}
		}
	} else {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		if base.Ui32(int32(94)) < base.Ui32((v38-int32(1))&int32(255)) {
			v97 = int32(0)
			v98, v98__h = base.Simd_p_fx119(m, l1, v97, v37)
			v104 = v4
			return v104
		} else {
			v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
			if int32(0) <= v45 {
				v97 = int32(0)
				v98, v98__h = base.Simd_p_fx119(m, l1, v97, v37)
				v104 = v4
				return v104
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763512, 0, 4)))
				if v49 != 0 {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763508, 0, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763504, 0, 4)))
					base.MemoryCopy(m, v37+v51, l1+v54, v49)
				} else {
				}
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763524, 0, 4)))
				if v58 != 0 {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763520, 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763516, 0, 4)))
					base.MemoryCopy(m, v37+v60, l1+v63, v58)
				} else {
				}
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763536, 0, 4)))
				if v67 != 0 {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763532, 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763528, 0, 4)))
					base.MemoryCopy(m, v37+v69, l1+v72, v67)
				} else {
				}
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763548, 0, 4)))
				if v76 != 0 {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763544, 0, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763540, 0, 4)))
					base.MemoryCopy(m, v37+v78, l1+v81, v76)
				} else {
				}
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763560, 0, 4)))
				if v85 == int32(0) {
					v104 = v4
					return v104
				} else {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763556, 0, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763552, 0, 4)))
					base.MemoryCopy(m, v37+v89, l1+v92, v85)
					return int32(0)
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE12cmp_item_fbt3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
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
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l1, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))) = uint8(v12)
		v17 = int32(-1)
		if v12 != 0 {
			v76 = v17
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
			if v18&int32(1) != 0 {
				v76 = v17
			} else {
				v21 = int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = l0 + int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v7 + int32(15)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(40))), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763664, 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(32))), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763672, 0, 4)))
				v44 = F_memcmp(m, v36+v38, v38+v40, v43)
				mBase = m.M
				if v44 != 0 {
					v73 = v44
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763652, 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763660, 0, 4)))
					v51 = F_memcmp(m, v36+v46, v40+v46, v50)
					mBase = m.M
					if v51 != 0 {
						v73 = v51
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763640, 0, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763648, 0, 4)))
						v58 = F_memcmp(m, v36+v53, v40+v53, v57)
						mBase = m.M
						if v58 != 0 {
							v73 = v58
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763628, 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763636, 0, 4)))
							v65 = F_memcmp(m, v36+v60, v40+v60, v64)
							mBase = m.M
							if v65 != 0 {
								v73 = v65
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763616, 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763624, 0, 4)))
								v72 = F_memcmp(m, v36+v67, v40+v67, v71)
								mBase = m.M
								v73 = v72
							}
						}
					}
				}
				v76 = base.B2i32(v73 != int32(0))
			}
		}
		m.G0 = v7 + int32(48)
		return v76
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt12store_nativeERK6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763624, 0, 4)))
	if v7 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763620, 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763616, 0, 4)))
		base.MemoryCopy(m, v5+v9, v4+v12, v7)
	} else {
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763636, 0, 4)))
	if v16 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763632, 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763628, 0, 4)))
		base.MemoryCopy(m, v5+v18, v4+v21, v16)
	} else {
	}
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763648, 0, 4)))
	if v25 != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763644, 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763640, 0, 4)))
		base.MemoryCopy(m, v5+v27, v4+v30, v25)
	} else {
	}
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763660, 0, 4)))
	if v34 != 0 {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763656, 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763652, 0, 4)))
		base.MemoryCopy(m, v5+v36, v4+v39, v34)
	} else {
	}
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763672, 0, 4)))
	if v43 != 0 {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763668, 0, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763664, 0, 4)))
		base.MemoryCopy(m, v5+v45, v4+v48, v43)
	} else {
	}
	return int32(0)
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16058372)
	F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v22, int32(0), v23, v23__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE13Item_copy_fbtD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16914968)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v14 int32
	_ = v14
	var v18, v18__h uint64
	_, _ = v18, v18__h
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v5 != 0 {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v14 != 0 {
			return int32(1)
		} else {
			v18, v18__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l2, int32(16), v18, v18__h)
			base.Simd_p_v128_store(m, l2, int32(0), v18, v18__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
			return int32(0)
		}
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 876, 4)))
		v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 != 0 {
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v14 != 0 {
					return int32(1)
				} else {
					v18, v18__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l2, int32(16), v18, v18__h)
					base.Simd_p_v128_store(m, l2, int32(0), v18, v18__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
					return int32(0)
				}
			} else {
				return int32(1)
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE17Item_typecast_fbt18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(281474976710671)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v17 = v15 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v17)
		} else {
		}
		return int32(0)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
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
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v205 int32
	_ = v205
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v305 int32
	_ = v305
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v477 int32
	_ = v477
	var v478 int64
	_ = v478
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = base.AtomicLoad32_8u(m, int32(27748652), int32(0))
	if v22&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if v16 == int32(27748640) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v26 = F___cxa_guard_acquire(m, int32(27748652))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v26 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748640, 0, 4))) = int32(16910360)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27748652))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	m.G0 = v12 + int32(48)
	return v538
L9:
	;
	if v56 != 0 {
		goto L131
	} else {
		goto L132
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l0
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(17179869188)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 2))) = uint16(v42)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v77 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 2))) = uint16(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v12 + int32(30)
	goto L27
L13:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L16
L15:
	;
	v58 = int32(m.ExcTag)
	v59 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v62 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 152, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, l1, v51, v12+int32(8))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v65)
	goto L21
L19:
	;
	goto L20
L20:
	;
	{
		m.ExcTag = uint32(v58)
		m.ExcVals[0] = uint64(v59)
		m.ExcPending = 1
	}
	goto L1
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v504 != int32(1) {
		v538 = v497
		goto L8
	} else {
		goto L125
	}
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 148, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32) int32)(m, l1, v12+int32(8))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v497 = v464
	goto L26
L29:
	;
	v477 = int32(m.ExcTag)
	v478 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v481 == int32(1) {
		goto L117
	} else {
		goto L118
	}
L30:
	;
	if v92 == int32(0) {
		v497 = int32(1)
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v97 = m.G0
	v99 = v97 - int32(1072)
	m.G0 = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v101 != int32(18519724) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	m.G0 = v99 + int32(1072)
	goto L28
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))))
	if v106&int32(32) != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v388 != int32(4) {
		goto L104
	} else {
		goto L105
	}
L36:
	;
	if l2 == int32(0) {
		v464 = v319
		goto L32
	} else {
		goto L93
	}
L37:
	;
	v110 = v99 + int32(32)
	v117 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v99+int32(560), int32(18519836), v110, int32(16), v101, v105, v104, v104)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L29
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v219 = int32(0)
	if base.Ui32(v104-int32(16)) < base.Ui32(int32(-9)) {
		goto L68
	} else {
		goto L69
	}
L40:
	;
	v119 = int32(0)
	if base.Ui32(v117-int32(16)) < base.Ui32(int32(-9)) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v319 = v218
	goto L36
L42:
	;
	v218 = int32(1)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	if v129 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v218 = v205
	goto L41
L46:
	;
	if v190&int32(255) == int32(46) {
		goto L63
	} else {
		goto L64
	}
L47:
	;
	v188 = v119
	v189 = v119
	v190 = v119
	goto L46
L48:
	;
	goto L49
L49:
	;
	v137 = int32(0)
	v138 = v99 + int32(33)
	v139 = v129
	v140 = v119
	v141 = v119
	goto L50
L50:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v145)), 1, 1))))
	if v147&int32(4) != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v188 = v177
	v189 = v178
	v190 = v139
	goto L46
L52:
	;
	if base.Ui32(v110+v117) <= base.Ui32(v138) {
		v188 = v177
		v189 = v178
		v190 = v139
		goto L46
	} else {
		goto L61
	}
L53:
	;
	v150 = int32(1)
	if int32(2) < v137 {
		v205 = v150
		goto L45
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v163 = int32(1)
	if v139 != int32(46) {
		v205 = v163
		goto L45
	} else {
		goto L58
	}
L56:
	;
	v158 = base.I32_extend8_s(v139) + v140*int32(10) - int32(48)
	if int32(255) < v158 {
		v205 = v150
		goto L45
	} else {
		goto L57
	}
L57:
	;
	v177 = v158
	v178 = v141
	v179 = v137 + int32(1)
	goto L52
L58:
	;
	if v137 == int32(0) {
		v205 = v163
		goto L45
	} else {
		goto L59
	}
L59:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v141)), 0, 1))) = uint8(v140)
	if int32(2) < v141 {
		v205 = v163
		goto L45
	} else {
		goto L60
	}
L60:
	;
	v174 = int32(0)
	v177 = v174
	v178 = v141 + int32(1)
	v179 = v174
	goto L52
L61:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	if v181 != 0 {
		v137 = v179
		v138 = v138 + int32(1)
		v139 = v181
		v140 = v177
		v141 = v178
		goto L50
	} else {
		goto L62
	}
L62:
	;
	goto L51
L63:
	;
	v218 = int32(1)
	goto L41
L64:
	;
	goto L65
L65:
	;
	if v189 != int32(3) {
		v205 = int32(1)
		goto L45
	} else {
		goto L66
	}
L66:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v188)
	v205 = int32(0)
	goto L45
L67:
	;
	v319 = v318
	goto L36
L68:
	;
	v318 = int32(1)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v229 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v318 = v305
	goto L67
L72:
	;
	if v290&int32(255) == int32(46) {
		goto L89
	} else {
		goto L90
	}
L73:
	;
	v288 = v219
	v289 = v219
	v290 = v219
	goto L72
L74:
	;
	goto L75
L75:
	;
	v237 = int32(0)
	v238 = v105 + int32(1)
	v239 = v229
	v240 = v219
	v241 = v219
	goto L76
L76:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v245)), 1, 1))))
	if v247&int32(4) != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v288 = v277
	v289 = v278
	v290 = v239
	goto L72
L78:
	;
	if base.Ui32(v105+v104) <= base.Ui32(v238) {
		v288 = v277
		v289 = v278
		v290 = v239
		goto L72
	} else {
		goto L87
	}
L79:
	;
	v250 = int32(1)
	if int32(2) < v237 {
		v305 = v250
		goto L71
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v263 = int32(1)
	if v239 != int32(46) {
		v305 = v263
		goto L71
	} else {
		goto L84
	}
L82:
	;
	v258 = base.I32_extend8_s(v239) + v240*int32(10) - int32(48)
	if int32(255) < v258 {
		v305 = v250
		goto L71
	} else {
		goto L83
	}
L83:
	;
	v277 = v258
	v278 = v241
	v279 = v237 + int32(1)
	goto L78
L84:
	;
	if v237 == int32(0) {
		v305 = v263
		goto L71
	} else {
		goto L85
	}
L85:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v241)), 0, 1))) = uint8(v240)
	if int32(2) < v241 {
		v305 = v263
		goto L71
	} else {
		goto L86
	}
L86:
	;
	v274 = int32(0)
	v277 = v274
	v278 = v241 + int32(1)
	v279 = v274
	goto L78
L87:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	if v281 != 0 {
		v237 = v279
		v238 = v238 + int32(1)
		v239 = v281
		v240 = v277
		v241 = v278
		goto L76
	} else {
		goto L88
	}
L88:
	;
	goto L77
L89:
	;
	v318 = int32(1)
	goto L67
L90:
	;
	goto L91
L91:
	;
	if v289 != int32(3) {
		v305 = int32(1)
		goto L71
	} else {
		goto L92
	}
L92:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v288)
	v305 = int32(0)
	goto L71
L93:
	;
	if v319 == int32(0) {
		v464 = v319
		goto L32
	} else {
		goto L94
	}
L94:
	;
	v324 = m.G1
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+int32(372))), 0, 4)))
	goto L95
L95:
	;
	v328 = int32(1)
	v331 = base.AtomicLoad32_8u(m, int32(27748652), int32(0))
	if v331&v328 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 4)))
	v351 = v99 + int32(36)
	v353 = int32(512)
	base.MemoryFill(m, v351, int32(0), v353)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 32, 4))) = int32(16058220)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 548, 4))) = v357
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 552, 4))) = v359
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 556, 4))) = v361
	v364 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v351, v353, v357, v359, v361)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L29
	} else {
		goto L101
	}
L97:
	;
	v335 = F___cxa_guard_acquire(m, int32(27748652))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L29
	} else {
		goto L98
	}
L98:
	;
	if v335 == int32(0) {
		goto L96
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748640, 0, 4))) = int32(16910360)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27748652))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L29
	} else {
		goto L100
	}
L100:
	;
	goto L96
L101:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 40, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 2516, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4))) = v351
	v380 = m.T0[v368].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v99+int32(560), int32(512), v371, v99+int32(16))
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L29
	} else {
		goto L102
	}
L102:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v327, int32(1), int32(1292), v99+int32(560))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L29
	} else {
		goto L103
	}
L103:
	;
	v464 = v328
	goto L32
L104:
	;
	v391 = int32(1)
	if l2 == int32(0) {
		v464 = v391
		goto L32
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v456
	v464 = int32(0)
	goto L32
L107:
	;
	v394 = m.G1
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+int32(372))), 0, 4)))
	goto L108
L108:
	;
	v400 = base.AtomicLoad32_8u(m, int32(27748652), int32(0))
	if v400&int32(1) != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 4)))
	v420 = v99 + int32(36)
	v422 = int32(512)
	base.MemoryFill(m, v420, int32(0), v422)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 32, 4))) = int32(16058220)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 548, 4))) = v426
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 552, 4))) = v428
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 556, 4))) = v430
	v433 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v420, v422, v426, v428, v430)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L29
	} else {
		goto L114
	}
L110:
	;
	v404 = F___cxa_guard_acquire(m, int32(27748652))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L29
	} else {
		goto L111
	}
L111:
	;
	if v404 == int32(0) {
		goto L109
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748640, 0, 4))) = int32(16910360)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27748652))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L29
	} else {
		goto L113
	}
L113:
	;
	goto L109
L114:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 40, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 2516, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v420
	v447 = m.T0[v437].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v99+int32(560), int32(512), v440, v99)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L29
	} else {
		goto L115
	}
L115:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v397, int32(1), int32(1292), v99+int32(560))
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L29
	} else {
		goto L116
	}
L116:
	;
	v464 = v391
	goto L32
L117:
	;
	v484 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v484)
	goto L120
L118:
	;
	goto L119
L119:
	;
	{
		m.ExcTag = uint32(v477)
		m.ExcVals[0] = uint64(v478)
		m.ExcPending = 1
	}
	goto L1
L120:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v486)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L1
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	v507 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v507)
	goto L126
L126:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v509)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L1
	} else {
		goto L130
	}
L129:
	;
	v538 = v497
	goto L8
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v523 != int32(1) {
		v538 = v56
		goto L8
	} else {
		goto L134
	}
L132:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v518 == l0 {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v520
	goto L131
L134:
	;
	v526 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v526)
	goto L135
L135:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v528)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v538 = v56
	goto L8
L137:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L1
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt12store_nativeERK6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = v5
	return int32(0)
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l3 == int32(18519724) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 60, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v10
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 52, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			return v16
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE13Item_copy_fbtD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16920848)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE17Item_typecast_fbt10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v8+int32(15), v14, v10)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))) = uint8(v16)
		if v16 == int32(0) {
			v26 = F__ZN13Binary_string4copyEPKcm(m, l2, v8+int32(15), int32(16))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				m.G0 = v8 + int32(32)
				return v28
			}
		} else {
			v28 = v10
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
			m.G0 = v8 + int32(32)
			return v28
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt10val_nativeEP6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v4) <= base.Ui32(int32(15)) {
		v9 = F__ZN13Binary_string10real_allocEm(m, l1, int32(16))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 != 0 {
				v23 = int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(16)
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v18 = int32(0)
				v19, v19__h = base.Simd_p_fx119(m, v17, v18, v16)
				v23 = v18
			}
			return v23
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(16)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = int32(0)
		v19, v19__h = base.Simd_p_fx119(m, v17, v18, v16)
		v23 = v18
		return v23
	}
}
