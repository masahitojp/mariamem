package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE13emplace_frontIJRS2_EEEvDpOT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v14 != v15 {
		v174 = v14
		v183 = int32(4)
		v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174-v183)), 0, 4))) = v185
		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 - v183
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if base.Ui32(v17) < base.Ui32(v18) {
			v21 = int32(2)
			v26 = base.I32_div_s((v18-v17)>>(uint(v21)%32)+int32(1), v21)
			v28 = v26 << (uint(v21) % 32)
			v30 = v17 - v14
			v31 = v17 + v28 - v30
			if v14 != v17 {
				if v30 != 0 {
					base.MemoryCopy(m, v31, v14, v30)
				} else {
				}
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v35 = v34
			} else {
				v35 = v17
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v35 + v28
			v174 = v31
			v183 = int32(4)
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174-v183)), 0, 4))) = v185
			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 - v183
			return
		} else {
			v39 = int32(1)
			if v14 == v18 {
				v44 = v39
			} else {
				v44 = (v18 - v14) >> (uint(v39) % 32)
			}
			v45 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, v44)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return
			} else {
				v51 = v44 + int32(3)
				v54 = v45 + v51&int32(-4)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v55 == v56 {
					v143 = v54
				} else {
					v58 = v55 - v56
					v59 = v54 + v58
					v61 = v58 - int32(4)
					if base.Ui32(v61) < base.Ui32(int32(44)) {
						v106 = v54
						v107 = v56
						v119 = v106
						v120 = v107
						for {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v130
							v132 = int32(4)
							v135 = v119 + v132
							if v135 != v59 {
								v119 = v135
								v120 = v120 + v132
								continue
							} else {
								break
							}
							break
						}
						v143 = v59
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v56-(v51&int32(-4)+v45)) {
							v106 = v54
							v107 = v56
							v119 = v106
							v120 = v107
							for {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v130
								v132 = int32(4)
								v135 = v119 + v132
								if v135 != v59 {
									v119 = v135
									v120 = v120 + v132
									continue
								} else {
									break
								}
								break
							}
							v143 = v59
						} else {
							v70 = int32(2)
							v73 = int32(base.Ui32(v61)>>(uint(v70)%32)) + int32(1)
							v75 = v73 & int32(2147483644)
							v77 = v75 << (uint(v70) % 32)
							v85 = v56
							v88 = v54
							v90 = v75
							for {
								v93 = int32(0)
								base.Simd_p_fx0(m, v85, v88)
								v97 = int32(16)
								v102 = v90 - int32(4)
								if v102 != 0 {
									v85 = v85 + v97
									v88 = v88 + v97
									v90 = v102
									continue
								} else {
									break
								}
								break
							}
							if v75 == v73 {
								v143 = v59
							} else {
								v106 = v77 + v54
								v107 = v56 + v77
								v119 = v106
								v120 = v107
								for {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v130
									v132 = int32(4)
									v135 = v119 + v132
									if v135 != v59 {
										v119 = v135
										v120 = v120 + v132
										continue
									} else {
										break
									}
									break
								}
								v143 = v59
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v45 + v44<<(uint(int32(2))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v143
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
				if v153 == int32(0) {
					v174 = v54
				} else {
					if v153 == int32(0) {
					} else {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v160 == int32(0) {
						} else {
							v164 = F_malloc_usable_size(m, v153)
							mBase = m.M
							v167 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v164))
						}
					}
					F_dlfree(m, v153)
					mBase = m.M
					v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v174 = v169
				}
				v183 = int32(4)
				v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174-v183)), 0, 4))) = v185
				v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 - v183
				return
			}
		}
	}
}
