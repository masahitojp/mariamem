package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z15fil_names_dirtyP11fil_space_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	v2 = int32(0)
	v4 = int32(18739492)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739492, 0, 4)))
	v7 = l0 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739492, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(18739488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v5
	v16 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v19 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v16 + v19&int64(8589934591)
	return
}
func F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if base.B2i32(l2 != int32(-1))&base.B2i32(base.Ui32(l3) <= base.Ui32(int32(37))) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8797999), int32(8701831), int32(44))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L32
	} else {
		goto L40
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32((v21-int32(1))&l1) <= base.Ui32(int32(37)) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8797954), int32(8701831), int32(43))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L32
	} else {
		goto L39
	}
L5:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v27&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	m.G0 = v11 + int32(16)
	return
L7:
	;
	v30 = int32(8)
	v34 = l3<<(uint(v30)%32) | int32(base.Ui32(l3)>>(uint(v30)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((l2^base.I32_rotr(l2, int32(16)))&int32(-16711936))>>(uint(v30)%32)) ^ base.I32_rotr(l2, v30)
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v51) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v126 = int32(8)
	v130 = v125<<(uint(v126)%32) | int32(base.Ui32(v125)>>(uint(v126)%32))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l2 == int32(base.Ui32((v131^base.I32_rotr(v131, int32(16)))&int32(-16711936))>>(uint(v126)%32))^base.I32_rotr(v131, v126) {
		goto L28
	} else {
		goto L29
	}
L10:
	;
	goto L6
L11:
	;
	v54 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v54))
	goto L10
L12:
	;
	goto L13
L13:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v59 = v57 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v59)
	if v57&int32(3) == int32(1) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	goto L10
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v65 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v73 = v70
	v74 = v65 << (uint(int32(3)) % 32)
	goto L17
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v77 != l0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L14
L19:
	;
	v109 = int32(8)
	v112 = v74 - v109
	if v112 != 0 {
		v73 = v73 + v109
		v74 = v112
		goto L17
	} else {
		goto L27
	}
L20:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(4))), 0, 4)))
	if v81&int32(6) == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	if v81&int32(16) != 0 {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(4))), 0, 4))) = v81 | int32(16)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v93&int32(8) != 0 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v97 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v97) < base.Ui64(int64(2)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v105 = int32(8)
	goto L26
L25:
	;
	v105 = int32(0)
	goto L26
L26:
	;
	v106 = v98&int32(247) | v105
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v106)
	goto L10
L27:
	;
	goto L18
L28:
	;
	if v130&int32(65535) == l3 {
		goto L6
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if l3 == v130&int32(65535) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l4, l0, l1+int32(4), l3)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return
L33:
	;
	goto L6
L34:
	;
	v153 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l4, l0, l1, l2)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v155 = int32(8)
	v159 = l3<<(uint(v155)%32) | int32(base.Ui32(l3)>>(uint(v155)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 2))) = uint16(v159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(base.Ui32((l2^base.I32_rotr(l2, int32(16)))&int32(-16711936))>>(uint(v155)%32)) ^ base.I32_rotr(l2, v155)
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l4, l0, l1, v11+v155, int32(6))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L32
	} else {
		goto L38
	}
L37:
	;
	goto L6
L38:
	;
	goto L6
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z15fsp_page_createP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v103 int32
	_ = v103
	v8 = m.G0
	v10 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v103 = m.ExcPending
		if v103 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
		if v12&int32(16) != 0 {
			v24 = int32(0)
		} else {
			v19 = int32(base.Ui32(v12)>>(uint(int32(1))%32)) & int32(7)
			if v19 != 0 {
				v22 = int32(512) << (uint(v19) % 32)
			} else {
				v22 = int32(0)
			}
			v24 = v22
		}
		v25 = F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m, l0, l1, v24, l2, v10)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v103 = m.ExcPending
			if v103 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v10 != v25 {
				F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v10)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
					if v31 != 0 {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
						base.MemoryFill(m, v32, int32(0), v31)
					} else {
					}
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
					v37 = base.I32_wrap_i64(v36)
					v38 = int32(16)
					v41 = int32(-16711936)
					v43 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = int32(base.Ui32((v37^base.I32_rotr(v37, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v37, v43)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 8))) = int64(-1)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
					v55 = base.I32_wrap_i64(int64(base.Ui64(v36) >> (uint(int64(32)) % 64)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 34, 4))) = int32(base.Ui32((v55^base.I32_rotr(v55, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v55, v43)
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
					if v67 != 0 {
						v70 = base.AtomicLoad32_16u(m, v25, int32(178))
						v72 = v70 & int32(7)
						if v72 != 0 {
							v75 = int32(512) << (uint(v72) % 32)
						} else {
							v75 = int32(0)
						}
						if v75 != 0 {
							base.MemoryFill(m, v67, int32(0), v75)
						} else {
						}
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v80
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 8))) = int64(-1)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 34, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 34, 4))) = v87
					} else {
					}
					F__ZN5mtr_t4initEP11buf_block_t(m, l2, v25)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return v25
					}
				}
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
				if v31 != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
					base.MemoryFill(m, v32, int32(0), v31)
				} else {
				}
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
				v37 = base.I32_wrap_i64(v36)
				v38 = int32(16)
				v41 = int32(-16711936)
				v43 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = int32(base.Ui32((v37^base.I32_rotr(v37, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v37, v43)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 8))) = int64(-1)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
				v55 = base.I32_wrap_i64(int64(base.Ui64(v36) >> (uint(int64(32)) % 64)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 34, 4))) = int32(base.Ui32((v55^base.I32_rotr(v55, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v55, v43)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
				if v67 != 0 {
					v70 = base.AtomicLoad32_16u(m, v25, int32(178))
					v72 = v70 & int32(7)
					if v72 != 0 {
						v75 = int32(512) << (uint(v72) % 32)
					} else {
						v75 = int32(0)
					}
					if v75 != 0 {
						base.MemoryFill(m, v67, int32(0), v75)
					} else {
					}
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v80
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 8))) = int64(-1)
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 34, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 34, 4))) = v87
				} else {
				}
				F__ZN5mtr_t4initEP11buf_block_t(m, l2, v25)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return v25
				}
			}
		}
	}
}
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v7 = l2
	goto L1
L1:
	;
	if v7 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v25 = m.G1
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
	goto L12
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4)))
	if v11 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v14 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v7, l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 700, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, v14)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	return v14
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v20
	goto L10
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2468, 4)))
	if v29 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v34 = v29
	goto L15
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401348, 0, 4)))
	v32 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v28, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L16
	}
L15:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4)))
	v7 = v37
	goto L1
L16:
	;
	v34 = v32
	goto L15
}
func F__Z15ha_count_rw_2pcP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	if l1 != 0 {
		v6 = int32(8)
	} else {
		v6 = int32(24)
	}
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v6)), 0, 4)))
	if v8 == int32(0) {
		v25 = int32(0)
	} else {
		v13 = int32(0)
		v14 = v8
		for {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 1))))
			if v15&int32(1) != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
				v23 = v13 + base.B2i32(v19 != int32(0))
			} else {
				v23 = v13
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			if v24 != 0 {
				v13 = v23
				v14 = v24
				continue
			} else {
				break
			}
			break
		}
		v25 = v23
	}
	return v25
}
func F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v130 int64
	_ = v130
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v563 int32
	_ = v563
	var v573 int32
	_ = v573
	var v589 int32
	_ = v589
	var v590 int64
	_ = v590
	v8 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(3312)
	m.G0 = v18
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v8)
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(3240), v23, v23__h)
	base.Simd_p_v128_store(m, v18, int32(3264), v23, v23__h)
	base.Simd_p_v128_store(m, v18, int32(2800), v23, v23__h)
	goto L1
L1:
	;
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, l0, v18+int32(2456), l2, int32(0), l3, l1, int32(1))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v20)
	m.G0 = v18 + int32(3312)
	return v563
L3:
	;
	v589 = int32(m.ExcTag)
	v590 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v20)
	{
		m.ExcTag = uint32(v589)
		m.ExcVals[0] = uint64(v590)
		m.ExcPending = 1
	}
	goto L124
L4:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 140, 4)))
	if l5 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v18+int32(2456))
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L3
	} else {
		goto L123
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3296, 4))) = int32(0)
	v82 = F__ZL26ha_create_table_from_shareP3THDP11TABLE_SHAREP14HA_CREATE_INFOPj(m, l0, v18+int32(2456), l4, v18+int32(3308))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L3
	} else {
		goto L22
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 276, 4)))
	if v39 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	if v38 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 128, 4)))
	v46 = l6 | v42 ^ int32(1)
	goto L12
L11:
	;
	v46 = v8
	goto L12
L12:
	;
	v47 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3300, 4))) = l5
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v55 = F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m(m, v18+int32(2456), l0, v46&v47, v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	if v55 == int32(0) {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v563 = v47
	goto L5
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(int32(2))%32))), 27458080, 4)))
	v63 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L18
	}
L16:
	;
	v66 = int32(0)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2888, 4))) = v66
	v68 = int32(1)
	v72 = F__Z14open_table_defP3THDP11TABLE_SHAREj(m, l0, v18+int32(2456), v68)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	v66 = v63
	goto L17
L19:
	;
	if v72 != 0 {
		v563 = v68
		goto L5
	} else {
		goto L20
	}
L20:
	;
	goto L6
L21:
	;
	v563 = int32(1)
	goto L5
L22:
	;
	if v82 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3104, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3100, 4)))
	if v84 == v85 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v563 = int32(0)
	goto L5
L25:
	;
	goto L26
L26:
	;
	v88, v88__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(2392), v88, v88__h)
	base.Simd_p_v128_store(m, v18, int32(2416), v88, v88__h)
	base.Simd_p_v128_store(m, v18, int32(1952), v88, v88__h)
	v97 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 384, 4))) = v97
	base.Simd_p_v128_store(m, v18, int32(360), v88, v88__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 396, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 380, 4))) = v18 + int32(376)
	v107 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 376, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 408, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 392, 4))) = v18 + int32(388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 388, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 420, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 404, 4))) = v18 + int32(400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 400, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 416, 4))) = v18 + int32(412)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 412, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 448, 4))) = v97
	v130 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 432, 8))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 428, 4))) = v18 + int32(424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 424, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 460, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 444, 4))) = v18 + int32(440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 440, 4))) = v107
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 492, 8))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 456, 4))) = v18 + int32(452)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 452, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 480, 4))) = v97
	base.Simd_p_v128_store(m, v18, int32(464), v88, v88__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 508, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 488, 4))) = v18 + int32(484)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 484, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 520, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 504, 4))) = v18 + int32(500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 500, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 532, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 516, 4))) = v18 + int32(512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 512, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 544, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 528, 4))) = v18 + int32(524)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 524, 4))) = v107
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 8))) = int64(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 540, 4))) = v18 + int32(536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 536, 4))) = v107
	v192 = v18 + int32(1088)
	if (v192^l1)&int32(3) != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	base.MemoryFill(m, v18+int32(32), int32(0), int32(328))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 208, 4))) = v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 352, 4))) = v18 + int32(360)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4)))
	if v316 != 0 {
		goto L60
	} else {
		goto L61
	}
L28:
	;
	v305 = v300
	goto L27
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))) = uint8(v278)
	if v278&int32(255) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L30:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v276 = v192
	v277 = l1
	v278 = v198
	goto L29
L31:
	;
	goto L32
L32:
	;
	if l1&int32(3) == int32(0) {
		v247 = v192
		v248 = l1
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v255 = int32(-2139062144)
	if (int32(16843008)-v252|v252)&v255 != v255 {
		v276 = v247
		v277 = v248
		v278 = v252
		goto L29
	} else {
		goto L50
	}
L34:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))) = uint8(v203)
	if v203 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v305 = v192
	goto L27
L36:
	;
	goto L37
L37:
	;
	v208 = v18 + int32(1089)
	v210 = l1 + int32(1)
	if v210&int32(3) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v247 = v208
	v248 = v210
	goto L33
L39:
	;
	goto L40
L40:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v215)
	if v215 == int32(0) {
		v300 = v208
		goto L28
	} else {
		goto L41
	}
L41:
	;
	v220 = v18 + int32(1090)
	v222 = l1 + int32(2)
	if v222&int32(3) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v247 = v220
	v248 = v222
	goto L33
L43:
	;
	goto L44
L44:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))) = uint8(v227)
	if v227 == int32(0) {
		v300 = v220
		goto L28
	} else {
		goto L45
	}
L45:
	;
	v231 = int32(3)
	v232 = v18 + int32(1091)
	v234 = l1 + v231
	if v234&v231 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v247 = v232
	v248 = v234
	goto L33
L47:
	;
	goto L48
L48:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))) = uint8(v239)
	if v239 == int32(0) {
		v300 = v232
		goto L28
	} else {
		goto L49
	}
L49:
	;
	v247 = v18 + int32(1092)
	v248 = l1 + int32(4)
	goto L33
L50:
	;
	v259 = v247
	v260 = v248
	v261 = v252
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = v261
	v264 = int32(4)
	v265 = v259 + v264
	v268 = v260 + v264
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v272 = int32(-2139062144)
	if (int32(16843008)-v269|v269)&v272 == v272 {
		v259 = v265
		v260 = v268
		v261 = v269
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v276 = v265
	v277 = v268
	v278 = v269
	goto L29
L53:
	;
	goto L52
L54:
	;
	v305 = v276
	goto L27
L55:
	;
	goto L56
L56:
	;
	v289 = v277 + int32(1)
	v290 = v276
	goto L57
L57:
	;
	v291 = int32(1)
	v292 = v290 + v291
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v293)
	if v293 != 0 {
		v289 = v289 + v291
		v290 = v292
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v300 = v292
	goto L28
L59:
	;
	goto L58
L60:
	;
	v318 = v18 + int32(560)
	if (v318^v316)&int32(3) != 0 {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v438 = v8
	goto L62
L62:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2820, 4)))
	if base.Ui32(int32(497)) < base.Ui32(v439) {
		goto L21
	} else {
		goto L96
	}
L63:
	;
	v433 = v18 + int32(560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = v433
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v433
	v438 = v431
	goto L62
L64:
	;
	v431 = v426
	goto L63
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v404)
	if v404&int32(255) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L66:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	v402 = v318
	v403 = v316
	v404 = v324
	goto L65
L67:
	;
	goto L68
L68:
	;
	if v316&int32(3) == int32(0) {
		v373 = v318
		v374 = v316
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v381 = int32(-2139062144)
	if (int32(16843008)-v378|v378)&v381 != v381 {
		v402 = v373
		v403 = v374
		v404 = v378
		goto L65
	} else {
		goto L86
	}
L70:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))) = uint8(v329)
	if v329 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v431 = v318
	goto L63
L72:
	;
	goto L73
L73:
	;
	v334 = v18 + int32(561)
	v336 = v316 + int32(1)
	if v336&int32(3) == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v373 = v334
	v374 = v336
	goto L69
L75:
	;
	goto L76
L76:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))) = uint8(v341)
	if v341 == int32(0) {
		v426 = v334
		goto L64
	} else {
		goto L77
	}
L77:
	;
	v346 = v18 + int32(562)
	v348 = v316 + int32(2)
	if v348&int32(3) == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v373 = v346
	v374 = v348
	goto L69
L79:
	;
	goto L80
L80:
	;
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))) = uint8(v353)
	if v353 == int32(0) {
		v426 = v346
		goto L64
	} else {
		goto L81
	}
L81:
	;
	v357 = int32(3)
	v358 = v18 + int32(563)
	v360 = v316 + v357
	if v360&v357 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v373 = v358
	v374 = v360
	goto L69
L83:
	;
	goto L84
L84:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))) = uint8(v365)
	if v365 == int32(0) {
		v426 = v358
		goto L64
	} else {
		goto L85
	}
L85:
	;
	v373 = v18 + int32(564)
	v374 = v316 + int32(4)
	goto L69
L86:
	;
	v385 = v373
	v386 = v374
	v387 = v378
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4))) = v387
	v390 = int32(4)
	v391 = v385 + v390
	v394 = v386 + v390
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	v398 = int32(-2139062144)
	if (int32(16843008)-v395|v395)&v398 == v398 {
		v385 = v391
		v386 = v394
		v387 = v395
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v402 = v391
	v403 = v394
	v404 = v395
	goto L65
L89:
	;
	goto L88
L90:
	;
	v431 = v402
	goto L63
L91:
	;
	goto L92
L92:
	;
	v415 = v403 + int32(1)
	v416 = v402
	goto L93
L93:
	;
	v417 = int32(1)
	v418 = v416 + v417
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))) = uint8(v419)
	if v419 != 0 {
		v415 = v415 + v417
		v416 = v418
		goto L93
	} else {
		goto L95
	}
L94:
	;
	v426 = v418
	goto L64
L95:
	;
	goto L94
L96:
	;
	v443 = v18 + int32(2800)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3308, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3100, 4)))
	v453 = v447
	goto L97
L97:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3104, 4)))
	v464 = base.B2i32(base.Ui32(v463) <= base.Ui32(v453))
	if base.Ui32(v463) <= base.Ui32(v453) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v453 = v453 + int32(1)
	goto L97
L100:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 4, 4))) = v445
	F__ZN11TABLE_SHARE7destroyEv(m, v18+int32(1608))
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L3
	} else {
		goto L118
	}
L101:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v453
	v469 = int32(16)
	v473 = F_my_snprintf(m, v305, v469, int32(8428829), v18+v469)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L3
	} else {
		goto L102
	}
L102:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4)))
	if v475 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v453
	v479 = F_my_snprintf(m, v438, int32(16), int32(8428829), v18)
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L3
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, l0, v18+int32(1608), l2, int32(0), l3, v18+int32(1088), int32(1))
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L3
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2888, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2040, 4))) = v489
	F__Z23mhnsw_hlindex_table_defP3THDj(m, v18+int32(24), l0, v446)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L3
	} else {
		goto L108
	}
L108:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	if v495 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v511 = F__ZL26ha_create_table_from_shareP3THDP11TABLE_SHAREP14HA_CREATE_INFOPj(m, l0, v18+int32(1608), v18+int32(32), v18+int32(20))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L3
	} else {
		goto L115
	}
L110:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	v499 = F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m, v18+int32(1608), l0, v498, v495)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L3
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2040, 4))) = int32(0)
	goto L100
L113:
	;
	if v499 == int32(0) {
		goto L109
	} else {
		goto L114
	}
L114:
	;
	goto L112
L115:
	;
	if v511 == int32(0) {
		goto L99
	} else {
		goto L116
	}
L116:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 140, 4)))
	v521 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, v515, v18+int32(1088), v443, v18+int32(2808), int32(0))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L3
	} else {
		goto L117
	}
L117:
	;
	goto L100
L118:
	;
	if base.Ui32(v463) <= base.Ui32(v453) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v563 = int32(0)
	goto L5
L120:
	;
	goto L121
L121:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 140, 4)))
	v535 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, v531, l1, v443, v18+int32(2808), int32(0))
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L3
	} else {
		goto L122
	}
L122:
	;
	goto L21
L123:
	;
	goto L2
L124:
	;
	return int32(0)
}
func F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = base.AtomicLoad32_8u(m, int32(27746224), int32(0))
	if v13&int32(1) != 0 {
		v30 = F_my_malloc(m, int32(4096), int32(16))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			if v30 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l3
				v34 = F_vsnprintf(m, v30, int32(4096), l2, l3)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					v37 = F___pthread_mutex_lock(m, int32(27616828))
					mBase = m.M
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
					F_rewind(m, v39)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
						F__Z18ut_print_timestampP8_IO_FILE(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
							v50 = F_fprintf(m, v48, int32(8945343), v9)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
								v54 = F_fputs(m, v30, v53)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return
								} else {
									v57 = F___pthread_mutex_unlock(m, int32(27616828))
									mBase = m.M
									if l0 == int32(0) {
										F_my_free(m, v30)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return
										} else {
											m.G0 = v9 + int32(16)
											return
										}
									} else {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
										if v60 == int32(0) {
											F_my_free(m, v30)
											mBase = m.M
											v72 = m.ExcPending
											if v72 != 0 {
												return
											} else {
												m.G0 = v9 + int32(16)
												return
											}
										} else {
											v66 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, int32(36), int32(0), v60)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return
											} else {
												F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), v66, v30)
												mBase = m.M
												v69 = m.ExcPending
												if v69 != 0 {
													return
												} else {
													F_my_free(m, v30)
													mBase = m.M
													v72 = m.ExcPending
													if v72 != 0 {
														return
													} else {
														m.G0 = v9 + int32(16)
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
			} else {
				m.G0 = v9 + int32(16)
				return
			}
		}
	} else {
		v17 = F___cxa_guard_acquire(m, int32(27746224))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			if v17 == int32(0) {
				v30 = F_my_malloc(m, int32(4096), int32(16))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					if v30 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l3
						v34 = F_vsnprintf(m, v30, int32(4096), l2, l3)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							v37 = F___pthread_mutex_lock(m, int32(27616828))
							mBase = m.M
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
							F_rewind(m, v39)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
								F__Z18ut_print_timestampP8_IO_FILE(m, v43)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
									v50 = F_fprintf(m, v48, int32(8945343), v9)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return
									} else {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
										v54 = F_fputs(m, v30, v53)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return
										} else {
											v57 = F___pthread_mutex_unlock(m, int32(27616828))
											mBase = m.M
											if l0 == int32(0) {
												F_my_free(m, v30)
												mBase = m.M
												v72 = m.ExcPending
												if v72 != 0 {
													return
												} else {
													m.G0 = v9 + int32(16)
													return
												}
											} else {
												v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
												if v60 == int32(0) {
													F_my_free(m, v30)
													mBase = m.M
													v72 = m.ExcPending
													if v72 != 0 {
														return
													} else {
														m.G0 = v9 + int32(16)
														return
													}
												} else {
													v66 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, int32(36), int32(0), v60)
													mBase = m.M
													v67 = m.ExcPending
													if v67 != 0 {
														return
													} else {
														F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), v66, v30)
														mBase = m.M
														v69 = m.ExcPending
														if v69 != 0 {
															return
														} else {
															F_my_free(m, v30)
															mBase = m.M
															v72 = m.ExcPending
															if v72 != 0 {
																return
															} else {
																m.G0 = v9 + int32(16)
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
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616824, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4))) = v23
				F___cxa_guard_release(m, int32(27746224))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					v30 = F_my_malloc(m, int32(4096), int32(16))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						if v30 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l3
							v34 = F_vsnprintf(m, v30, int32(4096), l2, l3)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return
							} else {
								v37 = F___pthread_mutex_lock(m, int32(27616828))
								mBase = m.M
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
								F_rewind(m, v39)
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return
								} else {
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
									F__Z18ut_print_timestampP8_IO_FILE(m, v43)
									mBase = m.M
									v45 = m.ExcPending
									if v45 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
										v50 = F_fprintf(m, v48, int32(8945343), v9)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return
										} else {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746220, 0, 4)))
											v54 = F_fputs(m, v30, v53)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return
											} else {
												v57 = F___pthread_mutex_unlock(m, int32(27616828))
												mBase = m.M
												if l0 == int32(0) {
													F_my_free(m, v30)
													mBase = m.M
													v72 = m.ExcPending
													if v72 != 0 {
														return
													} else {
														m.G0 = v9 + int32(16)
														return
													}
												} else {
													v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
													if v60 == int32(0) {
														F_my_free(m, v30)
														mBase = m.M
														v72 = m.ExcPending
														if v72 != 0 {
															return
														} else {
															m.G0 = v9 + int32(16)
															return
														}
													} else {
														v66 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, int32(36), int32(0), v60)
														mBase = m.M
														v67 = m.ExcPending
														if v67 != 0 {
															return
														} else {
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), v66, v30)
															mBase = m.M
															v69 = m.ExcPending
															if v69 != 0 {
																return
															} else {
																F_my_free(m, v30)
																mBase = m.M
																v72 = m.ExcPending
																if v72 != 0 {
																	return
																} else {
																	m.G0 = v9 + int32(16)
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
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__Z15que_fork_createP16mem_block_info_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(24))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(36))), 0, 4)))
	v13 = v11 + int32(96)
	if base.Ui32(v8) < base.Ui32(v13) {
		v16 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l0, int32(92))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
			v25 = v16
			v26 = v22 + int32(96)
			v27 = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4))) = v26
			v31 = v25 + v27
			v34 = int32(0)
			base.MemoryFill(m, v31+int32(4), v34, int32(84))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 4))) = int32(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4))) = v31
			return v31
		}
	} else {
		v25 = v5
		v26 = v13
		v27 = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4))) = v26
		v31 = v25 + v27
		v34 = int32(0)
		base.MemoryFill(m, v31+int32(4), v34, int32(84))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 4))) = int32(64)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4))) = v34
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4))) = v31
		return v31
	}
}
func F__Z15rename_file_extPKcS0_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	v5 = m.G0
	v7 = v5 - int32(1088)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(0)
	v13 = v7 + int32(560)
	v14 = int32(16)
	v18 = m.G0
	v20 = v18 - v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v7 + v14
	if l0 != 0 {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
		v23 = v13
		v24 = l0
		v25 = v22
		for {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v28)
			if v28 != 0 {
				v30 = int32(1)
				v23 = v23 + v30
				v24 = v24 + v30
				continue
			} else {
			}
			v35 = v25 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			if v37 != 0 {
				v24 = v37
				v25 = v35
				continue
			} else {
				break
			}
			break
		}
		v38 = v23
	} else {
		v38 = v13
	}
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l2
	v49 = v7 + int32(32)
	v52 = m.G0
	v54 = v52 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v7
	if l1 != 0 {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
		v57 = v49
		v58 = l1
		v59 = v56
		for {
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v62)
			if v62 != 0 {
				v64 = int32(1)
				v57 = v57 + v64
				v58 = v58 + v64
				continue
			} else {
			}
			v69 = v59 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
			if v71 != 0 {
				v58 = v71
				v59 = v69
				continue
			} else {
				break
			}
			break
		}
		v72 = v57
	} else {
		v72 = v49
	}
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v77)
	v84 = F_my_rename(m, v7+int32(560), v7+int32(32), int32(0))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(1088)
		return v84
	}
}
