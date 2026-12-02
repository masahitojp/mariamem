package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z22fseg_page_is_allocatedP5mtr_tP11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	v4 = int32(0)
	v12 = m.G0
	v13 = int32(16)
	v14 = v12 - v13
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	if v16&v13 == v4 {
		v25 = int32(base.Ui32(v16)>>(uint(int32(1))%32)) & int32(7)
		if v25 != 0 {
			v28 = int32(512) << (uint(v25) % 32)
		} else {
			v28 = int32(0)
		}
		v29 = v28
	} else {
		v29 = v4
	}
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	v36 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 4)))
	if v35 != v39 {
		F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, l0, l1)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v187 = m.ExcPending
			if v187 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
			if base.Ui32(v43) <= base.Ui32(l2) {
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v34, v171)
				mBase = m.M
				v173 = m.ExcPending
				if v173 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v187 = m.ExcPending
					if v187 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					m.G0 = v14 + int32(16)
					return v188
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
				if base.Ui32(v45) <= base.Ui32(l2) {
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v34, v171)
					mBase = m.M
					v173 = m.ExcPending
					if v173 != 0 {
						m.ExcPending = 0
						m.G0 = v14
						F__ZSt9terminatev(m)
						mBase = m.M
						v187 = m.ExcPending
						if v187 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						m.G0 = v14 + int32(16)
						return v188
					}
				} else {
					if v29 != 0 {
						v48 = v29
					} else {
						v48 = v31
					}
					v50 = l2 & (int32(0) - v48)
					v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
					if v57&int32(16) != 0 {
					} else {
					}
					v75 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v50)|v52<<(uint(int64(32))%64), int32(1), int32(0), int32(16), l0, v14+int32(12))
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						m.ExcPending = 0
						m.G0 = v14
						F__ZSt9terminatev(m)
						mBase = m.M
						v187 = m.ExcPending
						if v187 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v75 == int32(0) {
						} else {
							if v50 != 0 {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 168, 4)))
								v110 = v79
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
								v126 = base.B2i32(base.Ui32(v116) < base.Ui32(int32(14)))
								if base.Ui32(v116) < base.Ui32(int32(14)) {
									v127 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v116)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
								} else {
									v127 = int32(40)
								}
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								if v29 != 0 {
									v130 = v29
								} else {
									v130 = v129
								}
								if base.Ui32(v116) < base.Ui32(int32(14)) {
									v137 = int32(20) - v116
								} else {
									v137 = int32(6)
								}
								if base.Ui32(v116) < base.Ui32(int32(14)) {
									v146 = int32(base.Ui32(int32(1048576))>>(uint(v116)%32)) - int32(1)
								} else {
									v146 = int32(63)
								}
								v148 = int32(1)
								v149 = v146 & l2 << (uint(v148) % 32)
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v127*int32(base.Ui32((v130-int32(1))&l2)>>(uint(v137)%32))+int32(base.Ui32(v149)>>(uint(int32(3))%32)))), 174, 1))))
								if int32(base.Ui32(v153)>>(uint(v149&int32(6))%32))&v148 != 0 {
									v159 = int32(0)
								} else {
									v159 = int32(9)
								}
								v163 = v159
							} else {
								v80 = int32(37)
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 168, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 50, 4)))
								v89 = int32(8)
								if v81 != int32(base.Ui32((v83^base.I32_rotr(v83, int32(16)))&int32(-16711936))>>(uint(v89)%32))^base.I32_rotr(v83, v89) {
									v163 = v80
								} else {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 46, 4)))
									v102 = int32(8)
									if v95 != int32(base.Ui32((v96^base.I32_rotr(v96, int32(16)))&int32(-16711936))>>(uint(v102)%32))^base.I32_rotr(v96, v102) {
										v163 = v80
									} else {
										v110 = v82
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
										v126 = base.B2i32(base.Ui32(v116) < base.Ui32(int32(14)))
										if base.Ui32(v116) < base.Ui32(int32(14)) {
											v127 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v116)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
										} else {
											v127 = int32(40)
										}
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
										if v29 != 0 {
											v130 = v29
										} else {
											v130 = v129
										}
										if base.Ui32(v116) < base.Ui32(int32(14)) {
											v137 = int32(20) - v116
										} else {
											v137 = int32(6)
										}
										if base.Ui32(v116) < base.Ui32(int32(14)) {
											v146 = int32(base.Ui32(int32(1048576))>>(uint(v116)%32)) - int32(1)
										} else {
											v146 = int32(63)
										}
										v148 = int32(1)
										v149 = v146 & l2 << (uint(v148) % 32)
										v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v127*int32(base.Ui32((v130-int32(1))&l2)>>(uint(v137)%32))+int32(base.Ui32(v149)>>(uint(int32(3))%32)))), 174, 1))))
										if int32(base.Ui32(v153)>>(uint(v149&int32(6))%32))&v148 != 0 {
											v159 = int32(0)
										} else {
											v159 = int32(9)
										}
										v163 = v159
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v163
						}
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v34, v171)
						mBase = m.M
						v173 = m.ExcPending
						if v173 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v187 = m.ExcPending
							if v187 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							m.G0 = v14 + int32(16)
							return v188
						}
					}
				}
			}
		}
	} else {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
		if base.Ui32(v43) <= base.Ui32(l2) {
			v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v34, v171)
			mBase = m.M
			v173 = m.ExcPending
			if v173 != 0 {
				m.ExcPending = 0
				m.G0 = v14
				F__ZSt9terminatev(m)
				mBase = m.M
				v187 = m.ExcPending
				if v187 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				m.G0 = v14 + int32(16)
				return v188
			}
		} else {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
			if base.Ui32(v45) <= base.Ui32(l2) {
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v34, v171)
				mBase = m.M
				v173 = m.ExcPending
				if v173 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v187 = m.ExcPending
					if v187 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					m.G0 = v14 + int32(16)
					return v188
				}
			} else {
				if v29 != 0 {
					v48 = v29
				} else {
					v48 = v31
				}
				v50 = l2 & (int32(0) - v48)
				v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
				if v57&int32(16) != 0 {
				} else {
				}
				v75 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v50)|v52<<(uint(int64(32))%64), int32(1), int32(0), int32(16), l0, v14+int32(12))
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v187 = m.ExcPending
					if v187 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v75 == int32(0) {
					} else {
						if v50 != 0 {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 168, 4)))
							v110 = v79
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
							v126 = base.B2i32(base.Ui32(v116) < base.Ui32(int32(14)))
							if base.Ui32(v116) < base.Ui32(int32(14)) {
								v127 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v116)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
							} else {
								v127 = int32(40)
							}
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
							if v29 != 0 {
								v130 = v29
							} else {
								v130 = v129
							}
							if base.Ui32(v116) < base.Ui32(int32(14)) {
								v137 = int32(20) - v116
							} else {
								v137 = int32(6)
							}
							if base.Ui32(v116) < base.Ui32(int32(14)) {
								v146 = int32(base.Ui32(int32(1048576))>>(uint(v116)%32)) - int32(1)
							} else {
								v146 = int32(63)
							}
							v148 = int32(1)
							v149 = v146 & l2 << (uint(v148) % 32)
							v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v127*int32(base.Ui32((v130-int32(1))&l2)>>(uint(v137)%32))+int32(base.Ui32(v149)>>(uint(int32(3))%32)))), 174, 1))))
							if int32(base.Ui32(v153)>>(uint(v149&int32(6))%32))&v148 != 0 {
								v159 = int32(0)
							} else {
								v159 = int32(9)
							}
							v163 = v159
						} else {
							v80 = int32(37)
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 168, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 50, 4)))
							v89 = int32(8)
							if v81 != int32(base.Ui32((v83^base.I32_rotr(v83, int32(16)))&int32(-16711936))>>(uint(v89)%32))^base.I32_rotr(v83, v89) {
								v163 = v80
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 46, 4)))
								v102 = int32(8)
								if v95 != int32(base.Ui32((v96^base.I32_rotr(v96, int32(16)))&int32(-16711936))>>(uint(v102)%32))^base.I32_rotr(v96, v102) {
									v163 = v80
								} else {
									v110 = v82
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
									v126 = base.B2i32(base.Ui32(v116) < base.Ui32(int32(14)))
									if base.Ui32(v116) < base.Ui32(int32(14)) {
										v127 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v116)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
									} else {
										v127 = int32(40)
									}
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
									if v29 != 0 {
										v130 = v29
									} else {
										v130 = v129
									}
									if base.Ui32(v116) < base.Ui32(int32(14)) {
										v137 = int32(20) - v116
									} else {
										v137 = int32(6)
									}
									if base.Ui32(v116) < base.Ui32(int32(14)) {
										v146 = int32(base.Ui32(int32(1048576))>>(uint(v116)%32)) - int32(1)
									} else {
										v146 = int32(63)
									}
									v148 = int32(1)
									v149 = v146 & l2 << (uint(v148) % 32)
									v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v127*int32(base.Ui32((v130-int32(1))&l2)>>(uint(v137)%32))+int32(base.Ui32(v149)>>(uint(int32(3))%32)))), 174, 1))))
									if int32(base.Ui32(v153)>>(uint(v149&int32(6))%32))&v148 != 0 {
										v159 = int32(0)
									} else {
										v159 = int32(9)
									}
									v163 = v159
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v163
					}
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v34, v171)
					mBase = m.M
					v173 = m.ExcPending
					if v173 != 0 {
						m.ExcPending = 0
						m.G0 = v14
						F__ZSt9terminatev(m)
						mBase = m.M
						v187 = m.ExcPending
						if v187 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						m.G0 = v14 + int32(16)
						return v188
					}
				}
			}
		}
	}
}
func F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int64
	_ = v324
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v346 int32
	_ = v346
	var v364 int32
	_ = v364
	var v367 int64
	_ = v367
	var v389 int32
	_ = v389
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 42, 1))))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v31 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v22+int32(8), int32(27585512), v29, v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v22 + int32(16)
	return
L4:
	;
	F__ZN14LockMultiGuardD2Ev(m, v31)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L5
	} else {
		goto L94
	}
L5:
	;
	return
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v34 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v38 = v34
	goto L8
L8:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 8)))
	if v29 != v56 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if int32(0) <= v25 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	if v58 != 0 {
		v38 = v58
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	goto L4
L14:
	;
	v63 = int32(-5)
	goto L16
L15:
	;
	v63 = int32(-4)
	goto L16
L16:
	;
	v65 = v38
	goto L17
L17:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	v93 = l2
	v99 = l3
	goto L19
L19:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v63)), 0, 2))))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(4))), 0, 4)))
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v63)), 0, 2))))
	goto L21
L20:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 8)))
	v346 = v65
	goto L90
L21:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v117 = v115 + int32(88)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v124&int32(15) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v269 = int32(8)
	v277 = int32(base.Ui32((v109<<(uint(v269)%32)|int32(base.Ui32(v109)>>(uint(v269)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v265 != 0 {
		goto L71
	} else {
		goto L72
	}
L24:
	;
	goto L22
L25:
	;
	v130 = int32(10)
	v132 = base.AtomicRmwCmpxchg32(m, v117, int32(4), int32(0), v130)
	v265 = v132 & v130
	goto L24
L26:
	;
	goto L27
L27:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v138 = v136 & int32(1073741823)
	v139 = m.G1
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(4))), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 4)))
	if v138 != v143 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v265 = v258
	goto L24
L29:
	;
	v258 = v252
	goto L28
L30:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4))) = v228
	v231 = v142 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4))) = v231
	v234 = v115 + int32(104)
	if v228 != v231 {
		goto L67
	} else {
		goto L68
	}
L31:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	if v215 == int32(0) {
		v225 = v212
		goto L30
	} else {
		goto L63
	}
L32:
	;
	v168 = int32(56)
	if v138 == int32(1073741822) {
		v252 = v168
		goto L29
	} else {
		goto L39
	}
L33:
	;
	if v135&int32(8) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v135&int32(3) != int32(1) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
	if int32(0) <= v149 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = int32(0)
	v212 = v136 & int32(1073741824)
	goto L31
L37:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v161) {
		v252 = int32(6)
		goto L29
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = v161 + int32(1)
	v258 = int32(0)
	goto L28
L39:
	;
	if v138 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v135&int32(128) != 0 {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	if v136 == int32(0) {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v258 = int32(10)
	goto L28
L44:
	;
	if v135&int32(4) != 0 {
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 76, 4)))
	if v180 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v193 = v143
	goto L48
L48:
	;
	v198 = base.AtomicRmwCmpxchg32(m, v117, int32(4), v136, v193|v136&int32(1073741824))
	if v136 != v198 {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 76, 4))) = int32(-12)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = v115 + int32(104)
	if v185 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v191 = v143 | int32(-2147483648)
	goto L54
L53:
	;
	v191 = v143
	goto L54
L54:
	;
	v193 = v191
	goto L48
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = int32(0)
	v202 = int32(12)
	if v135&v202 == v202 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	if v135&int32(8) == int32(0) {
		v225 = v136
		goto L30
	} else {
		goto L62
	}
L58:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	if v206 != 0 {
		v252 = v168
		goto L29
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v258 = int32(10)
	goto L28
L61:
	;
	goto L60
L62:
	;
	v212 = v136
	goto L31
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = int32(0)
	if v135&int32(4) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v224 = int32(56)
	goto L66
L65:
	;
	v224 = int32(10)
	goto L66
L66:
	;
	v258 = v224
	goto L28
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228-int32(4))), 0, 4))) = v234
	goto L69
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 72, 4))) = v234
	v240 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = v240
	if v225 == v240 {
		v252 = v240
		goto L29
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = int32(0)
	v252 = int32(62)
	goto L29
L71:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v117)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L5
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	if base.Ui32(v280) <= base.Ui32(v277) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L73
L75:
	;
	goto L86
L76:
	;
	v284 = v65 - int32(-64) + int32(base.Ui32(v277)>>(uint(int32(3))%32))
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	v288 = v277 & int32(7)
	v290 = v285 & base.I32_rotl(int32(-2), v288)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))) = uint8(v290)
	if int32(base.Ui32(v285)>>(uint(v288)%32))&int32(1) == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v297 = int32(8)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 1328, 4))) = v307 - int32(1)
	if v85&int32(256) != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4))) = v311 & int32(-257)
	goto L80
L79:
	;
	goto L80
L80:
	;
	goto L81
L81:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, int32(16872520), v85, v317, v30, v318, int32(base.Ui32((v114<<(uint(v297)%32)|int32(base.Ui32(v114)>>(uint(v297)%32)))&int32(65528))>>(uint(int32(3))%32)), v319, v115, int32(1))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v332 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(8))), 0, 1))) = uint8(v332)
	goto L75
L83:
	;
	v323 = int32(m.ExcTag)
	v324 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	F__ZN14LockMultiGuardD2Ev(m, v31)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L5
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	{
		m.ExcTag = uint32(v323)
		m.ExcVals[0] = uint64(v324)
		m.ExcPending = 1
	}
	goto L5
L86:
	;
	v336 = F___pthread_mutex_unlock(m, v117)
	mBase = m.M
	goto L87
L87:
	;
	v343 = v99 - int32(1)
	if v343 != 0 {
		v93 = v93 + int32(12)
		v99 = v343
		goto L19
	} else {
		goto L89
	}
L89:
	;
	goto L20
L90:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 16, 4)))
	if v364 == int32(0) {
		goto L4
	} else {
		goto L92
	}
L91:
	;
	v65 = v364
	goto L17
L92:
	;
	v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 40, 8)))
	if v344 != v367 {
		v346 = v364
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	goto L3
}
func F__Z22lock_update_split_leftPK11buf_block_tS1_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(168))), 0, 4)))
	v17 = v15 + int32(99)
	v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
	if v18 < int32(0) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 97, 2))))
		v26 = int32(8)
		if v25 != 0 {
			v36 = (v22 - int32(1)) & (v17 + (v25<<(uint(v26)%32)|int32(base.Ui32(v25)>>(uint(v26)%32)))&int32(65535))
		} else {
			v36 = int32(0)
		}
		v47 = v36
		v49 = int32(-4)
	} else {
		v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
		v39 = int32(8)
		v47 = (v38<<(uint(v39)%32) | int32(base.Ui32(v38)>>(uint(v39)%32))) & int32(65535)
		v49 = int32(-5)
	}
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+(v47+v15))), 0, 2))))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v58 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v11+int32(8), int32(27585512), v56, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		v75 = l0
		v76 = int32(m.ExcTag)
		v77 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		F__ZN14LockMultiGuardD2Ev(m, v75)
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
		} else {
			{
				m.ExcTag = uint32(v76)
				m.ExcVals[0] = uint64(v77)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
		v64 = int32(8)
		F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v60, v56, v62, v57, v63, int32(base.Ui32((v52<<(uint(v64)%32)|int32(base.Ui32(v52)>>(uint(v64)%32)))&int32(65528))>>(uint(int32(3))%32)))
		mBase = m.M
		v74 = m.ExcPending
		if v74 != 0 {
			v75 = v58
			v76 = int32(m.ExcTag)
			v77 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			F__ZN14LockMultiGuardD2Ev(m, v75)
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
			} else {
				{
					m.ExcTag = uint32(v76)
					m.ExcVals[0] = uint64(v77)
					m.ExcPending = 1
				}
			}
			return
		} else {
			F__ZN14LockMultiGuardD2Ev(m, v58)
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return
			} else {
				m.G0 = v11 + int32(16)
				return
			}
		}
	}
}
func F__Z22os_file_create_tmpfilev(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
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
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	v12 = m.G0
	v14 = v12 - int32(512)
	m.G0 = v14
	v16 = int32(27403808)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 36, 4)))
	if v20 == int32(0) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 28, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v45 = v24
	} else {
		v26 = int32(27403848)
		v27 = F___pthread_mutex_lock(m, v26)
		mBase = m.M
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 28, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 32, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29<<(uint(int32(2))%32))), 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 36, 4)))
		if v29 != v37 {
			v39 = v29 + int32(1)
		} else {
			v39 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 32, 4))) = v39
		v41 = F___pthread_mutex_unlock(m, v26)
		mBase = m.M
		v45 = v33
	}
	v47 = F_create_temp_file(m, v14, v45, int32(8707703))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v163 = m.ExcPending
		if v163 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		m.G0 = v14 + int32(512)
		if int32(0) <= v47 {
			v54 = m.G0
			v56 = v54 - int32(16)
			m.G0 = v56
			v58 = int32(43)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v58)
			v60 = int32(119)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 11, 1))) = uint8(v60)
			v64 = int32(101)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(13))), 0, 2))) = uint16(v64)
			v68 = F___fdopen(m, v47, v56+int32(11))
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v163 = m.ExcPending
				if v163 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v68 == int32(0) {
					v72 = m.G1
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v74 = m.G1
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v73
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v79
					F_my_error(m, int32(15), int32(4), v56)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v56 + int32(16)
						if v68 != 0 {
							v167 = v68
							m.G0 = v10 + int32(144)
							return v167
						} else {
							v129 = F_my_close(m, v47, int32(16))
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								base.MemoryFill(m, v10, int32(0), int32(140))
								v139 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8927272)
									v145 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v139, v10+int32(140))
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v147 = m.G1
										v148 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v145, v147)
										mBase = m.M
										v149 = m.ExcPending
										if v149 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											F__ZN2ib5errorD2Ev(m, v139)
											mBase = m.M
											v165 = m.ExcPending
											if v165 != 0 {
												return int32(0)
											} else {
												v167 = int32(0)
												m.G0 = v10 + int32(144)
												return v167
											}
										}
									}
								}
							}
						}
					}
				} else {
					v85 = int32(18892800)
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4))) = v87 + int32(1)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
					if base.Ui32(v92) <= base.Ui32(v47) {
						m.G0 = v56 + int32(16)
						if v68 != 0 {
							v167 = v68
							m.G0 = v10 + int32(144)
							return v167
						} else {
							v129 = F_my_close(m, v47, int32(16))
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								base.MemoryFill(m, v10, int32(0), int32(140))
								v139 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8927272)
									v145 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v139, v10+int32(140))
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v147 = m.G1
										v148 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v145, v147)
										mBase = m.M
										v149 = m.ExcPending
										if v149 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											F__ZN2ib5errorD2Ev(m, v139)
											mBase = m.M
											v165 = m.ExcPending
											if v165 != 0 {
												return int32(0)
											} else {
												v167 = int32(0)
												m.G0 = v10 + int32(144)
												return v167
											}
										}
									}
								}
							}
						}
					} else {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
						v97 = v47 << (uint(int32(3)) % 32)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v97)), 4, 4)))
						if v99 != 0 {
							v103 = base.AtomicRmwAdd32(m, int32(0), int32(18892820), int32(-1))
							v116 = v95
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v47<<(uint(int32(3))%32))), 4, 4))) = int32(4)
							m.G0 = v56 + int32(16)
							if v68 != 0 {
								v167 = v68
								m.G0 = v10 + int32(144)
								return v167
							} else {
								v129 = F_my_close(m, v47, int32(16))
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									base.MemoryFill(m, v10, int32(0), int32(140))
									v139 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8927272)
										v145 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v139, v10+int32(140))
										mBase = m.M
										v146 = m.ExcPending
										if v146 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v147 = m.G1
											v148 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v145, v147)
											mBase = m.M
											v149 = m.ExcPending
											if v149 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												F__ZN2ib5errorD2Ev(m, v139)
												mBase = m.M
												v165 = m.ExcPending
												if v165 != 0 {
													return int32(0)
												} else {
													v167 = int32(0)
													m.G0 = v10 + int32(144)
													return v167
												}
											}
										}
									}
								}
							}
						} else {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893432, 0, 4)))
							v108 = F_my_strdup(m, int32(0), int32(16))
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v110 = int32(18126868)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v97)), 0, 4))) = v108
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
								v116 = v115
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v47<<(uint(int32(3))%32))), 4, 4))) = int32(4)
								m.G0 = v56 + int32(16)
								if v68 != 0 {
									v167 = v68
									m.G0 = v10 + int32(144)
									return v167
								} else {
									v129 = F_my_close(m, v47, int32(16))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										base.MemoryFill(m, v10, int32(0), int32(140))
										v139 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8927272)
											v145 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v139, v10+int32(140))
											mBase = m.M
											v146 = m.ExcPending
											if v146 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v147 = m.G1
												v148 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v145, v147)
												mBase = m.M
												v149 = m.ExcPending
												if v149 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v163 = m.ExcPending
													if v163 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN2ib5errorD2Ev(m, v139)
													mBase = m.M
													v165 = m.ExcPending
													if v165 != 0 {
														return int32(0)
													} else {
														v167 = int32(0)
														m.G0 = v10 + int32(144)
														return v167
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
			base.MemoryFill(m, v10, int32(0), int32(140))
			v139 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
			mBase = m.M
			v140 = m.ExcPending
			if v140 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v163 = m.ExcPending
				if v163 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8927272)
				v145 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v139, v10+int32(140))
				mBase = m.M
				v146 = m.ExcPending
				if v146 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v147 = m.G1
					v148 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v145, v147)
					mBase = m.M
					v149 = m.ExcPending
					if v149 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__ZN2ib5errorD2Ev(m, v139)
						mBase = m.M
						v165 = m.ExcPending
						if v165 != 0 {
							return int32(0)
						} else {
							v167 = int32(0)
							m.G0 = v10 + int32(144)
							return v167
						}
					}
				}
			}
		}
	}
}
func F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v204 int64
	_ = v204
	var v206 int64
	_ = v206
	var v209 int64
	_ = v209
	var v218 int64
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v358 int64
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int64
	_ = v385
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v399 int64
	_ = v399
	var v400 int64
	_ = v400
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v442 int64
	_ = v442
	var v444 int64
	_ = v444
	var v447 int64
	_ = v447
	var v454 int32
	_ = v454
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v655 int32
	_ = v655
	var v670 int32
	_ = v670
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v722 int32
	_ = v722
	v12 = m.G0
	v14 = v12 - int32(144)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8464235), int32(8705226), int32(4192))
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L28
	} else {
		goto L182
	}
L2:
	;
	m.G0 = v14 + int32(144)
	return
L3:
	;
	v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v359 = F__Z16pars_info_createv(m)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L28
	} else {
		goto L98
	}
L4:
	;
	v18 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v18) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	if v49 != 0 {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 360, 4)))
	if v21 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v26 = v21
	goto L8
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v35 != l3 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	goto L3
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	if v37 != 0 {
		v26 = v37
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v52 = v49
	goto L15
L13:
	;
	goto L14
L14:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v297&int32(128) != 0 {
		goto L2
	} else {
		goto L85
	}
L15:
	;
	v62 = v52 + int32(36)
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	switch int32(base.Ui32(v63)>>(uint(int32(10))%32))&int32(3) - int32(1) {
	case 0:
		goto L21
	case 1:
		goto L19
	case 2:
		v278 = v52
		goto L17
	default:
		goto L22
	}
L16:
	;
	goto L14
L17:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 60, 4)))
	if v285 != 0 {
		v52 = v285
		goto L15
	} else {
		goto L84
	}
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8464235), int32(8705226), int32(4112))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L28
	} else {
		goto L83
	}
L19:
	;
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
	F__ZL25row_merge_drop_index_dictP5trx_ty(m, l0, v218)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L28
	} else {
		goto L65
	}
L20:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4)))
	v178 = v176 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = v178
	if v178 != 0 {
		goto L59
	} else {
		goto L60
	}
L21:
	;
	v132 = m.G1
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(4))), 0, 4)))
	goto L46
L22:
	;
	if v63&int32(4096) == int32(0) {
		v278 = v52
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4)))
	if v74&int32(2048) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v77 == int32(0) {
		goto L18
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v88 = m.G1
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(4))), 0, 4)))
	goto L33
L27:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 4)))
	v81 = F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t(m, l1, v52, l0)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return
L29:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
	F__ZL25row_merge_drop_index_dictP5trx_ty(m, l0, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m, l1, v52)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v278 = v80
	goto L17
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4))) = v119 | int32(1024)
	v126 = v118&int32(62463) | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v126)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))))
	v130 = v128 | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))) = uint16(v130)
	goto L20
L33:
	;
	v93 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4)))))
	if v91 == v93 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = v95 + int32(1)
	v118 = v63
	v119 = v74
	goto L32
L35:
	;
	goto L36
L36:
	;
	v100 = v52 + int32(160)
	v101 = int32(0)
	v104 = base.AtomicRmwCmpxchg32(m, v100, v101, v101, int32(3))
	if v104 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v100)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L28
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v109 = base.AtomicRmwOr32(m, v52, int32(284), int32(-2147483648))
	if v109 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L39
L41:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v100, v109)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L28
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4))), uint32(v91))
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4)))
	v118 = v116
	v119 = v117
	goto L32
L44:
	;
	goto L43
L45:
	;
	v166 = v161&int32(62463) | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v166)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 4)))
	F__Z12row_log_freeP9row_log_t(m, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L28
	} else {
		goto L58
	}
L46:
	;
	v137 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4)))))
	if v135 == v137 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = v139 + int32(1)
	v161 = v63
	goto L45
L48:
	;
	goto L49
L49:
	;
	v144 = v52 + int32(160)
	v145 = int32(0)
	v148 = base.AtomicRmwCmpxchg32(m, v144, v145, v145, int32(3))
	if v148 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v144)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L28
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v153 = base.AtomicRmwOr32(m, v52, int32(284), int32(-2147483648))
	if v153 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L52
L54:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v144, v153)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L28
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4))), uint32(v135))
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	v161 = v160
	goto L45
L57:
	;
	goto L56
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 4))) = int32(0)
	goto L20
L59:
	;
	v196 = int32(0)
	v197 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v197&int32(33554432) == v196 {
		goto L19
	} else {
		goto L63
	}
L60:
	;
	v180 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4))), uint32(v180))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(284), 4))), uint32(v180))
	v186 = int32(3)
	v188 = base.AtomicRmwSub32(m, v52, int32(160), v186)
	if v188 == v186 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v52+int32(160))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L28
	} else {
		goto L62
	}
L62:
	;
	goto L59
L63:
	;
	v202 = int32(27566248)
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566248, 0, 8)))
	v206 = v204 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566248, 0, 8))) = v206
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566256, 0, 8)))
	if v204 < v209 {
		goto L19
	} else {
		goto L64
	}
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566256, 0, 8))) = v206
	goto L19
L65:
	;
	v222 = v52 + int32(160)
	v223 = m.G1
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(4))), 0, 4)))
	goto L68
L66:
	;
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))))
	v271 = v269 | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))) = uint16(v271)
	v278 = v52
	goto L17
L67:
	;
	v255 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4))), uint32(v255))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(284), 4))), uint32(v255))
	v261 = int32(3)
	v263 = base.AtomicRmwSub32(m, v52, int32(160), v261)
	if v263 == v261 {
		goto L66
	} else {
		goto L81
	}
L68:
	;
	v228 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4)))))
	if v226 != v228 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v230 = int32(0)
	v233 = base.AtomicRmwCmpxchg32(m, v222, v230, v230, int32(3))
	if v233 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	v251 = v249 | int32(3072)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v251)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4)))
	if v253 != 0 {
		goto L66
	} else {
		goto L80
	}
L72:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v222)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L28
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v238 = base.AtomicRmwOr32(m, v52, int32(284), int32(-2147483648))
	if v238 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L74
L76:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v222, v238)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L28
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(292), 4))), uint32(v226))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = int32(0)
	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	v247 = v245 | int32(3072)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v247)
	goto L67
L79:
	;
	goto L78
L80:
	;
	goto L67
L81:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v222)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L28
	} else {
		goto L82
	}
L82:
	;
	goto L66
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	goto L16
L85:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v300 == int32(0) {
		goto L2
	} else {
		goto L86
	}
L86:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 16, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+int32(8))), 0, 4)))
	if v306 != 0 {
		goto L2
	} else {
		goto L87
	}
L87:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v307 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v310 = v307
	goto L91
L89:
	;
	goto L90
L90:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, l1)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L28
	} else {
		goto L95
	}
L91:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 25, 1))))
	if v319&int32(8) != 0 {
		goto L2
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 60, 4)))
	if v322 != 0 {
		v310 = v322
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v336 = F__Z15fts_drop_tablesP5trx_tRK12dict_table_t(m, l0, l1)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L28
	} else {
		goto L96
	}
L96:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	F__ZN5fts_tD2Ev(m, v338)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L28
	} else {
		goto L97
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = int32(0)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v343 & int32(-65537)
	goto L2
L98:
	;
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v359, int32(8666701), v358)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L28
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8482494)
	v367 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v359, int32(16858704), l0)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L28
	} else {
		goto L100
	}
L100:
	;
	if v367 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	if v367 != int32(44) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8951523)
	v399 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8)))
	if base.Ui64(v400) < base.Ui64(v399) {
		goto L115
	} else {
		goto L116
	}
L104:
	;
	base.MemoryFill(m, v14, int32(0), int32(140))
	v374 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v14)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L28
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(0)
	goto L103
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4))) = int32(8917861)
	goto L108
L108:
	;
	v380 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v374, v14+int32(140))
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	F__ZN2ib5errorD2Ev(m, v374)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L28
	} else {
		goto L114
	}
L110:
	;
	v384 = int32(m.ExcTag)
	v385 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v374)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L28
	} else {
		goto L113
	}
L111:
	;
	v382 = F__ZN2ib6loggerlsE7dberr_t(m, v380, v367)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	goto L109
L113:
	;
	{
		m.ExcTag = uint32(v384)
		m.ExcVals[0] = uint64(v385)
		m.ExcPending = 1
	}
	goto L28
L114:
	;
	goto L106
L115:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8))) = v399
	goto L117
L116:
	;
	goto L117
L117:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	if v403 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v406 = v403
	goto L121
L119:
	;
	goto L120
L120:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v468&int32(128) != 0 {
		goto L137
	} else {
		goto L138
	}
L121:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 60, 4)))
	v416 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 36, 2))))
	if v416&int32(4096) != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	goto L120
L123:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 25, 1))))
	if v419&int32(8) != 0 {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	goto L125
L125:
	;
	if v415 != 0 {
		v406 = v415
		goto L121
	} else {
		goto L136
	}
L126:
	;
	F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m, l1, v406)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L28
	} else {
		goto L135
	}
L127:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v422 == int32(0) {
		goto L1
	} else {
		goto L130
	}
L128:
	;
	v428 = v416
	goto L129
L129:
	;
	if v428&int32(2048) == int32(0) {
		goto L126
	} else {
		goto L132
	}
L130:
	;
	v425 = F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t(m, l1, v406, l0)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L28
	} else {
		goto L131
	}
L131:
	;
	v427 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 36, 2))))
	v428 = v427
	goto L129
L132:
	;
	v434 = int32(0)
	v435 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v435&int32(33554432) == v434 {
		goto L126
	} else {
		goto L133
	}
L133:
	;
	v440 = int32(27566248)
	v442 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566248, 0, 8)))
	v444 = v442 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566248, 0, 8))) = v444
	v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566264, 0, 8)))
	if v447 < v442 {
		goto L126
	} else {
		goto L134
	}
L134:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566264, 0, 8))) = v444
	goto L126
L135:
	;
	goto L125
L136:
	;
	goto L122
L137:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v529&int32(1047552) != 0 {
		goto L151
	} else {
		goto L152
	}
L138:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v471 == int32(0) {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 16, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(8))), 0, 4)))
	if v477 != 0 {
		goto L137
	} else {
		goto L140
	}
L140:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v478 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v481 = v478
	goto L144
L142:
	;
	goto L143
L143:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, l1)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L28
	} else {
		goto L148
	}
L144:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 25, 1))))
	if v490&int32(8) != 0 {
		goto L137
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 60, 4)))
	if v493 != 0 {
		v481 = v493
		goto L144
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	v507 = F__Z15fts_drop_tablesP5trx_tRK12dict_table_t(m, l0, l1)
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		goto L28
	} else {
		goto L149
	}
L149:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	F__ZN5fts_tD2Ev(m, v509)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L28
	} else {
		goto L150
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = int32(0)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v514 & int32(-65537)
	goto L137
L151:
	;
	v534 = v529
	v536 = int32(28)
	v537 = int32(0)
	goto L154
L152:
	;
	goto L153
L153:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v580&int32(1047552) != 0 {
		goto L160
	} else {
		goto L161
	}
L154:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v546 = v545 + v536
	v548 = v546 - int32(20)
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4)))
	if v549&int32(1024) == int32(0) {
		v559 = v534
		goto L156
	} else {
		goto L157
	}
L155:
	;
	goto L153
L156:
	;
	v563 = v537 + int32(1)
	if base.Ui32(v563) < base.Ui32(int32(base.Ui32(v559)>>(uint(int32(10))%32))&int32(1023)) {
		v534 = v559
		v536 = v536 + int32(32)
		v537 = v563
		goto L154
	} else {
		goto L159
	}
L157:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4)))
	if v554 != 0 {
		v559 = v534
		goto L156
	} else {
		goto L158
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4))) = v549 & int32(-1025)
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v559 = v558
	goto L156
L159:
	;
	goto L155
L160:
	;
	v584 = int32(0)
	v590 = v580
	goto L163
L161:
	;
	goto L162
L162:
	;
	v700 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))))
	v702 = v700 & int32(61439)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))) = uint16(v702)
	goto L2
L163:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v598 = v595 + v584*int32(20)
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 8, 4)))
	if v599&int32(1024) == int32(0) {
		v677 = v590
		goto L165
	} else {
		goto L166
	}
L164:
	;
	goto L162
L165:
	;
	v683 = v584 + int32(1)
	if base.Ui32(v683) < base.Ui32(int32(base.Ui32(v677)>>(uint(int32(10))%32))&int32(1023)) {
		v584 = v683
		v590 = v677
		goto L163
	} else {
		goto L181
	}
L166:
	;
	v604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 4, 1))))
	if v604 == int32(8) {
		v677 = v590
		goto L165
	} else {
		goto L167
	}
L167:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v607 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v613 = v607
	goto L171
L169:
	;
	goto L170
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 8, 4))) = v599 & int32(-1025)
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v677 = v670
	goto L165
L171:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 28, 4)))
	v623 = int32(base.Ui32(v619)>>(uint(int32(10))%32)) & int32(1023)
	if v623 != 0 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	goto L170
L173:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613+int32(40))), 0, 4)))
	v629 = v626
	v630 = v623
	goto L176
L174:
	;
	goto L175
L175:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 60, 4)))
	if v655 != 0 {
		v613 = v655
		goto L171
	} else {
		goto L180
	}
L176:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 4)))
	if v638 == v598 {
		v677 = v590
		goto L165
	} else {
		goto L178
	}
L177:
	;
	goto L175
L178:
	;
	v643 = v630 - int32(1)
	if v643 != 0 {
		v629 = v629 + int32(12)
		v630 = v643
		goto L176
	} else {
		goto L179
	}
L179:
	;
	goto L177
L180:
	;
	goto L172
L181:
	;
	goto L164
L182:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z22sp_cache_enforce_limitP8sp_cachem(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if base.Ui32(v5) <= base.Ui32(l1) {
			return
		} else {
			F_my_hash_reset(m, l0)
			mBase = m.M
			v8 = m.ExcPending
			if v8 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__Z22trx_i_s_cache_end_readv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v20 int64
	_ = v20
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v12 = F___clock_gettime(m, int32(1), v9)
	mBase = m.M
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	v14 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))))
	m.G0 = v9 + v8
	v20 = v14 + v13*int64(1000000000)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27617496), int32(0), 8))), uint64(v20))
	v27 = int32(27617464)
	for {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 4, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 0, 4)))
		v39 = int32(1)
		v43 = v38 & int32(2147483647)
		if v43 != v39 {
			v46 = v38 - v39
		} else {
			v46 = int32(0)
		}
		if v43 != int32(2147483647) {
			v50 = v46
		} else {
			v50 = int32(0)
		}
		v52 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v38, v50)
		if v52 != v38 {
			continue
		} else {
			break
		}
		break
	}
	if v50 != 0 {
	} else {
		v54 = int32(0)
		if base.B2i32(v37 == v54)&base.B2i32(v54 <= v38) != 0 {
		} else {
			F___wasilibc_futex_wake_wasix(m, v27, v43)
			mBase = m.M
		}
	}
	return
}
