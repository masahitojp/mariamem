package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10buf_pool_t19page_cleaner_wakeupEb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 float64
	_ = v50
	var v52 float64
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 float64
	_ = v62
	var v65 float64
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v7 = int32(0)
	v8 = base.AtomicLoad32_8u(m, int32(18742592), v7)
	if v8 == v7 {
		if l0 == int32(0) {
		} else {
			v13 = int32(18742600)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
			if v15 == int32(0) {
				v19 = F___private_cond_signal(m, v13, int32(1))
				mBase = m.M
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
				if v20 != 0 {
					v22 = int32(18742608)
					for {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
						v29 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v25, v25+int32(1))
						if v25 != v29 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v22, int32(1))
					mBase = m.M
				} else {
				}
			}
		}
	} else {
		if l0 != 0 {
			v72 = int32(0)
			base.AtomicStore32_8(m, int32(18742592), v72, v72)
			v75 = int32(18742600)
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
			if v77 == v72 {
				v81 = F___private_cond_signal(m, v75, int32(1))
				mBase = m.M
			} else {
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
				if v82 != 0 {
					v84 = int32(18742608)
					for {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
						v91 = base.AtomicRmwCmpxchg32(m, v84, int32(0), v87, v87+int32(1))
						if v87 != v91 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v84, int32(1))
					mBase = m.M
				} else {
				}
			}
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
			v50 = base.F64_div(base.F64_mul(base.F64_convert_i32_u(v40), float64(100)), base.F64_convert_i32_u(v45+v47))
			v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621344, 0, 8)))
			if base.F64_ne(v52, float64(0)) != 0 {
				if base.F64_ge(v50, v52) != 0 {
					v72 = int32(0)
					base.AtomicStore32_8(m, int32(18742592), v72, v72)
					v75 = int32(18742600)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
					if v77 == v72 {
						v81 = F___private_cond_signal(m, v75, int32(1))
						mBase = m.M
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
						if v82 != 0 {
							v84 = int32(18742608)
							for {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
								v91 = base.AtomicRmwCmpxchg32(m, v84, int32(0), v87, v87+int32(1))
								if v87 != v91 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v84, int32(1))
							mBase = m.M
						} else {
						}
					}
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743232, 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742596, 0, 4)))
					if v57 == v59 {
						v72 = int32(0)
						base.AtomicStore32_8(m, int32(18742592), v72, v72)
						v75 = int32(18742600)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
						if v77 == v72 {
							v81 = F___private_cond_signal(m, v75, int32(1))
							mBase = m.M
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
							if v82 != 0 {
								v84 = int32(18742608)
								for {
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
									v91 = base.AtomicRmwCmpxchg32(m, v84, int32(0), v87, v87+int32(1))
									if v87 != v91 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v84, int32(1))
								mBase = m.M
							} else {
							}
						}
					} else {
						v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621336, 0, 8)))
						if base.F64_le(v62, v50) != 0 {
							v72 = int32(0)
							base.AtomicStore32_8(m, int32(18742592), v72, v72)
							v75 = int32(18742600)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
							if v77 == v72 {
								v81 = F___private_cond_signal(m, v75, int32(1))
								mBase = m.M
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
								if v82 != 0 {
									v84 = int32(18742608)
									for {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
										v91 = base.AtomicRmwCmpxchg32(m, v84, int32(0), v87, v87+int32(1))
										if v87 != v91 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v84, int32(1))
									mBase = m.M
								} else {
								}
							}
						} else {
						}
					}
				}
			} else {
				v65 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621336, 0, 8)))
				if base.F64_le(v65, v50) == int32(0) {
				} else {
					v72 = int32(0)
					base.AtomicStore32_8(m, int32(18742592), v72, v72)
					v75 = int32(18742600)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
					if v77 == v72 {
						v81 = F___private_cond_signal(m, v75, int32(1))
						mBase = m.M
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
						if v82 != 0 {
							v84 = int32(18742608)
							for {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
								v91 = base.AtomicRmwCmpxchg32(m, v84, int32(0), v87, v87+int32(1))
								if v87 != v91 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v84, int32(1))
							mBase = m.M
						} else {
						}
					}
				}
			}
		}
	}
	return
}
func F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int64
	_ = v159
	var v163 int64
	_ = v163
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	goto L3
L1:
	;
	m.G0 = v11 + int32(16)
	return v321
L2:
	;
	v319 = base.AtomicRmwAdd32(m, v14, int32(180), v105^int32(-2147483648))
	v321 = v14
	goto L1
L3:
	;
	v14 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L82
	} else {
		goto L83
	}
L6:
	;
	v17 = l1 & int32(-64)
	goto L7
L7:
	;
	v27 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v28 = int32(0)
	v31 = base.AtomicRmwCmpxchg32(m, v17, v28, v28, int32(-2147483648))
	if v31 == v28 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v194 = int32(-2147483648)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v194))
	v198 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	F__ZL12buf_relocateP10buf_page_tS0_(m, l0, v14)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L5
	} else {
		goto L53
	}
L9:
	;
	v105 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if v105|int32(536870912) != int32(1610612737) {
		goto L32
	} else {
		goto L33
	}
L10:
	;
	v36 = base.AtomicRmwOr32(m, v17, int32(0), int32(1073741824))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	v43 = v38
	goto L11
L11:
	;
	if v43 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L23
L13:
	;
	v47 = int32(1073741824)
	v50 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v47, int32(-2147483648))
	v52 = base.B2i32(v50 == v47)
	if v50 == v47 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	if v50 == v47 {
		goto L9
	} else {
		goto L19
	}
L17:
	;
	if v50&int32(1073741824) != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v57 = base.AtomicRmwOr32(m, v17, int32(0), int32(1073741824))
	goto L16
L19:
	;
	v62 = int32(-200)
	goto L20
L20:
	;
	v70 = v62 + int32(1)
	if v70 != 0 {
		v62 = v70
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v43 = v43 - int32(1)
	goto L11
L22:
	;
	goto L21
L23:
	;
	goto L25
L24:
	;
	goto L9
L25:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L26
L26:
	;
	v83 = int32(1073741824)
	v86 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v83, int32(-2147483648))
	v88 = base.B2i32(v86 == v83)
	if v86 == v83 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if v88 == int32(0) {
		goto L23
	} else {
		goto L31
	}
L29:
	;
	if v86&int32(1073741824) != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v93 = base.AtomicRmwOr32(m, v17, int32(0), int32(1073741824))
	goto L28
L31:
	;
	goto L24
L32:
	;
	if base.Ui32(v105) <= base.Ui32(int32(1073741824)) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	goto L8
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v114 = v112 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v114
	if v114 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v143 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v146 = base.AtomicRmwSub32(m, v17, int32(0), int32(-2147483648))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(100000)
	v155 = m.G0
	v157 = v155 - int32(16)
	m.G0 = v157
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 8)))
	if v159 <= int64(0) {
		goto L44
	} else {
		goto L45
	}
L38:
	;
	v133 = base.AtomicRmwSub32(m, v17, int32(0), int32(-2147483648))
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v14)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L5
	} else {
		goto L42
	}
L39:
	;
	v116 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4))), uint32(v116))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4))), uint32(v116))
	v122 = int32(3)
	v124 = base.AtomicRmwSub32(m, l0, int32(32), v122)
	if v124 == v122 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, l0+int32(32))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L5
	} else {
		goto L41
	}
L41:
	;
	goto L38
L42:
	;
	v137 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v140 = base.AtomicRmwSub32(m, l0, int32(180), int32(1))
	v321 = int32(0)
	goto L1
L43:
	;
	goto L7
L44:
	;
	m.G0 = v157 + int32(16)
	goto L43
L45:
	;
	v163 = base.I64_div_u_s(v159, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8))) = v163
	v167 = v163*int64(3294967296) + v159
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4))) = uint32(v167)
	v169 = m.G1
	goto L46
L46:
	;
	v175 = F_clock_nanosleep(m, v157)
	mBase = m.M
	if v175 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L44
L48:
	;
	v176 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v175
	v180 = int32(-1)
	goto L50
L49:
	;
	v180 = int32(0)
	goto L50
L50:
	;
	if v180 != int32(-1) {
		goto L44
	} else {
		goto L51
	}
L51:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v183 == int32(27) {
		goto L46
	} else {
		goto L52
	}
L52:
	;
	goto L47
L53:
	;
	v202 = v14 + int32(32)
	v203 = m.G1
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(4))), 0, 4)))
	goto L55
L54:
	;
	F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m, l0, v14)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L5
	} else {
		goto L67
	}
L55:
	;
	v208 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v14, int32(164), 4)))))
	if v206 == v208 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v210 + int32(1)
	goto L54
L57:
	;
	goto L58
L58:
	;
	v214 = int32(0)
	v217 = base.AtomicRmwCmpxchg32(m, v202, v214, v214, int32(3))
	if v217 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v202)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L5
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v222 = base.AtomicRmwOr32(m, v14, int32(156), int32(-2147483648))
	if v222 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L61
L63:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v202, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L5
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v14, int32(164), 4))), uint32(v206))
	goto L54
L66:
	;
	goto L65
L67:
	;
	v233 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	F__Z23buf_unzip_LRU_add_blockP11buf_block_tm(m, v14, int32(0))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	v238 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v241 = base.AtomicRmwSub32(m, v17, int32(0), int32(-2147483648))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v244 = v242 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v244
	v247 = l0 + int32(32)
	if v244 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, v247)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L5
	} else {
		goto L73
	}
L70:
	;
	v248 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4))), uint32(v248))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4))), uint32(v248))
	v254 = int32(3)
	v256 = base.AtomicRmwSub32(m, l0, int32(32), v254)
	if v256 == v254 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v247)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L5
	} else {
		goto L72
	}
L72:
	;
	goto L69
L73:
	;
	if l0 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v278 = base.AtomicRmwAdd32(m, int32(18742016), int32(300), int32(1))
	v280 = F__Z18buf_zip_decompressP11buf_block_tb(m, v14, int32(0))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L5
	} else {
		goto L78
	}
L75:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L74
L76:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v266 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v270 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v273 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v270))
	goto L75
L78:
	;
	v285 = base.AtomicRmwSub32(m, int32(18742016), int32(300), int32(1))
	if v280 != 0 {
		goto L2
	} else {
		goto L79
	}
L79:
	;
	v287 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v291 = base.AtomicRmwAdd32(m, v14, int32(180), v105^int32(-2147483648))
	F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m, v202)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L5
	} else {
		goto L80
	}
L80:
	;
	v295 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v14, int32(1))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L5
	} else {
		goto L81
	}
L81:
	;
	v299 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v321 = int32(0)
	goto L1
L82:
	;
	return int32(0)
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
