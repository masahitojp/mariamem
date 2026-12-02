package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z20btr_search_lazy_freeP12dict_index_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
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
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v9 = v7 + int32(256)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v16&int32(15) == int32(0) {
		v22 = int32(10)
		v24 = base.AtomicRmwCmpxchg32(m, v9, int32(4), int32(0), v22)
		v157 = v24 & v22
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
		v30 = v28 & int32(1073741823)
		v31 = m.G1
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
		if v30 != v35 {
			v60 = int32(56)
			if v30 == int32(1073741822) {
				v144 = v60
				v150 = v144
			} else {
				if v30 == int32(0) {
					if v28 == int32(0) {
						if v27&int32(128) != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4)))
							if v72 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4))) = int32(-12)
							} else {
							}
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v7 + int32(272)
							if v77 != 0 {
								v83 = v35 | int32(-2147483648)
							} else {
								v83 = v35
							}
							v85 = v83
						} else {
							v85 = v35
						}
						v90 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v28, v85|v28&int32(1073741824))
						if v28 != v90 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
							v94 = int32(12)
							if v27&v94 == v94 {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
								if v98 != 0 {
									v144 = v60
									v150 = v144
								} else {
									v150 = int32(10)
								}
							} else {
								v150 = int32(10)
							}
						} else {
							if v27&int32(8) == int32(0) {
								v117 = v28
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
								v123 = v34 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
								v126 = v7 + int32(272)
								if v120 != v123 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
								v132 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
								if v117 == v132 {
									v144 = v132
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
									v144 = int32(62)
								}
								v150 = v144
							} else {
								v104 = v28
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
								if v107 == int32(0) {
									v117 = v104
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
									v123 = v34 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
									v126 = v7 + int32(272)
									if v120 != v123 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
									v132 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
									if v117 == v132 {
										v144 = v132
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
										v144 = int32(62)
									}
									v150 = v144
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
									if v27&int32(4) != 0 {
										v116 = int32(56)
									} else {
										v116 = int32(10)
									}
									v150 = v116
								}
							}
						}
					} else {
						if v27&int32(4) != 0 {
							if v27&int32(128) != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4)))
								if v72 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4))) = int32(-12)
								} else {
								}
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v7 + int32(272)
								if v77 != 0 {
									v83 = v35 | int32(-2147483648)
								} else {
									v83 = v35
								}
								v85 = v83
							} else {
								v85 = v35
							}
							v90 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v28, v85|v28&int32(1073741824))
							if v28 != v90 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
								v94 = int32(12)
								if v27&v94 == v94 {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									if v98 != 0 {
										v144 = v60
										v150 = v144
									} else {
										v150 = int32(10)
									}
								} else {
									v150 = int32(10)
								}
							} else {
								if v27&int32(8) == int32(0) {
									v117 = v28
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
									v123 = v34 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
									v126 = v7 + int32(272)
									if v120 != v123 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
									v132 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
									if v117 == v132 {
										v144 = v132
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
										v144 = int32(62)
									}
									v150 = v144
								} else {
									v104 = v28
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									if v107 == int32(0) {
										v117 = v104
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
										v123 = v34 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
										v126 = v7 + int32(272)
										if v120 != v123 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
										v132 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
										if v117 == v132 {
											v144 = v132
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
											v144 = int32(62)
										}
										v150 = v144
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
										if v27&int32(4) != 0 {
											v116 = int32(56)
										} else {
											v116 = int32(10)
										}
										v150 = v116
									}
								}
							}
						} else {
							v150 = int32(10)
						}
					}
				} else {
					v150 = int32(10)
				}
			}
		} else {
			if v27&int32(8) == int32(0) {
				if v27&int32(3) != int32(1) {
					v60 = int32(56)
					if v30 == int32(1073741822) {
						v144 = v60
						v150 = v144
					} else {
						if v30 == int32(0) {
							if v28 == int32(0) {
								if v27&int32(128) != 0 {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4)))
									if v72 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4))) = int32(-12)
									} else {
									}
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v7 + int32(272)
									if v77 != 0 {
										v83 = v35 | int32(-2147483648)
									} else {
										v83 = v35
									}
									v85 = v83
								} else {
									v85 = v35
								}
								v90 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v28, v85|v28&int32(1073741824))
								if v28 != v90 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
									v94 = int32(12)
									if v27&v94 == v94 {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
										if v98 != 0 {
											v144 = v60
											v150 = v144
										} else {
											v150 = int32(10)
										}
									} else {
										v150 = int32(10)
									}
								} else {
									if v27&int32(8) == int32(0) {
										v117 = v28
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
										v123 = v34 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
										v126 = v7 + int32(272)
										if v120 != v123 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
										v132 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
										if v117 == v132 {
											v144 = v132
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
											v144 = int32(62)
										}
										v150 = v144
									} else {
										v104 = v28
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
										if v107 == int32(0) {
											v117 = v104
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
											v123 = v34 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
											v126 = v7 + int32(272)
											if v120 != v123 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
											v132 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
											if v117 == v132 {
												v144 = v132
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
												v144 = int32(62)
											}
											v150 = v144
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
											if v27&int32(4) != 0 {
												v116 = int32(56)
											} else {
												v116 = int32(10)
											}
											v150 = v116
										}
									}
								}
							} else {
								if v27&int32(4) != 0 {
									if v27&int32(128) != 0 {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4)))
										if v72 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4))) = int32(-12)
										} else {
										}
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v7 + int32(272)
										if v77 != 0 {
											v83 = v35 | int32(-2147483648)
										} else {
											v83 = v35
										}
										v85 = v83
									} else {
										v85 = v35
									}
									v90 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v28, v85|v28&int32(1073741824))
									if v28 != v90 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
										v94 = int32(12)
										if v27&v94 == v94 {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
											if v98 != 0 {
												v144 = v60
												v150 = v144
											} else {
												v150 = int32(10)
											}
										} else {
											v150 = int32(10)
										}
									} else {
										if v27&int32(8) == int32(0) {
											v117 = v28
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
											v123 = v34 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
											v126 = v7 + int32(272)
											if v120 != v123 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
											v132 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
											if v117 == v132 {
												v144 = v132
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
												v144 = int32(62)
											}
											v150 = v144
										} else {
											v104 = v28
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
											if v107 == int32(0) {
												v117 = v104
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
												v123 = v34 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
												v126 = v7 + int32(272)
												if v120 != v123 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
												v132 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
												if v117 == v132 {
													v144 = v132
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
													v144 = int32(62)
												}
												v150 = v144
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
												if v27&int32(4) != 0 {
													v116 = int32(56)
												} else {
													v116 = int32(10)
												}
												v150 = v116
											}
										}
									}
								} else {
									v150 = int32(10)
								}
							}
						} else {
							v150 = int32(10)
						}
					}
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
					if base.Ui32(int32(2147483646)) < base.Ui32(v53) {
						v144 = int32(6)
						v150 = v144
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v53 + int32(1)
						v150 = int32(0)
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
				if int32(0) <= v41 {
					if v27&int32(3) != int32(1) {
						v60 = int32(56)
						if v30 == int32(1073741822) {
							v144 = v60
							v150 = v144
						} else {
							if v30 == int32(0) {
								if v28 == int32(0) {
									if v27&int32(128) != 0 {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4)))
										if v72 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4))) = int32(-12)
										} else {
										}
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v7 + int32(272)
										if v77 != 0 {
											v83 = v35 | int32(-2147483648)
										} else {
											v83 = v35
										}
										v85 = v83
									} else {
										v85 = v35
									}
									v90 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v28, v85|v28&int32(1073741824))
									if v28 != v90 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
										v94 = int32(12)
										if v27&v94 == v94 {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
											if v98 != 0 {
												v144 = v60
												v150 = v144
											} else {
												v150 = int32(10)
											}
										} else {
											v150 = int32(10)
										}
									} else {
										if v27&int32(8) == int32(0) {
											v117 = v28
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
											v123 = v34 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
											v126 = v7 + int32(272)
											if v120 != v123 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
											v132 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
											if v117 == v132 {
												v144 = v132
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
												v144 = int32(62)
											}
											v150 = v144
										} else {
											v104 = v28
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
											if v107 == int32(0) {
												v117 = v104
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
												v123 = v34 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
												v126 = v7 + int32(272)
												if v120 != v123 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
												v132 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
												if v117 == v132 {
													v144 = v132
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
													v144 = int32(62)
												}
												v150 = v144
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
												if v27&int32(4) != 0 {
													v116 = int32(56)
												} else {
													v116 = int32(10)
												}
												v150 = v116
											}
										}
									}
								} else {
									if v27&int32(4) != 0 {
										if v27&int32(128) != 0 {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4)))
											if v72 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4))) = int32(-12)
											} else {
											}
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v7 + int32(272)
											if v77 != 0 {
												v83 = v35 | int32(-2147483648)
											} else {
												v83 = v35
											}
											v85 = v83
										} else {
											v85 = v35
										}
										v90 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v28, v85|v28&int32(1073741824))
										if v28 != v90 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
											v94 = int32(12)
											if v27&v94 == v94 {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
												if v98 != 0 {
													v144 = v60
													v150 = v144
												} else {
													v150 = int32(10)
												}
											} else {
												v150 = int32(10)
											}
										} else {
											if v27&int32(8) == int32(0) {
												v117 = v28
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
												v123 = v34 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
												v126 = v7 + int32(272)
												if v120 != v123 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
												v132 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
												if v117 == v132 {
													v144 = v132
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
													v144 = int32(62)
												}
												v150 = v144
											} else {
												v104 = v28
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
												if v107 == int32(0) {
													v117 = v104
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
													v123 = v34 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
													v126 = v7 + int32(272)
													if v120 != v123 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
													v132 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
													if v117 == v132 {
														v144 = v132
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
														v144 = int32(62)
													}
													v150 = v144
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
													if v27&int32(4) != 0 {
														v116 = int32(56)
													} else {
														v116 = int32(10)
													}
													v150 = v116
												}
											}
										}
									} else {
										v150 = int32(10)
									}
								}
							} else {
								v150 = int32(10)
							}
						}
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v53) {
							v144 = int32(6)
							v150 = v144
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v53 + int32(1)
							v150 = int32(0)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
					v104 = v28 & int32(1073741824)
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					if v107 == int32(0) {
						v117 = v104
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
						v123 = v34 + int32(72)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v123
						v126 = v7 + int32(272)
						if v120 != v123 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4))) = v126
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v126
						v132 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v132
						if v117 == v132 {
							v144 = v132
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
							v144 = int32(62)
						}
						v150 = v144
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
						if v27&int32(4) != 0 {
							v116 = int32(56)
						} else {
							v116 = int32(10)
						}
						v150 = v116
					}
				}
			}
		}
		v157 = v150
	}
	if v157 != 0 {
		F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v9)
		mBase = m.M
		v162 = m.ExcPending
		if v162 != 0 {
			return
		} else {
			v164 = v7 + int32(104)
			F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, v164, l0)
			mBase = m.M
			v166 = m.ExcPending
			if v166 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v203 = m.ExcPending
				if v203 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(160))
				mBase = m.M
				v170 = m.ExcPending
				if v170 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F__Z19dict_mem_index_freeP12dict_index_t(m, l0)
					mBase = m.M
					v172 = m.ExcPending
					if v172 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v203 = m.ExcPending
						if v203 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
						if v173 != int64(0) {
							v182 = F___pthread_mutex_unlock(m, v9)
							mBase = m.M
							return
						} else {
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
							if v176 != 0 {
								v182 = F___pthread_mutex_unlock(m, v9)
								mBase = m.M
								return
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
								v178 = F___pthread_mutex_unlock(m, v9)
								mBase = m.M
								if v177 != 0 {
									return
								} else {
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
									F__Z19dict_mem_table_freeP12dict_table_t(m, v7)
									mBase = m.M
									v196 = m.ExcPending
									if v196 != 0 {
										m.ExcPending = 0
										m.G0 = v6
										F__ZSt9terminatev(m)
										mBase = m.M
										v203 = m.ExcPending
										if v203 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v164 = v7 + int32(104)
		F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, v164, l0)
		mBase = m.M
		v166 = m.ExcPending
		if v166 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v203 = m.ExcPending
			if v203 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(160))
			mBase = m.M
			v170 = m.ExcPending
			if v170 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v203 = m.ExcPending
				if v203 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F__Z19dict_mem_index_freeP12dict_index_t(m, l0)
				mBase = m.M
				v172 = m.ExcPending
				if v172 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
					if v173 != int64(0) {
						v182 = F___pthread_mutex_unlock(m, v9)
						mBase = m.M
						return
					} else {
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
						if v176 != 0 {
							v182 = F___pthread_mutex_unlock(m, v9)
							mBase = m.M
							return
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
							v178 = F___pthread_mutex_unlock(m, v9)
							mBase = m.M
							if v177 != 0 {
								return
							} else {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
								F__Z19dict_mem_table_freeP12dict_table_t(m, v7)
								mBase = m.M
								v196 = m.ExcPending
								if v196 != 0 {
									m.ExcPending = 0
									m.G0 = v6
									F__ZSt9terminatev(m)
									mBase = m.M
									v203 = m.ExcPending
									if v203 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z20fsp_log_binlog_writeP5mtr_tP21fsp_binlog_page_entryyjjj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v38 int32
	_ = v38
	v8 = l4 + l5
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v10-int32(4)) <= base.Ui32(v8) {
		v14 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v14)
	} else {
	}
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v16 == int32(1) {
		v19 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v19)
		v22 = v19
		v23 = v8
	} else {
		v22 = l4
		v23 = l5
	}
	F__ZN5mtr_t12write_binlogE9page_id_ttPKvm(m, l0, base.I64_extend_i32_u(l3)|l2<<(uint(int64(32))%64)&int64(4294967296)|int64(-68719476736), v22&int32(65535), l1+v22+int32(8), v23)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return
	} else {
		return
	}
}
func F__Z20fts_config_set_valueP5trx_tP11fts_table_tPKcPK12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	v11 = m.G0
	v13 = v11 - int32(656)
	m.G0 = v13
	v15 = F_strlen(m, l2)
	mBase = m.M
	v16 = F__Z16pars_info_createv(m)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v16, int32(8637830), l2, v15)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v16, int32(8618674), v24, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 340, 4)))
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(8768171)
				v34 = v30 & int32(2)
				F__Z18fts_get_table_namePK11fts_table_tPcb(m, l1, v13, int32(base.Ui32(v34)>>(uint(int32(1))%32)))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v16, int32(8637282), v13)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v43 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, l1, v16, int32(8802249))
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8617666)
							v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
							v48 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, l0, v43)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								F__Z14que_graph_freeP10que_fork_t(m, v43)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									if v48 != 0 {
										v81 = v48
										m.G0 = v13 + int32(656)
										return v81
									} else {
										v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
										if v52 != v47 {
											v81 = v48
											m.G0 = v13 + int32(656)
											return v81
										} else {
											v54 = F__Z16pars_info_createv(m)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return int32(0)
											} else {
												F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v54, int32(8637830), l2, v15)
												mBase = m.M
												v58 = m.ExcPending
												if v58 != 0 {
													return int32(0)
												} else {
													v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
													F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v54, int32(8618674), v60, v61)
													mBase = m.M
													v63 = m.ExcPending
													if v63 != 0 {
														return int32(0)
													} else {
														F__Z18fts_get_table_namePK11fts_table_tPcb(m, l1, v13, base.B2i32(v34 != int32(0)))
														mBase = m.M
														v67 = m.ExcPending
														if v67 != 0 {
															return int32(0)
														} else {
															F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v54, int32(8637282), v13)
															mBase = m.M
															v70 = m.ExcPending
															if v70 != 0 {
																return int32(0)
															} else {
																v72 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, l1, v54, int32(8806114))
																mBase = m.M
																v73 = m.ExcPending
																if v73 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8617716)
																	v76 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, l0, v72)
																	mBase = m.M
																	v77 = m.ExcPending
																	if v77 != 0 {
																		return int32(0)
																	} else {
																		F__Z14que_graph_freeP10que_fork_t(m, v72)
																		mBase = m.M
																		v79 = m.ExcPending
																		if v79 != 0 {
																			return int32(0)
																		} else {
																			v81 = v76
																			m.G0 = v13 + int32(656)
																			return v81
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
				}
			}
		}
	}
}
func F__Z20get_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	F__Z11key_restorePhPKhP6st_keyj(m, l1, v17, l2, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v16 == l1 {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, v15, l4, v13+int32(8))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v42 = v27
				m.G0 = v13 + int32(16)
				return base.B2i32(v42 != int32(0))
			}
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 272, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4)))
			F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v30, l1, v16)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v15, l4, v13+int32(8))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 272, 4)))
					F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v30, v16, l1)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v42 = v36
						m.G0 = v13 + int32(16)
						return base.B2i32(v42 != int32(0))
					}
				}
			}
		}
	}
}
func F__Z20ha_release_savepointP3THDP12st_savepoint(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v12 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v53
L2:
	;
	v53 = v3
	goto L1
L3:
	;
	goto L4
L4:
	;
	v18 = v12
	v19 = v3
	goto L5
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	if v23 == int32(0) {
		v46 = v19
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v53 = v46
	goto L1
L7:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v48 != 0 {
		v18 = v48
		v19 = v46
		goto L5
	} else {
		goto L13
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v28 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, l0, l1+v26)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v28 == int32(0) {
		v46 = v19
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34<<(uint(int32(2))%32))), 27458080, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v28
	F_my_error(m, int32(1030), int32(0), v10)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v46 = int32(1)
	goto L7
L13:
	;
	goto L6
}
func F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v46 int64
	_ = v46
	var v103 int32
	_ = v103
	var v136 int32
	_ = v136
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(576)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v5
	v15, v15__h = 0x0, 0x0
	v16 = int32(8)
	base.Simd_p_v128_store(m, v11, v16, v15, v15__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v11 + int32(24)
	v23 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v11 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v11 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v11 + int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v5
	v46 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v11 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = v11 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = v11 + int32(100)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 8))) = v46
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 8))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = v11 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4))) = v11 + int32(148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 180, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = v11 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4))) = v11 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 756, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4))) = int32(6)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 196, 8))) = int64(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 188, 4))) = v11 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))) = v23
	base.MemoryFill(m, v11+int32(208), v5, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 428, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 424, 4))) = int32(8777238)
	base.Simd_p_v128_store(m, v11, int32(432), v15, v15__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 448, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 452, 8))) = v46
	base.Simd_p_v128_store(m, v11, int32(460), v15, v15__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 476, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 484, 8))) = v46
	v136 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 480, 4))) = v136
	base.Simd_p_v128_store(m, v11, int32(492), v15, v15__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 508, 1))) = uint8(v5)
	base.Simd_p_v128_store(m, v11, int32(512), v15, v15__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 8))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 8))) = v46
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 8))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 352, 4))) = v136
	v160 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 1))) = uint8(v160)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 378, 1))) = uint8(v160)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 8))) = int64(1028)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 4))) = v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 528, 4))) = v11 + v16
	if l3 == v5 {
		v181 = v166
	} else {
		if v167&int32(64) != 0 {
			v181 = v166
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 188, 4))) = int32(1)
			v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v181 = v180
		}
	}
	v182 = int32(16784344)
	v188 = int32(0)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4)))
	v194 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l0, v182, v182, v11+int32(208), l1, l2, v11+int32(8), v188, v188, base.B2i32(v190 == int32(39)), v188)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v103
		m.G0 = v11 + int32(576)
		return v194
	}
}
func F__Z20quick_range_seq_initPvjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v4
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v4 + v7<<(uint(int32(2))%32)
	return l0 + int32(100)
}
func F__Z20trx_commit_for_mysqlP5trx_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v3 = m.G0
	v5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	switch v5 {
	case 0:
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))) = uint8(v9)
		return
	case 1:
		v6 = int32(0)
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v6))
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))) = uint8(v9)
		return
	case 2, 3, 4:
		v22 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 1))) = uint8(v22)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8600383)
		F__ZN5trx_t14commit_persistEv(m, l0)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			F__ZN5trx_t14commit_cleanupEv(m, l0)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8951523)
				return
			}
		}
	case 5:
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701352), int32(1997))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	default:
		return
	}
}
