package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL19add_part_field_listP3THDP6String4ListIKcE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 13, 1))) = uint8(v12)
	v17 = F__ZN6String6appendEPKcm(m, l1, v10+int32(13), int32(1))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v22
	v28 = v17
	v29 = v21
	goto L6
L4:
	;
	v49 = v17
	goto L5
L5:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v51 != 0 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	v30 = F_strlen(m, v27)
	mBase = m.M
	v31 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v27, v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v49 = v41
	goto L5
L8:
	;
	v33 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v33)
	v38 = F__ZN6String6appendEPKcm(m, l1, v10+int32(14), int32(1))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v41 = v38 + (v31 + v28)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 != 0 {
		v27 = v43
		v28 = v41
		v29 = v42
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v52 - int32(1)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v56 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v56)
	v61 = F__ZN6String6appendEPKcm(m, l1, v10+int32(15), int32(1))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	m.G0 = v10 + int32(16)
	return v61 + v49
}
func F__ZL19append_json_keynameP6StringP4ItemS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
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
	var v44 int32
	_ = v44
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
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v17 == int32(0) {
			v20 = int32(34)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v20)
			v22 = int32(1)
			v26 = F__ZN6String6appendEPKcm(m, l0, v9+int32(15), v22)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 != 0 {
					v71 = v22
					m.G0 = v9 + int32(16)
					return v71
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
					v38 = base.I32_div_u_s(v30*v32*int32(12), v37)
					v40 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), v38, int32(1024))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v40 != 0 {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							if v60 != 0 {
								v71 = v22
								m.G0 = v9 + int32(16)
								return v71
							} else {
								v65 = F__ZN6String6appendEPKcm(m, l0, int32(8929853), int32(3))
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									v71 = v65
									m.G0 = v9 + int32(16)
									return v71
								}
							}
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v49 = v47 + v48
							v51 = F_json_escape(m, v42, v43, v43+v44, v46, v49, v38+v49)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								if v51 <= int32(0) {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
									if v60 != 0 {
										v71 = v22
										m.G0 = v9 + int32(16)
										return v71
									} else {
										v65 = F__ZN6String6appendEPKcm(m, l0, int32(8929853), int32(3))
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											v71 = v65
											m.G0 = v9 + int32(16)
											return v71
										}
									}
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55 + v51
									v65 = F__ZN6String6appendEPKcm(m, l0, int32(8929853), int32(3))
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										v71 = v65
										m.G0 = v9 + int32(16)
										return v71
									}
								}
							}
						}
					}
				}
			}
		} else {
			v69 = F__ZN6String6appendEPKcm(m, l0, int32(8929852), int32(4))
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				return int32(0)
			} else {
				v71 = v69
				m.G0 = v9 + int32(16)
				return v71
			}
		}
	}
}
func F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v422 int32
	_ = v422
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v23 + int32(16)
	return v422
L2:
	;
	v422 = int32(0)
	goto L1
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 72, 8)))
	F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m, l0, l1, l3, int32(base.Ui32(v26)>>(uint(int32(10))%32))&int32(1023), v31, l5, l6)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v40 = int32(base.Ui32(v36)>>(uint(int32(14))%32)) & int32(4095)
	if v40 != 0 {
		v58 = v40
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L2
L8:
	;
	v59 = int64(32)
	v61 = base.I32_wrap_i64(int64(base.Ui64(l5) >> (uint(v59) % 64)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10, 1))) = uint8(v61)
	v65 = base.I32_wrap_i64(int64(base.Ui64(l5) >> (uint(int64(40)) % 64)))
	v66 = int32(8)
	v68 = int32(65280)
	v72 = v65<<(uint(v66)%32) | int32(base.Ui32(v65&v68)>>(uint(v66)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 2))) = uint16(v72)
	v74 = base.I32_wrap_i64(l5)
	v75 = int32(16)
	v78 = int32(-16711936)
	v83 = base.I32_rotr(v74, v66)
	v84 = int32(base.Ui32((v74^base.I32_rotr(v74, v75))&v78)>>(uint(v66)%32)) ^ v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 11, 4))) = v84
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 72, 8)))
	v89 = base.I32_wrap_i64(int64(base.Ui64(v86) >> (uint(v59) % 64)))
	v96 = v89<<(uint(v66)%32) | int32(base.Ui32(v89&v68)>>(uint(v66)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 2))) = uint16(v96)
	v98 = base.I32_wrap_i64(v86)
	v107 = base.I32_rotr(v98, v66)
	v108 = int32(base.Ui32((v98^base.I32_rotr(v98, v75))&v78)>>(uint(v66)%32)) ^ v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v108
	v110 = l1 + v58
	v111 = int32(0)
	v112 = int32(13)
	if v36&int32(67092480) == v111 {
		v393 = v111
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 4)))
	v47 = int32(base.Ui32(v43)>>(uint(int32(10))%32)) & int32(1023)
	if v47 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v58 = int32(0)
	goto L8
L11:
	;
	goto L12
L12:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v47<<(uint(int32(1))%32))), 4, 2))))
	v58 = v54 & int32(16383)
	goto L8
L13:
	;
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l6, l0, v394, v23+int32(2)+v393, v395)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L6
	} else {
		goto L75
	}
L14:
	;
	v117 = int32(37)
	v118 = int32(0)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v127 = F__Z24page_dir_find_owner_slotPKh(m, l1)
	mBase = m.M
	if v127 <= v118 {
		v264 = v118
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v264 == int32(0) {
		v422 = v117
		goto L1
	} else {
		goto L41
	}
L16:
	;
	goto L15
L17:
	;
	v131 = int32(0) - v126
	v132 = v131 & l1
	v137 = int32(8)
	v138 = v132 + v126 - v127<<(uint(int32(1))%32) - v137
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))))
	v144 = v139<<(uint(v137)%32) | int32(base.Ui32(v139)>>(uint(v137)%32))
	v146 = v144 & int32(65535)
	if base.Ui32(v146) < base.Ui32(int32(99)) {
		v264 = v118
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v149 = v131 & v138
	v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(40))), 0, 2))))
	v153 = int32(8)
	if base.Ui32((v152<<(uint(v153)%32)|int32(base.Ui32(v152)>>(uint(v153)%32)))&int32(65535)) < base.Ui32(v146) {
		v264 = v118
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v163 = v149 + v144&int32(65535)
	v164 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 42, 1))))
	if v164 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v264 = v252
	goto L16
L21:
	;
	v220 = v163
	goto L36
L22:
	;
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 64, 2))))
	if v216 != 0 {
		v252 = v172
		goto L20
	} else {
		goto L35
	}
L23:
	;
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 64, 2))))
	if v213 == int32(0) {
		v252 = v172
		goto L20
	} else {
		goto L34
	}
L24:
	;
	v172 = v163
	goto L27
L25:
	;
	goto L26
L26:
	;
	if l1 != v163 {
		goto L21
	} else {
		goto L33
	}
L27:
	;
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172-int32(2))), 0, 2))))
	if v181 == int32(0) {
		v264 = v118
		goto L16
	} else {
		goto L29
	}
L28:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172-int32(3))), 0, 1))))
	switch v208 & int32(7) {
	case 0, 4:
		goto L23
	case 1:
		goto L22
	case 2:
		v252 = v172
		goto L20
	default:
		v264 = v118
		goto L16
	}
L29:
	;
	v184 = int32(8)
	v192 = (v126 - int32(1)) & (v172 + (v181<<(uint(v184)%32)|int32(base.Ui32(v181)>>(uint(v184)%32)))&int32(65535))
	if base.Ui32(v192) < base.Ui32(int32(99)) {
		v264 = v118
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(40))), 0, 2))))
	v196 = int32(8)
	if base.Ui32((v195<<(uint(v196)%32)|int32(base.Ui32(v195)>>(uint(v196)%32)))&int32(65535)) < base.Ui32(v192) {
		v264 = v118
		goto L16
	} else {
		goto L31
	}
L31:
	;
	v204 = v192 + v132
	if l1 != v204 {
		v172 = v204
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	v252 = int32(0)
	goto L20
L34:
	;
	v264 = v118
	goto L16
L35:
	;
	v264 = v118
	goto L16
L36:
	;
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220-int32(2))), 0, 2))))
	v230 = int32(8)
	v236 = (v229<<(uint(v230)%32) | int32(base.Ui32(v229)>>(uint(v230)%32))) & int32(65535)
	if base.Ui32(v236) < base.Ui32(int32(101)) {
		v264 = v118
		goto L16
	} else {
		goto L38
	}
L37:
	;
	v252 = v220
	goto L20
L38:
	;
	v239 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(40))), 0, 2))))
	v240 = int32(8)
	if base.Ui32((v239<<(uint(v240)%32)|int32(base.Ui32(v239)>>(uint(v240)%32)))&int32(65535)) < base.Ui32(v236) {
		v264 = v118
		goto L16
	} else {
		goto L39
	}
L39:
	;
	v248 = v236 + v132
	if l1 != v248 {
		v220 = v248
		goto L36
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	if l1 == v264 {
		v422 = v117
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v269 = int32(0)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	switch (v271-int32(1))&v264&int32(65535) - int32(99) {
	case 0, 2:
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	default:
		goto L43
	}
L43:
	;
	v279 = v264 + v58
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))))
	if v280 != v96&int32(255) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L44
	}
L44:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 1, 1))))
	if v284 != v89&int32(255) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L45
	}
L45:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 2, 1))))
	if v288 != v108&int32(255) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L46
	}
L46:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 3, 1))))
	if v292 != int32(base.Ui32(v108)>>(uint(int32(8))%32))&int32(255) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L47
	}
L47:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 1))))
	if v298 != int32(base.Ui32(v108)>>(uint(int32(16))%32))&int32(255) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L48
	}
L48:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 5, 1))))
	if v304 != int32(base.Ui32(v107)>>(uint(int32(24))%32)) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L49
	}
L49:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 6, 1))))
	if v308 != v72&int32(255) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L50
	}
L50:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 7, 1))))
	if v315 != v65&int32(255) {
		v350 = int32(7)
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v351 = int32(0)
	if v350 == v351 {
		v375 = v351
		goto L61
	} else {
		goto L62
	}
L52:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 1))))
	if v320 != v61&int32(255) {
		v350 = int32(8)
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 9, 1))))
	if v325 != v84&int32(255) {
		v350 = int32(9)
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 10, 1))))
	if v330 != int32(base.Ui32(v84)>>(uint(int32(8))%32))&int32(255) {
		v350 = int32(10)
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 11, 1))))
	if v337 != int32(base.Ui32(v84)>>(uint(int32(16))%32))&int32(255) {
		v350 = int32(11)
		goto L51
	} else {
		goto L56
	}
L56:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 12, 1))))
	if v345 == int32(base.Ui32(v83)>>(uint(int32(24))%32)) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v349 = int32(13)
	goto L59
L58:
	;
	v349 = int32(12)
	goto L59
L59:
	;
	v350 = v349
	goto L51
L60:
	;
	if v375 == int32(0) {
		v393 = v269
		v394 = v110
		v395 = v112
		goto L13
	} else {
		goto L69
	}
L61:
	;
	goto L60
L62:
	;
	v356 = v110
	v357 = v23 + int32(2)
	v358 = v350
	goto L63
L63:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
	if v362 == v363 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v375 = v362 - v363
	goto L61
L65:
	;
	v365 = int32(1)
	v370 = v358 - v365
	if v370 != 0 {
		v356 = v356 + v365
		v357 = v357 + v365
		v358 = v370
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v375 = v351
	goto L61
L69:
	;
	if v350 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	base.MemoryCopy(m, v110, v279, v350)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, l6, l0, v110-v381, v279-v381, v350)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L6
	} else {
		goto L73
	}
L73:
	;
	if v350 == int32(13) {
		goto L2
	} else {
		goto L74
	}
L74:
	;
	v393 = v350
	v394 = v350 + v110
	v395 = int32(13) - v350
	goto L13
L75:
	;
	goto L2
}
func F__ZL19buf_buddy_alloc_zipm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v9 = v7 - int32(10)
	if base.Ui32(l0) < base.Ui32(v9) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v125
L2:
	;
	v91 = int32(0)
	v93 = l0 + int32(1)
	if base.Ui32(v9) <= base.Ui32(v93) {
		v125 = v91
		goto L1
	} else {
		goto L30
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L27
	} else {
		goto L29
	}
L4:
	;
	v12 = l0 << (uint(int32(4)) % 32)
	v16 = v12 + int32(18742892)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(18742016))), 880, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742044, 0, 4)))
	v20 = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742756, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	if v22 != v20-v25 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8736207), int32(8701460), int32(303))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L27
	} else {
		goto L28
	}
L7:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v50 == int32(0) {
		goto L3
	} else {
		goto L19
	}
L8:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L18
	}
L9:
	;
	v28 = v19
	goto L11
L10:
	;
	v28 = v20
	goto L11
L11:
	;
	if v28 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	if v17 == int32(0) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v37 = v17
	goto L14
L14:
	;
	if base.Ui32(v37) < base.Ui32(v34+v28) {
		v46 = v37
		goto L7
	} else {
		goto L16
	}
L15:
	;
	goto L2
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 244, 4)))
	if v42 != 0 {
		v37 = v42
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v46 = v17
	goto L7
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v54 = v46 + v53
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v55 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v61 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v53)), 0, 4))) = v57
	v61 = v57
	goto L20
L22:
	;
	goto L23
L23:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v59
	v61 = v59
	goto L20
L24:
	;
	v63 = v61 + v53
	goto L26
L25:
	;
	v63 = v16
	goto L26
L26:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v64
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8))) = int64(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v68 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 34, 4))) = int32(-1)
	v125 = v46
	goto L1
L27:
	;
	return int32(0)
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	v95 = F__ZL19buf_buddy_alloc_zipm(m, v93)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if v95 == int32(0) {
		v125 = v91
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v101 = v95 + int32(1024)<<(uint(l0)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 34, 4))) = int32(-251658241)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v106 = v101 + v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(0)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4))) = v109
	if v109 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v111)), 0, 4))) = v101
	goto L35
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v101
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v115 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v101
	goto L38
L37:
	;
	goto L38
L38:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v119 + int32(1)
	return v95
}
func F__ZL19check_not_empty_setP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	return base.B2i32(v4 == int64(0))
}
func F__ZL19create_func_ceilingP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int64
	_ = v28
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(144))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v21 = F__ZN4ItemC2EP3THD(m, v9, v20)
			mBase = m.M
			v22 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v22)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v21 + int32(88)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v40 = v38 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v40)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 70, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(128))), 0, 4))) = int32(18769848)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18522012)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16391464)
		} else {
		}
		return v9
	}
}
func F__ZL19create_multipolygonPc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16767164)
	return l0
}
func F__ZL19emb_read_statisticsP8st_mysql(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16248, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 556, 4)))
	if v7 != int32(5) {
		v10 = int32(8953159)
	} else {
		v10 = v4 + int32(18)
	}
	return v10
}
func F__ZL19handle_nested_valueP16st_json_engine_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	goto L3
L1:
	;
	v58 = F__ZL17check_unique_keysP16st_json_engine_t(m, l0)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L4
	} else {
		goto L25
	}
L2:
	;
	return v54
L3:
	;
	v11 = F__Z19check_stack_overrunP3THDlPh(m, v9, int32(16000))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v11 != 0 {
		v54 = v2
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	switch v15 - int32(1) {
	case 0:
		goto L1
	case 1:
		goto L8
	default:
		goto L7
	}
L7:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v49 = F_json_skip_to_level(m, l0, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L24
	}
L8:
	;
	v18 = F_json_scan_next(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	return base.B2i32(v44 == int32(0))
L10:
	;
	if v18 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	goto L12
L12:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v24 < v5 {
		goto L9
	} else {
		goto L14
	}
L13:
	;
	goto L9
L14:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v26 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v36 = F_json_scan_next(m, l0)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L22
	}
L16:
	;
	v27 = F_json_read_value(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	if v27 != 0 {
		v54 = v2
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if int32(2) < v29 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v32 = F__ZL19handle_nested_valueP16st_json_engine_t(m, l0)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v32 == int32(0) {
		v54 = v2
		goto L2
	} else {
		goto L21
	}
L21:
	;
	goto L15
L22:
	;
	if v36 == int32(0) {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L13
L24:
	;
	v54 = base.B2i32(v49 == int32(0))
	goto L2
L25:
	;
	return v58
}
func F__ZL19i_s_fts_config_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int64
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int64
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int64
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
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
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(1104)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v21 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(1104)
	return v245
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v24
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v16)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v33
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746600, 0, 8)))
	v41 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v36, v33, v33, l0, v16+int32(28))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v245 = v4
	goto L1
L7:
	;
	if v41 == int32(0) {
		v245 = v4
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(38))), 0, 1))))
	if v47&int32(1) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v55 = base.AtomicRmwSub32(m, v41, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, l0, v52)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4)))
	v59 = F__Z10trx_createv(m)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L5
	} else {
		goto L13
	}
L12:
	;
	v245 = v4
	goto L1
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1428, 4))) = int32(8782144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1088, 4))) = int32(8768466)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1064, 4))) = int32(1)
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1092, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1072, 8))) = v67
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 340, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(8))), 0, 4)))
	if v74 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v77 = v76
	goto L16
L15:
	;
	v77 = v4
	goto L16
L16:
	;
	v87 = int32(-16)
	goto L18
L17:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v59)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L5
	} else {
		goto L61
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(1024)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(16879232))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v16 + int32(32)
	if v77 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v230 = int32(0)
	goto L17
L20:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	if v184 != 0 {
		goto L41
	} else {
		goto L42
	}
L21:
	;
	v178 = F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m, v59, v16+int32(1064), v96, v16+int32(16))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L5
	} else {
		goto L40
	}
L22:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8444369, 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v106 == int32(0) {
		v129 = v105
		v130 = v106
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v130-v129 != 0 {
		goto L21
	} else {
		goto L31
	}
L24:
	;
	goto L23
L25:
	;
	if v105 != v106 {
		v129 = v105
		v130 = v106
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v114 = v96 + int32(1)
	v115 = int32(8444370)
	goto L27
L27:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if v119 == int32(0) {
		v129 = v118
		v130 = v119
		goto L24
	} else {
		goto L29
	}
L28:
	;
	v129 = v118
	v130 = v119
	goto L24
L29:
	;
	v122 = int32(1)
	if v118 == v119 {
		v114 = v114 + v122
		v115 = v115 + v122
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v132 = m.G0
	v134 = v132 - int32(16)
	m.G0 = v134
	v136 = F_strlen(m, v96)
	mBase = m.M
	v139 = F___wrap_malloc(m, v136+int32(50))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L5
	} else {
		goto L32
	}
L32:
	;
	v141 = F___stpcpy(m, v139, v96)
	mBase = m.M
	goto L33
L33:
	;
	v142 = v139 + v136
	v143 = int32(95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v143)
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v145
	v151 = F_snprintf(m, v142+int32(1), int32(49), int32(8418975), v134)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v153 = int32(16)
	m.G0 = v134 + v153
	v160 = F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m, v59, v16+int32(1064), v139, v16+v153)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	if v139 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L20
L37:
	;
	F_dlfree(m, v139)
	mBase = m.M
	goto L36
L38:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v165 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v169 = F_malloc_usable_size(m, v139)
	mBase = m.M
	v172 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v169))
	goto L37
L40:
	;
	goto L20
L41:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 102, 1))))
	v189 = v185 & (v186 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))) = uint8(v189)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v191 = F_strlen(m, v96)
	mBase = m.M
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 48, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32, int32, int32, int32) int32)(m, v183, v96, v191, v193)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	if v196 != 0 {
		v230 = v196
		goto L17
	} else {
		goto L45
	}
L45:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v200 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v223 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v18)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L5
	} else {
		goto L56
	}
L47:
	;
	if v199 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v199 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 102, 1))))
	v207 = v205 | v206
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v207)
	goto L46
L51:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 102, 1))))
	v213 = v209 & (v210 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v213)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v215 = F_strlen(m, v200)
	mBase = m.M
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 48, 4)))
	v220 = m.T0[v219].(func(*base.Module, int32, int32, int32, int32) int32)(m, v198, v200, v215, v217)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L5
	} else {
		goto L54
	}
L54:
	;
	if v220 != 0 {
		v230 = v220
		goto L17
	} else {
		goto L55
	}
L55:
	;
	goto L46
L56:
	;
	if v223 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v230 = int32(1)
	goto L17
L58:
	;
	goto L59
L59:
	;
	v227 = v87 + int32(4)
	if v227 != 0 {
		v87 = v227
		goto L18
	} else {
		goto L60
	}
L60:
	;
	goto L19
L61:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v238 = base.AtomicRmwSub32(m, v41, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, l0, v235)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	F__ZN5trx_t4freeEv(m, v59)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	v245 = v230
	goto L1
}
func F__ZL19innobase_xa_recoverP5xid_tj(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = int32(0)
	if l0 == v3 {
		v12 = v3
		return v12
	} else {
		if l1 == int32(0) {
			v12 = v3
			return v12
		} else {
			v8 = F__Z21trx_recover_for_mysqlP5xid_tj(m, l0, l1)
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v12 = v8
				return v12
			}
		}
	}
}
func F__ZL19join_read_prev_sameP11READ_RECORD(m *base.Module, l0 int32) int32 {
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
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 548, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
	v8 = F__ZN7handler13ha_index_prevEPh(m, v6, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v12 = F__Z12report_errorP5TABLEi(m, v4, v8)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				return v12
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 576, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 572, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 568, 4)))
			v19 = F__Z15key_cmp_if_sameP5TABLEPKhjj(m, v4, v16, v17, v18)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v19 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 472, 4))) = int32(2)
					v24 = int32(-1)
				} else {
					v24 = int32(0)
				}
				return v24
			}
		}
	}
}
func F__ZL19log_writer_resizingv(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int64
	_ = v172
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	v1 = int32(0)
	v15 = m.G0
	v18 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v21 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v24 = v18 + v21&int64(8589934591)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746320, 0, 8)))
	if base.Ui64(v24) <= base.Ui64(v26) {
		v28 = int32(27746216)
		for {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
			v40 = int32(1)
			v44 = v39 & int32(2147483647)
			if v44 != v40 {
				v47 = v39 - v40
			} else {
				v47 = int32(0)
			}
			if v44 != int32(2147483647) {
				v51 = v47
			} else {
				v51 = int32(0)
			}
			v53 = base.AtomicRmwCmpxchg32(m, v28, int32(0), v39, v51)
			if v53 != v39 {
				continue
			} else {
				break
			}
			break
		}
		if v51 != 0 {
		} else {
			v55 = int32(0)
			if base.B2i32(v38 == v55)&base.B2i32(v55 <= v39) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v28, v44)
				mBase = m.M
			}
		}
		return v24
	} else {
		F__ZN17group_commit_lock11set_pendingEy(m, int32(27746112), v24)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			m.ExcPending = 0
			m.G0 = v15
			F__ZSt9terminatev(m)
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				return int64(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746400, 0, 4)))
			v79 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
			v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746320, 0, 8)))
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
			v89 = base.I64_rem_u_s(v81-v83, v86-int64(12288))
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 4)))
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
			v95 = v76 - int32(1)
			v97 = base.I32_wrap_i64(v24 - v79)
			if base.Ui32(v97) <= base.Ui32(v95) {
				v100 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v93)), 0, 1))) = uint8(v100)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v91)), 0, 1))) = uint8(v100)
				v177 = v76
			} else {
				v105 = int32(27746176)
				v106 = int32(0)
				v107 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v105, int32(0), 8)))))
				v108 = int32(27746308)
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746308, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746308, 0, 4))) = v110 + base.I32_wrap_i64(int64(base.Ui64(v107)>>(uint(int64(34))%64)))
				v117 = v97 & v95
				v118 = base.I64_extend_i32_u(v117)
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v105, int32(0), 8))), uint64(v118))
				v124 = v97 & (v106 - v76)
				v126 = v79 + base.I64_extend_i32_u(v124)
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8))), uint64(v126))
				if v117 != 0 {
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
					v132 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v97)), 0, 1))) = uint8(v132)
					v137 = (v117 + int32(15)) & int32(-16)
					v139 = base.B2i32(v137 == v132)
					if v139 == v132 {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
						base.MemoryCopy(m, v143, v145+v124, v137)
					} else {
					}
					v148 = v91 + v124
					if v139 == int32(0) {
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746380, 0, 4)))
						base.MemoryCopy(m, v152, v148, v137)
					} else {
					}
					v155 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v117)), 0, 1))) = uint8(v155)
					v161 = v76 + v124
				} else {
					v161 = v97
				}
				v162 = int32(27746328)
				v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
				v165 = int32(27746304)
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4))) = v166
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4))) = v163
				v170 = int32(27746376)
				v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 8))) = base.I64_rotl(v172, int64(32))
				v177 = v161
			}
			v183 = int32(27746312)
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746312, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746312, 0, 4))) = v185 + int32(1)
			v189 = int32(27746216)
			for {
				v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
				v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
				v201 = int32(1)
				v205 = v200 & int32(2147483647)
				if v205 != v201 {
					v208 = v200 - v201
				} else {
					v208 = int32(0)
				}
				if v205 != int32(2147483647) {
					v212 = v208
				} else {
					v212 = int32(0)
				}
				v214 = base.AtomicRmwCmpxchg32(m, v189, int32(0), v200, v212)
				if v214 != v200 {
					continue
				} else {
					break
				}
				break
			}
			if v212 != 0 {
			} else {
				v216 = int32(0)
				if base.B2i32(v199 == v216)&base.B2i32(v216 <= v200) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v189, v205)
					mBase = m.M
				}
			}
			F__ZL13log_write_bufPKhmy(m, v93, v177, (v89+int64(12288))&(base.I64_extend_i32_u(v95)^int64(-1)))
			mBase = m.M
			v232 = m.ExcPending
			if v232 != 0 {
				return int64(0)
			} else {
				F__ZN5log_t16resize_write_bufEPKhm(m, v91, v177)
				mBase = m.M
				v234 = m.ExcPending
				if v234 != 0 {
					return int64(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746320, 0, 8))) = v24
					return v24
				}
			}
		}
	}
}
func F__ZL19my_tz_names_get_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	return v6
}
func F__ZL19open_only_one_tableP3THDP10TABLE_LISTbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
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
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(128)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v5
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 324, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = l1
	v30 = int32(1)
	if l3 == v5 {
		v45 = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = v45
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
		v48 = v47
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4280, 4)))
		if v33&int32(64) != 0 {
			v45 = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = v45
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
			v48 = v47
		} else {
			v36 = int32(3)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2624, 4)))
			if v37 == v36 {
				v45 = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
				v48 = v47
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
				if v41 != int32(39) {
					v48 = v41
				} else {
					v45 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = v45
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
					v48 = v47
				}
			}
		}
	}
	v51 = v48 - int32(39)
	if base.Ui32(int32(12)) < base.Ui32(v51) {
	} else {
		if int32(1)<<(uint(v51)%32)&int32(4289) == int32(0) {
		} else {
			v60 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7543, 1))) = uint8(v60)
		}
	}
	if l2 == int32(0) {
		v109 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, l0, l1)
		mBase = m.M
		v110 = m.ExcPending
		if v110 != 0 {
			return int32(0)
		} else {
			if v109 != 0 {
				v138 = int32(1)
				v142 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7543, 1))) = uint8(v142)
				if v15 != 0 {
					v144 = l1
					for {
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
						if v154 != 0 {
							v144 = v154
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v15
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v144 + int32(4)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
				m.G0 = v13 + int32(128)
				return v138
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(16771120)
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v120 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v113+int32(3528), l1, int32(1), int32(0), v13+int32(8))
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					return int32(0)
				} else {
					v138 = v120
					v142 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7543, 1))) = uint8(v142)
					if v15 != 0 {
						v144 = l1
						for {
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
							if v154 != 0 {
								v144 = v154
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v144 + int32(4)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
					m.G0 = v13 + int32(128)
					return v138
				}
			}
		}
	} else {
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
		if v64 != 0 {
			v109 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, l0, l1)
			mBase = m.M
			v110 = m.ExcPending
			if v110 != 0 {
				return int32(0)
			} else {
				if v109 != 0 {
					v138 = int32(1)
					v142 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7543, 1))) = uint8(v142)
					if v15 != 0 {
						v144 = l1
						for {
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
							if v154 != 0 {
								v144 = v154
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v144 + int32(4)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
					m.G0 = v13 + int32(128)
					return v138
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(16771120)
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v120 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v113+int32(3528), l1, int32(1), int32(0), v13+int32(8))
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return int32(0)
					} else {
						v138 = v120
						v142 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7543, 1))) = uint8(v142)
						if v15 != 0 {
							v144 = l1
							for {
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
								if v154 != 0 {
									v144 = v154
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v15
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v144 + int32(4)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
						m.G0 = v13 + int32(128)
						return v138
					}
				}
			}
		} else {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
			v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
			v69 = F__ZN12Warning_infoC2Eybb(m, v13+int32(8), v68)
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 4))) = v73
				v76 = v69 + int32(88)
				v78 = v65 + int32(688)
				if v73 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4))) = v76
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 684, 4))) = v76
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 92, 4))) = v78
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4))) = v69
				v83 = int32(1)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 680, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 680, 4))) = v84 + v83
				v88 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, l0, l1)
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					v101 = int32(m.ExcTag)
					v102 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					F__ZN12Warning_infoD2Ev(m, v69)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
					} else {
						{
							m.ExcTag = uint32(v101)
							m.ExcVals[0] = uint64(v102)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v88 != 0 {
						v122 = v83
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 88, 4)))
						if v124 != 0 {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 92, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 92, 4))) = v125
							v129 = v125
						} else {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 92, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 684, 4))) = v127
							v129 = v127
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v124
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 680, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 680, 4))) = v131 - int32(1)
						F__ZN12Warning_infoD2Ev(m, v69)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							v138 = v122
							v142 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7543, 1))) = uint8(v142)
							if v15 != 0 {
								v144 = l1
								for {
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
									if v154 != 0 {
										v144 = v154
										continue
									} else {
										break
									}
									break
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v144 + int32(4)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
							m.G0 = v13 + int32(128)
							return v138
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4))) = int32(16771120)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v99 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v92+int32(3528), l1, int32(1), int32(0), v13+int32(124))
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
							v101 = int32(m.ExcTag)
							v102 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							F__ZN12Warning_infoD2Ev(m, v69)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
							} else {
								{
									m.ExcTag = uint32(v101)
									m.ExcVals[0] = uint64(v102)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v122 = v99
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 88, 4)))
							if v124 != 0 {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 92, 4))) = v125
								v129 = v125
							} else {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 684, 4))) = v127
								v129 = v127
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v124
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 680, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 680, 4))) = v131 - int32(1)
							F__ZN12Warning_infoD2Ev(m, v69)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								v138 = v122
								v142 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7543, 1))) = uint8(v142)
								if v15 != 0 {
									v144 = l1
									for {
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
										if v154 != 0 {
											v144 = v154
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v15
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v144 + int32(4)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
								m.G0 = v13 + int32(128)
								return v138
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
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
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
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
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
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
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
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
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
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
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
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
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	v12 = m.G0
	v14 = v12 - int32(304)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v14 + int32(304)
	return
L2:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	if v286 != 0 {
		goto L83
	} else {
		goto L84
	}
L3:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v212)), 0, 4)))
	v285 = v281
	goto L2
L4:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v262 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 1))) = uint8(v262)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 152, 4))) = v262
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v273 = F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj(m, l1+int32(8), l4, v261, v14+int32(152), v21, l2, v272)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L11
	} else {
		goto L81
	}
L5:
	;
	v73 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 152, 4))) = l5
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 2))) = uint16(v73)
	v79 = int64(549755813888)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 8))) = v79
	v82 = v14 + int32(174)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v14 + int32(22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l5
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 2))) = uint16(v73)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v79
	goto L18
L6:
	;
	if v16 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 1))))
	if v18&int32(1) != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	if v22 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	if v21 != v26 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v29 = l7 << (uint(int32(2)) % 32)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v30)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v32, int32(8721915), int32(3), l5)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v29)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 102, 1))))
	v47 = v43 & (v44 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v47)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v50 = v49
	goto L15
L14:
	;
	v50 = v39
	goto L15
L15:
	;
	v52 = v29 | int32(32)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v52)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, int32(8721915), int32(3), l5)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v52)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	if v64 == int32(0) {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 102, 1))))
	v71 = v67 & (v68 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v71)
	goto L1
L18:
	;
	if v17 != 0 {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	v228 = int32(m.ExcTag)
	v229 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))))
	if v232 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L21:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
	if v144 != 0 {
		goto L34
	} else {
		goto L35
	}
L22:
	;
	v126 = l7 << (uint(int32(2)) % 32)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v127)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 48, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32, int32, int32, int32) int32)(m, v129, int32(8742351), int32(5), l5)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L20
	} else {
		goto L33
	}
L23:
	;
	v114 = l7 << (uint(int32(2)) % 32)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v115)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32, int32, int32, int32) int32)(m, v117, v112, v111, l5)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L20
	} else {
		goto L32
	}
L24:
	;
	if v108 != 0 {
		goto L22
	} else {
		goto L31
	}
L25:
	;
	v98 = F__ZN6String6appendEPKcm(m, v14+int32(152), int32(8768931), int32(7))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L20
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if v16 == int32(0) {
		v111 = v73
		v112 = v82
		goto L23
	} else {
		goto L29
	}
L28:
	;
	v108 = v98
	goto L24
L29:
	;
	v106 = F__ZN6String6appendEPKcm(m, v14+int32(152), int32(8768927), int32(11))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L20
	} else {
		goto L30
	}
L30:
	;
	v108 = v106
	goto L24
L31:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
	v111 = v109
	v112 = v110
	goto L23
L32:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v114)), 0, 4)))
	v143 = v124
	goto L21
L33:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v126)), 0, 4)))
	v143 = v138
	goto L21
L34:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 102, 1))))
	v149 = v145 & (v146 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v149)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	if v151 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v212 = (l7 | int32(8)) << (uint(int32(2)) % 32)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v213)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 48, 4)))
	v220 = m.T0[v219].(func(*base.Module, int32, int32, int32, int32) int32)(m, v215, v216, v217, l5)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L20
	} else {
		goto L64
	}
L38:
	;
	v195 = (l7 | int32(8)) << (uint(int32(2)) % 32)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v196)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 48, 4)))
	v203 = m.T0[v202].(func(*base.Module, int32, int32, int32, int32) int32)(m, v198, int32(8742351), int32(5), l5)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L20
	} else {
		goto L63
	}
L39:
	;
	if v188 == int32(0) {
		goto L37
	} else {
		goto L62
	}
L40:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1881, 1))))
	if v152&int32(2) != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	if v168 == int32(0) {
		goto L37
	} else {
		goto L52
	}
L43:
	;
	v155 = F__ZNK22Qualified_column_ident9append_toEP3THDP6String(m, v151, l0, v14)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L20
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v163 = F__ZN6String6appendEPKcm(m, v14, int32(8927672), int32(8))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L20
	} else {
		goto L49
	}
L46:
	;
	if v155 != 0 {
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v159 = F__ZN6String6appendEPKcm(m, v14, int32(8776584), int32(5))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L20
	} else {
		goto L48
	}
L48:
	;
	v188 = v159
	goto L39
L49:
	;
	if v163 != 0 {
		goto L38
	} else {
		goto L50
	}
L50:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v166 = F__ZNK22Qualified_column_ident9append_toEP3THDP6String(m, v165, l0, v14)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L20
	} else {
		goto L51
	}
L51:
	;
	v188 = v166
	goto L39
L52:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1881, 1))))
	if v171&int32(2) != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v174 = F__ZNK11Table_ident9append_toEP3THDP6String(m, v168, l0, v14)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L20
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v182 = F__ZN6String6appendEPKcm(m, v14, int32(8927668), int32(12))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L20
	} else {
		goto L59
	}
L56:
	;
	if v174 != 0 {
		goto L38
	} else {
		goto L57
	}
L57:
	;
	v178 = F__ZN6String6appendEPKcm(m, v14, int32(8776544), int32(8))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L20
	} else {
		goto L58
	}
L58:
	;
	v188 = v178
	goto L39
L59:
	;
	if v182 != 0 {
		goto L38
	} else {
		goto L60
	}
L60:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v185 = F__ZNK11Table_ident9append_toEP3THDP6String(m, v184, l0, v14)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L20
	} else {
		goto L61
	}
L61:
	;
	v188 = v185
	goto L39
L62:
	;
	goto L38
L63:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v195)), 0, 4)))
	v285 = v207
	goto L2
L64:
	;
	goto L3
L65:
	;
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))) = uint8(v235)
	goto L68
L66:
	;
	goto L67
L67:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 1))))
	if v246 == int32(1) {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	F_my_free(m, v237)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L11
	} else {
		goto L72
	}
L71:
	;
	goto L69
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	v249 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 1))) = uint8(v249)
	goto L76
L74:
	;
	goto L75
L75:
	;
	{
		m.ExcTag = uint32(v228)
		m.ExcVals[0] = uint64(v229)
		m.ExcPending = 1
	}
	goto L11
L76:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
	F_my_free(m, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L75
L78:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L11
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = l0
	F__ZL17store_column_typeP5TABLEP5FieldPK15charset_info_stj(m, l6, v273, l5, l7)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L11
	} else {
		goto L82
	}
L82:
	;
	goto L1
L83:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 102, 1))))
	v291 = v287 & (v288 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))) = uint8(v291)
	goto L85
L84:
	;
	goto L85
L85:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))))
	if v293 == int32(1) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))) = uint8(v296)
	goto L89
L87:
	;
	goto L88
L88:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 1))))
	if v307 != int32(1) {
		goto L1
	} else {
		goto L94
	}
L89:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	F_my_free(m, v298)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L11
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	v310 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 1))) = uint8(v310)
	goto L95
L95:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
	F_my_free(m, v312)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L1
L97:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L11
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
