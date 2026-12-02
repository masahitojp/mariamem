package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(24))), 0, 4)))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v20 = int32(20)
	v21 = v19 * v20
	v25 = (v21 + v20) & int32(4194296)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4)))
	v29 = v25 + v28
	if base.Ui32(v18) < base.Ui32(v29) {
		v33 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l3, v21+int32(16))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(36))), 0, 4)))
			v41 = v33
			v42 = v39
			v43 = v39 + v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(36))), 0, 4))) = v43
			v47 = v41 + v42
			v48 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 2))) = uint16(v48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 2))) = uint16(v19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v48
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v47 + int32(16)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v19)
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
			if v59&int32(64) != 0 {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
				v70 = int32(base.Ui32(v64) >> (uint(int32(10)) % 32))
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
				v70 = v69
			}
			v72 = v70 & int32(1023)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v72)
			if v19 == int32(0) {
			} else {
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				v84 = v80 | v81&int32(-256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v84
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86
				v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 2))))
				v93 = v84&int32(-16776961) | v90<<(uint(int32(8))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v93
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
				v100 = v93&int32(-117440513) | v97&int32(117440512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100&int32(-939524097) | v104&int32(939524096)
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
				if v109&int32(16) == int32(0) {
				} else {
					if v80 != int32(14) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86 | int32(2048)
					}
				}
				v121 = l2 + int32(6)
				v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))))
				v124 = v122 & int32(49152)
				if v124 == int32(32768) {
					v132 = int32(-1)
				} else {
					if v124 == int32(49152) {
						v132 = int32(-2)
					} else {
						v132 = v122 & int32(16383)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v132
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))))
				v137 = v135 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v137)
				v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))))
				if v139&int32(49152) == int32(16384) {
					v145 = v135 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v145)
				} else {
				}
				if v19 == int32(1) {
				} else {
					v161 = l2 + int32(8)
					v162 = v47
					v163 = int32(12)
					v165 = v19 - int32(1)
					for {
						v171 = v162 + int32(52)
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v163)), 0, 4)))
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 1))))
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
						v179 = v175 | v176&int32(-256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v179
						v182 = v162 + int32(48)
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v183
						v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 5, 2))))
						v190 = v179&int32(-16776961) | v187<<(uint(int32(8))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v190
						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
						v197 = v190&int32(-117440513) | v194&int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v197
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v197&int32(-939524097) | v201&int32(939524096)
						v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
						if v206&int32(16) == int32(0) {
						} else {
							if v175 != int32(14) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v183 | int32(2048)
							}
						}
						v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161-int32(2))), 0, 2))))
						v220 = v218 & int32(16383)
						v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 2))))
						v224 = v222 & int32(49152)
						if v224 == int32(32768) {
							v233 = int32(-1)
						} else {
							if v224 == int32(49152) {
								v233 = int32(-2)
							} else {
								v233 = v222&int32(16383) - v220
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(36))), 0, 4))) = l0 + v220
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(44))), 0, 4))) = v233
						v242 = v162 + int32(40)
						v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
						v245 = v243 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v245)
						v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 2))))
						if v247&int32(49152) == int32(16384) {
							v253 = v243 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v253)
						} else {
						}
						v262 = v165 - int32(1)
						if v262 != 0 {
							v161 = v161 + int32(2)
							v162 = v162 + int32(20)
							v163 = v163 + int32(12)
							v165 = v262
							continue
						} else {
							break
						}
						break
					}
				}
			}
			return v47
		}
	} else {
		v41 = v15
		v42 = v28
		v43 = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(36))), 0, 4))) = v43
		v47 = v41 + v42
		v48 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 2))) = uint16(v48)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 2))) = uint16(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v48
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v47 + int32(16)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v19)
		v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
		if v59&int32(64) != 0 {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
			v70 = int32(base.Ui32(v64) >> (uint(int32(10)) % 32))
		} else {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
			v70 = v69
		}
		v72 = v70 & int32(1023)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v72)
		if v19 == int32(0) {
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
			v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
			v84 = v80 | v81&int32(-256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v84
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86
			v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 2))))
			v93 = v84&int32(-16776961) | v90<<(uint(int32(8))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v93
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
			v100 = v93&int32(-117440513) | v97&int32(117440512)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100&int32(-939524097) | v104&int32(939524096)
			v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
			if v109&int32(16) == int32(0) {
			} else {
				if v80 != int32(14) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86 | int32(2048)
				}
			}
			v121 = l2 + int32(6)
			v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))))
			v124 = v122 & int32(49152)
			if v124 == int32(32768) {
				v132 = int32(-1)
			} else {
				if v124 == int32(49152) {
					v132 = int32(-2)
				} else {
					v132 = v122 & int32(16383)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v132
			v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))))
			v137 = v135 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v137)
			v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))))
			if v139&int32(49152) == int32(16384) {
				v145 = v135 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v145)
			} else {
			}
			if v19 == int32(1) {
			} else {
				v161 = l2 + int32(8)
				v162 = v47
				v163 = int32(12)
				v165 = v19 - int32(1)
				for {
					v171 = v162 + int32(52)
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v163)), 0, 4)))
					v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 1))))
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
					v179 = v175 | v176&int32(-256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v179
					v182 = v162 + int32(48)
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v183
					v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 5, 2))))
					v190 = v179&int32(-16776961) | v187<<(uint(int32(8))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v190
					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
					v197 = v190&int32(-117440513) | v194&int32(117440512)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v197
					v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v197&int32(-939524097) | v201&int32(939524096)
					v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
					if v206&int32(16) == int32(0) {
					} else {
						if v175 != int32(14) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v183 | int32(2048)
						}
					}
					v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161-int32(2))), 0, 2))))
					v220 = v218 & int32(16383)
					v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 2))))
					v224 = v222 & int32(49152)
					if v224 == int32(32768) {
						v233 = int32(-1)
					} else {
						if v224 == int32(49152) {
							v233 = int32(-2)
						} else {
							v233 = v222&int32(16383) - v220
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(36))), 0, 4))) = l0 + v220
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(44))), 0, 4))) = v233
					v242 = v162 + int32(40)
					v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
					v245 = v243 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v245)
					v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 2))))
					if v247&int32(49152) == int32(16384) {
						v253 = v243 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v253)
					} else {
					}
					v262 = v165 - int32(1)
					if v262 != 0 {
						v161 = v161 + int32(2)
						v162 = v162 + int32(20)
						v163 = v163 + int32(12)
						v165 = v262
						continue
					} else {
						break
					}
					break
				}
			}
		}
		return v47
	}
}
