package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK23Type_handler_hex_hybrid31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	v10 = l4 + int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if l0 == v11 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(6)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	v20 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))) = uint16(v20)
	v22 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))) = uint8(v22)
	if v19&int32(4096) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v80 = F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m, v10, l2, l5, l6)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L12
	} else {
		goto L22
	}
L4:
	;
	v28 = int32(223)
	goto L6
L5:
	;
	v28 = int32(255)
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = v28
	v30 = int32(0)
	if l6 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v32 = v30
	v37 = l5
	v38 = l6
	goto L10
L8:
	;
	v60 = v30
	v68 = v13
	goto L9
L9:
	;
	v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 88, 4))))
	v71 = v69 * base.I64_extend_i32_u(v60)
	if base.I32_wrap_i64(int64(base.Ui64(v71)>>(uint(int64(32))%64))) != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	v60 = v53
	v68 = v59
	goto L9
L12:
	;
	return int32(0)
L13:
	;
	if base.Ui32(v32) < base.Ui32(v43) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	v53 = v32
	goto L16
L16:
	;
	v58 = v38 - int32(1)
	if v58 != 0 {
		v32 = v53
		v37 = v37 + int32(4)
		v38 = v58
		goto L10
	} else {
		goto L18
	}
L17:
	;
	v53 = v51
	goto L16
L18:
	;
	goto L11
L19:
	;
	v76 = int32(-1)
	goto L21
L20:
	;
	v76 = base.I32_wrap_i64(v71)
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v76
	return int32(0)
L22:
	;
	return v80
}
func F__ZNK23Type_handler_int_result11dyncol_typeEPK19Type_all_attributes(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
	if v5 != 0 {
		v6 = int32(2)
	} else {
		v6 = int32(1)
	}
	return v6
}
func F__ZNK23Type_handler_int_result30make_const_item_for_comparisonEP3THDP4ItemPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		if v15 == int32(1) {
			v19 = F_alloc_root(m, v14, int32(84))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v19 == int32(0) {
					return int32(0)
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
					v67 = F__ZN4ItemC2EP3THD(m, v19, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 80, 4))) = int32(16281048)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(16280172)
					v72 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 74, 1))) = uint8(v72)
					if v66 != 0 {
						v75 = v66
					} else {
						v75 = int32(8761110)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 52, 4))) = v75
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = int32(0)
					v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 68, 2))))
					v81 = v79 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 68, 2))) = uint16(v81)
					v83 = F_strlen(m, v75)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 8))) = int64(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4))) = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 56, 4))) = v83
					return v67
				}
			}
		} else {
			v28 = F_alloc_root(m, v14, int32(96))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v28 == int32(0) {
					return int32(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
					v42 = F__ZN4ItemC2EP3THD(m, v28, l1)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = int32(18522012)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = v10
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4))) = int32(16267728)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16266852)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = v41
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v40
					if v41 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = int32(0)
						return v42
					} else {
						v59 = F_strlen(m, v41)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = v59
						return v42
					}
				}
			}
		}
	}
}
func F__ZNK23Type_handler_int_result34Item_func_minus_fix_length_and_decEP15Item_func_minus(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10, 1))))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 10, 1))))
	v8 = v5 | v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 912, 4)))
	m.T0[v11].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v16)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4)))
		v23 = base.I32_div_u_s(v20, v22)
		v25 = base.B2i32(base.Ui32(v23) < base.Ui32(int32(10)))
		if base.Ui32(v23) < base.Ui32(int32(10)) {
			v26 = int32(18769788)
		} else {
			v26 = int32(18769812)
		}
		if base.Ui32(v23) < base.Ui32(int32(10)) {
			v29 = int32(18769716)
		} else {
			v29 = int32(18769752)
		}
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
		if v30 != 0 {
			v31 = v26
		} else {
			v31 = v29
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v31
		F__ZN15Item_func_minus17fix_unsigned_flagEv(m, l1)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZNK23Type_handler_int_result35Item_func_hybrid_field_type_val_strEP27Item_func_hybrid_field_typeP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 880, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v11 != 0 {
			v17 = int32(0)
			return v17
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v15 = F__ZN6String7set_intExbPK15charset_info_st(m, l2, v7, v13, v14)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = l2
				return v17
			}
		}
	}
}
func F__ZNK23Type_handler_int_result39Item_func_hybrid_field_type_val_decimalEP27Item_func_hybrid_field_typeP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	var v72 int32
	_ = v72
	var v76 int64
	_ = v76
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v102 int64
	_ = v102
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v127 int64
	_ = v127
	var v133 int64
	_ = v133
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v173 int64
	_ = v173
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v212 int32
	_ = v212
	var v215 int64
	_ = v215
	var v216 int32
	_ = v216
	var v221 int64
	_ = v221
	var v222 int64
	_ = v222
	var v225 int64
	_ = v225
	var v226 int64
	_ = v226
	var v232 int64
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int64
	_ = v244
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v258 int64
	_ = v258
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v267 int64
	_ = v267
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v291 int64
	_ = v291
	var v298 int32
	_ = v298
	var v302 int64
	_ = v302
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int64
	_ = v325
	var v328 int64
	_ = v328
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	var v344 int64
	_ = v344
	var v345 int32
	_ = v345
	var v350 int64
	_ = v350
	var v352 int64
	_ = v352
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v361 int64
	_ = v361
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v376 int64
	_ = v376
	var v383 int64
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v416 int64
	_ = v416
	var v423 int32
	_ = v423
	var v427 int64
	_ = v427
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v452 int64
	_ = v452
	var v455 int64
	_ = v455
	var v459 int32
	_ = v459
	var v460 int64
	_ = v460
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v470 int64
	_ = v470
	var v472 int32
	_ = v472
	var v477 int64
	_ = v477
	var v479 int64
	_ = v479
	var v480 int64
	_ = v480
	var v482 int64
	_ = v482
	var v488 int64
	_ = v488
	var v493 int32
	_ = v493
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v514 int32
	_ = v514
	var v517 int64
	_ = v517
	var v525 int64
	_ = v525
	var v528 int64
	_ = v528
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 880, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v11 != 0 {
			v549 = int32(0)
			return v549
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
			if v13 != 0 {
				v14 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v14)
				if v7 != int64(0) {
					v24 = int32(1)
					if base.Ui64(int64(1000000000)) <= base.Ui64(v7) {
						v30 = v24
						v31 = v7
						for {
							v36 = base.I64_div_u_s(v31, int64(1000000000))
							v38 = v30 + int32(1)
							if base.Ui64(int64(999999999999999999)) < base.Ui64(v31) {
								v30 = v38
								v31 = v36
								continue
							} else {
								break
							}
							break
						}
						v44 = v38
						v45 = v36
					} else {
						v44 = v24
						v45 = v7
					}
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if v49 < v44 {
						v52 = v49
						v53 = int32(2)
					} else {
						v52 = v44
						v53 = v14
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
					v56 = int32(9)
					v59 = v52*v56 - v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v59
					if v45 != int64(0) {
						v65 = v59
						v67 = v45
						for {
							v72 = v65 + int32(1)
							v76 = base.I64_div_u_s(v67, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v67) {
								v65 = v72
								v67 = v76
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v72
					} else {
					}
					if v52 == int32(0) {
					} else {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v91 = v88 + v52<<(uint(int32(2))%32)
						if v52&int32(1) == int32(0) {
							v106 = v91
							v107 = v7
							v108 = v52
						} else {
							v97 = v91 - int32(4)
							v99 = base.I64_div_u_s(v7, int64(1000000000))
							v102 = v99*int64(3294967296) + v7
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = uint32(v102)
							v106 = v97
							v107 = v99
							v108 = v52 - int32(1)
						}
						if v52 == int32(1) {
						} else {
							v115 = v106 - int32(8)
							v117 = v107
							v118 = v108
							for {
								v122 = base.I64_div_u_s(v117, int64(1000000000))
								v124 = base.I64_div_u_s(v117, int64(1000000000000000000))
								v125 = int64(3294967296)
								v127 = v122 + v124*v125
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = uint32(v127)
								v133 = v122*v125 + v117
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(4))), 0, 4))) = uint32(v133)
								v138 = v118 - int32(2)
								if v138 != 0 {
									v115 = v115 - int32(8)
									v117 = v124
									v118 = v138
									continue
								} else {
									break
								}
								break
							}
						}
					}
					v163 = v53
				} else {
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v148 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v148
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v148)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
					v163 = v148
				}
				v541 = v163
			} else {
				v164 = int32(0)
				v173 = int64(base.Ui64(v7) >> (uint(int64(63)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v173)
				if v7 < int64(0) {
					if v7 == int64(-9223372036854775807-1) {
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v180 <= int32(2) {
							v184 = v180
							v185 = int32(2)
						} else {
							v184 = int32(3)
							v185 = v164
						}
						v186 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v186
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v184*int32(9) - int32(8)
						if v184 == v186 {
							v501 = v185
							v540 = v501
						} else {
							v196 = v184 << (uint(int32(2)) % 32)
							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							if v184 == int32(1) {
								v514 = v197 + v196
								v517 = int64(-9223372036854775807 - 1)
								v525 = base.I64_div_u_s(v517, int64(1000000000))
								v528 = v525*int64(3294967296) + v517
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514-int32(4))), 0, 4))) = uint32(v528)
								v540 = v185
							} else {
								v212 = v197 + v196 - int32(8)
								v215 = int64(-9223372036854775807 - 1)
								v216 = v184 & int32(-2)
								for {
									v221 = base.I64_div_u_s(v215, int64(1000000000000000000))
									v222 = int64(3294967296)
									v225 = base.I64_div_u_s(v215, int64(1000000000))
									v226 = v221*v222 + v225
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = uint32(v226)
									v232 = v215 + v225*v222
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(4))), 0, 4))) = uint32(v232)
									v235 = v212 - int32(8)
									v237 = v216 - int32(2)
									if v237 != 0 {
										v212 = v235
										v215 = v221
										v216 = v237
										continue
									} else {
										break
									}
									break
								}
								if v184&int32(1) == int32(0) {
									v501 = v185
									v540 = v501
								} else {
									v514 = v235 + int32(8)
									v517 = v221
									v525 = base.I64_div_u_s(v517, int64(1000000000))
									v528 = v525*int64(3294967296) + v517
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514-int32(4))), 0, 4))) = uint32(v528)
									v540 = v185
								}
							}
						}
					} else {
						v242 = int32(1)
						v244 = int64(0) - v7
						if base.Ui64(int64(1000000000)) <= base.Ui64(v244) {
							v250 = v242
							v251 = v244
							for {
								v258 = base.I64_div_u_s(v251, int64(1000000000))
								v260 = v250 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v251) {
									v250 = v260
									v251 = v258
									continue
								} else {
									break
								}
								break
							}
							v266 = v260
							v267 = v258
						} else {
							v266 = v242
							v267 = v244
						}
						v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v273 < v266 {
							v276 = v273
							v277 = int32(2)
						} else {
							v276 = v266
							v277 = v164
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
						v280 = int32(9)
						v283 = v276*v280 - v280
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v283
						if v267 != int64(0) {
							v289 = v283
							v291 = v267
							for {
								v298 = v289 + int32(1)
								v302 = base.I64_div_u_s(v291, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v291) {
									v289 = v298
									v291 = v302
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v298
						} else {
						}
						if v276 == int32(0) {
							v501 = v277
						} else {
							v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							v319 = v316 + v276<<(uint(int32(2))%32)
							if v276&int32(1) != 0 {
								v323 = v319 - int32(4)
								v325 = base.I64_div_u_s(v244, int64(1000000000))
								v328 = v325*int64(3294967296) - v7
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = uint32(v328)
								v332 = v323
								v333 = v325
								v334 = v276 - int32(1)
							} else {
								v332 = v319
								v333 = v244
								v334 = v276
							}
							if v276 == int32(1) {
								v501 = v277
							} else {
								v341 = v332 - int32(8)
								v344 = v333
								v345 = v334
								for {
									v350 = base.I64_div_u_s(v344, int64(1000000000))
									v352 = base.I64_div_u_s(v344, int64(1000000000000000000))
									v353 = int64(3294967296)
									v355 = v350 + v352*v353
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4))) = uint32(v355)
									v361 = v350*v353 + v344
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(4))), 0, 4))) = uint32(v361)
									v366 = v345 - int32(2)
									if v366 != 0 {
										v341 = v341 - int32(8)
										v344 = v352
										v345 = v366
										continue
									} else {
										break
									}
									break
								}
								v501 = v277
							}
						}
						v540 = v501
					}
				} else {
					if v7 == int64(0) {
						v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v505 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4))) = v505
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v505)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
						v540 = v505
					} else {
						v369 = int32(1)
						if base.Ui64(int64(1000000000)) <= base.Ui64(v7) {
							v375 = v369
							v376 = v7
							for {
								v383 = base.I64_div_u_s(v376, int64(1000000000))
								v385 = v375 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v376) {
									v375 = v385
									v376 = v383
									continue
								} else {
									break
								}
								break
							}
							v391 = v385
							v392 = v383
						} else {
							v391 = v369
							v392 = v7
						}
						v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v398 < v391 {
							v401 = v398
							v402 = int32(2)
						} else {
							v401 = v391
							v402 = v164
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
						v405 = int32(9)
						v408 = v401*v405 - v405
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v408
						if v392 != int64(0) {
							v414 = v408
							v416 = v392
							for {
								v423 = v414 + int32(1)
								v427 = base.I64_div_u_s(v416, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v416) {
									v414 = v423
									v416 = v427
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v423
						} else {
						}
						if v401 == int32(0) {
							v501 = v402
						} else {
							v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							v444 = v441 + v401<<(uint(int32(2))%32)
							if v401&int32(1) == int32(0) {
								v459 = v444
								v460 = v7
								v461 = v401
							} else {
								v450 = v444 - int32(4)
								v452 = base.I64_div_u_s(v7, int64(1000000000))
								v455 = v452*int64(3294967296) + v7
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = uint32(v455)
								v459 = v450
								v460 = v452
								v461 = v401 - int32(1)
							}
							if v401 == int32(1) {
								v501 = v402
							} else {
								v468 = v459 - int32(8)
								v470 = v460
								v472 = v461
								for {
									v477 = base.I64_div_u_s(v470, int64(1000000000))
									v479 = base.I64_div_u_s(v470, int64(1000000000000000000))
									v480 = int64(3294967296)
									v482 = v477 + v479*v480
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = uint32(v482)
									v488 = v477*v480 + v470
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+int32(4))), 0, 4))) = uint32(v488)
									v493 = v472 - int32(2)
									if v493 != 0 {
										v468 = v468 - int32(8)
										v470 = v479
										v472 = v493
										continue
									} else {
										break
									}
									break
								}
								v501 = v402
							}
						}
						v540 = v501
					}
				}
				v541 = v540
			}
			if v541&int32(30) != 0 {
				v546 = F__Z25decimal_operation_resultsiPKcS0_(m, v541, int32(8953159), int32(8763149))
				mBase = m.M
				v547 = m.ExcPending
				if v547 != 0 {
					return int32(0)
				} else {
					v549 = l2
					return v549
				}
			} else {
				v549 = l2
				return v549
			}
		}
	}
}
func F__ZNK23Type_handler_newdecimal33Column_definition_redefine_stage1EP17Column_definitionPKS0_PK7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v11
	v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v15
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 2))) = uint16(v17)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 34, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 34, 1))) = uint8(v19)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v23
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 1))) = uint8(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v27
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v33
	v37 = int32(1)
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 2))))
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 2))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v50 = v38 + (base.B2i32(v39 != int32(0)) ^ int32(-1)) + int32(base.Ui32(v45)>>(uint(int32(5))%32))&v37
	if v50 <= v37 {
		v53 = v37
	} else {
		v53 = v50
	}
	v55 = v53 & int32(65535)
	if base.Ui32(int32(65)) <= base.Ui32(v55) {
		v58 = int32(65)
	} else {
		v58 = v55
	}
	v59 = F_decimal_bin_size(m, v58, v39)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v59
	return int32(0)
}
