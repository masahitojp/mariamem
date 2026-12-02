package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z21dict_mem_index_createP12dict_table_tPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int64
	_ = v195
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v221 int64
	_ = v221
	var v225 int64
	_ = v225
	var v229 int64
	_ = v229
	v5 = int32(0)
	v12, v12__h = 0x0, 0x0
	v16 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v5, int32(100), v5)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v32 = v23
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v16
			v32 = v16
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
		v37 = v35 + int32(296)
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(24))), 0, 4)))
		if base.Ui32(v40) < base.Ui32(v37) {
			v43 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(296))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(36))), 0, 4)))
				v50 = v47
				v51 = v43
				v52 = v47 + int32(296)
				v53 = int32(36)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v53)), 0, 4))) = v52
				v56 = int32(0)
				v57 = v50 + v51
				base.MemoryFill(m, v57, v56, int32(296))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = l0
				v63 = F_strlen(m, l1)
				mBase = m.M
				v65 = v63 + int32(1)
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(24))), 0, 4)))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v53)), 0, 4)))
				v76 = v63&int32(-8) + int32(8)
				v77 = v72 + v76
				if base.Ui32(v69) < base.Ui32(v77) {
					v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, v65)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						if v79 == int32(0) {
							v95 = v56
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
							v87 = v79
							v88 = v85 + v76
							v89 = v85
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(36))), 0, 4))) = v88
							v95 = v87 + v89
						}
						if v65 != 0 {
							base.MemoryCopy(m, v95, l1, v65)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v95
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(24))), 0, 4)))
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(36))), 0, 4)))
						v108 = l3 * int32(12)
						v112 = v108&int32(-8) + int32(8)
						v113 = v106 + v112
						if base.Ui32(v103) < base.Ui32(v113) {
							v118 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, v108|int32(1))
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								if v118 == int32(0) {
									v136 = int32(0)
								} else {
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(36))), 0, 4)))
									v126 = v124 + v112
									v127 = v118
									v128 = v124
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
									v136 = v127 + v128
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
								v142, v142__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
								v160 = l3 & int32(1023)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
								if l2&int32(64) != 0 {
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
									v176 = v174 + int32(32)
									if base.Ui32(v171) < base.Ui32(v176) {
										v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
										mBase = m.M
										v180 = m.ExcPending
										if v180 != 0 {
											return int32(0)
										} else {
											v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
											v186 = v183 + int32(32)
											v187 = v179
											v188 = v183
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
											v192 = v187 + v188
											v193 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
											v195 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
											base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
											v208 = m.G0
											v210 = v208 - int32(32)
											v212 = v210 + int32(16)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
											v216 = v210 + int32(24)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
											v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
											v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
											v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
											return v57
										}
									} else {
										v186 = v176
										v187 = v168
										v188 = v174
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
										v192 = v187 + v188
										v193 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
										v195 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
										base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
										v208 = m.G0
										v210 = v208 - int32(32)
										v212 = v210 + int32(16)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
										v216 = v210 + int32(24)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
										v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
										v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
										v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
										return v57
									}
								} else {
									return v57
								}
							}
						} else {
							v126 = v113
							v127 = v100
							v128 = v106
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
							v136 = v127 + v128
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
							v142, v142__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
							v160 = l3 & int32(1023)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
							if l2&int32(64) != 0 {
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
								v176 = v174 + int32(32)
								if base.Ui32(v171) < base.Ui32(v176) {
									v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
									mBase = m.M
									v180 = m.ExcPending
									if v180 != 0 {
										return int32(0)
									} else {
										v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
										v186 = v183 + int32(32)
										v187 = v179
										v188 = v183
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
										v192 = v187 + v188
										v193 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
										v195 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
										base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
										v208 = m.G0
										v210 = v208 - int32(32)
										v212 = v210 + int32(16)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
										v216 = v210 + int32(24)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
										v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
										v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
										v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
										return v57
									}
								} else {
									v186 = v176
									v187 = v168
									v188 = v174
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
									v192 = v187 + v188
									v193 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
									v195 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
									base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
									v208 = m.G0
									v210 = v208 - int32(32)
									v212 = v210 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
									v216 = v210 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
									v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
									v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
									v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
									return v57
								}
							} else {
								return v57
							}
						}
					}
				} else {
					v87 = v66
					v88 = v77
					v89 = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(36))), 0, 4))) = v88
					v95 = v87 + v89
					if v65 != 0 {
						base.MemoryCopy(m, v95, l1, v65)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v95
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(24))), 0, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(36))), 0, 4)))
					v108 = l3 * int32(12)
					v112 = v108&int32(-8) + int32(8)
					v113 = v106 + v112
					if base.Ui32(v103) < base.Ui32(v113) {
						v118 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, v108|int32(1))
						mBase = m.M
						v119 = m.ExcPending
						if v119 != 0 {
							return int32(0)
						} else {
							if v118 == int32(0) {
								v136 = int32(0)
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(36))), 0, 4)))
								v126 = v124 + v112
								v127 = v118
								v128 = v124
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
								v136 = v127 + v128
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
							v142, v142__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
							v160 = l3 & int32(1023)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
							if l2&int32(64) != 0 {
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
								v176 = v174 + int32(32)
								if base.Ui32(v171) < base.Ui32(v176) {
									v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
									mBase = m.M
									v180 = m.ExcPending
									if v180 != 0 {
										return int32(0)
									} else {
										v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
										v186 = v183 + int32(32)
										v187 = v179
										v188 = v183
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
										v192 = v187 + v188
										v193 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
										v195 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
										base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
										v208 = m.G0
										v210 = v208 - int32(32)
										v212 = v210 + int32(16)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
										v216 = v210 + int32(24)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
										v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
										v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
										v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
										return v57
									}
								} else {
									v186 = v176
									v187 = v168
									v188 = v174
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
									v192 = v187 + v188
									v193 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
									v195 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
									base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
									v208 = m.G0
									v210 = v208 - int32(32)
									v212 = v210 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
									v216 = v210 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
									v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
									v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
									v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
									return v57
								}
							} else {
								return v57
							}
						}
					} else {
						v126 = v113
						v127 = v100
						v128 = v106
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
						v136 = v127 + v128
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
						v142, v142__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
						v160 = l3 & int32(1023)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
						if l2&int32(64) != 0 {
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
							v176 = v174 + int32(32)
							if base.Ui32(v171) < base.Ui32(v176) {
								v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									return int32(0)
								} else {
									v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
									v186 = v183 + int32(32)
									v187 = v179
									v188 = v183
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
									v192 = v187 + v188
									v193 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
									v195 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
									base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
									v208 = m.G0
									v210 = v208 - int32(32)
									v212 = v210 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
									v216 = v210 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
									v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
									v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
									v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
									return v57
								}
							} else {
								v186 = v176
								v187 = v168
								v188 = v174
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
								v192 = v187 + v188
								v193 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
								v195 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
								base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
								v208 = m.G0
								v210 = v208 - int32(32)
								v212 = v210 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
								v216 = v210 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
								v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
								v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
								v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
								return v57
							}
						} else {
							return v57
						}
					}
				}
			}
		} else {
			v50 = v35
			v51 = v32
			v52 = v37
			v53 = int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v53)), 0, 4))) = v52
			v56 = int32(0)
			v57 = v50 + v51
			base.MemoryFill(m, v57, v56, int32(296))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = l0
			v63 = F_strlen(m, l1)
			mBase = m.M
			v65 = v63 + int32(1)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(24))), 0, 4)))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v53)), 0, 4)))
			v76 = v63&int32(-8) + int32(8)
			v77 = v72 + v76
			if base.Ui32(v69) < base.Ui32(v77) {
				v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, v65)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					if v79 == int32(0) {
						v95 = v56
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
						v87 = v79
						v88 = v85 + v76
						v89 = v85
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(36))), 0, 4))) = v88
						v95 = v87 + v89
					}
					if v65 != 0 {
						base.MemoryCopy(m, v95, l1, v65)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v95
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(24))), 0, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(36))), 0, 4)))
					v108 = l3 * int32(12)
					v112 = v108&int32(-8) + int32(8)
					v113 = v106 + v112
					if base.Ui32(v103) < base.Ui32(v113) {
						v118 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, v108|int32(1))
						mBase = m.M
						v119 = m.ExcPending
						if v119 != 0 {
							return int32(0)
						} else {
							if v118 == int32(0) {
								v136 = int32(0)
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(36))), 0, 4)))
								v126 = v124 + v112
								v127 = v118
								v128 = v124
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
								v136 = v127 + v128
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
							v142, v142__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
							v160 = l3 & int32(1023)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
							if l2&int32(64) != 0 {
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
								v176 = v174 + int32(32)
								if base.Ui32(v171) < base.Ui32(v176) {
									v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
									mBase = m.M
									v180 = m.ExcPending
									if v180 != 0 {
										return int32(0)
									} else {
										v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
										v186 = v183 + int32(32)
										v187 = v179
										v188 = v183
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
										v192 = v187 + v188
										v193 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
										v195 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
										base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
										v208 = m.G0
										v210 = v208 - int32(32)
										v212 = v210 + int32(16)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
										v216 = v210 + int32(24)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
										v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
										v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
										v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
										return v57
									}
								} else {
									v186 = v176
									v187 = v168
									v188 = v174
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
									v192 = v187 + v188
									v193 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
									v195 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
									base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
									v208 = m.G0
									v210 = v208 - int32(32)
									v212 = v210 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
									v216 = v210 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
									v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
									v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
									v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
									return v57
								}
							} else {
								return v57
							}
						}
					} else {
						v126 = v113
						v127 = v100
						v128 = v106
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
						v136 = v127 + v128
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
						v142, v142__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
						v160 = l3 & int32(1023)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
						if l2&int32(64) != 0 {
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
							v176 = v174 + int32(32)
							if base.Ui32(v171) < base.Ui32(v176) {
								v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									return int32(0)
								} else {
									v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
									v186 = v183 + int32(32)
									v187 = v179
									v188 = v183
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
									v192 = v187 + v188
									v193 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
									v195 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
									base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
									v208 = m.G0
									v210 = v208 - int32(32)
									v212 = v210 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
									v216 = v210 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
									v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
									v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
									v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
									return v57
								}
							} else {
								v186 = v176
								v187 = v168
								v188 = v174
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
								v192 = v187 + v188
								v193 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
								v195 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
								base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
								v208 = m.G0
								v210 = v208 - int32(32)
								v212 = v210 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
								v216 = v210 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
								v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
								v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
								v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
								return v57
							}
						} else {
							return v57
						}
					}
				}
			} else {
				v87 = v66
				v88 = v77
				v89 = v72
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(36))), 0, 4))) = v88
				v95 = v87 + v89
				if v65 != 0 {
					base.MemoryCopy(m, v95, l1, v65)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v95
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(24))), 0, 4)))
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(36))), 0, 4)))
				v108 = l3 * int32(12)
				v112 = v108&int32(-8) + int32(8)
				v113 = v106 + v112
				if base.Ui32(v103) < base.Ui32(v113) {
					v118 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, v108|int32(1))
					mBase = m.M
					v119 = m.ExcPending
					if v119 != 0 {
						return int32(0)
					} else {
						if v118 == int32(0) {
							v136 = int32(0)
						} else {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(36))), 0, 4)))
							v126 = v124 + v112
							v127 = v118
							v128 = v124
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
							v136 = v127 + v128
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
						v142, v142__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
						v160 = l3 & int32(1023)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
						if l2&int32(64) != 0 {
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
							v176 = v174 + int32(32)
							if base.Ui32(v171) < base.Ui32(v176) {
								v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									return int32(0)
								} else {
									v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
									v186 = v183 + int32(32)
									v187 = v179
									v188 = v183
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
									v192 = v187 + v188
									v193 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
									v195 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
									base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
									v208 = m.G0
									v210 = v208 - int32(32)
									v212 = v210 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
									v216 = v210 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
									v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
									v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
									v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
									return v57
								}
							} else {
								v186 = v176
								v187 = v168
								v188 = v174
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
								v192 = v187 + v188
								v193 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
								v195 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
								base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
								v208 = m.G0
								v210 = v208 - int32(32)
								v212 = v210 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
								v216 = v210 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
								v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
								v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
								v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
								return v57
							}
						} else {
							return v57
						}
					}
				} else {
					v126 = v113
					v127 = v100
					v128 = v106
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4))) = v126
					v136 = v127 + v128
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = v136
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = int32(-1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 8))) = int64(0)
					v142, v142__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v57, int32(128), v142, v142__h)
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))) = l2<<(uint(int32(6))%32)&int32(16320) | v149&int32(-16384) | int32(50)
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
					v160 = l3 & int32(1023)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v156&int32(-1072694272) | v160<<(uint(int32(20))%32) | v160
					if l2&int32(64) != 0 {
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
						v176 = v174 + int32(32)
						if base.Ui32(v171) < base.Ui32(v176) {
							v179 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(32))
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								return int32(0)
							} else {
								v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4)))
								v186 = v183 + int32(32)
								v187 = v179
								v188 = v183
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
								v192 = v187 + v188
								v193 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
								v195 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
								base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
								v208 = m.G0
								v210 = v208 - int32(32)
								v212 = v210 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
								v216 = v210 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
								v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
								v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
								v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
								return v57
							}
						} else {
							v186 = v176
							v187 = v168
							v188 = v174
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v186
							v192 = v187 + v188
							v193 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4))) = v193
							v195 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 8))) = v195
							base.Simd_p_v128_store(m, v192, v193, v12, v12__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4))) = v192
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4))) = v193
							v208 = m.G0
							v210 = v208 - int32(32)
							v212 = v210 + int32(16)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v195
							v216 = v210 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8))) = v195
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8))) = v195
							v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(4))), 0, 8))) = v221
							v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 8))) = v225
							v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 8))) = v229
							return v57
						}
					} else {
						return v57
					}
				}
			}
		}
	}
}
