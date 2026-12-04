package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v126 int64
	_ = v126
	var v131 int64
	_ = v131
	var v141 int64
	_ = v141
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int64
	_ = v173
	var v179 int64
	_ = v179
	var v184 int64
	_ = v184
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v192 int64
	_ = v192
	var v193 int64
	_ = v193
	var v201 int64
	_ = v201
	var v211 int64
	_ = v211
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v218 int64
	_ = v218
	var v225 int64
	_ = v225
	var v235 float64
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v251 float64
	_ = v251
	var v257 float64
	_ = v257
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l0 != l1 {
		v17 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v19
		v23 = base.AtomicLoad32_8u(m, int32(27464524), v19)
		if v23&int32(1) != 0 {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
			v55 = v14 + int32(12)
			v56 = m.G0
			v58 = v56 - int32(160)
			m.G0 = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
			v65 = v58 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
			v87 = int32(1)
			F___floatscan(m, v58, v58+int32(24), v87, v87)
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				return float64(0)
			} else {
				v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
				v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
				if v55 != 0 {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l0 + (v94 - v95))
				} else {
				}
				v107 = m.G0
				v109 = v107 - int32(32)
				m.G0 = v109
				v112 = v91 & int64(281474976710655)
				v116 = int64(base.Ui64(v91)>>(uint(int64(48))%64)) & int64(32767)
				v117 = base.I32_wrap_i64(v116)
				if base.Ui32(v117-int32(15361)) <= base.Ui32(int32(2045)) {
					v126 = v112<<(uint(int64(4))%64) | int64(base.Ui64(v92)>>(uint(int64(60))%64))
					v131 = v92 & int64(1152921504606846975)
					if base.Ui64(int64(576460752303423489)) <= base.Ui64(v131) {
						v141 = v126 + int64(1)
					} else {
						if v131 != int64(576460752303423488) {
							v141 = v126
						} else {
							v141 = v126&int64(1) + v126
						}
					}
					v144 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v141))
					if base.Ui64(int64(4503599627370495)) < base.Ui64(v141) {
						v145 = int64(0)
					} else {
						v145 = v141
					}
					v218 = v145
					v225 = base.I64_extend_i32_u(v144) + base.I64_extend_i32_u(v117-int32(15360))
				} else {
					if v92|v112 == int64(0) {
						if base.Ui32(int32(17406)) < base.Ui32(v117) {
							v218 = int64(0)
							v225 = int64(2047)
						} else {
							v168 = base.B2i32(v116 == int64(0))
							if v116 == int64(0) {
								v169 = int32(15360)
							} else {
								v169 = int32(15361)
							}
							v170 = v169 - v117
							if int32(112) < v170 {
								v173 = int64(0)
								v218 = v173
								v225 = v173
							} else {
								if v116 == int64(0) {
									v179 = v112
								} else {
									v179 = v112 | int64(281474976710656)
								}
								F___ashlti3(m, v109+int32(16), v92, v179, int32(128)-v170)
								mBase = m.M
								F___lshrti3(m, v109, v92, v179, v170)
								mBase = m.M
								v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
								v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
								v190 = v184<<(uint(int64(4))%64) | int64(base.Ui64(v187)>>(uint(int64(60))%64))
								v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
								v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
								v201 = base.I64_extend_i32_u(base.B2i32(v117 != v169)&base.B2i32(v192|v193 != int64(0))) | v187&int64(1152921504606846975)
								if base.Ui64(int64(576460752303423489)) <= base.Ui64(v201) {
									v211 = v190 + int64(1)
								} else {
									if v201 != int64(576460752303423488) {
										v211 = v190
									} else {
										v211 = v190&int64(1) + v190
									}
								}
								v215 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v211))
								if base.Ui64(int64(4503599627370495)) < base.Ui64(v211) {
									v216 = v211 ^ int64(4503599627370496)
								} else {
									v216 = v211
								}
								v218 = v216
								v225 = base.I64_extend_i32_u(v215)
							}
						}
					} else {
						if v116 != int64(32767) {
							if base.Ui32(int32(17406)) < base.Ui32(v117) {
								v218 = int64(0)
								v225 = int64(2047)
							} else {
								v168 = base.B2i32(v116 == int64(0))
								if v116 == int64(0) {
									v169 = int32(15360)
								} else {
									v169 = int32(15361)
								}
								v170 = v169 - v117
								if int32(112) < v170 {
									v173 = int64(0)
									v218 = v173
									v225 = v173
								} else {
									if v116 == int64(0) {
										v179 = v112
									} else {
										v179 = v112 | int64(281474976710656)
									}
									F___ashlti3(m, v109+int32(16), v92, v179, int32(128)-v170)
									mBase = m.M
									F___lshrti3(m, v109, v92, v179, v170)
									mBase = m.M
									v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
									v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
									v190 = v184<<(uint(int64(4))%64) | int64(base.Ui64(v187)>>(uint(int64(60))%64))
									v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
									v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
									v201 = base.I64_extend_i32_u(base.B2i32(v117 != v169)&base.B2i32(v192|v193 != int64(0))) | v187&int64(1152921504606846975)
									if base.Ui64(int64(576460752303423489)) <= base.Ui64(v201) {
										v211 = v190 + int64(1)
									} else {
										if v201 != int64(576460752303423488) {
											v211 = v190
										} else {
											v211 = v190&int64(1) + v190
										}
									}
									v215 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v211))
									if base.Ui64(int64(4503599627370495)) < base.Ui64(v211) {
										v216 = v211 ^ int64(4503599627370496)
									} else {
										v216 = v211
									}
									v218 = v216
									v225 = base.I64_extend_i32_u(v215)
								}
							}
						} else {
							v218 = v112<<(uint(int64(4))%64) | int64(base.Ui64(v92)>>(uint(int64(60))%64)) | int64(2251799813685248)
							v225 = int64(2047)
						}
					}
				}
				m.G0 = v109 + int32(32)
				v235 = base.F64_reinterpret_i64(v91&int64(-9223372036854775807-1) | v225<<(uint(int64(52))%64) | v218)
				m.G0 = v58 + int32(160)
				v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				if v239 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
					v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					if v243 == l1 {
						v257 = v235
					} else {
						v251 = float64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
						v257 = v251
					}
				} else {
					v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					if l1 != v246 {
						v251 = float64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
						v257 = v251
					} else {
						if v239 != int32(68) {
							v257 = v235
						} else {
							v251 = v235
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							v257 = v251
						}
					}
				}
				m.G0 = v14 + int32(16)
				return v257
			}
		} else {
			v27 = F___cxa_guard_acquire(m, int32(27464524))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return float64(0)
			} else {
				if v27 == int32(0) {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
					v55 = v14 + int32(12)
					v56 = m.G0
					v58 = v56 - int32(160)
					m.G0 = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
					v65 = v58 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
					v87 = int32(1)
					F___floatscan(m, v58, v58+int32(24), v87, v87)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return float64(0)
					} else {
						v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
						v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
						if v55 != 0 {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l0 + (v94 - v95))
						} else {
						}
						v107 = m.G0
						v109 = v107 - int32(32)
						m.G0 = v109
						v112 = v91 & int64(281474976710655)
						v116 = int64(base.Ui64(v91)>>(uint(int64(48))%64)) & int64(32767)
						v117 = base.I32_wrap_i64(v116)
						if base.Ui32(v117-int32(15361)) <= base.Ui32(int32(2045)) {
							v126 = v112<<(uint(int64(4))%64) | int64(base.Ui64(v92)>>(uint(int64(60))%64))
							v131 = v92 & int64(1152921504606846975)
							if base.Ui64(int64(576460752303423489)) <= base.Ui64(v131) {
								v141 = v126 + int64(1)
							} else {
								if v131 != int64(576460752303423488) {
									v141 = v126
								} else {
									v141 = v126&int64(1) + v126
								}
							}
							v144 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v141))
							if base.Ui64(int64(4503599627370495)) < base.Ui64(v141) {
								v145 = int64(0)
							} else {
								v145 = v141
							}
							v218 = v145
							v225 = base.I64_extend_i32_u(v144) + base.I64_extend_i32_u(v117-int32(15360))
						} else {
							if v92|v112 == int64(0) {
								if base.Ui32(int32(17406)) < base.Ui32(v117) {
									v218 = int64(0)
									v225 = int64(2047)
								} else {
									v168 = base.B2i32(v116 == int64(0))
									if v116 == int64(0) {
										v169 = int32(15360)
									} else {
										v169 = int32(15361)
									}
									v170 = v169 - v117
									if int32(112) < v170 {
										v173 = int64(0)
										v218 = v173
										v225 = v173
									} else {
										if v116 == int64(0) {
											v179 = v112
										} else {
											v179 = v112 | int64(281474976710656)
										}
										F___ashlti3(m, v109+int32(16), v92, v179, int32(128)-v170)
										mBase = m.M
										F___lshrti3(m, v109, v92, v179, v170)
										mBase = m.M
										v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
										v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
										v190 = v184<<(uint(int64(4))%64) | int64(base.Ui64(v187)>>(uint(int64(60))%64))
										v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
										v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
										v201 = base.I64_extend_i32_u(base.B2i32(v117 != v169)&base.B2i32(v192|v193 != int64(0))) | v187&int64(1152921504606846975)
										if base.Ui64(int64(576460752303423489)) <= base.Ui64(v201) {
											v211 = v190 + int64(1)
										} else {
											if v201 != int64(576460752303423488) {
												v211 = v190
											} else {
												v211 = v190&int64(1) + v190
											}
										}
										v215 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v211))
										if base.Ui64(int64(4503599627370495)) < base.Ui64(v211) {
											v216 = v211 ^ int64(4503599627370496)
										} else {
											v216 = v211
										}
										v218 = v216
										v225 = base.I64_extend_i32_u(v215)
									}
								}
							} else {
								if v116 != int64(32767) {
									if base.Ui32(int32(17406)) < base.Ui32(v117) {
										v218 = int64(0)
										v225 = int64(2047)
									} else {
										v168 = base.B2i32(v116 == int64(0))
										if v116 == int64(0) {
											v169 = int32(15360)
										} else {
											v169 = int32(15361)
										}
										v170 = v169 - v117
										if int32(112) < v170 {
											v173 = int64(0)
											v218 = v173
											v225 = v173
										} else {
											if v116 == int64(0) {
												v179 = v112
											} else {
												v179 = v112 | int64(281474976710656)
											}
											F___ashlti3(m, v109+int32(16), v92, v179, int32(128)-v170)
											mBase = m.M
											F___lshrti3(m, v109, v92, v179, v170)
											mBase = m.M
											v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
											v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
											v190 = v184<<(uint(int64(4))%64) | int64(base.Ui64(v187)>>(uint(int64(60))%64))
											v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
											v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
											v201 = base.I64_extend_i32_u(base.B2i32(v117 != v169)&base.B2i32(v192|v193 != int64(0))) | v187&int64(1152921504606846975)
											if base.Ui64(int64(576460752303423489)) <= base.Ui64(v201) {
												v211 = v190 + int64(1)
											} else {
												if v201 != int64(576460752303423488) {
													v211 = v190
												} else {
													v211 = v190&int64(1) + v190
												}
											}
											v215 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v211))
											if base.Ui64(int64(4503599627370495)) < base.Ui64(v211) {
												v216 = v211 ^ int64(4503599627370496)
											} else {
												v216 = v211
											}
											v218 = v216
											v225 = base.I64_extend_i32_u(v215)
										}
									}
								} else {
									v218 = v112<<(uint(int64(4))%64) | int64(base.Ui64(v92)>>(uint(int64(60))%64)) | int64(2251799813685248)
									v225 = int64(2047)
								}
							}
						}
						m.G0 = v109 + int32(32)
						v235 = base.F64_reinterpret_i64(v91&int64(-9223372036854775807-1) | v225<<(uint(int64(52))%64) | v218)
						m.G0 = v58 + int32(160)
						v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						if v239 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
							v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if v243 == l1 {
								v257 = v235
							} else {
								v251 = float64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v257 = v251
							}
						} else {
							v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if l1 != v246 {
								v251 = float64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v257 = v251
							} else {
								if v239 != int32(68) {
									v257 = v235
								} else {
									v251 = v235
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v257 = v251
								}
							}
						}
						m.G0 = v14 + int32(16)
						return v257
					}
				} else {
					v34 = F___newlocale(m, int32(8796641))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v36 = int32(m.ExcTag)
						v37 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						F___cxa_guard_abort(m, int32(27464524))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
						} else {
							{
								m.ExcTag = uint32(v36)
								m.ExcVals[0] = uint64(v37)
								m.ExcPending = 1
							}
						}
						return float64(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v34
						F___cxa_guard_release(m, int32(27464524))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return float64(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
							v55 = v14 + int32(12)
							v56 = m.G0
							v58 = v56 - int32(160)
							m.G0 = v58
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
							v65 = v58 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
							v87 = int32(1)
							F___floatscan(m, v58, v58+int32(24), v87, v87)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return float64(0)
							} else {
								v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
								v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
								if v55 != 0 {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l0 + (v94 - v95))
								} else {
								}
								v107 = m.G0
								v109 = v107 - int32(32)
								m.G0 = v109
								v112 = v91 & int64(281474976710655)
								v116 = int64(base.Ui64(v91)>>(uint(int64(48))%64)) & int64(32767)
								v117 = base.I32_wrap_i64(v116)
								if base.Ui32(v117-int32(15361)) <= base.Ui32(int32(2045)) {
									v126 = v112<<(uint(int64(4))%64) | int64(base.Ui64(v92)>>(uint(int64(60))%64))
									v131 = v92 & int64(1152921504606846975)
									if base.Ui64(int64(576460752303423489)) <= base.Ui64(v131) {
										v141 = v126 + int64(1)
									} else {
										if v131 != int64(576460752303423488) {
											v141 = v126
										} else {
											v141 = v126&int64(1) + v126
										}
									}
									v144 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v141))
									if base.Ui64(int64(4503599627370495)) < base.Ui64(v141) {
										v145 = int64(0)
									} else {
										v145 = v141
									}
									v218 = v145
									v225 = base.I64_extend_i32_u(v144) + base.I64_extend_i32_u(v117-int32(15360))
								} else {
									if v92|v112 == int64(0) {
										if base.Ui32(int32(17406)) < base.Ui32(v117) {
											v218 = int64(0)
											v225 = int64(2047)
										} else {
											v168 = base.B2i32(v116 == int64(0))
											if v116 == int64(0) {
												v169 = int32(15360)
											} else {
												v169 = int32(15361)
											}
											v170 = v169 - v117
											if int32(112) < v170 {
												v173 = int64(0)
												v218 = v173
												v225 = v173
											} else {
												if v116 == int64(0) {
													v179 = v112
												} else {
													v179 = v112 | int64(281474976710656)
												}
												F___ashlti3(m, v109+int32(16), v92, v179, int32(128)-v170)
												mBase = m.M
												F___lshrti3(m, v109, v92, v179, v170)
												mBase = m.M
												v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
												v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
												v190 = v184<<(uint(int64(4))%64) | int64(base.Ui64(v187)>>(uint(int64(60))%64))
												v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
												v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
												v201 = base.I64_extend_i32_u(base.B2i32(v117 != v169)&base.B2i32(v192|v193 != int64(0))) | v187&int64(1152921504606846975)
												if base.Ui64(int64(576460752303423489)) <= base.Ui64(v201) {
													v211 = v190 + int64(1)
												} else {
													if v201 != int64(576460752303423488) {
														v211 = v190
													} else {
														v211 = v190&int64(1) + v190
													}
												}
												v215 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v211))
												if base.Ui64(int64(4503599627370495)) < base.Ui64(v211) {
													v216 = v211 ^ int64(4503599627370496)
												} else {
													v216 = v211
												}
												v218 = v216
												v225 = base.I64_extend_i32_u(v215)
											}
										}
									} else {
										if v116 != int64(32767) {
											if base.Ui32(int32(17406)) < base.Ui32(v117) {
												v218 = int64(0)
												v225 = int64(2047)
											} else {
												v168 = base.B2i32(v116 == int64(0))
												if v116 == int64(0) {
													v169 = int32(15360)
												} else {
													v169 = int32(15361)
												}
												v170 = v169 - v117
												if int32(112) < v170 {
													v173 = int64(0)
													v218 = v173
													v225 = v173
												} else {
													if v116 == int64(0) {
														v179 = v112
													} else {
														v179 = v112 | int64(281474976710656)
													}
													F___ashlti3(m, v109+int32(16), v92, v179, int32(128)-v170)
													mBase = m.M
													F___lshrti3(m, v109, v92, v179, v170)
													mBase = m.M
													v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
													v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
													v190 = v184<<(uint(int64(4))%64) | int64(base.Ui64(v187)>>(uint(int64(60))%64))
													v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
													v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
													v201 = base.I64_extend_i32_u(base.B2i32(v117 != v169)&base.B2i32(v192|v193 != int64(0))) | v187&int64(1152921504606846975)
													if base.Ui64(int64(576460752303423489)) <= base.Ui64(v201) {
														v211 = v190 + int64(1)
													} else {
														if v201 != int64(576460752303423488) {
															v211 = v190
														} else {
															v211 = v190&int64(1) + v190
														}
													}
													v215 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v211))
													if base.Ui64(int64(4503599627370495)) < base.Ui64(v211) {
														v216 = v211 ^ int64(4503599627370496)
													} else {
														v216 = v211
													}
													v218 = v216
													v225 = base.I64_extend_i32_u(v215)
												}
											}
										} else {
											v218 = v112<<(uint(int64(4))%64) | int64(base.Ui64(v92)>>(uint(int64(60))%64)) | int64(2251799813685248)
											v225 = int64(2047)
										}
									}
								}
								m.G0 = v109 + int32(32)
								v235 = base.F64_reinterpret_i64(v91&int64(-9223372036854775807-1) | v225<<(uint(int64(52))%64) | v218)
								m.G0 = v58 + int32(160)
								v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								if v239 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
									v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v243 == l1 {
										v257 = v235
									} else {
										v251 = float64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v257 = v251
									}
								} else {
									v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if l1 != v246 {
										v251 = float64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v257 = v251
									} else {
										if v239 != int32(68) {
											v257 = v235
										} else {
											v251 = v235
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v257 = v251
										}
									}
								}
								m.G0 = v14 + int32(16)
								return v257
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
		v257 = float64(0)
		m.G0 = v14 + int32(16)
		return v257
	}
}
func F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v183 int64
	_ = v183
	var v188 int64
	_ = v188
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v201 int64
	_ = v201
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v210 int32
	_ = v210
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v247 float32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v263 float32
	_ = v263
	var v269 float32
	_ = v269
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l0 != l1 {
		v17 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v19
		v23 = base.AtomicLoad32_8u(m, int32(27464524), v19)
		if v23&int32(1) != 0 {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
			v55 = v14 + int32(12)
			v56 = m.G0
			v58 = v56 - int32(160)
			m.G0 = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
			v65 = v58 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
			F___floatscan(m, v58, v58+int32(24), int32(0), int32(1))
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				return float32(0)
			} else {
				v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
				v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
				if v55 != 0 {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l0 + (v94 - v95))
				} else {
				}
				v107 = m.G0
				v109 = v107 - int32(32)
				m.G0 = v109
				v112 = v91 & int64(281474976710655)
				v116 = int64(base.Ui64(v91)>>(uint(int64(48))%64)) & int64(32767)
				v117 = base.I32_wrap_i64(v116)
				if base.Ui32(v117-int32(16257)) <= base.Ui32(int32(253)) {
					v124 = base.I32_wrap_i64(int64(base.Ui64(v112) >> (uint(int64(25)) % 64)))
					v128 = v91 & int64(33554431)
					v129 = int64(16777216)
					if v128 == v129 {
						v133 = base.B2i32(v92 == int64(0))
					} else {
						v133 = base.B2i32(base.Ui64(v128) < base.Ui64(v129))
					}
					if v133 == int32(0) {
						v146 = v124 + int32(1)
					} else {
						if v92|(v128^int64(16777216)) != int64(0) {
							v146 = v124
						} else {
							v146 = v124&int32(1) + v124
						}
					}
					v149 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v146))
					if base.Ui32(int32(8388607)) < base.Ui32(v146) {
						v150 = int32(0)
					} else {
						v150 = v146
					}
					if base.Ui32(int32(8388607)) < base.Ui32(v146) {
						v153 = int32(-16255)
					} else {
						v153 = int32(-16256)
					}
					v230 = v150
					v232 = v153 + v117
				} else {
					if v92|v112 == int64(0) {
						if base.Ui32(int32(16510)) < base.Ui32(v117) {
							v230 = int32(0)
							v232 = int32(255)
						} else {
							v172 = base.B2i32(v116 == int64(0))
							if v116 == int64(0) {
								v173 = int32(16256)
							} else {
								v173 = int32(16257)
							}
							v174 = v173 - v117
							if int32(112) < v174 {
								v177 = int32(0)
								v230 = v177
								v232 = v177
							} else {
								if v116 == int64(0) {
									v183 = v112
								} else {
									v183 = v112 | int64(281474976710656)
								}
								F___ashlti3(m, v109+int32(16), v92, v183, int32(128)-v174)
								mBase = m.M
								F___lshrti3(m, v109, v92, v183, v174)
								mBase = m.M
								v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
								v191 = base.I32_wrap_i64(int64(base.Ui64(v188) >> (uint(int64(25)) % 64)))
								v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
								v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
								v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
								v197 = int64(0)
								v201 = v192 | base.I64_extend_i32_u(base.B2i32(v117 != v173)&base.B2i32(v194|v195 != v197))
								v205 = v188 & int64(33554431)
								v206 = int64(16777216)
								if v205 == v206 {
									v210 = base.B2i32(v201 == v197)
								} else {
									v210 = base.B2i32(base.Ui64(v205) < base.Ui64(v206))
								}
								if v210 == int32(0) {
									v223 = v191 + int32(1)
								} else {
									if v201|(v205^int64(16777216)) != int64(0) {
										v223 = v191
									} else {
										v223 = v191&int32(1) + v191
									}
								}
								v227 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v223))
								if base.Ui32(int32(8388607)) < base.Ui32(v223) {
									v228 = v223 ^ int32(8388608)
								} else {
									v228 = v223
								}
								v230 = v228
								v232 = v227
							}
						}
					} else {
						if v116 != int64(32767) {
							if base.Ui32(int32(16510)) < base.Ui32(v117) {
								v230 = int32(0)
								v232 = int32(255)
							} else {
								v172 = base.B2i32(v116 == int64(0))
								if v116 == int64(0) {
									v173 = int32(16256)
								} else {
									v173 = int32(16257)
								}
								v174 = v173 - v117
								if int32(112) < v174 {
									v177 = int32(0)
									v230 = v177
									v232 = v177
								} else {
									if v116 == int64(0) {
										v183 = v112
									} else {
										v183 = v112 | int64(281474976710656)
									}
									F___ashlti3(m, v109+int32(16), v92, v183, int32(128)-v174)
									mBase = m.M
									F___lshrti3(m, v109, v92, v183, v174)
									mBase = m.M
									v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
									v191 = base.I32_wrap_i64(int64(base.Ui64(v188) >> (uint(int64(25)) % 64)))
									v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
									v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
									v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
									v197 = int64(0)
									v201 = v192 | base.I64_extend_i32_u(base.B2i32(v117 != v173)&base.B2i32(v194|v195 != v197))
									v205 = v188 & int64(33554431)
									v206 = int64(16777216)
									if v205 == v206 {
										v210 = base.B2i32(v201 == v197)
									} else {
										v210 = base.B2i32(base.Ui64(v205) < base.Ui64(v206))
									}
									if v210 == int32(0) {
										v223 = v191 + int32(1)
									} else {
										if v201|(v205^int64(16777216)) != int64(0) {
											v223 = v191
										} else {
											v223 = v191&int32(1) + v191
										}
									}
									v227 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v223))
									if base.Ui32(int32(8388607)) < base.Ui32(v223) {
										v228 = v223 ^ int32(8388608)
									} else {
										v228 = v223
									}
									v230 = v228
									v232 = v227
								}
							}
						} else {
							v230 = base.I32_wrap_i64(int64(base.Ui64(v112)>>(uint(int64(25))%64))) | int32(4194304)
							v232 = int32(255)
						}
					}
				}
				m.G0 = v109 + int32(32)
				v247 = base.F32_reinterpret_i32(base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(int64(32))%64)))&int32(-2147483648) | v232<<(uint(int32(23))%32) | v230)
				m.G0 = v58 + int32(160)
				v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				if v251 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					if v255 == l1 {
						v269 = v247
					} else {
						v263 = float32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
						v269 = v263
					}
				} else {
					v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					if l1 != v258 {
						v263 = float32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
						v269 = v263
					} else {
						if v251 != int32(68) {
							v269 = v247
						} else {
							v263 = v247
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							v269 = v263
						}
					}
				}
				m.G0 = v14 + int32(16)
				return v269
			}
		} else {
			v27 = F___cxa_guard_acquire(m, int32(27464524))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return float32(0)
			} else {
				if v27 == int32(0) {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
					v55 = v14 + int32(12)
					v56 = m.G0
					v58 = v56 - int32(160)
					m.G0 = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
					v65 = v58 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
					F___floatscan(m, v58, v58+int32(24), int32(0), int32(1))
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return float32(0)
					} else {
						v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
						v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
						if v55 != 0 {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l0 + (v94 - v95))
						} else {
						}
						v107 = m.G0
						v109 = v107 - int32(32)
						m.G0 = v109
						v112 = v91 & int64(281474976710655)
						v116 = int64(base.Ui64(v91)>>(uint(int64(48))%64)) & int64(32767)
						v117 = base.I32_wrap_i64(v116)
						if base.Ui32(v117-int32(16257)) <= base.Ui32(int32(253)) {
							v124 = base.I32_wrap_i64(int64(base.Ui64(v112) >> (uint(int64(25)) % 64)))
							v128 = v91 & int64(33554431)
							v129 = int64(16777216)
							if v128 == v129 {
								v133 = base.B2i32(v92 == int64(0))
							} else {
								v133 = base.B2i32(base.Ui64(v128) < base.Ui64(v129))
							}
							if v133 == int32(0) {
								v146 = v124 + int32(1)
							} else {
								if v92|(v128^int64(16777216)) != int64(0) {
									v146 = v124
								} else {
									v146 = v124&int32(1) + v124
								}
							}
							v149 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v146))
							if base.Ui32(int32(8388607)) < base.Ui32(v146) {
								v150 = int32(0)
							} else {
								v150 = v146
							}
							if base.Ui32(int32(8388607)) < base.Ui32(v146) {
								v153 = int32(-16255)
							} else {
								v153 = int32(-16256)
							}
							v230 = v150
							v232 = v153 + v117
						} else {
							if v92|v112 == int64(0) {
								if base.Ui32(int32(16510)) < base.Ui32(v117) {
									v230 = int32(0)
									v232 = int32(255)
								} else {
									v172 = base.B2i32(v116 == int64(0))
									if v116 == int64(0) {
										v173 = int32(16256)
									} else {
										v173 = int32(16257)
									}
									v174 = v173 - v117
									if int32(112) < v174 {
										v177 = int32(0)
										v230 = v177
										v232 = v177
									} else {
										if v116 == int64(0) {
											v183 = v112
										} else {
											v183 = v112 | int64(281474976710656)
										}
										F___ashlti3(m, v109+int32(16), v92, v183, int32(128)-v174)
										mBase = m.M
										F___lshrti3(m, v109, v92, v183, v174)
										mBase = m.M
										v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
										v191 = base.I32_wrap_i64(int64(base.Ui64(v188) >> (uint(int64(25)) % 64)))
										v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
										v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
										v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
										v197 = int64(0)
										v201 = v192 | base.I64_extend_i32_u(base.B2i32(v117 != v173)&base.B2i32(v194|v195 != v197))
										v205 = v188 & int64(33554431)
										v206 = int64(16777216)
										if v205 == v206 {
											v210 = base.B2i32(v201 == v197)
										} else {
											v210 = base.B2i32(base.Ui64(v205) < base.Ui64(v206))
										}
										if v210 == int32(0) {
											v223 = v191 + int32(1)
										} else {
											if v201|(v205^int64(16777216)) != int64(0) {
												v223 = v191
											} else {
												v223 = v191&int32(1) + v191
											}
										}
										v227 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v223))
										if base.Ui32(int32(8388607)) < base.Ui32(v223) {
											v228 = v223 ^ int32(8388608)
										} else {
											v228 = v223
										}
										v230 = v228
										v232 = v227
									}
								}
							} else {
								if v116 != int64(32767) {
									if base.Ui32(int32(16510)) < base.Ui32(v117) {
										v230 = int32(0)
										v232 = int32(255)
									} else {
										v172 = base.B2i32(v116 == int64(0))
										if v116 == int64(0) {
											v173 = int32(16256)
										} else {
											v173 = int32(16257)
										}
										v174 = v173 - v117
										if int32(112) < v174 {
											v177 = int32(0)
											v230 = v177
											v232 = v177
										} else {
											if v116 == int64(0) {
												v183 = v112
											} else {
												v183 = v112 | int64(281474976710656)
											}
											F___ashlti3(m, v109+int32(16), v92, v183, int32(128)-v174)
											mBase = m.M
											F___lshrti3(m, v109, v92, v183, v174)
											mBase = m.M
											v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
											v191 = base.I32_wrap_i64(int64(base.Ui64(v188) >> (uint(int64(25)) % 64)))
											v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
											v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
											v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
											v197 = int64(0)
											v201 = v192 | base.I64_extend_i32_u(base.B2i32(v117 != v173)&base.B2i32(v194|v195 != v197))
											v205 = v188 & int64(33554431)
											v206 = int64(16777216)
											if v205 == v206 {
												v210 = base.B2i32(v201 == v197)
											} else {
												v210 = base.B2i32(base.Ui64(v205) < base.Ui64(v206))
											}
											if v210 == int32(0) {
												v223 = v191 + int32(1)
											} else {
												if v201|(v205^int64(16777216)) != int64(0) {
													v223 = v191
												} else {
													v223 = v191&int32(1) + v191
												}
											}
											v227 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v223))
											if base.Ui32(int32(8388607)) < base.Ui32(v223) {
												v228 = v223 ^ int32(8388608)
											} else {
												v228 = v223
											}
											v230 = v228
											v232 = v227
										}
									}
								} else {
									v230 = base.I32_wrap_i64(int64(base.Ui64(v112)>>(uint(int64(25))%64))) | int32(4194304)
									v232 = int32(255)
								}
							}
						}
						m.G0 = v109 + int32(32)
						v247 = base.F32_reinterpret_i32(base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(int64(32))%64)))&int32(-2147483648) | v232<<(uint(int32(23))%32) | v230)
						m.G0 = v58 + int32(160)
						v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						if v251 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if v255 == l1 {
								v269 = v247
							} else {
								v263 = float32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v269 = v263
							}
						} else {
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if l1 != v258 {
								v263 = float32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v269 = v263
							} else {
								if v251 != int32(68) {
									v269 = v247
								} else {
									v263 = v247
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v269 = v263
								}
							}
						}
						m.G0 = v14 + int32(16)
						return v269
					}
				} else {
					v34 = F___newlocale(m, int32(8796641))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v36 = int32(m.ExcTag)
						v37 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						F___cxa_guard_abort(m, int32(27464524))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
						} else {
							{
								m.ExcTag = uint32(v36)
								m.ExcVals[0] = uint64(v37)
								m.ExcPending = 1
							}
						}
						return float32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v34
						F___cxa_guard_release(m, int32(27464524))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return float32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
							v55 = v14 + int32(12)
							v56 = m.G0
							v58 = v56 - int32(160)
							m.G0 = v58
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
							v65 = v58 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
							F___floatscan(m, v58, v58+int32(24), int32(0), int32(1))
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return float32(0)
							} else {
								v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
								v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
								if v55 != 0 {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l0 + (v94 - v95))
								} else {
								}
								v107 = m.G0
								v109 = v107 - int32(32)
								m.G0 = v109
								v112 = v91 & int64(281474976710655)
								v116 = int64(base.Ui64(v91)>>(uint(int64(48))%64)) & int64(32767)
								v117 = base.I32_wrap_i64(v116)
								if base.Ui32(v117-int32(16257)) <= base.Ui32(int32(253)) {
									v124 = base.I32_wrap_i64(int64(base.Ui64(v112) >> (uint(int64(25)) % 64)))
									v128 = v91 & int64(33554431)
									v129 = int64(16777216)
									if v128 == v129 {
										v133 = base.B2i32(v92 == int64(0))
									} else {
										v133 = base.B2i32(base.Ui64(v128) < base.Ui64(v129))
									}
									if v133 == int32(0) {
										v146 = v124 + int32(1)
									} else {
										if v92|(v128^int64(16777216)) != int64(0) {
											v146 = v124
										} else {
											v146 = v124&int32(1) + v124
										}
									}
									v149 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v146))
									if base.Ui32(int32(8388607)) < base.Ui32(v146) {
										v150 = int32(0)
									} else {
										v150 = v146
									}
									if base.Ui32(int32(8388607)) < base.Ui32(v146) {
										v153 = int32(-16255)
									} else {
										v153 = int32(-16256)
									}
									v230 = v150
									v232 = v153 + v117
								} else {
									if v92|v112 == int64(0) {
										if base.Ui32(int32(16510)) < base.Ui32(v117) {
											v230 = int32(0)
											v232 = int32(255)
										} else {
											v172 = base.B2i32(v116 == int64(0))
											if v116 == int64(0) {
												v173 = int32(16256)
											} else {
												v173 = int32(16257)
											}
											v174 = v173 - v117
											if int32(112) < v174 {
												v177 = int32(0)
												v230 = v177
												v232 = v177
											} else {
												if v116 == int64(0) {
													v183 = v112
												} else {
													v183 = v112 | int64(281474976710656)
												}
												F___ashlti3(m, v109+int32(16), v92, v183, int32(128)-v174)
												mBase = m.M
												F___lshrti3(m, v109, v92, v183, v174)
												mBase = m.M
												v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
												v191 = base.I32_wrap_i64(int64(base.Ui64(v188) >> (uint(int64(25)) % 64)))
												v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
												v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
												v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
												v197 = int64(0)
												v201 = v192 | base.I64_extend_i32_u(base.B2i32(v117 != v173)&base.B2i32(v194|v195 != v197))
												v205 = v188 & int64(33554431)
												v206 = int64(16777216)
												if v205 == v206 {
													v210 = base.B2i32(v201 == v197)
												} else {
													v210 = base.B2i32(base.Ui64(v205) < base.Ui64(v206))
												}
												if v210 == int32(0) {
													v223 = v191 + int32(1)
												} else {
													if v201|(v205^int64(16777216)) != int64(0) {
														v223 = v191
													} else {
														v223 = v191&int32(1) + v191
													}
												}
												v227 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v223))
												if base.Ui32(int32(8388607)) < base.Ui32(v223) {
													v228 = v223 ^ int32(8388608)
												} else {
													v228 = v223
												}
												v230 = v228
												v232 = v227
											}
										}
									} else {
										if v116 != int64(32767) {
											if base.Ui32(int32(16510)) < base.Ui32(v117) {
												v230 = int32(0)
												v232 = int32(255)
											} else {
												v172 = base.B2i32(v116 == int64(0))
												if v116 == int64(0) {
													v173 = int32(16256)
												} else {
													v173 = int32(16257)
												}
												v174 = v173 - v117
												if int32(112) < v174 {
													v177 = int32(0)
													v230 = v177
													v232 = v177
												} else {
													if v116 == int64(0) {
														v183 = v112
													} else {
														v183 = v112 | int64(281474976710656)
													}
													F___ashlti3(m, v109+int32(16), v92, v183, int32(128)-v174)
													mBase = m.M
													F___lshrti3(m, v109, v92, v183, v174)
													mBase = m.M
													v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 8)))
													v191 = base.I32_wrap_i64(int64(base.Ui64(v188) >> (uint(int64(25)) % 64)))
													v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
													v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
													v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 8)))
													v197 = int64(0)
													v201 = v192 | base.I64_extend_i32_u(base.B2i32(v117 != v173)&base.B2i32(v194|v195 != v197))
													v205 = v188 & int64(33554431)
													v206 = int64(16777216)
													if v205 == v206 {
														v210 = base.B2i32(v201 == v197)
													} else {
														v210 = base.B2i32(base.Ui64(v205) < base.Ui64(v206))
													}
													if v210 == int32(0) {
														v223 = v191 + int32(1)
													} else {
														if v201|(v205^int64(16777216)) != int64(0) {
															v223 = v191
														} else {
															v223 = v191&int32(1) + v191
														}
													}
													v227 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v223))
													if base.Ui32(int32(8388607)) < base.Ui32(v223) {
														v228 = v223 ^ int32(8388608)
													} else {
														v228 = v223
													}
													v230 = v228
													v232 = v227
												}
											}
										} else {
											v230 = base.I32_wrap_i64(int64(base.Ui64(v112)>>(uint(int64(25))%64))) | int32(4194304)
											v232 = int32(255)
										}
									}
								}
								m.G0 = v109 + int32(32)
								v247 = base.F32_reinterpret_i32(base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(int64(32))%64)))&int32(-2147483648) | v232<<(uint(int32(23))%32) | v230)
								m.G0 = v58 + int32(160)
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								if v251 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v255 == l1 {
										v269 = v247
									} else {
										v263 = float32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v269 = v263
									}
								} else {
									v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if l1 != v258 {
										v263 = float32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v269 = v263
									} else {
										if v251 != int32(68) {
											v269 = v247
										} else {
											v263 = v247
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v269 = v263
										}
									}
								}
								m.G0 = v14 + int32(16)
								return v269
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
		v269 = float32(0)
		m.G0 = v14 + int32(16)
		return v269
	}
}
func F__ZNSt3__215__time_get_tempIwED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503388)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.B2i32(v6 != int32(0))&base.B2i32(v6 != int32(8962632))&base.B2i32(v6 != int32(8962656))&base.B2i32(v6 != int32(27464304))&base.B2i32(v6 != int32(27464328)) != 0 {
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v28 == int32(0) {
		} else {
			v32 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
