package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v24 int64
	_ = v24
	var v28 int64
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	v8 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 8)))
	if base.Ui64(l0) <= base.Ui64(v19-int64(1)) {
		v34 = F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t(m, l0, l1, l3, l5)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			if v34 == int32(0) {
				v201 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
				v202 = int32(0)
				if l2 == v202 {
					v210 = v202
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
					v210 = v202
				}
				m.G0 = v16 + int32(32)
				return v210
			} else {
				if l6 != 0 {
					v42 = F__Z10thd_to_trxPK3THD(m, l6)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v45 = v42
						v47 = v34 & int32(-2)
						if v34&int32(1) != 0 {
							if l2 == int32(0) {
								v52 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
								v192 = int32(-2)
								v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
								v210 = v192
								m.G0 = v16 + int32(32)
								return v210
							} else {
								v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
								if base.Ui32(v55) <= base.Ui32(int32(1073741823)) {
									v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
									v192 = int32(0)
									v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
									v210 = v192
									m.G0 = v16 + int32(32)
									return v210
								} else {
									if int32(-1073741824) <= v55 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(9)
										v192 = v47
										v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
										v210 = v192
										m.G0 = v16 + int32(32)
										return v210
									} else {
										F__ZN10buf_page_t9read_waitEP5trx_t(m, v47, v45)
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											return int32(0)
										} else {
											v65 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
											v68 = base.AtomicRmwSub32(m, v47, int32(156), int32(1))
											if v68 == int32(-2147483647) {
												F__ZN14ssux_lock_implILb1EE4wakeEv(m, v47+int32(32))
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													return int32(0)
												} else {
													if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
														v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
														v192 = int32(0)
													} else {
														v192 = v47
													}
													v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
													v210 = v192
													m.G0 = v16 + int32(32)
													return v210
												}
											} else {
												if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
													v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
													v192 = int32(0)
												} else {
													v192 = v47
												}
												v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
												v210 = v192
												m.G0 = v16 + int32(32)
												return v210
											}
										}
									}
								}
							}
						} else {
							v78 = l1 & int32(-2)
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							if v78 != 0 {
								v81 = v78
							} else {
								v81 = v80
							}
							if base.Ui32(int32(1)) < base.Ui32(l1) {
								v86 = int32(172)
							} else {
								v86 = int32(168)
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v86)), 0, 4)))
							if l2 != 0 {
								F_thd_wait_begin(m, l6, int32(2))
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									m.ExcPending = 0
									m.G0 = v16
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v92 = int32(1)
									if v45 == int32(0) {
										v100 = v8
										v101 = v92
									} else {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1468, 4)))
										if v95 == int32(0) {
											v100 = v8
											v101 = v92
										} else {
											v100 = v95
											v101 = int32(0)
										}
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(8589934592)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
									F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
										m.ExcPending = 0
										m.G0 = v16
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116
										F_thd_wait_end(m, l6)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											m.ExcPending = 0
											m.G0 = v16
											F__ZSt9terminatev(m)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v101 == int32(0) {
												v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8))) = v149 + int64(1)
											} else {
											}
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											if v153 != 0 {
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
												v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
												mBase = m.M
												v178 = m.ExcPending
												if v178 != 0 {
													return int32(0)
												} else {
													F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
													mBase = m.M
													v181 = m.ExcPending
													if v181 != 0 {
														return int32(0)
													} else {
														v210 = int32(0)
														m.G0 = v16 + int32(32)
														return v210
													}
												}
											} else {
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
												v157 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
												v158 = F__ZN10buf_page_t13read_completeERK10fil_node_tb(m, v47, v154, v157)
												mBase = m.M
												v159 = m.ExcPending
												if v159 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
													v161 = int32(1)
													v163 = base.AtomicRmwSub32(m, l4, int32(92), v161)
													v164 = int32(27619576)
													v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v166 + v161
													if v158 != 0 {
														v171 = int32(0)
													} else {
														v171 = v47
													}
													v210 = v171
													m.G0 = v16 + int32(32)
													return v210
												}
											}
										}
									}
								}
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(12884901888)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
								F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
									if v144 == int32(0) {
										v210 = int32(-1)
										m.G0 = v16 + int32(32)
										return v210
									} else {
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
										v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
										mBase = m.M
										v178 = m.ExcPending
										if v178 != 0 {
											return int32(0)
										} else {
											F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
											mBase = m.M
											v181 = m.ExcPending
											if v181 != 0 {
												return int32(0)
											} else {
												v210 = int32(0)
												m.G0 = v16 + int32(32)
												return v210
											}
										}
									}
								}
							}
						}
					}
				} else {
					v45 = int32(0)
					v47 = v34 & int32(-2)
					if v34&int32(1) != 0 {
						if l2 == int32(0) {
							v52 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
							v192 = int32(-2)
							v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
							v210 = v192
							m.G0 = v16 + int32(32)
							return v210
						} else {
							v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
							if base.Ui32(v55) <= base.Ui32(int32(1073741823)) {
								v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
								v192 = int32(0)
								v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
								v210 = v192
								m.G0 = v16 + int32(32)
								return v210
							} else {
								if int32(-1073741824) <= v55 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(9)
									v192 = v47
									v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
									v210 = v192
									m.G0 = v16 + int32(32)
									return v210
								} else {
									F__ZN10buf_page_t9read_waitEP5trx_t(m, v47, v45)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										v65 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
										v68 = base.AtomicRmwSub32(m, v47, int32(156), int32(1))
										if v68 == int32(-2147483647) {
											F__ZN14ssux_lock_implILb1EE4wakeEv(m, v47+int32(32))
											mBase = m.M
											v74 = m.ExcPending
											if v74 != 0 {
												return int32(0)
											} else {
												if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
													v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
													v192 = int32(0)
												} else {
													v192 = v47
												}
												v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
												v210 = v192
												m.G0 = v16 + int32(32)
												return v210
											}
										} else {
											if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
												v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
												v192 = int32(0)
											} else {
												v192 = v47
											}
											v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
											v210 = v192
											m.G0 = v16 + int32(32)
											return v210
										}
									}
								}
							}
						}
					} else {
						v78 = l1 & int32(-2)
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
						if v78 != 0 {
							v81 = v78
						} else {
							v81 = v80
						}
						if base.Ui32(int32(1)) < base.Ui32(l1) {
							v86 = int32(172)
						} else {
							v86 = int32(168)
						}
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v86)), 0, 4)))
						if l2 != 0 {
							F_thd_wait_begin(m, l6, int32(2))
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v92 = int32(1)
								if v45 == int32(0) {
									v100 = v8
									v101 = v92
								} else {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1468, 4)))
									if v95 == int32(0) {
										v100 = v8
										v101 = v92
									} else {
										v100 = v95
										v101 = int32(0)
									}
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(8589934592)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
								F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									m.ExcPending = 0
									m.G0 = v16
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116
									F_thd_wait_end(m, l6)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										m.ExcPending = 0
										m.G0 = v16
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v101 == int32(0) {
											v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8))) = v149 + int64(1)
										} else {
										}
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										if v153 != 0 {
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
											v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
											mBase = m.M
											v178 = m.ExcPending
											if v178 != 0 {
												return int32(0)
											} else {
												F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
												mBase = m.M
												v181 = m.ExcPending
												if v181 != 0 {
													return int32(0)
												} else {
													v210 = int32(0)
													m.G0 = v16 + int32(32)
													return v210
												}
											}
										} else {
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
											v157 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
											v158 = F__ZN10buf_page_t13read_completeERK10fil_node_tb(m, v47, v154, v157)
											mBase = m.M
											v159 = m.ExcPending
											if v159 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
												v161 = int32(1)
												v163 = base.AtomicRmwSub32(m, l4, int32(92), v161)
												v164 = int32(27619576)
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v166 + v161
												if v158 != 0 {
													v171 = int32(0)
												} else {
													v171 = v47
												}
												v210 = v171
												m.G0 = v16 + int32(32)
												return v210
											}
										}
									}
								}
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(12884901888)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
							F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
								if v144 == int32(0) {
									v210 = int32(-1)
									m.G0 = v16 + int32(32)
									return v210
								} else {
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
									v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
									mBase = m.M
									v178 = m.ExcPending
									if v178 != 0 {
										return int32(0)
									} else {
										F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
										mBase = m.M
										v181 = m.ExcPending
										if v181 != 0 {
											return int32(0)
										} else {
											v210 = int32(0)
											m.G0 = v16 + int32(32)
											return v210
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
		v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27589016, 0, 4))))
		if base.Ui64(l0) < base.Ui64(v19+v24) {
			v201 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
			v202 = int32(0)
			if l2 == v202 {
				v210 = v202
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
				v210 = v202
			}
			m.G0 = v16 + int32(32)
			return v210
		} else {
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588880, 0, 8)))
			if base.Ui64(l0) < base.Ui64(v28) {
				v34 = F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t(m, l0, l1, l3, l5)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v34 == int32(0) {
						v201 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
						v202 = int32(0)
						if l2 == v202 {
							v210 = v202
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
							v210 = v202
						}
						m.G0 = v16 + int32(32)
						return v210
					} else {
						if l6 != 0 {
							v42 = F__Z10thd_to_trxPK3THD(m, l6)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								v45 = v42
								v47 = v34 & int32(-2)
								if v34&int32(1) != 0 {
									if l2 == int32(0) {
										v52 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
										v192 = int32(-2)
										v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
										v210 = v192
										m.G0 = v16 + int32(32)
										return v210
									} else {
										v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
										if base.Ui32(v55) <= base.Ui32(int32(1073741823)) {
											v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
											v192 = int32(0)
											v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
											v210 = v192
											m.G0 = v16 + int32(32)
											return v210
										} else {
											if int32(-1073741824) <= v55 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(9)
												v192 = v47
												v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
												v210 = v192
												m.G0 = v16 + int32(32)
												return v210
											} else {
												F__ZN10buf_page_t9read_waitEP5trx_t(m, v47, v45)
												mBase = m.M
												v63 = m.ExcPending
												if v63 != 0 {
													return int32(0)
												} else {
													v65 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
													v68 = base.AtomicRmwSub32(m, v47, int32(156), int32(1))
													if v68 == int32(-2147483647) {
														F__ZN14ssux_lock_implILb1EE4wakeEv(m, v47+int32(32))
														mBase = m.M
														v74 = m.ExcPending
														if v74 != 0 {
															return int32(0)
														} else {
															if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
																v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
																v192 = int32(0)
															} else {
																v192 = v47
															}
															v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
															v210 = v192
															m.G0 = v16 + int32(32)
															return v210
														}
													} else {
														if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
															v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
															v192 = int32(0)
														} else {
															v192 = v47
														}
														v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
														v210 = v192
														m.G0 = v16 + int32(32)
														return v210
													}
												}
											}
										}
									}
								} else {
									v78 = l1 & int32(-2)
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
									if v78 != 0 {
										v81 = v78
									} else {
										v81 = v80
									}
									if base.Ui32(int32(1)) < base.Ui32(l1) {
										v86 = int32(172)
									} else {
										v86 = int32(168)
									}
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v86)), 0, 4)))
									if l2 != 0 {
										F_thd_wait_begin(m, l6, int32(2))
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											m.ExcPending = 0
											m.G0 = v16
											F__ZSt9terminatev(m)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v92 = int32(1)
											if v45 == int32(0) {
												v100 = v8
												v101 = v92
											} else {
												v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1468, 4)))
												if v95 == int32(0) {
													v100 = v8
													v101 = v92
												} else {
													v100 = v95
													v101 = int32(0)
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(8589934592)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
											F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												m.ExcPending = 0
												m.G0 = v16
												F__ZSt9terminatev(m)
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116
												F_thd_wait_end(m, l6)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													m.ExcPending = 0
													m.G0 = v16
													F__ZSt9terminatev(m)
													mBase = m.M
													v128 = m.ExcPending
													if v128 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v101 == int32(0) {
														v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8))) = v149 + int64(1)
													} else {
													}
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													if v153 != 0 {
														v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
														v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
														mBase = m.M
														v178 = m.ExcPending
														if v178 != 0 {
															return int32(0)
														} else {
															F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
															mBase = m.M
															v181 = m.ExcPending
															if v181 != 0 {
																return int32(0)
															} else {
																v210 = int32(0)
																m.G0 = v16 + int32(32)
																return v210
															}
														}
													} else {
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
														v157 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
														v158 = F__ZN10buf_page_t13read_completeERK10fil_node_tb(m, v47, v154, v157)
														mBase = m.M
														v159 = m.ExcPending
														if v159 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
															v161 = int32(1)
															v163 = base.AtomicRmwSub32(m, l4, int32(92), v161)
															v164 = int32(27619576)
															v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v166 + v161
															if v158 != 0 {
																v171 = int32(0)
															} else {
																v171 = v47
															}
															v210 = v171
															m.G0 = v16 + int32(32)
															return v210
														}
													}
												}
											}
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(12884901888)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
										F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											return int32(0)
										} else {
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
											if v144 == int32(0) {
												v210 = int32(-1)
												m.G0 = v16 + int32(32)
												return v210
											} else {
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
												v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
												mBase = m.M
												v178 = m.ExcPending
												if v178 != 0 {
													return int32(0)
												} else {
													F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
													mBase = m.M
													v181 = m.ExcPending
													if v181 != 0 {
														return int32(0)
													} else {
														v210 = int32(0)
														m.G0 = v16 + int32(32)
														return v210
													}
												}
											}
										}
									}
								}
							}
						} else {
							v45 = int32(0)
							v47 = v34 & int32(-2)
							if v34&int32(1) != 0 {
								if l2 == int32(0) {
									v52 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
									v192 = int32(-2)
									v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
									v210 = v192
									m.G0 = v16 + int32(32)
									return v210
								} else {
									v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
									if base.Ui32(v55) <= base.Ui32(int32(1073741823)) {
										v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
										v192 = int32(0)
										v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
										v210 = v192
										m.G0 = v16 + int32(32)
										return v210
									} else {
										if int32(-1073741824) <= v55 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(9)
											v192 = v47
											v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
											v210 = v192
											m.G0 = v16 + int32(32)
											return v210
										} else {
											F__ZN10buf_page_t9read_waitEP5trx_t(m, v47, v45)
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												return int32(0)
											} else {
												v65 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
												v68 = base.AtomicRmwSub32(m, v47, int32(156), int32(1))
												if v68 == int32(-2147483647) {
													F__ZN14ssux_lock_implILb1EE4wakeEv(m, v47+int32(32))
													mBase = m.M
													v74 = m.ExcPending
													if v74 != 0 {
														return int32(0)
													} else {
														if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
															v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
															v192 = int32(0)
														} else {
															v192 = v47
														}
														v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
														v210 = v192
														m.G0 = v16 + int32(32)
														return v210
													}
												} else {
													if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
														v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
														v192 = int32(0)
													} else {
														v192 = v47
													}
													v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
													v210 = v192
													m.G0 = v16 + int32(32)
													return v210
												}
											}
										}
									}
								}
							} else {
								v78 = l1 & int32(-2)
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
								if v78 != 0 {
									v81 = v78
								} else {
									v81 = v80
								}
								if base.Ui32(int32(1)) < base.Ui32(l1) {
									v86 = int32(172)
								} else {
									v86 = int32(168)
								}
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v86)), 0, 4)))
								if l2 != 0 {
									F_thd_wait_begin(m, l6, int32(2))
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										m.ExcPending = 0
										m.G0 = v16
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v92 = int32(1)
										if v45 == int32(0) {
											v100 = v8
											v101 = v92
										} else {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1468, 4)))
											if v95 == int32(0) {
												v100 = v8
												v101 = v92
											} else {
												v100 = v95
												v101 = int32(0)
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(8589934592)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
										F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											m.ExcPending = 0
											m.G0 = v16
											F__ZSt9terminatev(m)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116
											F_thd_wait_end(m, l6)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												m.ExcPending = 0
												m.G0 = v16
												F__ZSt9terminatev(m)
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v101 == int32(0) {
													v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8))) = v149 + int64(1)
												} else {
												}
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												if v153 != 0 {
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
													v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
													mBase = m.M
													v178 = m.ExcPending
													if v178 != 0 {
														return int32(0)
													} else {
														F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
														mBase = m.M
														v181 = m.ExcPending
														if v181 != 0 {
															return int32(0)
														} else {
															v210 = int32(0)
															m.G0 = v16 + int32(32)
															return v210
														}
													}
												} else {
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
													v157 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
													v158 = F__ZN10buf_page_t13read_completeERK10fil_node_tb(m, v47, v154, v157)
													mBase = m.M
													v159 = m.ExcPending
													if v159 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
														v161 = int32(1)
														v163 = base.AtomicRmwSub32(m, l4, int32(92), v161)
														v164 = int32(27619576)
														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v166 + v161
														if v158 != 0 {
															v171 = int32(0)
														} else {
															v171 = v47
														}
														v210 = v171
														m.G0 = v16 + int32(32)
														return v210
													}
												}
											}
										}
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(12884901888)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
									F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										return int32(0)
									} else {
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
										if v144 == int32(0) {
											v210 = int32(-1)
											m.G0 = v16 + int32(32)
											return v210
										} else {
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
											v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
											mBase = m.M
											v178 = m.ExcPending
											if v178 != 0 {
												return int32(0)
											} else {
												F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
												mBase = m.M
												v181 = m.ExcPending
												if v181 != 0 {
													return int32(0)
												} else {
													v210 = int32(0)
													m.G0 = v16 + int32(32)
													return v210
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
				if base.Ui64(l0) < base.Ui64(v28+v24) {
					v201 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
					v202 = int32(0)
					if l2 == v202 {
						v210 = v202
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
						v210 = v202
					}
					m.G0 = v16 + int32(32)
					return v210
				} else {
					v34 = F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t(m, l0, l1, l3, l5)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v34 == int32(0) {
							v201 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
							v202 = int32(0)
							if l2 == v202 {
								v210 = v202
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
								v210 = v202
							}
							m.G0 = v16 + int32(32)
							return v210
						} else {
							if l6 != 0 {
								v42 = F__Z10thd_to_trxPK3THD(m, l6)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									return int32(0)
								} else {
									v45 = v42
									v47 = v34 & int32(-2)
									if v34&int32(1) != 0 {
										if l2 == int32(0) {
											v52 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
											v192 = int32(-2)
											v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
											v210 = v192
											m.G0 = v16 + int32(32)
											return v210
										} else {
											v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
											if base.Ui32(v55) <= base.Ui32(int32(1073741823)) {
												v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
												v192 = int32(0)
												v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
												v210 = v192
												m.G0 = v16 + int32(32)
												return v210
											} else {
												if int32(-1073741824) <= v55 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(9)
													v192 = v47
													v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
													v210 = v192
													m.G0 = v16 + int32(32)
													return v210
												} else {
													F__ZN10buf_page_t9read_waitEP5trx_t(m, v47, v45)
													mBase = m.M
													v63 = m.ExcPending
													if v63 != 0 {
														return int32(0)
													} else {
														v65 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
														v68 = base.AtomicRmwSub32(m, v47, int32(156), int32(1))
														if v68 == int32(-2147483647) {
															F__ZN14ssux_lock_implILb1EE4wakeEv(m, v47+int32(32))
															mBase = m.M
															v74 = m.ExcPending
															if v74 != 0 {
																return int32(0)
															} else {
																if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
																	v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
																	v192 = int32(0)
																} else {
																	v192 = v47
																}
																v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
																v210 = v192
																m.G0 = v16 + int32(32)
																return v210
															}
														} else {
															if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
																v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
																v192 = int32(0)
															} else {
																v192 = v47
															}
															v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
															v210 = v192
															m.G0 = v16 + int32(32)
															return v210
														}
													}
												}
											}
										}
									} else {
										v78 = l1 & int32(-2)
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
										if v78 != 0 {
											v81 = v78
										} else {
											v81 = v80
										}
										if base.Ui32(int32(1)) < base.Ui32(l1) {
											v86 = int32(172)
										} else {
											v86 = int32(168)
										}
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v86)), 0, 4)))
										if l2 != 0 {
											F_thd_wait_begin(m, l6, int32(2))
											mBase = m.M
											v91 = m.ExcPending
											if v91 != 0 {
												m.ExcPending = 0
												m.G0 = v16
												F__ZSt9terminatev(m)
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v92 = int32(1)
												if v45 == int32(0) {
													v100 = v8
													v101 = v92
												} else {
													v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1468, 4)))
													if v95 == int32(0) {
														v100 = v8
														v101 = v92
													} else {
														v100 = v95
														v101 = int32(0)
													}
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(8589934592)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
												F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
													m.ExcPending = 0
													m.G0 = v16
													F__ZSt9terminatev(m)
													mBase = m.M
													v128 = m.ExcPending
													if v128 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116
													F_thd_wait_end(m, l6)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														m.ExcPending = 0
														m.G0 = v16
														F__ZSt9terminatev(m)
														mBase = m.M
														v128 = m.ExcPending
														if v128 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v101 == int32(0) {
															v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8))) = v149 + int64(1)
														} else {
														}
														v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														if v153 != 0 {
															v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
															v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
															mBase = m.M
															v178 = m.ExcPending
															if v178 != 0 {
																return int32(0)
															} else {
																F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
																mBase = m.M
																v181 = m.ExcPending
																if v181 != 0 {
																	return int32(0)
																} else {
																	v210 = int32(0)
																	m.G0 = v16 + int32(32)
																	return v210
																}
															}
														} else {
															v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
															v157 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
															v158 = F__ZN10buf_page_t13read_completeERK10fil_node_tb(m, v47, v154, v157)
															mBase = m.M
															v159 = m.ExcPending
															if v159 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
																v161 = int32(1)
																v163 = base.AtomicRmwSub32(m, l4, int32(92), v161)
																v164 = int32(27619576)
																v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v166 + v161
																if v158 != 0 {
																	v171 = int32(0)
																} else {
																	v171 = v47
																}
																v210 = v171
																m.G0 = v16 + int32(32)
																return v210
															}
														}
													}
												}
											}
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(12884901888)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
											F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
											mBase = m.M
											v142 = m.ExcPending
											if v142 != 0 {
												return int32(0)
											} else {
												v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
												if v144 == int32(0) {
													v210 = int32(-1)
													m.G0 = v16 + int32(32)
													return v210
												} else {
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
													v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
													mBase = m.M
													v178 = m.ExcPending
													if v178 != 0 {
														return int32(0)
													} else {
														F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
														mBase = m.M
														v181 = m.ExcPending
														if v181 != 0 {
															return int32(0)
														} else {
															v210 = int32(0)
															m.G0 = v16 + int32(32)
															return v210
														}
													}
												}
											}
										}
									}
								}
							} else {
								v45 = int32(0)
								v47 = v34 & int32(-2)
								if v34&int32(1) != 0 {
									if l2 == int32(0) {
										v52 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
										v192 = int32(-2)
										v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
										v210 = v192
										m.G0 = v16 + int32(32)
										return v210
									} else {
										v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
										if base.Ui32(v55) <= base.Ui32(int32(1073741823)) {
											v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
											v192 = int32(0)
											v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
											v210 = v192
											m.G0 = v16 + int32(32)
											return v210
										} else {
											if int32(-1073741824) <= v55 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(9)
												v192 = v47
												v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
												v210 = v192
												m.G0 = v16 + int32(32)
												return v210
											} else {
												F__ZN10buf_page_t9read_waitEP5trx_t(m, v47, v45)
												mBase = m.M
												v63 = m.ExcPending
												if v63 != 0 {
													return int32(0)
												} else {
													v65 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
													v68 = base.AtomicRmwSub32(m, v47, int32(156), int32(1))
													if v68 == int32(-2147483647) {
														F__ZN14ssux_lock_implILb1EE4wakeEv(m, v47+int32(32))
														mBase = m.M
														v74 = m.ExcPending
														if v74 != 0 {
															return int32(0)
														} else {
															if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
																v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
																v192 = int32(0)
															} else {
																v192 = v47
															}
															v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
															v210 = v192
															m.G0 = v16 + int32(32)
															return v210
														}
													} else {
														if base.Ui32(v65) < base.Ui32(int32(1073741824)) {
															v187 = base.AtomicRmwSub32(m, v47, int32(180), int32(1))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(106)
															v192 = int32(0)
														} else {
															v192 = v47
														}
														v195 = base.AtomicRmwSub32(m, l4, int32(92), int32(1))
														v210 = v192
														m.G0 = v16 + int32(32)
														return v210
													}
												}
											}
										}
									}
								} else {
									v78 = l1 & int32(-2)
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
									if v78 != 0 {
										v81 = v78
									} else {
										v81 = v80
									}
									if base.Ui32(int32(1)) < base.Ui32(l1) {
										v86 = int32(172)
									} else {
										v86 = int32(168)
									}
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v86)), 0, 4)))
									if l2 != 0 {
										F_thd_wait_begin(m, l6, int32(2))
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											m.ExcPending = 0
											m.G0 = v16
											F__ZSt9terminatev(m)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v92 = int32(1)
											if v45 == int32(0) {
												v100 = v8
												v101 = v92
											} else {
												v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1468, 4)))
												if v95 == int32(0) {
													v100 = v8
													v101 = v92
												} else {
													v100 = v95
													v101 = int32(0)
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(8589934592)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
											F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												m.ExcPending = 0
												m.G0 = v16
												F__ZSt9terminatev(m)
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116
												F_thd_wait_end(m, l6)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													m.ExcPending = 0
													m.G0 = v16
													F__ZSt9terminatev(m)
													mBase = m.M
													v128 = m.ExcPending
													if v128 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v101 == int32(0) {
														v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8))) = v149 + int64(1)
													} else {
													}
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													if v153 != 0 {
														v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
														v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
														mBase = m.M
														v178 = m.ExcPending
														if v178 != 0 {
															return int32(0)
														} else {
															F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
															mBase = m.M
															v181 = m.ExcPending
															if v181 != 0 {
																return int32(0)
															} else {
																v210 = int32(0)
																m.G0 = v16 + int32(32)
																return v210
															}
														}
													} else {
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
														v157 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
														v158 = F__ZN10buf_page_t13read_completeERK10fil_node_tb(m, v47, v154, v157)
														mBase = m.M
														v159 = m.ExcPending
														if v159 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
															v161 = int32(1)
															v163 = base.AtomicRmwSub32(m, l4, int32(92), v161)
															v164 = int32(27619576)
															v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v166 + v161
															if v158 != 0 {
																v171 = int32(0)
															} else {
																v171 = v47
															}
															v210 = v171
															m.G0 = v16 + int32(32)
															return v210
														}
													}
												}
											}
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(12884901888)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
										F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(24), l4, v16+int32(8), base.I64_extend_i32_u(v81)*(l0&int64(4294967295)), v81, v88, v47)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											return int32(0)
										} else {
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
											if v144 == int32(0) {
												v210 = int32(-1)
												m.G0 = v16 + int32(32)
												return v210
											} else {
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4)))
												v177 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, l0, v176)
												mBase = m.M
												v178 = m.ExcPending
												if v178 != 0 {
													return int32(0)
												} else {
													F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v47, int32(-2147483647))
													mBase = m.M
													v181 = m.ExcPending
													if v181 != 0 {
														return int32(0)
													} else {
														v210 = int32(0)
														m.G0 = v16 + int32(32)
														return v210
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
		}
	}
}
func F__ZL17flst_add_to_emptyP11buf_block_ttS0_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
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
	var v70 int32
	_ = v70
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int64
	_ = v143
	var v146 int64
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	var v189 int64
	_ = v189
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v222 int64
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v12 = v9 + l1 + int32(3)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v13&int32(1) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v126+l1+int32(4), v130, l3, l4)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L25
	} else {
		goto L27
	}
L2:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v18 == int32(1) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v21 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v21)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v28) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L4
L6:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v102&int32(1) != 0 {
		goto L1
	} else {
		goto L24
	}
L7:
	;
	v31 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v31))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v36 = v34 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v36)
	if v34&int32(3) == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v42 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v50 = v47
	v51 = v42 << (uint(int32(3)) % 32)
	goto L13
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v54 != l0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v86 = int32(8)
	v89 = v51 - v86
	if v89 != 0 {
		v50 = v50 + v86
		v51 = v89
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(4))), 0, 4)))
	if v58&int32(6) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v58&int32(16) != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(4))), 0, 4))) = v58 | int32(16)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v70&int32(8) != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v74 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v74) < base.Ui64(int64(2)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v82 = int32(8)
	goto L22
L21:
	;
	v82 = int32(0)
	goto L22
L22:
	;
	v83 = v75&int32(247) | v82
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v83)
	goto L6
L23:
	;
	goto L14
L24:
	;
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v106 = int32(1)
	v108 = v12 - v23
	v111 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v105, l0, v106, v106, v108&int32(65535))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return
L26:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v113)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 516, 4))) = v111 - v115 - int32(7)
	v121 = v108 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v121)
	goto L1
L27:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v134 = v133 + l1
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 14, 2))) = uint16(v135)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 10, 4))) = v137
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v143) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v217&int32(1) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L29:
	;
	v146 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v146))
	goto L28
L30:
	;
	goto L31
L31:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v151 = v149 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v151)
	if v149&int32(3) == int32(1) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	goto L28
L33:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v157 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v165 = v162
	v166 = v157 << (uint(int32(3)) % 32)
	goto L35
L35:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if v169 != l0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L32
L37:
	;
	v201 = int32(8)
	v204 = v166 - v201
	if v204 != 0 {
		v165 = v165 + v201
		v166 = v204
		goto L35
	} else {
		goto L45
	}
L38:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(4))), 0, 4)))
	if v173&int32(6) == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if v173&int32(16) != 0 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(4))), 0, 4))) = v173 | int32(16)
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v185&int32(8) != 0 {
		goto L32
	} else {
		goto L41
	}
L41:
	;
	v189 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v189) < base.Ui64(int64(2)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v197 = int32(8)
	goto L44
L43:
	;
	v197 = int32(0)
	goto L44
L44:
	;
	v198 = v190&int32(247) | v197
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v198)
	goto L28
L45:
	;
	goto L36
L46:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v226 = F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v222, l0, int32(2), l1+int32(10))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L25
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t(m, l2, v240+l3, l4)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L25
	} else {
		goto L50
	}
L49:
	;
	v228 = int32(2822)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))) = uint16(v228)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 516, 4))) = v226 - v230 - int32(6)
	v236 = l1 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v236)
	goto L48
L50:
	;
	return
}
func F__ZL17fts_cache_destroyP11fts_cache_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	goto L2
L1:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 4)))
	goto L6
L2:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(56))), 0, 4)))
	goto L10
L6:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(84))), 0, 4)))
	goto L14
L10:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v37 = v35 + int32(52)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v40 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v87 != 0 {
		goto L31
	} else {
		goto L32
	}
L18:
	;
	goto L17
L19:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if v43 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v47 = v35 + int32(64)
	goto L21
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v55 = base.AtomicRmwCmpxchg32(m, v47, int32(0), v51, v51|int32(-2147483648))
	if v51 != v55 {
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v58 = v35 + int32(60)
	goto L24
L23:
	;
	goto L22
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v62, v62+int32(1))
	if v62 != v66 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v68 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v58, v68)
	mBase = m.M
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v70&v68 == int32(0) {
		goto L18
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v76 = v70
	goto L28
L28:
	;
	F___wait(m, v47, int32(0), v76)
	mBase = m.M
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v80&int32(2147483647) != 0 {
		v76 = v80
		goto L28
	} else {
		goto L30
	}
L29:
	;
	goto L18
L30:
	;
	goto L29
L31:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v88, v89)
	mBase = m.M
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	F___wrap_free(m, v91)
	mBase = m.M
	F___wrap_free(m, v87)
	mBase = m.M
	goto L34
L32:
	;
	goto L33
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	if v95 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L33
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4)))
	if v113 != 0 {
		goto L43
	} else {
		goto L44
	}
L36:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	if v98 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v102 = v98
	goto L38
L38:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v95, v102)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L35
L40:
	;
	return
L41:
	;
	if v105 != 0 {
		v102 = v105
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	v115 = v113
	goto L46
L44:
	;
	goto L45
L45:
	;
	return
L46:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v112, v115)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L40
	} else {
		goto L48
	}
L47:
	;
	goto L45
L48:
	;
	if v118 != 0 {
		v115 = v118
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
}
func F__ZL17fts_fetch_doc_idsPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v89 int32
	_ = v89
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
	if base.Ui32(v7) <= base.Ui32(v6) {
		F__Z16ib_vector_resizeP11ib_vector_t(m, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
			v14 = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = v14 + int32(1)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			if v18 == int32(0) {
				return int32(1)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v21 == int32(-1) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759360), int32(8702357), int32(970))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
					v30 = int64(56)
					v32 = int64(65280)
					v34 = int64(40)
					v37 = int64(16711680)
					v39 = int64(24)
					v41 = int64(4278190080)
					v43 = int64(8)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25*v14)), 0, 8))) = v29<<(uint(v30)%64) | v29&v32<<(uint(v34)%64) | (v29&v37<<(uint(v39)%64) | v29&v41<<(uint(v43)%64)) | (int64(base.Ui64(v29)>>(uint(v43)%64))&v41 | int64(base.Ui64(v29)>>(uint(v39)%64))&v37 | (int64(base.Ui64(v29)>>(uint(v34)%64))&v32 | int64(base.Ui64(v29)>>(uint(v30)%64))))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4)))
					if v68 == int32(0) {
						return int32(1)
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
						if v71 == int32(-1) {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759360), int32(8702357), int32(970))
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702357), int32(980))
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	} else {
		v14 = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = v14 + int32(1)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		if v18 == int32(0) {
			return int32(1)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
			if v21 == int32(-1) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759360), int32(8702357), int32(970))
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
				v30 = int64(56)
				v32 = int64(65280)
				v34 = int64(40)
				v37 = int64(16711680)
				v39 = int64(24)
				v41 = int64(4278190080)
				v43 = int64(8)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25*v14)), 0, 8))) = v29<<(uint(v30)%64) | v29&v32<<(uint(v34)%64) | (v29&v37<<(uint(v39)%64) | v29&v41<<(uint(v43)%64)) | (int64(base.Ui64(v29)>>(uint(v43)%64))&v41 | int64(base.Ui64(v29)>>(uint(v39)%64))&v37 | (int64(base.Ui64(v29)>>(uint(v34)%64))&v32 | int64(base.Ui64(v29)>>(uint(v30)%64))))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4)))
				if v68 == int32(0) {
					return int32(1)
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
					if v71 == int32(-1) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759360), int32(8702357), int32(970))
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702357), int32(980))
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL17make_group_fieldsP4JOINS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v119 int32
	_ = v119
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v119
L2:
	;
	v119 = int32(0)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 78, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 348, 4))) = v17
	goto L2
L4:
	;
	goto L5
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 764, 4)))
	if v21 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v92 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 78, 1))) = uint8(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v84
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v95
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 348, 4)))
	if v84 != 0 {
		goto L27
	} else {
		goto L28
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	v84 = v24
	goto L6
L8:
	;
	goto L9
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	v29 = int32(1)
	v32 = int32(2)
	v34 = v21
	goto L10
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v44 = F__Z15new_Cached_itemP3THDP4Itemb(m, v27, v42, int32(1))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v84 = v74
	goto L6
L12:
	;
	return int32(0)
L13:
	;
	if v44 == int32(0) {
		v119 = v29
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L15
L15:
	;
	v50 = m.G1
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(372))), 0, 4)))
	goto L18
L16:
	;
	if v55 == int32(0) {
		v119 = v29
		goto L1
	} else {
		goto L21
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L12
	} else {
		goto L20
	}
L18:
	;
	v55 = F_thd_alloc(m, v53, int32(8))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	goto L16
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v65
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 348, 4)))
	if l1+int32(344) == v68 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 348, 4))) = v55
	goto L24
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4))) = v55
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	v74 = v72 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4))) = v74
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v76 == int32(0) {
		v84 = v74
		goto L6
	} else {
		goto L25
	}
L25:
	;
	if v32 != 0 {
		v32 = v32 + int32(1)
		v34 = v76
		goto L10
	} else {
		goto L26
	}
L26:
	;
	goto L11
L27:
	;
	v100 = v97
	goto L29
L28:
	;
	v100 = l0 + int32(356)
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v100
	goto L2
}
func F__ZL17plugin_initializeP11st_mem_rootP13st_plugin_intPiPPcb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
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
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v337 int32
	_ = v337
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v628 int32
	_ = v628
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v681 int64
	_ = v681
	var v683 int64
	_ = v683
	var v687 int32
	_ = v687
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int64
	_ = v748
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v766 int32
	_ = v766
	var v788 int32
	_ = v788
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v840 int32
	_ = v840
	var v848 int32
	_ = v848
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v895 int32
	_ = v895
	var v905 int32
	_ = v905
	var v910 int32
	_ = v910
	var v915 int32
	_ = v915
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v952 int32
	_ = v952
	var v960 int32
	_ = v960
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1044 int32
	_ = v1044
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1148 int32
	_ = v1148
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1185 int32
	_ = v1185
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1205 int64
	_ = v1205
	var v1207 int64
	_ = v1207
	var v1209 int64
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1215 int64
	_ = v1215
	var v1217 int64
	_ = v1217
	var v1219 int64
	_ = v1219
	var v1221 int32
	_ = v1221
	var v1225 int64
	_ = v1225
	var v1227 int64
	_ = v1227
	var v1229 int64
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1235 int64
	_ = v1235
	var v1237 int64
	_ = v1237
	var v1239 int64
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1245 int64
	_ = v1245
	var v1247 int64
	_ = v1247
	var v1249 int64
	_ = v1249
	var v1251 int64
	_ = v1251
	var v1255 int64
	_ = v1255
	var v1257 int64
	_ = v1257
	var v1259 int64
	_ = v1259
	var v1261 int64
	_ = v1261
	var v1265 int32
	_ = v1265
	var v1267 int64
	_ = v1267
	var v1273 int32
	_ = v1273
	var v1280 int32
	_ = v1280
	var v1282 int64
	_ = v1282
	var v1288 int64
	_ = v1288
	var v1289 int64
	_ = v1289
	var v1296 int64
	_ = v1296
	var v1304 int32
	_ = v1304
	var v1306 int64
	_ = v1306
	var v1310 int64
	_ = v1310
	var v1312 int64
	_ = v1312
	var v1314 int64
	_ = v1314
	var v1316 float64
	_ = v1316
	var v1321 int64
	_ = v1321
	var v1323 int64
	_ = v1323
	var v1325 int64
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1331 int64
	_ = v1331
	var v1333 int64
	_ = v1333
	var v1335 int64
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1341 int64
	_ = v1341
	var v1343 int64
	_ = v1343
	var v1345 int64
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1351 int64
	_ = v1351
	var v1353 int64
	_ = v1353
	var v1355 int64
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1361 int64
	_ = v1361
	var v1363 int64
	_ = v1363
	var v1365 int64
	_ = v1365
	var v1367 int64
	_ = v1367
	var v1371 int64
	_ = v1371
	var v1373 int64
	_ = v1373
	var v1375 int64
	_ = v1375
	var v1377 int64
	_ = v1377
	var v1381 int64
	_ = v1381
	var v1383 int64
	_ = v1383
	var v1385 int64
	_ = v1385
	var v1387 float64
	_ = v1387
	var v1392 int32
	_ = v1392
	var v1394 int64
	_ = v1394
	var v1400 int32
	_ = v1400
	var v1407 int32
	_ = v1407
	var v1409 int64
	_ = v1409
	var v1415 int64
	_ = v1415
	var v1416 int64
	_ = v1416
	var v1423 int64
	_ = v1423
	var v1431 int32
	_ = v1431
	var v1433 int64
	_ = v1433
	var v1437 int32
	_ = v1437
	var v1439 int32
	_ = v1439
	var v1445 int32
	_ = v1445
	var v1448 int32
	_ = v1448
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1468 int32
	_ = v1468
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1483 int32
	_ = v1483
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1512 int32
	_ = v1512
	var v1518 int32
	_ = v1518
	var v1538 int32
	_ = v1538
	var v1543 int32
	_ = v1543
	var v1551 int32
	_ = v1551
	var v1567 int32
	_ = v1567
	var v1583 int32
	_ = v1583
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1592 int32
	_ = v1592
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1606 int32
	_ = v1606
	var v1609 int32
	_ = v1609
	var v1631 int32
	_ = v1631
	var v1637 int32
	_ = v1637
	var v1639 int32
	_ = v1639
	var v1641 int32
	_ = v1641
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1669 int32
	_ = v1669
	var v1671 int32
	_ = v1671
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1679 int32
	_ = v1679
	var v1681 int32
	_ = v1681
	var v1686 int32
	_ = v1686
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1694 int32
	_ = v1694
	var v1700 int32
	_ = v1700
	var v1703 int32
	_ = v1703
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1708 int32
	_ = v1708
	var v1712 int32
	_ = v1712
	var v1715 int32
	_ = v1715
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1727 int32
	_ = v1727
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1736 int32
	_ = v1736
	var v1738 int32
	_ = v1738
	var v1740 int32
	_ = v1740
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1758 int32
	_ = v1758
	var v1762 int32
	_ = v1762
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1777 int32
	_ = v1777
	var v1779 int32
	_ = v1779
	var v1795 int32
	_ = v1795
	var v1796, v1796__h uint64
	_, _ = v1796, v1796__h
	var v1805 int32
	_ = v1805
	var v1827 int32
	_ = v1827
	var v1842 int32
	_ = v1842
	var v1846 int32
	_ = v1846
	var v1848 int32
	_ = v1848
	var v1861 int64
	_ = v1861
	var v1863 int64
	_ = v1863
	var v1865 int64
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1871 int64
	_ = v1871
	var v1873 int64
	_ = v1873
	var v1875 int64
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1881 int64
	_ = v1881
	var v1883 int64
	_ = v1883
	var v1885 int64
	_ = v1885
	var v1887 int32
	_ = v1887
	var v1891 int64
	_ = v1891
	var v1893 int64
	_ = v1893
	var v1895 int64
	_ = v1895
	var v1897 int32
	_ = v1897
	var v1901 int64
	_ = v1901
	var v1903 int64
	_ = v1903
	var v1905 int64
	_ = v1905
	var v1907 int64
	_ = v1907
	var v1911 int64
	_ = v1911
	var v1913 int64
	_ = v1913
	var v1915 int64
	_ = v1915
	var v1917 int64
	_ = v1917
	var v1921 int32
	_ = v1921
	var v1923 int64
	_ = v1923
	var v1929 int32
	_ = v1929
	var v1936 int32
	_ = v1936
	var v1938 int64
	_ = v1938
	var v1944 int64
	_ = v1944
	var v1945 int64
	_ = v1945
	var v1952 int64
	_ = v1952
	var v1960 int32
	_ = v1960
	var v1962 int64
	_ = v1962
	var v1966 int64
	_ = v1966
	var v1968 int64
	_ = v1968
	var v1970 int64
	_ = v1970
	var v1972 float64
	_ = v1972
	var v1977 int64
	_ = v1977
	var v1979 int64
	_ = v1979
	var v1981 int64
	_ = v1981
	var v1983 int32
	_ = v1983
	var v1987 int64
	_ = v1987
	var v1989 int64
	_ = v1989
	var v1991 int64
	_ = v1991
	var v1993 int32
	_ = v1993
	var v1997 int64
	_ = v1997
	var v1999 int64
	_ = v1999
	var v2001 int64
	_ = v2001
	var v2003 int32
	_ = v2003
	var v2007 int64
	_ = v2007
	var v2009 int64
	_ = v2009
	var v2011 int64
	_ = v2011
	var v2013 int32
	_ = v2013
	var v2017 int64
	_ = v2017
	var v2019 int64
	_ = v2019
	var v2021 int64
	_ = v2021
	var v2023 int64
	_ = v2023
	var v2027 int64
	_ = v2027
	var v2029 int64
	_ = v2029
	var v2031 int64
	_ = v2031
	var v2033 int64
	_ = v2033
	var v2037 int64
	_ = v2037
	var v2039 int64
	_ = v2039
	var v2041 int64
	_ = v2041
	var v2043 float64
	_ = v2043
	var v2048 int32
	_ = v2048
	var v2050 int64
	_ = v2050
	var v2056 int32
	_ = v2056
	var v2063 int32
	_ = v2063
	var v2065 int64
	_ = v2065
	var v2071 int64
	_ = v2071
	var v2072 int64
	_ = v2072
	var v2079 int64
	_ = v2079
	var v2087 int32
	_ = v2087
	var v2089 int64
	_ = v2089
	var v2093 int32
	_ = v2093
	var v2095 int32
	_ = v2095
	var v2101 int32
	_ = v2101
	var v2104 int32
	_ = v2104
	var v2107 int32
	_ = v2107
	var v2112 int32
	_ = v2112
	var v2114 int32
	_ = v2114
	var v2117 int32
	_ = v2117
	var v2122 int32
	_ = v2122
	var v2147 int32
	_ = v2147
	var v2154 int32
	_ = v2154
	var v2184 int32
	_ = v2184
	var v2212 int32
	_ = v2212
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2228 int32
	_ = v2228
	var v2231 int32
	_ = v2231
	var v2235 int32
	_ = v2235
	var v2250 int32
	_ = v2250
	var v2262 int32
	_ = v2262
	var v2263, v2263__h uint64
	_, _ = v2263, v2263__h
	var v2267 int32
	_ = v2267
	var v2269 int32
	_ = v2269
	var v2272 int32
	_ = v2272
	var v2275, v2275__h uint64
	_, _ = v2275, v2275__h
	var v2289 int32
	_ = v2289
	var v2293 int32
	_ = v2293
	var v2296 int32
	_ = v2296
	var v2320 int32
	_ = v2320
	var v2323 int32
	_ = v2323
	var v2345 int32
	_ = v2345
	var v2348 int32
	_ = v2348
	var v2353 int32
	_ = v2353
	var v2384 int32
	_ = v2384
	var v2394 int32
	_ = v2394
	var v2395 int32
	_ = v2395
	var v2396 int32
	_ = v2396
	var v2398 int32
	_ = v2398
	var v2402 int32
	_ = v2402
	var v2407 int32
	_ = v2407
	var v2408 int32
	_ = v2408
	var v2410 int32
	_ = v2410
	var v2412 int32
	_ = v2412
	var v2416 int32
	_ = v2416
	var v2417 int32
	_ = v2417
	var v2423 int32
	_ = v2423
	var v2427 int32
	_ = v2427
	var v2433 int32
	_ = v2433
	var v2435 int32
	_ = v2435
	var v2436 int32
	_ = v2436
	var v2440 int32
	_ = v2440
	var v2442 int32
	_ = v2442
	var v2445 int32
	_ = v2445
	var v2448 int32
	_ = v2448
	var v2453 int32
	_ = v2453
	var v2475 int32
	_ = v2475
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2484 int32
	_ = v2484
	var v2485 int32
	_ = v2485
	var v2486 int32
	_ = v2486
	var v2491 int32
	_ = v2491
	var v2519 int32
	_ = v2519
	var v2529 int32
	_ = v2529
	var v2551 int32
	_ = v2551
	var v2554 int32
	_ = v2554
	var v2555 int32
	_ = v2555
	var v2556 int32
	_ = v2556
	var v2557 int32
	_ = v2557
	var v2563 int32
	_ = v2563
	var v2591 int32
	_ = v2591
	var v2594 int32
	_ = v2594
	var v2595 int32
	_ = v2595
	var v2598 int32
	_ = v2598
	var v2600 int32
	_ = v2600
	var v2604 int32
	_ = v2604
	var v2630 int32
	_ = v2630
	var v2631 int32
	_ = v2631
	var v2632 int32
	_ = v2632
	var v2635 int32
	_ = v2635
	var v2637 int32
	_ = v2637
	var v2638 int32
	_ = v2638
	var v2639 int32
	_ = v2639
	var v2641 int32
	_ = v2641
	var v2669 int32
	_ = v2669
	var v2670 int32
	_ = v2670
	var v2671 int32
	_ = v2671
	var v2673 int32
	_ = v2673
	var v2701 int32
	_ = v2701
	var v2703 int64
	_ = v2703
	var v2712 int32
	_ = v2712
	var v2739 int32
	_ = v2739
	var v2745 int32
	_ = v2745
	var v2756 int32
	_ = v2756
	var v2774 int32
	_ = v2774
	var v2788 int32
	_ = v2788
	var v2804 int32
	_ = v2804
	var v2809 int32
	_ = v2809
	var v2814 int32
	_ = v2814
	var v2816 int32
	_ = v2816
	var v2820 int32
	_ = v2820
	var v2821 int32
	_ = v2821
	var v2825 int32
	_ = v2825
	var v2828 int32
	_ = v2828
	var v2829 int32
	_ = v2829
	var v2830 int32
	_ = v2830
	var v2833 int32
	_ = v2833
	var v2834 int32
	_ = v2834
	var v2837 int32
	_ = v2837
	var v2842 int32
	_ = v2842
	var v2844 int32
	_ = v2844
	var v2848 int32
	_ = v2848
	var v2849 int32
	_ = v2849
	var v2877 int32
	_ = v2877
	var v2888 int32
	_ = v2888
	var v2909 int32
	_ = v2909
	var v2911 int32
	_ = v2911
	var v2912 int32
	_ = v2912
	var v2914 int32
	_ = v2914
	var v2915 int32
	_ = v2915
	var v2916 int32
	_ = v2916
	var v2918 int32
	_ = v2918
	var v2920 int32
	_ = v2920
	var v2926 int32
	_ = v2926
	var v2928 int32
	_ = v2928
	var v2931 int32
	_ = v2931
	var v2934 int32
	_ = v2934
	var v2939 int32
	_ = v2939
	var v2944 int32
	_ = v2944
	var v2945 int32
	_ = v2945
	var v2946 int32
	_ = v2946
	var v2951 int32
	_ = v2951
	var v2955 int32
	_ = v2955
	var v2979 int32
	_ = v2979
	var v2980 int32
	_ = v2980
	var v2982 int32
	_ = v2982
	var v2983 int32
	_ = v2983
	var v3012 int32
	_ = v3012
	var v3014 int32
	_ = v3014
	var v3043 int32
	_ = v3043
	var v3044 int32
	_ = v3044
	v5 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(16)
	m.G0 = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v32
	v35 = F___pthread_mutex_unlock(m, int32(27478212))
	mBase = m.M
	v36 = int32(27406960)
	v38 = F___pthread_mutex_lock(m, v36)
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
	if v39 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v58 = m.G0
	v60 = v58 - int32(112)
	m.G0 = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 108, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 8))) = int64(0)
	v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	v68 = F_strlen(m, v67)
	mBase = m.M
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v72 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4))) = v40 + int32(1)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v56)
	goto L1
L5:
	;
	v48 = F_pthread_cond_wait(m, int32(27406984), v36)
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
	if v49 != 0 {
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4))) = v50 - int32(1)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v73 = l1 + int32(40)
	goto L10
L9:
	;
	v73 = int32(27478284)
	goto L10
L10:
	;
	v75 = v68 + int32(1)
	v76 = F_alloc_root(m, v73, v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if (v76^v67)&int32(3) != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v256 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v76)), 0, 1))) = uint8(v256)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522056, 0, 4)))
	v265 = v256
	goto L63
L14:
	;
	if v246 != 0 {
		goto L59
	} else {
		goto L60
	}
L15:
	;
	v246 = int32(0)
	v248 = v239
	goto L14
L16:
	;
	v220 = v212
	v221 = v213
	v222 = v214
	goto L53
L17:
	;
	if v202 == int32(0) {
		v239 = v203
		goto L15
	} else {
		goto L52
	}
L18:
	;
	v202 = v75
	v203 = v76
	v204 = v67
	goto L17
L19:
	;
	goto L20
L20:
	;
	v88 = int32(0)
	v89 = base.B2i32(v75 != v88)
	if v67&int32(3) == v88 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v166 == int32(0) {
		v239 = v164
		goto L15
	} else {
		goto L43
	}
L22:
	;
	v163 = v75
	v164 = v76
	v165 = v67
	v166 = v89
	goto L21
L23:
	;
	goto L24
L24:
	;
	if v75 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v163 = v75
	v164 = v76
	v165 = v67
	v166 = v89
	goto L21
L26:
	;
	goto L27
L27:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v96)
	if v96 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v246 = v75
	v248 = v76
	goto L14
L29:
	;
	goto L30
L30:
	;
	v100 = int32(1)
	v101 = v76 + v100
	v103 = v75 - v100
	v104 = int32(0)
	v107 = v67 + v100
	if v107&int32(3) == v104 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v163 = v103
	v164 = v101
	v165 = v107
	v166 = base.B2i32(v103 != v104)
	goto L21
L32:
	;
	if v103 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v114)
	if v114 == int32(0) {
		v246 = v103
		v248 = v101
		goto L14
	} else {
		goto L34
	}
L34:
	;
	v118 = int32(2)
	v119 = v76 + v118
	v121 = v75 - v118
	v122 = int32(0)
	v125 = v67 + v118
	if v125&int32(3) == v122 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v163 = v121
	v164 = v119
	v165 = v125
	v166 = base.B2i32(v121 != v122)
	goto L21
L36:
	;
	if v121 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v132)
	if v132 == int32(0) {
		v246 = v121
		v248 = v119
		goto L14
	} else {
		goto L38
	}
L38:
	;
	v136 = int32(3)
	v137 = v76 + v136
	v139 = v75 - v136
	v140 = int32(0)
	v143 = v67 + v136
	if v143&v136 == v140 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v163 = v139
	v164 = v137
	v165 = v143
	v166 = base.B2i32(v139 != v140)
	goto L21
L40:
	;
	if v139 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v150)
	if v150 == int32(0) {
		v246 = v139
		v248 = v137
		goto L14
	} else {
		goto L42
	}
L42:
	;
	v154 = int32(4)
	v159 = v75 - v154
	v163 = v159
	v164 = v76 + v154
	v165 = v67 + v154
	v166 = base.B2i32(v159 != int32(0))
	goto L21
L43:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	if v170 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v246 = v163
	v248 = v164
	goto L14
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v163) < base.Ui32(int32(4)) {
		v202 = v163
		v203 = v164
		v204 = v165
		goto L17
	} else {
		goto L47
	}
L47:
	;
	v177 = v163
	v178 = v164
	v179 = v165
	goto L48
L48:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v187 = int32(-2139062144)
	if (int32(16843008)-v184|v184)&v187 != v187 {
		v212 = v177
		v213 = v178
		v214 = v179
		goto L16
	} else {
		goto L50
	}
L49:
	;
	v202 = v197
	v203 = v193
	v204 = v195
	goto L17
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v184
	v192 = int32(4)
	v193 = v178 + v192
	v195 = v179 + v192
	v197 = v177 - v192
	if base.Ui32(int32(3)) < base.Ui32(v197) {
		v177 = v197
		v178 = v193
		v179 = v195
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v212 = v202
	v213 = v203
	v214 = v204
	goto L16
L53:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v226)
	if v226 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v239 = v231
	goto L15
L55:
	;
	v246 = v220
	v248 = v221
	goto L14
L56:
	;
	goto L57
L57:
	;
	v230 = int32(1)
	v231 = v221 + v230
	v235 = v220 - v230
	if v235 != 0 {
		v220 = v235
		v221 = v231
		v222 = v222 + v230
		goto L53
	} else {
		goto L58
	}
L58:
	;
	goto L54
L59:
	;
	base.MemoryFill(m, v248, int32(0), v246)
	goto L61
L60:
	;
	goto L61
L61:
	;
	goto L13
L62:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 40, 4)))
	if v275 != 0 {
		goto L69
	} else {
		goto L70
	}
L63:
	;
	v267 = v76 + v265
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v268)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))) = uint8(v270)
	if v270 != 0 {
		v265 = v265 + int32(1)
		goto L63
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	goto L64
L66:
	;
	m.G0 = v60 + int32(112)
	v2909 = int32(27406960)
	v2911 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
	if v2911 != 0 {
		goto L584
	} else {
		goto L585
	}
L67:
	;
	v356 = F_alloc_root(m, l0, v355)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L11
	} else {
		goto L77
	}
L68:
	;
	v286 = int32(3)
	v288 = v276
	v291 = v275 + int32(4)
	v295 = v5
	goto L74
L69:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	if v276 != 0 {
		goto L68
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407904, 0, 4)))
	if v279 <= int32(1) {
		v2888 = v5
		goto L66
	} else {
		goto L73
	}
L72:
	;
	v337 = v5
	v355 = int32(216)
	goto L67
L73:
	;
	v337 = v5
	v355 = int32(216)
	goto L67
L74:
	;
	v314 = v295 + int32(8)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v322 = int32(base.Ui32(v315^int32(-1))>>(uint(int32(10))%32))&int32(2) + v286
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	if v323 != 0 {
		v286 = v322
		v288 = v323
		v291 = v291 + int32(4)
		v295 = v314
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v337 = v314
	v355 = v322 * int32(72)
	goto L67
L76:
	;
	goto L75
L77:
	;
	if v356 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v360
	F__Z15sql_print_errorPKcz(m, int32(8862910), v60)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L11
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	if v355 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v2888 = int32(-1)
	goto L66
L82:
	;
	base.MemoryFill(m, v356, int32(0), v355)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v368 = m.G0
	v370 = v368 - int32(144)
	m.G0 = v370
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4)))
	v374 = F_strlen(m, v373)
	mBase = m.M
	v376 = F_alloc_root(m, l0, int32(256))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L11
	} else {
		goto L85
	}
L85:
	;
	v379 = v374 + int32(1)
	v380 = F_alloc_root(m, l0, v379)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L11
	} else {
		goto L86
	}
L86:
	;
	if (v380^v373)&int32(3) != 0 {
		goto L92
	} else {
		goto L93
	}
L87:
	;
	v557 = v374 + v380
	v558 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 1))) = uint8(v558)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522056, 0, 4)))
	v567 = v558
	goto L137
L88:
	;
	if v548 != 0 {
		goto L133
	} else {
		goto L134
	}
L89:
	;
	v548 = int32(0)
	v550 = v541
	goto L88
L90:
	;
	v522 = v514
	v523 = v515
	v524 = v516
	goto L127
L91:
	;
	if v504 == int32(0) {
		v541 = v505
		goto L89
	} else {
		goto L126
	}
L92:
	;
	v504 = v379
	v505 = v380
	v506 = v373
	goto L91
L93:
	;
	goto L94
L94:
	;
	v390 = int32(0)
	v391 = base.B2i32(v379 != v390)
	if v373&int32(3) == v390 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v468 == int32(0) {
		v541 = v466
		goto L89
	} else {
		goto L117
	}
L96:
	;
	v465 = v379
	v466 = v380
	v467 = v373
	v468 = v391
	goto L95
L97:
	;
	goto L98
L98:
	;
	if v379 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v465 = v379
	v466 = v380
	v467 = v373
	v468 = v391
	goto L95
L100:
	;
	goto L101
L101:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))) = uint8(v398)
	if v398 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v548 = v379
	v550 = v380
	goto L88
L103:
	;
	goto L104
L104:
	;
	v402 = int32(1)
	v403 = v380 + v402
	v405 = v379 - v402
	v406 = int32(0)
	v409 = v373 + v402
	if v409&int32(3) == v406 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v465 = v405
	v466 = v403
	v467 = v409
	v468 = base.B2i32(v405 != v406)
	goto L95
L106:
	;
	if v405 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))) = uint8(v416)
	if v416 == int32(0) {
		v548 = v405
		v550 = v403
		goto L88
	} else {
		goto L108
	}
L108:
	;
	v420 = int32(2)
	v421 = v380 + v420
	v423 = v379 - v420
	v424 = int32(0)
	v427 = v373 + v420
	if v427&int32(3) == v424 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v465 = v423
	v466 = v421
	v467 = v427
	v468 = base.B2i32(v423 != v424)
	goto L95
L110:
	;
	if v423 == int32(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))) = uint8(v434)
	if v434 == int32(0) {
		v548 = v423
		v550 = v421
		goto L88
	} else {
		goto L112
	}
L112:
	;
	v438 = int32(3)
	v439 = v380 + v438
	v441 = v379 - v438
	v442 = int32(0)
	v445 = v373 + v438
	if v445&v438 == v442 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v465 = v441
	v466 = v439
	v467 = v445
	v468 = base.B2i32(v441 != v442)
	goto L95
L114:
	;
	if v441 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v452)
	if v452 == int32(0) {
		v548 = v441
		v550 = v439
		goto L88
	} else {
		goto L116
	}
L116:
	;
	v456 = int32(4)
	v461 = v379 - v456
	v465 = v461
	v466 = v380 + v456
	v467 = v373 + v456
	v468 = base.B2i32(v461 != int32(0))
	goto L95
L117:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 1))))
	if v472 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v548 = v465
	v550 = v466
	goto L88
L119:
	;
	goto L120
L120:
	;
	if base.Ui32(v465) < base.Ui32(int32(4)) {
		v504 = v465
		v505 = v466
		v506 = v467
		goto L91
	} else {
		goto L121
	}
L121:
	;
	v479 = v465
	v480 = v466
	v481 = v467
	goto L122
L122:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
	v489 = int32(-2139062144)
	if (int32(16843008)-v486|v486)&v489 != v489 {
		v514 = v479
		v515 = v480
		v516 = v481
		goto L90
	} else {
		goto L124
	}
L123:
	;
	v504 = v499
	v505 = v495
	v506 = v497
	goto L91
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4))) = v486
	v494 = int32(4)
	v495 = v480 + v494
	v497 = v481 + v494
	v499 = v479 - v494
	if base.Ui32(int32(3)) < base.Ui32(v499) {
		v479 = v499
		v480 = v495
		v481 = v497
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v514 = v504
	v515 = v505
	v516 = v506
	goto L90
L127:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))) = uint8(v528)
	if v528 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v541 = v533
	goto L89
L129:
	;
	v548 = v522
	v550 = v523
	goto L88
L130:
	;
	goto L131
L131:
	;
	v532 = int32(1)
	v533 = v523 + v532
	v537 = v522 - v532
	if v537 != 0 {
		v522 = v537
		v523 = v533
		v524 = v524 + v532
		goto L127
	} else {
		goto L132
	}
L132:
	;
	goto L128
L133:
	;
	base.MemoryFill(m, v550, int32(0), v548)
	goto L135
L134:
	;
	goto L135
L135:
	;
	goto L87
L136:
	;
	v576 = v380
	goto L140
L137:
	;
	v569 = v380 + v567
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))))
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v570)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))) = uint8(v572)
	if v572 != 0 {
		v567 = v567 + int32(1)
		goto L137
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	goto L138
L140:
	;
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))))
	if v603 != int32(45) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	v633 = F_alloc_root(m, l0, v374+int32(8))
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L11
	} else {
		goto L152
	}
L142:
	;
	goto L141
L143:
	;
	v613 = base.I32_extend8_s(v603)
	goto L149
L144:
	;
	if v603 != int32(95) {
		goto L143
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v611 = v576 + int32(1)
	if base.Ui32(v611) <= base.Ui32(v557) {
		v576 = v611
		goto L140
	} else {
		goto L148
	}
L147:
	;
	v608 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))) = uint8(v608)
	goto L146
L148:
	;
	goto L142
L149:
	;
	if base.B2i32(base.Ui32(v613-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v613|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0) {
		goto L142
	} else {
		goto L150
	}
L150:
	;
	v628 = v576 + int32(1)
	if base.Ui32(v628) <= base.Ui32(v557) {
		v576 = v628
		goto L140
	} else {
		goto L151
	}
L151:
	;
	goto L142
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 132, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 128, 4))) = v380
	v643 = m.G0
	v645 = v643 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 12, 4))) = v370 + int32(128)
	goto L154
L153:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	if v670&int32(-2) != int32(2) {
		goto L163
	} else {
		goto L164
	}
L154:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 12, 4)))
	v648 = v633
	v649 = int32(8863666)
	v650 = v647
	goto L157
L156:
	;
	v668 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 1))) = uint8(v668)
	goto L153
L157:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 1))) = uint8(v653)
	if v653 != 0 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	goto L156
L159:
	;
	v655 = int32(1)
	v648 = v648 + v655
	v649 = v649 + v655
	goto L157
L160:
	;
	goto L161
L161:
	;
	v660 = v650 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 12, 4))) = v660
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	if v662 != 0 {
		v649 = v662
		v650 = v660
		goto L157
	} else {
		goto L162
	}
L162:
	;
	goto L158
L163:
	;
	v675 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 76, 4))) = v675
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 72, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = v380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 4))) = v675
	v681 = int64(4294967308)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 96, 8))) = v681
	v683 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 104, 8))) = v683
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 24, 8))) = v681
	v687 = int32(18623572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 92, 4))) = v687
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 32, 8))) = v683
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 20, 4))) = v687
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 120, 4))) = v675
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 116, 4))) = int32(8861952)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 112, 4))) = v373
	v703 = m.G0
	v705 = v703 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 12, 4))) = v370 + int32(112)
	goto L168
L164:
	;
	v753 = v356
	goto L165
L165:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 40, 4)))
	if v755 == int32(0) {
		v1567 = v5
		goto L181
	} else {
		goto L182
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 8, 4))) = v376
	v744 = F_alloc_root(m, l0, int32(4))
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		goto L11
	} else {
		goto L180
	}
L167:
	;
	v740 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 1))) = uint8(v740)
	goto L166
L168:
	;
	v709 = v376 + int32(255)
	v710 = v376
	v712 = int32(8925439)
	goto L169
L169:
	;
	if v710 == v709 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v735 = v716
	goto L167
L171:
	;
	v735 = v709
	goto L167
L172:
	;
	goto L173
L173:
	;
	v716 = v710
	v718 = v712
	goto L175
L174:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 12, 4))) = v730 + int32(4)
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4)))
	if v734 != 0 {
		v710 = v716
		v712 = v734
		goto L169
	} else {
		goto L179
	}
L175:
	;
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 1))) = uint8(v721)
	if v721 == int32(0) {
		goto L174
	} else {
		goto L177
	}
L176:
	;
	v735 = v709
	goto L167
L177:
	;
	v725 = int32(1)
	v728 = v716 + v725
	if v728 != v709 {
		v716 = v728
		v718 = v718 + v725
		goto L175
	} else {
		goto L178
	}
L178:
	;
	goto L176
L179:
	;
	goto L170
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 12, 4))) = v744
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 84, 4))) = v744
	v748 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 32, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4))) = uint32(v748)
	v753 = v356 + int32(144)
	goto L165
L181:
	;
	m.G0 = v370 + int32(144)
	if v1567 != 0 {
		goto L373
	} else {
		goto L374
	}
L182:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 4)))
	if v758 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v761 = v758
	v766 = v755 + int32(4)
	goto L186
L184:
	;
	goto L185
L185:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 40, 4)))
	if v877 == int32(0) {
		v1567 = v5
		goto L181
	} else {
		goto L211
	}
L186:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 4, 4)))
	if v788 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	goto L185
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 80, 4))) = v373
	F__Z15sql_print_errorPKcz(m, int32(8863018), v370+int32(80))
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L11
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	if v798&int32(256) == int32(0) {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	v1567 = int32(-1)
	goto L181
L192:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 4)))
	if v848 != 0 {
		v761 = v848
		v766 = v766 + int32(4)
		goto L186
	} else {
		goto L210
	}
L193:
	;
	v803 = F__ZL12register_varPKcS0_i(m, v380, v788, v798)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L11
	} else {
		goto L194
	}
L194:
	;
	if v803 == int32(0) {
		goto L192
	} else {
		goto L195
	}
L195:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	v809 = v807 & int32(255)
	switch v809 - int32(1) {
	case 0:
		goto L196
	case 1:
		goto L207
	case 2:
		goto L205
	case 3:
		goto L203
	case 4:
		goto L201
	case 5:
		goto L200
	case 6:
		goto L199
	case 7:
		goto L198
	default:
		goto L208
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 28, 4))) = int32(10999)
	goto L192
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 100, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 96, 4))) = v807
	F__Z15sql_print_errorPKcz(m, int32(8862970), v370+int32(96))
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L11
	} else {
		goto L209
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 56, 4))) = int32(10998)
	goto L192
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 32, 4))) = int32(10996)
	goto L192
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 28, 4))) = int32(10994)
	goto L192
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 28, 4))) = int32(10997)
	goto L192
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 56, 4))) = int32(10996)
	goto L192
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 56, 4))) = int32(10995)
	goto L192
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 40, 4))) = int32(10994)
	goto L192
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 40, 4))) = int32(10993)
	goto L192
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 40, 4))) = int32(10992)
	goto L192
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 40, 4))) = int32(10991)
	goto L192
L208:
	;
	switch v809 - int32(130) {
	case 0:
		goto L206
	case 1:
		goto L204
	case 2:
		goto L202
	default:
		goto L197
	}
L209:
	;
	v1567 = int32(-1)
	goto L181
L210:
	;
	goto L187
L211:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 0, 4)))
	if v880 == int32(0) {
		v1567 = v5
		goto L181
	} else {
		goto L212
	}
L212:
	;
	v885 = v753
	v887 = v880
	v895 = v877
	v905 = v5
	goto L214
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4))) = v910
	F__Z15sql_print_errorPKcz(m, int32(8862970), v370)
	mBase = m.M
	v1551 = m.ExcPending
	if v1551 != 0 {
		goto L11
	} else {
		goto L372
	}
L214:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	switch v910&int32(127) - int32(1) {
	case 0:
		goto L224
	case 1:
		goto L223
	case 2:
		goto L222
	case 3:
		goto L221
	case 4:
		goto L220
	case 5:
		goto L219
	case 6:
		goto L218
	case 7:
		goto L217
	default:
		goto L213
	}
L215:
	;
	v1567 = int32(0)
	goto L181
L216:
	;
	if v993&int32(2304) == int32(2048) {
		v1518 = v885
		v1538 = v905
		goto L259
	} else {
		goto L260
	}
L217:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v985 == int32(0) {
		goto L255
	} else {
		goto L256
	}
L218:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v977 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L219:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v969 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L220:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v947 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L221:
	;
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v939 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L222:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v931 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L223:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v923 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L224:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4)))
	if v915 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11000)
	goto L227
L226:
	;
	goto L227
L227:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v920 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L228
	}
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11001)
	v993 = v910
	goto L216
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11002)
	goto L231
L230:
	;
	goto L231
L231:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v928 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L232
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11003)
	v993 = v910
	goto L216
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11004)
	goto L235
L234:
	;
	goto L235
L235:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v936 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L236
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11005)
	v993 = v910
	goto L216
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11006)
	goto L239
L238:
	;
	goto L239
L239:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v944 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L240
	}
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11007)
	v993 = v910
	goto L216
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11008)
	goto L243
L242:
	;
	goto L243
L243:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v952 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L244
	}
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11009)
	if v910&int32(33280) != 0 {
		v993 = v910
		goto L216
	} else {
		goto L245
	}
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4))) = v910 | int32(512)
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 68, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 64, 4))) = v960
	F__Z17sql_print_warningPKcz(m, int32(8608640), v370-int32(-64))
	mBase = m.M
	v967 = m.ExcPending
	if v967 != 0 {
		goto L11
	} else {
		goto L246
	}
L246:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	v993 = v968
	goto L216
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11010)
	goto L249
L248:
	;
	goto L249
L249:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v974 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L250
	}
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11005)
	v993 = v910
	goto L216
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11011)
	goto L253
L252:
	;
	goto L253
L253:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v982 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L254
	}
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11007)
	v993 = v910
	goto L216
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(11012)
	goto L257
L256:
	;
	goto L257
L257:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	if v990 != 0 {
		v993 = v910
		goto L216
	} else {
		goto L258
	}
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = int32(11013)
	v993 = v910
	goto L216
L259:
	;
	v1543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 4, 4)))
	if v1543 != 0 {
		v885 = v1518
		v887 = v1543
		v895 = v895 + int32(4)
		v905 = v1538
		goto L214
	} else {
		goto L371
	}
L260:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 4, 4)))
	if v993&int32(256) == int32(0) {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	v1120 = v1117 + v1119
	v1121 = v1117
	goto L300
L262:
	;
	v1003 = F_strlen(m, v998)
	mBase = m.M
	v1004 = v1003 + v374
	v1007 = F_alloc_root(m, l0, v1004+int32(2))
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L11
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	v1048 = F__ZL13find_bookmarkPKcS0_i(m, v380, v998, v993)
	mBase = m.M
	v1049 = m.ExcPending
	if v1049 != 0 {
		goto L11
	} else {
		goto L276
	}
L265:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 36, 4))) = v1009
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 32, 4))) = int32(8864451)
	v1019 = m.G0
	v1021 = v1019 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 12, 4))) = v370 + int32(32)
	if v380 != 0 {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	v1117 = v1007
	v1118 = v905
	v1119 = v1004 + int32(1)
	goto L261
L267:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 12, 4)))
	v1024 = v1007
	v1025 = v380
	v1026 = v1023
	goto L270
L268:
	;
	v1039 = v1007
	goto L269
L269:
	;
	v1044 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 0, 1))) = uint8(v1044)
	goto L266
L270:
	;
	v1029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 1))) = uint8(v1029)
	if v1029 != 0 {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	v1039 = v1024
	goto L269
L272:
	;
	v1031 = int32(1)
	v1024 = v1024 + v1031
	v1025 = v1025 + v1031
	goto L270
L273:
	;
	goto L274
L274:
	;
	v1036 = v1026 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 12, 4))) = v1036
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 0, 4)))
	if v1038 != 0 {
		v1025 = v1038
		v1026 = v1036
		goto L270
	} else {
		goto L275
	}
L275:
	;
	goto L271
L276:
	;
	if v1048 == int32(0) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 52, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 48, 4))) = v1052
	F__Z15sql_print_errorPKcz(m, int32(8863056), v370+int32(48))
	mBase = m.M
	v1059 = m.ExcPending
	if v1059 != 0 {
		goto L11
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 20, 4))) = v1061
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	if v1063&int32(2048) != 0 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	v1567 = int32(-1)
	goto L181
L281:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
	v1068 = v1067 + v1061
	if v1063&int32(32895) == int32(32773) {
		goto L284
	} else {
		goto L285
	}
L282:
	;
	goto L283
L283:
	;
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 0, 4)))
	v1113 = F_memdup_root(m, l0, v1048+int32(14), v1110+int32(1))
	mBase = m.M
	v1114 = m.ExcPending
	if v1114 != 0 {
		goto L11
	} else {
		goto L299
	}
L284:
	;
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4)))
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 4)))
	F_my_free(m, v1074)
	mBase = m.M
	v1076 = m.ExcPending
	if v1076 != 0 {
		goto L11
	} else {
		goto L287
	}
L285:
	;
	goto L286
L286:
	;
	v1088 = v1063 & int32(383)
	switch v1088 - int32(1) {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto L293
	default:
		goto L294
	}
L287:
	;
	if v1073 == int32(0) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 4))) = int32(0)
	v1518 = v885
	v1538 = v1061
	goto L259
L289:
	;
	goto L290
L290:
	;
	v1082 = F_my_strdup(m, v1073, int32(0))
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L11
	} else {
		goto L291
	}
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 4))) = v1082
	v1518 = v885
	v1538 = v1061
	goto L259
L292:
	;
	v1100 = v1063&int32(127) - int32(1)
	if base.Ui32(v1100) <= base.Ui32(int32(7)) {
		goto L295
	} else {
		goto L296
	}
L293:
	;
	v1097 = v887 + int32(24)
	goto L292
L294:
	;
	switch v1088 - int32(257) {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto L293
	default:
		v1097 = int32(0)
		goto L292
	}
L295:
	;
	v1103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 16828584, 1))))
	v1104 = v1103
	goto L297
L296:
	;
	v1104 = int32(0)
	goto L297
L297:
	;
	if v1104 == int32(0) {
		v1518 = v885
		v1538 = v1061
		goto L259
	} else {
		goto L298
	}
L298:
	;
	base.MemoryCopy(m, v1068, v1097, v1104)
	v1518 = v885
	v1538 = v1061
	goto L259
L299:
	;
	v1117 = v1113
	v1118 = v1061
	v1119 = v1110
	goto L261
L300:
	;
	v1148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 1))))
	if v1148 != int32(45) {
		goto L304
	} else {
		goto L305
	}
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 4))) = v1117
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 8, 4))) = v1177
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	v1180 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 4, 4))) = v1180
	if v1179&int32(1024) != 0 {
		goto L312
	} else {
		goto L313
	}
L302:
	;
	goto L301
L303:
	;
	v1158 = base.I32_extend8_s(v1148)
	goto L309
L304:
	;
	if v1148 != int32(95) {
		goto L303
	} else {
		goto L307
	}
L305:
	;
	goto L306
L306:
	;
	v1156 = v1121 + int32(1)
	if base.Ui32(v1156) <= base.Ui32(v1120) {
		v1121 = v1156
		goto L300
	} else {
		goto L308
	}
L307:
	;
	v1153 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 1))) = uint8(v1153)
	goto L306
L308:
	;
	goto L302
L309:
	;
	if base.B2i32(base.Ui32(v1158-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v1158|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0) {
		goto L302
	} else {
		goto L310
	}
L310:
	;
	v1173 = v1121 + int32(1)
	if base.Ui32(v1173) <= base.Ui32(v1120) {
		v1121 = v1173
		goto L300
	} else {
		goto L311
	}
L311:
	;
	goto L302
L312:
	;
	v1185 = v1180
	goto L314
L313:
	;
	v1185 = v887
	goto L314
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 64, 4))) = v1185
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	v1192 = v1190 & int32(511)
	if base.Ui32(v1192) <= base.Ui32(int32(256)) {
		goto L339
	} else {
		goto L340
	}
L315:
	;
	v1453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 1, 1))))
	if v1453&int32(1) != 0 {
		goto L354
	} else {
		goto L355
	}
L316:
	;
	v1437 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 28, 4))) = v1437
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	v1445 = int32(base.Ui32(v1439^int32(-1))>>(uint(int32(11))%32)) & v1437
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 28, 4))) = v1445
	v1448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	if v1448&int32(8192) != 0 {
		goto L350
	} else {
		goto L351
	}
L317:
	;
	if v1190&int32(32768) != 0 {
		goto L347
	} else {
		goto L348
	}
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(2)
	v1423 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4))) = int32(18633068)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1423
	goto L316
L319:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(13)
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4))) = v1407
	v1409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1409
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = int64(0)
	v1415 = int64(-1)
	v1416 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1415<<(uint(v1416)%64) ^ v1415
	goto L316
L320:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(12)
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4))) = v1392
	v1394 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1394
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = int64(0)
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = base.I64_extend_i32_u(v1400 - int32(1))
	goto L316
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(14)
	v1381 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1381
	v1383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1383
	v1385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1385
	v1387 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = base.I32_trunc_sat_f64_s(v1387)
	goto L316
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(8)
	v1371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1371
	v1373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1373
	v1375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1375
	v1377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = uint32(v1377)
	goto L316
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(7)
	v1361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1361
	v1363 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1363
	v1365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1365
	v1367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = uint32(v1367)
	goto L316
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(6)
	v1351 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1351
	v1353 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1353
	v1355 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1355
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1357
	goto L316
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(5)
	v1341 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1341
	v1343 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1343
	v1345 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1345
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1347
	goto L316
L326:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(4)
	v1331 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1331
	v1333 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1333
	v1335 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1335
	v1337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1337
	goto L316
L327:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(3)
	v1321 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1321
	v1323 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1323
	v1325 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1325
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1327
	goto L316
L328:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(14)
	v1310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1310
	v1312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1312
	v1314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1314
	v1316 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = base.I32_trunc_sat_f64_s(v1316)
	goto L316
L329:
	;
	if v1190&int32(32768) != 0 {
		goto L344
	} else {
		goto L345
	}
L330:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(2)
	v1296 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4))) = int32(18633068)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1296
	goto L316
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(13)
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4))) = v1280
	v1282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1282
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = int64(0)
	v1288 = int64(-1)
	v1289 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1288<<(uint(v1289)%64) ^ v1288
	goto L316
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(12)
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4))) = v1265
	v1267 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1267
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = int64(0)
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = base.I64_extend_i32_u(v1273 - int32(1))
	goto L316
L333:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(8)
	v1255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1255
	v1257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1257
	v1259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1259
	v1261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = uint32(v1261)
	goto L316
L334:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(7)
	v1245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1245
	v1247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1247
	v1249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1249
	v1251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = uint32(v1251)
	goto L316
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(6)
	v1235 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1235
	v1237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1237
	v1239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1239
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1241
	goto L316
L336:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(5)
	v1225 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1225
	v1227 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1227
	v1229 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1229
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1231
	goto L316
L337:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(4)
	v1215 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1215
	v1217 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1217
	v1219 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1219
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1221
	goto L316
L338:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = int32(3)
	v1205 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1205
	v1207 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 40, 8))) = v1207
	v1209 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 48, 8))) = v1209
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 60, 4))) = v1211
	goto L316
L339:
	;
	switch v1192 - int32(1) {
	case 0:
		goto L330
	case 1:
		goto L338
	case 2:
		goto L336
	case 3:
		goto L334
	case 4:
		goto L329
	case 5:
		goto L332
	case 6:
		goto L331
	case 7:
		goto L328
	default:
		goto L342
	}
L340:
	;
	goto L341
L341:
	;
	switch v1192 - int32(257) {
	case 0:
		goto L318
	case 1:
		goto L327
	case 2:
		goto L325
	case 3:
		goto L323
	case 4:
		goto L317
	case 5:
		goto L320
	case 6:
		goto L319
	case 7:
		goto L321
	default:
		goto L343
	}
L342:
	;
	switch v1192 - int32(130) {
	case 0:
		goto L337
	case 1:
		goto L335
	case 2:
		goto L333
	default:
		goto L316
	}
L343:
	;
	switch v1192 - int32(386) {
	case 0:
		goto L326
	case 1:
		goto L324
	case 2:
		goto L322
	default:
		goto L316
	}
L344:
	;
	v1304 = int32(10)
	goto L346
L345:
	;
	v1304 = int32(9)
	goto L346
L346:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = v1304
	v1306 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1306
	goto L316
L347:
	;
	v1431 = int32(10)
	goto L349
L348:
	;
	v1431 = int32(9)
	goto L349
L349:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 24, 4))) = v1431
	v1433 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 32, 8))) = v1433
	goto L316
L350:
	;
	v1451 = int32(1)
	goto L352
L351:
	;
	v1451 = v1445
	goto L352
L352:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 28, 4))) = v1451
	goto L315
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 12, 4))) = v1460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 16, 4))) = v1460
	v1463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 1, 1))))
	if v1463&int32(64) != 0 {
		goto L357
	} else {
		goto L358
	}
L354:
	;
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
	v1460 = v1457 + v1118
	goto L353
L355:
	;
	goto L356
L356:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 20, 4)))
	v1460 = v1459
	goto L353
L357:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 56, 4))) = int32(8953159)
	goto L359
L358:
	;
	goto L359
L359:
	;
	v1468 = int32(72)
	base.MemoryCopy(m, v885+v1468, v885, v1468)
	v1474 = F_alloc_root(m, l0, v1119+int32(8))
	mBase = m.M
	v1475 = m.ExcPending
	if v1475 != 0 {
		goto L11
	} else {
		goto L360
	}
L360:
	;
	v1476 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 80, 4))) = v1476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 72, 4))) = v1474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 20, 4))) = v1476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 4))) = v1117
	v1483 = int32(16)
	v1487 = m.G0
	v1489 = v1487 - v1483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 12, 4))) = v370 + v1483
	goto L362
L361:
	;
	v1518 = v885 + int32(144)
	v1538 = v1118
	goto L259
L362:
	;
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 12, 4)))
	v1492 = v1474
	v1493 = int32(8863666)
	v1494 = v1491
	goto L365
L364:
	;
	v1512 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 0, 1))) = uint8(v1512)
	goto L361
L365:
	;
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 0, 1))) = uint8(v1497)
	if v1497 != 0 {
		goto L367
	} else {
		goto L368
	}
L366:
	;
	goto L364
L367:
	;
	v1499 = int32(1)
	v1492 = v1492 + v1499
	v1493 = v1493 + v1499
	goto L365
L368:
	;
	goto L369
L369:
	;
	v1504 = v1494 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 12, 4))) = v1504
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494)), 0, 4)))
	if v1506 != 0 {
		v1493 = v1506
		v1494 = v1504
		goto L365
	} else {
		goto L370
	}
L370:
	;
	goto L366
L371:
	;
	goto L215
L372:
	;
	v1567 = int32(-1)
	goto L181
L373:
	;
	v1583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v1583
	F__Z15sql_print_errorPKcz(m, int32(8862941), v60+int32(80))
	mBase = m.M
	v1589 = m.ExcPending
	if v1589 != 0 {
		goto L11
	} else {
		goto L376
	}
L374:
	;
	goto L375
L375:
	;
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1591)), 40, 4)))
	if v1592 == int32(0) {
		goto L379
	} else {
		goto L380
	}
L376:
	;
	v2888 = int32(-1)
	goto L66
L377:
	;
	v2877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v2877
	v2888 = v2440
	goto L66
L378:
	;
	v2774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	if v2774 != 0 {
		goto L562
	} else {
		goto L563
	}
L379:
	;
	v2384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	if v2384&int32(-2) != int32(2) {
		goto L503
	} else {
		goto L504
	}
L380:
	;
	v1599 = v60 - (v337+int32(15))&int32(-16)
	m.G0 = v1599
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 4)))
	if v1601 != 0 {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1606 = v1592
	v1609 = v1601
	goto L384
L382:
	;
	goto L383
L383:
	;
	v2212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v2212 == int32(0) {
		goto L379
	} else {
		goto L485
	}
L384:
	;
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v1631 + int32(1)
	v1637 = v1599 + v1631<<(uint(int32(3))%32)
	v1639 = v1609 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4))) = v1639
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 4, 4))) = v1641
	v1643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 0, 4)))
	v1644 = F__ZL13find_bookmarkPKcS0_i(m, v76, v1641, v1643)
	mBase = m.M
	v1645 = m.ExcPending
	if v1645 != 0 {
		goto L11
	} else {
		goto L387
	}
L385:
	;
	goto L383
L386:
	;
	v1715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 0, 4)))
	if v1715&int32(1024) != 0 {
		goto L407
	} else {
		goto L408
	}
L387:
	;
	if v1644 != 0 {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v1646 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 12, 1))) = uint8(v1646)
	v1712 = v1644 + int32(14)
	goto L386
L389:
	;
	goto L390
L390:
	;
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1639)), 0, 4)))
	v1652 = F_strlen(m, v1651)
	mBase = m.M
	v1656 = F_alloc_root(m, v73, v1650+v1652+int32(2))
	mBase = m.M
	v1657 = m.ExcPending
	if v1657 != 0 {
		goto L11
	} else {
		goto L391
	}
L391:
	;
	v1658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1639)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 72, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 4))) = v1659
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 64, 4))) = int32(8714431)
	v1669 = m.G0
	v1671 = v1669 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 12, 4))) = v60 - int32(-64)
	if v1658 != 0 {
		goto L393
	} else {
		goto L394
	}
L392:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522056, 0, 4)))
	v1703 = int32(0)
	goto L403
L393:
	;
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 12, 4)))
	v1674 = v1656
	v1675 = v1658
	v1676 = v1673
	goto L396
L394:
	;
	v1689 = v1656
	goto L395
L395:
	;
	v1694 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 0, 1))) = uint8(v1694)
	goto L392
L396:
	;
	v1679 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1675)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1674)), 0, 1))) = uint8(v1679)
	if v1679 != 0 {
		goto L398
	} else {
		goto L399
	}
L397:
	;
	v1689 = v1674
	goto L395
L398:
	;
	v1681 = int32(1)
	v1674 = v1674 + v1681
	v1675 = v1675 + v1681
	goto L396
L399:
	;
	goto L400
L400:
	;
	v1686 = v1676 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 12, 4))) = v1686
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676)), 0, 4)))
	if v1688 != 0 {
		v1675 = v1688
		v1676 = v1686
		goto L396
	} else {
		goto L401
	}
L401:
	;
	goto L397
L402:
	;
	v1712 = v1656
	goto L386
L403:
	;
	v1705 = v1656 + v1703
	v1706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1705)), 0, 1))))
	v1708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700+v1706)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1705)), 0, 1))) = uint8(v1708)
	if v1708 != 0 {
		v1703 = v1703 + int32(1)
		goto L403
	} else {
		goto L405
	}
L404:
	;
	goto L402
L405:
	;
	goto L404
L406:
	;
	v2184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1606)), 4, 4)))
	if v2184 != 0 {
		v1606 = v1606 + int32(4)
		v1609 = v2184
		goto L384
	} else {
		goto L484
	}
L407:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1639)), 0, 4))) = v1712
	goto L406
L408:
	;
	goto L409
L409:
	;
	goto L410
L410:
	;
	v1720 = F_alloc_root(m, v73, int32(136))
	mBase = m.M
	v1721 = m.ExcPending
	if v1721 != 0 {
		goto L412
	} else {
		goto L413
	}
L411:
	;
	v1729 = v60 + int32(96)
	v1730 = int32(17)
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 8, 4)))
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 0, 4)))
	v1740 = v1738 & int32(255)
	switch v1740 - int32(1) {
	case 0:
		v1755 = v1730
		goto L415
	case 1:
		goto L425
	case 2:
		goto L423
	case 3:
		goto L421
	case 4:
		goto L419
	case 5, 6:
		goto L418
	case 7:
		goto L417
	default:
		goto L426
	}
L412:
	;
	m.ExcPending = 0
	m.G0 = v1599
	F__ZSt9terminatev(m)
	mBase = m.M
	v1727 = m.ExcPending
	if v1727 != 0 {
		goto L11
	} else {
		goto L414
	}
L413:
	;
	goto L411
L414:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L415:
	;
	v1756 = int32(8)
	v1758 = int32(1)
	v1762 = int32(1024)
	v1764 = int32(base.Ui32(v1738)>>(uint(v1756)%32))&v1758 | v1738<<(uint(v1758)%32)&v1762
	v1765 = int32(0)
	v1777 = m.G0
	v1779 = v1777 - int32(16)
	m.G0 = v1779
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 124, 4))) = v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 120, 4))) = v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 116, 4))) = v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 112, 4))) = v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 108, 4))) = v1755
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 104, 4))) = v1764
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 96, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 20, 4))) = v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 4, 4))) = v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 0, 4))) = int32(16765264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 8, 4))) = v1712
	v1795 = F_strlen(m, v1712)
	mBase = m.M
	v1796, v1796__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1720, int32(40), v1796, v1796__h)
	base.Simd_p_v128_store(m, v1720, int32(80), v1796, v1796__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 12, 4))) = v1795
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 56, 8))) = int64(0)
	v1805 = int32(64)
	base.Simd_p_v128_store(m, v1720, v1805, v1796, v1796__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 32, 4))) = v1736
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 28, 4))) = v1738 << (uint(int32(20)) % 32) >> (uint(int32(31)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 24, 4))) = v1712
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 36, 4))) = int32(27402856)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 48, 4))) = int32(base.Ui32(v1764)>>(uint(v1756)%32)) & v1805
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 52, 4))) = v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 80, 4))) = v1715 << (uint(v1730) % 32) >> (uint(int32(31)) % 32) & int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 88, 4))) = v1720
	if v1764&int32(2047) != v1762 {
		goto L428
	} else {
		goto L429
	}
L416:
	;
	v1755 = int32(0)
	goto L415
L417:
	;
	v1755 = int32(9)
	goto L415
L418:
	;
	v1755 = int32(5)
	goto L415
L419:
	;
	v1755 = int32(6)
	goto L415
L420:
	;
	v1755 = int32(4)
	goto L415
L421:
	;
	v1755 = int32(12)
	goto L415
L422:
	;
	v1755 = int32(3)
	goto L415
L423:
	;
	v1755 = int32(11)
	goto L415
L424:
	;
	v1755 = int32(2)
	goto L415
L425:
	;
	v1755 = int32(10)
	goto L415
L426:
	;
	switch v1740 - int32(130) {
	case 0:
		goto L424
	case 1:
		goto L422
	case 2:
		goto L420
	default:
		goto L416
	}
L427:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 132, 4))) = v1609
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 128, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 0, 4))) = int32(16828432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 4, 4))) = v1712
	v1842 = v1720 + int32(24)
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 0, 4)))
	v1848 = v1846 & int32(511)
	if base.Ui32(v1848) <= base.Ui32(int32(256)) {
		goto L459
	} else {
		goto L460
	}
L428:
	;
	v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 4, 4)))
	if v1827 != 0 {
		goto L432
	} else {
		goto L433
	}
L429:
	;
	goto L428
L431:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 4, 4))) = v1720
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 16, 4))) = int32(18561192)
	m.G0 = v1779 + int32(16)
	goto L427
L432:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1827)), 4, 4))) = v1720
	goto L431
L433:
	;
	goto L434
L434:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 0, 4))) = v1720
	goto L431
L435:
	;
	if v1644 != 0 {
		goto L473
	} else {
		goto L474
	}
L436:
	;
	v2093 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 28, 4))) = v2093
	v2095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 0, 4)))
	v2101 = int32(base.Ui32(v2095^int32(-1))>>(uint(int32(11))%32)) & v2093
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 28, 4))) = v2101
	v2104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 0, 4)))
	if v2104&int32(8192) != 0 {
		goto L470
	} else {
		goto L471
	}
L437:
	;
	if v1846&int32(32768) != 0 {
		goto L467
	} else {
		goto L468
	}
L438:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(2)
	v2079 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 20, 4))) = int32(18633068)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2079
	goto L436
L439:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(13)
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 20, 4))) = v2063
	v2065 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2065
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = int64(0)
	v2071 = int64(-1)
	v2072 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2063)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v2071<<(uint(v2072)%64) ^ v2071
	goto L436
L440:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(12)
	v2048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 20, 4))) = v2048
	v2050 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2050
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = int64(0)
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2048)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = base.I64_extend_i32_u(v2056 - int32(1))
	goto L436
L441:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(14)
	v2037 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2037
	v2039 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v2039
	v2041 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v2041
	v2043 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = base.I32_trunc_sat_f64_s(v2043)
	goto L436
L442:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(8)
	v2027 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2027
	v2029 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v2029
	v2031 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v2031
	v2033 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = uint32(v2033)
	goto L436
L443:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(7)
	v2017 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2017
	v2019 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v2019
	v2021 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v2021
	v2023 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = uint32(v2023)
	goto L436
L444:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(6)
	v2007 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2007
	v2009 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v2009
	v2011 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v2011
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v2013
	goto L436
L445:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(5)
	v1997 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1997
	v1999 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1999
	v2001 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v2001
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v2003
	goto L436
L446:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(4)
	v1987 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1987
	v1989 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1989
	v1991 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1991
	v1993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v1993
	goto L436
L447:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(3)
	v1977 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1977
	v1979 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1979
	v1981 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1981
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v1983
	goto L436
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(14)
	v1966 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1966
	v1968 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1968
	v1970 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1970
	v1972 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = base.I32_trunc_sat_f64_s(v1972)
	goto L436
L449:
	;
	if v1846&int32(32768) != 0 {
		goto L464
	} else {
		goto L465
	}
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(2)
	v1952 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 20, 4))) = int32(18633068)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1952
	goto L436
L451:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(13)
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 20, 4))) = v1936
	v1938 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1938
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = int64(0)
	v1944 = int64(-1)
	v1945 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1936)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1944<<(uint(v1945)%64) ^ v1944
	goto L436
L452:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(12)
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 20, 4))) = v1921
	v1923 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1923
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = int64(0)
	v1929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1921)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = base.I64_extend_i32_u(v1929 - int32(1))
	goto L436
L453:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(8)
	v1911 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1911
	v1913 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1913
	v1915 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1915
	v1917 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = uint32(v1917)
	goto L436
L454:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(7)
	v1901 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1901
	v1903 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1903
	v1905 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1905
	v1907 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = uint32(v1907)
	goto L436
L455:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(6)
	v1891 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1891
	v1893 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1893
	v1895 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1895
	v1897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v1897
	goto L436
L456:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(5)
	v1881 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1881
	v1883 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1883
	v1885 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1885
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v1887
	goto L436
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(4)
	v1871 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1871
	v1873 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1873
	v1875 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1875
	v1877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v1877
	goto L436
L458:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = int32(3)
	v1861 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1861
	v1863 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 40, 8))) = v1863
	v1865 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 48, 8))) = v1865
	v1867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 60, 4))) = v1867
	goto L436
L459:
	;
	switch v1848 - int32(1) {
	case 0:
		goto L450
	case 1:
		goto L458
	case 2:
		goto L456
	case 3:
		goto L454
	case 4:
		goto L449
	case 5:
		goto L452
	case 6:
		goto L451
	case 7:
		goto L448
	default:
		goto L462
	}
L460:
	;
	goto L461
L461:
	;
	switch v1848 - int32(257) {
	case 0:
		goto L438
	case 1:
		goto L447
	case 2:
		goto L445
	case 3:
		goto L443
	case 4:
		goto L437
	case 5:
		goto L440
	case 6:
		goto L439
	case 7:
		goto L441
	default:
		goto L463
	}
L462:
	;
	switch v1848 - int32(130) {
	case 0:
		goto L457
	case 1:
		goto L455
	case 2:
		goto L453
	default:
		goto L436
	}
L463:
	;
	switch v1848 - int32(386) {
	case 0:
		goto L446
	case 1:
		goto L444
	case 2:
		goto L442
	default:
		goto L436
	}
L464:
	;
	v1960 = int32(10)
	goto L466
L465:
	;
	v1960 = int32(9)
	goto L466
L466:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = v1960
	v1962 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v1962
	goto L436
L467:
	;
	v2087 = int32(10)
	goto L469
L468:
	;
	v2087 = int32(9)
	goto L469
L469:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 24, 4))) = v2087
	v2089 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 32, 8))) = v2089
	goto L436
L470:
	;
	v2107 = int32(1)
	goto L472
L471:
	;
	v2107 = v2101
	goto L472
L472:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 28, 4))) = v2107
	goto L435
L473:
	;
	v2112 = v1644 + int32(12)
	goto L475
L474:
	;
	v2112 = int32(27479224)
	goto L475
L475:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 16, 4))) = v2112
	v2114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 1, 1))))
	if v2114&int32(8) != 0 {
		goto L406
	} else {
		goto L476
	}
L476:
	;
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	if v2117 == int32(0) {
		goto L406
	} else {
		goto L477
	}
L477:
	;
	v2122 = v356 - int32(-64)
	goto L478
L478:
	;
	v2147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2122)), 0, 4)))
	if v1609 == v2147 {
		goto L480
	} else {
		goto L481
	}
L479:
	;
	goto L406
L480:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2122)), 0, 4))) = v1720
	goto L482
L481:
	;
	goto L482
L482:
	;
	v2154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2122+int32(8))), 0, 4)))
	if v2154 != 0 {
		v2122 = v2122 + int32(72)
		goto L478
	} else {
		goto L483
	}
L483:
	;
	goto L479
L484:
	;
	goto L385
L485:
	;
	v2216 = v2212 << (uint(int32(3)) % 32)
	v2217 = F_alloc_root(m, v73, v2216)
	mBase = m.M
	v2218 = m.ExcPending
	if v2218 != 0 {
		goto L11
	} else {
		goto L486
	}
L486:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v2217
	if v2217 == int32(0) {
		goto L487
	} else {
		goto L488
	}
L487:
	;
	v2222 = int32(1)
	v2223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v2223 == int32(0) {
		v2756 = v2222
		goto L378
	} else {
		goto L490
	}
L488:
	;
	goto L489
L489:
	;
	if v2216 == int32(0) {
		goto L379
	} else {
		goto L502
	}
L490:
	;
	if base.Ui32(v2223) < base.Ui32(int32(4)) {
		goto L492
	} else {
		goto L493
	}
L491:
	;
	v2320 = v2293
	v2323 = v2296
	goto L499
L492:
	;
	v2293 = v1599
	v2296 = v2223
	goto L491
L493:
	;
	goto L494
L494:
	;
	v2228 = int32(3)
	v2231 = v2223 & int32(-4)
	v2235 = v2231
	v2250 = v1599
	goto L495
L495:
	;
	v2262 = int32(0)
	v2263, v2263__h = base.Simd_p_v128_load(m, v2250, v2262)
	v2267 = int32(1)
	base.Simd_p_v128_store32_lane(m, base.Simd_p_i32x4_extract_lane(v2263, v2263__h, v2262), v2262, v2267, v2263, v2263__h)
	v2269 = int32(2)
	v2272 = int32(3)
	base.Simd_p_v128_store32_lane(m, base.Simd_p_i32x4_extract_lane(v2263, v2263__h, v2269), v2262, v2272, v2263, v2263__h)
	v2275, v2275__h = base.Simd_p_v128_load(m, v2250, int32(16))
	base.Simd_p_v128_store32_lane(m, base.Simd_p_i32x4_extract_lane(v2275, v2275__h, v2262), v2262, v2267, v2275, v2275__h)
	base.Simd_p_v128_store32_lane(m, base.Simd_p_i32x4_extract_lane(v2275, v2275__h, v2269), v2262, v2272, v2275, v2275__h)
	v2289 = v2235 - int32(4)
	if v2289 != 0 {
		v2235 = v2289
		v2250 = v2250 + int32(32)
		goto L495
	} else {
		goto L497
	}
L496:
	;
	if v2231 == v2223 {
		v2756 = v2222
		goto L378
	} else {
		goto L498
	}
L497:
	;
	goto L496
L498:
	;
	v2293 = v1599 + v2231<<(uint(v2228)%32)
	v2296 = v2223 & v2228
	goto L491
L499:
	;
	v2345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320)), 0, 4)))
	v2348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2345)), 0, 4))) = v2348
	v2353 = v2323 - int32(1)
	if v2353 != 0 {
		v2320 = v2320 + int32(8)
		v2323 = v2353
		goto L499
	} else {
		goto L501
	}
L500:
	;
	v2756 = v2222
	goto L378
L501:
	;
	goto L500
L502:
	;
	base.MemoryCopy(m, v2217, v1599, v2216)
	goto L379
L503:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 32, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 104, 8))) = v65
	goto L505
L504:
	;
	goto L505
L505:
	;
	v2394 = F_handle_options(m, v60+int32(108), v356, int32(10985))
	mBase = m.M
	v2395 = m.ExcPending
	if v2395 != 0 {
		goto L11
	} else {
		goto L506
	}
L506:
	;
	v2396 = int32(27407904)
	v2398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407904, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407904, 0, 4))) = v2398 + int32(1)
	v2402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	if v2402&int32(-2) != int32(2) {
		goto L509
	} else {
		goto L510
	}
L507:
	;
	v2435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v2436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2435)), 40, 4)))
	if v2436 == int32(0) {
		goto L519
	} else {
		goto L520
	}
L508:
	;
	v2427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4))) = v2427
	F__Z15sql_print_errorPKcz(m, int32(8563516), v60+int32(32))
	mBase = m.M
	v2433 = m.ExcPending
	if v2433 != 0 {
		goto L11
	} else {
		goto L518
	}
L509:
	;
	v2407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 12, 4)))
	v2408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2407)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v2408
	if v2394 != 0 {
		goto L508
	} else {
		goto L512
	}
L510:
	;
	goto L511
L511:
	;
	if v2394 == int32(0) {
		goto L507
	} else {
		goto L517
	}
L512:
	;
	if v2408 != 0 {
		goto L507
	} else {
		goto L513
	}
L513:
	;
	v2410 = int32(1)
	v2412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if v2412 == int32(0) {
		v2756 = v2410
		goto L378
	} else {
		goto L514
	}
L514:
	;
	v2416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397814, 0, 1))))
	if v2416 != 0 {
		v2756 = v2410
		goto L378
	} else {
		goto L515
	}
L515:
	;
	v2417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 48, 4))) = v2417
	F__Z21sql_print_informationPKcz(m, int32(8855523), v60+int32(48))
	mBase = m.M
	v2423 = m.ExcPending
	if v2423 != 0 {
		goto L11
	} else {
		goto L516
	}
L516:
	;
	v2756 = v2410
	goto L378
L517:
	;
	goto L508
L518:
	;
	v2756 = v2394
	goto L378
L519:
	;
	v2888 = int32(0)
	goto L66
L520:
	;
	goto L521
L521:
	;
	v2440 = int32(0)
	v2442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407216, 0, 4)))
	if v2442 == v2440 {
		goto L522
	} else {
		goto L523
	}
L522:
	;
	v2591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4)))
	if v2591 == int32(0) {
		v2888 = v2440
		goto L66
	} else {
		goto L542
	}
L523:
	;
	v2445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2436)), 0, 4)))
	if v2445 != 0 {
		goto L524
	} else {
		goto L525
	}
L524:
	;
	v2448 = v2436 + int32(4)
	v2453 = v2445
	goto L527
L525:
	;
	goto L526
L526:
	;
	v2519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	if v2519 == int32(0) {
		goto L522
	} else {
		goto L534
	}
L527:
	;
	v2475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2453)), 0, 4)))
	if v2475&int32(34943) != int32(5) {
		goto L529
	} else {
		goto L530
	}
L528:
	;
	goto L526
L529:
	;
	v2491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2448)), 0, 4)))
	if v2491 != 0 {
		v2448 = v2448 + int32(4)
		v2453 = v2491
		goto L527
	} else {
		goto L533
	}
L530:
	;
	v2480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2453)), 20, 4)))
	v2481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2480)), 0, 4)))
	if v2481 == int32(0) {
		goto L529
	} else {
		goto L531
	}
L531:
	;
	v2484 = F_strdup_root(m, v73, v2481)
	mBase = m.M
	v2485 = m.ExcPending
	if v2485 != 0 {
		goto L11
	} else {
		goto L532
	}
L532:
	;
	v2486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2453)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2486)), 0, 4))) = v2484
	goto L529
L533:
	;
	goto L528
L534:
	;
	v2529 = v356 - int32(-64)
	goto L535
L535:
	;
	v2551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2529)), 0, 4)))
	if v2551 == int32(0) {
		goto L537
	} else {
		goto L538
	}
L536:
	;
	goto L522
L537:
	;
	v2563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2529+int32(8))), 0, 4)))
	if v2563 != 0 {
		v2529 = v2529 + int32(72)
		goto L535
	} else {
		goto L541
	}
L538:
	;
	v2554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2551)), 96, 4)))
	if v2554 != 0 {
		goto L537
	} else {
		goto L539
	}
L539:
	;
	v2555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2551)), 100, 4)))
	v2556 = F_strdup_root(m, v73, v2555)
	mBase = m.M
	v2557 = m.ExcPending
	if v2557 != 0 {
		goto L11
	} else {
		goto L540
	}
L540:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2551)), 100, 4))) = v2556
	goto L537
L541:
	;
	goto L536
L542:
	;
	v2594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 100, 4)))
	v2595 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2594)), 4, 4))) = v2595
	v2598 = m.G0
	v2600 = v2598 - int32(16)
	m.G0 = v2600
	if v2591 != 0 {
		goto L544
	} else {
		goto L545
	}
L543:
	;
	m.G0 = v2600 + int32(16)
	if v2712 == int32(0) {
		goto L377
	} else {
		goto L560
	}
L544:
	;
	v2604 = v2591
	goto L547
L545:
	;
	goto L546
L546:
	;
	v2701 = int32(27473232)
	v2703 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27473232, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27473232, 0, 8))) = v2703 + int64(1)
	v2712 = v2595
	goto L543
L547:
	;
	v2630 = F_my_hash_insert(m, int32(27473164), v2604)
	mBase = m.M
	v2631 = m.ExcPending
	if v2631 != 0 {
		goto L11
	} else {
		goto L549
	}
L548:
	;
	goto L546
L549:
	;
	if v2630 != 0 {
		goto L550
	} else {
		goto L551
	}
L550:
	;
	v2632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2604)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2600)), 0, 4))) = v2632
	v2635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v2637 = F_fprintf(m, v2635, int32(8940158), v2600)
	mBase = m.M
	v2638 = m.ExcPending
	if v2638 != 0 {
		goto L11
	} else {
		goto L553
	}
L551:
	;
	goto L552
L552:
	;
	v2673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2604)), 4, 4)))
	if v2673 != 0 {
		v2604 = v2673
		goto L547
	} else {
		goto L559
	}
L553:
	;
	v2639 = int32(1)
	if v2591 == v2604 {
		v2712 = v2639
		goto L543
	} else {
		goto L554
	}
L554:
	;
	v2641 = v2591
	goto L555
L555:
	;
	v2669 = F_my_hash_delete(m, int32(27473164), v2641)
	mBase = m.M
	v2670 = m.ExcPending
	if v2670 != 0 {
		goto L11
	} else {
		goto L557
	}
L556:
	;
	v2712 = v2639
	goto L543
L557:
	;
	v2671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2641)), 4, 4)))
	if v2671 != v2604 {
		v2641 = v2671
		goto L555
	} else {
		goto L558
	}
L558:
	;
	goto L556
L559:
	;
	goto L548
L560:
	;
	v2739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = v2739
	F__Z15sql_print_errorPKcz(m, int32(8493434), v60+int32(16))
	mBase = m.M
	v2745 = m.ExcPending
	if v2745 != 0 {
		goto L11
	} else {
		goto L561
	}
L561:
	;
	v2756 = int32(1)
	goto L378
L562:
	;
	v2788 = v356
	goto L565
L563:
	;
	goto L564
L564:
	;
	v2888 = v2756
	goto L66
L565:
	;
	v2804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+int32(16))), 0, 4)))
	if v2804 == int32(0) {
		goto L567
	} else {
		goto L568
	}
L566:
	;
	goto L564
L567:
	;
	v2820 = v2788 + int32(24)
	v2821 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2820)), 0, 1))))
	if v2821&int32(128) != 0 {
		goto L573
	} else {
		goto L574
	}
L568:
	;
	v2809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+int32(24))), 0, 4)))
	if v2809&int32(63) != int32(10) {
		goto L567
	} else {
		goto L569
	}
L569:
	;
	v2814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 0, 4)))
	F_my_free(m, v2814)
	mBase = m.M
	v2816 = m.ExcPending
	if v2816 != 0 {
		goto L11
	} else {
		goto L570
	}
L570:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 0, 4))) = int32(0)
	goto L567
L571:
	;
	v2848 = v2788 + int32(72)
	v2849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 0, 4)))
	if v2849 != 0 {
		v2788 = v2848
		goto L565
	} else {
		goto L580
	}
L572:
	;
	if v2834 == int32(0) {
		goto L571
	} else {
		goto L577
	}
L573:
	;
	v2825 = int32(0)
	v2828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999468, 0, 4)))
	v2829 = m.T0[v2828].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(8953159), v2825, v2788, v2825)
	mBase = m.M
	v2830 = m.ExcPending
	if v2830 != 0 {
		goto L11
	} else {
		goto L576
	}
L574:
	;
	goto L575
L575:
	;
	v2833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+int32(12))), 0, 4)))
	v2834 = v2833
	goto L572
L576:
	;
	v2834 = v2829
	goto L572
L577:
	;
	v2837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2820)), 0, 4)))
	if v2837&int32(63) != int32(10) {
		goto L571
	} else {
		goto L578
	}
L578:
	;
	v2842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2834)), 0, 4)))
	F_my_free(m, v2842)
	mBase = m.M
	v2844 = m.ExcPending
	if v2844 != 0 {
		goto L11
	} else {
		goto L579
	}
L579:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2834)), 0, 4))) = int32(0)
	goto L571
L580:
	;
	goto L566
L581:
	;
	if v2888 != 0 {
		goto L592
	} else {
		goto L593
	}
L582:
	;
	v2928 = F___pthread_mutex_unlock(m, v2909)
	mBase = m.M
	goto L581
L583:
	;
	v2926 = F_pthread_cond_signal(m, int32(27406984))
	mBase = m.M
	goto L582
L584:
	;
	v2912 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v2912)
	v2914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
	if v2914 != 0 {
		goto L583
	} else {
		goto L587
	}
L585:
	;
	goto L586
L586:
	;
	v2915 = F___pthread_mutex_lock(m, v2909)
	mBase = m.M
	v2916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
	v2918 = v2916 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v2918
	if v2918 != 0 {
		goto L582
	} else {
		goto L588
	}
L587:
	;
	goto L582
L588:
	;
	v2920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
	if v2920 == int32(0) {
		goto L582
	} else {
		goto L589
	}
L589:
	;
	goto L583
L590:
	;
	if v2946 == int32(0) {
		goto L600
	} else {
		goto L601
	}
L591:
	;
	v2944 = F__ZL20plugin_do_initializeP13st_plugin_intRj(m, l1, v30+int32(12))
	mBase = m.M
	v2945 = m.ExcPending
	if v2945 != 0 {
		goto L11
	} else {
		goto L599
	}
L592:
	;
	v2931 = int32(0)
	if l3 == v2931 {
		goto L596
	} else {
		goto L597
	}
L593:
	;
	if l3 != 0 {
		goto L592
	} else {
		goto L594
	}
L594:
	;
	if v32 != int32(32) {
		goto L591
	} else {
		goto L595
	}
L595:
	;
	goto L592
L596:
	;
	v2934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v2939 = base.B2i32(v2934&int32(-2) == int32(2))
	goto L598
L597:
	;
	v2939 = v2931
	goto L598
L598:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = int32(32)
	v2946 = v2939
	goto L590
L599:
	;
	v2946 = v2944
	goto L590
L600:
	;
	v3043 = F___pthread_mutex_lock(m, int32(27478212))
	mBase = m.M
	v3044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v3044
	m.G0 = v30 + int32(16)
	return v2946
L601:
	;
	if v2946 == int32(129) {
		goto L600
	} else {
		goto L602
	}
L602:
	;
	v2951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	if v2951 != 0 {
		goto L603
	} else {
		goto L604
	}
L603:
	;
	v2955 = v2951
	goto L606
L604:
	;
	v3012 = int32(0)
	goto L605
L605:
	;
	F__Z23mysql_del_sys_var_chainP7sys_var(m, v3012)
	mBase = m.M
	v3014 = m.ExcPending
	if v3014 != 0 {
		goto L11
	} else {
		goto L609
	}
L606:
	;
	v2979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2955)), 16, 4)))
	v2980 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2979)), 0, 1))) = uint8(v2980)
	v2982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2955)), 4, 4)))
	if v2982 != 0 {
		v2955 = v2982
		goto L606
	} else {
		goto L608
	}
L607:
	;
	v2983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v3012 = v2983
	goto L605
L608:
	;
	goto L607
L609:
	;
	goto L600
}
func F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v8 == v3 {
		return int32(0)
	} else {
		v14 = v8
		v16 = v3
		v17 = v7
		for {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 600, 4)))
			if v19 == int32(0) {
				v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
				v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
				v91 = v22 | v23
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 148, 4)))
				v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 440, 8)))
				if v93&(v91^int64(-1)) == int64(0) {
					v104 = v16
				} else {
					v104 = v16 + int32(1)
				}
			} else {
				v25 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v25
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
				if v32 == v25 {
					v82 = int32(0)
				} else {
					v37 = v32
					v39 = v25
					v40 = v31
					for {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 600, 4)))
						if v42 == int32(0) {
							v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
							v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
							v59 = v45 | v46
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
							v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 440, 8)))
							if v61&(v59^int64(-1)) == int64(0) {
								v72 = v39
							} else {
								v72 = v39 + int32(1)
							}
						} else {
							v48 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v48
							v50 = F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE(m, l0, v42)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = v50
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 600, 4)))
							if v53 != 0 {
								v54 = v50
							} else {
								v54 = v48
							}
							if v54 != 0 {
								v72 = v39 + int32(1)
							} else {
								if v53 != 0 {
									v72 = v39
								} else {
									v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
									v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
									v59 = v55 | v56
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
									v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 440, 8)))
									if v61&(v59^int64(-1)) == int64(0) {
										v72 = v39
									} else {
										v72 = v39 + int32(1)
									}
								}
							}
						}
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
						if v75 != 0 {
							v37 = v75
							v39 = v72
							v40 = v74
							continue
						} else {
							break
						}
						break
					}
					v82 = v72
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v82
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 600, 4)))
				if v85 != 0 {
					v86 = v82
				} else {
					v86 = int32(0)
				}
				if v86 != 0 {
					v104 = v16 + int32(1)
				} else {
					if v85 != 0 {
						v104 = v16
					} else {
						v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
						v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
						v91 = v87 | v88
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 148, 4)))
						v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 440, 8)))
						if v93&(v91^int64(-1)) == int64(0) {
							v104 = v16
						} else {
							v104 = v16 + int32(1)
						}
					}
				}
			}
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
			if v107 != 0 {
				v14 = v107
				v16 = v104
				v17 = v106
				continue
			} else {
				break
			}
			break
		}
		return v104
	}
}
func F__ZL17row_log_table_lowPKhP12dict_index_tPKtbPK8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v319 int32
	_ = v319
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v368 int32
	_ = v368
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v462, v462__h uint64
	_, _ = v462, v462__h
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479, v479__h uint64
	_, _ = v479, v479__h
	var v482, v482__h uint64
	_, _ = v482, v482__h
	var v485, v485__h uint64
	_, _ = v485, v485__h
	var v488, v488__h uint64
	_, _ = v488, v488__h
	var v495, v495__h uint64
	_, _ = v495, v495__h
	var v499 int32
	_ = v499
	var v502, v502__h uint64
	_, _ = v502, v502__h
	var v508 int32
	_ = v508
	var v516 int32
	_ = v516
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v577 int32
	_ = v577
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v616 int32
	_ = v616
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v694 int32
	_ = v694
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v740 int32
	_ = v740
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v754 int32
	_ = v754
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v781 int32
	_ = v781
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1009 int32
	_ = v1009
	var v1014 int32
	_ = v1014
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1058, v1058__h uint64
	_, _ = v1058, v1058__h
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075, v1075__h uint64
	_, _ = v1075, v1075__h
	var v1078, v1078__h uint64
	_, _ = v1078, v1078__h
	var v1081, v1081__h uint64
	_, _ = v1081, v1081__h
	var v1084, v1084__h uint64
	_, _ = v1084, v1084__h
	var v1091, v1091__h uint64
	_, _ = v1091, v1091__h
	var v1095 int32
	_ = v1095
	var v1098, v1098__h uint64
	_, _ = v1098, v1098__h
	var v1104 int32
	_ = v1104
	var v1113 int32
	_ = v1113
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1178 int32
	_ = v1178
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1218 int32
	_ = v1218
	var v1227 int32
	_ = v1227
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1242 int32
	_ = v1242
	var v1249 int32
	_ = v1249
	var v1257 int32
	_ = v1257
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1264 int32
	_ = v1264
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1275 int32
	_ = v1275
	var v1281 int32
	_ = v1281
	var v1290 int32
	_ = v1290
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1320 int32
	_ = v1320
	var v1324 int32
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1333 int32
	_ = v1333
	var v1344 int32
	_ = v1344
	var v1355 int32
	_ = v1355
	var v1361 int32
	_ = v1361
	var v1372 int32
	_ = v1372
	var v1381 int32
	_ = v1381
	var v1384 int32
	_ = v1384
	var v1389 int32
	_ = v1389
	var v1402 int32
	_ = v1402
	var v1411 int32
	_ = v1411
	var v1417 int32
	_ = v1417
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1432 int32
	_ = v1432
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1446 int32
	_ = v1446
	var v1459 int32
	_ = v1459
	var v1465 int32
	_ = v1465
	var v1490 int32
	_ = v1490
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1586 int32
	_ = v1586
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1597 int32
	_ = v1597
	var v1601 int32
	_ = v1601
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1619 int32
	_ = v1619
	var v1623 int32
	_ = v1623
	var v1626 int32
	_ = v1626
	var v1629 int32
	_ = v1629
	var v1632 int32
	_ = v1632
	var v1633 int32
	_ = v1633
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1669 int32
	_ = v1669
	var v1672 int32
	_ = v1672
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1679 int32
	_ = v1679
	var v1681 int32
	_ = v1681
	var v1683 int32
	_ = v1683
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1688 int32
	_ = v1688
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1696 int32
	_ = v1696
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1701 int32
	_ = v1701
	var v1704 int32
	_ = v1704
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1724 int32
	_ = v1724
	var v1727 int32
	_ = v1727
	var v1731 int32
	_ = v1731
	var v1734 int32
	_ = v1734
	var v1738 int32
	_ = v1738
	var v1742 int32
	_ = v1742
	var v1746 int32
	_ = v1746
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1756 int32
	_ = v1756
	var v1758 int32
	_ = v1758
	var v1760 int64
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1775 int32
	_ = v1775
	var v1790 int64
	_ = v1790
	var v1793 int64
	_ = v1793
	var v1796 int32
	_ = v1796
	v6 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(16)
	m.G0 = v25
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
	if v27&int32(3072) != int32(1024) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v25 + int32(16)
	return
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v32&int32(1024) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 49, 1))))
	if v36&int32(8) != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
	if v40 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 92, 4)))
	v43 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	if int32(0) <= v43 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v46 = m.G0
	v47 = int32(16)
	v48 = v46 - v47
	m.G0 = v48
	v50 = int32(0)
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 2))))
	v60 = (int32(base.Ui32(v53)>>(uint(int32(9))%32)) | v53<<(uint(int32(7))%32)) & int32(1023)
	v62 = v60 * int32(20)
	v64 = v62 + v47
	v66 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v50, v64, v50)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v1565 = l2 + int32(4)
	v1568 = v43 & int32(8191)
	v1570 = v1568 - int32(5)
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 131228, 4)))
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v1574 = v1572 & int32(1023)
	v1576 = v1570 + base.B2i32(v1571 != v1574)
	v1577 = base.B2i32(v1574 == v1571)
	if v1574 == v1571 {
		v1604 = v1576
		v1605 = v6
		v1607 = int32(-5)
		goto L258
	} else {
		goto L259
	}
L9:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(36))), 0, 4)))
	v87 = (v62 + int32(20)) & int32(65528)
	v88 = v83 + v87
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(24))), 0, 4)))
	if base.Ui32(v91) < base.Ui32(v88) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	return
L11:
	;
	if v66 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v80 = v71
	goto L9
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v66
	v80 = v66
	goto L9
L15:
	;
	v93 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v66, v64)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L10
	} else {
		goto L18
	}
L16:
	;
	v99 = v80
	v100 = v88
	v101 = v83
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(36))), 0, 4))) = v100
	v105 = v99 + v101
	v106 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 6, 2))) = uint16(v106)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 2))) = uint16(v60)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4))) = v105 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 2))) = uint16(v60)
	if v60 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(36))), 0, 4)))
	v99 = v93
	v100 = v97 + v87
	v101 = v97
	goto L17
L19:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v206 = int32(base.Ui32(v202)>>(uint(int32(10))%32)) & int32(1023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 2))) = uint16(v206)
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	if v210&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v128 = v60
	v132 = v106
	v133 = int32(16)
	goto L23
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v138 = v137 + v133
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v132)), 0, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 1))))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v146 = v142 | v143&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v146
	v149 = v138 - int32(4)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v150
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 5, 2))))
	v157 = v146&int32(-16776961) | v154<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v157
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	v164 = v157&int32(-117440513) | v161&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v164
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v164&int32(-939524097) | v168&int32(939524096)
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v173&int32(16) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	v188 = v128 - int32(1)
	if v188 != 0 {
		v128 = v188
		v132 = v132 + int32(12)
		v133 = v133 + int32(20)
		goto L23
	} else {
		goto L28
	}
L26:
	;
	if v142 != int32(14) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v150 | int32(2048)
	goto L25
L28:
	;
	goto L24
L29:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v353 = v343 + int32(base.Ui32(v346)>>(uint(int32(10))%32))&int32(1023)*int32(20)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))))
	v356 = int32(8)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(2))), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 56, 8)))
	if base.Ui64(base.I64_extend_i32_u(v355<<(uint(v356)%32)|int32(base.Ui32(v355)>>(uint(v356)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v368^base.I32_rotr(v368, int32(16)))&int32(-16711936))>>(uint(v356)%32))^base.I32_rotr(v368, v356))) < base.Ui64(v382) {
		goto L46
	} else {
		goto L47
	}
L30:
	;
	if v60 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v60 == int32(0) {
		goto L29
	} else {
		goto L38
	}
L33:
	;
	v222 = int32(8)
	v223 = int32(0)
	goto L34
L34:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v242 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, v223, v48+int32(12))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L10
	} else {
		goto L36
	}
L35:
	;
	goto L29
L36:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v245 = v222 + v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245-int32(8))), 0, 4))) = l0 + v242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v244
	v252 = v245 - int32(4)
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v255 = v253 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))) = uint8(v255)
	v260 = v223 + int32(1)
	if v60 != v260 {
		v222 = v222 + int32(20)
		v223 = v260
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v264 = int32(8)
	v273 = int32(0)
	v274 = l0 - v264
	v280 = v264
	goto L39
L39:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v293 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, v273, v48+int32(12))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L10
	} else {
		goto L41
	}
L40:
	;
	goto L29
L41:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v296 = v290 + v280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296-int32(8))), 0, 4))) = l0 + v293
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v295
	v303 = v296 - int32(4)
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
	v306 = v304 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))) = uint8(v306)
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	if v308&int32(64) != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v312 = v304 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))) = uint8(v312)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v319 = v273 + int32(1)
	if v60 != v319 {
		v273 = v319
		v274 = v274 - int32(2)
		v280 = v280 + int32(20)
		goto L39
	} else {
		goto L45
	}
L45:
	;
	goto L40
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4))) = int32(16858889)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 28, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 20, 4))) = int32(16858895)
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 1))))
	v393 = int32(254)
	v394 = v392 & v393
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 1))) = uint8(v394)
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 24, 1))))
	v398 = v396 & v393
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 24, 1))) = uint8(v398)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v402 = v401
	v403 = v400
	goto L48
L47:
	;
	v402 = v343
	v403 = v381
	goto L48
L48:
	;
	v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 2))))
	v405 = int32(4)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 131228, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v413 = base.B2i32(v409 == v410&int32(1023))
	if v409 == v410&int32(1023) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v414 = int32(0)
	goto L51
L50:
	;
	v414 = v405
	goto L51
L51:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 131228, 4)))
	goto L52
L52:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v421 = int32(base.Ui32(v417)>>(uint(int32(10))%32)) & int32(1023)
	if v414 != int32(4) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v405)), 0, 4))) = v830
	v844 = v829 + v830
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v413 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L54:
	;
	v631 = v402 + v404*int32(20)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 36, 4)))
	if v634&int32(1) == int32(0) {
		goto L78
	} else {
		goto L79
	}
L55:
	;
	v605 = int32(base.Ui32(v421+int32(7)) >> (uint(int32(3)) % 32))
	if v404 != 0 {
		v616 = v605
		goto L54
	} else {
		goto L77
	}
L56:
	;
	if base.Ui32(v404) <= base.Ui32(v416) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v426 = v417 & int32(1023)
	if base.Ui32(v404) < base.Ui32(v426) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v429 = v426 - v404
	if base.Ui32(v429) < base.Ui32(int32(5)) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v577 = v421
	goto L60
L60:
	;
	if base.Ui32(int32(-129)) < base.Ui32(v416-v404) {
		goto L74
	} else {
		goto L75
	}
L61:
	;
	v540 = v428 + v508*int32(12)
	v541 = v426 - v508
	v542 = v516
	goto L71
L62:
	;
	v508 = v404
	v516 = v421
	goto L61
L63:
	;
	goto L64
L64:
	;
	v439 = v429 & int32(3)
	if v439 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v441 = v439
	goto L67
L66:
	;
	v441 = int32(4)
	goto L67
L67:
	;
	v452 = v428 + v404*int32(12)
	v454 = v441 + v404 - v426
	v462, v462__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v421)
	goto L68
L68:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+int32(36))), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+int32(24))), 0, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+int32(12))), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	v478 = int32(0)
	v495, v495__h = base.Simd_p_fx181(m, v477, v476, v473, v470, v462, v462__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v499 = v454 + int32(4)
	if v499 != 0 {
		v452 = v452 + int32(48)
		v454 = v499
		v462, v462__h = v495, v495__h
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v502, v502__h = base.Simd_p_fx96(m, v495, v495__h)
	v508 = v404 + (v429 - v441)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v502, v502__h)
	v516 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	goto L61
L70:
	;
	goto L69
L71:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	v560 = int32(1)
	v564 = v542 + int32(base.Ui32(v557)>>(uint(int32(8))%32))&v560 - v560
	v568 = v541 - v560
	if v568 != 0 {
		v540 = v540 + int32(12)
		v541 = v568
		v542 = v564
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v577 = v564
	goto L60
L73:
	;
	goto L72
L74:
	;
	v600 = int32(1)
	goto L76
L75:
	;
	v600 = int32(2)
	goto L76
L76:
	;
	v616 = int32(base.Ui32(v577+int32(7))>>(uint(int32(3))%32)) + v600
	goto L54
L77:
	;
	v829 = int32(0)
	v830 = v605
	goto L53
L78:
	;
	v645 = v402
	v646 = v632
	v648 = int32(0)
	v649 = v616
	goto L81
L79:
	;
	goto L80
L80:
	;
	v762 = v402
	v763 = v632
	v765 = int32(0)
	v766 = v616
	goto L108
L81:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645+int32(8))), 0, 4)))
	if v664 != int32(-1) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v829 = v746
	v830 = v747
	goto L53
L83:
	;
	v669 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646+int32(9))), 0, 2))))
	if v669&int32(16368) == int32(0) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v746 = v648
	v747 = v649
	goto L85
L85:
	;
	v754 = v645 + int32(20)
	if base.Ui32(v754) < base.Ui32(v631) {
		v645 = v754
		v646 = v646 + int32(12)
		v648 = v746
		v649 = v747
		goto L81
	} else {
		goto L107
	}
L86:
	;
	v746 = v648 + v664
	v747 = v740
	goto L85
L87:
	;
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645+int32(4))), 0, 1))))
	if v720&int32(1) != 0 {
		goto L102
	} else {
		goto L103
	}
L88:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674+int32(4))), 0, 4)))
	v679 = v677 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v679) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v677&int32(16776960) != 0 {
		v740 = v649
		goto L86
	} else {
		goto L101
	}
L90:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L10
	} else {
		goto L100
	}
L91:
	;
	v683 = int32(1) << (uint(v679) % 32)
	if v683&int32(1868) != 0 {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	if v683&int32(22578) != 0 {
		goto L87
	} else {
		goto L93
	}
L93:
	;
	if v679 != int32(13) {
		goto L90
	} else {
		goto L94
	}
L94:
	;
	if v677&int32(16776960) == int32(0) {
		goto L87
	} else {
		goto L95
	}
L95:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 1, 1))))
	if v694&int32(4) != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v705 = int32(0)
	goto L98
L97:
	;
	v705 = (int32(base.Ui32(v677)>>(uint(int32(24))%32)) ^ int32(base.Ui32(v677)>>(uint(int32(27))%32))) & int32(7)
	goto L98
L98:
	;
	if v705 != 0 {
		goto L87
	} else {
		goto L99
	}
L99:
	;
	v740 = v649
	goto L86
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L101:
	;
	goto L87
L102:
	;
	v740 = v649 + int32(2)
	goto L86
L103:
	;
	if base.Ui32(v664) < base.Ui32(int32(128)) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v740 = v649 + int32(1)
	goto L86
L105:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 4, 4)))
	if v726&int32(16711680) != 0 {
		goto L102
	} else {
		goto L106
	}
L106:
	;
	switch v726&int32(255) - int32(5) {
	case 0, 9:
		goto L102
	default:
		goto L104
	}
L107:
	;
	goto L82
L108:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762+int32(8))), 0, 4)))
	if v781 != int32(-1) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v829 = v813
	v830 = v814
	goto L53
L110:
	;
	v786 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763+int32(9))), 0, 2))))
	if v786&int32(16368) != 0 {
		v810 = v766
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v813 = v765
	v814 = v766
	goto L112
L112:
	;
	v819 = v762 + int32(20)
	if base.Ui32(v819) < base.Ui32(v631) {
		v762 = v819
		v763 = v763 + int32(12)
		v765 = v813
		v766 = v814
		goto L108
	} else {
		goto L120
	}
L113:
	;
	v813 = v765 + v781
	v814 = v810
	goto L112
L114:
	;
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762+int32(4))), 0, 1))))
	if v791&int32(1) != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v810 = v766 + int32(2)
	goto L113
L116:
	;
	if base.Ui32(v781) < base.Ui32(int32(128)) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v810 = v766 + int32(1)
	goto L113
L118:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 4, 4)))
	if v797&int32(16711680) != 0 {
		goto L115
	} else {
		goto L119
	}
L119:
	;
	switch v797&int32(255) - int32(5) {
	case 0, 9:
		goto L115
	default:
		goto L117
	}
L120:
	;
	goto L109
L121:
	;
	v848 = int32(1)
	v849 = v845 + v848
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v849
	v853 = v844 + v848
	v854 = v849
	goto L123
L122:
	;
	v853 = v844
	v854 = v845
	goto L123
L123:
	;
	v859 = v853 + base.B2i32(base.Ui32(int32(127)) < base.Ui32(v854)) + int32(2)
	if l3 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v882 = v880 + int32(4)
	v883 = F___pthread_mutex_lock(m, v882)
	mBase = m.M
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 48, 4)))
	if v884 != 0 {
		goto L132
	} else {
		goto L133
	}
L125:
	;
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v870 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	v873 = F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t(m, v42, v869, v870, v48+int32(8))
	mBase = m.M
	v874 = m.ExcPending
	if v874 != 0 {
		goto L10
	} else {
		goto L130
	}
L126:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 36, 1))))
	if v863 != int32(1) {
		goto L125
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v866 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v866
	v878 = v859
	v879 = v866
	goto L124
L129:
	;
	goto L128
L130:
	;
	v878 = v859 + v873 + int32(1)
	v879 = v873
	goto L124
L131:
	;
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	if v1513 != 0 {
		goto L251
	} else {
		goto L252
	}
L132:
	;
	v885 = F___pthread_mutex_unlock(m, v882)
	mBase = m.M
	goto L131
L133:
	;
	goto L134
L134:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 72, 4)))
	if v888 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	if v887 != 0 {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	v913 = v887
	v914 = v888
	goto L137
L137:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 65628, 4)))
	v919 = v913 - v917
	if base.Ui32(v919) < base.Ui32(v878) {
		goto L144
	} else {
		goto L145
	}
L138:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 80, 4))) = v903
	v907 = base.AtomicRmwAdd32(m, int32(0), int32(27549892), v903)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 72, 4))) = v895
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 76, 4))) = v910
	v913 = v910
	v914 = v895
	goto L137
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v887
	v895 = F_my_large_malloc(m, v48+int32(12), int32(0))
	mBase = m.M
	v896 = m.ExcPending
	if v896 != 0 {
		goto L10
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 48, 4))) = int32(13)
	v902 = F___pthread_mutex_unlock(m, v882)
	mBase = m.M
	goto L131
L142:
	;
	if v895 != 0 {
		goto L138
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 72, 4))) = int32(0)
	goto L141
L144:
	;
	v921 = v880 + int32(88)
	goto L146
L145:
	;
	v921 = v914 + v917
	goto L146
L146:
	;
	v923 = v921 + int32(1)
	if l3 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if base.Ui32(v942) <= base.Ui32(int32(127)) {
		goto L154
	} else {
		goto L155
	}
L148:
	;
	v924 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 1))) = uint8(v924)
	v941 = v923
	goto L147
L149:
	;
	goto L150
L150:
	;
	v926 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 1))) = uint8(v926)
	if v879 == int32(0) {
		v941 = v923
		goto L147
	} else {
		goto L151
	}
L151:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 1, 1))) = uint8(v930)
	v933 = v921 + int32(2)
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v937 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t(m, v933+v934, v42, v936, v937)
	mBase = m.M
	v939 = m.ExcPending
	if v939 != 0 {
		goto L10
	} else {
		goto L152
	}
L152:
	;
	v941 = v933 + v879
	goto L147
L153:
	;
	v958 = int32(0)
	if v413 == v958 {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 0, 1))) = uint8(v942)
	v957 = v941 + int32(1)
	goto L153
L155:
	;
	goto L156
L156:
	;
	v951 = int32(base.Ui32(v942)>>(uint(int32(8))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 0, 1))) = uint8(v951)
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 1, 1))) = uint8(v953)
	v957 = v941 + int32(2)
	goto L153
L157:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 131228, 4)))
	if base.Ui32(v964) < base.Ui32(v60) {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	v968 = v958
	goto L159
L159:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v970 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 2))))
	v971 = int32(0)
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v974 = v957 + v973
	v976 = v974 - int32(1)
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v977)), 131228, 4)))
	goto L163
L160:
	;
	v966 = int32(4)
	goto L162
L161:
	;
	v966 = int32(0)
	goto L162
L162:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 0, 1))) = uint8(v966)
	v968 = v966
	goto L159
L163:
	;
	v979 = int32(1)
	switch v968 {
	case 0:
		v998 = v976
		goto L167
	case 1:
		goto L165
	case 2, 3:
		goto L166
	case 4:
		goto L168
	default:
		v1227 = v971
		v1230 = v971
		v1233 = v976
		v1234 = v979
		goto L164
	}
L164:
	;
	v1242 = v1233 - v1230
	if v1242 != 0 {
		goto L194
	} else {
		goto L195
	}
L165:
	;
	v1205 = v974 - int32(4)
	v1206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 0, 2))))
	v1210 = v1206&int32(1792) | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 0, 2))) = uint16(v1210)
	v1214 = int32(17)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974-int32(3))), 0, 1))) = uint8(v1214)
	v1218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))))
	v1227 = v970 - int32(1)
	v1230 = v976 - v1218
	v1233 = v976
	v1234 = v979
	goto L164
L166:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706121), int32(1553))
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L10
	} else {
		goto L193
	}
L167:
	;
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 36, 4)))
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if (int32(base.Ui32(v1001)>>(uint(int32(20))%32))^v1001)&int32(1023) == int32(0) {
		goto L174
	} else {
		goto L175
	}
L168:
	;
	v982 = v970 + (v978 ^ int32(-1))
	if base.Ui32(int32(128)) <= base.Ui32(v982) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v986 = v982 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 1))) = uint8(v986)
	v992 = int32(base.Ui32(v982) >> (uint(int32(7)) % 32))
	v993 = v974 - int32(2)
	goto L171
L170:
	;
	v992 = v982
	v993 = v976
	goto L171
L171:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 1))) = uint8(v992)
	v998 = v993 - int32(1)
	goto L167
L172:
	;
	v1227 = int32(-1)
	v1230 = v998 - int32(base.Ui32(v1178+int32(7))>>(uint(int32(3))%32))
	v1233 = v998
	v1234 = v1000 ^ int32(1)
	goto L164
L173:
	;
	v1178 = int32(base.Ui32(v1001)>>(uint(int32(10))%32)) & int32(1023)
	goto L172
L174:
	;
	v1009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v1009&int32(64) == int32(0) {
		goto L173
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v1019 = int32(1023)
	v1020 = int32(base.Ui32(v1001)>>(uint(int32(10))%32)) & v1019
	v1022 = v1001 & v1019
	if base.Ui32(v1022) <= base.Ui32(v970) {
		v1178 = v1020
		goto L172
	} else {
		goto L179
	}
L177:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 64, 4)))
	if v1014 == int32(0) {
		goto L173
	} else {
		goto L178
	}
L178:
	;
	goto L176
L179:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v1025 = v1022 - v970
	if base.Ui32(v1025) < base.Ui32(int32(5)) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v1135 = v1024 + v1104*int32(12)
	v1137 = v1022 - v1104
	v1139 = v1113
	goto L190
L181:
	;
	v1104 = v970
	v1113 = v1020
	goto L180
L182:
	;
	goto L183
L183:
	;
	v1035 = v1025 & int32(3)
	if v1035 != 0 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v1037 = v1035
	goto L186
L185:
	;
	v1037 = int32(4)
	goto L186
L186:
	;
	v1047 = v1024 + v970*int32(12)
	v1051 = v1037 + v970 - v1022
	v1058, v1058__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v1020)
	goto L187
L187:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+int32(36))), 0, 4)))
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+int32(24))), 0, 4)))
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+int32(12))), 0, 4)))
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 4)))
	v1074 = int32(0)
	v1091, v1091__h = base.Simd_p_fx181(m, v1073, v1072, v1069, v1066, v1058, v1058__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v1095 = v1051 + int32(4)
	if v1095 != 0 {
		v1047 = v1047 + int32(48)
		v1051 = v1095
		v1058, v1058__h = v1091, v1091__h
		goto L187
	} else {
		goto L189
	}
L188:
	;
	v1098, v1098__h = base.Simd_p_fx96(m, v1091, v1091__h)
	v1104 = v970 + (v1025 - v1037)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v1098, v1098__h)
	v1113 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
	goto L180
L189:
	;
	goto L188
L190:
	;
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 4)))
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 4)))
	v1156 = int32(1)
	v1160 = v1139 + int32(base.Ui32(v1153)>>(uint(int32(8))%32))&v1156 - v1156
	v1164 = v1137 - v1156
	if v1164 != 0 {
		v1135 = v1135 + int32(12)
		v1137 = v1164
		v1139 = v1160
		goto L190
	} else {
		goto L192
	}
L191:
	;
	v1178 = v1160
	goto L172
L192:
	;
	goto L191
L193:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L194:
	;
	base.MemoryFill(m, v1230+int32(1), int32(0), v1242)
	goto L196
L195:
	;
	goto L196
L196:
	;
	if v970 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	F__ZL24row_log_table_close_funcP12dict_index_tmm(m, l1, v878, v919)
	mBase = m.M
	v1490 = m.ExcPending
	if v1490 != 0 {
		goto L10
	} else {
		goto L250
	}
L198:
	;
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 8, 4)))
	if v1227 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	if v1446 == int32(0) {
		goto L197
	} else {
		goto L249
	}
L200:
	;
	v1442 = v969
	v1446 = v1249
	v1459 = v974
	goto L199
L201:
	;
	goto L202
L202:
	;
	v1257 = int32(1)
	v1260 = v969
	v1262 = v1249
	v1264 = v1227
	v1266 = int32(0)
	v1267 = v1230
	v1270 = v1233
	v1275 = v974
	goto L203
L203:
	;
	v1281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260+int32(13))), 0, 1))))
	if v1281&int32(1) == int32(0) {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	v1442 = v1432
	v1446 = v1438
	v1459 = v1429
	goto L199
L205:
	;
	v1432 = v1260 + int32(20)
	if base.Ui32(v969+v970*int32(20)) <= base.Ui32(v1432) {
		goto L197
	} else {
		goto L247
	}
L206:
	;
	if v1257&int32(255) == int32(0) {
		goto L209
	} else {
		goto L210
	}
L207:
	;
	v1304 = v1257
	v1305 = v1270
	goto L208
L208:
	;
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v1307 = v1306 + v1266
	v1310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1307+int32(8))), 0, 2))))
	v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1307+int32(10))), 0, 1))))
	v1320 = int32(base.Ui32(v1310|v1313<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
	if base.B2i32(v1320 != int32(0))&v1234 != 0 {
		goto L219
	} else {
		goto L220
	}
L209:
	;
	v1290 = int32(1)
	v1293 = v1290
	v1294 = v1270 - v1290
	goto L211
L210:
	;
	v1293 = v1257
	v1294 = v1270
	goto L211
L211:
	;
	if v1262 == int32(-1) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 0, 1))))
	v1298 = v1297 | v1293
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 0, 1))) = uint8(v1298)
	v1423 = v1293 << (uint(int32(1)) % 32)
	v1426 = v1267
	v1427 = v1294
	v1429 = v1275
	goto L205
L213:
	;
	goto L214
L214:
	;
	v1304 = v1293 << (uint(int32(1)) % 32)
	v1305 = v1294
	goto L208
L215:
	;
	if v1262 != 0 {
		goto L244
	} else {
		goto L245
	}
L216:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267-int32(1))), 0, 1))) = uint8(v1262)
	v1411 = int32(base.Ui32(v1262)>>(uint(int32(8))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 0, 1))) = uint8(v1411)
	v1417 = v1267 - int32(2)
	goto L215
L217:
	;
	if v1262 != 0 {
		v1417 = v1402
		goto L215
	} else {
		goto L243
	}
L218:
	;
	v1372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260+int32(4))), 0, 1))))
	if v1372&int32(1) != 0 {
		goto L236
	} else {
		goto L237
	}
L219:
	;
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1307)), 0, 4)))
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1324+int32(4))), 0, 4)))
	v1329 = v1327 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v1329) {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	goto L221
L221:
	;
	if v1320 != 0 {
		v1402 = v1267
		goto L217
	} else {
		goto L235
	}
L222:
	;
	if v1327&int32(16776960) == int32(0) {
		goto L218
	} else {
		goto L234
	}
L223:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v1361 = m.ExcPending
	if v1361 != 0 {
		goto L10
	} else {
		goto L233
	}
L224:
	;
	v1333 = int32(1) << (uint(v1329) % 32)
	if v1333&int32(1868) != 0 {
		goto L222
	} else {
		goto L225
	}
L225:
	;
	if v1333&int32(22578) != 0 {
		goto L218
	} else {
		goto L226
	}
L226:
	;
	if v1329 != int32(13) {
		goto L223
	} else {
		goto L227
	}
L227:
	;
	if v1327&int32(16776960) == int32(0) {
		goto L218
	} else {
		goto L228
	}
L228:
	;
	v1344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1324)), 1, 1))))
	if v1344&int32(4) != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v1355 = int32(0)
	goto L231
L230:
	;
	v1355 = (int32(base.Ui32(v1327)>>(uint(int32(24))%32)) ^ int32(base.Ui32(v1327)>>(uint(int32(27))%32))) & int32(7)
	goto L231
L231:
	;
	if v1355 != 0 {
		goto L218
	} else {
		goto L232
	}
L232:
	;
	v1402 = v1267
	goto L217
L233:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L234:
	;
	v1402 = v1267
	goto L217
L235:
	;
	goto L218
L236:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267-int32(1))), 0, 1))) = uint8(v1262)
	v1381 = int32(base.Ui32(v1262)>>(uint(int32(8))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 0, 1))) = uint8(v1381)
	v1384 = v1267 - int32(2)
	if v1262 != 0 {
		v1417 = v1384
		goto L215
	} else {
		goto L239
	}
L237:
	;
	goto L238
L238:
	;
	if base.Ui32(v1262) < base.Ui32(int32(128)) {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v1423 = v1304
	v1426 = v1384
	v1427 = v1305
	v1429 = v1275
	goto L205
L240:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 0, 1))) = uint8(v1262)
	v1402 = v1267 - int32(1)
	goto L217
L241:
	;
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260+int32(16))), 0, 4)))
	if v1389&int32(16711680) != 0 {
		goto L216
	} else {
		goto L242
	}
L242:
	;
	switch v1389&int32(255) - int32(5) {
	case 0, 9:
		goto L216
	default:
		goto L240
	}
L243:
	;
	v1423 = v1304
	v1426 = v1402
	v1427 = v1305
	v1429 = v1275
	goto L205
L244:
	;
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 0, 4)))
	base.MemoryCopy(m, v1275, v1420, v1262)
	goto L246
L245:
	;
	goto L246
L246:
	;
	v1423 = v1304
	v1426 = v1417
	v1427 = v1305
	v1429 = v1262 + v1275
	goto L205
L247:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260+int32(28))), 0, 4)))
	v1440 = v1264 - int32(1)
	if v1440 != 0 {
		v1257 = v1423
		v1260 = v1432
		v1262 = v1438
		v1264 = v1440
		v1266 = v1266 + int32(12)
		v1267 = v1426
		v1270 = v1427
		v1275 = v1429
		goto L203
	} else {
		goto L248
	}
L248:
	;
	goto L204
L249:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1442)), 0, 4)))
	base.MemoryCopy(m, v1459, v1465, v1446)
	goto L197
L250:
	;
	goto L131
L251:
	;
	v1514 = v1513
	goto L254
L252:
	;
	goto L253
L253:
	;
	m.G0 = v48 + int32(16)
	goto L1
L254:
	;
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v66, v1514)
	mBase = m.M
	v1538 = m.ExcPending
	if v1538 != 0 {
		goto L10
	} else {
		goto L256
	}
L255:
	;
	goto L253
L256:
	;
	if v1536 != 0 {
		v1514 = v1536
		goto L254
	} else {
		goto L257
	}
L257:
	;
	goto L255
L258:
	;
	if base.Ui32(int32(127)) < base.Ui32(v1604) {
		goto L271
	} else {
		goto L272
	}
L259:
	;
	v1578 = int32(-4)
	if (int32(base.Ui32(v1572)>>(uint(int32(20))%32))^v1572)&int32(1023) != 0 {
		v1604 = v1576
		v1605 = v6
		v1607 = v1578
		goto L258
	} else {
		goto L260
	}
L260:
	;
	if v32&int32(64) != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	if v1586 != 0 {
		v1604 = v1576
		v1605 = v6
		v1607 = v1578
		goto L258
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v1591 = v1574 + (v1571 ^ int32(-1))
	v1593 = base.B2i32(base.Ui32(v1591) < base.Ui32(int32(128)))
	if base.Ui32(v1591) < base.Ui32(int32(128)) {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	goto L263
L265:
	;
	v1594 = int32(1)
	goto L267
L266:
	;
	v1594 = int32(2)
	goto L267
L267:
	;
	if base.Ui32(v1591) < base.Ui32(int32(128)) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1601 = v1591
	goto L270
L269:
	;
	v1597 = v1591 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 7, 1))) = uint8(v1597)
	v1601 = int32(base.Ui32(v1591) >> (uint(int32(7)) % 32))
	goto L270
L270:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 6, 1))) = uint8(v1601)
	v1604 = v1576 + v1594
	v1605 = v1594
	v1607 = v1578
	goto L258
L271:
	;
	v1613 = int32(3)
	goto L273
L272:
	;
	v1613 = int32(2)
	goto L273
L273:
	;
	v1615 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v1619 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565+v1615<<(uint(int32(1))%32))), 0, 2))))
	v1623 = v1605 + v1607 + v1613 + (v1619&int32(16383) + v1568)
	if l3 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L274:
	;
	v1644 = v39 + int32(4)
	v1645 = F___pthread_mutex_lock(m, v1644)
	mBase = m.M
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
	if v1646 != 0 {
		goto L281
	} else {
		goto L282
	}
L275:
	;
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v1633 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	v1636 = F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t(m, v42, v1632, v1633, v25+int32(8))
	mBase = m.M
	v1637 = m.ExcPending
	if v1637 != 0 {
		goto L10
	} else {
		goto L280
	}
L276:
	;
	v1626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 1))))
	if v1626 != int32(1) {
		goto L275
	} else {
		goto L279
	}
L277:
	;
	goto L278
L278:
	;
	v1629 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v1629
	v1641 = v1623
	v1642 = v1629
	goto L274
L279:
	;
	goto L278
L280:
	;
	v1641 = v1623 + v1636 + int32(1)
	v1642 = v1636
	goto L274
L281:
	;
	v1647 = F___pthread_mutex_unlock(m, v1644)
	mBase = m.M
	goto L1
L282:
	;
	goto L283
L283:
	;
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4)))
	if v1650 == int32(0) {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	if v1649 != 0 {
		goto L288
	} else {
		goto L289
	}
L285:
	;
	v1675 = v1650
	v1676 = v1649
	goto L286
L286:
	;
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 65628, 4)))
	v1681 = v1676 - v1679
	if base.Ui32(v1681) < base.Ui32(v1641) {
		goto L293
	} else {
		goto L294
	}
L287:
	;
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 4))) = v1665
	v1669 = base.AtomicRmwAdd32(m, int32(0), int32(27549892), v1665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4))) = v1657
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = v1672
	v1675 = v1657
	v1676 = v1672
	goto L286
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v1649
	v1657 = F_my_large_malloc(m, v25+int32(12), int32(0))
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L10
	} else {
		goto L291
	}
L289:
	;
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4))) = int32(13)
	v1664 = F___pthread_mutex_unlock(m, v1644)
	mBase = m.M
	goto L1
L291:
	;
	if v1657 != 0 {
		goto L287
	} else {
		goto L292
	}
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4))) = int32(0)
	goto L290
L293:
	;
	v1683 = v39 + int32(88)
	goto L295
L294:
	;
	v1683 = v1675 + v1679
	goto L295
L295:
	;
	v1685 = v1683 + int32(1)
	if l3 != 0 {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	if base.Ui32(v1604) <= base.Ui32(int32(127)) {
		goto L302
	} else {
		goto L303
	}
L297:
	;
	v1686 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 0, 1))) = uint8(v1686)
	v1704 = v1685
	goto L296
L298:
	;
	goto L299
L299:
	;
	v1688 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 0, 1))) = uint8(v1688)
	if v1642 == int32(0) {
		v1704 = v1685
		goto L296
	} else {
		goto L300
	}
L300:
	;
	v1692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 1, 1))) = uint8(v1692)
	v1695 = v1683 + int32(2)
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v1698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v1699 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t(m, v1695+v1696, v42, v1698, v1699)
	mBase = m.M
	v1701 = m.ExcPending
	if v1701 != 0 {
		goto L10
	} else {
		goto L301
	}
L301:
	;
	v1704 = v1695 + v1642
	goto L296
L302:
	;
	v1716 = v1604
	v1717 = v1704 + int32(1)
	goto L304
L303:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 1, 1))) = uint8(v1604)
	v1716 = int32(base.Ui32(v1604)>>(uint(int32(8))%32)) | int32(-128)
	v1717 = v1704 + int32(2)
	goto L304
L304:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 1))) = uint8(v1716)
	if v1577 == int32(0) {
		goto L305
	} else {
		goto L306
	}
L305:
	;
	if v1605 != 0 {
		goto L308
	} else {
		goto L309
	}
L306:
	;
	v1731 = v1717
	goto L307
L307:
	;
	if v1570 != 0 {
		goto L311
	} else {
		goto L312
	}
L308:
	;
	v1727 = int32(4)
	goto L310
L309:
	;
	v1724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	v1727 = v1724 & int32(7)
	goto L310
L310:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1717)), 0, 1))) = uint8(v1727)
	v1731 = v1717 + int32(1)
	goto L307
L311:
	;
	base.MemoryCopy(m, v1731, l0-v1568, v1570)
	goto L313
L312:
	;
	goto L313
L313:
	;
	v1734 = v1731 + v1570
	if v1605 != 0 {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	base.MemoryCopy(m, v1734, v25+int32(6), v1605)
	goto L316
L315:
	;
	goto L316
L316:
	;
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v1742 = int32(base.Ui32(v1738)>>(uint(int32(10))%32)) & int32(1023)
	if v1742 != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	v1746 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565+v1742<<(uint(int32(1))%32))), 0, 2))))
	v1750 = v1746 & int32(16383)
	goto L319
L318:
	;
	v1750 = int32(0)
	goto L319
L319:
	;
	v1751 = v1734 + v1605
	v1752 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v1756 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565+v1752<<(uint(int32(1))%32))), 0, 2))))
	v1758 = v1756 & int32(16383)
	if v1758 != 0 {
		goto L320
	} else {
		goto L321
	}
L320:
	;
	base.MemoryCopy(m, v1751, l0, v1758)
	goto L322
L321:
	;
	goto L322
L322:
	;
	v1760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 56, 8)))
	v1761 = v1751 + v1750
	v1762 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1761)), 0, 2))))
	v1763 = int32(8)
	v1775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1761+int32(2))), 0, 4)))
	if base.Ui64(base.I64_extend_i32_u(v1762<<(uint(v1763)%32)|int32(base.Ui32(v1762)>>(uint(v1763)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v1775^base.I32_rotr(v1775, int32(16)))&int32(-16711936))>>(uint(v1763)%32))^base.I32_rotr(v1775, v1763))) < base.Ui64(v1760) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16858894, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1761)), 5, 8))) = v1790
	v1793 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16858889, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1761)), 0, 8))) = v1793
	goto L325
L324:
	;
	goto L325
L325:
	;
	F__ZL24row_log_table_close_funcP12dict_index_tmm(m, l1, v1641, v1681)
	mBase = m.M
	v1796 = m.ExcPending
	if v1796 != 0 {
		goto L10
	} else {
		goto L326
	}
L326:
	;
	goto L1
}
func F__ZL17server_mpvio_infoP13st_plugin_vioP18st_plugin_vio_info(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 576, 4)))
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 128, 4)))
	switch v14 - int32(1) {
	case 0, 4:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v19
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v23
	default:
	case 3:
		v25 = int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v25
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v32 = F_getsockname(m, v27, v8+v25, v8+int32(12))
		mBase = m.M
		if v32 != 0 {
		} else {
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 2))))
			if v35 == int32(3) {
				v38 = int32(2)
			} else {
				v38 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v38
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v40
		}
	}
	m.G0 = v8 + int32(32)
	return
}
func F__ZL17store_column_typeP5TABLEP5FieldPK15charset_info_stj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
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
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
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
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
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
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int64
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int64
	_ = v287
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
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(816)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v12 + int32(48)
	goto L2
L1:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))))
	if v407 == int32(1) {
		goto L88
	} else {
		goto L89
	}
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 320, 4)))
	m.T0[v27].(func(*base.Module, int32, int32))(m, l1, v12+int32(24))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+v347<<(uint(int32(2))%32))), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 8, 4)))
	if v392 == int32(0) {
		goto L1
	} else {
		goto L87
	}
L4:
	;
	v368 = int32(m.ExcTag)
	v369 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))))
	if v372 == int32(1) {
		goto L78
	} else {
		goto L79
	}
L5:
	;
	v33 = (l3 | int32(8)) << (uint(int32(2)) % 32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, v36, v37, v38, l2)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v33)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	if v46 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 102, 1))))
	v51 = v47 & (v48 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v51)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v54 = v12 + int32(28)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	if v56 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v70 = int32(40)
	v71 = F___strchrnul(m, v69, v70)
	mBase = m.M
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	if v73 == v70 {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v64)), 0, 1))) = uint8(v66)
	goto L10
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	if base.Ui32(v55) < base.Ui32(v57) {
		v64 = v56
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v61 = F__ZN13Binary_string11realloc_rawEm(m, v54, v55+int32(1))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	if v61 != 0 {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v64 = v63
	goto L11
L18:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 48, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int32) int32)(m, v114, v113, v116, l2)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L4
	} else {
		goto L39
	}
L19:
	;
	if v77 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v77 = v71
	goto L22
L21:
	;
	v77 = int32(0)
	goto L22
L22:
	;
	goto L19
L23:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+l3<<(uint(int32(2))%32))), 0, 4)))
	v113 = v69
	v114 = v82
	v116 = v77 - v69
	goto L18
L24:
	;
	goto L25
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	if base.Ui32(v85) <= base.Ui32(v84) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+l3<<(uint(int32(2))%32))), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v103 = int32(32)
	v104 = F___strchrnul(m, v102, v103)
	mBase = m.M
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	if v106 == v103 {
		goto L33
	} else {
		goto L34
	}
L27:
	;
	v89 = F__ZN13Binary_string11realloc_rawEm(m, v54, v84+int32(1))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	v92 = v69
	goto L29
L29:
	;
	v94 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v84)), 0, 1))) = uint8(v94)
	goto L26
L30:
	;
	if v89 != 0 {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v92 = v91
	goto L29
L32:
	;
	if v110 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v110 = v104
	goto L35
L34:
	;
	v110 = int32(0)
	goto L35
L35:
	;
	goto L32
L36:
	;
	v113 = v102
	v114 = v101
	v116 = v110 - v102
	goto L18
L37:
	;
	goto L38
L38:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	v113 = v102
	v114 = v101
	v116 = v112
	goto L18
L39:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 312, 4)))
	m.T0[v124].(func(*base.Module, int32, int32))(m, v12+int32(12), l1)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v127 != int32(1) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v157 != int32(1) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v130 = int32(1)
	v133 = (l3 + v130) << (uint(int32(2)) % 32)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v134)), 0, 4)))
	v137 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 72, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32, int64, int32) int32)(m, v136, v137, v130)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v133)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	if v146 == int32(0) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 102, 1))))
	v153 = v149 & (v150 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v153)
	goto L41
L45:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 308, 4)))
	m.T0[v188].(func(*base.Module, int32, int32))(m, v12, l1)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L4
	} else {
		goto L49
	}
L46:
	;
	v160 = int32(2)
	v163 = (l3 + v160) << (uint(v160) % 32)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v164)), 0, 4)))
	v167 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 72, 4)))
	v171 = m.T0[v170].(func(*base.Module, int32, int64, int32) int32)(m, v166, v167, int32(1))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L4
	} else {
		goto L47
	}
L47:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v163)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4)))
	if v176 == int32(0) {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 102, 1))))
	v183 = v179 & (v180 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v183)
	goto L45
L49:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 236, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L4
	} else {
		goto L51
	}
L50:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v247&int32(1) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L51:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 56, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32) int32)(m, v193)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	if v197 != int32(5) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 240, 4)))
	v203 = m.T0[v202].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(int32(12)) < base.Ui32(v203) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	if int32(1)<<(uint(v203)%32)&int32(6272) == int32(0) {
		goto L50
	} else {
		goto L56
	}
L56:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v215 = l3 + int32(5)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v215<<(uint(int32(2))%32))), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 304, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L4
	} else {
		goto L57
	}
L57:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 72, 4)))
	v228 = m.T0[v227].(func(*base.Module, int32, int64, int32) int32)(m, v219, base.I64_extend_i32_u(v222), int32(1))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L4
	} else {
		goto L58
	}
L58:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+v215<<(uint(int32(2))%32))), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4)))
	if v235 == int32(0) {
		goto L50
	} else {
		goto L59
	}
L59:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 102, 1))))
	v242 = v238 & (v239 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))) = uint8(v242)
	goto L50
L60:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 464, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L4
	} else {
		goto L69
	}
L61:
	;
	v255 = (l3 + int32(3)) << (uint(int32(2)) % 32)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v256)), 0, 4)))
	v259 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 72, 4)))
	v263 = m.T0[v262].(func(*base.Module, int32, int64, int32) int32)(m, v258, v259, int32(1))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L4
	} else {
		goto L62
	}
L62:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+v255)), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4)))
	if v268 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 102, 1))))
	v273 = v269 & (v270 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v273)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 1))))
	if v275&int32(2) == int32(0) {
		goto L60
	} else {
		goto L66
	}
L66:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v282 = l3 + int32(4)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v282<<(uint(int32(2))%32))), 0, 4)))
	v287 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 2))))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 72, 4)))
	v291 = m.T0[v290].(func(*base.Module, int32, int64, int32) int32)(m, v286, v287, int32(1))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L67
	}
L67:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+v282<<(uint(int32(2))%32))), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
	if v298 == int32(0) {
		goto L60
	} else {
		goto L68
	}
L68:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 102, 1))))
	v305 = v301 & (v302 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))) = uint8(v305)
	goto L60
L69:
	;
	if v311 == int32(0) {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v317 = l3 + int32(6)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+v317<<(uint(int32(2))%32))), 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 444, 4)))
	v324 = m.T0[v323].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L4
	} else {
		goto L71
	}
L71:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 16, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 20, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 48, 4)))
	v330 = m.T0[v329].(func(*base.Module, int32, int32, int32, int32) int32)(m, v321, v326, v327, l2)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L4
	} else {
		goto L72
	}
L72:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+v317<<(uint(int32(2))%32))), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	if v337 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 102, 1))))
	v342 = v338 & (v339 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v342)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v345 = v344
	goto L75
L74:
	;
	v345 = v332
	goto L75
L75:
	;
	v347 = l3 + int32(7)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v347<<(uint(int32(2))%32))), 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 444, 4)))
	v354 = m.T0[v353].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L4
	} else {
		goto L76
	}
L76:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 24, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 28, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 48, 4)))
	v360 = m.T0[v359].(func(*base.Module, int32, int32, int32, int32) int32)(m, v351, v356, v357, l2)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L4
	} else {
		goto L77
	}
L77:
	;
	goto L3
L78:
	;
	v375 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v375)
	goto L81
L79:
	;
	goto L80
L80:
	;
	{
		m.ExcTag = uint32(v368)
		m.ExcVals[0] = uint64(v369)
		m.ExcPending = 1
	}
	goto L85
L81:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	F_my_free(m, v377)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L80
L83:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	return
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))))
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 102, 1))))
	v399 = v395 & (v396 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))) = uint8(v399)
	goto L1
L88:
	;
	v410 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v410)
	goto L91
L89:
	;
	goto L90
L90:
	;
	m.G0 = v12 + int32(816)
	return
L91:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	F_my_free(m, v412)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	goto L90
L93:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L85
	} else {
		goto L95
	}
L94:
	;
	goto L92
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
