package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___restore(m *base.Module) {
	return
}
func F_read_long_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(l2) <= base.Ui32(v8-v9) {
		if l2 != 0 {
			base.MemoryCopy(m, l1, v9, l2)
		} else {
		}
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v13 + l2
		return int32(0)
	} else {
		v18 = F_read_long_data2(m, l0, l1, l2, l3, l4, l5)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
func F_read_next_extent(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int64
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v15 == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v20 = v18 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v20
		if v20 == int32(0) {
			F__ma_set_fatal_error(m, l0, int32(127))
			mBase = m.M
			v197 = m.ExcPending
			if v197 != 0 {
				return int32(0)
			} else {
				v199 = int32(0)
				m.G0 = v12 + int32(16)
				return v199
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24 + int32(7)
			v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 4))))
			v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(11))), 0, 1))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v28 | v31<<(uint(int64(32))%64)
			v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 2))))
			v38 = v36 & int32(49151)
			if v38 == int32(0) {
				F__ma_set_fatal_error(m, l0, int32(127))
				mBase = m.M
				v197 = m.ExcPending
				if v197 != 0 {
					return int32(0)
				} else {
					v199 = int32(0)
					m.G0 = v12 + int32(16)
					return v199
				}
			} else {
				v42 = v38 & int32(32768)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v42
				if v42 != 0 {
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 1))) = uint8(v44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v38 & int32(16383)
					v67 = l1 + int32(36)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
					v71 = v67
					v72 = v68
				} else {
					v51 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 1))) = uint8(v51)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v38
					v71 = l1 + int32(36)
					v72 = v51
				}
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1196, 4)))
				v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1484, 4)))
				v80 = F_pagecache_read(m, v73, l0+int32(768), v76, int32(0), v78, v79, v72, v12)
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int32(0)
				} else {
					if v72 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(base.B2i32(v80 != int32(0)))
						v91 = F_insert_dynamic(m, l0+int32(512), v12)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							if v80 == int32(0) {
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
								v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4))))
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
								if base.Ui64(v97*(v98+int64(1))) <= base.Ui64(v96) {
									v199 = int32(0)
									m.G0 = v12 + int32(16)
									return v199
								} else {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return int32(0)
									} else {
										v199 = int32(0)
										m.G0 = v12 + int32(16)
										return v199
									}
								}
							} else {
								v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7, 1))))
								v105 = v103 & int32(7)
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
								if v106 == int32(0) {
									if v105 != int32(3) {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return int32(0)
										} else {
											v199 = int32(0)
											m.G0 = v12 + int32(16)
											return v199
										}
									} else {
										v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v111 + int64(1)
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
										v116 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v115 - v116
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v80 + v119 - int32(4)
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v124 + v116
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
										v184 = v80 + v128 + int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
										v199 = v184
										m.G0 = v12 + int32(16)
										return v199
									}
								} else {
									if v105 != int32(2) {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return int32(0)
										} else {
											v199 = int32(0)
											m.G0 = v12 + int32(16)
											return v199
										}
									} else {
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v134 + int32(8)
										v138 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
										v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v138 | v139<<(uint(int64(8))%64)
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v144 + int32(1)
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
										v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 1))))
										if base.Ui32(v149) <= base.Ui32(v148) {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return int32(0)
											} else {
												v199 = int32(0)
												m.G0 = v12 + int32(16)
												return v199
											}
										} else {
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
											if base.Ui32(int32(base.Ui32(v151-v152-int32(16))>>(uint(int32(2))%32))) < base.Ui32(v148) {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return int32(0)
												} else {
													v199 = int32(0)
													m.G0 = v12 + int32(16)
													return v199
												}
											} else {
												v164 = v80 + v151 - v148<<(uint(int32(2))%32)
												v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(8))), 0, 2))))
												if base.Ui32(v167) < base.Ui32(v152+int32(12)) {
													F__ma_set_fatal_error(m, l0, int32(127))
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return int32(0)
													} else {
														v199 = int32(0)
														m.G0 = v12 + int32(16)
														return v199
													}
												} else {
													v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(6))), 0, 2))))
													if base.Ui32(v151-v149<<(uint(int32(2))%32)-int32(4)) < base.Ui32(v171+v167) {
														F__ma_set_fatal_error(m, l0, int32(127))
														mBase = m.M
														v197 = m.ExcPending
														if v197 != 0 {
															return int32(0)
														} else {
															v199 = int32(0)
															m.G0 = v12 + int32(16)
															return v199
														}
													} else {
														v179 = v80 + v167
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v179 + v171
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(0)
														v184 = v179
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
														v199 = v184
														m.G0 = v12 + int32(16)
														return v199
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						if v80 == int32(0) {
							v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
							v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4))))
							v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
							if base.Ui64(v97*(v98+int64(1))) <= base.Ui64(v96) {
								v199 = int32(0)
								m.G0 = v12 + int32(16)
								return v199
							} else {
								F__ma_set_fatal_error(m, l0, int32(127))
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									return int32(0)
								} else {
									v199 = int32(0)
									m.G0 = v12 + int32(16)
									return v199
								}
							}
						} else {
							v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7, 1))))
							v105 = v103 & int32(7)
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
							if v106 == int32(0) {
								if v105 != int32(3) {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return int32(0)
									} else {
										v199 = int32(0)
										m.G0 = v12 + int32(16)
										return v199
									}
								} else {
									v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v111 + int64(1)
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
									v116 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v115 - v116
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v80 + v119 - int32(4)
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v124 + v116
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
									v184 = v80 + v128 + int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
									v199 = v184
									m.G0 = v12 + int32(16)
									return v199
								}
							} else {
								if v105 != int32(2) {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return int32(0)
									} else {
										v199 = int32(0)
										m.G0 = v12 + int32(16)
										return v199
									}
								} else {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v134 + int32(8)
									v138 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
									v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v138 | v139<<(uint(int64(8))%64)
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v144 + int32(1)
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
									v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 1))))
									if base.Ui32(v149) <= base.Ui32(v148) {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return int32(0)
										} else {
											v199 = int32(0)
											m.G0 = v12 + int32(16)
											return v199
										}
									} else {
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
										if base.Ui32(int32(base.Ui32(v151-v152-int32(16))>>(uint(int32(2))%32))) < base.Ui32(v148) {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return int32(0)
											} else {
												v199 = int32(0)
												m.G0 = v12 + int32(16)
												return v199
											}
										} else {
											v164 = v80 + v151 - v148<<(uint(int32(2))%32)
											v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(8))), 0, 2))))
											if base.Ui32(v167) < base.Ui32(v152+int32(12)) {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return int32(0)
												} else {
													v199 = int32(0)
													m.G0 = v12 + int32(16)
													return v199
												}
											} else {
												v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(6))), 0, 2))))
												if base.Ui32(v151-v149<<(uint(int32(2))%32)-int32(4)) < base.Ui32(v171+v167) {
													F__ma_set_fatal_error(m, l0, int32(127))
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return int32(0)
													} else {
														v199 = int32(0)
														m.G0 = v12 + int32(16)
														return v199
													}
												} else {
													v179 = v80 + v167
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v179 + v171
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(0)
													v184 = v179
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
													v199 = v184
													m.G0 = v12 + int32(16)
													return v199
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
	} else {
		v57 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 1))) = uint8(v57)
		v60 = l1 + int32(36)
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		if v62 == v57 {
			v71 = v60
			v72 = v57
		} else {
			v67 = v60
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			v71 = v67
			v72 = v68
		}
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1196, 4)))
		v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1484, 4)))
		v80 = F_pagecache_read(m, v73, l0+int32(768), v76, int32(0), v78, v79, v72, v12)
		mBase = m.M
		v83 = m.ExcPending
		if v83 != 0 {
			return int32(0)
		} else {
			if v72 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(6)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(base.B2i32(v80 != int32(0)))
				v91 = F_insert_dynamic(m, l0+int32(512), v12)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					return int32(0)
				} else {
					if v80 == int32(0) {
						v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
						v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4))))
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
						if base.Ui64(v97*(v98+int64(1))) <= base.Ui64(v96) {
							v199 = int32(0)
							m.G0 = v12 + int32(16)
							return v199
						} else {
							F__ma_set_fatal_error(m, l0, int32(127))
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								return int32(0)
							} else {
								v199 = int32(0)
								m.G0 = v12 + int32(16)
								return v199
							}
						}
					} else {
						v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7, 1))))
						v105 = v103 & int32(7)
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
						if v106 == int32(0) {
							if v105 != int32(3) {
								F__ma_set_fatal_error(m, l0, int32(127))
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									return int32(0)
								} else {
									v199 = int32(0)
									m.G0 = v12 + int32(16)
									return v199
								}
							} else {
								v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v111 + int64(1)
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
								v116 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v115 - v116
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v80 + v119 - int32(4)
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v124 + v116
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
								v184 = v80 + v128 + int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
								v199 = v184
								m.G0 = v12 + int32(16)
								return v199
							}
						} else {
							if v105 != int32(2) {
								F__ma_set_fatal_error(m, l0, int32(127))
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									return int32(0)
								} else {
									v199 = int32(0)
									m.G0 = v12 + int32(16)
									return v199
								}
							} else {
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v134 + int32(8)
								v138 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
								v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v138 | v139<<(uint(int64(8))%64)
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v144 + int32(1)
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
								v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 1))))
								if base.Ui32(v149) <= base.Ui32(v148) {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return int32(0)
									} else {
										v199 = int32(0)
										m.G0 = v12 + int32(16)
										return v199
									}
								} else {
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
									v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
									if base.Ui32(int32(base.Ui32(v151-v152-int32(16))>>(uint(int32(2))%32))) < base.Ui32(v148) {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return int32(0)
										} else {
											v199 = int32(0)
											m.G0 = v12 + int32(16)
											return v199
										}
									} else {
										v164 = v80 + v151 - v148<<(uint(int32(2))%32)
										v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(8))), 0, 2))))
										if base.Ui32(v167) < base.Ui32(v152+int32(12)) {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return int32(0)
											} else {
												v199 = int32(0)
												m.G0 = v12 + int32(16)
												return v199
											}
										} else {
											v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(6))), 0, 2))))
											if base.Ui32(v151-v149<<(uint(int32(2))%32)-int32(4)) < base.Ui32(v171+v167) {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return int32(0)
												} else {
													v199 = int32(0)
													m.G0 = v12 + int32(16)
													return v199
												}
											} else {
												v179 = v80 + v167
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v179 + v171
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(0)
												v184 = v179
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
												v199 = v184
												m.G0 = v12 + int32(16)
												return v199
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				if v80 == int32(0) {
					v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
					v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4))))
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
					if base.Ui64(v97*(v98+int64(1))) <= base.Ui64(v96) {
						v199 = int32(0)
						m.G0 = v12 + int32(16)
						return v199
					} else {
						F__ma_set_fatal_error(m, l0, int32(127))
						mBase = m.M
						v197 = m.ExcPending
						if v197 != 0 {
							return int32(0)
						} else {
							v199 = int32(0)
							m.G0 = v12 + int32(16)
							return v199
						}
					}
				} else {
					v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7, 1))))
					v105 = v103 & int32(7)
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
					if v106 == int32(0) {
						if v105 != int32(3) {
							F__ma_set_fatal_error(m, l0, int32(127))
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								return int32(0)
							} else {
								v199 = int32(0)
								m.G0 = v12 + int32(16)
								return v199
							}
						} else {
							v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v111 + int64(1)
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
							v116 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v115 - v116
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v80 + v119 - int32(4)
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v124 + v116
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
							v184 = v80 + v128 + int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
							v199 = v184
							m.G0 = v12 + int32(16)
							return v199
						}
					} else {
						if v105 != int32(2) {
							F__ma_set_fatal_error(m, l0, int32(127))
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								return int32(0)
							} else {
								v199 = int32(0)
								m.G0 = v12 + int32(16)
								return v199
							}
						} else {
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v134 + int32(8)
							v138 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
							v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v138 | v139<<(uint(int64(8))%64)
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v144 + int32(1)
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
							v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 1))))
							if base.Ui32(v149) <= base.Ui32(v148) {
								F__ma_set_fatal_error(m, l0, int32(127))
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									return int32(0)
								} else {
									v199 = int32(0)
									m.G0 = v12 + int32(16)
									return v199
								}
							} else {
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
								v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2128, 4)))
								if base.Ui32(int32(base.Ui32(v151-v152-int32(16))>>(uint(int32(2))%32))) < base.Ui32(v148) {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return int32(0)
									} else {
										v199 = int32(0)
										m.G0 = v12 + int32(16)
										return v199
									}
								} else {
									v164 = v80 + v151 - v148<<(uint(int32(2))%32)
									v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(8))), 0, 2))))
									if base.Ui32(v167) < base.Ui32(v152+int32(12)) {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return int32(0)
										} else {
											v199 = int32(0)
											m.G0 = v12 + int32(16)
											return v199
										}
									} else {
										v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164-int32(6))), 0, 2))))
										if base.Ui32(v151-v149<<(uint(int32(2))%32)-int32(4)) < base.Ui32(v171+v167) {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return int32(0)
											} else {
												v199 = int32(0)
												m.G0 = v12 + int32(16)
												return v199
											}
										} else {
											v179 = v80 + v167
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v179 + v171
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(0)
											v184 = v179
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v184
											v199 = v184
											m.G0 = v12 + int32(16)
											return v199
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
func F_recurse_update_offsets(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	v10 = int32(76)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v15 = int32(2)
	v16 = v14 + v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = v17
	v23 = l1 + v10
	v24 = l0 + v10
	v25 = v15
	goto L1
L1:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(2))), 0, 1))))
	v31 = int32(1)
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v31)), 0, 1))))
	v38 = v30<<(uint(v31)%32) | v35<<(uint(int32(9))%32)
	if base.Ui32(v16) <= base.Ui32(v38) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v91 = v16 - v88
	if v91 == int32(2) {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	goto L2
L4:
	;
	v42 = v21
	goto L7
L5:
	;
	goto L6
L6:
	;
	v54 = v38 - v25
	if v54 == int32(2) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v50 = v42 + int32(3)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v51 == int32(147) {
		v42 = v50
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v84 = v50
	v86 = v23
	v87 = v24
	v88 = v25
	goto L3
L10:
	;
	v69 = int32(2)
	v70 = v38 + v69
	v74 = v54<<(uint(v69)%32) + int32(8)
	v75 = v23 + v74
	v76 = v74 + v24
	v78 = v21 + int32(3)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if v79 == int32(147) {
		v21 = v78
		v23 = v75
		v24 = v76
		v25 = v70
		goto L1
	} else {
		goto L16
	}
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v59
	goto L10
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v54) < base.Ui32(int32(4)) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v64 = v54 << (uint(int32(2)) % 32)
	if v64 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	base.MemoryCopy(m, v24, v23, v64)
	goto L10
L16:
	;
	v84 = v78
	v86 = v75
	v87 = v76
	v88 = v70
	goto L3
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v84
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if base.Ui32(v109) < base.Ui32(v88) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4))) = v96
	goto L17
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v91) < base.Ui32(int32(4)) {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v101 = v91 << (uint(int32(2)) % 32)
	if v101 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	base.MemoryCopy(m, v87, v86, v101)
	goto L17
L23:
	;
	v111 = v88 - int32(2)
	goto L25
L24:
	;
	v111 = v109
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v111
	return
}
func F_reinit_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l4
	if l2 != 0 {
		v21 = int32(-1)
	} else {
		v21 = int32(1)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v23 == l1 {
		v47 = v6
		return v47
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895568, 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v34 = F_my_realloc(m, v28, l1<<(uint(int32(2))%32)+int32(4), int32(16))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			if v34 == int32(0) {
				v47 = int32(1)
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(l1) < base.Ui32(v40) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
				v47 = int32(0)
			}
			return v47
		}
	}
}
func F_resize_partitioned_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	v7 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v190
L2:
	;
	v96 = F_init_partitioned_key_cache(m, l0, l1, l2, l3, l4, l5)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L9
	} else {
		goto L30
	}
L3:
	;
	if v11 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	if v11 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	v20 = v7
	v21 = v7
	v23 = v11
	goto L7
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v20)), 0, 4)))
	v28 = F_prepare_resize_simple_key_cache(m, v26, int32(1))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v32 == int32(0) {
		goto L2
	} else {
		goto L12
	}
L9:
	;
	return int32(0)
L10:
	;
	v32 = v28 | v21
	v36 = v23 - int32(1)
	if v36 != 0 {
		v20 = v20 + int32(4)
		v21 = v32
		v23 = v36
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	return int32(-1)
L13:
	;
	return int32(-1)
L14:
	;
	goto L15
L15:
	;
	v52 = v7
	v53 = v11
	goto L16
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v52)), 0, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v58 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v190 = int32(-1)
	goto L1
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 4)))
	if int32(0) < v59 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v85 = v53 - int32(1)
	if v85 != 0 {
		v52 = v52 + int32(4)
		v53 = v85
		goto L16
	} else {
		goto L29
	}
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 96, 4)))
	if v62 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 52, 8))) = int64(0)
	goto L20
L24:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	F_my_large_free(m, v62, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 60, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 4))) = int32(-1)
	goto L23
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 96, 4))) = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 92, 4)))
	F_my_free(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 92, 4))) = int32(0)
	goto L26
L29:
	;
	goto L17
L30:
	;
	if v96 <= int32(0) {
		v190 = v96
		goto L1
	} else {
		goto L31
	}
L31:
	;
	if v11 == int32(0) {
		v190 = v96
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v107 = int32(0)
	goto L33
L33:
	;
	v114 = v107 << (uint(int32(2)) % 32)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v115)), 0, 4)))
	v120 = F___pthread_mutex_lock(m, v117+int32(108))
	mBase = m.M
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v114)), 0, 4)))
	v124 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))) = uint8(v124)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 136, 4)))
	if v126 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v190 = v96
	goto L1
L35:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 84, 4)))
	v134 = v127
	goto L38
L36:
	;
	goto L37
L37:
	;
	v183 = F___pthread_mutex_unlock(m, v123+int32(108))
	mBase = m.M
	v185 = v107 + int32(1)
	if v185 != v11 {
		v107 = v185
		goto L33
	} else {
		goto L51
	}
L38:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 84, 4)))
	v139 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 84, 4))) = v139
	v142 = v134 + int32(4)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if v144 == v139 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 136, 4))) = int32(0)
	goto L37
L40:
	;
	if v126 != v134 {
		v134 = v138
		goto L38
	} else {
		goto L50
	}
L41:
	;
	v148 = F___private_cond_signal(m, v142, int32(1))
	mBase = m.M
	goto L40
L42:
	;
	goto L43
L43:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4)))
	if v149 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v151 = v134 + int32(12)
	goto L47
L45:
	;
	goto L46
L46:
	;
	goto L40
L47:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v158 = base.AtomicRmwCmpxchg32(m, v151, int32(0), v154, v154+int32(1))
	if v154 != v158 {
		goto L47
	} else {
		goto L49
	}
L48:
	;
	F___wasilibc_futex_wake_wasix(m, v151, int32(1))
	mBase = m.M
	goto L46
L49:
	;
	goto L48
L50:
	;
	goto L39
L51:
	;
	goto L34
}
func F_routine_result(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = F_mysql_query(m, l0, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v16 = int32(0)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
			if l0 == v16 {
				v37 = int32(8822430)
				v38 = v4
				v39 = int32(8551340)
			} else {
				if l0 != 0 {
					v26 = l0 + int32(88)
				} else {
					v26 = int32(27459120)
				}
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550828, 0, 4)))
				if l0 != 0 {
					v32 = l0 + int32(607)
				} else {
					v32 = v31
				}
				if l0 != 0 {
					v36 = l0 + int32(95)
				} else {
					v36 = int32(27459136)
				}
				v37 = v32
				v38 = v27
				v39 = v36
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(-12))), 0, 4))) = int32(8699686)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(-16))), 0, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(8685544)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = l2
			v55 = F_fprintf(m, v18, int32(8949482), v8+int32(-32))
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				v99 = v16
				m.G0 = v10 - int32(-64)
				return v99
			}
		} else {
			v57 = F_mysql_store_result(m, l0)
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return int32(0)
			} else {
				if v57 != 0 {
					v99 = v57
					m.G0 = v10 - int32(-64)
					return v99
				} else {
					v59 = int32(0)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
					if l0 == v59 {
						v80 = int32(8822430)
						v81 = v4
						v82 = int32(8551340)
					} else {
						if l0 != 0 {
							v69 = l0 + int32(88)
						} else {
							v69 = int32(27459120)
						}
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550828, 0, 4)))
						if l0 != 0 {
							v75 = l0 + int32(607)
						} else {
							v75 = v74
						}
						if l0 != 0 {
							v79 = l0 + int32(95)
						} else {
							v79 = int32(27459136)
						}
						v80 = v75
						v81 = v70
						v82 = v79
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(-44))), 0, 4))) = int32(8699686)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(-48))), 0, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(8602155)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v80
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l2
					v96 = F_fprintf(m, v61, int32(8949482), v10)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
						return int32(0)
					} else {
						v99 = v59
						m.G0 = v10 - int32(-64)
						return v99
					}
				}
			}
		}
	}
}
