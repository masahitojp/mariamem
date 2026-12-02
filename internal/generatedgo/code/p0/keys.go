package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SetKeysSide(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v99 int32
	_ = v99
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v137 int32
	_ = v137
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int64
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v209 int32
	_ = v209
	v3 = int32(0)
	v12 = l0 + int32(516)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v13 == v3 {
		v23 = v12
		v25 = int32(1)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		if v19 != 0 {
			v20 = v13 + int32(56)
		} else {
			v20 = v12
		}
		v23 = v20
		v25 = base.B2i32(v19 == int32(0))
	}
	v26 = int32(-173)
	switch l1 - int32(1) {
	case 0:
		v38 = v3
		v39 = l0 + int32(192)
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))))
		if v40 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v209 = v71
				} else {
					if v23 == v12 {
						v209 = v26
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
						if v39 != 0 {
							v82 = base.B2i32(v78 == int32(1))
						} else {
							v82 = int32(0)
						}
						if v82 == int32(0) {
							if v78 != 0 {
								v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
								v127 = int32(724)
								v128 = int32(160)
								v129 = int32(676)
								v130 = int32(208)
							} else {
								if v38 == int32(0) {
									v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
									v127 = int32(724)
									v128 = int32(160)
									v129 = int32(676)
									v130 = int32(208)
								} else {
									v87 = int32(48)
									v91 = int32(32)
									v95 = int32(16)
									v99 = int32(0)
									v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
									v127 = int32(708)
									v128 = int32(128)
									v129 = int32(644)
									v130 = int32(192)
								}
							}
						} else {
							v87 = int32(48)
							v91 = int32(32)
							v95 = int32(16)
							v99 = int32(0)
							v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
							v127 = int32(708)
							v128 = int32(128)
							v129 = int32(644)
							v130 = int32(192)
						}
						v131 = l0 + v129
						v132 = v23 + v128
						v133 = int32(16)
						v137 = int32(0)
						v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
						if v39 == v137 {
						} else {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
							v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
							if v153 != int32(2) {
							} else {
								v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
								if v74&int32(768) == int32(256) {
									v164 = int32(192)
								} else {
									v164 = int32(208)
								}
								v165 = v23 + v164
								v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
							}
						}
						if v38 == int32(0) {
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
							v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
							if v177 != int32(2) {
							} else {
								if v74&int32(768) != 0 {
									v184 = int32(208)
								} else {
									v184 = int32(192)
								}
								v185 = v23 + v184
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
								v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
							}
						}
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
						if base.Ui32(int32(3)) < base.Ui32(v192) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
						}
						v209 = v71
					}
				}
				return v209
			}
		} else {
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
			if v41 != int32(9) {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v209 = v71
					} else {
						if v23 == v12 {
							v209 = v26
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
							if v39 != 0 {
								v82 = base.B2i32(v78 == int32(1))
							} else {
								v82 = int32(0)
							}
							if v82 == int32(0) {
								if v78 != 0 {
									v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
									v127 = int32(724)
									v128 = int32(160)
									v129 = int32(676)
									v130 = int32(208)
								} else {
									if v38 == int32(0) {
										v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
										v127 = int32(724)
										v128 = int32(160)
										v129 = int32(676)
										v130 = int32(208)
									} else {
										v87 = int32(48)
										v91 = int32(32)
										v95 = int32(16)
										v99 = int32(0)
										v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
										v127 = int32(708)
										v128 = int32(128)
										v129 = int32(644)
										v130 = int32(192)
									}
								}
							} else {
								v87 = int32(48)
								v91 = int32(32)
								v95 = int32(16)
								v99 = int32(0)
								v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
								v127 = int32(708)
								v128 = int32(128)
								v129 = int32(644)
								v130 = int32(192)
							}
							v131 = l0 + v129
							v132 = v23 + v128
							v133 = int32(16)
							v137 = int32(0)
							v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
							if v39 == v137 {
							} else {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
								if v153 != int32(2) {
								} else {
									v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
									if v74&int32(768) == int32(256) {
										v164 = int32(192)
									} else {
										v164 = int32(208)
									}
									v165 = v23 + v164
									v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
								}
							}
							if v38 == int32(0) {
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
								v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
								if v177 != int32(2) {
								} else {
									if v74&int32(768) != 0 {
										v184 = int32(208)
									} else {
										v184 = int32(192)
									}
									v185 = v23 + v184
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
									v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
								}
							}
							v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
							if base.Ui32(int32(3)) < base.Ui32(v192) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
							}
							v209 = v71
						}
					}
					return v209
				}
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
				if v44 != 0 {
					v54 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v54)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v25 != 0 {
							v209 = v71
						} else {
							if v23 == v12 {
								v209 = v26
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
								if v39 != 0 {
									v82 = base.B2i32(v78 == int32(1))
								} else {
									v82 = int32(0)
								}
								if v82 == int32(0) {
									if v78 != 0 {
										v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
										v127 = int32(724)
										v128 = int32(160)
										v129 = int32(676)
										v130 = int32(208)
									} else {
										if v38 == int32(0) {
											v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
											v127 = int32(724)
											v128 = int32(160)
											v129 = int32(676)
											v130 = int32(208)
										} else {
											v87 = int32(48)
											v91 = int32(32)
											v95 = int32(16)
											v99 = int32(0)
											v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
											v127 = int32(708)
											v128 = int32(128)
											v129 = int32(644)
											v130 = int32(192)
										}
									}
								} else {
									v87 = int32(48)
									v91 = int32(32)
									v95 = int32(16)
									v99 = int32(0)
									v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
									v127 = int32(708)
									v128 = int32(128)
									v129 = int32(644)
									v130 = int32(192)
								}
								v131 = l0 + v129
								v132 = v23 + v128
								v133 = int32(16)
								v137 = int32(0)
								v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
								if v39 == v137 {
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
									v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
									if v153 != int32(2) {
									} else {
										v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
										if v74&int32(768) == int32(256) {
											v164 = int32(192)
										} else {
											v164 = int32(208)
										}
										v165 = v23 + v164
										v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
									}
								}
								if v38 == int32(0) {
								} else {
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
									v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
									if v177 != int32(2) {
									} else {
										if v74&int32(768) != 0 {
											v184 = int32(208)
										} else {
											v184 = int32(192)
										}
										v185 = v23 + v184
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
										v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
									}
								}
								v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
								if base.Ui32(int32(3)) < base.Ui32(v192) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
								}
								v209 = v71
							}
						}
						return v209
					}
				} else {
					v46 = F_wolfSSL_Malloc(m, int32(80))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = v46
						if v46 != 0 {
							v54 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v54)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								if v25 != 0 {
									v209 = v71
								} else {
									if v23 == v12 {
										v209 = v26
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
										if v39 != 0 {
											v82 = base.B2i32(v78 == int32(1))
										} else {
											v82 = int32(0)
										}
										if v82 == int32(0) {
											if v78 != 0 {
												v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
												v127 = int32(724)
												v128 = int32(160)
												v129 = int32(676)
												v130 = int32(208)
											} else {
												if v38 == int32(0) {
													v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
													v127 = int32(724)
													v128 = int32(160)
													v129 = int32(676)
													v130 = int32(208)
												} else {
													v87 = int32(48)
													v91 = int32(32)
													v95 = int32(16)
													v99 = int32(0)
													v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
													v127 = int32(708)
													v128 = int32(128)
													v129 = int32(644)
													v130 = int32(192)
												}
											}
										} else {
											v87 = int32(48)
											v91 = int32(32)
											v95 = int32(16)
											v99 = int32(0)
											v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
											v127 = int32(708)
											v128 = int32(128)
											v129 = int32(644)
											v130 = int32(192)
										}
										v131 = l0 + v129
										v132 = v23 + v128
										v133 = int32(16)
										v137 = int32(0)
										v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
										if v39 == v137 {
										} else {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
											v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
											if v153 != int32(2) {
											} else {
												v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
												if v74&int32(768) == int32(256) {
													v164 = int32(192)
												} else {
													v164 = int32(208)
												}
												v165 = v23 + v164
												v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
												v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
											}
										}
										if v38 == int32(0) {
										} else {
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
											v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
											if v177 != int32(2) {
											} else {
												if v74&int32(768) != 0 {
													v184 = int32(208)
												} else {
													v184 = int32(192)
												}
												v185 = v23 + v184
												v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
												v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
											}
										}
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
										if base.Ui32(int32(3)) < base.Ui32(v192) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
										}
										v209 = v71
									}
								}
								return v209
							}
						} else {
							return int32(-125)
						}
					}
				}
			}
		}
	case 1:
		v38 = l0 + int32(216)
		v39 = int32(0)
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))))
		if v40 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v209 = v71
				} else {
					if v23 == v12 {
						v209 = v26
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
						if v39 != 0 {
							v82 = base.B2i32(v78 == int32(1))
						} else {
							v82 = int32(0)
						}
						if v82 == int32(0) {
							if v78 != 0 {
								v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
								v127 = int32(724)
								v128 = int32(160)
								v129 = int32(676)
								v130 = int32(208)
							} else {
								if v38 == int32(0) {
									v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
									v127 = int32(724)
									v128 = int32(160)
									v129 = int32(676)
									v130 = int32(208)
								} else {
									v87 = int32(48)
									v91 = int32(32)
									v95 = int32(16)
									v99 = int32(0)
									v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
									v127 = int32(708)
									v128 = int32(128)
									v129 = int32(644)
									v130 = int32(192)
								}
							}
						} else {
							v87 = int32(48)
							v91 = int32(32)
							v95 = int32(16)
							v99 = int32(0)
							v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
							v127 = int32(708)
							v128 = int32(128)
							v129 = int32(644)
							v130 = int32(192)
						}
						v131 = l0 + v129
						v132 = v23 + v128
						v133 = int32(16)
						v137 = int32(0)
						v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
						if v39 == v137 {
						} else {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
							v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
							if v153 != int32(2) {
							} else {
								v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
								if v74&int32(768) == int32(256) {
									v164 = int32(192)
								} else {
									v164 = int32(208)
								}
								v165 = v23 + v164
								v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
							}
						}
						if v38 == int32(0) {
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
							v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
							if v177 != int32(2) {
							} else {
								if v74&int32(768) != 0 {
									v184 = int32(208)
								} else {
									v184 = int32(192)
								}
								v185 = v23 + v184
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
								v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
							}
						}
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
						if base.Ui32(int32(3)) < base.Ui32(v192) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
						}
						v209 = v71
					}
				}
				return v209
			}
		} else {
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
			if v41 != int32(9) {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v209 = v71
					} else {
						if v23 == v12 {
							v209 = v26
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
							if v39 != 0 {
								v82 = base.B2i32(v78 == int32(1))
							} else {
								v82 = int32(0)
							}
							if v82 == int32(0) {
								if v78 != 0 {
									v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
									v127 = int32(724)
									v128 = int32(160)
									v129 = int32(676)
									v130 = int32(208)
								} else {
									if v38 == int32(0) {
										v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
										v127 = int32(724)
										v128 = int32(160)
										v129 = int32(676)
										v130 = int32(208)
									} else {
										v87 = int32(48)
										v91 = int32(32)
										v95 = int32(16)
										v99 = int32(0)
										v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
										v127 = int32(708)
										v128 = int32(128)
										v129 = int32(644)
										v130 = int32(192)
									}
								}
							} else {
								v87 = int32(48)
								v91 = int32(32)
								v95 = int32(16)
								v99 = int32(0)
								v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
								v127 = int32(708)
								v128 = int32(128)
								v129 = int32(644)
								v130 = int32(192)
							}
							v131 = l0 + v129
							v132 = v23 + v128
							v133 = int32(16)
							v137 = int32(0)
							v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
							if v39 == v137 {
							} else {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
								if v153 != int32(2) {
								} else {
									v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
									if v74&int32(768) == int32(256) {
										v164 = int32(192)
									} else {
										v164 = int32(208)
									}
									v165 = v23 + v164
									v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
								}
							}
							if v38 == int32(0) {
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
								v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
								if v177 != int32(2) {
								} else {
									if v74&int32(768) != 0 {
										v184 = int32(208)
									} else {
										v184 = int32(192)
									}
									v185 = v23 + v184
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
									v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
								}
							}
							v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
							if base.Ui32(int32(3)) < base.Ui32(v192) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
							}
							v209 = v71
						}
					}
					return v209
				}
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
				if v44 != 0 {
					v54 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v54)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v25 != 0 {
							v209 = v71
						} else {
							if v23 == v12 {
								v209 = v26
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
								if v39 != 0 {
									v82 = base.B2i32(v78 == int32(1))
								} else {
									v82 = int32(0)
								}
								if v82 == int32(0) {
									if v78 != 0 {
										v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
										v127 = int32(724)
										v128 = int32(160)
										v129 = int32(676)
										v130 = int32(208)
									} else {
										if v38 == int32(0) {
											v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
											v127 = int32(724)
											v128 = int32(160)
											v129 = int32(676)
											v130 = int32(208)
										} else {
											v87 = int32(48)
											v91 = int32(32)
											v95 = int32(16)
											v99 = int32(0)
											v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
											v127 = int32(708)
											v128 = int32(128)
											v129 = int32(644)
											v130 = int32(192)
										}
									}
								} else {
									v87 = int32(48)
									v91 = int32(32)
									v95 = int32(16)
									v99 = int32(0)
									v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
									v127 = int32(708)
									v128 = int32(128)
									v129 = int32(644)
									v130 = int32(192)
								}
								v131 = l0 + v129
								v132 = v23 + v128
								v133 = int32(16)
								v137 = int32(0)
								v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
								if v39 == v137 {
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
									v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
									if v153 != int32(2) {
									} else {
										v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
										if v74&int32(768) == int32(256) {
											v164 = int32(192)
										} else {
											v164 = int32(208)
										}
										v165 = v23 + v164
										v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
									}
								}
								if v38 == int32(0) {
								} else {
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
									v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
									if v177 != int32(2) {
									} else {
										if v74&int32(768) != 0 {
											v184 = int32(208)
										} else {
											v184 = int32(192)
										}
										v185 = v23 + v184
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
										v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
									}
								}
								v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
								if base.Ui32(int32(3)) < base.Ui32(v192) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
								}
								v209 = v71
							}
						}
						return v209
					}
				} else {
					v46 = F_wolfSSL_Malloc(m, int32(80))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = v46
						if v46 != 0 {
							v54 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v54)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								if v25 != 0 {
									v209 = v71
								} else {
									if v23 == v12 {
										v209 = v26
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
										if v39 != 0 {
											v82 = base.B2i32(v78 == int32(1))
										} else {
											v82 = int32(0)
										}
										if v82 == int32(0) {
											if v78 != 0 {
												v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
												v127 = int32(724)
												v128 = int32(160)
												v129 = int32(676)
												v130 = int32(208)
											} else {
												if v38 == int32(0) {
													v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
													v127 = int32(724)
													v128 = int32(160)
													v129 = int32(676)
													v130 = int32(208)
												} else {
													v87 = int32(48)
													v91 = int32(32)
													v95 = int32(16)
													v99 = int32(0)
													v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
													v127 = int32(708)
													v128 = int32(128)
													v129 = int32(644)
													v130 = int32(192)
												}
											}
										} else {
											v87 = int32(48)
											v91 = int32(32)
											v95 = int32(16)
											v99 = int32(0)
											v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
											v127 = int32(708)
											v128 = int32(128)
											v129 = int32(644)
											v130 = int32(192)
										}
										v131 = l0 + v129
										v132 = v23 + v128
										v133 = int32(16)
										v137 = int32(0)
										v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
										if v39 == v137 {
										} else {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
											v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
											if v153 != int32(2) {
											} else {
												v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
												if v74&int32(768) == int32(256) {
													v164 = int32(192)
												} else {
													v164 = int32(208)
												}
												v165 = v23 + v164
												v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
												v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
											}
										}
										if v38 == int32(0) {
										} else {
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
											v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
											if v177 != int32(2) {
											} else {
												if v74&int32(768) != 0 {
													v184 = int32(208)
												} else {
													v184 = int32(192)
												}
												v185 = v23 + v184
												v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
												v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
											}
										}
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
										if base.Ui32(int32(3)) < base.Ui32(v192) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
										}
										v209 = v71
									}
								}
								return v209
							}
						} else {
							return int32(-125)
						}
					}
				}
			}
		}
	case 2:
		v38 = l0 + int32(216)
		v39 = l0 + int32(192)
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))))
		if v40 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v209 = v71
				} else {
					if v23 == v12 {
						v209 = v26
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
						if v39 != 0 {
							v82 = base.B2i32(v78 == int32(1))
						} else {
							v82 = int32(0)
						}
						if v82 == int32(0) {
							if v78 != 0 {
								v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
								v127 = int32(724)
								v128 = int32(160)
								v129 = int32(676)
								v130 = int32(208)
							} else {
								if v38 == int32(0) {
									v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
									v127 = int32(724)
									v128 = int32(160)
									v129 = int32(676)
									v130 = int32(208)
								} else {
									v87 = int32(48)
									v91 = int32(32)
									v95 = int32(16)
									v99 = int32(0)
									v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
									v127 = int32(708)
									v128 = int32(128)
									v129 = int32(644)
									v130 = int32(192)
								}
							}
						} else {
							v87 = int32(48)
							v91 = int32(32)
							v95 = int32(16)
							v99 = int32(0)
							v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
							v127 = int32(708)
							v128 = int32(128)
							v129 = int32(644)
							v130 = int32(192)
						}
						v131 = l0 + v129
						v132 = v23 + v128
						v133 = int32(16)
						v137 = int32(0)
						v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
						if v39 == v137 {
						} else {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
							v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
							if v153 != int32(2) {
							} else {
								v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
								if v74&int32(768) == int32(256) {
									v164 = int32(192)
								} else {
									v164 = int32(208)
								}
								v165 = v23 + v164
								v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
							}
						}
						if v38 == int32(0) {
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
							v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
							if v177 != int32(2) {
							} else {
								if v74&int32(768) != 0 {
									v184 = int32(208)
								} else {
									v184 = int32(192)
								}
								v185 = v23 + v184
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
								v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
							}
						}
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
						if base.Ui32(int32(3)) < base.Ui32(v192) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
						}
						v209 = v71
					}
				}
				return v209
			}
		} else {
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
			if v41 != int32(9) {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v209 = v71
					} else {
						if v23 == v12 {
							v209 = v26
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
							if v39 != 0 {
								v82 = base.B2i32(v78 == int32(1))
							} else {
								v82 = int32(0)
							}
							if v82 == int32(0) {
								if v78 != 0 {
									v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
									v127 = int32(724)
									v128 = int32(160)
									v129 = int32(676)
									v130 = int32(208)
								} else {
									if v38 == int32(0) {
										v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
										v127 = int32(724)
										v128 = int32(160)
										v129 = int32(676)
										v130 = int32(208)
									} else {
										v87 = int32(48)
										v91 = int32(32)
										v95 = int32(16)
										v99 = int32(0)
										v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
										v127 = int32(708)
										v128 = int32(128)
										v129 = int32(644)
										v130 = int32(192)
									}
								}
							} else {
								v87 = int32(48)
								v91 = int32(32)
								v95 = int32(16)
								v99 = int32(0)
								v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
								v127 = int32(708)
								v128 = int32(128)
								v129 = int32(644)
								v130 = int32(192)
							}
							v131 = l0 + v129
							v132 = v23 + v128
							v133 = int32(16)
							v137 = int32(0)
							v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
							if v39 == v137 {
							} else {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
								if v153 != int32(2) {
								} else {
									v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
									if v74&int32(768) == int32(256) {
										v164 = int32(192)
									} else {
										v164 = int32(208)
									}
									v165 = v23 + v164
									v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
								}
							}
							if v38 == int32(0) {
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
								v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
								if v177 != int32(2) {
								} else {
									if v74&int32(768) != 0 {
										v184 = int32(208)
									} else {
										v184 = int32(192)
									}
									v185 = v23 + v184
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
									v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
								}
							}
							v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
							if base.Ui32(int32(3)) < base.Ui32(v192) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
							}
							v209 = v71
						}
					}
					return v209
				}
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
				if v44 != 0 {
					v54 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v54)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v25 != 0 {
							v209 = v71
						} else {
							if v23 == v12 {
								v209 = v26
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
								if v39 != 0 {
									v82 = base.B2i32(v78 == int32(1))
								} else {
									v82 = int32(0)
								}
								if v82 == int32(0) {
									if v78 != 0 {
										v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
										v127 = int32(724)
										v128 = int32(160)
										v129 = int32(676)
										v130 = int32(208)
									} else {
										if v38 == int32(0) {
											v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
											v127 = int32(724)
											v128 = int32(160)
											v129 = int32(676)
											v130 = int32(208)
										} else {
											v87 = int32(48)
											v91 = int32(32)
											v95 = int32(16)
											v99 = int32(0)
											v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
											v127 = int32(708)
											v128 = int32(128)
											v129 = int32(644)
											v130 = int32(192)
										}
									}
								} else {
									v87 = int32(48)
									v91 = int32(32)
									v95 = int32(16)
									v99 = int32(0)
									v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
									v127 = int32(708)
									v128 = int32(128)
									v129 = int32(644)
									v130 = int32(192)
								}
								v131 = l0 + v129
								v132 = v23 + v128
								v133 = int32(16)
								v137 = int32(0)
								v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
								if v39 == v137 {
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
									v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
									if v153 != int32(2) {
									} else {
										v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
										if v74&int32(768) == int32(256) {
											v164 = int32(192)
										} else {
											v164 = int32(208)
										}
										v165 = v23 + v164
										v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
									}
								}
								if v38 == int32(0) {
								} else {
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
									v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
									if v177 != int32(2) {
									} else {
										if v74&int32(768) != 0 {
											v184 = int32(208)
										} else {
											v184 = int32(192)
										}
										v185 = v23 + v184
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
										v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
									}
								}
								v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
								if base.Ui32(int32(3)) < base.Ui32(v192) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
								}
								v209 = v71
							}
						}
						return v209
					}
				} else {
					v46 = F_wolfSSL_Malloc(m, int32(80))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = v46
						if v46 != 0 {
							v54 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v54)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							v71 = F_SetKeys(m, v39, v38, v23, l0+int32(498), int32(base.Ui32(v59)>>(uint(int32(8))%32))&int32(3), v64, v65, v66, int32(base.Ui32(v59)>>(uint(int32(21))%32))&int32(1))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								if v25 != 0 {
									v209 = v71
								} else {
									if v23 == v12 {
										v209 = v26
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v78 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(3)
										if v39 != 0 {
											v82 = base.B2i32(v78 == int32(1))
										} else {
											v82 = int32(0)
										}
										if v82 == int32(0) {
											if v78 != 0 {
												v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
												v127 = int32(724)
												v128 = int32(160)
												v129 = int32(676)
												v130 = int32(208)
											} else {
												if v38 == int32(0) {
													v108, v108__h, v112, v112__h, v116, v116__h, v120, v120__h = base.Simd_p_fx18(m, v23, l0)
													v127 = int32(724)
													v128 = int32(160)
													v129 = int32(676)
													v130 = int32(208)
												} else {
													v87 = int32(48)
													v91 = int32(32)
													v95 = int32(16)
													v99 = int32(0)
													v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
													v127 = int32(708)
													v128 = int32(128)
													v129 = int32(644)
													v130 = int32(192)
												}
											}
										} else {
											v87 = int32(48)
											v91 = int32(32)
											v95 = int32(16)
											v99 = int32(0)
											v88, v88__h, v92, v92__h, v96, v96__h, v100, v100__h = base.Simd_p_fx19(m, v23, v87, v12, v91, v95, v99)
											v127 = int32(708)
											v128 = int32(128)
											v129 = int32(644)
											v130 = int32(192)
										}
										v131 = l0 + v129
										v132 = v23 + v128
										v133 = int32(16)
										v137 = int32(0)
										v134, v134__h, v138, v138__h, v144, v144__h = base.Simd_p_fx20(m, v132, v133, v131, v137, v23, v130, l0, v127)
										if v39 == v137 {
										} else {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v149
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v151
											v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
											if v153 != int32(2) {
											} else {
												v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 8))) = v156
												if v74&int32(768) == int32(256) {
													v164 = int32(192)
												} else {
													v164 = int32(208)
												}
												v165 = v23 + v164
												v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 8))) = v166
												v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v168
											}
										}
										if v38 == int32(0) {
										} else {
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v173
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v175
											v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
											if v177 != int32(2) {
											} else {
												if v74&int32(768) != 0 {
													v184 = int32(208)
												} else {
													v184 = int32(192)
												}
												v185 = v23 + v184
												v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v186
												v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = v188
											}
										}
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
										if base.Ui32(int32(3)) < base.Ui32(v192) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v192 + int32(1)
										}
										v209 = v71
									}
								}
								return v209
							}
						} else {
							return int32(-125)
						}
					}
				}
			}
		}
	default:
		v209 = v26
		return v209
	}
}
func F_init_keys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v170 int32
	_ = v170
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v522 int32
	_ = v522
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v602 int32
	_ = v602
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v645 int32
	_ = v645
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970544, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18520624, 0, 4)))
	if v9 != v11 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v645
L2:
	;
	v223 = m.G0
	v225 = v223 - int32(80)
	m.G0 = v225
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970544, 0, 4)))
	v230 = F_wolfSSL_BIO_new_file(m, v228, int32(8537387))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L5
	} else {
		goto L70
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970548, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18520652, 0, 4)))
	if v14 != v16 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v19 = F_access(m, v9, int32(0))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v19 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970548, 0, 4)))
	v28 = F_access(m, v26, int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v28 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18970552, 0, 1))))
	if v33 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v36 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18970540, 0, 1))) = uint8(v36)
	v40 = m.G0
	v42 = v40 - int32(48)
	m.G0 = v42
	v44 = m.G0
	v45 = int32(16)
	v46 = v44 - v45
	m.G0 = v46
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v48
	v52 = F_wolfSSL_EVP_PKEY_CTX_new_id(m, v45, v48)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	if v52 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v66 = int32(0)
	goto L14
L14:
	;
	m.G0 = v46 + int32(16)
	if v66 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L15:
	;
	goto L19
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = int32(2048)
	goto L18
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v61 = F_wolfSSL_EVP_PKEY_keygen(m, v52, v46+int32(12))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L22
	}
L21:
	;
	v63 = F_wolfSSL_EVP_PKEY_CTX_free(m, v52)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L5
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	v66 = v65
	goto L14
L24:
	;
	m.G0 = v42 + int32(48)
	if v210 != 0 {
		v645 = v36
		goto L1
	} else {
		goto L68
	}
L25:
	;
	v210 = int32(1)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970544, 0, 4)))
	v76 = F_wolfSSL_BIO_new_file(m, v74, int32(8423237))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L5
	} else {
		goto L29
	}
L28:
	;
	F_wolfSSL_EVP_PKEY_free(m, v66)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L5
	} else {
		goto L67
	}
L29:
	;
	if v76 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970544, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v81
	v83 = m.G1
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v84
	v86 = int32(1)
	F_my_printf_error(m, v86, int32(8770205), int32(128), v42)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L5
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v92 = int32(1)
	v93 = int32(0)
	v98 = F_wolfSSL_PEM_write_bio_PrivateKey(m, v76, v66, v93, v93, v93, v93, v93)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L5
	} else {
		goto L35
	}
L33:
	;
	v204 = v86
	goto L28
L34:
	;
	v200 = F_wolfSSL_BIO_free(m, v108)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L5
	} else {
		goto L66
	}
L35:
	;
	if v98 != int32(1) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v130 = v76
	v131 = int32(18970544)
	goto L38
L37:
	;
	v103 = F_wolfSSL_BIO_free(m, v76)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L5
	} else {
		goto L39
	}
L38:
	;
	v132 = F_wc_GetErrorNodeErr(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L47
	}
L39:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970548, 0, 4)))
	v108 = F_wolfSSL_BIO_new_file(m, v106, int32(8423237))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L40
	}
L40:
	;
	if v108 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970548, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v113
	v115 = m.G1
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v116
	F_my_printf_error(m, int32(1), int32(8770205), int32(128), v42+int32(16))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L5
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v125 = F_wolfSSL_PEM_write_bio_PUBKEY(m, v108, v66)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L5
	} else {
		goto L45
	}
L44:
	;
	v204 = v92
	goto L28
L45:
	;
	if int32(0) < v125 {
		goto L34
	} else {
		goto L46
	}
L46:
	;
	v130 = v108
	v131 = int32(18970548)
	goto L38
L47:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if int32(0) < v132 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v134
	F_my_printf_error(m, int32(1), int32(8518311), int32(128), v42+int32(32))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L5
	} else {
		goto L64
	}
L49:
	;
	v139 = v132 - int32(3)
	if base.Ui32(int32(62)) <= base.Ui32(v139) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v157 = v132
	goto L51
L51:
	;
	if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v157+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v157+int32(300))) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v157 = int32(0) - v132
	goto L51
L53:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(2882303761626074817))>>(uint(base.I64_extend_i32_u(v139))%64)))&int32(1) == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139<<(uint(int32(2))%32)+int32(18521908))), 0, 4)))
	v187 = v154
	goto L48
L55:
	;
	v170 = F_wc_GetErrorString(m, v157)
	mBase = m.M
	v187 = v170
	goto L48
L56:
	;
	goto L57
L57:
	;
	if v157 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v187 = int32(8579752)
	goto L48
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v157) <= base.Ui32(int32(-518)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v187 = int32(8534982)
	goto L48
L62:
	;
	goto L63
L63:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
	v187 = v184
	goto L48
L64:
	;
	v198 = F_wolfSSL_BIO_free(m, v130)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	v204 = v92
	goto L28
L66:
	;
	v204 = int32(0)
	goto L28
L67:
	;
	v210 = v204
	goto L24
L68:
	;
	goto L2
L69:
	;
	m.G0 = v225 + int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970536, 0, 4))) = base.B2i32(v633 == int32(0))
	v645 = v633
	goto L1
L70:
	;
	if v230 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970544, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = v235
	v237 = m.G1
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v238
	v240 = int32(1)
	F_my_printf_error(m, v240, int32(8770252), int32(128), v225)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L5
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v246 = int32(0)
	v249 = F_wolfSSL_PEM_read_bio_PrivateKey(m, v230, v246, v246, v246)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L5
	} else {
		goto L75
	}
L74:
	;
	v633 = v240
	goto L69
L75:
	;
	if v249 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v251 = F_wolfSSL_BIO_free(m, v230)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L5
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v563 = F_wc_GetErrorNodeErr(m)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L5
	} else {
		goto L178
	}
L79:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970548, 0, 4)))
	v256 = F_wolfSSL_BIO_new_file(m, v254, int32(8537387))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L5
	} else {
		goto L81
	}
L80:
	;
	F_wolfSSL_EVP_PKEY_free(m, v249)
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L5
	} else {
		goto L177
	}
L81:
	;
	if v256 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970548, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 32, 4))) = v261
	v263 = m.G1
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4))) = v264
	F_my_printf_error(m, int32(1), int32(8770252), int32(128), v225+int32(32))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L5
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v275 = F_wolfSSL_BIO_read(m, v256, int32(18969504), int32(1024))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L5
	} else {
		goto L87
	}
L85:
	;
	goto L80
L86:
	;
	v554 = F_wolfSSL_BIO_free(m, v551)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L5
	} else {
		goto L176
	}
L87:
	;
	if base.Ui32(v275-int32(1024)) <= base.Ui32(int32(-1024)) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 52, 4))) = int32(1023)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970544, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 48, 4))) = v284
	F_my_printf_error(m, int32(1), int32(8424464), int32(128), v225+int32(48))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L5
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v293 = F_wolfSSL_BIO_free(m, v256)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L5
	} else {
		goto L92
	}
L91:
	;
	v551 = v256
	goto L86
L92:
	;
	v295 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 18969504, 1))) = uint8(v295)
	v298 = F_wolfSSL_BIO_new_mem_buf(m, int32(18969504), v275)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L5
	} else {
		goto L93
	}
L93:
	;
	if v298 == int32(0) {
		goto L80
	} else {
		goto L94
	}
L94:
	;
	v302 = int32(0)
	v305 = F_wolfSSL_PEM_read_bio_PUBKEY(m, v298, v302, v302, v302)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L5
	} else {
		goto L97
	}
L95:
	;
	v483 = F_wc_GetErrorNodeErr(m)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L5
	} else {
		goto L158
	}
L96:
	;
	F_wolfSSL_EVP_PKEY_free(m, v305)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L5
	} else {
		goto L157
	}
L97:
	;
	if v305 == int32(0) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v309 = int32(0)
	if v249 == v309 {
		v321 = v309
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if v321 != int32(16) {
		goto L96
	} else {
		goto L103
	}
L100:
	;
	goto L99
L101:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v314 = v312 - int32(16)
	if base.Ui32(int32(12)) < base.Ui32(v314) {
		v321 = v309
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314+int32(15928168))), 0, 1))))
	v321 = v319
	goto L100
L103:
	;
	v324 = int32(0)
	if v249 == v324 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if v361 != int32(2048) {
		goto L96
	} else {
		goto L121
	}
L105:
	;
	v361 = int32(0)
	goto L104
L106:
	;
	goto L107
L107:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	switch v328 - int32(16) {
	case 0:
		goto L110
	default:
		v352 = v324
		goto L108
	case 2:
		goto L109
	}
L108:
	;
	v353 = int32(0)
	if v353 < v352 {
		goto L118
	} else {
		goto L119
	}
L109:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 28, 4)))
	if v344 == int32(0) {
		v352 = v324
		goto L108
	} else {
		goto L116
	}
L110:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 24, 4)))
	if v331 == int32(0) {
		v352 = v324
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 56, 1))))
	if v334&int32(1) == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v339 = F_SetRsaInternal(m, v331)
	mBase = m.M
	if v339 != int32(1) {
		v352 = v324
		goto L108
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 36, 4)))
	v343 = F_wc_RsaEncryptSize(m, v342)
	mBase = m.M
	v352 = v343
	goto L108
L115:
	;
	goto L114
L116:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 12, 4)))
	if v347 == int32(0) {
		v352 = v324
		goto L108
	} else {
		goto L117
	}
L117:
	;
	v350 = F_wc_ecc_size(m, v347)
	mBase = m.M
	v352 = v350
	goto L108
L118:
	;
	v356 = v352
	goto L120
L119:
	;
	v356 = v353
	goto L120
L120:
	;
	v361 = v356 << (uint(int32(3)) % 32)
	goto L104
L121:
	;
	v367 = int32(-1)
	if v249 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L124
	}
L122:
	;
	F_wolfSSL_EVP_PKEY_free(m, v305)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L5
	} else {
		goto L154
	}
L123:
	;
	goto L122
L124:
	;
	if v305 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4)))
	if v372 != v373 {
		v470 = v367
		goto L123
	} else {
		goto L126
	}
L126:
	;
	switch v372 - int32(16) {
	case 0:
		goto L129
	default:
		v470 = v367
		goto L123
	case 2:
		goto L128
	}
L127:
	;
	v470 = int32(0)
	goto L123
L128:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 28, 4)))
	if v423 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L144
	}
L129:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 24, 4)))
	if v377 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L130
	}
L130:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 56, 1))))
	if v380&int32(1) == int32(0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v385 = F_SetRsaInternal(m, v377)
	mBase = m.M
	if v385 != int32(1) {
		v470 = v367
		goto L123
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 36, 4)))
	v389 = F_wc_RsaEncryptSize(m, v388)
	mBase = m.M
	if v389 <= int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L135
	}
L134:
	;
	goto L133
L135:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 24, 4)))
	if v392 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L136
	}
L136:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 56, 1))))
	if v395&int32(1) == int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v400 = F_SetRsaInternal(m, v392)
	mBase = m.M
	if v400 != int32(1) {
		v470 = v367
		goto L123
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 36, 4)))
	v404 = F_wc_RsaEncryptSize(m, v403)
	mBase = m.M
	if v404 <= int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 24, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 36, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 24, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 36, 4)))
	v411 = F_sp_cmp(m, v408, v410)
	mBase = m.M
	if v411 != 0 {
		v470 = v367
		goto L123
	} else {
		goto L142
	}
L142:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 24, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 36, 4)))
	v414 = int32(2060)
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 24, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 36, 4)))
	v420 = F_sp_cmp(m, v413+v414, v417+v414)
	mBase = m.M
	if v420 == int32(0) {
		goto L127
	} else {
		goto L143
	}
L143:
	;
	v470 = v367
	goto L123
L144:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 4)))
	if v426 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L145
	}
L145:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 28, 4)))
	if v429 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L146
	}
L146:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 12, 4)))
	if v432 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L147
	}
L147:
	;
	v435 = F_wc_ecc_size(m, v426)
	mBase = m.M
	if v435 <= int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L148
	}
L148:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 28, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 12, 4)))
	v440 = F_wc_ecc_size(m, v439)
	mBase = m.M
	if v440 <= int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L149
	}
L149:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 28, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4)))
	if v444 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L150
	}
L150:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 28, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4)))
	if v448 == int32(0) {
		v470 = v367
		goto L123
	} else {
		goto L151
	}
L151:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	if v451 != v452 {
		v470 = v367
		goto L123
	} else {
		goto L152
	}
L152:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4)))
	v455 = int32(24)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 12, 4)))
	v460 = F_wc_ecc_cmp_point(m, v454+v455, v457+v455)
	mBase = m.M
	if v460 != 0 {
		v470 = v367
		goto L123
	} else {
		goto L153
	}
L153:
	;
	goto L127
L154:
	;
	if v470 != 0 {
		goto L95
	} else {
		goto L155
	}
L155:
	;
	v473 = F_wolfSSL_BIO_free(m, v298)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L5
	} else {
		goto L156
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970532, 0, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970528, 0, 4))) = v275
	v633 = int32(0)
	goto L69
L157:
	;
	goto L95
L158:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970548, 0, 4)))
	if int32(0) < v483 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 72, 4))) = v539
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 68, 4))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 64, 4))) = v486
	F_my_printf_error(m, int32(1), int32(8518242), int32(128), v225-int32(-64))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L5
	} else {
		goto L175
	}
L160:
	;
	v491 = v483 - int32(3)
	if base.Ui32(int32(62)) <= base.Ui32(v491) {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v509 = v483
	goto L162
L162:
	;
	if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v509+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v509+int32(300))) == int32(0) {
		goto L166
	} else {
		goto L167
	}
L163:
	;
	v509 = int32(0) - v483
	goto L162
L164:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(2882303761626074817))>>(uint(base.I64_extend_i32_u(v491))%64)))&int32(1) == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491<<(uint(int32(2))%32)+int32(18521908))), 0, 4)))
	v539 = v506
	goto L159
L166:
	;
	v522 = F_wc_GetErrorString(m, v509)
	mBase = m.M
	v539 = v522
	goto L159
L167:
	;
	goto L168
L168:
	;
	if v509 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v539 = int32(8579752)
	goto L159
L170:
	;
	goto L171
L171:
	;
	if base.Ui32(v509) <= base.Ui32(int32(-518)) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v539 = int32(8534982)
	goto L159
L173:
	;
	goto L174
L174:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
	v539 = v536
	goto L159
L175:
	;
	v551 = v298
	goto L86
L176:
	;
	goto L80
L177:
	;
	v633 = int32(1)
	goto L69
L178:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970544, 0, 4)))
	if int32(0) < v563 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 4))) = v619
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 4))) = v563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 16, 4))) = v566
	v623 = int32(1)
	F_my_printf_error(m, v623, int32(8518363), int32(128), v225+int32(16))
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L5
	} else {
		goto L195
	}
L180:
	;
	v571 = v563 - int32(3)
	if base.Ui32(int32(62)) <= base.Ui32(v571) {
		goto L183
	} else {
		goto L184
	}
L181:
	;
	v589 = v563
	goto L182
L182:
	;
	if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v589+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v589+int32(300))) == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	v589 = int32(0) - v563
	goto L182
L184:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(2882303761626074817))>>(uint(base.I64_extend_i32_u(v571))%64)))&int32(1) == int32(0) {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571<<(uint(int32(2))%32)+int32(18521908))), 0, 4)))
	v619 = v586
	goto L179
L186:
	;
	v602 = F_wc_GetErrorString(m, v589)
	mBase = m.M
	v619 = v602
	goto L179
L187:
	;
	goto L188
L188:
	;
	if v589 == int32(0) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v619 = int32(8579752)
	goto L179
L190:
	;
	goto L191
L191:
	;
	if base.Ui32(v589) <= base.Ui32(int32(-518)) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v619 = int32(8534982)
	goto L179
L193:
	;
	goto L194
L194:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
	v619 = v616
	goto L179
L195:
	;
	v631 = F_wolfSSL_BIO_free(m, v230)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L5
	} else {
		goto L196
	}
L196:
	;
	v633 = v623
	goto L69
}
func F_keys_compare_3(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = F_ha_key_cmp(m, v9, l1, l2, v10, v11, v7+int32(8))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v14
	}
}
