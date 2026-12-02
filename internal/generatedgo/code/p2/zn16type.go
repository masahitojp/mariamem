package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE6in_fbt3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v9 + l1<<(uint(int32(4))%32)
	v16 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l2, int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20, v20__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v12, int32(0), v20, v20__h)
		} else {
			base.Simd_p_fx473(m, v7, v12)
		}
		m.G0 = v7 + int32(32)
		return v16
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE6in_fbt9get_valueEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l1, int32(1))
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v20 = int32(28)
			base.Simd_p_fx474(m, v7, l0)
			v24 = l0 + v20
		} else {
			v24 = int32(0)
		}
		m.G0 = v7 + int32(32)
		return v24
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt10store_textEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v325, v325__h uint64
	_, _ = v325, v325__h
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))))
	if v10&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 547, 1))) = uint8(v337)
	base.MemoryFill(m, v8+int32(4), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 520, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 516, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16058220)
	v351 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m, l0, v8+int32(531), v8)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L5
	} else {
		goto L75
	}
L2:
	;
	v14 = v8 + int32(531)
	v19 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v8+int32(548), int32(18519836), v8, int32(37), l3, l1, l2, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v180 = v8 + int32(531)
	if base.Ui32(l2) < base.Ui32(int32(32)) {
		goto L43
	} else {
		goto L44
	}
L5:
	;
	return int32(0)
L6:
	;
	if base.Ui32(v19) < base.Ui32(int32(32)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v337 = v178
	goto L1
L8:
	;
	goto L7
L9:
	;
	v167, v167__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(0), v167, v167__h)
	v178 = int32(1)
	goto L8
L10:
	;
	v29 = v8 + v19
	v31 = v8
	v33 = int32(0)
	goto L11
L11:
	;
	if base.Ui32(v29) <= base.Ui32(v31) {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(v145) < base.Ui32(v29) {
		goto L9
	} else {
		goto L39
	}
L13:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if base.Ui32((v39-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v60 = int32(208)
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v62 = v31 + int32(1)
	if base.Ui32(v29) <= base.Ui32(v62) {
		v78 = v62
		goto L18
	} else {
		goto L19
	}
L15:
	;
	if base.Ui32((v39-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v60 = int32(169)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(int32(5)) < base.Ui32((v39-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v60 = int32(201)
	goto L14
L18:
	;
	if base.Ui32(v29) <= base.Ui32(v78) {
		goto L9
	} else {
		goto L24
	}
L19:
	;
	v65 = v62
	goto L20
L20:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v71 != int32(45) {
		v78 = v65
		goto L18
	} else {
		goto L22
	}
L21:
	;
	v78 = v29
	goto L18
L22:
	;
	v75 = v65 + int32(1)
	if v75 != v29 {
		v65 = v75
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if base.Ui32((v87-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v108 = int32(208)
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v113 = v108 + (v87 + (v39+v60)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v33)), 0, 1))) = uint8(v113)
	v116 = v78 + int32(1)
	if v33 != int32(15) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	if base.Ui32((v87-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v108 = int32(169)
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(int32(5)) < base.Ui32((v87-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v108 = int32(201)
	goto L25
L29:
	;
	if base.Ui32(v29) <= base.Ui32(v116) {
		v134 = v116
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v145 = v116
	goto L31
L31:
	;
	goto L12
L32:
	;
	v141 = v33 + int32(1)
	if v141 != int32(16) {
		v31 = v134
		v33 = v141
		goto L11
	} else {
		goto L38
	}
L33:
	;
	v121 = v116
	goto L34
L34:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v127 != int32(45) {
		v134 = v121
		goto L32
	} else {
		goto L36
	}
L35:
	;
	v134 = v29
	goto L32
L36:
	;
	v131 = v121 + int32(1)
	if v131 != v29 {
		v121 = v131
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v145 = v134
	goto L31
L39:
	;
	v152 = int32(0)
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 1))))
	if base.Ui32(v153&(v152-v155)) < base.Ui32(int32(128)) {
		v178 = v152
		goto L8
	} else {
		goto L40
	}
L40:
	;
	goto L9
L41:
	;
	v337 = v336
	goto L1
L42:
	;
	goto L41
L43:
	;
	v325, v325__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v180, int32(0), v325, v325__h)
	v336 = int32(1)
	goto L42
L44:
	;
	v187 = l1 + l2
	v189 = l1
	v191 = int32(0)
	goto L45
L45:
	;
	if base.Ui32(v187) <= base.Ui32(v189) {
		goto L43
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v303) < base.Ui32(v187) {
		goto L43
	} else {
		goto L73
	}
L47:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if base.Ui32((v197-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v218 = int32(208)
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v220 = v189 + int32(1)
	if base.Ui32(v187) <= base.Ui32(v220) {
		v236 = v220
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if base.Ui32((v197-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v218 = int32(169)
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(int32(5)) < base.Ui32((v197-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v218 = int32(201)
	goto L48
L52:
	;
	if base.Ui32(v187) <= base.Ui32(v236) {
		goto L43
	} else {
		goto L58
	}
L53:
	;
	v223 = v220
	goto L54
L54:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	if v229 != int32(45) {
		v236 = v223
		goto L52
	} else {
		goto L56
	}
L55:
	;
	v236 = v187
	goto L52
L56:
	;
	v233 = v223 + int32(1)
	if v233 != v187 {
		v223 = v233
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
	if base.Ui32((v245-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v266 = int32(208)
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v271 = v266 + (v245 + (v197+v218)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v191)), 0, 1))) = uint8(v271)
	v274 = v236 + int32(1)
	if v191 != int32(15) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if base.Ui32((v245-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v266 = int32(169)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(int32(5)) < base.Ui32((v245-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v266 = int32(201)
	goto L59
L63:
	;
	if base.Ui32(v187) <= base.Ui32(v274) {
		v292 = v274
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v303 = v274
	goto L65
L65:
	;
	goto L46
L66:
	;
	v299 = v191 + int32(1)
	if v299 != int32(16) {
		v189 = v292
		v191 = v299
		goto L45
	} else {
		goto L72
	}
L67:
	;
	v279 = v274
	goto L68
L68:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))))
	if v285 != int32(45) {
		v292 = v279
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v292 = v187
	goto L66
L70:
	;
	v289 = v279 + int32(1)
	if v289 != v187 {
		v279 = v289
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v303 = v292
	goto L65
L73:
	;
	v310 = int32(0)
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 6, 1))))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 1))))
	if base.Ui32(v311&(v310-v313)) < base.Ui32(int32(128)) {
		v336 = v310
		goto L42
	} else {
		goto L74
	}
L74:
	;
	goto L43
L75:
	;
	m.G0 = v8 + int32(560)
	return v351
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt12store_binaryEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	v11 = base.B2i32(l2 != int32(16))
	if v11 == int32(0) {
		base.Simd_p_fx472(m, l1, v8)
	} else {
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 1))) = uint8(v11)
	base.MemoryFill(m, v8+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 532, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 528, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(16058220)
	v34 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m, l0, v8+int32(536), v8+int32(8))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(560)
		return v34
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40 int32
	_ = v40
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l3, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))) = uint8(v12)
		v17 = int32(0)
		if v12 != 0 {
			v40 = v17
			m.G0 = v7 + int32(32)
			return v40
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v20 = F_alloc_root(m, v18, int32(100))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v20 == int32(0) {
					v40 = v17
				} else {
					v30 = F__ZN4ItemC2EP3THD(m, v20, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16925448)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = int32(16926320)
					base.Simd_p_fx200(m, v7, v30)
					v40 = v30
				}
				m.G0 = v7 + int32(32)
				return v40
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE12cmp_item_fbt9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22, v22__h uint64
	_, _ = v22, v22__h
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(28))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18519724)
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16938576)
			v22, v22__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(9), v22, v22__h)
		} else {
		}
		return v6
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE13Item_fbt_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v18 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v10+int32(15), v16, v12)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))) = uint8(v18)
		if v18 != 0 {
			v77 = v12
			v79 = v3
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v77)
			m.G0 = v10 + int32(32)
			return v79
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v26 = l1 + int32(4)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v27) <= base.Ui32(int32(36)) {
				v31 = F__ZN13Binary_string10real_allocEm(m, v26, int32(37))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v77 = v12
						v79 = v3
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v37 = v33
						v38 = int32(680)
						v39 = v3
						for {
							v42 = int32(15)
							v44 = v10 + v42 + v39
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v45)>>(uint(int32(4))%32)))), 9690432, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v48)
							v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&v42+int32(9690432))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))) = uint8(v55)
							if v38&int32(1) != 0 {
								v59 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))) = uint8(v59)
								v65 = v37 + int32(3)
							} else {
								v65 = v37 + int32(2)
							}
							v66 = int32(1)
							v69 = v39 + v66
							if v69 != int32(16) {
								v37 = v65
								v38 = int32(base.Ui32(v38) >> (uint(v66) % 32))
								v39 = v69
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
						v77 = int32(0)
						v79 = l1
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v77)
					m.G0 = v10 + int32(32)
					return v79
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v37 = v33
				v38 = int32(680)
				v39 = v3
				for {
					v42 = int32(15)
					v44 = v10 + v42 + v39
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v45)>>(uint(int32(4))%32)))), 9690432, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v48)
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&v42+int32(9690432))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))) = uint8(v55)
					if v38&int32(1) != 0 {
						v59 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))) = uint8(v59)
						v65 = v37 + int32(3)
					} else {
						v65 = v37 + int32(2)
					}
					v66 = int32(1)
					v69 = v39 + v66
					if v69 != int32(16) {
						v37 = v65
						v38 = int32(base.Ui32(v38) >> (uint(v66) % 32))
						v39 = v69
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
				v77 = int32(0)
				v79 = l1
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v77)
				m.G0 = v10 + int32(32)
				return v79
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE17Item_typecast_fbt18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(281474976710692)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v10)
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
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE13Item_copy_fbt10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v5 != 0 {
		v12 = int32(1)
		return v12
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		v8 = F__ZN13Binary_string4copyEPKcm(m, l2, v6, v7)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			v12 = v8
			return v12
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE13Item_copy_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v9 != 0 {
		v37 = v3
		m.G0 = v7 + int32(16)
		return v37
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		if v10 != int32(4) {
			v37 = v3
			m.G0 = v7 + int32(16)
			return v37
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v17)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v14
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v20) <= base.Ui32(int32(15)) {
				v26 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(16))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					if v26 != 0 {
						v37 = v3
						m.G0 = v7 + int32(16)
						return v37
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v33 = F__ZNK5Inet49to_stringEPcm(m, v7+int32(8), v32)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v33
							v37 = l1
							m.G0 = v7 + int32(16)
							return v37
						}
					}
				}
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v33 = F__ZNK5Inet49to_stringEPcm(m, v7+int32(8), v32)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v33
					v37 = l1
					m.G0 = v7 + int32(16)
					return v37
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE17Item_typecast_fbt5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F__ZN6String6appendEPKcm(m, l1, int32(8895441), int32(5))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 296, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, v14, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v21 = F__ZN6String6appendEPKcm(m, l1, int32(8917630), int32(4))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v25 = base.AtomicLoad32_8u(m, int32(27748652), int32(0))
				if v25&int32(1) != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748648, 0, 4)))
					v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						v48 = int32(41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
						v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				} else {
					v29 = F___cxa_guard_acquire(m, int32(27748652))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						if v29 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748648, 0, 4)))
							v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								v48 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
								v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return
								} else {
									m.G0 = v7 + int32(16)
									return
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748640, 0, 4))) = int32(16910360)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8))) = int64(0)
							F___cxa_guard_release(m, int32(27748652))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748648, 0, 4)))
								v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									v48 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
									v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return
									} else {
										m.G0 = v7 + int32(16)
										return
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
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt10store_textEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v111 int32
	_ = v111
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v213 int32
	_ = v213
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	v8 = m.G0
	v10 = v8 - int32(560)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))))
	if v12&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 544, 1))) = uint8(v227)
	base.MemoryFill(m, v10+int32(4), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 524, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 520, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 516, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16058220)
	if v227 != 0 {
		goto L60
	} else {
		goto L61
	}
L2:
	;
	v16 = v10 + int32(540)
	v21 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v10+int32(548), int32(18519836), v10, int32(16), l3, l1, l2, l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v126 = v10 + int32(540)
	v127 = int32(0)
	if base.Ui32(l2-int32(16)) < base.Ui32(int32(-9)) {
		goto L34
	} else {
		goto L35
	}
L5:
	;
	return int32(0)
L6:
	;
	v25 = int32(0)
	if base.Ui32(v21-int32(16)) < base.Ui32(int32(-9)) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v227 = v124
	goto L1
L8:
	;
	v124 = int32(1)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	if v35 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v124 = v111
	goto L7
L12:
	;
	if v96&int32(255) == int32(46) {
		goto L29
	} else {
		goto L30
	}
L13:
	;
	v94 = v25
	v95 = v25
	v96 = v25
	goto L12
L14:
	;
	goto L15
L15:
	;
	v43 = int32(0)
	v44 = v10 + int32(1)
	v45 = v35
	v46 = v25
	v47 = v25
	goto L16
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v51)), 1, 1))))
	if v53&int32(4) != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v94 = v83
	v95 = v84
	v96 = v45
	goto L12
L18:
	;
	if base.Ui32(v10+v21) <= base.Ui32(v44) {
		v94 = v83
		v95 = v84
		v96 = v45
		goto L12
	} else {
		goto L27
	}
L19:
	;
	v56 = int32(1)
	if int32(2) < v43 {
		v111 = v56
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v69 = int32(1)
	if v45 != int32(46) {
		v111 = v69
		goto L11
	} else {
		goto L24
	}
L22:
	;
	v64 = base.I32_extend8_s(v45) + v46*int32(10) - int32(48)
	if int32(255) < v64 {
		v111 = v56
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v83 = v64
	v84 = v47
	v85 = v43 + int32(1)
	goto L18
L24:
	;
	if v43 == int32(0) {
		v111 = v69
		goto L11
	} else {
		goto L25
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v47)), 0, 1))) = uint8(v46)
	if int32(2) < v47 {
		v111 = v69
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v80 = int32(0)
	v83 = v80
	v84 = v47 + int32(1)
	v85 = v80
	goto L18
L27:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v87 != 0 {
		v43 = v85
		v44 = v44 + int32(1)
		v45 = v87
		v46 = v83
		v47 = v84
		goto L16
	} else {
		goto L28
	}
L28:
	;
	goto L17
L29:
	;
	v124 = int32(1)
	goto L7
L30:
	;
	goto L31
L31:
	;
	if v95 != int32(3) {
		v111 = int32(1)
		goto L11
	} else {
		goto L32
	}
L32:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))) = uint8(v94)
	v111 = int32(0)
	goto L11
L33:
	;
	v227 = v226
	goto L1
L34:
	;
	v226 = int32(1)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v137 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v226 = v213
	goto L33
L38:
	;
	if v198&int32(255) == int32(46) {
		goto L55
	} else {
		goto L56
	}
L39:
	;
	v196 = v127
	v197 = v127
	v198 = v127
	goto L38
L40:
	;
	goto L41
L41:
	;
	v145 = int32(0)
	v146 = l1 + int32(1)
	v147 = v137
	v148 = v127
	v149 = v127
	goto L42
L42:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v153)), 1, 1))))
	if v155&int32(4) != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v196 = v185
	v197 = v186
	v198 = v147
	goto L38
L44:
	;
	if base.Ui32(l1+l2) <= base.Ui32(v146) {
		v196 = v185
		v197 = v186
		v198 = v147
		goto L38
	} else {
		goto L53
	}
L45:
	;
	v158 = int32(1)
	if int32(2) < v145 {
		v213 = v158
		goto L37
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v171 = int32(1)
	if v147 != int32(46) {
		v213 = v171
		goto L37
	} else {
		goto L50
	}
L48:
	;
	v166 = base.I32_extend8_s(v147) + v148*int32(10) - int32(48)
	if int32(255) < v166 {
		v213 = v158
		goto L37
	} else {
		goto L49
	}
L49:
	;
	v185 = v166
	v186 = v149
	v187 = v145 + int32(1)
	goto L44
L50:
	;
	if v145 == int32(0) {
		v213 = v171
		goto L37
	} else {
		goto L51
	}
L51:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v149)), 0, 1))) = uint8(v148)
	if int32(2) < v149 {
		v213 = v171
		goto L37
	} else {
		goto L52
	}
L52:
	;
	v182 = int32(0)
	v185 = v182
	v186 = v149 + int32(1)
	v187 = v182
	goto L44
L53:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v189 != 0 {
		v145 = v187
		v146 = v146 + int32(1)
		v147 = v189
		v148 = v185
		v149 = v186
		goto L42
	} else {
		goto L54
	}
L54:
	;
	goto L43
L55:
	;
	v226 = int32(1)
	goto L33
L56:
	;
	goto L57
L57:
	;
	if v197 != int32(3) {
		v213 = int32(1)
		goto L37
	} else {
		goto L58
	}
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 3, 1))) = uint8(v196)
	v213 = int32(0)
	goto L37
L59:
	;
	m.G0 = v10 + int32(560)
	return v266
L60:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v239 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	goto L62
L62:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v263
	v266 = int32(0)
	goto L59
L63:
	;
	F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L5
	} else {
		goto L70
	}
L64:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 484, 4)))
	if v243 == int32(0) {
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v246 = int32(1)
	F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L5
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v249 == int32(0) {
		v266 = v246
		goto L59
	} else {
		goto L69
	}
L69:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v254 = v252 | v253
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v254)
	v266 = v246
	goto L59
L70:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(0)
	v266 = int32(1)
	goto L59
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(8), l3, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v12)
		v17 = int32(0)
		if v12 != 0 {
			v38 = v17
			m.G0 = v7 + int32(16)
			return v38
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v20 = F_alloc_root(m, v18, int32(88))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v20 == int32(0) {
					v38 = v17
				} else {
					v30 = F__ZN4ItemC2EP3THD(m, v20, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16911936)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = int32(16912808)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 84, 4))) = v35
					v38 = v30
				}
				m.G0 = v7 + int32(16)
				return v38
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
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
	v3 = int32(1)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v5 != 0 {
		v11 = v3
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
		if v6 != 0 {
			v11 = v3
		} else {
			v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))))
			if v7 != 0 {
				v11 = v3
			} else {
				v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3, 1))))
				v11 = base.B2i32(v8 != int32(0))
			}
		}
	}
	return v11
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE12cmp_item_fbt9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22, v22__h uint64
	_, _ = v22, v22__h
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(28))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18519724)
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16921796)
			v22, v22__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(9), v22, v22__h)
		} else {
		}
		return v6
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE13Item_fbt_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v17 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v9+int32(15), v15, v11)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 31, 1))) = uint8(v17)
		if v17 != 0 {
			v39 = v11
			v40 = v3
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
			m.G0 = v9 + int32(32)
			return v40
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v24) <= base.Ui32(int32(39)) {
				v30 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(40))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						v39 = v11
						v40 = v3
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
						m.G0 = v9 + int32(32)
						return v40
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v35 = F__ZNK5Inet69to_stringEPcm(m, v9+int32(15), v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v35
							v39 = int32(0)
							v40 = l1
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
							m.G0 = v9 + int32(32)
							return v40
						}
					}
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v35 = F__ZNK5Inet69to_stringEPcm(m, v9+int32(15), v34)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v35
					v39 = int32(0)
					v40 = l1
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
					m.G0 = v9 + int32(32)
					return v40
				}
			}
		}
	}
}
