package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_unlink_deleted_block_1(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8)))
	if v10 == v12 {
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8))) = v14
		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8)))
		v151 = int64(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8))) = v150 - v151
		v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
		v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v155 - v156
		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 8))) = v160 - v151
		v164 = int32(0)
		v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
		v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
		if v165 != v166 {
			v171 = v164
		} else {
			v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v165 + v168
			v171 = v164
		}
		m.G0 = v8 + int32(80)
		return v171
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = int32(0)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
		v22 = F__mi_get_block_info(m, v8+int32(8), v20, v21)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22&int32(4) == int32(0) {
				v171 = int32(1)
				m.G0 = v8 + int32(80)
				return v171
			} else {
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				v50 = base.I32_wrap_i64(v30)
				v53 = int32(4)
				v59 = int32(8)
				v66 = int32(0)
				__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v30) >> (uint(int64(56)) % 64))))
				__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(48))%64))))
				__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(40))%64))))
				__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(32))%64))))
				__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v53, int32(base.Ui32(v50)>>(uint(int32(24))%32)))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v50)>>(uint(int32(16))%32)))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v50)>>(uint(v59)%32)))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v50)
				base.Simd_p_v128_store64_lane(m, v8, int32(12), v66, __sv1, __sv1__h)
				v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 536, 4)))
				v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v8+v59|v53, v59, v73+int64(4), v53)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					if v79 != 0 {
						v171 = int32(1)
						m.G0 = v8 + int32(80)
						return v171
					} else {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
						if v81 == int64(-1) {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8)))
							v151 = int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8))) = v150 - v151
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
							v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v155 - v156
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 8))) = v160 - v151
							v164 = int32(0)
							v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
							v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
							if v165 != v166 {
								v171 = v164
							} else {
								v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v165 + v168
								v171 = v164
							}
							m.G0 = v8 + int32(80)
							return v171
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
							v87 = F__mi_get_block_info(m, v8+int32(8), v86, v81)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								if v87&int32(4) == int32(0) {
									v171 = int32(1)
									m.G0 = v8 + int32(80)
									return v171
								} else {
									v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
									v113 = base.I32_wrap_i64(v93)
									v116 = int32(4)
									v122 = int32(8)
									v128 = int32(20)
									v129 = int32(0)
									__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v93) >> (uint(int64(56)) % 64))))
									__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(48))%64))))
									__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(40))%64))))
									__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(32))%64))))
									__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, v116, int32(base.Ui32(v113)>>(uint(int32(24))%32)))
									__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v113)>>(uint(int32(16))%32)))
									__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v113)>>(uint(v122)%32)))
									__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v113)
									base.Simd_p_v128_store64_lane(m, v8, v128, v129, __sv9, __sv9__h)
									v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 536, 4)))
									v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v8+v128, v122, v134+int64(12), v116)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return int32(0)
									} else {
										if v140 == int32(0) {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8)))
											v151 = int64(1)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8))) = v150 - v151
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
											v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v155 - v156
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 8))) = v160 - v151
											v164 = int32(0)
											v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
											v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
											if v165 != v166 {
												v171 = v164
											} else {
												v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v165 + v168
												v171 = v164
											}
										} else {
											v171 = int32(1)
										}
										m.G0 = v8 + int32(80)
										return v171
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
func F_update_backward_delete_link_1(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	if l1 != int64(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = int32(0)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
		v17 = F__mi_get_block_info(m, v8+int32(8), v16, l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17&int32(4) == int32(0) {
				v73 = m.G1
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(127)
				v80 = int32(1)
				m.G0 = v8 + int32(80)
				return v80
			} else {
				v32 = int32(1)
				v44 = base.I32_wrap_i64(l2)
				v47 = int32(4)
				v53 = int32(8)
				v59 = int32(0)
				__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(56)) % 64))))
				__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v32, base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(48))%64))))
				__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(40))%64))))
				__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64))))
				__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v47, int32(base.Ui32(v44)>>(uint(int32(24))%32)))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v44)>>(uint(int32(16))%32)))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v44)>>(uint(v53)%32)))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v44)
				base.Simd_p_v128_store64_lane(m, v8, v59, v59, __sv1, __sv1__h)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 536, 4)))
				v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v8, v53, l1+int64(12), v47)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					if v69 != 0 {
						v80 = v32
					} else {
						v80 = int32(0)
					}
					m.G0 = v8 + int32(80)
					return v80
				}
			}
		}
	} else {
		v80 = int32(0)
		m.G0 = v8 + int32(80)
		return v80
	}
}
func F_utime(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v97 int64
	_ = v97
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v112 int64
	_ = v112
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v137 int64
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v177 int32
	_ = v177
	var v183 int64
	_ = v183
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v198 int64
	_ = v198
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v208 int64
	_ = v208
	var v211 int64
	_ = v211
	var v214 int64
	_ = v214
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	v3 = int64(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v18 = m.G1
	v20 = v18 + int32(328)
	v23 = F___wasilibc_find_relpath_alloc(m, l0, v14+int32(44), v20, v18+int32(332))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return
	} else {
		if v23 == int32(-1) {
			v27 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(44)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if l1 != 0 {
				v31 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v31
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = v31
				v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v35
				v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v37
				v42 = v14 + int32(8)
			} else {
				v42 = int32(0)
			}
			v43 = m.G0
			v45 = v43 + int32(-64)
			m.G0 = v45
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
			switch v48 + int32(2) {
			case 0:
				v137 = v3
				v138 = int32(4)
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
				if base.Ui32(int32(999999999)) < base.Ui32(v139) {
				} else {
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 8)))
					if v142 < int64(0) {
					} else {
						v145 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4))) = v145
						v148 = v43 + int32(-36)
						v150 = int64(0)
						v152 = m.G0
						v154 = v152 - int32(48)
						m.G0 = v154
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v145
						if v142|int64(-9223372036854775807-1) == v150 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(1)
						} else {
							if int32(1)&base.B2i32(base.Ui64(v142) < base.Ui64(int64(2))) != 0 {
							} else {
								F___udivti3(m, v154+int32(16), int64(-1), int64(9223372036854775807), int64(1000000000))
								mBase = m.M
								v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
								v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 8)))
								if v174 == v150 {
									v177 = base.B2i32(base.Ui64(v172) < base.Ui64(v142))
								} else {
									v177 = base.B2i32(base.Ui64(v174) < base.Ui64(v150))
								}
								if v177 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(1)
								} else {
								}
							}
						}
						v183 = int64(0)
						F___multi3(m, v154, int64(1000000000), v183, v142, v183)
						mBase = m.M
						v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8))) = v186
						v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v188
						m.G0 = v154 + int32(48)
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
						v194 = int64(0)
						v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8)))
						v198 = v194 - v195&int64(1)
						if v193|base.B2i32(v198^v195 != v194) != 0 {
						} else {
							if v198 < int64(0) {
							} else {
								v205 = int64(0)
								v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
								v208 = v206 + base.I64_extend_i32_u(v139)
								v211 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v208) < base.Ui64(v206))) + v198
								v214 = v205 - v211&int64(1)
								if v214^v211 != v205 {
								} else {
									if v214 < int64(0) {
									} else {
										v221 = F_strlen(m, v30)
										mBase = m.M
										v222 = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, v23, int32(1), v30, v221, v137, v208, v138)
										mBase = m.M
										v224 = v222 & int32(65535)
										if v224 == int32(0) {
										} else {
											v227 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v224
										}
									}
								}
							}
						}
					}
				}
			case 1:
				v137 = v3
				v138 = int32(6)
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
				if base.Ui32(int32(999999999)) < base.Ui32(v139) {
				} else {
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 8)))
					if v142 < int64(0) {
					} else {
						v145 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4))) = v145
						v148 = v43 + int32(-36)
						v150 = int64(0)
						v152 = m.G0
						v154 = v152 - int32(48)
						m.G0 = v154
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v145
						if v142|int64(-9223372036854775807-1) == v150 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(1)
						} else {
							if int32(1)&base.B2i32(base.Ui64(v142) < base.Ui64(int64(2))) != 0 {
							} else {
								F___udivti3(m, v154+int32(16), int64(-1), int64(9223372036854775807), int64(1000000000))
								mBase = m.M
								v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
								v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 8)))
								if v174 == v150 {
									v177 = base.B2i32(base.Ui64(v172) < base.Ui64(v142))
								} else {
									v177 = base.B2i32(base.Ui64(v174) < base.Ui64(v150))
								}
								if v177 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(1)
								} else {
								}
							}
						}
						v183 = int64(0)
						F___multi3(m, v154, int64(1000000000), v183, v142, v183)
						mBase = m.M
						v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8))) = v186
						v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v188
						m.G0 = v154 + int32(48)
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
						v194 = int64(0)
						v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8)))
						v198 = v194 - v195&int64(1)
						if v193|base.B2i32(v198^v195 != v194) != 0 {
						} else {
							if v198 < int64(0) {
							} else {
								v205 = int64(0)
								v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
								v208 = v206 + base.I64_extend_i32_u(v139)
								v211 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v208) < base.Ui64(v206))) + v198
								v214 = v205 - v211&int64(1)
								if v214^v211 != v205 {
								} else {
									if v214 < int64(0) {
									} else {
										v221 = F_strlen(m, v30)
										mBase = m.M
										v222 = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, v23, int32(1), v30, v221, v137, v208, v138)
										mBase = m.M
										v224 = v222 & int32(65535)
										if v224 == int32(0) {
										} else {
											v227 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v224
										}
									}
								}
							}
						}
					}
				}
			default:
				if base.Ui32(int32(999999999)) < base.Ui32(v48) {
				} else {
					v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
					if v54 < int64(0) {
					} else {
						v57 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4))) = v57
						v60 = v43 + int32(-32)
						v62 = v43 + int32(-4)
						v64 = int64(0)
						v66 = m.G0
						v68 = v66 - int32(48)
						m.G0 = v68
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v57
						if v54|int64(-9223372036854775807-1) == v64 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(1)
						} else {
							if int32(1)&base.B2i32(base.Ui64(v54) < base.Ui64(int64(2))) != 0 {
							} else {
								F___udivti3(m, v68+int32(16), int64(-1), int64(9223372036854775807), int64(1000000000))
								mBase = m.M
								v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
								v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 8)))
								if v88 == v64 {
									v91 = base.B2i32(base.Ui64(v86) < base.Ui64(v54))
								} else {
									v91 = base.B2i32(base.Ui64(v88) < base.Ui64(v64))
								}
								if v91 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(1)
								} else {
								}
							}
						}
						v97 = int64(0)
						F___multi3(m, v68, int64(1000000000), v97, v54, v97)
						mBase = m.M
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 8))) = v100
						v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v102
						m.G0 = v68 + int32(48)
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4)))
						v108 = int64(0)
						v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 8)))
						v112 = v108 - v109&int64(1)
						if v107|base.B2i32(v112^v109 != v108) != 0 {
						} else {
							if v112 < int64(0) {
							} else {
								v119 = int64(0)
								v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 8)))
								v122 = v120 + base.I64_extend_i32_u(v48)
								v125 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v122) < base.Ui64(v120))) + v112
								v128 = v119 - v125&int64(1)
								if v128^v125 != v119 {
								} else {
									if v128 < int64(0) {
									} else {
										v137 = v122
										v138 = int32(5)
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
										if base.Ui32(int32(999999999)) < base.Ui32(v139) {
										} else {
											v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 8)))
											if v142 < int64(0) {
											} else {
												v145 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4))) = v145
												v148 = v43 + int32(-36)
												v150 = int64(0)
												v152 = m.G0
												v154 = v152 - int32(48)
												m.G0 = v154
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v145
												if v142|int64(-9223372036854775807-1) == v150 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(1)
												} else {
													if int32(1)&base.B2i32(base.Ui64(v142) < base.Ui64(int64(2))) != 0 {
													} else {
														F___udivti3(m, v154+int32(16), int64(-1), int64(9223372036854775807), int64(1000000000))
														mBase = m.M
														v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
														v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 8)))
														if v174 == v150 {
															v177 = base.B2i32(base.Ui64(v172) < base.Ui64(v142))
														} else {
															v177 = base.B2i32(base.Ui64(v174) < base.Ui64(v150))
														}
														if v177 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(1)
														} else {
														}
													}
												}
												v183 = int64(0)
												F___multi3(m, v154, int64(1000000000), v183, v142, v183)
												mBase = m.M
												v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8))) = v186
												v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v188
												m.G0 = v154 + int32(48)
												v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
												v194 = int64(0)
												v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8)))
												v198 = v194 - v195&int64(1)
												if v193|base.B2i32(v198^v195 != v194) != 0 {
												} else {
													if v198 < int64(0) {
													} else {
														v205 = int64(0)
														v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
														v208 = v206 + base.I64_extend_i32_u(v139)
														v211 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v208) < base.Ui64(v206))) + v198
														v214 = v205 - v211&int64(1)
														if v214^v211 != v205 {
														} else {
															if v214 < int64(0) {
															} else {
																v221 = F_strlen(m, v30)
																mBase = m.M
																v222 = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, v23, int32(1), v30, v221, v137, v208, v138)
																mBase = m.M
																v224 = v222 & int32(65535)
																if v224 == int32(0) {
																} else {
																	v227 = m.G1
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v224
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
			m.G0 = v45 - int32(-64)
		}
		m.G0 = v14 + int32(48)
		return
	}
}
