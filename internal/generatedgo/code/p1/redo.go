package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_CLR_END(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int64
	_ = v116
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v136 int64
	_ = v136
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int64
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int64
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 1))))
		v26 = v20 | v23<<(uint(int32(16))%32)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 4)))
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396480, 0, 4)))
		v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
		v34 = v30 + v31<<(uint(int32(5))%32)
		v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 8)))
		if v35 == int64(0) {
		} else {
			v42 = base.I64_extend_i32_u(v27) | base.I64_extend_i32_u(v26)<<(uint(int64(32))%64)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8))) = v42
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8)))
			if v44 != int64(0) {
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = v42
			}
		}
		if v16 == int32(0) {
			v212 = int32(0)
			m.G0 = v14 + int32(32)
			return v212
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28*int32(40)+int32(19001520))), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v27
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
			F_tprint(m, v61, int32(8950743), v14+int32(16))
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return int32(0)
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
				if base.Ui32(v71) < base.Ui32(v69) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v69
					v75 = int32(27396528)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v79 = F_my_realloc(m, v77, v69, int32(80))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v79
						v84 = v79
						if v84 != 0 {
							v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v89 = l0 + int32(16)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							v91 = F_translog_read_record(m, v86, int32(0), v90, v84)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return int32(0)
							} else {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								if v91 == v93 {
									v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 352, 8)))
									if v103 < v104 {
										v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
										if v176 != 0 {
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
											v182 = v176 << (uint(int32(4)) % 32)
											for {
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
												v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
												v187 = v182 + v177
												v188 = int32(16)
												v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
												v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
												v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
												v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
												F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
												mBase = m.M
												v202 = v182 - v188
												if v202 != 0 {
													v182 = v202
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
										v212 = int32(0)
										m.G0 = v14 + int32(32)
										return v212
									} else {
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
										F_tprint(m, v109, int32(8937999), int32(0))
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											return int32(0)
										} else {
											switch v28 - int32(18) {
											case 0:
												v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8))) = v116 - int64(1)
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v120 | int32(64)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1288, 4)))
												if v153 != 0 {
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
													v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v154 + v155
												} else {
												}
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v158 | int32(393)
												v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v162)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
												F_tprint(m, v165, int32(8932617), v14)
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
													if v176 != 0 {
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
														v182 = v176 << (uint(int32(4)) % 32)
														for {
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
															v187 = v182 + v177
															v188 = int32(16)
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
															v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
															v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
															v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
															mBase = m.M
															v202 = v182 - v188
															if v202 != 0 {
																v182 = v202
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
													v212 = int32(0)
													m.G0 = v14 + int32(32)
													return v212
												}
											case 1:
												v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8))) = v149 + int64(1)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1288, 4)))
												if v153 != 0 {
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
													v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v154 + v155
												} else {
												}
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v158 | int32(393)
												v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v162)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
												F_tprint(m, v165, int32(8932617), v14)
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
													if v176 != 0 {
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
														v182 = v176 << (uint(int32(4)) % 32)
														for {
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
															v187 = v182 + v177
															v188 = int32(16)
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
															v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
															v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
															v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
															mBase = m.M
															v202 = v182 - v188
															if v202 != 0 {
																v182 = v202
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
													v212 = int32(0)
													m.G0 = v14 + int32(32)
													return v212
												}
											case 2:
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1288, 4)))
												if v153 != 0 {
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
													v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v154 + v155
												} else {
												}
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v158 | int32(393)
												v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v162)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
												F_tprint(m, v165, int32(8932617), v14)
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
													if v176 != 0 {
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
														v182 = v176 << (uint(int32(4)) % 32)
														for {
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
															v187 = v182 + v177
															v188 = int32(16)
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
															v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
															v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
															v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
															mBase = m.M
															v202 = v182 - v188
															if v202 != 0 {
																v182 = v202
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
													v212 = int32(0)
													m.G0 = v14 + int32(32)
													return v212
												}
											default:
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v145 | int32(393)
												v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
												if v176 != 0 {
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
													v182 = v176 << (uint(int32(4)) % 32)
													for {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
														v187 = v182 + v177
														v188 = int32(16)
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
														v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
														v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
														v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
														mBase = m.M
														v202 = v182 - v188
														if v202 != 0 {
															v182 = v202
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
												v212 = int32(0)
												m.G0 = v14 + int32(32)
												return v212
											case 4, 6:
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 260, 4)))
												v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 1))))
												v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 11, 4))))
												v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(15))), 0, 1))))
												v136 = v130 | v133<<(uint(int64(32))%64)
												if v136 != int64(1099511627775) {
													v139 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1464, 4))))
													v141 = v136 * v139
												} else {
													v141 = int64(-1)
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v126<<(uint(int32(3))%32))), 0, 8))) = v141
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v145 | int32(393)
												v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
												if v176 != 0 {
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
													v182 = v176 << (uint(int32(4)) % 32)
													for {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
														v187 = v182 + v177
														v188 = int32(16)
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
														v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
														v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
														v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
														mBase = m.M
														v202 = v182 - v188
														if v202 != 0 {
															v182 = v202
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
												v212 = int32(0)
												m.G0 = v14 + int32(32)
												return v212
											}
										}
									}
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_eprint(m, v97, int32(8661303), int32(0))
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										v212 = int32(1)
										m.G0 = v14 + int32(32)
										return v212
									}
								}
							}
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
							F_eprint(m, v97, int32(8661303), int32(0))
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								return int32(0)
							} else {
								v212 = int32(1)
								m.G0 = v14 + int32(32)
								return v212
							}
						}
					}
				} else {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v84 = v83
					if v84 != 0 {
						v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v89 = l0 + int32(16)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						v91 = F_translog_read_record(m, v86, int32(0), v90, v84)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							if v91 == v93 {
								v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 352, 8)))
								if v103 < v104 {
									v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
									if v176 != 0 {
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
										v182 = v176 << (uint(int32(4)) % 32)
										for {
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
											v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
											v187 = v182 + v177
											v188 = int32(16)
											v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
											v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
											v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
											v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
											F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
											mBase = m.M
											v202 = v182 - v188
											if v202 != 0 {
												v182 = v202
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
									v212 = int32(0)
									m.G0 = v14 + int32(32)
									return v212
								} else {
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_tprint(m, v109, int32(8937999), int32(0))
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										return int32(0)
									} else {
										switch v28 - int32(18) {
										case 0:
											v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8))) = v116 - int64(1)
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v120 | int32(64)
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1288, 4)))
											if v153 != 0 {
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v154 + v155
											} else {
											}
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v158 | int32(393)
											v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v162)
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
											F_tprint(m, v165, int32(8932617), v14)
											mBase = m.M
											v168 = m.ExcPending
											if v168 != 0 {
												return int32(0)
											} else {
												v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
												if v176 != 0 {
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
													v182 = v176 << (uint(int32(4)) % 32)
													for {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
														v187 = v182 + v177
														v188 = int32(16)
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
														v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
														v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
														v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
														mBase = m.M
														v202 = v182 - v188
														if v202 != 0 {
															v182 = v202
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
												v212 = int32(0)
												m.G0 = v14 + int32(32)
												return v212
											}
										case 1:
											v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8))) = v149 + int64(1)
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1288, 4)))
											if v153 != 0 {
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v154 + v155
											} else {
											}
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v158 | int32(393)
											v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v162)
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
											F_tprint(m, v165, int32(8932617), v14)
											mBase = m.M
											v168 = m.ExcPending
											if v168 != 0 {
												return int32(0)
											} else {
												v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
												if v176 != 0 {
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
													v182 = v176 << (uint(int32(4)) % 32)
													for {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
														v187 = v182 + v177
														v188 = int32(16)
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
														v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
														v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
														v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
														mBase = m.M
														v202 = v182 - v188
														if v202 != 0 {
															v182 = v202
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
												v212 = int32(0)
												m.G0 = v14 + int32(32)
												return v212
											}
										case 2:
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1288, 4)))
											if v153 != 0 {
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v154 + v155
											} else {
											}
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v158 | int32(393)
											v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 8)))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v162)
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
											F_tprint(m, v165, int32(8932617), v14)
											mBase = m.M
											v168 = m.ExcPending
											if v168 != 0 {
												return int32(0)
											} else {
												v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
												if v176 != 0 {
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
													v182 = v176 << (uint(int32(4)) % 32)
													for {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
														v187 = v182 + v177
														v188 = int32(16)
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
														v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
														v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
														v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
														mBase = m.M
														v202 = v182 - v188
														if v202 != 0 {
															v182 = v202
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
												v212 = int32(0)
												m.G0 = v14 + int32(32)
												return v212
											}
										default:
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v145 | int32(393)
											v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
											if v176 != 0 {
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
												v182 = v176 << (uint(int32(4)) % 32)
												for {
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
													v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
													v187 = v182 + v177
													v188 = int32(16)
													v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
													v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
													v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
													v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
													v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
													F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
													mBase = m.M
													v202 = v182 - v188
													if v202 != 0 {
														v182 = v202
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
											v212 = int32(0)
											m.G0 = v14 + int32(32)
											return v212
										case 4, 6:
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 260, 4)))
											v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 1))))
											v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 11, 4))))
											v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(15))), 0, 1))))
											v136 = v130 | v133<<(uint(int64(32))%64)
											if v136 != int64(1099511627775) {
												v139 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1464, 4))))
												v141 = v136 * v139
											} else {
												v141 = int64(-1)
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v126<<(uint(int32(3))%32))), 0, 8))) = v141
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v145 | int32(393)
											v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
											if v176 != 0 {
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
												v182 = v176 << (uint(int32(4)) % 32)
												for {
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
													v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1196, 4)))
													v187 = v182 + v177
													v188 = int32(16)
													v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-v188)), 0, 4)))
													v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(12))), 0, 4)))
													v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
													v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 8)))
													v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187-int32(4))), 0, 1))))
													F_pagecache_unlock_by_link(m, v186, v190, v193, int32(3), v196, v172, v199)
													mBase = m.M
													v202 = v182 - v188
													if v202 != 0 {
														v182 = v202
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
											v212 = int32(0)
											m.G0 = v14 + int32(32)
											return v212
										}
									}
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v97, int32(8661303), int32(0))
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									v212 = int32(1)
									m.G0 = v14 + int32(32)
									return v212
								}
							}
						}
					} else {
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v97, int32(8661303), int32(0))
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int32(0)
						} else {
							v212 = int32(1)
							m.G0 = v14 + int32(32)
							return v212
						}
					}
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_REDO_DELETE_ALL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = uint32(v12)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
			F_tprint(m, v15, int32(8933717), v5)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v19 = F_maria_delete_all_rows(m, v7)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v24 = base.B2i32(v19 != int32(0))
					m.G0 = v5 + int32(16)
					return v24
				}
			}
		} else {
			v24 = int32(0)
			m.G0 = v5 + int32(16)
			return v24
		}
	}
}
