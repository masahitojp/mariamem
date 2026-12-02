package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL10lock_grantP9ib_lock_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v320 int32
	_ = v320
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	if v14 == int32(0) {
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585604, 0, 4)))
		if v18 == int32(0) {
		} else {
			v23 = v18
			v24 = int32(27585604)
			for {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
				v30 = base.B2i32(base.Ui32(v29) < base.Ui32(v14))
				if base.Ui32(v29) < base.Ui32(v14) {
					v31 = v24
				} else {
					v31 = v23
				}
				if base.Ui32(v29) < base.Ui32(v14) {
					v34 = int32(4)
				} else {
					v34 = int32(0)
				}
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v34)), 0, 4)))
				if v36 != 0 {
					v23 = v36
					v24 = v31
					continue
				} else {
					break
				}
				break
			}
			if v31 == int32(27585604) {
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
				if base.Ui32(v14) < base.Ui32(v39) {
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
					if v41 == int32(0) {
						v45 = v31
						for {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
							if v45 != v52 {
								v45 = v51
								continue
							} else {
								break
							}
							break
						}
						v63 = v51
					} else {
						v57 = v41
						for {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							if v61 != 0 {
								v57 = v61
								continue
							} else {
								break
							}
							break
						}
						v63 = v57
					}
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585600, 0, 4)))
					if v31 == v70 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585600, 0, 4))) = v63
					} else {
					}
					v74 = int32(27585608)
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585608, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585608, 0, 4))) = v76 - int32(1)
					F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v18, v31)
					mBase = m.M
					F___wrap_free(m, v31)
					mBase = m.M
				}
			}
		}
	}
	v89 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(128), 4))), uint32(v89))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v89
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v94 & int32(-257)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v100 = v98 + int32(88)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v107&int32(15) == int32(0) {
		v113 = int32(10)
		v115 = base.AtomicRmwCmpxchg32(m, v100, int32(4), int32(0), v113)
		v248 = v115 & v113
	} else {
		v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
		v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
		v121 = v119 & int32(1073741823)
		v122 = m.G1
		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(4))), 0, 4)))
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
		if v121 != v126 {
			v151 = int32(56)
			if v121 == int32(1073741822) {
				v235 = v151
				v241 = v235
			} else {
				if v121 == int32(0) {
					if v119 == int32(0) {
						if v118&int32(128) != 0 {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4)))
							if v163 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4))) = int32(-12)
							} else {
							}
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v98 + int32(104)
							if v168 != 0 {
								v174 = v126 | int32(-2147483648)
							} else {
								v174 = v126
							}
							v176 = v174
						} else {
							v176 = v126
						}
						v181 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v119, v176|v119&int32(1073741824))
						if v119 != v181 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
							v185 = int32(12)
							if v118&v185 == v185 {
								v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
								if v189 != 0 {
									v235 = v151
									v241 = v235
								} else {
									v241 = int32(10)
								}
							} else {
								v241 = int32(10)
							}
						} else {
							if v118&int32(8) == int32(0) {
								v208 = v119
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
								v214 = v125 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
								v217 = v98 + int32(104)
								if v211 != v214 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
								v223 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
								if v208 == v223 {
									v235 = v223
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
									v235 = int32(62)
								}
								v241 = v235
							} else {
								v195 = v119
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
								if v198 == int32(0) {
									v208 = v195
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
									v214 = v125 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
									v217 = v98 + int32(104)
									if v211 != v214 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
									v223 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
									if v208 == v223 {
										v235 = v223
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
										v235 = int32(62)
									}
									v241 = v235
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
									if v118&int32(4) != 0 {
										v207 = int32(56)
									} else {
										v207 = int32(10)
									}
									v241 = v207
								}
							}
						}
					} else {
						if v118&int32(4) != 0 {
							if v118&int32(128) != 0 {
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4)))
								if v163 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4))) = int32(-12)
								} else {
								}
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v98 + int32(104)
								if v168 != 0 {
									v174 = v126 | int32(-2147483648)
								} else {
									v174 = v126
								}
								v176 = v174
							} else {
								v176 = v126
							}
							v181 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v119, v176|v119&int32(1073741824))
							if v119 != v181 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
								v185 = int32(12)
								if v118&v185 == v185 {
									v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
									if v189 != 0 {
										v235 = v151
										v241 = v235
									} else {
										v241 = int32(10)
									}
								} else {
									v241 = int32(10)
								}
							} else {
								if v118&int32(8) == int32(0) {
									v208 = v119
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
									v214 = v125 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
									v217 = v98 + int32(104)
									if v211 != v214 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
									v223 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
									if v208 == v223 {
										v235 = v223
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
										v235 = int32(62)
									}
									v241 = v235
								} else {
									v195 = v119
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
									if v198 == int32(0) {
										v208 = v195
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
										v214 = v125 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
										v217 = v98 + int32(104)
										if v211 != v214 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
										v223 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
										if v208 == v223 {
											v235 = v223
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
											v235 = int32(62)
										}
										v241 = v235
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
										if v118&int32(4) != 0 {
											v207 = int32(56)
										} else {
											v207 = int32(10)
										}
										v241 = v207
									}
								}
							}
						} else {
							v241 = int32(10)
						}
					}
				} else {
					v241 = int32(10)
				}
			}
		} else {
			if v118&int32(8) == int32(0) {
				if v118&int32(3) != int32(1) {
					v151 = int32(56)
					if v121 == int32(1073741822) {
						v235 = v151
						v241 = v235
					} else {
						if v121 == int32(0) {
							if v119 == int32(0) {
								if v118&int32(128) != 0 {
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4)))
									if v163 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4))) = int32(-12)
									} else {
									}
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v98 + int32(104)
									if v168 != 0 {
										v174 = v126 | int32(-2147483648)
									} else {
										v174 = v126
									}
									v176 = v174
								} else {
									v176 = v126
								}
								v181 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v119, v176|v119&int32(1073741824))
								if v119 != v181 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
									v185 = int32(12)
									if v118&v185 == v185 {
										v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										if v189 != 0 {
											v235 = v151
											v241 = v235
										} else {
											v241 = int32(10)
										}
									} else {
										v241 = int32(10)
									}
								} else {
									if v118&int32(8) == int32(0) {
										v208 = v119
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
										v214 = v125 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
										v217 = v98 + int32(104)
										if v211 != v214 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
										v223 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
										if v208 == v223 {
											v235 = v223
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
											v235 = int32(62)
										}
										v241 = v235
									} else {
										v195 = v119
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										if v198 == int32(0) {
											v208 = v195
											v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
											v214 = v125 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
											v217 = v98 + int32(104)
											if v211 != v214 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
											v223 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
											if v208 == v223 {
												v235 = v223
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
												v235 = int32(62)
											}
											v241 = v235
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
											if v118&int32(4) != 0 {
												v207 = int32(56)
											} else {
												v207 = int32(10)
											}
											v241 = v207
										}
									}
								}
							} else {
								if v118&int32(4) != 0 {
									if v118&int32(128) != 0 {
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4)))
										if v163 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4))) = int32(-12)
										} else {
										}
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v98 + int32(104)
										if v168 != 0 {
											v174 = v126 | int32(-2147483648)
										} else {
											v174 = v126
										}
										v176 = v174
									} else {
										v176 = v126
									}
									v181 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v119, v176|v119&int32(1073741824))
									if v119 != v181 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
										v185 = int32(12)
										if v118&v185 == v185 {
											v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											if v189 != 0 {
												v235 = v151
												v241 = v235
											} else {
												v241 = int32(10)
											}
										} else {
											v241 = int32(10)
										}
									} else {
										if v118&int32(8) == int32(0) {
											v208 = v119
											v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
											v214 = v125 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
											v217 = v98 + int32(104)
											if v211 != v214 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
											v223 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
											if v208 == v223 {
												v235 = v223
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
												v235 = int32(62)
											}
											v241 = v235
										} else {
											v195 = v119
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											if v198 == int32(0) {
												v208 = v195
												v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
												v214 = v125 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
												v217 = v98 + int32(104)
												if v211 != v214 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
												v223 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
												if v208 == v223 {
													v235 = v223
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
													v235 = int32(62)
												}
												v241 = v235
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
												if v118&int32(4) != 0 {
													v207 = int32(56)
												} else {
													v207 = int32(10)
												}
												v241 = v207
											}
										}
									}
								} else {
									v241 = int32(10)
								}
							}
						} else {
							v241 = int32(10)
						}
					}
				} else {
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4)))
					if base.Ui32(int32(2147483646)) < base.Ui32(v144) {
						v235 = int32(6)
						v241 = v235
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = v144 + int32(1)
						v241 = int32(0)
					}
				}
			} else {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4)))
				if int32(0) <= v132 {
					if v118&int32(3) != int32(1) {
						v151 = int32(56)
						if v121 == int32(1073741822) {
							v235 = v151
							v241 = v235
						} else {
							if v121 == int32(0) {
								if v119 == int32(0) {
									if v118&int32(128) != 0 {
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4)))
										if v163 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4))) = int32(-12)
										} else {
										}
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v98 + int32(104)
										if v168 != 0 {
											v174 = v126 | int32(-2147483648)
										} else {
											v174 = v126
										}
										v176 = v174
									} else {
										v176 = v126
									}
									v181 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v119, v176|v119&int32(1073741824))
									if v119 != v181 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
										v185 = int32(12)
										if v118&v185 == v185 {
											v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											if v189 != 0 {
												v235 = v151
												v241 = v235
											} else {
												v241 = int32(10)
											}
										} else {
											v241 = int32(10)
										}
									} else {
										if v118&int32(8) == int32(0) {
											v208 = v119
											v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
											v214 = v125 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
											v217 = v98 + int32(104)
											if v211 != v214 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
											v223 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
											if v208 == v223 {
												v235 = v223
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
												v235 = int32(62)
											}
											v241 = v235
										} else {
											v195 = v119
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											if v198 == int32(0) {
												v208 = v195
												v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
												v214 = v125 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
												v217 = v98 + int32(104)
												if v211 != v214 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
												v223 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
												if v208 == v223 {
													v235 = v223
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
													v235 = int32(62)
												}
												v241 = v235
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
												if v118&int32(4) != 0 {
													v207 = int32(56)
												} else {
													v207 = int32(10)
												}
												v241 = v207
											}
										}
									}
								} else {
									if v118&int32(4) != 0 {
										if v118&int32(128) != 0 {
											v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4)))
											if v163 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4))) = int32(-12)
											} else {
											}
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v98 + int32(104)
											if v168 != 0 {
												v174 = v126 | int32(-2147483648)
											} else {
												v174 = v126
											}
											v176 = v174
										} else {
											v176 = v126
										}
										v181 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v119, v176|v119&int32(1073741824))
										if v119 != v181 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
											v185 = int32(12)
											if v118&v185 == v185 {
												v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
												if v189 != 0 {
													v235 = v151
													v241 = v235
												} else {
													v241 = int32(10)
												}
											} else {
												v241 = int32(10)
											}
										} else {
											if v118&int32(8) == int32(0) {
												v208 = v119
												v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
												v214 = v125 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
												v217 = v98 + int32(104)
												if v211 != v214 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
												v223 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
												if v208 == v223 {
													v235 = v223
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
													v235 = int32(62)
												}
												v241 = v235
											} else {
												v195 = v119
												v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
												if v198 == int32(0) {
													v208 = v195
													v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
													v214 = v125 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
													v217 = v98 + int32(104)
													if v211 != v214 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
													v223 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
													if v208 == v223 {
														v235 = v223
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
														v235 = int32(62)
													}
													v241 = v235
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
													if v118&int32(4) != 0 {
														v207 = int32(56)
													} else {
														v207 = int32(10)
													}
													v241 = v207
												}
											}
										}
									} else {
										v241 = int32(10)
									}
								}
							} else {
								v241 = int32(10)
							}
						}
					} else {
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v144) {
							v235 = int32(6)
							v241 = v235
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = v144 + int32(1)
							v241 = int32(0)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
					v195 = v119 & int32(1073741824)
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
					if v198 == int32(0) {
						v208 = v195
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v211
						v214 = v125 + int32(72)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v214
						v217 = v98 + int32(104)
						if v211 != v214 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211-int32(4))), 0, 4))) = v217
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v217
						v223 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = v223
						if v208 == v223 {
							v235 = v223
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = int32(0)
							v235 = int32(62)
						}
						v241 = v235
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 80, 4))) = int32(0)
						if v118&int32(4) != 0 {
							v207 = int32(56)
						} else {
							v207 = int32(10)
						}
						v241 = v207
					}
				}
			}
		}
		v248 = v241
	}
	if v248 != 0 {
		F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v100)
		mBase = m.M
		v253 = m.ExcPending
		if v253 != 0 {
			return
		} else {
			v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			if v254&int32(7) == int32(4) {
				v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v259, int32(328), 4))), uint32(v98))
				v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
				v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1572, 4)))
				if base.Ui32(v263) <= base.Ui32(v262) {
					F__ZN17small_vector_base9grow_by_1EPvm(m, v98+int32(1564), v98+int32(1576), int32(4))
					mBase = m.M
					v271 = m.ExcPending
					if v271 != 0 {
						return
					} else {
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
						v273 = v272
						v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1564, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v273<<(uint(int32(2))%32))), 0, 4))) = l0
						v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4))) = v279 + int32(1)
						v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4)))
						if v284 != 0 {
							v286 = base.AtomicLoad32_8u(m, v98, int32(192))
							if v286 == int32(1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1496, 4))) = int32(16)
							} else {
							}
							v291 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4))) = v291
							v294 = v98 + int32(136)
							v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
							if v296 == v291 {
								v300 = F___private_cond_signal(m, v294, int32(1))
								mBase = m.M
							} else {
								v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
								if v301 != 0 {
									v303 = v98 + int32(144)
									for {
										v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
										v310 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v306, v306+int32(1))
										if v306 != v310 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v303, int32(1))
									mBase = m.M
								} else {
								}
							}
						} else {
						}
						v320 = F___pthread_mutex_unlock(m, v100)
						mBase = m.M
						return
					}
				} else {
					v273 = v262
					v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1564, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v273<<(uint(int32(2))%32))), 0, 4))) = l0
					v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4))) = v279 + int32(1)
					v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4)))
					if v284 != 0 {
						v286 = base.AtomicLoad32_8u(m, v98, int32(192))
						if v286 == int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1496, 4))) = int32(16)
						} else {
						}
						v291 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4))) = v291
						v294 = v98 + int32(136)
						v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
						if v296 == v291 {
							v300 = F___private_cond_signal(m, v294, int32(1))
							mBase = m.M
						} else {
							v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
							if v301 != 0 {
								v303 = v98 + int32(144)
								for {
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
									v310 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v306, v306+int32(1))
									if v306 != v310 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v303, int32(1))
								mBase = m.M
							} else {
							}
						}
					} else {
					}
					v320 = F___pthread_mutex_unlock(m, v100)
					mBase = m.M
					return
				}
			} else {
				v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4)))
				if v284 != 0 {
					v286 = base.AtomicLoad32_8u(m, v98, int32(192))
					if v286 == int32(1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1496, 4))) = int32(16)
					} else {
					}
					v291 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4))) = v291
					v294 = v98 + int32(136)
					v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
					if v296 == v291 {
						v300 = F___private_cond_signal(m, v294, int32(1))
						mBase = m.M
					} else {
						v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
						if v301 != 0 {
							v303 = v98 + int32(144)
							for {
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
								v310 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v306, v306+int32(1))
								if v306 != v310 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v303, int32(1))
							mBase = m.M
						} else {
						}
					}
				} else {
				}
				v320 = F___pthread_mutex_unlock(m, v100)
				mBase = m.M
				return
			}
		}
	} else {
		v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		if v254&int32(7) == int32(4) {
			v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v259, int32(328), 4))), uint32(v98))
			v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
			v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1572, 4)))
			if base.Ui32(v263) <= base.Ui32(v262) {
				F__ZN17small_vector_base9grow_by_1EPvm(m, v98+int32(1564), v98+int32(1576), int32(4))
				mBase = m.M
				v271 = m.ExcPending
				if v271 != 0 {
					return
				} else {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
					v273 = v272
					v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1564, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v273<<(uint(int32(2))%32))), 0, 4))) = l0
					v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4))) = v279 + int32(1)
					v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4)))
					if v284 != 0 {
						v286 = base.AtomicLoad32_8u(m, v98, int32(192))
						if v286 == int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1496, 4))) = int32(16)
						} else {
						}
						v291 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4))) = v291
						v294 = v98 + int32(136)
						v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
						if v296 == v291 {
							v300 = F___private_cond_signal(m, v294, int32(1))
							mBase = m.M
						} else {
							v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
							if v301 != 0 {
								v303 = v98 + int32(144)
								for {
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
									v310 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v306, v306+int32(1))
									if v306 != v310 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v303, int32(1))
								mBase = m.M
							} else {
							}
						}
					} else {
					}
					v320 = F___pthread_mutex_unlock(m, v100)
					mBase = m.M
					return
				}
			} else {
				v273 = v262
				v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1564, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v273<<(uint(int32(2))%32))), 0, 4))) = l0
				v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1568, 4))) = v279 + int32(1)
				v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4)))
				if v284 != 0 {
					v286 = base.AtomicLoad32_8u(m, v98, int32(192))
					if v286 == int32(1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1496, 4))) = int32(16)
					} else {
					}
					v291 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4))) = v291
					v294 = v98 + int32(136)
					v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
					if v296 == v291 {
						v300 = F___private_cond_signal(m, v294, int32(1))
						mBase = m.M
					} else {
						v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
						if v301 != 0 {
							v303 = v98 + int32(144)
							for {
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
								v310 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v306, v306+int32(1))
								if v306 != v310 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v303, int32(1))
							mBase = m.M
						} else {
						}
					}
				} else {
				}
				v320 = F___pthread_mutex_unlock(m, v100)
				mBase = m.M
				return
			}
		} else {
			v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4)))
			if v284 != 0 {
				v286 = base.AtomicLoad32_8u(m, v98, int32(192))
				if v286 == int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1496, 4))) = int32(16)
				} else {
				}
				v291 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 196, 4))) = v291
				v294 = v98 + int32(136)
				v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
				if v296 == v291 {
					v300 = F___private_cond_signal(m, v294, int32(1))
					mBase = m.M
				} else {
					v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
					if v301 != 0 {
						v303 = v98 + int32(144)
						for {
							v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
							v310 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v306, v306+int32(1))
							if v306 != v310 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v303, int32(1))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v320 = F___pthread_mutex_unlock(m, v100)
			mBase = m.M
			return
		}
	}
}
func F__ZL10my_b_writeP11st_io_cachePKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v6+l2) <= base.Ui32(v5) {
		v9 = int32(0)
		if l2 == v9 {
			v22 = v9
			return v22
		} else {
			if l2 != 0 {
				base.MemoryCopy(m, v6, l1, l2)
			} else {
			}
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v13 + l2
			return int32(0)
		}
	} else {
		v18 = F__my_b_write(m, l0, l1, l2)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = v18
			return v22
		}
	}
}
func F__ZL10stat_printP3THDPKcmS2_mS2_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	m.T0[v10].(func(*base.Module, int32))(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2488, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v8, l1, l2, v16, v18)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2488, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v8, l3, l4, v24, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2488, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v8, l5, l6, v32, v34)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v8)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						return v41
					}
				}
			}
		}
	}
}
