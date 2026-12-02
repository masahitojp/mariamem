package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__num_put_base18__identify_paddingEPcS1_RKNS_8ios_baseE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	switch v4&int32(176) - int32(16) {
	case 0:
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		switch v9 - int32(43) {
		case 0, 2:
			return l0 + int32(1)
		default:
			if l1-l0 < int32(2) {
				v29 = l0
				return v29
			} else {
				if v9 != int32(48) {
					v29 = l0
					return v29
				} else {
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
					if v20|int32(32) != int32(120) {
						v29 = l0
						return v29
					} else {
						return l0 + int32(2)
					}
				}
			}
		}
	default:
		v29 = l0
		return v29
	case 16:
		v29 = l1
		return v29
	}
}
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v16 != v17 {
		v184 = v16
		v194 = int32(4)
		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184-v194)), 0, 4))) = v196
		v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v198 - v194
		return
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if base.Ui32(v19) < base.Ui32(v20) {
			v23 = int32(2)
			v28 = base.I32_div_s((v20-v19)>>(uint(v23)%32)+int32(1), v23)
			v30 = v28 << (uint(v23) % 32)
			v32 = v19 - v16
			v33 = v19 + v30 - v32
			if v19 != v16 {
				if v32 != 0 {
					base.MemoryCopy(m, v33, v16, v32)
				} else {
				}
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v37 = v36
			} else {
				v37 = v19
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v37 + v30
			v184 = v33
			v194 = int32(4)
			v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184-v194)), 0, 4))) = v196
			v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v198 - v194
			return
		} else {
			v41 = int32(1)
			if v16 == v20 {
				v46 = v41
			} else {
				v46 = (v20 - v16) >> (uint(v41) % 32)
			}
			if base.Ui32(int32(1073741824)) <= base.Ui32(v46) {
				F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
				mBase = m.M
				v203 = m.ExcPending
				if v203 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v50 = v46 << (uint(int32(2)) % 32)
				v51 = F__Znwm(m, v50)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return
				} else {
					v55 = v46 + int32(3)
					v58 = v51 + v55&int32(-4)
					if v19 == v16 {
						v151 = v58
					} else {
						v60 = v19 - v16
						v61 = v58 + v60
						v63 = v60 - int32(4)
						if base.Ui32(v63) < base.Ui32(int32(44)) {
							v110 = v58
							v112 = v16
							v125 = v110
							v127 = v112
							for {
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v138
								v140 = int32(4)
								v143 = v125 + v140
								if v143 != v61 {
									v125 = v143
									v127 = v127 + v140
									continue
								} else {
									break
								}
								break
							}
							v151 = v61
						} else {
							if base.Ui32(int32(-16)) < base.Ui32(v16-(v55&int32(2147483644)+v51)) {
								v110 = v58
								v112 = v16
								v125 = v110
								v127 = v112
								for {
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v138
									v140 = int32(4)
									v143 = v125 + v140
									if v143 != v61 {
										v125 = v143
										v127 = v127 + v140
										continue
									} else {
										break
									}
									break
								}
								v151 = v61
							} else {
								v72 = int32(2)
								v75 = int32(base.Ui32(v63)>>(uint(v72)%32)) + int32(1)
								v77 = v75 & int32(2147483644)
								v79 = v77 << (uint(v72) % 32)
								v89 = v16
								v90 = v58
								v93 = v77
								for {
									v97 = int32(0)
									base.Simd_p_fx0(m, v89, v90)
									v101 = int32(16)
									v106 = v93 - int32(4)
									if v106 != 0 {
										v89 = v89 + v101
										v90 = v90 + v101
										v93 = v106
										continue
									} else {
										break
									}
									break
								}
								if v77 == v75 {
									v151 = v61
								} else {
									v110 = v79 + v58
									v112 = v16 + v79
									v125 = v110
									v127 = v112
									for {
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v138
										v140 = int32(4)
										v143 = v125 + v140
										if v143 != v61 {
											v125 = v143
											v127 = v127 + v140
											continue
										} else {
											break
										}
										break
									}
									v151 = v61
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v51 + v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v151
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51
					if v16 == int32(0) {
						v184 = v58
					} else {
						if v17 == int32(0) {
						} else {
							v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v169 == int32(0) {
							} else {
								v173 = F_malloc_usable_size(m, v17)
								mBase = m.M
								v176 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v173))
							}
						}
						F_dlfree(m, v17)
						mBase = m.M
						v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v184 = v178
					}
					v194 = int32(4)
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184-v194)), 0, 4))) = v196
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v198 - v194
					return
				}
			}
		}
	}
}
