package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v67 int32
	_ = v67
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v19 = v17 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v19
	if v19 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 2))))
	v25 = v23 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 2))) = uint16(v25)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v30 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	m.G0 = v15 + int32(16)
	return v127
L5:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4)))
	if l3 != 0 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v42 = v36
	v44 = v30
	goto L9
L7:
	;
	goto L8
L8:
	;
	v83 = F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m, l0, int32(4), l2, v15+int32(12))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(4))), 0, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v51) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v67 = v44 - int32(1)
	if v67 != 0 {
		v42 = v42 + int32(8)
		v44 = v67
		goto L9
	} else {
		goto L15
	}
L12:
	;
	if int32(1)<<(uint(v51)%32)&int32(1310740) == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
	if v61 == v31|v32<<(uint(int64(32))%64) {
		v97 = v60
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	goto L10
L16:
	;
	return int32(0)
L17:
	;
	if v83 == int32(0) {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v97 = v83
	goto L5
L19:
	;
	v108 = int32(74)
	goto L21
L20:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 64, 2))))
	if v106 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v110 = F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb(m, v108+v101, v29, v27, l2, l4)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L16
	} else {
		goto L25
	}
L22:
	;
	v107 = int32(84)
	goto L24
L23:
	;
	v107 = int32(74)
	goto L24
L24:
	;
	v108 = v107
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v110
	if v110 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m, v29, v27, l2)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L16
	} else {
		goto L27
	}
L27:
	;
	goto L4
}
func F__Z13fts_clear_allP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v77 int32
	_ = v77
	v6 = m.G0
	goto L1
L1:
	;
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v7&int32(128) != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L31
	} else {
		goto L32
	}
L4:
	;
	return
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v10 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v17 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v19 = v17
	goto L11
L9:
	;
	goto L10
L10:
	;
	goto L15
L11:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 25, 1))))
	if v23&int32(8) != 0 {
		goto L4
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4)))
	if v26 != 0 {
		v19 = v26
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, l0)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	if v35 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L3
L18:
	;
	goto L16
L19:
	;
	F__Z15fts_cache_clearP11fts_cache_t(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L3
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v42 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	F__ZL17fts_cache_destroyP11fts_cache_t(m, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v44 = v42
	goto L27
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v58 & int32(-65537)
	goto L4
L27:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v41, v44)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	if v48 != 0 {
		v44 = v48
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	return
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int64
	_ = v116
	v12 = F_strlen(m, int32(8938223))
	mBase = m.M
	v13 = F_strlen(m, l2)
	mBase = m.M
	v16 = F_strlen(m, int32(8945158))
	mBase = m.M
	v17 = v12 + v13 + v16
	v20 = F___wrap_malloc(m, v17+int32(1))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			base.MemoryCopy(m, v20, int32(8938223), v12)
		} else {
		}
		v26 = v12 + v20
		if v13 != 0 {
			base.MemoryCopy(m, v26, l2, v13)
		} else {
		}
		if v16 != 0 {
			base.MemoryCopy(m, v26+v13, int32(8945158), v16)
		} else {
		}
		v32 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v17)), 0, 1))) = uint8(v32)
		if l0 == v32 {
			v46 = int32(0)
			v50 = base.AtomicRmwCmpxchg32(m, int32(18739648), v46, v46, int32(2147483647))
			if v50 != 0 {
				F__ZN10dict_sys_t9lock_waitEv(m)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v59 = F__Z8pars_sqlP11pars_info_tPKc(m, l1, v20)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						if v59 == int32(0) {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8703975), int32(140))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v63 = int32(18739648)
							for {
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
								v75 = int32(1)
								v79 = v74 & int32(2147483647)
								if v79 != v75 {
									v82 = v74 - v75
								} else {
									v82 = int32(0)
								}
								if v79 != int32(2147483647) {
									v86 = v82
								} else {
									v86 = int32(0)
								}
								v88 = base.AtomicRmwCmpxchg32(m, v63, int32(0), v74, v86)
								if v88 != v74 {
									continue
								} else {
									break
								}
								break
							}
							if v86 != 0 {
							} else {
								v90 = int32(0)
								if base.B2i32(v73 == v90)&base.B2i32(v90 <= v74) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v63, v79)
									mBase = m.M
								}
							}
							v105 = v59
							if v20 == int32(0) {
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v109 == int32(0) {
								} else {
									v113 = F_malloc_usable_size(m, v20)
									mBase = m.M
									v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
								}
							}
							F_dlfree(m, v20)
							mBase = m.M
							return v105
						}
					}
				}
			} else {
				v59 = F__Z8pars_sqlP11pars_info_tPKc(m, l1, v20)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					if v59 == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8703975), int32(140))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v63 = int32(18739648)
						for {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
							v75 = int32(1)
							v79 = v74 & int32(2147483647)
							if v79 != v75 {
								v82 = v74 - v75
							} else {
								v82 = int32(0)
							}
							if v79 != int32(2147483647) {
								v86 = v82
							} else {
								v86 = int32(0)
							}
							v88 = base.AtomicRmwCmpxchg32(m, v63, int32(0), v74, v86)
							if v88 != v74 {
								continue
							} else {
								break
							}
							break
						}
						if v86 != 0 {
						} else {
							v90 = int32(0)
							if base.B2i32(v73 == v90)&base.B2i32(v90 <= v74) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v63, v79)
								mBase = m.M
							}
						}
						v105 = v59
						if v20 == int32(0) {
						} else {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v109 == int32(0) {
							} else {
								v113 = F_malloc_usable_size(m, v20)
								mBase = m.M
								v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
							}
						}
						F_dlfree(m, v20)
						mBase = m.M
						return v105
					}
				}
			}
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 340, 4)))
			if v37 == int32(0) {
				v46 = int32(0)
				v50 = base.AtomicRmwCmpxchg32(m, int32(18739648), v46, v46, int32(2147483647))
				if v50 != 0 {
					F__ZN10dict_sys_t9lock_waitEv(m)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						v59 = F__Z8pars_sqlP11pars_info_tPKc(m, l1, v20)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							if v59 == int32(0) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8703975), int32(140))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v63 = int32(18739648)
								for {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
									v75 = int32(1)
									v79 = v74 & int32(2147483647)
									if v79 != v75 {
										v82 = v74 - v75
									} else {
										v82 = int32(0)
									}
									if v79 != int32(2147483647) {
										v86 = v82
									} else {
										v86 = int32(0)
									}
									v88 = base.AtomicRmwCmpxchg32(m, v63, int32(0), v74, v86)
									if v88 != v74 {
										continue
									} else {
										break
									}
									break
								}
								if v86 != 0 {
								} else {
									v90 = int32(0)
									if base.B2i32(v73 == v90)&base.B2i32(v90 <= v74) != 0 {
									} else {
										F___wasilibc_futex_wake_wasix(m, v63, v79)
										mBase = m.M
									}
								}
								v105 = v59
								if v20 == int32(0) {
								} else {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v109 == int32(0) {
									} else {
										v113 = F_malloc_usable_size(m, v20)
										mBase = m.M
										v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
									}
								}
								F_dlfree(m, v20)
								mBase = m.M
								return v105
							}
						}
					}
				} else {
					v59 = F__Z8pars_sqlP11pars_info_tPKc(m, l1, v20)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						if v59 == int32(0) {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8703975), int32(140))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v63 = int32(18739648)
							for {
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
								v75 = int32(1)
								v79 = v74 & int32(2147483647)
								if v79 != v75 {
									v82 = v74 - v75
								} else {
									v82 = int32(0)
								}
								if v79 != int32(2147483647) {
									v86 = v82
								} else {
									v86 = int32(0)
								}
								v88 = base.AtomicRmwCmpxchg32(m, v63, int32(0), v74, v86)
								if v88 != v74 {
									continue
								} else {
									break
								}
								break
							}
							if v86 != 0 {
							} else {
								v90 = int32(0)
								if base.B2i32(v73 == v90)&base.B2i32(v90 <= v74) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v63, v79)
									mBase = m.M
								}
							}
							v105 = v59
							if v20 == int32(0) {
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v109 == int32(0) {
								} else {
									v113 = F_malloc_usable_size(m, v20)
									mBase = m.M
									v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
								}
							}
							F_dlfree(m, v20)
							mBase = m.M
							return v105
						}
					}
				}
			} else {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
				if v40&int32(2) != 0 {
					v55 = F__Z8pars_sqlP11pars_info_tPKc(m, l1, v20)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						if v55 != 0 {
							v105 = v55
							if v20 == int32(0) {
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v109 == int32(0) {
								} else {
									v113 = F_malloc_usable_size(m, v20)
									mBase = m.M
									v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
								}
							}
							F_dlfree(m, v20)
							mBase = m.M
							return v105
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8703975), int32(140))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				} else {
					v46 = int32(0)
					v50 = base.AtomicRmwCmpxchg32(m, int32(18739648), v46, v46, int32(2147483647))
					if v50 != 0 {
						F__ZN10dict_sys_t9lock_waitEv(m)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v59 = F__Z8pars_sqlP11pars_info_tPKc(m, l1, v20)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								if v59 == int32(0) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8703975), int32(140))
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v63 = int32(18739648)
									for {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
										v75 = int32(1)
										v79 = v74 & int32(2147483647)
										if v79 != v75 {
											v82 = v74 - v75
										} else {
											v82 = int32(0)
										}
										if v79 != int32(2147483647) {
											v86 = v82
										} else {
											v86 = int32(0)
										}
										v88 = base.AtomicRmwCmpxchg32(m, v63, int32(0), v74, v86)
										if v88 != v74 {
											continue
										} else {
											break
										}
										break
									}
									if v86 != 0 {
									} else {
										v90 = int32(0)
										if base.B2i32(v73 == v90)&base.B2i32(v90 <= v74) != 0 {
										} else {
											F___wasilibc_futex_wake_wasix(m, v63, v79)
											mBase = m.M
										}
									}
									v105 = v59
									if v20 == int32(0) {
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v109 == int32(0) {
										} else {
											v113 = F_malloc_usable_size(m, v20)
											mBase = m.M
											v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
										}
									}
									F_dlfree(m, v20)
									mBase = m.M
									return v105
								}
							}
						}
					} else {
						v59 = F__Z8pars_sqlP11pars_info_tPKc(m, l1, v20)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							if v59 == int32(0) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8703975), int32(140))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v63 = int32(18739648)
								for {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
									v75 = int32(1)
									v79 = v74 & int32(2147483647)
									if v79 != v75 {
										v82 = v74 - v75
									} else {
										v82 = int32(0)
									}
									if v79 != int32(2147483647) {
										v86 = v82
									} else {
										v86 = int32(0)
									}
									v88 = base.AtomicRmwCmpxchg32(m, v63, int32(0), v74, v86)
									if v88 != v74 {
										continue
									} else {
										break
									}
									break
								}
								if v86 != 0 {
								} else {
									v90 = int32(0)
									if base.B2i32(v73 == v90)&base.B2i32(v90 <= v74) != 0 {
									} else {
										F___wasilibc_futex_wake_wasix(m, v63, v79)
										mBase = m.M
									}
								}
								v105 = v59
								if v20 == int32(0) {
								} else {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v109 == int32(0) {
									} else {
										v113 = F_malloc_usable_size(m, v20)
										mBase = m.M
										v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
									}
								}
								F_dlfree(m, v20)
								mBase = m.M
								return v105
							}
						}
					}
				}
			}
		}
	}
}
func F__Z13rec_print_newP8_IO_FILEPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	v11 = m.G0
	v13 = v11 - int32(176)
	m.G0 = v13
	v15 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	if int32(0) <= v15 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(176)
	return
L2:
	;
	F__Z13rec_print_oldP8_IO_FILEPKh(m, l0, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(5))), 0, 1))))
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = v22 & int32(240)
	v31 = F_fprintf(m, l0, int32(8931264), v13+int32(160))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return
L6:
	;
	goto L1
L7:
	;
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v33 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v234 = F__Z12rec_validatePKhPKt(m, l1, l2)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L5
	} else {
		goto L67
	}
L9:
	;
	v37 = l2 + int32(6)
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
	if base.Ui32(v38) <= base.Ui32(int32(49151)) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	F_fputc(m, int32(59), l0)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L5
	} else {
		goto L33
	}
L11:
	;
	if base.I32_extend16_s(v38) < int32(-16384) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = int32(0)
	v100 = F_fprintf(m, l0, int32(8806545), v13+int32(144))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L5
	} else {
		goto L31
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(0)
	v49 = F_fprintf(m, l0, int32(8806545), v13+int32(80))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4))) = int32(0)
	v61 = F_fprintf(m, l0, int32(8806545), v13+int32(128))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	v54 = F_fwrite(m, int32(8759668), int32(9), int32(1), l0)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L10
L19:
	;
	v64 = v38 & int32(16383)
	if base.Ui32(int32(31)) <= base.Ui32(v64) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, l1, int32(30))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, l1, v64)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L5
	} else {
		goto L30
	}
L23:
	;
	if v67&int32(49152) != int32(16384) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v64
	v79 = F_fprintf(m, l0, int32(8870638), v13+int32(112))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v64
	v85 = F_fprintf(m, l0, int32(8875900), v13+int32(96))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L28
	}
L27:
	;
	goto L10
L28:
	;
	v88 = int32(20)
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, l1+v64-v88, v88)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L5
	} else {
		goto L29
	}
L29:
	;
	goto L10
L30:
	;
	goto L10
L31:
	;
	v105 = F_fwrite(m, int32(8728338), int32(12), int32(1), l0)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L5
	} else {
		goto L32
	}
L32:
	;
	goto L10
L33:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v115) < base.Ui32(int32(2)) {
		goto L8
	} else {
		goto L35
	}
L35:
	;
	v123 = int32(1)
	v127 = v37
	goto L36
L36:
	;
	v130 = v127 + int32(2)
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))))
	if base.Ui32(int32(49152)) <= base.Ui32(v131) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L8
L38:
	;
	F_fputc(m, int32(59), l0)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L5
	} else {
		goto L64
	}
L39:
	;
	v208 = F_fwrite(m, int32(8728338), int32(12), int32(1), l0)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L5
	} else {
		goto L63
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v123
	v138 = F_fprintf(m, l0, int32(8806545), v13-int32(-64))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L5
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	if base.I32_extend16_s(v131) <= int32(-16385) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L39
L44:
	;
	v200 = F_fwrite(m, int32(8759668), int32(9), int32(1), l0)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L5
	} else {
		goto L62
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v123
	v145 = F_fprintf(m, l0, int32(8806545), v13)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L5
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v123
	v152 = F_fprintf(m, l0, int32(8806545), v13+int32(48))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L5
	} else {
		goto L49
	}
L48:
	;
	goto L44
L49:
	;
	v154 = int32(16383)
	v155 = v131 & v154
	v157 = v147 & v154
	v158 = v155 - v157
	switch v158 + int32(2) {
	case 0:
		goto L39
	case 1:
		goto L44
	default:
		goto L50
	}
L50:
	;
	v161 = l1 + v157
	if base.Ui32(v158) <= base.Ui32(int32(30)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v161, v158)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(2))), 0, 2))))
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v161, int32(30))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L5
	} else {
		goto L55
	}
L54:
	;
	goto L38
L55:
	;
	if v168&int32(49152) == int32(16384) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v158
	v180 = F_fprintf(m, l0, int32(8875900), v13+int32(16))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L5
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v158
	v192 = F_fprintf(m, l0, int32(8870638), v13+int32(32))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L61
	}
L59:
	;
	v183 = int32(20)
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, l1+v155-v183, v183)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L5
	} else {
		goto L60
	}
L60:
	;
	goto L38
L61:
	;
	goto L38
L62:
	;
	goto L38
L63:
	;
	goto L38
L64:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	v221 = v123 + int32(1)
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v221) < base.Ui32(v222) {
		v123 = v221
		v127 = v130
		goto L36
	} else {
		goto L66
	}
L66:
	;
	goto L37
L67:
	;
	goto L1
}
func F__Z13setup_on_exprP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v146 int32
	_ = v146
	v9 = m.G0
	v11 = v9 - int32(352)
	m.G0 = v11
	v14 = F__Z19check_stack_overrunP3THDlPh(m, l0, int32(16000))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(352)
	return v146
L2:
	;
	return int32(0)
L3:
	;
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v146 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v22 = l1
	goto L10
L8:
	;
	goto L9
L9:
	;
	v146 = int32(0)
	goto L1
L10:
	;
	v33 = v22
	goto L12
L11:
	;
	goto L9
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
	if v37 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 481, 1))))
	if v90&int32(4) != 0 {
		goto L33
	} else {
		goto L34
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4))) = int32(8)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 828, 4)))
	m.T0[v42].(func(*base.Module, int32, int32))(m, v40, v33)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4)))
	if v66 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 68, 1))))
	if v46&int32(4) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v58 = int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v45, v58)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L22
	}
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 44, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v45, l0, v33+int32(56))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	if v53 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v146 = int32(1)
	goto L1
L22:
	;
	if v62 != 0 {
		v146 = v58
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L16
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 604, 4)))
	if v83 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 264, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 1))))
	if v70&int32(4) != 0 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 44, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, v69, l0, v66+int32(264))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	if v77 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v146 = int32(1)
	goto L1
L29:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 600, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v86 == v33 {
		v33 = v83
		goto L12
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	goto L13
L32:
	;
	goto L31
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 244, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 180, 4)))
	if v94 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	if l2 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L36:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 324, 4)))
	v105 = F__Z13setup_on_exprP3THDP10TABLE_LISTb(m, l0, v104, l2)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L2
	} else {
		goto L43
	}
L37:
	;
	v98 = v94 + int32(120)
	goto L39
L38:
	;
	v98 = v97
	goto L39
L39:
	;
	if v98 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v103 = int32(0)
	goto L36
L41:
	;
	goto L42
L42:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
	v103 = v102
	goto L36
L43:
	;
	goto L35
L44:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v131 != 0 {
		v22 = v131
		goto L10
	} else {
		goto L58
	}
L45:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 268, 4)))
	if v109 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v110 = v109
	goto L48
L47:
	;
	v110 = v22
	goto L48
L48:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 480, 1))))
	if v111 == int32(0) {
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v114 = F__ZN10TABLE_LIST17prep_check_optionEP3THDh(m, v110, l0, v111)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L2
	} else {
		goto L50
	}
L50:
	;
	if v114 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v146 = int32(1)
	goto L1
L52:
	;
	goto L53
L53:
	;
	v118 = v22 + int32(352)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 352, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	if v121 != int32(3) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l0+int32(184), v118, v124, v125)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L2
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v119
	goto L44
L57:
	;
	goto L56
L58:
	;
	goto L11
}
func F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v66 int64
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v97 int64
	_ = v97
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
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
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int64
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int64
	_ = v182
	var v185 int64
	_ = v185
	var v188 int32
	_ = v188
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
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	v11 = m.G0
	v13 = v11 - int32(128)
	m.G0 = v13
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
	if v15 != int64(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
	v32 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(112), 4)))))
	switch v32 {
	case 0:
		goto L14
	case 1:
		goto L13
	case 2:
		goto L12
	case 3, 4:
		goto L11
	case 5:
		goto L10
	default:
		goto L9
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 8))) = v15
	v22 = F_fprintf(m, l0, int32(8427176), v13+int32(112))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = l1
	v28 = F_fprintf(m, l0, int32(8873865), v13+int32(96))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return
L6:
	;
	goto L1
L7:
	;
	goto L1
L8:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4)))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v122 != 0 {
		goto L31
	} else {
		goto L32
	}
L9:
	;
	v113 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(112), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v113
	v118 = F_fprintf(m, l0, int32(8428428), v13+int32(48))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L5
	} else {
		goto L30
	}
L10:
	;
	v110 = F_fwrite(m, int32(8717868), int32(21), int32(1), l0)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L5
	} else {
		goto L29
	}
L11:
	;
	v79 = m.G0
	v81 = v79 - int32(16)
	m.G0 = v81
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 8))) = int64(0)
	v86 = int64(1000000000)
	v89 = F___wasi_clock_time_get(m, int32(0), v86, v81+int32(8))
	mBase = m.M
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 8)))
	v92 = base.I64_div_u_s(v90, v86)
	goto L25
L12:
	;
	v48 = m.G0
	v50 = v48 - int32(16)
	m.G0 = v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 8))) = int64(0)
	v55 = int64(1000000000)
	v58 = F___wasi_clock_time_get(m, int32(0), v55, v50+int32(8))
	mBase = m.M
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 8)))
	v61 = base.I64_div_u_s(v59, v55)
	goto L19
L13:
	;
	v42 = F_fwrite(m, int32(8632363), int32(22), int32(1), l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	v36 = F_fwrite(m, int32(8671372), int32(13), int32(1), l0)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v120 = int32(0)
	goto L8
L16:
	;
	v120 = int32(0)
	goto L8
L17:
	;
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 8)))
	goto L21
L19:
	;
	goto L20
L20:
	;
	m.G0 = v50 + int32(16)
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = base.I32_trunc_sat_f64_u(base.F64_convert_i64_s(v61 - v66))
	v74 = F_fprintf(m, l0, int32(8699806), v13-int32(-64))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v120 = v30
	goto L8
L23:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 8)))
	goto L27
L25:
	;
	goto L26
L26:
	;
	m.G0 = v81 + int32(16)
	goto L23
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = base.I32_trunc_sat_f64_u(base.F64_convert_i64_s(v92 - v97))
	v105 = F_fprintf(m, l0, int32(8699823), v13+int32(80))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v120 = v30
	goto L8
L29:
	;
	v120 = v30
	goto L8
L30:
	;
	v120 = v30
	goto L8
L31:
	;
	F_fputc(m, int32(32), l0)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L5
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1424, 1))))
	if v128 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v126 = F_fputs(m, v121, l0)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v134 = F_fwrite(m, int32(8418908), int32(14), int32(1), l0)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L5
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L5
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1488, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1492, 4)))
	if v139|v140 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v139
	v147 = F_fprintf(m, l0, int32(8930899), v13+int32(32))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L5
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v149 = int32(1)
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1552, 1))))
	if v150 == v149 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L43
L45:
	;
	if l3 != 0 {
		goto L57
	} else {
		goto L58
	}
L46:
	;
	v156 = F_fwrite(m, int32(8925961), int32(13), int32(1), l0)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v159 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(128), 4)))))
	if v159 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v168 = v149
	goto L45
L50:
	;
	v168 = int32(0)
	goto L45
L51:
	;
	goto L52
L52:
	;
	v166 = F_fwrite(m, int32(8925336), int32(10), int32(1), l0)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	v168 = v149
	goto L45
L54:
	;
	if v120 != 0 {
		goto L66
	} else {
		goto L67
	}
L55:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L65
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v185
	v188 = F_fprintf(m, l0, int32(8425604), v13)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L5
	} else {
		goto L64
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l3
	v180 = F_fprintf(m, l0, int32(8872695), v13+int32(16))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L5
	} else {
		goto L62
	}
L58:
	;
	if base.Ui32(int32(400)) < base.Ui32(l4) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1512, 8)))
	if v171 != int64(0) {
		v185 = v171
		goto L56
	} else {
		goto L60
	}
L60:
	;
	if v168 != 0 {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	goto L54
L62:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1512, 8)))
	if v182 == int64(0) {
		goto L55
	} else {
		goto L63
	}
L63:
	;
	v185 = v182
	goto L56
L64:
	;
	goto L55
L65:
	;
	goto L54
L66:
	;
	v195 = m.G0
	v196 = int32(3072)
	v197 = v195 - v196
	m.G0 = v197
	v201 = F_thd_get_error_context_description(m, v120, v197, v196, int32(0))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	m.G0 = v13 + int32(128)
	return
L69:
	;
	v203 = F_fputs(m, v201, l0)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L5
	} else {
		goto L70
	}
L70:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L5
	} else {
		goto L71
	}
L71:
	;
	m.G0 = v197 + int32(3072)
	goto L68
}
