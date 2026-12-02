package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z13backup_unlockP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	if v3 != 0 {
		F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l0+int32(296), v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = int32(0)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = int32(0)
		return
	}
}
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v64 int64
	_ = v64
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))))
	if l4 != 0 {
		v24 = l4
	} else {
		v24 = v13 + int32(12)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 192, 4)))
	if v26&int32(16) != 0 {
	} else {
	}
	v41 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(l1)|v18<<(uint(int64(32))%64), l2, int32(0), int32(10), l3, v24)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		return int32(0)
	} else {
		if v41 != 0 {
			F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v41, l0)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 168, 4)))
				v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 42, 1))))
				if v48&int32(1) == base.B2i32(int32(0) <= v52) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(106)
					v178 = int32(0)
				} else {
					v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(66))), 0, 8)))
					v60 = int64(56)
					v62 = int64(65280)
					v64 = int64(40)
					v67 = int64(16711680)
					v69 = int64(24)
					v71 = int64(4278190080)
					v73 = int64(8)
					if v56 != v59<<(uint(v60)%64)|v59&v62<<(uint(v64)%64)|(v59&v67<<(uint(v69)%64)|v59&v71<<(uint(v73)%64))|(int64(base.Ui64(v59)>>(uint(v73)%64))&v71|int64(base.Ui64(v59)>>(uint(v69)%64))&v67|(int64(base.Ui64(v59)>>(uint(v64)%64))&v62|int64(base.Ui64(v59)>>(uint(v60)%64)))) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(106)
						v178 = int32(0)
					} else {
						v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 2))))
						v97 = int32(8)
						v103 = (v96<<(uint(v97)%32) | int32(base.Ui32(v96)>>(uint(v97)%32))) & int32(65535)
						if base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v103-int32(17854)))&base.B2i32(v103 != int32(18)) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(106)
							v178 = int32(0)
						} else {
							v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
							if int32(base.Ui32(v111&int32(16))>>(uint(int32(4))%32))^base.B2i32(v96 != int32(48709)) != 0 {
								v129 = base.AtomicLoad32_16u(m, v41, int32(30))
								if v129 == int32(0) {
									v134 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
									base.AtomicStore32_16(m, v41, int32(30), v134)
								} else {
								}
								v138 = base.AtomicLoad32_16u(m, v41, int32(178))
								if v138&int32(16) != 0 {
								} else {
									v143 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
									if v143 != 0 {
										v145 = base.AtomicLoad32_16u(m, v41, int32(30))
										if v145 == int32(0) {
										} else {
											v150 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
											if base.Ui32((v150-v145)&int32(65535)) <= base.Ui32(v143) {
											} else {
												v158 = base.AtomicRmwOr32_16u(m, v41, int32(178), int32(16))
											}
										}
									} else {
										v158 = base.AtomicRmwOr32_16u(m, v41, int32(178), int32(16))
									}
								}
								if l5 == int32(0) {
									v178 = v41
								} else {
									if v129 != int32(0) {
										v178 = v41
									} else {
										v165 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v165)
										v178 = v41
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(106)
								v178 = int32(0)
							}
						}
					}
				}
				m.G0 = v13 + int32(16)
				return v178
			}
		} else {
			v167 = int32(0)
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			if v168 != int32(63) {
				v178 = v167
				m.G0 = v13 + int32(16)
				return v178
			} else {
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v173 = F__Z24innodb_decryption_failedP3THDP12dict_table_t(m, int32(0), v172)
				mBase = m.M
				v174 = m.ExcPending
				if v174 != 0 {
					return int32(0)
				} else {
					v178 = v167
					m.G0 = v13 + int32(16)
					return v178
				}
			}
		}
	}
}
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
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
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int64
	_ = v67
	var v72 int32
	_ = v72
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int64
	_ = v158
	var v164 int32
	_ = v164
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	v7 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v24 = v23 + l1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v25 == v7 {
		F__ZL17flst_add_to_emptyP11buf_block_ttS0_tP5mtr_t(m, l0, l1, l2, l3, l5)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v218 = v7
			m.G0 = v21 + int32(16)
			return v218
		}
	} else {
		v32 = int32(37)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10, 4)))
		v39 = int32(8)
		v43 = int32(base.Ui32((v33^base.I32_rotr(v33, int32(16)))&int32(-16711936))>>(uint(v39)%32)) ^ base.I32_rotr(v33, v39)
		if base.Ui32(l4) <= base.Ui32(v43) {
			v218 = v32
			m.G0 = v21 + int32(16)
			return v218
		} else {
			v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 14, 2))))
			v46 = int32(8)
			v50 = v45<<(uint(v46)%32) | int32(base.Ui32(v45)>>(uint(v46)%32))
			v52 = v50 & int32(65535)
			if base.Ui32(v52) < base.Ui32(int32(38)) {
				v218 = v32
				m.G0 = v21 + int32(16)
				return v218
			} else {
				v57 = base.AtomicLoad32_16u(m, l0, int32(178))
				v59 = v57 & int32(7)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
				if v59 != 0 {
					v63 = int32(512) << (uint(v59) % 32)
				} else {
					v63 = v62
				}
				if base.Ui32(v63-int32(8)) <= base.Ui32(v52) {
					v218 = v32
					m.G0 = v21 + int32(16)
					return v218
				} else {
					v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					if v43 == base.I32_wrap_i64(v67) {
						v90 = l2
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
						v93 = v92 + v52
						v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 10, 2))))
						v95 = int32(8)
						v99 = v94<<(uint(v95)%32) | int32(base.Ui32(v94)>>(uint(v95)%32))
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 6, 4)))
						v110 = int32(base.Ui32((v100^base.I32_rotr(v100, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v100, v95)
						if base.Ui32(l4) <= base.Ui32(v110) {
							if v100 == int32(-1) {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
								F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v131+l3, v133, v50&int32(65535), l5)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
									F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v138+l3+int32(6), v110, v99&int32(65535), l5)
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(0)
										if v100 == int32(-1) {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v150+l1+int32(10), v154, l3, l5)
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
												v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
												mBase = m.M
												v195 = m.ExcPending
												if v195 != 0 {
													return int32(0)
												} else {
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													v197 = v196 + l1
													v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
													v204 = int32(8)
													v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
													mBase = m.M
													v212 = m.ExcPending
													if v212 != 0 {
														return int32(0)
													} else {
														v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
														v218 = v213
														m.G0 = v21 + int32(16)
														return v218
													}
												}
											}
										} else {
											v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))))
											v164 = base.AtomicLoad32_16u(m, l2, int32(178))
											v175 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v110)|v158<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l5, v21+int32(12))
											mBase = m.M
											v176 = m.ExcPending
											if v176 != 0 {
												return int32(0)
											} else {
												if v175 == int32(0) {
													v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
													v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
													mBase = m.M
													v195 = m.ExcPending
													if v195 != 0 {
														return int32(0)
													} else {
														v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														v197 = v196 + l1
														v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
														v204 = int32(8)
														v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
														mBase = m.M
														v212 = m.ExcPending
														if v212 != 0 {
															return int32(0)
														} else {
															v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
															v218 = v213
															m.G0 = v21 + int32(16)
															return v218
														}
													}
												} else {
													v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 168, 4)))
													v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v175, v179+v99&int32(65535), v183, l3, l5)
													mBase = m.M
													v185 = m.ExcPending
													if v185 != 0 {
														return int32(0)
													} else {
														v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
														mBase = m.M
														v195 = m.ExcPending
														if v195 != 0 {
															return int32(0)
														} else {
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
															v197 = v196 + l1
															v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
															v204 = int32(8)
															v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
															mBase = m.M
															v212 = m.ExcPending
															if v212 != 0 {
																return int32(0)
															} else {
																v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																v218 = v213
																m.G0 = v21 + int32(16)
																return v218
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v218 = v32
								m.G0 = v21 + int32(16)
								return v218
							}
						} else {
							v115 = v99 & int32(65535)
							if base.Ui32(v115) < base.Ui32(int32(38)) {
								v218 = v32
								m.G0 = v21 + int32(16)
								return v218
							} else {
								v120 = base.AtomicLoad32_16u(m, l0, int32(178))
								v122 = v120 & int32(7)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								if v122 != 0 {
									v126 = int32(512) << (uint(v122) % 32)
								} else {
									v126 = v125
								}
								if base.Ui32(v126-int32(8)) <= base.Ui32(v115) {
									v218 = v32
									m.G0 = v21 + int32(16)
									return v218
								} else {
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
									F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v131+l3, v133, v50&int32(65535), l5)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
										F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v138+l3+int32(6), v110, v99&int32(65535), l5)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(0)
											if v100 == int32(-1) {
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v150+l1+int32(10), v154, l3, l5)
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
													v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
													mBase = m.M
													v195 = m.ExcPending
													if v195 != 0 {
														return int32(0)
													} else {
														v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														v197 = v196 + l1
														v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
														v204 = int32(8)
														v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
														mBase = m.M
														v212 = m.ExcPending
														if v212 != 0 {
															return int32(0)
														} else {
															v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
															v218 = v213
															m.G0 = v21 + int32(16)
															return v218
														}
													}
												}
											} else {
												v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))))
												v164 = base.AtomicLoad32_16u(m, l2, int32(178))
												v175 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v110)|v158<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l5, v21+int32(12))
												mBase = m.M
												v176 = m.ExcPending
												if v176 != 0 {
													return int32(0)
												} else {
													if v175 == int32(0) {
														v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
														mBase = m.M
														v195 = m.ExcPending
														if v195 != 0 {
															return int32(0)
														} else {
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
															v197 = v196 + l1
															v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
															v204 = int32(8)
															v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
															mBase = m.M
															v212 = m.ExcPending
															if v212 != 0 {
																return int32(0)
															} else {
																v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																v218 = v213
																m.G0 = v21 + int32(16)
																return v218
															}
														}
													} else {
														v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 168, 4)))
														v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v175, v179+v99&int32(65535), v183, l3, l5)
														mBase = m.M
														v185 = m.ExcPending
														if v185 != 0 {
															return int32(0)
														} else {
															v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
															mBase = m.M
															v195 = m.ExcPending
															if v195 != 0 {
																return int32(0)
															} else {
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
																v197 = v196 + l1
																v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
																v204 = int32(8)
																v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
																mBase = m.M
																v212 = m.ExcPending
																if v212 != 0 {
																	return int32(0)
																} else {
																	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																	v218 = v213
																	m.G0 = v21 + int32(16)
																	return v218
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
					} else {
						v72 = base.AtomicLoad32_16u(m, l2, int32(178))
						v87 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v43)|v67&int64(-4294967296), int32(4), int32(0), int32(16), l5, v21+int32(8))
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							if v87 != 0 {
								v90 = v87
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
								v93 = v92 + v52
								v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 10, 2))))
								v95 = int32(8)
								v99 = v94<<(uint(v95)%32) | int32(base.Ui32(v94)>>(uint(v95)%32))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 6, 4)))
								v110 = int32(base.Ui32((v100^base.I32_rotr(v100, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v100, v95)
								if base.Ui32(l4) <= base.Ui32(v110) {
									if v100 == int32(-1) {
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
										F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v131+l3, v133, v50&int32(65535), l5)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
											F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v138+l3+int32(6), v110, v99&int32(65535), l5)
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(0)
												if v100 == int32(-1) {
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v150+l1+int32(10), v154, l3, l5)
													mBase = m.M
													v156 = m.ExcPending
													if v156 != 0 {
														return int32(0)
													} else {
														v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
														mBase = m.M
														v195 = m.ExcPending
														if v195 != 0 {
															return int32(0)
														} else {
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
															v197 = v196 + l1
															v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
															v204 = int32(8)
															v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
															mBase = m.M
															v212 = m.ExcPending
															if v212 != 0 {
																return int32(0)
															} else {
																v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																v218 = v213
																m.G0 = v21 + int32(16)
																return v218
															}
														}
													}
												} else {
													v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))))
													v164 = base.AtomicLoad32_16u(m, l2, int32(178))
													v175 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v110)|v158<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l5, v21+int32(12))
													mBase = m.M
													v176 = m.ExcPending
													if v176 != 0 {
														return int32(0)
													} else {
														if v175 == int32(0) {
															v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
															mBase = m.M
															v195 = m.ExcPending
															if v195 != 0 {
																return int32(0)
															} else {
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
																v197 = v196 + l1
																v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
																v204 = int32(8)
																v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
																mBase = m.M
																v212 = m.ExcPending
																if v212 != 0 {
																	return int32(0)
																} else {
																	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																	v218 = v213
																	m.G0 = v21 + int32(16)
																	return v218
																}
															}
														} else {
															v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 168, 4)))
															v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v175, v179+v99&int32(65535), v183, l3, l5)
															mBase = m.M
															v185 = m.ExcPending
															if v185 != 0 {
																return int32(0)
															} else {
																v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
																v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
																mBase = m.M
																v195 = m.ExcPending
																if v195 != 0 {
																	return int32(0)
																} else {
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
																	v197 = v196 + l1
																	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
																	v204 = int32(8)
																	v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
																	mBase = m.M
																	v212 = m.ExcPending
																	if v212 != 0 {
																		return int32(0)
																	} else {
																		v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																		v218 = v213
																		m.G0 = v21 + int32(16)
																		return v218
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v218 = v32
										m.G0 = v21 + int32(16)
										return v218
									}
								} else {
									v115 = v99 & int32(65535)
									if base.Ui32(v115) < base.Ui32(int32(38)) {
										v218 = v32
										m.G0 = v21 + int32(16)
										return v218
									} else {
										v120 = base.AtomicLoad32_16u(m, l0, int32(178))
										v122 = v120 & int32(7)
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
										if v122 != 0 {
											v126 = int32(512) << (uint(v122) % 32)
										} else {
											v126 = v125
										}
										if base.Ui32(v126-int32(8)) <= base.Ui32(v115) {
											v218 = v32
											m.G0 = v21 + int32(16)
											return v218
										} else {
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
											F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v131+l3, v133, v50&int32(65535), l5)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
												F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v138+l3+int32(6), v110, v99&int32(65535), l5)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(0)
													if v100 == int32(-1) {
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v150+l1+int32(10), v154, l3, l5)
														mBase = m.M
														v156 = m.ExcPending
														if v156 != 0 {
															return int32(0)
														} else {
															v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
															mBase = m.M
															v195 = m.ExcPending
															if v195 != 0 {
																return int32(0)
															} else {
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
																v197 = v196 + l1
																v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
																v204 = int32(8)
																v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
																mBase = m.M
																v212 = m.ExcPending
																if v212 != 0 {
																	return int32(0)
																} else {
																	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																	v218 = v213
																	m.G0 = v21 + int32(16)
																	return v218
																}
															}
														}
													} else {
														v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))))
														v164 = base.AtomicLoad32_16u(m, l2, int32(178))
														v175 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v110)|v158<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l5, v21+int32(12))
														mBase = m.M
														v176 = m.ExcPending
														if v176 != 0 {
															return int32(0)
														} else {
															if v175 == int32(0) {
																v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
																v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
																mBase = m.M
																v195 = m.ExcPending
																if v195 != 0 {
																	return int32(0)
																} else {
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
																	v197 = v196 + l1
																	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
																	v204 = int32(8)
																	v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
																	mBase = m.M
																	v212 = m.ExcPending
																	if v212 != 0 {
																		return int32(0)
																	} else {
																		v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																		v218 = v213
																		m.G0 = v21 + int32(16)
																		return v218
																	}
																}
															} else {
																v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 168, 4)))
																v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v175, v179+v99&int32(65535), v183, l3, l5)
																mBase = m.M
																v185 = m.ExcPending
																if v185 != 0 {
																	return int32(0)
																} else {
																	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
																	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v90, v189+v52+int32(6), v193, l3, l5)
																	mBase = m.M
																	v195 = m.ExcPending
																	if v195 != 0 {
																		return int32(0)
																	} else {
																		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
																		v197 = v196 + l1
																		v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
																		v204 = int32(8)
																		v211 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l0, v197, int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32))^base.I32_rotr(v198, v204)+int32(1))
																		mBase = m.M
																		v212 = m.ExcPending
																		if v212 != 0 {
																			return int32(0)
																		} else {
																			v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
																			v218 = v213
																			m.G0 = v21 + int32(16)
																			return v218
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
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
								v218 = v89
								m.G0 = v21 + int32(16)
								return v218
							}
						}
					}
				}
			}
		}
	}
}
func F__Z13handle_selectP3THDP3LEXP13select_resulty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v12 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 556, 4)))
	v105 = v100 | base.B2i32(v102 == int32(5))
	if v105 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L2:
	;
	v71 = l1 + int32(120)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1552, 4)))
	if v72 != 0 {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	v24 = l1 + int32(120)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1412, 4)))
	v28 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, v24, v25, l2, l3|int64(2199023255552))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1432, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v13-int32(1)) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L3
L9:
	;
	goto L4
L10:
	;
	goto L3
L11:
	;
	v67 = F__ZN18st_select_lex_unit7cleanupEv(m, v24)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L12
	} else {
		goto L29
	}
L12:
	;
	return int32(0)
L13:
	;
	if v28 != 0 {
		v66 = int32(1)
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1472, 1))))
	if v32&int32(8) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1476, 4)))
	if v42 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 1))))
	if v37 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1480, 1))))
	if v38&int32(4) != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v66 = int32(0)
	goto L11
L19:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1428, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m, v44, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v63 = F__ZN18st_select_lex_unit10exec_innerEv(m, v24)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L12
	} else {
		goto L28
	}
L22:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1472, 1))))
	if v48&int32(8) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1428, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 48, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2352, 4)))
	F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query(m, v24, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L12
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1476, 4)))
	v59 = F__ZN14select_handler7executeEv(m, v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L12
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v66 = base.B2i32(v59 != int32(0))
	goto L11
L28:
	;
	v66 = v63
	goto L11
L29:
	;
	v100 = v67 | v66
	goto L1
L30:
	;
	v76 = v72
	goto L32
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1556, 4)))
	if v73 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m, v71, v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L12
	} else {
		goto L36
	}
L33:
	;
	v74 = v73
	goto L35
L34:
	;
	v74 = v9
	goto L35
L35:
	;
	v76 = v74
	goto L32
L36:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 324, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 332, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 396, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 400, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 336, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3072, 4)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v94 = F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex(m, l0, v79, v9+int32(360), v82, v83+v84, v86, v87, v88, v89, v90|v91|l3, l2, v71, v9)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L12
	} else {
		goto L37
	}
L37:
	;
	v100 = v94
	goto L1
L38:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 44, 4)))
	m.T0[v109].(func(*base.Module, int32))(m, l2)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L12
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v112 != int32(6) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4544, 8))) = int64(-1)
	v121 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7548, 1))) = uint8(v121)
	return v105
L43:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10447, 1))))
	if v115 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L12
	} else {
		goto L45
	}
L45:
	;
	goto L42
}
func F__Z13ut_find_primem(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 float64
	_ = v15
	var v23 int32
	_ = v23
	var v24 float64
	_ = v24
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	v6 = l0 + int32(100)
	v8 = int32(1)
	goto L1
L1:
	;
	v13 = v8 << (uint(int32(1)) % 32)
	if base.Ui32(v13) < base.Ui32(v6) {
		v8 = v13
		goto L1
	} else {
		goto L3
	}
L2:
	;
	v15 = base.F64_convert_i32_u(v6)
	if base.F64_gt(base.F64_mul(base.F64_convert_i32_u(v8), float64(1.05)), v15) != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	goto L2
L4:
	;
	v23 = base.I32_trunc_sat_f64_u(base.F64_mul(v15, float64(1.0412321)))
	goto L6
L5:
	;
	v23 = v6
	goto L6
L6:
	;
	v24 = base.F64_convert_i32_u(v23)
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(v13), float64(0.95)), v24) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v32 = base.I32_trunc_sat_f64_u(base.F64_mul(v24, float64(1.1131347)))
	goto L9
L8:
	;
	v32 = v23
	goto L9
L9:
	;
	if base.Ui32(v13-int32(20)) < base.Ui32(v32) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v38 = v32 + int32(30)
	goto L12
L11:
	;
	v38 = v32
	goto L12
L12:
	;
	v42 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v38), float64(1.0132677)))
	if base.Ui32(v42) < base.Ui32(int32(4)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return v42
L14:
	;
	goto L15
L15:
	;
	v47 = v42
	goto L16
L16:
	;
	v51 = int32(2)
	goto L19
L17:
	;
	return int32(0)
L18:
	;
	v64 = v47 + int32(1)
	if base.Ui32(int32(3)) < base.Ui32(v64) {
		v47 = v64
		goto L16
	} else {
		goto L23
	}
L19:
	;
	v55 = base.I32_rem_u_s(v47, v51)
	if v55 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	return v47
L21:
	;
	v59 = v51 + int32(1)
	if base.Ui32(v59*v59) <= base.Ui32(v47) {
		v51 = v59
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L17
}
