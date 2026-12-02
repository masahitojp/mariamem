package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FindSuiteSSL(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4)))
	v12 = v11
	goto L3
L2:
	;
	v12 = v7
	goto L3
L3:
	;
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v20 = int32(0)
	goto L7
L5:
	;
	goto L6
L6:
	;
	return int32(0)
L7:
	;
	v24 = v20 + (v12 + int32(4))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v25 != v17 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v35 = (v20 + int32(2)) & int32(65535)
	if base.Ui32(v35) < base.Ui32(v13) {
		v20 = v35
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v27 != v28 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	return int32(1)
L12:
	;
	goto L8
}
func F_FreeArrays(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185, v185__h uint64
	_, _ = v185, v185__h
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v6 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
		return
	} else {
		if l1 == int32(0) {
			v32 = v6
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v11 == int32(3) {
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if base.Ui32(int32(3)) < base.Ui32(v14) {
					v32 = v6
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
					v20 = int32(84)
					v19, v19__h, v23, v23__h = base.Simd_p_fx211(m, v6, v17, v20)
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 1))) = uint8(v28)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v32 = v30
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
				v20 = int32(84)
				v19, v19__h, v23, v23__h = base.Simd_p_fx211(m, v6, v17, v20)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 1))) = uint8(v28)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v32 = v30
			}
		}
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
		if v33 != 0 {
			v34 = base.AtomicFence(m)
			if v33&int32(3) == int32(0) {
				v94 = v33
				v95 = int32(1024)
				v98 = v95 & int32(-4)
				if v98 != 0 {
					base.MemoryFill(m, v94, int32(0), v98)
				} else {
				}
				v104 = v94 + v98
				v105 = v95 & int32(3)
			} else {
				v46, v46__h = base.Simd_p_fx209(m, (v33^int32(-1))&int32(3), 0x100000000, 0x300000002)
				if base.Simd_p_i32x4_extract_lane(v46, v46__h, int32(0))&int32(1) != 0 {
					v51 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v51)
				} else {
				}
				v53 = int32(1)
				if base.Simd_p_i32x4_extract_lane(v46, v46__h, v53)&v53 != 0 {
					v59 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(1))), 0, 1))) = uint8(v59)
				} else {
				}
				if base.Simd_p_i32x4_extract_lane(v46, v46__h, int32(2))&int32(1) != 0 {
					v67 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(2))), 0, 1))) = uint8(v67)
				} else {
				}
				if base.Simd_p_i32x4_extract_lane(v46, v46__h, int32(3))&int32(1) != 0 {
					v77 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(3))), 0, 1))) = uint8(v77)
				} else {
				}
				v79 = int32(4)
				v80 = v33&int32(-4) + v79
				v86, v86__h = base.Simd_p_fx210(m, 0xffffffff000003ff, 0xffffffffffffffff, 0x400, 0x0, v46, v46__h)
				__sv1, __sv1__h = base.Simd_p_fx97(m, v86, v86__h)
				v91 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
				if base.Ui32(v91) < base.Ui32(v79) {
					v104 = v80
					v105 = v91
				} else {
					v94 = v80
					v95 = v91
					v98 = v95 & int32(-4)
					if v98 != 0 {
						base.MemoryFill(m, v94, int32(0), v98)
					} else {
					}
					v104 = v94 + v98
					v105 = v95 & int32(3)
				}
			}
			if v105 == int32(0) {
			} else {
				if v105 == int32(0) {
				} else {
					base.MemoryFill(m, v104, int32(0), v105)
				}
			}
			v114 = base.AtomicFence(m)
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
			if v116 != 0 {
				F_wolfSSL_Free(m, v116)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return
				} else {
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v120 = v119
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = int32(0)
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v125 = v123
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
					if v128 != 0 {
						F_wolfSSL_Free(m, v128)
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return
						} else {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v132 = v131
							v133 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v136 = base.AtomicFence(m)
							if v135&int32(3) == v133 {
								v196 = int32(216)
								v197 = v135
								v200 = v196 & int32(-4)
								if v200 != 0 {
									base.MemoryFill(m, v197, int32(0), v200)
								} else {
								}
								v206 = v196 & int32(3)
								v207 = v197 + v200
							} else {
								v148, v148__h = base.Simd_p_fx209(m, (v135^int32(-1))&int32(3), 0x100000000, 0x300000002)
								if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(0))&int32(1) != 0 {
									v153 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v153)
								} else {
								}
								v155 = int32(1)
								if base.Simd_p_i32x4_extract_lane(v148, v148__h, v155)&v155 != 0 {
									v161 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(1))), 0, 1))) = uint8(v161)
								} else {
								}
								if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(2))&int32(1) != 0 {
									v169 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(2))), 0, 1))) = uint8(v169)
								} else {
								}
								if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(3))&int32(1) != 0 {
									v179 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(3))), 0, 1))) = uint8(v179)
								} else {
								}
								v181 = int32(4)
								v182 = v135&int32(-4) + v181
								v185, v185__h, v188, v188__h = base.Simd_p_fx212(m, 0xffffffff000000d7, 0xffffffffffffffff, 0xd8, 0x0, v148, v148__h)
								__sv2, __sv2__h = base.Simd_p_fx97(m, v188, v188__h)
								v193 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
								if base.Ui32(v193) < base.Ui32(v181) {
									v206 = v193
									v207 = v182
								} else {
									v196 = v193
									v197 = v182
									v200 = v196 & int32(-4)
									if v200 != 0 {
										base.MemoryFill(m, v197, int32(0), v200)
									} else {
									}
									v206 = v196 & int32(3)
									v207 = v197 + v200
								}
							}
							if v206 == int32(0) {
							} else {
								if v206 == int32(0) {
								} else {
									base.MemoryFill(m, v207, int32(0), v206)
								}
							}
							v216 = base.AtomicFence(m)
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v217 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
								return
							} else {
								F_wolfSSL_Free(m, v217)
								mBase = m.M
								v221 = m.ExcPending
								if v221 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
									return
								}
							}
						}
					} else {
						v132 = v125
						v133 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v136 = base.AtomicFence(m)
						if v135&int32(3) == v133 {
							v196 = int32(216)
							v197 = v135
							v200 = v196 & int32(-4)
							if v200 != 0 {
								base.MemoryFill(m, v197, int32(0), v200)
							} else {
							}
							v206 = v196 & int32(3)
							v207 = v197 + v200
						} else {
							v148, v148__h = base.Simd_p_fx209(m, (v135^int32(-1))&int32(3), 0x100000000, 0x300000002)
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(0))&int32(1) != 0 {
								v153 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v153)
							} else {
							}
							v155 = int32(1)
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, v155)&v155 != 0 {
								v161 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(1))), 0, 1))) = uint8(v161)
							} else {
							}
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(2))&int32(1) != 0 {
								v169 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(2))), 0, 1))) = uint8(v169)
							} else {
							}
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(3))&int32(1) != 0 {
								v179 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(3))), 0, 1))) = uint8(v179)
							} else {
							}
							v181 = int32(4)
							v182 = v135&int32(-4) + v181
							v185, v185__h, v188, v188__h = base.Simd_p_fx212(m, 0xffffffff000000d7, 0xffffffffffffffff, 0xd8, 0x0, v148, v148__h)
							__sv3, __sv3__h = base.Simd_p_fx97(m, v188, v188__h)
							v193 = base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, int32(0))
							if base.Ui32(v193) < base.Ui32(v181) {
								v206 = v193
								v207 = v182
							} else {
								v196 = v193
								v197 = v182
								v200 = v196 & int32(-4)
								if v200 != 0 {
									base.MemoryFill(m, v197, int32(0), v200)
								} else {
								}
								v206 = v196 & int32(3)
								v207 = v197 + v200
							}
						}
						if v206 == int32(0) {
						} else {
							if v206 == int32(0) {
							} else {
								base.MemoryFill(m, v207, int32(0), v206)
							}
						}
						v216 = base.AtomicFence(m)
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if v217 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
							return
						} else {
							F_wolfSSL_Free(m, v217)
							mBase = m.M
							v221 = m.ExcPending
							if v221 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
								return
							}
						}
					}
				}
			} else {
				v120 = v115
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = int32(0)
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v125 = v123
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
				if v128 != 0 {
					F_wolfSSL_Free(m, v128)
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return
					} else {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v132 = v131
						v133 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v136 = base.AtomicFence(m)
						if v135&int32(3) == v133 {
							v196 = int32(216)
							v197 = v135
							v200 = v196 & int32(-4)
							if v200 != 0 {
								base.MemoryFill(m, v197, int32(0), v200)
							} else {
							}
							v206 = v196 & int32(3)
							v207 = v197 + v200
						} else {
							v148, v148__h = base.Simd_p_fx209(m, (v135^int32(-1))&int32(3), 0x100000000, 0x300000002)
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(0))&int32(1) != 0 {
								v153 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v153)
							} else {
							}
							v155 = int32(1)
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, v155)&v155 != 0 {
								v161 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(1))), 0, 1))) = uint8(v161)
							} else {
							}
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(2))&int32(1) != 0 {
								v169 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(2))), 0, 1))) = uint8(v169)
							} else {
							}
							if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(3))&int32(1) != 0 {
								v179 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(3))), 0, 1))) = uint8(v179)
							} else {
							}
							v181 = int32(4)
							v182 = v135&int32(-4) + v181
							v185, v185__h, v188, v188__h = base.Simd_p_fx212(m, 0xffffffff000000d7, 0xffffffffffffffff, 0xd8, 0x0, v148, v148__h)
							__sv4, __sv4__h = base.Simd_p_fx97(m, v188, v188__h)
							v193 = base.Simd_p_i32x4_extract_lane(__sv4, __sv4__h, int32(0))
							if base.Ui32(v193) < base.Ui32(v181) {
								v206 = v193
								v207 = v182
							} else {
								v196 = v193
								v197 = v182
								v200 = v196 & int32(-4)
								if v200 != 0 {
									base.MemoryFill(m, v197, int32(0), v200)
								} else {
								}
								v206 = v196 & int32(3)
								v207 = v197 + v200
							}
						}
						if v206 == int32(0) {
						} else {
							if v206 == int32(0) {
							} else {
								base.MemoryFill(m, v207, int32(0), v206)
							}
						}
						v216 = base.AtomicFence(m)
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if v217 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
							return
						} else {
							F_wolfSSL_Free(m, v217)
							mBase = m.M
							v221 = m.ExcPending
							if v221 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
								return
							}
						}
					}
				} else {
					v132 = v125
					v133 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v136 = base.AtomicFence(m)
					if v135&int32(3) == v133 {
						v196 = int32(216)
						v197 = v135
						v200 = v196 & int32(-4)
						if v200 != 0 {
							base.MemoryFill(m, v197, int32(0), v200)
						} else {
						}
						v206 = v196 & int32(3)
						v207 = v197 + v200
					} else {
						v148, v148__h = base.Simd_p_fx209(m, (v135^int32(-1))&int32(3), 0x100000000, 0x300000002)
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(0))&int32(1) != 0 {
							v153 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v153)
						} else {
						}
						v155 = int32(1)
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, v155)&v155 != 0 {
							v161 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(1))), 0, 1))) = uint8(v161)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(2))&int32(1) != 0 {
							v169 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(2))), 0, 1))) = uint8(v169)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(3))&int32(1) != 0 {
							v179 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(3))), 0, 1))) = uint8(v179)
						} else {
						}
						v181 = int32(4)
						v182 = v135&int32(-4) + v181
						v185, v185__h, v188, v188__h = base.Simd_p_fx212(m, 0xffffffff000000d7, 0xffffffffffffffff, 0xd8, 0x0, v148, v148__h)
						__sv5, __sv5__h = base.Simd_p_fx97(m, v188, v188__h)
						v193 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
						if base.Ui32(v193) < base.Ui32(v181) {
							v206 = v193
							v207 = v182
						} else {
							v196 = v193
							v197 = v182
							v200 = v196 & int32(-4)
							if v200 != 0 {
								base.MemoryFill(m, v197, int32(0), v200)
							} else {
							}
							v206 = v196 & int32(3)
							v207 = v197 + v200
						}
					}
					if v206 == int32(0) {
					} else {
						if v206 == int32(0) {
						} else {
							base.MemoryFill(m, v207, int32(0), v206)
						}
					}
					v216 = base.AtomicFence(m)
					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v217 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
						return
					} else {
						F_wolfSSL_Free(m, v217)
						mBase = m.M
						v221 = m.ExcPending
						if v221 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
							return
						}
					}
				}
			}
		} else {
			v125 = v32
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
			if v128 != 0 {
				F_wolfSSL_Free(m, v128)
				mBase = m.M
				v130 = m.ExcPending
				if v130 != 0 {
					return
				} else {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v132 = v131
					v133 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v136 = base.AtomicFence(m)
					if v135&int32(3) == v133 {
						v196 = int32(216)
						v197 = v135
						v200 = v196 & int32(-4)
						if v200 != 0 {
							base.MemoryFill(m, v197, int32(0), v200)
						} else {
						}
						v206 = v196 & int32(3)
						v207 = v197 + v200
					} else {
						v148, v148__h = base.Simd_p_fx209(m, (v135^int32(-1))&int32(3), 0x100000000, 0x300000002)
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(0))&int32(1) != 0 {
							v153 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v153)
						} else {
						}
						v155 = int32(1)
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, v155)&v155 != 0 {
							v161 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(1))), 0, 1))) = uint8(v161)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(2))&int32(1) != 0 {
							v169 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(2))), 0, 1))) = uint8(v169)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(3))&int32(1) != 0 {
							v179 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(3))), 0, 1))) = uint8(v179)
						} else {
						}
						v181 = int32(4)
						v182 = v135&int32(-4) + v181
						v185, v185__h, v188, v188__h = base.Simd_p_fx212(m, 0xffffffff000000d7, 0xffffffffffffffff, 0xd8, 0x0, v148, v148__h)
						__sv6, __sv6__h = base.Simd_p_fx97(m, v188, v188__h)
						v193 = base.Simd_p_i32x4_extract_lane(__sv6, __sv6__h, int32(0))
						if base.Ui32(v193) < base.Ui32(v181) {
							v206 = v193
							v207 = v182
						} else {
							v196 = v193
							v197 = v182
							v200 = v196 & int32(-4)
							if v200 != 0 {
								base.MemoryFill(m, v197, int32(0), v200)
							} else {
							}
							v206 = v196 & int32(3)
							v207 = v197 + v200
						}
					}
					if v206 == int32(0) {
					} else {
						if v206 == int32(0) {
						} else {
							base.MemoryFill(m, v207, int32(0), v206)
						}
					}
					v216 = base.AtomicFence(m)
					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v217 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
						return
					} else {
						F_wolfSSL_Free(m, v217)
						mBase = m.M
						v221 = m.ExcPending
						if v221 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
							return
						}
					}
				}
			} else {
				v132 = v125
				v133 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v136 = base.AtomicFence(m)
				if v135&int32(3) == v133 {
					v196 = int32(216)
					v197 = v135
					v200 = v196 & int32(-4)
					if v200 != 0 {
						base.MemoryFill(m, v197, int32(0), v200)
					} else {
					}
					v206 = v196 & int32(3)
					v207 = v197 + v200
				} else {
					v148, v148__h = base.Simd_p_fx209(m, (v135^int32(-1))&int32(3), 0x100000000, 0x300000002)
					if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(0))&int32(1) != 0 {
						v153 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v153)
					} else {
					}
					v155 = int32(1)
					if base.Simd_p_i32x4_extract_lane(v148, v148__h, v155)&v155 != 0 {
						v161 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(1))), 0, 1))) = uint8(v161)
					} else {
					}
					if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(2))&int32(1) != 0 {
						v169 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(2))), 0, 1))) = uint8(v169)
					} else {
					}
					if base.Simd_p_i32x4_extract_lane(v148, v148__h, int32(3))&int32(1) != 0 {
						v179 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(3))), 0, 1))) = uint8(v179)
					} else {
					}
					v181 = int32(4)
					v182 = v135&int32(-4) + v181
					v185, v185__h, v188, v188__h = base.Simd_p_fx212(m, 0xffffffff000000d7, 0xffffffffffffffff, 0xd8, 0x0, v148, v148__h)
					__sv7, __sv7__h = base.Simd_p_fx97(m, v188, v188__h)
					v193 = base.Simd_p_i32x4_extract_lane(__sv7, __sv7__h, int32(0))
					if base.Ui32(v193) < base.Ui32(v181) {
						v206 = v193
						v207 = v182
					} else {
						v196 = v193
						v197 = v182
						v200 = v196 & int32(-4)
						if v200 != 0 {
							base.MemoryFill(m, v197, int32(0), v200)
						} else {
						}
						v206 = v196 & int32(3)
						v207 = v197 + v200
					}
				}
				if v206 == int32(0) {
				} else {
					if v206 == int32(0) {
					} else {
						base.MemoryFill(m, v207, int32(0), v206)
					}
				}
				v216 = base.AtomicFence(m)
				v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v217 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
					return
				} else {
					F_wolfSSL_Free(m, v217)
					mBase = m.M
					v221 = m.ExcPending
					if v221 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
						return
					}
				}
			}
		}
	}
}
func F_FreeCiphers(m *base.Module, l0 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	F_FreeCiphersSide(m, l0+int32(192))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		F_FreeCiphersSide(m, l0+int32(216))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
			if v14 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = int32(0)
				return
			} else {
				v17 = base.AtomicFence(m)
				if v14&int32(3) == int32(0) {
					v77 = v14
					v79 = int32(80)
					v81 = v79 & int32(-4)
					if v81 != 0 {
						base.MemoryFill(m, v77, int32(0), v81)
					} else {
					}
					v87 = v77 + v81
					v89 = v79 & int32(3)
				} else {
					v29, v29__h = base.Simd_p_fx209(m, (v14^int32(-1))&int32(3), 0x100000000, 0x300000002)
					if base.Simd_p_i32x4_extract_lane(v29, v29__h, int32(0))&int32(1) != 0 {
						v34 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v34)
					} else {
					}
					v36 = int32(1)
					if base.Simd_p_i32x4_extract_lane(v29, v29__h, v36)&v36 != 0 {
						v42 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(1))), 0, 1))) = uint8(v42)
					} else {
					}
					if base.Simd_p_i32x4_extract_lane(v29, v29__h, int32(2))&int32(1) != 0 {
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(2))), 0, 1))) = uint8(v50)
					} else {
					}
					if base.Simd_p_i32x4_extract_lane(v29, v29__h, int32(3))&int32(1) != 0 {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(3))), 0, 1))) = uint8(v60)
					} else {
					}
					v62 = int32(4)
					v63 = v14&int32(-4) + v62
					v69, v69__h = base.Simd_p_fx210(m, 0xffffffff0000004f, 0xffffffffffffffff, 0x50, 0x0, v29, v29__h)
					__sv1, __sv1__h = base.Simd_p_fx97(m, v69, v69__h)
					v74 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
					if base.Ui32(v74) < base.Ui32(v62) {
						v87 = v63
						v89 = v74
					} else {
						v77 = v63
						v79 = v74
						v81 = v79 & int32(-4)
						if v81 != 0 {
							base.MemoryFill(m, v77, int32(0), v81)
						} else {
						}
						v87 = v77 + v81
						v89 = v79 & int32(3)
					}
				}
				if v89 == int32(0) {
				} else {
					if v89 == int32(0) {
					} else {
						base.MemoryFill(m, v87, int32(0), v89)
					}
				}
				v97 = base.AtomicFence(m)
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
				if v98 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = int32(0)
					return
				} else {
					F_wolfSSL_Free(m, v98)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = int32(0)
						return
					}
				}
			}
		}
	}
}
func F_FreeScvArgs(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v3 != 0 {
		F_wolfSSL_Free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v8 != 0 {
				F_wolfSSL_Free(m, v8)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		if v8 != 0 {
			F_wolfSSL_Free(m, v8)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
			return
		}
	}
}
func F___fclose_ca(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v3 = m.T0[v2].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F__ft2_search_no_lock_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v58 int64
	_ = v58
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v109 int32
	_ = v109
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v152 int64
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int64
	_ = v228
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v233 int64
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v273 int32
	_ = v273
	var v296 int64
	_ = v296
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v301 int64
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v382 int64
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int64
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v401 int64
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v443 int32
	_ = v443
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v475 int64
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v495 int32
	_ = v495
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v525 int32
	_ = v525
	v4 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(32)
	m.G0 = v25
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	v28 = int32(57)
	v29 = v27 + v28
	v31 = l1 + v28
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 884, 4)))
	v36 = int32(-4) - v35
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v37&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v42 = v40 + v29
	goto L3
L2:
	;
	v42 = v29
	goto L3
L3:
	;
	v43 = l1 + v42
	if l2 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	m.G0 = v25 + int32(32)
	return v525
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(-1)
	v513 = int32(0)
	if v495&int32(2) == v513 {
		v525 = v513
		goto L4
	} else {
		goto L73
	}
L6:
	;
	if v443&int32(1) == int32(0) {
		v495 = v443
		goto L5
	} else {
		goto L70
	}
L7:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v434 == int32(0) {
		v495 = v433
		goto L5
	} else {
		goto L69
	}
L8:
	;
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v331 != 0 {
		goto L48
	} else {
		goto L49
	}
L9:
	;
	goto L41
L10:
	;
	if v122 != 0 {
		goto L38
	} else {
		goto L39
	}
L11:
	;
	v182 = l1 + int32(24)
	v184 = v33 + int32(16)
	v186 = v33 + int32(112)
	v188 = v33 + int32(364)
	v190 = v33 + int32(360)
	v192 = v33 + int32(352)
	if v180&int32(1) == int32(0) {
		v256 = v184
		v257 = v186
		v258 = v182
		v262 = v188
		v263 = v190
		v273 = v192
		goto L9
	} else {
		goto L31
	}
L12:
	;
	v46 = int32(8)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v47 == int32(0) {
		v94 = v46
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 260, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v127<<(uint(int32(3))%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1120, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v138 = v134 + v135*int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1040, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 356, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v138
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v147
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v153 = F__ma_search(m, v33, v25+int32(8), int32(9), v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L24
	} else {
		goto L29
	}
L15:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1040, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 356, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8))) = int64(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v109
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v122 = F__ma_search(m, v33, v25+int32(8), v94, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L24
	} else {
		goto L26
	}
L16:
	;
	v52 = v47
	v58 = int64(0)
	goto L17
L17:
	;
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 8)))
	if base.Ui64(v72) < base.Ui64(v58) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if base.Ui64(v74) <= base.Ui64(v76) {
		v94 = v46
		goto L15
	} else {
		goto L23
	}
L19:
	;
	v74 = v58
	goto L21
L20:
	;
	v74 = v72
	goto L21
L21:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v75 != 0 {
		v52 = v75
		v58 = v74
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	F__ma_dpointer(m, v34, v31+v78+int32(4), v74)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return int32(0)
L25:
	;
	v94 = int32(12)
	goto L15
L26:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v124 != 0 {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	if v122 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v180 = v125
	goto L11
L29:
	;
	if v153 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	v180 = base.B2i32(v155 == int32(0))
	goto L11
L31:
	;
	goto L32
L32:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	v223 = v220 + (v221 + v36)
	v225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v223)), 0, 1))))
	v227 = base.B2i32(v225 < int32(0))
	if v225 < int32(0) {
		v311 = v192
		v315 = v186
		v318 = v219
		v319 = v221
		v320 = v188
		v321 = v190
		v325 = v220
		v327 = v223
		v328 = v227
		goto L8
	} else {
		goto L34
	}
L33:
	;
	goto L7
L34:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 8)))
	if base.Ui64(v228) < base.Ui64(v230) {
		v311 = v192
		v315 = v186
		v318 = v219
		v319 = v221
		v320 = v188
		v321 = v190
		v325 = v220
		v327 = v223
		v328 = v227
		goto L8
	} else {
		goto L35
	}
L35:
	;
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 8)))
	v234 = F__ma_search_next(m, v33, v192, int32(8), v233)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L24
	} else {
		goto L36
	}
L36:
	;
	if v234 == int32(0) {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v443 = v238
	goto L6
L39:
	;
	goto L40
L40:
	;
	v256 = v33 + int32(16)
	v257 = v33 + int32(112)
	v258 = l1 + int32(24)
	v262 = v33 + int32(364)
	v263 = v33 + int32(360)
	v273 = v33 + int32(352)
	goto L9
L41:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 8)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 40, 8)))
	if base.Ui64(v298) <= base.Ui64(v296) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v311 = v273
	v315 = v257
	v318 = v308
	v319 = v307
	v320 = v262
	v321 = v263
	v325 = v306
	v327 = v4
	v328 = v4
	goto L8
L43:
	;
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 8)))
	v302 = F__ma_search_next(m, v33, v273, int32(8), v301)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L24
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	if v302 == int32(0) {
		goto L41
	} else {
		goto L47
	}
L47:
	;
	goto L7
L48:
	;
	v365 = v318
	v367 = v325
	v369 = v319
	goto L50
L49:
	;
	v333 = l1 + int32(58)
	v334 = int32(1)
	v335 = v318 + v334
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v338 = v336 - v334
	v342 = v319 - v35 + v325 - int32(5)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v344&v334 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v370 = v369 + v367
	if v370 != 0 {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	if v359 != 0 {
		goto L7
	} else {
		goto L57
	}
L52:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 108, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	v351 = m.T0[v350].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v343, v335, v342, v333, v338)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L24
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 108, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 4, 4)))
	v357 = m.T0[v356].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v343, v335, v342, v333, v338, v25+int32(31))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L24
	} else {
		goto L56
	}
L55:
	;
	v359 = v351
	goto L51
L56:
	;
	v359 = v357
	goto L51
L57:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v365 = v361
	v367 = v360
	v369 = v362
	goto L50
L58:
	;
	base.MemoryCopy(m, v43, v365, v370)
	goto L60
L59:
	;
	goto L60
L60:
	;
	if v42 == int32(57) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = v374 + (v375 + v36)
	goto L63
L62:
	;
	goto L63
L63:
	;
	if v328 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v401
	v403 = int32(0)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v404&int32(3) != int32(2) {
		v525 = v403
		goto L4
	} else {
		goto L68
	}
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))) = uint8(v327)
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v382
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v386 = v384 + int32(1004)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 356, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v386
	v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v390 = F__ma_search_first(m, v33, v386, v389)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L24
	} else {
		goto L66
	}
L66:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 364, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 360, 4)))
	v394 = v392 + v393
	if v394 == int32(0) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 352, 4)))
	base.MemoryCopy(m, v43+v327, v398, v394)
	goto L64
L68:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 24, 8))) = v401
	v525 = v403
	goto L4
L69:
	;
	v443 = v433
	goto L6
L70:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	F__ma_dpointer(m, v463, v43+int32(4), v466)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L24
	} else {
		goto L71
	}
L71:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 260, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470+v471<<(uint(int32(3))%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v475
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 1120, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v480 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))) = uint8(v480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v478 + v479*int32(116)
	v487 = F__ft2_search_no_lock_2(m, l0, l1, v480)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L24
	} else {
		goto L72
	}
L72:
	;
	v525 = v487
	goto L4
L73:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	if v519 != 0 {
		v525 = v513
		goto L4
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = int32(3)
	v525 = int32(1)
	goto L4
}
func F_fgets(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	if int32(0) <= v9 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v363
L2:
	;
	v120 = l0
	v124 = v117
	goto L36
L3:
	;
	if v110 != 0 {
		v363 = int32(0)
		goto L1
	} else {
		goto L34
	}
L4:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v87 - int32(1) | v87
	if v72 == int32(0) {
		v110 = v13
		goto L3
	} else {
		goto L26
	}
L5:
	;
	v13 = l1 - int32(1)
	v18 = m.G1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	if v22 == v23&int32(-1073741825) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v77 = int32(1)
	v78 = l1 - v77
	if v77 < l1 {
		v117 = v78
		v118 = v77
		goto L2
	} else {
		goto L25
	}
L8:
	;
	if l1 < int32(2) {
		goto L4
	} else {
		goto L24
	}
L9:
	;
	v72 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v30 = l2 + int32(72)
	v31 = int32(0)
	v33 = base.AtomicRmwCmpxchg32(m, v30, v31, v31, v22)
	if v33 == v31 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v72 = int32(1)
	goto L8
L13:
	;
	v36 = int32(0)
	v38 = v22 | int32(1073741824)
	v40 = base.AtomicRmwCmpxchg32(m, v30, v36, v36, v38)
	if v40 == v36 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v43 = v40
	goto L15
L15:
	;
	if v43&int32(1073741824) != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L12
L17:
	;
	v59 = int32(0)
	v61 = base.AtomicRmwCmpxchg32(m, v30, v59, v59, v38)
	if v61 != 0 {
		v43 = v61
		goto L15
	} else {
		goto L23
	}
L18:
	;
	F___wait(m, v30, int32(0), v55)
	mBase = m.M
	goto L17
L19:
	;
	v55 = v43
	goto L18
L20:
	;
	goto L21
L21:
	;
	v51 = v43 | int32(1073741824)
	v53 = base.AtomicRmwCmpxchg32(m, v30, int32(0), v43, v51)
	if v53 != v43 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v55 = v51
	goto L18
L23:
	;
	goto L16
L24:
	;
	v117 = v13
	v118 = base.B2i32(v72 == int32(0))
	goto L2
L25:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v82 - int32(1) | v82
	v110 = v78
	goto L3
L26:
	;
	v96 = l2 + int32(72)
	goto L28
L27:
	;
	v110 = v13
	goto L3
L28:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v100 = int32(0)
	v102 = base.AtomicRmwCmpxchg32(m, v96, v100, v99, v100)
	if v99 != v102 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	if v99&int32(1073741824) != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L29
L31:
	;
	F___wasilibc_futex_wake_wasix(m, v96, int32(1))
	mBase = m.M
	goto L33
L32:
	;
	goto L33
L33:
	;
	goto L27
L34:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v113)
	return l0
L35:
	;
	if v118 != 0 {
		v363 = v342
		goto L1
	} else {
		goto L98
	}
L36:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v127 == v128 {
		v299 = v120
		v302 = v124
		goto L40
	} else {
		goto L41
	}
L37:
	;
	if l0 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L38:
	;
	goto L37
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v318)
	v324 = v317 + int32(1)
	if v318&int32(255) == int32(10) {
		v331 = v324
		goto L38
	} else {
		goto L93
	}
L40:
	;
	v304 = F___uflow(m, l2)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L88
	} else {
		goto L89
	}
L41:
	;
	v131 = v128 - v127
	v132 = int32(0)
	if v127&int32(3) == v132 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	if v278 != 0 {
		goto L76
	} else {
		goto L77
	}
L43:
	;
	v278 = int32(0)
	goto L42
L44:
	;
	v256 = v248
	v257 = v249
	goto L70
L45:
	;
	if v203 == int32(0) {
		goto L43
	} else {
		goto L61
	}
L46:
	;
	v201 = v127
	v202 = v131
	v203 = base.B2i32(v131 != v132)
	goto L45
L47:
	;
	if v131 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if v143 == int32(10) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v248 = v127
	v249 = v131
	goto L44
L50:
	;
	goto L51
L51:
	;
	v147 = int32(1)
	v148 = v131 - v147
	v149 = int32(0)
	v150 = base.B2i32(v148 != v149)
	v152 = v127 + v147
	if v152&int32(3) == v149 {
		v201 = v152
		v202 = v148
		v203 = v150
		goto L45
	} else {
		goto L52
	}
L52:
	;
	if v148 == int32(0) {
		v201 = v152
		v202 = v148
		v203 = v150
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	if v159 == int32(10) {
		v248 = v152
		v249 = v148
		goto L44
	} else {
		goto L54
	}
L54:
	;
	v163 = int32(2)
	v164 = v131 - v163
	v165 = int32(0)
	v166 = base.B2i32(v164 != v165)
	v168 = v127 + v163
	if v168&int32(3) == v165 {
		v201 = v168
		v202 = v164
		v203 = v166
		goto L45
	} else {
		goto L55
	}
L55:
	;
	if v164 == int32(0) {
		v201 = v168
		v202 = v164
		v203 = v166
		goto L45
	} else {
		goto L56
	}
L56:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v175 == int32(10) {
		v248 = v168
		v249 = v164
		goto L44
	} else {
		goto L57
	}
L57:
	;
	v179 = int32(3)
	v180 = v131 - v179
	v181 = int32(0)
	v182 = base.B2i32(v180 != v181)
	v184 = v127 + v179
	if v184&v179 == v181 {
		v201 = v184
		v202 = v180
		v203 = v182
		goto L45
	} else {
		goto L58
	}
L58:
	;
	if v180 == int32(0) {
		v201 = v184
		v202 = v180
		v203 = v182
		goto L45
	} else {
		goto L59
	}
L59:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	if v191 == int32(10) {
		v248 = v184
		v249 = v180
		goto L44
	} else {
		goto L60
	}
L60:
	;
	v195 = int32(4)
	v198 = v131 - v195
	v201 = v127 + v195
	v202 = v198
	v203 = base.B2i32(v198 != int32(0))
	goto L45
L61:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	if v206 == int32(10) {
		v240 = v201
		v241 = v202
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if v241 == int32(0) {
		goto L43
	} else {
		goto L69
	}
L63:
	;
	if base.Ui32(v202) < base.Ui32(int32(4)) {
		v240 = v201
		v241 = v202
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v219 = v201
	v220 = v202
	goto L65
L65:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v224 = v223 ^ int32(168430090)
	v227 = int32(-2139062144)
	if (int32(16843008)-v224|v224)&v227 != v227 {
		v248 = v219
		v249 = v220
		goto L44
	} else {
		goto L67
	}
L66:
	;
	v240 = v232
	v241 = v234
	goto L62
L67:
	;
	v231 = int32(4)
	v232 = v219 + v231
	v234 = v220 - v231
	if base.Ui32(int32(3)) < base.Ui32(v234) {
		v219 = v232
		v220 = v234
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v248 = v240
	v249 = v241
	goto L44
L70:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	if int32(10) == v259 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L43
L72:
	;
	v278 = v256
	goto L42
L73:
	;
	goto L74
L74:
	;
	v261 = int32(1)
	v264 = v257 - v261
	if v264 != 0 {
		v256 = v256 + v261
		v257 = v264
		goto L70
	} else {
		goto L75
	}
L75:
	;
	goto L71
L76:
	;
	v282 = v278 - v127 + int32(1)
	goto L78
L77:
	;
	v282 = v131
	goto L78
L78:
	;
	if base.Ui32(v282) < base.Ui32(v124) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v284 = v282
	goto L81
L80:
	;
	v284 = v124
	goto L81
L81:
	;
	if v284 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	base.MemoryCopy(m, v120, v127, v284)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v287 = v286 + v284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v287
	v289 = v120 + v284
	if v278 != 0 {
		v331 = v289
		goto L38
	} else {
		goto L85
	}
L85:
	;
	v290 = v124 - v284
	if v290 == int32(0) {
		v331 = v289
		goto L38
	} else {
		goto L86
	}
L86:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v287 == v293 {
		v299 = v289
		v302 = v290
		goto L40
	} else {
		goto L87
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v287 + int32(1)
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	v317 = v289
	v318 = v298
	v320 = v290
	goto L39
L88:
	;
	return int32(0)
L89:
	;
	if int32(0) <= v304 {
		v317 = v299
		v318 = v304
		v320 = v302
		goto L39
	} else {
		goto L90
	}
L90:
	;
	v310 = int32(0)
	if l0 == v299 {
		v342 = v310
		goto L35
	} else {
		goto L91
	}
L91:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v312&int32(16) == int32(0) {
		v342 = v310
		goto L35
	} else {
		goto L92
	}
L92:
	;
	v331 = v299
	goto L38
L93:
	;
	v330 = v320 - int32(1)
	if v330 != 0 {
		v120 = v324
		v124 = v330
		goto L36
	} else {
		goto L94
	}
L94:
	;
	v331 = v324
	goto L38
L95:
	;
	v342 = int32(0)
	goto L35
L96:
	;
	goto L97
L97:
	;
	v339 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))) = uint8(v339)
	v342 = l0
	goto L35
L98:
	;
	v348 = l2 + int32(72)
	goto L100
L99:
	;
	v363 = v342
	goto L1
L100:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v352 = int32(0)
	v354 = base.AtomicRmwCmpxchg32(m, v348, v352, v351, v352)
	if v351 != v354 {
		goto L100
	} else {
		goto L102
	}
L101:
	;
	if v351&int32(1073741824) != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L101
L103:
	;
	F___wasilibc_futex_wake_wasix(m, v348, int32(1))
	mBase = m.M
	goto L105
L104:
	;
	goto L105
L105:
	;
	goto L99
}
func F_filter_flush_file_medium(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	if l0 == int32(2) {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		v10 = base.B2i32(l2 <= v8)
	} else {
		v10 = int32(0)
	}
	return v10
}
func F_findSignerByName(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v30 int32
	_ = v30
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 4)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v11 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(52))), 0, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 8)))
	if base.I64_extend_i32_u(v18^v8)|(v21^v9)|(v24^v10) == int64(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return v11
L7:
	;
	goto L8
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 4)))
	if v30 != 0 {
		v11 = v30
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F_find_head(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v134 int64
	_ = v134
	var v137 int64
	_ = v137
	var v140 int64
	_ = v140
	var v146 int64
	_ = v146
	var v156 int32
	_ = v156
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v312 int64
	_ = v312
	var v314 int32
	_ = v314
	var v315 int64
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int64
	_ = v361
	var v362 int32
	_ = v362
	var v363 int64
	_ = v363
	var v369 int64
	_ = v369
	var v371 int64
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = v23 + int32(1824)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 956, 1))))
	if v26&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(1)
L2:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1832, 8)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2144, 8)))
	if v29 != v30 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v46 = v22 + l2*int32(24)
	v48 = l1 + int32(4)
	v60 = int32(0)
	goto L11
L5:
	;
	v32 = F__ma_change_bitmap_page(m, l0, v25, v30)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v38 = v29
	v39 = v23
	goto L7
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 208, 8))) = v38
	goto L4
L8:
	;
	return int32(0)
L9:
	;
	if v32 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2144, 8)))
	v38 = v37
	v39 = v36
	goto L7
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2012, 4)))
	if base.Ui32(v48) <= base.Ui32(v71) {
		v78 = int32(3)
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L1
L13:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1852, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1828, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1824, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 956, 4)))
	v84 = v82 & int32(2)
	if v84 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2008, 4)))
	if base.Ui32(v48) <= base.Ui32(v74) {
		v78 = int32(2)
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2004, 4)))
	v78 = base.B2i32(base.Ui32(v48) <= base.Ui32(v76))
	goto L13
L16:
	;
	v108 = v80 + v107
	if base.Ui32(v107) < base.Ui32(v79) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1856, 4)))
	v102 = base.I32_rem_u_s(v100, int32(6))
	v104 = int32(0)
	v106 = int32(1)
	v107 = v100 - v102
	goto L16
L18:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1832, 8)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2144, 8)))
	if v87 != v88 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2136, 4)))
	v104 = v90 & int32(15)
	v106 = int32(0)
	v107 = int32(base.Ui32(v90)>>(uint(int32(4))%32)) * int32(6)
	goto L16
L20:
	;
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1832, 8)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v363 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 208, 8)))
	if v363 == int64(-1) {
		goto L54
	} else {
		goto L55
	}
L21:
	;
	if v84 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1852, 4))) = v261
	v287 = v265
	v289 = v267
	v292 = v270
	goto L21
L23:
	;
	v257 = v209 - v80 + int32(6)
	if base.Ui32(v257) <= base.Ui32(v79) {
		v287 = v207
		v289 = v209
		v292 = v212
		goto L21
	} else {
		goto L48
	}
L24:
	;
	v114 = v104
	v118 = v108
	v119 = int32(-1)
	v121 = int32(0)
	v124 = v60
	v129 = v106
	goto L27
L25:
	;
	v231 = v108
	v237 = v60
	goto L26
L26:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2032, 4)))
	if base.Ui32(v80+v247) <= base.Ui32(v231) {
		goto L20
	} else {
		goto L47
	}
L27:
	;
	v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))))
	v137 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(4))), 0, 2))))
	v140 = v134 | v137<<(uint(int64(32))%64)
	if base.B2i32(v140 == int64(0))&base.B2i32(v121 != int32(0)) != 0 {
		v207 = v119
		v209 = v121
		v212 = v124
		v217 = v129
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v209 != 0 {
		goto L23
	} else {
		goto L46
	}
L29:
	;
	v224 = v118 + int32(6)
	if base.Ui32(v224) < base.Ui32(v80+v79) {
		v114 = int32(0)
		v118 = v224
		v119 = v207
		v121 = v209
		v124 = v212
		v129 = v217
		goto L27
	} else {
		goto L45
	}
L30:
	;
	v146 = int64(160842843834660)
	if v140&v146 == v146 {
		v207 = v119
		v209 = v121
		v212 = v124
		v217 = v129
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v156 = v114
	v159 = int64(base.Ui64(v140) >> (uint(base.I64_extend_i32_u(v114*int32(3))) % 64))
	v161 = v119
	v163 = v121
	v166 = v124
	v171 = v129
	goto L32
L32:
	;
	v178 = base.I32_wrap_i64(v159) & int32(7)
	if base.Ui32(int32(3)) < base.Ui32(v178) {
		v185 = v171
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v207 = v192
	v209 = v193
	v212 = v194
	v217 = v185
	goto L29
L34:
	;
	if base.Ui32(v78) < base.Ui32(v178) {
		v192 = v161
		v193 = v163
		v194 = v166
		goto L37
	} else {
		goto L38
	}
L35:
	;
	if v171 == int32(0) {
		v185 = v171
		goto L34
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1856, 4))) = v118 - v80
	v185 = int32(0)
	goto L34
L37:
	;
	v198 = v156 + int32(1)
	if v198 != int32(16) {
		v156 = v198
		v159 = int64(base.Ui64(v159) >> (uint(int64(3)) % 64))
		v161 = v192
		v163 = v193
		v166 = v194
		v171 = v185
		goto L32
	} else {
		goto L44
	}
L38:
	;
	if v178 <= v161 {
		v192 = v161
		v193 = v163
		v194 = v166
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if v178 == v78 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v287 = v78
	v289 = v118
	v292 = v156
	goto L21
L41:
	;
	goto L42
L42:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1850, 1))))
	if v189 == int32(0) {
		v192 = v178
		v193 = v118
		v194 = v156
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v287 = v178
	v289 = v118
	v292 = v156
	goto L21
L44:
	;
	goto L33
L45:
	;
	goto L28
L46:
	;
	v231 = v224
	v237 = v212
	goto L26
L47:
	;
	v253 = int32(0)
	v261 = v231 - v80 + int32(6)
	v265 = v253
	v267 = v231
	v270 = v253
	goto L22
L48:
	;
	v261 = v257
	v265 = v207
	v267 = v209
	v270 = v212
	goto L22
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = int32(65535)
	v321 = base.I32_div_u_s(v289-v316, int32(6))
	v322 = int32(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v315 + base.I64_extend_i32_u(v321<<(uint(v322)%32)+v292) + int64(1)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v287<<(uint(int32(2))%32))), 2000, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 21, 1))) = uint8(v287)
	v335 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v333
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 1))) = uint8(v322)
	v340 = int32(3)
	v341 = v292 * v340
	v344 = v289 + int32(base.Ui32(v341)>>(uint(v340)%32))
	v345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 2))))
	v346 = int32(7)
	v348 = v341 & v346
	v355 = v345&(v346<<(uint(v348)%32)^int32(-1)) | v322<<(uint(v348)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 2))) = uint16(v355)
	v357 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1848, 1))) = uint8(v357)
	return v335
L50:
	;
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1832, 8)))
	v315 = v304
	v316 = v80
	goto L49
L51:
	;
	goto L52
L52:
	;
	v307 = base.I32_div_u_s(v289-v80, int32(6))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2136, 4))) = v307<<(uint(int32(4))%32) + v292
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1832, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2144, 8))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1828, 4)))
	v315 = v312
	v316 = v314
	goto L49
L53:
	;
	v372 = F__ma_change_bitmap_page(m, l0, v25, v371)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L8
	} else {
		goto L57
	}
L54:
	;
	v369 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2048, 4))))
	v371 = v361 + v369
	goto L53
L55:
	;
	if v363 == v361 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 208, 8))) = int64(-1)
	v371 = v363
	goto L53
L57:
	;
	if v372 == int32(0) {
		v60 = v237
		goto L11
	} else {
		goto L58
	}
L58:
	;
	goto L12
}
func F_find_recurse(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	if l1 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v131
L2:
	;
	v131 = int32(0)
	goto L1
L3:
	;
	v6 = l0
	goto L6
L4:
	;
	goto L5
L5:
	;
	v59 = l0
	goto L24
L6:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	if v9 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if v9 == int32(118) {
		v131 = v6
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if v9&int32(254) != int32(112) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	switch v9 - int32(85) {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto L16
	case 6, 7, 8, 12:
		goto L17
	default:
		v50 = v6
		goto L13
	case 35:
		goto L15
	case 71, 73, 75, 77, 79:
		goto L14
	}
L11:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 1))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))))
	v6 = v53 + (v6 + v54<<(uint(int32(8))%32))
	goto L6
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16073104, 1))))
	v6 = v50 + v51
	goto L6
L14:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))))
	v50 = v6 + v48
	goto L13
L15:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 6, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 5, 1))))
	v6 = v42 + (v6 + v43<<(uint(int32(8))%32))
	goto L6
L16:
	;
	v31 = int32(2)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))))
	if base.Ui32((v33-int32(15))&int32(255)) < base.Ui32(v31) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v20 = int32(2)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 3, 1))))
	if base.Ui32((v22-int32(15))&int32(255)) < base.Ui32(v20) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v29 = v20
	goto L20
L19:
	;
	v29 = int32(0)
	goto L20
L20:
	;
	v50 = v6 + v29
	goto L13
L21:
	;
	v40 = v31
	goto L23
L22:
	;
	v40 = int32(0)
	goto L23
L23:
	;
	v50 = v6 + v40
	goto L13
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v62 == int32(0) {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	if v62 == int32(118) {
		v131 = v59
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if v62&int32(254) == int32(112) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))))
	v59 = v71 + (v59 + v72<<(uint(int32(8))%32))
	goto L24
L29:
	;
	goto L30
L30:
	;
	switch v62 - int32(85) {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto L35
	case 6, 7, 8, 12:
		goto L34
	default:
		goto L31
	case 35:
		goto L36
	case 71, 73, 75, 77, 79:
		goto L33
	}
L31:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16073104, 1))))
	v111 = v59 + v110
	if base.Ui32(int32(55)) < base.Ui32((v62-int32(29))&int32(255)) {
		v59 = v111
		goto L24
	} else {
		goto L43
	}
L32:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16073104, 1))))
	v59 = v107 + (v59 + v106)
	goto L24
L33:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))))
	v106 = v105
	goto L32
L34:
	;
	v95 = int32(2)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 3, 1))))
	if base.Ui32((v97-int32(15))&int32(255)) < base.Ui32(v95) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v85 = int32(2)
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))))
	if base.Ui32((v87-int32(15))&int32(255)) < base.Ui32(v85) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 6, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 5, 1))))
	v59 = v79 + (v59 + v80<<(uint(int32(8))%32))
	goto L24
L37:
	;
	v94 = v85
	goto L39
L38:
	;
	v94 = int32(0)
	goto L39
L39:
	;
	v106 = v94
	goto L32
L40:
	;
	v104 = v95
	goto L42
L41:
	;
	v104 = int32(0)
	goto L42
L42:
	;
	v106 = v104
	goto L32
L43:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111-int32(1))), 0, 1))))
	if base.Ui32(v120) < base.Ui32(int32(192)) {
		v59 = v111
		goto L24
	} else {
		goto L44
	}
L44:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120&int32(63))), 16073552, 1))))
	v59 = v111 + v125
	goto L24
}
func F_find_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v231 int32
	_ = v231
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v498 int32
	_ = v498
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	v11 = v7 + int32(12)
	v12 = F_strlen(m, l0)
	mBase = m.M
	v13 = v12 + l0
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v28 == v4 {
		v498 = v4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v498
L2:
	;
	goto L1
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v32 == int32(0) {
		v498 = v4
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v36 = l2 & int32(1)
	v38 = l2 & int32(8)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if base.Ui32(v39) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v475
	v498 = v471 + int32(1)
	goto L2
L6:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v459 == v13 {
		v498 = v4
		goto L2
	} else {
		goto L90
	}
L7:
	;
	v414 = v31 + int32(4)
	v417 = v32
	v419 = v4
	goto L84
L8:
	;
	if v399 != 0 {
		v446 = v398
		v447 = v399
		v450 = v402
		goto L6
	} else {
		goto L83
	}
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519884, 0, 4)))
	v48 = v32
	v49 = v4
	v50 = v4
	v53 = v4
	v57 = v4
	goto L12
L10:
	;
	goto L11
L11:
	;
	if v38 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L12:
	;
	if v38 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v398 = v278
	v399 = v279
	v402 = v282
	goto L8
L14:
	;
	if v172 != 0 {
		goto L32
	} else {
		goto L33
	}
L15:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v163 = v144
	v172 = v161
	goto L14
L16:
	;
	v144 = v13
	v147 = v48 + (v13 - v39)
	goto L15
L17:
	;
	v64 = v39
	v67 = v48
	goto L20
L18:
	;
	goto L19
L19:
	;
	v96 = v39
	v99 = v48
	goto L25
L20:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	switch v81 - int32(44) {
	case 0, 17:
		v144 = v64
		v147 = v67
		goto L15
	default:
		goto L22
	}
L22:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v81)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v86)), 0, 1))))
	if v85 != v88 {
		v163 = v64
		v172 = v86
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v90 = int32(1)
	v93 = v64 + v90
	if v93 != v13 {
		v64 = v93
		v67 = v67 + v90
		goto L20
	} else {
		goto L24
	}
L24:
	;
	goto L16
L25:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v113)), 0, 1))))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v116)), 0, 1))))
	if v115 != v118 {
		v163 = v96
		v172 = v116
		goto L14
	} else {
		goto L27
	}
L26:
	;
	goto L16
L27:
	;
	v120 = int32(1)
	v123 = v96 + v120
	if v123 != v13 {
		v96 = v123
		v99 = v99 + v120
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v292 = v57 + int32(1)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v292<<(uint(int32(2))%32))), 0, 4)))
	if v296 != 0 {
		v48 = v296
		v49 = v278
		v50 = v279
		v53 = v282
		v57 = v292
		goto L12
	} else {
		goto L55
	}
L30:
	;
	if v172 != 0 {
		goto L51
	} else {
		goto L52
	}
L31:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	switch v248 - int32(44) {
	case 0, 17:
		v278 = v49
		v279 = v50
		v282 = v53
		goto L29
	default:
		v252 = v231
		goto L30
	}
L32:
	;
	if base.Ui32(v163) < base.Ui32(v13) {
		v278 = v49
		v279 = v50
		v282 = v53
		goto L29
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if base.Ui32(v13) <= base.Ui32(v163) {
		v213 = v163
		goto L37
	} else {
		goto L38
	}
L35:
	;
	if v38 != 0 {
		v231 = v163
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v252 = v163
	goto L30
L37:
	;
	v471 = v57
	v475 = v213
	goto L5
L38:
	;
	v184 = v163
	v187 = v13 - v163
	goto L39
L39:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	if v201 != int32(32) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v471 = v57
	v475 = v13
	goto L5
L41:
	;
	if v38 != 0 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	v208 = int32(1)
	v211 = v187 - v208
	if v211 != 0 {
		v184 = v184 + v208
		v187 = v211
		goto L39
	} else {
		goto L50
	}
L44:
	;
	if base.Ui32(v184) < base.Ui32(v13) {
		v278 = v49
		v279 = v50
		v282 = v53
		goto L29
	} else {
		goto L49
	}
L45:
	;
	switch v201 - int32(44) {
	case 0, 17:
		v213 = v184
		goto L37
	default:
		goto L44
	}
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v13) <= base.Ui32(v184) {
		v252 = v184
		goto L30
	} else {
		goto L48
	}
L48:
	;
	v278 = v49
	v279 = v50
	v282 = v53
	goto L29
L49:
	;
	v231 = v184
	goto L31
L50:
	;
	goto L40
L51:
	;
	v270 = v36
	goto L53
L52:
	;
	v270 = int32(0)
	goto L53
L53:
	;
	if v270 != 0 {
		v278 = v49
		v279 = v50
		v282 = v53
		goto L29
	} else {
		goto L54
	}
L54:
	;
	v278 = v57
	v279 = v50 + int32(1)
	v282 = v252
	goto L29
L55:
	;
	goto L13
L56:
	;
	if v36 == int32(0) {
		goto L7
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if v36 != 0 {
		goto L66
	} else {
		goto L67
	}
L59:
	;
	v304 = v31 + int32(4)
	v307 = v32
	v308 = v4
	goto L60
L60:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	if v321 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v498 = v4
	goto L2
L62:
	;
	v471 = v308
	v475 = v39
	goto L5
L63:
	;
	goto L64
L64:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	if v326 != 0 {
		v304 = v304 + int32(4)
		v307 = v326
		v308 = v308 + int32(1)
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	v332 = v31 + int32(4)
	v335 = v32
	v336 = v4
	goto L69
L67:
	;
	goto L68
L68:
	;
	v360 = v31 + int32(4)
	v363 = v32
	v364 = v4
	v365 = v4
	v367 = v4
	v368 = v4
	goto L75
L69:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	if v349 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v498 = v4
	goto L2
L71:
	;
	v471 = v336
	v475 = v39
	goto L5
L72:
	;
	goto L73
L73:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	if v354 != 0 {
		v332 = v332 + int32(4)
		v335 = v354
		v336 = v336 + int32(1)
		goto L69
	} else {
		goto L74
	}
L74:
	;
	goto L70
L75:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	if v377 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v398 = v385
	v399 = v386
	v402 = v387
	goto L8
L77:
	;
	v471 = v367
	v475 = v39
	goto L5
L78:
	;
	goto L79
L79:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	switch v380 - int32(44) {
	case 0, 17:
		v385 = v364
		v386 = v365
		v387 = v368
		goto L80
	default:
		goto L81
	}
L80:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	if v390 != 0 {
		v360 = v360 + int32(4)
		v363 = v390
		v364 = v385
		v365 = v386
		v367 = v367 + int32(1)
		v368 = v387
		goto L75
	} else {
		goto L82
	}
L81:
	;
	v385 = v367
	v386 = v365 + int32(1)
	v387 = v39
	goto L80
L82:
	;
	goto L76
L83:
	;
	v498 = v4
	goto L2
L84:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 1))))
	if v431 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v446 = v435 - int32(1)
	v447 = v435
	v450 = v39
	goto L6
L86:
	;
	v471 = v419
	v475 = v39
	goto L5
L87:
	;
	goto L88
L88:
	;
	v435 = v419 + int32(1)
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	if v436 != 0 {
		v414 = v414 + int32(4)
		v417 = v436
		v419 = v435
		goto L84
	} else {
		goto L89
	}
L89:
	;
	goto L85
L90:
	;
	v461 = int32(-1)
	if l2&int32(1) != 0 {
		v498 = v461
		goto L2
	} else {
		goto L91
	}
L91:
	;
	if v447 != int32(1) {
		v498 = v461
		goto L2
	} else {
		goto L92
	}
L92:
	;
	v471 = v446
	v475 = v450
	goto L5
}
func F_fold_negation(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	switch v4 {
	case 0:
		if l1 != 0 {
			v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5 + int32(1)
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v12 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v10)), 0, 1))) = uint8(v12)
		}
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v14 + int32(1)
	default:
		if l1 != 0 {
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))))
			v29 = v27 ^ int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))) = uint8(v29)
		}
	case 6, 7:
		v19 = int32(7)
		if v4 == v19 {
			v22 = int32(6)
		} else {
			v22 = v19
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v22)
		if l1 != 0 {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v22)
		}
	}
	return
}
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
	if v9 < int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v74 = int32(1)
	goto L3
L2:
	;
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
	if v21 == v22&int32(-1073741825) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v75 = l1 * l2
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 4))) = v76 - int32(1) | v76
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v81 == v82 {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	v74 = base.B2i32(v71 == int32(0))
	goto L3
L5:
	;
	v71 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v29 = l3 + int32(72)
	v30 = int32(0)
	v32 = base.AtomicRmwCmpxchg32(m, v29, v30, v30, v21)
	if v32 == v30 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v71 = int32(1)
	goto L4
L9:
	;
	v35 = int32(0)
	v37 = v21 | int32(1073741824)
	v39 = base.AtomicRmwCmpxchg32(m, v29, v35, v35, v37)
	if v39 == v35 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v42 = v39
	goto L11
L11:
	;
	if v42&int32(1073741824) != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L8
L13:
	;
	v58 = int32(0)
	v60 = base.AtomicRmwCmpxchg32(m, v29, v58, v58, v37)
	if v60 != 0 {
		v42 = v60
		goto L11
	} else {
		goto L19
	}
L14:
	;
	F___wait(m, v29, int32(0), v54)
	mBase = m.M
	goto L13
L15:
	;
	v54 = v42
	goto L14
L16:
	;
	goto L17
L17:
	;
	v50 = v42 | int32(1073741824)
	v52 = base.AtomicRmwCmpxchg32(m, v29, int32(0), v42, v50)
	if v52 != v42 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v54 = v50
	goto L14
L19:
	;
	goto L12
L20:
	;
	v92 = l0
	v94 = v75
	goto L22
L21:
	;
	v84 = v82 - v81
	if base.Ui32(v84) < base.Ui32(v75) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v94 != 0 {
		goto L29
	} else {
		goto L30
	}
L23:
	;
	v86 = v84
	goto L25
L24:
	;
	v86 = v75
	goto L25
L25:
	;
	if v86 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	base.MemoryCopy(m, l0, v81, v86)
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v86 + v81
	v92 = l0 + v86
	v94 = v75 - v86
	goto L22
L29:
	;
	v95 = v92
	v100 = v94
	goto L32
L30:
	;
	goto L31
L31:
	;
	if l1 != 0 {
		goto L53
	} else {
		goto L54
	}
L32:
	;
	v103 = F___toread(m, l3)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L31
L34:
	;
	v133 = v100 - v110
	if v133 != 0 {
		v95 = v95 + v110
		v100 = v133
		goto L32
	} else {
		goto L52
	}
L35:
	;
	return int32(0)
L36:
	;
	if v103 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32, int32) int32)(m, l3, v95, v100)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if v74 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	if v110 != 0 {
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v117 = l3 + int32(72)
	goto L46
L43:
	;
	goto L44
L44:
	;
	v130 = base.I32_div_u_s(v75-v100, l1)
	return v130
L45:
	;
	goto L44
L46:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v121 = int32(0)
	v123 = base.AtomicRmwCmpxchg32(m, v117, v121, v120, v121)
	if v120 != v123 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v120&int32(1073741824) != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L47
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v117, int32(1))
	mBase = m.M
	goto L51
L50:
	;
	goto L51
L51:
	;
	goto L45
L52:
	;
	goto L33
L53:
	;
	v143 = l2
	goto L55
L54:
	;
	v143 = int32(0)
	goto L55
L55:
	;
	if v74 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v148 = l3 + int32(72)
	goto L60
L57:
	;
	goto L58
L58:
	;
	return v143
L59:
	;
	goto L58
L60:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v152 = int32(0)
	v154 = base.AtomicRmwCmpxchg32(m, v148, v152, v151, v152)
	if v151 != v154 {
		goto L60
	} else {
		goto L62
	}
L61:
	;
	if v151&int32(1073741824) != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L61
L63:
	;
	F___wasilibc_futex_wake_wasix(m, v148, int32(1))
	mBase = m.M
	goto L65
L64:
	;
	goto L65
L65:
	;
	goto L59
}
func F_free_block_1(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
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
	var v110 int64
	_ = v110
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
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v7 | int32(8)
		v11 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(368))), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
		if v16 != 0 {
			v20 = v14 + int32(4)
			for {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v20
				v28 = F___pthread_cond_timedwait(m, v20, l0+int32(108), int32(0))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = int32(0)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
				if v32 != 0 {
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v38 & int32(-9)
	} else {
	}
	F_unreg_request_1(m, l0, l1, int32(0))
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v49&int32(128) != 0 {
	} else {
		if v49&int32(1) == int32(0) {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if l1 == v56 {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v60
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v62
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
				if l1 == v64 {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v66
				} else {
				}
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				if v68 != l1 {
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v70
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
		} else {
		}
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		if v77 == int32(1) {
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v80 - int32(1)
		} else {
		}
		v84 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v84
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v88 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v87
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v91 = v90
		} else {
			v91 = v84
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v91
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v99
		if v99 != 0 {
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v101
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4))) = int32(0)
		v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		if v105 != 0 {
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 84, 4)))
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 100, 4)))
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = v108
			v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 8))) = v110
			v115 = v106
			for {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 84, 4)))
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 100, 4)))
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
				if v120 != v121 {
				} else {
					v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 8)))
					v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 8)))
					if v123 != v124 {
					} else {
						v128 = F_pthread_cond_signal(m, v115+int32(4))
						mBase = m.M
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 84, 4)))
						if v115 == v129 {
							v142 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v142
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 88, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 4))) = v132
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v134
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
							if v136 != v115 {
							} else {
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 88, 4)))
								v142 = v138 - int32(84)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v142
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 84, 4))) = int32(0)
					}
				}
				if v115 != v105 {
					v115 = v118
					continue
				} else {
					break
				}
				break
			}
			v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
			v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 8)))
			v155 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
			v156 = base.I64_div_u_s(v154, v155)
			v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
			v160 = base.I32_div_u_s(v153+base.I32_wrap_i64(v156), v159)
			v164 = v149 + (v150-int32(1))&v160<<(uint(int32(2))%32)
			v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
			if v165 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4))) = v93
				v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
				v169 = v167
			} else {
				v169 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v164
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v169
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v93
		} else {
			v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v173
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v93
		}
		v182 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v182
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = int64(0)
		v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v186
		v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v188
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
		v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v191 + int32(1)
		v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		if v195 == v182 {
		} else {
			v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 84, 4)))
			v201 = v198
			for {
				v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 84, 4)))
				v205 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 84, 4))) = v205
				v208 = v201 + int32(4)
				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
				if v210 == v205 {
					v214 = F___private_cond_signal(m, v208, int32(1))
					mBase = m.M
				} else {
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 12, 4)))
					if v215 != 0 {
						v217 = v201 + int32(12)
						for {
							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
							v224 = base.AtomicRmwCmpxchg32(m, v217, int32(0), v220, v220+int32(1))
							if v220 != v224 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v217, int32(1))
						mBase = m.M
					} else {
					}
				}
				if v201 != v195 {
					v201 = v204
					continue
				} else {
					break
				}
				break
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(0)
		}
	}
	return
}
func F_free_rows(m *base.Module, l0 int32) {
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	if l0 != 0 {
		F_free_root(m, l0+int32(8), int32(0))
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			F_my_free(m, l0)
			v8 = m.ExcPending
			if v8 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
